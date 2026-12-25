# Spec: Split-Stream Account Isolation on UI Changes
- **Status:** `completed`
- **Profile:** `ui`
- **Created:** `2026-12-25`

## Objective (What & Why)
- **What:** Sửa triệt để các tương tác thay đổi tài khoản trên giao diện Control Center khi ở chế độ **🔀 Tách riêng song song (Gem ∥ Claude)** đang có 2 tài khoản chạy riêng cho 2 luồng (`A` = luồng Gemini / IDE chính, `B` = luồng Claude·GPT qua proxy slot):
  1. **Tắt (`⏸️`) hoặc Xoá (`🗑️`) tài khoản luồng Claude (`B`):** sơ tán/xóa ngay slot Claude khỏi `B` (xoay sang ứng viên Claude tốt nhất tiếp theo, không đụng tài khoản chính IDE `A`) và loại bỏ tài khoản đã xoá khỏi `validateProxyTargetBeforeGeneration`.
  2. **Tắt nhóm gói (`AllowUltra` / `AllowPro` / `AllowTrial` / `AllowFree`) trên thanh cấu hình:** nếu tài khoản đang giữ slot Claude (`B`) thuộc gói vừa bị tắt, giải phóng/xoay ngay slot Claude sang gói còn bật và chặn ở bước `validateProxyPoolTarget` (`split_tier_disabled`) để không gửi thêm request vào gói đã tắt.
  3. **Chuyển tay (`⚡ Chuyển` / `⚡ Đổi ngay`) trên bảng tài khoản:**
     - Nếu tài khoản mới được chọn `C` **đủ điều kiện phục vụ Claude** (có quota Claude trên ngưỡng và gói được bật): reset slot Claude để đồng bộ sang `C` theo lựa chọn tay của người dùng.
     - Nếu người dùng chọn tay tài khoản `C` **không thể phục vụ Claude** (ví dụ nick `FREE` / `TRIAL` chỉ để chạy Gemini, hoặc nick đã chạm ngưỡng Claude) trong khi slot Claude đang chạy ổn định trên tài khoản `B` hợp lệ: **giữ nguyên slot Claude `B`**, tránh một bước lazy-seed + failover thừa và giữ hộp **◆ Luồng Claude·GPT** hiển thị ổn định trên UI không bị chớp về nick không có Claude.
     - Hỗ trợ chọn trực tiếp luồng đích (`pool="claude"` trên `POST /api/switcher/switch`) và trên giao diện Control Center khi ở chế độ `split`: hiển thị huy hiệu `◆ Đang chạy Claude` trên dòng `B`, kèm nút tách riêng cho phép chuyển riêng luồng Gemini hoặc luồng Claude sang bất kỳ tài khoản nào mà không bắt luồng kia đổi theo.
- **Why:** Trước bản sửa này: (a) bấm `⏸️ Tắt` hoặc `🗑️ Xoá` trên tài khoản `B` (luồng Claude) không xóa `claudeTarget` trong proxy nên UI vẫn khoanh vùng `▶ Luồng Claude·GPT` vào nick đã tắt/đã xóa cho tới khi có request mới, thậm chí nick đã xóa khỏi `Store` vẫn qua được `validateProxyTargetBeforeGeneration`; (b) tắt gói `PRO`/`ULTRA` chỉ sơ tán tài khoản chính `A` chứ không kiểm tra gói của slot Claude `B`; (c) bấm `⚡ Chuyển` sang nick `FREE` (chỉ có Gemini) lại reset mất slot Claude `B` đang chạy tốt; (d) dòng `B` trên bảng chỉ hiện `✓ Sẵn sàng` + nút `⚡ Chuyển` chung khiến người dùng không biết thao tác nào ảnh hưởng 1 luồng hay cả 2 luồng.
- **Target Users:** Người dùng Control Center chạy song song hai họ model Gemini và Claude·GPT trên hai tài khoản độc lập.

