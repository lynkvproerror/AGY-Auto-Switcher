# Tasks: Auto Quota Timer Primer

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Mở rộng cấu hình `AutoPrimeTimers` / `PreWarm5hCount` và giữ nguyên mốc đếm ngược `>= 99.95%` khi nạp lại từ đĩa (`HydrateFromDisk`)
  - **Covers:** AC-5, AC-6
  - **Files:** `booster/internal/switcher/config.go`, `booster/internal/switcher/quota.go`, `booster/internal/switcher/primer_test.go`
  - **Verify:** `cd booster && go test -v ./internal/switcher -run "TestHydratePreservesPrimedResetTimestamps|TestConfigAutoPrimeDefaults"`
- [x] **T2:** TDD & triển khai bộ mồi đồng hồ `PrimeAccountPool` + `Engine.PrimeUntouchedTimers` (bảo vệ gói `PRO`/`ULTRA`, khóa 0% AI Credits, mồi Tuần toàn bộ + Pre-warm Top N `5h`, tự mồi lại sau reset/import)
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/switcher/primer_test.go`, `booster/internal/switcher/primer.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `cd booster && go test -v ./internal/switcher -run "TestPrime"`
- [x] **T3:** Tích hợp API `/api/switcher/prime-timers`, `/api/switcher/config`, giao diện Control Center UI và kiểm thử tích hợp HTTP
  - **Covers:** AC-1, AC-2, AC-6
  - **Files:** `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`, `booster/internal/server/server_test.go`
  - **Verify:** `cd booster && go test -v ./... && go vet ./...`
