# Spec: Quét Profile Trình Duyệt & Tự Động Lọc Nạp Tài Khoản Pro

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-01`

## Objective (What & Why)
- **What:** Xây dựng bộ quét toàn diện các hồ sơ trình duyệt trên máy tính để phát hiện mọi tài khoản Google chưa được thêm vào kho chuyển đổi, tự động kiểm tra ngầm các khóa xác thực cục bộ sẵn có, phân tích dấu hiệu đăng ký gói trả phí để xếp hạng ứng viên sáng giá, mở xác thực trực tiếp đúng vào từng hồ sơ trình duyệt gốc và **chỉ tự động lưu tài khoản có gói trả phí (`PRO` / `ULTRA`)**, tự động bỏ qua tài khoản gói miễn phí (`FREE`) hoặc không đủ quyền (`403`).
- **Why:** Trên máy có hàng chục hồ sơ trình duyệt đăng nhập các tài khoản khác nhau; việc kiểm tra thủ công từng hồ sơ để tìm tài khoản còn hạn gói trả phí rất tốn công, dễ mở nhầm sang hồ sơ mặc định và dễ nạp nhầm tài khoản miễn phí vào vòng xoay chuyển đổi.
- **Target Users:** Người vận hành quản lý nhiều tài khoản trên nhiều hồ sơ trình duyệt.

## Boundaries
- **Always do:** Chỉ đọc an toàn dữ liệu siêu dữ liệu hồ sơ trình duyệt; luôn kiểm tra gói thuê bao thực tế trước khi lưu vào kho chuyển đổi; hỗ trợ mở nhiều phiên kiểm tra hồ sơ độc lập song song mà không làm hủy lẫn nhau; giữ nguyên 100% thư viện chuẩn không thêm phụ thuộc ngoài.
- **Ask first:** Xóa dữ liệu của trình duyệt hoặc can thiệp tệp cấu hình của trình duyệt (tuyệt đối không sửa tệp trình duyệt).
- **Never do:** Nạp tài khoản gói `FREE` hoặc `403` vào kho chuyển đổi khi chạy chế độ quét lọc gói trả phí; ghi lộ khóa xác thực ra nhật ký.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Cho trước máy tính có nhiều hồ sơ trình duyệt chứa cả tài khoản đã kết nối và chưa kết nối, Khi người dùng kích hoạt quét trình duyệt, Thì hệ thống liệt kê chính xác các tài khoản chưa kết nối (ưu tiên hồ sơ chính của từng email), tự động kiểm tra ngầm các khóa cục bộ sẵn có (tự nạp nếu đang có `PRO`/`ULTRA`, đánh dấu đã bỏ qua nếu là `FREE`/`403`), và phân loại các hồ sơ còn lại theo mức độ dấu hiệu gói trả phí (`Rất cao` / `Có Google One` / `Chưa rõ`).
- **AC-2:** Cho trước một hoặc nhiều hồ sơ trình duyệt ứng viên chưa xác thực, Khi kích hoạt kiểm tra hồ sơ (đơn lẻ hoặc hàng loạt nhóm ứng viên), Thì hệ thống tạo cổng lắng nghe phản hồi độc lập cho từng hồ sơ và khởi chạy trực tiếp đúng thư mục `Profile` của trình duyệt đó kèm sẵn gợi ý email đăng nhập mà không làm đứt phiên chờ của các tab khác.
- **AC-3:** Cho trước người dùng xác nhận ủy quyền trên cửa sổ hồ sơ trình duyệt đang kiểm tra, Khi hệ thống nhận mã phản hồi và kiểm tra trực tiếp gói thuê bao trên máy chủ, Thì nếu tài khoản có gói `PRO` hoặc `ULTRA` hệ thống tự động lưu vào toàn bộ kho đồng bộ và nạp ngay hạn mức; ngược lại nếu tài khoản là `FREE` hoặc bị từ chối `403` hệ thống **tự động bỏ qua không lưu vào kho** và lưu trạng thái đã kiểm tra để không làm phiền lại.
- **AC-4:** Cho trước giao diện trung tâm điều khiển, Khi người dùng mở mục Quét Profile Trình duyệt, Thì giao diện hiển thị bảng ứng viên rõ ràng (Trình duyệt, Profile, Email, Mức nghi vấn Pro, Kết quả kiểm tra), cho phép bấm kiểm tra từng dòng hoặc bấm 1 nút mở kiểm tra toàn bộ nhóm nghi vấn cao và tự động cập nhật bảng tài khoản ngay khi phát hiện gói `PRO`.

## Clarifications & Open Questions
- Resolved: Người dùng đã xác nhận triển khai giải pháp quét toàn bộ tài khoản trình duyệt hiện có và tự động lọc nạp tài khoản có gói Pro.
