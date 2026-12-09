# Spec: Windows System Tray Icon & Window Toggle
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-08`

## Objective (What & Why)
- **What:** Bổ sung biểu tượng khay hệ thống Windows (System Tray / Notification Area dưới thanh Taskbar) cho ứng dụng chạy nền `AGY Auto Switcher`, cho phép người dùng nhấp chuột trái 1 chạm để ẩn/hiện (bật/tắt hiển thị) cửa sổ bảng điều khiển tức thì, nhấp chuột phải để mở menu điều khiển nhanh tiếng Việt (Hiển thị/Ẩn giao diện, Bật/Tắt Tự động chuyển tài khoản, Bật/Tắt Khởi động cùng Windows, Cập nhật Quota ngay, Mở trên trình duyệt, Thoát hoàn toàn ứng dụng), đồng thời cung cấp nút **📥 Thu xuống khay** ngay trên thanh tiêu đề bảng điều khiển.
- **Why:** Sau khi chuyển bản thực thi sang chế độ chạy ngầm không cửa sổ dòng lệnh đen, khi đóng cửa sổ bảng điều khiển thì dịch vụ vẫn chạy ẩn ở nền nhưng không có biểu tượng ở khay Taskbar để người dùng tiện bật/tắt hiển thị lại giao diện hoặc điều khiển/thoát ứng dụng.
- **Target Users:** Người dùng Windows vận hành `AGY Auto Switcher` ở chế độ chạy nền và muốn bật/tắt hiển thị cửa sổ ứng dụng hoặc điều khiển nhanh từ khay hệ thống thanh Taskbar.

## Boundaries
- **Always do:** Giữ nguyên kiến trúc 100% Pure Go không thêm thư viện ngoài (`zero external dependencies`); biên dịch trên Windows với `-ldflags="-s -w -H=windowsgui"` để không bao giờ xuất hiện cửa sổ console đen; chạy đầy đủ kiểm thử tự động trước khi hoàn tất; bảo toàn mã hóa UTF-8/UTF-16 an toàn cho tiếng Việt và biểu tượng cảm xúc.
- **Ask first:** Thêm thư viện bên thứ ba vào `go.mod` hoặc can thiệp Registry hệ thống cần quyền Quản trị viên.
- **Never do:** Làm ẩn nhầm cửa sổ trình duyệt đa tab thông thường của người dùng, để rò rỉ biểu tượng bóng ma (ghost icon) trên khay Taskbar khi thoát, hoặc để treo luồng giao diện khi xử lý tác vụ mạng.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Hiển thị biểu tượng trực tiếp trên khay Taskbar Windows 11 & Tự phục hồi khi Explorer khởi động lại):** Cho trước dịch vụ `AGY Auto Switcher` khởi chạy trên Windows (kể cả chế độ chạy ngầm `--no-browser`), Khi tiến trình sẵn sàng, Thì biểu tượng logo chính thức của ứng dụng xuất hiện trực tiếp dưới khay hệ thống thanh Taskbar (tự động ghim hiển thị lần đầu trên thanh Taskbar Windows 11, đồng thời tôn trọng lựa chọn nếu người dùng chủ động bỏ ghim trong Cài đặt Windows) kèm chú thích trạng thái tiếng Việt, nhúng đầy đủ biểu tượng & thông tin phiên bản thực thi (`AGY Auto Switcher`, hỗ trợ Per-Monitor DPI V2), tự khôi phục lại biểu tượng nếu `explorer.exe` khởi động lại, và tự gỡ sạch biểu tượng cùng tiến trình nền khi nhận tín hiệu đóng (`WM_CLOSE` / `WM_ENDSESSION`).
- **AC-2 (Nhấp chuột trái / đúp chuột để Bật/Tắt hiển thị cửa sổ ứng dụng an toàn):** Cho trước biểu tượng đang hiển thị ở khay Taskbar, Khi người dùng nhấp chuột trái vào biểu tượng lúc cửa sổ bảng điều khiển chưa mở, đang bị ẩn hoặc đang thu nhỏ, Thì cửa sổ bảng điều khiển được mở/khôi phục và đưa lên trên cùng; ngược lại Khi cửa sổ bảng điều khiển đang hiển thị trên màn hình và người dùng nhấp chuột trái vào biểu tượng khay (hoặc bấm nút **📥 Thu xuống khay** trên giao diện), Thì chỉ riêng cửa sổ ứng dụng bảng điều khiển được ẩn gọn xuống khay hệ thống (tuyệt đối không ẩn cửa sổ trình duyệt làm việc đa tab thông thường), và chống rung khi nhấp đúp chuột liên tiếp.
- **AC-3 (Menu chuột phải tiếng Việt & Điều khiển / Thoát hoàn toàn):** Cho trước người dùng nhấp chuột phải vào biểu tượng ở khay Taskbar, Khi menu ngữ cảnh bật lên, Thì menu hiển thị đúng trạng thái thực tế của cửa sổ, tài khoản đang dùng, dấu tích `Auto-Switch` và `Khởi động cùng Windows`, tự đóng gọn khi nhấp ra ngoài, cho phép bật/tắt nhanh các chế độ mà không làm đơ luồng giao diện, và khi chọn **Thoát hoàn toàn AGY Auto Switcher** thì đóng cả cửa sổ bảng điều khiển đang mở/ẩn, xóa biểu tượng khay và dừng sạch dịch vụ chạy nền.
- **AC-4 (Đồng bộ API & Lệnh gọi mở lại không tạo cửa sổ trùng):** Cho trước dịch vụ đang chạy nền và cửa sổ bảng điều khiển đang ẩn dưới khay hệ thống, Khi người dùng chạy lại tệp khởi chạy ứng dụng hoặc gọi API điều khiển cửa sổ (`/api/window/show`, `/api/window/hide`, `/api/window/toggle`), Thì hệ thống khôi phục ngay cửa sổ sẵn có lên tiền cảnh thay vì mở thêm cửa sổ trùng lặp, và phản ánh trạng thái khay hệ thống trong `GET /api/status`.

## Clarifications & Open Questions
- Đã rõ ràng 100% từ yêu cầu trực tiếp của người dùng: *"Tôi cần một icon hiển thị ở dưới khay thanh taskbar để tiện tắt bật app hiển"*.
