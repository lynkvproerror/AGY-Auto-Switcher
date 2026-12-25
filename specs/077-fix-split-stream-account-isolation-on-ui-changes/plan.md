# Implementation Plan: Split-Stream Account Isolation on UI Changes

## Existing Codebase Reuse
- **`booster/internal/switcher/split_pool.go`**: Mở rộng logic quản lý slot Claude độc lập (`claudeSlotRejectReason`, `validateProxyPoolTarget`, `handleProxyPoolFailover`, `resetSplitClaudeSlot`). Thêm:
  - `SwitchClaudePoolManual(ctx, targetEmail)` để gán hoặc smart-pick riêng slot Claude (0ms atomic `SetPoolTarget(PoolClaude, target)`, ghi timeline `PROXY_POOL_MANUAL` + `SwitchEvent`, không gọi `WriteCredentials` / `HotSwapLS`).
  - `EvacuateSplitClaudeSlotIfInvalid(ctx, reason)` để kiểm tra tài khoản đang giữ `CurrentPoolTarget(PoolClaude)` mỗi khi có thao tác UI (`toggle-account off`, `accounts/delete`, cập nhật `switcher/config` tắt tier); nếu không còn hợp lệ (đã xoá khỏi Store, `status=off`, tier bị tắt, forbidden, hoặc không đủ quota Claude) thì tự xoay sang ứng viên Claude tốt nhất còn lại (hoặc xóa slot nếu không còn ứng viên tách riêng).
  - Điều chỉnh hành vi sau `SwitchManualWithOptions` ở chế độ `split`:
    - `opts.Pool == PoolModeGemini`: chỉ đổi tài khoản IDE chính; nếu trước khi đổi hai luồng đang dùng chung tài khoản `fromEmail` và `fromEmail` vẫn hợp lệ cho Claude thì neo `fromEmail` vào `PoolClaude` để luồng Claude không bị kéo theo; nếu `PoolClaude` đã có tài khoản riêng hợp lệ thì giữ nguyên.
    - `opts.Pool == ""` (mặc định / chuyển cả tài khoản): nếu tài khoản đích `ToEmail` hợp lệ cho Claude (`claudeAccountEligibleForSlot`) thì reset slot Claude để đi theo `ToEmail`; ngược lại nếu `ToEmail` không thể chạy Claude (ví dụ nick FREE/TRIAL) và slot Claude hiện tại (hoặc `fromEmail`) hợp lệ cho Claude thì giữ/neo lại tài khoản Claude hợp lệ để luồng Claude không bị chớp/mất.
- **`booster/internal/switcher/engine.go`**:
  - Mở rộng `ManualSwitchOptions` thêm `Pool string`.
  - Trong `validateProxyTargetBeforeGeneration`: khi `e.deps.Store != nil` và `GetAccountCredential(em)` trả lỗi không tìm thấy (`os.IsNotExist` / `err != nil`), trả về `("pre_gen_account_deleted", false)` thay vì bỏ qua.
  - Trong `RemoveAccountQuota(email)`: đồng thời dọn/sơ tán slot Claude nếu `email` đang giữ `PoolClaude`.
- **`booster/internal/server/server.go`**:
  - `POST /api/switcher/switch`: đọc thêm `pool` (`""` | `"gemini"` | `"claude"`). Khi `pool == "claude"`, gọi `s.switcherEngine.SwitchClaudePoolManual(ctx, target)` trả về ngay `SwitchResult` (không cần xếp hàng `WAITING_IDLE` vì swap trên proxy hoàn toàn không đụng `language_server.exe`); các giá trị khác truyền `Pool: req.Pool` vào `ManualSwitchOptions`.
  - `POST /api/switcher/toggle-account` (`status == "off"`), `POST /api/accounts/delete`, và `POST /api/switcher/config`: gọi `s.switcherEngine.EvacuateSplitClaudeSlotIfInvalid(ctx, ...)` để slot Claude phản ứng tức thì trên UI ngay cả khi chưa có request Claude mới.
- **`booster/internal/server/ui/index.html`**:
  - Cột trạng thái ở chế độ `split`: khi dòng không phải `is_active` nhưng là `isClStreamRow`, hiển thị huy hiệu `<span class="badge" style="background:rgba(167,139,250,0.18);color:#ddd6fe;border:1px solid rgba(167,139,250,0.5);">◆ Đang chạy Claude</span>` bên cạnh trạng thái quota.
  - Cột thao tác ở chế độ `split`: ngoài nút chuyển tài khoản chính (`✦ Gem` khi ở split để đổi riêng luồng Gemini/IDE mà không kéo Claude, hoặc `⚡ Chuyển`), bổ sung nút gọn `◆ Claude` (`switchAccount(email, this, 'claude')`) cho các dòng đủ khả năng chạy Claude đang chưa giữ luồng Claude, giúp đổi riêng từng luồng trực tiếp trên bảng.
  - Cập nhật `POOL_MODE_HELP.split` tóm tắt rõ ràng cơ chế cô lập 2 luồng khi thao tác trên giao diện (Tự xoay, Chuyển riêng `✦ Gem` / `◆ Claude`, Tắt/Xoá/Tắt gói).

## Verification Plan
- Unit & integration tests trong `booster/internal/switcher/split_mode_manual_test.go` và `booster/internal/server/server_test.go` phủ toàn bộ AC-1..AC-4.
- Chạy `go test -count=1 ./...` và `sdd_helper.py audit --run-verify`, sau đó hot-swap daemon và kiểm tra live DOM/API.
