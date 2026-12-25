# Tasks: Dual-Stream 5h Timer Pre-Warming, Configurable Count & Manual Trigger UI (`081`)

- [x] **T1 — Dual-stream (Gemini + Claude·GPT) 5h pre-warming, active-slot 5h anchor & `PreWarm5hAll=999` support (AC-1, AC-2)**
  - Files:
    - `booster/internal/switcher/config.go`
    - `booster/internal/switcher/primer.go`
  - Tests:
    - `booster/internal/switcher/primer_dual_5h_test.go`
  - Verify: `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestPrime|TestConfigAutoPrime" ./internal/switcher`

- [x] **T2 — `POST /api/switcher/prime-timers` options, `#cfgPreWarm5hCount` selector & `#btnPrime5hNow` UI with loading-empty-error states (AC-3)**
  - Files:
    - `booster/internal/server/server.go`
    - `booster/internal/server/ui/index.html`
  - Tests:
    - `booster/internal/server/server_test.go`
  - Verify: `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestServer_PrimeTimersDual5hAndPreWarmSelector|TestServer_AutoPrimeConfigAndManualEndpoint" ./internal/server`
