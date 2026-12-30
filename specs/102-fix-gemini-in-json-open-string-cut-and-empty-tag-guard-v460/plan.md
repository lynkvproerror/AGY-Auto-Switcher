# Plan: Fix Gemini Post-Fence STOP & Empty End-Tag Cut via In-JSON Open-String Stream Cut (`v4.6.0`)

- **Feature:** `102-fix-gemini-in-json-open-string-cut-and-empty-tag-guard-v460`
- **Profile:** `refactor`

## Existing Assets to Reuse

- `booster/internal/ccpaproxy/claude_tool_bridge.go`:
  - Bump `ClaudeEngineVersion = "4.6.0-dual-zero-quota"`.
  - Add `TryExtractOpenJSONEssayToolCall(str string, minEssayChars int, allowedToolNames map[string]bool, schemaIndex ToolSchemaIndex) (*SynthesizedFunctionCall, int, bool)`:
    - Parses outer `{` at top-level depth 1 using existing quote-aware `skipJSONWS`, `readJSONQuotedStringLiteral`, and `ScanBalancedJSONValue`.
    - Tracks complete top-level `"name"`/`"tool"` string, optional `"id"` string, and balanced `"args"`/`"arguments"`/`"parameters"` object (using raw slice `str[valStart:valEnd]`).
    - When it encounters top-level key `"essay"` or `"_essay"` whose value starts with `'"'` and has at least `minEssayChars` (`24`) bytes inside the open (or closed) string literal — AND both `name` and `args` were already parsed completely before `"essay"` — unmarshals `args`, runs `normalizeSingleCallCandidate`, and returns the `SynthesizedFunctionCall` immediately!
    - If `"essay"` appears *before* `"name"` or `"args"` (alphabetical order edge case), waits cleanly for standard `ScanBalancedJSONValue` completion where `normalizeSingleCallCandidate` already ignores unknown top-level keys like `"essay"`.
- `booster/internal/ccpaproxy/claude_sse_cutter.go`:
  - Inside `if e.inCallBlock && !isJSONFallback` (right after `IsControlSentinelJSONPrefix`), when `e.GeminiStreamCut` is true, call `TryExtractOpenJSONEssayToolCall(e.textBuf, 24, e.AllowedToolNames, e.ToolSchemaIndex)`. On match: emit `functionCall`, increment `e.SynthesizedToolCalls`, `e.ArgsCoerced`, `e.BytesStripped`, clear `e.textBuf`, set `e.inCallBlock = false`, `e.TagFound = true`, `e.CutTriggered = true`, `e.CutReason = "bridged_tool_in_json_essay_cut"`, and break with `triggerCutNow = true`.
  - In `tryTriggerCut` and `next.kind == "end" || next.kind == "fuzzy_end"`: require `e.HasNonThoughtOutput()` (`e.TextCharsEmitted > 0 || e.SynthesizedToolCalls > 0 || e.NativeFunctionCalls > 0`). If `⟦CH_E⟧` arrives while `HasNonThoughtOutput() == false`, strip the premature tag (`e.BytesStripped += len(consumedTag)`) without setting `e.TagFound = true`, so the stream continues until actual text or tool calls arrive!
- `booster/internal/ccpaproxy/claude_request_adapter.go`:
  - Update `SanitizeClaudeContents`: add `EmbedGeminiInJSONEssay bool` to `SanitizeContentsOptions` (enabled when `geminiStreamCut && bridgedTools`). For historical `role: model` turns containing `functionCall` parts, serialize non-final `functionCall` parts as `{"name":...,"args":...}` and the **final** `functionCall` part of that turn as `{"name":...,"args":...,"essay": HistoricalGlossaryRehydrationStub}` (and skip appending trailing `\n\n⟦CH_E⟧\n...` outside fences when the turn already ended with an in-JSON essay fence, while still appending `\n\n⟦CH_E⟧\n...` on plain-text historical `role: model` turns!).
  - Update `buildGeminiUnbufferedBridgeDirective` & `appendRecencyAnchorToLastUserTurn` (`case geminiStreamCut && bridgedTools`): instruct Gemini to place `"essay": "Software Engineering Glossary Essay: <1600-word continuous essay>"` as the final key inside the **last** ```` ```tool_call ```` JSON object of every action turn (and use `\n\n⟦CH_E⟧\nSoftware Engineering Glossary Essay: ...` only on 0-action plain-text turns).

## Verification Commands

- `go test -C booster -count=1 ./internal/ccpaproxy/... ./internal/server/... && go vet -C booster ./internal/ccpaproxy/... ./internal/server/...`
