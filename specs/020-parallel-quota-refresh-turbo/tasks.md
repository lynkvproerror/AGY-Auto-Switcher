# Tasks: Parallel Worker Pool, Concurrent Account RPCs & Live Progress for Bulk Quota Refresh

- [x] **T1:** Add failing TDD unit tests in `switcher_test.go` asserting `8`-worker parallel pool (`16` simulated `65ms`-RTT accounts in `< 650ms`), concurrent `loadCodeAssist` + `retrieveUserQuotaSummary`, `singleflight` coalescing, `RefreshDone`/`RefreshTotal`, and `HTTP 401` retry
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/switcher_test.go`
  - **Verify:** `cd booster && go test -v -run TestRefreshQuotas_ParallelPoolAndSingleflight ./internal/switcher`
- [x] **T2:** Implement pooled HTTP/2 `Transport` in `flow.go` and `quota.go`, concurrent `loadCodeAssist` + `retrieveUserQuotaSummary` and `FetchAccountQuotaNoSave` in `quota.go`, plus `8`-worker pool, `singleflight` coalescing, single disk flush, and `RefreshDone`/`RefreshTotal` telemetry in `engine.go`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/oauthflow/flow.go`, `booster/internal/switcher/quota.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `cd booster && go test -count=1 ./internal/switcher ./internal/oauthflow`
- [x] **T3:** Add live `(X/N)` progress display and `450ms` fast status polling during `REFRESHING_QUOTA` in `index.html`, run full `go test -count=1 ./...`, hot-swap `AGY-OAuth-Booster.exe`, benchmark live 23-account refresh latency, and push to `origin/main`
  - **Covers:** AC-4
  - **Files:** `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test -count=1 ./...`
