# Tasks: Daemon Autostart Watchdog Crash Recovery

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Implement persistent UTF-8 lifecycle journal (`daemon_lifecycle.log` rotation), `debug.SetCrashOutput` (`daemon_crash.log`), and user-quit marker (`user_quit.flag`)
  - **Covers:** AC-2, AC-5
  - **Files:** `booster/internal/lifecycle/lifecycle.go`, `booster/internal/lifecycle/lifecycle_test.go`
  - **Verify:** `go test -count=1 ./internal/lifecycle`
- [x] **T2:** Implement pure watchdog supervision engine (`DeadConfirms` grace period, exponential `2s..60s` backoff, `120s` healthy reset, `UserQuit` respect)
  - **Covers:** AC-1, AC-2, AC-4, AC-7
  - **Files:** `booster/internal/watchdog/watchdog.go`, `booster/internal/watchdog/watchdog_test.go`
  - **Verify:** `go test -count=1 ./internal/watchdog`
- [x] **T3:** Implement `OptOutPath`, `EnsureEnabled`, and battery-safe/unlimited-uptime Windows Scheduled Task XML builders & runners (`\AGY-Auto-Switcher-Logon` + `\AGY-Auto-Switcher-Watchdog`)
  - **Covers:** AC-6
  - **Files:** `booster/internal/autostart/autostart.go`, `booster/internal/autostart/tasks.go`, `booster/internal/autostart/runner_windows.go`, `booster/internal/autostart/runner_other.go`, `booster/internal/autostart/ensure_test.go`
  - **Verify:** `go test -count=1 ./internal/autostart`
- [x] **T4:** Add non-racy `OpenMutexW` `SingletonMutexExists` + `DefaultWatchdogMutexName` and `OnQuitReason` tray quit-reason classification
  - **Covers:** AC-2, AC-7
  - **Files:** `booster/internal/idlegate/mutex_windows.go`, `booster/internal/idlegate/mutex_other.go`, `booster/internal/idlegate/mutex_exists_windows_test.go`, `booster/internal/systray/types.go`, `booster/internal/systray/quit_reason_windows.go`, `booster/internal/systray/quit_reason_test.go`
  - **Verify:** `go test -count=1 ./internal/idlegate ./internal/systray`
- [x] **T5:** Wire `--watchdog`, `--watchdog-ensure`, `listenDaemonTCP` 5s fixed-port retry, 30s hung-port wedged-daemon recovery, and exit-reason logging
  - **Covers:** AC-1, AC-3, AC-5
  - **Files:** `booster/cmd/as-oauth-booster/main.go`, `booster/cmd/as-oauth-booster/supervise_windows.go`, `booster/cmd/as-oauth-booster/supervise_other.go`, `booster/cmd/as-oauth-booster/supervise_windows_test.go`
  - **Verify:** `go vet ./... && go test -count=1 ./cmd/as-oauth-booster`
- [x] **T6:** Run full `14/14` package tests, build `PE_SUBSYSTEM=2` binary, hot-deploy in Session 1, verify Scheduled Tasks registration, and execute live force-kill recovery drills
  - **Covers:** AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7
  - **Files:** `AGY-OAuth-Booster.exe`, `specs/050-daemon-autostart-watchdog-crash-recovery/spec.md`, `specs/050-daemon-autostart-watchdog-crash-recovery/tasks.md`
  - **Verify:** `go test -count=1 -p 3 ./...`
