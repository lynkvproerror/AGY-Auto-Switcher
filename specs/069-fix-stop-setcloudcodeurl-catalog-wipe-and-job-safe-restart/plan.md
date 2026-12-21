# Implementation Plan: Fix Stop SetCloudCodeURL Catalog Wipe, Startup Freeze, And Job-Safe Restart

- **Spec:** `specs/069-fix-stop-setcloudcodeurl-catalog-wipe-and-job-safe-restart/spec.md`
- **Profile:** `refactor`

## Existing Assets to Reuse
- `booster/internal/ccpaproxy/proxy.go` — Reverse proxy handling `/cloudcode-pa/v1internal:*`. Extend with in-flight `:loadCodeAssist` / `:fetchAvailableModels` counter (`InFlightCatalogFetches`, `WaitCatalogIdle`) and activity callback (`OnActivity`) to refresh per-PID bound-URL timestamps on real loopback traffic.
- `booster/internal/switcher/engine.go` & `booster/internal/switcher/wincred_windows.go` — `Engine.Run`, `RebindCloudCodeProxyWhenStepIdle`, `SchedulePostUISyncProxyRelock`, `CommitDeferredWinCredIfSafe`, `resolveAccountProjectID`, `DefaultBindCloudCodeURLAcrossHubs`, `DefaultWriteCompositeCredentials`, and `MutateSameAccountWinCredJSON`.
- `booster/internal/server/server.go` — `/api/ui-sync/wait` long-poll handler.
- `booster/internal/pecred/extractor.go` — `DiscoverCredentialsWithCache` OAuth client credential cache.
- `booster/cmd/as-oauth-booster/main.go` & `booster/cmd/as-oauth-booster/supervise_windows.go` — Daemon startup orchestration and `runRestartDaemonCommand`.

## Architecture & Behavioral Invariants
1. **Eliminate `SetCloudCodeURL` (`resetCaches` / `Cache.Clear()`) Storms & Serialize Catalog Fetches (`AC-1`):**
   - Delete `Engine.Run`'s `250ms` `fastGuard` goroutine and `1.5s` `maybeSelfHealProxyEndpointDrift`.
   - Raise `hubBoundURLCacheTTL` in `wincred_windows.go` from `2s` to `10m` and touch `boundAt` on `ccpaproxy` loopback traffic.
   - Track in-flight `:loadCodeAssist` and `:fetchAvailableModels` calls in `ccpaproxy.Proxy` (`InFlightCatalogFetches()`, `WaitCatalogIdle(ctx)`), and wait up to `1.8s` before `ForceRebindCloudCodeProxy` / `RebindCloudCodeProxyWhenStepIdle` sends `SetCloudCodeURLRPC`; skip background re-locks completely while `hotSwapInFlight` (`StateSwitching` or `CommitDeferredWinCredIfSafe` hot-swap) is active.
   - Replace forced rebinds in `executePerStepProxySwitchLocked` (pre-switch and post-`RefreshHubModels`) and `handleProxyStepFailover` with non-destructive `EnsureCloudCodeProxyBound`.
   - Gate `/api/ui-sync/wait` post-sync relock in `server.go` to `ev.Seq > since || (since == 0 && ev.Email != "")`.
2. **Eliminate `switchMu` Starvation, `4.5s` Project Lookup Stall & `v2.42.0` Missing-Scope Auto-Signout (`AC-2`):**
   - Bound `CommitDeferredWinCredIfSafe`'s `HotSwapLS` context (`8s`), track `hotSwapInFlight`, and enforce a `15s` retry backoff on failed idle commit attempts (cleared on new switch) without calling `PreSwapLogoutLS` when `HotSwapLS` declines during background deferred commit, so `switchMu` is never monopolized and idle IDE sessions are never logged out on transient failures.
   - Make `resolveAccountProjectID` non-blocking (`"aicode-consumers"` default + async background quota refresh instead of synchronous `5s` `RefreshQuotas` inside `switchMu`).
   - Stamp `AICodeScopeSignOutAttemptedAt: time.Now().Unix()` (`json:"aicode_scope_sign_out_attempted_at,omitempty"`) in `DefaultWriteCompositeCredentials`, `syncStandaloneTokenFiles`, and `MutateSameAccountWinCredJSON` (and non-Windows test parity helpers if applicable) so `language_server.exe v2.42.0` (`HasAttemptedAICodeScopeSignOut`) never triggers `signOutMissingAICodeScope` (`rpcs_auth.go:892`).
3. **Stat-Validated `<1ms` OAuth Cache & Non-Blocking HTTP-First Startup (`AC-3`):**
   - Update `pecred.DiscoverCredentialsWithCache` to check `oauth_client_cache.json` first using `os.Stat` metadata (`source_path`, `source_size`, `source_mtime_ns` + fallback when `source_path` matches current candidate) before reading `270 MB` of `language_server.exe` + `app.asar`.
   - In `main.go`, start `httpSrv.Serve(ln)` in a goroutine **before** opening `--app-window` (`trayMgr.ShowWindow`) and run `autostartMgr.EnsureEnabled()`, `CleanupOrphanOnboardingWatchers()`, and `vStore.SyncExistingAccountsAcrossStores()` asynchronously off the critical startup path.
4. **Job-Object-Safe `--restart` via Windows Task Scheduler (`AC-4`):**
   - Add `launchDaemonViaScheduledTaskOrFallback` in `supervise_windows.go` invoking `schtasks.exe /Run /TN \AGY-Auto-Switcher-Watchdog` first and polling `daemonAlive()` up to `3.5s` before falling back to `spawnDetached` + `ensureWatchdogRunning`.

## Verification Commands
- **Static Analysis:** `go vet -C booster ./...`
- **Task T1 Verify:** `go test -C booster -count=1 -run "TestNoCatalogWipe|TestProxyDriftLock" ./internal/switcher/...`
- **Task T2 Verify:** `go test -C booster -count=1 -run "TestDiscoverCredentialsWithCache|TestRestartDaemon|TestWatchdogEnsureOnce|TestProbeLocalDaemonHTTP" ./internal/pecred/... ./cmd/as-oauth-booster/...`
- **Full Suite:** `go test -C booster -count=1 ./...`
- **Build:** `go build -C booster -o "../AGY-OAuth-Booster.new.exe" ./cmd/as-oauth-booster`
