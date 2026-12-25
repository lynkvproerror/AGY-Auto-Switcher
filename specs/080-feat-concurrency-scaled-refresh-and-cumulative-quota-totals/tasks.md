# Tasks: Concurrency-Scaled Quota Refresh, Multi-Agent Auto-Pool Timing & Cumulative Quota Totals (`080`)

- [x] **T1 — Concurrency-scaled refresh cadence, dual-activity `auto` pool escalation & multi-agent pre-gen burst guard (AC-1, AC-2, AC-3)**
  - Files:
    - `booster/internal/switcher/concurrency_cadence.go`
    - `booster/internal/switcher/engine.go`
    - `booster/internal/ccpaproxy/proxy.go`
  - Tests:
    - `booster/internal/switcher/concurrency_and_totals_test.go`
  - Verify: `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestConcurrencyRefreshCadence|TestAutoPoolEscalatesToBothUnderConcurrentGeminiAndClaude|TestMultiAgentBurstPreGenThresholdRotatesWithoutZeroingQuota|TestStrictThreshold_Decoupled" ./internal/switcher`

- [x] **T2 — Cumulative total `%` Weekly & Hourly (5h) quota in `ComputePoolTotals`, `/api/status`, and `#poolTotalsBar` UI with loading-empty-error DOM safety (AC-4)**
  - Files:
    - `booster/internal/switcher/pool_totals.go`
    - `booster/internal/server/ui/index.html`
  - Tests:
    - `booster/internal/switcher/concurrency_and_totals_test.go`
    - `booster/internal/server/server_test.go`
  - Verify: `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestCumulativePoolTotals|TestPoolTotals|TestServer_SplitPoolAndTotals_APIAndControlCenterUI" ./internal/switcher ./internal/server`
