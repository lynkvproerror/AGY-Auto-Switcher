# Tasks: Safe Idle-Gate Switch (Option B)

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Add PE64 Sites 6 & 7 (`skipDesktopDispatch` + `skipCliRelaunch`) in `patcher.go` with TDD verification against binary disassembly invariants
  - **Covers:** AC-1
  - **Files:** `booster/internal/guiwatch/guiwatch_test.go`, `booster/internal/guiwatch/patcher_cont_test.go`, `booster/internal/guiwatch/patcher.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/guiwatch`
- [x] **T2:** Implement `idlegate` package (`Detector` with Win32 process tree + `winsqlite3.dll` WAL query + `Gate` with Windows named mutex `Local\AntigravitySwitch_CallerBoundary_<user>`) via TDD
  - **Covers:** AC-2, AC-3
  - **Files:** `booster/internal/idlegate/idlegate_test.go`, `booster/internal/idlegate/detector.go`, `booster/internal/idlegate/detector_windows.go`, `booster/internal/idlegate/gate.go`, `booster/internal/idlegate/mutex_windows.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/idlegate`
- [x] **T3:** Wire `IdleGate` into `main.go`, HTTP `/api/status` & `/api/idle-gate`, web dashboard `ui/index.html`, and launch ordering in `AS-Auto-Switcher.bat`
  - **Covers:** AC-4, AC-5
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`, `booster/cmd/as-oauth-booster/main.go`, `AS-Auto-Switcher.bat`
  - **Verify:** `cd booster && go test -v -count=1 ./...`
- [x] **T4:** Rebuild `AS-OAuth-Booster.exe`, regenerate patched `AS_Auto_Switcher_Pro.exe`, run isolated E2E verification, clean up scratch scripts, and pass `sdd_helper.py audit`
  - **Covers:** AC-1, AC-2, AC-3, AC-4, AC-5
  - **Files:** `release_pkg/bin/AS_Auto_Switcher_Pro.exe`, `AS-OAuth-Booster.exe`, `specs/002-safe-idle-switch/tasks.md`
  - **Verify:** `cd booster && go test -v -count=1 ./...` + `..\AS-OAuth-Booster.exe --production --prepare-pro` + `sdd_helper.py audit`
