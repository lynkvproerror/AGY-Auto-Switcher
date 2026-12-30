# Plan: Gemini Unbuffered Pure-Text Stream Cut (`v4.5.5`)

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Pure Go `1.25.7` standard library (`0` external dependencies).
- **Existing Modules / Schemas:**
  - `booster/internal/ccpaproxy/claude_tool_bridge.go`: `ClaudeEngineVersion`, `DefaultGeminiAppendixWords`, `MinGeminiAppendixWords`, `CanonicalToolName`.
  - `booster/internal/ccpaproxy/claude_request_adapter.go`: `AdaptCCPARequest`, `SanitizeClaudeContents`, `buildGeminiUnbufferedBridgeDirective` / `buildTextOnlyDirective`, `appendRecencyAnchorToLastUserTurn`.
  - `booster/internal/ccpaproxy/claude_sse_cutter.go`: `CCPASSECutEngine`, `shouldSuppressPreOrInterFenceNoise`, `ReadyForForcedCommitSilenceCut`, `FlushForForcedCommitCut`.
  - `booster/internal/ccpaproxy/claude_runtime.go`: `NewNativeClaudeEngine` state migration (`Version: 9`), `executeSingleClaudeAttempt` (`gemini_text_cut` mode label + `30ms` silence-cut watchdog).
  - `booster/internal/server/ui/index.html`: `#clCfgGeminiAppendixWords` input & JS defaults.
- **Shared Utilities:** `BypassQuota/build_swap_restart.py` for zero-downtime hot-swap of `:18990` and syncing `BypassQuota/booster-coop/AGY-OAuth-Booster.exe`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - All Anthropic Claude `text_tool_bridge`, `native_tool_pad`, `safe_text_only`, and `raw_passthrough` behaviors (`350`-word Claude appendix, `cacheControl`, `sessionId`, system prompt safety sanitization).
  - `MODEL_PLACEHOLDER_M*` static & dynamic eligibility, image/tab model exclusion, `responseMimeType: "application/json"` / `responseSchema` passthrough, and Gemini `maxOutputTokens` `[16384, 24576]` (`32768` max with thinking budget) clamp.
  - Historical `thoughtSignature` preservation when converting native `functionCall` parts or stripping legacy `turn_commit`/`turn_barrier` parts from ongoing conversations.
  - Pre-fence and inter-fence glitch/divider suppression (`लैंड`, `Calendar`, `⎯⎯⎯`), inline backticked `` `⟦CH_E⟧` `` & `` `[tool_result: ...]` `` protection, and post-output `420ms` (tool) / `850ms` (text) silence cut + `SO_LINGER=0` TCP reset.
  - Unrelated concurrent edits in `scanner.go`, `server.go`, `engine.go`, `primer.go`, `quota.go`, `split_pool.go`, and `ui/index.html` TOS sections.
- **Structural / Language Changes:**
  - `claude_tool_bridge.go`: Bump `ClaudeEngineVersion = "4.5.5-dual-zero-quota"`, `DefaultGeminiAppendixWords = 1600`, `MinGeminiAppendixWords = 1200`.
  - `claude_request_adapter.go`: Introduce `GeminiStreamCut: isGemini && toolMode != "raw_passthrough"` (keeping `ForcedTurnCommit: false` so zero `tools` / `toolConfig` `mode: "ANY"` are ever injected on Gemini). Delete `tools`, `toolConfig`, and `tool_config` on all adapted Gemini turns (both `bridgedTools` and 0-tool `text_only`). Emit strict unbuffered Gemini directives (`zero pre-fence text or dividers`, `never output [tool_result: ...]`, `blank line + ⟦CH_E⟧ on its own line + 1600-word software engineering glossary essay`) and rehydrate historical non-empty `role: model` turns with clean `\n\n⟦CH_E⟧` few-shot boundaries.
  - `claude_sse_cutter.go` & `claude_runtime.go`: Drive pre-fence glitch suppression and the `30ms` watchdog `420ms`/`850ms` silence cutter whenever `GeminiStreamCut || ForcedTurnCommit` is active; log Gemini cuts under `mode=gemini_text_cut`; upgrade persisted state to `Version: 9` (auto-migrating `prevVer < 9 && view.GeminiAppendixWords < 1600` to `1600`).
  - `ui/index.html`: Update `#clCfgGeminiAppendixWords` label/attributes/fallbacks to `min="1200" max="2400" value="1600"`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - `v4.5.4` (`ForcedTurnCommit` `mode: "ANY"`, `800w`): `2.24%–17.38%` 5h quota burn on hallucinated `[tool_result:` / `Neon XHigh` buffer overrun, plus intermittent `fc=0, txt=0` empty model output errors.
  - `v4.5.5` (Unbuffered `gemini_text_cut`, `1600w`): `0.000000%` 5h burn on `Carbon High` and `<= 0.01%` on `Neon XHigh`, `0` empty-output `turn_commit` errors.
- **Rollback Plan:** Toggle `geminiEnabled: false` via `POST /api/claude-relay/config` or revert `097` hunks in `ccpaproxy` and hot-restart `:18990`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./cmd/as-oauth-booster`
- **Test:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/... ./internal/server/...`
- **Lint:** `go vet -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy/... ./internal/server/...`

## Risks & Mitigations
- **Ongoing conversations still carrying historical `turn_commit` calls or `⟦CH_PAD⟧` lines from `v4.5.4`:** Keep historical `SanitizeClaudeContents` stripping of `turn_commit` / `turn_barrier` / `⟦CH_PAD⟧` and streaming cutter handling of `⟦CH_PAD⟧` / `turn_commit` active so mid-session hot-restart transitions seamlessly with zero errors.
- **Gemini omitting `⟦CH_E⟧` after a `tool_call` fence without `mode: "ANY"`:** Without `turn_commit`, if Gemini finishes a fence and stops without `⟦CH_E⟧`, `finishReason: STOP` arrives quickly (~100 tokens output instead of 800-word pad), or if Gemini pauses/drifts into `[tool_result:`, the `0ms` `[tool_result:` cutter and `420ms` silence cutter remain active. Reinforcing historical `\n\n⟦CH_E⟧` rehydration + recency anchor keeps `⟦CH_E⟧` + `1600w` essay compliance near 100%.
