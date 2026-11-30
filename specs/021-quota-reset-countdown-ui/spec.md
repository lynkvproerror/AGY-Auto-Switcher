# Spec: Hiển thị Thời gian Đếm ngược Reset Hạn mức Model (Gemini & Claude · GPT)

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-01`

## Objective (What & Why)
- **What:** Bổ sung thông tin thời gian đếm ngược đến lúc làm mới (reset) hạn mức của từng cửa sổ **Tuần** và **5h** trực tiếp trên cả hai cột **Gemini (Tuần / 5h)** và **Claude·GPT (Tuần / 5h)** theo bố cục 2 dòng rõ ràng kèm tooltip giờ địa phương cụ thể, chỉ hiển thị đếm ngược cho các chu kỳ thực tế đang mở và tự động làm mới lại tài khoản ngay khi đồng hồ đếm ngược chạm `00:00`.
- **Why:** Hiện tại hai cột hạn mức chỉ hiển thị phần trăm còn lại (`Tuần: X% · 5h: Y%`) mà chưa hiển thị bao lâu nữa hạn mức sẽ hồi lại `100%`, khiến người vận hành khó nhận biết tài khoản nào sắp hồi xong hoặc tự động đưa tài khoản vừa hồi trở lại danh sách sẵn sàng.
- **Target Users:** Người vận hành quản lý nhiều tài khoản trên bảng điều khiển trung tâm.

## Boundaries
- **Always do:** Sử dụng đúng mốc thời gian reset chính thức từ Google cho từng nhánh Tuần và 5h của cả hai nhóm model; hiển thị 2 dòng tách biệt `[Tuần: X% · ↻ đếm ngược + thanh bar]` và `[5h: Y% · ↻ đếm ngược + thanh bar]` kèm tooltip ngày giờ địa phương khi rê chuột; hiện gọn `—` khi cửa sổ đầy `100%` chưa mở chu kỳ tiêu thụ; tự động làm mới riêng tài khoản khi đồng hồ đếm ngược chạm `00:00` (có giãn cách chống lặp).
- **Ask first:** Thay đổi tiêu chí sắp xếp thứ tự ưu tiên chuyển tài khoản.
- **Never do:** Hiển thị mốc trượt mặc định `hiện tại + 5h` hoặc `hiện tại + 7d` của cửa sổ đầy `100%` chưa dùng như một chu kỳ đang bị khóa chờ hồi; gây nhấp nháy bảng khi đếm ngược từng giây; ghi lộ địa chỉ email hoặc khóa xác thực ra nhật ký.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Cho trước một tài khoản có hạn mức Tuần hoặc 5h của nhóm Gemini hoặc Claude · GPT đang tiêu thụ (`< 100%`) hoặc đang có chu kỳ tuần mở thực tế từ Google, Khi xem bảng danh sách tài khoản, Thì mỗi ô hạn mức tách 2 dòng rõ ràng hiển thị phần trăm cùng thời gian đếm ngược tương ứng (`↻ Xd YYh`, `↻ Xh YYm` hoặc `↻ MMm SSs`) và hiển thị mốc ngày giờ reset địa phương khi rê chuột.
- **AC-2:** Cho trước một tài khoản có cửa sổ hạn mức đang đầy `100%` chưa phát sinh tiêu thụ (Google bỏ trống mốc reset hoặc chỉ gắn mốc trượt mặc định bằng thời điểm lấy cộng đủ 5 giờ / 7 ngày mà không có mô tả tiêu hao), Khi chuẩn hóa và hiển thị ô hạn mức, Thì hệ thống loại bỏ mốc trượt giả và hiển thị gọn `—` kèm chú thích `Sẵn sàng`.
- **AC-3:** Cho trước một tài khoản đang bật có mốc thời gian reset vừa chạm hoặc vượt quá thời điểm hiện tại (`00:00`), Khi bộ theo dõi nền hoặc bộ đếm thời gian thực trên giao diện phát hiện hết giờ đếm ngược, Thì hệ thống tự động gọi làm mới ngầm cho riêng tài khoản đó (giãn cách an toàn tối thiểu 45 giây mỗi tài khoản) để cập nhật lại hạn mức `100%` và xếp lại thứ hạng ưu tiên.

## Clarifications & Open Questions
- **Resolved (Q1 — Bố cục ô hạn mức):** Tách 2 dòng rõ ràng trong mỗi ô: dòng 1 `[Tuần: 72% · ↻ 6d 02h + thanh bar]`, dòng 2 `[5h: 82% · ↻ 4h 42m + thanh bar]`, rê chuột hiện giờ địa phương cụ thể.
- **Resolved (Q2 — Quy ước ô 100%):** Chỉ hiện đếm ngược khi đang trong chu kỳ chờ hồi thực tế (`< 100%` hoặc có chu kỳ tuần đang mở); nếu đầy `100%` chưa dùng thì hiện gọn `—` / `Sẵn sàng`.
- **Resolved (Q3 — Tự động hồi khi chạm 00:00):** Tự động làm mới ngầm riêng tài khoản vừa chạm `00:00` để cập nhật ngay về `100%` và xếp lại thứ hạng ưu tiên.
