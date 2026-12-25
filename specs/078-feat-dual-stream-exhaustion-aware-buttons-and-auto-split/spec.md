# Spec: Dual-Stream Exhaustion-Aware Buttons and Auto-Split Isolation
- **Status:** `completed`
- **Profile:** `ui`
- **Created:** `2026-12-25`

## Objective (What & Why)
- **What:** Tối ưu hóa toàn diện cụm nút **Đang dùng / Chuyển**, huy hiệu **Trạng thái** và cơ chế tự tách luồng ở chế độ sử dụng đồng thời Gemini & Claude (**🔀 Tách riêng song song**) cho cả 2 tình huống hạn mức trên cùng một tài khoản:
  1. **Không hết cùng lúc trên một tài khoản** (hết Gemini nhưng còn Claude, hoặc hết Claude nhưng còn Gemini):
     - **Giao diện bảng tài khoản:** Tách 2 nút cố định theo từng nhánh (`[Slot Gemini]` + `[Slot Claude]`), phản ánh độc lập trạng thái hạn mức của từng nhánh trên chính tài khoản đó:
       - Nhánh đang chạy khỏe (`> ngưỡng`): `✦ Gem: Đang dùng` / `◆ Claude: Đang dùng`.
       - Nhánh đang chạy nhưng đã chạm ngưỡng/hết: `✦ Gem: Đang dùng ⚠️` / `◆ Claude: Đang dùng ⚠️` (viền cam cảnh báo rõ nhánh nào trên tài khoản đang đứng đã cạn).
       - Nhánh chưa chạy & còn khỏe (`> ngưỡng`): `✦ Chuyển Gem` / `◆ Chuyển Claude`.
       - Nhánh chưa chạy & chạm ngưỡng (`0% < quota ≤ ngưỡng`): `✦ Gem ≤Ngưỡng` / `◆ Claude ≤Ngưỡng` (màu cam trầm phân biệt rõ với tài khoản khỏe).
       - Nhánh đã cạn sạch `0%`: `✦ Hết Gem` (`disabled`) / `◆ Hết Claude` (`disabled`); gói `FREE`/`TRIAL` không có Claude: `◆ Ko Claude` (`disabled`).
       - Cột **Trạng thái** trên dòng dự phòng chỉ rõ: `✓ Sẵn sàng cả 2`, `✦ Chỉ còn Gem` (khi Claude đã hết/không có), `◆ Chỉ còn Claude` (khi Gemini đã hết), hoặc cảnh báo chạm ngưỡng cả 2.
     - **Engine tự tách khi 1 nhánh hết trước trên tài khoản đang gánh cả 2:**
       - Nếu tài khoản `A` hết Gemini trước trong khi Claude vẫn `> ngưỡng`: luồng Gemini tự xoay sang `G`, đồng thời **neo giữ `A` vào slot Claude** (`PoolClaude = A`) khi `G` không đủ Claude hoặc đang có phiên Claude hoạt động, không bao giờ kéo luồng Claude rơi sang nick `FREE`/hết Claude.
       - Nếu tài khoản `A` hết Claude trước trong khi Gemini vẫn `> ngưỡng`: luồng Gemini đứng yên trên `A`, còn slot Claude chủ động tách sang tài khoản Claude tốt nhất `C`.
  2. **Đều hết cùng lúc trên một tài khoản** (cả Gemini lẫn Claude đều chạm ngưỡng / `0%`):
     - **Giao diện bảng tài khoản:** Cả 2 nút trên dòng đều chuyển sang trạng thái khóa/cảnh báo (`✦ Hết Gem` + `◆ Hết Claude` hoặc `≤Ngưỡng`), ẩn nút gộp `⚡ Cả 2`; chỉ những tài khoản dự phòng **còn khỏe đồng thời cả 2 nhánh** mới hiện thêm nút gộp nhanh `⚡ Cả 2` (`pool="both"`).
     - **Engine & Nút `⚡ Đổi cả 2`:** Khi tài khoản `A` hết đồng thời cả 2 nhánh (hoặc người dùng bấm `⚡ Đổi cả 2`), nếu có tài khoản `X` khỏe cả 2 thì gộp cả 2 luồng về `X`; nếu trong kho không còn tài khoản đơn lẻ nào khỏe cả 2 cùng lúc (nhóm 1 chỉ còn Gemini, nhóm 2 chỉ còn Claude) thì tự động phân bổ luồng Gemini sang nick Gemini số 1 `G` **và** luồng Claude sang nick Claude số 1 `C` cùng lúc.
