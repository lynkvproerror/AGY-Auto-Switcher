# Tasks 099: Ngăn chặn treo cổng 18990 và vòng xoáy khởi động lại của Watchdog

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Khóa timeout cứng cho `schtasks.exe` và tách khóa `taskMu` khỏi `Manager.Status()`
  - **Covers:** AC-1
  - **Files:** `booster/internal/autostart/autostart.go`, `booster/internal/autostart/tasks.go`, `booster/internal/autostart/runner_windows.go`, `booster/internal/autostart/autostart_test.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 -v -run "TestManager_StatusNeverBlocksOnSlowTaskRunner|TestRunSystemTaskWithTimeout|TestEnsureEnabled|TestManager_EnableDisable" ./internal/autostart`
- [x] **T2:** Cache siêu dữ liệu tệp (size/mtime + invalidate on write) cho `vault.MultiStore` và `uisync.BridgeManager.Status()`
  - **Covers:** AC-2, AC-3
  - **Files:** `booster/internal/vault/store.go`, `booster/internal/vault/store_test.go`, `booster/internal/uisync/asar.go`, `booster/internal/uisync/uisync_test.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/vault ./internal/uisync`
- [x] **T3:** Singleflight chống rò cho helper bounded, stale-while-revalidate `/api/status` và loopback `/debug/goroutines`
  - **Covers:** AC-4
  - **Files:** `booster/internal/server/server.go`, `booster/internal/server/status_resilience_test.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 -run "TestStatusResilience_|TestDebugGoroutines_|TestQuery.*Bounded|TestServer_" ./internal/server`
- [x] **T4:** Cứng hóa watchdog (phân loại lỗi, startup grace, goroutine dump, backoff, dừng đúng PID cổng `18990`) và `http.Server.IdleTimeout`
  - **Covers:** AC-5, AC-6
  - **Files:** `booster/cmd/as-oauth-booster/supervise_windows.go`, `booster/cmd/as-oauth-booster/main.go`, `booster/cmd/as-oauth-booster/supervise_windows_test.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 -v ./cmd/as-oauth-booster`
