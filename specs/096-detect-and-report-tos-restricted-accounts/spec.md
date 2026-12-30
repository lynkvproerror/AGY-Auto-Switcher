# Spec: Detect And Report Tos Restricted Accounts
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-30`

## Objective (What & Why)
- **What:**
  1. Tự động phát hiện chính xác các tài khoản bị Google hạn chế quyền truy cập Antigravity do vi phạm Điều khoản Dịch vụ (`Your access to Google Antigravity has been restricted` / `TOS_VIOLATION`), kể cả khi các truy vấn đọc hạn mức thông thường vẫn trả về `200 OK` và kể cả khi tài khoản đang ở trạng thái bật (`on`) hay tạm tắt (`off`).
  2. Loại bỏ hoàn toàn các tài khoản bị hạn chế ToS khỏi luồng luân chuyển tự động/thủ công, khỏi bộ mồi đồng hồ chu kỳ, khỏi phép cộng tổng hạn mức khả dụng, tự động sơ tán nếu tài khoản đang giữ phiên hoạt động và giữ bền vững cờ lỗi sau khi chuyển dự phòng 403 thời gian thực.
  3. Báo cáo rõ ràng danh sách tài khoản bị khóa ToS trên giao diện điều khiển: hiển thị cảnh báo tổng hợp ngay đầu bảng danh sách, tô đỏ nổi bật chữ email và chỉ mục của từng dòng lỗi, gắn nhãn trạng thái khóa ToS kèm nút mở trang kháng nghị 1-Click đúng hồ sơ trình duyệt gốc, và luôn đẩy toàn bộ các tài khoản bị khóa ToS xuống vị trí cuối cùng của danh sách (nằm dưới cả nhóm tài khoản đang tạm tắt).
- **Why:** Khi Google khóa quyền sử dụng Antigravity của một tài khoản vì lý do ToS (`yocreatorhub@gmail.com`, `linh25002@gmail.com`, `lynkv.work@gmail.com`, ...), các điểm cuối đọc số dư hạn mức và danh sách mô hình vẫn trả về `200 OK` như tài khoản khỏe mạnh, trong khi mọi yêu cầu sinh nội dung đều bị chặn `403 PERMISSION_DENIED (TOS_VIOLATION)`. Nếu không kiểm tra cổng quyền Antigravity và giữ trạng thái khóa ToS riêng biệt, hệ thống sẽ xóa nhầm cờ `403` sau 300ms làm mới nền, gây lặp lỗi đổi tài khoản và khiến người dùng không biết tài khoản nào trong kho đã bị khóa vĩnh viễn trên Antigravity.
- **Target Users:** Người vận hành kho nhiều tài khoản Google Antigravity trên bảng điều khiển trung tâm.

## Boundaries
- **Always do:** Chạy kiểm thử tự động thực tế (`RED -> GREEN -> Verify`) trước khi hoàn tất từng tác vụ; bảo toàn mã hóa UTF-8 (`encoding="utf-8"`, `ensure_ascii=False`); đảm bảo bước kiểm tra quyền không tiêu tốn bất kỳ token sinh nội dung hay hạn mức nào của các tài khoản khỏe mạnh.
- **Ask first:** Thay đổi phá vỡ tương thích định dạng lưu trữ tài khoản hiện có, thêm thư viện ngoài hoặc xóa tự động tệp tài khoản của người dùng.
- **Never do:** Ghi lộ thông tin bí mật, bỏ qua kiểm thử lỗi, làm mờ dòng lỗi ToS như tài khoản tắt thông thường hoặc để tài khoản bị khóa ToS xen lẫn phía trên các tài khoản còn dùng được / đang tạm tắt.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given một tài khoản trong kho bị Google hạn chế quyền truy cập Antigravity do vi phạm Điều khoản Dịch vụ (`TOS_VIOLATION` kèm đường dẫn kháng nghị), kể cả khi truy vấn đọc tóm tắt hạn mức vẫn trả về số liệu phần trăm bình thường và bất kể tài khoản đang bật hay tạm tắt, When hệ thống kiểm tra hoặc làm mới hạn mức, chạy mồi đồng hồ chu kỳ hoặc quét hồ sơ trình duyệt, Then tài khoản phải được đánh dấu chính xác ở trạng thái hạn chế ToS (giữ nguyên nhãn gói thuê bao thực tế, lưu thông điệp lỗi và đường dẫn kháng nghị) mà không làm hao hụt hạn mức của bất kỳ tài khoản khỏe mạnh nào.
- **AC-2:** Given một tài khoản đang phục vụ yêu cầu sinh nội dung hoặc đang là tài khoản hoạt động chính bị máy chủ trả về lỗi hạn chế ToS `403`, When hệ thống thực hiện chuyển đổi dự phòng và làm mới hạn mức nền ngay sau đó, Then phiên làm việc phải được chuyển sang tài khoản khỏe mạnh kế tiếp, sơ tán khỏi tài khoản bị khóa và giữ nguyên trạng thái hạn chế ToS bền vững (không bị ghi đè ngược lại thành tài khoản khỏe mạnh).
- **AC-3:** Given kho tài khoản có chứa tài khoản đang hoạt động, tài khoản khỏe mạnh, tài khoản chạm ngưỡng, tài khoản cần xác minh, tài khoản đang tạm tắt (`off`) và tài khoản bị hạn chế ToS (dù đang bật hay đang tắt), When hệ thống xuất danh sách xếp hạng mặc định hoặc người dùng bấm sắp xếp theo cột hạn mức trên giao diện, Then tất cả tài khoản bị hạn chế ToS phải bị loại khỏi danh sách ứng viên luân chuyển, không được cộng vào tổng hạn mức khả dụng và luôn nằm ở vị trí cuối cùng của toàn bộ bảng (dưới cả tất cả các tài khoản đang tạm tắt).
- **AC-4:** Given trong kho có ít nhất một tài khoản bị hạn chế ToS, When người dùng mở hoặc làm mới bảng điều khiển trung tâm, Then khu vực đầu bảng danh sách phải hiển thị cảnh báo tổng hợp nêu rõ số lượng và danh sách email bị khóa ToS, đồng thời từng dòng tài khoản bị lỗi ở cuối bảng phải được tô đỏ nổi bật chữ email và số thứ tự (không bị làm mờ như dòng tắt thông thường) kèm huy hiệu trạng thái bị khóa ToS rõ ràng.
- **AC-5:** Given một tài khoản đang bị hạn chế ToS có đường dẫn kháng nghị của Google, When người dùng bấm nút mở kháng nghị trên dòng tài khoản đó, Then hệ thống phải mở đúng đường dẫn kháng nghị Antigravity trên hồ sơ trình duyệt gốc tương ứng với email đó thay vì báo nhầm rằng tài khoản đã mở khóa.

## Clarifications & Open Questions
- [x] Clarified: Tài khoản bị lỗi hạn chế ToS (`linh25002@gmail.com`, `yocreatorhub@gmail.com`, `lynkv.work@gmail.com` và các tài khoản tương tự trong kho) không thể tiếp tục sử dụng Antigravity nên phải được tự động phát hiện, tô đỏ chữ nổi bật kèm nhãn trạng thái khóa ToS và đẩy xuống vị trí cuối cùng của bảng danh sách (cuối cùng của cuối cùng, nằm dưới cả danh sách tài khoản đang tắt).
