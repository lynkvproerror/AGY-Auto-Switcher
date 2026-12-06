<p align="center">
  <img src="assets/agy-logo.svg" alt="AGY Auto Switcher Logo" width="110" height="110" />
</p>

<h1 align="center">AGY Auto Switcher</h1>

<p align="center">
  Pure-Go Control Center &amp; Autonomous Account Switcher for Antigravity (Safe Idle-Gate, Smart Burn-Rate Ranking, Zero-Reload UI Sync, Windows Autostart, Realtime Chrome CDP Family Role Sync).
</p>

---

## Tính năng chính của AGY Auto Switcher (Pure-Go Engine)

- **Pure-Go Autonomous Switcher & Smart Burn-Rate:** Tự động nhận diện model đang chạy (`Gemini` / `Claude·GPT`), xếp hạng thông minh theo áp lực hạn Reset Tuần + bình 5h, ưu tiên gói `ULTRA`, vét cạn phút chót (`Last-Mile Drain`), và tự mồi đồng hồ chu kỳ.
- **Safe Idle-Gate & Zero-Reload UI Live-Sync:** Theo dõi tiến trình `language_server` + phiên Agent đang chạy để chỉ chuyển tài khoản ở nhịp an toàn và đồng bộ tức thì tên tài khoản trên giao diện IDE không cần tải lại cửa sổ.
- **Đồng bộ Vai trò Family Realtime (`👑 Chủ Fam` / `👨‍👩‍👧 Fam` / `👤 Cá nhân`):** Kết nối ngầm qua Chrome CDP (`DevToolsActivePort`) ngay khi nhấn **🔄 Cập nhật toàn bộ** để nhận diện chính xác Chủ nhóm Family, tự lan truyền sang các Thành viên nhận chia sẻ và tự gỡ nhãn khi thành viên rời nhóm.
- **Khởi động ngầm cùng Windows (Windowless Autostart):** Bật/tắt trực tiếp trên thanh tiêu đề Control Center (`127.0.0.1:18990`) hoặc qua cờ `--enable-autostart` / `--disable-autostart` (chạy ẩn hoàn toàn qua trình khởi chạy Unicode `UTF-16LE`).
- **Quét Profile Trình duyệt & Mở Verify 1-Click:** Tự động dò các Gmail nghi vấn gói `PRO`/`ULTRA` trên Chrome / Edge / Brave / Cốc Cốc và mở đúng Profile gốc để xác minh Google Verify chỉ với 1 cú nhấp.

## Cấu trúc mã nguồn chính

- `booster/` — Mã nguồn 100% Pure Go (`zero external dependencies`) của **AGY Auto Switcher Control Center**:
  - `cmd/as-oauth-booster/` — Entrypoint `--production`, `--no-browser`, `--enable-autostart`, `--disable-autostart`, `--import-file`, `--cleanup-drafts`.
  - `internal/switcher/` — Bộ điều phối luân chuyển tự động, xếp hạng Smart Burn-Rate, Quota & mồi chu kỳ.
  - `internal/browserscan/` — Quét Profile Chromium, mở Verify đúng Profile và đồng bộ vai trò Family trực tiếp qua WebSocket CDP (`cdp_ws.go`, `family_sync.go`).
  - `internal/autostart/` — Quản lý tự khởi động ngầm cùng Windows (`AGY-Auto-Switcher.vbs` chuẩn `UTF-16LE BOM`).
  - `internal/uisync/` — Cầu nối cập nhật nhãn tài khoản trực tiếp trên giao diện IDE không cần reload.
  - `internal/idlegate/` — Safe Idle-Gate Switch detector + Win32 named mutex coordinator.
  - `internal/vault/` — Quản lý đa kho tài khoản, lưu bền vững vai trò Family & xoá chéo `DeleteSyncTracker`.
  - `internal/oauthflow/` & `internal/pecred/` — Luồng OAuth PKCE & nạp thông số runtime.
  - `internal/server/` — Giao diện Control Center (`http://127.0.0.1:18990`) + REST API.
- `assets/` — Bộ logo chính thức (`agy-logo.svg`, `agy-logo.png`, `agy-logo.ico`).
- `specs/` — Bộ đặc tả kỹ thuật Spec-Driven Development (`001` → `041`).

## Build & Kiểm thử (Windows)

```powershell
cd booster
go test ./...
go build -o ..\AGY-OAuth-Booster.exe .\cmd\as-oauth-booster
cd ..
.\AGY-OAuth-Booster.exe --enable-autostart
```
