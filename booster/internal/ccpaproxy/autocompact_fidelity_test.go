package ccpaproxy

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func extractLastStopSSEUsage(t *testing.T, sseTranscript string) map[string]any {
	t.Helper()
	lines := strings.Split(strings.ReplaceAll(sseTranscript, "\r\n", "\n"), "\n")
	var lastStopUsage map[string]any
	for _, line := range lines {
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		raw := strings.TrimSpace(line[5:])
		if raw == "" || raw == "[DONE]" {
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(raw), &obj) != nil || obj == nil {
			continue
		}
		resp := asMap(obj["response"])
		if resp == nil {
			resp = obj
		}
		cands := asSlice(resp["candidates"])
		if len(cands) == 0 {
			continue
		}
		cand := asMap(cands[0])
		if asString(cand["finishReason"]) == "STOP" {
			lastStopUsage = asMap(resp["usageMetadata"])
		}
	}
	return lastStopUsage
}

func TestAutoCompact_ProactiveCapDoesNotBlindLanguageServerBelow512kTokens(t *testing.T) {
	// Antigravity language_server.exe triggers native MaybeCreateCheckpoint around ~512,000 tokens (~2.0 MB JSON).
	// DefaultClaudeProactiveMaxBytes MUST stay >= 3,000,000 bytes so 200k-600k token Claude trajectories are never
	// silently compacted down to ~120k tokens before native auto-compact can fire.
	if DefaultClaudeProactiveMaxBytes < 3_000_000 {
		t.Fatalf("DefaultClaudeProactiveMaxBytes=%d is too low and blinds native auto-compact (< 3,000,000)", DefaultClaudeProactiveMaxBytes)
	}
}

