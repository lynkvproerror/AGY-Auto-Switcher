# Spec: Reset Audit, Uniform xx.x% Formatting, FREE Weekly-Only Lock, and PLUS Tier
- **Status:** `completed`
- **Profile:** `ui`
- **Created:** `2026-12-25`

## Objective (What & Why)
- **What:**
  1. **Kiểm tra & khóa độ chính xác thời gian Reset Quota:** Giữ đồng bộ mốc RFC3339 UTC trực tiếp từ `retrieveUserQuotaSummary` + `RefreshExpiredResetBuckets` 5s/lần; bổ sung hiển thị cả đếm ngược lẫn giờ địa phương ngắn (`↻ 3h 26m · 11:50`) hoặc tooltip chi tiết và không bao giờ gán `FiveHourReset` giả cho gói `FREE` / `PLUS` không chia bình 5h.
  2. **Chuẩn hóa định dạng `%` Quota Giờ (5h) & Tuần thành `xx.x%` đồng nhất:**
     - `formatQuotaPct` luôn trả về 1 chữ số thập phân (`xx.x`, ví dụ `87.0%`, `25.0%`, `8.0%`, `0.1%`, chỉ giữ gọn `100%` và `0%`) thay vì cắt bỏ `.0` khi `>= 15%` khiến `% Giờ (5h)` tròn chẵn nhìn như bị làm tròn số nguyên.
     - Ô cấu hình ngưỡng **`⏱️ Giờ (5h) ≤`** (`#cfgThresholdPct`) nâng cấp bước chỉnh thập phân `0.1%` (giống ô `📅 Tuần ≤`, tối thiểu `0.1%`, bước `1%` khi `> 1%` và bước mịn `0.1%` khi `≤ 1%`, nhập tay bất kỳ dạng `xx.x%` như `12.5%`, `0.5%`).
  3. **Khóa cứng gói `FREE` (và `PLUS` không có bình 5h) chỉ theo Quota Tuần, không bao giờ nhảy sang `% Giờ (5h)`:**
     - Khắc phục triệt để lỗ hổng `UpdateFromLiveSummaryWithFallbackTier` và `recordProxyStepFailure` ghi đè riêng `FiveHourFraction` (làm `FiveHourFraction != WeeklyFraction` khiến `IsFreeWeeklyOnlyGemini` trượt về `false` và làm bảng/hộp luồng đột ngột hiện thêm thanh `Giờ (5h)` giả trên tài khoản `FREE`).
     - Khi tài khoản thuộc nhóm chỉ có bình Tuần (`FiveHourReset == ""` trên `FREE` / `PLUS` không có bình 5h riêng), mọi cập nhật live summary hoặc 429 đều đồng bộ `WeeklyFraction` và giữ `FiveHourFraction = WeeklyFraction`, `FiveHourReset = ""`; `IsFreeWeeklyOnlyGemini` / `isFreeWeeklyOnlyGeminiJs` luôn trả `true` cho mọi nick `FREE` (và `PLUS` không có `FiveHourReset`).
  4. **Bổ sung gói `PLUS` (`Google AI Plus` / `g1-plus-tier`) độc lập trên toàn hệ thống:**
     - Trước đây `normalizeTierName` gộp cứng `PLUS` thành `"FREE"`. Nay tách thành nhóm gói chính thức thứ 5 **`TierGroupPlus = "PLUS"`** (`allow_plus` mặc định `true`, thứ tự ưu tiên: `ULTRA → PRO → PLUS → TRIAL → FREE`).
     - Hiển thị chip bật/tắt **`◈ PLUS`** (`#tileAllowPlus`, `#cfgAllowPlus`, `#ttStatePlus`, `#tierCntPlus`) trên thanh **🎟️ Gói**, huy hiệu `◈ PLUS` riêng trên bảng tài khoản và bộ quét trình duyệt.
