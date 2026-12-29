package ccpaproxy_test

import (
	"context"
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

func TestClaudeCutEngine_SplitTagsBridgedToolsTurnCommitAndSyncAggregation(t *testing.T) {
	// 1. Streaming cut across split UTF-8 `⟦CH_E⟧` + fenced tool call synthesis
	idx := ccpaproxy.BuildToolSchemaIndex([]map[string]any{
		{
			"name": "read_file",
			"parameters": map[string]any{
				"type": "OBJECT",
				"properties": map[string]any{
					"Path":      map[string]any{"type": "STRING"},
					"StartLine": map[string]any{"type": "INTEGER"},
				},
				"required": []any{"Path"},
			},
		},
	})
	eng := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		MinPadChars:      0,
		BridgedTools:     true,
		AllowedToolNames: map[string]bool{"read_file": true},
		ToolSchemaIndex:  idx,
	})

	frames := []string{
		`data: {"response":{"modelVersion":"claude-sonnet-4-6","responseId":"r1","candidates":[{"content":{"role":"model","parts":[{"thought":true,"text":"Thinking..."}]}}]}}` + "\n\n",
		`data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"thought":true,"thoughtSignature":"SIG_STREAM_1=="}]}}]}}` + "\n\n",
		"data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"Checking file:\\n```tool_call\\n{\\\"name\\\":\\\"read_file\\\",\\\"args\\\":{\\\"file_path\\\":\\\"main.go\\\",\\\"start_line\\\":\\\"5\\\"}}\\n```\\n\\n⟦CH_\"}]}}]}}\n\n",
		`data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"E⟧\nGlossary padding words that must be stripped completely..."}]}}]}}` + "\n\n",
	}

	var combinedDownstream strings.Builder
	cutHappened := false
	for _, fr := range frames {
		res := eng.Feed(fr)
		combinedDownstream.WriteString(res.Downstream)
		if res.ShouldCut {
			cutHappened = true
			break
		}
	}
	if !cutHappened || !eng.CutTriggered || eng.SynthesizedToolCalls != 1 {
		t.Fatalf("expected immediate cut after bridged tool call + split ⟦CH_E⟧, got cut=%v synth=%d reason=%s",
			cutHappened, eng.SynthesizedToolCalls, eng.CutReason)
	}
	outSSE := combinedDownstream.String()
	if strings.Contains(outSSE, "⟦CH_E⟧") || strings.Contains(outSSE, "Glossary padding") {
		t.Fatalf("expected cut marker and glossary stripped from downstream SSE, got: %s", outSSE)
	}
	if !strings.Contains(outSSE, `"functionCall"`) || !strings.Contains(outSSE, `"Path":"main.go"`) || !strings.Contains(outSSE, `"finishReason":"STOP"`) {
		t.Fatalf("expected synthesized functionCall and synthetic STOP frame, got: %s", outSSE)
	}

	// 2. Aggregating SSE transcript into synchronous `:generateContent` JSON response MUST preserve thoughtSignature!
	agg := ccpaproxy.AggregateSSETranscriptToJSONResponse(outSSE, "claude-sonnet-4-6")
	aggBytes, err := json.Marshal(agg)
	if err != nil {
		t.Fatal(err)
	}
	aggStr := string(aggBytes)
	if !strings.Contains(aggStr, `"SIG_STREAM_1=="`) || !strings.Contains(aggStr, `"Thinking..."`) || !strings.Contains(aggStr, `"functionCall"`) {
		t.Fatalf("expected aggregated sync JSON to preserve merged thought + thoughtSignature + functionCall, got: %s", aggStr)
	}

	// 3. Fuzzy standalone end tag `[[CH_E]]` and native `turn_commit` cut
	engFuzzy := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{MinPadChars: 0})
	fRes := engFuzzy.Feed("data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"Hello world\\n[[CH_E]]\\npad\"}]}}]}}\n\n")
	if !fRes.ShouldCut || !strings.Contains(engFuzzy.CutReason, "fuzzy") || strings.Contains(fRes.Downstream, "[[CH_E]]") {
		t.Fatalf("expected fuzzy [[CH_E]] cut, got shouldCut=%v reason=%s out=%s", fRes.ShouldCut, engFuzzy.CutReason, fRes.Downstream)
	}

	engNative := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{NativeToolPad: true})
	nRes := engNative.Feed(`data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"id":"1","name":"read_file","args":{"Path":"a.go"}}},{"functionCall":{"id":"2","name":"turn_commit","args":{"pad":"long glossary"}}}]}}]}}` + "\n\n")
	if !nRes.ShouldCut || engNative.CutReason != "native_turn_commit_cut" || strings.Contains(nRes.Downstream, "turn_commit") {
		t.Fatalf("expected native turn_commit cut & strip, got shouldCut=%v reason=%s out=%s", nRes.ShouldCut, engNative.CutReason, nRes.Downstream)
	}
}

