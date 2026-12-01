# Spec: Auto Quota Timer Primer

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-01`

## Objective (What & Why)
- **What:** Tự động và thủ công gửi một yêu cầu khởi động siêu nhỏ (micro-ping 1 token) ngầm dưới nền để khóa mốc thời gian đếm ngược làm mới hạn mức (checkpoint reset) phía máy chủ cho cả hai nhóm mô hình (Gemini và Claude·GPT), tách biệt chiến thuật giữa chu kỳ Tuần (mồi toàn bộ tài khoản trả phí đang bật) và chu kỳ 5 giờ (chỉ mồi trước cho nhóm tài khoản dự phòng kế tiếp khi môi trường làm việc đang hoạt động), đồng thời bảo vệ tuyệt đối gói thuê bao và tín dụng mua thêm.
- **Why:** Chu kỳ hạn mức 7 ngày và 5 giờ trên máy chủ chỉ bắt đầu đếm lùi kể từ token đầu tiên được sử dụng. Nếu các tài khoản trả phí nằm chờ ở mức 100% chưa mở đồng hồ quá tổng 48 giờ trong tháng thuê bao 30 ngày, người dùng sẽ đánh mất chu kỳ tuần thứ 5 miễn phí (thất thoát 20%–25% tổng sản lượng gói), đồng thời bộ lập lịch thông minh bị thiếu mốc thời gian làm mới thực tế để tối ưu thứ tự đốt.
- **Target Users:** Người vận hành dàn nhiều tài khoản trả phí muốn tối đa hóa số chu kỳ tuần nhận được trong mỗi gói thuê bao 30 ngày và sẵn sàng hạn mức 5 giờ gối đầu khi làm việc cường độ cao mà không phải chuyển từng tài khoản bằng tay.

## Boundaries
- **Always do:** Kiểm tra trạng thái bật của tài khoản và xác nhận đúng gói trả phí cao cấp trước mọi lượt mồi; chỉ gửi tối đa 1 token đầu ra cho mỗi nhánh chưa có mốc đếm ngược; chạy kiểm thử tự động đầy đủ trước khi hoàn tất; giữ nguyên mã hóa UTF-8.
- **Ask first:** Thay đổi phá vỡ tương thích dữ liệu cấu hình hiện có, thêm thư viện phụ thuộc bên ngoài mới, hoặc thao tác xóa dữ liệu.
- **Never do:** Đưa thông tin cá nhân/email thật hoặc khóa bí mật vào kho mã nguồn; gửi yêu cầu mồi vào tài khoản miễn phí, tài khoản đang tắt, tài khoản bị chặn, hoặc tài khoản đã vơi hạn mức dẫn tới nguy cơ trừ vào số dư tín dụng mua thêm trả phí.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given một hoặc nhiều tài khoản đang ở trạng thái bật, thuộc gói trả phí cao cấp, có hạn mức chu kỳ Tuần đạt đầy 100% nhưng chưa có mốc thời gian làm mới trên nhánh Gemini hoặc nhánh Claude·GPT, When tiến trình tự động mồi đồng hồ hoặc thao tác mồi thủ công được kích hoạt, Then hệ thống gửi ngầm đúng 1 yêu cầu tối giản (1 token đầu ra, không đổi tài khoản đang làm việc) vào đúng nhánh chưa mở đồng hồ và cập nhật ngay mốc đếm ngược Tuần thực tế hiển thị trên bảng điều khiển.
- **AC-2:** Given tài khoản thuộc gói miễn phí, bị từ chối quyền truy cập, đang được người dùng tắt chủ động, hoặc có hạn mức bình không còn đầy (hoặc bằng 0%), When bộ mồi đồng hồ quét qua danh sách tài khoản, Then hệ thống bỏ qua hoàn toàn tài khoản/nhánh đó và tuyệt đối không tiêu thụ tín dụng trả phí mua thêm.
- **AC-3:** Given môi trường làm việc đang hoạt động và chế độ tự động mồi đồng hồ đang bật, When có các tài khoản trả phí dự phòng xếp đầu hàng đợi đã có đồng hồ Tuần nhưng bình 5 giờ đang ở 100% chưa mở mốc đếm ngược (và bình Tuần còn từ 25% trở lên), Then hệ thống chỉ mồi trước đồng hồ 5 giờ cho tối đa N tài khoản dự phòng dẫn đầu (mặc định 3) theo nhánh mô hình đang sử dụng thay vì mồi tràn lan toàn bộ danh sách.
- **AC-4:** Given một tài khoản vừa mới chạm mốc 00:00 làm mới chu kỳ Tuần trở về 100% chưa có đồng hồ hoặc vừa được nạp mới vào kho với gói trả phí cao cấp, When hệ thống làm mới hạn mức và chế độ tự động mồi đang bật, Then đồng hồ chu kỳ Tuần mới của tài khoản đó được tự động mồi lại ngầm dưới nền.
- **AC-5:** Given hạn mức sau khi mồi 1 token vẫn còn xấp xỉ 99.999% (hiển thị làm tròn 100%) và dịch vụ được khởi động lại từ nhật ký lưu đĩa, When hệ thống nạp lại dữ liệu hạn mức từ đĩa, Then các mốc thời gian đếm ngược Tuần và 5 giờ đã khóa trước đó vẫn được giữ nguyên chính xác trên giao diện mà không bị xóa nhầm thành dấu gạch ngang.
- **AC-6:** Given người dùng mở bảng điều khiển trung tâm, When bật/tắt công tắc tự động mồi đồng hồ hoặc bấm nút mồi đồng hồ ngay, Then cấu hình được lưu bền vững tức thì và giao diện hiển thị thông báo kết quả số lượng nhánh Gemini / Claude·GPT đã được kích hoạt đồng hồ.

## Clarifications & Open Questions
- Đã làm rõ toàn bộ qua khảo sát thực nghiệm trực tiếp với máy chủ và xác nhận của người dùng:
  - Nhóm Gemini dùng chung hạn mức trên dòng mô hình chính thức thế hệ 4 (chọn biến thể nhẹ nhất của nhóm này; dòng Flash Lite nằm ngoài bể hạn mức nên không dùng để mồi).
  - Nhóm Claude·GPT dùng chung hạn mức trên dòng Sonnet/Opus (chọn biến thể Sonnet mức thấp nhất, tối đa 1 token đầu ra).
  - Không truyền danh sách loại tín dụng trả phí được phép trừ trong yêu cầu sinh nội dung để khóa cứng ở cấp giao thức, đảm bảo 0% rủi ro trừ tín dụng mua thêm.
