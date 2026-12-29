<p align="center">
  <img src="assets/agy-logo.svg" alt="AGY Auto Switcher Logo" width="110" height="110" />
</p>

<h1 align="center">AGY Auto Switcher</h1>

<p align="center">
  Pure-Go Control Center, Dual-Stream Autonomous Account Switcher &amp; Built-in Claude 0% Quota Engine v4.3 for Antigravity (Safe Idle-Gate, Smart Burn-Rate Ranking, H2 Warm Pool RST_STREAM Cut, Zero-Reload UI Sync, Windows 11 System Tray Icon, Windowless Autostart).
</p>

---

## Tính năng chính của AGY Auto Switcher (Pure-Go Engine)

- **Động cơ Cắt 0% Quota Claude Nội Tại (Bypass-Quota v4.3 Pure-Go trên `:18990`):** Gộp 100% logic của `Bypass-Quota v4.3` trực tiếp vào `internal/ccpaproxy` không cần chạy tiến trình Node.js riêng — hỗ trợ **Tool Bridge v3** (ép kiểu & ánh xạ alias tham số, tự sửa JSON lỏng, đạt `0.000000%` hao hụt cho cả lượt gọi Tool lẫn Text trên toàn bộ model Claude), **H2 Warm Pool** (`RST_STREAM CANCEL=0x8` trên kết nối HTTP/2 nóng riêng biệt cho đa luồng `/swarm`, `/boost`, `/teamwork`), tự động nâng cấp request đồng bộ `:generateContent` sang SSE cắt 0% rồi tổng hợp JSON chuẩn, bảo toàn tuyệt đối chữ ký `thoughtSignature` đa lượt, **Prefix Freeze & Lossless Re-Read Dedup** giữ `95–99%` Prompt Cache, nén ngữ cảnh tự động cứu lỗi tràn Context Window (`HTTP 400`), và **Khiên chặn vòng lặp `SAFETY` 2 tầng** ở `0` token.
- **Tab Nhật ký & Claude 0% Quota ngay trên Control Center (`127.0.0.1:18990`):** Giám sát thời gian thực 6 thẻ KPI (`Tỷ Lệ Cắt 0%`, `H2 Warm Pool`, `Cache & Context Opt`, `Tool Bridge v3`, `Lá Chắn SAFETY`, `Độ Trễ Cắt / Live In-Flight`), cấu hình lưu vĩnh viễn (`logs/claude_relay_state.json`), bảng nhật ký luồng Claude, lịch sử chuyển mạch tài khoản và trình chẩn đoán `claude_relay.log` / `daemon_lifecycle.log`.
- **Pure-Go Autonomous Switcher, Phân luồng Song song (`Split 2 Streams`) & Smart Burn-Rate:** Hỗ trợ tách độc lập 2 luồng `✦ Gemini` và `◆ Claude·GPT` chạy song song không đụng độ (hoặc gộp chung 1 tài khoản theo IDE), xếp hạng thông minh theo áp lực hạn Reset Tuần + bình 5h, bộ 5 công tắc gói (`✦ ULTRA` / `● PRO` / `◈ PLUS` / `◐ TRIAL` / `○ FREE`), tách biệt ngưỡng bình Giờ/5h và bình Tuần, vét cạn phút chót (`Last-Mile Drain`), và tự mồi đồng hồ chu kỳ (tự động tắt ping mồi Claude ngầm khi Động cơ 0% Quota đang bật để giữ nguyên `100%` quota Claude).
- **Safe Idle-Gate & Zero-Reload UI Live-Sync V2 (UIPI-Safe):** Theo dõi tiến trình `language_server` + phiên Agent đang chạy để chỉ chuyển tài khoản ở nhịp an toàn; tự động cân bằng mức đặc quyền `High IL (0x3000)` chống khóa giao diện Windows UIPI (và tự hạ về `Medium IL (0x2000)` khi mở trình duyệt người dùng), chặn trước luồng `/connect-websocket` & `fetch` `GetUserStatus` + lớp áo tàng hình CSS `0px` kết hợp trình canh C# Portal UIA `<20ms` triệt tiêu 100% popup Onboarding không cần tải lại cửa sổ.
- **Windows 11 System Tray Icon (Khay hệ thống Taskbar):** Tự động hiển thị icon chính thức dưới góc phải thanh Taskbar (`Shell_NotifyIconW`, Per-Monitor V2 DPI), click chuột trái để bật/ẩn tức thì cửa sổ Control Center và click chuột phải để bật/tắt nhanh Auto-Switch, đổi tài khoản tối ưu, làm mới Quota hoặc thoát dịch vụ nền.
- **Quản lý Vai trò Family (`👑 Chủ Fam` / `👨‍👩‍👧 Fam` / `👤 Cá nhân`) & Đồng bộ Nhãn Gói Chính Xác:** Cập nhật chính xác nhãn `✦ ULTRA` / `● PRO` / `◐ TRIAL` / `○ FREE` trên mọi ca biên (kể cả khi tài khoản đang chờ `🔐 Mở Verify`), tắt mặc định kết nối Chrome CDP để trình duyệt không bao giờ hiện thanh cảnh báo tự động hóa.
- **Khởi động ngầm cùng Windows (Windowless Autostart):** Biên dịch chuẩn `WINDOWS_GUI` (`-H=windowsgui`, 0 cửa sổ Terminal đen), bật/tắt tự khởi động ngay trên Control Center (`127.0.0.1:18990`), menu chuột phải khay Taskbar hoặc cờ `--enable-autostart` / `--disable-autostart`.
- **Quét Profile Trình duyệt, Mở Verify & Re-OAuth 1-Click:** Tự động dò các Gmail nghi vấn gói `PRO`/`ULTRA` trên Chrome / Edge / Brave / Cốc Cốc; nhấn trực tiếp vào `🔐 Mở Verify` hoặc `⚠️ Cần Re-OAuth ↗` để bật đúng Profile trình duyệt gốc xử lý chỉ với 1 cú nhấp.

