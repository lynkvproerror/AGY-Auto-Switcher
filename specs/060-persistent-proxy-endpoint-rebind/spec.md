# Spec: Persistent Proxy Endpoint Rebind

- **Status:** `completed`
- **Profile:** `api`
- **Created:** `2026-12-17`

## Objective (What & Why)
- **What:** Đảm bảo đường định tuyến nội bộ từ tiến trình ngôn ngữ của IDE qua cổng điều phối từng bước luôn được gắn lại tức thì sau mọi thao tác đổi nóng trên bộ nhớ, gia hạn phiên cùng tài khoản, chuyển tài khoản từng bước lúc đang bận, hoặc khi tiến trình IDE tự động làm mới phiên ngầm — tuyệt đối không để tiến trình IDE âm thầm quay về gọi thẳng máy chủ gốc bằng chứng chỉ cũ trong bộ nhớ khi giao diện đã báo chuyển sang tài khoản mới.
- **Why:** Qua kiểm tra thực tế ca chuyển từ `hoanguyengptbusiness@gmail.com` sang `kiemay.kma@gmail.com` lúc `02:01:21`: ở các lần gia hạn phiên (`00:12:27`) và đổi nóng lúc rảnh (`00:37:20`), hàm nội bộ của tiến trình IDE tự ghi đè lại địa chỉ máy chủ về mặc định trong bộ nhớ, nhưng bộ nhớ đệm theo mã tiến trình của trình điều phối vẫn tưởng tiến trình đó đã gắn xong nên không gọi gắn lại. Hệ quả là khi đổi tiếp nối từng bước lúc đang chạy 5 Agent + 6 Subagent, nhãn hiển thị đã sang `kiemay.kma@gmail.com` nhưng lưu lượng thực tế lại rớt thẳng về máy chủ gốc trên `hoanguyengptbusiness@gmail.com`.
- **Target Users:** Người dùng Antigravity chuyển đổi tài khoản thủ công hoặc tự động ngay trong lúc nhiều Agent và Subagent đang chạy song song.

## Boundaries
- **Always do:** Run automated tests before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`); preserve `-H=windowsgui` (`PE_SUBSYSTEM = 2`) and zero interruption to running conversations.
- **Ask first:** Breaking API contracts or terminating user IDE sessions.
- **Never do:** Trust stale per-PID endpoint binding cache across token hydration/session updates, or interrupt in-flight Agent/Subagent turns.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given tiến trình IDE vừa thực hiện đổi nóng tài khoản lúc rảnh hoặc gia hạn phiên cùng tài khoản (khiến địa chỉ máy chủ nội bộ trong tiến trình IDE bị đặt lại về mặc định), When quá trình đồng bộ phiên hoàn tất, Then trình điều phối tự động xóa trạng thái đệm cũ và gắn lại ngay địa chỉ điều phối cục bộ để mọi bước suy luận kế tiếp luôn đi qua tầng điều phối.
- **AC-2:** Given nhiều Agent/Subagent đang chạy bận và người dùng (hoặc bộ tự động) kích hoạt chuyển tài khoản theo chế độ nối tiếp từng bước, When lệnh chuyển thực thi, Then trình điều phối cưỡng bức gắn lại địa chỉ điều phối cục bộ ngay trong bước chuyển trước khi xác nhận hoàn tất để bước suy luận kế tiếp chắc chắn dùng ngay tài khoản mới vừa chọn.
- **AC-3:** Given tiến trình IDE tự làm mới chứng chỉ ngầm sau nhiều chục phút chạy liên tục làm mất định tuyến cục bộ mà không đi qua lệnh của trình điều phối, When hệ thống phát hiện đang có Agent bận nhưng tầng điều phối không nhận được lưu lượng trong ngưỡng giám sát, Then hệ thống tự động gắn lại địa chỉ điều phối cục bộ mà không làm ngắt bất kỳ Agent/Subagent nào.

## Clarifications & Open Questions
- Đã xác minh trực tiếp mã máy `language_server.exe v2.40.1`: `(*AntigravityHubAuthProvider).UpdateEndpointURL` (`0x1422f7875`) ghi đè `[rsi + 0x110]` về `"https://daily-cloudcode-pa.googleapis.com"` mỗi khi `(*AuthClient).hydrateStoredToken` hoặc `(*AuthClient).updateSessionLocked` chạy; trong khi `(*Server).SetCloudCodeURL` (`0x1440848a0`) đặt lại `[rsi + 0x110]` an toàn với `0` `CancelAllActive()`.
