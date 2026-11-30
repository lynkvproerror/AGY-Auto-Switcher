# Plan: Pure-Go Standalone Account Switcher & Dynamic Control Center

## Reused Existing Assets
- `booster/internal/vault`: `MultiStore`, `ListAccountCredentials`, `SaveAuthenticatedAccount`, `HealthMonitor`, `DeleteSyncTracker` — extended with `GetAccountCredential` and `SetAccountStatus`.
- `booster/internal/idlegate`: `Gate` (`WaitUntilIdle`, `Status`), `ParseLiveDaemonHubs`, `QueryUserStatusSummaryRPC`, `WaitForAccountEmailAcrossHubs`, `HasProcessRunning`.
- `booster/internal/guiwatch`: `ContinuityCoordinator` (`HandleSwitchTransition`) — preserved while deleting `patcher.go`, `patcher_cont_test.go`, `pro_lifecycle.go`, `pro_lifecycle_test.go`, and `agy_logo.ico`.
- `booster/internal/oauthflow` & `booster/internal/pecred`: OAuth PKCE & token refresh — `pecred` extended with `DiscoverCredentials` reading directly from Antigravity's installed `language_server.exe` (zero `AS_Auto_Switcher.exe` dependency).

## Pure-Go Architecture (`booster/internal/switcher`)
1. **`config.go` (`Config` + `ConfigStore`):**
   - JSON-persisted runtime config (`switcher_config.json`): `AutoSwitchEnabled` (`true`), `QuotaThreshold` (`0.20`), `LowCreditsThreshold` (`50`), `PreferHighWeekly` (`true`), `AutoResumeStalled` (`true`), `PollIntervalSec` (`180`).
2. **`sorter.go` (`AccountQuota`, `Candidate`, `RankCandidates`):**
   - Pure-Go deterministic comparator: filters `status == "on"`, non-active, non-forbidden, above threshold (with graceful fallback to best available if all below threshold); sorts `TierRank DESC` (`ULTRA > PRO > FREE`), then `WeeklyFraction DESC -> FiveHourFraction DESC` (or `5h DESC -> Weekly DESC` when toggled).
3. **`quota.go` (`QuotaStore`):**
   - Hydrates cached `AccountQuota` on startup from latest `logs/quota_log/*.json`.
   - Updates active account live from `GetUserStatus` Connect-RPC (`ClientModelConfigs` + `PlanStatus`).
   - Staggered Cloud Code quota fetcher (`/v1internal:loadCodeAssist` + `/v1internal:retrieveUserQuotaSummary`) with jitter and disk persistence to `logs/quota_log/YYYY-MM-DD_quota_log.json`.
4. **`wincred_windows.go` (`CredentialWriter`, `LanguageServerRecycler`):**
   - Pure Win32 `advapi32.dll` (`CredWriteW` / `CredReadW` / `CredFree`) writing UTF-8 JSON to `"gemini:antigravity"` and `"LegacyGeneric:target=gemini:antigravity"` (`CRED_TYPE_GENERIC=1`, `CRED_PERSIST_LOCAL_MACHINE=2`), plus `~/.gemini/antigravity-cli/antigravity-oauth-token` and read-back verification.
   - `RecycleLanguageServer`: calls Connect-RPC `/AuthLogout` best-effort, terminates only `language_server*.exe` processes via Win32 `OpenProcess`/`TerminateProcess`, removes stale `hub_<pid>.json`, and waits for Antigravity to respawn and hydrate target email via `idlegate.WaitForAccountEmailAcrossHubs`.
5. **`engine.go` (`Engine`):**
   - Intra-process `switchMu sync.Mutex` serializing manual & auto switches without deadlocking manual switches on `IDLE_GATE`.
   - `SwitchManual(ctx, targetEmail)` (or `SwitchSmart(ctx)` when `targetEmail == ""` picking top candidate).
   - `Run(ctx)` background monitor: checks live active account every `3s`, transitions cleanly to `StateWaitingIdle` (`"⏳ Đang chờ phiên Antigravity hoàn tất tác vụ..."`, never a false error) while `IDLE_GATE` is locked, calls `WaitUntilIdle`, and executes hot switch + `ContinuityCoordinator`.
6. **Server & UI (`booster/internal/server/server.go` + `ui/index.html` + `AGY-Auto-Switcher.bat`):**
   - Endpoints: `GET/POST /api/switcher/config`, `POST /api/switcher/switch`, `POST /api/switcher/toggle-account`, `POST /api/switcher/refresh-quota`, plus `switcher` snapshot in `GET /api/status`.
   - Rich responsive Control Center UI + `--app=http://127.0.0.1:18990` frameless desktop window launcher in `AGY-Auto-Switcher.bat` (retiring `AS_Auto_Switcher_Pro.exe` completely).