## Boundaries
- **Always do:** Tương thích ngược 100% với `POST /api/switcher/switch` (khi không truyền `pool` giữ nguyên hành vi đổi tài khoản chính IDE với bảo vệ slot Claude hợp lệ); giữ nguyên các bài kiểm thử SDD 073–076; chạy kiểm thử Go thực tế.
- **Ask first:** Thay đổi cơ chế xác thực của Antigravity IDE.
- **Never do:** Đụng vào `Antigravity.exe` / `language_server.exe` khi chỉ xoay riêng luồng Claude (`pool="claude"`).

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Disable or Delete Claude-Slot Account):** Given chế độ `split` với luồng Gemini = `A` và luồng Claude = `B` (`A != B`), When người dùng bấm `⏸️ Tắt` hoặc `🗑️ Xoá` tài khoản `B` trên giao diện, Then `A` giữ nguyên 100% trên IDE (0 gọi `HotSwapLS` / `WriteCredentials`), còn slot Claude `B` lập tức được giải phóng hoặc xoay sang tài khoản Claude hợp lệ tiếp theo (`proxy_stats.claude_target_email != B`), và tài khoản đã bị xoá khỏi `Store` bị từ chối ngay ở `validateProxyTargetBeforeGeneration` (`pre_gen_account_deleted`).
- **AC-2 (Tier Toggle Evicts Disabled-Tier Claude Slot):** Given chế độ `split` với slot Claude đang nằm trên tài khoản gói `PRO` (hoặc `ULTRA`), When người dùng tắt gói đó trên thanh cấu hình, Then `validateProxyPoolTarget` từ chối gói bị tắt (`split_tier_disabled`) và daemon lập tức giải phóng/xoay slot Claude khỏi tài khoản thuộc gói bị tắt mà không chạm vào tài khoản chính IDE nếu tài khoản chính thuộc gói vẫn bật.
- **AC-3 (Smart Claude-Slot Preservation on Manual Primary Switch):** Given chế độ `split` với luồng Claude đang chạy trên tài khoản hợp lệ `B`, When người dùng bấm `⚡ Chuyển` tài khoản chính sang `C`: (a) nếu `C` không đủ điều kiện Claude (ví dụ `FREE`, `TRIAL`, hoặc Claude dưới ngưỡng) thì slot Claude vẫn giữ nguyên `B` không bị chớp/reset; (b) nếu `C` đủ điều kiện Claude thì slot Claude đồng bộ sang `C`.
- **AC-4 (Per-Stream Manual Switch & UI Clarity in Split Mode):** Given chế độ `split` trên Control Center và API `POST /api/switcher/switch`, When gọi với `{"email":"D","pool":"claude"}` (hoặc bấm nút chuyển luồng Claude `◆ Claude` trên UI), Then chỉ slot Claude chuyển sang `D` trong 0ms mà không đổi tài khoản IDE chính `A`; đồng thời dòng đang gánh riêng luồng Claude hiển thị huy hiệu trạng thái `◆ Đang chạy Claude` và hộp `#poolModeHelp` giải thích rõ phạm vi ảnh hưởng khi đổi/tắt tài khoản trên giao diện.

## Clarifications & Open Questions
- [x] Clarified: `POST /api/switcher/switch` nhận trường tùy chọn `pool` (`""` | `"gemini"` | `"claude"`). Khi `pool="claude"` ở chế độ `split`, chỉ xoay slot Claude trên proxy (kiểm tra tài khoản tồn tại, đang BẬT, gói đang BẬT và có khả năng chạy Claude), không ghi WinCred hay HotSwap IDE. Khi `pool="gemini"` ở chế độ `split`, đổi tài khoản chính IDE và luôn giữ nguyên slot Claude hiện tại (nếu slot Claude đang dùng chung tài khoản IDE cũ `A` và `A` vẫn hợp lệ cho Claude thì neo giữ `A` làm slot Claude để luồng Claude không bị kéo theo!).
