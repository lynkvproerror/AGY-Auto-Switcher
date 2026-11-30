# Tasks: Unblock Manual Account Switch & Suppress False Busy Error Banner

- [x] **T1:** Add TDD tests in `patcher_cont_test.go` and `guiwatch_test.go` for `PatchedSites == 28`, forced manual gate init (`0x1409E320D` = `9090`), zero-call `pclntab`-safe hook (`0x1409E322F` & `0x1409E3425`), and `ErrSwitchGateBusy` banner suppression (`0x1409E7CF6` & `0x1409D2524`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/guiwatch/patcher_cont_test.go`, `booster/internal/guiwatch/guiwatch_test.go`
  - **Verify:** `cd booster && go test ./internal/guiwatch` (RED before implementation)

- [x] **T2:** Implement `ManualSwitchGateForceInit`, updated zero-call `ManualSwitchGateHook`/`ManualSwitchGateCave`, and `SuppressAutoSwitchBusyStatusHook`/`SuppressAutoSwitchBusyStatusCave` in `patcher.go`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/guiwatch/patcher.go`
  - **Verify:** `cd booster && go test -v -count=1 ./...`

- [x] **T3:** Rebuild `AGY-OAuth-Booster.exe`, prepare `AGY_Auto_Switcher_Pro.exe` (`patched=28`), restart Session 1 app cleanly, verify `/api/status` & `sdd_helper.py audit` (`6/6`), check PII cleanliness, and push to `origin/main`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `specs/012-fix-manual-switch-and-busy-status/spec.md`, `specs/012-fix-manual-switch-and-busy-status/tasks.md`
  - **Verify:** `go test -v -count=1 ./...`, `--prepare-pro`, `sdd_helper.py audit`, `git push`
