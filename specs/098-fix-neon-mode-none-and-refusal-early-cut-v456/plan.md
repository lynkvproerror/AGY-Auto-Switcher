# Plan: Gemini Native-FC Decoder Lock (`mode: "NONE"`) & Early Refusal Stream Termination (`v4.5.6`)

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Pure Go `1.25.7` stdlib (`0` external dependencies).
- **Existing Modules / Schemas:**
  - `booster/internal/ccpaproxy/claude_tool_bridge.go`: `ClaudeEngineVersion`.
  - `booster/internal/ccpaproxy/claude_request_adapter.go`: `AdaptCCPARequest`, `SanitizeClaudeContents` (`ScrubSafetyPoison`).
  - `booster/internal/ccpaproxy/claude_sse_cutter.go`: `CCPASSECutEngine`, `drainTextBuffer`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - All `v4.5.5` unbuffered Gemini text-bridge & Claude zero-quota cut behaviors (`1600`-word default runway, state `v9`, glitch scrubbing, `[tool_result:` cut, `420ms`/`850ms` silence guard, structured JSON passthrough).
  - Normal assistant responses containing `"Sorry"` or `"cannot"` outside deterministic refusal openings must never be false-positive truncated.
- **Structural / Language Changes:**
  - `claude_tool_bridge.go`: Bump `ClaudeEngineVersion = "4.5.6-dual-zero-quota"`.
  - `claude_request_adapter.go`: Set `targetReq["toolConfig"] = map[string]any{"functionCallingConfig": map[string]any{"mode": "NONE"}}` (with `delete(targetReq, "tools")` and `delete(targetReq, "tool_config")`) on `geminiStreamCut` turns; enable `ScrubSafetyPoison: opts.SanitizeSystemForClaude` on both Claude and Gemini `SanitizeClaudeContents` calls so injected `<SYSTEM_MESSAGE>Stop hook blocked termination...` retry loops are neutralized cleanly.
  - `claude_sse_cutter.go`: Add `hasLeadingRefusalPrefix` check in `drainTextBuffer` when `e.GeminiStreamCut && e.SynthesizedToolCalls == 0 && e.NativeFunctionCalls == 0 && e.TextCharsEmitted < 160` so deterministic leading refusal openings emit their initial sentence prefix and immediately trigger `CutReason = "refusal_prefix_early_cut"` before upstream reaches `finishReason: STOP`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:** Eliminate `MALFORMED_FUNCTION_CALL` (`303K` token non-cut + retry) on `Neon XHigh` and prevent `Stop`-hook refusal double-billing on `450K` cold-cache sessions.
- **Rollback Plan:** Revert `098` commit and hot-restart `:18990`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./cmd/as-oauth-booster`
- **Test:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/... ./internal/server/...`
- **Lint:** `go vet -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy/...`

## Risks & Mitigations
- **Trailing user message consisting solely of a scrubbed `<SYSTEM_MESSAGE>Stop hook...`:** Already guarded by `SanitizeClaudeContents` lines 783–795 (`"Continue with the current task."` fallback), tested in `TestAutoCompact_TrailingStopHookSystemNoticeNeverLeavesModelTurnAtEnd`.
