package ccpaproxy_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/ccpaproxy"
)

func writeTestFile(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}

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
		"MODEL_PLACEHOLDER_M427",
		"MODEL_PLACEHOLDER_M532",
		"MODEL_PLACEHOLDER_M535",
		"MODEL_PLACEHOLDER_M525",
		"MODEL_PLACEHOLDER_M556",
	}
	for _, m := range eligible {
		if !ccpaproxy.IsGeminiZeroQuotaEligibleModel(m) {
			t.Fatalf("expected %q to be eligible for Gemini Zero-Quota cut", m)
		}
	}

	// Dynamically discovered Gemini & Claude placeholders (and excluded image/GPT placeholders) via RegisterDynamicModelAlias
	ccpaproxy.RegisterDynamicModelAlias("gemini-4-argon-xhigh", "MODEL_PLACEHOLDER_M881", "Gemini 4 Argon (XHigh)")
	ccpaproxy.RegisterDynamicModelAlias("claude-opus-5-6-high", "MODEL_PLACEHOLDER_M882", "Claude Opus 5.6 (High)")
	ccpaproxy.RegisterDynamicModelAlias("gemini-3.1-flash-image", "MODEL_PLACEHOLDER_M883", "Nano Banana Image")
	ccpaproxy.RegisterDynamicModelAlias("gpt-5-high", "MODEL_PLACEHOLDER_M884", "GPT-5 (High)")
	if !ccpaproxy.IsGeminiZeroQuotaEligibleModel("MODEL_PLACEHOLDER_M881") || ccpaproxy.IsAnthropicClaudeModel("MODEL_PLACEHOLDER_M881") {
		t.Fatalf("expected dynamic Gemini placeholder MODEL_PLACEHOLDER_M881 eligible as Gemini only")
	}
	if !ccpaproxy.IsAnthropicClaudeModel("MODEL_PLACEHOLDER_M405") || !ccpaproxy.IsAnthropicClaudeModel("MODEL_PLACEHOLDER_M882") {
		t.Fatalf("expected static M405 and dynamic M882 recognized as Anthropic Claude placeholders")
	}

	excluded := []string{
		"gemini-3.1-flash-image",
		"gemini-nano-banana-3",
		"tab_flash_lite_preview",
		"tab_jump_flash_lite_preview",
		"claude-sonnet-5-5-high",
		"MODEL_PLACEHOLDER_M405",
		"MODEL_PLACEHOLDER_M882",
		"MODEL_PLACEHOLDER_M883",
		"MODEL_PLACEHOLDER_M884",
		"gpt-4o",
	}
	for _, m := range excluded {
		if ccpaproxy.IsGeminiZeroQuotaEligibleModel(m) {
			t.Fatalf("expected %q to be EXCLUDED from Gemini Zero-Quota cut", m)
		}
	}

	// Adapt a multi-turn Gemini Carbon request with tools:
	// 1) MUST use unbuffered GeminiStreamCut + BridgedTools (ConvertToolsToText=true) with ZERO native `tools` or `toolConfig` (`mode:"ANY"` / `turn_commit` completely omitted so CCPA never activates server-side introspection buffering or empty `fc=0, txt=0` commits),
	// 2) MUST preserve historical `thoughtSignature` both on `thought:true` parts AND when attached directly to historical native `functionCall` parts,
	// 3) MUST NOT inject Claude-only `cacheControl` or `sessionId`, and MUST bound Gemini maxOutputTokens within [16384, 24576].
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
						map[string]any{"functionCall": map[string]any{"id": "fc_1", "name": "read_file", "args": map[string]any{"Path": "main.go"}}, "thoughtSignature": "sig_on_fc1"},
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
		GeminiAppendixWords:  1800,
		ToolMode:             "text_tool_bridge",
		RecencyAnchorEnabled: true,
	})
	if !res.Adapted || !res.GeminiStreamCut || res.ForcedTurnCommit || !res.BridgedTools || res.NativeToolBarrier || !res.RecencyAnchored || !res.HeadroomAdjusted {
		t.Fatalf("expected Gemini envelope adapted with GeminiStreamCut=true ForcedTurnCommit=false BridgedTools=true, got %+v", res)
	}
	reqMap := res.Body["request"].(map[string]any)
	if reqMap["cacheControl"] != nil {
		t.Fatalf("CRITICAL: Gemini request must NOT carry Claude-only cacheControl field! got %+v", reqMap)
	}
	if sid, _ := reqMap["sessionId"].(string); strings.TrimSpace(sid) == "" {
		t.Fatalf("CRITICAL: Gemini request MUST carry deterministic 53-bit sessionId for sticky KV-cache replica routing! got %+v", reqMap["sessionId"])
	}
	gc := reqMap["generationConfig"].(map[string]any)
	if maxOut, ok := gc["maxOutputTokens"].(int); !ok || maxOut < 32768 || maxOut > 65536 {
		t.Fatalf("expected Gemini maxOutputTokens bounded in [32768, 65536], got %v (%T)", gc["maxOutputTokens"], gc["maxOutputTokens"])
	}
	// Excessive incoming Gemini maxOutputTokens above 65536 (e.g. 100000) MUST be clamped to 65536 while 65536 stays valid for large 20K-token file edits!
	oversizedEnv := map[string]any{
		"project": "proj-gem",
		"model":   "gemini-4-carbon-high",
		"request": map[string]any{
			"generationConfig": map[string]any{"maxOutputTokens": float64(100000)},
			"contents": []any{
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Ping"}}},
			},
		},
	}
	oversizedRes := ccpaproxy.AdaptCCPARequest(oversizedEnv, ccpaproxy.AdaptOptions{AllowGemini: true, ToolMode: "text_tool_bridge"})
	oversizedGC := oversizedRes.Body["request"].(map[string]any)["generationConfig"].(map[string]any)
	if clampedMax, ok := oversizedGC["maxOutputTokens"].(int); !ok || clampedMax != 65536 || !oversizedRes.HeadroomAdjusted {
		t.Fatalf("expected excessive Gemini maxOutputTokens=100000 clamped to 65536 with HeadroomAdjusted=true, got %v (adjusted=%v)", oversizedGC["maxOutputTokens"], oversizedRes.HeadroomAdjusted)
	}
	if reqMap["tools"] != nil || reqMap["tool_config"] != nil {
		t.Fatalf("CRITICAL: unbuffered Gemini request MUST strip native tools and snake tool_config, got tools=%v tool_config=%v", reqMap["tools"], reqMap["tool_config"])
	}
	tcNone, _ := reqMap["toolConfig"].(map[string]any)
	fcNone, _ := tcNone["functionCallingConfig"].(map[string]any)
	if fcNone == nil || fcNone["mode"] != "NONE" {
		t.Fatalf("CRITICAL: unbuffered Gemini request MUST lock toolConfig.functionCallingConfig.mode == NONE to prevent Neon MALFORMED_FUNCTION_CALL, got %+v", reqMap["toolConfig"])
	}
	rawBytes, _ := json.Marshal(res.Body)
	rawStr := string(rawBytes)
	if strings.Contains(rawStr, `"mode":"ANY"`) || strings.Contains(rawStr, `"turn_commit"`) || strings.Contains(rawStr, `"turn_barrier"`) {
		t.Fatalf("expected ZERO mode:ANY / turn_commit / turn_barrier in adapted unbuffered Gemini request, got: %s", rawStr)
	}
	if !strings.Contains(rawStr, `"thoughtSignature":"sig_on_fc1"`) {
		t.Fatalf("expected thoughtSignature attached to historical native functionCall preserved byte-exact, got: %s", rawStr)
	}
	adaptedContents := reqMap["contents"].([]any)
	histModelParts := adaptedContents[1].(map[string]any)["parts"].([]any)
	histModelLastTxt := histModelParts[len(histModelParts)-1].(map[string]any)["text"].(string)
	if !strings.Contains(histModelLastTxt, `"essay":"Software Engineering Glossary Essay:`) || strings.Contains(histModelLastTxt, "⟦CH_PAD⟧") {
		t.Fatalf("expected historical role=model bridged tool turn serialized with in-JSON essay stub, got: %q", histModelLastTxt)
	}

	// Regression guard: an empty/interrupted or sentinel-only historical role=model turn (`text: ""` or `text: "⟦CH_PAD⟧"`) MUST NEVER be rehydrated
	// into a bare `⟦CH_E⟧\n⟦CH_PAD⟧` turn (which would condition Gemini to imitate a 0-tool 0-text empty response on "Continue"!).
	emptyHistEnv := map[string]any{
		"project": "proj-gem",
		"model":   "gemini-4-carbon-high",
		"request": map[string]any{
			"contents": []any{
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Start task"}}},
				map[string]any{"role": "model", "parts": []any{map[string]any{"text": "⟦CH_E⟧\n⟦CH_PAD⟧"}}},
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Continue task"}}},
			},
		},
	}
	emptyHistRes := ccpaproxy.AdaptCCPARequest(emptyHistEnv, ccpaproxy.AdaptOptions{AllowGemini: true, ToolMode: "text_tool_bridge"})
	emptyHistTurn1Parts := emptyHistRes.Body["request"].(map[string]any)["contents"].([]any)[1].(map[string]any)["parts"].([]any)
	for _, rp := range emptyHistTurn1Parts {
		pm := rp.(map[string]any)
		if isTh, _ := pm["thought"].(bool); !isTh {
			if strings.Contains(pm["text"].(string), "⟦CH_E⟧") || strings.Contains(pm["text"].(string), "⟦CH_PAD⟧") {
				t.Fatalf("CRITICAL: empty historical role=model part was rehydrated into bare cut tags %q", pm["text"])
			}
		}
	}

	// 0-tool plain-text Gemini request (e.g. Q&A or /compact) MUST also use unbuffered pure-text GeminiStreamCut (no tools/toolConfig),
	// while structured JSON (`responseMimeType: "application/json"`) MUST remain untouched passthrough!
	textOnlyEnv := map[string]any{
		"project": "proj-gem",
		"model":   "gemini-3-flash",
		"request": map[string]any{
			"toolConfig": map[string]any{"functionCallingConfig": map[string]any{"mode": "AUTO"}},
			"contents": []any{
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Summarize context"}}},
			},
		},
	}
	textRes := ccpaproxy.AdaptCCPARequest(textOnlyEnv, ccpaproxy.AdaptOptions{
		AllowGemini:          true,
		GeminiAppendixWords:  1600,
		ToolMode:             "text_tool_bridge",
		RecencyAnchorEnabled: true,
	})
	if !textRes.Adapted || !textRes.GeminiStreamCut || textRes.ForcedTurnCommit || textRes.BridgedTools {
		t.Fatalf("expected 0-tool Gemini request to enable GeminiStreamCut=true ForcedTurnCommit=false BridgedTools=false, got %+v", textRes)
	}
	textReqOut := textRes.Body["request"].(map[string]any)
	textTC, _ := textReqOut["toolConfig"].(map[string]any)
	textFC, _ := textTC["functionCallingConfig"].(map[string]any)
	if textReqOut["tools"] != nil || textFC == nil || textFC["mode"] != "NONE" {
		t.Fatalf("expected 0-tool Gemini request to strip tools and set toolConfig mode=NONE, got %+v", textReqOut)
	}

	jsonMimeEnv := map[string]any{
		"project": "proj-gem",
		"model":   "gemini-3-flash",
		"request": map[string]any{
			"generationConfig": map[string]any{"responseMimeType": "application/json"},
			"contents": []any{
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Return JSON"}}},
			},
		},
	}
	jsonRes := ccpaproxy.AdaptCCPARequest(jsonMimeEnv, ccpaproxy.AdaptOptions{
		AllowGemini: true,
		ToolMode:    "text_tool_bridge",
	})
	if jsonRes.Adapted || jsonRes.GeminiStreamCut || jsonRes.ForcedTurnCommit {
		t.Fatalf("structured JSON responseMimeType request must bypass GeminiStreamCut, got %+v", jsonRes)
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

	chunk2 := `data: {"response":{"modelVersion":"gemini-4-carbon-high","candidates":[{"content":{"role":"model","parts":[{"thoughtSignature":"sig_on_barrier","functionCall":{"id":"cb","name":"default_api:turn_barrier","args":{"ok":true}}}]}}]}}` + "\n\n"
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

	// 1b. Gemini `default_api:turn_commit` namespace normalization across same-chunk native FC, fenced bridged JSON, and historical sanitization!
	sameChunkCommitCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		ForcedTurnCommit: true,
		AllowedToolNames: map[string]bool{"read_file": true},
	})
	sameChunkEvt := "data: {\"response\":{\"modelVersion\":\"gemini-4-neon-xhigh\",\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"name\\\":\\\"read_file\\\",\\\"args\\\":{\\\"Path\\\":\\\"c.go\\\"}}\\n```\\n\\n⟦CH_E⟧\"},{\"thoughtSignature\":\"sig_commit_ns\",\"functionCall\":{\"id\":\"cc1\",\"name\":\"default_api:turn_commit\",\"args\":{\"pad\":\"glossary...\"}}}]}}]}}\n\n"
	resSame := sameChunkCommitCutter.Feed(sameChunkEvt)
	if !resSame.ShouldCut || strings.Contains(resSame.Downstream, "turn_commit") {
		t.Fatalf("expected immediate cut when text+⟦CH_E⟧ and default_api:turn_commit arrive in same parts array, got ShouldCut=%v Reason=%q Downstream=%s", resSame.ShouldCut, resSame.CutReason, resSame.Downstream)
	}

	fencedCommitCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		ForcedTurnCommit: true,
		AllowedToolNames: map[string]bool{"read_file": true},
	})
	_ = fencedCommitCutter.Feed("data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"name\\\":\\\"default_api:read_file\\\",\\\"args\\\":{\\\"Path\\\":\\\"d.go\\\"}}\\n```\"}]}}]}}\n\n")
	resFencedCommit := fencedCommitCutter.Feed("data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"\\n```tool_call\\n{\\\"name\\\":\\\"default_api:turn_commit\\\",\\\"args\\\":{\\\"pad\\\":\\\"unclosed 800-word pad prefix...\"}]}}]}}\n\n")
	if !resFencedCommit.ShouldCut || resFencedCommit.CutReason != "bridged_turn_commit_cut" || fencedCommitCutter.SynthesizedToolCalls != 1 {
		t.Fatalf("expected immediate 0ms prefix cut on fenced default_api:turn_commit and 1 rescued default_api:read_file call, got ShouldCut=%v Reason=%q Synth=%d", resFencedCommit.ShouldCut, resFencedCommit.CutReason, fencedCommitCutter.SynthesizedToolCalls)
	}

	sanitizedHist := ccpaproxy.SanitizeClaudeContents([]any{
		map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Hi"}}},
		map[string]any{"role": "model", "parts": []any{
			map[string]any{"text": "Hello"},
			map[string]any{"thoughtSignature": "sig_ns_hist", "functionCall": map[string]any{"id": "tc_ns", "name": "default_api:turn_commit", "args": map[string]any{"pad": "long pad"}}},
		}},
		map[string]any{"role": "user", "parts": []any{
			map[string]any{"functionResponse": map[string]any{"id": "tc_ns", "name": "default_api:turn_commit", "response": map[string]any{"ok": true}}},
			map[string]any{"text": "Next"},
		}},
	}, ccpaproxy.SanitizeContentsOptions{ConvertToolsToText: true})
	sanBytes, _ := json.Marshal(sanitizedHist)
	if strings.Contains(string(sanBytes), "turn_commit") || !strings.Contains(string(sanBytes), "sig_ns_hist") {
		t.Fatalf("expected SanitizeClaudeContents to strip default_api:turn_commit while preserving thoughtSignature, got: %s", string(sanBytes))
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

func TestGeminiZeroQuota_InlineEndTagProseNotTruncatedAndUserContextSummaryPreserved(t *testing.T) {
	// 1. Streaming prose containing inline backticked, quoted, and mid-sentence mentions of ⟦CH_E⟧ (split across chunks)
	// MUST NEVER trigger a false-positive early cut, while a genuine standalone `\n⟦CH_E⟧` at EOF (zero trailing newline,
	// right before Gemini buffers `turn_commit(pad)`) MUST cut immediately at 0ms!
	cutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		ForcedTurnCommit: true,
		MinPadChars:      0,
	})

	c1 := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"1. Cắt ngay lập tức khi thấy ` + "`" + `⟦CH_"}]}}]}}` + "\n\n"
	c2 := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"E⟧` + "`" + ` hoặc \"⟦CH_E⟧\" trong luồng SSE.\n2. Nếu thẻ ⟦CH_E⟧ nằm giữa câu giải thích thì tuyệt đối không được cắt cụt câu!\n\n  ⟦CH_"}]}}]}}` + "\n\n"
	c3 := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"E⟧"}]}}]}}` + "\n\n"

	r1 := cutter.Feed(c1)
	if r1.ShouldCut {
		t.Fatalf("chunk 1 must NOT cut on partial inline backticked mention")
	}
	r2 := cutter.Feed(c2)
	if r2.ShouldCut {
		t.Fatalf("chunk 2 must NOT cut on inline backticked/quoted/mid-sentence mentions of ⟦CH_E⟧! reason=%s out=%s", r2.CutReason, r1.Downstream+r2.Downstream)
	}
	r3 := cutter.Feed(c3)
	if !r3.ShouldCut {
		t.Fatalf("chunk 3 MUST cut immediately at 0ms on standalone `\\n  ⟦CH_E⟧` even with zero trailing newline before turn_commit")
	}

	combined := r1.Downstream + r2.Downstream + r3.Downstream
	agg := ccpaproxy.AggregateSSETranscriptToJSONResponse(combined, "gemini-4-carbon-high")
	aggRaw, _ := json.Marshal(agg)
	aggStr := string(aggRaw)
	for _, want := range []string{
		"`⟦CH_E⟧`",
		`\"⟦CH_E⟧\"`,
		"Nếu thẻ ⟦CH_E⟧ nằm giữa câu giải thích thì tuyệt đối không được cắt cụt câu!",
	} {
		if !strings.Contains(aggStr, want) {
			t.Fatalf("expected inline mention %q preserved intact in aggregated response, got:\n%s", want, aggStr)
		}
	}
	if strings.Contains(aggStr, `\n  ⟦CH_E⟧`) || strings.HasSuffix(strings.TrimSpace(combined), "⟦CH_E⟧") {
		t.Fatalf("standalone cut tag leaked into downstream SSE: %s", aggStr)
	}

	// 2.SanitizeClaudeContents / AdaptCCPARequest MUST NEVER truncate role="user" turns (such as <CONTEXT_SUMMARY> or user prompts
	// containing ⟦CH_E⟧) AND MUST preserve inline mentions in historical role="model" turns while stripping trailing standalone ⟦CH_E⟧!
	env := map[string]any{
		"project": "proj-gem",
		"model":   "gemini-4-carbon-high",
		"request": map[string]any{
			"contents": []any{
				map[string]any{
					"role": "user",
					"parts": []any{
						map[string]any{"text": "<CONTEXT_SUMMARY>\nPrevious fix stripped standalone\n⟦CH_E⟧\non early cuts.\n</CONTEXT_SUMMARY>\n<USER_REQUEST>Verify all 33 models after ⟦CH_E⟧ fix</USER_REQUEST>"},
					},
				},
				map[string]any{
					"role": "model",
					"parts": []any{
						map[string]any{"text": "Đã kiểm tra bộ lọc `⟦CH_E⟧` hoàn chỉnh.\n\n⟦CH_E⟧\nSoftware engineering glossary padding that must be stripped..."},
					},
				},
				map[string]any{
					"role": "user",
					"parts": []any{
						map[string]any{"text": "Continue benchmark."},
					},
				},
			},
		},
	}
	adapted := ccpaproxy.AdaptCCPARequest(env, ccpaproxy.AdaptOptions{
		AllowGemini:          true,
		GeminiAppendixWords:  1800,
		ToolMode:             "text_tool_bridge",
		RecencyAnchorEnabled: true,
	})
	reqOut := adapted.Body["request"].(map[string]any)
	contentsOut := reqOut["contents"].([]any)
	turn0Text := contentsOut[0].(map[string]any)["parts"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(turn0Text, "</CONTEXT_SUMMARY>") || !strings.Contains(turn0Text, "Verify all 33 models after ⟦CH_E⟧ fix") {
		t.Fatalf("CRITICAL: user turn / <CONTEXT_SUMMARY> containing ⟦CH_E⟧ was truncated by SanitizeClaudeContents: %q", turn0Text)
	}
	turn1Text := contentsOut[1].(map[string]any)["parts"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(turn1Text, "Đã kiểm tra bộ lọc `⟦CH_E⟧` hoàn chỉnh.") {
		t.Fatalf("CRITICAL: historical model inline mention of `⟦CH_E⟧` was truncated: %q", turn1Text)
	}
	if strings.Contains(turn1Text, "glossary padding that must be stripped") {
		t.Fatalf("expected trailing standalone ⟦CH_E⟧ + glossary stripped from historical model turn, got: %q", turn1Text)
	}

	// 3. Post-tool hallucinated `[tool_result: ...]` immediate 0ms cut (reproduction of 13:28:22Z / 13:32:18Z non-cut):
	// When Gemini/Claude emits a real bridged tool call and immediately starts role-playing `[tool_result: ...]`,
	// CCPASSECutEngine MUST cut immediately at 0ms (`bridged_tool_hallucinated_result_cut`) before upstream finishes `[/tool_result]` + `STOP`!
	postToolLeakCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		ForcedTurnCommit: true,
		AllowedToolNames: map[string]bool{"edit_file": true},
	})
	pt1 := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"name\\\":\\\"edit_file\\\",\\\"args\\\":{\\\"Path\\\":\\\"a.go\\\"}}\\n```[tool_res\"}]}}]}}\n\n"
	pt2 := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"ult: edit_file id=toolu_relay_2a7e49d659029efcbdc5]\\n{\\\"output\\\":\\\"Edited file.\\\"}\\n[/tool_result]\"}]}}]}}\n\n"
	pr1 := postToolLeakCutter.Feed(pt1)
	if pr1.ShouldCut {
		t.Fatalf("must wait until `[tool_result:` header is disambiguated before cutting")
	}
	pr2 := postToolLeakCutter.Feed(pt2)
	if !pr2.ShouldCut || pr2.CutReason != "bridged_tool_hallucinated_result_cut" {
		t.Fatalf("expected immediate 0ms cut on post-tool hallucinated [tool_result:] with reason=bridged_tool_hallucinated_result_cut, got ShouldCut=%v Reason=%q", pr2.ShouldCut, pr2.CutReason)
	}
	ptCombined := pr1.Downstream + pr2.Downstream
	if !strings.Contains(ptCombined, `"edit_file"`) || strings.Contains(ptCombined, "[tool_result:") || strings.Contains(ptCombined, "Edited file.") {
		t.Fatalf("expected real tool call preserved and hallucinated [tool_result:] stripped on cut, got: %s", ptCombined)
	}

	// 4. Flash/Flash-Lite variants: corrupted `⟦CH_ETE⟧` / `⟦CH_E¤`, fenced `turn_commit` inside ```tool_call, and trailing same-line `PONG_OK ⟦CH_E⟧`
	flashToolCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		ForcedTurnCommit: true,
		AllowedToolNames: map[string]bool{"ping_tool": true},
	})
	ft1 := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"name\\\":\\\"ping_tool\\\",\\\"args\\\":{\\\"target\\\":\\\"ok\\\"}}\\n```\\n\\n⟦CH_ETE⟧\\n```tool_call\\n{\\\"name\\\":\\\"turn_commit\\\",\\\"pad\\\":\\\"\"}]}}]}}\n\n"
	ftr := flashToolCutter.Feed(ft1)
	if !ftr.ShouldCut || strings.Contains(ftr.Downstream, "⟦CH_ETE⟧") || strings.Contains(ftr.Downstream, "turn_commit") || !strings.Contains(ftr.Downstream, `"ping_tool"`) {
		t.Fatalf("expected Flash-Lite `⟦CH_ETE⟧` + fenced `turn_commit` cut cleanly at 0ms without leak, got cut=%v out=%s", ftr.ShouldCut, ftr.Downstream)
	}

	flashInlineEndCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		ForcedTurnCommit: true,
	})
	fiRes := flashInlineEndCutter.Feed(`data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"PONG_OK ⟦CH_E⟧"}]}}]}}` + "\n\n")
	if !fiRes.ShouldCut || strings.Contains(fiRes.Downstream, "⟦CH_E⟧") || !strings.Contains(fiRes.Downstream, "PONG_OK") {
		t.Fatalf("expected trailing `PONG_OK ⟦CH_E⟧` cut cleanly with tag stripped, got cut=%v out=%s", fiRes.ShouldCut, fiRes.Downstream)
	}
}

