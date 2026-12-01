# Implementation Plan: Khắc Phục Lỗi Nút Chuyển Bị Ghi Đè Ngược & Sửa Nhận Diện Popup Onboarding

## 1. Thiết kế Chi tiết Giải quyết 2 Vấn đề Gốc
1. **Chặn ghi đè ngược `onTokenRefreshed` & Tăng tốc nút `[⚡ Chuyển]` (`wincred_windows.go`, `engine.go`, `index.html`):**
   - Trong `booster/internal/switcher/wincred_windows.go`: bổ sung `DefaultReadWinCredWriterID() string` đọc trường `writer_id` từ `gemini:antigravity`.
   - Trong `booster/internal/switcher/engine.go`:
     - Bổ sung `ReadStoredWriterID func() string` vào `EngineDeps` và cờ `pinnedBySwitcher bool` trên `Engine` (bật `true` mỗi khi `executePreparedSwitchLocked` ghi chứng chỉ mang tiền tố `"agy-purego-"`).
     - Trong `ReconcilePinnedAccount`: khi `storedEmail != pinned`, kiểm tra `writerID`; nếu `pinnedBySwitcher == true` và `writerID != ""` không mang tiền tố `"agy-purego-"` (tức bị `AuthClient.onTokenRefreshed` của `language_server.exe` ghi đè ngầm bằng `writer_id` ngẫu nhiên), **không đầu hàng đổi `pinnedEmail`** mà lập tức ghi đè lại chứng chỉ của `pinned` và gọi `HotSwapLS` khôi phục phiên về đúng `pinned`! (Nếu cùng một tiến trình cũ tái phạm ghi đè `>= 2` lần trong 2 phút, tự động dùng `RecycleLSWithReassert` khi rảnh để dọn sạch goroutine rò rỉ đó).
     - Chuyển `e.waitOptimalSwitchBoundary(ctx, mode)` vào bên trong nhánh `if !hotSwapped` (trước `RecycleLSWithReassert`) để thao tác bấm `[⚡ Chuyển]` đi thẳng vào `HotSwapLS` trong `~0.9–1.2s` thay vì bị kẹt chờ `3–6s` bởi lệnh con.
   - Trong `booster/internal/server/ui/index.html`:
     - Thêm khóa chống rớt cú nhấp `pointerDownUntil` trên `#accountsTbody` để vòng lặp `refreshStatus()` mỗi `2s` không xóa DOM nút `[⚡ Chuyển]` ngay giữa nhịp `pointerdown -> click`.
     - Khi bấm `[⚡ Chuyển]`, đổi ngay nhãn nút vừa bấm sang `⏳ Đang chuyển...` để phản hồi tức thì.
2. **Sửa lỗi `ControlType.Text` cho tiêu đề `<h2>` & Chạy Bộ Canh Popup Liên Tục (`onboarding_windows.go`, `onboarding_other.go`, `engine.go`):**
   - Trong `onboarding_windows.go`:
     - Sửa `Test-IsTermsModalContainer`: kiểm tra `$ct -eq 'ControlType.Text' -or $ct -eq 'ControlType.Heading'` cho dòng tiêu đề bắt đầu bằng `'One last thing before getting started'` hoặc bằng `'Terms of Service & Data Use'`, đi kèm dòng mô tả chính xác (`'A few things to know, and a couple settings to review.'`, `'Optimized for you'`, `'Built to help, not hurt'`, `'Terms and Privacy:'`) trong khung cha `6..120` phần tử.
     - Bổ sung `RunOnboardingPopupWatcher(ctx context.Context)`: khởi chạy **1 tiến trình PowerShell ẩn duy nhất** chạy vòng lặp nhẹ mỗi `900ms` suốt vòng đời daemon (tốn ~0% CPU nhờ chỉ lọc nhanh `ControlType.Button` tên `'Continue'` trước), đảm bảo dù hộp thoại bật trễ 1 phút hay 10 phút sau khi đổi nóng cũng bị kích hoạt `Invoke()` đóng ngầm trong vòng `<1s`.

## 2. Danh sách File tác động
1. `booster/internal/switcher/wincred_windows.go`
2. `booster/internal/switcher/onboarding_windows.go`
3. `booster/internal/switcher/onboarding_other.go`
4. `booster/internal/switcher/engine.go`
5. `booster/internal/server/ui/index.html`
6. `booster/internal/switcher/switcher_test.go`

## 3. Chiến lược Kiểm chứng
- TDD `RED -> GREEN` kiểm tra `ReconcilePinnedAccount` chặn đứng hành vi ghi đè `writer_id` lạ của `language_server` và khôi phục đúng tài khoản vừa bấm `[⚡ Chuyển]`, đồng thời kiểm tra `HotSwapLS` không bị nghẽn bởi `waitOptimalSwitchBoundary`.
- Chạy test thực tế trên màn hình để xác minh cả thao tác chuyển tài khoản lẫn bộ canh tự đóng popup.
