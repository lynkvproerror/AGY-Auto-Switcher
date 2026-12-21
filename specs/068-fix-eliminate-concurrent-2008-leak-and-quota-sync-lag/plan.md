# Plan: Fix Eliminate Concurrent 2008 Leak And Quota Sync Lag

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.24 standard library (`net/http`, `sync`, `sync/atomic`, `encoding/json`, `compress/gzip`, `context`, `time`) inside `booster/`.
- **Existing Modules / Schemas:**
  - `booster/internal/ccpaproxy/proxy.go` (`Proxy`, `Config`, `TargetAccount`, `RewriteEnvelopeForTarget`, `ServeHTTP`)
  - `booster/internal/switcher/engine.go` (`Engine`, `Run`, `effectiveActiveSummary`, `RebindCloudCodeProxyWhenStepIdle`, `bindCloudCodeProxyInternal`, `validateProxyTargetBeforeGeneration`, `handleProxyStepFailover`)
  - `booster/internal/switcher/sorter.go` (`AccountQuota.SupportsRequiredModels`, `isBlockedOnProTrial`, `RankCandidatesForPoolAndModels`)
  - `booster/internal/switcher/quota.go` (`QuotaStore.FetchAccountQuotaNoSave`, `UpdateFromLiveSummaryWithFallbackTier`, `ParseResetTimestamp`, `SaveToDisk`)
  - `booster/internal/server/server.go` (`GET /api/status` `credits_status` assembly)
- **Shared Utilities:** `ParseResetTimestamp` (`booster/internal/switcher/quota.go`), `ExtractEnvelopeModelID` (`booster/internal/ccpaproxy/proxy.go`), `QueryDefaultUserStatusSummary` (`booster/internal/idlegate/detector_windows.go`).

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - WinCred (`WriteCredentials`) and `language_server.exe` recycle/hot-swap MUST NEVER run mid-turn while any Agent/Subagent turn or `InFlightSteps > 0` is active (`SDD 066` zero `USER_CANCELED` guarantee).
  - Decoupled `5h` and `Weekly` user thresholds (`ComputePoolWindowThresholds` when `WeeklyQuotaThreshold > 0`) MUST continue honoring exact user slider percentages without premature switching (`premature_autoswitch_test.go`).
  - Nested `"request"` bytes (`thoughtSignature`, `contents`, `tools`) in `RewriteEnvelopeForTarget` remain 100% untouched unless `suppressAICredits` detects `"enabledCreditTypes"` / `"enabled_credit_types"` inside `"request"`.
  - `SDD 067` lock-free systray and `/api/status` bounded timeout protections remain 100% intact.
