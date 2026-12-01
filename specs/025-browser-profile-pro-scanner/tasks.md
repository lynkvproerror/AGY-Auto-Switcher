# Tasks: Quét Profile Trình Duyệt & Tự Động Lọc Nạp Tài Khoản Pro

- [x] **T1:** Viết bộ kiểm thử TDD (`RED`) cho phiên OAuth độc lập đa luồng và bộ quét Profile trình duyệt + lọc tự động Pro-Only (`SKIPPED_FREE` vs `ADDED_PRO`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/oauthflow/flow_test.go`, `booster/internal/browserscan/scanner_test.go`
  - **Verify:** `cd booster && go test -v ./internal/oauthflow ./internal/browserscan`
- [x] **T2:** Hiện thực `StartIndependentProbeSession` trong `flow.go` và toàn bộ gói `browserscan` (`scanner.go`) đáp ứng 100% bài test (`GREEN`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/oauthflow/flow.go`, `booster/internal/browserscan/scanner.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/oauthflow ./internal/browserscan`
- [x] **T3:** Nối API `/api/browser-profiles/{status,scan,probe}` vào `server.go` + `main.go`, xây dựng giao diện thẻ Quét Profile Trình duyệt trong `index.html`, chạy full test + SDD audit, deploy live và kích hoạt mở kiểm tra nhóm Profile ứng viên Pro
  - **Covers:** AC-2, AC-4
  - **Files:** `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `cd booster && go test -count=1 ./...`
