# Plan: Eliminate Onboarding Popup And Uia Leak

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.25.7 standard library (`bytes`, `context`, `crypto/sha256`, `encoding/binary`, `encoding/json`, `fmt`, `net/http`, `os`, `path/filepath`, `runtime`, `strconv`, `strings`, `sync`, `syscall`, `time`, `unsafe`) inside module `as-oauth-booster` (`booster/go.mod`) — zero external dependencies added.
- **Existing Modules / Schemas:**
  - `booster/internal/uisync/hub.go`: `Hub`, `SyncEvent`, `NewHub`, `Notify`, `Current`, `ConnectedClients`, `IsClientConnected`, `Wait`.
  - `booster/internal/uisync/observer.go`: `renderPreloadObserverSnippet` injected into Electron `dist/preload.js`.
  - `booster/internal/uisync/asar.go`: `BridgeMarker`, `BridgeManager`, `ReadAsarFile`, `EnsureBridge`, `Status`, `RestoreOriginal`, `RunAutoApplyWatcher`.
  - `booster/internal/switcher/onboarding.go`: `DefaultAppStoragePath`, `SyncAppStorageOnboardingEmail` (`agy.onboarding.lastLoginUsername`, `agy.onboarding.lastLoginIsGcpTos = "false"`, deletion of `jetski.onboarding.*`).
  - `booster/internal/switcher/onboarding_windows.go` & `onboarding_other.go`: `DismissOnboardingModal`, `RunOnboardingPopupWatcher`.
  - `booster/internal/switcher/wincred_windows.go`: `kernel32Sw`, `procOpenProcess`, `procTerminate`, `procWaitForSingleObject`, `procCloseHandle`, `system32LazyDLL`, `terminateAndWaitProcessWin32`, `DefaultReadWinCredEmail`.
  - `booster/internal/idlegate/detector_windows.go`: proven `go vet`-clean Win32 `CreateToolhelp32Snapshot` + `NtQueryInformationProcess(ProcessCommandLineInformation = 60)` pattern.
  - `booster/internal/switcher/engine.go`: `Engine.executePreparedSwitchLocked`, `Engine.ReconcilePinnedAccount`, `Engine.Run`, `Engine.syncOnboardingState`.
  - `booster/internal/server/server.go` & `booster/cmd/as-oauth-booster/main.go`: `/api/status`, `/api/ui-sync/wait`, `/api/ui-sync/activate`, startup wiring.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - **NEVER kill or restart `Antigravity.exe` or `language_server*.exe`** during bridge staging, orphan cleanup, or live daemon cutover.
  - **NEVER touch Chrome port `9222`** or any default Chromium `User Data\DevToolsActivePort`.
  - Keep `specs/046-separate-weekly-and-hourly-quota/` and all `SDD 046` uncommitted changes 100% intact.
  - Preserve existing `BridgeManager` non-disruptive staging when `Antigravity.exe` is running (`.agy-staged`), automatic swap when `Antigravity.exe` is closed, and upstream Antigravity self-update detection (when `app.asar` is a clean upstream archive without any `/* AGY_ZERO_RELOAD_UI_SYNC_V` marker).
  - Ground Electron IPC storage updates in `app.asar.agy-orig.bak` (`dist/storage.js`, `dist/ipcHandlers.js`, `dist/remote/hostStores.js`, `dist/preload.js`): `electron_1.ipcRenderer.invoke('storage:update-items', changes)` accepts `Record<string, string | null>` where `null` deletes keys and broadcasts `storage:changed` to every local Hub window before resolving.
