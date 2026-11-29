<p align="center">
  <img src="assets/agy-logo.svg" alt="AGY Auto Switcher Logo" width="110" height="110" />
</p>

<h1 align="center">AGY Auto Switcher</h1>

<p align="center">
  Pure Go source tree + <strong>AGY OAuth Booster</strong> companion toolkit (Safe Idle-Gate Switch, Zero-Continue Patch, Cross-Store Delete Sync, 1-Click OAuth).
</p>

---

## Tính năng chính của AGY Auto Switcher & AGY OAuth Booster

- **Safe Idle-Gate Switch:** Theo dõi cây tiến trình `language_server` (`CreateToolhelp32Snapshot`, tự loại trừ các helper/MCP chạy nền) kết hợp `conversation_summaries.db` (Windows `winsqlite3.dll` read-only URI), giữ khóa `Local\AntigravitySwitch_CallerBoundary_<USERNAME>` khi có lệnh `RAN` hoặc lượt agent `RUNNING` đang chạy và chỉ nhả khóa khi về `IDLE`.
- **Không gửi prompt tiếp nối `"Continue if you still have unfinished work..."`:** Gỡ bỏ luồng tự động chèn lệnh `"Continue..."` ở cả Desktop `Dispatch` lẫn CLI `RelaunchAndContinue`.
- **Mở khóa nút `[Cần OAuth]` & 1-Click Google OAuth:** Mở trình duyệt trực tiếp qua `AGY OAuth Booster` (chuẩn OAuth Desktop PKCE + hỗ trợ nạp hàng loạt JSON/Refresh Token).
- **Xoá triệt để & đồng bộ đa kho:** Xoá đồng bộ cả `<email>.json` lẫn `discovered_accounts/<email>.json` trên tất cả các kho và cung cấp nút xoá nhanh trên Web Dashboard (`127.0.0.1:18990`).
- **Thương hiệu & Logo AGY đồng bộ:** Đổi nhãn và bộ icon `AGY` (`16`–`256` px, `.svg`, `.png`, `.ico`) trên cả giao diện Web lẫn file thực thi Windows.

## Cấu trúc mã nguồn chính

- `booster/` — Mã nguồn Pure Go (`go 1.25.7`, zero external deps) của **AGY OAuth Booster**:
  - `cmd/as-oauth-booster/` — Entrypoint `--prepare-pro`, `--production`, `--import-file`, `--cleanup-drafts`.
  - `internal/idlegate/` — Safe Idle-Gate Switch detector + Win32 named mutex coordinator.
  - `internal/guiwatch/` — Bộ vá nhị phân PE64 (`patcher.go`, `agy_logo.ico`) & theo dõi `switch_timeline`.
  - `internal/vault/` — Quản lý đa kho, đồng bộ & xoá chéo `DeleteSyncTracker`.
  - `internal/oauthflow/` & `internal/pecred/` — Luồng OAuth PKCE & trích xuất thông số từ binary gốc tại runtime.
  - `internal/server/` — Web Dashboard (`127.0.0.1:18990`) + REST API.
- `assets/` — Bộ logo chính thức (`agy-logo.svg`, `agy-logo.png`, `agy-logo.ico`).
- `AGY-Auto-Switcher.bat` — Script khởi chạy production (khởi chạy Booster Medium IL trước khi nâng quyền Pro High IL).
- `cmd/`, `internal/`, `ui/`, `updater/`, `the_life/`, `scripts/`, `docs/`, `specs/` — Cây mã nguồn phân rã tham chiếu & đặc tả SDD.

## Build & Kiểm thử Booster (Windows)

```powershell
cd booster
go test -v -count=1 ./...
go build -o ..\AGY-OAuth-Booster.exe .\cmd\as-oauth-booster
cd ..
.\AGY-OAuth-Booster.exe --production --prepare-pro
```
