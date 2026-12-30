# Plan: Detect And Report Tos Restricted Accounts

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Pure Go `1.25.7` standard library (`net/http`, `encoding/json`, `sort`, `sync`, `strings`) + Vanilla HTML/CSS/JS embedded UI (`0` new external dependencies).
- **Existing Modules / Schemas:**
  - `booster/internal/switcher/sorter.go` — `AccountQuota` (already owns `IsForbidden bool`, `TosBlocked bool`, `ErrorMessage string`, `ValidationURL string`), `Candidate`, `BuildAccountViewsForPool`, `ComputePoolTotals`.
  - `booster/internal/switcher/quota.go` — `FetchAccountQuotaNoSave`, `postCloudCode`, `sanitizeGoogleValidationURL`, `extractGoogleValidationURL`, `UpdateFromLiveSummaryWithFallbackTier`, `SaveToDisk`, `HydrateFromDisk`.
  - `booster/internal/switcher/primer.go` — `PrimeAccountPool`, `isEligibleForWeeklyPrime`, `isEligibleFor5hPreWarm`.
  - `booster/internal/switcher/engine.go` — `EngineStatus`, `StatusAndActiveSummaryBounded`, `WatchLoop`, `EvacuateIfActiveDisabled`, `recordProxyStepFailure`, `handleProxyStepFailover`.
  - `booster/internal/ccpaproxy/proxy.go` — `peekResponseBody` on `403` upstream generation/stream failures (`failoverFn`).
  - `booster/internal/browserscan/scanner.go` — `skipped_forbidden` verdict caching during local token & browser OAuth probes.
  - `booster/internal/server/server.go` & `booster/internal/server/ui/index.html` — `/api/status`, `/api/switcher/refresh-quota`, `/api/switcher/open-verify`, `#accountsTable`, `sortAccountRowsForDisplay`.

## Architecture & Data Model
1. **Zero-Token Concurrent ToS Gate Probe & Unified 403 Classifier (`quota.go`, `primer.go`):**
   - Empirically verified on Google Cloud Code (`daily-cloudcode-pa.googleapis.com`): ToS-restricted accounts (`TOS_VIOLATION`) still return `HTTP 200 OK` on `:loadCodeAssist`, `:retrieveUserQuotaSummary`, and `:fetchAvailableModels`, while `:onboardUser` (called with omitted `tierId`: `{"cloudaicompanionProject": projectID, "metadata": {"ideType": "ANTIGRAVITY", "platform": "WINDOWS_AMD64", "pluginType": "GEMINI"}}`) burns `0` tokens / `0.00%` quota, returns `HTTP 400 INVALID_ARGUMENT` on healthy accounts, and deterministically returns `HTTP 403 PERMISSION_DENIED` with `reason: "TOS_VIOLATION"` and `metadata.appeal_url: "https://antigravity.google.com/appeal"` on ToS-restricted accounts.
   - Run `:onboardUser` concurrently inside `FetchAccountQuotaNoSave`'s `sync.WaitGroup` alongside `:loadCodeAssist` and `:retrieveUserQuotaSummary` (`0ms` extra serial latency; retries once on `401` refresh).
   - Add `classifyCloudCodeForbiddenError(errBody []byte, caFallbackURL string) (statusLabel string, isTos bool, actionURL string, errSummary string)`:
     - Detects `TOS_VIOLATION`, `VIOLATION OF TERMS OF SERVICE`, `SUBMIT AN APPEAL`, `ACCESS TO GOOGLE ANTIGRAVITY HAS BEEN RESTRICTED`, or `metadata.appeal_url`/`appealUrl` -> `("TosRestricted", true, appealURL, summary)` (defaulting `appealURL` to `https://antigravity.google.com/appeal`).
     - Detects `VALIDATION_REQUIRED` / `VERIFY YOUR ACCOUNT` -> `("VerifyRequired", false, validationURL, summary)`.
     - Otherwise -> `("Forbidden", false, "", summary)`.
   - Preserve resolved subscription `Tier` (`PRO` / `ULTRA` / `PRO_TRIAL` / `PLUS` / `FREE`) from `:loadCodeAssist` / `cred.Tier` / `:fetchAvailableModels` when storing `TosRestricted` in `QuotaStore`.
   - In `PrimeAccountPool`, short-circuit immediately on `HTTP 403` from `:generateContent`, classify ToS/Verify, persist to `QuotaStore`, and return `ErrQuotaForbidden`.
