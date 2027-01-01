# Spec 099: Ngăn chặn treo cổng 18990 và vòng xoáy khởi động lại của Watchdog
- **Status:** `completed`
- **Profile:** `refactor`

## Objective (What / Why)

Trong quá trình vận hành dài ngày, tiến trình điều khiển trên cổng cục bộ `18990` từng ghi nhận `97` lần bị bộ giám sát (watchdog) cưỡng chế dừng với thông báo treo `/api/status` (riêng ngày `2026-12-31` có `52` lần dừng/khởi động lại liên tiếp trong 88 phút, nhiều lần chỉ `28–40` giây sau khi vừa khởi động) dù không hề có lỗi crash/panic. Nguyên nhân kết hợp gồm: kiểm tra tự khởi động Windows chạy lệnh hệ thống không giới hạn thời gian khi đang giữ khóa trạng thái, `/api/status` đọc lặp lại toàn bộ kho tài khoản và tệp lưu trữ giao diện `8.4 MB` mỗi 2 giây dưới khóa độc quyền, bộ đệm giới hạn thời gian làm rò tác vụ nền, và bộ giám sát thiếu thời gian ân hạn khởi động, thiếu lý do lỗi, thiếu lưu dấu vết ngăn xếp trước khi dừng tiến trình, cũng như dừng nhầm theo tên tệp thực thi.

Mục tiêu là đảm bảo cổng `18990` phản hồi nhanh ổn định, không bao giờ bị khóa cứng bởi tác vụ nền hay I/O đĩa lặp lại, không rò tài nguyên khi phụ thuộc phản hồi chậm, không cắt luồng dữ liệu đang chạy do dừng nhầm lúc khởi động chậm, và tự lưu đầy đủ bằng chứng chẩn đoán nếu xảy ra treo thật.

## Boundaries

- **Trong phạm vi:** Tối ưu khóa và giới hạn thời gian cho mô-đun tự khởi động; bộ nhớ đệm theo siêu dữ liệu tệp (size/mtime + vô hiệu hóa khi ghi) cho kho tài khoản và trạng thái cầu nối giao diện; gộp yêu cầu đồng thời (singleflight), chống rò bộ đếm giờ/goroutine, trả dữ liệu tạm cũ có gắn cờ độ trễ khi phụ thuộc bị nghẽn, và xuất dấu vết ngăn xếp chỉ cho kết nối loopback; nâng cấp logic dò sức khỏe, thời gian ân hạn khởi động, ghi log nguyên nhân lỗi, giãn nhịp khi lặp lỗi, lưu dấu vết trước khi dừng, và ưu tiên dừng đúng tiến trình sở hữu cổng `18990`.
- **Ngoài phạm vi:** Không thay đổi dữ liệu hay xóa bất kỳ tài khoản nào trong `accounts_store/`; không thay đổi cổng mặc định `18990`; không cắt ngắn hoặc đặt timeout ghi toàn cục ảnh hưởng tới luồng truyền dữ liệu dài hạn `/cloudcode-pa/`; không hạ chuẩn kiểm tra sức khỏe về chỉ kiểm tra kết nối rỗng không phản ánh trạng thái ứng dụng; không tách cổng proxy riêng trong đợt này.

## Acceptance Criteria (BDD)

- **AC-1 (Tự khởi động không gây khóa trạng thái và có timeout):**
  - Given tác vụ đăng ký/kiểm tra tự khởi động Windows bị treo hoặc mất nhiều thời gian thực thi
  - When giao diện hoặc bộ giám sát đọc trạng thái tự khởi động
  - Then thao tác đọc trạng thái trả về ngay lập tức không bị chờ theo tác vụ nền, và lệnh hệ thống bị hủy đúng hạn sau thời gian chờ tối đa mà không treo vô thời hạn.

- **AC-2 (Đọc danh sách/tổng quan tài khoản không đọc lặp lại tệp không đổi):**
  - Given kho tài khoản có nhiều tệp không thay đổi nội dung giữa các lần truy vấn liên tiếp
  - When đọc danh sách hoặc tổng quan tài khoản nhiều lần liên tiếp
  - Then hệ thống tái sử dụng dữ liệu đã phân tích sẵn thay vì đọc và phân tích lại từ đĩa, đồng thời phản ánh ngay lập tức khi có tệp được thêm, sửa qua ứng dụng hoặc sửa trực tiếp trên đĩa.

- **AC-3 (Đọc trạng thái cầu nối giao diện không đọc lại tệp lưu trữ lớn khi không đổi):**
  - Given tệp lưu trữ giao diện trên đĩa giữ nguyên kích thước và thời gian sửa đổi
  - When kiểm tra trạng thái cầu nối nhiều lần liên tiếp
  - Then kết quả trả về từ bộ nhớ đệm mà không đọc lại toàn bộ tệp lớn vào RAM, và tự cập nhật ngay khi tệp lưu trữ, tệp sao lưu hoặc tệp tạm thay đổi.

- **AC-4 (API trạng thái chống treo, chống rò tài nguyên và hỗ trợ chẩn đoán loopback):**
  - Given một phụ thuộc con bên trong bị chậm hoặc kẹt lâu, hoặc nhiều yêu cầu trạng thái đến đồng thời
  - When gọi truy vấn trạng thái hệ thống
  - Then các yêu cầu được gộp xử lý chung không làm tích tụ tác vụ nền hay bộ đếm giờ rò rỉ, API trả về nhanh dữ liệu hợp lệ gần nhất kèm thông tin trạng thái cũ nếu vượt ngưỡng chờ (hoặc gắn cờ không khỏe nếu kẹt kéo dài), và điểm truy cập dấu vết ngăn xếp chỉ chấp nhận kết nối cục bộ loopback.

- **AC-5 (Giữ nguyên hợp đồng phát hiện treo thật và bảo toàn luồng SSE dài hạn):**
  - Given máy chủ chỉ mở cổng rỗng hoặc trả thành công ở kiểm tra tĩnh nhưng API trạng thái bị treo hoàn toàn
  - When bộ giám sát thực hiện dò sức khỏe
  - Then bộ giám sát vẫn phát hiện không khỏe kèm lý do lỗi cụ thể (`timeout`, `econnrefused`, `http_5xx`, `status_stale`), đồng thời cấu hình máy chủ HTTP không đặt giới hạn ghi toàn cục làm gián đoạn luồng streaming dài hạn.

- **AC-6 (Chống bão khởi động lại, lưu bằng chứng trước khi dừng và dừng đúng tiến trình):**
  - Given tiến trình mới khởi động còn đang nạp chưa mở cổng, hoặc liên tiếp gặp sự cố treo cần thu hồi
  - When bộ giám sát đánh giá điều kiện dừng và khởi động lại
  - Then hệ thống tôn trọng thời gian ân hạn khởi động đối với lỗi chưa mở cổng, ghi rõ lý do lỗi và lưu dấu vết ngăn xếp vào thư mục log trước khi dừng, áp dụng giãn nhịp chống dừng liên hoàn, và ưu tiên dừng đúng tiến trình sở hữu cổng/khóa chính thay vì dừng tràn lan tiến trình phụ.

## Clarified Decisions

- Không có câu hỏi mở `[NEEDS CLARIFICATION]`; toàn bộ yêu cầu đã được xác định từ bằng chứng log thực tế và chấp thuận triển khai của người vận hành.
