# Implementation Plan: Instant Busy Account Label Sync (`SDD 061`)

- **Spec:** `specs/061-instant-busy-account-label-sync/spec.md`
- **Status:** `completed`

## 1. Root Cause & Existing Assets
- **Root Causes Verified on Live `Antigravity.exe` (`PID 52280`) & `hub_64239.json` (`PID 53188`):**
  1. **Preload `v4` (`app.asar`) vs `Observer v9`:** Live `Antigravity.exe` (`PID 52280`) runs Preload `v4` (while Preload `v9` is staged in `app.asar.agy-staged`). Preload `v4` supports live `maybeHotUpgradeObserver` via `/api/ui-sync/observer.js` + `window.__agyRefreshStatusNow()`, but never calls `window.__agySetProxyEmail(...)`, leaving `hk.proxyEmail == ""` in `Observer v9`.
  2. **Stale `name` & `profilePictureUrl` + WebSocket Onboarding Revert:** Antigravity `2.40.1` (`main.js` `settings-nav-item-Account`) renders `l = name || email || "Account"` and `hzb` avatar `src = profilePictureUrl`. `Observer v9`'s `patchStatusObj` only updated `userStatus.email`, leaving `userStatus.name = "Hòa Nguyễn Hòa"` and `userStatus.profilePictureUrl` from the deferred account; additionally `hk.onWsFrame` extracted unpatched `st.em` from `rawParse` before `Z0b`'s `JSON.parse`, reverting `agy.onboarding.lastLoginUsername` to the old email.
  3. **Daemon Boot Override Seeding:** `switcher.Engine.restoreProxyBreadcrumb()` restores `pendingWinCredCommit = true` and `proxyActiveEmail` from `logs/proxy_active_target.json` on daemon boot, but `main.go` called `uiSyncHub.SeedEmail(...)` (`proxyOverride = false`), leaving `proxy_override` unset on initial reconnect until a later switch or onboarding tick.
- **Assets Reused:**
  - `booster/internal/uisync/observer.go` (`ObserverVersion`, `RenderMainWorldObserverJS`, `renderPreloadObserverSnippet`)
  - `booster/internal/uisync/hub.go` (`Hub`, `SyncEvent`, `NotifyWithOverride`, `SeedEmail`)
  - `booster/internal/switcher/engine.go` (`restoreProxyBreadcrumb`, `IsDeferredWinCredPending`, `switchViaPerStepProxy`, `HandleProxyAuthFailure`, `SetProxyEndpointURL`)
  - `booster/internal/server/server.go` (`buildUISyncSnapshot`, `/api/ui-sync/status`, `/api/ui-sync/wait`)
  - `booster/cmd/as-oauth-booster/main.go` (`uiSyncHub` boot seeding)

## 2. Technical Design
1. **`booster/internal/uisync/hub.go`:**
   - Extend `SyncEvent` with `DisplayName string` (`json:"display_name,omitempty"`) and `AvatarURL string` (`json:"avatar_url,omitempty"`).
   - Store a concurrency-safe per-email `AccountProfile{DisplayName, AvatarURL}` map inside `Hub`, populated via `Hub.SetProfile(email, displayName, avatarURL string)` (which also bumps `seq` & wakes waiters if `email == lastEmail` and profile fields changed).
   - Add `Hub.SeedEmailWithOverride(email string, proxyOverride bool)` so daemon startup after `restoreProxyBreadcrumb()` preserves `proxy_override: true` from millisecond 0 (`AC-3`).
2. **`booster/internal/uisync/observer.go` (`ObserverVersion = 10`):**
   - Bump `ObserverVersion = 10` (`AC-1`).
   - Upgrade `window.__agySetProxyEmail(email, name, avatar)` / `hk.setProxyProfile` with `hk.proxySeq` manual epoch tracking so synchronous/manual calls in preload v10 or tests are never clobbered by in-flight async status fetches.
   - Add `hk.syncProxyState()` inside main-world `observer.js` that fetches `base + "/api/ui-sync/status"` (`cache: "no-store"`, `220ms` race timeout), reads `{proxy_override, email, display_name, avatar_url}`, and updates `hk.proxyEmail`, `hk.proxyName`, `hk.proxyAvatar`.
   - Invoke `hk.syncProxyState()` automatically:
     - On `Observer v10` initialization (triggering `hk.rawFire()` immediately when `proxy_override` is active so Preload `v4` windows self-heal on hot-upgrade without needing another switch!),
     - Inside `hk.fire` (`window.__agyRefreshStatusNow`) and `600000ms` / `focus` refresh callbacks before firing `rawCb()`,
     - Lazily once inside `hk.onFetch` (`/GetUserStatus`) if `!hk.proxyLoaded`.
   - Upgrade `hk.patchStatusObj(o)` (`AC-2`):
     - When `hk.proxyEmail` is set and `us` (`o.userStatus || o.user_status`) is an object:
       - Detect `wasForeign = typeof us.email === "string" && us.email.trim().toLowerCase() !== pe.toLowerCase()`.
       - Set `us.email = pe`.
       - If `hk.proxyName` is non-empty, set `us.name = hk.proxyName`; else if `wasForeign && us.name`, clear `us.name = ""` so Antigravity renders `pe` instead of the stale foreign display name.
       - If `hk.proxyAvatar` is non-empty, set `us.profilePictureUrl` (and `us.profile_picture_url` if present); else if `wasForeign`, clear stale `us.profilePictureUrl = ""` / `us.profile_picture_url = ""`.
   - Upgrade `hk.onWsFrame` and `hk.onFetch` (`AC-2`):
     - In `hk.onWsFrame`, when `f.type === "data"` on a tracked `/GetUserStatus` stream and `hk.proxyEmail` is active, patch `f.payload` / `f.data` via `patchStatusObj`, repack `ev = repackWsEv(ev, JSON.stringify(f))`, and set `em = hk.proxyEmail` so `startStreamSync` never reverts `agy.onboarding.lastLoginUsername` back to the stale WinCred email.
     - In `hk.onFetch` (`/GetUserStatus`), support both plain `application/json` and Connect-framed `application/connect+json` / `application/grpc-web+json`.
   - Update `renderPreloadObserverSnippet` (for future `app.asar.agy-staged` promotion) to pass `(data?.email, data?.display_name, data?.avatar_url)` to `window.__agySetProxyEmail`.
3. **`booster/internal/switcher/engine.go`, `booster/internal/server/server.go`, `booster/cmd/as-oauth-booster/main.go` (`AC-2`, `AC-3`):**
   - Add `Engine.IsDeferredWinCredPending() bool` and lightweight Google UserInfo profile resolver/cache (`EngineDeps.UserInfoURL`, `EngineDeps.OnUIProfile func(email, displayName, avatarURL string)`, `Engine.AccountProfile(email string) (displayName, avatarURL string)`), triggered non-blockingly on `executePerStepProxySwitchLocked`, `handleProxyStepFailover`, and `SetProxyEndpointURL` (when `IsDeferredWinCredPending()` is true).
   - Wire `OnUIProfile -> uiSyncHub.SetProfile` and `uiSyncHub.SeedEmailWithOverride(swEngine.InitialActiveEmail(), swEngine.IsDeferredWinCredPending())` in `main.go`.
   - Include `display_name`, `avatar_url`, and fallback `DeferredWinCredPending` consistency in `server.go` (`buildUISyncSnapshot` and `/api/ui-sync/wait`).
