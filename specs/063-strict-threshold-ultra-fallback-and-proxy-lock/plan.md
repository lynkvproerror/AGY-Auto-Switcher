# Plan: Strict Threshold Ultra Fallback And Proxy Lock

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.24 (`booster/go.mod`), standard library `net/http`, `encoding/json`, `compress/gzip`, `sync/atomic`. Zero new dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/ccpaproxy/proxy.go` (`TargetAccount`, `RewriteProjectEnvelope`, `Proxy.ServeHTTP` pre-stream 401/403/404/429 rescue).
  - `booster/internal/switcher/engine.go` (`effectiveActiveSummary`, `ComputePoolWindowThresholds`, `EvaluateAutoSwitchTriggerWithContext`, `executePerStepProxySwitchLocked`, `maybeSelfHealProxyEndpointDrift`, `handleProxyStepFailover`, `buildProxyTarget`).
  - `booster/internal/switcher/sorter.go` (`BuildAccountViewsForPool`, `RankCandidatesForPoolAndModels`, `FilterCandidatesAboveRuntimeExitForModels`).
  - `booster/internal/switcher/quota.go` (`FetchAccountQuotaNoSave` `rawBucket` parser).
  - `booster/internal/server/server.go` & `booster/internal/server/ui/index.html` (`/api/switcher/config` & `Ưu tiên gói Ultra` UI sync).
- **Shared Utilities:** `idlegate.ClassifyQuotaResetWindow`, `ParseResetTimestamp`, `CanonicalTierGroup`, `DefaultForceBindCloudCodeURLAcrossHubs`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Legacy single-slider configs (`WeeklyQuotaThreshold == 0`) retain adaptive concurrency & mega-context 5-hour headroom (`TestAdaptiveMultiAgentSwitch_HeadroomAndSubagentCompletionPriority`, `TestMegaContextProactiveHeadroom_Prevents432kTokenZeroQuotaCrash`).
  - Explicit all-tiers-off or Free-only tier toggle tests (`PreferUltra: false` or explicit `AllowUltra: false, AllowPro: false, AllowFree: true`) continue passing 100% unchanged.
  - Pre-existing uncommitted `SDD 062` files (`booster/internal/browserscan/*`, `booster/cmd/as-oauth-booster/main.go`, `booster/internal/server/*`) remain intact and tracked in `tasks.md` scope check.
- **Structural / Language Changes:**
  1. **`ccpaproxy/proxy.go` (`AC-4`):**
     - Add `SuppressAICredits bool` to `TargetAccount` (populated in `Engine.buildProxyTarget` whenever `AICreditsAmount < max(AICreditsMinUse, 50)`).
     - Add `RewriteEnvelopeForTarget(rawBody []byte, isGzip bool, targetProject string, isLoadCodeAssist bool, suppressAICredits bool) ([]byte, bool)` (with `RewriteProjectEnvelope` delegating to it for 100% backward compatibility) that strips top-level `"enabledCreditTypes"` when `suppressAICredits == true` while keeping nested `"request"` bytes untouched.
  2. **`switcher/engine.go` (`AC-1`, `AC-2`, `AC-3`, `AC-4`):**
     - In `effectiveActiveSummary()`: when `pendingWinCredCommit && proxyActiveEmail != ""` and `raw.Email != proxyActiveEmail`, construct a sanitized `UserQuotaCreditsSummary` preserving ONLY session-wide active model fields (`ActiveModelID`, `ActiveModelLabel`, `ActiveModelPool`, `SupportedModels`), clearing `UserTierID = ""` and setting `ActiveModelResetTime` strictly from `proxyActiveEmail`'s own `QuotaStore` entry (or `""` if unhydrated, with all `Has*Quota = false` so `raw`'s exhausted quota never leaks onto `proxyActiveEmail`).
     - In `ComputePoolWindowThresholds()` & `FindProactiveUltraCandidate()`: when `cfg.WeeklyQuotaThreshold > 0` (decoupled 5h + Weekly mode), enforce `fiveHourThreshold = fhBase` strictly without adding hidden concurrency/context inflation above `fhBase`.
     - In `executePerStepProxySwitchLocked()`: invoke `ForceRebindCloudCodeProxy` again immediately after `RefreshHubModels(mCtx)` finishes, and tighten `maybeSelfHealProxyEndpointDrift` from `45s/35s` to `8s/6s` whenever `pendingWinCredCommit` or `busy` is true.
     - In `handleProxyStepFailover()`: when `statusCode == 429`, if `prevQ.WeeklyFraction <= math.Max(cfg.EffectiveWeeklyThreshold()+0.03, 0.05)` (or `ClaudeWeeklyFraction` in Claude pool), zero out `WeeklyFraction = 0` alongside `FiveHourFraction = 0` so an account that hit weekly 0% (`INSUFFICIENT_G1_CREDITS_BALANCE`) is never re-picked before `RefreshQuotas` completes.
  3. **`switcher/quota.go` & `switcher/sorter.go` & `server/server.go` (`AC-3`):**
     - In `quota.go`: parse `Disabled bool` (`json:"disabled"`) on `rawBucket`; if a `gemini-5h` / `3p-5h` bucket has `Disabled == true` while its paired weekly bucket is `<= 0.0001`, reflect exhaustion cleanly in status/eligibility.
     - In `sorter.go` (`RankCandidatesForPoolAndModels` & `BuildAccountViewsForPool`): when `cfg.PreferUltra && (cfg.AllowUltra || !cfg.AllowPro)`: if `cfg.PreferUltra && cfg.AllowUltra && !cfg.AllowPro` and zero `ULTRA` candidates are eligible (`len(eligible) == 0`), automatically evaluate `PRO` accounts as fallback candidates (`cfgWithProFallback := cfg; cfgWithProFallback.AllowPro = true`) so "Ưu tiên gói Ultra — Dùng hết gói Ultra trước khi chuyển sang gói Pro" always steps down to `PRO` instead of dead-ending!
     - In `server.go` & `ui/index.html`: when the user toggles `prefer_ultra` ON (`true`), ensure `allow_ultra` and `allow_pro` default ON unless explicitly turned off in the same patch, and update tooltip/subtitle clarity.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - False switches at `5h = 64%–80%, Weekly = 24%` (`cfg: 5h ≤ 20%, Weekly ≤ 1%`): **~4.5 switches/min (every 13s)** → **0 switches**.
  - Endpoint drift self-heal window after background model refresh: **35–45s** → **0ms post-refresh + <= 8s guard**.
  - Ultra-to-Pro step-down when all Ultra accounts hit `<= 1%` / `429`: **0 candidates (stalled)** → **automatic `<200ms` Pro failover**.
- **Rollback Plan:** Restore `AGY-OAuth-Booster.old.exe` and `git checkout -- booster/internal/ccpaproxy booster/internal/switcher` while preserving `SDD 062` changes.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -C booster -ldflags "-H=windowsgui" -o ../AGY-OAuth-Booster.new.exe ./cmd/as-oauth-booster`
- **Test:** `go test -C booster -count=1 ./internal/ccpaproxy ./internal/idlegate ./internal/switcher ./internal/browserscan ./internal/server ./cmd/as-oauth-booster`
- **Lint:** `go vet -C booster ./...`

## Risks & Mitigations
- **Legacy tests expecting `+10%` mega-context headroom when `WeeklyQuotaThreshold == 0`:** Gate strict `fiveHourThreshold = fhBase` on `cfg.WeeklyQuotaThreshold > 0` (decoupled mode, which is always active in the UI where both `Giờ (5h)` and `Tuần` inputs are set) so legacy single-threshold tests (`WeeklyQuotaThreshold == 0`) remain 100% compatible. Note: inspect `TestWindowSeparatedThresholds_HigherWeeklyThan5h_AndRuntimeExitFilter` line 466 (`WeeklyQuotaThreshold = 0.02`, `QuotaThreshold = 0.10`, `FiveHourFraction = 0.16`) and align/verify test expectations carefully.
