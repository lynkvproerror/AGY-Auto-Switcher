# Plan: Fix Realtime Quota Sync And Zero Drift Proxy Lock

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via Repo & Binary Forensics)
- **Stack & Libraries:** Go 1.24 standard library (`net/http`, `sync/atomic`, `os`, `io`, `encoding/json`, `time`) — zero new external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/uisync/asar.go`: `BridgeManager`, `buildUpdatedAsarBytes`, `ReadAsarFile`, `.agy-orig.bak` clean backup & `.agy-staged` safe staging while `Antigravity.exe` is running.
  - `booster/internal/uisync/observer.go`: `ObserverVersion`, `RenderMainWorldObserverJSWithBase`, `maybeHotUpgradeObserver` (hot-loads newer `ObserverVersion` into live `Antigravity.exe` RAM via `/api/ui-sync/wait` without IDE restart).
  - `booster/internal/switcher/engine.go`: `RebindCloudCodeProxyWhenStepIdle` (serializes behind `ccpaproxy.WaitCatalogIdle`), `SchedulePostUISyncProxyRelock`, `handleProxyGenerationStep`, `triggerFastActiveQuotaRefreshWithMode`, `effectiveActiveSummaryBounded`, `CommitDeferredWinCredIfSafe`.
  - `booster/internal/switcher/quota.go`: `QuotaStore.UpdateFromLiveSummaryWithFallbackTier`.
  - `booster/internal/server/server.go` & `booster/internal/server/ui/index.html`: `/api/ui-sync/*` CORS handlers, `buildUISyncSnapshot`, `formatQuotaPct`, `quotaPctValue`, and `activeQuotaPills`.
- **Shared Utilities:** `idlegate.InvalidateDefaultUserStatusSummaryCache()`, `ccpaproxy.Proxy.WaitCatalogIdle()`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Zero `SetCloudCodeURLRPC` polling storms in steady state (`0` catalog wipes / `0` `loadCodeAssist: context canceled`).
  - Zero `CancelAllActive()` / `USER_CANCELED` agent interruptions and zero Electron `sessionGeneration` window reloads.
  - Clean offline fallback: if `AGY-OAuth-Booster.exe` is not running when `Antigravity.exe` launches, `startLanguageServer` falls back within `<=350ms` to `https://daily-cloudcode-pa.googleapis.com`.
  - Exact formatting backward-compatibility in `formatQuotaPct`: whole numbers `>=15%` and `0%`/`100%` render as integers (`87% -> "87"`, `100% -> "100"`, `0% -> "0"`), `<15%` renders 1 decimal (`8.0% -> "8.0"`, `5.2% -> "5.2"`), and fractional percentages `>=15%` render 1 decimal (`69.64% -> "69.6"`).
- **Structural / Language Changes:**
  1. **Tier 1 ASAR `--cloud_code_endpoint` Pinning & UI Sync Observer v11 (`booster/internal/uisync/asar.go` & `observer.go`):**
     - In `asar.go`, introduce `LSEndpointMarker = "/* AGY_LS_ENDPOINT_PIN_V1 */"` and patch `dist/languageServer.js` (whenever present in `app.asar`) alongside `dist/preload.js` inside `buildUpdatedAsarBytes`:
       - Wrap `shellEnvReads.take` (awaited at the start of `startLanguageServer` before `lsDefaults_1.baseLsArgs`) to probe `<boosterURL>/api/healthz` (`350ms` timeout) via Node `http`/`https` and set `lsDefaults_1.LS_CLOUD_CODE_ENDPOINT = alive ? (<boosterURL> + "/cloudcode-pa") : defaultEndpoint`.
       - Ensure `statusLocked()`, `ensureBridgeLocked()`, and `.agy-orig.bak` preservation check both `dist/preload.js` and `dist/languageServer.js` (gracefully ignoring `dist/languageServer.js` in minimal mock archives that lack it).
     - In `observer.go`, ship `ObserverVersion = 11` with `hk.relockProxy` (`POST /api/ui-sync/relock-proxy` + `+90ms` trailing call) on `/GetAuthStatus`, `/HasAuthToken` (`fetch` + WebSocket + `>=60s` timers), and live `clientModelConfigs[*].quotaInfo.remainingFraction` patching from `/api/ui-sync/status`.
  2. **Tier 2–3 Engine Zero-Drift & Real-Time Quota Pipeline (`booster/internal/switcher/engine.go` & `quota.go`):**
     - Add `RequestUrgentProxyRelock()` (`40ms` coalescing -> `RebindCloudCodeProxyWhenStepIdle` when not mid-hotswap/switching).
     - Add `CheckLogEndpointDriftOnce(logPath string)` + `500ms` tail sentinel on `%APPDATA%\Antigravity\logs\language_server.log` (initialized at current EOF; `0` RPCs when healthy; triggers relock if a newly appended line contains direct `URL: https://daily-cloudcode-pa.googleapis.com/` or `URL: https://cloudcode-pa.googleapis.com/` or empty-scheme `Post "/v1internal:` / `unsupported protocol scheme ""`).
     - Suppress recurring `45s` `CheckHubsAuthValid` (`GetAuthStatus`) probes inside `CommitDeferredWinCredIfSafe` after the initial check while `canUsePerStepProxy` is active and WinCred's OAuth lease is healthy (`>5m` remaining).
     - Add Drift-Aware `QuotaStalled` Attribution Guard in `Engine.Run`: when `pendingWinCredCommit` is true, active proxy account has verified healthy quota (`FiveHourFraction > 0.30 && WeeklyFraction > 0.15 && !IsForbidden`), and `p.LastActivityAt()` predates `QuotaStalledAt` (or is zero), re-lock proxy and `MarkQuotaStallHandled` instead of switching away from the healthy account.
     - Harden `UpdateFromLiveSummaryWithFallbackTier` so hydrated entries never have `MinModelFraction` inflated upward above `min(gemMin, claudeMin)` by stale 5-minute `GetUserStatus` caches; overlay authoritative hydrated `QuotaStore` fractions onto `effectiveActiveSummaryBounded` even when `!deferred`; tighten active polling to `2.5s` while busy, `"done"` fast quota refresh to `800ms` + `+1800ms` trailing settlement refresh, and call `idlegate.InvalidateDefaultUserStatusSummaryCache()` on fresh active quota fetch.
  3. **HTTP Server & Control Center UI (`booster/internal/server/server.go` & `ui/index.html`):**
     - Add `POST /api/ui-sync/relock-proxy` (`204 No Content`, CORS `*`) invoking `s.switcherEngine.RequestUrgentProxyRelock()`.
     - Enrich `buildUISyncSnapshot` (`/api/ui-sync/status`) with live active account quota fields (`quota_fresh`, `gemini_min_fraction`, `gemini_reset_time`, `claude_min_fraction`, `claude_reset_time`, `has_claude_quota`).
     - Upgrade `formatQuotaPct` and `quotaPctValue` in `ui/index.html` to show `0.1%` precision across all fractional values (`>=15%` included) while preserving exact integer formatting for whole numbers `>=15%` and `0%`/`100%`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - Steady-state post-boot `UpdateEndpointURL()` drift window (Tier 1 active): `10–15s` every `360s` -> `0.000ms` (`UpdateEndpointURL` skips reset natively).
  - Live pre-restart `GetAuthStatus` drift window (Tier 2 active): `10–15s` -> `< 50ms` (`< 500ms` fallback via log sentinel).
  - Active `% token` update latency: `5m` stale `GetUserStatus` / `1%` integer rounding -> `< 2.0s` (`0.1%` precision).
- **Rollback Plan:** `BridgeManager.Restore()` restores clean `.agy-orig.bak` to `app.asar`; `git checkout` reverts `booster/` changes followed by `AGY-OAuth-Booster.exe --restart`.

## Commands & Verification Strategy
- **Build:** `go build -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./cmd/as-oauth-booster`
- **Test:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./...`
- **Vet:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`
