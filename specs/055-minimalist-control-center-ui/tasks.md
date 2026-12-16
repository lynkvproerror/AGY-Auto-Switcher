# Tasks: Minimalist Control Center UI

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Write failing TDD tests (and update legacy preset-chip assertions to stepper assertions) for minimalist 4-panel Control Center UI (`AC-1..AC-4`)
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/server/server_test.go`
  - **Verify:** `go test -count=1 -run "TestServer_MinimalistControlCenterUI|TestServer_WeeklyAndFiveHourQuotaSeparation" ./internal/server`
- [x] **T2:** Implement minimalist 1-row Header, compact Active Account card & unified footer strip, 1-line Auto-Switch toggles without preset chips, and unified `+ Thêm tài khoản` tabbed drawer in `index.html`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/server/ui/index.html`
  - **Verify:** `go test -count=1 ./internal/server`
- [x] **T3:** Pass `go vet` + full test suite + `SDD 6/6`, hot-deploy windowless `AGY-OAuth-Booster.exe` to `http://127.0.0.1:18990/`, and verify live UI via browser visual QA screenshot
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `AGY-OAuth-Booster.exe`, `specs/055-minimalist-control-center-ui/spec.md`, `specs/055-minimalist-control-center-ui/tasks.md`
  - **Verify:** `go vet ./... && go test -count=1 -p 4 ./...`
