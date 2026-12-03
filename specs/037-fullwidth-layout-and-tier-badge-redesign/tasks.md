# Tasks: Fullwidth Layout And Tier Badge Redesign

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** TDD & cập nhật nhận diện gói trả phí trong `ineligibleTiers` khi `VALIDATION_REQUIRED` (`quota.go`, `pro_trial_test.go`)
  - **Covers:** AC-4
  - **Files:** `booster/internal/switcher/pro_trial_test.go`, `booster/internal/switcher/quota.go`
  - **Verify:** `cd booster && go test -v ./internal/switcher -run "TestVerifyRequired"`
- [x] **T2:** TDD & tái thiết kế giao diện Full-Width 100% khung nhìn + hệ thống `.tier-badge` đồng nhất cho cột "Gói" và dọn trùng lặp cột "Trạng thái" (`index.html`, `server_test.go`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test -v ./internal/server -run "TestControlCenterUI"`
- [x] **T3:** Chạy toàn bộ kiểm thử `go test ./...`, `go vet`, kiểm định SDD `036` & `037` (`6/6`), biên dịch khởi chạy lại daemon, kiểm tra thực tế và push lên `origin/main`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `specs/037-fullwidth-layout-and-tier-badge-redesign/spec.md`, `specs/037-fullwidth-layout-and-tier-badge-redesign/tasks.md`
  - **Verify:** `cd booster && go test ./... && go vet -unsafeptr=false ./...`
