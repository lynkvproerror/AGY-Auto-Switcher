# Tasks: Cohort-Safe Candidate Selection, StepOffset Error Detection, 90s Post-Switch Watchdog & Anti-Drift Guard

- [x] **T1 (AC-1..AC-4 — RED Tests):** Write failing unit tests in `ls_rpc_test.go`, `continuity_test.go`, and `switcher_test.go` covering `stepOffset` 404 detection, alternate model exclusion, 90s watchdog, cohort ranking, and anti-drift guard (`Verify: cd booster && go test ./internal/idlegate ./internal/guiwatch ./internal/switcher`).
  - Files: `booster/internal/idlegate/ls_rpc_test.go`, `booster/internal/guiwatch/continuity_test.go`, `booster/internal/switcher/switcher_test.go`
  - Verify: `cd booster && go test ./internal/idlegate ./internal/guiwatch ./internal/switcher`
- [x] **T2 (AC-1, AC-2 — LS RPC StepOffset, Alternate Model Exclusion & Per-RPC HotSwap Timeouts):** Implement `RefreshModelConfigDataRPC`, `QueryActiveConversationModelsRPC`, `DetectRecentTrajectoryErrorDetailRPC`, `ResolveAlternateModelExcluding`, `DefaultReadWinCredEmail`, and split per-RPC timeouts in `DefaultTryHotSwapLanguageServer` (`Verify: cd booster && go test ./internal/idlegate ./internal/switcher`).
  - Files: `booster/internal/idlegate/ls_rpc.go`, `booster/internal/switcher/wincred_windows.go`
  - Verify: `cd booster && go test ./internal/idlegate`
- [x] **T3 (AC-1, AC-3, AC-4 — Watchdog, Cohort Ranking, PreSwapLogout & Anti-Drift Engine):** Implement `SupportedModels`/`UnsupportedModels` + `RankCandidatesForPoolAndModels`, `PreSwapLogoutLS` (`AuthLogoutRPC`) + email-based `ReconcilePinnedAccount`, `90s` `HandleHotSwapTransition` watchdog, and `OnModelIncompatible` wiring (`Verify: cd booster && go test -count=1 ./...`).
  - Files: `booster/internal/guiwatch/continuity.go`, `booster/internal/switcher/sorter.go`, `booster/internal/switcher/quota.go`, `booster/internal/switcher/engine.go`, `booster/cmd/as-oauth-booster/main.go`
  - Verify: `cd booster && go test -count=1 ./...`
