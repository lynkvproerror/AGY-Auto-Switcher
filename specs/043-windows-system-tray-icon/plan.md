# Plan: Windows System Tray Icon & Window Toggle

- **Profile:** `fullstack`
- **Spec:** [spec.md](./spec.md)

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** 100% Pure Go standard library (`syscall`, `unsafe`, `embed`, `unicode/utf16`, `encoding/binary`, `runtime`) + Win32 `System32` DLLs (`shell32.dll`, `user32.dll`, `kernel32.dll`). Giữ nguyên `booster/go.mod` với `0` thư viện ngoài.
- **Existing Assets & Modules:**
  - `assets/agy-logo.ico`: Bộ biểu tượng đa độ phân giải 7 khung (`16x16` → `256x256`, 32bpp RGBA) — nhúng trực tiếp vào gói `booster/internal/systray` qua `//go:embed agy-logo.ico`.
  - `idlegate.AcquireSingletonMutex` (`booster/cmd/as-oauth-booster/main.go`): Mở rộng nhánh `alreadyRunning` gọi `POST /api/window/show` (kèm dự phòng Win32) để khôi phục cửa sổ đang ẩn dưới khay thay vì nhân bản cửa sổ mới.
  - `server.Server` (`booster/internal/server/server.go`) & `booster/internal/server/ui/index.html`: Bổ sung trạng thái `systray` vào `GET /api/status`, các endpoint `POST /api/window/{toggle,show,hide}`, và nút `#btnHideToTray` (`📥 Thu xuống khay`) trên `<header>`.

## Architecture & File Layout
- `booster/internal/systray/agy-logo.ico`: Bản sao nhúng `//go:embed` từ `assets/agy-logo.ico`.
- `booster/internal/systray/ico.go`:
  - `ParseICOEntries([]byte)` & `SelectBestICOEntry(entries, targetW, targetH)` chọn khung 32bpp khớp chuẩn DPI `SM_CXSMICON`/`SM_CYSMICON`.
  - `EncodeUTF16Tip(tip, 128)` cắt chuỗi chú thích an toàn, không bao giờ chẻ đôi cặp surrogate UTF-16 (`0xD800..0xDBFF`).
  - `IsControlCenterAppWindow(title, className)` nhận diện chính xác cửa sổ `--app` (`Chrome_WidgetWin_1` + tiêu đề `AGY Auto Switcher — Pure-Go Control Center`) và loại trừ mọi cửa sổ trình duyệt đa tab thông thường (`Google Chrome`, `Microsoft Edge` kể cả ký tự ẩn `\u200b`, `Brave`, `Firefox`, `Cốc Cốc`, `Opera`).
- `booster/internal/systray/types.go`: Định nghĩa `Config`, `MenuState`, `Status`, và giao diện điều khiển chung `Controller` cho `server`.
- `booster/internal/systray/systray_windows.go` (`//go:build windows`):
  - Ghim luồng hệ điều hành riêng (`runtime.LockOSThread`), tạo cửa sổ ẩn mức top-level `WS_EX_TOOLWINDOW` (nhận được thông điệp quảng bá `TaskbarCreated` khi `explorer.exe` khởi động lại), tạo `HICON` trực tiếp từ RAM qua `CreateIconFromResourceEx`, đăng ký `Shell_NotifyIconW`.
  - Không bao giờ ép kiểu con trỏ Go qua `lParam` (`uintptr`) trong `WndProc` hay `EnumWindows` (tuân thủ tuyệt đối `go vet` & `checkptr`/`-race`), và chỉ cấp phát `syscall.NewCallback` đúng 1 lần (`sync.Once`).
  - Xử lý `WM_LBUTTONUP` (ẩn/hiện tức thì qua `ShowWindow(SW_HIDE)` / `SW_SHOW` + `SW_RESTORE` + đưa lên trước), xử lý chống rung khi `WM_LBUTTONDBLCLK`, và menu chuột phải `TrackPopupMenu` chuẩn MSDN KB135788 (`SetForegroundWindow` + `TPM_RETURNCMD` + `PostMessageW(WM_NULL)` + `DestroyMenu`).
- `booster/internal/systray/systray_other.go` (`//go:build !windows`): Bản stub an toàn đa nền tảng.
- `booster/internal/server/server.go` & `booster/internal/server/ui/index.html`: Gắn `WindowTrayController`, mở rộng `/api/status`, `/api/window/{toggle,show,hide}`, và nút `#btnHideToTray`.
- `booster/cmd/as-oauth-booster/main.go`: Khởi tạo `systray.Manager`, cập nhật tooltip động theo tài khoản đang hoạt động & cấu hình `Auto-Switch`, hỗ trợ `--no-tray`, xử lý thoát sạch toàn trình khi chọn **Thoát hoàn toàn** từ khay hệ thống.

## Commands & Verification Strategy
- **Unit & Integration Tests:** `cd booster && go test -v ./...` và `go vet ./...`
- **Production Build (Windowless GUI Subsystem):** `cd booster && go build -ldflags="-s -w -H=windowsgui" -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **Live Verification:** Hot-reload daemon `AGY-OAuth-Booster.exe --production --no-browser` tại `http://127.0.0.1:18990/`, kiểm chứng `GET /api/status` báo `systray.running = true`, kiểm chứng `POST /api/window/show` -> `window_visible = true`, `POST /api/window/hide` -> `window_visible = false`, `POST /api/window/toggle` bật/tắt cửa sổ thật mượt mà không hiện cửa sổ terminal đen.
