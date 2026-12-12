# Plan: Fix Uipi Integrity And Websocket Onboarding Cloak

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.25.7 standard library (`bytes`, `context`, `encoding/json`, `flag`, `fmt`, `os`, `path/filepath`, `runtime`, `strconv`, `strings`, `sync`, `sync/atomic`, `syscall`, `time`, `unsafe`) inside `booster/` (`module as-oauth-booster`) — zero external dependencies added.
- **Existing Modules / Schemas:**
  - `booster/internal/switcher/wincred_windows.go`: `advapi32`, `kernel32Sw`, `procOpenProcess`, `procWaitForSingleObject`, `procCloseHandle`, `system32LazyDLL`, `terminateAndWaitProcessWin32`.
  - `booster/internal/switcher/onboarding_windows.go` & `onboarding_other.go`: `IsOnboardingWatcherProcess`, `CleanupOrphanOnboardingWatchers`, `startHiddenDesktopJobProcess`, `DismissOnboardingModal`, `RunOnboardingPopupWatcher`.
  - `booster/internal/switcher/engine.go`: `Engine.syncOnboardingState`, `Engine.executePreparedSwitchLocked`, `Engine.ReconcilePinnedAccount`.
  - `booster/internal/uisync/observer.go` & `booster/internal/uisync/asar.go`: `BridgeMarker`, `isExactBridgeInstalled`, `EnsureBridge`, `renderPreloadObserverSnippet`.
  - `booster/cmd/as-oauth-booster/main.go` & `booster/internal/idlegate/mutex_windows.go`: daemon startup, singleton mutex acquisition (`idlegate.AcquireSingletonMutex`), Session 1 `systray` manager.
- **Shared Utilities:**
  - Reuse `advapi32` (`OpenProcessToken`, `GetTokenInformation` with `TokenIntegrityLevel = 25`, `RegOpenKeyExW`, `RegQueryValueExW`, `RegCloseKey`), `kernel32Sw` (`CreateEventW`, `SetEvent`, `GetCurrentProcess`), and `shell32.dll` (`ShellExecuteExW` with verb `"runas"`).

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - **NEVER kill or restart `Antigravity.exe` or `language_server*.exe`** during build, test, or live hot-deploy.
  - **NEVER connect to Chrome CDP port `9222`** or touch default Chromium `User Data` directories.
  - Keep `<requestedExecutionLevel level="asInvoker" uiAccess="false"/>` inside `gen_rsrc.go` so `CreateProcessW` / `exec.Command` CLI flags (`--version`, `--prepare-pro`, `--cleanup-drafts`, `--import-file`, `--enable-autostart`, `--disable-autostart`) NEVER fail with `ERROR_ELEVATION_REQUIRED (740)`.
  - Preserve `IsOnboardingWatcherProcess` signature compatibility (`UIAutomationClient`, `function Invoke-OnceOnboardingDismiss`, `function Test-IsTermsModalContainer`) and `BridgeMarker` (`/* AGY_ZERO_RELOAD_UI_SYNC_V2 */` with `isExactBridgeInstalled` exact-snippet upgrade from clean `.agy-orig.bak`).
  - Keep all existing tests in `booster/...` passing unmodified.
