# Tasks: Prefer Ultra Tier Option

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** TDD & triển khai `Config.PreferUltra`, xếp hạng linh hoạt `effectiveTierRank` (`sorter.go`) và tự động đôn phiên lên `ULTRA` có đệm chống dao động (`engine.go`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/ultra_priority_test.go`, `booster/internal/switcher/config.go`, `booster/internal/switcher/sorter.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `cd booster && go test -v ./internal/switcher -run "TestPreferUltra"`
- [x] **T2:** TDD & triển khai cập nhật `POST /api/switcher/config` (`server.go`) và nút gạt `💎 Ưu tiên gói Ultra` + huy hiệu đếm `ULTRA` trên giao diện Control Center (`index.html`, `server_test.go`)
  - **Covers:** AC-2, AC-4
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test -v ./internal/server -run "TestServer_PreferUltra"`
- [x] **T3:** Chạy toàn bộ kiểm thử `go test ./...`, `go vet`, kiểm định SDD `035` (`6/6`), biên dịch khởi động lại daemon, kiểm tra trực tiếp trên `http://127.0.0.1:18990/` và push lên `origin/main`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `specs/035-prefer-ultra-tier-option/spec.md`, `specs/035-prefer-ultra-tier-option/tasks.md`
  - **Verify:** `cd booster && go test ./... && go vet -unsafeptr=false ./...`
