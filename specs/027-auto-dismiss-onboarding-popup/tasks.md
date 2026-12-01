# Tasks: Tự Động Chặn & Đóng Ngầm Popup Điều Khoản Khi Chuyển Tài Khoản

- [x] **T1:** Viết unit test TDD (`RED`) trong `switcher_test.go` kiểm tra `SyncAppStorageOnboardingEmail` (bảo toàn khóa, xử lý khóa di sản, chống ghi đè tệp lỗi) và kiểm tra `Engine` tự động đồng bộ + gọi `DismissOnboarding` khi chuyển tài khoản
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/switcher_test.go`
  - **Verify:** `cd booster && go test -v -run "TestOnboarding" ./internal/switcher`
- [x] **T2:** Hiện thực `onboarding.go`, `onboarding_windows.go`, `onboarding_other.go` và tích hợp vào `Engine` (`engine.go`) đạt `GREEN` 100%
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/onboarding.go`, `booster/internal/switcher/onboarding_windows.go`, `booster/internal/switcher/onboarding_other.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `cd booster && go test -v -count=1 -run "TestOnboarding" ./internal/switcher`
- [x] **T3:** Chạy toàn bộ test suite `go test -count=1 ./...`, kiểm định SDD `6/6`, biên dịch & khởi chạy lại `AGY-OAuth-Booster.exe` và đồng bộ lên `origin/main`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `specs/027-auto-dismiss-onboarding-popup/spec.md`, `specs/027-auto-dismiss-onboarding-popup/tasks.md`
  - **Verify:** `cd booster && go test -count=1 ./...`
