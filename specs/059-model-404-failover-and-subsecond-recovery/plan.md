# Implementation Plan: Model 404 Failover And Subsecond Recovery (`SDD 059`)

- **Spec:** `specs/059-model-404-failover-and-subsecond-recovery/spec.md`
- **Status:** `active`

## 1. Existing Assets Reused
- `booster/internal/switcher/quota.go`: `QuotaStore.RecordUnsupportedModel(email, modelID)` persists cohort-rejected models per account.
- `booster/internal/switcher/sorter.go`: `AccountQuota.SupportsRequiredModels(required)` & `RankCandidatesForPoolAndModels` automatically exclude accounts whose `UnsupportedModels` contains a required model or whose tier blocks that model.
- `booster/internal/ccpaproxy/proxy.go`: `RewriteProjectEnvelope` gzip/JSON envelope inspection, pre-stream failover retry loop.
- `booster/cmd/as-oauth-booster/{main.go,supervise_windows.go}` & `booster/internal/watchdog/watchdog.go`: daemon supervision & graceful shutdown lifecycle.

## 2. Component Design

### A. `booster/internal/ccpaproxy/proxy.go` (`AC-1`, `AC-2`, `AC-3`)
- Raise default HTTP transport `ResponseHeaderTimeout` from `90 * time.Second` to `5 * time.Minute` (`DefaultResponseHeaderTimeout = 5 * time.Minute`).
- Raise `MaxFailoverAttempts` (`maxAttempts`) from `4` to `8`.
- Add `ExtractEnvelopeModelID(rawBody []byte, isGzip bool) string` to read top-level `"model"` from plain or gzipped JSON envelopes without mutating request bytes.
- On `:streamGenerateContent` and `:generateContent` endpoints:
  - Attach `:model=<reqModelID>` metadata onto failover reason strings (`auth_unauthorized`, `forbidden_403`, `quota_429`, `model_404`) whenever `reqModelID != ""` so `Engine` ranks backup candidates specifically for `reqModelID` and its model pool (`claude` vs `gemini`).
  - When `upResp.StatusCode == http.StatusNotFound` (`404`) and `reqModelID != ""`, trigger pre-stream `p.failoverAccount(r.Context(), curTarget.Email, http.StatusNotFound, "model_404:"+reqModelID)`.
- Stale pooled socket retry: when `p.client.Do(upReq)` returns `doErr != nil` while `r.Context().Err() == nil`, call `p.client.CloseIdleConnections()`, rebuild `upReq` with a fresh `bytes.NewReader(bodyToSend)`, and retry `p.client.Do` once before failing with `502`.
- In-flight stream tracking for zero-drop shutdown (`AC-3`):
  - Track active `ServeHTTP` calls via `inFlight atomic.Int64` + mutex/channel broadcast (`InFlightSteps() int64`, `WaitInFlight(ctx context.Context) bool`) so daemon shutdown/UIPI handoff drains active SSE turns cleanly in `0ms` when idle or up to caller deadline when busy.

### B. `booster/internal/switcher/engine.go` (`AC-1`, `AC-2`)
- Extend `rankCandidates` -> `rankCandidatesWithExtraModels(activeEmail string, activePool string, extraModels ...string)` and `selectAndPrepareCandidate` -> `selectAndPrepareCandidateWithModels(ctx context.Context, activeEmail string, activePool string, extraModels ...string)` (raising candidate preparation fallback cap from `5` to `8` to match 8-hop proxy resilience).
- Add helper `parseFailoverReasonModel(reason string) (baseReason string, modelID string)` and `inferModelPoolFromID(modelID string, fallbackPool string) string`.
- In `handleProxyStepFailover`:
  - Parse `reqModelID` from `reason`; infer `effectivePool` (`PoolModeClaude` if `reqModelID` is Claude/Sonnet/Opus, else `activePool`).
  - When `statusCode == http.StatusNotFound` (`404`) and `reqModelID != ""` and `e.deps.Quotas != nil`: call `e.deps.Quotas.RecordUnsupportedModel(failedNorm, reqModelID)`.
  - Call `e.selectAndPrepareCandidateWithModels(ctx, failedNorm, effectivePool, reqModelID)` so any account lacking `reqModelID` is excluded immediately.

### C. `booster/cmd/as-oauth-booster/{supervise_windows.go,main.go}` (`AC-3`)
- In `supervise_windows.go`:
  - Add constants `defaultWatchdogPollInterval = 350 * time.Millisecond`, `defaultWatchdogDeadConfirms = 1`, `defaultWatchdogMinBackoff = 400 * time.Millisecond`, `defaultWedgedTCPProbeThreshold = 85` (`~30s` total TCP hang tolerance preserved).
  - Update `runWatchdogMode` to use those constants so an unexpected daemon kill/crash is detected via Windows kernel mutex release and respawned in `< 0.8s`.
- In `main.go`:
  - Extract testable `gracefulDrainProxyAndServer(detachTimeout, drainTimeout, httpShutdownTimeout time.Duration, detachProxy func(context.Context), waitInFlight func(context.Context) bool, cancelBackground func(), shutdownHTTP func(context.Context) error)` and invoke it on **all** shutdown branches (`sigCh`, `quitCh`, and `uipiHandoffCh`):
    1. Always detach `SetCloudCodeURL` back to Google upstream first (`detachProxy`) so live `language_server.exe` sends new steps directly to Google during restart/handoff.
    2. Wait for any in-flight `/cloudcode-pa` SSE streams (`ccpaProxy.WaitInFlight`) up to `15s` (returns immediately in `0ms` if none).
    3. Cancel `watchCtx` (releasing long-poll `/api/ui-sync/events` clients) and call `httpSrv.Shutdown(2s)`.

## 3. Verification Plan
- `go test -v -count=1 ./internal/ccpaproxy ./internal/switcher ./internal/watchdog ./cmd/as-oauth-booster` (`RED -> GREEN`).
- Full regression suite + `go vet ./...` + `sdd_helper.py audit` (`6/6 PASS`).
- Zero-drop hot-deploy `AGY-OAuth-Booster.exe` (`-H=windowsgui`, `PE_SUBSYSTEM = 2`) onto `:18990`.
