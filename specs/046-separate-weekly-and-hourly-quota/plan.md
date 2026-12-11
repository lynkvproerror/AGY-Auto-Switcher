# Plan: Separate Weekly And Hourly Quota

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Go standard library (`context`, `encoding/json`, `fmt`, `math`, `net/http`, `os`, `sort`, `strings`, `sync`, `time`) inside module `as-oauth-booster` (`booster/go.mod`) and embedded vanilla HTML/CSS/JS in `booster/internal/server/ui/index.html` — zero external dependencies added.
- **Existing Modules / Schemas:**
  - `booster/internal/switcher/config.go`: `Config`, `DefaultConfig`, `normalizeConfig`, `ConfigStore`, `NewConfigStore`.
  - `booster/internal/switcher/engine.go`: `ComputeAdaptiveSwitchPlan`, `ComputePoolWindowThresholds`, `EvaluateAutoSwitchTriggerWithContext`, `IsLastMileDrainWindowAt`, `FindProactiveUltraCandidate`, `Engine.Run`.
  - `booster/internal/switcher/sorter.go`: `BuildAccountViewsForPool`, `RankCandidatesForPoolAndModels`, `FilterCandidatesAboveRuntimeExitForModels`, `computeSinglePoolSmartMetrics`, `computeSmartMetricsAt`, `isCandidateLastMileEligible`, `isAboveFallbackFloor`.
  - `booster/internal/switcher/primer.go`: `PrimeUntouchedTimers` top-standby 5h pre-warming weekly floor (`EffectiveWeeklyThreshold() + 0.05`).
  - `booster/internal/switcher/quota.go`: `QuotaStore.UpdateFromLiveSummaryWithFallbackTier`, `SaveToDisk`, and `HydrateFromDisk` (`FromLiveSummaryOnly` tracking so unseparated `GetUserStatus` summaries never masquerade as separated 5h buckets).
  - `booster/internal/server/server.go`: `POST /api/switcher/config` partial JSON patch endpoint & `GET /api/status`.
  - `booster/internal/server/ui/index.html`: Hero configuration bar (`.cfg-param-bar`), `quotaPctValue`, `formatQuotaPct`, `renderDualQuotaBar`, `#activeQuotaPills`, and account table status renderer.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Revert `booster/internal/switcher/premature_autoswitch_test.go` back to pure `HEAD` (`782dd29`) and remove the uncommitted tier-split `ultra_deep_drain_test.go` — **zero** modifications to any committed `HEAD` test.
  - All existing public Go signatures (`DefaultConfig`, `ComputePoolWindowThresholds`, `EvaluateAutoSwitchTrigger*`, `RankCandidates*`, `FilterCandidatesAboveRuntimeExit*`, `BuildAccountViews*`) remain 100% intact.
  - Existing hero UI element IDs (`#cfgThresholdPct`, `#btnThrDec`, `#btnThrInc`, `setThresholdPreset(...)`) remain intact (representing **Quota Giờ / 5h**) while replacing `#cfgUltraThresholdPct` with **Quota Tuần** controls (`#cfgWeeklyThresholdPct`, `#btnWeeklyThrDec`, `#btnWeeklyThrInc`, `setWeeklyThresholdPreset(...)`).
  - Keep 1-decimal percentage formatting below `15%` (`> 0%`), Chrome CDP `sync_family` OFF by default, and `-trimpath -ldflags="-s -w -H=windowsgui"` (`PE_SUBSYSTEM=2`) with embedded `.syso` Windows 11 tray icon.
