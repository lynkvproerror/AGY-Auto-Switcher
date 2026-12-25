# Tasks: Reset Audit, Uniform xx.x% Formatting, FREE Weekly-Only Lock, and PLUS Tier

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Phân loại gói PLUS (`TierGroupPlus` / `AllowPlus`) trong Config, QuotaStore, Sorter và RPC summary
  - **Covers:** AC-1, AC-3
  - **Files:** `booster/internal/switcher/config.go`, `booster/internal/switcher/quota.go`, `booster/internal/switcher/sorter.go`, `booster/internal/idlegate/ls_rpc.go`, `booster/internal/switcher/tier_toggle_test.go`, `booster/internal/switcher/tier_sync_test.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/switcher -run "TestTier"`
- [x] **T2:** Khóa cứng FREE/PLUS weekly-only không bung thanh 5h giả trong Engine & Split-Pool + sàn ngưỡng 5h `0.1%`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/engine.go`, `booster/internal/switcher/split_pool.go`, `booster/internal/switcher/weekly_hourly_quota_test.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/switcher -run "TestWeeklyAndHourly|TestSplit"`
- [x] **T3:** Server API & Control Center UI DOM E2E (loading-empty-error, Chromium CDP DOM & viewport `430px`/`680px`/`1120px`): định dạng `xx.x%`, ô ngưỡng 5h `0.1%`, chip/huy hiệu `◈ PLUS`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`, `booster/internal/server/realtime_relock_test.go`, `booster/internal/server/server_test.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/server -run "TestUISyncRealtimeQuota_ControlCenterSubPercent|TestControlCenterUI|TestServer_PerTier|TestServer_HeadlessChromiumDOM_PerTier"`
