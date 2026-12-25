# Tasks: Dual-Stream Exhaustion-Aware Buttons and Auto-Split Isolation

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Tách cụm nút Đang dùng / Chuyển theo trạng thái hạn mức từng nhánh và tự tách/phân bổ 2 luồng khi hết lệch hoặc hết đồng thời
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/switcher/split_pool.go`, `booster/internal/switcher/engine.go`, `booster/internal/server/ui/index.html`, `booster/internal/switcher/split_mode_manual_test.go`, `booster/internal/server/server_test.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/switcher ./internal/server -run "TestSplit|TestServer_SplitPoolAndTotals|TestControlCenterUI"`
