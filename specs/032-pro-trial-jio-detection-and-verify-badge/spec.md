# Spec: Pro Trial Jio Detection And Verify Badge

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-03`

## Objective (What & Why)
- **What:** Tự động nhận diện và phân biệt rõ các tài khoản gói dùng thử / nhà mạng giới hạn mô hình (`PRO · TRIAL`) so với gói trả phí đầy đủ (`PRO`), bảo vệ bộ lập lịch không chuyển nhầm phiên đang chạy mô hình cao cấp vào tài khoản bị giới hạn, đồng thời hiển thị huy hiệu rõ ràng cho tài khoản cần xác minh bảo mật nhanh với máy chủ.
- **Why:** Các tài khoản gói tặng kèm nhà mạng hoặc dùng thử mang cùng mã định danh cơ sở với gói trả phí nhưng bị khóa cứng các dòng mô hình cao cấp và có hạn mức thấp hơn; nếu hiển thị chung nhãn `PRO` và khống 100% cột mô hình đối tác, người dùng dễ nhầm lẫn khi quản lý kho hoặc bị lỗi từ chối mô hình khi tự động chuyển đổi.
- **Target Users:** Người quản trị dàn nhiều tài khoản kết hợp cả gói trả phí trực tiếp, gói ưu đãi và gói nhà mạng cần phân biệt tức thời trên bảng điều khiển và luân chuyển an toàn theo đúng mô hình được cấp quyền.

## Boundaries
- **Always do:** Phân biệt chính xác gói trả phí đầy đủ và gói dùng thử/nhà mạng cho cả tài khoản đang bật lẫn đang tắt; ưu tiên xếp hạng gói trả phí đầy đủ cao hơn gói dùng thử; chặn chuyển vào gói dùng thử khi phiên đang dùng mô hình bị khóa; chạy kiểm thử tự động đầy đủ trước khi hoàn tất; giữ nguyên mã hóa UTF-8.
- **Ask first:** Tự động tắt hoặc xóa tài khoản gói dùng thử khỏi kho, hoặc thêm thư viện bên ngoài mới.
- **Never do:** Đưa email cá nhân, đường dẫn cục bộ hoặc khóa bí mật vào kho mã nguồn; hiển thị khống 100% hạn mức mô hình đối tác trên tài khoản gói dùng thử không được cấp quyền.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given một tài khoản mang gói dùng thử hoặc gói tặng kèm nhà mạng (trả về thông điệp gói dùng thử hoặc chỉ có nhóm mô hình cơ bản kèm chu kỳ 5 giờ mà không có nhóm mô hình cao cấp và nhóm mô hình đối tác), When hệ thống làm mới hạn mức, Then gói của tài khoản được cập nhật tức thời thành nhãn gói dùng thử trên bộ nhớ, kho lưu trữ đĩa và giao diện, đồng thời nhánh mô hình đối tác ghi nhận đúng 0% (không hỗ trợ).
- **AC-2:** Given trong kho có cả tài khoản gói trả phí đầy đủ và tài khoản gói dùng thử đang bật, When bộ lập lịch xếp hạng ứng viên hoặc chọn tài khoản chuyển tự động, Then tài khoản gói trả phí đầy đủ luôn được xếp hạng ưu tiên cao hơn gói dùng thử, và tài khoản gói dùng thử bị loại hoàn toàn nếu phiên làm việc đang dùng nhóm mô hình đối tác hoặc dòng mô hình cao cấp bị khóa.
- **AC-3:** Given một tài khoản trả phí gặp yêu cầu xác minh tài khoản tạm thời từ phía máy chủ, When làm mới hạn mức, Then tài khoản vẫn giữ nguyên nhãn gói trả phí và hiển thị trạng thái cần xác minh rõ ràng thay vì báo nhầm là cạn hạn mức.
- **AC-4:** Given người dùng mở bảng điều khiển trung tâm, When trong kho có tài khoản gói dùng thử hoặc tài khoản cần xác minh, Then thanh tổng kết đầu trang, cột Gói, cột hạn mức đối tác và cột Trạng thái hiển thị huy hiệu phân biệt trực quan ngay lập tức.

## Clarifications & Open Questions
- Đã kiểm chứng trực tiếp phản hồi máy chủ thực tế trên tài khoản nhà mạng và tài khoản trả phí:
  - Tài khoản nhà mạng/dùng thử luôn thiếu nhóm hạn mức đối tác và phần mô tả nhóm mô hình chỉ liệt kê dòng Hydrogen (thiếu Carbon và Neon), đồng thời văn bản nâng cấp hoặc tên gói ghi nhận trạng thái dùng thử.
  - Tài khoản gặp mã 403 kèm lý do yêu cầu xác minh được gắn trạng thái riêng để người dùng nhận biết và mở trình duyệt xác nhận nhanh.
