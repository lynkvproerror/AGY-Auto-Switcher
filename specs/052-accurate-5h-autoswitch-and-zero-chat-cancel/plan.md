# Plan: Accurate 5H Autoswitch And Zero Chat Cancel

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.25.7 standard library + embedded JavaScript in `booster/internal/uisync/observer.go` (zero external dependencies).
- **Existing Modules / Schemas:**
  - `booster/internal/idlegate/ls_rpc.go`: `QueryUserStatusSummaryRPC`, `ParseTrajectoryTimestamp`, `QueryActiveAgentCountsRPC`.
  - `booster/internal/idlegate/detector_windows.go`: `defaultQueryDetailedLiveTurns`.
  - `booster/internal/switcher/quota.go`: `QuotaStore.UpdateFromLiveSummaryWithFallbackTier`.
  - `booster/internal/switcher/engine.go`: `ComputePoolWindowThresholds`, `EvaluateAutoSwitchTriggerWithContext`, `ShouldDeferProactiveAutoSwitchWhileBusy`, `SwitchManual`, `EvacuateIfActiveDisabled`, `EvacuateIfActiveTierDisabled`, `EvacuateIfActiveDowngraded`, `PromoteToUltraIfPreferred`, `Engine.Run`.
  - `booster/internal/uisync/observer.go` & `booster/internal/server/server.go`: `ObserverVersion`, `RenderMainWorldObserverJS`, `POST /api/switcher/switch`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Keep all existing public function signatures (`QueryActiveAgentCountsRPC`, `ComputePoolWindowThresholds`, `EvaluateAutoSwitchTrigger*`, `ShouldDeferProactiveAutoSwitchWhileBusy`, `TriggerAutoSwitch`, `SwitchManual`) backward-compatible with all 14 packages' existing tests.
  - Strictly preserve `switcher_config.json` user preferences (including `"auto_resume_stalled": false`).
  - Keep legacy unified `LastMileDrain` behavior intact when `cfg.WeeklyQuotaThreshold == 0` (single unified slider), while never undercutting an explicitly separated 5-hour threshold (`cfg.WeeklyQuotaThreshold > 0`) or letting `<6h` Weekly Reset contaminate the 5-hour threshold.
