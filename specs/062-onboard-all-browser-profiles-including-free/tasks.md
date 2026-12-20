# Tasks: Onboard All Browser Profiles Including Free (`SDD 062`)

- **Spec:** `specs/062-onboard-all-browser-profiles-including-free/spec.md`
- **Plan:** `specs/062-onboard-all-browser-profiles-including-free/plan.md`

## Task List

- [x] **T1 (`AC-1`, `AC-2`):** Viết RED unit test cho `ScanWithOptions({IncludeAllTiers: true})`, `ProbeEmailsWithOptions(..., {IncludeAllTiers: true})` và `AllUnconnectedCandidateEmails()` khi `AllowFree == false` (bao gồm cả tài khoản `FREE` thường và `FREE` dính `VerifyRequired`).
  - **Files:** `booster/internal/browserscan/scanner_test.go`
  - **Verify:** `go test -C booster -count=1 -run TestScanner_IncludeAllTiersOnboardsFreeAndVerifyRequiredWhenTierDisabled ./internal/browserscan`

- [x] **T2 (`AC-1`, `AC-2`, `AC-3`):** Triển khai `ScanWithOptions`, `ProbeEmailsWithOptions`, `AllUnconnectedCandidateEmails` trong `scanner.go`, bổ sung `release_pkg` vào `AuxDirs` trong `main.go`, mở rộng `/api/browser-profiles/scan` + `/api/browser-profiles/probe` trong `server.go` và thêm nút `📥 Nạp tất cả (kể cả Free)` trong `index.html`.
  - **Files:** `booster/internal/browserscan/scanner.go`, `booster/cmd/as-oauth-booster/main.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -C booster -count=1 ./internal/browserscan ./internal/server ./cmd/as-oauth-booster`

- [x] **T3 (`AC-1`, `AC-2`, `AC-3`):** Hot-deploy lên `:18990`, gọi `scan` (`include_all_tiers: true`) để tự động nạp ngay 14 Profile có sẵn token cục bộ, sau đó mở xác thực và tự động hoàn tất OAuth consent nền cho các Profile Chrome còn lại vào AGY Auto Switcher.
  - **Files:** `booster/internal/browserscan/scanner.go`, `booster/internal/browserscan/scanner_test.go`
  - **Verify:** `go test -C booster -count=1 ./internal/browserscan`
