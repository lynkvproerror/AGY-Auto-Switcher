# Tasks: 100% Fully Automatic All-Pool Weekly & 5h Timer Activation (`082`)

- [x] **T1 — Default/migrate `PreWarm5hAll=999` and auto-prime both Gemini & Claude·GPT 5h clocks in `auto`/`split`/`both` modes (AC-1, AC-2)**
  - Files:
    - `booster/internal/switcher/config.go`
    - `booster/internal/switcher/primer.go`
  - Tests:
    - `booster/internal/switcher/primer_dual_5h_test.go`
    - `booster/internal/switcher/primer_test.go`
  - Verify: `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestPrime|TestConfigAutoPrime" ./internal/switcher`

- [x] **T2 — Remove manual 5h prime button from Control Center UI with loading-empty-error DOM safety & auto-trigger on tier/config updates (AC-3)**
  - Files:
    - `booster/internal/server/server.go`
    - `booster/internal/server/ui/index.html`
  - Tests:
    - `booster/internal/server/server_test.go`
  - Verify: `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestServer_PrimeTimersDual5hAndPreWarmSelector|TestServer_AutoPrimeConfigAndManualEndpoint" ./internal/server`
