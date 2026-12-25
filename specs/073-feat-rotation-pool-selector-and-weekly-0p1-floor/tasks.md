# Tasks: Rotation Pool Selector and Weekly 0.1% Threshold Floor

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Hạ ngưỡng Tuần tối thiểu xuống `0.1%` (`MinWeeklyQuotaThreshold = 0.001`) trong `ConfigStore` và `POST /api/switcher/config`
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/switcher/weekly_hourly_quota_test.go`, `booster/internal/server/server_test.go`, `booster/internal/switcher/config.go`, `booster/internal/server/server.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/switcher ./internal/server -run "TestSeparatedWeeklyAndHourly|TestWeeklyHourly|TestSwitcherConfigAPI_AndControlCenterUI"`
- [x] **T2:** Thêm ô chọn **Model xoay** (`#cfgPoolMode`) và ô nhập Tuần `0.1%` trên Control Center
  - **Covers:** AC-3, AC-4
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/server -run "TestServer_RotationPoolSelector|TestSwitcherConfigAPI_AndControlCenterUI"`