## Cấu trúc mã nguồn chính

- `booster/` — Mã nguồn 100% Pure Go (`zero external dependencies`) của **AGY Auto Switcher Control Center**:
  - `cmd/as-oauth-booster/` — Entrypoint `--production`, `--no-browser`, `--enable-autostart`, `--disable-autostart`, `--import-file`, `--cleanup-drafts` + bộ tạo tài nguyên PE icon/manifest (`gen_rsrc.go`).
  - `internal/ccpaproxy/` — Loopback CCPA Per-Step Account Proxy (`/cloudcode-pa`), Động cơ Cắt 0% Quota Claude v4.3 Pure-Go (`claude_tool_bridge.go`, `claude_context_opt.go`, `claude_request_adapter.go`, `claude_sse_cutter.go`, `claude_h2_pool.go`, `claude_runtime.go`), Context-Window Compactor (`context_guard.go`) & Failover `401/403/404/429`/Error `2008`.
  - `internal/switcher/` — Bộ điều phối luân chuyển tự động, phân luồng song song `Split Pool`, xếp hạng Smart Burn-Rate, chống hạ cấp `FREE` giả, Quota & mồi chu kỳ.
  - `internal/systray/` — Trình điều khiển Win32 System Tray Icon, tự động ghim khay Taskbar Windows 11 & ẩn/hiện cửa sổ ứng dụng.
  - `internal/browserscan/` — Quét Profile Chromium, mở Verify / Re-OAuth đúng Profile gốc và phân tích vai trò Family (`family_sync.go`).
  - `internal/autostart/` — Quản lý tự khởi động ngầm cùng Windows (`AGY-Auto-Switcher.vbs` chuẩn `UTF-16LE BOM`).
  - `internal/uisync/` — Cầu nối cập nhật nhãn tài khoản trực tiếp trên giao diện IDE không cần reload.
  - `internal/idlegate/` — Safe Idle-Gate Switch detector, kiểm tra ngữ cảnh phiên đang `RUNNING` + Win32 named mutex coordinator.
  - `internal/vault/` — Quản lý đa kho tài khoản, theo dõi sức khỏe OAuth (`HealthMonitor`), lưu bền vững vai trò Family & xoá chéo `DeleteSyncTracker`.
  - `internal/oauthflow/` & `internal/pecred/` — Luồng OAuth PKCE & nạp thông số runtime.
  - `internal/server/` — Giao diện Control Center (`http://127.0.0.1:18990`) + REST API.
- `assets/` — Bộ logo chính thức (`agy-logo.svg`, `agy-logo.png`, `agy-logo.ico`).
- `specs/` — Bộ đặc tả kỹ thuật Spec-Driven Development (`001` → `089`).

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
