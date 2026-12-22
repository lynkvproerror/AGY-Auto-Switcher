# Plan: Fix Universal Timer Priming Including Free and Standby Tiers

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Go 1.24+ standard library (`context`, `encoding/json`, `net/http`, `sort`, `strings`, `time`) — 0 thư viện ngoài mới.
- **Existing Modules / Helpers:**
  - `booster/internal/switcher/primer.go`: Tái sử dụng `PrimeReport`, `QuotaStore.PrimeAccountPool`, `QuotaStore.discoverLightestPoolModels`, `Engine.TriggerAutoPrimeAsync`, `Engine.PrimeUntouchedTimers`, `defaultPrimeStepDelay`, `autoPrimeFailCooldown`.
  - `booster/internal/switcher/sorter.go` & `quota.go`: Tái sử dụng `IsFreeWeeklyOnlyGemini`, `CanonicalModelAliases`, `QuotaStore.FetchAccountQuotaNoSave`, `QuotaStore.SaveToDisk`, `NormalizeActiveResetTime`.
  - `booster/internal/server/server.go`: Tái sử dụng `/api/switcher/prime-timers` và `/api/switcher/refresh-quota` (giữ nguyên giao diện `index.html` tinh gọn không thêm lại nút `#btnPrimeTimers` đã được kiểm thử loại bỏ trong `server_test.go`).

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Tuyệt đối không gửi trường `enabledCreditTypes` trong payload `:generateContent` của `PrimeAccountPool`, đảm bảo `0` AI Credits bị tiêu thụ ở cấp giao thức.
  - Tuyệt đối không mồi tài khoản có `status="off"`, `IsForbidden == true`, hoặc `TosBlocked == true`.
  - Tuyệt đối không mồi lại tài khoản đã có mốc `WeeklyReset` / `FiveHourReset` hợp lệ hoặc đã hao hụt hạn mức (`< 0.999`).
  - Giữ nguyên toàn bộ kiểm thử giao diện Control Center (`server_test.go` kiểm tra không có `#btnPrimeTimers` / `#storesBar`).
