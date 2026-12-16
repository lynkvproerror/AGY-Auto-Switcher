# Tasks: Zero Interrupt Per Step Cloudcode Proxy

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Write failing TDD tests and implement `ccpaproxy` (loopback guard, gzip-aware `json.RawMessage` `"project"` rewriter, concurrent SSE step isolation, and pre-stream `401`/`429` transparent failover retry)
  - **Covers:** AC-1, AC-3
  - **Files:** `booster/internal/ccpaproxy/proxy_test.go`, `booster/internal/ccpaproxy/proxy.go`
  - **Verify:** `go test -count=1 ./internal/ccpaproxy`
- [x] **T2:** Write failing TDD tests (including isolated real `language_server.exe` `SetCloudCodeURL` verification) and implement `SetCloudCodeURLRPC` in `idlegate` + `ObserverVersion = 9` active email sync in `uisync`
  - **Covers:** AC-1, AC-2, AC-4
  - **Files:** `booster/internal/idlegate/ls_rpc_test.go`, `booster/internal/idlegate/ls_rpc.go`, `booster/internal/uisync/observer_test.go`, `booster/internal/uisync/observer.go`
  - **Verify:** `go test -count=1 ./internal/idlegate ./internal/uisync`
- [x] **T3:** Write failing TDD tests and implement instant Per-Step Proxy Switching, `401`/`429` proxy failover callbacks, `Deferred WinCred Commit`, and `DetachCloudCodeProxy` in `switcher`
  - **Covers:** AC-2, AC-3, AC-4
  - **Files:** `booster/internal/switcher/per_step_proxy_test.go`, `booster/internal/switcher/engine.go`, `booster/internal/switcher/wincred_windows.go`
  - **Verify:** `go test -count=1 -run "TestPerStepProxy|TestPendingSwitch|TestInstantAutoSwitch" ./internal/switcher`
- [x] **T4:** Write failing TDD tests and wire `/cloudcode-pa/` into `server.go`, `ui/index.html`, and `cmd/as-oauth-booster/main.go`, then run full suite + `go vet`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `go test -count=1 ./internal/ccpaproxy ./internal/idlegate ./internal/uisync ./internal/server ./cmd/as-oauth-booster && go vet ./...`
