# Implementation Plan: Reset Audit, Uniform xx.x% Formatting, FREE Weekly-Only Lock, and PLUS Tier

## Existing Codebase Reuse
- **`booster/internal/switcher/config.go`**:
  - Thêm `TierGroupPlus = "PLUS"`, `MinFiveHourQuotaThreshold = 0.001`.
  - `CanonicalTierGroup`: map `"PLUS"`, `"AI_PLUS"`, `"GOOGLE_AI_PLUS"` -> `TierGroupPlus`.
  - Thêm `AllowPlus bool` (`json:"allow_plus"`) + `PlusConfigured bool` (`json:"plus_configured,omitempty"`) vào `Config` để khi đọc file `switcher_config.json` cũ chưa từng có `allow_plus` (kể cả khi `tiers_configured: true`), hệ thống tự bật `AllowPlus = true` và đánh dấu `PlusConfigured = true` mà không làm mất cấu hình 4 gói cũ; khi người dùng tắt toàn bộ 5 gói vẫn giữ `all-false` bền vững trên đĩa.
  - `EffectiveFiveHourThreshold` & `normalizeConfig`: hạ sàn từ `0.02` xuống `MinFiveHourQuotaThreshold` (`0.001` = `0.1%`), giữ mặc định `0.20` khi `<= 0` trong `EffectiveFiveHourThreshold` (và cho phép `0.001..0.95` khi set).
- **`booster/internal/switcher/quota.go` & `sorter.go` & `engine.go`**:
  - `normalizeTierName`: tách nhánh `strings.Contains(comb, "PLUS")` trả về `"PLUS"` trước nhánh `"FREE" / "STARTER"`.
  - `ClassifyLivePaidTier` / `classifyExplicitPaidIneligibleTier`: trả về `"PLUS"` khi gặp `"PLUS"` để nhận diện đúng gói Plus trả phí nhẹ, đồng thời cập nhật `effectiveTierRank`: `ULTRA(5 khi preferUltra, 4 khi tắt) > PRO(4) > PLUS(3) > TRIAL(2) > FREE(1)`.
  - `IsFreeWeeklyOnlyGemini(tier, wkFrac, fhFrac, fhReset)`: với `CanonicalTierGroup(tier) == TierGroupFree` và `strings.TrimSpace(fhReset) == ""`, **luôn trả về `true`** (bất kể `fhFrac` có lệch nhẹ do clamp hay không!); với `CanonicalTierGroup(tier) == TierGroupPlus` và `strings.TrimSpace(fhReset) == ""` cùng `|fhFrac - wkFrac| <= 1e-6`, cũng trả về `true` (vì `g1-plus-tier` Starter Quota cũng chỉ có `gemini-weekly` trừ khi Google cấp thêm `gemini-5h`).
  - Trong `UpdateFromLiveSummaryWithFallbackTier` (`quota.go`): nếu tài khoản đang là weekly-only (`IsFreeWeeklyOnlyGemini(cur.Tier, cur.WeeklyFraction, cur.FiveHourFraction, cur.FiveHourReset)`), mọi tín hiệu giảm từ `sum.GeminiFiveHourMinFraction` hoặc `sum.GeminiWeeklyMinFraction` đều clamp vào **cả** `cur.WeeklyFraction` **lẫn** `cur.FiveHourFraction` bằng nhau (vì `ClassifyQuotaResetWindow` phân loại chu kỳ tuần còn `< 5h15m` trước giờ reset thành `"5h"`!). Đây chính là nguyên nhân gốc rễ khiến nick `FREE` khi còn dưới 5 tiếng trước giờ reset tuần bị giảm riêng `FiveHourFraction` và bung thanh `Giờ (5h)` giả!
  - Trong `recordProxyStepFailure` (`engine.go`): khi nhận HTTP `429` trên tài khoản weekly-only (`IsFreeWeeklyOnlyGemini`), hạ đồng thời cả `WeeklyFraction = 0` và `FiveHourFraction = 0` thay vì chỉ hạ `FiveHourFraction = 0`.
- **`booster/internal/server/server.go`**:
  - Hỗ trợ `AllowPlus *bool` (`json:"allow_plus"`) trong `POST /api/switcher/config` và hạ sàn clamp `quota_threshold` xuống `switcher.MinFiveHourQuotaThreshold` (`0.001`).
- **`booster/internal/server/ui/index.html`**:
  - `formatQuotaPct(frac)`: luôn trả về `tenth.toFixed(1)` cho mọi `0 < tenth < 100` (`87` -> `'87.0'`, `5.2` -> `'5.2'`, `0.02%` -> `'0.1'`), chỉ `'0'` tại `<= 0` và `'100'` tại `>= 100`.
  - `#cfgThresholdPct`, `clampThresholdInput`, `stepThreshold`: hỗ trợ `min="0.1" step="0.1"` và bước mịn `0.1%` khi `≤ 1%` (giữ nguyên bước `±2%` khi `> 2%` để tương thích luồng bấm `+` từ `13 -> 15` hiện có, và cho phép gõ trực tiếp mọi số `xx.x%` như `12.5`, `0.5`).
  - `isFreeWeeklyOnlyGeminiJs(acc)`: khớp 100% với Go — `FREE` không có `five_hour_reset` luôn là `true`; `PLUS` không có `five_hour_reset` và `|fh - wk| <= 1e-6` cũng là `true`.
  - Thêm chip `#tileAllowPlus` (`◈ PLUS`), CSS `.tier-plus` & `.tt-plus`, đếm `#tierCntPlus`, ánh xạ `canonicalTierGroupJs` / `isTierAllowedInCfgJs` / `renderTierBadgeHtml` / `renderBrowserScanSection` / `saveSwitcherConfig`.

## Verification Plan
- Cập nhật & bổ sung kiểm thử RED trước trong `tier_toggle_test.go`, `tier_sync_test.go`, `weekly_hourly_quota_test.go`, `realtime_relock_test.go`, `server_test.go`.
- Chạy `go test -count=1 ./...` và `sdd_helper.py audit --run-verify`, build và hot-reload daemon.
