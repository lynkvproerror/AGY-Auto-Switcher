# Tasks: Family Role Classification

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Viết kiểm thử thất bại trước (RED) cho lưu trữ & bảo toàn `FamilyRole`/`FamilyOwner`/`FamilyNote` trong `vault`, tự động nhận diện từ `History` trình duyệt trong `browserscan`, truyền dữ liệu qua `switcher`, và API `POST /api/accounts/family` trong `server`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/vault/store_test.go`, `booster/internal/browserscan/scanner_test.go`, `booster/internal/server/server_test.go`
  - **Verify:** `cd booster && go test ./internal/vault ./internal/browserscan ./internal/switcher ./internal/server`
- [x] **T2:** Triển khai lưu trữ `FamilyRole` trong `vault/store.go`, nhận diện tự động không ghi đè trong `browserscan/scanner.go`, ánh xạ `Candidate` trong `switcher/sorter.go`, và endpoint `POST /api/accounts/family` + giao diện huy hiệu Family trong `server/server.go` & `server/ui/index.html`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/vault/store.go`, `booster/internal/browserscan/scanner.go`, `booster/internal/switcher/sorter.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test ./...`
- [x] **T3:** Đồng bộ dữ liệu phân loại Family thực tế vào kho tài khoản & `Account_staging.xlsx`, build lại `AGY-OAuth-Booster.exe`, khởi động lại dịch vụ chạy nền, kiểm chứng giao diện trực tiếp tại cổng `18990`, audit SDD 040 (6/6) và push lên GitHub
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `AGY-OAuth-Booster.exe`, `specs/040-family-role-classification/tasks.md`
  - **Verify:** `cd booster && go test ./... && go build -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
