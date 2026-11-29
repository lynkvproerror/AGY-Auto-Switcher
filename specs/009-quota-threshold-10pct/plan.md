# Plan: Raise Auto-Switch Quota Threshold to 10%

- **Profile:** `refactor`

## Existing Assets to Reuse
- `booster/internal/guiwatch/patcher.go`: `codePatchSites` (already uses `vaToFileOffset` supporting `.rdata` VAs cleanly) and `textPatchSites` (5-byte exact length replacement `<= 2%` -> `<=10%`).
- `booster/internal/guiwatch/patcher_cont_test.go` & `guiwatch_test.go`.

## Architecture & Changes
1. **`booster/internal/guiwatch/patcher.go`:**
   - Add `quotaDepleteThresholdVA = uint64(0x1413A93E0)` (`orig: 7b14ae47e17a943f` [`0.02`], `patched: 9a9999999999b93f` [`0.10`]) to `codePatchSites` (`QuotaDepleteThreshold10Pct`).
   - Add `{errLabel: "ngưỡng thông báo quota <=10%", orig: []byte("<= 2%"), patched: []byte("<=10%")}` (5B -> 5B, cleanly covering both `<= 2%` and `<= 2%%` format templates) to `textPatchSites`.
   - Total patched sites on stock `AS_Auto_Switcher.exe` updates from `18` to `20` (`12` code/rodata + `6` text/branding + `2` icon packs).

## Verification Strategy
- TDD RED in `patcher_cont_test.go` and `guiwatch_test.go` (`PatchedSites == 20`, exact `float64(0.10)` check at `0x1413A93E0`, `"<=10%"` check).
- Implement GREEN in `patcher.go`, run `cd booster && go test -v -count=1 ./...`.
- Rebuild `AGY-OAuth-Booster.exe`, copy to `release_pkg\`, regenerate `AGY_Auto_Switcher_Pro.exe` (`patched=20`), restart live app, verify SDD audit + PII gate, commit & push.
