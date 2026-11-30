# Implementation Plan: Hiển thị Thời gian Đếm ngược Reset Hạn mức Model (Gemini & Claude · GPT)

## 1. Kiến trúc & Tái sử dụng tài sản sẵn có
- **`booster/internal/switcher/quota.go` (`NormalizeActiveResetTime`):**
  - Tái sử dụng 4 trường sẵn có trên `AccountQuota` và `Candidate` (`WeeklyReset`, `FiveHourReset`, `ClaudeWeeklyReset`, `ClaudeFiveHourReset`).
  - Bổ sung hàm `NormalizeActiveResetTime(rst string, frac float64, window string, refTime time.Time, hasUsedSignal bool) string` áp dụng cho cả `FetchAccountQuotaNoSave` (dựa trên `now` + cờ `b.Description != "" || b.IsExhausted`) và `HydrateFromDisk` (dựa trên `item.LastUpdated`):
    - Giữ nguyên chuẩn RFC3339 UTC khi `frac < 0.9995 || hasUsedSignal`.
    - Khi `frac >= 0.9995 && !hasUsedSignal`: loại bỏ mốc đã qua (`!t.After(refTime)`), loại bỏ mốc trượt mặc định `now + 5h` (`>= 4h55m` cho cửa sổ `"5h"`) và `now + 7d` (`>= 167h55m` cho cửa sổ `"weekly"`), nhưng **giữ nguyên** chu kỳ tuần thực tế đang mở (`< 167h55m`, ví dụ `3p-weekly` còn `1d 12h`).
- **`booster/internal/switcher/engine.go` (`RefreshExpiredResetBuckets`):**
  - Bổ sung `resetRefreshMu sync.Mutex` và `lastResetRefresh map[string]time.Time` vào `Engine`.
  - Bổ sung `RefreshExpiredResetBuckets(ctx context.Context) int`: quét các tài khoản đang bật (`status != "off"`) có bất kỳ mốc reset đang mở nào đã vượt quá `now - 2s`, áp dụng cooldown `45s`/email và gọi `RefreshQuotas(qCtx, email)` để tự động kéo quota mới về `100%` + cập nhật thứ hạng ngay cả khi không mở trình duyệt.
  - Gắn gọi định kỳ mỗi `5s` bên trong vòng lặp `Engine.Run(ctx)`.
- **`booster/internal/server/ui/index.html`:**
  - Mở rộng nhẹ `.wrap` (`max-width: 1260px`) và `.qbar-wrap` (`width: 168px; min-width: 158px`), bổ sung style `.qbar-row`, `.q-rst`, `.q-rst-idle`, `.q-rst-soon`.
  - Nâng cấp `renderDualQuotaBar(wkFrac, fhFrac, wkReset, fhReset, email)` tách 2 khối dòng:
    - Dòng 1: `Tuần: X%` bên trái, `<span class="q-rst" data-reset-iso="...">↻ ...</span>` (hoặc `—`) bên phải + thanh tiến độ `Tuần` bên dưới + `title` hiển thị giờ địa phương chính xác (`dd/MM/yyyy HH:mm:ss`).
    - Dòng 2: `5h: Y%` bên trái, `<span class="q-rst" data-reset-iso="...">↻ ...</span>` (hoặc `—`) bên phải + thanh tiến độ `5h` bên dưới + `title` hiển thị giờ địa phương chính xác.
  - Bổ sung `setInterval(tickQuotaCountdowns, 1000)` cập nhật trực tiếp các phần tử `.q-rst[data-reset-iso]` mỗi giây mà không render lại bảng; khi chạm `<= 0` quá `1.5s`, tự động gọi làm mới ngầm cho riêng email đó (cooldown `45s`/email) và cập nhật lại giao diện.

## 2. Danh sách File tác động (`<= 5` files)
1. `booster/internal/switcher/quota.go`
2. `booster/internal/switcher/engine.go`
3. `booster/internal/server/ui/index.html`
4. `booster/internal/switcher/switcher_test.go`

## 3. Chiến lược Kiểm chứng
- TDD `RED -> GREEN` trong `booster/internal/switcher/switcher_test.go`.
- `go test -count=1 ./...` pass 100% và `sdd_helper.py audit` đạt `6/6` cho `021-quota-reset-countdown-ui`.
- Build & hot-swap `AGY-OAuth-Booster.exe`, kiểm tra trực tiếp `/api/status` và giao diện thực tế tại `http://127.0.0.1:18990/`.
