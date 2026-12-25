# Spec: Split Stream Highlight and Pool Mode Definitions
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-25`

## Objective (What & Why)
- **What:** (1) Trên Control Center, tách hiển thị thành **2 luồng riêng**: ✦ Luồng Gemini và ◆ Luồng Claude·GPT — mỗi luồng ghi rõ tài khoản đang phục vụ kèm % Tuần / Giờ (5h); trong bảng tài khoản, khoanh vùng (highlight) đúng **ô Gemini** của tài khoản đang chạy luồng Gemini và đúng **ô Claude·GPT** của tài khoản đang chạy luồng Claude, độc lập nhau. (2) Hiển thị định nghĩa rõ ràng của từng chế độ **Model xoay** (đặc biệt "Tự động (theo IDE)" và "Tách riêng song song") ngay dưới ô chọn và trong tooltip từng lựa chọn.
- **Why:** Ở chế độ Tách riêng, hai luồng có thể chạy trên hai tài khoản khác nhau nhưng giao diện chỉ tô sáng một dòng "đang dùng", dễ hiểu nhầm. Tên các chế độ ngắn gọn nên người dùng dễ hiểu sai (ví dụ nghĩ "theo IDE" là theo từng chat).
- **Target Users:** Người dùng Control Center của AGY Auto Switcher.

## Boundaries
- **Always do:** Giữ định dạng chữ `Tuần x%` / `Giờ (5h) y%` trong `#activeQuotaPills` (kiểm thử CDP hiện có dựa vào); giữ nguyên dữ liệu API; chạy toàn bộ kiểm thử.
- **Ask first:** Thay đổi API hoặc cấu trúc cấu hình.
- **Never do:** Thay đổi logic xoay tài khoản trong task này.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Two Stream Panels):** Given Control Center, When trang hiển thị tài khoản đang dùng, Then `#activeQuotaPills` hiển thị 2 khối `stream-gem` ("✦ Luồng Gemini") và `stream-cl` ("◆ Luồng Claude·GPT"), mỗi khối có tài khoản phục vụ và `Tuần` / `Giờ (5h)`; ở chế độ split luồng Claude lấy `proxy_stats.claude_target_email` (nếu trống thì dùng chung tài khoản IDE), các chế độ khác dùng chung tài khoản IDE.
- **AC-2 (Per-Stream Cell Highlight):** Given bảng tài khoản, When render, Then ô Gemini của tài khoản luồng Gemini có class `stream-gem-live` và ô Claude·GPT của tài khoản luồng Claude có class `stream-cl-live` (hai ô có thể nằm ở hai dòng khác nhau), và chữ ký render (`sig`) bao gồm email của 2 luồng để bảng cập nhật khi luồng đổi.
- **AC-3 (Pool Mode Definitions):** Given ô **Model xoay**, Then có vùng `id="poolModeHelp"` hiển thị định nghĩa của chế độ đang chọn (cập nhật ngay khi đổi lựa chọn và khi đồng bộ cấu hình), mỗi `<option>` có `title` mô tả, và định nghĩa nêu rõ: "theo IDE" = theo model đang chọn ở ô chọn model của IDE (một giá trị chung, không phải từng chat); "Tách riêng song song" = 2 luồng tài khoản độc lập chạy cùng lúc.

## Clarifications & Open Questions
- [x] Clarified: Nhãn `splitClaudeTargetLabel` cũ được thay bằng khối luồng Claude trong `#activeQuotaPills`.
