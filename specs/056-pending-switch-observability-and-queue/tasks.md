# Tasks: Pending Switch Observability And Queue

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Write failing TDD tests and implement active root conversation title extraction (`ActiveTitles`) in `idlegate`
  - **Covers:** AC-1
  - **Files:** `booster/internal/idlegate/idlegate_test.go`, `booster/internal/idlegate/ls_rpc.go`, `booster/internal/idlegate/detector_windows.go`, `booster/internal/idlegate/detector.go`, `booster/internal/idlegate/gate.go`
  - **Verify:** `go test -count=1 ./internal/idlegate`
- [x] **T2:** Write failing TDD tests and implement dynamic `WAITING_IDLE` counter updates, timeline logging, `CancelPendingManualSwitch`, `QueueOrExecuteManualSwitch` (`2h` cap), and live active-quota polling during `WAITING_IDLE` in `switcher`
  - **Covers:** AC-2, AC-3
  - **Files:** `booster/internal/switcher/instant_autoswitch_test.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go test -count=1 ./internal/switcher`
- [x] **T3:** Write failing TDD tests and implement `async_when_busy` + `/api/switcher/cancel-wait` in `server.go` and non-blocking pending-switch UI controls (`⚡ Đổi ngay` + `✕ Hủy chờ` + active chat titles) in `ui/index.html`
  - **Covers:** AC-1, AC-3
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -count=1 ./internal/server && go vet ./...`
