# Implementation Plan: Tự Động Chặn & Đóng Ngầm Popup Điều Khoản Khi Chuyển Tài Khoản

## 1. Kiến trúc Giải pháp 2 Lớp (Pure-Go + Native Windows UIA)
- **Lớp 1 — Đồng bộ trước tệp `app_storage.json` (`booster/internal/switcher/onboarding.go`):**
  - Hàm `DefaultAppStoragePath()` trả về `%APPDATA%\Antigravity\app_storage.json`.
  - Hàm `SyncAppStorageOnboardingEmail(storagePath string, email string) (changed bool, err error)`:
    - Đọc tệp JSON hiện tại (nếu chưa tồn tại thì khởi tạo map rỗng; nếu tệp đang bị khóa ghi tạm thời hoặc JSON lỗi thì bỏ qua an toàn không ghi đè mất dữ liệu).
    - Nếu `agy.onboarding.lastLoginUsername` đã khớp `email` và `agy.onboarding.lastLoginIsGcpTos == "false"` (và không còn khóa cũ `jetski.onboarding.*`) thì trả `changed = false` ngay (0 ghi đĩa thừa).
    - Ngược lại, cập nhật `"agy.onboarding.lastLoginUsername": email`, `"agy.onboarding.lastLoginIsGcpTos": "false"`, xóa khóa di sản `"jetski.onboarding.lastLoginUsername"` / `"jetski.onboarding.lastLoginIsGcpTos"`, và ghi nguyên tử qua tệp `.tmp` kèm cơ chế thử lại ngắn nếu tệp đang bận.
- **Lớp 2 — Đóng ngầm hộp thoại qua Windows UI Automation (`booster/internal/switcher/onboarding_windows.go` & `onboarding_other.go`):**
  - Hàm `DismissOnboardingModal(ctx context.Context) (dismissed int, err error)`:
    - Khởi chạy tiến trình ẩn hoàn toàn (`CREATE_NO_WINDOW`, không hiện cửa sổ, không chiếm tiêu điểm) dùng `System.Windows.Automation` quét các cửa sổ `Chrome_WidgetWin_1` thuộc tiến trình `Antigravity`.
    - Thực hiện tối đa `7` nhịp quét cách nhau `450ms` (nhịp 1 đánh thức cây trợ năng lười `29 -> 912` node của nhân Chromium; các nhịp sau bắt ngay hộp thoại vừa render sau khi đổi nóng RAM).
    - **Chốt chặn an toàn tuyệt đối:** Chỉ khi bên trong cửa sổ `Antigravity` xuất hiện phần tử có `Name` khớp `"One last thing before getting started"` hoặc `"A few things to know, and a couple settings to review"` hoặc `"Terms of Service & Data Use"`, mới tìm nút `Button` có `Name == "Continue"` và gọi `InvokePattern.Invoke()` trực tiếp dưới nền rồi kết thúc sớm.
- **Tích hợp vào `Engine` (`booster/internal/switcher/engine.go`):**
  - Bổ sung `AppStoragePath string` và `DismissOnboarding func(ctx context.Context) (int, error)` vào `EngineDeps` (cho phép tiêm mock 100% trong unit test).
  - Trong `executePreparedSwitchLocked`: gọi `SyncAppStorageOnboardingEmail` ngay trước khi đổi token/recycle, và sau khi chuyển xong kích hoạt bất đồng bộ `DismissOnboarding` để tự tắt ngay popup nếu đổi nóng trên RAM.
  - Trong `Engine.Run`: theo dõi `lastOnboardingEmail`; ngay khi khởi động hoặc mỗi khi phát hiện email phiên hoạt động thay đổi (kể cả đổi từ bên ngoài), tự động đồng bộ `app_storage.json` và kích hoạt `DismissOnboarding` một lần cho email mới.

## 2. Danh sách File tác động
1. `booster/internal/switcher/onboarding.go`
2. `booster/internal/switcher/onboarding_windows.go`
3. `booster/internal/switcher/onboarding_other.go`
4. `booster/internal/switcher/engine.go`
5. `booster/internal/switcher/switcher_test.go`

## 3. Chiến lược Kiểm chứng
- TDD `RED -> GREEN` kiểm tra: (1) `SyncAppStorageOnboardingEmail` bảo toàn mọi khóa khác, xóa khóa cũ `jetski.onboarding.*`, không ghi hỏng khi JSON lỗi; (2) `Engine` tự động đồng bộ `app_storage.json` và gọi `DismissOnboarding` khi chuyển tài khoản cũng như khi phát hiện email mới trong vòng lặp nền.
- `go test -count=1 ./...` pass 100%, `sdd_helper.py audit` đạt `6/6`.
- Build, triển khai live daemon và push lên `origin/main`.
