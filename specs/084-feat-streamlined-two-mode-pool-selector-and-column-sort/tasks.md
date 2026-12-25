# Tasks: Streamlined 2-Mode Rotation Architecture (Option A) & Interactive Column Sort (`084`)

- [x] **T1 — One-time `EnsureRecommendedSplitDefault` migration to `split` mode with idempotent user-choice preservation (AC-2)**
  - Files:
    - `booster/internal/switcher/config.go`
    - `booster/cmd/as-oauth-booster/main.go`
  - Tests:
    - `booster/internal/switcher/primer_dual_5h_test.go`
  - Verify: `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestEnsureRecommendedSplitDefault" ./internal/switcher`

- [x] **T2 — Streamlined 2-option `#cfgPoolMode` UI, legacy API zero-clobber & interactive `#thSortGemini`/`#thSortClaude` column sort with loading-empty-error Chromium CDP DOM verification (AC-1, AC-3)**
  - Files:
    - `booster/internal/server/ui/index.html`
  - Tests:
    - `booster/internal/server/server_test.go`
  - Verify: `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestServer_RotationPoolSelector_APIAndControlCenterUI|TestServer_SplitPoolAndTotals_APIAndControlCenterUI|TestControlCenterUI_HeadlessChromiumDOM_PresetsSteppersRaceAndViewportWrap" ./internal/server`
