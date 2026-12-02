# Plan: Pro Trial Jio Detection And Verify Badge

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.24+ standard library + Vanilla HTML/CSS/JS Control Center (`embed.FS`). Zero external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/switcher/quota.go`: `FetchAccountQuotaNoSave`, `normalizeTierName`, `HydrateFromDisk`, `SaveToDisk`.
  - `booster/internal/switcher/sorter.go`: `AccountQuota`, `SupportsRequiredModels`, `tierRank`, `BuildAccountViewsForPool`, `RankCandidatesForPoolAndModels`.
  - `booster/internal/switcher/primer.go`: `isPaidEligibleForPrime`.
  - `booster/internal/oauthflow/flow.go` & `booster/internal/switcher/engine.go`: `VerifyAndHydrateImportedAccount`.
  - `booster/internal/server/ui/index.html`: Control Center table & summary badges.

## Architecture & Data Model
1. **Deterministic `PRO_TRIAL` & `VerifyRequired` Classification (`booster/internal/switcher/quota.go`):**
   - Extend `rawTier` in `FetchAccountQuotaNoSave` to also unmarshal `UpgradeSubscriptionText string` (`json:"upgradeSubscriptionText"`).
   - Update `normalizeTierName`: if `name + id + upgradeText` contains `"TRIAL"`, return `"PRO_TRIAL"`.
   - In `parseBuckets`: also capture `gemGroupDesc` (`Groups[i].Description` for `"Gemini Models"`).
   - Dual-signal `PRO_TRIAL` promotion/detection: even when a `loadCodeAssist` replica returns generic `"Google AI Pro"` (`tier == "PRO"`), if `retrieveUserQuotaSummary` returns `200 OK` with `hasWk && hasFh` (`5h` window present, unlike `FREE`), `!hasCwk && !hasCfh` (no Claude·GPT group), and `gemGroupDesc != ""` lacking `"carbon"` and `"neon"` (only `"Gemini 4 Hydrogen"`), classify `tier = "PRO_TRIAL"`.
   - For `tier == "PRO_TRIAL"` when `!hasClaude`: set `cwk = 0.0, cfh = 0.0, HasClaudeQuota = false` (same in `HydrateFromDisk` & `SaveToDisk`) so `PRO_TRIAL` never shows fake `100%` Claude bars.
   - For `statusCode == http.StatusForbidden` (`403`): if response body contains `"VALIDATION_REQUIRED"` or `"Verify your account"`, set `Status = "VerifyRequired"` (distinguishing temporary Google account verification challenges from permanent 403 bans).
2. **Tier Hierarchy & Model Cohort Protection (`booster/internal/switcher/sorter.go`, `primer.go`, `engine.go`):**
   - Update `tierRank`:
     - `ULTRA` / `ENTERPRISE` -> `4`
     - `PRO` / `STANDARD` -> `3`
     - `PRO_TRIAL` -> `2`
     - `FREE` -> `1`
     So full Paid `PRO` (`3`) always ranks strictly ahead of `PRO_TRIAL` (`2`)!
   - In `AccountQuota.SupportsRequiredModels(required []string)`:
     - When `strings.EqualFold(q.Tier, "PRO_TRIAL")`, reject models belonging to `Carbon`, `Neon`, or `Claude` (including known Connect-RPC placeholders `M532..M535` Neon, `M427`/`M437`/`M438` Carbon, `M400..M405` Claude, or model slugs containing `carbon`, `neon`, `claude`, `opus`, `sonnet`).
   - In `BuildAccountViewsForPool`:
     - If `tier == "PRO_TRIAL"` and `(pool == PoolModeClaude || pool == PoolModeBoth)`, mark `cand.Eligible = false; cand.SkipReason = "no_claude_on_trial"` because `PRO_TRIAL` has zero Claude·GPT access!
     - If `q.Status == "VerifyRequired"`, set `cand.SkipReason = "verify_required"`.
   - In `primer.go` (`isPaidEligibleForPrime`) & `engine.go` (`VerifyAndHydrateImportedAccount`): accept `"PRO"`, `"PRO_TRIAL"`, `"ULTRA"` (`PRO_TRIAL` primes Gemini Hydrogen Weekly timer while `HasClaudeQuota == false` naturally skips Claude priming!).
3. **Control Center UI Badges (`booster/internal/server/ui/index.html`):**
   - Header `#summaryBadge`: show e.g. `23 PRO · 1 TRIAL` (or `X PRO · Y TRIAL · Z FREE`).
   - `Gói` column: render `PRO_TRIAL` with a distinct amber badge `<span class="badge badge-warn" title="Gói Pro Trial / Jio — chỉ mở Gemini 4 Hydrogen & Flash (khóa Carbon, Neon, Claude)">PRO · TRIAL</span>`.
   - `Claude·GPT` column: when `(tierNorm === 'PRO_TRIAL' && !a.has_claude_quota)`, render `Không hỗ trợ (Trial)`.
   - `Trạng thái` column: when `a.quota_status === 'VerifyRequired'`, render `<span class="badge badge-warn" title="Tài khoản Pro cần bấm Verify your account trên trình duyệt Google 1 lần để mở lại quota">🔐 Cần Verify Google</span>`.

## API / Interface Contracts
- `Candidate.Tier` & `StoredSummary.Tier`: `"ULTRA" | "PRO" | "PRO_TRIAL" | "FREE"`
- `Candidate.QuotaStatus`: `"VerifyRequired"` when `403 VALIDATION_REQUIRED` is returned by Cloud Code.

## Commands & Verification Strategy
- **Build / Typecheck:** `cd booster && go build -ldflags="-s -w" -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **Test:** `cd booster && go test ./...`
- **Lint:** `cd booster && go vet -unsafeptr=false ./...`

## Risks & Mitigations
- **Risk:** Transiently degraded `retrieveUserQuotaSummary` response misclassifying a real `PRO` account as `PRO_TRIAL`.
  - **Mitigation:** Require explicit `gemGroupDesc` containing `"hydrogen"` while NOT containing `"carbon"` or `"neon"` AND `!hasClaude` (a genuine Paid Pro account's `Gemini Models` description always reads `"Models within this group: Gemini 4 Neon, Gemini 4 Carbon, Gemini 4 Hydrogen"`).
