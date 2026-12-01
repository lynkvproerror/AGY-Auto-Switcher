# Implementation Plan: Gia cố Toàn diện Chiến lược Ưu tiên Smart Burn-Rate & Cứu hộ Vét cạn

## 1. Kiến trúc Khắc phục 6 Điểm
- **`booster/internal/switcher/sorter.go` (Khắc phục #1, #2, #4):**
  - Tách hàm `computeSinglePoolSmartMetrics(wk, fh float64, wkReset, fhReset string, cfg Config, now time.Time)` tính chính xác:
    - Sàn thoát tối hậu `ultFloor = 0.06` (nếu `cfg.LastMileDrain`) hoặc `cfg.QuotaThreshold`.
    - Cửa sổ vét cạn hợp lệ ngay lúc này: `isLastMileWk = hasOpenWk && hrsWk <= 6.0 && min(wk, fh) >= 0.12` (đảm bảo tối thiểu `6%` hành trình thực tế trên sàn `6%`), `isLastMile5h = hrsFh > 0 && hrsFh <= 0.75 && wk >= max(cfg.QuotaThreshold+0.15, 0.35) && fh >= 0.12`.
    - Sàn thoát ngay lúc vào ca `exitNow = 0.06` (nếu `isLastMileWk || isLastMile5h`) hoặc `cfg.QuotaThreshold`.
    - Hành trình phiên khả dụng `sessionRunway = min(wk, fh) - exitNow`. Yêu cầu `sessionRunway >= 0.12` (hoặc `>= 0.06` khi `isLastMileWk`) để đạt `runwayTier = 1` — chặn đứng bẫy `Tuần = 21%` chỉ chạy được `1%` và bẫy `5h = 8.5%` ở giờ vét cạn!
    - Tốc độ đốt khả dụng `usableBurnPerDay = max(0, wk - ultFloor) * 100 / (hrsWk / 24)`.
    - Khi `runwayTier == 0`, nhân điểm với hệ số nghẽn `max(0.02, min(wk, fh)) / max(entryFloor, 0.32)` để nhánh `fallback` luôn chọn máy có trần sống sót cao nhất (`18%/19%` thắng xa `18%/3%`).
    - Điểm thưởng `isLastMileWk` tỷ lệ thuận với lượng vét được `+35.0 + 40.0 * max(0, min(wk, fh) - 0.06)` thay vì cộng mù.
  - Ở `PoolModeBoth`: tính riêng Gemini và Claude, lấy `runwayTier = min(gem.tier, claude.tier)` (an toàn cả 2 bình) và `score = max(gem.score, claude.score)` khi `runwayTier == 1` (hoặc theo `min` bình nghẽn khi `runwayTier == 0`).
  - Copy đầy đủ `HasClaudeQuota: q.HasClaudeQuota` vào `Candidate` trong `BuildAccountViewsForPool`, và cập nhật `isCandidateLastMileEligible` yêu cầu `min(pWk, pFh) >= 0.12`.
- **`booster/internal/switcher/engine.go` (Khắc phục #3, #5):**
  - Trong `EvaluateAutoSwitchTriggerWithCounts`: giữ nguyên `100%` phần bù đa subagent `drainFloor := math.Min(0.15, 0.06 + extraHeadroom)` thay vì chia đôi `* 0.5`.
  - Bổ sung `FindProactiveLastMileRescueCandidate(activeEmail, activePool string, activeQuota AccountQuota, cfg Config, now time.Time) (Candidate, bool)`:
    - Chỉ bật khi `cfg.AutoSwitchEnabled && cfg.SmartBurnRate && cfg.LastMileDrain`.
    - Kiểm tra tài khoản đang chạy không ở trong cửa sổ Last-Mile và còn `hrsWk > 12h` (hoặc chưa khui tuần).
    - Gọi `e.rankCandidates(activeEmail, activePool)`: nếu ứng viên số 1 tương thích model, không thấp gói hơn (`tierRank >=`), đang có `0 < hrsWk <= 6h` và $\min(pWk, pFh) \ge 0.18$ (`>= 12%` quota ròng sắp mất trắng), trả về ứng viên cứu hộ!
  - Trong vòng lặp `Engine.Run`: khi cách lần chuyển trước `>= 5 phút`, `IdleGate` đang rảnh hoàn toàn (`!GateLocked && ActiveAgentCount == 0 && ActiveSubagentCount == 0`), gọi kiểm tra cứu hộ (giãn cách thử `3 phút`) và xoay êm qua `TriggerAutoSwitch`.
- **`booster/internal/server/ui/index.html` (Khắc phục #6):**
  - Gắn khóa `configDirty` (`focus`/`blur`) cho cả `#cfgThresholdPct` và `#cfgRankStrategy`.
  - Làm dịu màu nhãn `priority_hint` sang `#64748b` khi người dùng chọn chế độ Cổ điển, và cập nhật câu thông báo khi bấm chuyển thông minh.

## 2. Danh sách File tác động (`<= 5` files)
1. `booster/internal/switcher/sorter.go`
2. `booster/internal/switcher/engine.go`
3. `booster/internal/server/ui/index.html`
4. `booster/internal/switcher/switcher_test.go`

## 3. Chiến lược Kiểm chứng
- TDD `RED -> GREEN` trong `switcher_test.go`.
- `go test -count=1 ./...` pass 100%, `sdd_helper.py audit` đạt `6/6` cho `023`.
- Triển khai live (`4` worker + `aidev_client` `cl=1003475615` UA + retry `429`/partial group) và push lên `origin/main`.
