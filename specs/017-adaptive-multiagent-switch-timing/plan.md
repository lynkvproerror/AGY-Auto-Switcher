# Implementation Plan: Concurrency-Aware Agent & Subagent Tracking and Adaptive Switch Timing

## 1. Architecture & Reusable Assets
- **`booster/internal/idlegate/ls_rpc.go`:** Add `QueryActiveAgentCountsRPC(ctx, baseURL, csrfToken, freshSince) (rootIDs []string, subagentIDs []string, err error)` using `IsSubagentTrajectory(id, traj)` on `QueryCascadeTrajectoriesDetailedRPC`. Keep `QueryCascadeTrajectoriesRPC` returning root IDs for backward compatibility while `defaultQueryLiveTurns` uses `QueryActiveAgentCountsRPC`.
- **`booster/internal/idlegate/detector.go`, `detector_windows.go`, `gate.go`:**
  - Add `ActiveAgentCount int` and `ActiveSubagentCount int` to `State` and `GateStatus` (with `WithDetailedTurnQuerier` option for unit testing).
  - Ensure `ActiveTurnCount = ActiveAgentCount + ActiveSubagentCount` so running subagents always hold `Gate` busy even if their parent root trajectory is waiting!
  - Include clear Vietnamese reason text (`"Đang chạy X Agent, Y Subagent..."`) when subagents are active.
- **`booster/internal/switcher/engine.go`:**
  - Add pure helper `ComputeAdaptiveSwitchPlan(cfg Config, activeAgents, activeSubagents int, frac float64) AdaptiveSwitchPlan` computing `EffectiveThreshold`, `MaxIdleWait`, and `SubagentSettleBudget`.
  - Update `EvaluateAutoSwitchTriggerWithCounts` (called by `Engine.Run` with live `GateStatus` counts) to apply `EffectiveThreshold`.
  - Upgrade `TriggerAutoSwitch` and `waitOptimalSwitchBoundary` to wait for `ActiveSubagentCount == 0 && ActiveRanCount == 0` before recycling `language_server`.
- **`booster/internal/server/ui/index.html`:** Display live `Agent / Subagent` counts cleanly on the `Idle-Gate` status line.
- **`booster/internal/guiwatch/continuity.go`:** Set `SettleDelay = 2600ms` (allowing native `[Notice]` task-restart wakeups at `~2.1s` to settle first) and verify `hasThreadAdvancedSinceSend` before retrying on transient first-attempt RPC errors so zero duplicate continuation prompts are dispatched.

## 2. File Touch List (`<= 5` production files)
1. `booster/internal/idlegate/ls_rpc.go`
2. `booster/internal/idlegate/detector.go` (+ `detector_windows.go` / `gate.go`)
3. `booster/internal/switcher/engine.go`
4. `booster/internal/server/ui/index.html`
5. Tests: `booster/internal/idlegate/ls_rpc_test.go`, `booster/internal/switcher/switcher_test.go`

## 3. Verification
- TDD RED -> GREEN across `idlegate` and `switcher`, full 7/7 `go test -count=1 ./...`, live `AGY-OAuth-Booster.exe` hot-swap, `sdd_helper.py audit` (`6/6`), git push, and continued live daemon monitoring!
