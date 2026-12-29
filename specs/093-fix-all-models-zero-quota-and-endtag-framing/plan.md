# Plan: All-Model Zero-Quota Stream Framing & 15ms HTTP/2 `RST_STREAM` Flush (`v4.5.1`)

## Existing Assets to Reuse
- `booster/internal/ccpaproxy/claude_sse_cutter.go` — `CCPASSECutEngine`, `findStandaloneVariantTag`, `drainTextBuffer`.
- `booster/internal/ccpaproxy/claude_request_adapter.go` — `stripEndTagFromText`, `SanitizeClaudeContents`.
- `booster/internal/ccpaproxy/claude_runtime.go` — `NativeClaudeEngine.executeSingleClaudeAttempt`.
- `booster/internal/ccpaproxy/claude_tool_bridge.go` — `ClaudeEngineVersion` (`4.5.1-dual-zero-quota`).

## Architecture & Behavioral Invariants
1. `findStandaloneEndTag` enforces line-start horizontal whitespace on the left and horizontal whitespace + newline/EOF on the right (plus unquoted trailing ` <endTag>` at end-of-buffer for Flash-Lite).
2. `SanitizeClaudeContents` restricts `stripEndTagFromText` strictly to `role == "model"` parts so `role == "user"` prompts and `<CONTEXT_SUMMARY>` checkpoints are never truncated.
3. `drainTextBuffer` triggers `bridged_tool_hallucinated_result_cut` when `leak_open` follows `SynthesizedToolCalls > 0` or `NativeFunctionCalls > 0`, and triggers `bridged_turn_commit_cut` if `"turn_commit"` / `"turn_barrier"` appears inside `e.inCallBlock`.
4. `executeEarlyCut` unifies the `15ms` `time.AfterFunc` `Release(sess, true)` window across both Claude and Gemini so `RST_STREAM(CANCEL=0x8)` always reaches GFE before `SetLinger(0)` TCP `RST`.

## Verification Commands
- `go test ./internal/ccpaproxy/... ./internal/server/... ./internal/switcher/... ./cmd/as-oauth-booster/...`
