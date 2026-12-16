# Tasks: Auth Lease Keepalive And Failover (`SDD 058`)

- **Spec:** `specs/058-auth-lease-keepalive-and-failover/spec.md`
- **Plan:** `specs/058-auth-lease-keepalive-and-failover/plan.md`

## Task List

- [x] **T1 (`AC-3`, `AC-4`):** Mở rộng `ccpaproxy` cứu hộ tự động lỗi `HTTP 403 Forbidden` và lỗi làm mới token hết hạn ngay trước khi gửi upstream (`prepareFreshTarget`), kèm unit test TDD `RED -> GREEN`.
  - **Files:** `booster/internal/ccpaproxy/proxy.go`, `booster/internal/ccpaproxy/proxy_test.go`
  - **Verify:** `go test -v -count=1 ./internal/ccpaproxy`

- [x] **T2 (`AC-1`, `AC-2`):** Cài đặt `MutateSameAccountWinCredJSON`, `DefaultReadWinCredState`, `DefaultExtendSameAccountWinCredLease` và `DefaultSyncSameAccountSessionLanguageServer` (`HasAuthTokenRPC` -> `UpdateSession` `0` `CancelAllActive()`), nâng ngưỡng làm mới sớm trong `QuotaStore` lên `12m`.
  - **Files:** `booster/internal/switcher/wincred_windows.go`, `booster/internal/switcher/quota.go`
  - **Verify:** `go test -v -count=1 -run TestMutateSameAccountWinCredJSON ./internal/switcher`

- [x] **T3 (`AC-1`, `AC-2`, `AC-3`, `AC-4`):** Tích hợp `MaintainWinCredSessionLease`, cơ chế tự hồi phục `healBusyWinCredPlaceholderLease` khi `busy && authBroken` trong `CommitDeferredWinCredIfSafe`, và đánh dấu tức thì `429`/`403` trong `handleProxyStepFailover` để chống chọn lặp tài khoản lỗi.
  - **Files:** `booster/internal/switcher/engine.go`, `booster/internal/switcher/per_step_proxy_test.go`
  - **Verify:** `go test -v -count=1 -run "TestPerStepProxy|TestMutateSameAccountWinCredJSON|TestMaintainWinCredSessionLease" ./internal/switcher`

- [x] **T4 (`AC-1`, `AC-2`, `AC-3`, `AC-4`):** Chạy toàn bộ test suite, `go vet ./...`, `sdd_helper.py audit`, biên dịch `AGY-OAuth-Booster.exe` (`-H=windowsgui`, `PE_SUBSYSTEM = 2`) và hot-deploy trực tiếp lên tiến trình `:18990` không làm gián đoạn các phiên Antigravity đang chạy.
  - **Files:** `AGY-OAuth-Booster.exe`, `specs/058-auth-lease-keepalive-and-failover/tasks.md`
  - **Verify:** `go test -count=1 ./internal/ccpaproxy ./internal/idlegate ./internal/uisync ./internal/switcher ./internal/server ./cmd/as-oauth-booster`
