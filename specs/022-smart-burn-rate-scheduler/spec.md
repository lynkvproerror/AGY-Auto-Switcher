# Spec: Điều phối Tối ưu Hạn mức & Thời gian Reset (Smart EDF Burn-Rate + 5h Pipeline + Last-Mile Drain)

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-01`

## Objective (What & Why)
- **What:** Xây dựng bộ điều phối chọn ứng viên và cắt ngưỡng chuyển tài khoản tự động dựa đồng thời trên cả 4 tham số `(Hạn mức Tuần, Mốc Reset Tuần, Hạn mức 5h, Mốc Reset 5h)`: (1) đặt chế độ **Tối ưu theo hạn Reset (`Smart Burn-Rate`)** làm mặc định (có tùy chọn chuyển về chế độ cũ trên giao diện), ưu tiên đốt các tài khoản có tỷ lệ `% Tuần / thời gian còn lại trước giờ Reset Tuần` cao nhất kết hợp đệm thông thoáng bình `5h` và thưởng vét bình `5h` sắp hồi `< 60 phút`; (2) bật cơ chế **Vét cạn phút chót (`Last-Mile Drain`)** hạ ngưỡng chuyển xuống `~6%` khi còn `< 6 giờ` trước Reset Tuần (hoặc `< 45 phút` trước Reset 5h khi bình Tuần dồi dào); (3) hiển thị trực quan chỉ số tốc độ cần đốt (`🔥 X%/ngày`, `🔥 Vét <6h`, `⚡ Vét 5h`) trên bảng tài khoản.
- **Why:** Xếp hạng tĩnh theo `% Tuần cao nhất` làm tiêu hao các tài khoản mới mở chu kỳ (còn 6–7 ngày) trong khi bỏ mặc hàng trăm phần trăm hạn mức của các tài khoản sắp đến hạn reset tuần trong vài ngày tới, gây lãng phí lớn hạn mức bị xóa trắng khi tới kỳ reset.
- **Target Users:** Người vận hành nhiều tài khoản muốn chạy liên tục không gián đoạn và tận dụng tối đa 100% hạn mức trước mỗi kỳ làm mới của Google.

## Boundaries
- **Always do:** Bảo toàn phân tầng gói (`ULTRA > PRO > FREE`) và tính tương thích model của phiên đang chạy; chống nhảy qua lại liên tục (`ping-pong`) bằng ngưỡng đệm bình `5h` khi chọn ứng viên vào ca; bảo toàn tài khoản nguyên bản `100%` chưa mở đồng hồ tuần khi các tài khoản đang mở có áp lực đốt cao hơn; giữ nguyên khả năng chọn lại chế độ cũ (`Tuần cao → 5h cao` / `5h cao → Tuần cao`) trên bảng cấu hình.
- **Ask first:** Thay đổi chu kỳ quét nền mặc định.
- **Never do:** Hạ ngưỡng cắt xuống `0%` gây lỗi ngắt quãng phiên làm việc; ghi lộ email hoặc khóa xác thực ra nhật ký.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Cho trước chế độ `Smart Burn-Rate` đang bật và hai tài khoản cùng gói đều có bình `5h` thông thoáng, trong đó Tài khoản A còn `67%` Tuần nhưng chỉ còn `3 ngày` đến lúc Reset Tuần (`~21.5%/ngày`) và Tài khoản B còn `75%` Tuần nhưng còn `6.2 ngày` đến lúc Reset Tuần (`~12.1%/ngày`), Khi xếp hạng ứng viên chuyển đổi, Thì Tài khoản A được xếp trên Tài khoản B để tiêu thụ hết trước hạn reset, đồng thời bảo toàn tài khoản nguyên bản `100%` chưa mở đồng hồ nếu áp lực đốt thấp hơn.
- **AC-2:** Cho trước chế độ `Smart Burn-Rate` đang bật và một ứng viên tuy có áp lực đốt Tuần cao nhưng bình `5h` hiện chỉ còn sát ngưỡng cắt (`22%`, còn hơn 2 giờ mới hồi 5h) trong khi ứng viên khác có bình `5h` thông thoáng (`100%`), Khi chọn tài khoản chuyển vào, Thì hệ thống ưu tiên ứng viên có bình `5h` thông thoáng để chạy liền mạch (trừ trường hợp ứng viên sắp Reset Tuần `< 6h` hoặc sắp Reset 5h `< 60 phút` được thưởng vét cạn).
- **AC-3:** Cho trước cơ chế `Last-Mile Drain` đang bật trên phiên đang hoạt động, Khi tài khoản hiện tại còn `< 6 giờ` trước giờ Reset Tuần (hoặc còn `< 45 phút` trước giờ Reset 5h trong khi bình Tuần vẫn `>= 35%`), Thì ngưỡng tự động chuyển được hạ động xuống mức vét cạn an toàn (`~6%` cộng bù đa luồng nhẹ) và các ứng viên còn `< 6h` trước Reset Tuần có hạn mức `> 8%` vẫn được phép đưa vào vét nốt.
- **AC-4:** Cho trước giao diện trung tâm điều khiển, Khi người dùng xem bảng cấu hình và danh sách tài khoản, Thì giao diện cho phép chuyển đổi giữa `Tối ưu hạn Reset (Smart Burn-Rate)` và chế độ cũ, bật/tắt `Vét cạn phút chót`, đồng thời hiển thị nhãn tốc độ đốt (`🔥 X%/ngày` / `🔥 Vét <6h` / `⚡ Vét 5h`) rõ ràng trên từng dòng tài khoản.

## Clarifications & Open Questions
- **Resolved (Q1 — Tích hợp chế độ):** Đặt `Smart Burn-Rate` làm mặc định và có tùy chọn chuyển đổi về chế độ cũ trên UI.
- **Resolved (Q2 — Vét cạn phút chót):** Bật mặc định hạ ngưỡng xuống `~6%` khi `< 6h` Reset Tuần hoặc `< 45 phút` Reset 5h (khi Tuần dồi dào).
- **Resolved (Q3 — Hiển thị chỉ số trên bảng):** Hiển thị gọn chỉ số tốc độ đốt (`🔥 X%/ngày` / nhãn ưu tiên vét) ở cột Trạng thái & Tooltip.
