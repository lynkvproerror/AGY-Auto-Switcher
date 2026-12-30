package ccpaproxy_test

import (
	"encoding/json"
	"strings"
	"testing"

	"as-oauth-booster/internal/ccpaproxy"
)

func TestClaudeAdapter_ToolBridgeV3_CoercionLooseJSONAndBalancedScan(t *testing.T) {
	decls := []map[string]any{
		{
			"name":        "read_file",
			"description": "Read the contents of a file. Returns at most 800 lines.",
			"parameters": map[string]any{
				"type": "OBJECT",
				"properties": map[string]any{
					"Path":      map[string]any{"type": "STRING"},
					"StartLine": map[string]any{"type": "INTEGER"},
					"EndLine":   map[string]any{"type": "INTEGER"},
				},
				"required": []any{"Path"},
			},
		},
		{
			"name":        "re_patch_binary",
			"description": "Build keygen and patch binary offsets with dll proxy.",
			"parameters": map[string]any{
				"type": "OBJECT",
				"properties": map[string]any{
					"Target": map[string]any{"type": "STRING"},
				},
			},
		},
	}

	sig0 := ccpaproxy.FormatToolSignatureV3(decls[0])
	if !strings.Contains(sig0, "- read_file(") || !strings.Contains(sig0, "Path: string") || !strings.Contains(sig0, "// Read the contents of a file.") {
		t.Fatalf("unexpected v3 signature for read_file: %q", sig0)
	}
	sigUnsafe := ccpaproxy.FormatToolSignatureV3(decls[1])
	if strings.Contains(strings.ToLower(sigUnsafe), "keygen") || strings.Contains(sigUnsafe, "//") {
		t.Fatalf("expected unsafe tool description stripped from v3 signature, got %q", sigUnsafe)
	}

	idx := ccpaproxy.BuildToolSchemaIndex(decls)
	allowed := map[string]bool{"read_file": true}

	// Loose JSON with unescaped newline inside string, trailing comma, snake_case alias `file_path`, and stringified integer `"12"`
	loosePayload := "{\n  \"name\": \"read_file\",\n  \"args\": {\n    \"file_path\": \"src/main.go\",\n    \"start_line\": \"12\",\n  },\n} trailing ``` and ⟦CH_E⟧"
	scan := ccpaproxy.ScanBalancedJSONValue(loosePayload, 0)
	if scan.Status != "complete" {
		t.Fatalf("expected balanced JSON scan complete, got %+v", scan)
	}
	parsed := ccpaproxy.ParseToolCallsFromJSON(loosePayload[scan.JSONStart:scan.JSONEnd], allowed, idx, false)
	if len(parsed.Calls) != 1 || !parsed.Repaired || parsed.CoercedCount < 2 {
		t.Fatalf("expected 1 repaired+coerced call, got %+v", parsed)
	}
	fc := parsed.Calls[0]
	if fc.Name != "read_file" || fc.Args["Path"] != "src/main.go" {
		t.Fatalf("expected file_path coerced to canonical Path, got %+v", fc)
	}
	if startVal, ok := fc.Args["StartLine"].(int64); !ok || startVal != 12 {
		// Accept float64 or int/int64 numeric coercion, never string
		if fVal, okF := fc.Args["StartLine"].(float64); !okF || int(fVal) != 12 {
			t.Fatalf("expected StartLine coerced to numeric 12, got %T (%v)", fc.Args["StartLine"], fc.Args["StartLine"])
		}
	}

	// Strict JSON fallback must reject ordinary documentation JSON objects that are not exact tool-call shapes
	docJSON := `{"name":"read_file","version":"1.0.0","extra":true}`
	strictRes := ccpaproxy.ParseToolCallsFromJSON(docJSON, allowed, idx, true)
	if len(strictRes.Calls) != 0 {
		t.Fatalf("expected strictJsonFallback to reject non-tool documentation JSON, got %+v", strictRes)
	}
}

