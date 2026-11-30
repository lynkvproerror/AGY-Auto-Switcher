# Spec: Accurate Account Credits & Dual-Pool Model Quota Switching

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-30`

## Objective (What & Why)
- **What:** Replace static placeholder credit numbers with each account's actual overage credit balance and minimum usage requirement, detect the currently selected assistant model family in the active editor session, evaluate automatic switching and backup account ranking across both primary and third-party model quota pools (automatic by active model, primary-only, third-party-only, or combined), and ignore temporary account write files in the account vault.
- **Why:** Displaying hardcoded placeholder prompt/flow credit values misleads operators about per-account credit balances and can trigger spurious switches, while checking and sorting only primary model quotas fails to switch or select an appropriate backup account when the operator is actively using third-party models whose separate quota pool is depleted.
- **Target Users:** Operators managing multiple subscription accounts who switch between primary models and third-party models and need accurate per-account credit visibility and pool-aware automatic switching.

## Boundaries
- **Always do:** Preserve active session task protection during automatic switches; prioritize highest weekly remaining quota then highest 5-hour remaining quota within the evaluated model pool; keep accounts with zero overage credits eligible as long as their subscription model quota is above the configured threshold; verify all behavior with automated tests.
- **Ask first:** Deleting canonical authenticated account records or modifying conversation history transcripts.
- **Never do:** Trigger automatic account switches solely because overage credits equal zero while subscription model quota remains above threshold; commit personal email addresses or authentication tokens; terminate the main editor window during switches.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given accounts whose tier metadata reports overage credit balances (including omitted zero balances and minimum usage thresholds), When account quotas or active session status are inspected, Then the system records and displays each account's real overage credit balance instead of static placeholder prompt/flow numbers, and an overage credit balance of zero does not trigger an automatic switch while the active model pool's remaining quota is above the threshold.
- **AC-2:** Given an active editor session with a selected default model and per-model quota summaries, When live session status is queried, Then the system identifies the active model label, classifies its quota pool (primary vs. third-party), and computes separate minimum remaining fractions for both the primary pool and the third-party pool (treating omitted exhausted fractions with a reset timestamp as zero).
- **AC-3:** Given dynamic pool evaluation mode (`auto`, `gemini`, `claude`, or `both`) and multiple enabled backup accounts, When automatic switch evaluation or candidate ranking runs, Then `auto` evaluates and ranks by the active editor model's pool (`claude` when a third-party model is active, `gemini` otherwise), `claude` filters and ranks by third-party weekly then 5-hour quota, `gemini` filters and ranks by primary weekly then 5-hour quota, and `both` requires both pools above threshold and ranks by the weaker pool's weekly then 5-hour quota.
- **AC-4:** Given leftover temporary write files (`acc_tmp_*` or `.tmp.`) in the account storage directories alongside canonical account files, When the vault lists, inspects, syncs, or cleans up accounts, Then temporary write files are ignored during account enumeration and stale temporary files are safely removed during cleanup without affecting valid authenticated accounts.

## Clarifications & Open Questions
- Resolved: All requirements verified directly against live runtime payloads and confirmed by operator inspection of credit balances and dual model pools.
