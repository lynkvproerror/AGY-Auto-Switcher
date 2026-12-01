# Implementation Plan: Quét Profile Trình Duyệt & Tự Động Lọc Nạp Tài Khoản Pro

## 1. Kiến trúc Giải pháp (100% Pure-Go Stdlib)
- **`booster/internal/oauthflow/flow.go` (Hỗ trợ Phiên Ủy quyền Độc lập Đa luồng `StartIndependentProbeSession`):**
  - Tách phần đổi mã `code` + lấy `userinfo` thành hàm nội bộ `exchangeCodeToAccount(ctx, q, sess)` không tự gọi `m.cfg.OnAuthorized`.
  - Bổ sung `ProbeCallbackResult` và `StartIndependentProbeSession(proxyURL, loginHint string, onVerified func(context.Context, AuthorizedAccount) (ProbeCallbackResult, error)) (PendingSession, func(), error)`:
    - Mở cổng `127.0.0.1:0` riêng biệt cho từng lần kiểm tra Profile (tự đóng sau 10 phút hoặc ngay sau khi nhận callback), cho phép mở kiểm tra 5–10 Profile Chrome cùng lúc mà không ghi đè `m.pending` hay làm đứt cổng lắng nghe của nhau.
    - Trả trang HTML kết quả rõ ràng theo `ProbeCallbackResult` (Xanh lá khi phát hiện `PRO`/`ULTRA` và đã nạp tự động; Vàng hổ phách khi phát hiện `FREE`/`403` và đã tự động bỏ qua), tự đóng tab sau `2.2s`.
- **`booster/internal/browserscan/scanner.go` (Bộ Quét Profile Trình duyệt & Bộ lọc Pro-Only):**
  - Quét `Local State` (`profile.info_cache`) và `<Profile>/Preferences` (`account_info`) trên các trình duyệt nhân Chromium phổ biến (`Google Chrome`, `Chrome Beta`, `Microsoft Edge`, `Brave`, `CocCoc`, `Vivaldi`, `CentBrowser`) — hỗ trợ truyền `CustomBrowsers` để chạy unit test cô lập 100%.
  - Khi một email xuất hiện ở nhiều Profile (đăng nhập phụ), tự động chọn Profile gốc nơi email đó là tài khoản chính (`isPrimary == true` hoặc trùng tên Profile).
  - Đọc luồng byte an toàn (`FILE_SHARE_READ|WRITE`) trên tệp `<Profile>/History` (giới hạn tối đa 64MB, không cần thư viện SQLite ngoài, không khóa trình duyệt đang mở) để chấm mức tín hiệu Pro:
    - `high`: `antigravity.google/auth-success`, hoặc `one.google.com/welcome` đi kèm `utm_source=gemini` / `g1_landing_page=75`, hoặc `one.google.com/ai` đi kèm `tokenized.play.google.com/eacquire`.
    - `medium`: `Manage your Google One membership`, `one.google.com/manage-membership`, `my_google_subscriptions_card`.
    - `low`: các hồ sơ còn lại.
  - Tự động đối chiếu khóa `refresh_token` cục bộ sẵn có (`.antigravity_tools/accounts`, `.cockpit_tools/accounts`, `.cockpit_tools/gemini_accounts`) cho các email chưa có trong kho chính và chưa có kết luận trong bộ nhớ đệm `logs/browser_scan_verdicts.json`:
    - Nếu `FetchAccountQuotaNoSave` trả về `PRO`/`ULTRA` hợp lệ -> tự động nạp vào `MultiStore` + `QuotaStore` ngay không cần mở trình duyệt (`auto_imported_pro`).
    - Nếu trả về `FREE` hoặc `403` -> ghi nhận `skipped_free` / `skipped_forbidden` để ẩn khỏi nhóm cần mở trình duyệt (vẫn có nút kiểm tra lại thủ công nếu người dùng mới nâng cấp gói).
  - Hàm `ProbeProfile` & `ProbeHighSignalBatch`: khởi tạo `StartIndependentProbeSession`, gọi trực tiếp tệp thực thi trình duyệt với `--profile-directory=<ProfileDir>` kèm `AuthURL` (có sẵn `login_hint`), và trong callback chỉ lưu vào `MultiStore` khi `Tier` là `PRO` hoặc `ULTRA`.
- **`booster/internal/server/server.go`, `booster/cmd/as-oauth-booster/main.go`, `booster/internal/server/ui/index.html`:**
  - Gắn các API:
    - `GET /api/browser-profiles/status` (đọc nhanh kết quả quét gần nhất + trạng thái các phiên đang chờ xác nhận).
    - `POST /api/browser-profiles/scan` (quét toàn bộ trình duyệt + kiểm tra ngầm token cục bộ).
    - `POST /api/browser-profiles/probe` (mở kiểm tra 1 email/profile hoặc hàng loạt danh sách ứng viên nghi vấn Pro).
  - Trên giao diện Control Center (`index.html`): bổ sung thẻ **`🔍 Quét Tài khoản Pro trong Trình duyệt`** hiển thị tổng quan số Profile đã quét, danh sách ứng viên chưa thêm xếp theo mức nghi vấn Pro, nút **`[🚀 Mở kiểm tra nhóm nghi vấn Pro]`** và nút **`[🔎 Kiểm tra Pro]`** trên từng dòng, tự động làm mới ngay khi bạn bấm Continue trên trình duyệt.

## 2. Danh sách File tác động
1. `booster/internal/oauthflow/flow.go`
2. `booster/internal/oauthflow/flow_test.go`
3. `booster/internal/browserscan/scanner.go`
4. `booster/internal/browserscan/scanner_test.go`
5. `booster/internal/server/server.go`
6. `booster/internal/server/ui/index.html`
7. `booster/cmd/as-oauth-booster/main.go`

## 3. Chiến lược Kiểm chứng
- TDD `RED -> GREEN` với unit test cho cả `oauthflow` (multi-probe callback) và `browserscan` (quét `Local State` + `Preferences` + `History` byte-scan, ưu tiên Profile chính, lọc giữ `PRO`/`ULTRA` và chặn `FREE`/`403` không lưu vào `MultiStore`).
- Chạy `go test -count=1 ./...` đạt 100% pass, `sdd_helper.py audit` đạt `6/6`.
- Build `AGY-OAuth-Booster.exe`, khởi chạy lại daemon, gọi quét thực tế và mở sẵn nhóm 5 Profile Chrome ứng viên nghi vấn Pro để nạp ngay tài khoản có gói Pro.
