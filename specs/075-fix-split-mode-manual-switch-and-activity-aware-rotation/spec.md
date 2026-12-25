# Spec: Split-Mode Manual Switch and Activity-Aware Rotation
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-25`

## Objective (What & Why)
- **What:** Sửa 4 điểm bất hợp lý của chế độ **🔀 Tách riêng song song** khi người dùng chọn tài khoản: (1) bấm **⚡ Chuyển** / **⚡ Đổi ngay** thì khe Claude·GPT cũng đi theo tài khoản được chọn; (2) chỉ tự xoay khe chính theo Gemini khi Gemini thực sự đang được dùng gần đây; (3) **Đổi ngay** xếp hạng theo nhánh đang chạy (Claude / Gemini / cả hai); (4) bảng tài khoản đánh giá đủ điều kiện theo cả hai nhánh và nhãn cảnh báo phản ánh đúng chế độ tách.
- **Why:** Hiện khe chính trong chế độ split luôn bị đánh giá theo Gemini. Khi Gemini cạn toàn kho (hoặc người dùng chỉ chạy Claude) thì: lựa chọn tay bị bộ tự động kéo đi, "Đổi ngay" báo không có tài khoản, bảng hiển thị toàn bộ "Chạm ngưỡng (Gemini)", và chat Claude không chạy trên tài khoản người dùng vừa chọn.
- **Target Users:** Người dùng chế độ split trên AGY Auto Switcher.

## Boundaries
- **Always do:** Giữ nguyên hành vi các chế độ `auto` / `gemini` / `claude` / `both`; lớp bảo vệ từng bước (pre-gen / failover theo model request) giữ nguyên; chạy toàn bộ kiểm thử.
- **Ask first:** Thay đổi định dạng cấu hình.
- **Never do:** Chặn failover khẩn cấp khi một request Gemini thật sự gặp tài khoản cạn Gemini; bỏ qua `quotaStalled` hoặc token bị thu hồi.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Manual Switch Resets Claude Slot):** Given chế độ split và khe Claude đang là tài khoản C, When người dùng chuyển tay (Chuyển hoặc Đổi ngay) thành công sang tài khoản X, Then khe Claude được xóa để request Claude kế tiếp dùng X (và chỉ tách lại nếu X không đạt điều kiện Claude).
- **AC-2 (Pool Activity Tracking & Gemini-Idle Trigger Suppression):** Given proxy chuyển các bước sinh nội dung, When có request Gemini / Claude đi qua, Then engine ghi nhận thời điểm theo nhánh (`RecentPoolActivity`); và `SplitPrimaryTriggerAllowed(mode, geminiRecent, quotaStalled)` chỉ trả `false` khi mode là `split`, không có hoạt động Gemini gần đây và không bị `quotaStalled` (mọi mode khác luôn `true`).
- **AC-3 (Activity-Aware Smart Pick):** Given chế độ split, Gemini cạn toàn kho và gần đây chỉ có request Claude, When bấm **Đổi ngay** (`SwitchManual` với email rỗng), Then hệ thống chọn tài khoản xếp hạng theo Claude (không báo "không tìm thấy tài khoản").
- **AC-4 (Split-Aware Account Table):** Given chế độ split, When gọi `Status()`, Then `effective_pool == "split"`, tài khoản còn đủ điều kiện ở ít nhất một nhánh (Gemini hoặc Claude) có `eligible = true`, và giao diện có nhánh xử lý `effPool === 'split'` cho nhãn cảnh báo (chỉ cảnh báo khi cả hai nhánh cùng chạm ngưỡng, nhãn `Gem & Claude`).

## Clarifications & Open Questions
- [x] Clarified: "Gần đây" = 10 phút gần nhất. Khi chưa có hoạt động nào, nhánh tham chiếu lấy theo model IDE đang chọn.
