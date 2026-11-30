# Plan: Seamless RAM Verification, Inter-Step Protection & Auto-Resume

- **Spec:** [spec.md](./spec.md)

## Technical Architecture & Code Reuse
1. **Live Connect-RPC Client Extensions (`booster/internal/idlegate/ls_rpc.go`):**
   - Reuse existing `ParseLiveDaemonHubs` + `sharedRPCHTTPClient` + Connect-RPC headers (`Connect-Protocol-Version: 1`, `X-Csrf-Token`, `x-codeium-csrf-token`).
   - Add `QueryUserStatusRPC(ctx, baseURL, csrfToken) (email, err)` calling `/exa.language_server_pb.LanguageServerService/GetUserStatus`.
   - Add `QueryCascadeTrajectoriesDetailedRPC(ctx, baseURL, csrfToken, freshSince) (map[string]TrajectoryInfo, err)` reusing the trajectory summary decoding to expose status and `lastModifiedTime`.
   - Add `LoadTrajectoryRPC(ctx, baseURL, csrfToken, cascadeID)` calling `/exa.language_server_pb.LanguageServerService/LoadTrajectory`.
   - Add `SendUserCascadeMessageRPC(ctx, baseURL, csrfToken, cascadeID, text, modelID)` calling `/exa.language_server_pb.LanguageServerService/SendUserCascadeMessage` matching the verified payload schema (`cascadeId`, `items`, `cascadeConfig.plannerConfig`).
   - Add `WaitForAccountEmailAcrossHubs(ctx, daemonDir, isAlive, expectedEmail, pollInterval)` to wait through Language Server restart & auth hydration cleanly.

2. **Inter-Step Mid-Turn Protection (`booster/internal/idlegate/detector.go`, `detector_windows.go`, `cmd/as-oauth-booster/main.go`):**
   - Add `WithMidTurnChecker(fn MidTurnChecker)` to `Detector` returning `(busyCount int, source string, err error)` when any fresh `.gemini/antigravity/brain/<id>/.system_generated/logs/transcript.jsonl` tail ended on an intermediate `MODEL/GENERIC` tool output (waiting for next `PLANNER_RESPONSE`) within `20s`, explicitly **excluding** terminal `ERROR_MESSAGE` quota/429 entries so `quota_error` can still switch promptly when no `RAN` child process is active.
   - Increase production `ReleaseDebounce` in `main.go` from `1500ms` to `6000ms` (`6s`) to bridge brief inter-step pauses without releasing the OS mutex mid-turn.

3. **Smart Conditional Continuity Coordinator (`booster/internal/guiwatch/continuity.go`, `watcher.go`, `patcher.go`, `server/server.go`):**
   - Keep `Site 6` (`SkipDesktopContinuation`) in `patcher.go` so legacy blind continuation does not fire.
   - Add `Site 16` (`UserStatusEndpointConnectRPC`) in `patcher.go`: update `.rdata` endpoint table slots `[1]` (`0x1412f2770`: `/GetUserStatus`) and `[2]` (`0x1412f2780`: `/user_status`) to point cleanly to `/exa.language_server_pb.LanguageServerService/GetUserStatus` (`0x14137c53c`, len `59`) so the desktop binary never consumes HTML `'<!doctype html>'` on fallback.
   - Extend `TimelineWatcher` event callbacks (`OnSwitchPhase` / `ContinuityCoordinator`) to handle `[WINCRED_WRITE]` + `[KILL_LS]` transitions: locate latest `logs/active_threads_history/*_active_threads.json`, verify `targetEmail` on live `hub_*.json` (`httpPort`), pause `SettleDelay`, inspect `QueryCascadeTrajectoriesDetailedRPC`, skip any `RUNNING` conversation (`AUTO_RESUME_SKIPPED_ALREADY_RUNNING`), and resume paused/quota-interrupted ones via `LoadTrajectoryRPC` + `SendUserCascadeMessageRPC` (`AUTO_RESUME_SENT` / `AUTO_RESUME_FAILED`).
   - Expose `continuity` telemetry snapshot via `Server.SetContinuityCoordinator(...)` in `/api/status`.

4. **Wake-Up Transient Retry in `HealthMonitor` (`booster/internal/vault/health.go`):**
   - Track retry backoff in `HealthMonitor.Run`: if `CheckAll` reports all accounts failed with `HealthNetworkError` (`healthy == 0 && refreshed == 0`), schedule up to 3 quick recovery retries (configurable delays, defaulting to `10s`, `30s`, `60s`) before reverting to the normal `15m` ticker.
