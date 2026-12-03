# Tasks: Zero Reload UI Sync Bridge

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** TDD & triển khai package Pure-Go `booster/internal/uisync` (`asar.go` đọc/ghi Chromium Pickle ASAR an toàn theo trạng thái khóa tiến trình + `hub.go` kênh Long-Poll tức thời)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/uisync/uisync_test.go`, `booster/internal/uisync/asar.go`, `booster/internal/uisync/hub.go`, `booster/internal/uisync/observer.go`
  - **Verify:** `cd booster && go test -v ./internal/uisync`
- [x] **T2:** TDD & tích hợp `OnUISync` vào `Engine`, endpoint `/api/ui-sync/wait` & `/api/ui-sync/activate` có khóa bảo vệ `IdleGate` vào `Server`, khởi tạo trong `main.go` và hiển thị trạng thái trên `index.html`
  - **Covers:** AC-2, AC-3, AC-4
  - **Files:** `booster/internal/switcher/engine.go`, `booster/internal/server/server.go`, `booster/internal/server/server_test.go`, `booster/internal/server/ui/index.html`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `cd booster && go test -v ./internal/server -run "TestServer_UISync"`
- [x] **T3:** Chạy toàn bộ kiểm thử `go test ./...`, `go vet`, kiểm định SDD `036` (`6/6`), biên dịch khởi chạy lại daemon, xác minh gói `app.asar.agy-staged` được dựng sẵn an toàn 100% không chạm tiến trình đang chạy và push lên `origin/main`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `specs/036-zero-reload-ui-sync-bridge/spec.md`, `specs/036-zero-reload-ui-sync-bridge/tasks.md`
  - **Verify:** `cd booster && go test ./... && go vet -unsafeptr=false ./...`
