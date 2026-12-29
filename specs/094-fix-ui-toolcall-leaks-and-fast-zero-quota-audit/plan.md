# Plan: Eliminate Giant UI `tool_call` / `turn_commit` Leaks and Accelerate Zero-Quota Turn & Account Audit Speed (`v4.5.3`)

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via Repo)
- **Stack & Libraries:** Pure Go `1.25.7` standard library (`0` external dependencies in `booster/go.mod`).
- **Existing Modules:**
  - `booster/internal/ccpaproxy/claude_tool_bridge.go` — `ScanBalancedJSONValue`, `RepairLooseJSON`, `ParseToolCallsFromJSON`, `DefaultGeminiAppendixWords`, `ClaudeEngineVersion`.
  - `booster/internal/ccpaproxy/claude_sse_cutter.go` — `CCPASSECutEngine`, `drainTextBuffer`, `Flush`, `FlushForForcedCommitCut`, `fuzzyEndTagVariants`.
  - `booster/internal/ccpaproxy/claude_request_adapter.go` — `SanitizeClaudeContents`, `buildGeminiForcedCommitBridgeDirective`, `buildGeminiForcedCommitTextOnlyDirective`, `appendRecencyAnchorToLastUserTurn`.
  - `booster/internal/ccpaproxy/claude_runtime.go` — `NewNativeClaudeEngine`, persisted state migration (`persistedClaudeStateFile`), `defaultForcedCommitToolSilence`, `defaultForcedCommitTextSilence`.
  - `booster/internal/ccpaproxy/claude_context_opt.go` — `DedupRepeatedFileReads`.
  - `booster/internal/vault/health.go` — `HealthMonitor.CheckAll`.
  - `booster/internal/switcher/engine.go` — `Engine.runCoalescedBatchRefresh`.
  - `booster/internal/server/ui/index.html` — Control Center Zero-Quota configuration panel (`#clCfgGeminiAppendixWords`).

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - `100%` HTTP/2 `RST_STREAM(CANCEL=0x8)` + `15ms` TLS flush before `SO_LINGER=0` `TCP RST` on all Claude & Gemini early cuts.
  - Inline backticked/quoted `⟦CH_E⟧` mentions in assistant prose and `role: user` `<CONTEXT_SUMMARY>` turns remain untouched.
  - Non-tool `json` fenced code examples in assistant prose still render normally.
  - Un-deduplicated `promptTokenCount` restoration in `BuildFinalUsageMetadata` keeps native IDE Auto-Compact (`~512k` tokens) and `1M+` pre-stream overflow rescue intact.
  - Disabled (`status=off`) vault accounts stay `off` across parallel `HealthMonitor.CheckAll` refreshes.
- **Structural Improvements:**
  1. **Top-Level Sentinel Prefix Cut, Quote-Aware Fence Scanner & Extra-Brace Repair (`claude_sse_cutter.go`, `claude_tool_bridge.go`):**
     - Inspect top-level JSON structure of fenced blocks (`isControlSentinelCallPrefix`) so `{"name":"turn_commit"...}`, `{"name":"turn_barrier"...}`, and alphabetical `{"args":{"pad":...}` cut on chunk 1 (`0ms` wait, unaffected by embedded triple backticks inside `pad`) while workspace `write_file`/`edit_file` calls whose string contents mention `turn_commit` are never false-positived.
     - Set `ParsedToolCallsResult.ControlSentinelSeen = true` whenever `turn_commit` or `turn_barrier` appears in parsed JSON so `drainTextBuffer` cuts and strips instead of falling back to `emitTextPart`.
     - Repair premature extra closing braces (`}},"name":"..."`) before parsing, and suppress unparseable/truncated `tool_call` / `<agy_call>` envelopes on `finishReason`, `Flush()`, and `FlushForForcedCommitCut()`.
  2. **Zero-Planning Flush Sentinel & Compact 400-Word Gemini Runway (`claude_request_adapter.go`, `claude_runtime.go`, `claude_context_opt.go`):**
     - Replace the 150-word plain-text preface paragraph with static `⟦CH_PAD⟧` (added to standalone end-tag variant sentinels so it never leaks even if `⟦CH_E⟧` is omitted) and reduce `DefaultGeminiAppendixWords` from `1800` to `400` (state `v6 -> v7` migration; min `250`), plus tighten silence-cut timers (`900ms` post-tool / `1500ms` post-text).
     - Scrub historical fenced `turn_commit` blocks and `⟦CH_PAD⟧` trailers from `role == model` turns in `SanitizeClaudeContents`.
     - Add per-tool FIFO fallback in `DedupRepeatedFileReads` when `functionCall.id` / `functionResponse.id` are empty.
  3. **12-Worker Parallel Health & Quota Audits (`vault/health.go`, `switcher/engine.go`, `server/ui/index.html`):**
     - Parallelize `HealthMonitor.CheckAll` with a bounded `12`-worker pool + `10s` per-account refresh timeout.
     - Raise `maxRefreshWorkers` in `Engine.runCoalescedBatchRefresh` from `4` to `12` and update `#clCfgGeminiAppendixWords` defaults (`min=250`, `value=400`).

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - UI raw `turn_commit` / `tool_call` leaks: `7,300+` chars on alphabetical `turn_commit` or truncated fences -> **`0` chars (`0` leaks)**.
  - Gemini post-action dummy generation requirement: `150` preface words + `1,800` essay words (`~2,800` tokens) -> **`1` static token + `400` filler words (`>4.5x` reduction)**; forgotten-tag silence wait `2.2s–3.8s` -> **`0.9s–1.5s`**.
  - `HealthMonitor.CheckAll` across `49` accounts: sequential `1` worker (`~17s–25s`) -> **`12` concurrent workers (`~1.5s–2.5s`, `~8x–10x` faster)**.
- **Rollback Plan:** Revert SDD 094 commit and hot-restart `AGY-OAuth-Booster.exe` via `--restart`.

## Commands & Verification Strategy
- **Build:** `go build -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -trimpath -ldflags="-s -w -H=windowsgui" -o "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/AGY-OAuth-Booster.exe" ./cmd/as-oauth-booster`
- **Test:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/... ./internal/vault/... ./internal/server/... ./internal/switcher/... ./cmd/as-oauth-booster/...`
- **Audit:** `python "C:/Users/Linh/.gemini/config/skills/spec-driven-development/scripts/sdd_helper.py" audit --dir "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled" --feature 094-fix-ui-toolcall-leaks-and-fast-zero-quota-audit --run-verify`

## Risks & Mitigations
- **Risk:** Lowering `GeminiAppendixWords` from `1800` to `400` could let `turn_commit` finish before `⟦CH_E⟧` cuts. **Mitigation:** `⟦CH_E⟧` + `⟦CH_PAD⟧` flushes before `turn_commit`, alphabetical `{"args":{"pad":` / native `turn_commit` cuts on chunk 1, and live `retrieveUserQuotaSummary` E2E delta tests verify `0.00000000` quota burn across Gemini High/Flash/Lite and Claude.
