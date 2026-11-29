# Plan: Booster Upgrades (Singleton/Idle-Gate Queue, Native Win32 Detection & Token Preflight Health)

- **Profile:** `fullstack`

## Existing Assets to Reuse
- `booster/internal/idlegate/mutex_windows.go`: `SanitizeMutexUser`, `kernel32.dll` `CreateMutexW`, `CloseHandle` -> extend with `AcquireSingletonMutex` using `ERROR_ALREADY_EXISTS` (`183`).
- `booster/internal/idlegate/detector_windows.go`: `enrichLanguageServerDescendantCmdLines`, `QueryActiveRunningTurns`, `winsqlite3` read-only WAL query.
- `booster/internal/idlegate/gate.go`: `Gate.EvaluateOnce()`, `deferred_events` ring buffer -> add lightweight subscriber broadcast (`WaitIdle(ctx)`) notified on release.
- `booster/internal/oauthflow/flow.go`: `postTokenForm`, `buildHTTPClient`, `AuthorizedAccount` -> extract shared `RefreshAccessToken` & `ErrTokenRevoked` sentinel used by both `BatchImportTokens` and `HealthMonitor`.
- `booster/internal/vault/store.go`: `MultiStore`, `SaveAuthenticatedAccount`, `Inspect` -> expose `ListAccountCredentials()` reading stored refresh tokens & expiries safely under lock.
- `booster/internal/server/server.go` & `ui/index.html`: `/api/status` + existing dashboard cards.

## Architecture & Changes
1. **Singleton & Idle-Gate Wait/Events (#1):**
   - `booster/internal/idlegate/mutex_windows.go`: add `SingletonLock` + `AcquireSingletonMutex(name string)` checking `syscall.Errno == 183` (`ERROR_ALREADY_EXISTS`) so duplicate Booster exits cleanly with code `0` in `main.go` (optionally opening existing `http://127.0.0.1:<port>` if `!*noBrowser`).
   - `booster/internal/idlegate/gate.go`: track `waiters []chan struct{}` + `notifyIdleLocked()` when transitioning to unlocked IDLE, plus `WaitUntilIdle(ctx context.Context) (GateStatus, bool)`.
   - `booster/internal/server/server.go` & `ui/index.html`: add `GET/POST /api/idle-gate/wait-idle?timeout_ms=...` and render live `deferred_events` inside `#idleGateCard`.
2. **Native Win32 Process Inspection & Smarter DB Query (#2):**
   - `booster/internal/idlegate/detector_windows.go`: replace `exec.CommandContext(..., "powershell", ...)` inside `enrichLanguageServerDescendantCmdLines` with `queryProcessCommandLineWin32(pid)` using `OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION = 0x1000)` + `ntdll.NtQueryInformationProcess(..., 60, ...)`. Keep `cmdCache` map for speed!
   - `booster/internal/idlegate/detector.go` & `detector_windows.go`: tighten default `turnFreshWindow` from `3m` to `90s`; update `QueryActiveRunningTurns` to query `status, not_fully_idle, last_modified_time` and skip rows where `not_fully_idle = 0` or status indicates `WAITING` / `IDLE`.
3. **Token Preflight Health Monitor (#3):**
   - `booster/internal/oauthflow/flow.go`: factor `RefreshAccessToken(ctx, refreshToken, proxyURL)` returning `(AuthorizedAccount, error)` and typed `TokenRefreshError{Revoked: bool, StatusCode: int, Err: error}` cleanly reused by `BatchImportTokens`.
   - `booster/internal/vault/store.go` & new `booster/internal/vault/health.go`: add `StoredCredential` / `ListAccountCredentials()` + `HealthMonitor` (`CheckAll(ctx, force bool)`, `Snapshot()`, `Run(ctx, interval)`) persisting refreshed tokens across all stores and tracking per-email health (`healthy`, `refreshed`, `revoked`, `network_error`).
   - `booster/internal/server/server.go`, `ui/index.html`, `cmd/as-oauth-booster/main.go`: add `POST /api/accounts/check-health`, embed `token_health` in `/api/status`, start `HealthMonitor` in `main.go`, and render health badges + `"🩺 Kiểm tra Token"` button in Web UI.

## Verification Strategy
- TDD RED first in `idlegate_test.go`, `oauthflow/flow_test.go`, `vault/health_test.go`, `server/server_test.go`.
- Implement clean, non-duplicated code (GREEN).
- Run `cd booster && go test -v -count=1 ./...` -> zero skips/failures.
- Build `AGY-OAuth-Booster.exe`, copy to `release_pkg\`, verify singleton guard, native command line inspection, `/api/accounts/check-health`, restart live Booster + Pro, SDD audit, PII check, commit & push.
