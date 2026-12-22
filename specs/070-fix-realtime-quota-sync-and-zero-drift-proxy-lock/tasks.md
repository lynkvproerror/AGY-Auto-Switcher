# Tasks: Fix Realtime Quota Sync And Zero Drift Proxy Lock

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Implement ASAR `dist/languageServer.js` `--cloud_code_endpoint` health-probed pinning with offline fallback & clean restore (`asar.go`) and UI Sync `observer.js` v11 instant `/GetAuthStatus` & `/HasAuthToken` proxy-relock + live `quotaInfo` patching (`observer.go`)
  - **Covers:** AC-1, AC-2, AC-4, AC-5
  - **Files:** `booster/internal/uisync/uisync_test.go`, `booster/internal/uisync/asar.go`, `booster/internal/uisync/observer.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/uisync`
- [x] **T2:** Implement `Engine.RequestUrgentProxyRelock`, zero-RPC `language_server.log` direct-URL & empty-scheme drift sentinel, healthy-lease `45s` self-probe suppression, drift-aware stall guard, non-inflating `QuotaStore` live summary merge, and `<2s` post-step settlement quota refresh
  - **Covers:** AC-2, AC-3, AC-4, AC-5
  - **Files:** `booster/internal/switcher/realtime_zero_drift_test.go`, `booster/internal/switcher/quota.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/switcher -run "TestZeroDrift|TestRealtimeQuota|TestNoCatalogWipe|TestProxyDriftLock"`
- [x] **T3:** Wire `POST /api/ui-sync/relock-proxy`, live quota fields on `/api/ui-sync/status`, and `0.1%`-precision real-time quota display in Control Center `index.html`
  - **Covers:** AC-2, AC-4, AC-5
  - **Files:** `booster/internal/server/realtime_relock_test.go`, `booster/internal/server/server_test.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/server -run "TestRelockProxy|TestUISyncRealtimeQuota|TestControlCenter"`
