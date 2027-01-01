# Specification: Rebrand AGY Auto Switcher Icon (`098-rebrand-agy-amber-orbit-icon`)

- **Feature:** `098-rebrand-agy-amber-orbit-icon`
- **Profile:** `fullstack`
- **Status:** `completed`

## 1. Objective (What & Why)
Đổi bộ icon chính thức của **AGY Auto Switcher (`AGY-OAuth-Booster.exe`)** sang phong cách **Amber-Orange Orbit** (nền tối ấm + vòng chuyển đổi hai chiều **Cam hổ phách `#F97316` → Vàng rực `#FACC15`**, chữ **AGY** sắc nét, tia chớp vàng ở đỉnh) để tách biệt hoàn toàn với **Codex Replay** (đĩa tròn Indigo-Cyan) và **EcoQoS Workstation Guard** (khiên lục giác Emerald) trên thanh Taskbar Windows 11, File Explorer, cửa sổ Control Center (`/favicon.ico`) và tài liệu repo.

## 2. Boundaries & Clarifications
- **In Scope:**
  - Cập nhật `assets/agy-logo.svg`, `assets/agy-logo.png`, `assets/agy-logo.ico`, `booster/internal/systray/agy-logo.ico` (đa độ phân giải `16/24/32/48/64/128/256 px` PNG-compressed).
  - Tái tạo `booster/cmd/as-oauth-booster/rsrc_windows_amd64.syso` (`go run gen_rsrc.go`) và biên dịch lại `AGY-OAuth-Booster.exe`.
  - Cập nhật/kiểm chứng unit test `booster/internal/systray` (`go test ./internal/systray/...`).
  - Khởi động lại daemon/tray `AGY-OAuth-Booster.exe` đang chạy để icon Cam-Hổ phách hiển thị ngay trên Taskbar.
- **Out of Scope:**
  - Không thay đổi logic auto-switch, OAuth, API server, hay cấu hình tài khoản.
- **Clarifications:**
  - [x] Clarified: Người dùng đã chọn phương án **"(Recommended) Đổi sang icon mới tông Cam-Hổ phách / Vàng rực (Amber-Orange Orbit)"**.

## 3. Acceptance Criteria (BDD)

### AC-1: Bộ icon `agy-logo.{svg,png,ico}` đồng bộ tông Cam-Hổ phách / Vàng rực và khác biệt rõ với 2 app kia
- **Giả sử** `assets/agy-logo.{svg,png,ico}` và `booster/internal/systray/agy-logo.ico` đã được tái tạo,
- **Khi** kiểm tra byte SHA-256, khung phân giải ICO và phân bố màu PNG,
- **Thì** `assets/agy-logo.ico` trùng SHA-256 với `booster/internal/systray/agy-logo.ico`, chứa đầy đủ `16/24/32/48/64/128/256 px`, màu nhấn chủ đạo thiên Cam/Vàng (R > G > B), và khác hoàn toàn SHA-256 của `codex-replay.ico` & `workstation-guard.ico`.

### AC-2: `AGY-OAuth-Booster.exe` nhúng đúng resource icon mới, pass `go test` và chạy live sạch sẽ
- **Giả sử** `rsrc_windows_amd64.syso` và `AGY-OAuth-Booster.exe` đã được build lại từ `agy-logo.ico` mới,
- **Khi** chạy `go test ./internal/systray/...`, trích xuất icon từ EXE, và kiểm tra tiến trình live sau restart,
- **Thì** `go test` pass `100%`, icon trích xuất từ `AGY-OAuth-Booster.exe` khác với `CodexReplayTray.exe` và `WorkstationGuardTray.exe`, và tiến trình AGY hoạt động bình thường trên cổng `18990`.
