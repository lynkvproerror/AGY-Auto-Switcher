# Plan: Live Language-Server Connect-RPC Turn Detection

- **Profile:** `fullstack`

## Existing Assets to Reuse
- `booster/internal/idlegate/detector_windows.go`: `procOpenProcess`, `procCloseHandle`, `QueryActiveRunningTurns`, `parseSQLiteTime`, `isRanShellName`, etc. -> add `procGetExitCodeProcess` + `isProcessAliveWin32(pid)` alongside hub file parsing.
- `booster/internal/idlegate/detector.go`: `Detector`, `State`, `TurnQuerier`, `NewDetector`.
- `booster/internal/idlegate/gate.go`: `GateStatus` copying live `State` fields cleanly for `/api/status`.
- `booster/internal/server/ui/index.html`: `#idleGateMeta` rendering live detector counts and source.

## Architecture & Changes
1. **Cross-Platform Connect-RPC Parser & Client (`booster/internal/idlegate/ls_rpc.go`):**
   - `LanguageServerHub` struct (`PID`, `HTTPPort`, `CSRFToken` — never serialized to JSON in public APIs).
   - `ParseLiveDaemonHubs(daemonDir string, isAlive func(uint32) bool) []LanguageServerHub`: scans `hub_*.json`, skips non-alive PIDs or invalid port/token, sorts newest mtime first.
   - `QueryCascadeTrajectoriesRPC(ctx, baseURL, csrfToken string, freshSince time.Time) (int, error)`: sends `POST /exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories` with `Connect-Protocol-Version: 1` and `x-codeium-csrf-token`, parses `trajectorySummaries`, excludes `IDLE`/`WAITING`/`PAUSED`/`COMPLETED`/`CANCELLED` and `lastModifiedTime < freshSince`, returns active running count.
2. **Windows Hub Liveness & Hybrid Turn Querier (`booster/internal/idlegate/detector_windows.go` & `detector.go`):**
   - Add `isProcessAliveWin32(pid uint32) bool` via `OpenProcess(0x1000)` + `GetExitCodeProcess == 259` (`STILL_ACTIVE`).
   - Add `defaultQueryLiveTurns(freshSince time.Time) (int, string, error)`: tries live hubs via `QueryCascadeTrajectoriesRPC` across all alive hubs (avoiding double-counting if multiple hubs serve trajectories or deduplicating by trajectory ID across hubs!); returns `(count, "language_server_rpc", nil)` if >=1 hub answered, else falls back to `defaultQueryRunningTurns(freshSince)` returning `(count, "sqlite_fallback", err)`.
   - Extend `State` and `GateStatus` with `TurnSource string` (`json:"turn_source,omitempty"`) while keeping backwards compatibility for `WithTurnQuerier` tests!
3. **UI Telemetry Display (`booster/internal/server/ui/index.html`):**
   - Show live source indicator in `#idleGateMeta` (`LS-RPC (RAM)` vs `SQLite Fallback`).

## Verification Strategy
- TDD RED first in `booster/internal/idlegate/ls_rpc_test.go`:
  - `TestParseLiveDaemonHubs_FiltersDeadPIDsAndOrdersNewestFirst`
  - `TestQueryCascadeTrajectoriesRPC_CountsOnlyFreshRunningAndIgnoresWaitingIdle`
  - `TestHybridTurnDetector_UsesRPCFirstAndFallsBackToSQLite`
- Implement GREEN across `ls_rpc.go`, `detector.go`, `detector_windows.go`, `gate.go`, `index.html`.
- Run `cd booster && go test -v -count=1 ./...`, rebuild `AGY-OAuth-Booster.exe`, copy to `release_pkg\`, restart live app, verify `/api/status` reports `turn_source: "language_server_rpc"` live against running Antigravity `language_server.exe`!
