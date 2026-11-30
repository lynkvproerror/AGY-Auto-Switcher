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
- **AC-2:** Given an operator clicks smart-switch (or an automatic switch fires) and the top-ranked candidate fails token refresh, When candidate selection runs, Then the engine automatically fails over to the next eligible ranked candidate so the switch succeeds without manual intervention, and background quota refreshes preserve active waiting or switching states without overwriting them.
- **AC-3:** Given one or more agent conversations are actively running, between tool steps, or stalled on an error at the moment an account switch begins, When the switch completes and the new account is verified in memory, Then those conversations were snapshotted prior to service restart and receive continuation prompts (with validated model selection and retry) unless they have already resumed natively, while completed idle conversations remain untouched.

## Clarifications & Open Questions
- Resolved: Root causes confirmed directly from `2026-11-30_switch_timeline.log`, live credential store inspection, and live daemon hub state.
