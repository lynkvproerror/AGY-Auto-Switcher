# Spec: Split-Pool Parallel Routing and Aggregate Quota Totals
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-25`

## Objective (What & Why)
- **What:** (1) Thêm chế độ **Model xoay = 🔀 Tách riêng song song** (`quota_pool_mode = "split"`): proxy giữ **2 tài khoản đích độc lập** — mọi request sinh nội dung của model Claude·GPT đi qua *khe Claude* riêng, còn request Gemini và mọi lưu lượng khác (`:loadCodeAssist`, `:fetchAvailableModels`, quota) vẫn đi qua *khe chính* gắn với tài khoản IDE. Mỗi khe tự xoay theo hạn mức và ngưỡng của đúng nhánh model, không kéo khe còn lại đổi theo. (2) Hiển thị **% tổng quota Tuần / 5h** của toàn kho (Gemini và Claude·GPT) trên Control Center.
- **Why:** Hiện proxy chỉ có 1 tài khoản đích dùng chung; khi chạy song song chat Gemini và chat Claude, mỗi lần một nhánh cạn hạn mức sẽ kéo toàn bộ sang tài khoản khác, gây đổi qua đổi lại (ping-pong) và đốt hạn mức không đều. Người dùng cũng chưa thấy được tổng hạn mức còn lại của cả kho.
- **Target Users:** Người dùng chạy nhiều chat agent song song với model khác họ (Gemini + Claude) trên cùng IDE Antigravity.

## Boundaries
- **Always do:** Giữ nguyên 100% hành vi các chế độ `auto` / `gemini` / `claude` / `both` (khe Claude chỉ hoạt động khi `split`); không đổi tài khoản IDE (WinCred / pinned / UI-sync) khi khe Claude xoay; chạy toàn bộ kiểm thử; không khởi động lại `Antigravity.exe`.
- **Ask first:** Đổi định dạng `switcher_config.json` ngoài giá trị mới `"split"`.
- **Never do:** Định tuyến `:loadCodeAssist` / `:fetchAvailableModels` / quota qua khe Claude; ghi đè quota tài khoản về `0` chỉ vì chạm ngưỡng cấu hình.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Dual-Slot Proxy Routing):** Given proxy bật `SplitPoolRouting` và có khe chính = tài khoản A, khe Claude = tài khoản B, When request `:streamGenerateContent` với model Claude và một request với model Gemini đi qua, Then request Claude dùng token của B, request Gemini dùng token của A; khi request Claude bị từ chối (429 / pre-gen) thì chỉ khe Claude đổi sang tài khoản dự phòng qua `FailoverPoolAccount`, khe chính giữ nguyên A; khi tắt `SplitPoolRouting` thì khe Claude bị xóa và mọi request quay về khe chính như cũ.
- **AC-2 (Lazy Claude Slot Seeding):** Given chế độ split nhưng khe Claude còn trống, When request Claude đầu tiên đến, Then proxy dùng tạm khe chính; nếu khe chính không đạt điều kiện cho Claude (validate thất bại) thì proxy gọi `FailoverPoolAccount` và lưu kết quả vào khe Claude mà không đổi khe chính.
- **AC-3 (Engine Split Mode Without Identity Side Effects):** Given `QuotaPoolMode = "split"`, When khe Claude cần đổi do tài khoản dưới ngưỡng Claude (`Tuần ≤` / `5h ≤`) hoặc không có hạn mức Claude (FREE), Then engine chọn ứng viên xếp hạng theo nhánh Claude, ghi timeline `PROXY_POOL_SWITCH`, và **không** thay đổi `proxyActiveEmail`, `pinnedEmail`, `pendingWinCredCommit`; `ResolveEffectivePool("split", *)` trả về `gemini` cho khe chính; `normalizePoolMode("split") == "split"`.
- **AC-4 (Aggregate Quota Totals):** Given danh sách tài khoản, When gọi `ComputePoolTotals`, Then chỉ tính tài khoản `status="on"` không bị chặn; Gemini Tuần tính trên mọi tài khoản đó, Gemini 5h bỏ qua tài khoản FREE chỉ có chu kỳ Tuần, Claude·GPT chỉ tính tài khoản có `has_claude_quota`; trả về số tài khoản, % trung bình còn lại và số "tài khoản quy đổi" (tổng fraction), làm tròn 0.1; `/api/status` trả về `switcher.pool_totals`.
- **AC-5 (Control Center UI):** Given Control Center, Then ô **Model xoay** có thêm lựa chọn `split`, có thanh `id="poolTotalsBar"` hiển thị tổng % Tuần / 5h của Gemini và Claude·GPT, và khi chế độ split có khe Claude riêng thì hiển thị `id="splitClaudeTargetLabel"` cho biết tài khoản đang chạy nhánh Claude·GPT.

## Clarifications & Open Questions
- [x] Clarified: "% tổng quota tuần, giờ" được hiểu là tổng hạn mức còn lại của toàn kho theo từng nhánh model, hiển thị dạng % trung bình kèm số tài khoản quy đổi (ví dụ `Tuần 34.2% ≈ 16.4/48 tk`). Khe Claude dùng ngưỡng chung `Tuần ≤` / `Giờ (5h) ≤` hiện có.
