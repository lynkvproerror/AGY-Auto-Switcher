# Implementation Plan: Zero Reload UI Sync Bridge

## 1. Architecture & Reusable Assets
- **Package mới `booster/internal/uisync` (100% Pure-Go, không phụ thuộc công cụ ngoài)**:
  1. **`asar.go` — Đọc, đóng gói chèn đuôi không lệch cấu trúc và khôi phục `app.asar`**:
     - Giải mã chuẩn Chromium Pickle ASAR header (`u0=4`, `u1`, `u2`, `json_len`) và cây JSON metadata.
     - Kiểm tra dấu hiệu `/* AGY_ZERO_RELOAD_UI_SYNC_V1 */` trong `dist/preload.js`.
     - Khi chèn cầu nối vào `dist/preload.js`: giữ nguyên 100% khối payload gốc (`raw[baseOffset:]`) để mọi `offset`/`size`/`integrity` của hàng trăm tệp khác không hề thay đổi; nối bản `preload.js` mới vào cuối payload (`offset = len(oldPayload)`) và tính lại chuẩn xác `SHA256` tổng + mảng `blocks` (`blockSize = 4MB`) cho mục `dist/preload.js`.
     - Quản lý vòng đời tệp an toàn trên Windows:
       - Luôn tạo bản sao lưu gốc `app.asar.agy-orig.bak` (và cập nhật lại `.bak` nếu phát hiện `app.asar` gốc vừa được bộ cập nhật của Antigravity thay mới mà chưa có marker!).
       - Nếu `Antigravity.exe` đang tắt: ghi tạm và `os.Rename` nguyên tử thẳng vào `app.asar`.
       - Nếu `Antigravity.exe` đang chạy (`ERROR_SHARING_VIOLATION` khi rename và Electron đang giữ bảng offset cũ trong RAM): ghi ra `app.asar.agy-staged` (tuyệt đối không chạm tệp `app.asar` đang mở!) và chạy goroutine `RunAutoApplyWatcher` canh mỗi `1s` — ngay khoảnh khắc `Antigravity.exe` thoát (hoặc giữa nhịp tắt/mở của *Restart to Update*), lập tức áp dụng nguyên tử trong `< 20ms`.
  2. **`hub.go` — Kênh đánh thức tức thời Long-Poll (`Hub`)**:
     - Giữ bộ đếm `seq uint64`, `lastEmail string`, số lượng client giao diện đang kết nối `activeWaiters` / `lastSeenAt`.
     - `Notify(email string)` tăng `seq` và đóng kênh broadcast `notifyCh` để đánh thức mọi kết nối `Wait(ctx, sinceSeq, timeout)` trong `< 2ms`.
  3. **Đoạn mã cầu nối trong `dist/preload.js` (`bridgePayloadJS`)**:
     - Bọc an toàn trong `if (!isRemoteWindow)` và kiểm tra đúng top-level frame `127.0.0.1` / `localhost` giống hệt `installCustomFlagOverridesSync` của Google.
     - Dùng `electron_1.webFrame.executeJavaScript(...)` cài đặt trình bắt `window.setInterval` khi `delay === 600000` (`6E5`) lưu vào `Map` (tự dọn khi `clearInterval`) và hàm `window.__agyTriggerUserStatusSync()`, kèm bắt sự kiện `focus` / mở `Settings` có giãn cách an toàn.
     - Chạy vòng lặp Long-Poll êm ái tới `http://127.0.0.1:18990/api/ui-sync/wait?since=<seq>` (im lặng tự thử lại sau `5s` nếu daemon tạm dừng, không in lỗi đỏ ra Console). Ngay khi nhận `seq` mới, gọi `window.__agyTriggerUserStatusSync()` tức thì (và bồi thêm 1 nhịp sau `700ms`) để cập nhật tên, email, gói cước và danh sách model trên giao diện trong `< 0.3s` với `0` reload!
- **Tích hợp vào `Engine`, `Server` và `Control Center UI`**:
  - `booster/internal/switcher/engine.go`: thêm callback `OnUISync func(targetEmail string)` trong `EngineDeps`, gọi ngay sau `executePreparedSwitchLocked` và `ReconcilePinnedAccount`.
  - `booster/internal/server/server.go`:
    - `GET /api/ui-sync/wait` (CORS `Access-Control-Allow-Origin: *`, trả JSON `{"seq": ..., "email": ...}`).
    - Mở rộng `/api/status` trả thêm trường `"ui_sync"` (`status`: `"connected"` | `"patched_awaiting_window"` | `"staged_pending_restart"` | `"unavailable"`, `connected_clients`, `asar_patched`, `staged_ready`).
    - `POST /api/ui-sync/activate`: kiểm tra nghiêm ngặt `IdleGate` — nếu đang có bất kỳ Agent, Subagent hoặc lệnh RAN nào đang chạy thì trả `409 Conflict` bảo vệ tuyệt đối; chỉ khi `0 Agent · 0 Subagent · 0 lệnh con` mới cho phép đóng mềm cửa sổ `Antigravity.exe`, áp dụng `app.asar.agy-staged` và mở lại `Antigravity.exe`.
  - `booster/internal/server/ui/index.html`:
    - Hiển thị huy hiệu trạng thái `UI Live-Sync` gọn gàng ở chân thẻ Tài khoản đang chạy (cạnh trạng thái `Idle-Gate`), kèm nút `⚡ Kích hoạt UI Sync` chỉ bật khi đang ở trạng thái chờ khởi động lại lần đầu và `Idle-Gate` hoàn toàn rảnh.

## 2. Verification & Risks
- **Unit & Integration Tests (`go test ./...`)**:
  - `booster/internal/uisync/asar_test.go`: Tạo gói ASAR chuẩn Chromium Pickle giả lập nhiều tệp, kiểm tra đóng gói khi đóng ứng dụng, dựng `staged` khi ứng dụng đang mở rồi tự hoán đổi khi đóng, kiểm tra tính đúng đắn của `SHA256` integrity, tính lũy đẳng (idempotent), tự cập nhật khi bản gốc nâng cấp phiên bản mới, và khôi phục byte-for-byte từ `.bak`.
  - `booster/internal/uisync/hub_test.go` & `booster/internal/server/server_test.go`: Kiểm tra Long-Poll `/api/ui-sync/wait` thức dậy tức thì `< 20ms` khi Switcher chuyển tài khoản, và kiểm tra `/api/ui-sync/activate` chặn `409` khi `IdleGate` báo đang bận!