- **Structural / Language Changes:**
  1. **`uisync/hub.go` — Monotonic Timestamp Sequence & Non-Equal Resync:**
     - Seed `NewHub()` with `seq: uint64(time.Now().UnixMilli())` (clamped `>= 1`) and `updatedAt: now`.
     - In `Notify(email)`: advance `h.seq` monotonically (`nowMs := uint64(time.Now().UnixMilli()); if nowMs > h.seq { h.seq = nowMs } else { h.seq++ }`).
     - Add `SeedEmail(email string)` to populate `h.lastEmail` immediately at daemon boot (and wake any already-parked waiters if `lastEmail` changed).
     - In `Wait(ctx, sinceSeq, timeout)`: return immediately whenever `h.seq > 0 && h.seq != sinceSeq` so any out-of-sync client immediately resynchronizes to `h.seq` and parks cleanly on the next poll (`sinceSeq == h.seq`) with zero busy-loop.
  2. **`uisync/asar.go` & `uisync/observer.go` — `AGY_ZERO_RELOAD_UI_SYNC_V2` & Preventive IPC `storage:update-items`:**
     - Upgrade `BridgeMarker` to `/* AGY_ZERO_RELOAD_UI_SYNC_V2 */` and add `BridgeMarkerPrefix = "/* AGY_ZERO_RELOAD_UI_SYNC_V"`, `IsBridgeInstalled(asarPath string) bool`, and `StripBridgeSnippet(preload string) string`.
     - In `EnsureBridge()` / `buildUpdatedAsarBytes()`:
       - `IsBridgeInstalled` / `AsarPatched` returns `true` ONLY when `BridgeMarker` (`V2`) is present (and no duplicate legacy `V1` block remains).
       - If `app.asar` contains any `BridgeMarkerPrefix` (`V1` or older), **NEVER** overwrite `app.asar.agy-orig.bak`! Always read clean source bytes from `app.asar.agy-orig.bak` when available (and defensively strip any `/* AGY_ZERO_RELOAD_UI_SYNC_V` block to EOF in `dist/preload.js`) before appending the `V2` snippet. Only create/refresh `app.asar.agy-orig.bak` when `app.asar` has NO `BridgeMarkerPrefix` (clean upstream install or genuine upstream Antigravity self-update) and differs from any existing backup.
     - In `observer.go`:
       - Update long-poll check to `if (nextSeq > 0 && nextSeq !== seq)` (with defensive `sleep(1000)` if `nextSeq <= 0`).
       - Add `syncOnboardingStorage(email, preserveCase)` calling `await electron_1.ipcRenderer.invoke('storage:update-items', { 'agy.onboarding.lastLoginUsername': norm, 'agy.onboarding.lastLoginIsGcpTos': cachedTos === 'true' ? 'true' : 'false', 'jetski.onboarding.lastLoginUsername': null, 'jetski.onboarding.lastLoginIsGcpTos': null })` (hydrating `cachedTos` asynchronously via `storage:get-items` + `storage:changed` without synchronous main-thread `readFileSync`) and **await** it BEFORE invoking `window.__agyRefreshStatusNow()` (both immediate and `750ms` follow-up).
       - Expose `__agyEnsureOnboardingSync(hintEmail)` via `contextBridge.exposeInMainWorld` (with non-isolated fallback) that guards `focus`, any intercepted `600000ms` (`10-min`) `setInterval` callback, **and** `window.fetch` responses for `/GetUserStatus` (decoding both JSON and ConnectRPC binary protobuf `GetUserStatusResponse.user_status.email` field `1 -> 7` with exact casing before resolving `fetch` to Redux `setUserStatus`).
  3. **`switcher/engine.go` & `switcher/onboarding.go` — Immediate Post-HotSwap Sync, Cold-Boot Fallback & `ReconcilePinnedAccount` Healing:**
     - Add `(e *Engine) InitialActiveEmail() string` (LS RAM -> WinCred -> `ReadAppStorageOnboardingEmail` fallback) for startup `Hub.SeedEmail` seeding, and notify `OnUISync` inside `ensureOnboardingForActiveEmail` when active email transitions after cold boot.
     - Pre-sync `app_storage.json` before `HotSwapLS`, fire `e.syncOnboardingState(targetEmail, true)` + `e.deps.OnUISync(targetEmail)` immediately upon `HotSwapLS` / `RecycleLSWithReassert` completion, seed `OnUISync` in `Engine.Run` startup, and add `e.syncOnboardingState(pinned, false)` + `e.syncOnboardingState(pinned, true)` inside `ReconcilePinnedAccount`.
  4. **`switcher/onboarding_windows.go` & `onboarding_other.go` — Orphan Cleanup, Win32 `WinSta0\Default` + Job Object, & Scoped Hub-Body C# `EnumWindows` Watcher:**
     - Add `IsOnboardingWatcherProcess` and `CleanupOrphanOnboardingWatchers() (int, error)` using pure Win32 `CreateToolhelp32Snapshot` + `NtQueryInformationProcess(ProcessCommandLineInformation=60)`, matching ONLY `powershell.exe` processes containing `UIAutomationClient`, `function Invoke-OnceOnboardingDismiss`, and `function Test-IsTermsModalContainer` (excluding `os.Getpid()` and owned active child PIDs).
     - Replace `exec.CommandContext` with Win32 `CreateProcessW` (`CREATE_NO_WINDOW | CREATE_SUSPENDED`, `STARTUPINFOW.LpDesktop = UTF16PtrFromString("WinSta0\\Default")` with graceful fallback if desktop handle denied in headless CI) assigned before `ResumeThread` to a Win32 Job Object configured with `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` (`0x2000`), separating `Terminate()` (`CloseHandle(jobHandle)`) from post-wait `Close()` so stdout pipes drain completely before close and `WaitForSingleObject(procHandle)` never races with `CloseHandle`.
     - Replace `Get-Process` + `$root.FindAll` in PowerShell UIA scripts with C# 5.0 `Add-Type` `AgyWin32Finder` (`EnumWindows`, `IsWindowVisible`, `GetWindowThreadProcessId`, `GetClassNameW == "Chrome_WidgetWin_1"`, immediate `Process.Dispose()` on every `Process` instance), cached `Resolve-AgyHubSearchRoot` (`theme-standalone` Hub body scoping so embedded `<webview>` guest tabs are never walked), polling every `300ms`, and clean self-exit after `30 minutes` or if `WorkingSet64 > 120 MB`.
  5. **`server/server.go` & `cmd/as-oauth-booster/main.go`:**
     - Expose `GET /api/ui-sync/status` and `GET /api/systray/status` alongside `/api/status`.
     - Run `switcher.CleanupOrphanOnboardingWatchers()` and `uiSyncHub.SeedEmail(swEngine.InitialActiveEmail())` on daemon boot.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - Orphaned `powershell.exe` watcher RAM leak: `~3.9 – 4.4 GB` across 7–8 processes -> `0` orphaned processes (`<= 1` Job-bound watcher `< 45 MB` WorkingSet).
  - Post-restart `Hub.seq` deadlock (`nextSeq <= 15` ignored across 15 switches): `0` (`UnixMilli` monotonic `seq` + `nextSeq !== seq` instant resync).
  - Post-switch onboarding popup latency: `1–3s` visible flash (or infinite if `seq` stuck) -> `0ms` preventive suppression on V2 (`< 300ms` background dismissal on running V1 window without restart).
