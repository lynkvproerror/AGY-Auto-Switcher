# Tasks: Harden Status Summary Cache And Watchdog Liveness

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Add singleflight + `4.5s` cold-cache-tolerant `QueryDefaultUserStatusSummary` caching in `idlegate` and last-known summary fallback in `switcher.Engine` so `ActiveEmail` never blanks to `""` on transient `GetUserStatus` timeouts
  - **Covers:** AC-1
  - **Files:** `booster/internal/switcher/proxy_drift_lock_test.go`, `booster/internal/idlegate/detector_windows.go`, `booster/internal/switcher/wincred_windows.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go test -C booster -count=1 -run "TestProxyDriftLock|TestActiveSummaryNeverBlanks" ./internal/switcher`

- [x] **T2:** Add fast `/api/healthz` endpoint, deduplicate `Status()` call inside `/api/status`, and harden `supervise_windows.go` HTTP liveness probing so `3s` `GetUserStatus` round-trips never trigger `3.5s` wedged-daemon kills
  - **Covers:** AC-2
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/server.go`, `booster/cmd/as-oauth-booster/supervise_windows_test.go`, `booster/cmd/as-oauth-booster/supervise_windows.go`
  - **Verify:** `go test -C booster -count=1 -run "TestServer_Healthz" ./internal/server && go test -C booster -count=1 ./cmd/as-oauth-booster`
