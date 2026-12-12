# Tasks: Fix Uipi Integrity And Websocket Onboarding Cloak

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Write failing TDD tests and implement Win32 UIPI Integrity Level detection, silent elevation policy (`ShouldRelaunchForUIPI`), and `main.go` startup/runtime `--elevated-relaunch` handoff
  - **Covers:** AC-1, AC-4
  - **Files:** `booster/internal/idlegate/mutex_windows.go`, `booster/internal/switcher/integrity_windows.go`, `booster/internal/switcher/integrity_other.go`, `booster/internal/switcher/integrity_test.go`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `go test -count=1 ./internal/switcher ./cmd/as-oauth-booster`
- [x] **T2:** Write failing TDD tests and upgrade `onboarding_windows.go` + `engine.go` with `SignalOnboardingBurst` Win32 Named Event and compiled C# Portal-first `<25ms` turbo UIA modal dismissal
  - **Covers:** AC-2, AC-4
  - **Files:** `booster/internal/switcher/onboarding_windows.go`, `booster/internal/switcher/onboarding_other.go`, `booster/internal/switcher/engine.go`, `booster/internal/switcher/onboarding_v2_test.go`
  - **Verify:** `go test -count=1 ./internal/switcher`
- [x] **T3:** Write failing TDD Node VM + DOM cloak tests and upgrade `observer.go` preload bridge with WebSocket-proof `[data-testid="post-onboarding-terms-body"]` zero-paint CSS cloak and microtask auto-accept
  - **Covers:** AC-3, AC-4
  - **Files:** `booster/internal/uisync/observer.go`, `booster/internal/uisync/uisync_test.go`
  - **Verify:** `go test -count=1 ./internal/uisync`
- [x] **T4:** Run full test suite, `go vet`, GUI production build, Session 1 hot-deploy via `cua-driver`, and live `RID=0x3000` UIA + staged ASAR verification without interrupting `Antigravity.exe`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `AGY-OAuth-Booster.exe`, `specs/048-fix-uipi-integrity-and-websocket-onboarding-cloak/spec.md`, `specs/048-fix-uipi-integrity-and-websocket-onboarding-cloak/tasks.md`
  - **Verify:** `go vet ./... && go test -count=1 ./...`
- [x] **T5:** Complete `/connect-websocket` `data`+`end` + `addEventListener`/`removeEventListener` causal barrier and Win32 Medium-IL (`0x2000`) desktop user process de-elevation primitives
  - **Covers:** AC-3, AC-4
  - **Files:** `booster/internal/uisync/observer.go`, `booster/internal/uisync/uisync_test.go`, `booster/internal/switcher/integrity_windows.go`, `booster/internal/switcher/integrity_other.go`, `booster/internal/switcher/integrity_test.go`
  - **Verify:** `go vet ./... && go test -count=1 ./internal/uisync ./internal/switcher`
- [x] **T6:** Wire Medium-IL (`0x2000`) user browser openers across `scanner.go`, `family_sync.go`, and `main.go` with live `0x3000 -> 0x2000` browser launch tests
  - **Covers:** AC-4
  - **Files:** `booster/internal/browserscan/scanner.go`, `booster/internal/browserscan/family_sync.go`, `booster/internal/browserscan/scanner_test.go`, `booster/cmd/as-oauth-booster/main.go`, `booster/cmd/as-oauth-booster/main_test.go`
  - **Verify:** `go test -count=1 ./internal/browserscan ./cmd/as-oauth-booster`
- [x] **T7:** Whitelist UIPI tray messages (`TaskbarCreated` & `wmTrayCallback`) in `systray_windows.go`, run full `go vet` + `go test`, rebuild `AGY-OAuth-Booster.exe` & clean `app.asar.agy-staged`, and hot-deploy in Session 1
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/systray/systray_windows.go`, `AGY-OAuth-Booster.exe`, `specs/048-fix-uipi-integrity-and-websocket-onboarding-cloak/spec.md`, `specs/048-fix-uipi-integrity-and-websocket-onboarding-cloak/tasks.md`
  - **Verify:** `go vet ./... && go test -count=1 ./...`
- [x] **T8:** Harden hybrid-token de-elevation, MSIX package-identity donor exclusion, `EventTarget.prototype`/binary/Blob/stalled-headers WebSocket barrier, and single-IPC toast portal caching with live Windows kernel tests
  - **Covers:** AC-2, AC-3, AC-4
  - **Files:** `booster/internal/switcher/integrity_windows.go`, `booster/internal/switcher/integrity_windows_test.go`, `booster/internal/switcher/onboarding_windows.go`, `booster/internal/uisync/observer.go`, `booster/internal/uisync/uisync_test.go`
  - **Verify:** `go vet ./... && go test -count=1 ./...`