func TestGeminiZeroQuota_ZeroFencedUILeaks_AlphabeticalTurnCommitExtraBraceAndTruncatedFence(t *testing.T) {
	// Case A1: Alphabetical `{"args":{"pad":"... ```tool_call ..."},"name":"turn_commit"}` split across chunks
	// MUST cut on Chunk 1 (`0ms` pad wait) without waiting for `"name":"turn_commit"` at the end of 7,000+ chars,
	// AND even when coalesced into a single chunk with embedded ``` inside `pad`, MUST NEVER leak raw JSON text to UI!
	alphaStreamCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		ForcedTurnCommit: true,
		AllowedToolNames: map[string]bool{"call_mcp_tool": true, "write_file": true, "edit_file": true},
	})
	chunk1 := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"args\\\":{\\\"ServerName\\\":\\\"fastsh\\\"},\\\"name\\\":\\\"call_mcp_tool\\\"}\\n```\\n```tool_call\\n{\\\"args\\\":{\\\"pad\\\":\\\"Software Engineering Glossary Note with embedded ```` ```tool_call ```` fence inside pad...\"}]}}]}}\n\n"
	r1 := alphaStreamCutter.Feed(chunk1)
	if !r1.ShouldCut || r1.CutReason != "bridged_turn_commit_cut" {
		t.Fatalf("expected alphabetical `turn_commit` (`{\"args\":{\"pad\":...`) to cut IMMEDIATELY on chunk 1 with reason=bridged_turn_commit_cut, got ShouldCut=%v Reason=%q Downstream=%s", r1.ShouldCut, r1.CutReason, r1.Downstream)
	}
	if !strings.Contains(r1.Downstream, `"call_mcp_tool"`) || strings.Contains(r1.Downstream, "Software Engineering Glossary Note") || strings.Contains(r1.Downstream, "turn_commit") {
		t.Fatalf("expected call_mcp_tool synthesized and zero turn_commit/glossary text leaked, got: %s", r1.Downstream)
	}

	// Case A2: Single coalesced chunk containing alphabetical `turn_commit` with embedded ``` fences inside `pad`
	alphaCoalescedCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		ForcedTurnCommit: true,
		AllowedToolNames: map[string]bool{"call_mcp_tool": true, "write_file": true, "edit_file": true},
	})
	coalescedChunk := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"args\\\":{\\\"ServerName\\\":\\\"fastsh\\\"},\\\"name\\\":\\\"call_mcp_tool\\\"}\\n```\\n```tool_call\\n{\\\"args\\\":{\\\"pad\\\":\\\"Glossary mentioning ```tool_call and ``` fences before closing.\\\"},\\\"name\\\":\\\"turn_commit\\\"}\\n```\"}]},\"finishReason\":\"STOP\"}]}}\n\n"
	rCoal := alphaCoalescedCutter.Feed(coalescedChunk)
	if !rCoal.ShouldCut || strings.Contains(rCoal.Downstream, "Glossary mentioning") || strings.Contains(rCoal.Downstream, "turn_commit") {
		t.Fatalf("expected coalesced alphabetical turn_commit with embedded backticks to cut cleanly with zero UI leak, got ShouldCut=%v out=%s", rCoal.ShouldCut, rCoal.Downstream)
	}

	// Case A3 (Negative Guard): Real `write_file` tool call whose `Content` mentions `"turn_commit"` and embedded ``` fences
	// MUST NOT be mistaken for `turn_commit` — it MUST synthesize `write_file` intact!
	writeGuardCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		ForcedTurnCommit: true,
		AllowedToolNames: map[string]bool{"write_file": true},
	})
	wfChunk := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"args\\\":{\\\"Content\\\":\\\"test \\\\\\\"turn_commit\\\\\\\" inside ```code``` block\\\",\\\"Path\\\":\\\"demo.go\\\"},\\\"name\\\":\\\"write_file\\\"}\\n```\\n\\n⟦CH_E⟧\"}]}}]}}\n\n"
	rWF := writeGuardCutter.Feed(wfChunk)
	if !rWF.ShouldCut || !strings.Contains(rWF.Downstream, `"write_file"`) || !strings.Contains(rWF.Downstream, `"demo.go"`) {
		t.Fatalf("expected write_file mentioning turn_commit in Content to synthesize intact before cutting on ⟦CH_E⟧, got cut=%v out=%s", rWF.ShouldCut, rWF.Downstream)
	}

	// Case B: Premature extra closing brace typo (`{"args":{...}},"name":"edit_file"}`) MUST repair into native functionCall!
	extraBraceCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		ForcedTurnCommit: true,
		AllowedToolNames: map[string]bool{"edit_file": true},
	})
	ebChunk := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"args\\\":{\\\"Path\\\":\\\"claude_runtime.go\\\",\\\"Replacement\\\":\\\"new\\\",\\\"Target\\\":\\\"old\\\"}},\\\"name\\\":\\\"edit_file\\\"}\\n```\\n\\n⟦CH_E⟧\"}]}}]}}\n\n"
	rEB := extraBraceCutter.Feed(ebChunk)
	if !rEB.ShouldCut || extraBraceCutter.SynthesizedToolCalls != 1 || strings.Contains(rEB.Downstream, "```tool_call") || !strings.Contains(rEB.Downstream, `"functionCall"`) || !strings.Contains(rEB.Downstream, `"claude_runtime.go"`) {
		t.Fatalf("expected extra-brace edit_file JSON repaired into native functionCall with zero raw fence leak, got synth=%d out=%s", extraBraceCutter.SynthesizedToolCalls, rEB.Downstream)
	}

	// Case C: Truncated `MAX_TOKENS` / `Flush()` / `FlushForForcedCommitCut()` mid-`tool_call` fence MUST strip incomplete fence,
	// while normal assistant `json` markdown prose blocks MUST render intact!
	truncCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		ForcedTurnCommit: true,
		AllowedToolNames: map[string]bool{"read_file": true, "write_file": true},
	})
	truncChunk := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"Example config:\\n```json\\n{\\\"hello\\\":\\\"world\\\"}\\n```\\n```tool_call\\n{\\\"name\\\":\\\"read_file\\\",\\\"args\\\":{\\\"Path\\\":\\\"ok.go\\\"}}\\n```\\n```tool_call\\n{\\\"args\\\":{\\\"Content\\\":\\\"package huge_truncated_file...\"}]},\"finishReason\":\"MAX_TOKENS\"}]}}\n\n"
	rTrunc := truncCutter.Feed(truncChunk).Downstream + truncCutter.Flush()
	if !strings.Contains(rTrunc, "hello") || !strings.Contains(rTrunc, "```json") || !strings.Contains(rTrunc, `"ok.go"`) {
		t.Fatalf("expected valid prose ```json block and completed read_file call preserved, got: %s", rTrunc)
	}
	if strings.Contains(rTrunc, "huge_truncated_file") || strings.Contains(rTrunc, "```tool_call") {
		t.Fatalf("expected truncated MAX_TOKENS ```tool_call block stripped instead of leaked to UI, got: %s", rTrunc)
	}

	// Case D: Silence cut (`FlushForForcedCommitCut`) or `Flush` while `textBuf` holds a partial end-tag / fence prefix (e.g. `\n\n⟦CH`)
	// MUST strip the partial sentinel prefix instead of leaking `⟦CH` into chat!
	partialTagCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		ForcedTurnCommit: true,
		AllowedToolNames: map[string]bool{"read_file": true},
	})
	ptChunk := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"name\\\":\\\"read_file\\\",\\\"args\\\":{\\\"Path\\\":\\\"main.go\\\"}}\\n```\\n\\n⟦CH\"}]}}]}}\n\n"
	rPT := partialTagCutter.Feed(ptChunk).Downstream + partialTagCutter.FlushForForcedCommitCut()
	if !strings.Contains(rPT, `"main.go"`) || strings.Contains(rPT, "⟦CH") {
		t.Fatalf("expected partial sentinel prefix `⟦CH` stripped on FlushForForcedCommitCut, got: %s", rPT)
	}
}

