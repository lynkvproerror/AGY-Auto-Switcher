# Tasks: Clean Quit Fix (Tắt hoàn toàn & Booster Exit Sync)

- [x] **T1:** Add TDD tests for 4 WaitGroup-Wait NOP patch sites and `ProExitWatcher` state machine
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/guiwatch/patcher_cont_test.go`, `booster/internal/guiwatch/pro_lifecycle_test.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/guiwatch` (fails RED before implementation)
- [x] **T2:** Add the 4 verified non-blocking shutdown PE patches in `patcher.go` and shared process check + `ProExitWatcher`
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/guiwatch/patcher.go`, `booster/internal/idlegate/detector_windows.go`, `booster/internal/guiwatch/pro_lifecycle.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/guiwatch ./internal/idlegate`
- [x] **T3:** Wire `--watch-pro` / `--production` auto-shutdown in `main.go` with idempotent teardown
  - **Covers:** AC-3
  - **Files:** `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `cd booster && go test -v -count=1 ./...`
- [x] **T4:** Rebuild `AGY-OAuth-Booster.exe`, regenerate `AGY_Auto_Switcher_Pro.exe`, verify live quit-sync + app restart, audit SDD & PII, and push to `origin/main`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `specs/005-clean-quit-fix/spec.md`, `specs/005-clean-quit-fix/tasks.md`
  - **Verify:** `go test -v -count=1 ./...`, live Pro+Booster quit check, `sdd_helper.py audit clean-quit-fix`, git PII scan, `git push`
