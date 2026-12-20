# Spec: Harden Status Summary Cache And Watchdog Liveness
- **Status:** `completed`
- **Profile:** `refactor`
- **Created:** `2026-12-19`

## Objective (What & Why)
- **What:** Eliminate `GetUserStatus` cold-cache timeout blanks (`active_email: ""`) and `/api/status` multi-second latency spikes after step-boundary proxy rebinds, and route watchdog HTTP liveness probes to a dedicated non-blocking `/api/healthz` endpoint so slow upstream round-trips never trigger false wedged-daemon kills.
- **Why:** Live monitoring revealed that each `SetCloudCodeURL` rebind flushes the IDE's internal user-status cache, causing the very next `GetUserStatus` call to perform a ~3.0s upstream Cloud Code round-trip. Because `QueryDefaultUserStatusSummary` used a `1.5s` timeout without singleflight caching and `/api/status` called it up to three times synchronously per request, `/api/status` intermittently returned `active_email: ""` and exceeded the watchdog's `2.5s` HTTP probe timeout during hot-deploy startup.
- **Target Users:** Antigravity IDE users monitoring Control Center (`http://127.0.0.1:18990/`) and running supervised background auto-switching 24/7.

## Boundaries
- **Always do:** Run automated tests before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`); maintain zero-interruption continuity for active Antigravity chats.
- **Ask first:** Breaking HTTP API contract changes, adding external dependencies, or destructive file operations.
- **Never do:** Commit secrets, bypass failing tests, or restart `Antigravity.exe` / `language_server.exe`.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Cold-Cache Tolerant Singleflight `GetUserStatus` Summary & Zero Blank `active_email`):** Given the IDE language server takes `2.5s–3.5s` to respond to `GetUserStatus` right after a `SetCloudCodeURL` cache reset (or momentarily times out under heavy turn load), When `QueryDefaultUserStatusSummary` or `Engine.effectiveActiveSummary` runs across concurrent callers (`Engine.Run`, `/api/status`, system tray), Then `QueryDefaultUserStatusSummary` uses a `4.5s` timeout with singleflight deduplication and short (`1.2s`) fresh caching, and `Engine.effectiveActiveSummary` falls back to the last known live summary (or active proxy/pinned account) so `Status().ActiveEmail` never blanks to `""` and `Engine.Run` never drops a tick.
- **AC-2 (Sub-50ms Non-Blocking Watchdog HTTP Liveness Probe):** Given `/api/healthz` is exposed on the daemon HTTP server and `probeLocalDaemonHTTP` targets `/api/healthz` (with fallback to `/api/status` on 404) alongside a `>= 25s` startup/wedged tolerance even under retry streaks, When `GetUserStatus` experiences a 3-second upstream round-trip during startup or active switching, Then `/api/healthz` responds in `< 50ms` with `200 OK` (`{"ok":true}`) while still failing closed if the HTTP accept/mux loop itself is deadlocked, preventing false wedged-daemon kills.

## Clarifications & Open Questions
- [x] Clarified: Live telemetry measurement confirmed `GetUserStatus` takes `2.961s` on a cold cache after `SetCloudCodeURL` (`resetCaches`), while warm-cache calls take `< 25ms`; `1.2s` fresh TTL + singleflight + `4.5s` RPC timeout + last-good fallback in `Engine` keeps `/api/status` instantaneous and 100% accurate across account switches (`InvalidateDefaultUserStatusSummaryCache()` called on every `HotSwapLS` / `PreSwapLogoutLS` / `RecycleLS`).