- **Structural / Logic Changes:**
  1. **`switcher/config.go`**:
     - Replace tier-based `UltraQuotaThreshold` with window-based `WeeklyQuotaThreshold float64` (`json:"weekly_quota_threshold"`) alongside `QuotaThreshold float64` (`json:"quota_threshold"`, governing **Quota Giờ / 5h**), plus `DefaultWeeklyQuotaThreshold = 0.02`.
     - Add `(c Config) EffectiveFiveHourThreshold() float64` (clamping `QuotaThreshold` into `[0.02..0.95]`, defaulting `<= 0` to `0.20`) and `(c Config) EffectiveWeeklyThreshold() float64` (returning `WeeklyQuotaThreshold` clamped into `[0.01..0.95]` when `WeeklyQuotaThreshold != 0`, and inheriting `EffectiveFiveHourThreshold()` when `WeeklyQuotaThreshold == 0` so every existing Go caller/test that only sets `QuotaThreshold` stays 100% backward compatible).
     - In `NewConfigStore`, seamlessly migrate any legacy `"ultra_quota_threshold"` JSON field into `WeeklyQuotaThreshold` when `"weekly_quota_threshold"` is not yet present on disk, and clamp explicit JSON `"weekly_quota_threshold" <= 0` to `0.01`.
  2. **`switcher/engine.go` & `switcher/sorter.go`**:
     - Update `ComputeAdaptiveSwitchPlan` to use `cfg.EffectiveFiveHourThreshold()`.
     - Update `ComputePoolWindowThresholds` so `weeklyThreshold` is anchored to `wkBase := cfg.EffectiveWeeklyThreshold()` across **all** account tiers (`PRO`, `PRO_TRIAL`, `ULTRA`, `FREE`) — lowering during `< 6h` Weekly Last-Mile Drain to `min(wkBase, min(0.22, wkFloorBase+wkConc))` (where `wkFloorBase = 0.06` for `wkBase >= 0.10` and `max(0.01, wkBase*0.4)` for `wkBase < 0.10`) — while `fiveHourThreshold` is anchored to `fhBase := cfg.EffectiveFiveHourThreshold()` across all tiers (with single-turn context/concurrency headroom on 5h buckets, scaled proportionally on ULTRA 5h capacity).
     - Update `EvaluateAutoSwitchTriggerWithContext` to keep the 5h-vs-Weekly capacity-ratio intra-poll overtake guard (`overtake5hFloor := effWk - (effFh-effWk)/3.0`) across all accounts and emit explicit window labels (`"Tuần"` vs `"5h"`) in trigger reason strings (e.g. `"quota Gemini Tuần 1.8% <= 2.0%"` vs `"quota Gemini 5h 9.2% <= 10.0%"`).
     - Guard `Engine.Run` and `EvaluateAutoSwitchTriggerWithContext` when separated Cloud Code buckets are not yet hydrated (`!hasCloudBuckets` / `FromLiveSummaryOnly`): compare unseparated `GetUserStatus` `min(Weekly, 5h)` strictly against `math.Min(wkThr, fhThr)` whenever `WeeklyQuotaThreshold > 0` (even if cold-start Cloud Code returns HTTP 502/timeout) and retry unhydrated active polling every `5s`, preventing premature `"5h"` switches or fake `below_threshold` badges during Cloud Code outages.
     - Replace `isBelowPoolThreshold` in `sorter.go` with window-separated `isBelowPoolWindowThresholds(wk, fh, cwk, cfh, wkThr, fhThr, pool)` across **all** tiers; separate fallback floors in `isAboveFallbackFloor` (`Weekly > 1%` and `5h > 2%` across all tiers); update `computeSinglePoolSmartMetrics`, `computeSmartMetricsAt`, and `isCandidateLastMileEligible` to compute Weekly usable burn, window-exit-anchored `survivalMargin` (`math.Min(wkRunway, fhRunway)`), Weekly vs 5h runway tiers, and hints (`⏳ Hồi 5h` vs `⏳ Sát ngưỡng Tuần`); and update `FindProactiveLastMileRescueCandidate` (`engine.go`) and `PrimeUntouchedTimers` (`primer.go`) to anchor Weekly rescue/pre-warm thresholds to `EffectiveWeeklyThreshold()`.
     - Update `FindProactiveUltraCandidate` to enforce anti-ping-pong hysteresis above both `ultraWkExit` and `ultraFhExit` (`math.Max(exit+0.02, math.Min(0.98, ...))`), preventing oscillation across all `[1%..95%]` settings.
  3. **`server/server.go` & `server/ui/index.html`**:
     - Update `POST /api/switcher/config` to patch `quota_threshold` (plus optional `five_hour_quota_threshold` alias) and `weekly_quota_threshold` (clamping explicit API values `< 0.01` to `0.01`).
     - Redesign `.cfg-param-bar` in `index.html` into two explicit window controls: **`⏱️ Giờ (5h) ≤`** (`#cfgThresholdPct`, presets `10%`, `15%`, `20%`, `30%`) and **`📅 Tuần ≤`** (`#cfgWeeklyThresholdPct`, presets `1%`, `2%`, `5%`, `10%`), displaying `✓ Đã lưu (Giờ 5h ≤ X% · Tuần ≤ Y%)` on auto-save.
     - Differentiate table low-quota badges into `⚠️ Chạm ngưỡng Tuần`, `⚠️ Chạm ngưỡng 5h`, or `⚠️ Hết Tuần & 5h` according to which window breached `(wkThr, fhThr)`, color quota bars relative to their respective window threshold (`barColor(pct, thrPct)`), and preserve 1-decimal display below `15%` (`> 0%`).

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - False tier coupling where a `PRO` account with `Tuần = 8.5%, 5h = 96%` is rejected/switched while `ULTRA` is kept: eliminated (`100%` window-based evaluation across all accounts: `Tuần` compared to `WeeklyQuotaThreshold`, `5h` compared to `QuotaThreshold`).
  - Premature switch when `Giờ (5h) = 86.7%–100%` and `Tuần = 5.2%–10%` (with `Giờ 5h ≤ 10%`, `Tuần ≤ 2%`): `0` across all tiers.
  - Ping-pong switches across `[1%..95%]` configurations: `0`.
- **Rollback Plan:** `git checkout HEAD -- booster/` to restore commit `782dd29`, rebuild `AGY-OAuth-Booster.exe`, and reload daemon.

## Commands & Verification Strategy
- **Build / Typecheck:** `cd booster && go generate ./cmd/as-oauth-booster && go build -trimpath -ldflags="-s -w -H=windowsgui" -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **Test:** `cd booster && go test -count=1 ./...`
- **Lint:** `cd booster && go vet ./...`

## Risks & Mitigations
- **Risk:** Cold-start `language_server` `GetUserStatus` reports only `min(Weekly, 5h)` before the first Cloud Code poll separates `Weekly` from `5h`, potentially comparing a `5.2%` Weekly fraction against a `10%` 5h threshold.
  - **Mitigation:** When `EffectiveWeeklyThreshold() < EffectiveFiveHourThreshold()` and the active account lacks Cloud Code bucket metadata (`!hasCloudBuckets`) and is not `quotaStalled`, `Engine.Run` hydrates the active account's Cloud Code buckets synchronously before evaluating non-stalled auto-switch triggers.
- **Risk:** Modifying or breaking existing committed unit tests that assume `DefaultConfig()` or `Config{QuotaThreshold: X}` applies `X` when `WeeklyQuotaThreshold` is unset.
  - **Mitigation:** `EffectiveWeeklyThreshold()` inherits `EffectiveFiveHourThreshold()` only when `WeeklyQuotaThreshold == 0`, while any configured `WeeklyQuotaThreshold` (`1%..95%`) operates completely independently.
