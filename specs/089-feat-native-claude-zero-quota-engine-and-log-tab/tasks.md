# Tasks: Feat Native Claude Zero Quota Engine And Log Tab

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Port Tool Bridge v3, Prefix-Preserving Context Optimizer, and Claude Request Adapter to `internal/ccpaproxy`
  - **Covers:** AC-1
  - **Files:** `booster/internal/ccpaproxy/claude_cut_adapter_test.go`, `booster/internal/ccpaproxy/claude_tool_bridge.go`, `booster/internal/ccpaproxy/claude_context_opt.go`, `booster/internal/ccpaproxy/claude_request_adapter.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -v -run "TestClaudeAdapter_" ./internal/ccpaproxy`
- [x] **T2:** Port SSE Early-Cut State Machine, Sync-to-SSE Aggregator, H2 Warm Pool, Safety Loop Shield, and `Proxy.ServeHTTP` failover integration
  - **Covers:** AC-2
  - **Files:** `booster/internal/ccpaproxy/claude_cut_proxy_test.go`, `booster/internal/ccpaproxy/claude_sse_cutter.go`, `booster/internal/ccpaproxy/claude_h2_pool.go`, `booster/internal/ccpaproxy/claude_runtime.go`, `booster/internal/ccpaproxy/proxy.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy/...`
- [x] **T3:** Wire Native Claude Engine into `switcher.Engine` / `main.go`, expose `/api/claude-relay/*` endpoints, and build the Control Center Log & Claude 0% Quota UI Tab
  - **Covers:** AC-3, AC-2
  - **Files:** `booster/internal/server/claude_relay_api_test.go`, `booster/internal/switcher/engine.go`, `booster/cmd/as-oauth-booster/main.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy/... ./internal/server/... ./internal/switcher/... ./cmd/as-oauth-booster`
