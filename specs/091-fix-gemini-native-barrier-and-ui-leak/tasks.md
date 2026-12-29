# Tasks: Fix Gemini Native Barrier Cut, Tool-Result UI Leak, and Refresh Auto-Prime Bypass

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Implement Gemini Native Two-Step Barrier Cut (`turn_barrier` + `turn_commit` + multi-turn history rehydration) and streaming `[tool_result: ...]` UI-leak stripper in `ccpaproxy`
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/ccpaproxy/gemini_zero_quota_test.go`, `booster/internal/ccpaproxy/claude_tool_bridge.go`, `booster/internal/ccpaproxy/claude_request_adapter.go`, `booster/internal/ccpaproxy/claude_sse_cutter.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -v -run "TestGeminiZeroQuota|TestClaude" ./internal/ccpaproxy/...`
- [x] **T2:** Enforce zero-linger `TCP RST` (`SetLinger(0)`) on early-cut `DedicatedH2Session` destruction and wire `NativeToolBarrier` in `NativeClaudeEngine`
  - **Covers:** AC-1, AC-3
  - **Files:** `booster/internal/ccpaproxy/gemini_zero_quota_test.go`, `booster/internal/ccpaproxy/claude_h2_pool.go`, `booster/internal/ccpaproxy/claude_runtime.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -v ./internal/ccpaproxy/...`
- [x] **T3:** Prevent `POST /api/switcher/refresh-quota` from bypassing Zero-Quota auto-prime suppression (`manual=false` when Zero-Quota is active) and align UI Gemini TPU pad default (`1800` words)
  - **Covers:** AC-1, AC-4
  - **Files:** `booster/internal/server/refresh_quota_zero_quota_test.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy/... ./internal/server/... ./internal/switcher/... ./cmd/as-oauth-booster/...`