- **Why:** Giải quyết trực tiếp 4 vấn đề người dùng phản ánh: xác minh thời gian reset, bỏ làm tròn nguyên `%` quota giờ (đồng bộ `xx.x%` với `%` tuần), chặn triệt để lỗi nick `FREE` bị nhảy thanh `% Giờ (5h)` khi đang chạy, và bổ sung đầy đủ gói `PLUS`.
- **Target Users:** Người dùng Control Center quản lý kho tài khoản đa gói (`ULTRA`, `PRO`, `PLUS`, `TRIAL`, `FREE`).

## Boundaries
- **Always do:** Tương thích ngược 100% với `switcher_config.json` cũ (khi chưa có trường `allow_plus`, mặc định bật `AllowPlus = true`; chỉ tắt khi người dùng tắt rõ ràng); giữ nguyên kiểm thử viewport `1120x820`, `680x820` và `430x820`.
- **Ask first:** Thay đổi endpoint Cloud Code.
- **Never do:** Hiển thị thanh `Giờ (5h)` trên tài khoản `FREE` chỉ có chu kỳ Tuần.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Uniform `xx.x%` Quota Display & Decimal 5h Threshold):** Given Control Center, When `formatQuotaPct` định dạng giá trị trong `(0, 1)` (kể cả số tròn chục/tròn nguyên `>= 15%` như `0.87`, `0.25`, `0.50`), Then luôn trả về dạng `xx.x` (`"87.0"`, `"25.0"`, `"50.0"`, chỉ `"0"` tại `0` và `"100"` tại `1`); đồng thời `#cfgThresholdPct` và `Config.EffectiveFiveHourThreshold()` cho phép nhập & lưu ngưỡng `xx.x%` xuống tới `0.1%` (`MinFiveHourQuotaThreshold = 0.001`).
- **AC-2 (FREE Weekly-Only Lock — Zero Fake 5h Jump):** Given tài khoản `FREE` (`FiveHourReset == ""`), When `UpdateFromLiveSummary` nhận `HasGeminiFiveHourQuota=true` với phần trăm thấp hơn `WeeklyFraction` HOẶC nhận HTTP `429` (`recordProxyStepFailure`), Then `WeeklyFraction` và `FiveHourFraction` luôn được giữ đồng bộ bằng nhau với `FiveHourReset == ""`, `IsFreeWeeklyOnlyGemini` và `isFreeWeeklyOnlyGeminiJs` vẫn luôn là `true`, không bao giờ bung dòng `Giờ (5h)` trên UI.
- **AC-3 (First-Class `PLUS` Tier Support):** Given tài khoản Cloud Code trả về `g1-plus-tier` / `Google AI Plus`, When nạp và làm mới quota, Then `normalizeTierName` trả về `"PLUS"`, `CanonicalTierGroup("PLUS") == "PLUS"`, `Config` có `AllowPlus` (tương thích ngược JSON cũ = `true`, có thể tắt độc lập hoặc tắt toàn bộ 5 gói), thứ tự ưu tiên xếp hạng `ULTRA > PRO > PLUS > TRIAL > FREE`, và Control Center hiển thị chip `#tileAllowPlus` (`◈ PLUS`) + huy hiệu `.tier-plus`.
- **AC-4 (Reset Timestamp Audit & Clean Viewport Layout):** Given thời gian reset từ Cloud Code và kiểm thử headless Chromium, When render bảng và thanh `#tierAllowBar` ở cả `1120px`, `680px` và `430px`, Then thời gian reset đếm ngược chính xác không quá hạn treo, và 5 chip gói không bị tràn/cắt ngang.

## Clarifications & Open Questions
- [x] Clarified: `Google AI Plus` (`g1-plus-tier`) có thể có hoặc không có bình 5h/Claude tùy chính sách Google từng vùng; nếu Cloud Code chỉ trả `gemini-weekly` (`FiveHourReset == ""`, không có `gemini-5h`) thì tự động hiển thị chế độ chỉ Tuần giống `FREE`, còn nếu Cloud Code trả cả `gemini-5h` hoặc `Claude` thì tự mở đầy đủ thanh 5h/Claude tương ứng!
