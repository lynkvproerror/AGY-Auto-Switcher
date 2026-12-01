# Tasks: Tinh Gọn Kho Lưu Trữ, Nâng Cấp Nạp Đa Định Dạng Token & Lọc Gmail Cá Nhân

- [x] **T1:** Viết bài test TDD (`RED`) cho `DiscoverProductionStores` (1 kho duy nhất), `ExtractCandidateRefreshTokens` & `BatchImportWithOptions` (camelCase JSON, URL-encoded, Base64, MMO pipe/dash, lọc `PRO`-only), và lọc chỉ giữ `@gmail.com`/`@googlemail.com` trong `browserscan`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/vault/store_test.go`, `booster/internal/oauthflow/flow_test.go`, `booster/internal/browserscan/scanner_test.go`
  - **Verify:** `cd booster && go test -v ./internal/vault ./internal/oauthflow ./internal/browserscan`
- [x] **T2:** Hiện thực hóa 1 kho chuẩn trong `store.go`, bộ giải mã đa định dạng + song song + lọc `PRO` trong `flow.go`, và bộ lọc Gmail cá nhân trong `scanner.go` (`GREEN`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/vault/store.go`, `booster/internal/oauthflow/flow.go`, `booster/internal/browserscan/scanner.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/vault ./internal/oauthflow ./internal/browserscan`
- [x] **T3:** Kết nối kiểm tra hạn mức tức thì & lọc `PRO`-only vào `/api/import/tokens` trong `server.go`, tinh chỉnh giao diện `#storesBar`, thẻ Nạp Token và nút bảng Quét Gmail trên `index.html`, kiểm định SDD `6/6`, triển khai live và push lên GitHub
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test -count=1 ./...`
