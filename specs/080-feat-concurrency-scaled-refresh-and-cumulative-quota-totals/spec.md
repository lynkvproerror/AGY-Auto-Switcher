# Feature Specification: Concurrency-Scaled Quota Refresh, Multi-Agent Auto-Pool Timing & Cumulative Quota Totals (`080`)

- **Status:** `completed`

## 1. Overview (What & Why)
- **What:**
  1. **Concurrency-scaled quota refresh & switch timing (`internal/switcher` + `internal/ccpaproxy`):** Scale active-account (and parallel split-Claude-slot) Cloud Code quota polling, post-step leading/trailing settlement refresh intervals, and `WatchLoop` switch cooldown inversely with real concurrent load (`max(activeAgents + activeSubagents, inFlightProxySteps)`). Eliminate trailing settlement starvation during continuous subagent bursts, escalate `QuotaPoolMode == "auto"` to `"both"` whenever both Gemini and Claude·GPT generation steps are concurrently active within `poolActivityWindow` (preventing Gemini-vs-Claude ping-pong loops across agents/subagents), and enforce pre-generation burst guardrails + larger `MaxFailoverAttempts` (`24`) so multi-agent workloads never leak `Error Individual quota reached` (`HTTP 429`) to the IDE.
  2. **Cumulative total `%` quota for Weekly & Hourly (5h) (`internal/switcher/pool_totals.go` + `internal/server/ui/index.html`):** Compute and expose true cumulative total remaining percentage (`weekly_total_pct`, `weekly_max_pct`, `five_hour_total_pct`, `five_hour_max_pct`) across all enabled (`status="on"`), non-forbidden accounts alongside backward-compatible averages, and render cumulative total `%` (`Σ Tuần xxxx.x% / yyyy% · Giờ (5h) xxxx.x% / yyyy%`) prominently in `#poolTotalsBar`.
- **Why:**
  1. Under heavy multi-agent/subagent orchestration, fixed `2500ms` polling, self-cancelling `+1650ms` trailing settlement timers, `3000ms` switch cooldowns, and single-pool `auto` evaluation caused quota snapshots to lag rapid burn and triggered ping-pong switches between Gemini-only and Claude-exhausted accounts (`03:28:16–03:29:17`), leaking `HTTP 429 Individual quota reached` and `Agent execution terminated due to error` to active sessions.
  2. `ComputePoolTotals` divided summed fractions by account count (`wk / accounts * 100`), displaying only average `%` (e.g., `96.0%`) instead of cumulative total `%` capacity across the pool (e.g., `4608.0% / 4800%` Weekly and `1330.0% / 2000%` 5h).

## 2. Acceptance Criteria (BDD: Given / When / Then)
- **AC-1 (Concurrency-Scaled Refresh Cadence & Non-Starving Settlement):**
  - **Given** `N = max(activeAgents + activeSubagents, inFlightProxySteps)` concurrent agent/subagent workloads running through `Engine` and `ccpaproxy`
  - **When** `ComputeConcurrencyRefreshCadence(activeAgents, activeSubagents, inFlightSteps)` is evaluated for `N = 1`, `N = 2`, `N = 4`, and `N >= 6`
  - **Then** active poll interval, start-step throttle, done-step throttle, trailing settlement delay, and per-step proxy switch cooldown scale monotonically downward (e.g. `N=1 -> 2400ms poll / 750ms done / 2500ms cooldown` down to `N>=6 -> <=600ms poll / <=200ms done / <=600ms cooldown`), continuous back-to-back `done` steps enforce a bounded max-wait settlement refresh without infinite self-cancellation, and split-mode parallel Claude targets are also fast-polled when active.
- **AC-2 (Dual-Activity Auto-Pool Escalation & Zero Multi-Agent Ping-Pong):**
  - **Given** `QuotaPoolMode == "auto"` while one agent/subagent runs Gemini steps and another runs Claude·GPT steps within `poolActivityWindow`
  - **When** `Engine` evaluates auto-switch triggers and ranks backup candidates
  - **Then** effective pool escalates to `PoolModeBoth` (requiring both Gemini and Claude windows above threshold when available) so `WatchLoop` never ping-pongs back onto a Claude-exhausted account right after a Claude `429` failover.
- **AC-3 (Multi-Agent Pre-Generation Burst Guard & Expanded Failover Budget):**
  - **Given** `AutoSwitchEnabled == true`, `inFlightProxySteps >= 2` (or concurrent multi-agent load `>= 2`), and a target account whose remaining active pool window is already `<= threshold` (or `<= 2%` danger floor with concurrent steps in flight), or a pool with `>12` depleted accounts ahead of healthy backups
  - **When** a new `:streamGenerateContent` / `:generateContent` step arrives at `ccpaproxy`
  - **Then** `validateProxyTargetBeforeGeneration` pre-rotates before hitting upstream (`0` upstream `429` leak) without zeroing non-zero quotas in `QuotaStore`, and `MaxFailoverAttempts >= 24` rescues across large pools seamlessly.
- **AC-4 (Cumulative Total `%` Weekly & 5h Quota in Backend & UI):**
  - **Given** an account store with multiple `on`, non-forbidden accounts (including PRO accounts with 5h + Claude buckets and FREE weekly-only accounts)
  - **When** `ComputePoolTotals` and `GET /api/status` compute `switcher.pool_totals` and `#poolTotalsBar` renders in the dashboard UI (covering loading-empty-error states cleanly when `accounts == 0`)
  - **Then** `PoolWindowTotals` exposes `weekly_total_pct` (`sum(wk)*100`, `0.1%` precision), `weekly_max_pct` (`accounts*100`), `five_hour_total_pct` (`sum(fh)*100`), and `five_hour_max_pct` (`five_hour_accounts*100`) while preserving `weekly_pct` / `five_hour_pct` averages, and `#poolTotalsBar` displays cumulative total `%` for both `Tuần` and `Giờ (5h)` (with average `%` as secondary metadata).

## 3. Edge Cases & Non-Goals
- **Edge Cases:**
  - Single-agent decoupled thresholds (`WeeklyQuotaThreshold > 0` with `1` agent, `0` subagents) MUST keep existing strict threshold semantics (`StrictThreshold_Decoupled5hAndWeeklyHonored` regression-free).
  - Pre-generation threshold rotation (`pre_gen_*_threshold`) MUST NOT zero the account's remaining quota in `QuotaStore` (unlike an actual upstream `HTTP 429` or `0%` bucket).
  - Empty store (`0` enabled accounts or `0` 5h-capable accounts) renders empty/clean state without `NaN%` or division-by-zero.
- **Non-Goals:**
  - Changing the user's persisted `switcher_config.json` values or restarting `Antigravity.exe` / `language_server_windows_x64.exe`.
