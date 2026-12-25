# Implementation Plan: 100% Fully Automatic All-Pool Weekly & 5h Timer Activation (`082`)

## 1. Architecture & Reuse Survey
- **`booster/internal/switcher/config.go`:**
  - Update `DefaultConfig().PreWarm5hCount` to `PreWarm5hAll` (`999`) and add `PreWarm5hConfigured bool` (`json:"pre_warm_5h_configured,omitempty"`).
  - In `NewConfigStore`: when loading a legacy JSON where `!raw.PreWarm5hConfigured` and `(raw.PreWarm5hCount == nil || *raw.PreWarm5hCount == 3)`, upgrade `PreWarm5hCount = PreWarm5hAll` (`999`), set `PreWarm5hConfigured = true`, and persist cleanly so existing `pre_warm_5h_count: 3` installations immediately switch to 100% automatic full-pool 5h activation.
  - In `ConfigStore.Update` / `Modify`: mark `PreWarm5hConfigured = true` whenever an explicit `PreWarm5hCount` is saved.
- **`booster/internal/switcher/primer.go`:**
  - In `PrimeTimersWithOptions` Pass 2:
    - When `opts.Pool == ""`, map `QuotaPoolMode`:
      - `PoolModeGemini` -> `warmGemini = true, warmClaude = false`
      - `PoolModeClaude` -> `warmGemini = false, warmClaude = true`
      - `PoolModeAuto`, `PoolModeBoth`, `PoolModeSplit` -> `warmGemini = true, warmClaude = true` (so `auto` mode automatically keeps BOTH Gemini and Claude·GPT 5h clocks active 24/7 without waiting for a manual click or active IDE model flip!).
    - Allow `planPoolStandby5h` to run automatically even when `streamActiveEmail == ""` (e.g., right on daemon startup before IDE opens) so timers stay primed 24/7.
- **`booster/internal/server/server.go` & `booster/internal/server/ui/index.html`:**
  - Keep `POST /api/switcher/prime-timers` API endpoint intact for programmatic/test backward compatibility, and trigger `s.switcherEngine.TriggerAutoPrimeAsync()` on tier/pool/prewarm config saves as well as daemon startup.
  - Remove `#btnPrime5hNow` and `primeTimersNow()` from `booster/internal/server/ui/index.html`; default `#cfgPreWarm5hCount` selected option to `999` (`⚡ Tất cả (tự động)`).

## 2. Verification Strategy
- Update/add TDD tests in `booster/internal/switcher/primer_dual_5h_test.go`, `booster/internal/switcher/primer_test.go`, and `booster/internal/server/server_test.go`.
- Build & hot-swap `AGY-OAuth-Booster.exe`, confirm automatic startup priming activates all `20/20` PRO Gemini 5h & `20/20` PRO Claude·GPT 5h clocks on `http://127.0.0.1:18990/api/status` with `0` manual button clicks.
