# Tasks: Windows Autostart And Watchdog

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Viết kiểm thử thất bại trước (RED) cho gói `booster/internal/autostart` (bật/tắt, mã hóa UTF-16LE BOM với đường dẫn Unicode/khoảng trắng, tự sửa đường dẫn cũ) và API/UI `/api/autostart` trong `server_test.go`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/autostart/autostart_test.go`, `booster/internal/server/server_test.go`
  - **Verify:** `cd booster && go test ./internal/autostart ./internal/server`
- [x] **T2:** Triển khai `booster/internal/autostart/autostart.go`, tích hợp endpoint `POST /api/autostart` + trường `autostart` trong `server.go`, nút bật/tắt `#btnToggleAutostart` trong `index.html`, và cờ CLI trong `main.go`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/autostart/autostart.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `cd booster && go test ./...`
- [x] **T3:** Build bản thực thi mới, kích hoạt tự khởi động trên Windows của người dùng, kiểm chứng chạy thật qua `wscript.exe` lên cổng `18990` ẩn hoàn toàn (`MainWindowHandle = 0`), audit SDD 039 và push lên GitHub
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `AGY-OAuth-Booster.exe`, `specs/039-windows-autostart-and-watchdog/tasks.md`
  - **Verify:** `cd booster && go test ./... && go build -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
