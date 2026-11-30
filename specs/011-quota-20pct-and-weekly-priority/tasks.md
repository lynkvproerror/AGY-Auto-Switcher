# Tasks: 20% Proactive Quota Threshold, High Weekly+5h Priority & Credits Fast-Unlock

- [x] **T1:** Add TDD tests for `QueryUserStatusSummaryRPC`, AI-credits/quota-stall instant gate unlock (`Gate.EvaluateOnce`), `20%` (`0.20` / `<=20%`) threshold, and `PreferHighWeeklyQuotaDesc` + `5h DESC` sorter bytes
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/idlegate/ls_rpc_test.go`, `booster/internal/idlegate/idlegate_test.go`, `booster/internal/guiwatch/patcher_cont_test.go`, `booster/internal/server/server_test.go`
  - **Verify:** `cd booster && go test ./...` (RED before implementation)

- [x] **T2:** Implement `UserQuotaCreditsSummary`, `QueryUserStatusSummaryRPC`, `InspectBrainTurnActivity`, `QueryDefaultUserStatusSummary`, and immediate `QuotaStalled` gate release in `ls_rpc.go`, `detector.go`, `detector_windows.go`, and `gate.go`
  - **Covers:** AC-3, AC-4
  - **Files:** `booster/internal/idlegate/ls_rpc.go`, `booster/internal/idlegate/detector.go`, `booster/internal/idlegate/detector_windows.go`, `booster/internal/idlegate/gate.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/idlegate`

- [x] **T3:** Implement `20%` quota threshold + `<=20%` diagnostic strings + Site 18 (`PreferHighWeeklyQuotaDesc` at `0x1409EA26F`) in `patcher.go` & update `guiwatch_test.go` (`PatchedSites == 25`)
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/guiwatch/patcher.go`, `booster/internal/guiwatch/guiwatch_test.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/guiwatch`

- [x] **T4:** Expose `credits_status` in `/api/status` (`server.go`) and wire `idlegate.QueryDefaultUserStatusSummary` in `main.go`
  - **Covers:** AC-3
  - **Files:** `booster/internal/server/server.go`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `cd booster && go test -v -count=1 ./...`

- [x] **T5:** Rebuild binaries (`--prepare-pro`, `patched=25`), restart app in Session 1, verify `/api/status` & active account, pass `sdd_helper.py audit`, check PII cleanliness, and push to `origin/main`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `specs/011-quota-20pct-and-weekly-priority/spec.md`, `specs/011-quota-20pct-and-weekly-priority/tasks.md`
  - **Verify:** `go test -v -count=1 ./...`, `--prepare-pro`, `sdd_helper.py audit`, `git push`
