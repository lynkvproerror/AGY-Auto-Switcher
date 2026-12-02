# Spec: Live Tier Sync And Disabled Quota Refresh

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-02`

## Objective (What & Why)
- **What:** Cập nhật tức thời và chính xác gói thuê bao thực tế từ máy chủ (nhận diện ngay khi tài khoản rớt từ gói trả phí xuống gói miễn phí hoặc ngược lại) đồng thời làm mới đầy đủ dữ liệu hạn mức, thời gian đếm ngược và tín dụng cho cả các tài khoản đang bật lẫn các tài khoản đang tắt, lưu đồng bộ gói mới xuống kho lưu trữ mà vẫn bảo toàn tuyệt đối trạng thái bật/tắt.
- **Why:** Trước đây, bảng xếp hạng ưu tiên luôn đọc nhãn gói cũ lưu trong tệp tài khoản ban đầu thay vì gói thực tế vừa kiểm tra, và luồng làm mới hàng loạt bỏ qua hoàn toàn bước đọc hạn mức của các tài khoản đang tắt; hệ quả là các tài khoản hết hạn gói trả phí vẫn hiển thị nhầm là gói cao cấp và các tài khoản đang tắt bị đóng băng số liệu hạn mức cũ.
- **Target Users:** Người quản trị dàn nhiều tài khoản cần nắm bắt tức thời tài khoản nào vừa hết hạn gói trả phí, theo dõi chính xác phần trăm hạn mức hồi lại trên cả các tài khoản đang tạm tắt và ngăn bộ chuyển tự động nhảy nhầm vào tài khoản đã rớt xuống gói miễn phí.

## Boundaries
- **Always do:** Cập nhật cả gói thuê bao lẫn hạn mức cho mọi tài khoản (kể cả tài khoản đang tắt) trong mỗi lượt làm mới đơn lẻ hoặc toàn bộ; ghi nhận gói thuê bao mới xuống kho lưu trữ mà không làm thay đổi trạng thái bật/tắt của người dùng; chạy kiểm thử tự động đầy đủ trước khi hoàn tất; giữ nguyên mã hóa UTF-8.
- **Ask first:** Thay đổi xóa tự động tài khoản đã rớt xuống gói miễn phí khỏi kho lưu trữ (mặc định giữ lại để người dùng kiểm tra/gia hạn nhưng loại khỏi luân chuyển tự động), hoặc thêm thư viện bên ngoài mới.
- **Never do:** Đưa email cá nhân, đường dẫn máy cục bộ hoặc khóa bí mật vào kho mã nguồn; ghi đè trạng thái tắt thành bật khi đồng bộ gói hoặc làm mới khóa truy cập; hiển thị khống 100% hạn mức nhóm mô hình nâng cao đối với tài khoản gói miễn phí không được cấp quyền.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given một tài khoản trong kho trước đó mang nhãn gói trả phí nhưng hiện tại máy chủ trả về gói cơ bản miễn phí (hoặc gói trung gian chỉ có hạn mức khởi đầu), When hệ thống thực hiện làm mới hạn mức (tự động hoặc thủ công, cho từng tài khoản hoặc toàn bộ), Then nhãn gói trên bộ nhớ, trong kho lưu trữ trên đĩa và trên giao diện bảng điều khiển lập tức đổi thành gói miễn phí ngay trong lượt làm mới đó.
- **AC-2:** Given một hoặc nhiều tài khoản đang ở trạng thái tắt chủ động, When hệ thống chạy làm mới hạn mức toàn bộ hoặc làm mới riêng tài khoản đó, Then hệ thống vẫn truy vấn đầy đủ gói thuê bao thực tế, phần trăm hạn mức, mốc thời gian làm mới và số dư tín dụng của tài khoản đang tắt đồng thời giữ nguyên trạng thái tắt 100% trên mọi kho.
- **AC-3:** Given tài khoản được xác định thuộc gói miễn phí không có nhóm hạn mức mô hình đối tác trên máy chủ, When hiển thị và lưu nhật ký hạn mức, Then nhánh mô hình không được hỗ trợ được ghi nhận đúng mức 0% (không hỗ trợ) thay vì hiển thị giả 100%, và giao diện hiển thị huy hiệu cảnh báo rõ ràng cho tài khoản rớt gói.
- **AC-4:** Given một tài khoản đang bật bị rớt xuống gói miễn phí trong khi dàn tài khoản vẫn còn các tài khoản trả phí khả dụng, When bộ lập lịch xếp hạng ứng viên hoặc kiểm tra tài khoản đang chạy, Then tài khoản gói miễn phí bị loại khỏi danh sách ứng viên tự động chuyển đổi (và nếu đang là tài khoản hoạt động trên môi trường làm việc thì tự động sơ tán sang tài khoản trả phí khả dụng).

## Clarifications & Open Questions
- Đã kiểm chứng trực tiếp phản hồi thực tế từ máy chủ trên cả tài khoản trả phí và tài khoản vừa hết hạn gói:
  - Máy chủ trả về định danh gói cơ bản (`free-tier` / `Antigravity Starter Quota`) và chỉ cấp duy nhất một nhóm hạn mức tuần cơ bản, không cấp nhóm hạn mức 5 giờ hay nhóm mô hình đối tác.
  - Tài khoản rớt gói được giữ nguyên trong danh sách kèm cảnh báo trực quan để người dùng chủ động kiểm tra, gia hạn hoặc xóa thủ công, không tự ý xóa mất dữ liệu.
