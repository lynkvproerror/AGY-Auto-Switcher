# Tasks: Khắc Phục Lỗi Nút Chuyển Bị Ghi Đè Ngược & Sửa Nhận Diện Popup Onboarding

- [x] **T1:** Viết unit test TDD (`RED`) trong `switcher_test.go` tái hiện lỗi `language_server` ghi đè `writer_id` lạ làm mất tài khoản vừa bấm `[⚡ Chuyển]`
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/switcher/switcher_test.go`
  - **Verify:** `cd booster && go test -v -run "TestReconcilePinnedAccount_DefeatsForeignWriterIDHijack" ./internal/switcher`
- [x] **T2:** Hiện thực `DefaultReadWinCredWriterID`, bảo vệ `pinnedBySwitcher` trong `ReconcilePinnedAccount`, dời `waitOptimalSwitchBoundary` sau `HotSwapLS`, chống rớt click trên `index.html`, và sửa `ControlType.Text` + bộ canh nền liên tục `RunOnboardingPopupWatcher` trong `onboarding_windows.go` (`GREEN`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/wincred_windows.go`, `booster/internal/switcher/engine.go`, `booster/internal/switcher/onboarding_windows.go`, `booster/internal/switcher/onboarding_other.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/switcher ./internal/server`
- [x] **T3:** Chạy full test suite `go test -count=1 ./...`, kiểm định SDD `6/6`, build & restart daemon, kiểm chứng chuyển tài khoản thực tế và push lên `origin/main`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `specs/028-fix-switch-hijack-and-persistent-popup-guard/spec.md`, `specs/028-fix-switch-hijack-and-persistent-popup-guard/tasks.md`
  - **Verify:** `cd booster && go test -count=1 ./...`
