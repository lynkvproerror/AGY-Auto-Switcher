# Plan: Fix Gemini Pre-Fence UI Glitch Tokens, Runaway Thinking Headroom, and Forgotten-Tag Quota Burn (`v4.5.4`)

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via GitNexus & Repo)
- **Stack & Libraries:** Pure Go `1.25.7` standard library (`0` external dependencies).
- **Existing Modules:**
  - `booster/internal/ccpaproxy/claude_tool_bridge.go` — `DefaultGeminiAppendixWords`, `MinGeminiAppendixWords`, `ClaudeEngineVersion`.
  - `booster/internal/ccpaproxy/claude_sse_cutter.go` — `CCPASSECutEngine`, `drainTextBuffer`, `ReadyForForcedCommitSilenceCut`, `Flush`, `FlushForForcedCommitCut`.
  - `booster/internal/ccpaproxy/claude_request_adapter.go` — `IsGeminiZeroQuotaEligibleModel`, `EnsureClaudeGenerationHeadroom`, `SanitizeClaudeContents`, `injectForcedTurnCommitOnly`, `buildGeminiForcedCommitBridgeDirective`, `appendRecencyAnchorToLastUserTurn`.
  - `booster/internal/ccpaproxy/claude_context_opt.go` — `mutatingPyRe`, `DedupRepeatedFileReads`.
  - `booster/internal/ccpaproxy/claude_runtime.go` — `defaultForcedCommitToolSilence`, `defaultForcedCommitTextSilence`, `NewNativeClaudeEngine`, `PersistState` (`version: 8`).
  - `booster/internal/ccpaproxy/proxy.go` & `booster/internal/switcher/sorter.go` — `IsAnthropicClaudeModel`, `RegisterDynamicModelMetadata`, bidirectional `MODEL_PLACEHOLDER_M*` family registry.
  - `booster/internal/server/ui/index.html` — `#clCfgGeminiAppendixWords` input (`min=600`, `value=800`).

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - `15ms` HTTP/2 `RST_STREAM(CANCEL=0x8)` flush before `SetLinger(0)` `TCP RST` on all early cuts.
  - Inline backticked/quoted `⟦CH_E⟧` mentions in assistant prose and `role: user` `<CONTEXT_SUMMARY>` turns remain untouched.
  - Legitimate 1-word plain-text answers (`PONG`, `OK`), multi-word assistant prefaces on Claude (`Checking file:`), and non-tool ```` ```json ```` prose examples render intact.
  - `entity404_context_rescue_test.go` (`MODEL_PLACEHOLDER_M37` with `NativeClaude == nil`) and Auto-Compact `promptTokenCount` restoration remain 100% intact.
- **Structural Changes:**
  1. **Pre-Fence & Inter-Fence Glitch/Divider Suppression (`claude_sse_cutter.go`):**
     - Hold initial short pre-output candidate buffer (`<= 48` bytes or pure horizontal divider runes up to `512` bytes) while `TextCharsEmitted == 0 && SynthesizedToolCalls == 0` so split-chunk pre-fence tokens (`लैंड`, `Calendar`, `⎯⎯⎯...`) can be inspected once ```` ```tool_call ```` or `⟦CH_E⟧` / silence-cut / EOF arrives.
     - Strip pure horizontal divider blocks and (in `ForcedTurnCommit` mode) stray single-word/non-Latin/glossary-contamination fragments appearing immediately before ```` ```tool_call ```` (or divider-only lines between fences and `⟦CH_E⟧`), while flushing held text intact when followed by `⟦CH_E⟧`, more prose, EOF, or silence cut.
     - Make `ReadyForForcedCommitSilenceCut()` recognize held non-empty `textBuf` so short tagless plain-text replies (`PONG`) still trigger silence cut and flush cleanly.
  2. **Uncontradicted `ForcedTurnCommit` Schema, `default_api:` Sentinel Normalization, Few-Shot End-Tag Rehydration & Dedup Regex Fix (`claude_request_adapter.go`, `claude_tool_bridge.go`, `claude_sse_cutter.go`, `claude_context_opt.go`):**
     - Add `buildForcedTurnCommitDeclaration` requiring native `turn_commit` on every turn (removing *"Do NOT invoke turn_commit on plain-text turns"*), tighten `buildGeminiForcedCommitBridgeDirective` & recency anchor to forbid pre-fence text/dividers and fenced `turn_commit`.
     - Normalize `default_api:turn_commit` and `default_api:turn_barrier` via `CanonicalSentinelToolName` across `IsControlSentinelJSONPrefix`, `ParseToolCallsFromJSON`, `SanitizeClaudeContents`, and `CCPASSECutEngine`.
     - Add `RehydrateForcedCommitEndTag` to `SanitizeContentsOptions` (enabled when `forcedTurnCommit == true`) so cleaned non-empty historical `role: model` turns end deterministically with `\n\n⟦CH_E⟧\n⟦CH_PAD⟧`.
     - Narrow `mutatingPyRe` from `replace\(` (which false-positived `str.replace(`) to `(?:os|pathlib|Path)\.replace\(`, add quote-aware `hasUnquotedShellRedirect`, and whitelist read-only `gitnexus` / `codegraph` MCP lookups.
  3. **`800`-Word `v8` Runway + `420ms`/`850ms` Silence Cut + Bounded Gemini Headroom + `MODEL_PLACEHOLDER_M*` Registry (`claude_tool_bridge.go`, `claude_runtime.go`, `proxy.go`, `sorter.go`, `ui/index.html`):**
     - Set `DefaultGeminiAppendixWords = 800`, `MinGeminiAppendixWords = 600`, `ClaudeEngineVersion = "4.5.4-dual-zero-quota"`, `defaultForcedCommitToolSilence = 420ms`, `defaultForcedCommitTextSilence = 850ms`, and migrate persisted state `version < 8` -> `800`.
     - Bound Gemini `EnsureClaudeGenerationHeadroom` floor to `max(16384, min(32768, thinkingBudget+8192))` and cap excessive unbudgeted `maxOutputTokens > 32768` to `32768` on Gemini.
     - Recognize static & dynamically learned Claude (`M400..M405`) and Gemini (`M427`, `M437..M438`, `M525..M528`, `M532..M535`, `M537`, `M556..M559`, `M667`) `MODEL_PLACEHOLDER_*` tokens in `IsAnthropicClaudeModel` and `IsGeminiZeroQuotaEligibleModel`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - Forgotten-`⟦CH_E⟧` `103K`-token Gemini Carbon turn quota burn: `4.438%` (`400w` / `950ms`) -> **`0.0000%` (`800w` / `420ms`)**.
  - Pre-fence UI glitch/divider leaks (`लैंड`, `Calendar`, `⎯⎯⎯...`): leaked directly to UI -> **`0` leaked chars**.
  - `rereadDedupHits` after read-only `python -c "...str.replace(...)"`: wiped to `0` -> **preserved**.
- **Rollback Plan:** Revert SDD 095 commit and hot-restart `AGY-OAuth-Booster.exe --restart`.

## Commands & Verification Strategy
- **Build:** `go build -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -trimpath -ldflags="-s -w -H=windowsgui" -o "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/AGY-OAuth-Booster.exe" ./cmd/as-oauth-booster`
- **Test:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/... ./internal/server/... ./internal/switcher/... ./internal/vault/...`
- **Audit:** `python "C:/Users/Linh/.gemini/config/skills/spec-driven-development/scripts/sdd_helper.py" audit --dir "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled" --feature 095-fix-gemini-preface-glitch-and-quota-leak --run-verify`

## Risks & Mitigations
- **Risk:** Holding `<= 48` bytes of initial text could delay or drop a short tagless 1-word answer (`PONG`). **Mitigation:** `ReadyForForcedCommitSilenceCut()` checks held `textBuf` and `Flush()`/`FlushForForcedCommitCut()` drain `textBuf` cleanly.
