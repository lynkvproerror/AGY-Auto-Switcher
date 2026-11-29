# Spec: AS OAuth Booster & Clickable Native OAuth Upgrade
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-29`

## Objective (What & Why)
- **What:** Hệ thống nâng cấp toàn diện cho AS Auto Switcher v1.5.10 gồm: (1) Mở khóa trực tiếp nhãn `[Cần OAuth]` trên mọi thẻ tài khoản trong cửa sổ ứng dụng gốc thành nút bấm thật có thể nhấp chuột trực tiếp, kết hợp dịch vụ đón sự kiện nền tự động bật trình duyệt đăng nhập điền sẵn email đó; và (2) Bảng điều khiển trực quan hỗ trợ đăng nhập 1-click, dán đường dẫn phản hồi, nạp hàng loạt phiên dài hạn qua máy chủ trung gian, đồng bộ chéo các kho và dọn sạch thẻ nháp rác.
- **Why:** Giải quyết triệt để vấn đề nhãn `[Cần OAuth]` trên giao diện gốc bị khóa cứng dưới dạng văn bản tĩnh không thể nhấp chuột, giúp người dùng bấm thẳng vào `[Cần OAuth]` ngay trên thẻ tài khoản trong ứng dụng (hoặc trên bảng điều khiển) để ủy quyền Google OAuth lấy `refresh_token` tức thì mà không phải đăng nhập thủ công vào Antigravity.
- **Target Users:** Người vận hành AS Auto Switcher trên Windows muốn bấm trực tiếp nút `[Cần OAuth]` trên từng thẻ tài khoản để xác thực nhanh qua trình duyệt.

## Boundaries
- **Always do:** Chạy kiểm thử tự động trước khi đánh dấu hoàn thành; bảo toàn nguyên vẹn tệp nhị phân gốc `AS_Auto_Switcher.exe` (chỉ xuất bản nâng cấp sang tệp riêng `AS_Auto_Switcher_Pro.exe`); bảo toàn mã hóa UTF-8; kiểm tra mã chống giả mạo `state`.
- **Ask first:** Thay đổi phá vỡ định dạng tệp tài khoản của AS Auto Switcher, xóa tài khoản đã có phiên xác thực hợp lệ, hoặc cài đặt thêm thư viện bên ngoài.
- **Never do:** Nhúng cứng khóa bí mật máy khách vào tệp mã nguồn; ghi đè làm hỏng tệp nhị phân gốc `AS_Auto_Switcher.exe`; bỏ qua bài kiểm thử thất bại.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Cho trước công cụ đang chạy và kết nối tới thư mục kho của AS Auto Switcher, Khi người dùng bấm bắt đầu đăng nhập qua trình duyệt (hoặc sao chép liên kết ủy quyền sang trình duyệt khác) và hoàn tất cấp quyền hợp lệ khớp mã `state`, Thì hệ thống tự động đổi mã ủy quyền lấy phiên dài hạn (`refresh_token`), truy vấn đúng địa chỉ email và ghi tệp tài khoản sẵn sàng hoạt động (`[✓ Đã OAuth]`) vào tất cả các thư mục kho đích đã chọn.
- **AC-2:** Cho trước một phiên chờ ủy quyền đang mở, Khi phản hồi nhận về có mã `state` sai lệch, thiếu mã ủy quyền hoặc máy chủ ủy quyền không cấp `refresh_token`, Thì hệ thống từ chối lưu tệp, giữ nguyên dữ liệu kho hiện tại và trả về thông báo hướng dẫn khắc phục rõ ràng bằng tiếng Việt.
- **AC-3:** Cho trước người dùng có một hoặc nhiều chuỗi `refresh_token` rời (hoặc dữ liệu xuất từ công cụ quản lý khác) kèm tùy chọn máy chủ trung gian, Khi người dùng thực hiện nạp hàng loạt, Thì hệ thống làm mới từng phiên, xác thực địa chỉ email thực tế, lưu các tài khoản hợp lệ vào kho AS Auto Switcher và thống kê chi tiết số lượng thành công/lỗi.
- **AC-4:** Cho trước thư mục kho đang chứa lẫn lộn các tài khoản đã có phiên hợp lệ và các thẻ nháp chưa xác thực (`[Cần OAuth]`) hoặc chuỗi email rác quét từ trình duyệt, Khi người dùng bấm dọn dẹp thẻ nháp chưa xác thực, Thì toàn bộ thẻ nháp chưa có phiên và chuỗi rác bị xóa sạch trong khi bảo toàn 100% các tài khoản đã có phiên hợp lệ.
- **AC-5:** Cho trước bộ nhị phân AS Auto Switcher gốc nằm trong thư mục công cụ, Khi công cụ bổ trợ khởi chạy, Thì công cụ tự động nạp thông số máy khách trực tiếp lúc chạy mà không lưu cứng bất kỳ chuỗi bí mật nào trong mã nguồn, đồng thời xuất định dạng tệp tương thích 100% với cả chế độ chạy trực tiếp và chế độ cô lập dữ liệu của AS Auto Switcher.
- **AC-6:** Cho trước cửa sổ ứng dụng AS Auto Switcher bản nâng cấp (`Pro`) đang hiển thị các thẻ tài khoản ở trạng thái `[Cần OAuth]`, Khi người dùng nhấp chuột trực tiếp vào nút `[Cần OAuth]` trên thẻ của một email (hoặc bấm nút `[🔑 OAuth]` của email đó trên giao diện Web), Thì nút `[Cần OAuth]` nhận thao tác nhấp chuột như nút bấm thật, dịch vụ nền tự động bắt sự kiện và mở ngay trang ủy quyền Google trên trình duyệt với tham số gợi ý sẵn đúng địa chỉ email đó (`login_hint`), không can thiệp khi người dùng bấm chuyển đổi trên các thẻ đã có phiên hợp lệ.

## Clarifications & Open Questions
- [x] Clarified: Người dùng yêu cầu giải quyết triệt để để chính nút `[Cần OAuth]` có thể bấm được trực tiếp và tự động kích hoạt luồng đăng nhập OAuth lấy `refresh_token` cho tài khoản đó.
- [x] Clarified: Bảo toàn nguyên vẹn tệp gốc `release_pkg/bin/AS_Auto_Switcher.exe`, xuất bản nhị phân đã mở khóa nút bấm sang `release_pkg/bin/AS_Auto_Switcher_Pro.exe` và đóng gói trình khởi chạy hợp nhất `Chay-AS-Auto-Pro.bat` tự động chạy song hành giao diện Pro + dịch vụ nền đón sự kiện click `[Cần OAuth]`.
