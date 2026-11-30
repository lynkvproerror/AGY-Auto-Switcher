# Spec: Unified Account Refresh Action & Streamlined Control Center

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-30`

## Objective (What & Why)
- **What:** Remove the redundant standalone store-sync and token-check buttons from the Control Center dashboard, rename the primary global refresh action to `🔄 Cập nhật toàn bộ`, and unify cross-store synchronization, token health validation (including automatic retry on unauthorized cached tokens and revoked-token flagging across both enabled and disabled accounts), model quota polling, and AI credit polling into that single action.
- **Why:** Separate buttons for syncing stores, checking tokens, and refreshing quotas clutter the interface and duplicate work already performed by background synchronization and quota polling; combining all three responsibilities behind `🔄 Cập nhật toàn bộ` gives operators one intuitive control that guarantees fresh store parity, token health badges, and quota rankings.
- **Target Users:** Operators managing multiple accounts in the Control Center dashboard.

## Boundaries
- **Always do:** Preserve existing HTTP API routes for programmatic backward compatibility; mark revoked accounts clearly so candidate ranking skips them; verify behavior with automated unit and integration tests before completion.
- **Ask first:** Removing stored account credentials or deleting historical telemetry logs.
- **Never do:** Expose personal email addresses or tokens in repository files; block manual account switches while background refresh is running.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given the operator opens the Control Center dashboard, When viewing the hero cards and account table, Then the primary refresh button displays `🔄 Cập nhật toàn bộ`, redundant buttons (`🩺 Kiểm tra Token`, `🔄 Đồng bộ kho`), noisy duplicate RAM stat pills, and the manual pool selector dropdown are omitted (relying on automatic active-model pool detection), and all table headers, `AI Credits` cells, and status badges render cleanly on a single non-wrapping line.
- **AC-2:** Given an account exists in only one mirrored store directory or has an expired/missing-expiry/unauthorized cached access token or a revoked refresh token, When global or per-account refresh runs (`RefreshQuotas`), Then cross-store files are synchronized automatically, valid refresh tokens renew transparently (retrying on HTTP 401), and revoked refresh tokens immediately update token health to `revoked` (including on disabled accounts) so the UI displays `⚠️ Cần Re-OAuth`.
- **AC-3:** Given programmatic clients or automated regression suites call `/api/switcher/refresh-quota`, `/api/accounts/check-health`, or `/api/store/sync-all`, When the server handles those requests, Then `/api/switcher/refresh-quota` returns unified sync/health/quota results and legacy routes remain functional without breaking existing callers.

## Clarifications & Open Questions
- Resolved via operator selection:
  1. Hide both `Đồng bộ kho` and `Kiểm tra Token` buttons from the UI and merge store sync + token check + quota/credits refresh into a single unified button.
  2. Rename the unified button to `🔄 Cập nhật toàn bộ`.
