# Spec: Streamlined Control Center And Auto Prime

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-03`

## Objective (What & Why)
- **What:** Tinh gọn toàn diện bố cục bảng điều khiển trung tâm và tự động hóa hoàn toàn cơ chế mồi đồng hồ chu kỳ hạn mức: loại bỏ nút mồi đồng hồ thủ công và thanh hiển thị đường dẫn kho lưu trữ dư thừa; tự động kích hoạt ngầm đồng hồ đếm ngược ngay tại mọi điểm vòng đời tài khoản (thêm mới, nạp hàng loạt, bật lại, mở khóa xác minh, chạm mốc làm mới hạn mức và chuyển đổi tài khoản); đồng thời gom ba công cụ quản trị đầu vào (thêm tài khoản một chạm, nạp danh sách mã khôi phục, quét hồ sơ trình duyệt) lên thanh công cụ ngay đầu bảng danh sách tài khoản dưới dạng ngăn kéo thông minh chỉ mở khi cần dùng.
- **Why:** Trước đây nút mồi đồng hồ thủ công và thanh đường dẫn kho lưu trữ gây rối mắt ở đầu trang, bảng quét hồ sơ trình duyệt luôn chiếm diện tích lớn dù không sử dụng, còn hai khung thêm tài khoản và nạp mã hàng loạt lại bị đẩy xuống tận cuối trang bên dưới danh sách dài hàng chục tài khoản khiến thao tác bất tiện.
- **Target Users:** Người vận hành dàn nhiều tài khoản trả phí muốn giao diện điều hành gọn gàng, tập trung ngay vào tài khoản đang chạy và bảng xếp hạng ưu tiên, tự động hóa hoàn toàn việc giữ nhịp đồng hồ làm mới hạn mức và mở nhanh các công cụ thêm/quét tài khoản ngay tầm mắt khi cần.

## Boundaries
- **Always do:** Tự động kích hoạt đồng hồ chu kỳ ngầm có gom nhóm chống trùng lặp cho các tài khoản trả phí đang bật tại mọi sự kiện thay đổi trạng thái hoặc thêm mới; ẩn gọn toàn bộ nội dung chi tiết của ba công cụ thêm tài khoản, nạp hàng loạt và quét trình duyệt khi không sử dụng nhưng vẫn hiển thị huy hiệu thông báo thông minh khi có ứng viên tiềm năng hoặc phiên đăng nhập đang chờ; đặt thanh mở nhanh ba công cụ ngay phía trên bảng danh sách tài khoản; bảo toàn đầy đủ mã hóa ký tự tiếng Việt chuẩn xác và chạy toàn bộ kiểm thử tự động trước khi hoàn tất.
- **Ask first:** Xóa bỏ hoàn toàn tính năng quét hồ sơ trình duyệt hoặc thay đổi quy tắc xếp hạng ưu tiên cốt lõi.
- **Never do:** Đưa địa chỉ thư điện tử cá nhân, đường dẫn máy cục bộ hoặc khóa bảo mật thực tế vào kho mã nguồn; hiển thị lại thanh đường dẫn thư mục lưu trữ hoặc nút mồi đồng hồ thủ công trên giao diện.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given người dùng mở bảng điều khiển trung tâm, When trang tải xong, Then thanh đường dẫn thư mục lưu trữ và nút bấm mồi đồng hồ thủ công hoàn toàn không còn xuất hiện, nhường chỗ cho khu vực tài khoản đang hoạt động và bảng xếp hạng ưu tiên hiển thị gọn gàng ngay tầm mắt đầu trang.
- **AC-2:** Given một tài khoản trả phí hợp lệ vừa được thêm mới, nạp hàng loạt, bật hoạt động trở lại, mở khóa xác minh, làm mới sau khi hết hạn đếm ngược hoặc vừa trở thành ứng viên dự phòng hàng đầu sau khi chuyển tài khoản, When sự kiện đó hoàn tất, Then tiến trình nền tự động kiểm tra và mồi ngầm đồng hồ chu kỳ tuần cùng nhóm dự phòng ngắn hạn mà người dùng không cần bấm bất kỳ nút mồi thủ công nào.
- **AC-3:** Given thanh tiêu đề của bảng danh sách tài khoản ở ngay phần trên giao diện, When người dùng cần thêm tài khoản một chạm, nạp danh sách mã khôi phục hoặc quét hồ sơ trình duyệt, Then người dùng thấy ngay ba nút công cụ nằm trên đầu bảng danh sách tài khoản và khi bấm vào nút nào thì ngăn nội dung tương ứng mở ra ngay bên trên bảng danh sách (hoặc thu gọn lại khi bấm đóng / bấm lặp lại).
- **AC-4:** Given người dùng đang theo dõi bảng điều khiển ở trạng thái vận hành bình thường và không mở ngăn công cụ, When hệ thống quét nền phát hiện có ứng viên tiềm năng chưa kết nối hoặc có phiên chờ xác nhận đăng nhập, Then toàn bộ bảng chi tiết và biểu mẫu nhập liệu vẫn giữ trạng thái ẩn gọn không chiếm chỗ, chỉ hiển thị huy hiệu số lượng thông minh trên nút công cụ (hoặc tự bung đúng ngăn đăng nhập khi đang có phiên chờ phản hồi).

## Clarifications & Open Questions
- Toàn bộ 5 góp ý trực tiếp trên giao diện đã xác định rõ từng phần tử cần ẩn bỏ, tự động hóa và tái bố cục lên đầu khu vực danh sách tài khoản; không còn điểm mơ hồ cần hỏi lại.