- **Why:** Trước bản này, 2 nút `✦ Dùng Gem` và `◆ Dùng Claude` trên bảng luôn sáng màu xanh/tím giống hệt nhau bất kể tài khoản đó đã hết sạch 1 bên hay hết sạch cả 2 bên; đồng thời khi 1 tài khoản đang gánh chung cả 2 luồng mà hết Gemini trước (hoặc hết cả 2 cùng lúc) và tài khoản Gemini kế tiếp là `FREE`/hết Claude, slot Claude chưa được neo/tách chủ động ngay tại thời điểm chuyển.
- **Target Users:** Người dùng chạy đồng thời Gemini và Claude·GPT trên Control Center với kho tài khoản hỗn hợp (`ULTRA`, `PRO`, `TRIAL`, `FREE`) có tốc độ cạn quota 2 nhánh khác nhau.

## Boundaries
- **Always do:** Giữ nguyên giao diện 1 nút (`⚡ Đang dùng` / `⚡ Chuyển`) cho các chế độ đơn tài khoản (`auto`, `gemini`, `claude`, `both`); tương thích 100% với bộ kiểm thử SDD 073–077 và kiểm thử viewport `1120x820` trên Chromium headless.
- **Ask first:** Thay đổi cấu trúc lưu trữ `switcher_config.json`.
- **Never do:** Cho phép bấm gán `SwitchClaudePoolManual` vào tài khoản đã cạn `0%` Claude đã xác thực quota, hoặc chạm vào tiến trình Antigravity IDE khi chỉ xoay slot Claude.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Per-Pool Quota-Aware Dual Buttons on Account Rows):** Given chế độ `split`, When bảng tài khoản render các dòng có trạng thái quota khác nhau, Then:
  - Dòng còn khỏe cả 2 nhánh hiển thị `✦ Chuyển Gem`, `◆ Chuyển Claude` và nút gộp `⚡ Cả 2` (+ trạng thái `✓ Sẵn sàng cả 2`).
  - Dòng hết `0%` Gemini nhưng còn Claude hiển thị `✦ Hết Gem` (`disabled`) + `◆ Chuyển Claude` (+ trạng thái `◆ Chỉ còn Claude`).
  - Dòng còn Gemini nhưng hết `0%` Claude hiển thị `✦ Chuyển Gem` + `◆ Hết Claude` (`disabled`) (+ trạng thái `✦ Chỉ còn Gem`); dòng `FREE`/`TRIAL` không có Claude hiển thị `◆ Ko Claude` (`disabled`).
  - Dòng hết `0%` cả Gemini lẫn Claude hiển thị cả `✦ Hết Gem` (`disabled`) lẫn `◆ Hết Claude` (`disabled`) và không hiện `⚡ Cả 2`.
  - Dòng đang chạy luồng nào hiển thị rõ `✦ Gem: Đang dùng` / `◆ Claude: Đang dùng` (kèm cảnh báo `⚠️` nếu chính nhánh đang chạy trên dòng đó đã chạm ngưỡng/hết).
- **AC-2 (Asymmetric Exhaustion Auto-Split — One Pool Exhausted First):** Given chế độ `split` với tài khoản `A` đang gánh đồng thời cả Gemini lẫn Claude:
  - When `A` chạm ngưỡng/429 nhánh Gemini trước (nhưng Claude trên `A` vẫn `> ngưỡng`) và tài khoản Gemini kế tiếp `G` không đủ điều kiện Claude (hoặc đang có hoạt động Claude gần đây), Then luồng Gemini chuyển sang `G` còn slot Claude tự neo giữ lại `A` (`claude_target_email == A`).
  - When `A` chạm ngưỡng nhánh Claude trước (nhưng Gemini trên `A` vẫn `> ngưỡng`) và có hoạt động Claude, Then `ProactiveRotateSplitClaudeSlotIfNeeded` xoay riêng slot Claude sang tài khoản Claude tốt nhất `C` mà không đổi tài khoản chính IDE `A`.
- **AC-3 (Simultaneous Dual Exhaustion & Dual Smart-Pick `pool="both"`):** Given chế độ `split` khi tài khoản `A` hết đồng thời cả Gemini lẫn Claude (hoặc gọi `POST /api/switcher/switch` với `{"email":"","pool":"both"}`), When không còn tài khoản đơn lẻ nào đủ cả 2 nhánh nhưng có `G` còn Gemini và `C` còn Claude, Then luồng Gemini chuyển sang `G` **và** slot Claude đồng thời được gán sang `C` (`active_email == G`, `claude_target_email == C`); nếu có tài khoản `X` đủ cả 2 nhánh thì cả 2 luồng cùng hội tụ về `X`.
- **AC-4 (Guard 0% Claude Manual Assignment):** Given `SwitchClaudePoolManual`, When người dùng gọi chuyển riêng luồng Claude vào tài khoản đã xác thực quota có `Claude <= 0%`, Then trả lỗi từ chối rõ ràng và giữ nguyên slot Claude hiện tại.

## Clarifications & Open Questions
- [x] Clarified: Ở viewport hẹp (`<= 1180px`), CSS co gọn padding/font của `.btn-slot` để 2 nút luồng + nút gộp `⚡ Cả 2` không gây tràn ngang bảng.
