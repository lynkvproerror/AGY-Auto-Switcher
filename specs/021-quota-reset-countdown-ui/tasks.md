# Tasks: Hiển thị Thời gian Đếm ngược Reset Hạn mức Model (Gemini & Claude · GPT)

- [x] **T1:** Viết unit test TDD (`RED`) trong `switcher_test.go` kiểm chứng lọc mốc reset trượt mặc định `100%` (`NormalizeActiveResetTime`), giữ chu kỳ tuần đang mở, và tự động làm mới tài khoản khi mốc reset chạm `00:00` (`RefreshExpiredResetBuckets`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/switcher_test.go`
  - **Verify:** `cd booster && go test -v -run "TestNormalizeActiveResetTime|TestRefreshExpiredResetBuckets" ./internal/switcher`
- [x] **T2:** Cài đặt `NormalizeActiveResetTime` trong `quota.go` (cho cả luồng mạng và đọc đĩa) và `RefreshExpiredResetBuckets` + lịch quét 5s trong `engine.go` để pass toàn bộ test (`GREEN`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/quota.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `cd booster && go test -count=1 ./internal/switcher`
- [x] **T3:** Nâng cấp giao diện 2 dòng đếm ngược thời gian thực (`1s`), tooltip giờ địa phương và tự động làm mới khi chạm `00:00` trong `index.html`, kiểm định SDD `6/6`, triển khai live và push lên `origin/main`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test -count=1 ./...`
