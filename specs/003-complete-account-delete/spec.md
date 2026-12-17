# Spec: Complete Account Deletion & Cross-Store Sync
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-29`

## Objective (What & Why)
- **What:** Ensure deleting any account or unauthenticated draft card removes it permanently from active account storage, discovered-account caches, and synchronized mirror directories—both when deleted via the native Pro desktop app and via a 1-click delete action in the Booster Web UI.
- **Why:** Previously, confirming deletion left `discovered_accounts/<email>.json` behind on disk, kept suppression only in volatile RAM, and left copies in secondary mirror stores that resurrected deleted accounts on restart.
- **Target Users:** Antigravity operators managing account lists in `AS_Auto_Switcher_Pro` and `AS-OAuth-Booster`.

## Boundaries
- **Always do:** Run full automated test suites against isolated temp directories; preserve UTF-8 JSON encoding; keep existing Sites 1–7 patches intact.
- **Ask first:** Changes that auto-delete accounts present in only one store before initial startup baseline is established.
- **Never do:** Delete unrelated user files, resurrect explicitly deleted accounts during cross-store sync, or print raw tokens in logs.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Native Remove Deletes Discovered Cache):**
  - **Given** a patched application binary built by the pipeline,
  - **When** its native account removal path runs for an account present in discovered cache,
  - **Then** the binary invokes discovered-record file deletion rather than only clearing the added flag in metadata.
- **AC-2 (Cross-Store Complete Delete API):**
  - **Given** an authenticated account or `[Cần OAuth]` draft replicated across multiple stores (primary + `discovered_accounts`),
  - **When** complete deletion is requested for that email,
  - **Then** both `<email>.json` and `discovered_accounts/<email>.json` are removed across every configured store directory, and invalid/empty emails are rejected cleanly.
- **AC-3 (Automatic Cross-Store Delete Propagation):**
  - **Given** Booster has recorded an initial synced baseline where email `X` exists across multiple mirrored stores,
  - **When** `X` is removed from one store externally (such as clicking Delete inside the native Pro GUI),
  - **Then** Booster detects the removal and removes remaining `<email>.json` and `discovered_accounts/<email>.json` mirrors from all other configured stores without deleting newly added or single-store accounts prematurely.
- **AC-4 (Dashboard API & 1-Click Delete UI):**
  - **Given** the Booster local HTTP server and web UI are running,
  - **When** a client sends a delete request (`POST /api/accounts/delete`) or clicks the delete button next to an account/draft,
  - **Then** the backend deletes the account everywhere (`200 OK`) and the refreshed UI shows updated counts cleanly (`400`/`405` for invalid inputs/methods).

## Clarifications & Open Questions
- None blocking: behavior directly resolves both causes of ghost/resurrected accounts reported by the user.
