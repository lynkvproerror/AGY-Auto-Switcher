# Tasks: Instant Busy Account Label Sync (`SDD 061`)

- **Spec:** `specs/061-instant-busy-account-label-sync/spec.md`
- **Plan:** `specs/061-instant-busy-account-label-sync/plan.md`

## Task List

- [x] **T1 (`AC-1`, `AC-2`, `AC-3`):** Viết RED tests cho `Observer v10` (tự đồng bộ `/api/ui-sync/status` trên Preload `v4` không có `__agySetProxyEmail`, xoá/ghi đè sạch cả `email` + `name` + `profilePictureUrl` qua `fetch`, `connect+json` và `/connect-websocket` không ghi ngược email cũ vào onboarding) và khôi phục `proxy_override` + profile ngay khi khởi động lại daemon từ `ProxyStatePath`.
  - **Files:** `booster/internal/uisync/uisync_test.go`, `booster/internal/switcher/per_step_proxy_test.go`
  - **Verify:** `go test -v -count=1 -run "TestObserverV10_|TestPerStepProxy_RestoresDeferredOverrideAndProfileOnRestart" ./internal/uisync ./internal/switcher`

- [x] **T2 (`AC-1`, `AC-2`, `AC-3`):** Triển khai `ObserverVersion = 10` trong `observer.go`, mở rộng `Hub` (`SeedEmailWithOverride`, `SetProfile`, `DisplayName`, `AvatarURL`) trong `hub.go`, bổ sung cache phân giải hồ sơ `UserInfo` + `IsDeferredWinCredPending` trong `engine.go`, cập nhật `server.go` (`/api/ui-sync/status`, `/api/ui-sync/wait`) và `main.go`.
  - **Files:** `booster/internal/uisync/observer.go`, `booster/internal/uisync/hub.go`, `booster/internal/switcher/engine.go`, `booster/internal/server/server.go`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `go test -v -count=1 ./internal/uisync ./internal/switcher ./internal/server ./cmd/as-oauth-booster`

- [x] **T3 (`AC-1`, `AC-2`, `AC-3`):** Chạy `sdd_helper.py audit`, biên dịch `AGY-OAuth-Booster.exe` (`-H=windowsgui`, `PE_SUBSYSTEM = 2`), hot-deploy lên `:18990` (0 gián đoạn Agent) và xác minh trực tiếp nhãn tài khoản trong cửa sổ `Antigravity.exe` (`PID 52280`) đã đổi sang `kiemay.kma@gmail.com`.
  - **Files:** `AGY-OAuth-Booster.exe`, `specs/061-instant-busy-account-label-sync/tasks.md`
  - **Verify:** `python "C:\Users\Linh\.gemini\config\skills\spec-driven-development\scripts\sdd_helper.py" audit`
