# Tasks: Detect And Report Tos Restricted Accounts

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Detect & persist `TosRestricted` across `QuotaStore` (`:onboardUser` zero-token concurrent probe + `:loadCodeAssist`/`:retrieveUserQuotaSummary` 403 classification), `PrimeAccountPool`, `ccpaproxy` `tos_403` failover, active-account evacuation, and absolute-bottom `Candidate` sorting (below all `status="off"` disabled accounts) + `EngineStatus` summary fields
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/tos_restricted_test.go`, `booster/internal/switcher/quota.go`, `booster/internal/switcher/primer.go`, `booster/internal/switcher/sorter.go`, `booster/internal/switcher/engine.go`, `booster/internal/ccpaproxy/proxy.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 -run "TestTosRestricted|TestProTrial|TestVerifyRequired" ./internal/switcher/...`
- [x] **T2:** Expose ToS-restricted metadata & appeal launcher across `browserscan`, `/api/status`, `/api/switcher/refresh-quota`, and `/api/switcher/open-verify`, and implement red-highlighted `.tos-restricted-row`, absolute-bottom column sort, `#tosRestrictedBanner` summary report, and 1-click `📨 Kháng nghị ↗` action in Control Center UI
  - **Covers:** AC-1, AC-3, AC-4, AC-5
  - **Files:** `booster/internal/server/tos_restricted_server_test.go`, `booster/internal/browserscan/scanner.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`, `booster/internal/switcher/split_pool.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 -run "TestTosRestricted" ./internal/server/... ./internal/switcher/... && go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/browserscan/...`
