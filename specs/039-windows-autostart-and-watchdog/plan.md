# Plan: Windows Autostart And Watchdog

- **Profile:** `fullstack`
- **Spec:** [spec.md](./spec.md)

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Pure Go standard library (`os`, `path/filepath`, `unicode/utf16`, `strings`, `net/http`) + Vanilla HTML/CSS/JS trong `booster/internal/server/ui/index.html`. Không thêm bất kỳ dependency ngoài nào.
- **Existing Modules / Schemas:**
  - `idlegate.AcquireSingletonMutex` trong `booster/cmd/as-oauth-booster/main.go`: Đã bảo đảm chống chạy trùng tiến trình khi trình khởi chạy Startup gọi `--production --no-browser`.
  - `server.Server` (`booster/internal/server/server.go`): Mở rộng `GET /api/status` thêm trường `autostart` và thêm endpoint `POST /api/autostart`.

## Architecture & File Layout
- `booster/internal/autostart/autostart.go`:
  - `DefaultWindowsStartupDir()` trả về `%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup`.
  - `Manager` quản lý tệp `AGY-Auto-Switcher.vbs` mã hóa **UTF-16LE có BOM (`0xFF 0xFE`)** để `wscript.exe` đọc chính xác 100% mọi ký tự Unicode (tiếng Việt, tiếng Trung, khoảng trắng) và gọi `WshShell.Run ..., 0, False` (`SW_HIDE`, không tốn RAM tiến trình chờ).
  - Các phương thức: `Status()`, `SetEnabled(enabled bool)`, `RepairIfOutdated()`.
- `booster/internal/server/server.go` & `booster/internal/server/ui/index.html`:
  - Gắn `SetAutostartManager(*autostart.Manager)` vào `Server`.
  - Thêm nút pill tương tác `#btnToggleAutostart` ngay trên `<header>` cạnh `#engineStateBadge` (`🚀 Khởi động cùng Windows: BẬT` / `⚪ Khởi động cùng Windows: TẮT`).
- `booster/cmd/as-oauth-booster/main.go`:
  - Bổ sung cờ `--enable-autostart` và `--disable-autostart`, đồng thời gọi `autostartMgr.RepairIfOutdated()` khi khởi chạy `--production`.

## Commands & Verification Strategy
- **Unit & Integration Tests:** `cd booster && go test ./...`
- **Build:** `cd booster && go build -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **End-to-End Runtime Verification:** Kích hoạt `--enable-autostart`, sau đó chạy thử trực tiếp `wscript.exe "%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup\AGY-Auto-Switcher.vbs"` khi dịch vụ đang tắt để chứng minh `wscript.exe` tự bật ngầm `AGY-OAuth-Booster.exe` lên cổng `18990` với `MainWindowHandle = 0`!

## Risks & Mitigations
- **Rủi ro lỗi bảng mã đường dẫn Unicode trên `wscript.exe`:** Ghi tệp `.vbs` bằng chuẩn `UTF-16LE BOM` (`\xff\xfe` + CRLF) — định dạng Unicode gốc của Windows Script Host — và kiểm thử tự động với đường dẫn chứa tiếng Việt & chữ Hán trong `autostart_test.go`.
- **Rủi ro rò rỉ đường dẫn cá nhân lên JSON/Git:** `GET /api/status` chỉ trả `{ "enabled": bool, "supported": bool, "launcher_name": "AGY-Auto-Switcher.vbs" }` (không phơi bày đường dẫn thư mục người dùng ra giao diện web).
