# Spec: Fix Eliminate Systray Enum Deadlock And Watchdog Blindspot
- **Status:** `completed`
- **Profile:** `refactor`
- **Created:** `2026-12-21`

## Objective (What & Why)
- **What:** Eliminate permanent Win32 cross-process window-enumeration deadlocks and HTTP `/api/status` stall cascades in AGY Auto Switcher, ensure the crash-recovery watchdog detects wedged dashboard status endpoints even when `/api/healthz` still answers, and provide a built-in `--restart` command capable of recycling elevated instances cleanly.
- **Why:** On Windows 11, empty-title non-pumping top-level windows (e.g. `WorkerW`) return `0` characters from kernel window-title inspection while reporting `IsHungAppWindow == false`. Falling through to synchronous `GetWindowTextLengthW` / `GetWindowTextW` sends a blocking cross-process `WM_GETTEXTLENGTH` message that permanently freezes the tray mutex (`winMu`), hanging `/api/systray/status`, `/api/status`, and the tray message pump forever. Furthermore, because the watchdog probed `/api/healthz` (which bypasses `/api/status` subsystems) and stood down on `200 OK`, the wedged daemon remained frozen indefinitely without self-healing.
- **Target Users:** Antigravity IDE users running AGY Auto Switcher 24/7 on Windows 11.

## Boundaries
- **Always do:** Run automated tests before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`); maintain `>= 25s` watchdog patience so transient `3–4.5s` upstream refreshes never trigger false kills.
- **Ask first:** Breaking HTTP API contract changes, adding new external dependencies, or touching running `Antigravity.exe` / `language_server.exe` processes.
- **Never do:** Send synchronous unbounded Win32 `WM_GETTEXT*` messages to foreign top-level HWNDs, block `/api/status` indefinitely on optional status sub-components, or mark `--restart` recycles as intentional user quits.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Zero-Block Win32 Tray & Window Control):** Given a running Control Center window or tray popup menu that blocks synchronous cross-process window-state transitions or remains open indefinitely, When tray left-click/hide/show actions, tooltip refreshes, or `/api/systray/status` run, Then window show/hide MUST use asynchronous `ShowWindowAsync` / `SWP_ASYNCWINDOWPOS` (`0` synchronous cross-process message sends), `m.mu` MUST NEVER be held across `Shell_NotifyIconW`, and `Manager.Status()` MUST return within `< 250ms` via lock-free/bounded state without blocking on `winMu`.
- **AC-2 (Bounded `/api/status` Sub-Component Isolation):** Given an unexpected delay or stall inside tray or credits status inspection, When `/api/status` is requested by the Control Center UI or watchdog, Then `/api/status` MUST still respond within a bounded latency budget (`< 2s`) with full switcher, account, quota, and idle-gate telemetry instead of hanging indefinitely.
- **AC-3 (Deep `/api/status` Watchdog Liveness Detection):** Given a daemon whose lightweight `/api/healthz` endpoint returns `200 OK` while `/api/status` is deadlocked beyond the sustained wedged threshold (`>= 25s`), When the watchdog runs its periodic HTTP liveness checks, Then `probeLocalDaemonHTTP` MUST detect the wedged `/api/status` handler and automatically recycle the daemon.
- **AC-4 (Self-Elevating `--restart` Lifecycle & Characterization Parity):** Given a running daemon (including High-Integrity `0x3000` instances), When `AGY-OAuth-Booster.exe --restart` (or `POST /api/daemon/restart`) is invoked, Then the daemon MUST restart cleanly onto the updated binary on port `18990` without writing a user-quit marker or interrupting active Antigravity sessions, and all existing tests MUST pass.

## Clarifications & Open Questions
- [x] Clarified: `InternalGetWindowText` succeeds for every valid non-empty Win32 window title (returning `0` when the kernel `tagWND.strName` is empty); if `InternalGetWindowText` is unavailable, any fallback MUST use `SendMessageTimeoutW(..., SMTO_ABORTIFHUNG|SMTO_BLOCK, 80ms)` instead of `GetWindowTextLengthW`/`GetWindowTextW`.
- [x] Clarified: Watchdog `/api/status` probe timeout remains `4500ms` (with `>= 25s` total streak patience across `10` consecutive failed probes) so normal `3–4s` cold `GetUserStatus` refreshes never trigger premature restarts.
