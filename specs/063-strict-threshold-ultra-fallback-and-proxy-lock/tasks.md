# Tasks: Strict Threshold Ultra Fallback And Proxy Lock

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Strip `enabledCreditTypes` on zero-credit targets in `ccpaproxy` to prevent `429 INSUFFICIENT_G1_CREDITS_BALANCE` (`Error 2008`) while preserving exact nested request bytes and gzip envelopes
  - **Covers:** AC-4
  - **Files:** `booster/internal/ccpaproxy/proxy_test.go`, `booster/internal/ccpaproxy/proxy.go`
  - **Verify:** `go test -C booster -count=1 ./internal/ccpaproxy`

- [x] **T2:** Fix deferred-proxy `effectiveActiveSummary` 5h/Weekly cross-contamination (13s ping-pong bug), enforce strict decoupled `Giờ (5h)` & `Tuần` thresholds, re-lock proxy endpoint immediately after `RefreshHubModels`, and zero weekly quota on low-weekly 429 failover
  - **Covers:** AC-1, AC-2, AC-4
  - **Files:** `booster/internal/switcher/strict_threshold_and_fallback_test.go`, `booster/internal/switcher/weekly_hourly_quota_test.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go test -C booster -count=1 -run "TestStrictThreshold|TestDeferredProxy|TestWindowSeparated|TestPremature|TestAntiPingPong|TestPerStepProxy" ./internal/switcher`

- [x] **T3:** Implement automatic `PreferUltra` Ultra-to-Pro fallback when all Ultra accounts are exhausted, parse `disabled: true` quota buckets in `quota.go`, and sync `PreferUltra` tier fallback in Control Center API/UI
  - **Covers:** AC-3
  - **Files:** `booster/internal/switcher/strict_threshold_and_fallback_test.go`, `booster/internal/switcher/quota.go`, `booster/internal/switcher/sorter.go`, `booster/internal/switcher/engine.go`, `booster/internal/server/server_test.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -C booster -count=1 -run "TestPreferUltra|TestTierToggles" ./internal/switcher && go test -C booster -count=1 -run "TestServer_PreferUltraConfigAndUI" ./internal/server`
