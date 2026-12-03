# Implementation Plan: Prefer Ultra Tier Option

## 1. Architecture & Reusable Assets
- **`booster/internal/switcher/config.go`**:
  - Bổ sung trường `PreferUltra bool` (`json:"prefer_ultra"`) vào `Config`.
  - Trong `DefaultConfig()`, đặt `PreferUltra: true` (nhờ cơ chế `loaded := DefaultConfig(); json.Unmarshal(raw, &loaded)` trong `NewConfigStore`, mọi tệp `switcher_config.json` hiện hữu chưa có khóa `prefer_ultra` sẽ tự động kế thừa `PreferUltra = true` không gây đứt gãy).
- **`booster/internal/switcher/sorter.go`**:
  - Bổ sung hàm `effectiveTierRank(tier string, preferUltra bool) int`:
    - Khi `preferUltra == true`: `ULTRA` / `ENTERPRISE` -> `4`, `PRO` / `PLUS` / `STANDARD` -> `3`, `PRO_TRIAL` -> `2`, `FREE` -> `1`.
    - Khi `preferUltra == false`: `ULTRA` / `ENTERPRISE` / `PRO` / `PLUS` / `STANDARD` -> `3` (ngang hàng nhóm trả phí đầy đủ!), `PRO_TRIAL` -> `2`, `FREE` -> `1`.
  - Cập nhật `compareCandidatesForPoolWithConfig(a, b, cfg, pool)` dùng `effectiveTierRank(a.Tier, cfg.PreferUltra)` và `effectiveTierRank(b.Tier, cfg.PreferUltra)`.
  - Trong `FindProactiveLastMileRescueCandidate` (`engine.go`): dùng `effectiveTierRank(..., cfg.PreferUltra)` để:
    - Khi `PreferUltra == true`: ứng viên `PRO` vét tuần `<6h` không được kéo phiên đang chạy khỏi tài khoản `ULTRA`.
    - Khi `PreferUltra == false`: ứng viên `PRO` vét tuần `<6h` hoàn toàn được phép cứu hộ khi phiên đang chạy trên `ULTRA` còn hạn dài `>12h`.
- **`booster/internal/switcher/engine.go`**:
  - Bổ sung `Engine.FindProactiveUltraCandidate(activeEmail, activePool string, activeQuota AccountQuota, activeAgents, activeSubs, maxCtxTokens int) (Candidate, bool)`:
    - Chỉ kích hoạt khi `cfg.AutoSwitchEnabled && cfg.PreferUltra`.
    - Nếu tài khoản đang chạy đã là `ULTRA` / `ENTERPRISE` -> trả về `false`.
    - Tính ngưỡng hiệu dụng thực tế `reqThr` từ `ComputeAdaptiveSwitchPlan` + `ComputeContextTokenHeadroom(maxCtxTokens)` và cộng thêm biên độ đệm chống dao động `+0.08` (`minUltraRunway = math.Min(0.95, reqThr + 0.08)`).
    - Duyệt `rankCandidates`: chọn ứng viên `ULTRA` / `ENTERPRISE` đầu tiên tương thích `reqModels` và có cả bình Tuần lẫn 5h của nhánh hiệu dụng `>= minUltraRunway`.
  - Bổ sung `Engine.PromoteToUltraIfPreferred(ctx context.Context) (bool, string, error)` và tích hợp vào:
    1. Vòng lặp nền `Engine.Run` (kiểm tra tự động đôn lên `ULTRA` ngay khi tài khoản `ULTRA` sẵn sàng hoặc vừa hồi bình 5h/Tuần, tôn trọng `switchCooldown`).
    2. `POST /api/switcher/config` trong `server.go` (khi người dùng bật `prefer_ultra: true` trong lúc `auto_switch_enabled: true`, chạy ngầm `PromoteToUltraIfPreferred` để chuyển ngay sang `ULTRA` mà không cần chờ vòng quét kế tiếp).
- **`booster/internal/server/ui/index.html`**:
  - Thêm nút gạt `#cfgPreferUltra` (`💎 Ưu tiên gói Ultra`) vào `.cfg-row` trong thẻ `⚙️ Cấu hình Động`, đồng bộ 2 chiều với `sw.config.prefer_ultra` và `saveSwitcherConfig()`.
  - Tách đếm riêng `ultraCnt` trên `#summaryBadge` (`1 ULTRA · 21 PRO · ...`) và làm nổi bật huy hiệu `💎 ULTRA` trên bảng tài khoản.
  - Cập nhật `#rankingDescLabel` phản ánh rõ trạng thái `💎 Ưu tiên ULTRA → ...` hoặc `ULTRA & PRO ngang hàng → ...`.

## 2. Verification & Risks
- **Unit & Integration Tests (`go test ./...`)**:
  - `booster/internal/switcher/ultra_priority_test.go`:
    1. Mặc định `PreferUltra = true` trên cả config mới và config cũ thiếu khóa JSON.
    2. `PreferUltra = true` vs `PreferUltra = false` khi so sánh `ULTRA` (còn 6 ngày, `14%/ngày`) với `PRO` (còn 2 ngày / Last-Mile `<5h`, `40%/ngày`).
    3. `PromoteToUltraIfPreferred` & `FindProactiveUltraCandidate`: tự động đôn từ `PRO` lên `ULTRA` khi `ULTRA` dư hạn mức, và chống nhảy lặp (anti-ping-pong) khi `ULTRA` nằm trong vùng sát ngưỡng ngữ cảnh lớn (`reqThr + 0.08`).
  - `booster/internal/server/server_test.go`:
    1. `POST /api/switcher/config` với `{"prefer_ultra": false}` và `{"prefer_ultra": true}` (kèm kiểm tra tự động chuyển sang tài khoản `ULTRA` khi bật).
    2. Kiểm tra HTML Control Center có `id="cfgPreferUltra"` và `Ưu tiên gói Ultra`.