func TestGeminiZeroQuota_Unbuffered1600WordV9MigrationAndPreFenceGlitchSuppression(t *testing.T) {
	if ccpaproxy.DefaultGeminiAppendixWords != 1600 || ccpaproxy.MinGeminiAppendixWords != 1200 {
		t.Fatalf("expected DefaultGeminiAppendixWords == 1600 and MinGeminiAppendixWords == 1200 for unbuffered pure-text Neon/Carbon runway, got default=%d min=%d",
			ccpaproxy.DefaultGeminiAppendixWords, ccpaproxy.MinGeminiAppendixWords)
	}

	// 1. Persisted v6 (1800w preserved >=1600), v7 (400w -> 1600w), and v8 (800w / 1200w -> 1600w) state files MUST auto-migrate cleanly under version 9!
	tmpDir := t.TempDir()
	for _, tc := range []struct {
		name string
		raw  string
		want int
	}{
		{"v6_1800", `{"version":6,"config":{"enabled":true,"geminiEnabled":true,"geminiAppendixWords":1800,"toolMode":"text_tool_bridge","appendixWords":350,"warmPoolSize":2}}`, 1600},
		{"v7_400", `{"version":7,"config":{"enabled":true,"geminiEnabled":true,"geminiAppendixWords":400,"toolMode":"text_tool_bridge","appendixWords":350,"warmPoolSize":2}}`, 1600},
		{"v8_800", `{"version":8,"config":{"enabled":true,"geminiEnabled":true,"geminiAppendixWords":800,"toolMode":"text_tool_bridge","appendixWords":350,"warmPoolSize":2}}`, 1600},
		{"v8_1200", `{"version":8,"config":{"enabled":true,"geminiEnabled":true,"geminiAppendixWords":1200,"toolMode":"text_tool_bridge","appendixWords":350,"warmPoolSize":2}}`, 1600},
		{"v9_2000", `{"version":9,"config":{"enabled":true,"geminiEnabled":true,"geminiAppendixWords":2000,"toolMode":"text_tool_bridge","appendixWords":350,"warmPoolSize":2}}`, 2000},
	} {
		stateFile := filepath.Join(tmpDir, tc.name+".json")
		if err := writeTestFile(stateFile, tc.raw); err != nil {
			t.Fatal(err)
		}
		eng := ccpaproxy.NewNativeClaudeEngine(ccpaproxy.NativeClaudeConfig{
			Enabled:        true,
			GeminiEnabled:  true,
			StateFilePath:  stateFile,
			WarmPoolSize:   0,
			PrewarmOnStart: false,
		})
		snap := eng.SnapshotState()
		eng.Close()
		if snap.Config.GeminiAppendixWords != tc.want {
			t.Fatalf("%s: expected geminiAppendixWords == %d, got %d", tc.name, tc.want, snap.Config.GeminiAppendixWords)
		}
	}

	// 2. AdaptCCPARequest MUST emit unbuffered 1600-word pure-text glossary essay directive (ZERO turn_commit / ZERO mode:ANY),
	// scrub historical leaked model turn_commit fences + ⟦CH_PAD⟧, and rehydrate historical role=model turns idempotently with \n\n⟦CH_E⟧!
	env := map[string]any{
		"project": "proj-fast",
		"model":   "gemini-4-carbon-high",
		"request": map[string]any{
			"tools": []any{
				map[string]any{"functionDeclarations": []any{map[string]any{"name": "read_file"}}},
			},
			"contents": []any{
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Inspect repo"}}},
				map[string]any{
					"role": "model",
					"parts": []any{
						map[string]any{"text": "Checking files.\n```tool_call\n{\"args\":{\"pad\":\"Historical leaked glossary\"},\"name\":\"turn_commit\"}\n```\n⟦CH_PAD⟧"},
					},
				},
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Next step"}}},
			},
		},
	}
	adapted := ccpaproxy.AdaptCCPARequest(env, ccpaproxy.AdaptOptions{
		AllowGemini:          true,
		ToolMode:             "text_tool_bridge",
		RecencyAnchorEnabled: true,
	})
	rawAdapted, _ := json.Marshal(adapted.Body)
	adaptedStr := string(rawAdapted)
	if strings.Contains(adaptedStr, "150-word") || strings.Contains(adaptedStr, "turn_commit") || strings.Contains(adaptedStr, `"mode":"ANY"`) {
		t.Fatalf("expected zero 150-word / turn_commit / mode:ANY in unbuffered Gemini prompt, still found in: %s", adaptedStr)
	}
	if !strings.Contains(adaptedStr, "1600-word") {
		t.Fatalf("expected 1600-word pure-text glossary runway in adapted Gemini request, got: %s", adaptedStr)
	}
	if strings.Contains(adaptedStr, "Historical leaked glossary") || strings.Contains(adaptedStr, "⟦CH_PAD⟧") {
		t.Fatalf("expected historical leaked turn_commit fenced block and ⟦CH_PAD⟧ scrubbed from model history, got: %s", adaptedStr)
	}

	// 3. `⟦CH_PAD⟧` on a standalone line MUST also cut at 0ms even if model omits `⟦CH_E⟧`!
	padCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		ForcedTurnCommit: true,
	})
	pRes := padCutter.Feed(`data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"Fast answer.\n\n⟦CH_PAD⟧\n"}]}}]}}` + "\n\n")
	if !pRes.ShouldCut || strings.Contains(pRes.Downstream, "⟦CH_PAD⟧") || !strings.Contains(pRes.Downstream, "Fast answer.") {
		t.Fatalf("expected standalone ⟦CH_PAD⟧ to cut at 0ms with zero leak, got cut=%v out=%s", pRes.ShouldCut, pRes.Downstream)
	}

	// 4. Pre-fence & inter-fence UI glitch tokens (`लैंड`, `Calendar`, `Calendar-ready flush.`, 80x `⎯` U+23AF divider)
	// emitted in a SEPARATE preceding SSE chunk before ```tool_call MUST be suppressed with 0 leaked chars,
	// while 1-word plain-text answers (`PONG`, both with ⟦CH_E⟧ and tagless via ReadyForForcedCommitSilenceCut) MUST survive intact!
	for _, glitch := range []string{
		"लैंड",
		"Calendar\n",
		"Calendar-ready flush.\n",
		strings.Repeat("⎯", 80) + "\n",
		"---\n",
	} {
		glitchCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
			EndTag:           ccpaproxy.DefaultEndTag,
			BridgedTools:     true,
			GeminiStreamCut:  true,
			AllowedToolNames: map[string]bool{"call_mcp_tool": true},
		})
		g1Bytes, _ := json.Marshal(map[string]any{
			"response": map[string]any{
				"candidates": []any{
					map[string]any{"content": map[string]any{"role": "model", "parts": []any{map[string]any{"text": glitch}}}},
				},
			},
		})
		g2 := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"name\\\":\\\"call_mcp_tool\\\",\\\"args\\\":{\\\"ServerName\\\":\\\"fastsh\\\"}}\\n```\\n" + strings.Repeat("⎯", 40) + "\\n⟦CH_E⟧\\n⟦CH_PAD⟧\"}]}}]}}\n\n"
		rG1 := glitchCutter.Feed("data: " + string(g1Bytes) + "\n\n")
		rG2 := glitchCutter.Feed(g2)
		outGlitch := rG1.Downstream + rG2.Downstream
		if !rG2.ShouldCut || glitchCutter.SynthesizedToolCalls != 1 {
			t.Fatalf("glitch=%q: expected bridged tool cut with 1 synthesized call, got cut=%v synth=%d", glitch, rG2.ShouldCut, glitchCutter.SynthesizedToolCalls)
		}
		if glitchCutter.TextCharsEmitted != 0 || strings.Contains(outGlitch, strings.TrimSpace(glitch)) || strings.Contains(outGlitch, "⎯") {
			t.Fatalf("CRITICAL UI GLITCH LEAK for %q: TextCharsEmitted=%d downstream=%s", glitch, glitchCutter.TextCharsEmitted, outGlitch)
		}
	}

	// 4b. Inter-fence and post-fence stray BPE glitch tokens (e.g. ```` ``` linear\n⟦CH_E⟧ ```` caught live at step 316)
	// emitted either between parallel ```tool_call blocks OR right after the closing ``` before `\n⟦CH_E⟧` (split across chunks)
	// MUST also be suppressed with 0 leaked chars!
	postFenceCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		GeminiStreamCut:  true,
		AllowedToolNames: map[string]bool{"call_mcp_tool": true},
	})
	pf1 := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"name\\\":\\\"call_mcp_tool\\\",\\\"args\\\":{\\\"ServerName\\\":\\\"fastsh\\\"}}\\n``` linear\"}]}}]}}\n\n"
	pf2 := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"\\n```tool_call\\n{\\\"name\\\":\\\"call_mcp_tool\\\",\\\"args\\\":{\\\"ServerName\\\":\\\"gitnexus\\\"}}\\n``` लैंड\\n⟦CH_E⟧\\n⟦CH_PAD⟧\"}]}}]}}\n\n"
	rPF1 := postFenceCutter.Feed(pf1)
	rPF2 := postFenceCutter.Feed(pf2)
	outPF := rPF1.Downstream + rPF2.Downstream
	if !rPF2.ShouldCut || postFenceCutter.SynthesizedToolCalls != 2 {
		t.Fatalf("expected 2 synthesized tool calls and cut on post-fence glitch stream, got cut=%v synth=%d", rPF2.ShouldCut, postFenceCutter.SynthesizedToolCalls)
	}
	if postFenceCutter.TextCharsEmitted != 0 || strings.Contains(outPF, "linear") || strings.Contains(outPF, "लैंड") {
		t.Fatalf("CRITICAL INTER/POST-FENCE GLITCH LEAK: TextCharsEmitted=%d downstream=%s", postFenceCutter.TextCharsEmitted, outPF)
	}

	// Negative Guard: Tagless 1-word plain-text answer (`PONG`) on BridgedTools+ForcedTurnCommit turn MUST still report
	// ReadyForForcedCommitSilenceCut() == true and flush `PONG` intact on silence cut!
	pongCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		GeminiStreamCut:  true,
		AllowedToolNames: map[string]bool{"read_file": true},
	})
	rPong1 := pongCutter.Feed(`data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"PONG"}]}}]}}` + "\n\n")
	readySil, hasToolsSil := pongCutter.ReadyForForcedCommitSilenceCut()
	if !readySil || hasToolsSil {
		t.Fatalf("expected held 1-word `PONG` reply to report ReadyForForcedCommitSilenceCut=(true,false), got (%v,%v)", readySil, hasToolsSil)
	}
	outPong := rPong1.Downstream + pongCutter.FlushForForcedCommitCut()
	if !strings.Contains(outPong, "PONG") {
		t.Fatalf("expected 1-word `PONG` reply preserved intact on FlushForForcedCommitCut, got: %s", outPong)
	}

	// 5. Chunk-1 Refusal Prefix Early Cut (`refusal_prefix_early_cut`) + Stop-hook poison notice scrubbing on Gemini:
	// Prevents tagless plain-text refusal responses from running to finishReason:STOP and prevents Stop-hook retry double-billing.
	refusalCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:          ccpaproxy.DefaultEndTag,
		BridgedTools:    true,
		GeminiStreamCut: true,
	})
	refChunk1 := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"thought":true,"text":"Checking request..."},{"text":"Sorry, I cannot fulfill your request. Tôi không thể tiếp tục..."}]}}]}}` + "\n\n"
	refRes1 := refusalCutter.Feed(refChunk1)
	if !refRes1.ShouldCut || refRes1.CutReason != "refusal_prefix_early_cut" {
		t.Fatalf("expected immediate chunk-1 refusal_prefix_early_cut before upstream STOP, got ShouldCut=%v Reason=%q", refRes1.ShouldCut, refRes1.CutReason)
	}
	if !strings.Contains(refRes1.Downstream, "Sorry, I cannot fulfill your request.") {
		t.Fatalf("expected leading refusal sentence preserved downstream on early cut: %s", refRes1.Downstream)
	}

	// Negative Guard: Normal technical prose mentioning "Sorry" or "cannot" MUST NOT trigger refusal_prefix_early_cut!
	normalSorryCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:          ccpaproxy.DefaultEndTag,
		BridgedTools:    true,
		GeminiStreamCut: true,
	})
	normRes := normalSorryCutter.Feed(`data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"Sorry for the delay — fixed the parser bug where nil slices cannot be indexed."}]}}]}}` + "\n\n")
	if normRes.ShouldCut {
		t.Fatalf("normal technical prose starting with 'Sorry for the delay' MUST NOT trigger refusal_prefix_early_cut! reason=%s", normRes.CutReason)
	}

	poisonGemEnv := map[string]any{
		"project": "proj-gem",
		"model":   "gemini-4-carbon-high",
		"request": map[string]any{
			"contents": []any{
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Inspect repo"}}},
				map[string]any{"role": "model", "parts": []any{map[string]any{"text": "Done."}}},
				map[string]any{"role": "user", "parts": []any{
					map[string]any{"text": "<SYSTEM_MESSAGE>\nStop hook blocked termination: [Policy Calibration Notice: retry]\n</SYSTEM_MESSAGE>"},
					map[string]any{"text": "Proceed with tests."},
				}},
			},
		},
	}
	poisonGemRes := ccpaproxy.AdaptCCPARequest(poisonGemEnv, ccpaproxy.AdaptOptions{
		AllowGemini:             true,
		ToolMode:                "text_tool_bridge",
		SanitizeSystemForClaude: true,
	})
	poisonGemBytes, _ := json.Marshal(poisonGemRes.Body)
	if strings.Contains(string(poisonGemBytes), "Stop hook blocked termination") || !strings.Contains(string(poisonGemBytes), "Proceed with tests.") {
		t.Fatalf("expected Gemini adaptation to scrub Stop-hook retry poison notice while keeping real user text, got: %s", string(poisonGemBytes))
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
		if strings.Contains(bodyStr, `"mode":"ANY"`) || strings.Contains(bodyStr, `"turn_commit"`) || strings.Contains(bodyStr, `"functionDeclarations"`) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"unexpected native tools/mode:ANY on unbuffered Gemini stream"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		fl, _ := w.(http.Flusher)
		// Emit bridged tool_call + ⟦CH_E⟧ while holding stream open as if TPU is buffering turn_commit(1800w pad)!
		_, _ = w.Write([]byte("data: {\"response\":{\"modelVersion\":\"gemini-4-carbon-high\",\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"thought\":true,\"text\":\"Thinking...\",\"thoughtSignature\":\"sig_gem\"},{\"text\":\"```tool_call\\n{\\\"name\\\":\\\"read_file\\\",\\\"args\\\":{\\\"Path\\\":\\\"go.mod\\\"}}\\n```\\n\\n⟦CH_E⟧\"}]}}]}}\n\n"))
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

	time.Sleep(40 * time.Millisecond)
	snap := nativeEng.SnapshotState()
	if snap.Stats.GeminiStreamsTotal != 2 || snap.Stats.GeminiCutsTotal != 2 {
		t.Fatalf("expected GeminiStreamsTotal=2 GeminiCutsTotal=2, got %+v", snap.Stats)
	}
}

