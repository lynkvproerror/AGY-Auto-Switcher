# Implementation Plan: Unified Account Refresh Action & Streamlined Control Center

## 1. Architecture & Reusable Assets
- **`booster/internal/vault/health.go` (`HealthMonitor`):** Add `RecordOutcome(email string, expiry time.Time, refreshed bool, err error)` and `CheckAccount(ctx context.Context, cred StoredCredential, force bool)` so `switcher.Engine` updates live `TokenHealth` states directly during quota polling and validates disabled (`off`) accounts without duplicate full-list scans.
- **`booster/internal/switcher/quota.go` (`FetchAccountQuota`):** Refresh cached tokens when `cred.Expiry.IsZero()` or `< 5m` remaining, and automatically retry once via `refresher` if Cloud Code returns `401 Unauthorized` on a stale cached `access_token`.
- **`booster/internal/switcher/engine.go` (`RefreshQuotas`):**
  - On global refresh (`email == ""`), invoke `e.deps.Store.SyncExistingAccountsAcrossStores()` upfront.
  - Record token health outcomes (`healthy` / `refreshed` / `revoked` / `network_error`) into `e.deps.Health` for every refreshed account, and run `e.deps.Health.CheckAccount(ctx, c, false)` for `off` accounts so revoked disabled accounts also surface `⚠️ Cần Re-OAuth`.
- **`booster/internal/server/ui/index.html`:**
  - Rename `#btnRefreshAllQuota` to `🔄 Cập nhật toàn bộ` (showing `🔄 Đang cập nhật...` while `sw.state === 'REFRESHING_QUOTA'`).
  - Remove `#btnCheckHealth` (`🩺 Kiểm tra Token`), `🔄 Đồng bộ kho` button, and unused JS helpers `syncAllStores()` / `checkTokenHealth()`.

## 2. File Touch List (`<= 5` production files)
1. `booster/internal/vault/health.go`
2. `booster/internal/switcher/quota.go`
3. `booster/internal/switcher/engine.go`
4. `booster/internal/server/ui/index.html`
5. Tests: `booster/internal/switcher/switcher_test.go`, `booster/internal/server/server_test.go`

## 3. Verification Strategy
- Write failing TDD tests in `switcher_test.go` and `server_test.go` covering `AC-1`, `AC-2`, and `AC-3`.
- Implement minimal production changes and verify `go test -count=1 ./...` passes 7/7 packages.
- Rebuild and restart `AGY-OAuth-Booster.exe` detached, inspect rendered `/` HTML and `/api/status` live, run `sdd_helper.py audit`, commit, and push to `origin/main`.
