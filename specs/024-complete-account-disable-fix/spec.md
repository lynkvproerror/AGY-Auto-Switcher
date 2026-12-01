# Spec: Sửa Triệt Để Cơ Chế Tắt Hoàn Toàn Tài Khoản (Nút "Tắt")

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-01`

## Objective (What & Why)
- **What:** Khắc phục triệt để toàn bộ 4 lỗ hổng khiến tài khoản đã bấm **"Tắt"** không tắt hoàn toàn hoặc tự động bật lại sau một thời gian: (1) bảo toàn bất biến trạng thái `"off"` xuyên suốt mọi chu kỳ làm mới khóa xác thực nền và đồng bộ giữa các thư mục kho; (2) tự động sơ tán ngay phiên làm việc ra khỏi tài khoản đang hoạt động nếu người dùng bấm **"Tắt"** chính tài khoản đó (hoặc nếu phiên đang ngồi trên tài khoản `"off"`); (3) chặn chuyển thủ công nhầm vào tài khoản đang `"off"`; (4) làm mờ rõ ràng dòng đã tắt và khóa nút `[⚡ Chuyển]` trên giao diện.
- **Why:** Trước đây bộ kiểm tra sức khỏe định kỳ mỗi 15 phút ghi đè trạng thái `"off"` về lại `"on"` mỗi khi làm mới khóa truy cập hết hạn (50–60 phút), đồng bộ kho chưa ghi đè bản `"on"` cũ ở kho phụ, và bấm **"Tắt"** trên tài khoản đang chạy ở dòng 1 không chuyển phiên sang tài khoản khác khiến tài khoản bị tắt vẫn tiếp tục chạy và đốt hạn mức.
- **Target Users:** Người vận hành cần tạm ngưng hoàn toàn một hoặc nhiều tài khoản khỏi vòng xoay sử dụng.

## Boundaries
- **Always do:** Giữ nguyên trạng thái `"off"` qua mọi lần làm mới khóa nền và đồng bộ đa kho; tự động sơ tán an toàn sang tài khoản `"on"` kế tiếp khi tắt tài khoản đang chạy; chỉ bật lại thành `"on"` khi người dùng chủ động bấm nút **"Bật"** hoặc chủ động xác thực thêm lại tài khoản mới.
- **Ask first:** Xóa vĩnh viễn tệp tài khoản (chức năng của nút Xóa riêng).
- **Never do:** Tự ý bật lại tài khoản `"off"` thành `"on"` trong các tiến trình chạy ngầm; để phiên làm việc tiếp tục ngồi đốt hạn mức trên tài khoản đã bấm **"Tắt"`.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Cho trước một tài khoản đã được chuyển sang trạng thái `"off"`, Khi bộ kiểm tra sức khỏe định kỳ làm mới khóa truy cập hết hạn hoặc khi hệ thống đồng bộ giữa nhiều thư mục kho (kể cả khi kho phụ từng lưu bản `"on"` có hạn khóa xa hơn vài giây), Thì tài khoản đó vẫn giữ nguyên trạng thái `"off"` tuyệt đối trên tất cả các kho.
- **AC-2:** Cho trước một tài khoản đang là phiên hoạt động hiện tại, Khi người dùng bấm nút **"Tắt"** trên tài khoản đó (hoặc khi vòng lặp phát hiện phiên hiện tại đang mang trạng thái `"off"`), Thì hệ thống xóa ghim phiên cũ và tự động chuyển ngay sang tài khoản `"on"` hợp lệ tiếp theo.
- **AC-3:** Cho trước một tài khoản đang ở trạng thái `"off"`, Khi gọi thao tác chuyển thủ công vào trực tiếp tài khoản đó mà chưa bật lại, Thì hệ thống từ chối chuyển kèm thông báo rõ ràng yêu cầu bật lại trước khi dùng.
- **AC-4:** Cho trước giao diện trung tâm điều khiển, Khi một tài khoản ở trạng thái `"off"`, Thì dòng tài khoản được làm mờ trực quan, khóa nút `[⚡ Chuyển]`, hiển thị rõ trạng thái đang sơ tán nếu vừa tắt tài khoản đang chạy, và thông báo xác nhận ngay khi bấm **"Tắt"** / **"Bật"**.

## Clarifications & Open Questions
- Resolved: Đã xác định chính xác 4 nguyên nhân gốc trong code qua quá trình debug trực tiếp.
