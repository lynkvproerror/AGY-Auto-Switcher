# Spec: 20% Proactive Quota Threshold, High Weekly+5h Priority & Credits Fast-Unlock

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-30`

## Objective (What & Why)
- **What:** Raise the proactive account-switch threshold from 10% to 20%, invert the candidate account ranking so backup selection prioritizes accounts with the **highest weekly remaining quota first** and the **highest 5-hour remaining quota second** (rather than burning down the lowest-weekly account first), surface live prompt/flow AI credit balances in status telemetry, and unlock the safety gate immediately when a session stops due to low AI credits or quota exhaustion.
- **Why:** Logs at `07:17–07:18` showed an active session at `14.5%` (>10%) consuming its remaining quota inside a single large turn and hitting `"Your AI credits balance is too low to continue"`, then switching to an account with only `34%` weekly quota despite multiple `81%–99%` weekly accounts being healthy and ready.
- **Target Users:** Operators running heavy long-context Antigravity agent sessions who want early switches before turn exhaustion and reliable prioritization of the healthiest backup accounts.

## Boundaries
- **Always do:** Run full automated tests (`go test -v -count=1 ./...`) before marking tasks done; keep manual switch mutex separation intact; preserve UTF-8 encoding.
- **Ask first:** Modifying external repository schemas or removing existing telemetry fields in status endpoints.
- **Never do:** Commit secrets, emails, tokens, or binary executables; weaken `IDLE_GATE` mid-turn or active child-process safety for non-quota turns.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given the desktop switcher binary patcher generates the Pro executable, When inspecting the quota depletion threshold constant and diagnostic messages, Then the threshold equals `20%` (`0.20`) and `"<=20%"` replaces legacy percentage labels.
- **AC-2:** Given multiple eligible backup accounts within the same tier priority group with varying weekly and 5-hour remaining quotas, When the candidate sorter compares two candidates, Then higher weekly remaining quota ranks first (`Weekly DESC`) and ties break by higher 5-hour remaining quota (`5h DESC`).
- **AC-3:** Given a live language server session is active, When querying user status summary and web telemetry status, Then active prompt credits, flow credits, minimum model remaining fraction, and a low-balance warning flag are returned accurately.
- **AC-4:** Given an agent conversation terminates on a low AI credits or quota exhaustion error (`"AI credits balance is too low"`, `"resource_exhausted"`, `"429"`) with no active child runner processes, When the safety gate evaluates status while locked, Then it unlocks immediately without waiting for the normal 6-second idle debounce.

## Clarifications & Open Questions
- Resolved: Threshold set to `20%` (`0.20`) and ranking set to Weekly DESC -> 5h DESC directly matching user request.
