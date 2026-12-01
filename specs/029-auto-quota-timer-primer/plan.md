# Plan: Auto Quota Timer Primer

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.24+ standard library (`net/http`, `context`, `sync`, `encoding/json`, `time`) + Vanilla HTML/CSS/JS Control Center (`embed.FS`). Zero external dependencies added.
- **Existing Modules / Schemas:**
  - `booster/internal/switcher/quota.go`: `QuotaStore`, `postCloudCode`, `FetchAccountQuotaNoSave`, `SaveToDisk`, `HydrateFromDisk`, `NormalizeActiveResetTime`.
  - `booster/internal/switcher/config.go`: `Config`, `DefaultConfig`, `normalizeConfig`, `ConfigStore`.
  - `booster/internal/switcher/engine.go`: `Engine`, `EngineStatus`, `RefreshQuotas`, `RefreshExpiredResetBuckets`, `VerifyAndHydrateImportedAccount`, `Run`.
  - `booster/internal/server/server.go` & `booster/internal/server/ui/index.html`: `/api/switcher/config`, `/api/status`, Control Center dashboard.
- **Shared Utilities:** `vault.MultiStore.ListAccountCredentials`, `TokenRefresher`, `ParseResetTimestamp`, `effectivePoolMode`.

## Architecture & Data Model
1. **Configuration (`booster/internal/switcher/config.go`):**
   - Extend `Config` with:
     - `AutoPrimeTimers bool` (`json:"auto_prime_timers"`, default `true` in `DefaultConfig()`, backward-compatible when missing in existing `switcher_config.json`).
     - `PreWarm5hCount int` (`json:"pre_warm_5h_count"`, default `3` in `DefaultConfig()`, clamped to `[0, 10]` in `normalizeConfig`; distinguish unset zero vs explicit `0` via pointer patch in `/api/switcher/config` while keeping sensible default `3`).
2. **Protocol-Level Micro-Primer (`booster/internal/switcher/primer.go`):**
   - `PrimeAccountPool(ctx, cred, projectID, pool, refresher)`:
     - Calls `/v1internal:generateContent` via `QuotaStore.postCloudCode` with `maxOutputTokens: 1`, `contents: [{"role":"user","parts":[{"text":"1"}]}]`, and **omits `enabledCreditTypes`** so Google Cloud Code cannot deduct Google One AI overage credits.
     - Model fallback chain:
       - `gemini` pool: `["gemini-4-hydrogen-low", "gemini-4-neon-low", "gemini-4-carbon-low"]`, falling back to dynamic `/v1internal:fetchAvailableModels` discovery of lightest metered `gemini-4-*` / `defaultAgentModelId` if static IDs return 404/400.
       - `claude` pool: `["claude-sonnet-5-5-low", "claude-sonnet-5-5-medium", "claude-opus-5-5-low"]`, falling back to dynamic `/v1internal:fetchAvailableModels` discovery of lightest `claude-*` model if static IDs return 404/400.
3. **Hydration Persistence Fix (`booster/internal/switcher/quota.go`):**
   - In `HydrateFromDisk()`, pass `hasUsedSignal = strings.TrimSpace(rst) != ""` to `NormalizeActiveResetTime(...)` because timestamps saved in `YYYY-MM-DD_quota_log.json` were already verified as genuine active checkpoints before persistence (while expired timestamps `!t.After(now)` are still cleanly stripped). Also expire stale past timestamps against `time.Now().UTC()` during disk hydration.
