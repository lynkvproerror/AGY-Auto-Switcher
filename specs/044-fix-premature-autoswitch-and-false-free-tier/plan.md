# Plan: Fix Premature Autoswitch And False Free Tier

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Go standard library (`net/http`, `context`, `sync`, `time`, `math`, `encoding/json`) within module `as-oauth-booster` (`booster/go.mod`) — zero new external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/idlegate/ls_rpc.go`: `QueryUserStatusSummaryRPC`, `UserQuotaCreditsSummary`, `sharedRPCHTTPClient`, `postConnectRPC`.
  - `booster/internal/switcher/quota.go`: `QuotaStore.FetchAccountQuotaNoSave`, `QuotaStore.UpdateFromLiveSummary`, `normalizeTierName`, `classifyExplicitPaidIneligibleTier`.
  - `booster/internal/switcher/engine.go`: `EvaluateAutoSwitchTriggerWithContext`, `ComputeAdaptiveSwitchPlan`, `ComputeContextTokenHeadroom`, `FindProactiveUltraCandidate`, `EvacuateIfActiveDowngraded`, `EvacuateIfActiveDisabled`, `PromoteToUltraIfPreferred`, `executePreparedSwitchLocked`, `Engine.Run`.
  - `booster/internal/switcher/sorter.go`: `RankCandidatesForPoolAndModels`, `isUltraTier`, `effectiveTierRank`.
- **Shared Utilities:** `ParseResetTimestamp`, `IsLastMileDrainWindowAt`, `ResolveEffectivePool`, `gen_rsrc.go` (`go generate ./cmd/as-oauth-booster`).

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - All existing public signatures (`EvaluateAutoSwitchTrigger*`, `RankCandidates*`, `BuildAccountViews*`, `EvacuateIfActiveDowngraded`, `QueryUserStatusSummaryRPC`) remain 100% backward-compatible.
  - Genuine `PRO`/`PRO_TRIAL -> FREE` downgrades (only `gemini-weekly` bucket, no `gemini-5h`, no `Claude·GPT` buckets) and `403 VALIDATION_REQUIRED` Free accounts (`paidTier: null`, `ineligibleTiers` only `free-tier`) still resolve `Tier = "FREE"` on refresh.
  - Existing `PRO` 5h mega-context protection (`TestLargeContextHeadroom_RaisesThresholdAndLastMileFloorFor430kTokens`), multi-subagent Last-Mile cushion (`TestLastMileDrain_SubagentHeadroomAndProactiveRescue`), and `PreferUltra` hysteresis (`TestPreferUltra_ProactivePromotionAndAntiPingPong`) pass unchanged without modifying any existing test.
  - Chrome CDP `sync_family` remains `false` by default on Refresh-All; `AGY-OAuth-Booster.exe` preserves embedded `.syso` icon/manifest and `-H=windowsgui` (`IMAGE_SUBSYSTEM_WINDOWS_GUI = 2`).
- **Structural Changes:**
  1. **`idlegate/ls_rpc.go`**: Raise `sharedRPCHTTPClient.Timeout` from `1.5s` to `10s` so per-call `ctx` deadlines (`2s..4s` in `DefaultTryHotSwapLanguageServer`) are never truncated; extract `UserTierID` and `UserTierName` (prioritizing paid `paidTier`/`userTier` over `free-tier` `currentTier`) into `UserQuotaCreditsSummary`; exclude `cfg.Disabled` and `*-disabled` model entries from `MinModelFraction` / `GeminiMinFraction` / `ClaudeMinFraction`.
  2. **`switcher/quota.go`**: Add `ClassifyLivePaidTier(name, id)`; refactor `loadCodeAssist` parsing into a reusable closure so the `!hasWk && !hasFh` retry at line 912 re-parses `caResp` whenever `liveTier == "" || liveTier == "FREE"`; cross-check `liveTier == "FREE"` (covering both Shape A `paidTier: free-tier` and Shape B `paidTier: null, currentTier: free-tier`) against paid bucket evidence (`hasClaude || hasFh || Carbon/Neon`), performing one confirmation `loadCodeAssist` re-probe and falling back to known paid tier (`ULTRA`/`PRO`/`PRO_TRIAL`) with `TierVerified = false` when contradicted; heal unverified RAM `FREE` in `UpdateFromLiveSummary` when live `sum.UserTier` confirms a paid tier.
  3. **`switcher/engine.go` & `switcher/sorter.go`**:
     - Introduce `ComputePoolWindowThresholds` separating `weeklyThreshold` (anchored to `cfg.QuotaThreshold`, lowered only during `<6h` Last-Mile Weekly Drain via `min(base, min(0.22, 0.06+concurrencyHeadroom))`, never inflated above `base`) from `fiveHourThreshold` (full single-turn context & concurrency headroom on `PRO`, proportionally scaled `0.25x` on `ULTRA` 5h).
     - Update `EvaluateAutoSwitchTriggerWithContext` to attribute `sum`'s combined `min(wk, 5h)` fraction accurately (never mistaking a `24%` Weekly bottleneck for a `24%` 5h drop when Cloud Code `5h` is `80%`, and ignoring mismatched-email post-HotSwap RAM summaries).
     - Update `FindProactiveUltraCandidate` (`minUltraWkRunway = base + 0.08`, `minUltra5hRunway = req5hThr + 0.08`) and `Engine.rankCandidates` (preferring candidates above their live runtime `(wkThr, fhThr)` exit thresholds to eliminate Ping-Pong).
     - Fix `Engine.Run` to key `8s` vs `25s` active quota polling and `maxCtxTokens` lookups off real active agent/subagent turns (`ActiveAgentCount > 0 || ActiveSubagentCount > 0 || ActiveTurnCount > 0`) rather than `GateLocked`; skip tick actions while `state == StateSwitching || StateWaitingIdle`; require 2 consecutive fresh Cloud Code polls confirming `FREE` (with no live paid `UserTier` or Claude quota) before firing `EvacuateIfActiveDowngraded`; guard `EvacuateIfActiveDisabled`, `EvacuateIfActiveDowngraded`, and `PromoteToUltraIfPreferred` with `autoMu.TryLock()` and `90s` contexts; update `lastSwitchedAt` before transitioning state back to `StateIdle`, and roll back `pinnedEmail` + WinCred on mid-switch failure/timeout.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - False `ULTRA -> FREE` evacuations under degraded `loadCodeAssist`: `multiple per day` -> `0`.
  - Premature `ULTRA` auto-switches when `Weekly = 24.2% > 10%` threshold: `continuous ping-pong` -> `0` (switches only at `<= 10%` Weekly or genuine 5h threshold).
  - Idle `loadCodeAssist` background poll interval with open child shells (`0` running agents): `8s` (10,800/day) -> `25s` (3,456/day, `-68%`).
- **Rollback Plan:** Revert changes to `ls_rpc.go`, `quota.go`, `engine.go`, `sorter.go` via `git checkout` and rebuild `AGY-OAuth-Booster.exe`.

## Commands & Verification Strategy
- **Build / Typecheck:** `cd booster && go generate ./cmd/as-oauth-booster && go build -trimpath -ldflags="-s -w -H=windowsgui" -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **Test:** `cd booster && go test -count=1 ./...`
- **Lint:** `cd booster && go vet ./...`

## Risks & Mitigations
- **Risk:** Blocking legitimate `PRO -> FREE` downgrades or `403 VerifyRequired` Free classification.
  - **Mitigation:** Cross-check rejects `FREE` only when `retrieveUserQuotaSummary` returns HTTP 200 with explicit paid buckets (`hasClaude || hasFh || Carbon/Neon`) or live `language_server` `GetUserStatus.userTier` reports a paid tier; genuine `FREE` accounts (only `gemini-weekly`, or `403` with `free-tier` `ineligibleTiers`) still classify as `FREE` immediately.
- **Risk:** Breaking existing `PRO` 5h large-context or Last-Mile multi-subagent tests.
  - **Mitigation:** Keep full `PRO` 5h context headroom and `min(base, 0.06+concurrencyHeadroom)` Last-Mile Weekly floor intact, verified by running the entire existing test suite unmodified.
