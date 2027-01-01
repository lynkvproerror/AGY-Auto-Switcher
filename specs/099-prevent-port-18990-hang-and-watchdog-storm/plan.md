# Plan 099: Ngăn chặn treo cổng 18990 và vòng xoáy khởi động lại của Watchdog

- **Feature:** `099-prevent-port-18990-hang-and-watchdog-storm`
- **Profile:** `refactor`
- **Base State:** `AGY-OAuth-Booster.exe` chạy ổn định ở `production=true` cổng `18990`, nhưng `/api/status` mất `45.7–68.1 ms` / `61.9 KB` lúc rảnh (đọc `49+` tệp JSON × 2 + `8.4 MB` `app.asar` mỗi 2 giây) và `logs/daemon_lifecycle.log` từng ghi nhận `97` lần watchdog kill.

## Existing Assets to Reuse

- `booster/internal/autostart/{autostart.go,tasks.go,runner_windows.go}`: giữ nguyên toàn bộ public API (`Manager.Status()`, `SetEnabled()`, `EnsureEnabled()`, `RepairIfOutdated()`, `BuildLogonTaskXML`, `BuildWatchdogTaskXML`).
- `booster/internal/vault/store.go`: giữ nguyên `MultiStore.Inspect()` và `ListAccountCredentials()` cùng bảo vệ zero-delete từ SDD 097.
- `booster/internal/uisync/asar.go`: giữ nguyên `BridgeManager.Status()` / `EnsureBridge()` / `RestoreOriginal()`.
- `booster/internal/server/server.go`: tái sử dụng pattern singleflight tương tự `Engine.queryActiveSummaryBounded` (`booster/internal/switcher/engine.go:5572`).
- `booster/cmd/as-oauth-booster/{supervise_windows.go,main.go}`: giữ nguyên chữ ký `probeLocalDaemonHTTP(port, timeout) bool`, `shouldRunWedgedHTTPProbe`, `listenDaemonTCP`, `superviseWatchdog`, và toàn bộ test hiện có trong `supervise_windows_test.go`.

## Technical Design

### 1. Autostart non-blocking status & task timeout (`AC-1`)
- `runner_windows.go`: thêm `defaultTaskRunnerTimeout = 6 * time.Second` và `runSystemTaskWithTimeout(args, timeout)` sử dụng `exec.CommandContext(ctx, exe, args...)` + `HideWindow` + `CREATE_NO_WINDOW`. `defaultSystemTaskRunner` gọi hàm này.
- `autostart.go` & `tasks.go`: thêm `taskMu sync.Mutex` tách biệt khỏi `m.mu`. `m.mu` chỉ bảo vệ cấu hình/VBS file read-write nhanh (`Status()` không bao giờ chờ `m.taskRunner`); `SetEnabled`, `EnsureEnabled`, `RepairIfOutdated` giữ `taskMu` khi gọi `m.taskRunner(...)` (`schtasks.exe`), lấy snapshot `exePath/workDir/args/port/taskStampPath/syncTasks` dưới `m.mu` rồi nhả `m.mu` trước khi chạy lệnh ngoài.

### 2. Metadata-keyed caching in `vault` & `uisync` (`AC-2`, `AC-3`)
- `vault/store.go`: thêm `fileCache map[string]cachedCredEntry` (keyed by full file path, storing `size int64`, `modTimeUnixNano int64`, `cred StoredCredential`, `hasRefresh bool`, `rawErr bool`) và `discoveredCache` tương tự, bảo vệ dưới `m.mu`. Trong `ListAccountCredentials()` và `Inspect()`, `os.ReadDir` trả `DirEntry.Info()`; chỉ khi `size`/`modTimeUnixNano` đổi hoặc chưa có trong cache thì mới gọi `os.ReadFile` + `parseStoredCredentialRaw`, đồng thời xóa cache entry của file không còn trong thư mục. Trên mọi thao tác ghi (`SaveAuthenticatedAccount`, `SetAccountStatus`, `UpdateAccountTierAndProject`, `SetAccountFamilyInfo`), xóa ngay cache entry cho các tệp vừa ghi (kể cả khi ghi cùng tick `mtime` trên Windows).
  - Thêm bộ đếm read-count nội bộ (hoặc helper test `CacheStats()`) để bài test chứng minh thật sự không đọc/parse lại đĩa khi tệp không đổi.
- `uisync/asar.go`: thêm `statusCache` và `statusCacheKey` `(asarPath, asarExists, asarSize, asarModNano, bakExists, bakSize, bakModNano, stagedExists, stagedSize, stagedModNano, boosterURL)` + `readCount atomic.Int64` (cho test chứng minh cache hit không gọi `os.ReadFile(app.asar)`!). Trong `statusLocked()`, stat 3 tệp nhỏ (metadata-only); chỉ khi key đổi mới đọc `app.asar` và gọi `isArchiveBridgeInstalledBytes`.

