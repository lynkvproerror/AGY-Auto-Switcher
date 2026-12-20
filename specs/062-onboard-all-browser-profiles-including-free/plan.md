# Implementation Plan: Onboard All Browser Profiles Including Free (`SDD 062`)

- **Spec:** `specs/062-onboard-all-browser-profiles-including-free/spec.md`
- **Status:** `active`

## 1. Existing Assets & Architecture
- **`booster/internal/browserscan/scanner.go`:**
  - `Scan(ctx)` keeps existing tier-filtered behavior for backward compatibility, delegating to `ScanWithOptions(ctx, ScanOptions{IncludeAllTiers: bool})`.
  - When `opts.IncludeAllTiers` is `true`:
    - Re-evaluates all unconnected browser profiles with auxiliary tokens in `AuxDirs` (even if cached `verdict` was `skipped_free`, `skipped_tier`, or legacy `skipped_forbidden`), saving both `qErr == nil && !q.IsForbidden` AND `isVerifyReq` (`q.Status == "VerifyRequired"`) accounts across ALL tiers (`ULTRA`, `PRO`, `PRO_TRIAL`, `FREE`) directly into `MultiStore` and `QuotaStore`.
  - `ProbeEmails(emails, proxyURL)` delegates to `ProbeEmailsWithOptions(emails, proxyURL, ProbeOptions{IncludeAllTiers: bool})`.
    - When `opts.IncludeAllTiers` is `true`, the OAuth callback saves any valid account (`(qErr == nil && !q.IsForbidden) || isVerifyReq`) regardless of `sc.isTierAllowed(q.Tier)`.
  - Add `AllUnconnectedCandidateEmails()` returning every personal `@gmail.com` candidate not yet connected or currently probing.
- **`booster/cmd/as-oauth-booster/main.go`:**
  - Include `filepath.Join(*repoRoot, "release_pkg", "accounts_store", "antigravity")` alongside `~/.antigravity_tools/accounts`, `~/.cockpit_tools/accounts`, and `~/.cockpit_tools/gemini_accounts` in `AuxDirs` so legacy release-package tokens (`innovatewithvan`, `mr.linlinh`, `vanlinholf`, etc.) are automatically discovered.
- **`booster/internal/server/server.go` & `booster/internal/server/ui/index.html`:**
  - Extend `POST /api/browser-profiles/scan` with optional `{"include_all_tiers": true}`.
  - Extend `POST /api/browser-profiles/probe` with optional `{"include_all_tiers": true, "mode": "all"}` (when `emails` is empty and `mode == "all"` or `include_all_tiers == true`, target `AllUnconnectedCandidateEmails()`).
  - Add button `📥 Nạp tất cả (kể cả Free)` (`onboardAllBrowserProfilesIncludingFree()`) in `#drawerScan` (`index.html`) and pass `include_all_tiers: true` when clicking per-row probe buttons so manual row onboarding always saves Free accounts too.