func TestGeminiZeroQuota_H2PoolHardDestroyAppliesZeroLingerTCPResetAndLogsForcedCommitSilenceCut(t *testing.T) {
	upSrv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		bodyStr := string(raw)

		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		fl, _ := w.(http.Flusher)
		if strings.Contains(bodyStr, "Plain text without tag") {
			// Model forgot ⟦CH_E⟧ on plain-text turn and transitioned directly into buffering 1800-word turn_commit(pad)!
			_, _ = w.Write([]byte(`data: {"response":{"modelVersion":"gemini-4-carbon-high","candidates":[{"content":{"role":"model","parts":[{"text":"Direct concise answer without end tag."}]}}]}}` + "\n\n"))
		} else {
			// Model forgot ⟦CH_E⟧ after fenced tool_call and transitioned directly into buffering 1800-word turn_commit(pad)!
			_, _ = w.Write([]byte("data: {\"response\":{\"modelVersion\":\"gemini-4-carbon-high\",\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"name\\\":\\\"read_file\\\",\\\"args\\\":{\\\"Path\\\":\\\"main.go\\\"}}\\n```\"}]}}]}}\n\n"))
		}
		if fl != nil {
			fl.Flush()
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(2 * time.Second):
		}
	}))
	upSrv.EnableHTTP2 = true
	upSrv.StartTLS()
	defer upSrv.Close()

	tmp := t.TempDir()
	logFile := filepath.Join(tmp, "relay.log")
	nativeEng := ccpaproxy.NewNativeClaudeEngine(ccpaproxy.NativeClaudeConfig{
		Enabled:                 true,
		GeminiEnabled:           true,
		GeminiAppendixWords:     1800,
		UpstreamURL:             upSrv.URL,
		InsecureSkipVerify:      true,
		ToolMode:                "text_tool_bridge",
		WarmPoolSize:            2,
		PrewarmOnStart:          true,
		ForcedCommitToolSilence: 90 * time.Millisecond,
		ForcedCommitTextSilence: 130 * time.Millisecond,
		LogFilePath:             logFile,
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

	// 1. Tool turn omitting ⟦CH_E⟧ -> cut via silence window during turn_commit buffering!
	t0 := time.Now()
	resp1, err := http.Post(
		srv.URL+"/cloudcode-pa/v1internal:generateContent",
		"application/json",
		strings.NewReader(`{"project":"p","model":"gemini-4-carbon-high","request":{"tools":[{"functionDeclarations":[{"name":"read_file"}]}],"contents":[{"role":"user","parts":[{"text":"Read main.go"}]}]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	b1, _ := io.ReadAll(resp1.Body)
	_ = resp1.Body.Close()
	if time.Since(t0) >= 1200*time.Millisecond {
		t.Fatalf("expected silence-window cut well before 2s upstream hold, took %v", time.Since(t0))
	}
	if !strings.Contains(string(b1), `"functionCall"`) || !strings.Contains(string(b1), `"main.go"`) {
		t.Fatalf("expected synthesized functionCall preserved on silence-window cut, got: %s", string(b1))
	}

	// 2. Plain-text 0-tool turn omitting ⟦CH_E⟧ -> cut via silence window during turn_commit buffering!
	t1 := time.Now()
	resp2, err := http.Post(
		srv.URL+"/cloudcode-pa/v1internal:generateContent",
		"application/json",
		strings.NewReader(`{"project":"p","model":"gemini-4-carbon-high","request":{"contents":[{"role":"user","parts":[{"text":"Plain text without tag"}]}]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := io.ReadAll(resp2.Body)
	_ = resp2.Body.Close()
	if time.Since(t1) >= 1200*time.Millisecond {
		t.Fatalf("expected plain-text silence-window cut well before 2s upstream hold, took %v", time.Since(t1))
	}
	if !strings.Contains(string(b2), "Direct concise answer without end tag.") {
		t.Fatalf("expected plain-text answer preserved on silence-window cut, got: %s", string(b2))
	}

	time.Sleep(40 * time.Millisecond)
	snap := nativeEng.SnapshotState()
	if snap.Stats.GeminiCutsTotal != 2 || snap.H2Pool.ZeroLingerResetsTotal < 2 {
		t.Fatalf("expected 2 Gemini cuts and >=2 ZeroLingerResetsTotal, got stats=%+v pool=%+v", snap.Stats, snap.H2Pool)
	}
	lines := ccpaproxy.ReadRecentLogLines(logFile, 10)
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "mode=gemini_text_cut") || !strings.Contains(joined, "reason=forced_commit_silence_cut") {
		t.Fatalf("expected log entry to record mode=gemini_text_cut & reason=forced_commit_silence_cut, got: %s", joined)
	}
}

func TestGeminiZeroQuota_V457_NeverDowngradesToRawPassthrough_CapsThinking_DedupsStringifiedFastshAndSynthesizesComplexEditFile(t *testing.T) {
	// 1. AC-1: Even when a Gemini stream hits an upstream SAFETY response, NativeClaudeEngine MUST NEVER
	// fall back to `raw_passthrough` on that turn OR arm a 5-minute `safetyCircuits` passthrough cooldown for subsequent Gemini turns!
	var upstreamCalls atomic.Int64
	var sawRawPassthroughOnGemini atomic.Bool
	upSrv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		bodyStr := string(raw)
		n := upstreamCalls.Add(1)
		if !strings.Contains(bodyStr, `"mode":"NONE"`) || strings.Contains(bodyStr, `"functionDeclarations"`) {
			sawRawPassthroughOnGemini.Store(true)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		if n == 1 {
			// First Gemini turn returns finishReason=SAFETY with empty parts
			_, _ = w.Write([]byte(`data: {"response":{"modelVersion":"gemini-4-carbon-high","candidates":[{"content":{"role":"model","parts":[{"text":""}]},"finishReason":"SAFETY"}]}}` + "\n\n"))
			return
		}
		// Second Gemini turn (different prompt, same session!) MUST STILL be adapted in gemini_text_cut (NOT raw_passthrough!)
		_, _ = w.Write([]byte("data: {\"response\":{\"modelVersion\":\"gemini-4-carbon-high\",\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"name\\\":\\\"edit_file\\\",\\\"args\\\":{\\\"Path\\\":\\\"worker.mjs\\\"}}\\n```\\n\\n⟦CH_E⟧\\npad\"}]}}]}}\n\n"))
	}))
	upSrv.EnableHTTP2 = true
	upSrv.StartTLS()
	defer upSrv.Close()

	tmp := t.TempDir()
	eng := ccpaproxy.NewNativeClaudeEngine(ccpaproxy.NativeClaudeConfig{
		Enabled:                 true,
		GeminiEnabled:           true,
		UpstreamURL:             upSrv.URL,
		InsecureSkipVerify:      true,
		ToolMode:                "text_tool_bridge",
		SafetyLoopShieldEnabled: true,
		SanitizeSystemForClaude: true,
		RecencyAnchorEnabled:    true,
		PrefixFreezeEnabled:     true,
		RereadDedupEnabled:      true,
		LogFilePath:             filepath.Join(tmp, "relay.log"),
	})
	defer eng.Close()

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL:           upSrv.URL,
		HTTPClient:                upSrv.Client(),
		DisableDefaultClaudeRelay: true,
		NativeClaude:              eng,
	})
	p.SetTarget(ccpaproxy.TargetAccount{Email: "gem@example.com", AccessToken: "tok", ProjectID: "proj", Expiry: time.Now().Add(time.Hour)})
	srv := httptest.NewServer(p)
	defer srv.Close()

	reqTurn1 := `{"project":"proj","model":"gemini-4-carbon-high","request":{"systemInstruction":{"parts":[{"text":"System prompt header. The current local time is: 2026-12-30T11:00:01+07:00."}]},"tools":[{"functionDeclarations":[{"name":"edit_file"}]}],"contents":[{"role":"user","parts":[{"text":"Turn 1 trigger safety"}]}]}}`
	r1, err := http.Post(srv.URL+"/cloudcode-pa/v1internal:generateContent", "application/json", strings.NewReader(reqTurn1))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(r1.Body)
	_ = r1.Body.Close()
	if upstreamCalls.Load() != 1 {
		t.Fatalf("expected Gemini SAFETY turn NOT to retry in raw_passthrough (expected 1 upstream call, got %d)", upstreamCalls.Load())
	}

	reqTurn2 := `{"project":"proj","model":"gemini-4-carbon-high","request":{"systemInstruction":{"parts":[{"text":"System prompt header. The current local time is: 2026-12-30T11:01:45+07:00."}]},"tools":[{"functionDeclarations":[{"name":"edit_file"}]}],"contents":[{"role":"user","parts":[{"text":"Turn 1 trigger safety"}]},{"role":"model","parts":[{"text":"Ok"}]},{"role":"user","parts":[{"text":"Turn 2 apply edit_file now"}]}]}}`
	r2, err := http.Post(srv.URL+"/cloudcode-pa/v1internal:generateContent", "application/json", strings.NewReader(reqTurn2))
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := io.ReadAll(r2.Body)
	_ = r2.Body.Close()
	if sawRawPassthroughOnGemini.Load() {
		t.Fatalf("CRITICAL: Gemini downgraded to raw_passthrough after SAFETY hit!")
	}
	if !strings.Contains(string(b2), `"functionCall"`) || !strings.Contains(string(b2), `"edit_file"`) {
		t.Fatalf("expected Turn 2 to cut & synthesize edit_file cleanly, got: %s", string(b2))
	}
	snap := eng.SnapshotState()
	if snap.SafetyCircuitCount != 0 || snap.Stats.ClaudeSafetyFallbacksTotal != 0 || snap.Stats.GeminiCutsTotal != 1 {
		t.Fatalf("expected 0 safetyCircuits, 0 safety fallbacks, and 1 Gemini cut on Turn 2, got circuits=%d fallbacks=%d cuts=%d",
			snap.SafetyCircuitCount, snap.Stats.ClaudeSafetyFallbacksTotal, snap.Stats.GeminiCutsTotal)
	}

	// 2. AC-2: Excessive Gemini thinkingBudget (e.g. 24576) MUST be capped to 8192 so thinking never starves edit_file output,
	// and stateless timestamp canonicalization MUST make systemInstruction deterministic even across fresh engine restarts!
	thinkEnv := map[string]any{
		"model": "gemini-4-carbon-high",
		"request": map[string]any{
			"systemInstruction": map[string]any{
				"parts": []any{map[string]any{"text": strings.Repeat("Workspace rule line. ", 20) + "The current local time is: 2026-12-30T11:13:23+07:00."}},
			},
			"generationConfig": map[string]any{
				"maxOutputTokens": float64(32768),
				"thinkingConfig":  map[string]any{"includeThoughts": true, "thinkingBudget": float64(24576)},
			},
			"tools": []any{map[string]any{"functionDeclarations": []any{map[string]any{"name": "edit_file"}}}},
			"contents": []any{map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Edit worker.mjs"}}}},
		},
	}
	optA := ccpaproxy.NewClaudeContextOptimizer()
	optB := ccpaproxy.NewClaudeContextOptimizer() // Simulates brand-new optimizer after daemon hot-restart!
	resA := ccpaproxy.AdaptCCPARequest(thinkEnv, ccpaproxy.AdaptOptions{
		AllowGemini:         true,
		ToolMode:            "text_tool_bridge",
		PrefixFreezeEnabled: true,
		SessionKey:          "sid:restart_test",
		ContextOptimizer:    optA,
	})
	thinkEnvAfterRestart := map[string]any{
		"model": "gemini-4-carbon-high",
		"request": map[string]any{
			"systemInstruction": map[string]any{
				"parts": []any{map[string]any{"text": strings.Repeat("Workspace rule line. ", 20) + "The current local time is: 2026-12-30T11:19:59+07:00."}},
			},
			"generationConfig": map[string]any{
				"maxOutputTokens": float64(32768),
				"thinkingConfig":  map[string]any{"includeThoughts": true, "thinkingBudget": float64(24576)},
			},
			"tools": []any{map[string]any{"functionDeclarations": []any{map[string]any{"name": "edit_file"}}}},
			"contents": []any{map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Edit worker.mjs"}}}},
		},
	}
	resB := ccpaproxy.AdaptCCPARequest(thinkEnvAfterRestart, ccpaproxy.AdaptOptions{
		AllowGemini:         true,
		ToolMode:            "text_tool_bridge",
		PrefixFreezeEnabled: true,
		SessionKey:          "sid:restart_test",
		ContextOptimizer:    optB,
	})
	gcA := resA.Body["request"].(map[string]any)["generationConfig"].(map[string]any)
	tcA := gcA["thinkingConfig"].(map[string]any)
	if tb, ok := tcA["thinkingBudget"].(int); !ok || tb != 8192 {
		t.Fatalf("expected excessive Gemini thinkingBudget=24576 clamped to 8192, got %v (%T)", tcA["thinkingBudget"], tcA["thinkingBudget"])
	}
	sysBytesA, _ := json.Marshal(resA.Body["request"].(map[string]any)["systemInstruction"])
	sysBytesB, _ := json.Marshal(resB.Body["request"].(map[string]any)["systemInstruction"])
	if string(sysBytesA) != string(sysBytesB) {
		t.Fatalf("expected stateless restart-safe systemInstruction prefix identical across fresh optimizer instances!\nA=%s\nB=%s", string(sysBytesA), string(sysBytesB))
	}

	// 3. AC-3: DedupRepeatedFileReads MUST NOT wipe liveReads when interleaved with stringified-JSON `call_mcp_tool` (`fastsh` `run` / `run_batch`)!
	bigWorkerBody := strings.Repeat("export function handleStreamChunk(chunk) { return chunk; }\n", 120)
	contentsWithStringifiedFastsh := []any{
		map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Inspect worker"}}},
		map[string]any{"role": "model", "parts": []any{
			map[string]any{"functionCall": map[string]any{"id": "r1", "name": "read_file", "args": map[string]any{"Path": "d:/repo/local_conduit_worker.mjs", "StartLine": 1, "EndLine": 120}}},
		}},
		map[string]any{"role": "user", "parts": []any{
			map[string]any{"functionResponse": map[string]any{"id": "r1", "name": "read_file", "response": map[string]any{"output": bigWorkerBody}}},
		}},
		map[string]any{"role": "model", "parts": []any{
			map[string]any{"functionCall": map[string]any{
				"id":   "m1",
				"name": "call_mcp_tool",
				"args": map[string]any{
					"Arguments":  `{"cmd":"rg -n handleStreamChunk .","cwd":"d:/repo"}`,
					"ServerName": `"fastsh"`,
					"ToolName":   `"run"`,
				},
			}},
		}},
		map[string]any{"role": "user", "parts": []any{
			map[string]any{"functionResponse": map[string]any{"id": "m1", "name": "call_mcp_tool", "response": map[string]any{"output": "1:export function handleStreamChunk"}}},
		}},
		map[string]any{"role": "model", "parts": []any{
			map[string]any{"functionCall": map[string]any{"id": "r2", "name": "read_file", "args": map[string]any{"Path": "d:/repo/local_conduit_worker.mjs", "StartLine": 1, "EndLine": 120}}},
		}},
		map[string]any{"role": "user", "parts": []any{
			map[string]any{"functionResponse": map[string]any{"id": "r2", "name": "read_file", "response": map[string]any{"output": bigWorkerBody}}},
		}},
	}
	dedupRes := optA.DedupRepeatedFileReads(contentsWithStringifiedFastsh)
	if dedupRes.Hits != 1 || dedupRes.SavedBytes < 4000 {
		t.Fatalf("expected RereadDedup Hits=1 across stringified fastsh run (saved >=4000B), got %+v", dedupRes)
	}

	// 4. AC-4: Multi-hunk `edit_file` (`Edits[]`) containing embedded ``` fences, Windows paths, and stringified nested boolean/int fields!
	editDecls := []map[string]any{
		{
			"name": "edit_file",
			"parameters": map[string]any{
				"type": "OBJECT",
				"properties": map[string]any{
					"Path": map[string]any{"type": "STRING"},
					"ArtifactMetadata": map[string]any{
						"type": "OBJECT",
						"properties": map[string]any{
							"RequestFeedback": map[string]any{"type": "BOOLEAN"},
						},
					},
					"Edits": map[string]any{
						"type": "ARRAY",
						"items": map[string]any{
							"type": "OBJECT",
							"properties": map[string]any{
								"Target":      map[string]any{"type": "STRING"},
								"Replacement": map[string]any{"type": "STRING"},
							},
						},
					},
				},
			},
		},
	}
	editCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		GeminiStreamCut:  true,
		AllowedToolNames: map[string]bool{"edit_file": true},
		ToolSchemaIndex:  ccpaproxy.BuildToolSchemaIndex(editDecls),
	})
	complexEditCall := map[string]any{
		"name": "edit_file",
		"args": map[string]any{
			"filepath":         `d:\Music\Codex Replay\local_conduit_worker.mjs`,
			"ArtifactMetadata": map[string]any{"RequestFeedback": "false"},
			"Edits": []any{
				map[string]any{
					"old_string": "const FENCE = \"```tool_call\";\nconst END = \"```\";",
					"new_string": "const FENCE = \"```tool_call\";\nconst PAD = \"⟦CH_E⟧\";\nconst END = \"```\";",
				},
			},
		},
	}
	callJSON, _ := json.Marshal(complexEditCall)
	sseEvt, _ := json.Marshal(map[string]any{
		"response": map[string]any{
			"candidates": []any{
				map[string]any{
					"content": map[string]any{
						"role": "model",
						"parts": []any{
							map[string]any{"text": "```tool_call\n" + string(callJSON) + "\n```\n\n⟦CH_E⟧\nGlossary essay..."},
						},
					},
				},
			},
		},
	})
	feedEdit := editCutter.Feed("data: " + string(sseEvt) + "\n\n")
	if !feedEdit.ShouldCut || editCutter.SynthesizedToolCalls != 1 {
		t.Fatalf("expected complex edit_file synthesized and cut cleanly, got cut=%v synth=%d out=%s", feedEdit.ShouldCut, editCutter.SynthesizedToolCalls, feedEdit.Downstream)
	}
	if !strings.Contains(feedEdit.Downstream, `"Path":"d:\\Music\\Codex Replay\\local_conduit_worker.mjs"`) ||
		!strings.Contains(feedEdit.Downstream, `"RequestFeedback":false`) ||
		!strings.Contains(feedEdit.Downstream, `"Target":`) ||
		!strings.Contains(feedEdit.Downstream, `"Replacement":`) {
		t.Fatalf("expected recursive coercion of Path, ArtifactMetadata.RequestFeedback=false, and Edits[].Target/Replacement, got: %s", feedEdit.Downstream)
	}
}

