# Plan: Accurate Account Credits & Dual-Pool Model Quota Switching

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Go 1.24 standard library (`net/http`, `encoding/json`, `strconv`, `sort`, `math`) inside `booster/` (`as-oauth-booster`).
- **Existing Modules / Schemas:**
  - `booster/internal/idlegate/ls_rpc.go` (`UserQuotaCreditsSummary`, `QueryUserStatusSummaryRPC`)
  - `booster/internal/switcher/{config.go,sorter.go,quota.go,engine.go}` (`Config`, `AccountQuota`, `Candidate`, `QuotaStore`, `Engine`)
  - `booster/internal/vault/store.go` (`MultiStore`)
  - `booster/internal/server/{server.go,ui/index.html}` (`Server`, embedded Control Center dashboard)
- **Shared Utilities:** `clampFraction`, `firstNonEmpty`, `writeJSONAtomicFile` in `booster/internal/switcher/`.

## Architecture & Data Model
- **Live Connect-RPC `GetUserStatus` (`booster/internal/idlegate/ls_rpc.go`):**
  - Extend `UserQuotaCreditsSummary` with `ActiveModelID`, `ActiveModelLabel`, `ActiveModelPool` (`"gemini"` | `"claude"`), `ActiveModelFraction`, `HasActiveModelQuota`, `GeminiMinFraction`, `HasGeminiQuota`, `ClaudeMinFraction`, `HasClaudeQuota`, `HasModelQuota`, `AICreditsAmount`, `AICreditsMinUse`, and `HasAICreditsInfo` (retaining `AvailablePromptCredits`, `AvailableFlowCredits`, and `MinModelFraction` for backwards compatibility).
  - Decode `userStatus.userTier.availableCredits` (plus `paidTier` / `currentTier` fallbacks) for `creditType == "GOOGLE_ONE_AI"`, parsing string/int `creditAmount` (`0` when omitted by Proto3 JSON) and `minimumCreditAmountForUsage` (default `50`).
  - Match `cascadeModelConfigData.defaultOverrideModelConfig.modelOrAlias.model` against `clientModelConfigs[]` (`modelOrAlias.model`, `label`, `quotaInfo`), handling Proto3 omitted `remainingFraction` (`0.0` when `resetTime != ""`).
- **Per-Account Cloud Code Quota & Sorter (`booster/internal/switcher/{config.go,quota.go,sorter.go,engine.go}`):**
  - Add `QuotaPoolMode string` (`"auto"`, `"gemini"`, `"claude"`, `"both"`, default `"auto"`) to `switcher.Config`.
  - Add `AICreditsAmount int`, `AICreditsMinUse int`, `ClaudeWeeklyReset string`, and `ClaudeFiveHourReset string` to `AccountQuota`, `Candidate`, and `quota_log.json` persistence (`SaveToDisk` / `HydrateFromDisk`), decoding `GOOGLE_ONE_AI` credits from `/v1internal:loadCodeAssist` (`paidTier.availableCredits` / `currentTier.availableCredits`).
  - Add `ResolveEffectivePool(mode, activeModelPool string) string`, `BuildAccountViewsForPool`, `RankCandidatesForPool`, and `EvaluateAutoSwitchTrigger` so auto-switching and candidate ranking evaluate Gemini (`gemini-weekly` / `gemini-5h`), Claude/3P (`3p-weekly` / `3p-5h`), or Both (`min` across pools) dynamically, while never auto-switching on `AICreditsAmount == 0` when regular subscription model quota is above `QuotaThreshold`.
- **Vault Temp-File Hygiene (`booster/internal/vault/store.go`):**
  - Add `isTemporaryStoreFilename(name)` (`acc_tmp_*`, `*.tmp.*`, `*.tmp`) so `ListAccountCredentials`, `Inspect`, and `SyncExistingAccountsAcrossStores` ignore atomic write temp files, and `CleanupUnauthDrafts` removes stale `acc_tmp_*.json` files when the canonical account file already exists or has no refresh token.

## API / Interface Contracts
- `GET /api/status` — `credits_status` includes `active_model_label`, `active_model_pool`, `active_model_fraction`, `gemini_min_fraction`, `claude_min_fraction`, `ai_credits_amount`, `ai_credits_min_use`; `switcher` includes `effective_pool`, `active_model_label`, `active_model_pool`, and per-account `ai_credits_amount` / `ai_credits_min_use`.
- `POST /api/switcher/config` — Accepts optional `"quota_pool_mode": "auto" | "gemini" | "claude" | "both"` alongside existing fields; returns normalized `switcher.Config`.

## Commands & Verification Strategy
- **Build / Typecheck:** `cd booster && go build -o ..\AGY-OAuth-Booster.exe .\cmd\as-oauth-booster`
- **Test:** `cd booster && go test -v -count=1 ./...`
- **SDD Audit:** `python "%USERPROFILE%\.gemini\config\skills\spec-driven-development\scripts\sdd_helper.py" audit --dir "."`

## Risks & Mitigations
- **Proto3 omitted `0` / `0.0` fields:** Both `creditAmount` (`"0"` omitted) and `remainingFraction` (`0.0` omitted when `resetTime` is non-empty) are explicitly handled and covered by unit tests.
- **Zero overage AI credits on standard Pro accounts:** Standard `g1-pro-tier` accounts have `0` overage `GOOGLE_ONE_AI` credits while still enjoying 100% subscription model quota; removing the legacy `AvailablePromptCredits <= 50` auto-switch check prevents false switching while `QuotaStalled` still catches real `"AI credits balance is too low"` errors immediately.
