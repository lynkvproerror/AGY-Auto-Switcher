# Tasks: Allow Free And Per Tier Toggles

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Write failing TDD tests and implement `CanonicalTierGroup`, `AllowUltra`/`AllowPro`/`AllowTrial`/`AllowFree` (`IsTierEnabled`) in `config.go` and `sorter.go` (enabling `FREE` by default, natural tier ranking `ULTRA -> PRO -> TRIAL -> FREE`, `tier_disabled` & `no_claude_on_free` filtering)
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/switcher/tier_toggle_test.go`, `booster/internal/switcher/tier_sync_test.go`, `booster/internal/switcher/config.go`, `booster/internal/switcher/sorter.go`
  - **Verify:** `go test -count=1 ./internal/switcher`
- [x] **T2:** Write failing TDD tests and implement `EvacuateIfActiveTierDisabled`, `AllowFree`-aware `WatchLoop` non-evacuation vs 2-poll disabled-FREE evacuation, `SwitchManual` disabled-tier guard, `VerifyAndHydrateImportedAccount` tier filter, and `PrimeUntouchedTimers` disabled-tier skip
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/tier_toggle_test.go`, `booster/internal/switcher/engine.go`, `booster/internal/switcher/primer.go`
  - **Verify:** `go test -count=1 ./internal/switcher`
- [x] **T3:** Write failing TDD tests and wire `ConfigStore`-backed per-tier filtering into `browserscan.Scanner` (`Scan` & `ProbeEmails`) and `cmd/as-oauth-booster/main.go`
  - **Covers:** AC-3
  - **Files:** `booster/internal/browserscan/scanner_test.go`, `booster/internal/browserscan/scanner.go`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `go test -count=1 ./internal/browserscan ./cmd/as-oauth-booster`
- [x] **T4:** Write failing TDD server/UI tests and implement `/api/switcher/config` per-tier patch + active-tier evacuation trigger and Control Center UI per-tier toggles (`#cfgAllowUltra`, `#cfgAllowPro`, `#cfgAllowTrial`, `#cfgAllowFree`) in `server.go` and `index.html`
  - **Covers:** AC-2, AC-3, AC-4
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -count=1 ./internal/server`
- [x] **T5:** Run full `go vet` + `go test`, compile GUI `AGY-OAuth-Booster.exe` (`-H=windowsgui`), hot-deploy in Session 1 (`--production --no-browser`) preserving Windows 11 tray icon without touching `Antigravity.exe`, and verify live `/api/status` & `/api/switcher/config`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `AGY-OAuth-Booster.exe`, `specs/049-allow-free-and-per-tier-toggles/spec.md`, `specs/049-allow-free-and-per-tier-toggles/tasks.md`
  - **Verify:** `go vet ./... && go test -count=1 ./...`
