# Spec: Minimalist Control Center UI

- **Status:** `completed`
- **Profile:** `ui`
- **Created:** `2026-12-16`

## Objective (What & Why)
- **What:** Tối giản toàn diện hệ thống nút bấm, công tắc và thanh trạng thái trên cả bốn khu vực chính của bảng điều khiển trung tâm (thanh đầu trang, khung tài khoản đang dùng, khung cấu hình tự động luân chuyển và thanh công cụ danh sách tài khoản) về bố cục một dòng gọn nhẹ, loại bỏ hoàn toàn các nút trùng lặp chức năng nhưng vẫn bảo toàn một trăm phần trăm tính năng điều khiển.
- **Why:** Giao diện hiện tại dàn trải gần ba mươi nút và nhãn rời rạc với nhiều đoạn mô tả nhiều dòng, tám nút chọn mốc phần trăm trùng lặp ngay cạnh hộp tăng giảm số, hai khung hộp lớn ở đáy thẻ tài khoản đang dùng và ba nút thêm tài khoản tách rời khiến mật độ hiển thị nặng nề và rối mắt.
- **Target Users:** Người dùng vận hành trình điều phối tài khoản hằng ngày muốn bảng điều khiển thoáng, gọn trên một tầm nhìn, ít nút bấm thừa nhưng vẫn thao tác một chạm nhanh và xem giải thích chi tiết qua chú thích trỏ chuột.

## Boundaries
- **Always do:** Giữ nguyên một trăm phần trăm khả năng điều khiển, khả năng truy cập bàn phím, chú thích giải thích khi rê chuột và khả năng tự co giãn không tràn ngang trên cả màn hình hẹp lẫn màn hình rộng; kiểm chứng bằng cả bộ kiểm thử tự động lẫn kiểm tra trực quan trên trình duyệt thực tế; bảo toàn mã hóa UTF-8.
- **Ask first:** Bất kỳ thay đổi nào xóa bỏ tính năng nghiệp vụ thay vì gom gọn giao diện.
- **Never do:** Giữ lại tám nút chọn mốc phần trăm trùng lặp cạnh ô tăng giảm; hiển thị nhãn tự động lưu tĩnh gây nhiễu khi không có thao tác sửa cấu hình; làm gãy các luồng đóng mở ngăn kéo thêm tài khoản hoặc luồng chuyển đổi gói.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Thanh đầu trang một hàng gọn không dòng mô tả dài):** Cho trước người dùng mở bảng điều khiển trung tâm, Khi thanh đầu trang hiển thị, Thì dòng mô tả phụ dài được loại bỏ, chấm trạng thái hoạt động và nhãn thống kê tổng hợp nằm gọn cùng hàng với tên ứng dụng, và hai nút tự khởi động cùng hệ điều hành và thu xuống khay hệ thống thu gọn thành nút chip ngắn gọn ở góc phải.
- **AC-2 (Khung tài khoản đang dùng rút gọn nút thao tác và gộp dải trạng thái đáy):** Cho trước khung tài khoản đang dùng hiển thị thông tin phiên hiện tại, Khi người dùng quan sát khu vực nút và trạng thái bảo vệ, Thì hai nút hành động chính ở góc trên mang nhãn ngắn gọn rõ nghĩa, và hai hộp trạng thái lớn ở đáy được gộp thành một dải chân trang mảnh duy nhất chỉ hiển thị nút kích hoạt đồng bộ khi thật sự có bản chờ áp dụng.
- **AC-3 (Khung tự động luân chuyển một dòng và loại bỏ tám nút mốc phần trăm thừa):** Cho trước khung cấu hình tự động luân chuyển hiển thị trên màn hình, Khi người dùng xem hoặc thay đổi thiết lập, Thì bốn ô công tắc hiển thị gọn một dòng với giải thích chuyển vào chú thích trỏ chuột, nhãn trạng thái lưu ẩn tĩnh và chỉ hiện thoáng qua khi vừa lưu, bốn thẻ chọn loại gói bỏ ký hiệu đánh dấu lặp thừa, tám nút mốc phần trăm cố định được gỡ bỏ hoàn toàn và ba cụm chọn chiến lược ưu tiên cùng hai ô tăng giảm ngưỡng giờ và ngưỡng tuần nằm gọn trên một hàng không tràn ngang.
- **AC-4 (Thanh công cụ danh sách tài khoản gom ba nút thêm thành một nút mở ngăn kéo đa ngăn):** Cho trước khu vực danh sách tài khoản hiển thị thanh công cụ, Khi người dùng nhìn vào thanh công cụ chính hoặc bấm thêm tài khoản, Thì ba nút thêm rời bên ngoài được gom thành một nút thêm tài khoản duy nhất (tự kèm huy hiệu số lượng khi phát hiện tài khoản khả dụng trong trình duyệt), và khi mở ngăn kéo công cụ người dùng chuyển đổi mượt giữa ba chế độ ủy quyền nhanh, nạp mã khóa và quét trình duyệt ngay bên trong thanh chuyển ngăn của ngăn kéo.

## Clarifications & Open Questions
- [x] Clarified: Người dùng đã chọn phương án tối giản gọn một dòng và bỏ nút thừa (bỏ tám nút mốc phần trăm cạnh ô tăng giảm, thu bốn ô công tắc về một dòng kèm chú thích trỏ chuột, gom ba nút thêm tài khoản thành một nút mở ngăn kéo có chuyển ngăn bên trong, thu gọn thanh đầu trang và gộp hai hộp trạng thái đáy) và phê duyệt thiết kế chi tiết cho cả bốn khu vực.
