# Tasks: Deterministic Account Switching & Seamless Agent Continuity

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Write failing regression tests in `ls_rpc_test.go`, `continuity_test.go`, and `switcher_test.go` covering excluded-PID hub polling + stale-hub detection, pre-switch snapshot + model-validated continuation dispatch, smart-switch candidate failover on bad token, already-active no-op, and post-kill credential reassertion
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/idlegate/ls_rpc_test.go`, `booster/internal/guiwatch/continuity_test.go`, `booster/internal/switcher/switcher_test.go`
  - **Verify:** `cd booster && go test ./internal/idlegate ./internal/guiwatch ./internal/switcher`

- [x] **T2:** Implement `WaitForAccountEmailAcrossHubsExcluding`, `SmartFocusConversationRPC`, `QuerySupportedModelIDsRPC`, and broader interrupted-transcript inspection in `ls_rpc.go`, plus `CapturePreSwitchThreads` and model-validated `HandleSwitchTransitionWithThreads` in `continuity.go`
  - **Covers:** AC-1, AC-3
  - **Files:** `booster/internal/idlegate/ls_rpc.go`, `booster/internal/guiwatch/continuity.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/idlegate ./internal/guiwatch`

- [x] **T3:** Fix `DefaultWriteCompositeCredentials` (`auth_method: "consumer"` dual schema, no `AuthLogoutRPC`), add `WaitForSingleObject` + post-kill WinCred reassertion + self-healing hub retry in `wincred_windows.go`, and wire pre-switch snapshotting, candidate failover, and `OnSwitched` threads in `engine.go` & `main.go`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/wincred_windows.go`, `booster/internal/switcher/engine.go`, `booster/cmd/as-oauth-booster/main.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test -v -count=1 ./...`

- [x] **T4:** Rebuild & deploy live `AGY-OAuth-Booster.exe`, clean stale dead `hub_*.json` / `ls_*.json` files safely, verify `/api/status`, pass `sdd_helper.py audit` (`6/6`), and push to `origin/main`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `specs/015-reliable-switch-and-agent-continuity/spec.md`, `specs/015-reliable-switch-and-agent-continuity/tasks.md`
  - **Verify:** `cd booster && go test -v -count=1 ./...`

- [x] **T5:** Add bounded `MaxAutoWaitIdle` (`20s` / `8s` critical) + step-boundary settle for continuous multi-agent loops, filter subagents (`rootConversationId`), preserve per-thread `modelId -> MODEL_PLACEHOLDER_*` & `IsMainPane` focus, defeat post-kill SQLite zombie `RUNNING` false-skips, and verify post-send `stepCount` advancement
  - **Covers:** AC-2, AC-3
  - **Files:** `booster/internal/idlegate/ls_rpc.go`, `booster/internal/guiwatch/continuity.go`, `booster/internal/guiwatch/continuity_test.go`, `booster/internal/switcher/engine.go`, `booster/internal/switcher/switcher_test.go`
  - **Verify:** `cd booster && go test -v -count=1 ./...`
