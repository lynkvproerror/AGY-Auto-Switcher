# Tasks: Seamless RAM Verification, Inter-Step Protection & Auto-Resume

- [x] **T1:** Add TDD tests for Connect-RPC user status, detailed trajectories, `LoadTrajectory`, `SendUserCascadeMessage`, and hub polling in `booster/internal/idlegate/ls_rpc_test.go`, plus inter-step mid-turn & quota-error exemption tests in `booster/internal/idlegate/idlegate_test.go`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/idlegate/ls_rpc_test.go`, `booster/internal/idlegate/idlegate_test.go`
  - **Verify:** `cd booster && go test ./internal/idlegate` (RED before T2)

- [x] **T2:** Implement Connect-RPC helpers and hub wait loop in `booster/internal/idlegate/ls_rpc.go`, plus `WithMidTurnChecker` + transcript tail inspector in `booster/internal/idlegate/detector.go` and `booster/internal/idlegate/detector_windows.go`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/idlegate/ls_rpc.go`, `booster/internal/idlegate/detector.go`, `booster/internal/idlegate/detector_windows.go`
  - **Verify:** `cd booster && go test -v ./internal/idlegate`

- [x] **T3:** Write TDD tests for `ContinuityCoordinator` (`SKIPPED_ALREADY_RUNNING` vs `AUTO_RESUME_SENT`), `patcher.go` Site 16 (`GetUserStatus` slice), `vault.HealthMonitor` wake-up retries, and `/api/status` continuity field
  - **Covers:** AC-1, AC-2, AC-4, AC-5
  - **Files:** `booster/internal/guiwatch/continuity_test.go`, `booster/internal/guiwatch/patcher_cont_test.go`, `booster/internal/guiwatch/guiwatch_test.go`, `booster/internal/vault/health_test.go`, `booster/internal/server/server_test.go`
  - **Verify:** `cd booster && go test ./internal/guiwatch ./internal/vault ./internal/server` (RED before T4)

- [x] **T4:** Implement `Site 16` (`UserStatusEndpointConnectRPC`) in `patcher.go` and `ContinuityCoordinator` + timeline hooks in `watcher.go` / `continuity.go`
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/guiwatch/patcher.go`, `booster/internal/guiwatch/watcher.go`, `booster/internal/guiwatch/continuity.go`
  - **Verify:** `cd booster && go test -v ./internal/guiwatch`

- [x] **T5:** Implement wake-up retry in `health.go`, `/api/status` exposure in `server.go`, and wire continuity + `6000ms` `ReleaseDebounce` in `cmd/as-oauth-booster/main.go`
  - **Covers:** AC-3, AC-4, AC-5
  - **Files:** `booster/internal/vault/health.go`, `booster/internal/server/server.go`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `cd booster && go test -v -count=1 ./...`

- [x] **T6:** Rebuild `AGY-OAuth-Booster.exe` & `AGY_Auto_Switcher_Pro.exe`, verify live startup & `/api/status`, pass `sdd_helper.py audit`, check PII cleanliness, and push to `origin/main`
  - **Covers:** AC-1, AC-2, AC-3, AC-4, AC-5
  - **Files:** `specs/010-seamless-ram-check-and-resume/spec.md`, `specs/010-seamless-ram-check-and-resume/tasks.md`
  - **Verify:** `go test -v -count=1 ./...`, `--prepare-pro`, `sdd_helper.py audit`, `git push`

- [x] **T7:** Isolate manual UI `ExecuteSwitchWithGate` (`Site 17`: `ManualSwitchGateHook/Cave/Rdata` -> `AGYManSw`) from AutoSwitch `CallerBoundary` lock
  - **Covers:** AC-6
  - **Files:** `booster/internal/guiwatch/patcher.go`, `booster/internal/guiwatch/patcher_cont_test.go`, `booster/internal/guiwatch/guiwatch_test.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/guiwatch` && `--prepare-pro` (`patched=24`)

- [x] **T8:** Expand `LoadTrajectoryRPC` / `SendUserCascadeMessageRPC` timeout to `15s` for large trajectory hydration
  - **Covers:** AC-2, AC-6
  - **Files:** `booster/internal/guiwatch/continuity.go`, `booster/internal/idlegate/ls_rpc.go`, `booster/internal/idlegate/ls_rpc_test.go`
  - **Verify:** `cd booster && go test -v -count=1 ./...`
