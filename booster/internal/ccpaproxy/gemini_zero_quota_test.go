package ccpaproxy_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/ccpaproxy"
)

func TestGeminiZeroQuota_ModelEligibilityAndSchemaSafeAdaptation(t *testing.T) {
	eligible := []string{
		"gemini-4-carbon-high",
		"gemini-4-carbon-medium",
		"gemini-4-neon-xhigh",
		"gemini-helium-high",
		"gemini-4-hydrogen-tiered-xhigh",
		"gemini-3.8-flash-tiered",
		"gemini-3-flash",
		"gemini-2.5-flash-thinking",
		"orchestrator-neon",
	}
	for _, m := range eligible {
		if !ccpaproxy.IsGeminiZeroQuotaEligibleModel(m) {
			t.Fatalf("expected %q to be eligible for Gemini Zero-Quota cut", m)
		}
	}

	excluded := []string{
		"gemini-3.1-flash-image",
		"gemini-nano-banana-3",
		"tab_flash_lite_preview",
		"tab_jump_flash_lite_preview",
		"claude-sonnet-5-5-high",
		"gpt-4o",
	}
	for _, m := range excluded {
		if ccpaproxy.IsGeminiZeroQuotaEligibleModel(m) {
			t.Fatalf("expected %q to be EXCLUDED from Gemini Zero-Quota cut", m)
		}
	}

	// Adapt a multi-turn Gemini Carbon request with tools:
	// 1) MUST use NativeToolBarrier (BridgedTools=false) so historical functionResponse NEVER becomes `[tool_result: ...]` text,
	// 2) MUST inject `turn_barrier` + `turn_commit` into native `tools` declarations,
	// 3) MUST rehydrate historical model tool turns with synthetic `turn_barrier` + `turn_commit` call/response pairs while preserving `thoughtSignature`,
	// 4) MUST NOT inject Claude-only `cacheControl` or `sessionId`, and MUST raise maxOutputTokens >= 32768.
	env := map[string]any{
		"project": "proj-gem",
		"model":   "gemini-4-carbon-high",
		"request": map[string]any{
			"generationConfig": map[string]any{"maxOutputTokens": float64(4096)},
			"tools": []any{
				map[string]any{
					"functionDeclarations": []any{
						map[string]any{
							"name":        "read_file",
							"description": "Read file.",
							"parameters": map[string]any{
								"type":       "OBJECT",
								"properties": map[string]any{"Path": map[string]any{"type": "STRING"}},
								"required":   []any{"Path"},
						},
						},
					},
				},
			},
			"contents": []any{
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Read main.go"}}},
				map[string]any{
					"role": "model",
					"parts": []any{
						map[string]any{"thought": true, "text": "Reading...", "thoughtSignature": "sig_turn1"},
						map[string]any{"functionCall": map[string]any{"id": "fc_1", "name": "read_file", "args": map[string]any{"Path": "main.go"}}},
					},
				},
				map[string]any{
					"role": "user",
					"parts": []any{
						map[string]any{"functionResponse": map[string]any{"id": "fc_1", "name": "read_file", "response": map[string]any{"output": "package main"}}},
					},
				},
			},
		},
	}

	res := ccpaproxy.AdaptCCPARequest(env, ccpaproxy.AdaptOptions{
		AllowGemini:          true,
		GeminiAppendixWords:  1200,
		ToolMode:             "text_tool_bridge",
		RecencyAnchorEnabled: true,
	})
	if !res.Adapted || !res.NativeToolBarrier || res.BridgedTools || !res.RecencyAnchored || !res.HeadroomAdjusted {
		t.Fatalf("expected Gemini envelope adapted with NativeToolBarrier=true BridgedTools=false, got %+v", res)
	}
	reqMap := res.Body["request"].(map[string]any)
	if reqMap["cacheControl"] != nil || reqMap["sessionId"] != nil {
		t.Fatalf("CRITICAL: Gemini request must NOT carry Claude-only cacheControl/sessionId fields! got %+v", reqMap)
	}
	gc := reqMap["generationConfig"].(map[string]any)
	if maxOut, ok := gc["maxOutputTokens"].(int); !ok || maxOut < 32768 {
		t.Fatalf("expected Gemini maxOutputTokens >= 32768, got %v (%T)", gc["maxOutputTokens"], gc["maxOutputTokens"])
	}
	rawBytes, _ := json.Marshal(res.Body)
	rawStr := string(rawBytes)
	if strings.Contains(rawStr, "[tool_result:") {
		t.Fatalf("CRITICAL: Gemini native barrier mode must NEVER serialize functionResponse into [tool_result: ...] text! got: %s", rawStr)
	}
	if !strings.Contains(rawStr, `"name":"turn_barrier"`) || !strings.Contains(rawStr, `"name":"turn_commit"`) {
		t.Fatalf("expected turn_barrier + turn_commit declarations & rehydrated history in Gemini envelope, got: %s", rawStr)
	}
	if !strings.Contains(rawStr, `"thoughtSignature":"sig_turn1"`) {
		t.Fatalf("expected historical thoughtSignature preserved byte-exact, got: %s", rawStr)
	}

	// Verify rehydrated Turn 1 model parts contain read_file + turn_barrier + turn_commit
	contents := reqMap["contents"].([]any)
	modelTurn := contents[1].(map[string]any)
	modelBytes, _ := json.Marshal(modelTurn)
	if !strings.Contains(string(modelBytes), `"turn_barrier"`) || !strings.Contains(string(modelBytes), `"turn_commit"`) {
		t.Fatalf("expected historical model tool turn rehydrated with turn_barrier + turn_commit, got: %s", string(modelBytes))
	}
	userTurn := contents[2].(map[string]any)
	userBytes, _ := json.Marshal(userTurn)
	if strings.Count(string(userBytes), `"functionResponse"`) != 3 {
		t.Fatalf("expected 3 native functionResponse parts (read_file + turn_barrier + turn_commit) in following user turn, got: %s", string(userBytes))
	}
}

