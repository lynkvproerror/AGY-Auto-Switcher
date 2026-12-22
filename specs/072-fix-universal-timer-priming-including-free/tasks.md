# Tasks: Fix Universal Timer Priming Including Free and Standby Tiers

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Mở rộng `PrimeUntouchedTimers` neo đồng hồ Tuần 7 ngày cho mọi tài khoản `status="on"` (kể cả gói `FREE` và các gói đang tạm tắt nút gạt luân chuyển), giữ nguyên bảo vệ Pass 2 `PreWarm5h` chỉ áp dụng cho top ứng viên có bình 5h thuộc gói đang bật luân chuyển, đồng thời nâng cấp fallback mã lỗi & dò model động trong `PrimeAccountPool` / `discoverLightestPoolModels`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/primer_test.go`, `booster/internal/switcher/tier_toggle_test.go`, `booster/internal/switcher/primer.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/switcher -run "TestPrime|TestTriggerAutoPrime|TestTierToggles"`
- [x] **T2:** Bổ sung `RecommendedPrimeTimeout` tự giãn theo quy mô kho tài khoản và nối kích hoạt mồi đồng hồ tự động vào `/api/switcher/prime-timers` & `/api/switcher/refresh-quota` toàn cục
  - **Covers:** AC-4
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/switcher/primer.go`, `booster/internal/server/server.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/server ./internal/switcher -run "TestServer_PrimeTimers|TestServer_RefreshAllQuotasAlsoPrimesFree|TestPrime"`
