# Plan: Pending Switch Observability And Queue

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.25.7 standard library + Windows System32 `winsqlite3.dll` (`booster/internal/idlegate/detector_windows.go`) + embedded Vanilla HTML/CSS/JS Control Center (`booster/internal/server/ui/index.html`), zero external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/idlegate/ls_rpc.go`: `NotFullyIdleSummaryRow`, `QueryDetailedLiveTurnsAndStepsFromDirWithSummaryDB`, `computeSubtreeEffectiveTimestamps`, `markTransitiveAncestors`.
  - `booster/internal/idlegate/detector_windows.go`: `QueryNotFullyIdleSummaryRows`, `cStringToString`, `defaultQueryDetailedLiveTurnsAndSteps`.
  - `booster/internal/idlegate/detector.go` & `gate.go`: `State`, `Detector`, `GateStatus`, `Gate`.
  - `booster/internal/switcher/engine.go`: `EngineStatus`, `ManualSwitchOptions`, `MaxBusyActiveTurnHardCap`, `waitLiveRPCTurnBoundary`, `SwitchManualWithOptions`, `Engine.Run`, `logTimeline`.
  - `booster/internal/server/server.go` & `ui/index.html`: `/api/switcher/switch`, `/api/status`, `refreshStatus()`, `switchAccount()`.
- **Shared Utilities:** `utf8.ValidString` / UTF-8 rune truncation, `e.cancelPendingManualWait()`, `e.isEffectiveLiveRPCTurnBusy()`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Preserve 100% of existing public Go signatures (`QueryNotFullyIdleSummaryRows`, `QueryDetailedLiveTurnsFromDir`, `QueryDetailedLiveTurnsFromDirWithSummaryDB`, `QueryDetailedLiveTurnsAndStepsFromDirWithSummaryDB`, `SwitchManual`, `SwitchManualWithOptions`) and all existing unit/integration tests across `idlegate`, `switcher`, and `server`.
  - Default `POST /api/switcher/switch` without `"async_when_busy": true` remains synchronous (with timeout raised from `20m` to `switcher.MaxBusyActiveTurnHardCap` = `2h`) so existing HTTP tests (`TestServer_ManualSwitchCompletesWhenClientDisconnects`, `TestServer_ManualSwitchWaitsOnLiveRPCTurnUnlessForced`) keep 100% parity.
  - Preserve user `switcher_config.json`, `-H=windowsgui` (`PE_SUBSYSTEM == 2`), Session 1 `--watchdog`, system tray icon, and live `Antigravity.exe` / `language_server.exe` sessions (`0` interrupts to running FL Studio / Teamwork conversations).
- **Structural / Language Changes:**
  1. **Active Root Conversation Title Resolution in `idlegate` (`ls_rpc.go`, `detector_windows.go`, `detector.go`, `gate.go` — AC-1):**
     - Add `Title string` to `NotFullyIdleSummaryRow`; update `QueryNotFullyIdleSummaryRows` in `detector_windows.go` to prepare `SELECT conversation_id, parent_conversation_id, nesting_depth, status, last_modified_time, title FROM conversation_summaries WHERE not_fully_idle != 0 AND killed = 0` first (falling back to the 5-column query and minimal query for older test schemas), and raise `cStringToString` buffer cap from `128` to `256` bytes with clean UTF-8 rune boundary trimming so Vietnamese titles never clip mid-character.
     - Add `QueryDetailedLiveTurnsStepsAndTitlesFromDirWithSummaryDB` in `ls_rpc.go` (wrapping `QueryDetailedLiveTurnsAndStepsFromDirWithSummaryDB` around it) that collects up to `6` sorted/deduplicated non-empty titles for active root conversations (`seenRoots` plus root ancestors of `seenSubs`).
     - Add `ActiveTitles []string` (`json:"active_titles,omitempty"`) to `idlegate.State` and `idlegate.GateStatus`, plus `DetailedTurnStepTitleQuerier` / `WithDetailedTurnStepTitleQuerier` in `detector.go` wired by default in `detector_windows.go`.
  2. **Dynamic Pending-Switch Telemetry, Timeline Audit, `2h` Queue Budget & Live Quota Continuity During `WAITING_IDLE` (`switcher/engine.go` — AC-2):**
     - Extend `EngineStatus` with `PendingTargetEmail string` (`json:"pending_target_email,omitempty"`), `PendingMode string` (`json:"pending_mode,omitempty"`), and `WaitingSince time.Time` (`json:"waiting_since,omitempty"`).
     - Add helper `setPendingWaitMetadata(targetEmail, mode string)` / `clearPendingWaitMetadata()` and update `waitLiveRPCTurnBoundary`:
       - Log `WAIT_IDLE_START` on entry, `WAIT_IDLE_CANCEL` on cancellation/supersede, and `WAIT_IDLE_READY` when turn boundary clears.
       - Dynamically update `e.statusMsg` inside the `50ms` ticker loop whenever `cur.ActiveAgentCount` or `cur.ActiveSubagentCount` changes (for both manual and auto/evacuation waits!).
     - Add `CancelPendingManualSwitch() bool` on `*Engine` to let the user cancel a queued manual switch cleanly and restore `StateIdle` (`"Sẵn sàng tự động luân chuyển"`).
     - Add `QueueOrExecuteManualSwitch(ctx context.Context, targetEmail string, opts ManualSwitchOptions, fastGrace time.Duration) (SwitchResult, bool, error)`: validates target up front, executes synchronously when `!opts.Force && !isBusy` or `opts.Force` or `already_active`, and when busy launches a background goroutine with `MaxBusyActiveTurnHardCap` (`2h`) waiting up to `fastGrace` (`120ms`) before returning `(queuedResult, true, nil)`.
     - Update `Engine.Run`: when `curEngineState == StateSwitching`, `continue` immediately; when `curEngineState == StateWaitingIdle`, keep `ensureOnboardingForActiveEmail`, `updateActiveQuotaSummaryIfManaged`, and the non-blocking 8s/25s active-account `RefreshQuotas` poll running while returning early before `ReconcilePinnedAccount`, evacuations, and `TriggerAutoSwitch`.
  3. **Non-Blocking Queued Switch API, Cancel Endpoint & Control Center Pending-Switch Controls (`server/server.go`, `server/ui/index.html` — AC-3):**
     - In `server.go`: extend `POST /api/switcher/switch` request body with `AsyncWhenBusy bool` (`json:"async_when_busy"`), use `switcher.MaxBusyActiveTurnHardCap` (`2h`) timeout, return `{"queued": true, "to_email": res.ToEmail, "mode": "manual", "reason": res.Reason, "status_message": st.StatusMessage}` when `QueueOrExecuteManualSwitch` queues in background, and add `POST /api/switcher/cancel-wait` invoking `CancelPendingManualSwitch()`.
     - In `ui/index.html`:
       - Send `async_when_busy: true` from `switchAccount(email, btnEl)` so `#accountsTbody` never freezes during `WAITING_IDLE`; toast immediately when queued and toast automatically when `sw.last_switched_at` advances after a queued switch!
       - Display `g.active_titles` in `#idleGateReasonText` tooltip and pending-wait tooltip.
       - Render inline `#pendingSwitchActions` (`⚡ Đổi ngay` with explicit `confirm()` warning + `✕ Hủy chờ`) in the Active Account card and matching `⏳ Chờ phiên rảnh` badge + `⚡ Đổi ngay` / `✕ Hủy` buttons on the queued target row in `#accountsTbody`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - `POST /api/switcher/switch` UI table freeze while busy: up to `20m` frozen DOM -> `<150ms` non-blocking queue handoff (`0ms` table freeze).
  - Queued manual switch survival during multi-agent runs: drops silently at `20m` -> survives up to `2h` (`MaxBusyActiveTurnHardCap`) with dynamic live agent/subagent counter updates, timeline logging, and 1-click Cancel / Force-Switch controls.
  - Active-account quota freshness while `WAITING_IDLE`: frozen for entire wait -> refreshed every `8s` while agents burn tokens.
- **Rollback Plan:** Restore `AGY-OAuth-Booster.old.exe` and revert `056` hunks if any test or live verification fails.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -ldflags="-s -w -H=windowsgui" -o ..\AGY-OAuth-Booster.exe .\cmd\as-oauth-booster`
- **Test:** `go test -count=1 ./internal/idlegate ./internal/switcher ./internal/server`
- **Lint:** `go vet ./...`

## Risks & Mitigations
- **Risk:** Restarting `AGY-OAuth-Booster.exe` during hot-deploy drops the in-memory `05:12:55` queued manual switch.
  - **Mitigation:** Immediately after hot-deploying the new daemon, inspect `/api/status`; if `active_email` has not yet switched to the user's queued target, re-submit `POST /api/switcher/switch` with `{"email": "<target>", "async_when_busy": true}` so the queued switch is seamlessly preserved under the new `2h` non-blocking engine.
- **Risk:** Accidental force-switch interrupting running conversations.
  - **Mitigation:** `⚡ Đổi ngay` during `WAITING_IDLE` always prompts a clear native `confirm()` naming the active Agent/Subagent count and active chat titles before sending `force: true`.
