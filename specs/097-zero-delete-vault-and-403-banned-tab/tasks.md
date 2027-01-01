# Tasks: Zero Delete Vault And 403 Banned Tab

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Enforce zero-delete vault protection (neutralize background `DeleteSyncTracker` deletion, protect root `<email>.json` in `CleanupUnauthDrafts`, isolate port `18990` to single production store) and onboard `403` (`TosRestricted` / `Forbidden`) tokens as `status="off"` during token import & explicit browser probe
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/vault/delete_sync_test.go`, `booster/internal/vault/delete_sync.go`, `booster/internal/vault/store.go`, `booster/internal/oauthflow/flow.go`, `booster/internal/switcher/engine.go`, `booster/internal/switcher/tos_restricted_test.go`, `booster/cmd/as-oauth-booster/main.go`, `booster/cmd/as-oauth-booster/main_test.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/vault/... ./internal/oauthflow/... ./cmd/as-oauth-booster/... && go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 -run "TestTosRestricted|TestTierToggles" ./internal/switcher/...`
- [x] **T2:** Block authenticated account deletion on `/api/accounts/delete`, onboard 403 accounts on explicit browser-profile probe, remove UI delete buttons, and add dedicated **Bị hạn chế / Ban (403)** management tab (`#tabAccountsActive` / `#tabAccountsBanned`) in Control Center UI with headless/HTTP verification
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/server/tos_restricted_server_test.go`, `booster/internal/server/server_test.go`, `booster/internal/server/server.go`, `booster/internal/browserscan/scanner.go`, `booster/internal/browserscan/scanner_test.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/browserscan/... ./internal/server/...`
