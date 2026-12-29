# Tasks: Feat Gemini Zero Quota Cut Engine

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Extend Request Adapter, Runtime Cut Engine, and `Proxy.ServeHTTP` to all agentic Gemini models with `geminiEnabled` & `1200`-word pad
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/ccpaproxy/gemini_zero_quota_test.go`, `booster/internal/ccpaproxy/claude_tool_bridge.go`, `booster/internal/ccpaproxy/claude_request_adapter.go`, `booster/internal/ccpaproxy/claude_runtime.go`, `booster/internal/ccpaproxy/proxy.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -v ./internal/ccpaproxy/...`
- [x] **T2:** Update `switcher` Auto-Prime / Burst Guards, `/api/claude-relay/*`, and Control Center UI for Dual Claude + Gemini 0% Quota
  - **Covers:** AC-2, AC-3
  - **Files:** `booster/internal/server/claude_relay_api_test.go`, `booster/internal/switcher/engine.go`, `booster/internal/switcher/primer.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy/... ./internal/server/... ./internal/switcher/... ./cmd/as-oauth-booster/...`
- [x] **T3:** Restore uncompacted `usageMetadata` on early-cut `STOP` frames, raise Claude proactive cap above native auto-compact threshold, guard trailing `model` turns, and slim historical `inlineData` on overflow
  - **Covers:** AC-4
  - **Files:** `booster/internal/ccpaproxy/autocompact_fidelity_test.go`, `booster/internal/ccpaproxy/claude_context_opt.go`, `booster/internal/ccpaproxy/context_guard.go`, `booster/internal/ccpaproxy/claude_sse_cutter.go`, `booster/internal/ccpaproxy/claude_request_adapter.go`, `booster/internal/ccpaproxy/claude_runtime.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -v -run "TestAutoCompact|TestGeminiZeroQuota|TestClaude" ./internal/ccpaproxy/...`
- [x] **T4:** Propagate pre-stream context-overflow compaction metadata from `Proxy.ServeHTTP` into `NativeClaudeEngine` and direct SSE fallback so rescued overflow turns trigger native auto-compact on the next turn
  - **Covers:** AC-4
  - **Files:** `booster/internal/ccpaproxy/autocompact_fidelity_test.go`, `booster/internal/ccpaproxy/proxy.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy/... ./internal/server/... ./internal/switcher/... ./cmd/as-oauth-booster/...`