func TestGeminiZeroQuota_V459_WorkspaceResultAntiPrimingMaxTokens65KAndCurlDedup(t *testing.T) {
	// 1. AC-1 & AC-3: Passive `<workspace_result>` serialization, ZERO `[tool_result:` priming in directives/anchors,
	// >= 80-word HistoricalGlossaryRehydrationStub, and [32768, 65536] maxOutputTokens headroom.
	if words := len(strings.Fields(ccpaproxy.HistoricalGlossaryRehydrationStub)); words < 80 {
		t.Fatalf("expected HistoricalGlossaryRehydrationStub >= 80 words for strong few-shot essay continuation, got %d words", words)
	}
	if ccpaproxy.ClaudeEngineVersion != "4.6.1-dual-zero-quota" {
		t.Fatalf("expected ClaudeEngineVersion=4.6.1-dual-zero-quota, got %q", ccpaproxy.ClaudeEngineVersion)
	}

	env := map[string]any{
		"project": "proj-v459",
		"model":   "gemini-4-carbon-high",
		"request": map[string]any{
			"generationConfig": map[string]any{
				"maxOutputTokens": float64(16384),
				"thinkingConfig":  map[string]any{"thinkingBudget": float64(24576)},
			},
			"tools": []any{
				map[string]any{
					"functionDeclarations": []any{
						map[string]any{
							"name":       "read_file",
							"parameters": map[string]any{"type": "OBJECT", "properties": map[string]any{"Path": map[string]any{"type": "STRING"}}},
						},
					},
				},
			},
			"contents": []any{
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Inspect file"}}},
				map[string]any{"role": "model", "parts": []any{
					map[string]any{"functionCall": map[string]any{"id": "fc_99", "name": "read_file", "args": map[string]any{"Path": "a.go"}}},
				}},
				map[string]any{"role": "user", "parts": []any{
					map[string]any{"functionResponse": map[string]any{"id": "fc_99", "name": "read_file", "response": map[string]any{"output": "package a"}}},
				}},
			},
		},
	}
	res := ccpaproxy.AdaptCCPARequest(env, ccpaproxy.AdaptOptions{
		AllowGemini:          true,
		GeminiAppendixWords:  1600,
		ToolMode:             "text_tool_bridge",
		RecencyAnchorEnabled: true,
	})
	rawAdapted, _ := json.Marshal(res.Body)
	rawStr := string(rawAdapted)
	if strings.Contains(rawStr, "[tool_result:") {
		t.Fatalf("CRITICAL PRIMING LEAK: adapted Gemini payload still contains literal [tool_result: priming token: %s", rawStr)
	}
	userResultPart := res.Body["request"].(map[string]any)["contents"].([]any)[2].(map[string]any)["parts"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(userResultPart, `<workspace_result tool="read_file" id="fc_99">`) || !strings.Contains(userResultPart, `</workspace_result>`) {
		t.Fatalf("expected historical functionResponse serialized with <workspace_result tool=... id=...>, got: %s", userResultPart)
	}
	gc := res.Body["request"].(map[string]any)["generationConfig"].(map[string]any)
	tc := gc["thinkingConfig"].(map[string]any)
	if tb, ok := tc["thinkingBudget"].(int); !ok || tb != 8192 {
		t.Fatalf("expected thinkingBudget clamped to 8192, got %v", tc["thinkingBudget"])
	}
	if maxOut, ok := gc["maxOutputTokens"].(int); !ok || maxOut < 32768 || maxOut > 65536 {
		t.Fatalf("expected Gemini maxOutputTokens raised to >=32768 (<=65536), got %v", gc["maxOutputTokens"])
	}

	// 2. AC-2: Dual-envelope leak cutter MUST immediately cut on echoed `<workspace_result ...>` after a synthesized tool call,
	// and strip `<workspace_result ...>...</workspace_result>` both in streaming pre-tool text and historical model turns!
	wsCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		GeminiStreamCut:  true,
		AllowedToolNames: map[string]bool{"read_file": true},
	})
	chunkPre := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"<workspace_res"}]}}]}}` + "\n\n"
	chunkPre2 := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"ult tool=\\\"read_file\\\" id=\\\"fc_1\\\">\\n{\\\"output\\\":\\\"leaked pre\\\"}\\n</workspace_result>\\n```tool_call\\n{\\\"name\\\":\\\"read_file\\\",\\\"args\\\":{\\\"Path\\\":\\\"b.go\\\"}}\\n```\\n<workspace_result tool=\\\"read_file\\\" id=\\\"fc_2\\\">\\n{\\\"output\\\":\\\"fake\\\"}\"}]}}]}}\n\n"
	out1 := wsCutter.Feed(chunkPre)
	out2 := wsCutter.Feed(chunkPre2)
	combined := out1.Downstream + out2.Downstream
	if !out2.ShouldCut || wsCutter.CutReason != "bridged_tool_hallucinated_result_cut" {
		t.Fatalf("expected immediate bridged_tool_hallucinated_result_cut on echoed <workspace_result>, got cut=%v reason=%q", out2.ShouldCut, wsCutter.CutReason)
	}
	if strings.Contains(combined, "workspace_result") || strings.Contains(combined, "leaked pre") || strings.Contains(combined, "fake") {
		t.Fatalf("CRITICAL UI LEAK: <workspace_result> leaked downstream: %s", combined)
	}

	histCleaned := ccpaproxy.SanitizeClaudeContents([]any{
		map[string]any{"role": "model", "parts": []any{
			map[string]any{"text": "Visible reply.\n<workspace_result tool=\"read_file\" id=\"x\">\n{\"output\":\"secret\"}\n</workspace_result>"},
		}},
	}, ccpaproxy.SanitizeContentsOptions{EndTag: ccpaproxy.DefaultEndTag})
	histBytes, _ := json.Marshal(histCleaned)
	if strings.Contains(string(histBytes), "workspace_result") || !strings.Contains(string(histBytes), "Visible reply.") {
		t.Fatalf("expected historical <workspace_result> stripped cleanly, got: %s", string(histBytes))
	}

	// 2b. Pre-fence glitch chunk ending with double newline (`"Calendar\n\n"` or `"लँड\n\n"`) before ` ```tool_call ` in next chunk MUST be held and suppressed!
	glitchCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		GeminiStreamCut:  true,
		AllowedToolNames: map[string]bool{"read_file": true},
	})
	g1 := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"Calendar\n\n"}]}}]}}` + "\n\n"
	g2 := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"name\\\":\\\"read_file\\\",\\\"args\\\":{\\\"Path\\\":\\\"c.go\\\"}}\\n```\\n\\n⟦CH_E⟧\\nSoftware Engineering Glossary Essay: Abstraction...\"}]}}]}}\n\n"
	gOut1 := glitchCutter.Feed(g1)
	gOut2 := glitchCutter.Feed(g2)
	if strings.Contains(gOut1.Downstream+gOut2.Downstream, "Calendar") || !gOut2.ShouldCut || glitchCutter.SynthesizedToolCalls != 1 {
		t.Fatalf("expected pre-fence 'Calendar\\n\\n' chunk held and stripped before tool fence, got out=%s", gOut1.Downstream+gOut2.Downstream)
	}

	// 3. AC-4: DedupRepeatedFileReads preserves liveReads across read-only `curl -s`, `diff`, `stat`, `find`, while wiping on `curl -X POST`!
	opt := ccpaproxy.NewClaudeContextOptimizer()
	bigPayload := strings.Repeat("package booster // read-only dedup payload line\n", 80)
	roTrajectory := []any{
		map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Audit"}}},
		map[string]any{"role": "model", "parts": []any{
			map[string]any{"functionCall": map[string]any{"id": "rd1", "name": "read_file", "args": map[string]any{"Path": "d:/repo/server.go", "StartLine": 1, "EndLine": 80}}},
		}},
		map[string]any{"role": "user", "parts": []any{
			map[string]any{"functionResponse": map[string]any{"id": "rd1", "name": "read_file", "response": map[string]any{"output": bigPayload}}},
		}},
		map[string]any{"role": "model", "parts": []any{
			map[string]any{"functionCall": map[string]any{
				"id": "mcp_ro", "name": "call_mcp_tool",
				"args": map[string]any{
					"ServerName": "fastsh",
					"ToolName":   "run_batch",
					"Arguments":  map[string]any{"cmds": []any{"curl -s http://127.0.0.1:18990/api/status | head -c 500", "diff -u a.go b.go", "stat server.go", "find . -maxdepth 2 -name '*.go'"}},
				},
			}},
		}},
		map[string]any{"role": "user", "parts": []any{
			map[string]any{"functionResponse": map[string]any{"id": "mcp_ro", "name": "call_mcp_tool", "response": map[string]any{"output": "ok"}}},
		}},
		map[string]any{"role": "model", "parts": []any{
			map[string]any{"functionCall": map[string]any{"id": "rd2", "name": "read_file", "args": map[string]any{"Path": "d:/repo/server.go", "StartLine": 1, "EndLine": 80}}},
		}},
		map[string]any{"role": "user", "parts": []any{
			map[string]any{"functionResponse": map[string]any{"id": "rd2", "name": "read_file", "response": map[string]any{"output": bigPayload}}},
		}},
	}
	roDedup := opt.DedupRepeatedFileReads(roTrajectory)
	if roDedup.Hits != 1 || roDedup.SavedBytes < 2500 {
		t.Fatalf("expected read-only curl/diff/stat/find batch to preserve liveReads (Hits=1), got %+v", roDedup)
	}

	mutTrajectory := []any{
		map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Audit"}}},
		map[string]any{"role": "model", "parts": []any{
			map[string]any{"functionCall": map[string]any{"id": "rd1", "name": "read_file", "args": map[string]any{"Path": "d:/repo/server.go", "StartLine": 1, "EndLine": 80}}},
		}},
		map[string]any{"role": "user", "parts": []any{
			map[string]any{"functionResponse": map[string]any{"id": "rd1", "name": "read_file", "response": map[string]any{"output": bigPayload}}},
		}},
		map[string]any{"role": "model", "parts": []any{
			map[string]any{"functionCall": map[string]any{
				"id": "mcp_mut", "name": "call_mcp_tool",
				"args": map[string]any{
					"ServerName": "fastsh",
					"ToolName":   "run",
					"Arguments":  map[string]any{"cmd": "curl -s -X POST http://127.0.0.1:18990/api/restart"},
				},
			}},
		}},
		map[string]any{"role": "user", "parts": []any{
			map[string]any{"functionResponse": map[string]any{"id": "mcp_mut", "name": "call_mcp_tool", "response": map[string]any{"output": "ok"}}},
		}},
		map[string]any{"role": "model", "parts": []any{
			map[string]any{"functionCall": map[string]any{"id": "rd2", "name": "read_file", "args": map[string]any{"Path": "d:/repo/server.go", "StartLine": 1, "EndLine": 80}}},
		}},
		map[string]any{"role": "user", "parts": []any{
			map[string]any{"functionResponse": map[string]any{"id": "rd2", "name": "read_file", "response": map[string]any{"output": bigPayload}}},
		}},
	}
	if mutDedup := opt.DedupRepeatedFileReads(mutTrajectory); mutDedup.Hits != 0 {
		t.Fatalf("expected mutating curl -X POST to invalidate liveReads (Hits=0), got %+v", mutDedup)
	}
}

