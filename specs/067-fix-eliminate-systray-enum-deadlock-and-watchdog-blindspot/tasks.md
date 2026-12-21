# Tasks: Fix Eliminate Systray Enum Deadlock And Watchdog Blindspot

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Eliminate cross-process `ShowWindow`/`SetWindowPos`/`GetWindowTextW` blocking and `winMu` contention in `systray_windows.go` (`ShowWindowAsync`, `SWP_ASYNCWINDOWPOS`, `TryLock` cached `Status()`, and pure `InternalGetWindowText`)
  - **Covers:** AC-1
  - **Files:** `booster/internal/systray/systray_windows_test.go`, `booster/internal/systray/systray_windows.go`
  - **Verify:** `go test -C booster -count=1 ./internal/systray`

- [x] **T2:** Isolate `/api/status` against slow tray controllers, add single-flight `AbortController` polling in `index.html`, add loopback `POST /api/daemon/restart`, require `/api/status` liveness in watchdog HTTP probes, and add self-elevating `--restart` flag
  - **Covers:** AC-2, AC-3, AC-4
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`, `booster/cmd/as-oauth-booster/supervise_windows_test.go`, `booster/cmd/as-oauth-booster/supervise_windows.go`, `booster/cmd/as-oauth-booster/supervise_other.go`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `go test -C booster -count=1 -run "TestServer_StatusNeverHangs|TestServer_Healthz" ./internal/server && go test -C booster -count=1 ./cmd/as-oauth-booster`
