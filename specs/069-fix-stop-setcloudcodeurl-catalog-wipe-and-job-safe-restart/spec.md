# Spec: Fix Stop SetCloudCodeURL Catalog Wipe, Startup Freeze, And Job-Safe Restart
- **Status:** `completed`
- **Profile:** `refactor`
- **Created:** `2026-12-22`

## Objective (What & Why)
- **What:** Eliminate background endpoint re-binding storms that cancel IDE model-loading caches and wipe dynamic model catalogs, prevent deferred credential commits from starving manual account switches or triggering missing-scope auto-signout, remove synchronous multi-second startup bottlenecks before the local Control Center HTTP server starts serving, and launch restarted daemons outside caller job-object termination groups.
- **Why:** Continuous 250ms/1.5s endpoint re-binding canceled in-flight `loadCodeAssist` and `fetchAvailableModels` requests (`Error Loading Models: failed to get load code assist response: context canceled` / `unknown model key MODEL_PLACEHOLDER_M427`) and caused `CommitDeferredWinCredIfSafe` to hold the switch lock in a failing retry loop (blocking account switches), missing `aicode_scope_sign_out_attempted_at` stamps allowed IDE v2.42.0 to sign out older consumer tokens on idle, synchronous 270 MB binary scanning + scheduled-task queries froze app startup for 11+ seconds before HTTP listening, and `--restart` inside tool shells died on job close.
- **Target Users:** Antigravity IDE users opening AGY Auto Switcher Control Center, switching accounts manually or automatically, and running multi-step agent turns across reboots and restarts.

## Boundaries
- **Always do:** Run automated tests (`RED -> GREEN -> Verify`) before marking tasks done; preserve UTF-8 encoding; preserve zero-reload, zero-interruption active agent continuity.
- **Ask first:** Breaking HTTP API changes, adding external third-party dependencies, or killing/restarting the user's running IDE processes.
- **Never do:** Kill or restart the user's active IDE or language server processes, block HTTP startup on heavy binary scans or external task-scheduler subprocesses, or spam endpoint re-bind RPCs on polling timers.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Zero Background Model-Catalog & LoadCodeAssist Cancellation):** Given the local per-step proxy is bound to a running IDE language server while agent turns, model-loading requests, or deferred credential commits are active, When background coordination loops and idle UI long-polls run across multiple cycles, Then zero redundant forced endpoint re-bind calls occur on already-bound processes and any legitimate event-driven re-lock waits for in-flight catalog/code-assist requests and active hot-swap commits to finish first.
- **AC-2 (Non-Starving Account Switch & Legacy Scope Sign-Out Shield):** Given a deferred background credential commit fails or an account without the optional newer scope is written to OS credential storage, When the user or engine switches accounts, Then switch lock contention and synchronous project-quota lookups never block per-step or manual switches, failed deferred commits back off cleanly without monopolizing the switch lock, and written credentials carry the sign-out-attempted timestamp so the IDE never auto-logs-out the user on idle.
- **AC-3 (Sub-Second Non-Blocking Daemon & Window Startup):** Given valid cached OAuth client metadata whose source binary size and modification timestamp have not changed, When the daemon starts up and opens the Control Center window, Then OAuth client resolution returns from cache without re-reading multi-hundred-megabyte IDE binaries and the HTTP server begins serving before launching the app window or running background maintenance tasks.
- **AC-4 (Job-Object-Safe Daemon & Watchdog Restart):** Given a daemon restart is invoked from an automated shell or tool runner enclosed in a kill-on-close OS job object, When the restart command launches the replacement daemon and watchdog, Then it triggers launch through the registered OS scheduled task outside the caller's job object first (with automatic detached-process fallback when unavailable) so both processes survive caller exit.

## Clarifications & Open Questions
- [x] Clarified: Keep cache invalidation automatic whenever the installed IDE binary path, file size, or modification timestamp changes so future IDE updates are always detected immediately.
- [x] Clarified: Stamp `aicode_scope_sign_out_attempted_at` (Unix seconds) on consumer credential writes and lease extensions so legacy consumer tokens remain logged in and route seamlessly via CCPA without triggering `rpcs_auth.go:892` auto-signout.