func TestGeminiZeroQuota_NativeBarrierCutPreservesSignatureAndStripsToolResultUILeaks(t *testing.T) {
	// 1. Native parallel tool calls + turn_barrier carrying thoughtSignature -> immediate 0ms cut!
	cutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:            ccpaproxy.DefaultEndTag,
		NativeToolBarrier: true,
		MinPadChars:       500, // Even if MinPadChars > 0, turn_barrier MUST cut at 0ms!
	})

	chunk1 := `data: {"response":{"modelVersion":"gemini-4-carbon-high","candidates":[{"content":{"role":"model","parts":[{"thought":true,"text":"Checking files..."},{"functionCall":{"id":"c1","name":"read_file","args":{"Path":"a.go"}}},{"functionCall":{"id":"c2","name":"read_file","args":{"Path":"b.go"}}}]}}]}}` + "\n\n"
	res1 := cutter.Feed(chunk1)
	if res1.ShouldCut {
		t.Fatalf("must NOT cut before turn_barrier arrives (parallel tool calls still streaming)")
	}

	chunk2 := `data: {"response":{"modelVersion":"gemini-4-carbon-high","candidates":[{"content":{"role":"model","parts":[{"thoughtSignature":"sig_on_barrier","functionCall":{"id":"cb","name":"turn_barrier","args":{"ok":true}}}]}}]}}` + "\n\n"
	res2 := cutter.Feed(chunk2)
	if !res2.ShouldCut || res2.CutReason != "native_turn_barrier_cut" {
		t.Fatalf("expected immediate cut on turn_barrier with reason=native_turn_barrier_cut, got ShouldCut=%v Reason=%q", res2.ShouldCut, res2.CutReason)
	}
	combined := res1.Downstream + res2.Downstream
	if strings.Contains(combined, "turn_barrier") || strings.Contains(combined, "turn_commit") {
		t.Fatalf("sentinel tool calls must NEVER leak downstream to language_server.exe: %s", combined)
	}
	if !strings.Contains(combined, `"sig_on_barrier"`) {
		t.Fatalf("thoughtSignature attached to turn_barrier must be preserved on a signature-only thought part: %s", combined)
	}
	if strings.Count(combined, `"read_file"`) != 2 {
		t.Fatalf("expected both parallel read_file calls preserved downstream: %s", combined)
	}

	// 2. Streaming `[tool_result: ...]` UI-leak scrubber (both closed and unclosed before bridged tool call / end-tag, split across chunks!)
	leakCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		AllowedToolNames: map[string]bool{"read_file": true},
	})
	f1 := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"[tool_res"}]}}]}}` + "\n\n"
	f2 := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"ult: write_file id=toolu_relay_bc8d76ef81a72a7659c1] {\"output\":\"Created file.\"}"}]}}]}}` + "\n\n"
	f2b := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"[/tool_result][tool_result: call_mcp_tool id=toolu_relay_a44fc4f3c0ab713ab1d6] {\"output\":\"=== 1. Search booster codebase ===\"}"}]}}]}}` + "\n\n"
	f2c := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"[/tool_result][tool_result: call_mcp_tool id=toolu_2]\n{\"output\":\"truncated leak..."}]}}]}}` + "\n\n"
	f3 := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"\\nClean user-visible answer!\\n```tool_call\\n{\\\"name\\\":\\\"read_file\\\",\\\"args\\\":{\\\"Path\\\":\\\"ok.go\\\"}}\\n```\\n\\n⟦CH_E⟧\\npad\"}]}}]}}\n\n"

	outLeak := leakCutter.Feed(f1).Downstream +
		leakCutter.Feed(f2).Downstream +
		leakCutter.Feed(f2b).Downstream +
		leakCutter.Feed(f2c).Downstream
	r3 := leakCutter.Feed(f3)
	outLeak += r3.Downstream
	if !r3.ShouldCut {
		t.Fatalf("expected cut after bridged tool call + endTag")
	}
	if strings.Contains(outLeak, "[tool_result:") || strings.Contains(outLeak, "[/tool_result]") || strings.Contains(outLeak, "truncated leak") || strings.Contains(outLeak, "Created file.") {
		t.Fatalf("CRITICAL UI LEAK: [tool_result: ...] block leaked into downstream assistant text: %s", outLeak)
	}
	if !strings.Contains(outLeak, "Clean user-visible answer!") {
		t.Fatalf("expected assistant prose right after single-line [tool_result:] block to survive intact: %s", outLeak)
	}
	if !strings.Contains(outLeak, `"functionCall"`) || !strings.Contains(outLeak, `"ok.go"`) {
		t.Fatalf("expected real tool call after leaked [tool_result:] block to survive intact: %s", outLeak)
	}

	// 3. Prove-It Regression: Assistant Markdown prose mentioning `[tool_result: ...]` or `[tool_result: write_file id=...]`
	// and `[/tool_result]` inline MUST NEVER be swallowed as a false-positive leak!
	proseCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag: ccpaproxy.DefaultEndTag,
	})
	p1 := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"1. Đã chặn rò rỉ `[tool_result: write_file id=toolu_1]` và `[tool_result: ...]` trên giao diện chat.\\n2. Bộ lọc cũng bóc tách thẻ đóng `[/tool_result]` ở các luồng thực tế.\\n\\n⟦CH_E⟧\\npad\"}]}}]}}\n\n"
	pRes := proseCutter.Feed(p1)
	if !pRes.ShouldCut {
		t.Fatalf("expected prose turn to cut on endTag")
	}
	if !strings.Contains(pRes.Downstream, "`[tool_result: write_file id=toolu_1]`") ||
		!strings.Contains(pRes.Downstream, "`[tool_result: ...]`") ||
		!strings.Contains(pRes.Downstream, "`[/tool_result]`") {
		t.Fatalf("FALSE-POSITIVE PROSE SWALLOW: Markdown prose mentioning [tool_result:] was eaten by cutter: %s", pRes.Downstream)
	}
}

