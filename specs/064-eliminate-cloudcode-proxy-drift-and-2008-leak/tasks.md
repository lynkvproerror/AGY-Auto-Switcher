# Tasks: Eliminate Cloudcode Proxy Drift And 2008 Leak

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Add pre-generation exhausted-target validation (`ValidateGenerationTarget`), `OnStepIdle` step-boundary callback, and `MaxFailoverAttempts = 12` in `ccpaproxy`
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/ccpaproxy/proxy_test.go`, `booster/internal/ccpaproxy/proxy.go`
  - **Verify:** `go test -C booster -count=1 ./internal/ccpaproxy`

- [x] **T2:** Implement TTL-bounded hub binding, `InFlightSteps`-safe step-boundary proxy lock, immediate post-`CheckHubsAuthValid` re-lock, active-traffic drift self-healing, and pre-generation quota validator in `switcher`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/proxy_drift_lock_test.go`, `booster/internal/switcher/wincred_windows.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go test -C booster -count=1 -run "TestProxyDriftLock|TestStrictThreshold|TestDeferredProxy|TestProxyFailover|TestPerStepProxy" ./internal/switcher`

- [x] **T3:** Wire post-`/api/ui-sync/wait` staggered proxy re-lock in `server.go` to defeat delayed Electron workbench `GetAuthStatus` endpoint resets
  - **Covers:** AC-3
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/server.go`
  - **Verify:** `go test -C booster -count=1 -run "TestServer_UISync|TestUISync" ./internal/server`
