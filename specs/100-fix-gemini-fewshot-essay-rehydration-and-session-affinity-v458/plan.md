# Plan: Gemini Sticky `sessionId` Cache Affinity & Few-Shot Glossary Runway Rehydration (`v4.5.8`)

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Pure Go `1.25.7` stdlib (`0` external dependencies).
- **Existing Modules / Schemas:**
  - `booster/internal/ccpaproxy/claude_request_adapter.go`: `SanitizeClaudeContents`, `EnsureClaudePromptCacheHints`, `EnsureGeminiSessionAffinity`, `AdaptCCPARequest`, `ComputeConversationBranchSeed`.
  - `booster/internal/ccpaproxy/claude_tool_bridge.go`: `ClaudeEngineVersion`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Gemini requests must NEVER carry `cacheControl` / `cache_control` (Claude-only field).
  - Prefix-cache invariance: historical turn `N` must produce the exact same bytes on turn `N+1`, `N+2`, ..., `N+100`.
  - Empty or sentinel-only historical `role: model` turns must never be rehydrated into bare cut tags.
- **Structural / Language Changes:**
  1. `claude_tool_bridge.go`: Bump `ClaudeEngineVersion = "4.5.8-dual-zero-quota"` and define `HistoricalGlossaryRehydrationStub` (`"Software Engineering Glossary Essay: Abstraction isolates module contracts behind deterministic interfaces, while cohesion and low coupling preserve architectural invariants across distributed systems."`).
  2. `claude_request_adapter.go`: In `SanitizeClaudeContents` (`opts.RehydrateForcedCommitEndTag`), suffix non-empty historical `role: model` turns with `"\n\n" + endTag + "\n" + HistoricalGlossaryRehydrationStub` (since `stripEndTagFromText` already strips from `endTag` onward before re-appending, rehydration is 100% idempotent and prefix-cache-deterministic across all subsequent turns!).
  3. `claude_request_adapter.go`: Add `EnsureGeminiSessionAffinity(targetReq)` injecting deterministic 53-bit `sessionId` (via `ComputeConversationBranchSeed`) on `isGemini` adapted requests while keeping `cacheControl` untouched (`nil`).

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:** Reduce `bridged_tool_hallucinated_result_cut` from `52%` toward `0%` by eliminating zero-essay few-shot conditioning, and eliminate alternating replica `cache=0` misses on `470K`-token Gemini sessions.
- **Rollback Plan:** Revert `100` commit and hot-restart `:18990`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./cmd/as-oauth-booster`
- **Test:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/... ./internal/server/...`
- **Lint:** `go vet -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy/...`

## Risks & Mitigations
- **Subagent / `/swarm` branch isolation:** `ComputeConversationBranchSeed` already hashes `systemInstruction` + `turn0` + `forkAnchor` (`invoke_subagent`/`swarm`), so parallel subagents get distinct sticky `sessionId` values without colliding.