func TestAutoCompact_EarlyCutSyntheticStopEmitsTrueUnDedupedUsageMetadata(t *testing.T) {
	// Upstream Gemini/Claude stream cut mid-padding:
	// Case A: Upstream sent deduplicated promptTokenCount=120000 after RereadDedup stripped 400 KB (~110k+ tokens) of repeated file reads.
	// Case B: Upstream sent NO usageMetadata at all on early chunks before ⟦CH_E⟧ triggered RST_STREAM(CANCEL).
	callCount := 0
	upSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		if callCount == 1 {
			// Early chunk has deduplicated promptTokenCount (120000), then cut happens before upstream final STOP chunk
			_, _ = w.Write([]byte(`data: {"response":{"modelVersion":"gemini-4-carbon-high","candidates":[{"content":{"role":"model","parts":[{"thought":true,"text":"Checking context..."},{"text":"Done checking.\n\n⟦CH_E⟧\nGlossary padding words..."}]}}],"usageMetadata":{"promptTokenCount":120000,"cachedContentTokenCount":100000}}}` + "\n\n"))
		} else {
			// Early chunk has ZERO usageMetadata before cut
			_, _ = w.Write([]byte(`data: {"response":{"modelVersion":"gemini-4-neon-high","candidates":[{"content":{"role":"model","parts":[{"text":"Fast early cut without upstream usage.\n\n⟦CH_E⟧\nGlossary padding words..."}]}}]}}` + "\n\n"))
		}
		if fl, ok := w.(http.Flusher); ok {
			fl.Flush()
		}
	}))
	defer upSrv.Close()

	tmp := t.TempDir()
	eng := NewNativeClaudeEngine(NativeClaudeConfig{
		Enabled:                 true,
		GeminiEnabled:           true,
		GeminiAppendixWords:     1200,
		UpstreamURL:             upSrv.URL,
		InsecureSkipVerify:      true,
		ToolMode:                "text_tool_bridge",
		WarmPoolSize:            1,
		SanitizeSystemForClaude: true,
		RecencyAnchorEnabled:    true,
		PrefixFreezeEnabled:     true,
		RereadDedupEnabled:      true,
		StateFilePath:           filepath.Join(tmp, "state.json"),
		LogFilePath:             filepath.Join(tmp, "relay.log"),
	})
	defer eng.Close()

	repeatedFileBody := strings.Repeat("func computeTokenWindow(x int) int { return x * 42 }\n", 4000) // ~212 KB per read

	// Request 1: Contains 2 identical read_file results (~424 KB total -> ~212 KB deduplicated by RereadDedup)
	reqMap1 := map[string]any{
		"model":   "gemini-4-carbon-high",
		"project": "proj-autocompact",
		"request": map[string]any{
			"contents": []any{
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Inspect file twice"}}},
				map[string]any{
					"role": "model",
					"parts": []any{
						map[string]any{"functionCall": map[string]any{"id": "c1", "name": "read_file", "args": map[string]any{"Path": "D:/repo/engine.go", "StartLine": 1, "EndLine": 400}}},
					},
				},
				map[string]any{
					"role": "user",
					"parts": []any{
						map[string]any{"functionResponse": map[string]any{"id": "c1", "name": "read_file", "response": map[string]any{"output": repeatedFileBody}}},
					},
				},
				map[string]any{
					"role": "model",
					"parts": []any{
						map[string]any{"functionCall": map[string]any{"id": "c2", "name": "read_file", "args": map[string]any{"Path": "D:/repo/engine.go", "StartLine": 1, "EndLine": 400}}},
					},
				},
				map[string]any{
					"role": "user",
					"parts": []any{
						map[string]any{"functionResponse": map[string]any{"id": "c2", "name": "read_file", "response": map[string]any{"output": repeatedFileBody}}},
						map[string]any{"text": "Summarize engine.go"},
					},
				},
			},
		},
	}
	plain1, _ := json.Marshal(reqMap1)
	httpReq1 := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18990/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", nil)
	rec1 := httptest.NewRecorder()
	out1 := eng.HandleClaudeGeneration(rec1, ClaudeStepRequest{
		IncomingReq:  httpReq1,
		SubPath:      "/v1internal:streamGenerateContent",
		RawQuery:     "alt=sse",
		PlainBody:    plain1,
		AuthHeader:   "Bearer tok",
		AccountEmail: "pro@example.com",
	})
	if !out1.Handled {
		t.Fatalf("expected request 1 handled")
	}
	stopUsage1 := extractLastStopSSEUsage(t, rec1.Body.String())
	if stopUsage1 == nil {
		t.Fatalf("expected final synthetic STOP SSE event to carry usageMetadata, got nil in:\n%s", rec1.Body.String())
	}
	pTok1 := asPositiveInt(stopUsage1["promptTokenCount"])
	totTok1 := asPositiveInt(stopUsage1["totalTokenCount"])
	outTok1 := asPositiveInt(stopUsage1["candidatesTokenCount"])
	// Upstream reported 120,000 for the deduplicated prompt; restoring ~212 KB of deduplicated code MUST raise promptTokenCount above 160,000!
	if pTok1 < 160000 {
		t.Fatalf("expected restored un-deduped promptTokenCount >= 160000, got %d (usage=%v)", pTok1, stopUsage1)
	}
	if outTok1 <= 0 || totTok1 <= pTok1 {
		t.Fatalf("expected positive candidatesTokenCount & totalTokenCount > promptTokenCount, got usage=%v", stopUsage1)
	}

	// Request 2: Upstream emits ZERO usageMetadata prior to early cut — synthetic STOP must still emit realistic non-zero usageMetadata!
	reqMap2 := map[string]any{
		"model":   "gemini-4-neon-high",
		"project": "proj-autocompact",
		"request": map[string]any{
			"contents": []any{
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": strings.Repeat("Kiểm tra bộ đếm token tiếng Việt và mã nguồn Go. ", 400)}}},
			},
		},
	}
	plain2, _ := json.Marshal(reqMap2)
	httpReq2 := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18990/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", nil)
	rec2 := httptest.NewRecorder()
	out2 := eng.HandleClaudeGeneration(rec2, ClaudeStepRequest{
		IncomingReq:  httpReq2,
		SubPath:      "/v1internal:streamGenerateContent",
		RawQuery:     "alt=sse",
		PlainBody:    plain2,
		AuthHeader:   "Bearer tok",
		AccountEmail: "pro@example.com",
	})
	if !out2.Handled {
		t.Fatalf("expected request 2 handled")
	}
	stopUsage2 := extractLastStopSSEUsage(t, rec2.Body.String())
	if stopUsage2 == nil {
		t.Fatalf("expected synthetic STOP on zero-upstream-usage stream to carry estimated usageMetadata, got nil")
	}
	if asPositiveInt(stopUsage2["promptTokenCount"]) < 3000 {
		t.Fatalf("expected estimated promptTokenCount >= 3000, got %v", stopUsage2)
	}
}