### 3. Singleflight, leak-free bounded helpers & stale-while-revalidate `/api/status` (`AC-4`)
- `server.go`:
  - Thêm `creditsFlightMu` / `creditsInFlight` (singleflight) cho `queryCreditsBounded`, và `systrayFlightMu` / `systrayInFlight` (singleflight) cho `querySystrayStatusBounded`, đồng thời thay `time.After(maxWait)` bằng `time.NewTimer(maxWait)` + `defer timer.Stop()`.
  - Tách dựng payload `/api/status` vào `s.buildStatusPayload()` và bọc bằng singleflight + `lastStatusBytes atomic.Pointer[cachedStatusSnapshot]` + giới hạn chờ `statusBuildWaitBudget` (`1800ms`, có thể cấu hình trong `Server` cho test):
    - Bình thường (`~2–5 ms` nhờ cache `vault` + `uisync` + `autostart` mở khóa): trả ngay dữ liệu mới 100%, không làm chậm hay trễ các test mutate→read trong `server_test.go`.
    - Khi phụ thuộc kẹt quá `statusBuildWaitBudget` và đã có snapshot tốt: trả snapshot gần nhất kèm `status_meta: {stale: true, age_ms: ..., refresh_in_flight: true, stale_unhealthy: ageMs >= 20000}`. Nếu chưa từng có snapshot tốt và timeout thì trả HTTP `503` kèm `status_meta`.
    - Không lưu snapshot lỗi (`500`) đè lên snapshot tốt.
  - Thêm endpoint loopback-only `GET /debug/goroutines`: kiểm tra `isLoopbackRemoteAddr(r.RemoteAddr)` (từ chối non-loopback bằng `403 Forbidden`), ghi plain-text `runtime.Stack(buf, true)` (giới hạn buffer `1 MiB`).

### 4. Watchdog diagnostics, startup grace, backoff & owning-PID recycle (`AC-5`, `AC-6`)
- `main.go`: cấu hình `httpSrv.IdleTimeout = 60 * time.Second` (giữ `ReadHeaderTimeout: 10 * time.Second`, **không** set `WriteTimeout` để giữ sống SSE `/cloudcode-pa/`).
- `supervise_windows.go`:
  - Thêm `probeResult{OK bool, Reason string, StatusCode int, Err string}` và `probeLocalDaemonHTTPDetailed(port, timeout) probeResult`, phân loại rõ: `ok`, `econnrefused`, `timeout`, `http_5xx`, `http_4xx`, `status_stale`, `io_error`. Khi `/api/status` trả `200`, parse nhẹ JSON chỉ lấy `status_meta.stale_unhealthy` (bỏ qua nếu không có trường này để tương thích test cũ). `probeLocalDaemonHTTP` giữ nguyên signature gọi lại hàm mới.
  - Thêm `shouldCountWedgedFailure(reason string, uptime time.Duration, grace time.Duration) bool` (nếu `reason == "econnrefused"` và `uptime < 60s`, **không** cộng streak kill!).
  - Thêm `wedgedKillPolicy` (giãn nhịp/ngưỡng `maxFailures` hoặc `cooldown` khi vừa kill do `hung` trong vòng `120s`, tránh bão 50 lần/88 phút).
  - Thêm `captureHangDiagnostics(port, logsDir, reason)` gọi `GET http://127.0.0.1:<port>/debug/goroutines` (timeout `2s`) ghi `logs/daemon_hang_<ts>.txt` ngay trước khi dừng tiến trình treo.
  - Thêm `findListeningPIDsOnPort(port int) ([]uint32, error)` dùng `GetExtendedTcpTable` (`iphlpapi.dll`) để ưu tiên dừng đúng PID đang giữ socket `127.0.0.1:<port>` (loại trừ `selfPID`); fallback về `terminateWedgedPeerProcesses` chỉ khi không tìm được PID trên cổng (và trong fallback kiểm tra command line hoặc giữ an toàn tránh kill CLI/watchdog nếu truy vấn được `QueryFullProcessImageName`/PEB? Dùng `GetExtendedTcpTable` làm primary + log rõ danh sách PID bị kill!).

## Invariants & Rollback Plan

- **Invariants:** Không thay đổi `accounts_store/` (0 xóa); không thay đổi API JSON hiện có ngoài việc thêm trường tùy chọn `status_meta` (chỉ thêm khi stale hoặc dưới metadata nhẹ không phá schema) và route `/debug/goroutines`; giữ toàn bộ `supervise_windows_test.go`, `server_test.go`, `vault`, `uisync`, `autostart` pass xanh.
- **Rollback:** Tất cả thay đổi cô lập trong 5 package Go độc lập; có thể revert bằng `git checkout -- <file>` nếu phát sinh hồi quy, và `AGY-OAuth-Booster.exe` được build/verify trước khi restart.

## Commands

- **Build:** `cd booster && go build -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **Test:** `cd booster && go test ./internal/autostart ./internal/vault ./internal/uisync ./internal/server ./cmd/as-oauth-booster`
- **Full Audit:** `python "C:\Users\Linh\.gemini\config\skills\spec-driven-development\scripts\sdd_helper.py" audit --dir . --feature 099-prevent-port-18990-hang-and-watchdog-storm --run-verify`
