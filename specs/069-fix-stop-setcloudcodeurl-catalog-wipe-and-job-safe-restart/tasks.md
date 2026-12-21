# Tasks: Fix Stop SetCloudCodeURL Catalog Wipe, Startup Freeze, And Job-Safe Restart

- **Spec:** `specs/069-fix-stop-setcloudcodeurl-catalog-wipe-and-job-safe-restart/spec.md`
- **Plan:** `specs/069-fix-stop-setcloudcodeurl-catalog-wipe-and-job-safe-restart/plan.md`

## Task Checklist

- [x] T1: Eliminate background `SetCloudCodeURL` model/loadCodeAssist cancellation loops, prevent `CommitDeferredWinCredIfSafe` `switchMu` starvation, and stamp `aicode_scope_sign_out_attempted_at` on WinCred writes
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/switcher/no_catalog_wipe_rebind_test.go`, `booster/internal/ccpaproxy/proxy.go`, `booster/internal/switcher/engine.go`, `booster/internal/switcher/wincred_windows.go`, `booster/internal/server/server.go`
  - **Verify:** `go test -C booster -count=1 -run "TestNoCatalogWipe|TestProxyDriftLock" ./internal/switcher/...`

- [x] T2: Make `DiscoverCredentialsWithCache` stat-fast (`<1ms`), serve HTTP before `--app-window` & background startup tasks, and launch `--restart` outside caller Job Objects via Scheduled Task
  - **Covers:** AC-3, AC-4
  - **Files:** `booster/internal/pecred/extractor_test.go`, `booster/internal/pecred/extractor.go`, `booster/cmd/as-oauth-booster/supervise_windows_test.go`, `booster/cmd/as-oauth-booster/supervise_windows.go`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `go test -C booster -count=1 -run "TestDiscoverCredentialsWithCache|TestRestartDaemon|TestWatchdogEnsureOnce|TestProbeLocalDaemonHTTP" ./internal/pecred/... ./cmd/as-oauth-booster/...`
