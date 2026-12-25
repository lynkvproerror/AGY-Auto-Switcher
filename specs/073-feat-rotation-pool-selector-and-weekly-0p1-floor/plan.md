# Plan: Rotation Pool Selector and Weekly 0.1% Threshold Floor

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Go 1.24+ standard library; Control Center thuần HTML/JS nhúng (`booster/internal/server/ui/index.html`) — 0 thư viện mới.
- **Existing Modules / Helpers:**
  - `booster/internal/switcher/config.go`: `Config.QuotaPoolMode`, `normalizePoolMode`, `PoolModeAuto/Gemini/Claude/Both`, `EffectiveWeeklyThreshold`, `normalizeConfig`.
  - `booster/internal/switcher/sorter.go`: `ResolveEffectivePool` (đã dùng cho xếp hạng, ngưỡng, failover).
  - `booster/internal/server/server.go`: `POST /api/switcher/config` đã nhận `quota_pool_mode` và `weekly_quota_threshold`.
  - `index.html`: `saveSwitcherConfig`, `scheduleSaveSwitcherConfig`, `clampWeeklyThresholdInput`, `stepWeeklyThreshold`, `canApplyServerConfig` sync, `cfg-param-bar`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - `quota_pool_mode` mặc định `auto`; HTML không chứa chuỗi cứng `quota_pool_mode: 'auto'` (kiểm thử cũ cấm).
  - Ngưỡng 5h tối thiểu `2%` giữ nguyên; trần `95%` giữ nguyên.
  - Ô nhập ngưỡng không bị ghi đè khi người dùng đang chỉnh (`configEditSeq`, `canApplyServerConfig`).
- **Structural Changes:**
  1. `config.go`: thêm hằng `MinWeeklyQuotaThreshold = 0.001`, dùng trong `EffectiveWeeklyThreshold` và `normalizeConfig` thay `0.01`.
  2. `server.go`: kẹp `weekly_quota_threshold < switcher.MinWeeklyQuotaThreshold` về `MinWeeklyQuotaThreshold`.
  3. `index.html`:
     - Thêm `<select id="cfgPoolMode">` (`auto` / `gemini` / `claude` / `both`) trong `cfg-param-bar`, đồng bộ từ `sw.config.quota_pool_mode`, gửi `quota_pool_mode: poolModeVal` trong payload, đưa vào danh sách control đang chỉnh.
     - `#cfgWeeklyThresholdPct` `min="0.1" step="0.1"`; `clampWeeklyThresholdInput` / `setWeeklyThresholdPreset` kẹp `0.1`; `stepWeeklyThreshold` dùng bước `0.1` khi `≤ 1%`; payload kẹp `Math.max(0.001, ...)`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:** Trước: Tuần tối thiểu `1%`, không chọn được nhánh model xoay. Sau: Tuần tối thiểu `0.1%`, chọn được `Tự động / Gemini / Claude·GPT / Cả hai`.
- **Rollback Plan:** `git revert` commit SDD 073, build lại và gọi `/api/daemon/restart`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`
- **Test:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./...`
- **Lint:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`

## Risks & Mitigations
- **Ngưỡng Tuần quá thấp làm đổi tài khoản trễ:** Người dùng chủ động chọn; Last-Mile Drain dùng `min(wkBase, ...)` nên không bao giờ vượt ngưỡng cấu hình.
- **Ép `claude` trên tài khoản FREE/TRIAL không có Claude:** `isBelowPoolWindowThresholds` với `cwk = 0` sẽ loại các tài khoản đó khỏi ứng viên — đúng kỳ vọng.
