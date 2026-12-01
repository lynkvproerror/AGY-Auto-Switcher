# Tasks: Sửa Triệt Để Cơ Chế Tắt Hoàn Toàn Tài Khoản (Nút "Tắt")

- [x] **T1:** Viết unit test TDD (`RED`) trong `health_test.go` và `switcher_test.go` tái hiện lỗi `CheckAll` làm mất trạng thái `"off"`, lỗi lệch đồng bộ đa kho, lỗi không sơ tán khi tắt tài khoản đang chạy và lỗi cho phép `SwitchManual` vào tài khoản `"off"`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/vault/health_test.go`, `booster/internal/switcher/switcher_test.go`
  - **Verify:** `cd booster && go test -v -run "TestHealthMonitor_CheckAllPreservesOffStatus|TestSwitcher_DisableActiveAccountEvacuates" ./internal/vault ./internal/switcher`
- [x] **T2:** Sửa bảo toàn bất biến `"off"` và đồng bộ `SavedAt` đa kho trong `store.go` + `health.go`, cài đặt `EvacuateIfActiveDisabled`, chặn `SwitchManual` vào tài khoản `"off"` và gắn API sơ tán trong `engine.go` + `server.go` (`GREEN`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/vault/store.go`, `booster/internal/vault/health.go`, `booster/internal/switcher/engine.go`, `booster/internal/server/server.go`
  - **Verify:** `cd booster && go test -count=1 ./internal/vault ./internal/switcher ./internal/server`
- [x] **T3:** Làm mờ dòng đã tắt, khóa nút `[⚡ Chuyển]` khi `"off"`, hiển thị trạng thái sơ tán và thông báo toast rõ ràng trong `index.html`, kiểm định SDD `6/6`, triển khai live và push lên `origin/main`
  - **Covers:** AC-4
  - **Files:** `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test -count=1 ./...`
