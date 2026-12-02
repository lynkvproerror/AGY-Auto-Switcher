# Tasks: Pro Trial Jio Detection And Verify Badge

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** TDD & triển khai nhận diện `PRO_TRIAL` (Jio / Trial) + `VerifyRequired` (`403 VALIDATION_REQUIRED`) trong `quota.go`, bảo toàn `0%` Claude qua `SaveToDisk` / `HydrateFromDisk`
  - **Covers:** AC-1, AC-3
  - **Files:** `booster/internal/switcher/pro_trial_test.go`, `booster/internal/switcher/quota.go`
  - **Verify:** `cd booster && go test -v ./internal/switcher -run TestProTrialJio`
- [x] **T2:** TDD & triển khai thứ tự ưu tiên `ULTRA > PRO > PRO_TRIAL > FREE`, chặn chọn `PRO_TRIAL` cho phiên `Claude` / `Carbon` / `Neon` trong `sorter.go`, `primer.go`, `engine.go`
  - **Covers:** AC-2
  - **Files:** `booster/internal/switcher/pro_trial_test.go`, `booster/internal/switcher/sorter.go`, `booster/internal/switcher/primer.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `cd booster && go test -v ./internal/switcher -run TestProTrialJio`
- [x] **T3:** Cập nhật giao diện Control Center (`PRO · TRIAL`, `Không hỗ trợ (Trial)`, `🔐 Cần Verify Google`, bộ đếm tổng kết), chạy full test + kiểm định SDD `032` (`6/6`)
  - **Covers:** AC-1, AC-3, AC-4
  - **Files:** `booster/internal/server/ui/index.html`, `specs/032-pro-trial-jio-detection-and-verify-badge/spec.md`, `specs/032-pro-trial-jio-detection-and-verify-badge/tasks.md`
  - **Verify:** `cd booster && go test ./... && go vet -unsafeptr=false ./...`
