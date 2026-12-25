# Tasks: Automatic Weekly & 5h Timer Activation for All Accounts (`083`)

- [x] **T1 — Prime Weekly & 5h clocks and auto-rollover expired buckets across `status="off"` and unticked-tier accounts while preserving rotation lockouts (AC-1, AC-2, AC-3)**
  - Files:
    - `booster/internal/switcher/primer.go`
    - `booster/internal/switcher/engine.go`
  - Tests:
    - `booster/internal/switcher/primer_dual_5h_test.go`
    - `booster/internal/switcher/primer_test.go`
  - Verify: `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestPrime|TestRefreshExpiredResetBuckets|TestTierToggles" ./internal/switcher`
