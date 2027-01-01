# Plan: Zero Delete Vault And 403 Banned Tab

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Pure Go standard library (`net/http`, `encoding/json`, `os`, `sync`) + vanilla HTML/CSS/JS embedded UI (`booster/internal/server/ui/index.html`) — zero new external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/vault` (`MultiStore`, `DeleteSyncTracker`, `CleanupUnauthDrafts`, `SyncExistingAccountsAcrossStores`, `SaveAuthenticatedAccount`)
  - `booster/cmd/as-oauth-booster/main.go` (`resolveRuntimeStores`, `OnAuthorized`, `delTracker` lifecycle)
  - `booster/internal/oauthflow/flow.go` (`AuthorizedAccount` struct, `BatchImportWithOptions`)
  - `booster/internal/switcher/engine.go` (`VerifyAndHydrateImportedAccount`, `Candidate` flags `IsForbidden`, `TosBlocked`, `QuotaStatus`, `ErrorMessage`, `ValidationURL`)
  - `booster/internal/browserscan/scanner.go` (`ScanWithOptions`, `ProbeEmailsWithOptions`)
  - `booster/internal/server/server.go` (`/api/accounts/delete`, `/api/import/tokens`, `/api/switcher/open-verify`, `/api/accounts/family`)
  - `booster/internal/server/ui/index.html` (`#accountsTbody`, `#tosRestrictedBanner`, `openAppealAccount`, `openFamilyModal`, `refreshQuota`)

## Architecture & Data Model
1. **Zero-Delete Vault & Additive-Only Multi-Store Protection (`vault` + `main` + `server`):**
   - `resolveRuntimeStores(repoRoot, production, port)` in `booster/cmd/as-oauth-booster/main.go` isolates port `18990` and `--production` strictly to `vault.DiscoverProductionStores(repoRoot)` so leftover `sandbox_runtime` directories are never attached on live launches.
   - `DeleteSyncTracker.SyncStep()` in `booster/internal/vault/delete_sync.go` is neutralized into a non-destructive no-op (and no longer spawned in `main.go` as a deletion loop); cross-store reconciliation uses additive-only `SyncExistingAccountsAcrossStores()` so missing mirrors heal forward instead of propagating deletions.
   - `CleanupUnauthDrafts()` in `booster/internal/vault/store.go` only cleans `*.tmp.*` / `acc_tmp_*` files and unauthenticated `discovered_accounts/*.json` placeholders — it never calls `os.Remove` on root `<email>.json` files in the account directory.
   - `POST /api/accounts/delete` in `booster/internal/server/server.go` refuses to delete any authenticated account (`HasAuthenticatedAccount(email) == true`) with `403 Forbidden` (`chế độ bảo vệ kho đã khóa xoá tài khoản trong ứng dụng`) while still allowing cleanup of unauthenticated draft entries if ever called on a draft-only email.
2. **403 / Banned Account Onboarding (`oauthflow` + `switcher` + `browserscan` + `main`):**
   - Add `InitialStatus string` (and `ProjectID string`) on `oauthflow.AuthorizedAccount` so `VerifyAndHydrateImportedAccount` can signal `InitialStatus: "off"` when an imported token returns `ErrQuotaForbidden` (`TosRestricted` or `Forbidden`).
   - Update `BatchVerifyFunc` / `VerifyAndHydrateImportedAccount`:
     - When `proOnly == false` (default batch import) and `errors.Is(qErr, ErrQuotaForbidden)`:
       - Keep `VerifyRequired` accounts as `status="on"` (unchanged when tier is enabled).
       - **Keep `TosRestricted` and `Forbidden` (403) accounts** regardless of active rotation tier toggles! Persist `q` into `QuotaStore` (`SaveToDisk()`), mark the imported account `InitialStatus = "off"`, and return `(true, tierOrPRO, nil)` so the newly imported 403 refresh_token is saved safely in `accounts_store/antigravity` in `off` mode and immediately visible in the 403 Banned tab.
     - In `main.go` `OnAuthorized`, pass `Status: acc.InitialStatus` and `ProjectID: acc.ProjectID` to `vStore.SaveAuthenticatedAccount(...)`.
   - In `browserscan/scanner.go`:
     - When `ProbeEmailsWithOptions` (explicit user click on Browser Scan) or `ScanWithOptions(IncludeAllTiers: true)` encounters `ErrQuotaForbidden` (`TosRestricted` / `Forbidden`), onboard the account with `Status: "off"` into `MultiStore` + `QuotaStore` instead of discarding it as `skipped_forbidden` (while default background `Scan(IncludeAllTiers: false)` remains non-intrusive, and candidate UI offers `📥 Nạp vào tab 403` for 403 profiles).
