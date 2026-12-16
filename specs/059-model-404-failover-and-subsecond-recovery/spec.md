# Spec: Model 404 Failover And Subsecond Recovery

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-16`

## Objective (What & Why)
- **What:** Khóa kín 3 trường hợp biên cuối cùng có thể làm gián đoạn luồng Agent/Subagent: (1) tự động chuyển tiếp sang tài khoản tương thích khi gặp lỗi từ chối model theo phân nhóm tài khoản (`404` không tìm thấy thực thể model), (2) chịu tải các bước suy nghĩ sâu kéo dài tới 5 phút trước khi có byte đầu tiên, tự thử lại khi kết nối mạng nhàn rỗi bị ngắt và mở rộng chuỗi nhảy dự phòng lên 8 chặng liên tiếp, (3) phục hồi tiến trình điều phối dưới 0.8 giây khi bị tắt cưỡng bức và xả êm toàn bộ luồng dữ liệu đang truyền trước khi dừng hoặc nâng quyền hệ thống.
- **Why:** Đảm bảo dù người dùng dùng model preview/Claude giữa kho tài khoản hỗn hợp nhiều phân nhóm, chạy tác vụ suy nghĩ sâu trên 90 giây, gặp nhiều tài khoản lỗi liên tiếp trong kho lớn, hay chính tiến trình điều phối bị tắt đột ngột/tự nâng quyền, các luồng Agent và Subagent đang chạy vẫn tiếp tục liền mạch không đứt kết nối.
- **Target Users:** Người dùng Antigravity chạy đồng thời nhiều phiên Agent và Subagent dài hạn trên kho hàng chục tài khoản nhiều gói khác nhau.

## Boundaries
- **Always do:** Run automated tests before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`); preserve `-H=windowsgui` (`PE_SUBSYSTEM = 2`) and zero disruption to live IDE chats.
- **Ask first:** Breaking API contracts, adding external dependencies, or modifying unrelated user settings.
- **Never do:** Commit secrets, bypass failing tests, or sever in-flight LLM streams during planned daemon handoffs.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given một bước suy luận của Agent/Subagent yêu cầu một model cụ thể nhưng tài khoản hiện tại bị máy chủ từ chối vì chưa mở quyền model đó (`404`), When có tài khoản dự phòng hợp lệ hỗ trợ model này, Then hệ thống tự động ghi nhớ tài khoản vừa lỗi không hỗ trợ model đó, chuyển ngay sang tài khoản tương thích kế tiếp và hoàn tất bước suy luận trong cùng yêu cầu mà không báo lỗi lên IDE.
- **AC-2:** Given một bước suy luận đi qua tầng điều phối gặp chuỗi nhiều tài khoản lỗi liên tiếp (tới 7 tài khoản lỗi trước tài khoản khỏe mạnh thứ 8), hoặc kết nối nhàn rỗi bị máy chủ đóng ngầm ngay trước khi nhận phản hồi, hoặc bước suy nghĩ sâu cần trên 90 giây (tới 5 phút) để trả tiêu đề đầu tiên, When yêu cầu vẫn còn hiệu lực, Then tầng điều phối tự mở lại kết nối sạch, nhảy đủ tối đa 8 chặng và giữ chờ tới 5 phút để trả luồng dữ liệu thành công thay vì cắt sớm thành lỗi cổng trung gian.
- **AC-3:** Given tiến trình điều phối dừng có chủ đích, nhận tín hiệu hệ thống hoặc tự khởi động lại để nâng quyền giao tiếp cửa sổ trong lúc đang có luồng dữ liệu suy luận đang truyền dở, When quá trình dừng diễn ra, Then hệ thống tách định tuyến IDE về máy chủ gốc trước để không nhận thêm bước mới, chờ luồng đang truyền dở hoàn tất êm ái rồi mới đóng cổng mạng; và nếu tiến trình bị tắt cưỡng bức đột ngột, trình giám sát dựng lại tiến trình mới trong dưới 0.8 giây.

## Clarifications & Open Questions
- Đã xác minh đầy đủ từ mã nguồn hiện tại (`sorter.go`, `quota.go`, `proxy.go`, `supervise_windows.go`, `main.go`): trường `"model"` nằm ngay ở cấp cao nhất của gói tin `/v1internal:streamGenerateContent` & `:generateContent`, và mutex nhân Windows giải phóng tức thì ngay khi tiến trình bị tắt cưỡng bức nên có thể xác nhận chết với `DeadConfirms = 1` ở chu kỳ `350ms`.