- **Structural Changes:**
  1. **`booster/internal/switcher/primer.go`:**
     - Thay `isPaidEligibleForPrime(q)` cho Pass 1 bằng `isEligibleForWeeklyPrime(q AccountQuota) bool` (`!q.IsForbidden && !q.TosBlocked`) và bỏ ràng buộc `!cfg.IsTierEnabled(q.Tier)` khỏi **Pass 1 (Weekly Anchor)** để mọi tài khoản `status="on"` hợp lệ (bao gồm `FREE`, `PRO_TRIAL`, `PRO`, `ULTRA`, bất kể nút gạt luân chuyển đang bật hay tắt) đều được neo đồng hồ chu kỳ 7 ngày (`needGemWk` và `needClWk` khi `q.HasClaudeQuota`).
     - Trong `needGemWk`: đối với tài khoản `FREE` tuần đơn (`IsFreeWeeklyOnlyGemini`), kiểm tra `q.WeeklyReset == "" && q.WeeklyFraction >= 0.999`; đối với tài khoản có bình 5h riêng, giữ `q.WeeklyReset == "" && q.WeeklyFraction >= 0.999 && q.FiveHourFraction >= 0.999`.
     - Trong **Pass 2 (5h Standby Pre-Warm)**: giữ ràng buộc `cand.Eligible && cfg.IsTierEnabled(q.Tier)` và loại trừ tài khoản không có bình 5h riêng (`!IsFreeWeeklyOnlyGemini(q.Tier, q.WeeklyFraction, q.FiveHourFraction, q.FiveHourReset)` và `!strings.EqualFold(strings.TrimSpace(q.Tier), "FREE")` khi không có bình 5h tách biệt), chỉ mồi tối đa `cfg.PreWarm5hCount` ứng viên dự phòng đầu bảng cho nhánh Gemini (khi `effPool` là Gemini/Both) và nhánh Claude·GPT (khi `q.HasClaudeQuota`, giúp sẵn sàng cả đồng hồ 5h Claude trên top `PreWarm5hCount` ứng viên trả phí ngay trước khi đổi model hoặc khi `effPool` là Claude/Both). Wait — kiểm tra kỹ `primer_test.go:364`!
       *Lưu ý quan trọng từ `primer_test.go:140-143, 359-366`:* Trong `TestPrimeUntouchedTimers_WeeklyAndStandby5hAndTierProtection`, `standby1@example.com` có `clWk: 0.90, cl5h: 1.0, clWkRst: anchoredWk, cl5hRst: ""` trong khi `ActiveModelPool: "gemini"` và `QuotaPoolMode: "auto"` (`effPool == "gemini"`), và bài test kỳ vọng `PrimedClaude == 2` (`active` + `fresh_pro`, **không** mồi `cl5h` của `standby1` khi `effPool == "gemini"`)! Vì vậy trong Pass 2, giữ nguyên điều kiện theo `effPool` (`effPool == PoolModeGemini || effPool == PoolModeBoth` cho Gemini 5h, và `effPool == PoolModeClaude || effPool == PoolModeBoth` cho Claude 5h) để 100% nhất quán với thiết kế tiết kiệm bình 5h theo nhánh đang hoạt động!
     - Cập nhật `defaultGeminiPrimeModels` bổ sung `"gemini-helium-low"` ngay sau `"gemini-4-hydrogen-low"` (`["gemini-4-hydrogen-low", "gemini-helium-low", "gemini-4-neon-low", "gemini-4-carbon-low"]`).
     - Trong `PrimeAccountPool`: chỉ dừng sớm trên lỗi xác thực toàn tài khoản (`code == http.StatusUnauthorized` sau khi đã thử refresh token); mọi mã lỗi cấp model/nhánh khác (`400`, `403`, `404`, `422`, `429`, `5xx`) đều ghi nhận `lastErr` và tiếp tục thử model ứng viên kế tiếp + rơi xuống `discoverLightestPoolModels`.
     - Trong `discoverLightestPoolModels`: giải mã chi tiết từng mục trong `models` (`displayName`, `model`, `disabled`), bỏ qua mọi model có `disabled == true` hoặc hậu tố `-disabled`, và nhận diện họ Gemini / Claude dựa trên hợp của khóa `id`, `displayName`, `model` và `CanonicalModelAliases(id)` (ưu tiên bản `-low` / `(Low)`, loại trừ `flash`, `tab_`, `image`, `sonar`, `banana`).
     - Bổ sung hàm ` RecommendedPrimeTimeout() time.Duration` trên `Engine` (tính `max(3*time.Minute, time.Duration(accountCount)*6*time.Second + 45*time.Second)`, trần an toàn `12*time.Minute`) và dùng thống nhất trong `TriggerAutoPrimeAsync` cũng như `/api/switcher/prime-timers` & `/api/switcher/refresh-quota`.
  2. **`booster/internal/server/server.go`:**
     - Trong `/api/switcher/prime-timers`: dùng `s.switcherEngine.RecommendedPrimeTimeout()` thay cho `90*time.Second` cố định.
     - Trong `/api/switcher/refresh-quota` khi `email == ""` (nút `🔄 Làm mới` toàn cục trên UI): dùng timeout động cho cả `RefreshQuotas` và gọi `PrimeUntouchedTimers(pCtx, true)` (hoặc `TriggerAutoPrimeAsync` khi auto bật, và vẫn mồi bù khi bấm làm mới toàn cục) để người dùng bấm `🔄 Làm mới` là kích hoạt luôn bộ đếm thời gian cho mọi tài khoản đang thiếu tích giờ.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - Trước khi sửa: `21/48` tài khoản đang `"on"` (toàn bộ `21` tài khoản `FREE` còn `100%`) bị trống `weekly_reset == ""`, và mọi tài khoản thuộc gói đang tạm tắt luân chuyển bị bỏ qua không tích giờ 7 ngày; timeout cứng `90s` chỉ đủ cho ~25 tài khoản tuần tự.
  - Sau khi sửa: `48/48` tài khoản đang `"on"` (cả `21` `PRO` và `27` `FREE`) đều có mốc `weekly_reset` chu kỳ 7 ngày hoạt động trên bảng điều khiển; riêng `1` tài khoản `"off"` được giữ nguyên không chạm tới.
- **Rollback Plan:** Khôi phục `primer.go` và `server.go` qua Git, biên dịch lại `AGY-OAuth-Booster.exe` và gọi `/api/daemon/restart`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`
- **Test:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./...`
- **Lint:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`

## Risks & Mitigations
- **Rủi ro chạm nhầm bình 5h trên tài khoản FREE hoặc gói đang tắt luân chuyển:** Tài khoản `FREE` trên Cloud Code chỉ có duy nhất bucket `gemini-weekly` (không có bình 5h); với các gói trả phí đang tắt nút gạt luân chuyển (`!cfg.IsTierEnabled`), chỉ chạy Pass 1 khi cả bình Tuần lẫn bình 5h đều nguyên `100%` chưa neo (`WeeklyReset == ""`), tuyệt đối không chạy Pass 2 (`PreWarm5h`) trên gói đang tắt luân chuyển.
- **Rủi ro gửi nhầm vào model `-disabled` trên gói FREE / PRO_TRIAL:** `discoverLightestPoolModels` kiểm tra cả `meta.Disabled == true` lẫn hậu tố `-disabled`, và `defaultGeminiPrimeModels` đặt `gemini-4-hydrogen-low` + `gemini-helium-low` (mở trên mọi gói kể cả FREE & PRO_TRIAL) lên đầu danh sách.
