# Tasks: Zero-Restart RAM Hot-Swap, Prompt Deduplication & Cross-Cohort Model Remapping

- [x] **T1 (AC-1..AC-4 — RED Tests):** Add failing unit tests in `ls_rpc_test.go`, `continuity_test.go`, and `switcher_test.go` covering disabled model filtering + `carbon<->hydrogen` tier aliasing, single-send guarantee on slow `HTTP 200` hydration, post-switch `unknown model key` auto-rescue, and zero-restart RAM hot-swap path (`HotSwapLS` skipping `RecycleLSWithReassert` & prompt injection while falling back on miss).
  - Files: `booster/internal/idlegate/ls_rpc_test.go`, `booster/internal/guiwatch/continuity_test.go`, `booster/internal/switcher/switcher_test.go`
  - Verify: `cd booster && go test -run "TestQueryModelCatalog_AliasesAndSkipsDisabled|TestVerifyAndResumePostSwitch_SingleSendAfterHTTP200|TestVerifyAndResumePostSwitch_RescuesPostSwitchUnknownModelError|TestEngine_HotSwapInRAMSkipsRecycle" ./...`
- [x] **T2 (AC-1, AC-3, AC-4 — LS RPC Helpers & Windows Hot-Swap):** Add `HasAuthTokenRPC`, `GetAuthStatusRPC`, `DetectRecentTrajectoryErrorRPC`, and tier-preserving codename aliasing + disabled filtering in `ls_rpc.go`, plus `TryHotSwapLanguageServer` in `wincred_windows.go`.
  - Files: `booster/internal/idlegate/ls_rpc.go`, `booster/internal/switcher/wincred_windows.go`
  - Verify: `cd booster && go test ./internal/idlegate ./internal/switcher`
- [x] **T3 (AC-1, AC-2, AC-4 — Continuity & Switcher Engine Integration):** Fix duplicate `HTTP 200` retry + add post-switch error thread rescue + `HandleHotSwapTransition` in `continuity.go`; integrate `HotSwapLS` + fallback in `engine.go` and `main.go`; run full `go test -count=1 ./...`, SDD `6/6`, push to `origin/main`, and hot-swap `AGY-OAuth-Booster.exe`.
  - Files: `booster/internal/guiwatch/continuity.go`, `booster/internal/switcher/engine.go`, `booster/cmd/as-oauth-booster/main.go`
  - Verify: `cd booster && go test -count=1 ./...`
