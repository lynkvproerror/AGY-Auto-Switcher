# Spec: Instant Busy Account Label Sync

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-17`

## Objective (What & Why)
- **What:** Đồng bộ tức thì cả địa chỉ thư điện tử, tên hiển thị và ảnh đại diện của tài khoản mới ngay bên trong mục thông tin tài khoản của môi trường làm việc khi chuyển tài khoản trong lúc các phiên hội thoại đang bận chạy — hoạt động ngay trên cả những cửa sổ môi trường làm việc đã mở sẵn từ trước mà không cần tải lại giao diện, không cần đóng mở lại ứng dụng, và bảo toàn trạng thái này xuyên suốt các lần khởi động lại dịch vụ nền.
- **Why:** Khi người dùng chuyển từ tài khoản cũ sang tài khoản mới trong lúc nhiều tác nhân đang chạy song song, lưu lượng suy luận, hạn mức và danh sách mô hình đã chuyển sang tài khoản mới nhưng khu vực thông tin tài khoản trong cài đặt vẫn còn giữ tên hiển thị và thư điện tử của tài khoản cũ do: (1) cửa sổ đang mở từ phiên bản cầu nối trước chưa truyền thông tin tài khoản điều phối sang lớp hiển thị, (2) lớp đồng bộ mới chỉ thay thư điện tử mà chưa cập nhật tên hiển thị và ảnh đại diện khiến giao diện vẫn ưu tiên hiện tên cũ, và (3) khi dịch vụ điều phối khởi động lại lúc đang hoãn chốt thông tin đăng nhập nền, cờ ghi đè hiển thị chưa được khôi phục ngay từ thời điểm khởi tạo.
- **Target Users:** Người dùng chuyển đổi tài khoản trong lúc các tác nhân và tác nhân phụ đang thực thi liên tục và cần nhìn thấy đúng tên/thư điện tử tài khoản mới ngay bên trong giao diện làm việc.

## Boundaries
- **Always do:** Chạy đầy đủ kiểm thử tự động trước khi hoàn tất; giữ chuẩn mã hóa văn bản đa ngôn ngữ; giữ nguyên mọi phiên hội thoại đang chạy không tải lại cửa sổ và không ngắt luồng suy luận.
- **Ask first:** Bất kỳ thao tác nào đóng cửa sổ làm việc hoặc làm gián đoạn tác nhân đang chạy.
- **Never do:** Không để rò rỉ tên hiển thị hoặc ảnh đại diện của tài khoản cũ sang tài khoản mới, và không tải lại giao diện khi đồng bộ nhãn tài khoản.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given cửa sổ làm việc đã được mở sẵn từ phiên bản cầu nối cũ và nhiều tác nhân đang chạy bận khiến việc chốt đăng nhập nền phải tạm hoãn, When dịch vụ điều phối nâng cấp lớp quan sát giao diện hoặc chuyển sang tài khoản mới, Then lớp quan sát trong cửa sổ đang mở tự động đồng bộ trạng thái tài khoản điều phối mới nhất và làm mới ngay nhãn tài khoản hiển thị mà không cần đóng mở hay tải lại cửa sổ.
- **AC-2:** Given chế độ điều phối từng bước đang hoạt động trên tài khoản mới trong khi bộ nhớ phiên gốc vẫn giữ thông tin của tài khoản cũ, When giao diện làm việc truy vấn thông tin người dùng qua bất kỳ kênh truyền tải nào, Then cả địa chỉ thư điện tử, tên hiển thị và ảnh đại diện đều được đồng bộ nhất quán theo tài khoản mới (xoá sạch tên/ảnh cũ hoặc điền đúng hồ sơ của tài khoản mới) và không ghi ngược tên tài khoản cũ vào bộ nhớ chào mừng.
- **AC-3:** Given dịch vụ điều phối khởi động lại trong lúc đang ở trạng thái điều phối từng bước chờ phiên rảnh để chốt đăng nhập nền, When dịch vụ vừa khởi tạo xong, Then trạng thái ghi đè nhãn tài khoản mới cùng hồ sơ hiển thị được khôi phục ngay lập tức để cửa sổ làm việc luôn hiển thị đúng tài khoản đang chạy thực tế.

## Clarifications & Open Questions
- Đã xác minh trực tiếp trên phiên làm việc thực tế: toàn bộ yêu cầu đã rõ ràng, không còn câu hỏi mở.
