# Plan: Account Verify Detection And Launcher

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.24+ standard library + Vanilla HTML/CSS/JS Control Center (`embed.FS`). Zero external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/switcher/quota.go`: `AccountQuota`, `FetchAccountQuotaNoSave`, `SaveToDisk`, `HydrateFromDisk`.
  - `booster/internal/switcher/sorter.go`: `Candidate`, `BuildAccountViewsForPool`.
  - `booster/internal/browserscan/scanner.go`: `Scanner`, `specByEm`, `profByEm`, `OpenProfileURL`.
  - `booster/internal/server/server.go` & `booster/internal/server/ui/index.html`: HTTP API mux, `openBrowser` fallback, Control Center table & actions.

## Architecture & Data Model
1. **Official `ValidationURL` Extraction & Domain Allowlist (`booster/internal/switcher/quota.go` & `sorter.go`):**
   - Add `ValidationURL string` (`json:"validation_url,omitempty"`) to `AccountQuota`, `Candidate`, and quota disk log (`logEntry`).
   - Helper `extractGoogleValidationURL(caIneligibleURL string, errBody []byte) string`:
     - Parses `error.details[].metadata.validation_url` and `error.details[].links[].url` from `403` JSON body, falling back to `loadCodeAssist.ineligibleTiers[].validationUrl`.
     - Validates URL starts with `https://` and host ends with `.google.com` or equals `google.com` (defaulting to `https://accounts.google.com/` only if Google returned `VALIDATION_REQUIRED` without a URL).
   - Propagate `q.ValidationURL` into `Candidate.ValidationURL` in `BuildAccountViewsForPool` (`sorter.go`).
2. **Matching Browser Profile Opener for Connected Accounts (`booster/internal/browserscan/scanner.go`):**
   - Record `sc.specByEm[em] = found.spec` and `sc.profByEm[em] = found.profileDir` for **all** discovered accounts (including `connected[em]` accounts!) during `Scan()`.
   - Add `sc.OpenURLForEmail(ctx context.Context, email string, targetURL string) (browserName string, profileDir string, matched bool, err error)`:
     - Checks cached `specByEm[em]`; if absent, performs a fast local profile metadata scan across installed browsers (`discoverAccountProfile(em)`) without heavy 64MB History reads so click latency is `< 30ms`!
     - Calls `sc.cfg.OpenProfileURL(spec, profileDir, targetURL)` when matched.
3. **Verify Endpoint & Post-Verify Auto-Unlock Watcher (`booster/internal/server/server.go`):**
   - `POST /api/switcher/open-verify` — Request `{"email": "..."}`:
     1. Calls `s.switcherEngine.RefreshQuotas(ctx, email)` (`12s` timeout) to fetch a fresh `plt=...` `validation_url` AND check if the account is already unlocked!
     2. Reads `q, ok := s.switcherEngine.GetAccountQuota(email)`:
        - If `ok && !q.IsForbidden`: triggers background `PrimeUntouchedTimers` (if `AutoPrimeTimers` enabled) and returns `200 OK` `{"already_verified": true, "email": email, "tier": q.Tier}`!
     3. Resolves `verifyURL := q.ValidationURL` (fallback `https://accounts.google.com/AccountChooser?Email=<email>`).
     4. Calls `s.browserScanner.OpenURLForEmail(ctx, email, verifyURL)` if `browserScanner != nil`; if not matched in any Chromium profile, falls back to `s.openBrowser(verifyURL)`.
     5. Spawns a lightweight background watcher goroutine (`poll every 6s` up to `90s`): as soon as `RefreshQuotas(pCtx, email)` succeeds (`!q.IsForbidden`), triggers `PrimeUntouchedTimers` and exits early so UI automatically flips to `100%`!
     6. Returns `200 OK` `{"opened": true, "email": email, "browser_name": bName, "profile_dir": pDir, "matched_profile": matched, "validation_url": verifyURL}`.
4. **Control Center UI Integration (`booster/internal/server/ui/index.html`):**
   - Summary badge includes `X Cần Verify` when `verifyCnt > 0`.
   - For `isVerifyReq` rows:
     - `Gemini` & `Claude·GPT` cells display `<span style="color:#fbbf24;font-size:11.5px;font-weight:600;">🔐 Bấm "Mở Verify" để mở khóa 100%</span>` instead of misleading `0%` / `100%` bars.
     - Primary action button in `Thao tác` renders **`🔐 Mở Verify`** (`class="btn-primary"`, amber/gold accent) calling `openVerifyAccount(email, this)` with toast feedback showing exact `Browser · Profile` opened and enabling fast poll while waiting for unlock!

## API / Interface Contracts
- `POST /api/switcher/open-verify` — Request `{"email":"user@example.com"}` | Response `{"opened":true,"already_verified":false,"email":"...","browser_name":"Google Chrome","profile_dir":"Profile 36","matched_profile":true}` | Errors `400 / 405 / 503`.

## Commands & Verification Strategy
- **Build / Typecheck:** `cd booster && go build -ldflags="-s -w" -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **Test:** `cd booster && go test ./...`
- **Lint:** `cd booster && go vet -unsafeptr=false ./...`

## Risks & Mitigations
- **Risk:** Stale `plt=...` token in cached `validation_url` failing when clicked minutes later.
  - **Mitigation:** `/api/switcher/open-verify` always executes a live single-account `RefreshQuotas(ctx, email)` right at click time to obtain a freshly minted `validation_url` (or detect immediate unlock).
