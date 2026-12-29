# Plan: All-Model Zero-Quota Stream Framing, Pre-Commit Preface Runway, and 15ms HTTP/2 `RST_STREAM` Flush (`v4.5.2`)

## Existing Assets to Reuse
- `booster/internal/ccpaproxy/claude_sse_cutter.go` — `CCPASSECutEngine`, `findStandaloneEndTag`, `findStandaloneVariantTag`, `drainTextBuffer`.
- `booster/internal/ccpaproxy/claude_request_adapter.go` — `buildGeminiForcedCommitBridgeDirective`, `buildGeminiForcedCommitTextOnlyDirective`, `appendRecencyAnchorToLastUserTurn`, `stripEndTagFromText`, `SanitizeClaudeContents`.
- `booster/internal/ccpaproxy/claude_runtime.go` — `NativeClaudeEngine.executeSingleClaudeAttempt`.
- `booster/internal/ccpaproxy/claude_tool_bridge.go` — `ClaudeEngineVersion` (`4.5.2-dual-zero-quota`).

## Architecture & Behavioral Invariants
1. `ForcedTurnCommit` directives and recency anchors instruct Gemini to emit a `150`-word plain-text preface paragraph after `⟦CH_E⟧` and before `turn_commit(pad)`, preventing TPU chunk coalescing across text->functionCall transitions.
2. `findStandaloneEndTag` enforces line-start horizontal whitespace on the left and horizontal whitespace + newline/EOF on the right (plus unquoted trailing ` <endTag>` at EOF and post-tool `\n<endTag>Glossary...` without newline).
3. `SanitizeClaudeContents` restricts `stripEndTagFromText` strictly to `role == "model"` parts so `role == "user"` prompts and `<CONTEXT_SUMMARY>` checkpoints are never truncated.
4. `drainTextBuffer` scopes fenced `turn_commit` fast-cut to the current fenced block (`curBlock` up to `closeToken`), and cuts at `0ms` on post-tool `[tool_result:` role-play (`bridged_tool_hallucinated_result_cut`).
5. `executeEarlyCut` unifies the `15ms` `time.AfterFunc` `Release(sess, true)` window across Claude and Gemini.

## Verification Commands
- `go test -C booster ./internal/ccpaproxy/... ./internal/server/... ./internal/switcher/... ./cmd/as-oauth-booster/...`