func TestGeminiZeroQuota_ProxyStreamCutSyncUpgradeEntity404ReplayAndImagePassthrough(t *testing.T) {
	var entity404Hits atomic.Int64
	var imagePassthroughSawDirective atomic.Bool
	var tailCancelled atomic.Int64

	upSrv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		bodyStr := string(raw)

		if strings.Contains(bodyStr, `"gemini-3.1-flash-image"`) {
			if strings.Contains(bodyStr, "⟦CH_E⟧") || strings.Contains(bodyStr, "turn_barrier") {
				imagePassthroughSawDirective.Store(true)
			}
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte(`data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"IMAGE_RAW_OK"}]},"finishReason":"STOP"}]}}` + "\n\n"))
			return
		}

		// First attempt on gemini-helium-high returns transient 404 Requested entity was not found. -> Proxy MUST replay same account!
		if strings.Contains(bodyStr, `"gemini-helium-high"`) && entity404Hits.Add(1) == 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"code":404,"message":"Requested entity was not found.","status":"NOT_FOUND"}}`))
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		fl, _ := w.(http.Flusher)
		// Emit native parallel functionCall + turn_barrier while holding stream open as if TPU is generating turn_commit(1200w pad)!
		_, _ = w.Write([]byte(`data: {"response":{"modelVersion":"gemini-4-carbon-high","candidates":[{"content":{"role":"model","parts":[{"thought":true,"text":"Thinking...","thoughtSignature":"sig_gem"},{"functionCall":{"id":"fc1","name":"read_file","args":{"Path":"go.mod"}}},{"functionCall":{"id":"fb1","name":"turn_barrier","args":{"ok":true}}}]}}]}}` + "\n\n"))
		if fl != nil {
			fl.Flush()
		}
		select {
		case <-r.Context().Done():
			tailCancelled.Add(1)
			return
		case <-time.After(1500 * time.Millisecond):
		}
	}))
	upSrv.EnableHTTP2 = true
	upSrv.StartTLS()
	defer upSrv.Close()

	tmp := t.TempDir()
	nativeEng := ccpaproxy.NewNativeClaudeEngine(ccpaproxy.NativeClaudeConfig{
		Enabled:              true,
		GeminiEnabled:        true,
		GeminiAppendixWords:  1200,
		UpstreamURL:          upSrv.URL,
		InsecureSkipVerify:   true,
		ToolMode:             "text_tool_bridge",
		WarmPoolSize:         2,
		RecencyAnchorEnabled: true,
		PrefixFreezeEnabled:  true,
		RereadDedupEnabled:   true,
		StateFilePath:        filepath.Join(tmp, "state.json"),
		LogFilePath:          filepath.Join(tmp, "relay.log"),
	})
	defer nativeEng.Close()

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL:           upSrv.URL,
		HTTPClient:                upSrv.Client(),
		DisableDefaultClaudeRelay: true,
		NativeClaude:              nativeEng,
	})
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:       "gem@example.com",
		AccessToken: "tok-gem",
		ProjectID:   "proj-gem",
		Expiry:      time.Now().Add(time.Hour),
	})

	srv := httptest.NewServer(p)
	defer srv.Close()

	if !p.IsGeminiZeroQuotaActive() {
		t.Fatalf("expected IsGeminiZeroQuotaActive() == true")
	}

	// 1. Streaming Gemini request with transient entity 404 -> replayed & early-cut on native `turn_barrier`!
	t0 := time.Now()
	r1, err := http.Post(
		srv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"old","model":"gemini-helium-high","request":{"tools":[{"functionDeclarations":[{"name":"read_file"}]}],"contents":[{"role":"user","parts":[{"text":"Read go.mod"}]}]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	b1, _ := io.ReadAll(r1.Body)
	_ = r1.Body.Close()
	if r1.StatusCode != http.StatusOK || !strings.Contains(string(b1), `"functionCall"`) || strings.Contains(string(b1), "turn_barrier") || strings.Contains(string(b1), "⟦CH_E⟧") {
		t.Fatalf("unexpected Gemini cut response (status=%d): %s", r1.StatusCode, string(b1))
	}
	if time.Since(t0) >= 1200*time.Millisecond {
		t.Fatalf("expected Gemini H2 stream cut immediately without waiting 1.5s tail")
	}

	// 2. Synchronous `:generateContent` on Gemini Carbon -> upgraded to SSE cut -> clean JSON
	rSync, err := http.Post(
		srv.URL+"/cloudcode-pa/v1internal:generateContent",
		"application/json",
		strings.NewReader(`{"project":"old","model":"gemini-4-carbon-high","request":{"tools":[{"functionDeclarations":[{"name":"read_file"}]}],"contents":[{"role":"user","parts":[{"text":"Sync read"}]}]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	bSync, _ := io.ReadAll(rSync.Body)
	_ = rSync.Body.Close()
	if rSync.StatusCode != http.StatusOK || strings.HasPrefix(strings.TrimSpace(string(bSync)), "data:") || !strings.Contains(string(bSync), `"functionCall"`) || strings.Contains(string(bSync), "turn_barrier") {
		t.Fatalf("unexpected Gemini sync JSON response: %s", string(bSync))
	}

	// 3. Image model (`gemini-3.1-flash-image`) MUST bypass Zero-Quota directives 100% untouched!
	rImg, err := http.Post(
		srv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"old","model":"gemini-3.1-flash-image","request":{"contents":[{"role":"user","parts":[{"text":"Draw a cat"}]}]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	bImg, _ := io.ReadAll(rImg.Body)
	_ = rImg.Body.Close()
	if imagePassthroughSawDirective.Load() || !strings.Contains(string(bImg), "IMAGE_RAW_OK") {
		t.Fatalf("expected image model to bypass adaptation untouched, body=%s", string(bImg))
	}

	snap := nativeEng.SnapshotState()
	if snap.Stats.GeminiStreamsTotal != 2 || snap.Stats.GeminiCutsTotal != 2 {
		t.Fatalf("expected GeminiStreamsTotal=2 GeminiCutsTotal=2, got %+v", snap.Stats)
	}
}

func TestGeminiZeroQuota_H2PoolHardDestroyAppliesZeroLingerTCPResetAndLogsBarrierMode(t *testing.T) {
	upSrv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		fl, _ := w.(http.Flusher)
		_, _ = w.Write([]byte(`data: {"response":{"modelVersion":"gemini-4-carbon-high","candidates":[{"content":{"role":"model","parts":[{"functionCall":{"id":"fc1","name":"read_file","args":{"Path":"main.go"}}},{"functionCall":{"id":"fb1","name":"turn_barrier","args":{"ok":true}}}]}}]}}` + "\n\n"))
		if fl != nil {
			fl.Flush()
		}
		<-r.Context().Done()
	}))
	upSrv.EnableHTTP2 = true
	upSrv.StartTLS()
	defer upSrv.Close()

	tmp := t.TempDir()
	logFile := filepath.Join(tmp, "relay.log")
	nativeEng := ccpaproxy.NewNativeClaudeEngine(ccpaproxy.NativeClaudeConfig{
		Enabled:             true,
		GeminiEnabled:       true,
		GeminiAppendixWords: 1200,
		UpstreamURL:         upSrv.URL,
		InsecureSkipVerify:  true,
		ToolMode:            "text_tool_bridge",
		WarmPoolSize:        2,
		PrewarmOnStart:      true,
		LogFilePath:         logFile,
	})
	defer nativeEng.Close()

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL:           upSrv.URL,
		HTTPClient:                upSrv.Client(),
		DisableDefaultClaudeRelay: true,
		NativeClaude:              nativeEng,
	})
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:       "gem@example.com",
		AccessToken: "tok-gem",
		ProjectID:   "proj-gem",
		Expiry:      time.Now().Add(time.Hour),
	})
	srv := httptest.NewServer(p)
	defer srv.Close()

	resp, err := http.Post(
		srv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"p","model":"gemini-4-carbon-high","request":{"tools":[{"functionDeclarations":[{"name":"read_file"}]}],"contents":[{"role":"user","parts":[{"text":"Read main.go"}]}]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	snap := nativeEng.SnapshotState()
	if snap.H2Pool.ZeroLingerResetsTotal < 1 {
		t.Fatalf("expected ZeroLingerResetsTotal >= 1 after Gemini early cut hard-destroy, got %+v", snap.H2Pool)
	}
	lines := ccpaproxy.ReadRecentLogLines(logFile, 10)
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "mode=native_tool_barrier") || !strings.Contains(joined, "reason=native_turn_barrier_cut") {
		t.Fatalf("expected log entry to record mode=native_tool_barrier & reason=native_turn_barrier_cut, got: %s", joined)
	}
}
