# Plan: Fix Gemini Native Barrier Cut, Tool-Result UI Leak, and Refresh Auto-Prime Bypass

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Pure Go `1.25.7` standard library (`net/http`, `crypto/tls`, `net`, `encoding/json`, `regexp`, `strings`, `testing`).
- **Existing Modules / Schemas:**
  - `booster/internal/ccpaproxy/claude_request_adapter.go`: `AdaptCCPARequest`, `SanitizeClaudeContents`, `injectTurnCommitDeclaration`, `appendRecencyAnchorToLastUserTurn`, `IsGeminiZeroQuotaEligibleModel`.
  - `booster/internal/ccpaproxy/claude_sse_cutter.go`: `CCPASSECutEngine`, `processSSEEventObject`, `drainTextBuffer`, `TurnCommitToolName`.
  - `booster/internal/ccpaproxy/claude_h2_pool.go` & `claude_runtime.go`: `DedicatedH2Session`, `Destroy`, `executeEarlyCut`.
  - `booster/internal/server/server.go` & `booster/internal/switcher/primer.go`: `/api/switcher/refresh-quota` handler and `PrimeUntouchedTimers`.
- **Shared Utilities:** `asMap`, `asSlice`, `asString`, `marshalNoEscapeHTML`, `deepCloneEnvelopeMap`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Anthropic Claude models (`claude-opus-5-5-*`, `claude-sonnet-5-5-*`, `claude-opus-4-6-thinking`, `claude-sonnet-4-6`) MUST keep exact `text_tool_bridge` behavior, system prompt sanitization, `cacheControl`/`sessionId`, and 15ms `RST_STREAM` flush.
  - Image generation (`*image*`, `*banana*`, `*imagen*`, `*veo*`) and tab autocomplete (`tab_*`) models MUST remain 100% untouched passthrough.
  - `BuildFinalUsageMetadata` auto-compact token fidelity (`~512k` checkpoint trigger) MUST remain intact on all synthetic `STOP` frames.
- **Structural / Language Changes:**
  1. **Gemini Native Barrier Protocol (`claude_tool_bridge.go`, `claude_request_adapter.go`):**
     - Define `TurnBarrierToolName = "turn_barrier"`.
     - For eligible Gemini requests with tools (`hasTools && (toolMode == "text_tool_bridge" || toolMode == "native_tool_pad")`), switch effective adaptation to `nativeToolBarrier = true` (`ConvertToolsToText = false`, keeping native `tools` declarations!).
     - Append a concise mandatory commit reminder to each declared workspace tool description on Gemini (`[MANDATORY: End every tool-calling turn by invoking turn_barrier(ok=true) followed by turn_commit(pad).]`), and inject `turn_barrier` + `turn_commit` into `functionDeclarations`.
     - Rehydrate historical model tool turns in `SanitizeClaudeContents` (when `RehydrateNativeBarrier: true`) by appending synthetic `turn_barrier` + `turn_commit` `functionCall` parts to prior `role: "model"` tool turns and matching `functionResponse` parts to the following `role: "user"` turn, preserving every `thoughtSignature` part untouched.
  2. **SSE Barrier Cut + `[tool_result: ...]` Echo Stripper (`claude_sse_cutter.go`):**
     - Cut immediately (`MinPadChars = 0` on `turn_barrier`) when `functionCall.name == TurnBarrierToolName` (or `TurnCommitToolName` when `NativeToolBarrier` is active) after at least one real output/tool call, stripping both `turn_barrier` and `turn_commit` from `outParts` while preserving any attached `thoughtSignature` on a synthetic signature-only `thought: true` part if needed.
     - Strip any echoed `[tool_result: ...]...[/tool_result]` blocks from assistant `text` in `CCPASSECutEngine` (holding back partial `[tool_result:` prefixes across chunk boundaries so zero leaked fragments ever reach `language_server.exe`).
  3. **Zero-Linger TCP Abort (`claude_h2_pool.go`, `claude_runtime.go`):**
     - Track `*net.TCPConn` explicitly inside `DedicatedH2Session` (both prewarmed TLS dials and cold dials) and set `SetLinger(0)` before closing on `hardDestroy` (`Release(sess, true)`), ensuring immediate `TCP RST` on Gemini early cuts.
  4. **Refresh-Quota Auto-Prime Guard (`booster/internal/server/server.go`):**
     - Change `/api/switcher/refresh-quota` (`email == ""`) to call `s.switcherEngine.PrimeUntouchedTimers(pCtx, false)` instead of `true`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - Baseline: Gemini Carbon in `text_tool_bridge` had ~18% `CLAUDE_NATURAL_END` misses on multi-tool turns (`~0.01–0.05` fraction burned per missed long-context turn) and leaked `[tool_result: ...]` into chat UI.
  - Target: `100%` early cut across all 7 Gemini families on both parallel-tool and plain-text turns (`<= 0.00002` weekly delta per stream), `0` `[tool_result: ...]` UI leaks, `0` background refresh priming burns.
- **Rollback Plan:** Revert commit cleanly or toggle `geminiEnabled: false` via `/api/claude-relay/config`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -trimpath -ldflags="-s -w" ./cmd/as-oauth-booster`
- **Test:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy/... ./internal/server/... ./internal/switcher/... ./cmd/as-oauth-booster/...`
- **Lint:** `go vet -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./...`

## Risks & Mitigations
- **Risk:** `turn_barrier` might carry a `thoughtSignature` field on the part if Gemini attaches signature to the last part.
  - **Mitigation:** Before stripping `turn_barrier` / `turn_commit` in `CCPASSECutEngine`, inspect `part["thoughtSignature"]`; if non-empty, emit `{thought: true, text: "", thoughtSignature: sig}` so Turn N+1 signature validation always succeeds.
- **Risk:** Assistant legitimately mentions `[tool_result:` inside prose vs echoed tool envelope.
  - **Mitigation:** Only strip balanced `[tool_result: <name>...]
...
[/tool_result]` blocks matching the serialized `functionResponse` envelope format.
