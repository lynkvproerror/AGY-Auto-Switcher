# Plan: Allow Free And Per Tier Toggles

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.25.7 standard library (`context`, `encoding/json`, `fmt`, `math`, `net/http`, `sort`, `strings`, `sync`, `time`) inside `booster/` (`module as-oauth-booster`) + vanilla HTML/CSS/JS in `booster/internal/server/ui/index.html` — zero external dependencies added.
- **Existing Modules / Schemas:**
  - `booster/internal/switcher/config.go`: `Config`, `DefaultConfig`, `normalizeConfig`, `ConfigStore` (`NewConfigStore`, `Get`, `Update`, `Modify`).
  - `booster/internal/switcher/sorter.go`: `AccountQuota.SupportsRequiredModels`, `Candidate`, `effectiveTierRank`, `BuildAccountViewsForPool`, `RankCandidatesForPoolAndModels`.
  - `booster/internal/switcher/engine.go`: `Engine.SwitchManual`, `Engine.EvacuateIfActiveDisabled`, `Engine.EvacuateIfActiveDowngraded`, `Engine.FindProactiveUltraCandidate`, `Engine.PromoteToUltraIfPreferred`, `Engine.Run`, `Engine.VerifyAndHydrateImportedAccount`.
  - `booster/internal/switcher/primer.go`: `isPaidEligibleForPrime`, `Engine.PrimeUntouchedTimers`.
  - `booster/internal/browserscan/scanner.go`: `ScannerConfig`, `Scanner.Scan`, `Scanner.ProbeEmails`, `Scanner.CandidateEmailsBySignal`.
  - `booster/internal/server/server.go` & `booster/internal/server/ui/index.html`: `/api/switcher/config`, `/api/status`, `/api/import/tokens`, hero configuration card (`#tilePreferUltra`, `syncSwitchTileVisuals`, `saveSwitcherConfig`, `#accountsTbody`, `renderBrowserScanSection`).
- **Shared Utilities:**
  - Preserve all uncommitted `SDD 048` files (`integrity_windows.go`, `integrity_other.go`, `onboarding_windows.go`, `observer.go`, `systray_windows.go`, `scanner.go`, `family_sync.go`, `main.go`) intact without reverting or clobbering any hunk.

## Architecture & Data Model
- **Canonical Tier Grouping & Per-Tier Config (`booster/internal/switcher/config.go`):**
  - Define constants `TierGroupUltra = "ULTRA"`, `TierGroupPro = "PRO"`, `TierGroupTrial = "TRIAL"`, `TierGroupFree = "FREE"` and `CanonicalTierGroup(tier string) string`:
    - `"ULTRA"`, `"ENTERPRISE"` -> `TierGroupUltra`
    - `"PRO_TRIAL"`, `"TRIAL"` -> `TierGroupTrial`
    - `"FREE"` -> `TierGroupFree`
    - `"PRO"`, `"PLUS"`, `"STANDARD"`, `""`, others -> `TierGroupPro`
  - Extend `switcher.Config` with:
    - `AllowUltra bool` (`json:"allow_ultra"`)
    - `AllowPro bool` (`json:"allow_pro"`)
    - `AllowTrial bool` (`json:"allow_trial"`)
    - `AllowFree bool` (`json:"allow_free"`)
    - `TiersConfigured bool` (`json:"tiers_configured,omitempty"`)
  - `DefaultConfig()` sets `AllowUltra: true, AllowPro: true, AllowTrial: true, AllowFree: true, TiersConfigured: true`.
  - Zero-value struct-literal compatibility: when `!c.TiersConfigured && !c.AllowUltra && !c.AllowPro && !c.AllowTrial && !c.AllowFree`, `c.IsTierEnabled(tier)` returns `true` and `normalizeConfig` initializes all four to `true` (`TiersConfigured: true`), while explicit disabling of all four tiers when `TiersConfigured == true` preserves all four `false` across disk save/load and runtime evaluation.