- **Structural / Language Changes:**
  1. **Window-Classified Live `GetUserStatus` Parsing & Real-Time `QuotaStore` Clamping (`ls_rpc.go`, `quota.go`, `engine.go` — AC-1):**
     - Add `ClassifyQuotaResetWindow(resetTime string, now time.Time) string` (`"5h"` when `0 < rem <= 5h15m`, `"weekly"` when `rem > 5h15m`, `"expired"` when `rem <= 0`, `""` when absent/invalid).
     - Populate `GeminiFiveHourMinFraction` / `HasGeminiFiveHourQuota`, `GeminiWeeklyMinFraction` / `HasGeminiWeeklyQuota`, `ClaudeFiveHourMinFraction` / `HasClaudeFiveHourQuota`, `ClaudeWeeklyMinFraction` / `HasClaudeWeeklyQuota`, and `ActiveModelResetTime` in `QueryUserStatusSummaryRPC` (ignoring `"expired"` windows so freshly reset 100% buckets are never clamped to stale 0%).
     - In `UpdateFromLiveSummaryWithFallbackTier`, clamp hydrated `!cur.FromLiveSummaryOnly` `FiveHourFraction` / `WeeklyFraction` / `ClaudeFiveHourFraction` / `ClaudeWeeklyFraction` downward whenever live window-classified fractions report fresher lower values.
     - In `EvaluateAutoSwitchTriggerWithContext`, feed live window-classified 5h & Weekly minimums directly into `effFh` and `effWk` (falling back to legacy `sumFrac` heuristic only for synthetic `UserQuotaCreditsSummary` structs without window classification).
     - In `ComputePoolWindowThresholds`, separate `isPoolInFiveHourLastMileAt` (checking ONLY `0 < remFh <= 45m` with plentiful Weekly, never `remWk <= 6h`), and when `cfg.WeeklyQuotaThreshold > 0` (explicitly decoupled Weekly vs 5h sliders), clamp `drainFloor >= fhBase` so 5h Last-Mile Drain never overrides the user's explicit 5h threshold below setup.
  2. **Live-RPC Deep-Thinking Protection & Zero Mid-Turn `CancelAllActive` Deferral (`detector_windows.go`, `ls_rpc.go`, `engine.go`, `server.go` — AC-2, AC-3, AC-4):**
     - Define `LiveRPCTurnFreshWindow = 30 * time.Minute` in `idlegate` and use it in `defaultQueryDetailedLiveTurns` for live `QueryActiveAgentCountsRPC` hubs (keeping `90s` `turnFreshWindow` strictly for `defaultQueryRunningTurns` SQLite fallback), preventing >90s deep-thinking steps from dropping `ActiveAgentCount`/`ActiveSubagentCount` to `0`.
     - Remove mid-turn percentage preemption (`BusyNearZeroEmergencyFloor`) from `ShouldDeferProactiveAutoSwitchWhileBusy`: because `language_server.exe` `v2.40.1` invokes `onAuthSessionReplaced -> CascadeManager.CancelAllActive()` on every cross-account `HotSwapLS`, `ShouldDeferProactiveAutoSwitchWhileBusy` must defer at ALL quota percentages while `agentBusy && !quotaStalled && busyDeferElapsed < MaxBusyProactiveDeferral`.
     - In `Engine.Run`:
       - Compute `gateBusy` across `agentBusy || len(activeRanPIDs) > 0 || (gst.Enabled && (gst.Busy || gst.GateLocked) && !gst.QuotaStalled)` so active tools and 6s inter-step / subagent-to-parent handoff windows are 100% protected.
       - Update `statusMsg` (while keeping `state == StateIdle` so `Engine.Run` never self-blocks!) whenever a threshold switch is deferred behind `gateBusy`, and clear the deferred status cleanly once idle or no longer triggered.
       - Track `wasBusy` in `Engine.Run` and run an immediate bounded `RefreshQuotas` on the active account on `wasBusy && !gateBusy` transitions (`>= 1.5s` since last poll) before evaluating triggers so `<10%` post-turn quota is caught in `<1s` instead of waiting 25s.
     - Add `waitLiveRPCTurnBoundary` (with superseding manual-wait cancellation) to `SwitchManual` (plus `SwitchManualWithOptions` supporting `force: true` on `POST /api/switcher/switch` with a `20m` detached server timeout) and to `EvacuateIfActiveDisabled`, `EvacuateIfActiveTierDisabled`, `EvacuateIfActiveDowngraded`, and `PromoteToUltraIfPreferred` so live RPC `CASCADE_RUN_STATUS_RUNNING` chats are never killed mid-turn by manual clicks or tier/account evacuations.
  3. **gRPC-Web Framed Response Hardening in Loopback Observer (`observer.go` — AC-5):**
     - Bump `ObserverVersion = 5`: in `hk.onFetch`, skip `res.clone().json()` when `content-type` is framed (`grpc-web` or `connect+`, letting `hk.onJsonParse` sanitize `application/grpc-web+json` / `application/connect+json` payloads cleanly after envelope unframing), and add 5-byte gRPC-Web binary frame (`0x00` message frame + `0x80` trailer frame) `stripAuthProto` sanitization for `application/grpc-web+proto`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - Deep-thinking live RPC turn visibility: `90s` premature drop -> `30m` continuous active protection (`0` mid-turn `CancelAllActive()` aborts).
  - Post-turn idle 5h `<10%` detection latency: up to `25s` (or missed indefinitely when `Weekly ~ 10%`) -> `< 1.5s` deterministic switch at turn boundary.
- **Rollback Plan:** Restore `AGY-OAuth-Booster.old.exe` and revert working tree hunks if any regression appears in `go test ./...`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -ldflags="-s -w -H=windowsgui" -o ..\AGY-OAuth-Booster.exe .\cmd\as-oauth-booster`
- **Test:** `go test -count=1 -p 3 ./...`
- **Lint:** `go vet ./...`

## Risks & Mitigations
- **Risk:** `Engine.Run` skips ticks when `e.state == StateWaitingIdle`.
  - **Mitigation:** Main-loop proactive busy deferral updates `e.statusMsg` while keeping `e.state == StateIdle`; only dedicated goroutines waiting inside `waitLiveRPCTurnBoundary` / `waitAutoIdleIfBusy` set `StateWaitingIdle` (and always restore `StateIdle` on exit/cancel).
- **Risk:** Stale expired `resetTime` in `GetUserStatus` clamping a newly reset 100% bucket to 0%.
  - **Mitigation:** `ClassifyQuotaResetWindow` returns `"expired"` whenever `resetTime <= now`, ignoring expired fractions completely.