2. **Real-Time Proxy `tos_403` Failover & Active-Account Evacuation (`proxy.go`, `engine.go`, `split_pool.go`):**
   - In `ccpaproxy/proxy.go`, inspect `errSample` on `HTTP 403` via `isTosViolationPayload(errSample)` and emit `tos_403` (instead of generic `forbidden_403`).
   - In `engine.go`, update `recordProxyStepFailure` (and `split_pool.go` `handleProxyPoolFailover`) to accept `baseReason`: when `tos_403`, immediately persist `TosBlocked: true, IsForbidden: true, Status: "TosRestricted", ValidationURL: "https://antigravity.google.com/appeal"` so neither `UpdateFromLiveSummaryWithFallbackTier` nor background `RefreshQuotas` ever clears the flag.
   - Add `EvacuateIfActiveTosRestricted(ctx, email)` and trigger it in `WatchLoop` (when `AutoSwitchEnabled && !manualGrace && (actQ.TosBlocked || actQ.Status == "TosRestricted")`) as well as evacuating any invalid split Claude slot after `RefreshQuotas`.
3. **Candidate Schema, Absolute-Bottom Ranking & Engine Summary (`sorter.go`, `engine.go`):**
   - Extend `Candidate` with `TosBlocked bool` (`json:"tos_blocked,omitempty"`) and `ErrorMessage string` (`json:"error_message,omitempty"`).
   - Set `QuotaStatus = "TosRestricted"` and `SkipReason = "tos_restricted"` whenever `q.TosBlocked || strings.EqualFold(q.Status, "TosRestricted")` (even when `cred.Status == "off"`).
   - In `BuildAccountViewsForPool`, sort `isTosRestrictedCandidate` to the **absolute tail** of the slice — below all `Eligible == true` rows AND below all other `Eligible == false` rows (including `status == "off"` disabled accounts).
   - Populate `TosRestrictedCount int` and `TosRestrictedEmails []string` on `EngineStatus`.
4. **Control Center Red Highlight, Top Alert Banner & Appeal Launcher (`server.go`, `scanner.go`, `ui/index.html`):**
   - Update `/api/switcher/refresh-quota` and `/api/switcher/open-verify` to return `tos_blocked` and `error_message`, opening `https://antigravity.google.com/appeal` on the matched browser profile.
   - Update `browserscan/scanner.go` to tag ToS-restricted profiles clearly (`ToS 403`).
   - In `ui/index.html`:
     - Keep `isTosRestrictedRowJs(a)` at the very bottom in `sortAccountRowsForDisplay` (both default view and column-sorted views).
     - Style `tr.tos-restricted-row` with crimson row highlight and bright red text (`#f87171`) on `#` and `.col-email` (exempt from `.disabled-row` opacity dimming even when `status === 'off'`), explicit `🚫 Vi phạm ToS · Khóa AGY` badges, `#tosRestrictedBanner` listing count + emails at the top of the Accounts card, and 1-click `📨 Kháng nghị ↗` (`openAppealAccount`).

## API / Interface Contracts
- `GET /api/status` — `switcher.tos_restricted_count: int`, `switcher.tos_restricted_emails: string[]`, and per-account `accounts[i].tos_blocked: bool`, `quota_status: "TosRestricted"`, `skip_reason: "tos_restricted"`, `validation_url: "https://antigravity.google.com/appeal"`, `error_message: string`.
- `POST /api/switcher/refresh-quota` — Request `{"email": "..."}` | Response `200 {"updated": 1, "email": "...", "tier": "PRO", "quota_status": "TosRestricted", "is_forbidden": true, "tos_blocked": true, "validation_url": "https://antigravity.google.com/appeal", "error_message": "..."}`.
- `POST /api/switcher/open-verify` — Request `{"email": "..."}` | Response `200 {"opened": true, "already_verified": false, "tos_blocked": true, "quota_status": "TosRestricted", "target_url": "https://antigravity.google.com/appeal", ...}`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./cmd/as-oauth-booster`
- **Test:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/switcher/... ./internal/server/... ./internal/browserscan/... ./internal/ccpaproxy/...`
- **Lint:** `go vet -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./...`

## Risks & Mitigations
- **Risk:** `:onboardUser` returning an unrelated non-ToS `403` on a custom GCP project while `:retrieveUserQuotaSummary` returns `200 OK`.
  - **Mitigation:** When `:retrieveUserQuotaSummary` succeeds (`200 OK`), only mark the account restricted from `:onboardUser` / `:loadCodeAssist` `403` when `classifyCloudCodeForbiddenError` positively matches `TosRestricted` or `VerifyRequired`.
- **Risk:** `.disabled-row` CSS dimming `status="off"` ToS accounts so red text loses contrast.
  - **Mitigation:** Assign `tos-restricted-row` precedence over `disabled-row` and render `#` + `.col-email` in high-contrast `#f87171` bold text.
