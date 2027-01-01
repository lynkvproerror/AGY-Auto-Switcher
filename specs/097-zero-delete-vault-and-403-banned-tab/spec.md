# Spec: Zero Delete Vault And 403 Banned Tab
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-31`

## Objective (What & Why)
- **What:**
  1. Khóa tuyệt đối cơ chế bảo toàn tài khoản đã xác thực trong ứng dụng: ngừng vĩnh viễn mọi luồng tự động xóa tài khoản ngầm hoặc xóa tài khoản qua giao diện/điểm cuối ứng dụng — đặc biệt bảo vệ 100% các tài khoản vừa nạp mã xác thực mới khỏi mọi xung đột đọc/ghi hoặc chênh lệch giữa các thư mục lưu trữ.
  2. Cho phép nạp và lưu trữ đầy đủ các tài khoản bị từ chối quyền truy cập hoặc bị hạn chế dịch vụ (`403` / khóa Điều khoản Dịch vụ) ở cả luồng nạp danh sách mã xác thực lẫn luồng quét hồ sơ trình duyệt: thay vì chặn/bỏ qua không cho nhập, hệ thống lưu tài khoản vào kho ở trạng thái tạm tắt an toàn (`off`) để theo dõi, kháng nghị, phân loại nhóm gia đình và kiểm tra lại hạn mức bất kỳ lúc nào mà không bao giờ đưa vào vòng xoay tự động.
  3. Bổ sung bộ chuyển đổi Tab quản lý trực tiếp ngay trên bảng tài khoản chính: tách riêng Tab **Hoạt động & Dự phòng** (hiển thị gọn sạch các tài khoản lành lặn / chờ xác minh một lần) và Tab **Bị hạn chế / Ban (403)** (quản lý tập trung toàn bộ tài khoản bị khóa 403 / vi phạm Điều khoản Dịch vụ kèm lý do chi tiết, nút mở trang kháng nghị 1-Click, nút phân loại gia đình/ghi chú, nút kiểm tra lại trạng thái mở khóa và không có nút xóa tài khoản).
- **Why:** Trước đây, vòng lặp đồng bộ xóa ngầm giữa các thư mục có thể xóa mất tài khoản thật khi chạy song song hoặc khi khởi động thiếu cờ môi trường, đồng thời bộ lọc nạp mã xác thực lại từ chối thẳng các tài khoản trả về `403` khiến người vận hành không thể nhập danh sách tài khoản bị hạn chế vào ứng dụng để theo dõi và kháng nghị tập trung.
- **Target Users:** Người vận hành hệ thống quản lý nhiều tài khoản trên bảng điều khiển trung tâm.

## Boundaries
- **Always do:** Chạy đầy đủ kiểm thử tự động trước khi hoàn tất từng tác vụ; bảo toàn nguyên vẹn 100% tệp tài khoản hiện có của người dùng; giữ chuẩn mã hóa UTF-8 (`encoding="utf-8"`, `ensure_ascii=False`).
- **Ask first:** Bất kỳ thao tác nào tác động xóa dữ liệu người dùng hoặc thêm thư viện phụ thuộc bên ngoài.
- **Never do:** Tự động xóa hoặc cho phép xóa tài khoản đã xác thực trong ứng dụng; tự động bật tài khoản đang bị chặn `403` vào luồng xoay vòng mô hình; ghi lộ mã xác thực ra nhật ký.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Bảo toàn tuyệt đối kho tài khoản — Không xóa tài khoản trong ứng dụng):**
  - **Given** kho tài khoản đang chứa các tài khoản đã xác thực hoặc người dùng vừa nạp thêm mã xác thực mới (kể cả khi tồn tại nhiều thư mục lưu trữ hoặc có yêu cầu xóa gửi tới ứng dụng),
  - **When** hệ thống vận hành nền, đồng bộ giữa các thư mục, dọn thẻ nháp chưa xác thực hoặc nhận yêu cầu xóa tài khoản qua giao diện/điểm cuối,
  - **Then** ứng dụng tuyệt đối không xóa bất kỳ tệp tài khoản đã xác thực nào trên đĩa (từ chối yêu cầu xóa tài khoản đã xác thực và tự động đồng bộ bù một chiều nếu một thư mục phụ bị thiếu tệp), đồng thời khi khởi chạy dịch vụ chính luôn cô lập vào kho lưu trữ chuẩn duy nhất.
- **AC-2 (Cho phép nạp tài khoản 403 / Bị ban vào kho ở trạng thái tạm tắt an toàn):**
  - **Given** người dùng nạp một hoặc nhiều mã xác thực hợp lệ nhưng tài khoản đang bị máy chủ từ chối quyền `403` (vi phạm Điều khoản Dịch vụ hoặc bị chặn quyền truy cập),
  - **When** người dùng thực hiện nạp mã xác thực (ở chế độ mặc định không ép lọc riêng gói trả phí hoạt động) hoặc nạp từ trình quét hồ sơ trình duyệt,
  - **Then** hệ thống không bỏ qua mà vẫn lưu đầy đủ thông tin tài khoản vào kho với trạng thái mặc định tạm tắt (`off`), ghi nhận chính xác trạng thái hạn chế `403` / đường dẫn kháng nghị và không đưa tài khoản đó vào luồng luân chuyển tự động.
- **AC-3 (Tab quản lý riêng tài khoản Bị hạn chế / Ban 403 trên giao diện điều khiển):**
  - **Given** kho tài khoản có cả tài khoản hoạt động bình thường lẫn tài khoản bị hạn chế `403` / khóa Điều khoản Dịch vụ,
  - **When** người dùng mở bảng điều khiển trung tâm và chuyển đổi giữa Tab danh sách chính và Tab quản lý tài khoản bị ban (`403`),
  - **Then** Tab chính chỉ hiển thị gọn sạch các tài khoản không bị ban `403`, còn Tab **Bị hạn chế / Ban (403)** hiển thị đầy đủ số lượng và danh sách mọi tài khoản bị chặn `403` kèm gói đăng ký, thông báo lỗi chi tiết, nút phân loại gia đình/ghi chú, nút mở trang kháng nghị 1-Click, nút làm mới kiểm tra mở khóa và ẩn hoàn toàn nút xóa tài khoản trên toàn giao diện.

## Clarifications & Open Questions
- [x] Clarified: Tuyệt đối không xóa tài khoản đã xác thực trong ứng dụng (cả tự động ngầm lẫn nút/API xóa tài khoản), đặc biệt bảo vệ các `refresh_token` vừa nạp; mọi tài khoản bị `403` (ToS Restricted / Forbidden) đều cho phép nạp vào ứng dụng ở trạng thái `off` và quản lý riêng trong một Tab chuyên biệt cho tài khoản bị ban (`403`).
