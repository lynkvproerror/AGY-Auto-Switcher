# Tasks: Account Verify Detection And Launcher

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** TDD & triển khai trích xuất `ValidationURL` an toàn trong `quota.go`, truyền qua `Candidate` (`sorter.go`) và `Engine.GetAccountQuota` (`engine.go`)
  - **Covers:** AC-1
  - **Files:** `booster/internal/switcher/pro_trial_test.go`, `booster/internal/switcher/quota.go`, `booster/internal/switcher/sorter.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `cd booster && go test -v ./internal/switcher -run TestVerifyRequired_ExtractsValidationURL`
- [x] **T2:** TDD & triển khai `Scanner.OpenURLForEmail` mở đúng Profile trình duyệt cho cả tài khoản đã kết nối (`scanner.go`) và endpoint `POST /api/switcher/open-verify` kèm trình theo dõi tự mở khóa nền (`server.go`)
  - **Covers:** AC-2, AC-3
  - **Files:** `booster/internal/browserscan/scanner.go`, `booster/internal/browserscan/scanner_test.go`, `booster/internal/server/server.go`, `booster/internal/server/server_test.go`
  - **Verify:** `cd booster && go test -v ./internal/browserscan ./internal/server -run "TestOpenURLForEmail|TestServer_OpenVerifyEndpoint"`
- [x] **T3:** Cập nhật nút `🔐 Mở Verify` và trạng thái chờ mở khóa trên giao diện Control Center (`index.html`), chạy full test + kiểm định SDD `033` (`6/6`)
  - **Covers:** AC-1, AC-4
  - **Files:** `booster/internal/server/ui/index.html`, `specs/033-account-verify-detection-and-launcher/spec.md`, `specs/033-account-verify-detection-and-launcher/tasks.md`
  - **Verify:** `cd booster && go test ./... && go vet -unsafeptr=false ./...`
