# Tasks: Split-Mode Manual Switch and Activity-Aware Rotation

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Ghi nhận hoạt động theo nhánh, chặn trigger Gemini khi không dùng Gemini, Đổi ngay theo nhánh hoạt động, chuyển tay xóa khe Claude, bảng hợp nhất 2 nhánh
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/switcher/split_mode_manual_test.go`, `booster/internal/switcher/split_pool.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/switcher -run "TestSplitMode|TestSplitPool"`
- [x] **T2:** Nhãn cảnh báo bảng tài khoản hỗ trợ `effPool === 'split'`
  - **Covers:** AC-4
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/server -run "TestServer_SplitPoolAndTotals"`
