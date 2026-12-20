# Plan: Harden Status Summary Cache And Watchdog Liveness

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.24 standard library (`net/http`, `sync`, `context`, `time`), zero new external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/idlegate/detector_windows.go` (`QueryDefaultUserStatusSummary`)
  - `booster/internal/switcher/wincred_windows.go` (`DefaultPreSwapLogoutLanguageServer`, `DefaultTryHotSwapLanguageServer`, `DefaultRecycleLanguageServerWithReassert`)
  - `booster/internal/switcher/engine.go` (`Engine.effectiveActiveSummary`, `Engine.Status`)
  - `booster/internal/server/server.go` (`/api/healthz`, `/api/status`, `buildUISyncSnapshot`)
  - `booster/cmd/as-oauth-booster/supervise_windows.go` (`probeLocalDaemonHTTP`, `runWatchdogMode`)

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Existing `/api/status` JSON schema and all `SDD 063` / `SDD 064` threshold, Ultra-to-Pro fallback, and zero-gap proxy lock guarantees.
- **Structural / Language Changes:**
  1. **`booster/internal/idlegate/detector_windows.go` & `booster/internal/switcher/wincred_windows.go`:**
     - Raise `QueryDefaultUserStatusSummary` per-hub RPC timeout from `1500ms` to `4500ms`, coalesce concurrent callers via an in-process singleflight wait channel, cache successful summaries for `1200ms`, and return a short (`10s`) stale-on-error fallback if a transient timeout occurs while `language_server.exe` is still alive.
     - Export `InvalidateDefaultUserStatusSummaryCache()` and call it in `DefaultPreSwapLogoutLanguageServer`, `DefaultTryHotSwapLanguageServer`, and `DefaultRecycleLanguageServerWithReassert` so RAM account transitions reflect immediately in `0ms`.
  2. **`booster/internal/switcher/engine.go`:**
     - Cache `lastKnownSummary *idlegate.UserQuotaCreditsSummary` inside `Engine`: whenever `QueryActiveSummary()` returns a valid non-empty email summary, update `lastKnownSummary`; if `QueryActiveSummary()` transiently returns `nil`, fall back to `lastKnownSummary` (or `proxyActiveEmail` / `pinnedEmail`) so `ActiveEmail` never flickers to `""`.
  3. **`booster/internal/server/server.go` & `booster/cmd/as-oauth-booster/supervise_windows.go`:**
     - Add `GET /api/healthz` (`200 OK`, `{"ok":true}`) on `server.Handler()` and pass the already-computed `switcherStatus.ActiveEmail` into `buildUISyncSnapshot` inside `/api/status` so `/api/status` never invokes `switcherEngine.Status()` twice.
     - Update `probeLocalDaemonHTTP` in `supervise_windows.go` to probe `/api/healthz` (falling back to `/api/status` only if status is `404`), and keep probing at `defaultWedgedHTTPProbeEvery` (`~2.8s`) instead of collapsing to `350ms` rapid-fire (`3.5s` kill!) on the first transient failure.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - *Baseline:* `/api/status` took `2.2s–4.5s` and intermittently returned `active_email: ""` whenever `GetUserStatus` cold-fetched (`2.96s > 1.5s` timeout); watchdog killed daemon after `3.5s` (`10 * 350ms`) on cold startup.
  - *Target:* `/api/healthz` `< 5ms`, warm `/api/status` `< 40ms`, `0` blank `active_email` flickers across cold `3s` `GetUserStatus` refreshes, and `>= 25s` genuine wedged-HTTP watchdog patience.
- **Rollback Plan:** Revert scoped edits in `idlegate`, `switcher`, `server`, and `cmd/as-oauth-booster`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go vet -C booster ./...`
- **Test:** `go test -C booster -count=1 ./internal/idlegate ./internal/switcher ./internal/server ./cmd/as-oauth-booster`
- **Lint:** `go vet -C booster ./...`

## Risks & Mitigations
- **Risk:** Returning stale cached summary across a real `HotSwapLS` RAM account change.
  - **Mitigation:** `InvalidateDefaultUserStatusSummaryCache()` is called on every logout/hotswap/recycle, `TTL` is only `1.2s`, and `Engine` clears `lastKnownSummary` whenever a direct WinCred/HotSwap switch commits a new email.
