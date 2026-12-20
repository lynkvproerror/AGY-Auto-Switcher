# Tasks: Fix Eliminate False User Canceled Agent Stops

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Harden `idlegate` multi-hub partial RPC timeout recovery, `45s` mid-turn thinking window, non-quota `GENERIC` tool-error protection, and initial `USER_INPUT` prompt-thinking protection
  - **Covers:** AC-2, AC-3, AC-4
  - **Files:** `booster/internal/idlegate/midturn_partial_hub_test.go`, `booster/internal/idlegate/ls_rpc.go`, `booster/internal/idlegate/detector.go`, `booster/internal/idlegate/detector_windows.go`
  - **Verify:** `go test -C booster -count=1 ./internal/idlegate`

- [x] **T2:** Eliminate `authBroken` busy force-commit while per-step proxy is active, shield `isBusyForWinCredCommit` & `ReconcilePinnedAccount` with `InFlightSteps > 0` + `TurnSourceSQLiteFallback`, and defer mid-stream `SetCloudCodeURL` rebinds until `InFlightSteps == 0`
  - **Covers:** AC-1, AC-2, AC-4
  - **Files:** `booster/internal/switcher/no_false_user_cancel_test.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go test -C booster -count=1 -run "TestNoFalseUserCancel|TestProxyDriftLock|TestMaintainWinCredSessionLease|TestPerStepProxy|TestStrictThreshold" ./internal/switcher`
