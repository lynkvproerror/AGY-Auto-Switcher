# Spec: Auth Lease Keepalive And Failover

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-16`

## Objective (What & Why)
- **What:** Đảm bảo 100% các luồng Agent và Subagent đang chạy tiếp tục liền mạch không bị ngắt quãng ngay cả khi tài khoản đang giữ phiên nền bị thu hồi quyền đăng nhập từ nhà cung cấp (`Your session has expired` / thu hồi mã làm mới sau 55 phút), gặp lỗi từ chối quyền truy cập (`403` yêu cầu xác minh / mất gói giữa chừng), hoặc cạn hạn mức (`429`) liên tiếp trên nhiều tài khoản trong cùng một lượt chạy dài nhiều giờ.
- **Why:** Dù cơ chế chuyển tiếp từng bước đã cứu các lỗi `401` và `429` trên đường truyền nội bộ, tiến trình nền của IDE vẫn tự kiểm tra hạn chứng chỉ trong bộ nhớ ở mốc còn 5 phút trước khi gửi yêu cầu đi. Nếu tài khoản đang neo tạm trong bộ nhớ nền bị thu hồi mã làm mới đúng vào mốc 55 phút (hoặc trong lúc phiên làm việc kéo dài quá 1 giờ chưa rảnh để đồng bộ), tiến trình nền sẽ tự báo hết phiên cục bộ trước khi yêu cầu kịp đi tới tầng cứu hộ, hoặc cơ chế tự sửa khi phiên hỏng sẽ ghi đè tài khoản mới lúc đang bận làm hủy toàn bộ Agent/Subagent. Ngoài ra lỗi `403` (mất gói / bắt xác minh đột xuất) cũng cần được chuyển tiếp tự động sang tài khoản dự phòng khỏe mạnh.
- **Target Users:** Người dùng Antigravity vận hành nhiều cuộc hội thoại Agent và Subagent song song liên tục nhiều giờ mà không chấp nhận bất kỳ gián đoạn `"Your session has expired..."` hay dừng luồng nào.

## Boundaries
- **Always do:** Run automated tests before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`); preserve `auto_resume_stalled = false`, `-H=windowsgui` (`PE_SUBSYSTEM = 2`), and zero disruption to live running conversations.
- **Ask first:** Breaking API changes, adding external dependencies, or terminating live user IDE processes.
- **Never do:** Commit secrets, bypass failing tests, trigger session-replacement `CancelAllActive()` while Agents/Subagents are busy, or touch real host WinCred from unit tests.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given một tài khoản đang giữ phiên trong bộ nhớ nền của IDE sắp chạm ngưỡng làm mới cục bộ (còn dưới 18 phút hiệu lực), When mã làm mới của tài khoản đó vẫn hợp lệ, Then hệ thống chủ động làm mới chứng chỉ sớm và gia hạn trực tiếp phiên cùng tài khoản trong bộ nhớ nền mà không hủy bất kỳ Agent/Subagent nào để tiến trình IDE không bao giờ phải tự gọi làm mới sát hạn 5 phút.
- **AC-2:** Given các Agent hoặc Subagent đang chạy bận liên tục (kể cả kéo dài nhiều giờ) và tài khoản đang neo tạm trong bộ nhớ nền bị thu hồi quyền đăng nhập (`invalid_grant`), When hệ thống phát hiện mã làm mới bị thu hồi hoặc hạn phiên cục bộ sắp hết (hoặc trạng thái xác thực cục bộ báo lỗi), Then hệ thống lập tức chuyển tầng điều phối từng bước sang tài khoản dự phòng khỏe mạnh trong `0ms` đồng thời gia hạn giữ chỗ tạm thời cho đúng định danh đang neo trong bộ nhớ nền (không đổi định danh gây hủy phiên) cho tới khi toàn bộ Agent/Subagent rảnh mới đồng bộ tài khoản mới xuống kho chứng chỉ hệ thống.
- **AC-3:** Given một bước suy luận của Agent/Subagent đi qua tầng điều phối nội bộ bị máy chủ từ chối trước khi mở luồng dữ liệu bởi lỗi `403` (bắt xác minh đột xuất, khóa quyền hoặc mất gói giữa chừng) hoặc chứng chỉ hết hạn không thể làm mới trước khi gửi, When có tài khoản dự phòng hợp lệ, Then hệ thống tự động đánh dấu loại trừ tài khoản lỗi, chuyển sang tài khoản dự phòng tiếp theo và thử lại ngay trong cùng yêu cầu để Agent/Subagent nhận phản hồi bình thường không đứt mạch.
- **AC-4:** Given nhiều tài khoản liên tiếp gặp lỗi `429` (hết hạn mức) hoặc `403` (từ chối quyền) trong cùng một bước suy luận, When hệ thống thực hiện chuỗi cứu hộ tự động, Then mỗi tài khoản vừa lỗi được cập nhật trạng thái cạn hạn mức/bị chặn ngay trong bộ nhớ xếp hạng để không bao giờ bị chọn lặp lại, đảm bảo tìm đúng tài khoản khỏe mạnh kế tiếp.

## Clarifications & Open Questions
- Không còn điểm mờ kỹ thuật: đã xác minh trực tiếp mã máy của `language_server.exe v2.40.1` (`newRefreshingTokenSource` đặt `expiryDelta = 5m` tại `0x1422eab91`; `syncWithStoredTokenLocked` tại `0x1423bea44` gọi `(*AntigravityHubAuthProvider).UpdateSession` với `0` `CancelAllActive()` khi giữ nguyên `refresh_token`/metadata của cùng tài khoản và cập nhật `access_token` kèm `newExpiry > oldInMemoryExpiry`).
