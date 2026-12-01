# Spec: Gia cố Toàn diện Chiến lược Ưu tiên Smart Burn-Rate & Cứu hộ Vét cạn

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-01`

## Objective (What & Why)
- **What:** Khắc phục triệt để 5 lỗ hổng toán học/logic và 1 điểm giật giao diện trong bộ điều phối **Chiến lược ưu tiên**: (1) tính tốc độ đốt trên phần hạn mức thực sự khả dụng trên sàn cắt và bắt buộc kiểm tra hành trình khả dụng của **cả hai bình Tuần & 5h** ($\min(\text{Tuần}, \text{5h}) - \theta_{\text{hiện tại}} \ge 12\%$) trước khi xếp vào nhóm ưu tiên; (2) chặn nhảy ping-pong ở cửa sổ `Vét tuần < 6h` khi một trong hai bình chỉ còn dưới `12%`; (3) bổ sung cơ chế **Chủ động Cứu hộ Vét cạn (`Proactive Last-Mile Rescue`)** xoay êm sang tài khoản nền bước vào `< 6h` trước Reset Tuần (còn `>= 18%`) ngay khi phiên rảnh; (4) phạt theo bình nghẽn ở nhánh dự phòng khẩn cấp và tính đúng `PoolModeBoth`; (5) giữ nguyên `100%` phần bù an toàn đa subagent khi vét cạn; (6) khóa chống giật menu chọn chiến lược và làm dịu màu nhãn tham khảo ở chế độ Cổ điển.
- **Why:** Tránh hiện tượng chọn nhầm tài khoản còn `21%` Tuần (chỉ chạy được `1%` rồi nhảy tiếp), nhảy ping-pong ở tài khoản còn `8.5%` 5h trong giờ vét cạn, chọn nhầm bình `5h = 3%` khi tất cả tài khoản đều cạn, hoặc để mất trắng quota `< 6h` ở nền khi đang ngồi trên tài khoản dài hạn.
- **Target Users:** Người vận hành chạy liên tục nhiều phiên công việc song song trên kho tài khoản lớn.

## Boundaries
- **Always do:** Chỉ chủ động cứu hộ tài khoản nền `< 6h` khi cổng an toàn xác nhận không có phiên nào đang chạy dở bước và ứng viên tương thích hoàn toàn với model đang mở; giữ trọn vẹn phần bù an toàn đa luồng khi nhiều subagent cùng chạy; tương thích ngược 100% với các chế độ cổ điển.
- **Ask first:** Thay đổi ngưỡng mặc định do người dùng đã lưu.
- **Never do:** Đảo tài khoản liên tục (áp dụng giãn cách tối thiểu `5 phút` cho cứu hộ chủ động); gây giật hoặc đóng menu đang mở trên giao diện.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Cho trước chế độ `Smart Burn-Rate` bật với ngưỡng `20%`, Khi có tài khoản A còn `21%` Tuần / `100%` 5h (còn `18h` mới reset tuần, hành trình thực tế chỉ `1%`) hoặc tài khoản B còn `< 6h` Reset Tuần nhưng bình `5h` chỉ còn `8.5%` (hành trình thực tế chỉ `2.5%`), Thì cả A và B đều không được xếp đè lên tài khoản khỏe mạnh (`67%` Tuần / `100%` 5h) để triệt tiêu hiện tượng nhảy ping-pong.
- **AC-2:** Cho trước kịch bản khẩn cấp mọi tài khoản đều dưới ngưỡng `20%` hoặc đang chạy chế độ kết hợp cả hai nhóm model (`both`), Khi xếp hạng ứng viên, Thì nhánh dự phòng ưu tiên máy có bình nghẽn $\min(\text{Tuần}, \text{5h})$ cao hơn (`18%/19%` thắng `18%/3%`), chế độ `both` lấy đúng áp lực đốt cao nhất giữa hai nhóm model mà vẫn đảm bảo cả hai bình không nghẽn, và bảo toàn cờ `HasClaudeQuota`.
- **AC-3:** Cho trước cơ chế `Last-Mile Drain` đang bật, Khi phiên có đồng thời nhiều subagent đang hoạt động thì ngưỡng vét cạn giữ nguyên `100%` phần bù đa luồng (`6% + bù đa luồng`, trần `15%`); đồng thời khi tài khoản hiện tại còn hạn dài (`> 12h`), hệ thống đang rảnh hoàn toàn và ở nền xuất hiện ứng viên tương thích còn `< 6h` trước Reset Tuần với hạn mức `>= 18%`, Thì bộ điều phối phát hiện và kích hoạt xoay êm sang ứng viên đó để cứu hạn mức sắp hết hạn.
- **AC-4:** Cho trước giao diện trung tâm điều khiển, Khi người dùng đang mở menu chọn chiến lược ưu tiên hoặc chuyển sang chế độ Cổ điển, Thì vòng lặp làm mới `2s` không làm giật giá trị menu đang mở và nhãn tốc độ đốt chuyển sang màu xám tham khảo nhẹ nhàng.

## Clarifications & Open Questions
- **Resolved:** Người dùng yêu cầu giải thích rõ cơ chế lỗi thực tế của cả 6 điểm và kiểm chứng thêm độ chính xác của lượng quota (ngày/tuần) hiển thị: đã bổ sung cơ chế retry tự động + bảo toàn dữ liệu khi Google trả thiếu nhóm Gemini dưới tải cao và giữ `BurnRatePctPerDay` hiển thị đúng `Quota Tuần ÷ số ngày còn lại`.