- **Structural / Language Changes:**
  1. **`booster/internal/ccpaproxy/proxy.go`:**
     - Add `OnGenerationStep func(email string, modelID string, phase string)` callback invoked non-blockingly on generation `"start"` and `"done"`.
     - Add `isInsufficientAICreditsResponse(statusCode int, body []byte) bool` inspecting non-2xx (`400`, `402`, `403`, `429`) error payloads (up to `16 KB` read pre-header-commit) for `INSUFFICIENT_G1_CREDITS_BALANCE`, `"error_number": "2008"`, or `"AI credits balance is too low"`.
     - When `isInsufficientAICreditsResponse` fires before response headers are committed:
       - If `!curTarget.SuppressAICredits`, set `curTarget.SuppressAICredits = true`, persist via `p.SetTarget(curTarget)`, and retry once on the same account with `enabledCreditTypes` / `enabled_credit_types` stripped.
       - Otherwise (or if retry still hits `429` / `2008`), invoke `p.failoverAccount(r.Context(), curTarget.Email, http.StatusTooManyRequests, withModelReason("credits_2008"))` to switch transparently to the next eligible backup account.
  2. **`booster/internal/switcher/sorter.go`, `quota.go`, `engine.go`:**
     - Remove `p.InFlightSteps() > 0` deferral from `RebindCloudCodeProxyWhenStepIdle` and `bindCloudCodeProxyInternal` so `SetCloudCodeURLRPC` heals `UpdateEndpointURL()` resets immediately even during overlapping multi-conversation streams; tighten `Engine.Run`'s background proxy-lock guard from `750ms` to `250ms` while `pendingWinCredCommit || busy`.
     - Attribute `1.5s` `QueryDefaultUserStatusSummary()` live model quota fractions to `proxyActiveEmail` when `pendingWinCredCommit` and per-step proxy are active and reset timestamps align with `proxyActiveEmail` (or diverge from stale RAM `raw.Email`), clamping `QuotaStore` downward in real time and exposing `Engine.EffectiveActiveSummary()`.
     - Wire `ccpaproxy` `OnGenerationStep` to `Engine.TriggerActiveQuotaRefreshAsync(email)` (single-flight + `2.0s` min-interval coalescing via `FetchAccountQuotaNoSave`, throttled `SaveToDisk`, live `TargetAccount` `SuppressAICredits`/`ProjectID` sync, and buffered `quotaNotifyCh` wakeup so `Engine.Run` evaluates `EvaluateAutoSwitchTriggerWithContext` within `< 50ms` of step completion).
     - Tighten busy `activePollInterval` from `8s` to `4s` and per-step-proxy `switchCooldown` from `12s` to `3s`.
     - Add bidirectional `CanonicalModelAliases` / `ModelsEquivalent` mapping all Antigravity v2.35–v2.42+ wire slugs (`gemini-4-carbon-high`, `gemini-4-neon-high`, `claude-opus-5-5-high`, etc.) <-> `MODEL_PLACEHOLDER_M*` IDs across `SupportsRequiredModels`, `RecordUnsupportedModel`, and `validateProxyTargetBeforeGeneration`.
  3. **`booster/internal/server/server.go`:**
     - In `GET /api/status`, use `s.switcherEngine.EffectiveActiveSummary()` for `credits_status` whenever `switcherStatus != nil && switcherStatus.DeferredWinCredPending` (or `creditsStatus == nil`) so status consumers see the active routed email and live `% token`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - Active `% token` update latency under deferred multi-agent routing: `8s–25s+` -> `< 1.5s–2.0s` (event-driven post-step + `1.5s` live summary attribution).
  - Concurrent `UpdateEndpointURL()` direct-`:443` leak window while another conversation streams: `30s–120s+` (unbounded while `InFlightSteps > 0`) -> `< 250ms` background guard + `0ms` immediate pre-switch lock (`0` `Error 2008` leaks).
- **Rollback Plan:** Revert `SDD 068` hunks in `proxy.go`, `sorter.go`, `quota.go`, `engine.go`, and `server.go` and hot-restart `AGY-OAuth-Booster.exe --restart`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -C booster ./cmd/as-oauth-booster`
- **Test:** `go test -C booster -count=1 ./...`
- **Lint:** `go vet -C booster ./...`

## Risks & Mitigations
- **Risk:** Over-polling Cloud Code `retrieveUserQuotaSummary` during rapid parallel tool loops.
  - **Mitigation:** Enforce single-flight atomic guard + `2.0s` minimum debounce per active email on `TriggerActiveQuotaRefreshAsync`, use `FetchAccountQuotaNoSave` in-memory updates, and throttle full JSON `SaveToDisk` to `>= 10s` (or immediate flush on switch/exhaustion).
- **Risk:** False attribution of stale RAM account `0%` `GetUserStatus` quota to a freshly switched `proxyActiveEmail`.
  - **Mitigation:** Require positive reset-window match (`<= 2m` delta against `proxyActiveEmail`'s hydrated `FiveHourReset`/`WeeklyReset`) or strict non-match against stale `raw.Email`'s reset timestamp after proxy forwarding activity on `proxyActiveEmail` before clamping `QuotaStore`.
