# Spec: Tự Động Chặn & Đóng Ngầm Popup Điều Khoản Khi Chuyển Tài Khoản

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-01`

## Objective (What & Why)
- **What:** Tự động ngăn chặn và đóng ngầm hộp thoại xác nhận điều khoản `"One last thing before getting started…"` mỗi khi chuyển đổi sang tài khoản khác trên cả hai chế độ khởi động lại dịch vụ và đổi nóng trực tiếp trên bộ nhớ, hoàn toàn không chiếm chuột, không giả lập bàn phím và không cướp tiêu điểm cửa sổ.
- **Why:** Giao diện ứng dụng chỉ lưu một địa chỉ email gần nhất trên thiết bị (`lastLoginUsername`); mỗi lần hệ thống tự động chuyển tài khoản sang email khác, hộp thoại điều khoản lại bật lên che màn hình và bắt người dùng bấm nút `Continue` thủ công.
- **Target Users:** Người vận hành sử dụng chế độ tự động chuyển đổi liên tục nhiều tài khoản.

## Boundaries
- **Always do:** Bảo toàn nguyên vẹn mọi khóa cấu hình khác trong tệp lưu trữ giao diện; chỉ kích hoạt nút `Continue` khi xác minh đúng hộp thoại điều khoản đang hiển thị trên cửa sổ ứng dụng đích; tuyệt đối không di chuyển chuột hay cướp quyền điều khiển cửa sổ.
- **Ask first:** Sửa đổi bất kỳ tệp nhị phân hay mã nguồn gốc nào của ứng dụng đích (không thực hiện).
- **Never do:** Bấm nhầm vào các nút `Continue` thông thường của cuộc hội thoại khi hộp thoại điều khoản không xuất hiện; làm hỏng định dạng JSON của tệp lưu trữ giao diện.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Cho trước tệp lưu trữ giao diện đang ghi nhận email của tài khoản cũ, Khi hệ thống chuẩn bị chuyển sang tài khoản mới (hoặc phát hiện phiên hoạt động mang email mới), Thì khóa `agy.onboarding.lastLoginUsername` được cập nhật nguyên tử sang email mới kèm `agy.onboarding.lastLoginIsGcpTos = "false"` và bảo toàn 100% các khóa khác trong tệp, giúp cửa sổ khi tải lại không bao giờ bật hộp thoại.
- **AC-2:** Cho trước hệ thống thực hiện đổi nóng tài khoản trên bộ nhớ khiến cửa sổ đang mở hiển thị hộp thoại `"One last thing before getting started…"`, Khi bộ đóng ngầm kiểm tra cây giao diện của cửa sổ ứng dụng (có bước đánh thức cây trợ năng lười của nhân trình duyệt), Thì hệ thống nhận diện đúng tiêu đề hộp thoại điều khoản và kích hoạt ngầm sự kiện `Invoke()` trên nút `Continue` để tự tắt hộp thoại mà không chiếm chuột hay tiêu điểm.
- **AC-3:** Cho trước cửa sổ ứng dụng đang mở bình thường (không có hộp thoại điều khoản, dù có thể có các nút `Continue` khác trong khung chat), Khi bộ đóng ngầm quét kiểm tra, Thì hệ thống không thực hiện bất kỳ thao tác bấm nào.

## Clarifications & Open Questions
- Resolved: Đã xác minh nguyên nhân gốc trong mã giao diện và kiểm chứng thực nghiệm cây trợ năng `29 -> 912` phần tử trên màn hình thực tế.
