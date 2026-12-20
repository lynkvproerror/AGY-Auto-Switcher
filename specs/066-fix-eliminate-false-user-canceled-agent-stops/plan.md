# Plan: Fix Eliminate False User Canceled Agent Stops

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.24 standard library (`context`, `net/http`, `sync`, `sync/atomic`, `time`), zero new external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/idlegate/ls_rpc.go` (`QueryDetailedLiveTurnsStepsAndTitlesFromDirWithSummaryDB`, `QueryNotFullyIdleSummaryRows`, `InspectBrainMidTurnTurns`, `inspectTranscriptTail`)
  - `booster/internal/idlegate/detector.go` & `detector_windows.go` (`Detector.Probe`, `defaultQueryMidTurnTurns`, `TurnSourceSQLiteFallback`, `TurnSourceTranscriptMidTurn`)
  - `booster/internal/switcher/engine.go` (`Engine.isBusyForWinCredCommit`, `Engine.CommitDeferredWinCredIfSafe`, `Engine.ReconcilePinnedAccount`, `Engine.EnsureCloudCodeProxyBound`, `Engine.RebindCloudCodeProxyWhenStepIdle`, `Engine.executePerStepProxySwitchLocked`, `Engine.handleProxyStepFailover`, `Engine.MaintainWinCredSessionLease`)
  - `booster/internal/ccpaproxy/proxy.go` (`Proxy.InFlightSteps`, `Proxy.OnStepIdle`)
- **Shared Utilities:** `isQuotaOrCreditsExhaustionLine`, `IsSubagentTrajectory`, `ParseLiveDaemonHubs`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - All HTTP API contracts (`/api/status`, `/api/switcher/*`, `/api/ui-sync/*`).
  - `InspectConversationInterruptReason` / `InspectHotSwapDropReason` semantics (`bare USER_INPUT -> ""`).
  - `EffectiveBusyStallElapsed` and `premature_autoswitch_test` (`ActiveRanCount=1, ActiveTurnCount=0` does not deadlock legacy `HotSwapLS`).
  - `TestMaintainWinCredSessionLease` and `TestProxyDriftLock` contracts (busy `CheckHubsAuthValid` when `InFlightSteps == 0` still invokes same-account `healBusyWinCredPlaceholderLease` + `RebindCloudCodeProxyWhenStepIdle` and returns `committed = false`).
- **Structural / Language Changes:**
  1. **`booster/internal/idlegate/ls_rpc.go`, `detector.go`, `detector_windows.go`:**
     - Add `DefaultMidTurnTranscriptWindow = 45 * time.Second` and wire `defaultQueryMidTurnTurns` to `45s` (up from `20s`, covering `22s+` deep-thinking pauses on `500k`-token contexts).
     - In `inspectTranscriptTail`: treat trailing `step.Source == "MODEL" && step.Type == "GENERIC"` (both `DONE` and non-quota `ERROR` tool results) and trailing `step.Type == "USER_INPUT"` as `midTurn = true` unless `isQuotaOrCreditsExhaustionLine` matches.
     - In `QueryDetailedLiveTurnsStepsAndTitlesFromDirWithSummaryDB`: count `failedHubs` when `queryActiveHubConversationsRPCAt` errors out. When `anySucceeded && failedHubs > 0`, recover active `NotFullyIdle` conversations belonging to timed-out hubs from `nfiRows` (`!row.LastModifiedTime.Before(rpcFreshSince)` and absent from `allLiveTrajs`), or fall back to `sqliteFallback` if `len(seenRoots)+len(seenSubs) == 0 && len(nfiRows) == 0 && sqliteFallback != nil`.
     - In `Detector.Probe`: when `state.TurnSource == TurnSourceSQLiteFallback` and `d.midTurnCheck != nil`, also evaluate `midTurnCheck(now)` so confirmed mid-turn transcripts promote `TurnSource` to `TurnSourceTranscriptMidTurn` (and merge max turn count).
  2. **`booster/internal/switcher/engine.go`:**
     - Introduce `isBusyForDestructiveSessionMutation()` used by `isBusyForWinCredCommit()` and `ReconcilePinnedAccount()`: returns `true` whenever `cloudCodeProxy != nil && cloudCodeProxy.InFlightSteps() > 0`, OR `gst.Enabled && !e.isEffectiveQuotaStalled(gst) && (gst.ActiveAgentCount > 0 || gst.ActiveSubagentCount > 0 || gst.ActiveTurnCount > 0)` across `TurnSourceLanguageServerRPC`, `TurnSourceTranscriptMidTurn`, **and `TurnSourceSQLiteFallback`**.
     - In `CommitDeferredWinCredIfSafe`:
       - Skip probing `CheckHubsAuthValid` while `p != nil && p.InFlightSteps() > 0` (preventing periodic `GetAuthStatus -> UpdateEndpointURL()` resets mid-SSE-stream).
       - Never set `authBroken = true` when `e.canUsePerStepProxy(ctx)` is `true`! While `canUsePerStepProxy` is active and `busy == true`, `CommitDeferredWinCredIfSafe` MUST ALWAYS return `false` (`0` cross-account `WriteCredentials`, `0` `HotSwapLS`, `0` `CancelAllActive`).
     - In `bindCloudCodeProxyInternal` (`EnsureCloudCodeProxyBound`, `force == false`): if `p != nil && p.InFlightSteps() > 0` and `len(boundHubs) > 0`, queue `e.pendingStepIdleRebind.Store(true)` and return `true` instead of calling `bindFn` (`SetCloudCodeURLRPC` -> `advanceAuthEpoch`) mid-stream.
     - Replace `ForceRebindCloudCodeProxy` with `RebindCloudCodeProxyWhenStepIdle` in `executePerStepProxySwitchLocked` (both main body and post-`RefreshHubModels` goroutine), `handleProxyStepFailover`, `healBusyWinCredPlaceholderLease`, and `MaintainWinCredSessionLease`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:** Baseline exhibits sporadic mid-turn `DEFERRED_WINCRED_COMMIT -> HotSwapLS -> CancelAllActive() -> EXECUTOR_TERMINATION_REASON_USER_CANCELED` (`21:34:26` incident at `+22.0s` inter-step gap) and `SetCloudCodeURLRPC` calls every `3s` during `InFlightSteps > 0`. Target achieves `0` cross-account `HotSwapLS` calls and `0` mid-stream `SetCloudCodeURLRPC` epoch advances while any turn or stream is active.
- **Rollback Plan:** Revert the isolated diff in `engine.go`, `ls_rpc.go`, `detector.go`, and `detector_windows.go` and rebuild `AGY-OAuth-Booster.exe`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -C booster ./cmd/as-oauth-booster`
- **Test:** `go test -C booster -count=1 ./...`
- **Lint:** `go vet -C booster ./...`

## Risks & Mitigations
- **Risk:** Hot-deploying `AGY-OAuth-Booster.exe` while conversations are open could detach the proxy if `--quit` were used (`DetachCloudCodeProxy`).
- **Mitigation:** Swap `AGY-OAuth-Booster.exe` via atomic rename (`AGY-OAuth-Booster.prev.exe`) while no SSE step is in flight and let `--watchdog` seamlessly respawn the daemon on `:18990` in `<400ms` without calling `DetachCloudCodeProxy` or touching `Antigravity.exe` / `language_server.exe`.
