# Implementation Plan: Dual-Stream Exhaustion-Aware Buttons and Auto-Split Isolation

## Existing Codebase Reuse
- **`booster/internal/switcher/split_pool.go`**:
  - Bổ sung `pickBestValidSplitClaudeTarget(ctx, cfg, excludeEmail, reqModelID)` dùng chung cho failover, sơ tán, auto-split và dual smart-pick.
  - Bổ sung `reconcileSplitClaudeSlotAfterAutoPrimarySwitch(ctx, fromEmail, toEmail)`: gọi khi primary IDE tự động đổi `fromEmail -> toEmail` ở chế độ `PoolModeSplit` (từ `executePreparedSwitchLockedWithOptions` khi `mode == "auto"` và `handleProxyStepFailover`):
    - Nếu `PoolClaude` đã có tài khoản riêng hợp lệ: giữ nguyên (hoặc xóa override dư thừa nếu trùng `toEmail`).
    - Nếu `PoolClaude` chưa tách (đang đi chung `fromEmail`): nếu `fromEmail` vẫn hợp lệ cho Claude và (`toEmail` không hợp lệ cho Claude hoặc có `claudeRecent`) → neo `fromEmail` vào `PoolClaude`; ngược lại nếu cả `fromEmail` lẫn `toEmail` đều không hợp lệ cho Claude ("đều hết cùng lúc" và `toEmail` chỉ có Gemini) → gán ngay `PoolClaude` sang `pickBestValidSplitClaudeTarget`.
  - Bổ sung `ProactiveRotateSplitClaudeSlotIfNeeded(ctx)`: gọi trong `WatchLoop` (`engine.go`) khi `cfg.QuotaPoolMode == PoolModeSplit && cfg.AutoSwitchEnabled`, kiểm tra nếu có `claudeRecent` (hoặc `PoolClaude` đã tách sẵn) mà tài khoản đang giữ luồng Claude bị `claudeSlotCandidateInvalidReason != ""` thì xoay ngay `PoolClaude` sang tài khoản Claude tốt nhất.
  - Hỗ trợ `opts.Pool == PoolModeBoth` trong `SwitchManualWithOptions`:
    - Khi `targetEmail == ""` ở chế độ `split`: ưu tiên tìm ứng viên `Eligible` theo `PoolModeBoth` (còn khỏe cả 2 nhánh trên cùng 1 tài khoản); nếu không có tài khoản đơn lẻ nào thỏa cả 2, chọn ứng viên số 1 của `PoolModeGemini` cho primary IDE rồi gán ứng viên số 1 của `PoolModeClaude` vào `PoolClaude`.
  - Trong `SwitchClaudePoolManual`: chặn gán thủ công vào tài khoản đã xác thực quota có `ClaudeWeeklyFraction <= 0 || ClaudeFiveHourFraction <= 0`.
- **`booster/internal/switcher/engine.go`**:
  - Kết nối `reconcileSplitClaudeSlotAfterAutoPrimarySwitch` ở cuối `executePreparedSwitchLockedWithOptions` (nhánh `mode == "auto"`, gồm cả `executePerStepProxySwitchLocked`) và `handleProxyStepFailover`.
  - Gọi `ProactiveRotateSplitClaudeSlotIfNeeded(ctx)` trong `WatchLoop` khi `cfg.QuotaPoolMode == PoolModeSplit && cfg.AutoSwitchEnabled`.
- **`booster/internal/server/ui/index.html`**:
  - Tính toán trạng thái hạn mức độc lập từng nhánh cho mỗi dòng: `gemZero`, `gemLow`, `gemReady`, `clSupported`, `clZero`, `clLow`, `clReady`.
  - Render 2 nút `.btn-slot` phản ánh đúng 5 trạng thái (`Đang dùng`, `Đang dùng ⚠️`, `Chuyển`, `≤Ngưỡng`, `Hết / Ko Claude`) + nút gộp `⚡ Cả 2` khi `!isGemStreamRow && !isClStreamRow && gemReady && clReady`.
  - Nút `#btnSmartSwitch` trên thẻ đầu trang ở chế độ `split` gọi `switchAccount('', this, 'both')` (`⚡ Đổi cả 2`), bên cạnh `⚡ Đổi Gem` và `⚡ Đổi Claude` trên từng hộp luồng.
  - Render cột `Trạng thái` ở chế độ `split` phân biệt rõ: `✦+◆ Đang chạy cả 2`, `✦ Đang chạy Gem`, `◆ Đang chạy Claude`, `✓ Sẵn sàng cả 2`, `✦ Chỉ còn Gem`, `◆ Chỉ còn Claude`, và cảnh báo chạm ngưỡng khi cả 2 đều hết.

## Verification Plan
- Viết RED tests trước trong `booster/internal/switcher/split_mode_manual_test.go` và `booster/internal/server/server_test.go` phủ đủ AC-1..AC-4.
- Chạy kiểm thử Go + Chromium headless viewport `1120x820` + `sdd_helper.py audit --run-verify`, build và hot-reload daemon.
