# Plan: Complete Account Deletion & Cross-Store Sync

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Pure Go `1.25.7` standard library (`booster/go.mod`).
- **Existing Modules:**
  - `booster/internal/guiwatch/patcher.go`: `codePatchSites` table + `BuildProBinary` + `IsFullyPatchedProBinary`.
  - `booster/internal/vault/store.go`: `MultiStore`, `sanitizeEmailFilename`, `CleanupUnauthDrafts`, `SyncExistingAccountsAcrossStores`.
  - `booster/internal/guiwatch/watcher.go`: background polling lifecycle.
  - `booster/internal/server/server.go` & `ui/index.html`: HTTP handlers and dashboard lists.

## Architecture & Data Model
1. **Native PE64 Patch Site 8 (`booster/internal/guiwatch/patcher.go`):**
   - `removeAccountDeleteDiscoveredVA = 0x140622BE9` (context 22 bytes matching `mov rax,[rsp+68h]; mov rbx,[rsp+50h]; mov rcx,[rsp+30h]; xor edi,edi; call SetDiscoveredAdded(0x1405F52A0)` -> replace relative call target at `0x140622BFA` from `e8a126fdff` with `e8e142fdff` to invoke `DeleteDiscovered(0x1405F6EE0)` directly).
2. **Multi-Store Delete & Baseline Sync (`booster/internal/vault/store.go`):**
   - `DeleteResult { Email string; RemovedAccountFiles int; RemovedDiscoveredFiles int }`.
   - `MultiStore.DeleteAccountEverywhere(email string) (DeleteResult, error)`: removes `<store>/<sanitized>.json` and `<store>/discovered_accounts/<sanitized>.json` across every store in `m.storeDirs` cleanly (`os.IsNotExist` ignored).
   - `DeleteSyncTracker` (`NewDeleteSyncTracker(store *vault.MultiStore)`): snapshots accounts/drafts that exist across mirrored stores after startup sync, and on `SyncStep()` detects any previously tracked account missing from one store and calls `DeleteAccountEverywhere(email)`, while safely adding newly created complete accounts to the tracked baseline!
3. **Runtime Integration (`cmd/as-oauth-booster/main.go`, `server.go`, `ui/index.html`):**
   - Wire `DeleteSyncTracker` into `main.go` background ticker (`750ms`).
   - Add `POST /api/accounts/delete` (`{"email": "..."}`) in `server.go` calling `s.store.DeleteAccountEverywhere` + notifying tracker/cleaning mirror immediately.
   - Add `🗑️` button on both `#authList` and `#draftList` items in `ui/index.html` (with Vietnamese confirm prompt).

## API / Interface Contracts
- `POST /api/accounts/delete` — Request `{ "email": string }` | Response `200 OK` `{ "email": string, "removed_account_files": int, "removed_discovered_files": int }` | Errors `400`, `405`

## Commands & Verification Strategy
- `cd booster && go test -v -count=1 ./...`
- `cd booster && go build -o ..\AS-OAuth-Booster.exe .\cmd\as-oauth-booster`
- `..\AS-OAuth-Booster.exe --production --prepare-pro` + `--version` check + `sdd_helper.py audit`
