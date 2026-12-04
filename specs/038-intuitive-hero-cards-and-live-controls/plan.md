# Plan: Intuitive Hero Cards And Live Controls

- **Profile:** `ui`
- **Spec:** [spec.md](./spec.md)

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Pure Go `embed` HTTP server (`booster/internal/server/server.go`) serving zero-dependency Vanilla HTML5/CSS3/JS (`booster/internal/server/ui/index.html`). Không thêm bất kỳ thư viện ngoài nào.
- **Existing Modules / Schemas:**
  - `GET /api/status` (`booster/internal/server/server.go`): Đã trả về đầy đủ `switcher.accounts[]`, `switcher.active_email`, `switcher.config`, `idle_gate`, và `ui_sync`. Có thể trích xuất trực tiếp `tier`, `weekly_fraction`, `five_hour_fraction`, `claude_weekly_fraction`, `claude_five_hour_fraction` của tài khoản `is_active` ngay trên client mà không cần đổi schema API.
  - Hệ thống `.tier-badge` (`tier-ultra`, `tier-pro`, `tier-trial`, `tier-free`) từ `SDD 037`: Tái sử dụng nguyên vẹn cho `#activeTierBadge` trên thẻ phiên đang chạy.
- **Shared Utilities:** Các hàm `saveSwitcherConfig()`, `switchAccount()`, `refreshQuota()`, `toggleIdleGate()`, `activateUiSyncNow()` trong `index.html`.

## Component Hierarchy & UI State Matrix
- **Components to Reuse / Upgrade in `booster/internal/server/ui/index.html`:**
  1. **Active Session Card (`.hero-card-session`):**
     - Header: Email đang hoạt động (`#activeEmailLabel`) + Huy hiệu Gói (`#activeTierBadge`) + Tóm tắt nhanh Quota Gemini & Claude·GPT (`#activeQuotaPills`) + Trạng thái điều phối dễ hiểu (`#engineStatusMsg`) + Cụm nút chính (`#btnSmartSwitch`, `#btnRefreshAllQuota`).
     - System Control Stack (`.sys-stack`):
       - Dòng 1 (`#idleGateRow`): Nhãn trạng thái bảo vệ phiên (`#idleGateReasonText` — loại bỏ hoàn toàn lặp số liệu và từ `RAN`) + Nút bật/tắt nằm ngay bên phải (`#btnToggleIdleGate`).
       - Dòng 2 (`#uiSyncRow`): Nhãn trạng thái đồng bộ tên tài khoản IDE (`#uiSyncStatusText`) + Nút kích hoạt khi rảnh / huy hiệu trạng thái ngay bên phải (`#btnActivateUiSync`).
  2. **Live Auto-Switch Rules Card (`.hero-card-config`):**
     - Header: Tiêu đề `⚙️ Tự động Luân chuyển Tài khoản` + Huy hiệu phản hồi lưu tự động (`#cfgSaveStateBadge`: `✓ Tự lưu tức thì` / `⏳ Đang lưu...` / `✓ Đã áp dụng`). Loại bỏ nút thủ công `💾 Lưu`.
     - 2×2 Interactive Switch Tiles (`.cfg-switch-grid` > `label.switch-tile`): Toàn bộ ô là vùng bấm lớn (`cursor: pointer`), bên trái gồm tiêu đề đậm + mô tả ngắn 1 dòng dễ hiểu, bên phải là thanh gạt `.switch-slider` gắn với `#cfgAutoSwitch`, `#cfgPreferUltra`, `#cfgLastMileDrain`, `#cfgAutoResume`.
     - Parameter Control Strip (`.cfg-param-bar`):
       - Dropdown `Cách chọn tài khoản kế tiếp` (`#cfgRankStrategy`) với tên tiếng Việt dễ hiểu.
       - Cụm điều chỉnh `Đổi khi Quota còn ≤` gồm nút giảm `−` (`#btnThrDec`), ô nhập `#cfgThresholdPct`, nút tăng `+` (`#btnThrInc`) và các chip chọn nhanh `10%` · `15%` · `20%` · `30%` tự động lưu ngay khi bấm hoặc gõ (debounce `380ms`).
- **States:** `idle` (`🟢 Đang trực`) | `switching` (`⚡ Đang chuyển`) | `refreshing` (`🔄 Đang cập nhật`) | `waiting_idle` (`⏳ Chờ Agent xong`) | `saving_config` (`⏳ Đang lưu...` -> `✓ Đã áp dụng`) | `disabled_auto` (làm dịu nhẹ thanh ngưỡng khi tắt tự động đổi).
- **Responsive & Accessibility:**
  - Desktop (`>= 960px`): `.hero-grid` 2 cột cân bằng chiều cao (`align-items: stretch`), lưới switch 2×2 gọn gàng.
  - Tablet/Mobile (`< 960px` / `< 640px`): `.hero-grid` và `.cfg-switch-grid` tự thu về 1 cột không tràn ngang; toàn bộ `<input type="checkbox">` giữ nguyên ngữ nghĩa native + `:focus-visible` viền sáng rõ ràng cho bàn phím.

## Props, Events & Data Contracts
- Giữ nguyên 100% payload `POST /api/switcher/config`, `POST /api/idle-gate`, `POST /api/ui-sync/activate`, `POST /api/switcher/switch`, `POST /api/switcher/refresh-quota`.
- Bổ sung hàm `stepThreshold(delta)` và `setThresholdPreset(pct)` gọi `scheduleSaveSwitcherConfig(0)` (lưu tức thì) và sự kiện `input` trên `#cfgThresholdPct` gọi `scheduleSaveSwitcherConfig(380)` (debounce mượt khi gõ phím).

## Commands & Verification Strategy
- **Build / Typecheck:** `cd booster && go build ./cmd/as-oauth-booster`
- **Test:** `cd booster && go test ./...`
- **Visual QA:** Build binary mới -> khởi động lại nhẹ chỉ tiến trình `AGY-OAuth-Booster.exe` (tuyệt đối không chạm `Antigravity.exe`) -> kiểm tra giao diện thật trên `http://127.0.0.1:18990/`.

## Risks & Mitigations
- **Rủi ro xung đột khi người dùng đang gõ số ngưỡng `%` lúc vòng lặp `refreshStatus()` (2s) chạy:** Duy trì cờ `configDirty = true` khi focus/gõ trên `#cfgThresholdPct` và chỉ hạ cờ sau khi `saveSwitcherConfig()` hoàn tất.
- **Rủi ro vỡ bài test UI hiện hữu trong `server_test.go`:** Giữ nguyên mọi ID phần tử (`#cfgPreferUltra`, `#btnRefreshAllQuota`, `#tabBtnOAuth`, v.v.) và viết thêm bộ test kiểm định chuyên biệt `TestControlCenterUI_IntuitiveHeroCardsAndAutoSave`.
