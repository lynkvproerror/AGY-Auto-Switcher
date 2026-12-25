# Implementation Plan: Automatic Weekly & 5h Timer Activation for All Accounts (Including `status="off"` & Unticked Tiers) (`083`)

## 1. Architecture & Reuse Survey
- **`booster/internal/switcher/primer.go` (`PrimeTimersWithOptions`):**
  - **Pass 1:** Remove `!strings.EqualFold(c.Status, "on")` check so every stored account with non-empty `Email` is hydrated into `credByEmail` and checked for untouched `100%` Gemini / Claude·GPT Weekly anchoring (`makeRefresher` already preserves `Status == "off"` on OAuth token refresh).
  - **Pass 2:**
    - Remove `!cfg.IsTierEnabled(q.Tier)` from `maybeWarmAccount5h`.
    - In `planPoolStandby5h(pool, streamActiveEmail)`:
      1. First walk `ranked` `"on"` + enabled-tier standby candidates (preserving head-of-queue priority when `targetCount` is small, e.g. `1` or `2`).
      2. If `inspected < targetCount` (always true under default `PreWarm5hAll = 999`), iterate remaining `creds` in deterministic order (skipping `streamActiveEmail`, already-counted `seen` emails, non-5h-capable accounts, and Claude-ineligible accounts when `pool == PoolModeClaude`), calling `maybeWarmAccount5h(em, pool)` up to `targetCount`.
- **`booster/internal/switcher/engine.go` (`RefreshExpiredResetBuckets`):**
  - Remove `|| strings.EqualFold(cred.Status, "off")` at line 2473 so expired 5h/Weekly buckets on `status="off"` accounts roll over to `100%` and trigger `TriggerAutoPrimeAsync()` automatically.

## 2. Verification Strategy
- TDD tests in `booster/internal/switcher/primer_dual_5h_test.go` and `booster/internal/switcher/primer_test.go` covering:
  1. `status="off"` `PRO` & `FREE` accounts primed on Weekly + 5h while preserving `Status == "off"` and `Eligible == false`.
  2. Unticked-tier (`AllowTrial = false`) `PRO_TRIAL` accounts primed on Weekly + 5h while preserving `Eligible == false`.
  3. `RefreshExpiredResetBuckets` rolling over an expired `status="off"` account and re-priming it automatically.
- Hot-swap live `AGY-OAuth-Booster.exe` and verify `ulsavan95@gmail.com` (`status="off"`) automatically acquires both `five_hour_reset` and `claude_five_hour_reset` while remaining `status: "off"`.
