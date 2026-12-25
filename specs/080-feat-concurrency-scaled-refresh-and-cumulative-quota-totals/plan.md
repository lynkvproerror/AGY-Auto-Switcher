# Implementation Plan: Concurrency-Scaled Quota Refresh, Multi-Agent Auto-Pool Timing & Cumulative Quota Totals (`080`)

## 1. Architecture & Reuse Survey
- **`booster/internal/switcher/concurrency_cadence.go` (new focused module in `switcher`):**
  - Define `ConcurrencyRefreshCadence` (`Load int`, `ActivePollInterval`, `StartStepMinInterval`, `DoneStepMinInterval`, `TrailingSettlementDelay`, `SettlementMaxWait`, `ProxySwitchCooldown time.Duration`) and `ComputeConcurrencyRefreshCadence(activeAgents, activeSubagents int, inFlightSteps int64) ConcurrencyRefreshCadence`.
  - Add `Engine.currentConcurrencyLoad()` reading `IdleGate.Status()` (`ActiveAgentCount`, `ActiveSubagentCount`, `ActiveTurnCount`) + `cloudCodeProxy.InFlightSteps()`.
  - Add `Engine.resolveRuntimeEffectivePool(cfg Config, activeModelPool string) string`: delegates to `ResolveEffectivePool(cfg.QuotaPoolMode, activeModelPool)`, and when `normalizePoolMode(cfg.QuotaPoolMode) == PoolModeAuto`, checks `RecentPoolActivity(poolActivityWindow)`:
    - `gemRecent && claudeRecent` -> `PoolModeBoth` (eliminating Gemini/Claude multi-agent ping-pong!).
    - `claudeRecent && !gemRecent` -> `PoolModeClaude`.
    - `gemRecent && !claudeRecent` -> `PoolModeGemini`.
- **`booster/internal/switcher/engine.go` & `booster/internal/switcher/split_pool.go`:**
  - Update `handleProxyGenerationStep` to compute live `cadence := e.currentRefreshCadence()` instead of hardcoded `800ms` / `1650ms` / `2500ms`, and wake `WatchLoop` on step completion.
  - Update `scheduleTrailingPostStepQuotaRefresh` with `settlementFirstPendingAt map[string]time.Time`: if continuous `done` events arrive faster than `TrailingSettlementDelay` for longer than `SettlementMaxWait`, fire an immediate refresh instead of starving settlement indefinitely.
  - Update `Engine.Run` (`WatchLoop`):
    - Use a fast `500ms` base ticker when busy / `1500ms` when idle (plus immediate wake via `quotaNotifyCh`), `cadence.ActivePollInterval` instead of fixed `2500ms`, and `cadence.ProxySwitchCooldown` instead of fixed `3000ms` when `canUsePerStepProxy(ctx)` is active.
    - When `cfg.QuotaPoolMode == PoolModeSplit` and `claudeRecent` is true, also poll the parallel `claudeTarget` account at `cadence.ActivePollInterval` when distinct from `sum.Email`.
    - Use `e.resolveRuntimeEffectivePool(cfg, sum.ActiveModelPool)` for `WatchLoop` trigger evaluation and `rankCandidatesWithConfig` so concurrent Gemini + Claude agents in `auto` mode never ping-pong onto an account exhausted on one of the two active pools.
  - Update `validateProxyTargetBeforeGeneration` & `handleProxyStepFailover`:
    - When `cfg.AutoSwitchEnabled` is true and concurrent load `>= 2` (`e.currentConcurrencyLoad() >= 2` or `p.InFlightSteps() >= 2`), if the target account's active pool window for `modelID` is already at or below configured threshold (`wk <= wkThr || fh <= fhThr`) AND at least one eligible backup candidate exists above threshold, return `pre_gen_gemini_burst_threshold` / `pre_gen_claude_burst_threshold` so concurrent sibling subagent steps pre-rotate immediately instead of piling onto a sub-threshold account while `WatchLoop` is mid-poll.
    - Ensure `handleProxyStepFailover` skips `recordProxyStepFailure` quota-zeroing when `baseReason` has `_threshold` suffix (matching `split_pool.go`'s `split_*_threshold` rule).
- **`booster/internal/ccpaproxy/proxy.go`:**
  - Increase `MaxFailoverAttempts` from `12` to `24` so large 20–50 account pools with clusters of drained accounts never exhaust retry attempts before reaching healthy backups.
- **`booster/internal/switcher/pool_totals.go` & `booster/internal/server/ui/index.html`:**
  - Extend `PoolWindowTotals` with `WeeklyTotalPct`, `WeeklyMaxPct`, `FiveHourTotalPct`, `FiveHourMaxPct` (`round1(wk * 100)`, `float64(t.Accounts * 100)`, `round1(fh * 100)`, `float64(t.FiveHourAccounts * 100)`), keeping `WeeklyPct` / `FiveHourPct` averages intact.
  - Update `#poolTotalsBar` rendering & tooltip in `booster/internal/server/ui/index.html` (preserving clean loading-empty-error empty rendering when `accounts == 0`):
    - Render cumulative total `%` prominently for both Weekly and Hourly (5h), e.g.:
      `Tuần <b>4608.0%</b><span style="color:#64748b;">/4800% (TB 96.0% · 48 tk)</span> · Giờ (5h) <b>1330.0%</b><span style="color:#64748b;">/2000% (TB 66.5% · 20 tk)</span>`
    - Verify live DOM via HTTP + headless Chromium CDP DOM inspection after daemon hot-swap.

## 2. Verification Strategy
- Unit & integration TDD tests in `booster/internal/switcher/concurrency_and_totals_test.go`, `booster/internal/ccpaproxy/proxy_test.go`, and `booster/internal/server/server_test.go`.
- Full package regression run (`go test ./...`) + live `AGY-OAuth-Booster.exe` hot-swap + live `/api/status` & Chromium CDP DOM verification of `#poolTotalsBar` (loading-empty-error states and live 48-account cumulative `%` values).
