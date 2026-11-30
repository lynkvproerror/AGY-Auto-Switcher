# Implementation Plan: Parallel Worker Pool, Concurrent Account RPCs & Live Progress for Bulk Quota Refresh

## 1. Architecture & Reusable Assets
- **`booster/internal/switcher/quota.go`:**
  - Configure `NewQuotaStore`'s `http.Client` with a tuned `*http.Transport` (`ForceAttemptHTTP2: true, MaxIdleConns: 32, MaxIdleConnsPerHost: 16, MaxConnsPerHost: 24, IdleConnTimeout: 90 * time.Second`) so 8 concurrent workers multiplex warm TLS/HTTP2 streams instead of hitting Go's default `MaxIdleConnsPerHost = 2` bottleneck.
  - Add `FetchAccountQuotaNoSave(ctx, cred, refresher) (AccountQuota, error)` alongside `FetchAccountQuota` (which calls `FetchAccountQuotaNoSave` + `SaveToDisk()`) so full-batch refreshes write disk once at completion.
  - When `projectID != ""` (e.g. `"aicode-consumers"`), run `/v1internal:loadCodeAssist` and `/v1internal:retrieveUserQuotaSummary` **concurrently** via a 2-goroutine `sync.WaitGroup`; if either returns `HTTP 401` and `!didRefresh`, refresh the token once under a mutex/single step and retry cleanly; if `loadCodeAssist` returns a different non-empty `resolvedProject != projectID`, re-fetch `retrieveUserQuotaSummary` for `resolvedProject`.
- **`booster/internal/switcher/engine.go`:**
  - Add `RefreshDone int` and `RefreshTotal int` to `EngineStatus` (`json:"refresh_done,omitempty"`, `json:"refresh_total,omitempty"`).
  - Add `singleflight`-style batch coalescing (`batchMu`, `batchFlight *refreshFlight`) on `RefreshQuotas(ctx, "")` so concurrent manual + periodic calls share a single execution without firing `2x` requests.
  - Execute `RefreshQuotas(ctx, "")` across a bounded `8`-worker pool (`maxQuotaRefreshWorkers = 8`), prioritizing the currently active account at index `0`, updating `refreshDone` + `statusMsg` (`"🔄 Đang cập nhật nhanh (X/N tài khoản)..."`) atomically as each account completes, and calling `e.deps.Quotas.SaveToDisk()` once at the end.
- **`booster/internal/server/ui/index.html`:**
  - Display `'⏳ Đang cập nhật (' + (sw.refresh_done || 0) + '/' + sw.refresh_total + ')...'` when `sw.state === 'REFRESHING_QUOTA'` and `sw.refresh_total > 0`.
  - Add adaptive fast polling (`450ms`) while `sw.state === 'REFRESHING_QUOTA'` after clicking `"🔄 Cập nhật toàn bộ"`, displaying a completion toast with elapsed milliseconds once finished.

## 2. File Touch List (`<= 5` files)
1. `booster/internal/oauthflow/flow.go`
2. `booster/internal/switcher/quota.go`
3. `booster/internal/switcher/engine.go`
4. `booster/internal/server/ui/index.html`
5. `booster/internal/switcher/switcher_test.go`

## 3. Verification
- Test-First TDD (`RED -> GREEN`), `go test -count=1 ./...`, `sdd_helper.py audit` (`6/6`), live wall-clock benchmark of `RefreshQuotas` on all `23` production accounts, and `git push origin main`.
