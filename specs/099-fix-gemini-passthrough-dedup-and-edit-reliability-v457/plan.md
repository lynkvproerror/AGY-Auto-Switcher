# Plan: Zero `raw_passthrough` Downgrade on Gemini, Stringified-MCP RereadDedup, Bounded Thinking Budget & Recursive `edit_file` Synthesis (`v4.5.7`)

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Pure Go `1.25.7` stdlib (`0` external dependencies).
- **Existing Modules / Schemas:**
  - `booster/internal/ccpaproxy/claude_runtime.go`: `HandleClaudeGeneration` mode selection & `safetyCircuits`, `WaitInFlight`.
  - `booster/internal/ccpaproxy/claude_request_adapter.go`: `EnsureClaudeGenerationHeadroom`, `AdaptCCPARequest`.
  - `booster/internal/ccpaproxy/claude_context_opt.go`: `DedupRepeatedFileReads`, `StabilizeSystemInstruction`.
  - `booster/internal/ccpaproxy/claude_tool_bridge.go`: `CoerceToolArgs`, `coercePrimitiveValue`, `ClaudeEngineVersion`.
  - `booster/internal/ccpaproxy/proxy.go`: `Proxy.WaitInFlight`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Anthropic Claude `SAFETY` fallback to `raw_passthrough` + `SanitizeClaudeSystemInstruction` + 2-layer `SAFETY_LOOP_SHIELD` (`0` tokens burned on duplicate safety retries).
  - `v4.5.6` Gemini `toolConfig.functionCallingConfig = {mode: "NONE"}`, `1600`-word pure-text runway, `refusal_prefix_early_cut`, `[tool_result:` cut, and `420ms`/`850ms` silence cut.
  - Lossless `RereadDedup` invalidation whenever a mutating tool (`edit_file`, `write_file`, mutating shell/python command) modifies files.
- **Structural / Language Changes:**
  1. `claude_runtime.go` & `proxy.go`: Compute `isGeminiReq` before `modesToTry` selection. When `isGeminiReq && cfgSnap.ToolMode != "raw_passthrough"`, never consult `sessionCooling`/`bridgeCooling` and never append `"raw_passthrough"` to `modesToTry` (use single-mode `["text_tool_bridge"]` or `["safe_text_only"]`), and never arm `safetyCircuits` / `bridgeSafetyCircuits` on Gemini `SAFETY` outcomes (keep `safetyTurnHits` / `sessionSafetyBursts` loop shield active so duplicate retries cost `0` tokens). Also make `Proxy.WaitInFlight` wait for `NativeClaudeEngine` `inFlightStreams` to drain (`InFlightCount() == 0`) during graceful `--restart`.
  2. `claude_request_adapter.go`: In `EnsureClaudeGenerationHeadroom`, when `IsGeminiZeroQuotaEligibleModel(lowModel)` and `thinkingBudget > 8192`, clamp explicit `thinkingBudget` / `thinking_budget` to `8192` and keep `maxOutputTokens` in `[16384, 24576]` so thinking cannot starve `edit_file` output.
  3. `claude_context_opt.go`: Add `parseNestedMapOrJSONString` + unquote helper in `DedupRepeatedFileReads` so `call_mcp_tool` with stringified `Arguments` (and double-quoted `"\"fastsh\""` / `"\"run\""` values from historical turns) is recognized accurately for read-only `fastsh` commands instead of wiping `liveReads`. In `StabilizeSystemInstruction`, strip/canonicalize volatile `The current local time is:...` lines deterministically on first sight so daemon restarts preserve byte-identical `systemInstruction` prefixes.
  4. `claude_tool_bridge.go`: Bump `ClaudeEngineVersion = "4.5.7-dual-zero-quota"` and extend `coercePrimitiveValue` to recursively coerce `object` properties and `array` element schemas (e.g. `edit_file` `Edits[]` items and `ArtifactMetadata`).

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:** `0` Gemini `raw_passthrough` downgrades, `>90%` `RereadDedup` hit rate on repeated file inspections across `fastsh` turns, `0` mid-stream connection resets on drain-aware `--restart`, and `0.000000%` quota burn on live `:18990` verification.
- **Rollback Plan:** Revert `099` commit and hot-restart `:18990`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./cmd/as-oauth-booster`
- **Test:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/... ./internal/server/...`
- **Lint:** `go vet -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy/...`

## Risks & Mitigations
- **Mutating `fastsh` scripts must still invalidate `RereadDedup`:** `isReadOnlyShellCommand` already rejects redirects (`>`), `sed -i`, `rm`, `mv`, `cp`, `go build`, `node`, and mutating `python -c` (`write_text`, `open(..., 'w')`, `os.replace`, `subprocess`); only verified read-only commands (`rg`, `fd`, `slice`, `outline`, `git status/diff/log`, `ls`, `cat`, `head`, `tail`, read-only `python -c`) preserve `liveReads`.
