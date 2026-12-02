# Plan: Live Tier Sync And Disabled Quota Refresh

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.24+ standard library + Vanilla HTML/CSS/JS Control Center (`embed.FS`). Zero external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/vault/store.go`: `MultiStore`, `ListAccountCredentials`, `Inspect`, `SaveAuthenticatedAccount`, `SetAccountStatus`.
  - `booster/internal/switcher/quota.go`: `FetchAccountQuotaNoSave`, `normalizeTierName`, `HydrateFromDisk`, `SaveToDisk`.
  - `booster/internal/switcher/sorter.go`: `BuildAccountViewsForPool`, `RankCandidatesForPoolAndModels`.
  - `booster/internal/switcher/engine.go`: `RefreshQuotas`, `executeParallelRefreshBatch`, `EvacuateIfActiveDisabled`, `Run`.
  - `booster/internal/server/ui/index.html`: Control Center table & summary header badges.

## Architecture & Data Model
1. **Accurate Live Tier Classification & Free-Pool Handling (`booster/internal/switcher/quota.go`):**
   - Refine `normalizeTierName(name, id)`:
     - Check `"ULTRA"` first -> `"ULTRA"`.
     - Check `"FREE"`, `"STARTER"`, `"PLUS"` (`g1-plus-tier` receives Antigravity Starter Quota per Google's own eligibility payload) -> `"FREE"`.
     - Check `"PRO"`, `"STANDARD"`, `"ENTERPRISE"` -> `"PRO"`.
   - In `FetchAccountQuotaNoSave`:
     - Do not let stale `cred.Tier` override a valid `loadCodeAssist` response; if `caStatus == 200` and `PaidTier == nil && CurrentTier != nil`, derive `tier` from `CurrentTier`.
     - When `tier == "FREE"` and `!hasCwk && !hasCfh`, set `cwk = 0.0, cfh = 0.0, HasClaudeQuota = false` (instead of fake `1.0` default) and `MinModelFraction = minGem` so `FREE` accounts never display fake `100%` Claude·GPT bars.
   - Mirror the same `tier == "FREE" && !hasClaude` rule in `HydrateFromDisk()`.
2. **Atomic Tier & Project Sync in `MultiStore` (`booster/internal/vault/store.go`):**
   - Fix `Inspect()` so when iterating multiple records or updated `SavedAt`, `cur.Tier` updates to the newest `SavedAt`'s `tier` (not only when `cur.Tier == ""`).
   - Add `MultiStore.UpdateAccountTierAndProject(email, tier, projectID string) (bool, error)`:
     - Scans store JSON files for `email`; if `tier` (or non-empty `projectID`) differs from the stored JSON values, updates `"tier"` and `"project_id"` and bumps `"saved_at"` atomically while **preserving `"status"` (`"on"` / `"off"`) and `token_data` untouched**. Returns `changed == true` only when an actual change occurred (avoiding unnecessary disk writes when tier is unchanged).
3. **Full Quota + Tier Refresh for BOTH `"on"` and `"off"` Accounts (`booster/internal/switcher/engine.go`):**
   - In `RefreshQuotas` (both single-account `target != ""` and batch `executeParallelRefreshBatch`):
     - Execute `FetchAccountQuotaNoSave` for **every** account regardless of `c.Status == "on"` or `c.Status == "off"`!
     - In `makeRefresher`: preserve the latest known `Tier` (`firstNonEmpty(liveTier, cred.Tier)`) and always preserve `Status: "off"` when `c.Status == "off"`.
     - Immediately after `FetchAccountQuotaNoSave` succeeds (`q, fErr`), call `e.syncAccountTierToStore(c, q)` which calls `UpdateAccountTierAndProject(c.Email, q.Tier, q.ProjectID)` whenever `q.Tier` or `q.ProjectID` differs from `c.Tier` / `c.ProjectID`.
4. **Candidate Ranking, Live Tier Precedence & Active Free Evacuation (`booster/internal/switcher/sorter.go` & `engine.go`):**
   - In `BuildAccountViewsForPool` (`sorter.go`):
     - Prefer live `q.Tier` whenever `hasQ && strings.TrimSpace(q.Tier) != ""` (`tier = q.Tier`), falling back to `c.Tier` only when `QuotaStore` has no entry yet!
     - Mark `FREE` accounts ineligible for Paid pool rotation (`case tier == "FREE": cand.Eligible = false; cand.SkipReason = "free_tier"`) when at least one paid `PRO`/`ULTRA` account exists in the store (preventing auto-switch from ever downgrading an active `Gemini 4 Neon/Carbon` or `Claude` session onto a `FREE` account, while keeping backward compatibility if a user ONLY has `FREE` accounts).
   - In `Engine.Run`: if the currently active IDE account is detected as `q.Tier == "FREE"` while eligible `PRO`/`ULTRA` candidates exist, automatically evacuate to the top `PRO`/`ULTRA` candidate (`EvacuateIfActiveDowngraded`).
5. **Control Center UI Visual Clarity (`booster/internal/server/ui/index.html`):**
   - Update `#summaryBadge` to show exact live counts: e.g. `20 PRO · 4 FREE` (when any `FREE` account is present).
   - Render distinct tier badges in `Gói` column (`FREE ⬇️` in red `badge-danger`, `PRO` in sky/bold, `ULTRA` in purple/accent).
   - Render `Không hỗ trợ (Gói Free)` in the `Claude·GPT` column for `FREE` accounts lacking Claude quota instead of misleading `100%` bars, and append a `⬇️ Rớt FREE` badge in `Trạng thái` so downgraded accounts are unmistakable whether `Bật` or `Đã tắt`.

## API / Interface Contracts
- `MultiStore.UpdateAccountTierAndProject(email, tier, projectID string) (bool, error)`
- Existing `/api/status` and `/api/switcher/refresh-quota` automatically return live updated `tier` on both `accounts` (vault summary) and `switcher.accounts` (ranked candidates, including `"off"` accounts).

## Commands & Verification Strategy
- **Build / Typecheck:** `cd booster && go build -ldflags="-s -w" -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **Test:** `cd booster && go test ./...`
- **Lint:** `cd booster && go vet -unsafeptr=false ./...`

## Risks & Mitigations
- **Risk:** Refreshing `"off"` accounts accidentally flipping their `"status"` back to `"on"`.
  - **Mitigation:** Dedicated unit test asserts `"status": "off"` remains `"off"` across both OAuth token refresh (`makeRefresher`) and `UpdateAccountTierAndProject` (`PRO -> FREE`).
- **Risk:** Breaking a setup where a user intentionally tests only `FREE` accounts.
  - **Mitigation:** `BuildAccountViewsForPool` only marks `FREE` accounts `SkipReason = "free_tier"` when the account pool contains at least one `PRO`/`ULTRA` account.
