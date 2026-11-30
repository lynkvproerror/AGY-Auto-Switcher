# Spec: Deterministic Account Switching & Seamless Agent Continuity

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-30`

## Objective (What & Why)
- **What:** Eliminate post-write credential erasure and shutdown race conditions during manual and smart account switches, automatically fail over across ranked backup candidates when a candidate's token cannot be refreshed, snapshot all running, mid-turn, and error-interrupted agent conversations prior to recycling the background assistant service, and automatically resume interrupted conversations on the newly verified account.
- **Why:** Invoking session logout after writing the target credential erased the newly written token and left the restarted assistant service unauthenticated, asynchronous process termination raced with old in-memory token flushes, and omitting pre-switch conversation snapshots prevented active or interrupted agent tasks from continuing after an account switch.
- **Target Users:** Operators clicking individual switch buttons or the smart-switch action while one or more autonomous agent conversations are running or paused on quota errors.

## Boundaries
- **Always do:** Snapshot active, mid-step, and error-stalled conversations before terminating the assistant service; verify the target account identity in the newly started service instance; skip duplicate resume messages when a conversation has already resumed natively; run automated regression tests before completion.
- **Ask first:** Deleting user conversation transcripts or permanently removing stored accounts.
- **Never do:** Call session logout after writing target credentials; send continuation prompts to idle completed conversations; terminate the main editor window; commit personal email addresses or tokens.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given an operator triggers a manual switch to a target account (or clicks an account that is already active), When the switch executes, Then an already-active target completes immediately as a safe no-op, and a new target writes consumer-compatible credentials without calling destructive session logout, waits for old assistant service processes to exit, re-verifies credentials after exit, and confirms the target identity on the newly spawned service instance (with automatic self-healing retry if a stale identity is observed).
- **AC-2:** Given an operator clicks smart-switch or an automatic switch triggers at or below threshold (even when continuous background multi-agent loops never leave a full multi-second global idle gap), When candidate selection and waiting run, Then automatic switch waits up to a bounded safe window (`20s`, or `8s` below `6%` reserve) plus a brief subprocess step-boundary settle before switching proactively prior to `0%` exhaustion, fails over automatically across ranked candidates if a token fails refresh, and preserves active waiting/switching states across background quota refreshes.
- **AC-3:** Given one or more root agent conversations (potentially using different models across main and background panes alongside spawned subagents) are actively running, between tool steps, or stalled on an error when a manual or automatic switch begins, When the switch completes and the new account is verified in memory, Then child subagent trajectories are excluded, each root conversation's own model and main-pane focus state are preserved, post-kill SQLite zombie `RUNNING` statuses are detected via step count and modification timestamp so stalled threads are never falsely skipped, and continuation delivery verifies `stepCount`/timestamp advancement with automatic retry.

## Clarifications & Open Questions
- Resolved: Root causes confirmed directly from `2026-11-30_switch_timeline.log`, live credential store inspection, and live daemon hub state.
