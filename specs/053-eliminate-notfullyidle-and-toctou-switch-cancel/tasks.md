# Tasks: Eliminate Notfullyidle And Toctou Switch Cancel

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Write failing TDD tests and implement 5-flag `CancelAllActive` activity detection (`CASCADE_RUN_STATUS_BUSY`/`CANCELING`, `ListBackgroundTasks` RPC, live-cross-checked `not_fully_idle != 0` SQLite summary rows, and `0001-01-01` zero-timestamp running subagent handling)
  - **Covers:** AC-1
  - **Files:** `booster/internal/idlegate/ls_rpc.go`, `booster/internal/idlegate/detector_windows.go`, `booster/internal/idlegate/ls_rpc_test.go`, `booster/internal/idlegate/idlegate_test.go`
  - **Verify:** `go test -count=1 ./internal/idlegate`
- [x] **T2:** Write failing TDD tests and implement zero-TOCTOU pre-write `waitLiveRPCTurnBoundary` in `TriggerAutoSwitch` & `executePreparedSwitchLocked`, `TurnSourceTranscriptMidTurn` barrier coverage, post-`RefreshQuotas` `Engine.Run` re-probe, and `ReconcilePinnedAccount` live-turn deferral
  - **Covers:** AC-2
  - **Files:** `booster/internal/switcher/engine.go`, `booster/internal/switcher/instant_autoswitch_test.go`
  - **Verify:** `go test -count=1 -run "TestSwitchManual|TestEngine_Run|TestTriggerAutoSwitch|TestReconcilePinned|TestInstantAutoSwitch" ./internal/switcher`
- [x] **T3:** Write failing TDD test and bump `ObserverVersion = 6` with proto3 omitted-boolean `isAuthGenShape` hardening, pass full `go vet` + 14/14 package tests, hot-deploy `AGY-OAuth-Booster.exe` into Session 1, and execute live account switch test verifying zero stopped agents/subagents
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/uisync/observer.go`, `booster/internal/uisync/uisync_test.go`, `AGY-OAuth-Booster.exe`, `specs/053-eliminate-notfullyidle-and-toctou-switch-cancel/tasks.md`
  - **Verify:** `go vet ./... && go test -count=1 -p 4 ./...`
- [x] **T4:** Fix >30m subtree-effective ancestor timestamp propagation & background-task wakeup handoff, `IsLanguageServerProcessAlive` recycled-PID `KILL_LS` guard, post-switch stale `QuotaStalledAt` suppression (`MarkQuotaStallHandled`), `TurnSourceTranscriptMidTurn` + `ActiveStepCount` deferral progress, and `ReconcilePinnedAccount` `switchMu` serialization; re-verify 14/14 packages and hot-deploy live binary
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/idlegate/ls_rpc.go`, `booster/internal/idlegate/detector_windows.go`, `booster/internal/idlegate/detector.go`, `booster/internal/idlegate/gate.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go vet ./... && go test -count=1 -p 4 ./...`