- **Candidate Eligibility, Model Compatibility & Ranking (`booster/internal/switcher/sorter.go`):**
  - Remove `hasPaidAccount` and the hardcoded `case tier == "FREE" && hasPaidAccount: cand.Eligible = false; cand.SkipReason = "free_tier"` gate in `BuildAccountViewsForPool`.
  - Add `!cfg.IsTierEnabled(tier)` -> `cand.Eligible = false; cand.SkipReason = "tier_disabled"` (never eligible and never admitted into `below_threshold` fallback).
  - For `FREE` accounts without Claude pool (`tier == "FREE" && !cand.HasClaudeQuota`), mark `cand.Eligible = false; cand.SkipReason = "no_claude_on_free"` when `pool == PoolModeClaude || pool == PoolModeBoth`, and in `SupportsRequiredModels` reject Carbon/Neon/Claude models when `len(SupportedModels) == 0 && !HasClaudeQuota` (matching `PRO_TRIAL`/`TRIAL` model safety while keeping `FREE` fully eligible on Gemini sessions and ranked naturally at `effectiveTierRank == 1` behind `ULTRA` (4/3), `PRO` (3), and `PRO_TRIAL`/`TRIAL` (2)).
  - Add `IsFreeWeeklyOnlyGemini(tier, wkFrac, fhFrac, fhReset)` so genuine `FREE` accounts (which Cloud Code grants only a 7-day `gemini-weekly` bucket without a `gemini-5h` bucket) are evaluated strictly against `EffectiveWeeklyThreshold()` across `BuildAccountViewsForPool`, `ComputePoolWindowThresholds`, `EvaluateAutoSwitchTriggerWithContext`, `isAboveFallbackFloor`, `computeSmartMetricsAt`, and Control Center UI quota bars/badges.
- **Active-Session Tier Evacuation, Manual Switch Guard & Primer (`booster/internal/switcher/engine.go`, `primer.go`):**
  - `SwitchManual(ctx, targetEmail)`: reject manual target switch when `!cfg.IsTierEnabled(resolvedTier)` with a clear Vietnamese message instructing the user to re-enable that tier group.
  - Add `Engine.EvacuateIfActiveTierDisabled(ctx context.Context) (bool, string, error)`: safely evacuates the currently active IDE account onto the #1 eligible enabled-tier backup when the active account's tier group is disabled in `Config` (requiring live Cloud Code confirmation when `observedPaidInSession` was set on a suspected `FREE` account, plus live `language_server` `ClassifyLivePaidTier` / `HasClaudeQuota` anti-false-FREE checks).
  - In `EvacuateIfActiveDowngraded` and `executePreparedSwitchLocked`: clear `observedPaidInSession` up front once `FREE` is confirmed so `WatchLoop` never enters a repeated 3-second polling loop when no above-threshold paid backup exists.
  - In `Engine.Run` (`WatchLoop`):
    - When `cfg.IsTierEnabled(TierGroupFree)` is `true` (default), do NOT forcibly evacuate active `FREE` sessions via `EvacuateIfActiveDowngraded`!
    - When `!cfg.IsTierEnabled(TierGroupFree)`, preserve the 2-poll `freeConfirmInFlight` / `freeConfirmedReady` Cloud Code confirmation before calling `EvacuateIfActiveDowngraded`.
    - When the active account resolves to a non-`FREE` tier whose group is disabled (`!cfg.IsTierEnabled(activeTier)`), trigger `EvacuateIfActiveTierDisabled`.
  - In `FindProactiveUltraCandidate` / `PromoteToUltraIfPreferred`: require `cfg.IsTierEnabled(TierGroupUltra)`.
  - In `PrimeUntouchedTimers` (`primer.go`): keep `isPaidEligibleForPrime(q)` excluding `FREE` (`tok-free` never primed) and additionally require `cfg.IsTierEnabled(q.Tier)` so disabled paid tiers are not primed.
  - In `VerifyAndHydrateImportedAccount`: enforce `!cfg.IsTierEnabled(q.Tier)` across both `200 OK` and `403 VALIDATION_REQUIRED` (`ErrQuotaForbidden`) responses, preserving resolved `q.Tier` for `VerifyRequired` imports when `proOnly == false`.
