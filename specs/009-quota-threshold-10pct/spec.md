# Spec: Raise Auto-Switch Quota Threshold to 10%

- **Status:** `completed`
- **Profile:** `refactor`
- **Created:** `2026-11-29`

## Objective (What & Why)
- **What:** Raise the automatic quota-depletion trigger threshold in `AGY_Auto_Switcher_Pro.exe` (including Antigravity model/cycle evaluators, target account sorting eligibility, telemetry cache depletion classifier, and Codex automation evaluator) from `2%` (`0.02`) to **`10%` (`0.10`)**, and update the diagnostic log/status messages `"<= 2%"` -> `"<=10%"`.
- **Why:** Switching earlier at `<= 10%` provides safer quota headroom before hitting hard `429` / `1%` exhaustion edges during multi-step agent turns and avoids selecting `<= 10%` accounts as switch candidates.
- **Target Users:** AGY Auto Switcher operators wanting proactive account switching at `<= 10%` remaining quota.

## Boundaries
- **Always do:** Verify every `.text` reference to the patched `.rdata` constant (`0x1413A93E0`) belongs strictly to quota thresholds (zero shared UI layout/math constants affected); verify idempotency and `--version`; pass `go test -v -count=1 ./...`.
- **Ask first:** Modifying unrelated `.rdata` floats or changing switch hysteresis architecture.
- **Never do:** Overwrite generic shared float64 literals (like `2.0`), commit `.exe` binaries, or expose PII.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (`0.02 -> 0.10` Float64 Threshold Patch):** Given stock `AS_Auto_Switcher.exe` where `.rdata` VA `0x1413A93E0` holds `float64(0.02)` (`7b14ae47e17a943f`, referenced by all 29 quota evaluation/sort/cache comparisons), when `BuildProBinary` runs, then VA `0x1413A93E0` equals `float64(0.10)` (`9a9999999999b93f`).
- **AC-2 (`<= 2% -> <=10%` Log/Diagnostic Strings & Parity):** Given stock `AS_Auto_Switcher.exe` containing 13 `"<= 2%"` diagnostic substrings, when `BuildProBinary` completes, then all occurrences become `"<=10%"`, `PatchedSites` equals `20` idempotently, `IsFullyPatchedProBinary` returns `true`, and `--version` exits `0`.

## Clarifications & Open Questions
- None blocking: verified via binary cross-reference scan across `.text` (all 29 references to `0x1413A93E0` belong to quota checks in `telemetry/cache.go`, `antigravity/automation`, and `codex/automation`).
