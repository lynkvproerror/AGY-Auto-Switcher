# Implementation Plan: Streamlined Control Center And Auto Prime

## 1. Architecture & Reusable Assets
- **`booster/internal/switcher/primer.go` & `engine.go`**:
  - Tái sử dụng `Engine.PrimeUntouchedTimers(ctx, false)` (vốn đã có bảo vệ gói `PRO`/`PRO_TRIAL`/`ULTRA`, bỏ qua `FREE`/`off`, loại trừ `enabledCreditTypes` bảo toàn AI Credits 100%, và `autoPrimeFailCooldown = 15m`).
  - Bổ sung `Engine.TriggerAutoPrimeAsync()` sử dụng cờ gom nhóm (`primeWorkerRunning` / `primeRerunNeeded`) để khi nhiều sự kiện xảy ra liên tiếp (ví dụ nạp hàng loạt hoặc làm mới đơn lẻ + chuyển tài khoản), hệ thống gom gọn và đảm bảo luôn chạy vét 1 lượt cuối mà không bỏ sót tài khoản mới.
  - Gắn `TriggerAutoPrimeAsync()` vào toàn bộ các điểm vòng đời:
    1. `Engine.SwitchManual` & `Engine.TriggerAutoSwitch` (mồi trước bình 5h cho ứng viên vừa đôn lên Top 3 dự phòng sau khi chuyển).
    2. `Engine.Run`, `Engine.RefreshExpiredResetBuckets`, `Engine.VerifyAndHydrateImportedAccount`.
    3. `server.go`: `POST /api/switcher/refresh-quota` (cả làm mới toàn bộ lẫn làm mới 1 tài khoản khi đồng hồ chạm `00:00`), `POST /api/switcher/toggle-account` (khi bật lại `status == "on"`), `POST /api/switcher/open-verify`.
    4. `cmd/as-oauth-booster/main.go`: callback `OnAuthorized` luôn chạy ngầm `RefreshQuotas` + `TriggerAutoPrimeAsync()` cho mọi tài khoản vừa ủy quyền OAuth hoặc tự nạp từ Browser Scanner.
- **`booster/internal/server/ui/index.html` (Operational Design System — Dense, Calm, On-Demand)**:
  - **Loại bỏ nhiễu thị giác (`AC-1`)**:
    - Xóa hoàn toàn `#storesBar` (cùng CSS `.stores-bar` và đoạn render đường dẫn kho trong `refreshStatus()`).
    - Xóa hoàn toàn nút `#btnPrimeTimers` (`⏱️ Mồi đồng hồ`), hàm `primeTimersNow()`, và checkbox `#cfgAutoPrime` trên thẻ Cấu hình Động (giữ `auto_prime_timers: true` tự động mặc định từ UI, kèm dòng chú thích trạng thái tự động ngầm gọn nhẹ).
  - **Ngăn kéo Công cụ Thông minh ngay đầu bảng Tài khoản (`AC-3`, `AC-4`)**:
    - Đưa 3 công cụ từ cuối trang lên thanh công cụ ngay đầu thẻ `📊 Danh sách Tài khoản & Xếp hạng Ưu tiên` (nằm ngay trên bảng `.acc-table-wrap`):
      1. `#tabBtnOAuth` (`➕ Thêm OAuth 1-Click`) — có chấm trạng thái chờ khi `pending_session` đang mở.
      2. `#tabBtnImport` (`📥 Nạp Refresh Token`) — mở nhanh khung nạp đa định dạng.
      3. `#tabBtnScan` (`🔍 Quét Trình duyệt`) — gắn huy hiệu đếm thông minh `#scanCandidateCount` nổi bật màu hổ phách khi `actionableProCnt > 0` (và tự làm dịu khi `= 0`).
      4. `#btnCleanup` (`🧹 Dọn nháp`) — chỉ hiện khi `drafts.length > 0`.
    - Khung ngăn kéo `#toolDrawer` đặt ngay bên dưới thanh tiêu đề thẻ Tài khoản (trên bảng tài khoản), **mặc định đóng gọn (`display: none`)** khi không sử dụng:
      - Thanh đầu ngăn kéo tích hợp ô `#proxyInput` dùng chung cho cả 3 công cụ + nút `✕ Thu gọn`.
      - Tự động mở ngăn `oauth` nếu phát hiện `pending_session.auth_url` đang chờ từ máy chủ (trừ khi người dùng chủ động bấm đóng trong phiên đó), và tự thu gọn sau khi nạp/ủy quyền thành công.
      - Khi ngăn kéo đang đóng và có `actionableProCnt > 0` ứng viên Pro mới chưa được ẩn thông báo, hiển thị thanh gợi ý mỏng 1 dòng `#smartScanBanner` (có nút `Xem & Kiểm tra` và nút `✕` ghi nhớ `sessionStorage` không làm phiền lại) thay vì bày sẵn cả bảng 5 cột chiếm chỗ.

## 2. Verification & Risks
- **Unit & Integration Tests (`go test ./...`)**:
  - Cập nhật & mở rộng `booster/internal/switcher/primer_test.go` kiểm tra `TriggerAutoPrimeAsync()` gom nhóm an toàn.
  - Cập nhật & mở rộng `booster/internal/server/server_test.go` kiểm tra:
    - Giao diện HTML không còn `#storesBar`, `#btnPrimeTimers`, `Kho lưu trữ chuẩn:`.
    - Giao diện HTML có thanh ngăn kéo công cụ thông minh `#toolDrawer`, `#tabBtnOAuth`, `#tabBtnImport`, `#tabBtnScan` đặt phía trên bảng `#accountsTbody` (kiểm tra thứ tự vị trí chuỗi HTML!).
    - `POST /api/switcher/toggle-account` (`status: "on"`) và `POST /api/switcher/refresh-quota` (`{"email":"..."}`) tự động kích hoạt mồi đồng hồ ngầm!
- **Visual Browser QA**:
  - Kiểm tra trực tiếp bố cục và ảnh chụp màn hình hoặc cấu trúc DOM thực tế trên `http://127.0.0.1:18990/` sau khi khởi động lại daemon.