- **Browser Profile Scanner Tier Sync (`booster/internal/browserscan/scanner.go`, `booster/cmd/as-oauth-booster/main.go`):**
  - Add optional `Config *switcher.ConfigStore` to `browserscan.ScannerConfig` and wire `Config: cfgStore` in `main.go`.
  - Add `Scanner.isTierAllowed(tier string) bool` and `Scanner.isCandidateCurrentlySkipped(verdict, detectedTier)`: when `sc.cfg.Config == nil`, preserve legacy `tier == "PRO" || tier == "ULTRA"` behavior for standalone callers; when `sc.cfg.Config != nil`, delegate to `sc.cfg.Config.Get().IsTierEnabled(tier)` and dynamically re-rank / re-count previously skipped candidates in `Status()`, `Scan()`, and `CandidateEmailsBySignal()`.
  - Update `Scan` (re-checking previously `skipped_free`/`skipped_tier` cached entries when `isTierAllowed` is now `true` and `auxTokens[em]` is present) and `ProbeEmails` (including `VerifyRequired` accounts belonging to enabled tiers) so enabled `FREE` and `PRO_TRIAL` profiles can be probed and imported seamlessly while disabled tiers record a clear disabled-tier skip note.

## API / Interface Contracts
- `GET /api/switcher/config` & `GET /api/status` (`.switcher.config`) — Returns `{ ..., "allow_ultra": true, "allow_pro": true, "allow_trial": true, "allow_free": true, "tiers_configured": true }`.
- `POST /api/switcher/config` — Accepts optional patch fields `{"allow_ultra": bool, "allow_pro": bool, "allow_trial": bool, "allow_free": bool}` (setting `TiersConfigured = true`); when `AutoSwitchEnabled` is true and any tier is disabled, triggers background `EvacuateIfActiveTierDisabled` (plus `PromoteToUltraIfPreferred` when `PreferUltra && AllowUltra`).
- Control Center UI (`booster/internal/server/ui/index.html`):
  - Adds `.cfg-tier-bar` with 4 accessible toggle chips (`#cfgAllowUltra`, `#cfgAllowPro`, `#cfgAllowTrial`, `#cfgAllowFree`) + live per-tier counts + all-tiers-off warning banner.
  - Renders `⏸️ Đã tắt gói <TIER>` + dimmed row + disabled `Tắt gói` button on `skip_reason === "tier_disabled"`, updates `○ FREE` badge tooltip, removes false `⏳ Đang sơ tán khỏi Free...` when `allow_free` is enabled, unchecks `#chkImportProOnly` by default, and updates Browser Scan action labels for `FREE` profiles.

## Commands & Verification Strategy
- **Build / Typecheck:** `go generate ./cmd/as-oauth-booster && go build -trimpath -ldflags="-s -w -H=windowsgui" -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster` (from `booster/`)
- **Test:** `go test -count=1 ./...` (from `booster/`)
- **Lint:** `go vet ./...` (from `booster/`)

## Risks & Mitigations
- **Risk:** Partial Go `switcher.Config{QuotaThreshold: 0.20}` struct literals in existing unit tests having zero-value `false` for `Allow*` booleans.
  - **Mitigation:** Pair `AllowUltra/AllowPro/AllowTrial/AllowFree` with `TiersConfigured bool` so uninitialized struct literals treat all 4 tiers as enabled while explicit config updates (`TiersConfigured: true`) honor even an all-false state.
- **Risk:** Clobbering uncommitted `SDD 048` changes or interrupting the user's running `Antigravity.exe` / Chrome session during hot-deploy.
  - **Mitigation:** Make surgical edits preserving every `SDD 048` hunk, never touch `Antigravity.exe`, `language_server*.exe`, port `9222`, or default browser `User Data`, and restart only `AGY-OAuth-Booster.exe` in Session 1 with `--production --no-browser`.
