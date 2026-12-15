# Plan: Eliminate Notfullyidle And Toctou Switch Cancel

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.25.7 standard library + Windows System32 `winsqlite3.dll` (`detector_windows.go`) + embedded preload/main-world JavaScript (`uisync/observer.go`), zero external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/idlegate/ls_rpc.go`: `isActiveRunningCascadeStatus`, `QueryCascadeTrajectoriesDetailedRPC`, `QueryActiveAgentCountsRPC`, `QueryDetailedLiveTurnsFromDir`.
  - `booster/internal/idlegate/detector_windows.go`: `defaultQueryDetailedLiveTurns`, `QueryActiveRunningTurns`, `defaultConversationDBPath`, `winsqlite3`.
  - `booster/internal/switcher/engine.go`: `isLiveRPCTurnBusy`, `waitLiveRPCTurnBoundary`, `SwitchManualWithOptions`, `TriggerAutoSwitch`, `executePreparedSwitchLocked`, `ReconcilePinnedAccount`, `Engine.Run`.
  - `booster/internal/uisync/observer.go`: `ObserverVersion`, `RenderMainWorldObserverJS`.
- **Shared Utilities:** `ParseTrajectoryTimestamp`, `IsSubagentTrajectory`, `postConnectRPC`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Preserve 100% of existing public function signatures (`QueryActiveAgentCountsRPC`, `QueryDetailedLiveTurnsFromDir`, `QueryActiveRunningTurns`, `TriggerAutoSwitch`, `SwitchManual`, `SwitchManualWithOptions`) and all 14 packages' existing tests (`TestInstantAutoSwitch_HotSwapsWithoutWaitingBehindFL64`, `TestQueryConversationDB_IgnoresNotFullyIdleZeroAndWaiting`, `TestQueryDetailedLiveTurnsFromDir_*`).
  - Keep `switcher_config.json` user settings untouched (`"auto_resume_stalled": false`, `"quota_threshold": 0.1`, `"weekly_quota_threshold": 0.01`).
  - Never restart or close `Antigravity.exe` or `language_server.exe`; keep daemon, `--watchdog`, and Windows 11 system tray alive in Session 1.
- **Structural / Language Changes:**
  1. **Full 5-Flag `CancelAllActive` Coverage in `idlegate` (`ls_rpc.go`, `detector_windows.go`, `detector_other.go` — AC-1):**
     - Update `isActiveRunningCascadeStatus` to recognize `CASCADE_RUN_STATUS_BUSY` (`_BUSY`) and `CASCADE_RUN_STATUS_CANCELING` (`_CANCELING`) alongside `CASCADE_RUN_STATUS_RUNNING` (`_RUNNING`), and treat zero timestamps (`Year <= 1`, e.g. `0001-01-01`) on active running rows as fresh rather than ancient.
     - Add `Killed bool` and `NotFullyIdle bool` to `cascadeTrajectorySummary` / `TrajectoryInfo`, and add best-effort `QueryBackgroundTaskConversationIDsRPC` calling `/exa.language_server_pb.LanguageServerService/ListBackgroundTasks` (covering `CL = HasRunningTasks` in `CancelAllActive.func1` without failing if a mock or older server returns 404).
     - Add `NotFullyIdleSummaryRow` + `QueryNotFullyIdleSummaryRows(dbPath)` in `detector_windows.go` (`SELECT conversation_id, parent_conversation_id, nesting_depth, status, last_modified_time FROM conversation_summaries WHERE not_fully_idle != 0 AND killed = 0`) and wire `QueryDetailedLiveTurnsAndStepsFromDirWithSummaryDB` into `defaultQueryDetailedLiveTurns`: cross-reference `not_fully_idle != 0` rows against live `GetAllCascadeTrajectories` (`!traj.Killed`) using transitive subtree-effective timestamps (`computeSubtreeEffectiveTimestamps` across multi-level `ParentConversationID`/`RootConversationID` chains and recent `ListBackgroundTasks` observations) so >30m long-waiting parent/root agents, subagent-to-parent `send_message` queued handoffs (`BL`), >30m background-task completion wakeups, and post-wakeup first LLM thinking steps keep `ActiveAgentCount` / `ActiveSubagentCount > 0` with zero inter-turn gaps.
     - Add `IsLanguageServerProcessAlive(pid)` (`QueryFullProcessImageNameW` verifying `language_server*` executable basename) across all production `ParseLiveDaemonHubs` call sites (`detector_windows.go`, `ls_rpc.go`, `context_tokens.go`, `continuity.go`, `wincred_windows.go`) so recycled Windows PIDs in stale `daemon/hub_*.json` files never cause `DefaultTryHotSwapLanguageServer` to fail and fall back to `KILL_LS`.
     - Track `QuotaStalledAt` (`InspectBrainTurnActivityDetailed`) and clear pre-switch transcript 429 stalls via `Gate.MarkQuotaStallHandled` + `Engine.isEffectiveQuotaStalled` so untouched pre-switch stalled transcripts (`auto_resume_stalled = false`) never suppress `ReleaseDebounce` or chain bogus 12s post-switch auto-switches.
     - Raise per-hub RPC probe timeout in `QueryDetailedLiveTurnsAndStepsFromDirWithSummaryDB` from `1200ms` to `2500ms` so heavy CPU builds never spuriously drop live RPC telemetry.
  2. **Zero-TOCTOU Pre-Write Turn Barrier & `ReconcilePinnedAccount` Guard (`switcher/engine.go` — AC-2):**
     - Expand `isLiveRPCTurnBusy` and `EffectiveBusyStallElapsed` to cover both `TurnSourceLanguageServerRPC` and `TurnSourceTranscriptMidTurn`, surface `ActiveStepCount` into busy activity signatures and `waitLiveRPCTurnBoundary` stall deadlines, and bow out queued `TriggerAutoSwitch` calls when a concurrent switch (`switchSeq`) completes first.
     - In `TriggerAutoSwitch`, call `waitLiveRPCTurnBoundary(ctx, reason, false)` up front when `e.deps.HotSwapLS != nil`.
     - Pass `force bool` into `executePreparedSwitchLocked` (`true` only for explicit `ManualSwitchOptions{Force: true}`); right before `syncOnboardingState` / `WriteCredentials` / `HotSwapLS` (after `prepareCredential` / `selectAndPrepareCandidate` OAuth HTTPS refreshes!) and before any fallback `PreSwapLogoutLS` / `RecycleLS`, run `waitLiveRPCTurnBoundary` whenever `isEffectiveLiveRPCTurnBusy` is true so a turn that started during OAuth refresh or slow RPCs is never killed mid-flight (and superseding manual switches still cancel cleanly without deadlocking `switchMu`).
     - In `Engine.Run`, re-evaluate `IdleGate` immediately after synchronous `RefreshQuotas` calls before checking `gateBusy` / spawning `TriggerAutoSwitch`.
     - In `ReconcilePinnedAccount`, serialize under `e.switchMu.TryLock()`, defer RAM drift healing whenever `isEffectiveLiveRPCTurnBusy` is true, and allow a full `12s` timeout for post-`PreSwapLogoutLS` `HotSwapLS`.
  3. **`ObserverVersion = 6` Proto3 Auth Shape Hardening & Live Switch Verification (`uisync/observer.go` — AC-3):**
     - Bump `ObserverVersion = 6` and expand `isAuthGenShape` to recognize `unified`, `isGcpTos` / `is_gcp_tos`, `hasUncommittedCandidate` / `has_uncommitted_candidate`, and `authMode` / `auth_mode` when proto3 JSON omits false booleans.
     - Rebuild `-H=windowsgui` `AGY-OAuth-Booster.exe`, hot-reload into Session 1, verify `ObserverVersion = 6` + `idle_gate` counts (`active_agent_count >= 1`, `active_subagent_count >= 2`), and issue a real live account switch via `POST /api/switcher/switch` verifying live `WAITING_IDLE` protection with zero canceled trajectories.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - Parent / subagent handoff & background-task / waiting-step visibility: `0` (blind during `IDLE + not_fully_idle=1`) -> `100%` continuous coverage across all 5 `CancelAllActive.func1` flags.
  - Post-OAuth-refresh & `ReconcilePinnedAccount` mid-turn switch TOCTOU window: up to `8s–17s` unprotected -> `0ms` atomic pre-write turn check.
- **Rollback Plan:** Restore `AGY-OAuth-Booster.old.exe` and revert working tree hunks if any regression surfaces in `go test ./...`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -ldflags="-s -w -H=windowsgui" -o ..\AGY-OAuth-Booster.exe .\cmd\as-oauth-booster`
- **Test:** `go test -count=1 -p 3 ./...`
- **Lint:** `go vet ./...`

## Risks & Mitigations
- **Risk:** Deadlock on `switchMu` if a manual switch blocks in post-`prepareCredential` `waitLiveRPCTurnBoundary` and a newer manual switch arrives.
  - **Mitigation:** `waitLiveRPCTurnBoundary(..., supersedeManual=true)` cancels the previous `manualWaitCancel` before acquiring `switchMu`, causing the older holder inside `executePreparedSwitchLocked` to abort immediately and release `switchMu` before writing any credentials.
- **Risk:** Stale orphaned `not_fully_idle = 1` row in `conversation_summaries.db` from an old crashed session blocking switches forever.
  - **Mitigation:** Require the conversation ID to exist in live `GetAllCascadeTrajectories` (`!traj.Killed`) and satisfy `LiveRPCTurnFreshWindow` (`30m`) or have an active descendant in `seenSubs`.
