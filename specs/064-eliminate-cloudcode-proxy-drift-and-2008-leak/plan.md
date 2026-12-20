# Plan: Eliminate Cloudcode Proxy Drift And 2008 Leak

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.24 standard library (`net/http`, `sync`, `sync/atomic`, `context`, `time`), zero new external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/ccpaproxy/proxy.go` (`Proxy`, `Config`, `TargetAccount`, `RewriteEnvelopeForTarget`, `ServeHTTP`, `InFlightSteps`)
  - `booster/internal/switcher/wincred_windows.go` (`DefaultBindCloudCodeURLAcrossHubs`, `DefaultForceBindCloudCodeURLAcrossHubs`, `InvalidateBoundCloudCodeURLCache`, `DefaultCheckHubsAuthValid`)
  - `booster/internal/switcher/engine.go` (`Engine.Run`, `AttachNewCloudCodeProxy`, `ForceRebindCloudCodeProxy`, `EnsureCloudCodeProxyBound`, `maybeSelfHealProxyEndpointDrift`, `CommitDeferredWinCredIfSafe`, `notifyUISync`)
  - `booster/internal/server/server.go` (`/api/ui-sync/wait` long-poll handler)
- **Shared Utilities:** `idlegate.SetCloudCodeURLRPC`, `idlegate.ParseLiveDaemonHubs`, `ccpaproxy.ExtractEnvelopeModelID`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Existing HTTP API payloads (`/api/status`, `/api/switcher/*`, `/api/ui-sync/*`), `SuppressAICredits` top-level `enabledCreditTypes` stripping, strict decoupled `5h` & `Tuần` thresholds (`SDD 063`), and automatic `PreferUltra` Ultra -> Pro fallback (`SDD 063`).
  - Zero disruption to in-flight SSE generation streams (`p.InFlightSteps() > 0`) and zero `Antigravity.exe` / `language_server.exe` restarts.
- **Structural / Language Changes:**
  1. **`booster/internal/ccpaproxy/proxy.go`:**
     - Raise `MaxFailoverAttempts` from `8` to `12`.
     - Add optional `ValidateGenerationTarget func(ctx context.Context, target TargetAccount, modelID string) (string, bool)` and `OnStepIdle func()` hooks on `ccpaproxy.Config` / `Proxy` (plus `SetOnStepIdle`).
     - In `ServeHTTP`: when `isGeneration && hasTarget && p.validateGenTarget != nil`, if `curTarget` is already locally known to be exhausted/forbidden (`ok == false`), immediately call `p.failoverAccount(r.Context(), curTarget.Email, http.StatusTooManyRequests, reason)` BEFORE dispatching `upReq` to Google.
     - In `endInFlight()`: when `inFlightSteps.Add(-1) == 0`, invoke `OnStepIdle` asynchronously/non-blockingly if a pending step-boundary proxy rebind was queued while a stream was in flight.
  2. **`booster/internal/switcher/wincred_windows.go` & `booster/internal/switcher/engine.go`:**
     - Replace permanent `liveHubBoundURLs map[uint32]string` in `wincred_windows.go` with TTL-stamped `hubBoundEntry{url string; boundAt time.Time}` (`const hubBindCacheTTL = 2 * time.Second`) so `DefaultBindCloudCodeURLAcrossHubs` automatically re-asserts `SetCloudCodeURLRPC` every `2s` instead of trusting a stale startup cache forever.
     - Add `Engine.RebindCloudCodeProxyWhenStepIdle(ctx)` + `pendingIdleRebind atomic.Bool`: if `p.InFlightSteps() == 0`, call `ForceRebindCloudCodeProxy(ctx)` immediately; if `p.InFlightSteps() > 0`, set `pendingIdleRebind.Store(true)` so `Proxy.OnStepIdle` fires `ForceRebindCloudCodeProxy` the exact millisecond the current SSE step finishes (before `language_server.exe` executes tool calls and opens the next step!).
     - Wire `ValidateGenerationTarget` in `AttachNewCloudCodeProxy` to check `e.deps.Quotas` + `e.deps.Store` (`status == "off"`, `IsForbidden`, or pool `FiveHourFraction <= 0` / `WeeklyFraction <= 0` when hydrated) so zero-quota targets pre-rotate in `0ms`.
     - In `CommitDeferredWinCredIfSafe`: immediately call `e.RebindCloudCodeProxyWhenStepIdle(ctx)` right after `e.deps.CheckHubsAuthValid(ctx)` (because `QueryAuthValidStatusRPC` calls `GetAuthStatus`, which triggers `evaluateCurrentAuthWithCause -> UpdateEndpointURL()` inside `language_server.exe`!).
     - In `maybeSelfHealProxyEndpointDrift`: remove the fatal `time.Since(lastAct) < 6*time.Second` suppression and lower the heal cadence to `1500ms` via `RebindCloudCodeProxyWhenStepIdle(ctx)`, plus add a `750ms` background proxy-guard ticker inside `Engine.Run` while `pendingWinCredCommit || agentBusy`.
     - Schedule staggered post-UI-sync re-locks (`SchedulePostUISyncProxyRelock`: `+180ms`, `+600ms`, `+1150ms`, `+2200ms`) whenever `notifyUISync` fires while proxy routing is active, and expose `Engine.SchedulePostUISyncProxyRelock()` for `/api/ui-sync/wait` in `server.go`.
  3. **`booster/internal/server/server.go`:**
     - In `/api/ui-sync/wait`: whenever a non-empty event is returned to an Electron workbench client while `s.switcherEngine != nil`, call `s.switcherEngine.SchedulePostUISyncProxyRelock()` so both the immediate wake refresh and Electron's `+750ms` follow-up refresh are re-locked cleanly.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - *Baseline:* Up to `∞` drift duration when `liveHubBoundURLs` cached a PID and `time.Since(lastAct) < 6s` suppressed `maybeSelfHealProxyEndpointDrift` (`17:40:12` `STEP 538` direct `:443` leak).
  - *Target:* `0ms` inter-step drift after in-flight streams via `OnStepIdle`, `<= 750ms–1.5s` continuous idle-boundary re-lock while deferred/busy, staggered re-locks across `+180ms..+2200ms` after every UI-sync event, and `0ms` pre-generation failover on locally known `0%` targets.
- **Rollback Plan:** Scoped purely to `ccpaproxy`, `switcher`, and `server` `/api/ui-sync/wait`; revertible cleanly via git hunk checkout if any test fails.

## Commands & Verification Strategy
- **Build / Typecheck:** `go vet -C booster ./...`
- **Test:** `go test -C booster -count=1 ./internal/ccpaproxy ./internal/switcher ./internal/server`
- **Lint:** `go vet -C booster ./...`

## Risks & Mitigations
- **Risk:** Calling `SetCloudCodeURLRPC` mid-stream (`InFlightSteps > 0`) advances `CodeAssistClient.authEpoch`.
  - **Mitigation:** `RebindCloudCodeProxyWhenStepIdle` checks `p.InFlightSteps() == 0`; when a stream is in flight, it arms `pendingIdleRebind` and `Proxy.OnStepIdle` executes `ForceRebindCloudCodeProxy` at the exact `1 -> 0` stream completion boundary (while explicit switch / 429 failover paths where no stream is active rebind synchronously in `0ms`).
- **Risk:** False pre-generation rotation on accounts whose `QuotaStore` entry has not yet been hydrated from Cloud Code (`WeeklyFraction == 0 && FiveHourFraction == 0` default struct).
  - **Mitigation:** `ValidateGenerationTarget` only flags quota exhaustion when the account has hydrated reset metadata or explicit `IsForbidden` / `Status == "off"` / revoked health state.
