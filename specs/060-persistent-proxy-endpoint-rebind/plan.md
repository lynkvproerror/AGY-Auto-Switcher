# Implementation Plan: Persistent Proxy Endpoint Rebind (`SDD 060`)

- **Spec:** `specs/060-persistent-proxy-endpoint-rebind/spec.md`
- **Status:** `active`

## 1. Root Cause & Existing Assets
- **Root Cause (`02:01:21` switch audit):**
  - Inside `language_server.exe`, `(*AntigravityHubAuthProvider).UpdateEndpointURL` (`0x1422f76c0`) resets `p.endpointURL` (`+0x110`) back to `"https://daily-cloudcode-pa.googleapis.com"` whenever `AuthClient.hydrateStoredToken` (`HotSwapLS`) or `AuthClient.updateSessionLocked` (`SyncSameAccountSessionLS` / internal 55m refresh) runs.
  - `DefaultBindCloudCodeURLAcrossHubs` in `booster/internal/switcher/wincred_windows.go` cached `liveHubBoundURLs[hub.PID] == target` for the entire lifetime of `hub.PID`, never re-invoking `SetCloudCodeURLRPC` after `HotSwapLS` (`00:37:20`) or `UpdateSession` (`00:12:27`).
- **Assets Reused:**
  - `booster/internal/ccpaproxy/proxy.go` (`Stats`, `ServeHTTP`)
  - `booster/internal/switcher/wincred_windows.go` (`DefaultBindCloudCodeURLAcrossHubs`, `DefaultTryHotSwapLanguageServer`, `DefaultSyncSameAccountSessionLanguageServer`, `DefaultPreSwapLogoutLanguageServer`)
  - `booster/internal/switcher/engine.go` (`EngineDeps`, `ForceRebindCloudCodeProxy`, `executeSwitchLocked`, `executePerStepProxySwitchLocked`, `handleProxyStepFailover`, `MaintainWinCredSessionLease`, `CommitDeferredWinCredIfSafe`, `ReconcilePinnedAccount`, `Run`)

## 2. Changes
1. **`booster/internal/ccpaproxy/proxy.go`:**
   - Record `lastActivityUnixNano atomic.Int64` on every loopback request entering `ServeHTTP`; expose `Proxy.LastActivityAt() time.Time` and `Stats.LastActivityAt`.
2. **`booster/internal/switcher/wincred_windows.go`:**
   - Add `InvalidateBoundCloudCodeURLCache()` and `DefaultForceBindCloudCodeURLAcrossHubs(ctx context.Context, cloudCodeURL string) ([]uint32, error)`.
   - Call `InvalidateBoundCloudCodeURLCache()` automatically inside `DefaultPreSwapLogoutLanguageServer`, `DefaultTryHotSwapLanguageServer`, and `DefaultSyncSameAccountSessionLanguageServer` so any `HotSwapLS` or `UpdateSession` invalidates the per-PID cache immediately.
3. **`booster/internal/switcher/engine.go`:**
   - Add `ForceBindCloudCodeURL func(ctx context.Context, cloudCodeURL string) ([]uint32, error)` to `EngineDeps` (defaults to `DefaultForceBindCloudCodeURLAcrossHubs`, falling back to `BindCloudCodeURL` when mocked in tests).
   - Add `Engine.ForceRebindCloudCodeProxy(ctx context.Context) bool` and invoke it:
     - Right inside `executePerStepProxySwitchLocked` and `handleProxyStepFailover` (`AC-2`),
     - Immediately after `HotSwapLS` in `executeSwitchLocked`, `CommitDeferredWinCredIfSafe`, and `ReconcilePinnedAccount` (`AC-1`),
     - Immediately after `SyncSameAccountSessionLS` in `MaintainWinCredSessionLease` and `healBusyWinCredPlaceholderLease` (`AC-1`),
     - Periodically in `Engine.Run` when `agentBusy` (or `pendingWinCredCommit`) is true and `Proxy.LastActivityAt()` is older than `45s` (throttled to `60s`, `AC-3`).
