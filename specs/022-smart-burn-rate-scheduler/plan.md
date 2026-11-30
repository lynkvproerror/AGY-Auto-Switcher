# Implementation Plan: Điều phối Tối ưu Hạn mức & Thời gian Reset (Smart EDF Burn-Rate + 5h Pipeline + Last-Mile Drain)

## 1. Kiến trúc & Thuật toán Tối ưu
- **`booster/internal/switcher/config.go`:**
  - Bổ sung `SmartBurnRate bool` (`json:"smart_burn_rate"`) và `LastMileDrain bool` (`json:"last_mile_drain"`) vào `Config`.
  - Trong `DefaultConfig()`, đặt `SmartBurnRate: true` và `LastMileDrain: true`.
  - Trong `NewConfigStore(path)`, khởi tạo `loaded := DefaultConfig()` trước khi `json.Unmarshal` để các file `switcher_config.json` cũ chưa có trường mới tự động nâng cấp lên `true`, trong khi các unit test truyền struct literal cũ (`SmartBurnRate: false`) giữ nguyên hành vi cổ điển 100%.
- **`booster/internal/switcher/sorter.go`:**
  - Bổ sung vào `Candidate`: `BurnRatePctPerDay float64` (`json:"burn_rate_pct_per_day,omitempty"`), `SmartScore float64` (`json:"smart_score,omitempty"`), `PriorityHint string` (`json:"priority_hint,omitempty"`).
  - Bổ sung hàm `ComputeSmartMetricsAt(c Candidate, pool string, cfg Config, now time.Time)` tính toán:
    - Thời gian còn lại đến Reset Tuần $T_{\text{wk}}$ (mặc định `168h` nếu chưa mở chu kỳ tuần, tối thiểu `0.5h` nếu sắp chạm `00:00`).
    - `BurnRatePctPerDay = (pWk * 100.0) / (T_wk / 24.0)`.
    - **Chống Ping-Pong (`Runway Tier`):** Ngưỡng vào ca thoải mái `entryFloor = min(0.50, max(cfg.QuotaThreshold + 0.12, 0.32))`. Ứng viên có `pFh >= entryFloor` (hoặc đang trong cửa sổ vét cạn tuần `T_wk <= 6h`) đạt `runwayTier = 1`, xếp trên nhóm bình `5h` mỏng (`runwayTier = 0`) đang nghỉ chờ hồi.
    - **Điểm ưu tiên tổng hợp (`SmartScore`):** `BurnRatePctPerDay * (0.85 + 0.15*pFh)` nhân hệ số bảo toàn tài khoản nguyên bản `0.92` khi `pWk >= 0.999 && pWkReset == ""` (chưa khui đồng hồ 7 ngày), cộng thưởng vét bình `5h` sắp hồi `+10.0 * (1 - T_5h / 1.0)` khi `0 < T_5h <= 1.0h` và `pFh >= entryFloor`.
    - **Mở khóa ứng viên Vét cạn (`LastMileDrain`):** Nếu `cfg.LastMileDrain` bật và ứng viên có `0 < T_wk <= 6h` cùng `pWk > 0.08 && pFh > 0.08`, cho phép `Eligible = true` kể cả khi dưới ngưỡng chuẩn `20%` để vét nốt trước khi hết hạn tuần.
- **`booster/internal/switcher/engine.go`:**
  - Bổ sung `IsLastMileDrainWindowAt(quota AccountQuota, pool string, cfg Config, now time.Time) bool`: trả `true` khi `cfg.LastMileDrain` bật và (a) `0 < T_wk <= 6h` hoặc (b) `0 < T_5h <= 45m` kèm bình Tuần dồi dào `pWk >= max(cfg.QuotaThreshold + 0.15, 0.35)`.
  - Trong `EvaluateAutoSwitchTriggerWithCounts`, khi `IsLastMileDrainWindowAt` thỏa mãn, hạ `plan.EffectiveThreshold` xuống `min(plan.EffectiveThreshold, 0.06 + extraMultiAgentHeadroom*0.5)` (giữ đệm an toàn `6%–10%`).
- **`booster/internal/server/server.go` & `booster/internal/server/ui/index.html`:**
  - Mở rộng `/api/switcher/config` nhận `smart_burn_rate` và `last_mile_drain`.
  - Cập nhật thẻ Cấu hình Động trên `index.html`: menu chọn chiến lược xếp hạng (`🔥 Tối ưu hạn Reset (Smart Burn-Rate)` / `📊 Tuần cao → 5h cao` / `⚡ 5h cao → Tuần cao`) + công tắc `Vét cạn phút chót (<6h Tuần / <45p 5h)` + huy hiệu tốc độ đốt (`🔥 21.5%/ngày`, `🔥 Vét <6h`, `⚡ Vét 5h`, `🛡️ Chưa khui`) ở cột Trạng thái.

## 2. Danh sách File tác động
1. `booster/internal/switcher/config.go`
2. `booster/internal/switcher/sorter.go`
3. `booster/internal/switcher/engine.go`
4. `booster/internal/server/server.go`
5. `booster/internal/server/ui/index.html`
6. `booster/internal/switcher/switcher_test.go`

## 3. Chiến lược Kiểm chứng
- TDD `RED -> GREEN` trong `switcher_test.go`.
- `go test -count=1 ./...` pass 100% và `sdd_helper.py audit` đạt `6/6`.
- Triển khai live và đối chiếu bảng xếp hạng thực tế trên 23 tài khoản (nhóm `04/12` tự động vươn lên đầu bảng!).
