# Tasks: Concurrency-Aware Agent & Subagent Tracking and Adaptive Switch Timing

- [x] **T1 (AC-1, AC-2, AC-3 — RED Tests):** Add failing tests in `booster/internal/idlegate/ls_rpc_test.go` and `booster/internal/switcher/switcher_test.go` verifying separate `ActiveAgentCount` + `ActiveSubagentCount` detection (including parent-idle/subagent-running gate lock), adaptive headroom scaling under multi-agent/subagent load, and waiting for `ActiveSubagentCount == 0` before switching.
  - Files: `booster/internal/idlegate/ls_rpc_test.go`, `booster/internal/switcher/switcher_test.go`
  - Verify: `cd booster && go test -run "TestQueryActiveAgentCounts|TestAdaptiveMultiAgentSwitch" ./...`
- [x] **T2 (AC-1 — Subagent-Aware IdleGate):** Implement `QueryActiveAgentCountsRPC` in `ls_rpc.go` and wire `ActiveAgentCount` + `ActiveSubagentCount` through `detector.go`, `detector_windows.go`, and `gate.go`.
  - Files: `booster/internal/idlegate/ls_rpc.go`, `booster/internal/idlegate/detector.go`, `booster/internal/idlegate/detector_windows.go`, `booster/internal/idlegate/gate.go`
  - Verify: `cd booster && go test ./internal/idlegate`
- [x] **T3 (AC-2, AC-3 — Adaptive Switch Planner & UI Display):** Implement `ComputeAdaptiveSwitchPlan`, `EvaluateAutoSwitchTriggerWithCounts`, and `waitOptimalSwitchBoundary` in `engine.go`, surface live agent/subagent counts in `index.html`, run full `go test ./...`, hot-swap `AGY-OAuth-Booster.exe`, and push to `origin/main`.
  - Files: `booster/internal/switcher/engine.go`, `booster/internal/server/ui/index.html`
  - Verify: `cd booster && go test -count=1 ./...`
- [x] **T4 (AC-4 — Post-Switch Wakeup Deduplication Guard):** Add RED->GREEN test `TestVerifyAndResumePostSwitch_NoDuplicateWhenFirstSendErrorsAfterAdvancingStep` and `hasThreadAdvancedSinceSend` check in `continuity.go` so transient lock conflicts with native server-restart notices never dispatch duplicate resume prompts.
  - Files: `booster/internal/guiwatch/continuity.go`, `booster/internal/guiwatch/continuity_test.go`
  - Verify: `cd booster && go test -run TestVerifyAndResumePostSwitch_NoDuplicateWhenFirstSendErrorsAfterAdvancingStep ./internal/guiwatch`
