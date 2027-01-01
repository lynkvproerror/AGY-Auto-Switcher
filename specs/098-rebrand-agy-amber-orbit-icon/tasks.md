# Tasks: Rebrand AGY Auto Switcher Icon (`098-rebrand-agy-amber-orbit-icon`)

- **Feature:** `098-rebrand-agy-amber-orbit-icon`
- **Status:** `active`

- [x] T1: Add Amber-Orange Orbit palette test in `booster/internal/systray/systray_test.go` (RED) and regenerate `assets/agy-logo.{svg,png,ico}` & `booster/internal/systray/agy-logo.ico`
  - **Covers:** AC-1
  - **Files:**
    - `booster/internal/systray/systray_test.go`
    - `assets/agy-logo.svg`
    - `assets/agy-logo.png`
    - `assets/agy-logo.ico`
    - `booster/internal/systray/agy-logo.ico`
  - **Verify:** `python -c "import pathlib; r=pathlib.Path(r'D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled'); assert (r/'assets/agy-logo.ico').read_bytes()==(r/'booster/internal/systray/agy-logo.ico').read_bytes()"`

- [x] T2: Regenerate `booster/cmd/as-oauth-booster/rsrc_windows_amd64.syso`, rebuild `AGY-OAuth-Booster.exe`, pass `go test ./internal/systray/...`, and restart live AGY tray daemon
  - **Covers:** AC-2
  - **Files:**
    - `booster/cmd/as-oauth-booster/rsrc_windows_amd64.syso`
    - `AGY-OAuth-Booster.exe`
    - `booster/internal/systray/systray_test.go`
  - **Verify:** `python -c "import subprocess, sys, pathlib; sys.exit(subprocess.call(['go','test','./internal/systray/...'], cwd=r'D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster'))"`
