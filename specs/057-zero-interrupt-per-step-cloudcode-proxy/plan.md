# Plan: Zero Interrupt Per Step Cloudcode Proxy

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.25.7 standard library (`net/http`, `compress/gzip`, `sync/atomic`, `encoding/json`) + embedded Vanilla JS UI Sync Observer (`booster/internal/uisync/observer.go`) + Control Center (`booster/internal/server/ui/index.html`), zero external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/idlegate/ls_rpc.go`: `LanguageServerHub`, `ParseLiveDaemonHubs`, `postConnectRPC`, `IsLanguageServerProcessAlive`.
  - `booster/internal/switcher/engine.go`: `Engine`, `EngineDeps`, `EngineStatus`, `SwitchManualWithOptions`, `QueueOrExecuteManualSwitch`, `TriggerAutoSwitch`, `executePreparedSwitchLockedWithOptions`, `Engine.Run`, `QuotaStore`, `TokenRefresher`.
  - `booster/internal/uisync/observer.go`: `ObserverVersion` (`8 -> 9`), `RenderMainWorldObserverJS`, `renderPreloadObserverSnippet`.
  - `booster/internal/server/server.go` & `booster/cmd/as-oauth-booster/main.go`: HTTP mux registration (`/cloudcode-pa/`), lifecycle startup ordering, and `shouldMarkUserQuit` clean detach hook.
- **Shared Utilities:** `QuotaStore.FetchAccountQuota`, `vault.StoredCredential` (`ProjectID`), `loopbackRPCHTTPTransport`.

## Architecture, Data Model & Contracts
- **1. Loopback CCPA Reverse Proxy (`booster/internal/ccpaproxy/proxy.go` — AC-1, AC-3):**
  - Struct `TargetAccount`: `{Email, AccessToken, RefreshToken, ProjectID string; Expiry time.Time}`.
  - `Proxy` holds `atomic.Pointer[TargetAccount]`, upstream base URL (`default "https://daily-cloudcode-pa.googleapis.com"`), streaming `http.Client` (`ForceAttemptHTTP2: true`, `Timeout: 0`, `ResponseHeaderTimeout: 90s`), and injected callbacks:
    - `RefreshAccount func(ctx context.Context, email string, force bool) (TargetAccount, error)`
    - `ResolveProjectID func(ctx context.Context, email string, accessToken string) (string, error)`
    - `FailoverAccount func(ctx context.Context, failedEmail string, statusCode int, reason string) (TargetAccount, bool)`
  - **Loopback Guard:** `isLoopbackRemoteAddr(r.RemoteAddr)` rejects non-`127.0.0.1`/`::1` callers with `403 Forbidden`.
  - **Envelope Rewriter (`RewriteProjectEnvelope`):**
    - Transparently handles both plain JSON and `Content-Encoding: gzip` (`GzipRequestMinBytes = 1024` in `language_server.exe`).
    - Unmarshals ONLY top-level keys into `map[string]json.RawMessage` so `"request"` (`contents`, `thoughtSignature`, `signature`, `tools`, numbers) stays 100% byte-identical.
    - Rewrites top-level `"project"` when present (and updates/clears `"cloudaicompanionProject"` on `:loadCodeAssist` when switching accounts), re-applying `gzip` if incoming payload was gzipped.
  - **Zero-Buffer SSE Streaming & Pre-Header Failover Retry:**
    - Buffers incoming request bytes in memory before upstream round-trip so pre-stream retries can replay the exact request body.
    - On upstream `401 Unauthorized`: calls `RefreshAccount(ctx, target.Email, true)` once; if token refresh fails (`invalid_grant`) or retry still returns `401`, invokes `FailoverAccount(ctx, target.Email, 401, "auth_revoked")` and retries seamlessly on the promoted backup account!
    - On upstream `429 Too Many Requests`: invokes `FailoverAccount(ctx, target.Email, 429, "quota_exhausted")` and retries seamlessly on the promoted backup account before writing response headers to `language_server.exe`!
    - Streams `200 OK` SSE chunks directly via `http.Flusher` without buffering, keeping any in-flight stream bound to the TCP connection it started on while concurrent new requests immediately use the newly swapped `atomic.Pointer[TargetAccount]`.
- **2. Connect-RPC `SetCloudCodeURL` Binding & Deferred WinCred Commit (`idlegate/ls_rpc.go`, `switcher/engine.go` — AC-2):**
  - Add `SetCloudCodeURLRPC(ctx context.Context, baseURL, csrfToken, cloudCodeURL string) error` and `DefaultUpstreamCloudCodeURL = "https://daily-cloudcode-pa.googleapis.com"` in `idlegate/ls_rpc.go`.
  - Add `CloudCodeProxy *ccpaproxy.Proxy` and `SetCloudCodeURL func(ctx context.Context, cloudCodeURL string) (int, error)` to `EngineDeps`, plus `SetProxyEndpointURL(proxyURL string)` and `DetachCloudCodeProxy(ctx context.Context)` on `*Engine`.
  - Track `boundHubPIDs map[uint32]string`, `proxyActiveEmail string`, `pendingWinCredCommit bool`, and optional disk breadcrumb `logs/proxy_active_target.json` so daemon hot-reloads preserve deferred proxy targets across restarts!
  - **Per-Step Switch Execution (`executePreparedSwitchLockedWithOptions` & `SwitchManualWithOptions` & `QueueOrExecuteManualSwitch` & `TriggerAutoSwitch`):**
    - When `e.isPerStepProxyReady()` is true AND `IdleGate` has active turns (`!force`):
      - **NO `waitLiveRPCTurnBoundary` wait!** Instead, immediately resolve target's `AccessToken` + `ProjectID`, call `CloudCodeProxy.SetTarget(...)`, set `e.pinnedEmail = targetEmail`, `e.proxyActiveEmail = targetEmail`, `e.pendingWinCredCommit = true`, persist breadcrumb, sync onboarding storage (`syncOnboardingState(targetEmail, true)`), notify `OnUISync(targetEmail)`, log `PROXY_STEP_SWITCH` to `switch_timeline.log`, and return `SwitchResult{HotSwapped: true, Reason: "per_step_proxy_handoff"}` in `<350ms`!
      - Also update `Engine.Run`: when `e.isPerStepProxyReady()` is true, proactive threshold auto-switches (`<= 10%` 5h / `<= 1%` Weekly) do NOT need to defer for 20 minutes behind `ShouldDeferProactiveAutoSwitchWhileBusy` — they immediately execute a `0ms` Per-Step Proxy Switch so active long-running FL Studio agents smoothly roll over to the fresh account on their very next step before ever hitting 0%!
    - **Deferred WinCred Commit (`commitDeferredWinCredIfSafe` in `Engine.Run`):**
      - Every tick in `Engine.Run`, ensure all live `LanguageServerHub` PIDs are bound via `SetCloudCodeURLRPC(proxyURL)`.
      - When `e.pendingWinCredCommit` is true:
        - If `!isEffectiveLiveRPCTurnBusy(gst)` (all chats naturally idle) OR live hub `GetAuthStatus` reports `hasValidAuth == false` (underlying old `AuthClient` token expired/revoked): acquire `switchMu`, write `Account B` to `WinCred`, call `HotSwapLS(Account B)`, clear `pendingWinCredCommit = false` & remove breadcrumb, and log `DEFERRED_WINCRED_COMMIT`!
- **3. `ObserverVersion = 9` Instant UI Email Override & `/cloudcode-pa/` Route (`uisync/observer.go`, `server/server.go`, `cmd/as-oauth-booster/main.go`, `server/ui/index.html` — AC-4):**
  - Bump `ObserverVersion = 9` in `booster/internal/uisync/observer.go`:
    - Sync `window.__agyActiveEmail` from `preload` (`syncOnboardingStorage` / `/api/ui-sync/wait`) into main world.
    - Rewrite `userStatus.email = window.__agyActiveEmail` on `/GetUserStatus` JSON payloads (`onFetch`, `onWsFrame`, `onJsonParse`) whenever `window.__agyActiveEmail` is non-empty, so Antigravity's status bar reflects the Per-Step Proxy account in `<0.3s` even while `WinCred` commit is deferred!
  - Mount `/cloudcode-pa/` on `server.Server` (`SetCloudCodeProxy(p *ccpaproxy.Proxy)`), wire `ccpaproxy.New(...)` in `main.go` (enabling `SetProxyEndpointURL(uiURL + "/cloudcode-pa")` right after `ln` begins serving, and calling `swEngine.DetachCloudCodeProxy` on intentional user quit), and surface a crisp badge in `EngineStatus` / Control Center (`⚡ Tiếp nối từng bước · Chờ đồng bộ nền WinCred` when `deferred_wincred_pending == true`).

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -ldflags="-s -w -H=windowsgui" -o ..\AGY-OAuth-Booster.new.exe .\cmd\as-oauth-booster`
- **Test:** `go test -count=1 ./internal/ccpaproxy ./internal/idlegate ./internal/uisync ./internal/switcher ./internal/server ./cmd/as-oauth-booster`
- **Lint:** `go vet ./...`

## Risks & Mitigations
- **Risk:** Sending `SetCloudCodeURL` before `127.0.0.1:18990/cloudcode-pa` is listening.
  - **Mitigation:** Call `swEngine.SetProxyEndpointURL(uiURL + "/cloudcode-pa")` strictly after `listenDaemonTCP` succeeds and `httpSrv.Serve(ln)` goroutine is started (verified with a quick loopback readiness probe).
- **Risk:** User exits `AGY-OAuth-Booster` from system tray while `language_server.exe` still points at `127.0.0.1:18990/cloudcode-pa`.
  - **Mitigation:** On `shouldMarkUserQuit(reason)`, call `swEngine.DetachCloudCodeProxy` to restore `https://daily-cloudcode-pa.googleapis.com` across all live hubs before shutting down `httpSrv`.
- **Risk:** Gzipped `>= 1024B` request bodies or `thoughtSignature` corruption when rewriting `"project"`.
  - **Mitigation:** Decompress `gzip` transparently and unmarshal ONLY top-level keys into `map[string]json.RawMessage`, leaving `"request"` byte-for-byte untouched.