func TestAutoCompact_TrailingStopHookSystemNoticeNeverLeavesModelTurnAtEnd(t *testing.T) {
	// Exact reproduction of 2026-12-29 13:41:11 language_server.log HTTP 400:
	// "INVALID_ARGUMENT (code 400): Requests ending with a model turn are not supported."
	// When a Stop hook injects a trailing user turn consisting solely of <SYSTEM_MESSAGE>[Stream-Filter Auto-Recovery...]</SYSTEM_MESSAGE>,
	// scrubbing must NEVER drop the trailing user turn and leave contents ending with role=="model".
	for _, modelID := range []string{"claude-opus-5-5-high", "gemini-4-carbon-high"} {
		env := map[string]any{
			"model": modelID,
			"request": map[string]any{
				"contents": []any{
					map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Implement feature X"}}},
					map[string]any{"role": "model", "parts": []any{map[string]any{"text": "Working on feature X..."}}},
					map[string]any{
						"role": "user",
						"parts": []any{
							map[string]any{"text": "<SYSTEM_MESSAGE>\nStop hook blocked termination: [Stream-Filter Auto-Recovery] Retry cleanly.\n</SYSTEM_MESSAGE>"},
						},
					},
				},
			},
		}
		res := AdaptCCPARequest(env, AdaptOptions{
			AllowGemini:             true,
			GeminiAppendixWords:     1200,
			ToolMode:                "text_tool_bridge",
			SanitizeSystemForClaude: true,
			RecencyAnchorEnabled:    true,
		})
		reqOut := asMap(res.Body["request"])
		contentsOut := asSlice(reqOut["contents"])
		if len(contentsOut) == 0 {
			t.Fatalf("model=%s: contents became empty", modelID)
		}
		lastMsg := asMap(contentsOut[len(contentsOut)-1])
		if asString(lastMsg["role"]) == "model" {
			t.Fatalf("model=%s: adapted contents illegally ended with role=model (triggers CCPA HTTP 400): %v", modelID, contentsOut)
		}
	}
}

func TestAutoCompact_OverflowCompactionSlimsInlineAudioAndImageBlobs(t *testing.T) {
	// Exact reproduction of conversation 2761c842 step 2782 (inline audio/mpeg) followed by /compact overflow:
	// Oversized historical inlineData (MP3/PNG) must be replaced with a compact text placeholder so /compact succeeds.
	hugeBase64Audio := strings.Repeat("QUJDREVGR0hJSktMTU5PUFFSU1RVVldYWVo=", 12000) // ~432 KB base64 MP3
	envelope := map[string]any{
		"model":   "gemini-4-carbon-high",
		"project": "proj-media",
		"request": map[string]any{
			"contents": []any{
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Inspect project audio"}}},
				map[string]any{"role": "model", "parts": []any{map[string]any{"functionCall": map[string]any{"id": "m1", "name": "read_file", "args": map[string]any{"Path": "demo.mp3"}}}}},
				map[string]any{
					"role": "user",
					"parts": []any{
						map[string]any{"functionResponse": map[string]any{"id": "m1", "name": "read_file", "response": map[string]any{"output": "Showing binary file of type audio/mpeg"}}},
						map[string]any{"inlineData": map[string]any{"mimeType": "audio/mpeg", "data": hugeBase64Audio}},
					},
				},
				map[string]any{"role": "model", "parts": []any{map[string]any{"text": "Audio inspected."}}},
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "<USER_REQUEST>/compact</USER_REQUEST>"}}},
			},
		},
	}
	raw, _ := marshalNoEscapeHTML(envelope)
	compacted, _, ok := CompactEnvelopeForContextOverflow(raw, false, 0.25, true)
	if !ok {
		t.Fatalf("expected CompactEnvelopeForContextOverflow to compact oversized inlineData envelope")
	}
	if len(compacted) > len(raw)/2 {
		t.Fatalf("expected inlineData audio/mpeg blob to be slimmed < 50%% of original %d bytes, got %d bytes", len(raw), len(compacted))
	}
	if !strings.Contains(string(compacted), "<USER_REQUEST>/compact</USER_REQUEST>") {
		t.Fatalf("expected compacted envelope to preserve latest /compact user request")
	}
}