- **Rollback Plan:** Restore `app.asar` via `BridgeManager.RestoreOriginal()` when `Antigravity.exe` is closed, revert `booster/` edits, and rebuild `AGY-OAuth-Booster.exe`.

## Commands & Verification Strategy
- **Build / Typecheck:** `cd booster && go generate ./cmd/as-oauth-booster && go build -trimpath -ldflags="-s -w -H=windowsgui" -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **Test:** `cd booster && go test -count=1 ./...`
- **Lint:** `cd booster && go vet ./...`

## Risks & Mitigations
- **Risk:** Overwriting `app.asar.agy-orig.bak` with a `V1`-patched `app.asar` during `V1 -> V2` upgrade or duplicating `V1` and `V2` observers in `dist/preload.js`.
  - **Mitigation:** Never write `app.asar` to `.agy-orig.bak` when `app.asar` contains `/* AGY_ZERO_RELOAD_UI_SYNC_V`; build `V2` directly from clean `.agy-orig.bak` and defensively strip any `/* AGY_ZERO_RELOAD_UI_SYNC_V` suffix to EOF.
- **Risk:** Diagnostic PowerShell commands querying `Invoke-OnceOnboardingDismiss` accidentally matching orphan cleanup.
  - **Mitigation:** Require `exeName == "powershell.exe"` AND full function declaration markers (`function Invoke-OnceOnboardingDismiss`, `function Test-IsTermsModalContainer`, `UIAutomationClient`) while excluding `selfPID` and owned active child PIDs.
