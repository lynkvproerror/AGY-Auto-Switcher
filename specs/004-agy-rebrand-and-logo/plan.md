# Plan: AGY Rebrand, Custom Logo & Clean GitHub Export

- **Profile:** `fullstack`

## Existing Assets to Reuse
- `assets/agy-logo.{svg,png,ico}` & `booster/internal/guiwatch/agy_logo.ico`: 7-size Windows `.ico` (`112,137` bytes) matching both `.data` embedded app icon block (`0xc7a550..0xc95b5b`) and `.rsrc` `RT_ICON` entries (`0x1eac250..0x1ec77e8`) in the stock PE64 executable.
- `booster/internal/guiwatch/patcher.go`: `BuildProBinary` & `IsFullyPatchedProBinary` + text/binary patch framework.
- `booster/internal/server/ui/index.html`, `booster/internal/oauthflow/flow.go`, `booster/cmd/as-oauth-booster/main.go`.

## Architecture & Data Model
1. **PE64 Rebrand & Icon Patch (`booster/internal/guiwatch/patcher.go`):**
   - `//go:embed agy_logo.ico` embeds the custom 7-size AGY icon pack.
   - `patchTextSlices`: patch `": \"AS Auto Switcher\""` -> `":\"AGY Auto Switcher\""` in both i18n JSON resources, and `"\xe2\x9a\xa1 AS Auto Switcher"` -> `"\xe2\x9a\xa1AGY Auto Switcher"`.
   - `patchIconPack`: parse embedded `agy_logo.ico` entries (`16, 24, 32, 48, 64, 128, 256`) and overwrite:
     1) Exact contiguous `.data` embedded `.ico` block starting at `0xc7a548` (verify `00 00 01 00 07 00` ICO header right before `0xc7a550`) — idempotently checked via header + byte equality.
     2) Matching 7 `.rsrc` `RT_ICON` `DATA_ENTRY` payloads (`1128, 2440, 4264, 9640, 16936, 67624, 9987` at verified `.rsrc` offsets or dynamically parsed from PE `.rsrc` directory!).
2. **Booster Source Rebranding (`ui/index.html`, `flow.go`, `main.go`, `AGY-Auto-Switcher.bat`, `README.md`):**
   - Replace visible UI/CLI/HTML branding with **AGY Auto Switcher** / **AGY OAuth Booster** and inline `agy-logo.svg` + SVG favicon in `index.html`.
   - Build `AGY-OAuth-Booster.exe` & produce `release_pkg\bin\AGY_Auto_Switcher_Pro.exe` via `--prepare-pro`, launching cleanly from `AGY-Auto-Switcher.bat`.
3. **PII Scrubbing + Git Export (`.gitignore`, `store_test.go`, `idlegate_test.go`, `REVERSE_ENGINEERING_REPORT.md`):**
   - Replace real test emails in `store_test.go` with `@example.com`, sanitize local username path in `idlegate_test.go` and `REVERSE_ENGINEERING_REPORT.md`.
   - Add strict `.gitignore` ignoring `*.exe`, `*.exe~`, `*.msi`, `accounts_store/`, `release_pkg/`, `logs/`, `sandbox_runtime/`, `the_life/`. (Wait: keep `the_life/`? It's just `quotes.go` `2KB` pure Go quotes; check `quotes.go` for PII first!)
   - Run full PII audit over `git ls-files` BEFORE `git push -u origin main`.

## Commands & Verification Strategy
- `cd booster && go test -v -count=1 ./...`
- `cd booster && go build -o ..\AGY-OAuth-Booster.exe .\cmd\as-oauth-booster`
- `..\AGY-OAuth-Booster.exe --production --prepare-pro` + `--version`
- Git PII audit across `git ls-files` -> commit -> `git push -u origin main`.
