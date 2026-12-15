# Tasks: Accurate 5H Autoswitch And Zero Chat Cancel

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Write failing TDD tests and implement `ClassifyQuotaResetWindow`, window-classified `QueryUserStatusSummaryRPC` 5h/Weekly fields, and `LiveRPCTurnFreshWindow = 30m` live-RPC deep-thinking protection
  - **Covers:** AC-1, AC-3
  - **Files:** `booster/internal/idlegate/ls_rpc.go`, `booster/internal/idlegate/detector_windows.go`, `booster/internal/idlegate/ls_rpc_test.go`, `booster/internal/idlegate/idlegate_test.go`
  - **Verify:** `go test -count=1 ./internal/idlegate`
- [x] **T2:** Write failing TDD tests and implement real-time `QuotaStore` window clamping, deterministic 5h vs Weekly `EvaluateAutoSwitchTriggerWithContext`, and strict `ComputePoolWindowThresholds` 5h slider preservation
  - **Covers:** AC-1
  - **Files:** `booster/internal/switcher/quota.go`, `booster/internal/switcher/engine.go`, `booster/internal/switcher/weekly_hourly_quota_test.go`
  - **Verify:** `go test -count=1 -run "TestWindowSeparated|TestLiveSummary|TestLastMileDrain|TestLargeContext" ./internal/switcher`
- [x] **T3:** Write failing TDD tests and implement unconditional mid-turn `ShouldDeferProactiveAutoSwitchWhileBusy` protection, `Engine.Run` post-turn immediate quota refresh + visible deferred status, and `waitLiveRPCTurnBoundary` across `SwitchManual` & evacuations
  - **Covers:** AC-2, AC-3, AC-4
  - **Files:** `booster/internal/switcher/engine.go`, `booster/internal/switcher/instant_autoswitch_test.go`, `booster/internal/server/server.go`, `booster/internal/server/server_test.go`
  - **Verify:** `go test -count=1 ./internal/switcher ./internal/server`
- [x] **T4:** Write failing TDD tests and harden `uisync` `ObserverVersion = 5` for 5-byte framed `application/grpc-web+json` and `application/grpc-web+proto` auth responses
  - **Covers:** AC-5
  - **Files:** `booster/internal/uisync/observer.go`, `booster/internal/uisync/uisync_test.go`
  - **Verify:** `go test -count=1 ./internal/uisync`
- [x] **T5:** Pass full `go vet ./...` and `14/14` package tests, audit SDD Level 6/6, rebuild `-H=windowsgui` `AGY-OAuth-Booster.exe`, and hot-reload into Windows Session 1 without touching `Antigravity.exe` or `language_server.exe`
  - **Covers:** AC-1, AC-2, AC-3, AC-4, AC-5
  - **Files:** `AGY-OAuth-Booster.exe`, `specs/052-accurate-5h-autoswitch-and-zero-chat-cancel/spec.md`, `specs/052-accurate-5h-autoswitch-and-zero-chat-cancel/tasks.md`
  - **Verify:** `go vet ./... && go test -count=1 -p 3 ./...`
