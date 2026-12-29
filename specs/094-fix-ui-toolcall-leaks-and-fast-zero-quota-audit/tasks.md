# Tasks: Eliminate Giant UI `tool_call` / `turn_commit` Leaks and Accelerate Zero-Quota Turn & Account Audit Speed (`v4.5.3`)

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Eliminate all fenced `turn_commit` / `tool_call` UI leaks (quote-aware fence scan, `{"args":{"pad":` first-chunk prefix cut, `ControlSentinelSeen`, extra-`}` JSON repair, truncated-fence & partial-sentinel flush suppression), switch Gemini Forced-Commit to `⟦CH_PAD⟧` + `400`-word `v7` runway with faster silence cuts, and enable ID-less `read_file` dedup
  - **Covers:** AC-1, AC-2, AC-4
  - **Files:** `booster/internal/ccpaproxy/gemini_zero_quota_test.go`, `booster/internal/ccpaproxy/claude_cut_adapter_test.go`, `booster/internal/ccpaproxy/claude_tool_bridge.go`, `booster/internal/ccpaproxy/claude_sse_cutter.go`, `booster/internal/ccpaproxy/claude_request_adapter.go`, `booster/internal/ccpaproxy/claude_runtime.go`, `booster/internal/ccpaproxy/claude_context_opt.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/...`
- [x] **T2:** Parallelize `HealthMonitor.CheckAll` (`12` workers + per-account timeout) and `Engine.RefreshQuotas` (`12` workers), update Control Center UI `#clCfgGeminiAppendixWords` (`400` default, `min=250`), verify full suite + live Cloud Code PA zero-quota speed benchmark
  - **Covers:** AC-2, AC-3, AC-4
  - **Files:** `booster/internal/vault/health_test.go`, `booster/internal/server/claude_relay_api_test.go`, `booster/internal/vault/health.go`, `booster/internal/switcher/engine.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/... ./internal/vault/... -run "Test" && go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 -run "TestClaudeRelayAPIAndLogTab|TestRefreshQuotaAll_ZeroQuotaActive" ./internal/server/... && go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 -run "TestConcurrencyRefreshCadence|TestCoop" ./internal/switcher/...`