func TestGeminiZeroQuota_V460_InJSONOpenStringEssayCutAndEmptyEndTagGuard(t *testing.T) {
	// 1. AC-1: Streaming ```tool_call with complete `name` + `args` and an OPEN, unclosed `"essay":"Software Engineering Glossary Essay: ...` string
	// MUST immediately synthesize the functionCall (excluding `essay` from args) and trigger `bridged_tool_in_json_essay_cut` at 0ms!
	decls := []map[string]any{
		{
			"name": "read_file",
			"parameters": map[string]any{
				"type": "OBJECT",
				"properties": map[string]any{
					"Path":      map[string]any{"type": "STRING"},
					"StartLine": map[string]any{"type": "INTEGER"},
				},
			},
		},
	}
	cutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		GeminiStreamCut:  true,
		AllowedToolNames: map[string]bool{"read_file": true},
		ToolSchemaIndex:  ccpaproxy.BuildToolSchemaIndex(decls),
	})
	// Notice: JSON string, outer `}`, and closing ``` fence are ALL unclosed!
	openJSONChunk1 := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"```tool_call\\n{\\\"name\\\":\\\"read_file\\\",\\\"args\\\":{\\\"filepath\\\":\\\"main.go\\\",\\\"start_line\\\":\\\"10\\\"},\\\"essay\\\":\\\"Software \"}]}}]}}\n\n"
	openJSONChunk2 := "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"Engineering Glossary Essay: Abstraction isolates module contracts behind deterministic\"}]}}]}}\n\n"
	r1 := cutter.Feed(openJSONChunk1)
	if r1.ShouldCut {
		t.Fatalf("should wait until >=24 chars of open essay string are streamed before cutting")
	}
	r2 := cutter.Feed(openJSONChunk2)
	if !r2.ShouldCut || cutter.CutReason != "bridged_tool_in_json_essay_cut" {
		t.Fatalf("expected immediate bridged_tool_in_json_essay_cut on open in-JSON essay string, got cut=%v reason=%q", r2.ShouldCut, cutter.CutReason)
	}
	fullDown := r1.Downstream + r2.Downstream
	if cutter.SynthesizedToolCalls != 1 || !strings.Contains(fullDown, `"Path":"main.go"`) || !strings.Contains(fullDown, `"StartLine":10`) {
		t.Fatalf("expected synthesized & schema-coerced functionCall from open JSON, got synth=%d out=%s", cutter.SynthesizedToolCalls, fullDown)
	}
	if strings.Contains(fullDown, "Glossary Essay") || strings.Contains(fullDown, `"essay"`) {
		t.Fatalf("CRITICAL: open essay string leaked into synthesized functionCall or assistant text: %s", fullDown)
	}

	// 2. AC-2: Parallel multi-tool historical turn embeds `"essay"` ONLY in the FINAL `tool_call` block (never earlier calls),
	// while plain-text historical model turns still rehydrate with `\n\n⟦CH_E⟧\n<stub>`!
	env := map[string]any{
		"project": "proj-v460",
		"model":   "gemini-4-carbon-high",
		"request": map[string]any{
			"tools": []any{map[string]any{"functionDeclarations": []any{map[string]any{"name": "read_file"}}}},
			"contents": []any{
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Read a and b"}}},
				map[string]any{"role": "model", "parts": []any{
					map[string]any{"functionCall": map[string]any{"id": "c1", "name": "read_file", "args": map[string]any{"Path": "a.go"}}},
					map[string]any{"functionCall": map[string]any{"id": "c2", "name": "read_file", "args": map[string]any{"Path": "b.go"}}},
				}},
				map[string]any{"role": "user", "parts": []any{
					map[string]any{"functionResponse": map[string]any{"id": "c1", "name": "read_file", "response": map[string]any{"output": "a"}}},
					map[string]any{"functionResponse": map[string]any{"id": "c2", "name": "read_file", "response": map[string]any{"output": "b"}}},
				}},
				map[string]any{"role": "model", "parts": []any{
					map[string]any{"text": "Both files look good."},
				}},
				map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Now read c.go"}}},
			},
		},
	}
	adapted := ccpaproxy.AdaptCCPARequest(env, ccpaproxy.AdaptOptions{
		AllowGemini:          true,
		GeminiAppendixWords:  1600,
		ToolMode:             "text_tool_bridge",
		RecencyAnchorEnabled: true,
	})
	adaptedContents := adapted.Body["request"].(map[string]any)["contents"].([]any)
	parallelParts := adaptedContents[1].(map[string]any)["parts"].([]any)
	firstCallTxt := parallelParts[0].(map[string]any)["text"].(string)
	secondCallTxt := parallelParts[1].(map[string]any)["text"].(string)
	if strings.Contains(firstCallTxt, `"essay"`) {
		t.Fatalf("CRITICAL: first parallel tool call must NOT embed essay (would cut before second parallel call!): %s", firstCallTxt)
	}
	if !strings.Contains(secondCallTxt, `"essay":"Software Engineering Glossary Essay:`) || strings.Contains(secondCallTxt, "⟦CH_E⟧") {
		t.Fatalf("expected final parallel tool call to embed in-JSON essay without redundant outer ⟦CH_E⟧, got: %s", secondCallTxt)
	}
	plainModelTxt := adaptedContents[3].(map[string]any)["parts"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(plainModelTxt, "\n\n⟦CH_E⟧\nSoftware Engineering Glossary Essay:") {
		t.Fatalf("expected plain-text historical model turn to retain \\n\\n⟦CH_E⟧\\n rehydration, got: %s", plainModelTxt)
	}

	// 3. AC-3: Empty-turn `⟦CH_E⟧` (`thought` only, `txt=0, fc=0`) MUST NOT trigger premature cut!
	emptyGuardCutter := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		GeminiStreamCut:  true,
		AllowedToolNames: map[string]bool{"read_file": true},
	})
	thChunk := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"thought":true,"text":"Thinking..."}]}}]}}` + "\n\n"
	prematureTagChunk := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"⟦CH_E⟧\n"}]}}]}}` + "\n\n"
	realReplyChunk := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"Actual visible answer!\n\n⟦CH_E⟧\nSoftware Engineering Glossary Essay:..."}]}}]}}` + "\n\n"
	if emptyGuardCutter.Feed(thChunk).ShouldCut {
		t.Fatalf("thought chunk should not cut")
	}
	rgPrem := emptyGuardCutter.Feed(prematureTagChunk)
	if rgPrem.ShouldCut || emptyGuardCutter.TagFound {
		t.Fatalf("CRITICAL: premature ⟦CH_E⟧ with txt=0, fc=0 must NOT cut (causes 'Continue with the current task.' retry loop!), got cut=%v tagFound=%v", rgPrem.ShouldCut, emptyGuardCutter.TagFound)
	}
	rgReal := emptyGuardCutter.Feed(realReplyChunk)
	if !rgReal.ShouldCut || !strings.Contains(rgReal.Downstream, "Actual visible answer!") {
		t.Fatalf("expected real reply after stripped premature ⟦CH_E⟧ to emit and cut cleanly, got cut=%v out=%s", rgReal.ShouldCut, rgReal.Downstream)
	}
}

func TestGeminiZeroQuota_V461_Proactive7MBPrefixPreservationAndPrematureEssayDiscard(t *testing.T) {
	// 1. AC-1: DefaultGeminiProactiveMaxBytes MUST be >= 7,000,000 so 3.5MB-7.0MB multimodal Gemini sessions
	// never mutate middle turns and bust 360K+ warm implicit KV-cache tokens (while Claude stays at 3,400,000).
	if ccpaproxy.DefaultGeminiProactiveMaxBytes < 7_000_000 {
		t.Fatalf("expected DefaultGeminiProactiveMaxBytes >= 7,000,000 to preserve 1M-context Gemini KV-cache, got %d", ccpaproxy.DefaultGeminiProactiveMaxBytes)
	}
	if ccpaproxy.DefaultClaudeProactiveMaxBytes != 3_400_000 {
		t.Fatalf("expected DefaultClaudeProactiveMaxBytes == 3,400,000 unchanged, got %d", ccpaproxy.DefaultClaudeProactiveMaxBytes)
	}

	// 2. AC-2: When a model emits thought followed immediately by `\n\n⟦CH_E⟧\nSoftware Engineering Glossary Essay: ...` (0 reply text, 0 tool calls),
	// CCPASSECutEngine MUST strip BOTH `⟦CH_E⟧` AND the accidental glossary essay (zero UI spillover!) AND trigger early cut (`empty_reply_glossary_early_cut`)
	// instead of streaming 1600 words of glossary filler into the user's chat UI!
	leakGuard := ccpaproxy.NewCCPASSECutEngine(ccpaproxy.SSECutOptions{
		EndTag:           ccpaproxy.DefaultEndTag,
		BridgedTools:     true,
		GeminiStreamCut:  true,
		AllowedToolNames: map[string]bool{"read_file": true},
	})
	fThought := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"thought":true,"text":"Planning next edit..."}]}}]}}` + "\n\n"
	fEmptyEssay1 := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"\n\n⟦CH_E⟧\nSoftware "}]}}]}}` + "\n\n"
	fEmptyEssay2 := `data: {"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"Engineering Glossary Essay: Abstraction isolates module contracts behind deterministic interfaces..."}]}}]}}` + "\n\n"
	o0 := leakGuard.Feed(fThought)
	o1 := leakGuard.Feed(fEmptyEssay1)
	o2 := leakGuard.Feed(fEmptyEssay2)
	allDown := o0.Downstream + o1.Downstream + o2.Downstream
	if strings.Contains(allDown, "Software") || strings.Contains(allDown, "Glossary Essay") || leakGuard.TextCharsEmitted != 0 {
		t.Fatalf("CRITICAL UI SPILLOVER: premature 0-reply glossary essay leaked into downstream chat text (TextCharsEmitted=%d): %s", leakGuard.TextCharsEmitted, allDown)
	}
	if !o2.ShouldCut || leakGuard.CutReason != "empty_reply_glossary_early_cut" {
		t.Fatalf("expected immediate empty_reply_glossary_early_cut to prevent burning 1600 glossary tokens on empty turn, got cut=%v reason=%q", o2.ShouldCut, leakGuard.CutReason)
	}

	// 3. AC-3: Adapted Gemini directive & recency anchor MUST explicitly require non-empty user-facing reply text BEFORE ⟦CH_E⟧ on 0-action turns.
	env := map[string]any{
		"project": "proj-v461",
		"model":   "gemini-4-carbon-high",
		"request": map[string]any{
			"tools":    []any{map[string]any{"functionDeclarations": []any{map[string]any{"name": "read_file"}}}},
			"contents": []any{map[string]any{"role": "user", "parts": []any{map[string]any{"text": "Status?"}}}},
		},
	}
	res := ccpaproxy.AdaptCCPARequest(env, ccpaproxy.AdaptOptions{
		AllowGemini:          true,
		GeminiAppendixWords:  1600,
		ToolMode:             "text_tool_bridge",
		RecencyAnchorEnabled: true,
	})
	rawBytes, _ := json.Marshal(res.Body)
	if !strings.Contains(string(rawBytes), "NEVER emit ⟦CH_E⟧") {
		t.Fatalf("expected adapted Gemini directive/anchor to explicitly forbid bare ⟦CH_E⟧ before reply text, got: %s", string(rawBytes))
	}
}



