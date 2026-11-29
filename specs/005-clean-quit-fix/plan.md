# Plan: Clean Quit Fix (Tắt hoàn toàn & Booster Exit Sync)

- **Profile:** `refactor`

## Existing Assets to Reuse
- `booster/internal/guiwatch/patcher.go`: Verified PE64 binary patch table (`codePatchSites`, `BuildProBinary`, `IsFullyPatchedProBinary`, `PatchSummary`).
- `booster/internal/guiwatch/patcher_cont_test.go`: Existing characterization & idempotency test suite for `BuildProBinary`.
- `booster/internal/idlegate/detector_windows.go`: Existing `CreateToolhelp32Snapshot` Win32 process enumerator (`defaultScanProcesses`) — extract `snapshotProcessEntries()` so both `idlegate` and process-name presence checks reuse one Win32 snapshot implementation with zero duplication or external dependencies.
- `booster/cmd/as-oauth-booster/main.go`: Existing signal shutdown handler (`cancelWatch`, `flowMgr.CancelPending`, `httpSrv.Shutdown`).

## Architecture & Changes
1. **PE64 Non-Blocking Close Sites (`booster/internal/guiwatch/patcher.go`):**
   - Add 4 verified `codePatchSite` entries replacing unbounded `CALL sync.(*WaitGroup).Wait` (`0x14009FC60`) with `90 90 90 90 90` (`NOP` x5):
     - `CodexSwitchCloseWait` at `0x140A15FCA` (`e8919c68ff` -> `9090909090`)
     - `CodexTelemStopWait` at `0x1409F44F8` (`e863b76aff` -> `9090909090`)
     - `AppCloseCodexWgWait` at `0x140A71420` (`e83be862ff` -> `9090909090`)
     - `AppCloseMainWgWait` at `0x140A716AA` (`e8b1e562ff` -> `9090909090`)
   - Total patched sites on fresh stock PE increases cleanly from `12` to `16` (`9` code + `5` text + `2` icon packs).
2. **Shared Process Presence Check (`booster/internal/idlegate/detector_windows.go` & non-windows stub if any):**
   - Factor `snapshotProcessEntries()` from `defaultScanProcesses()` (without command-line WMI/PowerShell enrichment) and expose `HasProcessRunning(exeName string) (bool, error)` via case-insensitive `strings.EqualFold`.
3. **Two-Phase Booster Pro-Exit Watchdog (`booster/internal/guiwatch/pro_lifecycle.go`):**
   - Implement `ProExitWatcher` with `CheckAlive func() (bool, error)`, `PollInterval time.Duration`, `MissThreshold int`, and `OnProExited func()`.
   - State machine:
     - Phase 1 (`seenAlive == false`): wait indefinitely until `CheckAlive()` returns `true` (safe across `AGY-Auto-Switcher.bat` 350ms startup stagger or delayed GUI launch).
     - Phase 2 (`seenAlive == true`): increment `missCount` on `alive == false && err == nil`, reset `missCount = 0` on `alive == true`; ignore transient errors without resetting `seenAlive` or triggering exit; invoke `OnProExited()` via `sync.Once` once `missCount >= MissThreshold` and stop.
4. **Main Lifecycle Integration (`booster/cmd/as-oauth-booster/main.go`):**
   - Add `--watch-pro` boolean flag (default `false`; active automatically when `*production || *watchPro`).
   - Extract shared `triggerShutdown(reason string)` guarded by `sync.Once` used by both `sigCh` and `ProExitWatcher` (`OnProExited`) so HTTP server, `watchCtx`, and pending OAuth flows stop cleanly without race.

## Verification Strategy
- TDD RED: update `patcher_cont_test.go` (`PatchedSites == 16` + assert 4 WaitGroup NOP sites) and add `pro_lifecycle_test.go` (state machine unit tests); confirm failure before implementation.
- TDD GREEN: implement `patcher.go`, `detector_windows.go`, `pro_lifecycle.go`, `main.go`.
- Full test suite: `cd booster && go test -v -count=1 ./...`
- Binary build & Pro patch check: `go build`, copy to `release_pkg\`, `--production --prepare-pro`, `--version`.
- Runtime integration check: verify Booster auto-exits when watched Pro process exits, then restart stack cleanly via `AGY-Auto-Switcher.bat`, audit `specs/005-clean-quit-fix`, scan PII, commit & push.