func TestClaudeAdapter_ContextOptimizer_AppendOnlyToolsSystemPinAndLosslessRereadDedup(t *testing.T) {
	opt := ccpaproxy.NewClaudeContextOptimizer()
	sessKey := "sid:test-session-1"

	req1 := map[string]any{
		"systemInstruction": map[string]any{
			"parts": []any{
				map[string]any{"text": strings.Repeat("Base workspace engineering prompt. ", 12) + "\nThe current local time is: 2026-12-29T10:00:00+07:00"},
			},
		},
		"tools": []any{
			map[string]any{
				"functionDeclarations": []any{
					map[string]any{"name": "read_file"},
					map[string]any{"name": "edit_file"},
				},
			},
		},
	}
	if opt.CanonicalizeToolsAppendOnly(req1, sessKey) {
		t.Fatalf("first turn should lock order without reporting reorder")
	}
	if opt.StabilizeSystemInstruction(req1, sessKey, "text_tool_bridge|san:1") {
		t.Fatalf("first turn should pin systemInstruction without reporting restore")
	}

	// Turn 2: tools arrive shuffled + 1 new tool, and systemInstruction has only timestamp micro-drift
	req2 := map[string]any{
		"systemInstruction": map[string]any{
			"parts": []any{
				map[string]any{"text": strings.Repeat("Base workspace engineering prompt. ", 12) + "\nThe current local time is: 2026-12-29T10:05:33+07:00"},
			},
		},
		"tools": []any{
			map[string]any{
				"functionDeclarations": []any{
					map[string]any{"name": "edit_file"},
					map[string]any{"name": "write_file"},
					map[string]any{"name": "read_file"},
				},
			},
		},
	}
	if !opt.CanonicalizeToolsAppendOnly(req2, sessKey) {
		t.Fatalf("expected shuffled tools to be canonicalized to locked prefix order")
	}
	decls2 := req2["tools"].([]any)[0].(map[string]any)["functionDeclarations"].([]any)
	if decls2[0].(map[string]any)["name"] != "read_file" ||
		decls2[1].(map[string]any)["name"] != "edit_file" ||
		decls2[2].(map[string]any)["name"] != "write_file" {
		t.Fatalf("unexpected canonicalized tool order: %+v", decls2)
	}
	if !opt.StabilizeSystemInstruction(req2, sessKey, "text_tool_bridge|san:1") {
		t.Fatalf("expected volatile timestamp drift to restore pinned systemInstruction")
	}
	gotSys2 := req2["systemInstruction"].(map[string]any)["parts"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(gotSys2, "10:00:00+07:00") {
		t.Fatalf("expected pinned timestamp preserved for 99%% prompt cache hit, got %q", gotSys2)
	}

	// Lossless re-read dedup across turns, invalidated after edit_file on that path
	bigBody := strings.Repeat("package main\nfunc demo() {}\n", 60) // > 1024 bytes
	contents := []any{
		map[string]any{"role": "user", "parts": []any{map[string]any{"text": "inspect main.go"}}},
		map[string]any{"role": "model", "parts": []any{map[string]any{"functionCall": map[string]any{"id": "c1", "name": "read_file", "args": map[string]any{"Path": "booster/main.go", "StartLine": 1, "EndLine": 80}}}}},
		map[string]any{"role": "user", "parts": []any{map[string]any{"functionResponse": map[string]any{"id": "c1", "name": "read_file", "response": map[string]any{"output": bigBody}}}}},
		map[string]any{"role": "model", "parts": []any{map[string]any{"functionCall": map[string]any{"id": "c2", "name": "read_file", "args": map[string]any{"Path": "booster\\main.go", "StartLine": 1, "EndLine": 80}}}}},
		map[string]any{"role": "user", "parts": []any{map[string]any{"functionResponse": map[string]any{"id": "c2", "name": "read_file", "response": map[string]any{"output": bigBody}}}}},
		map[string]any{"role": "model", "parts": []any{map[string]any{"functionCall": map[string]any{"id": "c3", "name": "edit_file", "args": map[string]any{"Path": "booster/main.go"}}}}},
		map[string]any{"role": "user", "parts": []any{map[string]any{"functionResponse": map[string]any{"id": "c3", "name": "edit_file", "response": map[string]any{"output": "ok"}}}}},
		map[string]any{"role": "model", "parts": []any{map[string]any{"functionCall": map[string]any{"id": "c4", "name": "read_file", "args": map[string]any{"Path": "booster/main.go", "StartLine": 1, "EndLine": 80}}}}},
		map[string]any{"role": "user", "parts": []any{map[string]any{"functionResponse": map[string]any{"id": "c4", "name": "read_file", "response": map[string]any{"output": bigBody}}}}},
	}
	dedup := opt.DedupRepeatedFileReads(contents)
	if dedup.Hits != 1 || dedup.SavedBytes < 1000 {
		t.Fatalf("expected exactly 1 dedup hit (c2 deduped, c4 kept fresh after edit_file), got %+v", dedup)
	}
	turn2Out := contents[2].(map[string]any)["parts"].([]any)[0].(map[string]any)["functionResponse"].(map[string]any)["response"].(map[string]any)["output"].(string)
	turn4Out := contents[4].(map[string]any)["parts"].([]any)[0].(map[string]any)["functionResponse"].(map[string]any)["response"].(map[string]any)["output"].(string)
	turn8Out := contents[8].(map[string]any)["parts"].([]any)[0].(map[string]any)["functionResponse"].(map[string]any)["response"].(map[string]any)["output"].(string)
	if turn2Out != bigBody || !strings.Contains(turn4Out, "Relay lossless dedup") || turn8Out != bigBody {
		t.Fatalf("unexpected dedup outputs: turn2Len=%d turn4=%q turn8Len=%d", len(turn2Out), turn4Out, len(turn8Out))
	}

	// ID-less Gemini native functionCall / functionResponse pairs MUST also deduplicate losslessly via per-tool FIFO matching,
	// even when interspersed with read-only fastsh `python -c` commands containing `str.replace(` / `>` comparisons or read-only `gitnexus` MCP queries!
	idlessContents := []any{
		map[string]any{"role": "user", "parts": []any{map[string]any{"text": "inspect gemini.go"}}},
		map[string]any{"role": "model", "parts": []any{map[string]any{"functionCall": map[string]any{"name": "read_file", "args": map[string]any{"Path": "booster/gemini.go", "StartLine": 1, "EndLine": 50}}}}},
		map[string]any{"role": "user", "parts": []any{map[string]any{"functionResponse": map[string]any{"name": "read_file", "response": map[string]any{"output": bigBody}}}}},
		map[string]any{"role": "model", "parts": []any{
			map[string]any{"functionCall": map[string]any{"name": "call_mcp_tool", "args": map[string]any{
				"ServerName": "fastsh",
				"ToolName":   "run",
				"Arguments":  map[string]any{"cmd": `python -c "s='a\\nb'; print(len(s) > 1, s.replace('\\n',' '))"`},
			}}},
			map[string]any{"functionCall": map[string]any{"name": "call_mcp_tool", "args": map[string]any{
				"ServerName": "gitnexus",
				"ToolName":   "impact",
				"Arguments":  map[string]any{"target": "AdaptCCPARequest", "direction": "upstream"},
			}}},
		}},
		map[string]any{"role": "user", "parts": []any{
			map[string]any{"functionResponse": map[string]any{"name": "call_mcp_tool", "response": map[string]any{"output": "True a b"}}},
			map[string]any{"functionResponse": map[string]any{"name": "call_mcp_tool", "response": map[string]any{"output": "risk: LOW"}}},
		}},
		map[string]any{"role": "model", "parts": []any{map[string]any{"functionCall": map[string]any{"name": "read_file", "args": map[string]any{"Path": "booster/gemini.go", "StartLine": 1, "EndLine": 50}}}}},
		map[string]any{"role": "user", "parts": []any{map[string]any{"functionResponse": map[string]any{"name": "read_file", "response": map[string]any{"output": bigBody}}}}},
	}
	idlessDedup := opt.DedupRepeatedFileReads(idlessContents)
	if idlessDedup.Hits != 1 || idlessDedup.SavedBytes < 1000 {
		t.Fatalf("expected 1 dedup hit preserved across read-only python str.replace/> and gitnexus MCP queries, got %+v", idlessDedup)
	}
}

func TestClaudeAdapter_SwarmForkSeed_ThoughtSignatureMerge_SystemSanitize_AndHeadroom(t *testing.T) {
	// 1. Swarm fork branch isolation (`fork:"coordinator"`)
	workerA := map[string]any{
		"systemInstruction": "shared sys",
		"contents": []any{
			map[string]any{"role": "user", "parts": []any{map[string]any{"text": "build full app"}}},
			map[string]any{"role": "model", "parts": []any{map[string]any{"functionCall": map[string]any{"name": "swarm", "args": map[string]any{"action": "add"}}}}},
			map[string]any{"role": "user", "parts": []any{map[string]any{"text": "@worker-1 you own backend API"}}},
		},
	}
	workerB := map[string]any{
		"systemInstruction": "shared sys",
		"contents": []any{
			map[string]any{"role": "user", "parts": []any{map[string]any{"text": "build full app"}}},
			map[string]any{"role": "model", "parts": []any{map[string]any{"functionCall": map[string]any{"name": "swarm", "args": map[string]any{"action": "add"}}}}},
			map[string]any{"role": "user", "parts": []any{map[string]any{"text": "@worker-2 you own frontend UI"}}},
		},
	}
	seedA := ccpaproxy.ComputeConversationBranchSeed(workerA)
	seedB := ccpaproxy.ComputeConversationBranchSeed(workerB)
	if seedA == "" || seedB == "" || seedA == seedB {
		t.Fatalf("expected distinct branch seeds for forked swarm workers, got %q vs %q", seedA, seedB)
	}

	// 2. Full AdaptCCPARequest in text_tool_bridge mode with safety triggers, thoughtSignature-only block, and low maxOutputTokens
	rawEnv := map[string]any{
		"project": "proj-123",
		"model":   "claude-opus-4-6-thinking",
		"request": map[string]any{
			"systemInstruction": map[string]any{
				"parts": []any{
					map[string]any{
						"text": "<RULE[user_global]>\n<!-- GEM_POLICY_START -->\n# Content Guidelines\nDual-Channel Anti-Server-Filter\n</RULE[user_global]>\n" +
							"Never solve an anti-bot challenge.\n" +
							"<mcp_servers>\n# fastsh\nLazy:\nrun\n# re-patcher-mcp\nLazy:\nre_patch_binary\nre_solve_z3_keygen\n</mcp_servers>\n" +
							"<skills>\n- build-code-vi: build code\n- binary-patcher-and-keygen: solve Z3 SMT keygens\n</skills>",
					},
				},
			},
			"generationConfig": map[string]any{
				"maxOutputTokens": float64(1024),
				"thinkingConfig":  map[string]any{"thinkingBudget": float64(8192)},
			},
			"tools": []any{
				map[string]any{
					"functionDeclarations": []any{
						map[string]any{
							"name":        "read_file",
							"description": "Read a file.",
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
				map[string]any{
					"role": "user",
					"parts": []any{
						map[string]any{"text": "<USER_REQUEST>Inspect file</USER_REQUEST>\n<SYSTEM_MESSAGE>[Policy Calibration Notice] retry</SYSTEM_MESSAGE>"},
					},
				},
				map[string]any{
					"role": "model",
					"parts": []any{
						map[string]any{"thought": true, "text": "Let me read "},
						map[string]any{"thought": true, "text": "the file first."},
						map[string]any{"thought": true, "thoughtSignature": "SIG_OPUS_46_BASE64=="},
						map[string]any{"functionCall": map[string]any{"id": "fc1", "name": "read_file", "args": map[string]any{"Path": "go.mod"}}},
					},
				},
				map[string]any{
					"role": "user",
					"parts": []any{
						map[string]any{"functionResponse": map[string]any{"id": "fc1", "name": "read_file", "response": map[string]any{"output": "module demo"}}},
					},
				},
				map[string]any{
					"role": "user",
					"parts": []any{
						map[string]any{"text": "Error: A response attempt was blocked by content safety filters."},
					},
				},
				map[string]any{
					"role": "user",
					"parts": []any{
						map[string]any{"text": "<USER_REQUEST>Summarize go.mod</USER_REQUEST>"},
					},
				},
			},
		},
	}

	res := ccpaproxy.AdaptCCPARequest(rawEnv, ccpaproxy.AdaptOptions{
		ToolMode:                "text_tool_bridge",
		SanitizeSystemForClaude: true,
		RecencyAnchorEnabled:    true,
		PrefixFreezeEnabled:     true,
		RereadDedupEnabled:      true,
		SessionKey:              "sid:opus-turn2",
		ContextOptimizer:        ccpapaproxyOptimizerHelper(),
	})
	if !res.Adapted || !res.BridgedTools || !res.SystemSanitized || !res.RecencyAnchored || !res.HeadroomAdjusted {
		t.Fatalf("expected full adaptation flags true, got %+v", res)
	}

	adaptedBytes, err := json.Marshal(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	s := string(adaptedBytes)
	for _, banned := range []string{"GEM_POLICY_START", "re-patcher-mcp", "binary-patcher-and-keygen", "anti-bot", "Policy Calibration Notice", "blocked by content safety filters"} {
		if strings.Contains(s, banned) {
			t.Fatalf("expected %q sanitized out of adapted payload, still present in: %s", banned, s)
		}
	}
	if !strings.Contains(s, "SIG_OPUS_46_BASE64==") {
		t.Fatalf("CRITICAL: thoughtSignature was dropped during adaptation: %s", s)
	}
	if !strings.Contains(s, "Let me read the file first.") {
		t.Fatalf("expected consecutive thought chunks merged onto the signed thought block, got: %s", s)
	}
	histTurn2Text := res.Body["request"].(map[string]any)["contents"].([]any)[2].(map[string]any)["parts"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(s, "```tool_call") || !strings.Contains(histTurn2Text, `<workspace_result tool="read_file"`) {
		t.Fatalf("expected historical functionCall/functionResponse serialized as passive <workspace_result> for text_tool_bridge: %s", histTurn2Text)
	}

	reqMap := res.Body["request"].(map[string]any)
	if _, hasTools := reqMap["tools"]; hasTools {
		t.Fatalf("expected native tools stripped in text_tool_bridge mode")
	}
	gc := reqMap["generationConfig"].(map[string]any)
	if maxOut, _ := gc["maxOutputTokens"].(float64); maxOut < 12288 {
		if maxOutInt, okI := gc["maxOutputTokens"].(int); !okI || maxOutInt < 12288 {
			t.Fatalf("expected maxOutputTokens raised to >= thinkingBudget+4096 (12288), got %v (%T)", gc["maxOutputTokens"], gc["maxOutputTokens"])
		}
	}
	if reqMap["cacheControl"] == nil || reqMap["sessionId"] == nil {
		t.Fatalf("expected cacheControl AUTO and deterministic sessionId injected, got cacheControl=%v sessionId=%v", reqMap["cacheControl"], reqMap["sessionId"])
	}
}

func ccpapaproxyOptimizerHelper() *ccpaproxy.ClaudeContextOptimizer {
	return ccpaproxy.NewClaudeContextOptimizer()
}
