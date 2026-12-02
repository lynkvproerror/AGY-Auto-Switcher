# Spec: Account Verify Detection And Launcher

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-03`

## Objective (What & Why)
- **What:** Tự động phát hiện yêu cầu xác minh bảo mật tài khoản từ máy chủ, trích xuất đường dẫn xác minh chính thức mới nhất, hiển thị rõ trạng thái chờ xác minh kèm nút bấm một chạm trên bảng điều khiển để mở đường dẫn đó trực tiếp trong đúng hồ sơ trình duyệt gốc của tài khoản, và tự động kiểm tra mở khóa lại hạn mức ngay sau khi người dùng xác minh xong.
- **Why:** Khi tài khoản trả phí bị máy chủ bật cờ yêu cầu xác minh bảo mật tạm thời, các giao diện đọc hạn mức và gọi mô hình đều bị chặn mã 403 làm bảng điều khiển hiển thị 0%; người dùng cần một nút thao tác trực tiếp để mở đúng hồ sơ trình duyệt chứa tài khoản đó vào thẳng trang xác minh chính chủ thay vì phải tự dò tìm hồ sơ và đường dẫn thủ công.
- **Target Users:** Người quản trị dàn nhiều tài khoản gặp trạng thái yêu cầu xác minh bảo mật khi vừa nâng cấp gói hoặc đăng nhập đa phiên muốn mở khóa lại 100% hạn mức nhanh chóng trong vài giây.

## Boundaries
- **Always do:** Lấy đường dẫn xác minh mới nhất ngay tại thời điểm bấm nút để mã phiên trên đường dẫn không bị hết hạn; ưu tiên mở trong đúng hồ sơ trình duyệt đang đăng nhập tài khoản đó (rơi về trình duyệt mặc định nếu không tìm thấy hồ sơ khớp); tự động kiểm tra nền sau khi mở để cập nhật lại hạn mức ngay khi xác minh hoàn tất; chạy kiểm thử tự động đầy đủ trước khi hoàn tất; giữ nguyên mã hóa UTF-8.
- **Ask first:** Tự động can thiệp nhập liệu trên trang xác minh của trình duyệt (người dùng tự xác nhận trên giao diện trình duyệt chính thức), hoặc thêm thư viện bên ngoài mới.
- **Never do:** Đưa email cá nhân, đường dẫn cục bộ hoặc khóa bí mật vào kho mã nguồn; mở các đường dẫn không thuộc tên miền xác thực chính thức của nhà cung cấp.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given phản hồi kiểm tra điều kiện hoặc phản hồi lỗi 403 từ máy chủ chứa lý do yêu cầu xác minh tài khoản kèm đường dẫn xác minh chính thức, When hệ thống làm mới hạn mức tài khoản đó, Then hệ thống trích xuất và lưu chính xác đường dẫn xác minh, đánh dấu trạng thái cần xác minh và hiển thị thông báo chờ xác minh thay vì thanh 0% gây hiểu nhầm.
- **AC-2:** Given một tài khoản đang ở trạng thái cần xác minh và có hồ sơ trình duyệt cục bộ trùng khớp email trên máy, When người dùng bấm nút mở xác minh trên dòng tài khoản đó, Then hệ thống làm mới để lấy đường dẫn xác minh còn hạn mới nhất, mở đường dẫn đó trực tiếp trong đúng hồ sơ trình duyệt của tài khoản (hoặc trả về thông báo đã mở khóa ngay nếu tài khoản vừa được xác minh xong trước đó).
- **AC-3:** Given người dùng vừa bấm nút mở xác minh và trình duyệt đã được bật lên, When người dùng hoàn tất bước xác nhận trên trình duyệt trong vòng theo dõi ngắn hạn, Then tiến trình theo dõi nền tự động phát hiện tài khoản hết lỗi 403, cập nhật ngay hạn mức thực tế (100%) lên bảng điều khiển và tự động mồi đồng hồ đếm ngược chu kỳ mới mà không cần bấm làm mới thủ công.
- **AC-4:** Given bảng điều khiển trung tâm hiển thị danh sách tài khoản, When có một hoặc nhiều tài khoản đang cần xác minh, Then dòng tài khoản đó hiển thị nút bấm mở xác minh nổi bật ở cột thao tác, thanh tổng kết báo rõ số lượng tài khoản cần xác minh, và phản hồi hiển thị rõ tên trình duyệt · hồ sơ vừa được mở.

## Clarifications & Open Questions
- Đã xác minh trực tiếp cấu trúc phản hồi từ máy chủ:
  - Đường dẫn xác minh xuất hiện tại cả `ineligibleTiers[].validationUrl` và `error.details[].metadata.validation_url` / `links[].url` (chỉ chấp nhận giao thức `https://` thuộc tên miền `accounts.google.com` hoặc `google.com`).
  - Tham số `plt` trong đường dẫn có thời hạn ngắn nên việc lấy lại đường dẫn tươi mới ngay khi bấm nút đảm bảo mở trang thành công 100%.
