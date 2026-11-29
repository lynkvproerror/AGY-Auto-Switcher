# Tasks: Live Language-Server Connect-RPC Turn Detection

- [x] **T1:** Add TDD tests for hub PID filtering, Connect-RPC trajectory parsing, and RPC-first -> SQLite-fallback behavior
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/idlegate/ls_rpc_test.go`
  - **Verify:** `cd booster && go test ./internal/idlegate` (fails RED)
- [x] **T2:** Implement Connect-RPC hub discovery, deduplicated trajectory query, Win32 PID check, and hybrid TurnSource detector
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/idlegate/ls_rpc.go`, `booster/internal/idlegate/detector.go`, `booster/internal/idlegate/detector_windows.go`, `booster/internal/idlegate/gate.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/idlegate ./internal/server`
- [x] **T3:** Display live `turn_source` (`LS-RPC RAM` vs `SQLite Fallback`) in Dashboard UI & verify full Go suite
  - **Covers:** AC-3
  - **Files:** `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test -v -count=1 ./...`
- [x] **T4:** Rebuild `AGY-OAuth-Booster.exe`, restart live app, verify `language_server_rpc` live in `/api/status`, audit SDD & PII, and push to `origin/main`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `specs/007-live-ls-rpc-gate/spec.md`, `specs/007-live-ls-rpc-gate/tasks.md`
  - **Verify:** Live `/api/status` shows `turn_source=language_server_rpc`, `sdd_helper.py audit`, `git push`
