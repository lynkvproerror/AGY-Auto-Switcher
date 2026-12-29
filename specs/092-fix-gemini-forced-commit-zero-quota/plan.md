# Plan: Decoder-Locked Gemini Forced Turn Commit (`mode: ANY`) Zero-Quota Engine

- **Profile:** `refactor`

## Existing Assets to Reuse
- **Stack & Libraries:** Pure Go `1.25.7` standard library (`net/http`, `net`, `encoding/json`, `sync/atomic`, `strings`, `testing`, `time`).
- **Existing Modules:**
  - `booster/internal/ccpaproxy/claude_tool_bridge.go`: `BuildToolSchemaIndex`, `FormatToolSignatureV3`, `ParseToolCallsFromJSON`, `ScanBalancedJSONValue`, `findRealToolResultLeakOpen`, `ClaudeEngineVersion`.
  - `booster/internal/ccpaproxy/claude_request_adapter.go`: `AdaptCCPARequest`, `SanitizeClaudeContents`, `buildNativeToolPadDeclaration`, `appendSystemDirective`, `appendRecencyAnchorToLastUserTurn`.
  - `booster/internal/ccpaproxy/claude_sse_cutter.go`: `CCPASSECutEngine`, `Feed`, `Flush`, `buildSyntheticStopEvent`.
  - `booster/internal/ccpaproxy/claude_runtime.go` & `claude_h2_pool.go`: `NativeClaudeEngine.executeSingleClaudeAttempt`, `inFlightStreamTrack`, `DedicatedH2Session.DestroyWithReset(true)`.

## Target Architecture & Behavioral Invariants
1. **`ForcedTurnCommit` Request Adaptation (`claude_request_adapter.go`):**
   - Add `hasStructuredResponseConfig(targetReq)` checking `generationConfig.responseMimeType` / `response_mime_type` (non-empty and not `text/plain`) and `responseSchema` / `response_schema`; if true on a Gemini request, return unadapted passthrough so JSON-mode calls never hit `HTTP 400`.
   - For all eligible Gemini requests (`isGemini && toolMode != "raw_passthrough" && !hasStructuredResponseConfig`):
     - Enable `forcedTurnCommit = true`.
     - If `hasTools` (`toolMode == "text_tool_bridge" || toolMode == "native_tool_pad"`): set `bridgedTools = true` (`ConvertToolsToText = true`), build `ToolSchemaIndex` + `AllowedToolNames`.
     - In `SanitizeClaudeContents`, whenever `opts.ConvertToolsToText` converts a `functionCall` part (or strips `turn_barrier`/`turn_commit`) that carries a non-empty `thoughtSignature`, attach that `thoughtSignature` to the preceding `thought: true` part or emit a signature-only `{"thought": true, "text": "", "thoughtSignature": sigStr}` part right before the converted text part so existing native-tool transcripts transition seamlessly.
     - Set `targetReq["tools"]` to a single declaration `[buildNativeToolPadDeclaration(appendixWords)]` and set `targetReq["toolConfig"] = {"functionCallingConfig": {"mode": "ANY", "allowedFunctionNames": ["turn_commit"]}}` (deleting `tool_config`).
     - Append `buildGeminiForcedCommitBridgeDirective` (when `bridgedTools`) or `buildGeminiForcedCommitTextOnlyDirective` (when `!bridgedTools`), plus a matching recency anchor in `appendRecencyAnchorToLastUserTurn`.
2. **Thread-Safe Three-Tier SSE Cut (`claude_sse_cutter.go`, `claude_runtime.go`):**
   - Add `ForcedTurnCommit bool` to `SSECutOptions` / `CCPASSECutEngine`, `IsInsideCallBlock() bool`, and `FlushForForcedCommitCut() string` (which completes any balanced JSON call still sitting in `inCallBlock`, flushes any non-marker trailing text when outside `inCallBlock`/`inLeakBlock`, sets `CutTriggered = true` and `CutReason = "forced_commit_silence_cut"`, and appends `buildSyntheticStopEvent()`).
   - In `executeSingleClaudeAttempt`:
     - Set `modeLabel = "gemini_forced_commit"` when `adaptRes.ForcedTurnCommit` is true.
     - Add atomic fields `readyForSilenceCut` and `hasSynthTools` on `inFlightStreamTrack` (updated on the reader goroutine after every `cutEngine.Feed`), plus configurable `ForcedCommitToolSilence` (default `2200ms`) and `ForcedCommitTextSilence` (default `3800ms`) on `NativeClaudeConfig` / `NativeClaudeEngine` (allowing unit tests to use `80ms`/`120ms` for fast deterministic verification).
     - Run watchdog ticker at `100ms` when `adaptRes.ForcedTurnCommit` is true; when `readyForSilenceCut` holds for `>= toolSilence` (if `hasSynthTools`) or `>= textSilence` (if plain text), set `silenceCutRequested.Store(true)` and call `cancelAttempt()`.
     - On the reader goroutine when `rErr != nil && silenceCutRequested.Load()`, flush `cutEngine.FlushForForcedCommitCut()`, push downstream, and `return executeEarlyCut(cutEngine.CutReason)` (which fires `SetLinger(0)` `TCP RST` via `e.h2Pool.Release(sess, true)`).

## Commands & Verification Strategy
- **Unit & Race Verification:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -v -run "TestGeminiZeroQuota|TestClaude" ./internal/ccpaproxy/...`
- **Full Suite:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy/... ./internal/server/... ./internal/switcher/... ./cmd/as-oauth-booster/...`
- **Live CCPA E2E Quota Verification:** Multi-turn tool + forgotten-`⟦CH_E⟧` + plain-text live probe verifying `100%` `CUT` rate and `0.00%` quota burn.
