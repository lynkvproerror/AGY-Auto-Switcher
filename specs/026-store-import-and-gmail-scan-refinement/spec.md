# Spec: Tinh Gọn Kho Lưu Trữ, Nâng Cấp Nạp Đa Định Dạng Token & Lọc Gmail Cá Nhân Khi Quét Trình Duyệt

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-01`

## Objective (What & Why)
- **What:** Giải quyết đồng bộ 3 điểm góp ý trên giao diện điều khiển: (1) loại bỏ 2 thư mục kho phụ dư thừa của bản cũ, chỉ giữ duy nhất 1 kho lưu trữ chuẩn của dự án hiện tại và hiển thị gọn trên thanh trạng thái; (2) nâng cấp bộ nạp hàng loạt khóa làm mới hỗ trợ đầy đủ mọi định dạng thực tế (chuỗi đơn, phân tách `|`/`:`/`----`/CSV, JSON lồng nhau `refresh_token`/`refreshToken`/`rt`, chuỗi mã hóa URL `%2F%2F`, khối Base64, `.env`), chạy song song kèm kiểm tra gói thuê bao trực tiếp để nạp ngay hạn mức thật và tùy chọn chỉ nhận gói trả phí (`PRO`/`ULTRA`); (3) giới hạn bộ quét hồ sơ trình duyệt chỉ quét tài khoản Gmail cá nhân (`@gmail.com` / `@googlemail.com`), tự động loại trừ các tên miền doanh nghiệp Workspace và căn chỉnh gọn nút thao tác trên một dòng.
- **Why:** Hai kho phụ cũ gây rối giao diện và nhân ba thao tác ghi đĩa không cần thiết; bộ nạp khóa trước đây thiếu định dạng `camelCase` JSON / URL-encoded / Base64 và chưa nạp hạn mức thật hay lọc gói miễn phí ngay lúc nhập; còn bộ quét trình duyệt không cần hiển thị các tài khoản tên miền Workspace không dùng gói AI cá nhân.
- **Target Users:** Người vận hành quản lý danh sách tài khoản trên trung tâm điều khiển.

## Boundaries
- **Always do:** Bảo toàn nguyên vẹn toàn bộ tài khoản hiện có trong kho chính; hỗ trợ kiểm thử tự động cho mọi định dạng khóa nhập vào; không ghi bất kỳ thông tin cá nhân hay khóa thật nào vào mã nguồn kiểm thử.
- **Ask first:** Xóa dữ liệu ngoài phạm vi ứng dụng.
- **Never do:** Quét hoặc liệt kê tài khoản tên miền Workspace trong bảng quét Gmail cá nhân; lưu tài khoản `FREE` khi đang bật chế độ lọc chỉ nạp gói trả phí.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Cho trước ứng dụng khởi chạy ở chế độ vận hành chuẩn trong thư mục dự án, Khi kiểm tra danh sách kho lưu trữ, Thì hệ thống chỉ sử dụng duy nhất 1 kho chính `accounts_store/antigravity` của dự án (loại bỏ kho đóng gói cũ và kho cài đặt cũ dư thừa) và hiển thị gọn gàng trên thanh thông tin.
- **AC-2:** Cho trước nội dung nhập hàng loạt chứa hỗn hợp nhiều định dạng thực tế (dòng đơn `1//...`, định dạng `email|pass|1//...` hoặc `email----pass----1//...`, JSON có khóa `refresh_token` hoặc `refreshToken` hoặc nhiều khối JSON nối tiếp, chuỗi mã hóa URL `1%2F%2F...`, hoặc khối Base64), Khi thực hiện nạp hàng loạt với tùy chọn chỉ nhận gói trả phí đang bật, Thì hệ thống trích xuất đầy đủ các khóa không trùng lặp, xác thực song song, tự động nạp hạn mức thật và lưu các tài khoản `PRO`/`ULTRA`, đồng thời bỏ qua tài khoản `FREE`/`403` kèm báo cáo số lượng rõ ràng.
- **AC-3:** Cho trước trình duyệt trên máy đăng nhập cả tài khoản Gmail cá nhân (`@gmail.com` / `@googlemail.com`) lẫn tài khoản tên miền riêng Workspace, Khi chạy quét hồ sơ trình duyệt, Thì hệ thống chỉ thu thập và hiển thị các tài khoản Gmail cá nhân, bỏ qua hoàn toàn các tài khoản tên miền Workspace và hiển thị nút thao tác gọn trên một dòng không bị gãy chữ.

## Clarifications & Open Questions
- Resolved: Cả 3 yêu cầu đã được người dùng chỉ định trực tiếp qua ghi chú trên giao diện.
