# Spec: Seamless RAM Verification, Inter-Step Protection & Auto-Resume

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-30`

## Objective (What & Why)
- **What:** Eliminate false account-switch verification failures, protect active agent conversations across brief inter-step pauses between tool outputs and planner responses, automatically wake paused or quota-interrupted conversations only when needed after a switch, and automatically recover token health checks after OS sleep/wake network hiccups.
- **Why:** Logs from `2026-11-29` to `2026-11-30` proved that while account credentials were switched and reloaded cleanly, the switcher misclassified a legacy fallback route HTML response as a switch failure, the idle gate unlocked during a 4-second inter-step pause, and continuation depended solely on editor self-recovery rather than deterministic verification and conditional wake-up.
- **Target Users:** Operators running long autonomous multi-turn Antigravity agent sessions with automatic multi-account rotation.

## Boundaries
- **Always do:** Run automated tests (`go test -v -count=1 ./...`) before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`); never disturb running editor or language server sessions unnecessarily.
- **Ask first:** Changing external HTTP endpoints or breaking existing `/api/status` schema fields consumed by the dashboard UI.
- **Never do:** Commit secrets, emails, tokens, binaries, or bypass failing tests; send duplicate wake-up prompts to conversations that already resumed running automatically.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given an account switch replaces legacy fallback verification routes in the patched desktop switcher and writes new credentials before restarting the local runtime, When the runtime restarts on its live RPC and web ports, Then verification targets only the live JSON RPC endpoint (never legacy HTML routes) and the companion coordinator independently verifies the target account identity across live daemon descriptors until hydrated.
- **AC-2:** Given a live conversation was active or interrupted by a quota error before switching and its identity is confirmed on the newly restarted runtime, When the companion checks all active conversations after a brief settle delay, Then conversations already back in running state are left untouched (`AUTO_RESUME_SKIPPED_ALREADY_RUNNING`), whereas stalled conversations are loaded and sent a single continuation message (`AUTO_RESUME_SENT`).
- **AC-3:** Given an active agent conversation just finished a tool step and is briefly transitioning before emitting the next planner step or waiting for final completion, When the idle-gate detector evaluates busy state during that inter-step pause (without a terminal quota error), Then the gate remains BUSY and does not unlock prematurely; if a terminal quota error stops the turn and no child command is running, the gate allows switching.
- **AC-4:** Given all stored accounts fail token refresh simultaneously due to transient offline/wake-up DNS or socket suspension errors, When the health monitor runs its scheduled check, Then it schedules bounded automatic recovery retries so account health recovers promptly once connectivity returns without waiting for the full background interval.
- **AC-5:** Given operators inspect the web status endpoint after switches or wake-ups, When querying runtime status, Then the latest continuity verification and auto-resume events are surfaced cleanly alongside idle-gate and token-health telemetry.
- **AC-6:** Given the background Idle-Gate lock is held while an agent conversation is running and the operator clicks a manual switch button in the desktop UI, When manual switch executes, Then it uses its dedicated manual mutex without raising `"Switch gate is currently busy with another operation"`, while long continuation RPC requests allow up to 15 seconds for large trajectory hydration.

## Clarifications & Open Questions
- Resolved: All 4 pillars match user approval (`Triển khai`); no open blockers remain.
