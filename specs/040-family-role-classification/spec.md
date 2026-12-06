# Spec: Family Role Classification
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-07`

## Objective (What & Why)
- **What:** Bổ sung khả năng nhận diện, lưu trữ bền vững và hiển thị trực quan vai trò nhóm gia đình cho từng tài khoản trả phí trong hệ thống điều phối (`👑 Chủ Fam`, `👨‍👩‍👧 Thành viên`, `👤 Cá nhân`), kèm thông tin chủ nhóm liên kết hoặc ghi chú số chỗ chia sẻ, tự động phát hiện tín hiệu tạo/tham gia nhóm từ lịch sử trình duyệt cục bộ mà không ghi đè dữ liệu đã xác thực, và cho phép người dùng xem/chỉnh sửa nhanh ngay trên bảng điều khiển.
- **Why:** Các tài khoản gói Pro trên đám mây có chung mã bậc gói khi gọi giao thức lập trình, nhưng trong thực tế vận hành được chia thành tài khoản **Chính chủ quản lý nhóm gia đình**, **Thành viên hưởng chia sẻ từ chủ nhóm**, và **Tài khoản cá nhân độc lập**. Hiển thị rõ vai trò này giúp người vận hành nắm tức thì mối liên kết giữa chủ nhóm và các thành viên nhận chia sẻ để quản lý hạn dùng và tránh nhầm lẫn khi bảo trì tài khoản.
- **Target Users:** Người vận hành hệ thống chuyển đổi tài khoản quản lý nhiều tài khoản cá nhân và nhóm gia đình song song.

## Boundaries
- **Always do:** Chạy kiểm thử tự động trước khi đánh dấu hoàn thành; giữ nguyên mã hóa UTF-8 (`encoding="utf-8"`, `ensure_ascii=False`); bảo toàn 100% khóa xác thực và trạng thái bật/tắt của tài khoản khi cập nhật vai trò gia đình; không đưa đường dẫn hoặc dữ liệu nhạy cảm cá nhân vào mã nguồn công khai.
- **Ask first:** Thay đổi thứ tự ưu tiên chuyển đổi tự động theo vai trò gia đình hoặc thêm thư viện ngoài.
- **Never do:** Ghi đè vai trò gia đình đã xác nhận bằng dữ liệu phỏng đoán thấp hơn, hoặc làm gián đoạn phiên làm việc đang chạy.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Lưu trữ bền vững & Bảo toàn vai trò gia đình qua các chu kỳ làm mới):** Cho trước một tài khoản trong kho được gán vai trò gia đình (`owner`, `member`, hoặc `individual`) cùng email chủ nhóm hoặc ghi chú nhóm, Khi hệ thống đọc danh sách tài khoản, đồng bộ kho, làm mới hạn mức hoặc cấp lại khóa truy cập mới, Thì các trường vai trò gia đình và email chủ nhóm luôn được bảo toàn nguyên vẹn trên mọi bản sao kho lưu trữ.
- **AC-2 (Tự động suy luận Offline từ Profile trình duyệt cục bộ không xâm lấn):** Cho trước các Profile trình duyệt cục bộ có dấu vết tạo nhóm/mời thành viên hoặc tham gia nhóm gia đình, Khi bộ quét trình duyệt chạy đối chiếu với các tài khoản đang kết nối chưa có nhãn vai trò gia đình, Thì hệ thống tự động điền vai trò tương ứng (`owner` hoặc `member`) mà không bao giờ ghi đè lên vai trò đã được xác thực hoặc chỉnh sửa thủ công trước đó.
- **AC-3 (Hiển thị huy hiệu trực quan & Cập nhật nhanh trên Bảng điều khiển):** Cho trước danh sách tài khoản trên bảng điều khiển trung tâm và thẻ tài khoản đang dùng, Khi hiển thị tài khoản có vai trò gia đình hoặc khi người dùng bấm vào huy hiệu vai trò để cập nhật qua điểm cuối cấu hình vai trò, Thì giao diện hiển thị rõ huy hiệu (`👑 Chủ Fam`, `👨‍👩‍👧 Fam`, `👤 Cá nhân`) kèm chú thích chủ nhóm liên kết và lưu áp dụng tức thì mà không cần tải lại trang.

## Clarifications & Open Questions
- Đã rõ ràng 100% theo yêu cầu trực tiếp của người dùng: phân loại rõ **Pro Chính chủ / Chủ Fam**, **Pro Thành viên (hưởng share từ Chủ Fam nào)** và **Pro Cá nhân độc lập**, đồng bộ vào bảng quản lý Excel và hiển thị trên bảng điều khiển trung tâm.
