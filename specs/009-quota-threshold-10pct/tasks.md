# Tasks: Raise Auto-Switch Quota Threshold to 10%

- [x] **T1:** Update `patcher_cont_test.go` and `guiwatch_test.go` for `0.10` (`10%`) float64 and `<=10%` string patches (`PatchedSites == 20`)
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/guiwatch/patcher_cont_test.go`, `booster/internal/guiwatch/guiwatch_test.go`
  - **Verify:** `cd booster && go test ./internal/guiwatch` (fails RED before implementation)
- [x] **T2:** Add `QuotaDepleteThreshold10Pct` (`0x1413A93E0`) and `<= 2% -> <=10%` text replacement in `patcher.go`
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/guiwatch/patcher.go`
  - **Verify:** `cd booster && go test -v -count=1 ./...`
- [x] **T3:** Rebuild binaries, regenerate `AGY_Auto_Switcher_Pro.exe` (`patched=20`), restart live app, pass SDD audit & PII gate, and push to `origin/main`
  - **Covers:** AC-1, AC-2
  - **Files:** `specs/009-quota-threshold-10pct/spec.md`, `specs/009-quota-threshold-10pct/tasks.md`
  - **Verify:** `go test -v -count=1 ./...`, `--prepare-pro`, `sdd_helper.py audit`, `git push`
