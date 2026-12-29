# Plan: Feat Gemini Zero Quota Cut Engine

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Pure Go `1.25.7` stdlib (`booster/go.mod`, zero external dependencies).
- **Existing Modules:**
  - `booster/internal/ccpaproxy/claude_request_adapter.go` — `AdaptCCPARequest`, `SanitizeClaudeContents`, `EnsureClaudeGenerationHeadroom`, `ComputeConversationBranchSeed`.
  - `booster/internal/ccpaproxy/claude_runtime.go` — `NativeClaudeEngine`, `H2WarmPool`, `CCPASSECutEngine`, `AggregateSSETranscriptToJSONResponse`.
  - `booster/internal/ccpaproxy/proxy.go` — `ServeHTTP` pre-stream failover & entity-404 rescue (`isEntityNotFound`).
  - `booster/internal/switcher/engine.go`, `primer.go`, `split_pool.go` — `IsClaudeRelayActive` & auto-prime / threshold guards.
  - `booster/internal/server/server.go` & `booster/internal/server/ui/index.html` — `/api/claude-relay/*` and Control Center Log & Zero-Quota Tab.

## Architecture & Data Model
1. **Gemini Agentic Model Classifier & Request Adaptation (`internal/ccpaproxy`):**
   - `IsGeminiZeroQuotaEligibleModel(modelID string) bool`: Matches conversational/agentic Gemini & Orchestrator models (`gemini-*`, `orchestrator*`) while explicitly excluding `*image*`, `*banana*`, `tab_*`, `*embedding*`, `*tts*`, `*audio*`.
   - In `AdaptCCPARequest`:
     - Accept both `IsAnthropicClaudeModel(modelID)` and (when `opts.AllowGemini` is `true`) `IsGeminiZeroQuotaEligibleModel(modelID)`.
     - For Gemini models: skip Claude-only `EnsureClaudePromptCacheHints` (`cacheControl` / `sessionId` are Anthropic-3P extensions that Gemini's strict protobuf parser can reject with `HTTP 400 Unknown name "cacheControl"`!), skip Claude-specific system rule replacement unless requested, set `EnsureGeminiGenerationHeadroom` (`maxOutputTokens >= 32768`), and use `GeminiAppendixWords` (default `1200` words so fast TPU decoding cannot reach `EOS` before `RST_STREAM(CANCEL=0x8)` arrives).
2. **Immediate Socket Teardown + Entity-404 Replay + Telemetry (`internal/ccpaproxy`):**
   - In `executeSingleClaudeAttempt`: for Gemini models, destroy the dedicated TLS/TCP socket immediately (`0ms` delay right after `cancelAttempt()` + `upResp.Body.Close()`) so zero queued TCP window bytes are acknowledged after cut, and track `GeminiStreamsTotal` & `GeminiCutsTotal` alongside `ClaudeStreamsTotal` & `ClaudeCutsTotal`.
   - In `Proxy.ServeHTTP`: route `eligibleForNativeZeroQuota` (`IsAnthropicClaudeModel` when `Enabled`, OR `IsGeminiZeroQuotaEligibleModel` when `Enabled && GeminiEnabled`), preserving Gemini `entity404` single-account replay + `ResolveProjectID` stale-project heal before multi-account failover!
   - Expose `Proxy.IsGeminiZeroQuotaActive() bool` and `Engine.IsGeminiZeroQuotaActive() bool`: when `true`, `primer.go` skips background Gemini auto-prime pings (preserving `100%` untouched Gemini buckets) and `engine.go` skips `pre_gen_gemini_burst_threshold` churn while still failing over immediately if an account hits `<= 0%` or `429`.
3. **Persistence Migration & UI Controls (`internal/server`):**
   - Bump `persistedClaudeStateFile.Version` to `5` so upgrading from v4 automatically enables `GeminiEnabled: true` and `GeminiAppendixWords: 1200` on first boot, while respecting any subsequent user toggle in `logs/claude_relay_state.json`.
   - Update `/api/claude-relay/state`, `/api/claude-relay/config`, `/api/status`, and `booster/internal/server/ui/index.html` to display **⚡ Claude & Gemini 0% Quota** with toggle `⚡ Bật Cắt 0% cho Gemini (Carbon/Neon/Helium/Hydrogen/Flash)`, `Độ Dài Đệm Gemini (1200 từ)`, and combined + per-family (`Claude` / `Gemini`) cut counters.
4. **Auto-Compact Token-Fidelity, Trailing-Turn Guard & Media Overflow Rescue (`internal/ccpaproxy`):**
   - Raise `DefaultClaudeProactiveMaxBytes` from `680_000` to `3_400_000` so proxy-side proactive compaction never masks trajectory growth below Antigravity `language_server.exe`'s `~512k` `CheckpointConfig.ContextWindow` threshold.
   - Implement `EstimateEnvelopePromptTokens` & `EstimateSavedBytesTokens` (multimodal-aware so base64 `inlineData` blobs are charged at vision/audio token cost rather than `base64Len/4`), restore deduplicated/compacted token deltas onto `CCPASSECutEngine`'s synthesized `STOP` `usageMetadata` (enforcing an auto-compact trigger floor `>= 550000` whenever proxy overflow compaction had to rescue the turn), and propagate `OverflowCompacted` / `OrigPlainLen` from `Proxy.ServeHTTP`.
   - Harden `SanitizeClaudeContents` so scrubbing trailing Stop-hook `<SYSTEM_MESSAGE>` user turns never leaves `contents` ending with `role: "model"` (preventing `HTTP 400: Requests ending with a model turn are not supported.`), and scope `ScrubSafetyPoison` to `isClaude && opts.SanitizeSystemForClaude`.
   - Extend `CompactEnvelopeForContextOverflow` (`slimMiddleTurnRaw`) to replace oversized historical `inlineData` / `inline_data` blobs (`audio/mpeg`, PNG, PDF) with compact text placeholders during context-overflow rescue.

## API / Interface Contracts
- `POST /api/claude-relay/config` — Adds `{ geminiEnabled?: boolean, geminiAppendixWords?: int }`
- `GET /api/claude-relay/state` — `config` includes `geminiEnabled`, `geminiAppendixWords`; `stats` & `lifetime` include `geminiStreamsTotal`, `geminiCutsTotal`.

## Commands & Verification Strategy
- **Test:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy/... ./internal/server/... ./internal/switcher/... ./cmd/as-oauth-booster/...`
- **Build:** `go build -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -trimpath -ldflags="-s -w -H=windowsgui" -o "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/AGY-OAuth-Booster.exe" ./cmd/as-oauth-booster`
- **Live Verification:** Test all live Gemini families (`gemini-4-carbon-high`, `gemini-4-neon-high`, `gemini-helium-high`, `gemini-4-hydrogen-high`, `gemini-3-flash`, `gemini-2.5-flash`) through `:18990/cloudcode-pa` on a pinned account (`refresh-quota` before vs after) across plain SSE, Tool Bridge v3 + Turn 2 continuation, and synchronous `:generateContent`.

## Risks & Mitigations
- **Gemini `HTTP 400 Unknown name "cacheControl"`:** Verified earlier that `probe_gemini_ccpa_cut.go` did NOT send `cacheControl`/`sessionId`. Never inject `cacheControl` or `sessionId` on Gemini envelopes — keep those strictly scoped to `IsAnthropicClaudeModel`.
- **Tab Autocomplete & Image Gen:** Explicitly exclude `tab_*`, `*image*`, `*banana*` in `IsGeminiZeroQuotaEligibleModel`.
