# Tasks: Fix Eliminate Concurrent 2008 Leak And Quota Sync Lag

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Add pre-stream `Error 2008` (`INSUFFICIENT_G1_CREDITS_BALANCE`) strip-retry & failover rescue plus `OnGenerationStep` real-time quota hook in `ccpaproxy`
  - **Covers:** AC-2, AC-3
  - **Files:** `booster/internal/ccpaproxy/proxy_test.go`, `booster/internal/ccpaproxy/proxy.go`
  - **Verify:** `go test -C booster -count=1 ./internal/ccpaproxy/...`
- [x] **T2:** Enforce immediate concurrent proxy re-locking, sub-2s event-driven & live-summary `% token` sync, and bidirectional wire-slug <-> `MODEL_PLACEHOLDER_M*` matching in `switcher`
  - **Covers:** AC-1, AC-3, AC-4
  - **Files:** `booster/internal/switcher/realtime_quota_2008_test.go`, `booster/internal/switcher/proxy_drift_lock_test.go`, `booster/internal/switcher/no_false_user_cancel_test.go`, `booster/internal/switcher/sorter.go`, `booster/internal/switcher/quota.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go test -C booster -count=1 -run "TestConcurrentMultiAgentStream|TestDeferredPerStepProxy|TestSupportsRequiredModels|TestProxyDriftLock|TestNoFalseUserCancel|TestPrematureAutoSwitch|TestStrictThreshold" ./internal/switcher`
- [x] **T3:** Align `/api/status` `credits_status` with non-blocking `Engine.StatusAndActiveSummaryBounded(450ms)` during deferred per-step routing and verify `< 600ms` `/api/status` response even when `GetUserStatus` RPC hangs
  - **Covers:** AC-3
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/server.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go vet -C booster ./... && go test -C booster -count=1 ./internal/server ./internal/ccpaproxy`
