# Tasks: Pure-Go Standalone Account Switcher & Dynamic Control Center

- [x] **T1:** Remove binary patcher (`patcher.go`, `patcher_cont_test.go`, `pro_lifecycle*.go`, `agy_logo.ico`), extend `pecred.DiscoverCredentials` to read from installed Antigravity `language_server.exe`, and add `GetAccountCredential` / `SetAccountStatus` to `vault.MultiStore` with unit tests
  - **Covers:** AC-1, AC-5
  - **Files:** `booster/internal/pecred/extractor.go`, `booster/internal/pecred/extractor_test.go`, `booster/internal/vault/store.go`, `booster/internal/vault/store_test.go`, `booster/internal/guiwatch/guiwatch_test.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/pecred ./internal/vault ./internal/guiwatch`

- [x] **T2:** Write TDD tests (`switcher_test.go`) for dynamic `ConfigStore`, `RankCandidates` (`Weekly DESC -> 5h DESC` + runtime toggle), `QuotaStore` hydration & Cloud Code parsing, `SwitchManual` (bypassing busy `IDLE_GATE`), and `AutoSwitch` (`WAIT_IDLE` -> switch on release)
  - **Covers:** AC-2, AC-3, AC-4, AC-5
  - **Files:** `booster/internal/switcher/switcher_test.go`
  - **Verify:** `cd booster && go test ./internal/switcher` (RED before implementation)

- [x] **T3:** Implement Pure-Go `booster/internal/switcher` (`config.go`, `sorter.go`, `quota.go`, `wincred_windows.go`, `engine.go`) and Connect-RPC `AuthLogoutRPC` / detailed model quota reader in `idlegate/ls_rpc.go`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/switcher/config.go`, `booster/internal/switcher/sorter.go`, `booster/internal/switcher/quota.go`, `booster/internal/switcher/wincred_windows.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/switcher ./internal/idlegate`

- [x] **T4:** Wire `switcher.Engine` into `server.go` (`/api/status`, `/api/switcher/*`), upgrade Control Center `ui/index.html`, update `cmd/as-oauth-booster/main.go` & `AGY-Auto-Switcher.bat` (frameless app window, zero `AS_Auto_Switcher` process), and add API tests in `server_test.go`
  - **Covers:** AC-1, AC-3, AC-4, AC-5
  - **Files:** `booster/internal/server/server.go`, `booster/internal/server/server_test.go`, `booster/internal/server/ui/index.html`, `booster/cmd/as-oauth-booster/main.go`, `AGY-Auto-Switcher.bat`
  - **Verify:** `cd booster && go test -v -count=1 ./...`

- [x] **T5:** Stop legacy `AGY_Auto_Switcher_Pro.exe`, rebuild & launch standalone Pure-Go `AGY-OAuth-Booster.exe` in Session 1, verify `/api/status` & zero `DecodeString` in repo, pass `sdd_helper.py audit` (`6/6`), check PII cleanliness, and push to `origin/main`
  - **Covers:** AC-1, AC-2, AC-3, AC-4, AC-5
  - **Files:** `specs/013-pure-go-native-switcher/spec.md`, `specs/013-pure-go-native-switcher/tasks.md`
  - **Verify:** `go test -v -count=1 ./...`, `rg DecodeString booster/`, `sdd_helper.py audit`, `git push`
