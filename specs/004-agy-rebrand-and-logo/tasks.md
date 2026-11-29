# Tasks: AGY Rebrand, Custom Logo & Clean GitHub Export

- [x] **T1:** Add PE64 AGY branding + 7-size icon replacement in `patcher.go` with TDD checks
  - **Covers:** AC-1
  - **Files:** `booster/internal/guiwatch/patcher_cont_test.go`, `booster/internal/guiwatch/guiwatch_test.go`, `booster/internal/guiwatch/patcher.go`, `booster/internal/guiwatch/agy_logo.ico`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/guiwatch`
- [x] **T2:** Rebrand Booster Web UI (with SVG logo + favicon), OAuth HTML, CLI banner, `AGY-Auto-Switcher.bat`, and `README.md`
  - **Covers:** AC-2
  - **Files:** `booster/internal/server/ui/index.html`, `booster/internal/oauthflow/flow.go`, `booster/cmd/as-oauth-booster/main.go`, `AGY-Auto-Switcher.bat`, `README.md`
  - **Verify:** `cd booster && go test -v -count=1 ./...`
- [x] **T3:** Scrub PII from test fixtures/docs, add `.gitignore`, run full tests & `--prepare-pro`, pass SDD audit, and push clean code to GitHub
  - **Covers:** AC-3
  - **Files:** `.gitignore`, `booster/internal/vault/store_test.go`, `booster/internal/idlegate/idlegate_test.go`, `docs/REVERSE_ENGINEERING_REPORT.md`, `specs/004-agy-rebrand-and-logo/tasks.md`
  - **Verify:** `cd booster && go test -v -count=1 ./...` + `git ls-files` PII scan + `git push -u origin main` + `sdd_helper.py audit`
