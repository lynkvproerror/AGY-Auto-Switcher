# Feature Specification: 100% Fully Automatic All-Pool (Gemini + Claude·GPT) Weekly & 5h Timer Activation (`082`)

- **Status:** `completed`

## 1. Overview (What & Why)
- **What:**
  1. **100% automatic dual-pool 5h activation by default (`internal/switcher/config.go` + `internal/switcher/primer.go`):**
     - Set default `PreWarm5hCount = PreWarm5hAll` (`999`) and auto-migrate legacy `pre_warm_5h_count: 3` (via `PreWarm5hConfigured` flag) to `PreWarm5hAll` (`999`) so every enabled (`status="on"`), enabled-tier paid account (`PRO`, `ULTRA`, `PLUS`, `TRIAL`) automatically keeps its `Giờ (5h)` clock ticking alongside its `Tuần (7d)` clock across every 5h rollover cycle — with zero manual action.
     - Always include **both** `Gemini` and `Claude·GPT` pools during automatic 5h priming whenever `QuotaPoolMode` is `auto`, `both`, or `split` (restricting to a single pool only when the user explicitly locks `QuotaPoolMode == "gemini"` or `"claude"`), and work seamlessly even if `activeEmail` is temporarily empty.
  2. **Clean, button-free UI (`internal/server/ui/index.html`):**
     - Remove the manual `#btnPrime5hNow` (`⏱️ Kích hoạt giờ 5h`) button completely so timer activation is 100% hands-free as originally intended, keeping `#cfgPreWarm5hCount` (`⚡ Tất cả` default, or optional rolling `3 / 5 / 10 tk đầu` / `Tắt`) clean and automatic (preserving loading-empty-error UI invariants).
- **Why:**
  - The user rightfully pointed out that Weekly and 5h timer priming was designed to run automatically in the background without requiring any manual button click. Having unprimed `100% (—)` 5h rows on PRO accounts happened only because `PreWarm5hCount` defaulted to `3` after the first 5h cycle expired and `PoolModeAuto` skipped `Claude·GPT` 5h priming when IDE default model was Gemini.

## 2. Acceptance Criteria (BDD: Given / When / Then)
- **AC-1 (Default & Migrated `PreWarm5hAll = 999` Across Legacy Configs):**
  - **Given** a fresh `DefaultConfig()` or an existing `switcher_config.json` lacking `pre_warm_5h_configured` with the old `pre_warm_5h_count: 3` default
  - **When** `NewConfigStore` loads or initializes configuration
  - **Then** `PreWarm5hCount` automatically resolves to `PreWarm5hAll` (`999`) while honoring any explicit custom `PreWarm5hCount` (`0`, `1`, `2`, `4`, `5`, `10`, `999`) written via `ConfigStore.Update` / `POST /api/switcher/config`.
- **AC-2 (Automatic Dual-Pool Gemini + Claude·GPT 5h Activation in `auto` / `split` / `both`):**
  - **Given** `AutoPrimeTimers == true` and multiple `status="on"` `PRO` accounts whose 7-day Weekly clocks are anchored while `FiveHourReset == ""` or `ClaudeFiveHourReset == ""` (e.g. after a 5h reset rollover), under `QuotaPoolMode == "auto"` (even when `ActiveModelPool == "gemini"`), `"split"`, or `"both"`
  - **When** `PrimeUntouchedTimers(ctx, false)` runs automatically in the background
  - **Then** both `Gemini` 5h and `Claude·GPT` 5h clocks are automatically activated across all eligible enabled-tier accounts up to `PreWarm5hCount` (`999` by default = 100% of enabled paid accounts), while weekly-only `FREE`, `status="off"`, disabled-tier, and low-weekly (`< threshold + 5%`) accounts remain protected.
- **AC-3 (Zero Manual Prime Buttons in Control Center UI):**
  - **Given** the Control Center HTML served at `GET /`
  - **When** rendered in browser DOM (including loading-empty-error table states)
  - **Then** no manual prime button (`#btnPrime5hNow` / `#btnPrimeTimers` / `Kích hoạt giờ 5h` / `Mồi đồng hồ`) exists in the UI, `#cfgPreWarm5hCount` defaults to `999` (`⚡ Tất cả`), and changing `#cfgPreWarm5hCount` or `#cfgPoolMode` automatically triggers `TriggerAutoPrimeAsync()` on save.

## 3. Edge Cases & Non-Goals
- **Edge Cases:**
  - Explicit `PreWarm5hCount: 1` or `2` passed in `ConfigStore.Update` (e.g., rolling-head mode or unit tests testing bounded `PreWarm5hCount`) sets `PreWarm5hConfigured = true` and strictly limits standby 5h priming per pool to `PreWarm5hCount`.
  - When `QuotaPoolMode` is explicitly locked to `"gemini"` (or `"claude"`), Pass 2 only pre-warms 5h for that locked pool (Pass 1 still anchors untouched 100% 7-day Weekly clocks on all `on` accounts).
- **Non-Goals:**
  - Consuming paid Google One AI overage credits (`enabledCreditTypes` remains omitted).
