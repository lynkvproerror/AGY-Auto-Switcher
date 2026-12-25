# Feature Specification: Dual-Stream (Gemini + Claude·GPT) 5h Timer Pre-Warming, Configurable Count (`3/5/10/All`) & Manual Trigger UI (`081`)

- **Status:** `completed`

## 1. Overview (What & Why)
- **What:**
  1. **Dual-stream 5h timer pre-warming (`internal/switcher/primer.go` + `config.go`):**
     - Extend `Config.PreWarm5hCount` ceiling from `10` to `MaxPreWarm5hCount = 999` (`PreWarm5hAll = 999` = pre-warm all eligible 5h-capable accounts).
     - Upgrade `PrimeUntouchedTimers` / `PrimeTimersWithOptions(ctx, PrimeOptions)` so Pass 2 independently ranks and pre-warms **Claude·GPT** 5h timers (using Claude ranking + active/split Claude slot account) as well as **Gemini** 5h timers whenever `QuotaPoolMode` is `split`, `both`, `claude`, or `auto` with active/recent Claude usage — or when explicitly requested via `PrimeOptions{Pool: "both", IncludeActive: true}`.
     - Also pre-warm the currently active stream account (`activeEmail` for Gemini, `claudeTarget` / `activeEmail` for Claude·GPT) if its own 5h clock is still untouched (`100% —`) while its Weekly clock is already anchored.
  2. **Dashboard UI selector & 1-click 5h activation button (`internal/server/server.go` + `internal/server/ui/index.html`):**
     - Expose `#cfgPreWarm5hCount` dropdown (`Tắt (0)` · `1` · `2` · `3` · `4` · `5` · `8` · `10` · `15` · `⚡ Tất cả (999)`, preserving any custom integer value round-trip) in `.cfg-param-bar`, auto-triggering background priming whenever `pre_warm_5h_count` or `quota_pool_mode` is updated via `POST /api/switcher/config`.
     - Add `#btnPrime5hNow` (`⏱️ Kích hoạt giờ 5h`) button calling `POST /api/switcher/prime-timers` (`{"pool":"both","include_active":true}`) with loading/empty/error toast feedback.
- **Why:**
  - Previously, `PrimeUntouchedTimers` Pass 2 called `ResolveEffectivePool(cfg.QuotaPoolMode, activePool)` (which returns `"gemini"` in `split` mode and in `auto` mode whenever IDE default model is Gemini), leaving `Claude·GPT` 5h clocks at `100% (—)` even on active and top-3 standby accounts, and capped `PreWarm5hCount` at `10` with no UI selector or manual 5h trigger button for heavy multi-agent/subagent runs.

## 2. Acceptance Criteria (BDD: Given / When / Then)
- **AC-1 (Dual-Stream & Split-Mode Claude·GPT 5h Pre-Warming):**
  - **Given** PRO accounts whose 7-day Weekly clocks are already anchored (`WeeklyReset != ""`, `ClaudeWeeklyReset != ""`) while 5h clocks (`FiveHourReset == ""`, `ClaudeFiveHourReset == ""`) are untouched at `100%`, under `QuotaPoolMode == "split"` (or `"both"`, or `"auto"` with recent Gemini + Claude steps)
  - **When** `PrimeUntouchedTimers` runs with `PreWarm5hCount = K`
  - **Then** Pass 2 independently pre-warms both the Gemini stream (active Gemini account if untouched + top `K` Gemini-ranked standby accounts) AND the Claude·GPT stream (active/split Claude account if untouched + top `K` Claude-ranked standby accounts), while keeping single-pool `auto` (Gemini-only, 0 Claude activity) strictly warming Gemini only.
- **AC-2 (`PreWarm5hAll = 999` Full-Pool 5h Activation & Custom Count Preservation):**
  - **Given** `PreWarm5hCount` configured to `999` (`Tất cả`) or any integer `0..999` (e.g. `4`, `5`, `10`, `999`)
  - **When** `ConfigStore.Update` / `POST /api/switcher/config` saves the config and `PrimeTimersWithOptions` executes
  - **Then** `Config` persists values up to `999` without clamping down to `10`, pre-warms all eligible enabled-tier paid accounts when `999` is selected, and never pre-warms `status="off"`, weekly-only `FREE`, disabled-tier, or below-weekly-floor accounts.
- **AC-3 (UI `#cfgPreWarm5hCount` Selector & `#btnPrime5hNow` Manual Trigger with Loading-Empty-Error States):**
  - **Given** the dashboard UI connected to `/api/status`, `POST /api/switcher/config`, and `POST /api/switcher/prime-timers`
  - **When** the user changes `#cfgPreWarm5hCount` or clicks `#btnPrime5hNow` (`⏱️ Kích hoạt giờ 5h`)
  - **Then** `#cfgPreWarm5hCount` preserves arbitrary server integers (including `4` and `999`) without clobbering, triggers background auto-priming on config save, and `#btnPrime5hNow` transitions cleanly through loading (`⏳ Đang kích hoạt...`), empty (`✓ Tất cả bình 5h theo cấu hình đã được kích hoạt sẵn`), success (`⏱️ Đã kích hoạt...`), and error states.

## 3. Edge Cases & Non-Goals
- **Edge Cases:**
  - Weekly-only `FREE` accounts and unticked tier accounts (`!cfg.IsTierEnabled(q.Tier)`) MUST NEVER have 5h pre-warmed in Pass 2 (Pass 1 still anchors untouched `100%` 7-day Weekly clocks as before).
  - If an account is selected for both Gemini 5h and Claude 5h pre-warming in the same pass, both pools are primed cleanly in a single pass followed by one `FetchAccountQuotaNoSave` settlement read.
- **Non-Goals:**
  - Consuming paid Google One AI overage credits (`enabledCreditTypes` remains strictly omitted).
