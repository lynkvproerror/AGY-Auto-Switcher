# Spec: Unblock Manual Account Switch & Suppress False Busy Error Banner

- **Status:** `completed`
- **Profile:** `refactor`
- **Created:** `2026-11-30`

## Objective (What & Why)
- **What:** Ensure explicit manual account switch actions always use their dedicated manual gate even when the background automation controller passes its non-empty default gate instance, keep all runtime stack unwind safepoints intact without executing subroutine calls inside alignment padding, and suppress false failure banners on the status bar when background auto-switch is safely waiting for an active agent session to finish.
- **Why:** Clicking the manual switch button still failed when another agent session was running because the UI passed a non-empty automation gate into the switch helper, skipping the nil-gate initialization branch; meanwhile, background auto-switch emitted a red failure message on every retry tick while waiting for the active session safety lock to clear.
- **Target Users:** Operators switching accounts manually on demand or monitoring the switcher status bar while concurrent agent tasks are running.

## Boundaries
- **Always do:** Preserve intra-process mutual exclusion between manual and automatic switches; keep all subroutine calls at original compiler safepoints; verify via automated test suite before deployment.
- **Ask first:** Changing external safety lock naming or altering active child-process detection criteria.
- **Never do:** Commit personal account identifiers or compiled binaries; execute subroutine call instructions from unmapped alignment caves.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given the automation controller is active and passes its non-empty gate reference into the manual switch helper while an agent task holds the background auto-switch safety lock, When the user clicks the manual switch button, Then the helper forces initialization of the dedicated manual gate instead of skipping over it and executes without a busy-gate error.
- **AC-2:** Given the manual switch gate initialization hook redirects execution to load the dedicated manual gate name, When preparing arguments for gate construction, Then the cave contains zero subroutine call instructions and returns directly to the original call site safepoint.
- **AC-3:** Given background auto-switch retries while the safety lock is held by a running agent task, When a retry attempt returns the busy-gate sentinel condition, Then the deferred status handler skips emitting the red incomplete-switch error banner while preserving error reporting for all genuine switch failures.

## Clarifications & Open Questions
- Resolved: Both the manual non-nil gate bypass and the false auto-switch busy status banner are fixed together with zero-call cave safety.
