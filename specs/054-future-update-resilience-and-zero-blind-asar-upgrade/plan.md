# Plan: Future Update Resilience And Zero Blind Asar Upgrade

- **Profile:** `refactor`

## Existing Assets to Reuse
- **Stack & Libraries:** Go 1.25.7 standard library (`crypto/tls`, `encoding/json`, `os/exec`) + embedded JavaScript in `booster/internal/uisync/observer.go`.
- **Existing Modules:**
  - `booster/internal/uisync/{observer.go,asar.go}`: `ObserverVersion`, `RenderMainWorldObserverJS`, `BridgeManager`, `EnsureBridge`, `ActivateNow`, `RunAutoApplyWatcher`.
  - `booster/internal/pecred/extractor.go` & `booster/cmd/as-oauth-booster/main.go`: `DiscoverCredentials`.
  - `booster/internal/idlegate/{ls_rpc.go,detector.go,detector_windows.go}`: `ParseLiveDaemonHubs`, `HasProcessRunning`.
  - `booster/internal/switcher/{engine.go,wincred_windows.go}` & `booster/internal/server/server.go`.

## Target Changes
1. **`booster/internal/uisync/observer.go` (`ObserverVersion = 7` — AC-1):**
   - Fix `parseProtoStatusEmail` length slice bug: `sub.subarray(l2.i, l2.i+l2.v)` (was `l2.i+l.v`).
   - Add `'hasUncommittedCandidate' in o || 'has_uncommitted_candidate' in o` (`Antigravity v2.41.1` `HasAuthTokenResponse` field 10) to `isAuthGenShape`.
   - Route `application/connect+proto` (`ct.indexOf('grpc-web')!==-1||ct.indexOf('connect+proto')!==-1`) through `stripFramedAuth(u, isGas, ct.indexOf('json')!==-1)` in `hk.onFetch` (note `stripFramedAuth` safely returns `{u, chg:false}` if `pos+5+ln > u.length` or trailing bytes don't form valid frames, and strips field 11/19 on valid 5-byte Connect/gRPC-Web binary frames).
   - Add binary protobuf / 5-byte framed WebSocket fallback in `hk.onWsFrame` when `wctx.authStreams` receives non-JSON binary `ArrayBuffer`/`Uint8Array` frames.
   - Harden `renderPreloadObserverSnippet`: resolve Electron module safely via `typeof electron_1==='object'&&electron_1?electron_1:(typeof require==='function'?require('electron'):null)`, guard `typeof isRemoteWindow==='boolean'?!isRemoteWindow:true`, and allow `file:`, `vscode-file:`, `agy:` protocols alongside loopback `http:`/`https:` in `okHost`.
2. **`booster/internal/pecred/extractor.go`, `booster/cmd/as-oauth-booster/main.go`, `booster/internal/idlegate/ls_rpc.go`, `booster/internal/guiwatch/continuity.go`, `booster/internal/switcher/wincred_windows.go` (AC-2):**
   - Widen `maxSecretDistance` in `pecred` from `160` to `512` bytes and add `DiscoverCredentialsWithCache(installDir, cachePath string) (Credentials, error)` saving valid discovered credentials (`0600`) and falling back to cached credentials on future compiler/PKCE shifts instead of `fatalExit` in `main.go`.
   - Add `HTTPSPort int` (`json:"httpsPort"`) and `BaseURL() string` to `idlegate.LanguageServerHub` (`http://127.0.0.1:<httpPort>` when `HTTPPort > 0`, else `https://127.0.0.1:<httpsPort>` using a loopback-only `tls.Config{InsecureSkipVerify: true}` HTTP client when `127.0.0.1` / `localhost`), and use `hub.BaseURL()` in `ls_rpc.go`, `continuity.go`, and `wincred_windows.go`.
   - In `wincred_windows.go`: add optional `antigravity-unified` mirror sync — if `credExistsWin32("antigravity-unified")` is true on the host (indicating Antigravity migrated this profile to consumer `slottedTokenStorage`), write the updated OAuth JSON blob to `"antigravity-unified"` alongside `"gemini:antigravity"`.
3. **`booster/internal/uisync/asar.go`, `booster/internal/idlegate/{detector.go,detector_windows.go}` (AC-3):**
   - Add `IsAntigravityUpdaterProcess(exeName, cmdLine string) bool` and `HasAntigravityUpdaterRunning() (bool, error)` detecting `antigravity-x64.exe`, `antigravitysetup`, or `antigravity-updater\installer.exe`.
   - In `BridgeManager.RunAutoApplyWatcher`: skip `EnsureBridge()` while `IsUpdaterRunning()` is true (preventing `.agy-staged` vs NSIS races), and poll faster (`300ms`) during update transitions.
   - Add pending-update installer detection & silent pre-launch execution to `BridgeManager` (`PendingUpdatePath` / `DefaultPendingUpdateInstallerPath()` reading `%LOCALAPPDATA%\antigravity-updater\pending\update-info.json`): inside `defaultGracefulRestartAntigravity` (or configurable `ApplyPendingUpdate`), after `Antigravity.exe` (and `language_server.exe`) closes:
     1) If a valid pending NSIS installer exists (`Antigravity-x64.exe`), execute `installer --updated /S` (without `--force-run`!) and wait for completion, removing consumed `pending/update-info.json` if left behind.
     2) Never blindly `os.Rename(staged, asarPath)` in `defaultGracefulRestartAntigravity` when `app.asar` changed upstream (`ActivateNow` immediately calls `m.EnsureBridge()` while `Antigravity.exe` is still closed, refreshing `.agy-orig.bak` from the new version and patching the new `app.asar` in-place BEFORE relaunching `Antigravity.exe`!).
4. **`booster/internal/switcher/engine.go` & `booster/internal/server/server.go` (AC-4):**
   - Increase `Engine.Run`'s outer `swCtx` / `evCtx` / `uCtx` timeouts from `90*time.Second` to `25*time.Minute` so `waitLiveRPCTurnBoundary` is never cut short at `90s`.
   - Update `isTurnBusyForUIActivate` in `server.go` to also wait while `(gst.Enabled && (gst.Busy || gst.GateLocked) && !gst.QuotaStalled) || gst.ActiveRanCount > 0`, respecting active RAN tools and the `6000ms` debounce window.

## Verification Strategy
- `cd booster && go vet ./...`
- `cd booster && go test -count=1 -p 4 ./...` (`14/14` packages PASS + real `v2.41.1` `pecred` & `asar` compatibility verification)
- `sdd_helper.py audit` (`6/6 [PASS]`)
- Rebuild `-H=windowsgui` `AGY-OAuth-Booster.exe`, hot-deploy into Session 1, and schedule `POST /api/ui-sync/activate` (`when_idle: true`) to automatically install `Antigravity v2.41.1`, patch `v2.41.1`'s `app.asar` with `ObserverVersion = 7`, and launch `Antigravity v2.41.1` zero-blind!
