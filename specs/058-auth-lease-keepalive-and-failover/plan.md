# Implementation Plan: Auth Lease Keepalive And Failover (`SDD 058`)

- **Spec:** `specs/058-auth-lease-keepalive-and-failover/spec.md`
- **Status:** `active`

## 1. Binary-Grounded Architecture & Asset Reuse

### Machine-Code Verification (`language_server.exe v2.40.1`)
1. `codeassistclient.newRefreshingTokenSource` (`0x1422eab91`): sets `r.expiryDelta = 5 * time.Minute` (`0x45d964b800` ns). Whenever `(token.Expiry - 5m).Before(now)` or `r.invalidated == 1`, `oauthTransport.RoundTrip` (`0x1422eaca0`) invokes `doRefresh()` (`0x1422e9c80`) *before* sending the loopback HTTP request to `127.0.0.1:18990/cloudcode-pa`.
2. `authclient.(*AuthClient).syncWithStoredTokenLocked` (`0x1423be580..0x1423bea87`, triggered by `HasAuthTokenRPC`):
   - Compares `storedKey` (`"refresh:" + token.RefreshToken`) with `syncedStorageKey` (`0x1423be860`).
   - When `RefreshToken` and metadata (`id_token_email`, `auth_method`, tier/project fields) are unchanged (`!hasStoredMetadataChanged` at `0x1423be940`), `newToken.AccessToken != oldToken.AccessToken` (`0x1423be999`), and `newToken.Expiry.After(oldInMemoryExpiry)` (`0x1423be9fa`), it invokes **`(*AntigravityHubAuthProvider).UpdateSession` (`0x142327120`)** -> `updateSessionLocked` -> `installSessionLocked` (`r.invalidated = false`, new `Expiry` installed in RAM) and returns **without** calling `applyStoredTokenWithNotify`, `notifyPlanTransition`, or `CancelAllActive()`.
   - Because `language_server.exe` refreshes in-memory `oldInMemoryExpiry` up to `now + 60m` without rewriting WinCred, placeholder lease extensions for a revoked WinCred account MUST stamp `newExpiry = max(now + 90m, prevLeaseExpiry + 30m)` so `newExpiry.After(oldInMemoryExpiry)` is guaranteed `true` even if an in-memory refresh occurred seconds earlier.

### Existing Codebase Assets Reused
- `booster/internal/ccpaproxy/proxy.go`: `Proxy.ServeHTTP`, `prepareFreshTarget`, `Config.FailoverAccount`.
- `booster/internal/switcher/wincred_windows.go`: `readWinCredBlob`, `wincredTargetIDs`, `optionalUnifiedTargetIDs`, `syncStandaloneTokenFiles`, `idlegate.HasAuthTokenRPC`.
- `booster/internal/switcher/quota.go`: `QuotaStore.FetchAccountQuotaNoSave` (raise proactive refresh window from `5m` to `12m`), `QuotaStore.Get`/`Set`.
- `booster/internal/switcher/engine.go`: `Engine.Run`, `CommitDeferredWinCredIfSafe`, `handleProxyStepFailover`, `EngineDeps`.

## 2. Component Changes

### A. `booster/internal/ccpaproxy/proxy.go` (`AC-3`, `AC-4`)
- Raise `prepareFreshTarget` proactive refresh window from `4*time.Minute` to `12*time.Minute`.
- In `prepareFreshTarget`: if `p.refreshAccount` fails AND (`cur.AccessToken == ""` || `(!cur.Expiry.IsZero() && time.Until(cur.Expiry) <= 30*time.Second)`), immediately invoke `p.failoverAccount(ctx, cur.Email, http.StatusUnauthorized, "pre_request_refresh_failed")` so a dead/expired target is swapped *before* wasting an upstream round-trip.
- In `ServeHTTP` pre-stream rescue loop: add `http.StatusForbidden` (`403`) alongside `401` and `429` (`p.failoverAccount(r.Context(), curTarget.Email, http.StatusForbidden, "forbidden_403")`), transparently retrying on the next healthy candidate before any SSE headers are written to `language_server.exe`.

### B. `booster/internal/switcher/wincred_windows.go` (`AC-1`, `AC-2`)
- Add `WinCredLeaseState` struct (`Email`, `AccessToken`, `RefreshToken`, `Expiry`, `WriterID`) and `DefaultReadWinCredState() (WinCredLeaseState, bool)`.
- Add pure helper `MutateSameAccountWinCredJSON(raw []byte, expectedEmail string, newAccessToken string, newExpiry time.Time) ([]byte, error)` that unmarshals the raw WinCred JSON into `map[string]any`, verifies `id_token_email`/`email` matches `expectedEmail` and `refresh_token` is non-empty, updates **only** `token.access_token`, `token.expiry`, `token.expires_in` (and top-level `access_token`/`expiry` if present in the existing blob) without altering `refresh_token`, `id_token_email`, `auth_method`, `writer_id`, or any metadata fields.
- Add `DefaultExtendSameAccountWinCredLease(email string, newAccessToken string, newExpiry time.Time) error` (applies `MutateSameAccountWinCredJSON` across `wincredTargetIDs` + existing `optionalUnifiedTargetIDs` + standalone token files).
- Add `DefaultSyncSameAccountSessionLanguageServer(ctx context.Context) int` (invokes `idlegate.HasAuthTokenRPC` across all live `ParseLiveDaemonHubs` so `language_server.exe` executes `UpdateSession` in-place with zero `CancelAllActive()`).

