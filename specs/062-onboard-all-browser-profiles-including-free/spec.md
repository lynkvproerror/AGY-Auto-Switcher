# Spec: Onboard All Browser Profiles Including Free
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-17`

## Objective (What & Why)
- **What:** Hỗ trợ tự động thu nạp toàn bộ các hồ sơ trình duyệt cá nhân chưa có trong kho tài khoản của ứng dụng điều phối — bao gồm cả những tài khoản chưa đăng ký gói trả phí (gói miễn phí) và những tài khoản đang chờ xác minh bảo mật một lần — ngay cả khi bộ lọc luân chuyển tự động hiện tại chỉ đang bật riêng nhóm gói cao cấp.
- **Why:** Trước đây, bộ quét trình duyệt và luồng xác thực theo hồ sơ gắn chặt việc cho phép lưu tài khoản vào kho với nút bật/tắt loại gói dùng cho luân chuyển tự động; khi người dùng chỉ bật gói cao cấp để ưu tiên chạy chính, toàn bộ hồ sơ gói miễn phí hoặc đang chờ xác minh đều bị bỏ qua và không thể nạp vào kho quản lý tập trung.
- **Target Users:** Người dùng muốn gom toàn bộ hồ sơ Gmail cá nhân trên trình duyệt máy vào kho quản lý tập trung của AGY Auto Switcher (kể cả tài khoản miễn phí) mà không làm xáo trộn cấu hình ưu tiên gói đang chạy.

## Boundaries
- **Always do:** Chạy đầy đủ kiểm thử tự động trước khi triển khai; giữ nguyên cấu hình ưu tiên gói luân chuyển hiện tại của người dùng; bảo toàn tuyệt đối các phiên tác nhân đang hoạt động.
- **Ask first:** Bất kỳ thao tác xóa hồ sơ trình duyệt hoặc thay đổi mật khẩu tài khoản.
- **Never do:** Không tự động bật cờ luân chuyển sang gói miễn phí khi người dùng đang khóa luân chuyển ở gói cao cấp, và không vượt hoặc can thiệp bất kỳ thử thách chống tự động hóa nào.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given cấu hình luân chuyển tự động đang tắt nhóm gói miễn phí nhưng trên máy có các hồ sơ trình duyệt đi kèm mã làm mới hợp lệ tại các thư mục lưu trữ cục bộ (gồm cả tài khoản miễn phí và tài khoản miễn phí chờ xác minh một lần), When kích hoạt quét nạp toàn bộ hồ sơ không phân biệt loại gói, Then toàn bộ các tài khoản hợp lệ đó được tự động lưu ngay vào kho tài khoản và đồng bộ hạn mức mà không cần mở cửa sổ trình duyệt.
- **AC-2:** Given trên trình duyệt vẫn còn các hồ sơ Gmail cá nhân chưa từng cấp mã làm mới cục bộ và chỉ đang ở gói miễn phí, When kích hoạt luồng mở xác thực cho mọi hồ sơ (kể cả gói miễn phí), Then ngay sau khi người dùng hoặc trình điều khiển hoàn tất bước chấp thuận quyền trên đúng hồ sơ trình duyệt gốc, tài khoản gói miễn phí đó được lưu thẳng vào kho thay vì bị loại bỏ.
- **AC-3:** Given người dùng mở ngăn Quét Trình duyệt trên giao diện điều khiển, When bấm nút nạp toàn bộ hồ sơ (kể cả gói miễn phí), Then hệ thống tự động nạp trước mọi hồ sơ đã có mã cục bộ và mở xác thực cho các hồ sơ còn lại để thu nạp trọn vẹn vào bảng danh sách tài khoản.

## Clarifications & Open Questions
- Yêu cầu đã rõ ràng 100%: thu nạp toàn bộ hồ sơ trình duyệt chưa có trong AGY (kể cả tài khoản gói Free), không còn câu hỏi mở.
