# Plan: Accurate Executor Loop Check & AutoSwitch Gate Retry Expansion

- **Profile:** `fullstack`

## Existing Assets to Reuse
- `booster/internal/idlegate/ls_rpc.go`: `sharedRPCHTTPClient`, `isActiveRunningCascadeStatus`, `QueryCascadeTrajectoriesRPC`.
- `booster/internal/guiwatch/patcher.go`: `codePatchSites`, `BuildProBinary`, `IsFullyPatchedProBinary`.
- `booster/internal/guiwatch/patcher_cont_test.go` & `guiwatch_test.go`: existing PE byte verification & `PatchedSites` count assertions.

## Architecture & Changes
1. **Connect-RPC `StreamAgentStateUpdates` Probe (`booster/internal/idlegate/ls_rpc.go`):**
   - Add `checkAgentLoopActiveRPC(ctx, baseURL, csrfToken, conversationID)`:
     - Builds a 5-byte Connect-RPC binary frame header (`[0][uint32BE len]`) + JSON `{"conversationId": id, "subscriberId": "idlegate-probe"}` (`disableRehydration: false`).
     - Posts to `/exa.language_server_pb.LanguageServerService/StreamAgentStateUpdates` with `Content-Type: application/connect+json`, `Connect-Protocol-Version: 1`, `X-Csrf-Token`, `x-codeium-csrf-token`.
     - Short deadline (`350ms` sub-context) per candidate so dormant/unhydrated trajectories fail fast without slowing 500ms polling.
     - `404`/`405`/`501` -> `(true, nil)`; timeout -> `(false, nil)`; `200 OK` -> reads first Connect frame, unmarshals `{ "update": { "status", "executorLoopStatus" } }`, evaluates `executorLoopStatus` (falling back to `status`) via `isActiveRunningCascadeStatus`.
   - Call `checkAgentLoopActiveRPC` inside `QueryCascadeTrajectoriesRPC` for fresh `RUNNING` candidates.
2. **Extended AutoSwitch Busy Retry Window (`booster/internal/guiwatch/patcher.go`):**
   - Add two verified `codePatchSite` entries in `_AutomationController_OnTelemetryUpdate_func1`:
     - `AutoSwitchBusyRetryMaxEnter` at `0x1409E4919`: `4883f9037fc648894c2460` -> `4883f9787fc648894c2460` (`cmp rcx, 120` = 240s @ 2s/tick).
     - `AutoSwitchBusyRetryMaxExit` at `0x1409E4963`: `4883f9030f8478ffffff` -> `4883f9780f8478ffffff`.
   - Total patched sites increases cleanly from `16` to `18`.

## Verification Strategy
- TDD RED first in `ls_rpc_test.go`, `patcher_cont_test.go`, and `guiwatch_test.go`.
- Implement `ls_rpc.go` + `patcher.go` (GREEN).
- Run `cd booster && go test -v -count=1 ./...`, rebuild `AGY-OAuth-Booster.exe`, run `--production --prepare-pro` (`patched=18`), restart live app, verify live `/api/status`, pass SDD audit & PII gate, commit & push to `origin/main`.
