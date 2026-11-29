# Tasks: Accurate Executor Loop Check & AutoSwitch Gate Retry Expansion

- [x] **T1:** Add TDD tests for `patcher.go` AutoSwitch retry-limit expansion (`18` patched sites total) and keep clean unary `ls_rpc` test coverage
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/idlegate/ls_rpc_test.go`, `booster/internal/guiwatch/patcher_cont_test.go`, `booster/internal/guiwatch/guiwatch_test.go`
  - **Verify:** `cd booster && go test ./internal/idlegate ./internal/guiwatch`
- [x] **T2:** Tune unary `ls_rpc` timeout (`1200ms` without streaming contention) and extend busy retry sites (`0x1409E4919`, `0x1409E4963`) in `patcher.go`
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/idlegate/ls_rpc.go`, `booster/internal/idlegate/detector_windows.go`, `booster/internal/guiwatch/patcher.go`
  - **Verify:** `cd booster && go test -v -count=1 ./...`
- [x] **T3:** Rebuild `AGY-OAuth-Booster.exe` + `AGY_Auto_Switcher_Pro.exe` (`patched=18`), restart live app, verify `language_server_rpc`, audit SDD & PII, and push to `origin/main`
  - **Covers:** AC-1, AC-2
  - **Files:** `specs/008-accurate-loop-and-switch-wait/spec.md`, `specs/008-accurate-loop-and-switch-wait/tasks.md`
  - **Verify:** `go test -v -count=1 ./...`, `--prepare-pro`, live `/api/status`, `sdd_helper.py audit`, `git push`
