# Spec: Instant Autoswitch And Large Context Guard

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-02`

## Objective (What & Why)
- **What:** Loại bỏ độ trễ chờ cổng rảnh không cần thiết trước khi đổi nóng tài khoản trên bộ nhớ, rút ngắn chu kỳ kiểm tra hạn mức của tài khoản đang chạy khi có tác vụ hoạt động, và tự động nâng biên độ ngưỡng chuyển an toàn khi phát hiện phiên hội thoại đang mở có dung lượng ngữ cảnh lớn.
- **Why:** Khi người dùng chạy các phiên hội thoại rất dài (hàng trăm nghìn token mỗi lượt) song song với các tiến trình con chạy nền liên tục, một lượt suy luận đơn lẻ có thể tiêu thụ 10%–13% hạn mức bình 5 giờ; nếu hệ thống chỉ kiểm tra mỗi 25 giây và còn chờ thêm tới 30 giây cho tiến trình con kết thúc trước khi đổi nóng, tài khoản đang dùng sẽ chạm đáy 0% giữa lượt gọi và phát sinh lỗi thiếu tín dụng.
- **Target Users:** Người vận hành nhiều phiên tác nhân song song, các tiến trình xử lý nền dài hạn và các cuộc hội thoại ngữ cảnh lớn cần chuyển đổi tài khoản mượt mà 100% trước khi chạm đáy hạn mức.

## Boundaries
- **Always do:** Ưu tiên đổi nóng trực tiếp trên bộ nhớ ngay lập tức mà không giết tiến trình nền; chỉ chờ cổng rảnh khi buộc phải khởi động lại dịch vụ ngôn ngữ; kiểm thử tự động đầy đủ trước khi hoàn tất; giữ nguyên mã hóa UTF-8.
- **Ask first:** Thay đổi phá vỡ cấu trúc tệp cấu hình hiện có, thêm thư viện bên ngoài mới, hoặc can thiệp hủy tiến trình làm việc của người dùng.
- **Never do:** Đưa email cá nhân, đường dẫn máy cục bộ hoặc khóa bí mật vào kho mã nguồn; tắt dịch vụ ngôn ngữ khi đang có tác vụ con mà chưa thử đổi nóng hoặc chưa qua bước chờ an toàn.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given chế độ đổi nóng trên bộ nhớ khả dụng và đang có tiến trình con chạy nền liên tục giữ cổng bận, When hạn mức của tài khoản đang dùng chạm ngưỡng chuyển tự động, Then hệ thống thực hiện đổi nóng ngay lập tức (~1–2 giây) mà không đứng chờ hết thời gian chờ cổng rảnh 18–30 giây.
- **AC-2:** Given thao tác đổi nóng trên bộ nhớ thất bại và hệ thống buộc phải khởi động lại dịch vụ ngôn ngữ, When có tác nhân con hoặc lệnh ngắn đang chạy, Then hệ thống mới kích hoạt bước chờ điểm cắt an toàn (dựa trên phần trăm hạn mức thực tế từ máy chủ thay vì số đệm ảo) trước khi khởi động lại dịch vụ.
- **AC-3:** Given có ít nhất một phiên hội thoại hoạt động gần đây có tổng lượng token đầu vào từ 150.000 token trở lên (hoặc từ 300.000 token trở lên), When bộ lập lịch đánh giá ngưỡng chuyển tự động (kể cả trong cửa sổ vét cạn phút chót), Then ngưỡng chuyển hiệu dụng và sàn vét cạn được tự động cộng thêm biên độ bảo vệ tương ứng để một lượt gọi ngữ cảnh lớn không làm cạn 0% hạn mức giữa chừng.
- **AC-4:** Given hệ thống đang có tác nhân hoặc tiến trình con hoạt động tích cực, When vòng lặp giám sát nền kiểm tra tài khoản đang chạy, Then chu kỳ cập nhật hạn mức thực tế của tài khoản đang chạy được rút ngắn xuống 8 giây (thay vì 25 giây khi rảnh) và thời gian nghỉ sau chuyển đổi rút gọn xuống 12 giây để bắt kịp tốc độ tiêu thụ cao.

## Clarifications & Open Questions
- Đã xác minh đầy đủ từ nhật ký vận hành thực tế:
  - Đổi nóng trên bộ nhớ không làm gián đoạn tiến trình con hay phiên làm việc đang chạy.
  - Đọc kích thước ngữ cảnh từ phần cuối tệp nhật ký hội thoại (16 KB cuối) tốn dưới 1 mili-giây và được lưu đệm ngắn hạn để không gây tải ổ cứng.
