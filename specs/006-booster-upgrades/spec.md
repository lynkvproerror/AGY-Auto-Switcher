# Spec: Booster Upgrades (Singleton/Idle-Gate Queue, Native Win32 Detection & Token Preflight Health)

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-29`

## Objective (What & Why)
- **What:** Upgrade **AGY OAuth Booster** across three high-impact operational pillars:
  1. **Singleton Guard & Idle-Gate Wait/Telemetry (#1):** Prevent duplicate Booster server instances via Windows named singleton mutex and expose an explicit Idle-Gate wait endpoint plus live transition history (`deferred_events`) on the Dashboard.
  2. **Native Win32 Command-Line & Smarter Turn Detection (#2):** Replace slow PowerShell/WMI child-process spawning with direct Win32 `NtQueryInformationProcess(ProcessCommandLineInformation)` inspection, tighten `turnFreshWindow`, and inspect `not_fully_idle` cleanly when querying conversation state so paused/finished chats release promptly.
  3. **Token Preflight Health Monitor (#3):** Periodically validate and proactively refresh expiring/expired OAuth credentials in the vault, classifying `revoked` (`invalid_grant`) vs transient `network_error`, surfacing health badges and a manual check action in the API and Dashboard UI.
- **Why:** Eliminate duplicate Booster conflicts on localhost/mutexes, remove PowerShell CPU spikes during RAN monitoring while reducing false BUSY lock holds, and surface revoked/expiring accounts *before* an auto-switch fails.
- **Target Users:** AGY Auto Switcher operators running continuous multi-account automation workflows.

## Boundaries
- **Always do:** Reuse existing `idlegate` Win32 mutex/SQLite helpers, `oauthflow` token refresh logic, and `vault.MultiStore`; maintain full backwards compatibility with existing unit tests; pass `go test -v -count=1 ./...` and clean PII checks before git push.
- **Ask first:** Changes that touch `Antigravity.exe`/`language_server.exe` process lifetimes or break `accounts_store` JSON compatibility with `AGY_Auto_Switcher_Pro.exe`.
- **Never do:** Kill `Antigravity.exe`/`language_server.exe`, falsely mark accounts `revoked` on transient offline/timeout errors, commit `.exe` binaries or real credentials/emails/paths.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Singleton Mutex & Idle-Gate Wait/Telemetry):**
  - Given an active singleton lock `Local\AGY_OAuth_Booster_Singleton_<USER>`, when a second instance checks `AcquireSingletonMutex`, then it detects `alreadyRunning=true` without throwing an error or stealing the lock; and when Idle-Gate transitions from BUSY (`gate_locked=true`) to IDLE (`RELEASE_MUTEX`), callers of `/api/idle-gate/wait-idle` unblock immediately with IDLE status and `deferred_events` appear on the Dashboard UI.
- **AC-2 (Native Win32 Command-Line & Smarter Conversation Turn Detection):**
  - Given descendant processes of `language_server.exe`, when Booster scans OS processes, then it retrieves readable command lines natively via `NtQueryInformationProcess` (`ProcessCommandLineInformation = 60`) without spawning `powershell.exe`; and when querying `conversation_summaries.db`, rows with `status='CASCADE_RUN_STATUS_RUNNING'`, `killed=0`, and `not_fully_idle=0` (when present) are treated as IDLE rather than blocking switches.
- **AC-3 (Token Preflight Health Monitor & Dashboard UI):**
  - Given stored accounts in `vault.MultiStore`, when `TokenHealthMonitor` runs periodically or via `POST /api/accounts/check-health`:
    - Expiring/expired tokens that refresh successfully update the stored `access_token`/`expiry`/`refresh_token` across all stores with status `"healthy"` or `"refreshed"`.
    - `invalid_grant`/HTTP 400-401 errors mark status `"revoked"` (with `[Cần Re-Auth]` badge + 1-click Re-OAuth action in Dashboard UI).
    - Transient network/5xx errors mark `"network_error"` without overwriting valid stored credentials or marking `"revoked"`.

## Clarifications & Open Questions
- None blocking: all three points trace directly to Booster internals (`idlegate`, `oauthflow`, `vault`, `server`, `main.go`) while keeping `AGY_Auto_Switcher_Pro.exe` PE format untouched.
