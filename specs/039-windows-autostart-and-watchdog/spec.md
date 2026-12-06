# Spec: Windows Autostart And Watchdog
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-06`

## Objective (What & Why)
- **What:** Bổ sung tính năng **Tự khởi động ngầm cùng Windows** cho ứng dụng quản lý tài khoản Antigravity, cho phép ứng dụng tự động khởi chạy ở chế độ chạy nền ẩn hoàn toàn (không bật cửa sổ dòng lệnh đen, không tự bung trình duyệt làm phiền) ngay khi người dùng đăng nhập máy tính, đồng thời cung cấp nút bật/tắt trực quan 1 chạm ngay trên thanh tiêu đề bảng điều khiển và tham số dòng lệnh tương ứng.
- **Why:** Mỗi lần máy tính khởi động lại, dịch vụ điều phối tại cổng cục bộ `18990` trước đây chưa tự chạy lên khiến người dùng mở bảng điều khiển bị báo không kết nối được và chức năng tự động chuyển đổi tài khoản không trực sẵn.
- **Target Users:** Người dùng vận hành Antigravity muốn dịch vụ điều phối tài khoản luôn hoạt động ngầm tự động mỗi khi mở máy tính.

## Boundaries
- **Always do:** Run automated tests before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`); hỗ trợ đầy đủ đường dẫn thư mục chứa khoảng trắng và ký tự Unicode đa ngôn ngữ; giữ sạch kho mã nguồn công khai không chứa đường dẫn cá nhân.
- **Ask first:** Thay đổi cấp hệ điều hành yêu cầu quyền Quản trị viên (UAC/Service) hoặc thêm thư viện ngoài.
- **Never do:** Hiển thị cửa sổ đen trên thanh Taskbar khi khởi động máy, tự động bung tab trình duyệt mỗi lần bật máy, hoặc ghi lộ thông tin cá nhân vào mã nguồn.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Đăng ký & Gỡ tự khởi động ngầm an toàn với Unicode):** Cho trước đường dẫn thực thi của ứng dụng (kể cả đường dẫn có khoảng trắng hoặc ký tự tiếng Việt/tiếng Trung), Khi kích hoạt chế độ khởi động cùng Windows, Thì hệ thống tạo trình khởi chạy ẩn chuẩn Unicode trong thư mục khởi động của người dùng với tham số chạy nền không mở trình duyệt, và khi tắt chế độ này thì tệp khởi chạy được gỡ bỏ sạch sẽ.
- **AC-2 (Nút bật/tắt trực tiếp trên Giao diện & API):** Cho trước người dùng mở bảng điều khiển trung tâm, Khi xem thanh tiêu đề phía trên cùng và bấm nút **Khởi động cùng Windows**, Thì giao diện hiển thị rõ trạng thái `BẬT` / `TẮT` hiện tại và cập nhật tức thì qua API mà không cần tải lại trang.
- **AC-3 (Tự động sửa đường dẫn khi di chuyển thư mục & Cờ dòng lệnh):** Cho trước tính năng tự khởi động đang bật nhưng thư mục ứng dụng được dời sang vị trí mới, Khi ứng dụng chạy ở chế độ sản xuất hoặc chạy cờ dòng lệnh bật tự khởi động, Thì trình khởi chạy tự động cập nhật lại đúng đường dẫn thực thi mới nhất.

## Clarifications & Open Questions
- Đã rõ ràng 100% theo yêu cầu trực tiếp của người dùng: *"xử lý để ứng dụng tự động chạy khi khởi động máy tính!"*.
