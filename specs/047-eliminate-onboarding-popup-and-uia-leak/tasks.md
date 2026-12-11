# Tasks: Eliminate Onboarding Popup And Uia Leak

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Nâng cấp `uisync` lên `AGY_ZERO_RELOAD_UI_SYNC_V2`: khởi tạo đơn điệu `Hub.seq` theo `UnixMilli()`, bổ sung `SeedEmail` & đồng bộ tức thì `h.seq != sinceSeq` không gây busy-loop; cập nhật `observer.go` gọi `await ipcRenderer.invoke('storage:update-items', ...)` trước mọi nhịp làm mới trạng thái (kể cả `focus` và `setInterval` 10 phút); bảo vệ `.agy-orig.bak` và cắt sạch `V1` khi nâng cấp `V1 -> V2` trong `asar.go`
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/uisync/uisync_test.go`, `booster/internal/uisync/hub.go`, `booster/internal/uisync/observer.go`, `booster/internal/uisync/asar.go`
  - **Verify:** `cd booster && go vet ./internal/uisync && go test -count=1 ./internal/uisync`
- [x] **T2:** Triển khai `CleanupOrphanOnboardingWatchers()`, khởi chạy tiến trình con qua Win32 `CreateProcessW` (`WinSta0\Default` + `CREATE_NO_WINDOW`) gắn Win32 Job Object (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`), nâng cấp watcher C# `EnumWindows` + `Resolve-AgyHubSearchRoot` lọc đúng Hub `Antigravity` (`300ms`, tự làm mới `30m` / `120MB`), và đồng bộ `syncOnboardingState` quanh `HotSwapLS` + `ReconcilePinnedAccount` + cold-boot fallback trong `onboarding.go` & `engine.go`
  - **Covers:** AC-3, AC-4
  - **Files:** `booster/internal/switcher/onboarding_v2_test.go`, `booster/internal/switcher/onboarding_windows.go`, `booster/internal/switcher/onboarding_other.go`, `booster/internal/switcher/onboarding.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `cd booster && go vet ./internal/switcher && go test -count=1 ./internal/switcher`
- [x] **T3:** Nối `CleanupOrphanOnboardingWatchers()` và `uiSyncHub.SeedEmail` khi khởi động daemon trong `main.go`, bổ sung endpoint `GET /api/ui-sync/status` & `GET /api/systray/status` trong `server.go`, đóng gói `AGY-OAuth-Booster.exe` (`-H=windowsgui`, `PE_SUBSYSTEM=2`), hot-reload daemon trên Session 1 và kiểm chứng thu hồi ~3.9 GB RAM thực tế mà không chạm `Antigravity.exe`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/server.go`, `booster/cmd/as-oauth-booster/main.go`, `AGY-OAuth-Booster.exe`
  - **Verify:** `cd booster && go vet ./... && go test -count=1 ./...`
