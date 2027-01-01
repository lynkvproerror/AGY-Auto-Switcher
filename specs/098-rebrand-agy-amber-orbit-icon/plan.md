# Technical Plan: Rebrand AGY Auto Switcher Icon (`098-rebrand-agy-amber-orbit-icon`)

- **Feature:** `098-rebrand-agy-amber-orbit-icon`
- **Profile:** `fullstack`

## 1. Existing Assets to Reuse
- `assets/agy-logo.svg`, `assets/agy-logo.png`, `assets/agy-logo.ico`
- `booster/internal/systray/agy-logo.ico` (`//go:embed agy-logo.ico` trong `ico.go` → tự động cấp cho System Tray và `/favicon.ico`)
- `booster/cmd/as-oauth-booster/gen_rsrc.go` → sinh `rsrc_windows_amd64.syso` nhúng multi-resolution icon + version info + Per-Monitor V2 DPI manifest vào PE `AGY-OAuth-Booster.exe`

## 2. Verification Commands
- `python -c "import hashlib, pathlib; a=pathlib.Path('assets/agy-logo.ico').read_bytes(); b=pathlib.Path('booster/internal/systray/agy-logo.ico').read_bytes(); assert a==b"`
- `go test -v ./internal/systray/...` (cwd: `booster`)
