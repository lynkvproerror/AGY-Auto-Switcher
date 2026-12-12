<p align="center">
  <img src="assets/agy-logo.svg" alt="AGY Auto Switcher Logo" width="110" height="110" />
</p>

<h1 align="center">AGY Auto Switcher</h1>

<p align="center">
  Pure-Go Control Center &amp; Autonomous Account Switcher for Antigravity (Safe Idle-Gate, Smart Burn-Rate Ranking, Zero-Reload UI Sync, Windows 11 System Tray Icon, Windowless Autostart).
</p>

---

## Tính năng chính của AGY Auto Switcher (Pure-Go Engine)

- **Pure-Go Autonomous Switcher & Smart Burn-Rate:** Tự động nhận diện model đang chạy (`Gemini` / `Claude·GPT`), xếp hạng thông minh theo áp lực hạn Reset Tuần + bình 5h, cho phép sử dụng đầy đủ gói `FREE` (tính chuẩn theo chu kỳ Tuần) kèm bộ 4 công tắc bật/tắt độc lập cho từng loại gói (`✦ ULTRA` / `● PRO` / `◐ TRIAL` / `○ FREE`), tách biệt độc lập ngưỡng bình Giờ/5h (`10%`) và bình Tuần (`1%–2%`) chống chuyển sớm / Ping-Pong, đối chiếu chéo đa tầng chống nhận nhầm gói `FREE` tạm thời, vét cạn phút chót (`Last-Mile Drain`), và tự mồi đồng hồ chu kỳ.
- **Safe Idle-Gate & Zero-Reload UI Live-Sync V2 (UIPI-Safe):** Theo dõi tiến trình `language_server` + phiên Agent đang chạy để chỉ chuyển tài khoản ở nhịp an toàn; tự động cân bằng mức đặc quyền `High IL (0x3000)` chống khóa giao diện Windows UIPI (và tự hạ về `Medium IL (0x2000)` khi mở trình duyệt người dùng), chặn trước luồng `/connect-websocket` & `fetch` `GetUserStatus` + lớp áo tàng hình CSS `0px` kết hợp trình canh C# Portal UIA `<20ms` triệt tiêu 100% popup Onboarding không cần tải lại cửa sổ.
- **Windows 11 System Tray Icon (Khay hệ thống Taskbar):** Tự động hiển thị icon chính thức dưới góc phải thanh Taskbar (`Shell_NotifyIconW`, Per-Monitor V2 DPI), click chuột trái để bật/ẩn tức thì cửa sổ Control Center và click chuột phải để bật/tắt nhanh Auto-Switch, đổi tài khoản tối ưu, làm mới Quota hoặc thoát dịch vụ nền.
- **Quản lý Vai trò Family (`👑 Chủ Fam` / `👨‍👩‍👧 Fam` / `👤 Cá nhân`) & Đồng bộ Nhãn Gói Chính Xác:** Cập nhật chính xác nhãn `✦ ULTRA` / `● PRO` / `◐ TRIAL` / `○ FREE` trên mọi ca biên (kể cả khi tài khoản đang chờ `🔐 Mở Verify`), tắt mặc định kết nối Chrome CDP để trình duyệt không bao giờ hiện thanh cảnh báo tự động hóa.
- **Khởi động ngầm cùng Windows (Windowless Autostart):** Biên dịch chuẩn `WINDOWS_GUI` (`-H=windowsgui`, 0 cửa sổ Terminal đen), bật/tắt tự khởi động ngay trên Control Center (`127.0.0.1:18990`), menu chuột phải khay Taskbar hoặc cờ `--enable-autostart` / `--disable-autostart`.
- **Quét Profile Trình duyệt, Mở Verify & Re-OAuth 1-Click:** Tự động dò các Gmail nghi vấn gói `PRO`/`ULTRA` trên Chrome / Edge / Brave / Cốc Cốc; nhấn trực tiếp vào `🔐 Mở Verify` hoặc `⚠️ Cần Re-OAuth ↗` để bật đúng Profile trình duyệt gốc xử lý chỉ với 1 cú nhấp.

## Cấu trúc mã nguồn chính

- `booster/` — Mã nguồn 100% Pure Go (`zero external dependencies`) của **AGY Auto Switcher Control Center**:
  - `cmd/as-oauth-booster/` — Entrypoint `--production`, `--no-browser`, `--enable-autostart`, `--disable-autostart`, `--import-file`, `--cleanup-drafts` + bộ tạo tài nguyên PE icon/manifest (`gen_rsrc.go`).
  - `internal/switcher/` — Bộ điều phối luân chuyển tự động, xếp hạng Smart Burn-Rate, chống hạ cấp `FREE` giả, Quota & mồi chu kỳ.
  - `internal/systray/` — Trình điều khiển Win32 System Tray Icon, tự động ghim khay Taskbar Windows 11 & ẩn/hiện cửa sổ ứng dụng.
  - `internal/browserscan/` — Quét Profile Chromium, mở Verify / Re-OAuth đúng Profile gốc và phân tích vai trò Family (`family_sync.go`).
  - `internal/autostart/` — Quản lý tự khởi động ngầm cùng Windows (`AGY-Auto-Switcher.vbs` chuẩn `UTF-16LE BOM`).
  - `internal/uisync/` — Cầu nối cập nhật nhãn tài khoản trực tiếp trên giao diện IDE không cần reload.
  - `internal/idlegate/` — Safe Idle-Gate Switch detector, kiểm tra ngữ cảnh phiên đang `RUNNING` + Win32 named mutex coordinator.
  - `internal/vault/` — Quản lý đa kho tài khoản, theo dõi sức khỏe OAuth (`HealthMonitor`), lưu bền vững vai trò Family & xoá chéo `DeleteSyncTracker`.
  - `internal/oauthflow/` & `internal/pecred/` — Luồng OAuth PKCE & nạp thông số runtime.
  - `internal/server/` — Giao diện Control Center (`http://127.0.0.1:18990`) + REST API.
- `assets/` — Bộ logo chính thức (`agy-logo.svg`, `agy-logo.png`, `agy-logo.ico`).
- `specs/` — Bộ đặc tả kỹ thuật Spec-Driven Development (`001` → `049`).

## Build & Kiểm thử (Windows)

```powershell
cd booster
go generate ./cmd/as-oauth-booster
go vet ./...
go test ./...
go build -trimpath -ldflags="-s -w -H=windowsgui" -o ..\AGY-OAuth-Booster.exe .\cmd\as-oauth-booster
cd ..
.\AGY-OAuth-Booster.exe --enable-autostart
```