3. **Dedicated 403 Banned Accounts Tab in Control Center UI (`booster/internal/server/ui/index.html`):**
   - Helper `isBanned403RowJs(a)`: true when `isTosRestrictedRowJs(a) || (!isVerifyReq && (!!a.is_forbidden || a.quota_status === 'Forbidden' || a.skip_reason === 'forbidden_or_tos'))`.
   - Add segmented View Tabs inside the Accounts Card header:
     - `#tabAccountsActive` (`🟢 Hoạt động & Dự phòng (<activePoolCount>)`) — default active view: filters `#accountsTbody` to `!isBanned403RowJs(a)` so operational rotation rows stay clean and uncluttered.
     - `#tabAccountsBanned` (`🚫 Bị hạn chế / Ban 403 (<banned403Count>)`) — dedicated management view for all 403 / ToS-banned accounts:
       - Shows contextual header strip explaining these accounts are safely stored in `off` mode (never auto-rotated) and can be appealed, annotated with Family/Owner notes, or re-checked with `🔄` (automatically moving back to the Active tab if Google lifts the 403 restriction).
       - Renders each 403 account's `#`, Email, Tier + Family role button (`👨‍👩‍👧` / `👑` / `👤` opening `openFamilyModal`), HTTP 403 sub-type (`🚫 Khóa ToS` vs `⛔ Chặn 403`) & detailed upstream error message, `📨 Kháng nghị ↗` / `🌐 Mở kiểm tra ↗` profile-aware launcher (`openAppealAccount` / `openVerifyAccount`), and `🔄 Check lại` (`refreshQuota`).
   - Clicking the `#tosRestrictedBanner` alert bar (or its quick button `👉 Mở tab Quản lý 403`) switches directly to `#tabAccountsBanned`.
   - Remove the `🗑️` delete account button from account rows so users can never accidentally delete authenticated accounts from the UI.

## API / Interface Contracts
- `POST /api/import/tokens` — Request `{"raw_input": "...", "pro_only": false}`: valid OAuth `refresh_token` returning Cloud Code `403` (`TOS_VIOLATION` or `PERMISSION_DENIED`) is **imported** (`imported` array, `0` skipped for 403) with `status: "off"` on disk and `is_forbidden: true` / `tos_blocked` hydrated in `/api/status`. When `pro_only: true`, 403 accounts continue to be skipped as before.
- `POST /api/accounts/delete` — Request `{"email": "..."}`: returns `403 Forbidden` (`{"error": "..."}`) without removing `<email>.json` whenever `store.HasAuthenticatedAccount(email)` is true.
- `GET /api/status` — Unchanged JSON envelope (`accounts` + `switcher.accounts` include all authenticated accounts including 403 ones); Control Center UI partitions display via `#tabAccountsActive` and `#tabAccountsBanned`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -trimpath -ldflags="-s -w -H=windowsgui" -o ../AGY-OAuth-Booster.new.exe ./cmd/as-oauth-booster`
- **Test:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/vault/... ./internal/switcher/... ./internal/browserscan/... ./internal/server/... ./cmd/as-oauth-booster/...`
- **Lint:** `go vet -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./...`

## Risks & Mitigations
- **Risk:** Existing headless Chromium / server unit tests query `#accountsTbody tr` expecting healthy/disabled/FREE rows on initial load and `TestServer_DeleteAccountEndpoint` tested old deletion behavior.
  - **Mitigation:** Default active tab `#tabAccountsActive` renders all non-403 rows inside `#accountsTbody` (preserving 100% of existing E2E selectors), and `TestServer_DeleteAccountEndpoint` + `delete_sync_test.go` are updated to assert the new zero-delete protection contract explicitly.
- **Risk:** Replacing a running Windows `.exe` while `AGY-OAuth-Booster` is active.
  - **Mitigation:** Keep the verified 42-account safety backup, stop/restart cleanly only onto `AGY-OAuth-Booster.exe` with `--production`, re-register autostart tasks onto `AGY-OAuth-Booster.exe` (fixing the `.old.exe` task path), and verify `/api/status` account count matches before & after.
