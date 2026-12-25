# Implementation Plan: Dual-Stream 5h Timer Pre-Warming, Configurable Count & Manual Trigger UI (`081`)

## 1. Architecture & Reuse Survey
- **`booster/internal/switcher/config.go`:**
  - Add `const MaxPreWarm5hCount = 999` and `const PreWarm5hAll = 999`; update `sanitizeConfig` clamp from `10` to `MaxPreWarm5hCount`.
- **`booster/internal/switcher/primer.go`:**
  - Add `PrimeOptions` (`Manual bool`, `Pool string`, `CountOverride int`, `IncludeActive bool`) and `Engine.PrimeTimersWithOptions(ctx context.Context, opts PrimeOptions) (PrimeReport, error)`. Keep `PrimeUntouchedTimers(ctx, manual)` calling `PrimeTimersWithOptions(ctx, PrimeOptions{Manual: manual, IncludeActive: true})`.
  - Resolve `warmGemini` and `warmClaude`:
    - If `opts.Pool` is `"both"` -> `true, true`; `"gemini"` -> `true, false`; `"claude"` -> `false, true`.
    - Otherwise from `cfg.QuotaPoolMode`:
      - `PoolModeSplit` or `PoolModeBoth` -> `true, true`.
      - `PoolModeClaude` -> `false, true`.
      - `PoolModeGemini` -> `true, false`.
      - `PoolModeAuto` -> `rt := e.ResolveRuntimeEffectivePool(cfg, activePool)` (`"both"` -> `true, true`; `"claude"` -> `false, true`; else `true, false`).
  - Resolve `claudeActiveEmail`: in `PoolModeSplit`, if `claudeTarget` on `cloudCodeProxy` is non-empty, use `claudeTarget`; otherwise `activeEmail`.
  - When `opts.IncludeActive` is true (and `targetCount > 0` or `opts.Pool != ""`), check the active Gemini stream account (`activeEmail` when `warmGemini`) and active Claude stream account (`claudeActiveEmail` when `warmClaude`): if `isEligibleFor5hPreWarm(q)` and `cfg.IsTierEnabled(q.Tier)` and its 5h reset is `""` (`FiveHourFraction >= 0.999`, `WeeklyFraction >= minPreWarmWk`), schedule 5h warm for that active stream account too!
  - Helper `planPoolStandby5h(pool string, streamActiveEmail string, rankCfg Config, count int)`:
    - Ranks candidates via `e.rankCandidatesWithConfig(rankCfg, streamActiveEmail, pool)` (works even when `streamActiveEmail == ""` during manual dashboard calls!) and schedules up to `count` top eligible paid standby accounts whose 5h reset for `pool` is `""` (`fraction >= 0.999`, `weekly >= minPreWarmWk`).
- **`booster/internal/server/server.go`:**
  - In `POST /api/switcher/config`: when `patch.PreWarm5hCount != nil` or `patch.QuotaPoolMode != nil` or `patch.AutoPrimeTimers != nil`, trigger `s.switcherEngine.TriggerAutoPrimeAsync()` if `updated.AutoPrimeTimers` is true.
  - In `POST /api/switcher/prime-timers`: parse optional JSON body `{"pool":"...","count":...,"include_active":...}` (empty body defaults to `PrimeOptions{Manual: true, IncludeActive: true}`) and invoke `s.switcherEngine.PrimeTimersWithOptions(ctx, opts)`.
- **`booster/internal/server/ui/index.html`:**
  - Add `#cfgPreWarm5hCount` `<select>` (`0, 1, 2, 3, 4, 5, 8, 10, 15, 999`) + `#btnPrime5hNow` (`⏱️ Kích hoạt giờ 5h`) in `.cfg-param-bar`.
  - In `refreshStatus()` config hydration: preserve any custom integer `sw.config.pre_warm_5h_count` by dynamically inserting `<option>` if absent before setting `.value`, ensuring zero clobbering in `saveSwitcherConfig()`.
  - In `saveSwitcherConfig()`: include `pre_warm_5h_count: parseInt(preWarmEl.value, 10)` when `#cfgPreWarm5hCount` is present.
  - Add `primeTimersNow(btn)` handling loading-empty-error states with clear Vietnamese toast feedback and immediate `refreshStatus()`.

## 2. Verification Strategy
- TDD unit & integration tests in `booster/internal/switcher/primer_dual_5h_test.go` and `booster/internal/server/server_test.go` (including real Chromium browser regression check).
- Live daemon hot-swap + live `/api/status` & HTTP UI verification.