4. **Engine Orchestration (`booster/internal/switcher/primer.go` & `engine.go`):**
   - `PrimeReport` struct: `{CheckedAccounts, PrimedGemini, PrimedClaude, PreWarmed5h, SkippedAccounts, Errors []string, DurationMs}`.
   - `Engine.PrimeUntouchedTimers(ctx, manual bool) (PrimeReport, error)`:
     - Guarded by `primeMu` (singleflight/non-overlapping) and per-`(email, pool, kind)` cooldown (`15m` for auto runs, bypassed on `manual == true`) so transient errors never spam Cloud Code.
     - **Tier & Overage Safety Gate:** Only considers credentials with `Status == "on"`; ensures live/cached `AccountQuota` has `!IsForbidden && !TosBlocked && (Tier == "PRO" || Tier == "ULTRA")`.
     - **Pass 1 — Weekly Anchor (all `ON` `PRO`/`ULTRA` accounts):**
       - Needs Gemini Weekly prime if `q.WeeklyReset == "" && q.WeeklyFraction >= 0.999 && q.FiveHourFraction >= 0.999`.
       - Needs Claude Weekly prime if `q.HasClaudeQuota && q.ClaudeWeeklyReset == "" && q.ClaudeWeeklyFraction >= 0.999 && q.ClaudeFiveHourFraction >= 0.999`.
     - **Pass 2 — Standby 5h Pre-Warm (Top `PreWarm5hCount` ranked standby `PRO`/`ULTRA` candidates):**
       - Runs when `manual == true` OR (`cfg.PreWarm5hCount > 0` and `QueryActiveSummary()` reports an active Antigravity IDE session).
       - Inspects top `N` eligible non-active candidates from `rankCandidates`:
         - For active pool `gemini` / `both`: primes Gemini if `q.FiveHourReset == "" && q.FiveHourFraction >= 0.999 && q.WeeklyFraction >= 0.25`.
         - For active pool `claude` / `both`: primes Claude if `q.HasClaudeQuota && q.ClaudeFiveHourReset == "" && q.ClaudeFiveHourFraction >= 0.999 && q.ClaudeWeeklyFraction >= 0.25`.
     - Staggers requests (`800ms`–`1200ms` in production, configurable via `EngineDeps.PrimeStepDelay` for instant unit tests), refreshes each primed account via `FetchAccountQuotaNoSave`, saves once via `SaveToDisk()`, and logs a concise timeline event.
   - Hooked automatically (in background goroutine when `cfg.AutoPrimeTimers == true`) at the end of full `RefreshQuotas(ctx, "")`, after `RefreshExpiredResetBuckets` updates `> 0` accounts, and after `VerifyAndHydrateImportedAccount` imports a new `PRO`/`ULTRA` account.

## API / Interface Contracts
- `POST /api/switcher/config` — Accepts optional `auto_prime_timers: bool` and `pre_warm_5h_count: int`; returns updated `switcher.Config` (`200 OK`).
- `POST /api/switcher/prime-timers` — Triggers `switcherEngine.PrimeUntouchedTimers(ctx, true)` synchronously (with `90s` timeout) and returns `200 OK` with `PrimeReport` JSON (`checked_accounts`, `primed_gemini`, `primed_claude`, `pre_warmed_5h`, `skipped_accounts`, `duration_ms`). Errors: `405` non-POST, `503` uninitialized engine.
- UI (`booster/internal/server/ui/index.html`):
  - Checkbox `#cfgAutoPrime` (`⏱️ Tự mồi đồng hồ Reset (Tuần + Top 3 5h)`) in `⚙️ Cấu hình Động`.
  - Button `#btnPrimeTimers` (`⏱️ Mồi đồng hồ ngay`) in the Hero action bar with live busy feedback and toast summary.

## Commands & Verification Strategy
- **Build / Typecheck:** `cd booster && go build -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **Test:** `cd booster && go test -v ./...`
- **Lint:** `cd booster && go vet ./...`

## Risks & Mitigations
- **Risk:** Pinging an unmetered Flash Lite model fails to anchor the `Gemini Models` quota bucket.
  - **Mitigation:** Empirically verified against live Cloud Code API — `gemini-4-hydrogen-low` anchors `gemini-5h`/`gemini-weekly` consuming only `0.0002%` quota, and `claude-sonnet-5-5-low` anchors `3p-5h`/`3p-weekly` consuming `0.00055%` quota.
- **Risk:** Consuming paid Google One AI Overage Credits on low/empty accounts.
  - **Mitigation:** Triple lock: (1) require `WeeklyFraction >= 0.999` (or `>= 0.25` with `FiveHourFraction >= 0.999` for 5h pre-warm), (2) require `Tier == "PRO" || Tier == "ULTRA"` and `Status == "on"`, (3) omit `enabledCreditTypes` in `GenerateContentRequest`.
- **Risk:** Burst HTTP 429 when priming 20 untouched Claude accounts at once.
  - **Mitigation:** Sequential staggered execution (`PrimeStepDelay = 900ms` default) under `primeMu` mutex + per-account cooldown.
