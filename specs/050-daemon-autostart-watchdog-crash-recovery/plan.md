# Plan: Daemon Autostart Watchdog Crash Recovery

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / Repo)
- **Stack & Libraries:** Go 1.25.7 standard library (`context`, `crypto/sha256`, `encoding/binary`, `encoding/hex`, `errors`, `flag`, `fmt`, `net`, `net/http`, `os`, `os/exec`, `os/signal`, `path/filepath`, `runtime/debug`, `strconv`, `strings`, `sync`, `syscall`, `time`, `unicode/utf16`, `unsafe`) inside `booster/` (`module as-oauth-booster`) — zero external dependencies.
- **Existing Modules:**
  - `booster/internal/autostart/autostart.go`: `Manager`, `EncodeUTF16LEWithBOM`, `DecodeVBSContent`, `SetEnabled`, `Status`.
  - `booster/internal/idlegate/mutex_windows.go`: `AcquireSingletonMutex`, `DefaultBoosterSingletonMutexName`, `SanitizeMutexUser`.
  - `booster/internal/systray/systray_windows.go` & `types.go`: `Manager`, `Config`, `cmdQuitApp`, `wmEndSession`, `wmClose`.
  - `booster/cmd/as-oauth-booster/main.go`: daemon startup, UIPI elevation handoff, HTTP Control Center server, tray wiring.

## Architecture & Behavioral Invariants
- **Must Preserve:**
  - Never interrupt or restart `Antigravity.exe` or `language_server*.exe`.
  - Never connect to Chrome CDP port `9222` or touch default Chromium `User Data` directories.
  - Keep `-H=windowsgui` (`PE_SUBSYSTEM = 2`) windowless execution and High-IL (`0x3000`) UIPI self-elevation intact.
- **Components Implemented:**
  1. **`booster/internal/lifecycle`:** Append-only UTF-8 lifecycle journal (`logs/daemon_lifecycle.log`, 1 MiB single-generation `.1` rotation), `debug.SetCrashOutput` crash capture (`logs/daemon_crash.log`), and user-quit marker (`logs/user_quit.flag`).
  2. **`booster/internal/watchdog`:** Pure, deterministic supervision engine with `DeadConfirms = 2` UIPI-handoff grace period, exponential backoff (`2s -> 60s`, reset after `120s` healthy uptime), and `UserQuit` exit semantics.
  3. **`booster/internal/idlegate/mutex_windows.go` & `mutex_other.go`:** Non-creating `SingletonMutexExists` via `kernel32!OpenMutexW(SYNCHRONIZE)` (treating `ERROR_ACCESS_DENIED` across Medium->High IL as alive) plus `DefaultWatchdogMutexName`.
  4. **`booster/internal/systray`:** `OnQuitReason` (`QuitReasonTrayMenu`, `QuitReasonEndSession`, `QuitReasonWMClose`) distinguishing intentional user tray exit from external `WM_CLOSE`.
  5. **`booster/internal/autostart/tasks.go`, `runner_windows.go`, `runner_other.go`, `autostart.go`:** Opt-out marker (`logs/autostart_optout.flag`), `EnsureEnabled()` self-healing, and dual-anchor Windows Task Scheduler XML registration (`\AGY-Auto-Switcher-Logon` with `ExecutionTimeLimit=PT0S` + `\AGY-Auto-Switcher-Watchdog` 1-minute `--watchdog-ensure` heartbeat, `DisallowStartIfOnBatteries=false`, `StopIfGoingOnBatteries=false`, `HighestAvailable` with `LeastPrivilege` fallback).
  6. **`booster/cmd/as-oauth-booster/supervise_windows.go`, `supervise_other.go`, `main.go`:** Detached `CREATE_BREAKAWAY_FROM_JOB` mutual supervision (`--watchdog` <-> daemon every `15s`), `<5ms` `--watchdog-ensure` Task Scheduler entrypoint, `listenDaemonTCP` 5-second retry on fixed port `18990` (eliminating silent random-port fallback), and 30-second hung-TCP wedged-daemon termination & recovery.

## Commands & Verification Strategy
- **Static Analysis:** `cd booster && go vet ./...`
- **Unit & Integration Tests:** `cd booster && go test -count=1 -p 3 ./...`
- **Production Build:** `cd booster && go generate ./cmd/as-oauth-booster && go build -trimpath -ldflags="-s -w -H=windowsgui" -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **Live Session 1 & Crash-Recovery Drill:** Launch in Session 1, verify `schtasks /Query`, force-kill daemon PID and confirm automatic resurrection of port `18990` + tray icon, force-kill watchdog PID and confirm automatic respawn.
