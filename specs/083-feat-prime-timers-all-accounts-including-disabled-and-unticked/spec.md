# Feature Specification: Automatic Weekly & 5h Timer Activation for All Accounts (Including `status="off"` & Unticked Tiers) (`083`)

- **Status:** `completed`

## 1. Overview (What & Why)
- **What:**
  1. **Include per-row disabled (`status="off"`) and unticked-tier (`!cfg.IsTierEnabled`) accounts in automatic Weekly & 5h timer priming (`internal/switcher/primer.go`):**
     - Pass 1 (7-day Weekly anchor) primes untouched `100%` Gemini & Claude·GPT Weekly clocks across **all** stored non-forbidden accounts in `vault.Store`, including `status="off"` accounts and unticked-tier accounts, while strictly preserving `status="off"` in `vault.Store` if OAuth token refresh occurs.
     - Pass 2 (5-hour Hourly pre-warm) removes the `cfg.IsTierEnabled(q.Tier)` exclusion and extends candidate traversal past `"on"` enabled-tier standbys into remaining stored `status="off"` and unticked-tier paid accounts (`isEligibleFor5hPreWarm(q)`) up to `targetCount` (`PreWarm5hAll = 999` by default = 100% of paid accounts in vault).
  2. **Include `status="off"` accounts in expired reset rollover (`internal/switcher/engine.go`):**
     - Update `RefreshExpiredResetBuckets` so when a `status="off"` account's `WeeklyReset` / `FiveHourReset` / `ClaudeWeeklyReset` / `ClaudeFiveHourReset` reaches `00:00`, its quota snapshot is refreshed back to `100%` and `TriggerAutoPrimeAsync()` immediately re-anchors the next 5h / 7d cycle.
  3. **Strict rotation isolation preserved:**
     - `status="off"` and unticked-tier accounts remain **100% excluded** from auto-switching, proxy failover, and split-Claude routing — `Tắt` strictly prevents chat usage while keeping reset clocks ticking 24/7.
- **Why:**
  - The operator confirmed that **all** accounts in the store — regardless of per-row `Bật/Tắt` or per-tier `🎟️ Gói` toggle — must keep both their Weekly and 5h reset clocks active continuously so any account re-enabled later already has a running/imminent reset window.

## 2. Acceptance Criteria (BDD: Given / When / Then)
- **AC-1 (Weekly & 5h Priming Covers `status="off"` Accounts While Preserving `"off"` State):**
  - **Given** a stored `PRO` or `FREE` account with `status == "off"` (such as `ulsavan95@gmail.com`) whose Weekly or 5h reset clocks are untouched (`""` at `100%`)
  - **When** `PrimeUntouchedTimers(ctx, false)` runs automatically
  - **Then** its untouched Weekly and (for 5h-capable tiers under `PreWarm5hAll` or available `PreWarm5hCount` slots) Gemini + Claude·GPT 5h clocks are anchored, its stored `Status` remains `"off"`, and it remains `Eligible == false` (`SkipReason == "disabled"`) for chat rotation.
- **AC-2 (5h Priming Covers Unticked Tiers Without Unlocking Rotation):**
  - **Given** a paid account (`PRO`, `ULTRA`, `PLUS`, `PRO_TRIAL`) whose tier toggle is currently OFF (`!cfg.IsTierEnabled(tier)`) and whose 5h clock is untouched (`""` at `100%`, `Weekly >= threshold + 5%`)
  - **When** `PrimeUntouchedTimers` runs within `PreWarm5hCount` budget
  - **Then** its 5h clock is primed while `Eligible` remains `false` (`SkipReason == "tier_disabled"`).
- **AC-3 (Expired Bucket Rollover Refreshes & Re-Primes `status="off"` Accounts):**
  - **Given** a `status == "off"` account whose active `FiveHourReset` or `WeeklyReset` timestamp has passed (`<= now`)
  - **When** `RefreshExpiredResetBuckets(ctx)` executes
  - **Then** the expired account is refreshed from Cloud Code (`1` account refreshed, restoring `100%` and clearing synthetic reset) and triggers `TriggerAutoPrimeAsync()` to start the next cycle while staying `status == "off"`.

## 3. Edge Cases & Non-Goals
- **Edge Cases:**
  - Weekly-only `FREE` accounts (`status="on"` or `"off"`) still ONLY prime their 7-day Weekly clock and never receive a synthetic 5h reset.
  - Forbidden (`403`) / ToS-blocked accounts and low-weekly (`Weekly < threshold + 5%`) accounts remain skipped for 5h pre-warming.
- **Non-Goals:**
  - Allowing `status="off"` or unticked-tier accounts to be selected by `TriggerAutoSwitch` or `ccpaproxy` failover.
