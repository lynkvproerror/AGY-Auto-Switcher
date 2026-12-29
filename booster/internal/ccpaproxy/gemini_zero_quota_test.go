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

	// Adapt a Gemini Carbon request with tools: MUST NOT inject Claude-only `cacheControl` or `sessionId`,
	// MUST raise maxOutputTokens >= 32768, and MUST use 1200-word pad directive!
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
			},
		},
	}

	res := ccpaproxy.AdaptCCPARequest(env, ccpaproxy.AdaptOptions{
		AllowGemini:          true,
		GeminiAppendixWords:  1200,
		ToolMode:             "text_tool_bridge",
		RecencyAnchorEnabled: true,
	})
	if !res.Adapted || !res.BridgedTools || !res.RecencyAnchored || !res.HeadroomAdjusted {
		t.Fatalf("expected Gemini envelope adapted with bridged tools & headroom, got %+v", res)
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
	if !strings.Contains(string(rawBytes), "1200-word") {
		t.Fatalf("expected 1200-word pad directive for fast Gemini TPU stream, got: %s", string(rawBytes))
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
			if strings.Contains(bodyStr, "⟦CH_E⟧") || strings.Contains(bodyStr, "Available workspace actions:") {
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
		_, _ = w.Write([]byte("data: {\"response\":{\"modelVersion\":\"gemini-4-carbon-high\",\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"thought\":true,\"text\":\"Thinking...\"},{\"text\":\"```tool_call\\n{\\\"name\\\":\\\"read_file\\\",\\\"args\\\":{\\\"Path\\\":\\\"go.mod\\\"}}\\n```\\n\\n⟦CH_E⟧\\nLong 1200-word pad...\"}]}}]}}\n\n"))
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

	// 1. Streaming Gemini request with transient entity 404 -> replayed & early-cut with synthesized functionCall!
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
	if r1.StatusCode != http.StatusOK || !strings.Contains(string(b1), `"functionCall"`) || strings.Contains(string(b1), "⟦CH_E⟧") {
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
	if rSync.StatusCode != http.StatusOK || strings.HasPrefix(strings.TrimSpace(string(bSync)), "data:") || !strings.Contains(string(bSync), `"functionCall"`) {
		t.Fatalf("unexpected Gemini sync JSON response: %s", string(bSync))
	}

	// 3. Image model (`gemini-3.1-flash-image`) MUST bypass Zero-Quota text directives 100% untouched!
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
		t.Fatalf("expected image model to bypass text-cut adaptation untouched, body=%s", string(bImg))
	}

	snap := nativeEng.SnapshotState()
	if snap.Stats.GeminiStreamsTotal != 2 || snap.Stats.GeminiCutsTotal != 2 {
		t.Fatalf("expected GeminiStreamsTotal=2 GeminiCutsTotal=2, got %+v", snap.Stats)
	}
}
