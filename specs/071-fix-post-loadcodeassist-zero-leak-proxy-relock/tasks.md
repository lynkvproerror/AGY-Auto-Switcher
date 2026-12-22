# Tasks: Fix Post LoadCodeAssist Zero-Leak Proxy Relock

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Bổ sung tín hiệu hoàn tất `OnLoadCodeAssistDone` trong `ccpaproxy` và cơ chế tự khóa lại proxy `<200ms` hậu `:loadCodeAssist` có giấy phép 1 lần + sàn chống dao động trong `switcher.Engine`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/ccpaproxy/proxy_test.go`, `booster/internal/ccpaproxy/proxy.go`, `booster/internal/switcher/post_loadca_relock_test.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/ccpaproxy ./internal/switcher -run "TestLoadCodeAssistDone|TestPostLoadCodeAssist|TestNoCatalogWipe|TestZeroDrift|TestProxyDriftLock"`
- [x] **T2:** Nâng cấp `ObserverVersion = 12` trong `uisync/observer.go` hỗ trợ cập nhật nóng `hk.onSetInterval` và `focus` relock trên cả cửa sổ đang chạy Observer v10/v11 cũ
  - **Covers:** AC-4
  - **Files:** `booster/internal/uisync/uisync_test.go`, `booster/internal/uisync/observer.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/uisync`