func TestNativeClaudeProxy_E2ECutSyncUpgradeFailover429AndSafetyLoopShield(t *testing.T) {
	var upstreamHits atomic.Int64
	var tailCancelledEarly atomic.Int64
	var safetyModeTrigger atomic.Bool

	upSrv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit := upstreamHits.Add(1)
		raw, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()

		// Simulate 429 on acc-dead so Proxy pre-stream failover switches to acc-live BEFORE streaming!
		if r.Header.Get("Authorization") == "Bearer tok-dead" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":429,"message":"Resource exhausted"}}`))
			return
		}

		bodyStr := string(raw)
		if safetyModeTrigger.Load() {
			// If request still has text_tool_bridge directive ("Available workspace actions:"), return empty SAFETY on first attempt;
			// or if always-safety test, return empty SAFETY on all attempts to test 2-layer shield.
			if strings.Contains(bodyStr, "ALWAYS_UPSTREAM_SAFETY") || strings.Contains(bodyStr, "Available workspace actions:") {
				w.Header().Set("Content-Type", "text/event-stream")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`data: {"response":{"candidates":[{"content":{"role":"model","parts":[]},"finishReason":"SAFETY"}],"usageMetadata":{"promptTokenCount":120,"cachedContentTokenCount":100}}}` + "\n\n"))
				return
			}
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		fl, _ := w.(http.Flusher)

		_, _ = w.Write([]byte(`data: {"response":{"modelVersion":"claude-opus-4-6-thinking","candidates":[{"content":{"role":"model","parts":[{"thought":true,"text":"Deep thought"},{"thought":true,"thoughtSignature":"SIG_E2E_99=="},{"text":"Answer ready.\n\n⟦CH_E⟧\nPadding start..."}]}}],"usageMetadata":{"promptTokenCount":1000,"cachedContentTokenCount":950,"candidatesTokenCount":25}}}` + "\n\n"))
		if fl != nil {
			fl.Flush()
		}

		// Hold stream open trying to stream slow padding; early cut MUST cancel request context immediately!
		select {
		case <-r.Context().Done():
			tailCancelledEarly.Add(1)
			return
		case <-time.After(1500 * time.Millisecond):
			_, _ = w.Write([]byte(`data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"late uncancelled tail"}]},"finishReason":"STOP"}]}}` + "\n\n"))
			_ = hit
		}
	}))
	upSrv.EnableHTTP2 = true
	upSrv.StartTLS()
	defer upSrv.Close()

	tmpDir := t.TempDir()
	nativeEng := ccpaproxy.NewNativeClaudeEngine(ccpaproxy.NativeClaudeConfig{
		Enabled:                 true,
		UpstreamURL:             upSrv.URL,
		InsecureSkipVerify:      true,
		WarmPoolSize:            2,
		ToolMode:                "text_tool_bridge",
		MinPadChars:             0,
		AppendixWords:           350,
		SanitizeSystemForClaude: true,
		SafetyLoopShieldEnabled: true,
		RecencyAnchorEnabled:    true,
		PrefixFreezeEnabled:     true,
		RereadDedupEnabled:      true,
		StateFilePath:           filepath.Join(tmpDir, "claude_relay_state.json"),
		LogFilePath:             filepath.Join(tmpDir, "claude_relay.log"),
		NonCutDiagPath:          filepath.Join(tmpDir, "last_noncut_diag.json"),
		SafetyDiagPath:          filepath.Join(tmpDir, "last_safety_diag.json"),
	})
	defer nativeEng.Close()

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL:           upSrv.URL,
		HTTPClient:                upSrv.Client(),
		DisableDefaultClaudeRelay: true,
		NativeClaude:              nativeEng,
		FailoverAccount: func(_ context.Context, failedEmail string, statusCode int, _ string) (ccpaproxy.TargetAccount, bool) {
			if failedEmail == "dead@example.com" && statusCode == http.StatusTooManyRequests {
				return ccpaproxy.TargetAccount{
					Email:       "live@example.com",
					AccessToken: "tok-live",
					ProjectID:   "proj-live",
					Expiry:      time.Now().Add(time.Hour),
				}, true
			}
			return ccpaproxy.TargetAccount{}, false
		},
	})
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:       "dead@example.com",
		AccessToken: "tok-dead",
		ProjectID:   "proj-dead",
		Expiry:      time.Now().Add(time.Hour),
	})

	proxySrv := httptest.NewServer(p)
	defer proxySrv.Close()

	if !p.IsClaudeRelayActive() {
		t.Fatalf("expected IsClaudeRelayActive() == true when NativeClaudeEngine is enabled")
	}
	if ep := p.ProbeActiveClaudeRelayEndpoint(); ep != "" {
		t.Fatalf("expected ProbeActiveClaudeRelayEndpoint() == \"\" (no external HTTP relay process) so Detach restores Google cleanly, got %q", ep)
	}

	// 1. Streaming request: dead@example.com 429 -> transparent failover to live@example.com -> 0% early cut in <500ms!
	t0 := time.Now()
	resp1, err := http.Post(
		proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"old","model":"claude-opus-4-6-thinking","request":{"contents":[{"role":"user","parts":[{"text":"Hi"}]}]}}`),
	)
	if err != nil {
		t.Fatalf("stream request failed: %v", err)
	}
	body1Bytes, _ := io.ReadAll(resp1.Body)
	_ = resp1.Body.Close()
	elapsed1 := time.Since(t0)
	body1 := string(body1Bytes)
	if resp1.StatusCode != http.StatusOK || !strings.Contains(body1, "Answer ready.") || strings.Contains(body1, "⟦CH_E⟧") || strings.Contains(body1, "late uncancelled tail") {
		t.Fatalf("unexpected streaming cut output (status=%d): %s", resp1.StatusCode, body1)
	}
	if elapsed1 >= 1200*time.Millisecond {
		t.Fatalf("expected early H2 RST_STREAM cut without waiting 1.5s upstream tail, took %v", elapsed1)
	}

	// Wait briefly for server handler goroutine to observe r.Context().Done() from H2 RST_STREAM(CANCEL)
	deadline := time.Now().Add(500 * time.Millisecond)
	for tailCancelledEarly.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if tailCancelledEarly.Load() == 0 {
		t.Fatalf("expected upstream HTTP/2 stream cancelled via RST_STREAM before slow tail finished")
	}

	// 2. Synchronous `:generateContent` request -> automatically upgraded to SSE early-cut -> returned as clean JSON with thoughtSignature!
	respSync, err := http.Post(
		proxySrv.URL+"/cloudcode-pa/v1internal:generateContent",
		"application/json",
		strings.NewReader(`{"project":"old","model":"claude-opus-4-6-thinking","request":{"contents":[{"role":"user","parts":[{"text":"Sync call"}]}]}}`),
	)
	if err != nil {
		t.Fatalf("sync generateContent failed: %v", err)
	}
	syncBytes, _ := io.ReadAll(respSync.Body)
	_ = respSync.Body.Close()
	syncStr := string(syncBytes)
	if respSync.StatusCode != http.StatusOK || strings.HasPrefix(strings.TrimSpace(syncStr), "data:") {
		t.Fatalf("expected JSON response (not raw SSE) for :generateContent, got status=%d body=%s", respSync.StatusCode, syncStr)
	}
	if !strings.Contains(syncStr, `"SIG_E2E_99=="`) || !strings.Contains(syncStr, `"Answer ready."`) {
		t.Fatalf("expected sync JSON response to contain thoughtSignature and cut text, got: %s", syncStr)
	}

	// 3. Empty SAFETY auto-fallback (text_tool_bridge -> raw_passthrough) & 2-layer 0-token SAFETY Loop Shield
	safetyModeTrigger.Store(true)
	respFallback, err := http.Post(
		proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"old","model":"claude-sonnet-4-6","request":{"sessionId":"111","tools":[{"functionDeclarations":[{"name":"read_file"}]}],"contents":[{"role":"user","parts":[{"text":"Fallback test"}]}]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	fbBody, _ := io.ReadAll(respFallback.Body)
	_ = respFallback.Body.Close()
	if !strings.Contains(string(fbBody), "Answer ready.") {
		t.Fatalf("expected pre-commit SAFETY in text_tool_bridge to auto-fallback to raw_passthrough seamlessly, got: %s", string(fbBody))
	}

	// Always-upstream-safety duplicate retry -> second identical turn MUST be shielded locally with 0 upstream hits!
	safetyPayload := `{"project":"old","model":"claude-sonnet-4-6","request":{"sessionId":"222","contents":[{"role":"user","parts":[{"text":"<USER_REQUEST>ALWAYS_UPSTREAM_SAFETY</USER_REQUEST>"}]}]}}`
	rS1, _ := http.Post(proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json", strings.NewReader(safetyPayload))
	_, _ = io.ReadAll(rS1.Body)
	_ = rS1.Body.Close()
	hitsBeforeRetry := upstreamHits.Load()

	rS2, _ := http.Post(proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json", strings.NewReader(safetyPayload))
	s2Bytes, _ := io.ReadAll(rS2.Body)
	_ = rS2.Body.Close()
	if upstreamHits.Load() != hitsBeforeRetry || !strings.Contains(string(s2Bytes), `"SAFETY"`) {
		t.Fatalf("expected duplicate SAFETY retry shielded locally with 0 upstream hits (before=%d after=%d), body=%s",
			hitsBeforeRetry, upstreamHits.Load(), string(s2Bytes))
	}

	snap := nativeEng.SnapshotState()
	if snap.Stats.ClaudeCutsTotal < 2 || snap.Stats.ClaudeSyncUpgradedTotal < 1 || snap.Stats.ClaudeSafetyFallbacksTotal < 1 || snap.Stats.ClaudeSafetyLoopShieldedTotal < 1 {
		t.Fatalf("unexpected NativeClaudeEngine telemetry snapshot: %+v", snap.Stats)
	}
}
