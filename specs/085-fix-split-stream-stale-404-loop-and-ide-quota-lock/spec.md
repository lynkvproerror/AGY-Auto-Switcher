# Spec: Fix Split Stream Stale 404 Loop And Ide Quota Lock
- **Status:** `completed`
- **Profile:** `refactor`
- **Created:** `2026-12-25`

## Objective (What & Why)
- **What:** Loại bỏ hoàn toàn vòng lặp chuyển đổi vô tận `pre_gen_model_404` trên các tài khoản trả phí còn quota nhưng bị dính nhãn model lỗi cũ, ngăn việc kiểm tra trước bước sinh (`pre_gen_*` / `split_*`) tự ghi đè quota 5h về `0%`, cô lập danh sách model yêu cầu theo từng nhánh trong chế độ Tách riêng 2 luồng, và đồng bộ tức thời hạn mức thực tế của cả 2 nhánh (Gemini + Claude·GPT) qua kênh UI Sync để khung chat IDE không bị khóa bởi cảnh báo thiếu AI Credits.
- **Why:** Khi 18/20 tài khoản PRO cạn bình Gemini 5h và 2 tài khoản PRO còn ~98% Gemini 5h (`melosy.pop`, `melosy.vinahouse`) bị dính nhãn `unsupported_models` cũ từ phiên chuyển trước, bộ đón trước từ chối cả hai rồi tự xóa quota 5h của chúng về `0%` trong bộ nhớ và nhảy sang tài khoản `0%` thật, khiến Agent đang chạy dừng đột ngột bởi lỗi hết hạn mức và khóa ô nhập chat IDE.
- **Target Users:** Người dùng chạy đồng thời nhiều Agent/Subagent với chế độ Tách riêng 2 luồng (`split`) và Gộp chung (`auto`) trong Antigravity IDE.

## Boundaries
- **Always do:** Run automated tests before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`)
- **Ask first:** Database/contract breaking changes, adding new external dependencies, destructive file operations
- **Never do:** Commit secrets, bypass failing tests, invent duplicate tables/utilities, kill or restart live `Antigravity.exe` or `language_server_windows_x64.exe`

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Tự chữa lành nhãn model 404 cũ & chặn gán nhầm hậu chuyển):** Given một tài khoản trả phí có `supported_models` từ Cloud Code chứa model đang dùng nhưng tồn tại mục cũ không có dấu thời gian mới hoặc quá hạn TTL trong `unsupported_models` (hoặc lỗi `model_mismatch` xảy ra trước thời điểm bắt đầu chuyển sang tài khoản đích), When nạp lại lịch sử từ đĩa, cập nhật danh mục model hoặc chạy hậu kiểm sau chuyển, Then nhãn `unsupported_models` mâu thuẫn được gỡ bỏ tự động và lỗi của tài khoản cũ không bao giờ bị ghi nhận nhầm cho tài khoản đích mới.
- **AC-2 (Bảo toàn quota thật trước kiểm tra pre-gen & không nhảy vào tài khoản 0%):** Given bước kiểm tra trước khi gửi (`pre_gen_*` hoặc `split_*`) từ chối một tài khoản hoặc không còn tài khoản dự phòng nào khác có quota dương và tương thích model, When proxy xử lý chuyển tiếp dự phòng, Then hệ thống không bao giờ ghi đè quota 5h/tuần của tài khoản bị từ chối pre-gen về `0%`, không chọn tài khoản đã xác thực `0%` làm đích dự phòng, và cho phép gửi thử trực tiếp lên upstream nếu không còn ứng viên tương thích nào khác có quota dương.
- **AC-3 (Cô lập danh sách model yêu cầu theo nhánh trong chế độ Tách riêng 2 luồng):** Given chế độ `split` đang mở đồng thời hội thoại Gemini và hội thoại Claude·GPT, When xếp hạng ứng viên cho nhánh chính Gemini hoặc nhánh phụ Claude·GPT, Then nhánh Gemini chỉ kiểm tra tương thích với các model họ Gemini và nhánh Claude·GPT chỉ kiểm tra tương thích với các model họ Claude·GPT.
- **AC-4 (Đồng bộ hạn mức 2 luồng qua `/api/ui-sync/status` và `/api/ui-sync/wait` chống khóa ô chat IDE):** Given chế độ `split` có tài khoản chính và nhánh Claude·GPT (hoặc tài khoản dự phòng khả dụng của nhánh tương ứng khi một bên trên tài khoản chính về `0%`), When IDE nhận phản hồi từ `/api/ui-sync/status` hoặc sự kiện đánh thức `/api/ui-sync/wait`, Then cả hai endpoint đều trả về đầy đủ `quota_fresh`, `gemini_min_fraction`, `gemini_reset_time`, `claude_min_fraction`, `claude_reset_time` theo đúng hạn mức khả dụng của từng luồng để IDE không khóa nút gửi tin nhắn bằng cảnh báo `Insufficient AI Credits`.
- **AC-5 (Tương thích ngược toàn bộ bộ kiểm thử hiện có):** Given toàn bộ các bài kiểm thử hiện hữu trong `switcher`, `guiwatch`, `uisync`, và `server`, When chạy kiểm thử hồi quy sau bản vá, Then 100% bài kiểm thử cũ và mới đều đạt mà không làm hỏng hành vi giữ tài khoản chọn tay của người dùng.

## Clarifications & Open Questions
- Đã làm rõ hoàn toàn từ nhật ký `2026-12-25_switch_timeline.log`, `2026-12-25_quota_log.json`, và ảnh chụp màn hình: TTL cho `unsupported_models` là 6 giờ (tương đương hơn một chu kỳ reset 5h), mục cũ không có timestamp bị mâu thuẫn với `supported_models` trên gói trả phí được dọn ngay khi nạp đĩa, và `/api/ui-sync/wait` trả kèm trường hạn mức giống `/api/ui-sync/status`.
