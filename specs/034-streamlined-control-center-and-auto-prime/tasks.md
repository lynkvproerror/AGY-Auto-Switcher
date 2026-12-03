# Tasks: Streamlined Control Center And Auto Prime

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** TDD & triển khai `Engine.TriggerAutoPrimeAsync()` gom nhóm ngầm trên mọi sự kiện vòng đời tài khoản (`primer.go`, `engine.go`, `server.go`, `main.go`)
  - **Covers:** AC-2
  - **Files:** `booster/internal/switcher/primer_test.go`, `booster/internal/switcher/primer.go`, `booster/internal/switcher/engine.go`, `booster/internal/server/server.go`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `cd booster && go test -v ./internal/switcher ./internal/server -run "TestTriggerAutoPrimeAsync|TestServer_AutoPrimeOnLifecycleEvents"`
- [x] **T2:** TDD & tái thiết kế giao diện Control Center: gỡ `#btnPrimeTimers` & `#storesBar`, đưa OAuth / Nạp Token / Quét Trình duyệt lên ngăn kéo thông minh đầu bảng Tài khoản (`index.html`, `server_test.go`)
  - **Covers:** AC-1, AC-3, AC-4
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test -v ./internal/server -run "TestControlCenterUI"`
- [x] **T3:** Chạy toàn bộ kiểm thử `go test ./...`, `go vet`, kiểm định SDD `034` (`6/6`), biên dịch khởi chạy lại daemon, kiểm tra trực quan và push lên `origin/main`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `specs/034-streamlined-control-center-and-auto-prime/spec.md`, `specs/034-streamlined-control-center-and-auto-prime/tasks.md`
  - **Verify:** `cd booster && go test ./... && go vet -unsafeptr=false ./...`
