# Plan: Prevent V240 Session Reload And Midturn Chat Drop

- **Profile:** `refactor`

## Existing Assets to Reuse
- **Stack & Libraries:** Go 1.25.7 standard library + embedded preload JavaScript in `booster/internal/uisync/observer.go` (zero external dependencies).
- **Existing Modules:**
  - `booster/internal/uisync/observer.go` & `asar.go`: `renderPreloadObserverSnippet`, `isExactBridgeInstalled`, `EnsureBridge` (automatically restages `app.asar.agy-staged` whenever the rendered V2 snippet changes, reading cleanly from `v2.40.1`'s `app.asar.agy-orig.bak`).
  - `booster/internal/idlegate/ls_rpc.go`: `InspectConversationInterruptReason` (wrapping `inspectTranscriptResumeReason`), `IsActiveRunningCascadeStatus`, `SendUserCascadeMessageRPC`.
  - `booster/internal/guiwatch/continuity.go`: `CapturePreSwitchSnapshot`, `HandleHotSwapTransition`, `resumeAndVerifyThreadWakeup`.
  - `booster/internal/switcher/engine.go`: `executePreparedSwitchLocked`, `Engine.Run`.

## Target Changes
1. **`booster/internal/uisync/observer.go` (AC-1):**
   - Add `stripSessionGenObj` (deleting `sessionGeneration` / `session_generation` on top-level objects and nested `authResult` / `auth_result`).
   - Add binary protobuf varint field stripper `stripProtoVarint` + `stripAuthProto` (with 10-byte 64-bit `skipVar` and invalid `fn===0` Connect-envelope guard) removing `HasAuthTokenResponse.session_generation` (field `11`, wire type `0`) and `GetAuthStatusResponse.auth_result.session_generation` (outer field `1` wire type `2` -> inner field `19` wire type `0`) while leaving 64-bit sibling varints, envelopes, and malformed buffers untouched.
   - Intercept `/HasAuthToken` and `/GetAuthStatus` in both `window.fetch` (JSON + binary protobuf) and `window.WebSocket` (`/connect-websocket` `string`, `ArrayBuffer`, `Uint8Array`, and `Blob` frames), plus sanitize `BroadcastChannel.prototype.postMessage` payloads carrying `sessionGeneration`.
2. **`booster/internal/idlegate/ls_rpc.go`, `booster/internal/guiwatch/continuity.go`, & `booster/internal/switcher/engine.go` (AC-2, AC-3):**
   - Export `InspectConversationInterruptReason(brainDir, convID string) string` and `InspectHotSwapDropReason(brainDir, convID string, allowCanceled bool) string` in `idlegate` (recognizing `MODEL` `GENERIC` `ERROR` steps even when `"error"` field is omitted, plus `CANCELED` / `CANCELLED` steps on verified pre-hot-swap `RUNNING` conversations during the initial post-switch settle/reload window `<= 15s`, without falsely waking late manual user cancels).
   - In `Engine.Run`, gate proactive `PromoteToUltraIfPreferred` behind `!agentBusy` so non-urgent tier promotion never fires mid-turn.
   - In `executePreparedSwitchLocked`, invoke `CapturePreHotSwap(ctx)` in memory before `WriteCredentials` / `HotSwapLS` when `AutoResumeStalled` is enabled.
   - In `ContinuityCoordinator.CapturePreHotSwap` and `HandleHotSwapTransition`, capture both `RUNNING` root trajectories and `IDLE` root trajectories hosting `RUNNING` child subagents (`ActiveThreadRecord.SubagentIDs` via multi-hop `resolveRootConversationID`), wait while any descendant subagent remains `RUNNING`, and automatically resume the root conversation once if either the root or a snapshotted child subagent dropped mid-turn (including `CANCELED` / `ERROR` within `HotSwapCancelRescueWindow`), without ever injecting user prompts directly into subagent trajectories or touching healthy/completed/late-canceled chats.
3. **`booster/internal/switcher/engine.go` & `booster/internal/switcher/wincred_windows.go` (AC-5 — Live Zero-Restart Protection):**
   - Eliminate up-front `PreSwapLogoutLS` (`AuthLogoutRPC`) during `executePreparedSwitchLocked` so `language_server.exe` `v2.40.1` swaps credentials atomically via `syncWithStoredToken -> applyStoredTokenWithNotify -> hydrateStoredToken` with `0ms` `nil`-token blackout; invoke `PreSwapLogoutLS` + re-write + retry `HotSwapLS` strictly as a fallback when direct `HotSwapLS` returns `swapped=false`.
   - Omit `ProjectID` on `"consumer"` WinCred blobs in `DefaultWriteCompositeCredentials` to match Antigravity's native consumer WinCred schema while preserving `ProjectID` in `vault` and `QuotaStore`.
   - Add `ShouldDeferProactiveAutoSwitchWhileBusy` paired with `BusyDeferralState` (`ComputeBusyActivitySignature`, `AdvanceBusyDeferralWindow`, `EffectiveBusyStallElapsed`, `MaxBusyLiveRPCStallDeferral = 20m`, `MaxBusyActiveTurnHardCap = 2h`) in `Engine.Run`: while `language_server_rpc` actively confirms `RUNNING` root agents or subagents and remaining quota stays strictly above the context-aware emergency floor (`!quotaStalled`), deep multi-minute LLM thinking/subagent runs never get interrupted at 45s or 6m, while non-RPC `sqlite_fallback` keeps the 45s stall cap and emergency floor drops preempt in `0s`.
4. **`booster/internal/uisync/{observer.go,hub.go}` & `booster/internal/server/server.go` (AC-6 — Live Hot-Updatable Loopback Observer):**
   - Export `ObserverVersion = 4` and `RenderMainWorldObserverJS()` with version-idempotent guard (`window.__agyUiSyncVer`), live-replaceable `window.__agyObsHooks` dispatch table, and an auth-shape-guarded (`isAuthGenShape`) `JSON.parse` Connect-RPC `sessionGeneration` sanitizer (protecting pre-existing `/connect-websocket` auth frames while preserving arbitrary user/tool/chat JSON carrying `"sessionGeneration"`), expose `GET /api/ui-sync/observer.js`, and let `renderPreloadObserverSnippet` dynamically fetch and apply newer loopback `observer.js` revisions whenever `data.observer_ver > localVer`.
5. **`booster/internal/idlegate/{detector.go,detector_windows.go}` & `booster/internal/uisync/asar.go` (AC-4 — Accurate Desktop ASAR Lock Detection):**
   - Add `IsAntigravityDesktopProcess` and `HasAntigravityDesktopRunning` ignoring headless `ELECTRON_RUN_AS_NODE` `sidecar_sdk` Node workers (`register_loader.js`, `agy-node.cmd`) that never open `resources/app.asar`, so `BridgeManager` atomically applies `app.asar.agy-staged` as soon as the Electron desktop IDE closes even if an orphaned sidecar worker remains alive.

## Verification Strategy
- `cd booster && go vet ./...`
- `cd booster && go test -count=1 -p 3 ./...`
- Rebuild `-H=windowsgui` binary, hot-deploy into Session 1, confirm `staged_ready: true` built from `v2.40.1`'s clean `.agy-orig.bak`, and confirm watchdog + tray health.
