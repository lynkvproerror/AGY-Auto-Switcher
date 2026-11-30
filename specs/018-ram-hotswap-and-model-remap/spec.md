# Spec: Zero-Restart RAM Hot-Swap, Prompt Deduplication & Cross-Cohort Model Remapping

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-30`

## Objective (What & Why)
- **What:** Switch Google OAuth accounts inside the live `language_server` via in-memory storage synchronization (`HasAuthToken` / `GetAuthStatus` hot-swap verification) without terminating `language_server` whenever possible, eliminate duplicate continuation prompt retries after an accepted `HTTP 200` dispatch, normalize Gemini 4 codename aliases (`carbon`/`hydrogen`/`neon`/`argon`) across account cohorts (`M427 <-> M525`), and automatically detect & rescue any conversation that terminates post-switch due to stale `unknown model key` or quota errors.
- **Why:** Killing `language_server` disrupts background tasks/schedules and injects continuation prompts; in addition, waiting on SQLite hydration for `>180k`-step trajectories beyond `3.2s` caused a 2nd duplicate wake-up prompt after `HTTP 200`, and switching across accounts in different Google model rollouts (`M427` vs `M525`) caused native restart recovery (`ResumeConversationsFromRestart`) to crash background/cron threads with `failed to construct executor: unknown model key MODEL_PLACEHOLDER_M427: model not found`.
- **Target Users:** Operators running continuous multi-agent and background-task sessions across mixed-cohort Google accounts.

## Boundaries
- **Always do:** Attempt zero-restart RAM credential hot-swap (`TryHotSwapLanguageServer` on live hubs) before falling back to `language_server` recycle; skip continuation prompt injection into healthy conversations after a verified RAM hot-swap; never re-send `SendUserCascadeMessage` once `HTTP 200` has been returned; exclude disabled models (`disabled: true`) and preserve thinking tier across model codename migrations; auto-detect and rescue post-switch `unknown model key` / `terminated due to error` states across recently updated root trajectories.
- **Ask first:** Modifying account status or user configuration defaults on disk without operator action.
- **Never do:** Inject duplicate continuation messages into a conversation after `SendUserCascadeMessage` returned `HTTP 200`; leave an error-terminated conversation unrecovered after an account switch; log emails or OAuth tokens.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given a live `language_server` hub whose `HasAuthToken` / `GetAuthStatus` RPC triggers external storage synchronization after writing target credentials to WinCred, When `DefaultTryHotSwapLanguageServer` runs, Then it verifies `GetUserStatus` matches `targetEmail` on the existing process without killing `language_server`, records `HOT_SWAP_RAM` in the switch timeline, and performs zero prompt injections into healthy agents—automatically falling back to `RecycleLSWithReassert` only if RAM identity does not switch within timeout.
- **AC-2:** Given a large trajectory (`>180k` steps) whose SQLite `stepCount` does not visibly increment within `WakeupVerifyWindow` after `SendUserCascadeMessage` returns `HTTP 200`, When `resumeAndVerifyThreadWakeup` runs, Then it returns success immediately after `HTTP 200` and sends at most 1 continuation prompt (retrying only if `attempt == 0` actually errored AND `stepCount`/`lastModifiedTime` did not advance).
- **AC-3:** Given two accounts in different Google model cohorts (`gemini-4-carbon-high` -> `MODEL_PLACEHOLDER_M427` on source account vs `gemini-4-hydrogen-high` -> `MODEL_PLACEHOLDER_M525` + `gemini-4-carbon-disabled` on target account), When `QueryModelCatalogRPC` parses `ClientModelConfigs`, Then disabled models are excluded from `SupportedModels` and tier-matched codename aliases resolve `gemini-4-carbon-high` to `MODEL_PLACEHOLDER_M525` instead of `unknown model key`.
- **AC-4:** Given an account switch (fallback `KILL_LS` or RAM hot-swap) causes a conversation (including one previously sleeping on a background task or cron and thus absent from `PreSwitchSnapshot`) to terminate post-switch with a `CORTEX_STEP_TYPE_ERROR_MESSAGE` such as `unknown model key MODEL_PLACEHOLDER_M427: model not found`, When `ContinuityCoordinator` runs post-switch reconciliation, Then it detects that recently updated error step via `GetCascadeTrajectorySteps`, remaps the conversation's model slug onto the active account's supported model ID, and cleanly wakes the conversation once.

## Clarifications & Open Questions
- Resolved: Operator explicitly asked why duplicate prompts were injected instead of seamless continuity without prompt injection, and why `15:59:40` failed (`Agent execution terminated due to error`).
