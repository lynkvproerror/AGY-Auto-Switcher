# Spec: Realtime Chrome Family Sync
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-07`

## Objective (What & Why)
- **What:** Tích hợp bộ đồng bộ trực tiếp vai trò nhóm gia đình từ phiên trình duyệt đang đăng nhập vào ứng dụng điều phối, tự động kích hoạt mỗi khi người dùng nhấn nút **🔄 Cập nhật toàn bộ** (cũng như qua điểm cuối đồng bộ riêng), giúp tự động nhận diện chuẩn xác theo thời gian thực tài khoản nào đang là **👑 Chủ Fam**, tài khoản nào là **👨‍👩‍👧 Thành viên** (thuộc nhóm của Chủ Fam nào), tài khoản nào đã rời nhóm hoặc đang là **👤 Cá nhân độc lập**.
- **Why:** Khóa ủy quyền mặc định của môi trường lập trình không được phép truy vấn danh sách nhóm gia đình trên đám mây, còn lịch sử trình duyệt cục bộ chỉ lưu dữ liệu quá khứ nên không phản ánh việc thành viên mới tham gia hoặc đã rời nhóm. Đọc trực tiếp trạng thái trang quản lý nhóm gia đình qua kết nối trình duyệt giúp dữ liệu luôn đúng 100% với thực tế hiện hành.
- **Target Users:** Người vận hành hệ thống chuyển đổi tài khoản muốn chỉ với 1 nút **🔄 Cập nhật toàn bộ** là đồng bộ xong cả hạn mức lẫn vai trò Chủ Fam / Thành viên theo thời gian thực.

## Boundaries
- **Always do:** Chạy kiểm thử tự động trước khi đánh dấu hoàn thành; giữ nguyên mã hóa UTF-8 (`encoding="utf-8"`, `ensure_ascii=False`); mở thẻ kiểm tra ở chế độ ẩn/ngoài màn hình và tự đóng ngay sau khi đọc xong để không làm phiền cửa sổ người dùng đang làm việc; nếu trình duyệt chưa bật cổng kết nối thì bỏ qua êm ái, không làm lỗi luồng cập nhật hạn mức.
- **Ask first:** Thêm thư viện ngoài dự án hoặc thay đổi cấu hình bảo mật hệ thống.
- **Never do:** Chiếm chuột/bàn phím của người dùng, để sót cửa sổ trình duyệt tạm sau khi quét, hoặc giữ lại nhãn thành viên cũ khi tài khoản đã rời khỏi nhóm gia đình.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Phân tích chính xác 3 trạng thái Chủ Fam, Thành viên & Cá nhân kèm gỡ thành viên đã rời nhóm):** Cho trước nội dung trang quản lý nhóm gia đình của Google (tiếng Việt hoặc tiếng Anh), Khi bộ phân tích xử lý trang của Chủ nhóm, Thành viên hoặc Tài khoản chưa lập nhóm, Thì hệ thống xác định đúng vai trò (`owner`, `member` kèm email Chủ Fam, hoặc `individual`), tự động lan truyền vai trò cho toàn bộ email thành viên cùng nhóm trong kho, và tự động gỡ liên kết cũ cho bất kỳ tài khoản nào không còn nằm trong danh sách thành viên của Chủ Fam đó.
- **AC-2 (Tuyệt đối không tự bật cửa sổ trình duyệt mới khi Cập nhật toàn bộ & đóng sạch mọi tab tạm):** Cho trước người dùng nhấn **🔄 Cập nhật toàn bộ**, Khi hệ thống đồng bộ vai trò gia đình qua cổng gỡ lỗi trình duyệt, Thì ứng dụng tuyệt đối không khởi chạy tiến trình trình duyệt mới (tránh bung các cửa sổ khôi phục phiên cũ của Profile) mà chỉ tạo thẻ ngầm ẩn (`background: true`) trên các phiên Profile đang mở sẵn rồi đóng ngay lập tức; nếu chạy chế độ quét sâu mở Profile thì phải đóng toàn bộ mọi thẻ phát sinh sau lần mở đó.
- **AC-3 (Tích hợp trực tiếp vào nút Cập nhật toàn bộ & hiển thị tiến độ Realtime):** Cho trước người dùng nhấn nút **🔄 Cập nhật toàn bộ** trên bảng điều khiển trung tâm (hoặc gọi điểm cuối đồng bộ Family), Khi luồng làm mới toàn bộ chạy, Thì hệ thống cập nhật song song cả hạn mức lẫn vai trò Family trực tiếp từ trình duyệt và tự động phản ánh kết quả mới lên bảng điều khiển mà không cần tải lại trang.

## Clarifications & Open Questions
- Đã rõ ràng 100% theo yêu cầu trực tiếp của người dùng: *"triển khai tích hợp và tích hợp vào khi nhấn nút cập nhật toàn bộ!"*.
