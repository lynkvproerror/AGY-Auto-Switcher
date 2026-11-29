# Spec: Live Language-Server Connect-RPC Turn Detection

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-29`

## Objective (What & Why)
- **What:** Upgrade Safe Idle-Gate turn detection in **AGY OAuth Booster** to query active conversation execution state directly from the live `language_server.exe` daemon Connect-RPC endpoint (`GetAllCascadeTrajectories` discovered via `~/.gemini/antigravity/daemon/hub_*.json` with Win32 PID liveness verification), falling back seamlessly to `conversation_summaries.db` SQLite when no live hub is reachable, and surfacing the active detection source (`language_server_rpc` vs `sqlite_fallback`) in `/api/status` and the Web Dashboard.
- **Why:** SQLite (`conversation_summaries.db`) can lag behind live RAM state due to WAL flushing/checkpoint timing, holding Safe Idle-Gate locked longer than necessary after turns finish or pause. Reading `language_server.exe` in-RAM state responds in ~5ms with zero DB write latency.
- **Target Users:** AGY Auto Switcher operators needing minimal switch delay and immediate IDLE release once agent turns finish.

## Boundaries
- **Always do:** Verify hub `pid` liveness before trusting cached `hub_*.json` files; ignore `IDLE` and `WAITING` statuses cleanly; fall back automatically to SQLite if RPC is unreachable; pass `go test -v -count=1 ./...`; preserve clean PII rules.
- **Ask first:** Mutating Antigravity state or calling write/execution RPCs on `language_server.exe`.
- **Never do:** Expose `csrfToken` values in logs/UI/API responses; kill `language_server.exe`; fail-open into switching if `language_server.exe` reports active `RUNNING` trajectories.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Live Hub Discovery & PID Liveness Filtering):** Given daemon discovery files `hub_*.json`, when `DiscoverLiveLanguageServerHubs` checks them against active OS PIDs (`OpenProcess` + `GetExitCodeProcess == STILL_ACTIVE` or injected liveness checker), then dead historical hub files are skipped and only live `httpPort` + `csrfToken` pairs are returned without leaking `csrfToken` into public status structs.
- **AC-2 (Connect-RPC `GetAllCascadeTrajectories` Evaluation):** Given a live `language_server` HTTP endpoint responding to `POST /exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories` with `x-codeium-csrf-token`, when `QueryCascadeTrajectoriesRPC` parses `trajectorySummaries`, then it counts fresh active `CASCADE_RUN_STATUS_RUNNING` trajectories (`lastModifiedTime >= freshSince`), ignores `IDLE`, `WAITING_FOR_USER`, and stale rows, and marks `TurnSource = "language_server_rpc"`.
- **AC-3 (Seamless SQLite Fallback & Dashboard Observability):** Given an environment where live `language_server` RPC is unavailable or errors, when `Detector.Probe()` runs, then it falls back seamlessly to `QueryActiveRunningTurns(conversation_summaries.db)` (`TurnSource = "sqlite_fallback"`), and `/api/status` + Web Dashboard display `turn_source` cleanly.

## Clarifications & Open Questions
- None blocking: strictly read-only Connect-RPC (`GetAllCascadeTrajectories`) reusing `~/.gemini/antigravity/daemon/hub_*.json` + existing Win32 process/SQLite primitives.