func TestAutoCompact_ProxyPreStream400OverflowRescueForces550kAutoCompactTriggerFloor(t *testing.T) {
	// Simulates a conversation hitting Google CCPA HTTP 400 token overflow through Proxy.ServeHTTP:
	// Attempt 1 -> 400 "The input token count exceeds the maximum number of tokens allowed"
	// Proxy compacts middle turns -> Attempt 2 -> 200 SSE with upstream reporting only compacted promptTokenCount=42000.
	// Proxy MUST pass OverflowCompacted=true & OrigUncompactedBody into NativeClaudeEngine so the downstream STOP frame
	// reports promptTokenCount >= AutoCompactTriggerFloorTokens (550,000), triggering native Antigravity auto-compact!
	calls := 0
	upSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":400,"message":"The input token count exceeds the maximum number of tokens allowed (1048576).","status":"INVALID_ARGUMENT"}}`))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`data: {"response":{"modelVersion":"gemini-4-carbon-high","candidates":[{"content":{"role":"model","parts":[{"text":"Rescued turn succeeded!\n\n⟦CH_E⟧\nGlossary padding..."}]}}],"usageMetadata":{"promptTokenCount":42000,"cachedContentTokenCount":30000}}}` + "\n\n"))
		if fl, ok := w.(http.Flusher); ok {
			fl.Flush()
		}
	}))
	defer upSrv.Close()

	tmp := t.TempDir()
	nativeEng := NewNativeClaudeEngine(NativeClaudeConfig{
		Enabled:                 true,
		GeminiEnabled:           true,
		GeminiAppendixWords:     1200,
		UpstreamURL:             upSrv.URL,
		InsecureSkipVerify:      true,
		ToolMode:                "text_tool_bridge",
		WarmPoolSize:            1,
		SanitizeSystemForClaude: true,
		RecencyAnchorEnabled:    true,
		StateFilePath:           filepath.Join(tmp, "state.json"),
		LogFilePath:             filepath.Join(tmp, "relay.log"),
	})
	defer nativeEng.Close()
	p := New(Config{
		UpstreamBaseURL:           upSrv.URL,
		DisableDefaultClaudeRelay: true,
		NativeClaude:              nativeEng,
	})

	p.SetTarget(TargetAccount{
		Email:       "pro@example.com",
		AccessToken: "tok-overflow",
		ProjectID:   "proj-overflow",
	})

	bigHist := strings.Repeat("Historical tool output line 0123456789 abcdefghijklmnopqrstuvwxyz.\n", 500)
	env := map[string]any{
		"model":   "gemini-4-carbon-high",
		"project": "proj-overflow",
		"request": map[string]any{
			"contents": []any{
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Start task"}}},
				map[string]any{"role": "model", "parts": []any{map[string]any{"text": bigHist}}},
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": bigHist}}},
				map[string]any{"role": "model", "parts": []any{map[string]any{"text": bigHist}}},
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Continue task"}}},
			},
		},
	}
	rawBody, _ := marshalNoEscapeHTML(env)
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18990/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", strings.NewReader(string(rawBody)))
	req.RemoteAddr = "127.0.0.1:54321"
	rec := httptest.NewRecorder()
	p.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200 after overflow rescue, got %d: %s", rec.Code, rec.Body.String())
	}
	if calls < 2 {
		t.Fatalf("expected initial 400 + compacted retry (>=2 calls), got %d", calls)
	}
	stopUsage := extractLastStopSSEUsage(t, rec.Body.String())
	if stopUsage == nil {
		t.Fatalf("expected synthetic STOP usageMetadata, got nil")
	}
	gotPromptTok := asPositiveInt(stopUsage["promptTokenCount"])
	if gotPromptTok < AutoCompactTriggerFloorTokens {
		t.Fatalf("expected rescued overflow turn to report promptTokenCount >= %d so native auto-compact triggers next turn, got %d (usage=%v)",
			AutoCompactTriggerFloorTokens, gotPromptTok, stopUsage)
	}
}
