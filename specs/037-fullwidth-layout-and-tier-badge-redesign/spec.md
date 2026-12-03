# Spec: Fullwidth Layout And Tier Badge Redesign

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-04`

## Objective (What & Why)
- **What:** Tái thiết kế đồng bộ hệ thống huy hiệu cột "Gói" và mở rộng bố cục bảng điều khiển tận dụng trọn vẹn 100% diện tích khung nhìn (trên, dưới, trái, phải): chuẩn hóa toàn bộ các hạng tài khoản thành một kiểu thẻ huy hiệu đồng nhất về kích thước và thẩm mỹ (loại bỏ chữ trần thiếu khung của gói tiêu chuẩn và biểu tượng mũi tên lệch màu trên gói miễn phí), tách bạch rõ thông tin hạng gói khỏi cột trạng thái vận hành để xóa trùng lặp, đồng thời gỡ bỏ giới hạn chiều rộng cứng và thu gọn khoảng đệm dư thừa để bảng tài khoản hiển thị trọn vẹn các cột mà không bị thanh cuộn ngang che khuất nút thao tác.
- **Why:** Trước đây khung chính bị bó hẹp ở giữa màn hình để lộ hai dải trống lớn hai bên trái phải và đệm trên dưới dày trong khi bảng bên trong lại bị tràn ngang che mất nút thao tác; ngoài ra cột "Gói" thiếu đồng bộ thị giác (gói tiêu chuẩn chỉ hiện chữ trơn, gói dùng thử quá dài, gói miễn phí gắn mũi tên xanh lệch tông và lặp lại nhãn ở cột trạng thái), đồng thời tài khoản trả phí đang vướng cờ chờ xác minh đôi khi bị nhận nhầm thành miễn phí.
- **Target Users:** Người quản trị danh sách hàng chục tài khoản trên màn hình rộng hoặc khung chia đôi muốn quan sát được tối đa số dòng và đầy đủ mọi cột nút bấm trong một khung nhìn sạch, cân đối và chuyên nghiệp.

## Boundaries
- **Always do:** Tận dụng toàn bộ chiều ngang khung nhìn không giới hạn cứng và thu gọn khoảng đệm bốn phía hợp lý; thiết kế đồng nhất kích thước và kiểu dáng huy hiệu cho cả bốn phân khúc gói cước; không lặp lại nhãn phân khúc ở cột trạng thái hay hiển thị chỉ số đốt hạn mức vô nghĩa trên các dòng miễn phí/chờ xác minh; trích xuất chính xác hạng trả phí nằm trong danh sách chờ xác minh để không hiển thị nhầm thành miễn phí; bảo toàn đầy đủ khả năng đáp ứng trên khung hẹp và chạy toàn bộ kiểm thử tự động.
- **Ask first:** Ẩn bớt bất kỳ cột thông tin cốt lõi nào khỏi bảng danh sách tài khoản.
- **Never do:** Đưa thông tin cá nhân, địa chỉ thư điện tử thực tế, đường dẫn cục bộ hoặc khóa bí mật vào kho mã nguồn; dùng biểu tượng cảm xúc lệch màu gây vỡ thẩm mỹ trong thẻ phân khúc gói.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given bảng điều khiển trung tâm mở trên màn hình rộng hoặc khung trình duyệt chia đôi, When giao diện hiển thị, Then khung nội dung trải rộng toàn bộ chiều ngang khung nhìn với khoảng đệm bốn phía gọn gàng, hiển thị được nhiều dòng tài khoản hơn theo chiều dọc và thấy trọn vẹn các nút thao tác cuối dòng mà không bị bó hẹp ở giữa màn hình.
- **AC-2:** Given bảng danh sách tài khoản có đầy đủ các phân khúc hạng cao nhất, trả phí tiêu chuẩn, dùng thử giới hạn và miễn phí, When hiển thị cột "Gói", Then cả bốn phân khúc đều sử dụng chung một chuẩn thẻ huy hiệu đồng nhất kích thước, căn chỉnh thẳng hàng, phân biệt màu sắc rõ ràng, không còn chữ trơn thiếu khung hay biểu tượng mũi tên lệch màu.
- **AC-3:** Given một dòng tài khoản đang ở trạng thái tạm tắt, miễn phí hoặc chờ xác minh, When hiển thị cột "Trạng thái" và cột hạn mức, Then cột "Trạng thái" chỉ hiển thị đúng trạng thái vận hành (không lặp lại nhãn gói dùng thử hay miễn phí, không hiện tốc độ đốt ngày trên dòng miễn phí/chờ xác minh) và thông điệp chờ xác minh khớp chính xác với hạng của tài khoản.
- **AC-4:** Given máy chủ trả về phản hồi kiểm tra điều kiện trong đó hạng trả phí đang nằm trong danh sách tạm khóa chờ xác minh tài khoản, When hệ thống làm mới thông tin tài khoản, Then hệ thống giữ đúng phân khúc trả phí của tài khoản thay vì đánh tụt nhầm xuống hạng miễn phí.

## Clarifications & Open Questions
- Hai ảnh chụp màn hình thực tế từ người dùng đã chỉ rõ toàn bộ bất cập về khoảng trống bốn phía, thanh cuộn ngang và thiết kế cột "Gói"; không còn điểm cần hỏi lại.
