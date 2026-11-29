# Spec: Clean Quit Fix (Tắt hoàn toàn & Booster Exit Sync)

- **Status:** `completed`
- **Profile:** `refactor`
- **Created:** `2026-11-29`

## Objective (What & Why)
- **What:** Fix the `"Tắt hoàn toàn"` (Quit Completely) failure in **AGY Auto Switcher** so clicking `"Tắt hoàn toàn"` terminates `AGY_Auto_Switcher_Pro.exe` promptly without deadlocking on background shutdown waits, and automatically triggers clean shutdown of its companion `AGY-OAuth-Booster.exe` process once the GUI process exits.
- **Why:** Previously, clicking `"Tắt hoàn toàn"` blocked the UI thread indefinitely inside unbounded `sync.(*WaitGroup).Wait()` calls during application close, freezing or leaving the desktop app resident, while `AGY-OAuth-Booster.exe` remained running permanently after GUI exit and kept holding HTTP port `18990` and background locks.
- **Target Users:** Operators launching AGY Auto Switcher via `AGY-Auto-Switcher.bat` or exiting cleanly from the close popup / tray menu.

## Boundaries
- **Always do:** Run full automated Go tests (`go test -v -count=1 ./...`) and live verification before completion; preserve clean export rules (no PII, no real accounts/paths, no committed binaries); preserve existing Safe Idle-Gate, OAuth unlock, delete sync, and rebrand patches.
- **Ask first:** Changes that touch unrelated Antigravity IDE processes or Alter PE sections beyond verified call sites.
- **Never do:** Kill `Antigravity.exe` or `language_server.exe`; bypass failing tests; trigger false-positive Booster shutdown before `AGY_Auto_Switcher_Pro.exe` has started.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Non-Blocking GUI Shutdown Patch):** Given stock `AS_Auto_Switcher.exe`, when `BuildProBinary` builds `AGY_Auto_Switcher_Pro.exe`, then `(*App).Close()`, `(*codex/switching.Service).Close()`, and `(*codex/telemetry.Loop).Stop()` still cancel contexts, stop automation/telemetry, flush account state, and enforce the bounded 500ms switch grace window, while skipping all 4 unbounded `WaitGroup.Wait()` calls (`0x140A15FCA`, `0x1409F44F8`, `0x140A71420`, `0x140A716AA`) via verified 5-byte NOP patches so `QuitApp()` reaches `fyneApp.Quit()` immediately and `patched` count equals 16 idempotently.
- **AC-2 (Two-Phase Booster Pro-Exit Watchdog):** Given `ProExitWatcher` monitoring `AGY_Auto_Switcher_Pro.exe`, while Pro has not yet been seen running (startup grace), consecutive absent polls MUST NOT trigger exit; once Pro is observed alive and then disappears for `MissThreshold` consecutive polls (default 2), `ProExitWatcher` triggers `OnProExited` cleanly at most once (and ignores errors/transient single-poll glitches or cancelled contexts).
- **AC-3 (Production Lifecycle Sync & Verification):** Given `AGY-OAuth-Booster.exe` started in `--production` (or `--watch-pro`) mode by `AGY-Auto-Switcher.bat`, when `AGY_Auto_Switcher_Pro.exe` exits cleanly, then `AGY-OAuth-Booster.exe` runs its shared idempotent shutdown sequence (`cancelWatch()`, `flowMgr.CancelPending()`, `httpSrv.Shutdown(...)`) within ~1-2 seconds, releases port `18990`, and exits cleanly with zero orphan booster processes and passing `go test -v -count=1 ./...`.
