# Tasks: Windows System Tray Icon & Window Toggle

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Viết bộ kiểm thử TDD (RED) cho gói `booster/internal/systray` (phân tích ICO đa DPI, cắt chuỗi UTF-16 không vỡ surrogate, lọc chính xác tiêu đề cửa sổ `--app` so với trình duyệt thường, vòng đời khay hệ thống Win32 thực tế, kích thước struct ABI 64-bit) và kiểm thử API `/api/window/{toggle,show,hide}` + nút `#btnHideToTray` trong `server_test.go`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/systray/systray_test.go`, `booster/internal/systray/systray_windows_test.go`, `booster/internal/server/server_test.go`
  - **Verify:** `cd booster && go test ./internal/systray ./internal/server`
- [x] **T2:** Triển khai trọn gói `booster/internal/systray` (`agy-logo.ico`, `ico.go`, `types.go`, `systray_windows.go`, `systray_other.go`) và vượt qua toàn bộ kiểm thử đơn vị + Win32
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/systray/agy-logo.ico`, `booster/internal/systray/ico.go`, `booster/internal/systray/types.go`, `booster/internal/systray/systray_windows.go`, `booster/internal/systray/systray_other.go`
  - **Verify:** `cd booster && go test -v ./internal/systray`
- [x] **T3:** Tích hợp `systray` vào `server.go`, giao diện `index.html` (`#btnHideToTray`), và `cmd/as-oauth-booster/main.go` (tooltip động, tắt/bật hiển thị, thoát sạch toàn trình, kích hoạt lại từ lần chạy thứ hai)
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `cd booster && go vet ./... && go test ./...`
- [x] **T4:** Biên dịch `AGY-OAuth-Booster.exe` với `-ldflags="-s -w -H=windowsgui"`, hot-reload daemon `http://127.0.0.1:18990/`, kiểm chứng thực tế đóng/mở/ẩn/hiện cửa sổ ứng dụng qua khay Taskbar & API, cập nhật trạng thái SDD 043
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `AGY-OAuth-Booster.exe`, `specs/043-windows-system-tray-icon/spec.md`, `specs/043-windows-system-tray-icon/tasks.md`
  - **Verify:** `cd booster && go test ./... && go vet ./...`
