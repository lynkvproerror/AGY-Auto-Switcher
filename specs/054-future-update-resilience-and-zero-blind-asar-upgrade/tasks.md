# Tasks: Future Update Resilience And Zero Blind Asar Upgrade

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Write failing TDD tests and harden `ObserverVersion = 7` (`parseProtoStatusEmail` `l2.v` fix, `hasUncommittedCandidate` auth shape, `connect+proto` 5-byte frame & binary WS stripping, and minification/scheme-resilient preload wrapper)
  - **Covers:** AC-1
  - **Files:** `booster/internal/uisync/observer.go`, `booster/internal/uisync/uisync_test.go`
  - **Verify:** `go test -count=1 ./internal/uisync`
- [x] **T2:** Write failing TDD tests and implement `pecred.DiscoverCredentialsWithCache` (`maxSecretDistance = 512` + disk cache fallback), `LanguageServerHub` `httpsPort` loopback TLS fallback, and conditional `antigravity-unified` WinCred mirror sync
  - **Covers:** AC-2
  - **Files:** `booster/internal/pecred/extractor.go`, `booster/internal/pecred/extractor_test.go`, `booster/cmd/as-oauth-booster/main.go`, `booster/internal/idlegate/ls_rpc.go`, `booster/internal/switcher/wincred_windows.go`
  - **Verify:** `go test -count=1 ./internal/pecred ./internal/idlegate ./internal/switcher ./cmd/as-oauth-booster`
- [x] **T3:** Write failing TDD tests and implement NSIS updater detection (`HasAntigravityUpdaterRunning`), race-safe `RunAutoApplyWatcher`, and zero-blind pending NSIS update installation (`--updated /S` -> `EnsureBridge` on new `app.asar` -> relaunch) in `BridgeManager.ActivateNow`
  - **Covers:** AC-3
  - **Files:** `booster/internal/idlegate/detector.go`, `booster/internal/idlegate/detector_windows.go`, `booster/internal/uisync/asar.go`, `booster/internal/uisync/uisync_test.go`
  - **Verify:** `go test -count=1 ./internal/idlegate ./internal/uisync`
- [x] **T4:** Write failing TDD tests and fix `Engine.Run` `25m` turn-wait context budget, `hub.BaseURL()` continuity wiring, and `/api/ui-sync/activate` `GateLocked`/`ActiveRanCount` protection
  - **Covers:** AC-2, AC-4
  - **Files:** `booster/internal/guiwatch/continuity.go`, `booster/internal/switcher/engine.go`, `booster/internal/server/server.go`, `booster/internal/server/server_test.go`
  - **Verify:** `go test -count=1 ./internal/guiwatch ./internal/switcher ./internal/server`
- [x] **T5:** Verify `pecred` & `EnsureBridge` against extracted `Antigravity v2.41.1` artifacts, pass `go vet` + `14/14` package tests + `SDD 6/6`, clean scratch extraction, hot-deploy `AGY-OAuth-Booster.exe`, and schedule automatic `v2.41.1` update + bridge activation on turn exit
  - **Covers:** AC-1, AC-2, AC-3, AC-4, AC-5
  - **Files:** `AGY-OAuth-Booster.exe`, `specs/054-future-update-resilience-and-zero-blind-asar-upgrade/spec.md`, `specs/054-future-update-resilience-and-zero-blind-asar-upgrade/tasks.md`
  - **Verify:** `go vet ./... && go test -count=1 -p 4 ./...`
