# Spec: Intuitive Hero Cards And Live Controls
- **Status:** `completed`
- **Profile:** `ui`
- **Created:** `2026-12-04`

## Objective (What & Why)
- **What:** Tái thiết kế 2 thẻ điều khiển trung tâm phía trên trang quản trị (Thẻ **Tài khoản Antigravity đang chạy** và Thẻ **Tự động Luân chuyển Tài khoản**) theo hướng ngôn ngữ tự nhiên tiếng Việt, loại bỏ thuật ngữ kỹ thuật nội bộ khó hiểu, hiển thị trực tiếp gói/hạn mức của tài khoản đang chạy, ghép từng nút thao tác đúng vào dòng trạng thái tương ứng, và chuyển toàn bộ tùy chọn cấu hình sang công tắc gạt trực quan (2×2 Switch Tiles + bộ tăng giảm/mốc chọn nhanh ngưỡng %) tự động lưu tức thì không cần nút Lưu thủ công.
- **Why:** Giao diện cũ hiển thị nhiều thuật ngữ nội bộ (`Pure-Go`, `Idle-Gate`, `lệnh RAN`, `Smart Burn-Rate`), lặp lại hai lần số lượng tiến trình trên cùng một dòng, đặt hai nút thao tác (`Chờ Agent rảnh`, `Tạm tắt Idle-Gate`) tách rời khỏi dòng trạng thái khiến người dùng khó đoán nút nào điều khiển thành phần nào, đồng thời dùng checkbox nhỏ kèm nút `💾 Lưu` mâu thuẫn với tiêu đề "Áp dụng tức thì".
- **Target Users:** Người vận hành Antigravity quản lý nhiều tài khoản Google AI Ultra / Pro / Trial / Free trên bảng điều khiển cục bộ.

## Boundaries
- **Always do:** Run automated tests before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`); giữ nguyên toàn bộ hợp đồng dữ liệu và không làm gián đoạn phiên Antigravity đang hoạt động.
- **Ask first:** Database/contract breaking changes, adding new external dependencies, destructive file operations.
- **Never do:** Commit secrets, bypass failing tests, invent duplicate tables/utilities, khởi động lại cưỡng bức Antigravity khi có Agent đang bận.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Thẻ Tài khoản đang chạy rõ ràng & gắn nút đúng ngữ cảnh):** Cho trước người dùng mở bảng điều khiển, Khi thẻ bên trái hiển thị phiên đang chạy, Thì người dùng thấy ngay nhãn Gói (`ULTRA`/`PRO`/`TRIAL`/`FREE`) và tóm tắt Quota còn lại ngay cạnh email đang dùng, thông điệp trạng thái tiếng Việt dễ hiểu (không còn lặp thông tin hay thuật ngữ `lệnh RAN` / `Pure-Go`), và hai dòng hệ thống (**Bảo vệ phiên đang chạy** và **Đồng bộ nhãn IDE**) nằm trong từng khung ngang riêng biệt với nút bật/tắt hoặc kích hoạt đặt ngay bên phải đúng dòng đó.
- **AC-2 (Thẻ Tự động Luân chuyển dạng Switch Tiles & Tự lưu tức thì):** Cho trước người dùng tương tác với thẻ cấu hình bên phải, Khi người dùng bấm vào bất kỳ ô công tắc nào trong lưới 2×2 (Tự động đổi tài khoản, Ưu tiên gói Ultra, Vét cạn trước giờ Reset, Tự gỡ nghẽn khi hết Quota), đổi chiến lược ưu tiên, hoặc bấm nút `−`/`+`/mốc nhanh (`10%`, `15%`, `20%`, `30%`) ở ô ngưỡng Quota, Thì cấu hình tự động lưu và áp dụng ngay lập tức kèm huy hiệu phản hồi trạng thái lưu trực tiếp trên tiêu đề thẻ mà không cần bấm nút `💾 Lưu` thủ công.
- **AC-3 (Tương thích màn hình rộng, di động & Truy cập bàn phím):** Cho trước cửa sổ trình duyệt ở cả kích thước máy tính rộng và thu nhỏ (`< 900px`), Khi hiển thị 2 thẻ điều khiển phía trên, Thì bố cục tự cân đối chiều cao đồng đều, không tràn ngang, hỗ trợ đầy đủ focus bàn phím và giữ bảng danh sách tài khoản ngay trong tầm nhìn đầu trang.

## Clarifications & Open Questions
- Đã rõ ràng 100% từ 2 vùng chọn trực tiếp kèm ảnh chụp giao diện của người dùng trên `http://127.0.0.1:18990/`.
