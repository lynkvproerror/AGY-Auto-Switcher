# Spec: Fix Entity404 And Context Overflow Rescue
- **Status:** `completed`
- **Profile:** `refactor`
- **Created:** `2026-12-29`

## Objective (What & Why)
- **What:** Khắc phục triệt để hai lỗ hổng làm dừng tác nhân trong tầng proxy cục bộ của bộ chuyển mạch tài khoản: (1) mở rộng bộ nhận diện và tự động thử lại lỗi `HTTP 404` không tìm thấy thực thể tạm thời (chưa có chi tiết lỗi mô hình cụ thể) cho mọi định dạng khung phản hồi dòng chảy (JSON đơn, mảng JSON luồng, khung sự kiện `data:`) và mọi định danh mô hình sinh nội dung (kể cả định danh nội bộ và mô hình nhánh), đồng thời tự làm mới mã dự án khi mã dự án cũ bị lỗi mà vẫn giữ nguyên cơ chế không đánh dấu oan mô hình không hỗ trợ; (2) tự động thu gọn bảo toàn cấu trúc các lượt hội thoại giữa khi gặp lỗi `HTTP 400` vượt giới hạn token đầu vào (`1.048.576` hoặc `200.000` token), cứu sống cả lượt hội thoại dài lẫn lệnh `/compact`.
- **Why:** Trong nhật ký thực tế (`df2bffb4`, `2761c842`, `7022f25f`), bản binary trong `BypassQuota/booster-coop` chưa được đồng bộ bản vá `404`, bản vá `404` hiện có trong mã nguồn mới chỉ khớp JSON đơn và tiền tố `gemini-` (bỏ lọt định danh `MODEL_PLACEHOLDER_*`, `claude-*` và khung SSE/mảng JSON, cũng như chưa tự làm mới mã dự án lỗi), và toàn bộ proxy chưa có cơ chế tự cứu hộ lỗi `HTTP 400` vượt trần `1.048.576` token làm kẹt cứng cả lệnh `/compact`.
- **Target Users:** Người dùng Antigravity IDE chạy AGY Auto Switcher đơn lẻ hoặc nối chuỗi Co-op v4.3 với BypassQuota Relay.

## Boundaries
- **Always do:** Bảo toàn 100% toàn bộ các bài kiểm thử hiện có (`TestProxy_GeminiEntity404*`, `TestCoopRelay_*`, `TestSplitPoolRouting_*`); giữ nguyên từng byte chữ ký `thoughtSignature` của các lượt được giữ lại; bảo toàn mã hóa UTF-8.
- **Ask first:** Thay đổi cấu hình người dùng hoặc thêm thư viện ngoài.
- **Never do:** Đánh dấu oan mô hình vào danh sách không hỗ trợ khi gặp lỗi `404` thực thể không định danh, hoặc cắt rời cặp gọi–trả công cụ.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Cứu hộ `HTTP 404` thực thể, lỗi giấy phép giả `403 aicode-consumers` & Tự nạp mã dự án thật):** Given máy chủ gốc trả về `HTTP 404` không tìm thấy thực thể (JSON đơn, mảng JSON luồng hoặc khung `data:` SSE) hoặc trả về `HTTP 403` không có giấy phép khi tài khoản chưa kịp nạp mã dự án thật mà đang dùng mã mặc định `aicode-consumers`, When yêu cầu đi qua proxy cục bộ trước khi phát dữ liệu về IDE, Then proxy tự động nạp trực tuyến mã dự án thật của tài khoản và phát lại yêu cầu mà không đánh dấu khóa oan tài khoản hay mô hình, đồng thời vẫn chuyển đúng sang nhánh xoay vòng khi tài khoản thực sự bị từ chối hoặc mô hình có `details` báo lỗi thật sự.
- **AC-2 (Tự động thu gọn ngữ cảnh bảo toàn chữ ký khi gặp `HTTP 400` vượt trần token):** Given một yêu cầu sinh nội dung dạng JSON hoặc nén `gzip` (kể cả lệnh `/compact` trên phiên vượt `1.048.576` token) bị máy chủ gốc từ chối với `HTTP 400` vượt số lượng token đầu vào tối đa trước khi phát dữ liệu về IDE, When proxy cục bộ nhận phản hồi lỗi `HTTP 400` này, Then proxy tự động thu gọn kết quả công cụ cũ quá khổ và gộp các nhóm lượt nguyên tử ở phần giữa (giữ nguyên từng byte `json.RawMessage` của lượt mở đầu và các lượt đuôi gần nhất cùng toàn bộ cặp gọi–trả công cụ và `thoughtSignature`), nén lại đúng định dạng và phát lại thành công trong suốt về IDE.

## Clarifications & Open Questions
- [x] Clarified: Giữ tương thích tuyệt đối với `TestProxy_GeminiEntity404` và `TestProxy_GeminiEntity404Boundaries` (lỗi thực thể có `details` như `MODEL_NOT_FOUND` vẫn kích hoạt xoay vòng `model_404` ngay ở lần đầu).
- [x] Clarified: Sau khi toàn bộ bộ kiểm thử Go xanh, biên dịch lại `AGY-OAuth-Booster.exe` và đồng bộ sang `BypassQuota/booster-coop/AGY-OAuth-Booster.exe`.
