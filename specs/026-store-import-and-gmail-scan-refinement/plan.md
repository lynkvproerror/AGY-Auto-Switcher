# Implementation Plan: Tinh Gọn Kho Lưu Trữ, Nâng Cấp Nạp Đa Định Dạng Token & Lọc Gmail Cá Nhân

## 1. Thiết kế Chi tiết cho 3 Hạng mục
1. **Kho lưu trữ chuẩn duy nhất (`booster/internal/vault/store.go` & `booster/internal/guiwatch/watcher.go` & `index.html`):**
   - Trong `DiscoverProductionStores(repoRoot)`: nếu có `AS_DATA_DIR` thì dùng `<AS_DATA_DIR>/accounts_store/antigravity`; nếu không, dùng duy nhất `<repoRoot>/accounts_store/antigravity` khi chạy tại thư mục dự án (bỏ `release_pkg/accounts_store` và `%LOCALAPPDATA%\Programs\AS_Auto_Switcher`). Chỉ fallback sang `%LOCALAPPDATA%\Programs\AGY_Auto_Switcher\accounts_store\antigravity` khi chạy độc lập ngoài dự án.
   - Trên `#storesBar` (`index.html`): hiển thị gọn tên thư mục tương đối kèm tooltip đường dẫn đầy đủ thay vì dàn 3 đường dẫn dài.
2. **Nạp hàng loạt đa định dạng + Lọc gói `PRO` + Nạp Quota tức thì (`booster/internal/oauthflow/flow.go`, `booster/internal/server/server.go`, `index.html`):**
   - Mở rộng `ExtractCandidateRefreshTokens(raw string) []string` hỗ trợ:
     - JSON đơn, mảng JSON, nhiều đối tượng JSON nối tiếp (`json.Decoder`), khóa `refresh_token`, `refreshToken`, `refresh-token`, `rt`.
     - Giải mã URL-encoded (`%2F` -> `/`) cho chuỗi lấy từ cURL / query string / form body.
     - Giải mã Base64 / RawStdEncoding / URLBase64 khi nội dung là chuỗi mã hóa Base64 chứa JSON hoặc danh sách khóa `1//...`.
     - Mọi định dạng phân tách dòng / cột (`email|pass|1//...`, `email:pass:1//...`, `email----pass----1//...`, CSV, `.env` `REFRESH_TOKEN="1//..."`, cả khóa `1//...` có dấu chấm `.` và khóa thế hệ cũ `1/...`).
   - Nâng cấp `BatchImportWithOptions` chạy song song (`4` worker), cho phép truyền hàm `VerifyAccount` kiểm tra trực tiếp `FetchAccountQuotaNoSave`:
     - Khi `pro_only = true` (mặc định bật trên UI): chỉ lưu tài khoản `PRO` / `ULTRA` (lưu luôn `Tier`, `ProjectID` và cập nhật ngay `QuotaStore` để hiển thị `%` hạn mức & đếm ngược tức thì), còn tài khoản `FREE` / `403` được ghi vào danh sách `skipped` không lưu rác vào kho.
   - Tự động ẩn nút `🧹 Dọn thẻ nháp [Cần OAuth]` khi số thẻ nháp bằng `0` để giao diện gọn sạch.
3. **Chỉ quét Gmail cá nhân & sửa gãy dòng nút (`booster/internal/browserscan/scanner.go`, `index.html`):**
   - Thêm hàm `IsPersonalGmail(email string) bool` kiểm tra đuôi `@gmail.com` hoặc `@googlemail.com`. Mặc định `Scanner.Scan` bỏ qua toàn bộ email tên miền riêng (Workspace) cả trong hồ sơ trình duyệt lẫn bộ nhớ đệm hiển thị.
   - Căn chỉnh `white-space: nowrap` cho cột nút thao tác và thu gọn nhãn nút thành `🔎 Mở Profile kiểm tra` để hiển thị đẹp trên 1 dòng.

## 2. Danh sách File tác động
1. `booster/internal/vault/store.go`
2. `booster/internal/vault/store_test.go`
3. `booster/internal/oauthflow/flow.go`
4. `booster/internal/oauthflow/flow_test.go`
5. `booster/internal/browserscan/scanner.go`
6. `booster/internal/browserscan/scanner_test.go`
7. `booster/internal/server/server.go`
8. `booster/internal/server/ui/index.html`

## 3. Chiến lược Kiểm chứng
- TDD `RED -> GREEN` cho cả 3 hạng mục trong `store_test.go`, `flow_test.go` và `scanner_test.go`.
- `go test -count=1 ./...` pass 100%, `sdd_helper.py audit` đạt `6/6`.
- Build, restart daemon, kiểm tra thực tế trên `http://127.0.0.1:18990/` và push lên `origin/main`.
