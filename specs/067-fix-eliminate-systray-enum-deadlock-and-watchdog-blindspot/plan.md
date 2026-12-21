# Plan: Fix Eliminate Systray Enum Deadlock And Watchdog Blindspot

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.24 standard library + Win32 `user32.dll` / `kernel32.dll` lazy procs (`syscall`), zero external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/systray/systray_windows.go` (`getWindowTextNonBlocking`, `findMatchingTopLevelWindow`, `Manager.Status`)
  - `booster/internal/server/server.go` (`/api/status`, `/api/daemon/restart`, `NewAppServer`)
  - `booster/cmd/as-oauth-booster/supervise_windows.go` & `main.go` (`probeLocalDaemonHTTP`, `terminateWedgedPeerProcesses`, `--restart` CLI flag, `switcher.RelaunchSelfElevated`)
- **Shared Utilities:** `switcher.CurrentProcessIntegrityRID`, `switcher.IntegrityRIDHigh`, `switcher.RelaunchSelfElevated`, `idlegate.SingletonMutexExists`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Existing JSON schema of `/api/status`, `/api/healthz`, `/api/systray/status`, and all `/api/switcher/*` endpoints.
  - `>= 25s` total watchdog HTTP patience (`defaultWatchdogPollInterval * defaultWedgedHTTPProbeEvery * defaultWedgedHTTPMaxFailures == 28s`) so cold `GetUserStatus` calls never cause false watchdog kills.
  - Zero disruption to `Antigravity.exe` and `language_server.exe`.
- **Structural / Language Changes:**
  1. **`booster/internal/systray/systray_windows.go`:**
     - Replace synchronous cross-process `procShowWindow` (`ShowWindow`) with `procShowWindowAsync` (`ShowWindowAsync`) and add `swpAsyncWindowPos = 0x4000` (`SWP_ASYNCWINDOWPOS`) to `SetWindowPos` in `bringWindowToFront`, `HideWindow`, and `ToggleWindow` so cross-process Edge/Chrome window transitions NEVER block `winMu` or the tray thread.
     - Trust `InternalGetWindowText` exclusively whenever available (never falling through to synchronous `GetWindowTextLengthW`/`GetWindowTextW`), and use `SendMessageTimeoutW` (`80ms`) only if `InternalGetWindowText` is absent.
     - Make `Manager.Status()` completely non-blocking under contention: use `m.winMu.TryLock()` with cached `lastWindowExists` / `lastWindowVisible` atomic state so HTTP `/api/systray/status` and `/api/status` NEVER stall even if a tray action is currently holding `winMu`, and never hold `m.mu` across `Shell_NotifyIconW`.
  2. **`booster/internal/server/server.go`:**
     - Add `SetRestartHandler(fn func())` and `POST /api/daemon/restart` (loopback-only) so local CLI/admin tools can trigger a clean daemon self-recycle without detaching the proxy or marking user-quit.
     - Guard `s.systrayCtrl.Status()` inside `/api/status` with a bounded `400ms` timeout helper so `/api/status` can never hang even if a custom `systray.Controller` blocks.
  3. **`booster/cmd/as-oauth-booster/supervise_windows.go` & `main.go`:**
     - In `probeLocalDaemonHTTP`: verify `/api/status` returns `200 OK` within `timeout` (`4500ms` in `runWatchdogMode`) instead of short-circuiting on `/api/healthz` alone, so a deadlocked `/api/status` handler is always caught and auto-healed after 10 failed probes (`~28s`).
     - In `runWatchdogEnsureOnce`: also check `probeLocalDaemonHTTP` if the daemon mutex is held, or let the persistent `--watchdog` recover it; add `--restart` CLI flag in `main.go` that posts `POST /api/daemon/restart` (or self-elevates via `switcher.RelaunchSelfElevated` to force-recycle `AGY-OAuth-Booster.exe` when `/api/daemon/restart` is unreachable on an older wedged binary and immediately starts the fresh daemon + watchdog).

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:** Baseline deadlocked indefinitely (`> 6000ms` timeout on `/api/status` and `/api/systray/status`, tray HWND marked `IsHungAppWindow=1`) when encountering an empty-title non-pumping `WorkerW` HWND, while watchdog ignored the hang because `/api/healthz` returned `200`. Target completes `getWindowTextNonBlocking` in `< 5ms` on empty-title non-pumping HWNDs, keeps `/api/status` `< 500ms` even under simulated tray deadlock, and auto-recovers wedged `/api/status` instances via watchdog + `--restart`.
- **Rollback Plan:** Revert the isolated commits on `systray_windows.go`, `server.go`, `supervise_windows.go`, and `main.go`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -C booster -trimpath -ldflags="-s -w -H=windowsgui" -o ../AGY-OAuth-Booster.new.exe ./cmd/as-oauth-booster`
- **Test:** `go test -C booster -count=1 ./...`
- **Lint:** `go vet -C booster ./...`

## Risks & Mitigations
- **Risk:** Live PIDs `38260` & `16016` are running an older binary (without `/api/daemon/restart`) at High Integrity (`0x3000`) while our current shell token is Medium Integrity (`0x2000`).
- **Mitigation:** Build `AGY-OAuth-Booster.exe` with `--restart` self-elevation (`RelaunchSelfElevated` / Task Scheduler XML update), invoke `AGY-OAuth-Booster.exe --restart --port 18990 --repo ...` so the High-IL child terminates the wedged High-IL PIDs `38260` & `16016` and launches the upgraded daemon + watchdog cleanly!
