# Tasks: Complete Account Deletion & Cross-Store Sync

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Add PE64 Site 8 (`RemoveAccount` calls `DeleteDiscovered` instead of `SetDiscoveredAdded`) in `patcher.go` with TDD binary invariant check
  - **Covers:** AC-1
  - **Files:** `booster/internal/guiwatch/patcher_cont_test.go`, `booster/internal/guiwatch/guiwatch_test.go`, `booster/internal/guiwatch/patcher.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/guiwatch`
- [x] **T2:** Implement `MultiStore.DeleteAccountEverywhere` & `DeleteSyncTracker` cross-store deletion propagation via TDD
  - **Covers:** AC-2, AC-3
  - **Files:** `booster/internal/vault/delete_sync_test.go`, `booster/internal/vault/delete_sync.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/vault`
- [x] **T3:** Expose `POST /api/accounts/delete`, wire `DeleteSyncTracker` in `main.go`, and add delete controls in `ui/index.html`
  - **Covers:** AC-4
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `cd booster && go test -v -count=1 ./...`
- [x] **T4:** Rebuild `AS-OAuth-Booster.exe`, regenerate patched `AS_Auto_Switcher_Pro.exe` (`patched=8`), verify `--version` and pass `sdd_helper.py audit`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `AS-OAuth-Booster.exe`, `release_pkg/bin/AS_Auto_Switcher_Pro.exe`, `specs/003-complete-account-delete/tasks.md`
  - **Verify:** `cd booster && go test -v -count=1 ./...` + `..\AS-OAuth-Booster.exe --production --prepare-pro` + `sdd_helper.py audit`