### C. `booster/internal/switcher/quota.go` & `booster/internal/switcher/engine.go` (`AC-1`, `AC-2`, `AC-3`, `AC-4`)
- In `quota.go` (`FetchAccountQuotaNoSave`): raise proactive refresh window from `5*time.Minute` to `12*time.Minute`.
- In `EngineDeps`: add optional injectable hooks `ReadWinCredState func() (WinCredLeaseState, bool)`, `ExtendWinCredLease func(email string, newAccessToken string, newExpiry time.Time) error`, and `SyncSameAccountSessionLS func(ctx context.Context) int` (wired to defaults when `!hasMockedOS`).
- In `Engine`: track `winCredLeaseMu` / `lastWinCredSyncEmail`, `lastWinCredSyncAt`, `lastWinCredLeaseExpiry`, `leaseNonceSeq`.
- Add `Engine.MaintainWinCredSessionLease(ctx context.Context) bool` called in `Engine.Run` (every ~15s check, acting whenever `lastWinCredSyncAt` is older than `38*time.Minute` or stored `Expiry` has `< 16*time.Minute` left, or when the `WinCred`-resident account is already marked `revoked` in `HealthMonitor`):
  1. Read current `WinCredLeaseState` (`wcEmail`).
  2. Look up `wcEmail` in `Store` and check whether `wcEmail` needs refresh (`lastWinCredSyncAt` unset/`>=38m`, `time.Until(cred.Expiry) < 16*time.Minute`, or `HealthMonitor` reports `revoked`).
  3. Attempt `Refresher(ctx, cred.RefreshToken)` (unless already confirmed `revoked` within the last 60s):
     - **On success:** persist refreshed token to `Store`, if `ccpaproxy` targets `wcEmail` update `ccpaproxy.SetTarget`, call `ExtendWinCredLease(wcEmail, refreshed.AccessToken, refreshed.Expiry)` (ensuring `Expiry` is strictly after `lastWinCredLeaseExpiry`; if a prior `+90m` synthetic lease existed, keep `max(refreshed.Expiry, lastWinCredLeaseExpiry+1s)` in WinCred while `Store`/`Proxy` hold real `refreshed.Expiry`), and call `SyncSameAccountSessionLS(ctx)` (`UpdateSession`, `0` `CancelAllActive()`).
     - **On `TokenRefreshError{Revoked: true}` (`invalid_grant`):**
       - Record `revoked` in `HealthMonitor`.
       - If `canUsePerStepProxy(ctx)` and active/proxy email is still `wcEmail`, immediately execute `TriggerAutoSwitch(ctx, "token_revoked_auto_rescue")` (which takes `executePerStepProxySwitchLocked` -> `0ms` switch to healthy `Account B`, `pendingWinCredCommit = true`).
       - If `isBusyForWinCredCommit()` is `true` (Agents/Subagents running!) and `canUsePerStepProxy(ctx)`: extend `wcEmail`'s placeholder lease in `WinCred` (`leaseTok = fmt.Sprintf("%s.agy-lease-%d", baseTok, seq)`, `leaseExp = max(now + 90m, lastWinCredLeaseExpiry + 30m)`) + `SyncSameAccountSessionLS(ctx)` so `language_server.exe`'s `refreshingTokenSource` stays `valid = true` (`r.invalidated = false`) without ever calling `doRefresh()` on `wcEmail`'s dead `refresh_token`!
- In `CommitDeferredWinCredIfSafe`:
  - If `busy == true` and `CheckHubsAuthValid` reports `authBroken == true` while `canUsePerStepProxy(ctx)` is active: **FIRST** self-heal the current `WinCred` placeholder account via `healBusyWinCredPlaceholderLease(ctx)` (`ExtendWinCredLease` + `SyncSameAccountSessionLS` -> `UpdateSession`, `0` `CancelAllActive()`) and re-check `CheckHubsAuthValid`! Only fall through to full `HotSwapLS` while busy if `ExtendWinCredLease` is unavailable or `CheckHubsAuthValid` still fails after healing.
- In `handleProxyStepFailover`:
  - When `statusCode == http.StatusTooManyRequests` (`429`): immediately zero the failed account's active-pool 5h quota fraction in `QuotaStore` and trigger async `RefreshQuotas(failedNorm)` so multi-hop failovers within the same step never re-select an exhausted account.
  - When `statusCode == http.StatusForbidden` (`403`): immediately mark `IsForbidden = true` on `failedNorm` in `QuotaStore` and trigger async `RefreshQuotas(failedNorm)` so `RankCandidates` excludes it immediately and classifies exact `VerifyRequired` / `TosBlocked` / tier state in the background.

## 3. Verification Plan
1. Unit tests (`RED -> GREEN`):
   - `booster/internal/ccpaproxy/proxy_test.go`: `TestProxy_Rescues403ForbiddenAndPreRequestExpiredRefreshFailure`.
   - `booster/internal/switcher/per_step_proxy_test.go`:
     - `TestMutateSameAccountWinCredJSON_PreservesAllMetadataAndUpdatesOnlyTokenAndExpiry`.
     - `TestMaintainWinCredSessionLease_RevokedWinCredAccountWhileBusySwitchesProxyAndExtendsLeaseWithoutHotSwapCancelAllActive` (also verifies `authBroken == true` while `busy == true` self-heals via `ExtendWinCredLease` + `SyncSameAccountSessionLS` with **0** `HotSwapLS` / **0** `WriteCredentials` of the new account until agents go idle, plus multi-hop `403 -> 429 -> 200` failover!).
2. Full suite (`go test -count=1 ./internal/ccpaproxy ./internal/idlegate ./internal/uisync ./internal/switcher ./internal/server ./cmd/as-oauth-booster` + `go vet ./...`) + `sdd_helper.py audit`.
3. Build `-H=windowsgui` (`PE_SUBSYSTEM = 2`) `AGY-OAuth-Booster.exe` and hot-deploy live on `:18990` with zero disruption to running Antigravity conversations.
