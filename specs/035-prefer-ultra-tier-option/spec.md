# Spec: Prefer Ultra Tier Option

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-04`

## Objective (What & Why)
- **What:** Bổ sung tùy chọn cấu hình động "Ưu tiên gói cao cấp nhất (Ultra)" trên bảng điều khiển trung tâm để người vận hành chủ động bật hoặc tắt chế độ ưu tiên tuyệt đối cho các tài khoản hạng cao nhất (Ultra): khi bật, hệ thống luôn xếp các tài khoản hạng cao nhất lên đầu danh sách ứng viên và tự động đôn phiên làm việc đang chạy trên hạng thấp hơn sang tài khoản hạng cao nhất ngay khi có hạn mức dồi dào; khi tắt, các tài khoản hạng cao nhất và hạng tiêu chuẩn trả phí được xếp ngang hàng để luân chuyển công bằng theo áp lực đốt hạn mức trước giờ làm mới.
- **Why:** Khi trong kho có đồng thời tài khoản hạng cao nhất và hàng chục tài khoản trả phí tiêu chuẩn, người dùng cần quyền lựa chọn linh hoạt giữa hai mục tiêu: hoặc khai thác tối đa sức mạnh và hạn mức lớn của tài khoản hạng cao nhất trước tiên (kể cả tự chuyển sang ngay mà không phải đợi tài khoản tiêu chuẩn cạn kiệt), hoặc tắt chế độ ưu tiên riêng để hệ thống tự động đốt các tài khoản trả phí tiêu chuẩn sắp đến giờ làm mới tuần nhằm tránh lãng phí hạn mức.
- **Target Users:** Người quản lý dàn tài khoản đa phân khúc (có cả hạng cao nhất lẫn hạng trả phí tiêu chuẩn) muốn kiểm soát tức thời thứ tự ưu tiên khai thác chỉ bằng một nút gạt trên bảng điều khiển.

## Boundaries
- **Always do:** Mặc định bật tùy chọn ưu tiên tài khoản hạng cao nhất để tương thích mượt với cấu hình cũ; bảo vệ chống nhảy qua lại liên tục bằng biên độ đệm an toàn trên ngưỡng chuyển đổi (tính cả tải hội thoại ngữ cảnh lớn); tách hiển thị rõ số lượng tài khoản hạng cao nhất trên huy hiệu tổng kết đầu trang và mô tả chiến lược xếp hạng; lưu trữ bền vững tùy chọn cấu hình và chạy kiểm thử tự động toàn diện.
- **Ask first:** Thay đổi thứ tự bảo vệ của tài khoản dùng thử giới hạn hoặc tài khoản miễn phí so với nhóm trả phí đầy đủ.
- **Never do:** Đưa thông tin cá nhân, địa chỉ thư điện tử thực tế, đường dẫn cục bộ hoặc khóa bí mật vào kho mã nguồn; tự động chuyển sang tài khoản hạng cao nhất khi tài khoản đó đang tắt, bị khóa xác minh, không tương thích mô hình đang chạy hoặc đang sát ngưỡng cạn kiệt.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given tùy chọn ưu tiên hạng cao nhất đang được bật trên cấu hình động, When hệ thống xếp hạng danh sách tài khoản hợp lệ, Then mọi tài khoản hạng cao nhất đủ hạn mức luôn đứng trên toàn bộ tài khoản trả phí tiêu chuẩn bất kể điểm áp lực đốt theo ngày của tài khoản tiêu chuẩn cao hơn.
- **AC-2:** Given tùy chọn ưu tiên hạng cao nhất và chế độ tự động chuyển đổi đều đang bật trong khi phiên làm việc hiện tại đang nằm trên tài khoản hạng thấp hơn, When trong kho xuất hiện hoặc vừa hồi phục một tài khoản hạng cao nhất tương thích mô hình và có hạn mức vượt ngưỡng an toàn cộng biên độ đệm chống dao động, Then hệ thống tự động chuyển phiên làm việc sang tài khoản hạng cao nhất đó (cả trong vòng giám sát nền lẫn ngay khi người dùng vừa bật tùy chọn).
- **AC-3:** Given người dùng tắt tùy chọn ưu tiên hạng cao nhất trên bảng điều khiển, When hệ thống tính toán thứ hạng ứng viên, Then tài khoản hạng cao nhất và tài khoản trả phí tiêu chuẩn có cùng bậc phân khúc trả phí đầy đủ, được sắp xếp thuần túy theo chiến lược đang chọn (áp lực đốt trước giờ làm mới tuần hoặc tỷ lệ hạn mức còn lại) và không cưỡng bức chuyển phiên đang chạy trên tài khoản tiêu chuẩn sang hạng cao nhất khi chưa chạm ngưỡng.
- **AC-4:** Given bảng điều khiển trung tâm được tải lên, When kho tài khoản có tài khoản hạng cao nhất, Then khu vực cấu hình động hiển thị nút gạt ưu tiên hạng cao nhất áp dụng tức thì, thanh huy hiệu tổng kết đầu trang tách riêng số lượng tài khoản hạng cao nhất khỏi hạng tiêu chuẩn, và dòng mô tả chiến lược phản ánh đúng trạng thái đang bật hay tắt ưu tiên.

## Clarifications & Open Questions
- Yêu cầu rõ ràng và trực tiếp; mặc định bật (`true`) cho cấu hình mới hoặc tệp cấu hình cũ chưa có trường này để giữ hành vi nhất quán, đồng thời cho phép bật/tắt tức thời trên giao diện.
