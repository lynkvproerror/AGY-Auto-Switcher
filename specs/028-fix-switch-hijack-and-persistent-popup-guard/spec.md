# Spec: Khắc Phục Lỗi Nút Chuyển Bị Ghi Đè Ngược & Sửa Nhận Diện Tự Tắt Popup Onboarding Liên Tục

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-01`

## Objective (What & Why)
- **What:** Khắc phục triệt để 2 lỗi thực tế vừa phát hiện qua nhật ký hệ thống: (1) nút `[⚡ Chuyển]` trên bảng tài khoản bị chậm phản hồi (do chờ cổng rảnh trước khi đổi nóng + nguy cơ rớt cú nhấp khi bảng tự vẽ lại mỗi 2 giây) và sau khi chuyển xong 40 giây bị tiến trình ngầm `onTokenRefreshed` của dịch vụ ngôn ngữ ghi đè khóa cũ ngược vào kho hệ thống làm trôi mất tài khoản vừa chuyển; (2) hộp thoại `"One last thing before getting started…"` vẫn còn hiện do thư viện trợ năng `.NET UIA` ánh xạ thẻ tiêu đề `<h2>` thành kiểu `ControlType.Text` (`loc=heading`) thay vì `ControlType.Heading`, cộng thêm việc hộp thoại có thể bật trễ hàng phút sau khi đổi nóng.
- **Why:** Đảm bảo bấm `[⚡ Chuyển]` ăn ngay lập tức (`<1s` khi đổi nóng), không bao giờ bị dịch vụ nền kéo ngược về tài khoản cũ, và hộp thoại onboarding bị tự động tắt ngầm trong vòng `<= 1 giây` bất kể xuất hiện ngay hay xuất hiện trễ nhiều phút sau đó.
- **Target Users:** Người vận hành bấm chuyển tài khoản trực tiếp hoặc chạy tự động trên giao diện điều khiển.

## Boundaries
- **Always do:** Kiểm tra chữ ký `writer_id` (`agy-purego-...`) để phân biệt thao tác của hệ thống chuyển đổi với thao tác ghi đè nền của luồng làm mới khóa cũ; duy trì bộ canh hộp thoại chạy ngầm liên tục không tốn tài nguyên; khóa vẽ lại bảng trong lúc người dùng đang nhấn chuột.
- **Ask first:** Khởi động lại toàn bộ cửa sổ ứng dụng chính (không thực hiện).
- **Never do:** Cho phép luồng làm mới khóa cũ trong bộ nhớ tự ý lật ngược tài khoản vừa bấm chuyển; bấm nhầm vào các nút `Continue` ngoài hộp thoại điều khoản.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Cho trước người dùng vừa chuyển sang tài khoản `B` (được đóng dấu `writer_id` của bộ chuyển đổi), Khi luồng nền cũ của dịch vụ ngôn ngữ tự động làm mới khóa của tài khoản `A` và ghi đè `writer_id` lạ vào kho chứng chỉ hệ thống, Thì bộ đối soát phát hiện chữ ký `writer_id` không phải của bộ chuyển đổi và lập tức khôi phục lại tài khoản `B` thay vì chấp nhận bị kéo ngược về `A`.
- **AC-2:** Cho trước người dùng bấm nút `[⚡ Chuyển]` trên một dòng tài khoản, Khi thao tác kích hoạt, Thì giao diện không làm rớt cú nhấp khi đang cập nhật bảng, nút hiển thị ngay `⏳ Đang chuyển...`, và hệ thống thực hiện đổi nóng trực tiếp không bị chặn chờ bởi bộ đếm lệnh con trước bước đổi nóng.
- **AC-3:** Cho trước hộp thoại `"One last thing before getting started…"` bật lên ở bất kỳ thời điểm nào (ngay lập tức hoặc trễ nhiều phút sau khi đổi nóng), Khi tiêu đề `<h2>` được hệ thống trợ năng báo về dưới kiểu `ControlType.Text` (`LocalizedControlType = heading`) nằm trong khung hộp thoại chứa mô tả điều khoản, Thì bộ canh nền liên tục phát hiện và kích hoạt `Invoke()` lên nút `Continue` trong vòng `~1 giây` để tự đóng hộp thoại.

## Clarifications & Open Questions
- Resolved: Đã xác minh trực tiếp nguyên nhân gốc từ nhật ký `12:08:52 -> 12:09:34` (`writer_id` trong WinCred) và kết quả quét kiểu `ControlType.Text | loc=heading` của `.NET UIA`.
