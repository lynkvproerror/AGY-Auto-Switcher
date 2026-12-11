# Tasks: Separate Weekly And Hourly Quota

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Thay thế trường tách gói bằng `WeeklyQuotaThreshold` (`weekly_quota_threshold`, `1%..95%`) tách biệt với `QuotaThreshold` (Quota Giờ `5h`, `2%..95%`), đồng bộ `ComputePoolWindowThresholds`, `EvaluateAutoSwitchTriggerWithContext`, `BuildAccountViewsForPool`, `RankCandidates`, `computeSinglePoolSmartMetrics`, `FilterCandidatesAboveRuntimeExit`, `FindProactiveUltraCandidate`, `FindProactiveLastMileRescueCandidate`, `PrimeUntouchedTimers` và `Engine.Run` trên mọi cấp gói tài khoản
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/weekly_hourly_quota_test.go`, `booster/internal/switcher/config.go`, `booster/internal/switcher/engine.go`, `booster/internal/switcher/sorter.go`, `booster/internal/switcher/primer.go`
  - **Verify:** `cd booster && go test -count=1 ./internal/switcher`
- [x] **T2:** Bảo vệ `QuotaStore` (`FromLiveSummaryOnly`) khi Cloud Code chưa tách kịp 2 bình hoặc lỗi mạng tạm thời, cập nhật `POST /api/switcher/config` nhận `weekly_quota_threshold` + `quota_threshold`, thiết kế thanh cấu hình hai ngưỡng `⏱️ Giờ (5h) ≤` và `📅 Tuần ≤` chống đè cấu hình & đua bất đồng bộ, gắn nhãn `Chạm ngưỡng Tuần` / `Chạm ngưỡng 5h` và giữ hiển thị `0.1%` dưới `15%`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/switcher/quota.go`, `booster/internal/server/server_test.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go vet ./... && go test -count=1 ./...`
- [x] **T3:** Cập nhật `switcher_config.json` (`quota_threshold: 0.10`, `weekly_quota_threshold: 0.02`), đóng gói lại `AGY-OAuth-Booster.exe` (`-H=windowsgui` + `.syso`), hot-reload daemon Session 1 trên `http://127.0.0.1:18990/` và kiểm chứng trực tiếp API, DOM & phiên thực tế
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `AGY-OAuth-Booster.exe`, `switcher_config.json`
  - **Verify:** `cd booster && go vet ./... && go test -count=1 ./...`