- **Structural / Language Changes:**
  1. **Win32 UIPI Integrity Detection, Singleton-First Ordering & Safe Self-Elevation (`booster/internal/switcher/integrity_windows.go`, `integrity_other.go`, `booster/internal/idlegate/mutex_windows.go`, `booster/cmd/as-oauth-booster/main.go`):**
     - Implement pure Win32 `CurrentProcessIntegrityRID() uint32`, `ProcessIntegrityRID(pid uint32) (uint32, error)`, `MaxRunningTargetIntegrityRID() uint32` (scanning `Antigravity.exe`, `language_server.exe`, `language_server_windows_x64.exe`), `IsAdminSplitTokenWithSilentElevation() bool` (checking `TokenElevationTypeLimited == 3` or launcher-lowered `TokenElevationTypeFull == 2` at `<0x3000` + `ConsentPromptBehaviorAdmin == 0`), and `ShouldRelaunchForUIPI(...) bool`.
     - Acquire `SingletonMutex` BEFORE checking `ShouldRelaunchForUIPI` (and treat `ERROR_ACCESS_DENIED` as `alreadyRunning = true`) so secondary UI-open clicks from `0x2000` Explorer immediately forward `/api/window/show` without UAC or background `"runas"` spawns.
     - Implement `RelaunchSelfElevated(exePath string, args []string, workDir string) error` with Explorer `CLSID_ShellWindows` brokering for launcher-lowered hybrid tokens (`TokenIsElevated == 1, RID < 0x3000`, returning error without poisoned direct `"runas"` fallthrough when Explorer is unreachable) plus a runtime `uipiHandoffCh` watchdog in `main.go` with non-elevated `--elevated-relaunch` respawn fallback if UAC is declined.
  2. **Event-Signaled Compiled C# Portal-Scoped `<20ms` Turbo UIA Watcher (`booster/internal/switcher/onboarding_windows.go`, `onboarding_other.go`, `engine.go`):**
     - Create a Win32 Named Auto-Reset Event `Local\AGY_Onboarding_SwitchBurst` (`SignalOnboardingBurst()`) pulsed synchronously inside `Engine.syncOnboardingState(..., true)` (before `OnUISync` wakes `V1`!) and inside `DismissOnboardingModal`.
     - Upgrade `AgyWin32Finder` in `onboarding_windows.go` (disk-cached SHA-256 compiled `.dll` loaded lock-free via `ReadAllBytes` + in-memory fallback) with `s_hubDocCache`, `s_hubBodyCache`, and UIA `CacheRequest` so every scan strictly inspects top-level portal siblings and direct `#root` portal containers in `<20ms` without ever descending into `#root`'s conversation/workspace DOM (`0` `1.8s` stalls, `0` false clicks inside `#root`), auto-enters `16ms` turbo burst on `GetForegroundWindow()` focus transitions into `Antigravity.exe`, and maintains `< 0.5%` idle CPU and `< 45 MB` WorkingSet.
  3. **WebSocket `/connect-websocket` Causal Barrier, UIA-Safe Zero-Paint DOM Cloak & Microtask Auto-Accept (`booster/internal/uisync/observer.go`):**
     - Enhance `mainHook` in `renderPreloadObserverSnippet` (while preserving all existing IPC `storage:update-items`, `focus`, `600000ms` `setInterval`, and `fetch` hooks) with:
       - `window.WebSocket` (`/connect-websocket`) stream interceptor that wraps both `ws.onmessage` and `ws.addEventListener('message', ...)` / `ws.removeEventListener('message', ...)` (`handleEvent`, `once`, `capture`, `AbortSignal`), buffers ALL `/GetUserStatus` frames (`data`, `end`, `error`) in per-stream FIFO order, extracts exact server-cased `userStatus.email` on `data`, awaits `storage:update-items` (`fze.cache` update) BEFORE delivering either `data` or `end` to any listener, and rebuilds `app.asar.agy-staged` cleanly from `app.asar.agy-orig.bak`.
       - CSS cloak `#__agy_terms_cloak`: `[data-base-ui-portal]:has([data-testid="post-onboarding-terms-body"]),[data-floating-ui-portal]:has([data-testid="post-onboarding-terms-body"]),.agy-dialog:has([data-testid="post-onboarding-terms-body"]){opacity:0!important;pointer-events:none!important;}` (omitting `visibility:hidden` so Chromium's UIA accessibility tree is never blinded) so zero pixels or backdrop blur ever paint.
       - Synchronous `MutationObserver` on `document.documentElement` with a `90ms` post-mount retry timer that detects `[data-testid="post-onboarding-terms-body"]`, locates the enabled `"Continue"` `<button>` inside `[role="dialog"],.agy-dialog,[data-base-ui-portal]`, and invokes `.click()` on the same microtask.
  4. **Medium-IL (`0x2000`) Desktop User Browser De-Elevation & Tray UIPI Message Filter (`booster/internal/switcher/integrity_windows.go`, `integrity_other.go`, `booster/internal/browserscan/scanner.go`, `family_sync.go`, `booster/cmd/as-oauth-booster/main.go`, `booster/internal/systray/systray_windows.go`):**
     - Implement `switcher.StartMediumIntegrityProcess` and `switcher.OpenMediumIntegrityURL` so when `AGY-OAuth-Booster.exe` runs at `High IL (0x3000)`, all user browser launches (`defaultOpenProfileURL`, `launchOffscreenFamilyWindow`, `openBrowserURL`, `openDesktopAppWindow`) duplicate the interactive Session 1 desktop shell's genuine unelevated `Medium IL (0x2000)` token (`TokenIsElevated == 0`, `GetShellWindow` / same-session `explorer.exe` + `CreateEnvironmentBlock` + `CreateProcessWithTokenW`, with automatic `CLSID_ShellWindows` `ShellExecute("open")` fallback if `seclogon` is disabled) so browsers never inherit `High IL (0x3000)` or break `ProcessSingleton` IPC with an already-open `Medium IL (0x2000)` Chrome/Edge.
     - Whitelist `wmTrayCallback` and `TaskbarCreated` via `ChangeWindowMessageFilterEx(..., MSGFLT_ALLOW)` on `AGYAutoSwitcherTrayHiddenWnd` so `Medium IL` Explorer taskbar notifications reach the `High IL` tray window across Explorer restarts.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - Cross-UIPI (`0x2000 -> 0x3000`) visible elements & dismissal rate: `0` elements (`0%` dismissed, popup stuck permanently) -> `High IL 0x3000` (`100%` dismissed).
  - Post-switch dismissal latency on running `V1` window: `infinite` (blocked by UIPI) / `1,842ms` (`#root` full-tree stall in prior attempt) -> `< 20ms` warm C# portal-scoped `CacheRequest` turbo scan (inside initial transparent frames of `200ms` `modalFadeIn`).
  - Idle watcher CPU consumption: `~4–10%` of 1 core -> `< 0.5%` compiled C# `EventWaitHandle` + `s_hubBodyCache` loop.
  - Antigravity v2.39.0 `/connect-websocket` preload protection (next launch): bypassed `window.fetch` -> `/connect-websocket` causal storage barrier + `0.000ms` UIA-safe CSS cloak + microtask auto-accept with `90ms` retry.
- **Rollback Plan:** Revert commit, rebuild `AGY-OAuth-Booster.exe`, and restore `app.asar` from `app.asar.agy-orig.bak` when Antigravity is closed.

## Commands & Verification Strategy
- **Build / Typecheck:** `go generate ./cmd/as-oauth-booster && go build -trimpath -ldflags="-s -w -H=windowsgui" -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster` (from `booster/`)
- **Test:** `go test -count=1 ./...` (from `booster/`)
- **Lint:** `go vet ./...` (from `booster/`)

## Risks & Mitigations
- **Risk:** Infinite elevation relaunch loop if UAC elevation is declined or Explorer broker is unreachable on a hybrid token.
  - **Mitigation:** Pass `--elevated-relaunch` loop breaker, acquire `SingletonMutex` before checking `ShouldRelaunchForUIPI`, never fall through to direct `"runas"` on hybrid tokens when Explorer broker fails, and respawn non-elevated `--elevated-relaunch` fallback if runtime UAC handoff is cancelled.
- **Risk:** CSS cloak or UIA scanner affecting non-onboarding dialogs or conversation `"Continue"` buttons.
  - **Mitigation:** Scope CSS `:has([data-testid="post-onboarding-terms-body"])` and `MutationObserver` strictly to `[data-testid="post-onboarding-terms-body"]` (count = `1` across `14.3 MB` `main.js`), omit `visibility:hidden` so UIA stays unblinded, and strictly forbid UIA traversal inside `#root`'s conversation/workspace panes.
