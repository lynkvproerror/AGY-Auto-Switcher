# Spec: Zero Reload UI Sync Bridge

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-04`

## Objective (What & Why)
- **What:** Xây dựng cơ chế cầu nối đồng bộ hiển thị tài khoản tức thời không tải lại cửa sổ cho môi trường làm việc độc lập: tự động chuẩn bị bản gói giao diện tích hợp bộ lắng nghe tín hiệu chuyển đổi tài khoản (có lưu bản sao lưu nguyên gốc an toàn), tự động áp dụng ngay khi cửa sổ ứng dụng không bị khóa hoặc ngay khi người dùng khởi động lại ứng dụng mà tuyệt đối không can thiệp vào các tiến trình tác nhân đang chạy, và từ đó về sau mỗi lần đổi tài khoản sẽ kích hoạt hàm làm mới hồ sơ nội bộ của giao diện trong chưa đầy nửa giây mà không nháy màn hình hay đóng các thẻ đang mở.
- **Why:** Giao diện độc lập mặc định chỉ tự đọc lại tên, địa chỉ thư điện tử và danh sách mô hình theo chu kỳ mười phút một lần; người vận hành cần thông tin tài khoản và danh sách mô hình trên giao diện cập nhật ngay lập tức sau mỗi lần chuyển đổi mà không được làm gián đoạn bất kỳ tác nhân hay lệnh nền dài hạn nào đang thực thi.
- **Target Users:** Người vận hành nhiều luồng tác nhân chạy liên tục dài giờ muốn cả lõi xử lý lẫn nhãn tên tài khoản và danh sách mô hình trên giao diện đều đồng bộ tức thời, mượt mà và an toàn tuyệt đối.

## Boundaries
- **Always do:** Bảo toàn nguyên vẹn mọi tiến trình tác nhân và lệnh con đang hoạt động; không bao giờ ghi đè trực tiếp lên tệp gói giao diện đang bị khóa bởi cửa sổ đang mở mà phải tạo tệp chuẩn bị sẵn kèm bản sao lưu gốc rồi tự động hoán đổi nguyên tử ngay khi cửa sổ đóng hoặc cập nhật; hỗ trợ khôi phục bản gốc nguyên vẹn bất cứ lúc nào; tự động phát hiện và chuẩn bị lại cầu nối khi ứng dụng đích cập nhật phiên bản mới; kiểm tra điều kiện rảnh hoàn toàn trước khi cho phép kích hoạt khởi động lại giao diện theo yêu cầu.
- **Ask first:** Bất kỳ thao tác tự động đóng cửa sổ ứng dụng nào khi vẫn còn tác nhân hoặc lệnh con đang chạy.
- **Never do:** Đưa thông tin cá nhân, địa chỉ thư điện tử thực tế, đường dẫn cục bộ hoặc khóa bí mật vào kho mã nguồn; gây nháy tải lại trang hoặc làm đứt phiên làm việc của các tác nhân đang hoạt động khi chuyển tài khoản.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given tệp gói giao diện chuẩn của ứng dụng đích chưa gắn cầu nối, When bộ quản lý cầu nối thực thi đóng gói, Then hệ thống tạo bản sao lưu nguyên gốc, chèn mã cầu nối không tải lại vào tệp khởi tạo sớm kèm mã kiểm tra toàn vẹn hợp lệ mà giữ nguyên vẹn toàn bộ các tệp khác trong gói, đồng thời hỗ trợ khôi phục lại đúng từng byte của bản gốc khi cần.
- **AC-2:** Given ứng dụng đích đang mở và đang chạy các tác nhân hoặc lệnh nền dài hạn, When hệ thống khởi động bộ đồng bộ cầu nối, Then hệ thống chỉ đọc tệp gốc để dựng sẵn tệp gói chờ kích hoạt bên cạnh mà không ghi đè tệp đang khóa và không làm ảnh hưởng tới bất kỳ tiến trình đang chạy nào, sau đó tự động hoán đổi nguyên tử ngay khi cửa sổ ứng dụng khép lại (hoặc tự động chuẩn bị lại nếu ứng dụng vừa nâng cấp phiên bản mới).
- **AC-3:** Given cầu nối giao diện đã được nạp vào cửa sổ ứng dụng đích và đang giữ kết nối chờ tín hiệu, When bộ chuyển đổi thực hiện đổi tài khoản thủ công, tự động hoặc khôi phục phiên trên bộ nhớ, Then kênh tín hiệu đánh thức cầu nối ngay tức thì trong vài phần nghìn giây để giao diện tự gọi hàm cập nhật hồ sơ và danh sách mô hình nội bộ mà không tải lại cửa sổ.
- **AC-4:** Given bảng điều khiển trung tâm hiển thị trạng thái vận hành, When cầu nối đang ở trạng thái chờ mở lại lần đầu hoặc đã kết nối trực tiếp, Then bảng điều khiển hiển thị rõ huy hiệu trạng thái cầu nối và nếu bấm nút kích hoạt ngay trong lúc còn tác nhân đang bận thì hệ thống từ chối an toàn để bảo vệ công việc đang chạy.

## Clarifications & Open Questions
- Đã xác nhận đầy đủ cơ chế kỹ thuật và nhận phê duyệt trực tiếp từ người dùng để triển khai phương án cầu nối không tải lại tối ưu nhất.
