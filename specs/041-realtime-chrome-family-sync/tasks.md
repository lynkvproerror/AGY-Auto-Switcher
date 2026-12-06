# Tasks: Realtime Chrome Family Sync

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Viết kiểm thử thất bại trước (RED) cho `ParseGoogleFamilyPage`, `ApplyFamilySyncResults` (lan truyền thành viên + gỡ thành viên đã rời nhóm), WebSocket CDP giả lập trong `browserscan/family_sync_test.go`, và luồng kích hoạt đồng bộ Family khi gọi **Cập nhật toàn bộ** (`POST /api/switcher/refresh-quota` & `POST /api/accounts/sync-family`) trong `server/server_test.go`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/browserscan/family_sync_test.go`, `booster/internal/server/server_test.go`
  - **Verify:** `cd booster && go test ./internal/browserscan ./internal/server`
- [x] **T2:** Triển khai client WebSocket CDP Pure-Go (`cdp_ws.go`), bộ phân tích & đồng bộ `SyncFamilyRoles` (`family_sync.go`, `scanner.go`), và tích hợp vào `POST /api/switcher/refresh-quota` + `GET /api/status` + giao diện Control Center (`server.go`, `ui/index.html`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/browserscan/cdp_ws.go`, `booster/internal/browserscan/family_sync.go`, `booster/internal/browserscan/scanner.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test ./...`
- [x] **T3:** Build lại `AGY-OAuth-Booster.exe`, khởi động lại dịch vụ chạy nền, bấm kiểm chứng thực tế luồng **🔄 Cập nhật toàn bộ** với Chrome đang mở để quét chuẩn 100% vai trò Family cho toàn bộ kho & `Account_staging.xlsx`, audit SDD 041 (6/6) và push lên GitHub
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `AGY-OAuth-Booster.exe`, `specs/041-realtime-chrome-family-sync/tasks.md`
  - **Verify:** `cd booster && go test ./... && go build -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
