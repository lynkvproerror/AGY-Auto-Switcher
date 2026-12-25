# Tasks: Split-Stream Account Isolation on UI Changes

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Cô lập 2 luồng Gemini / Claude·GPT khi Chuyển tay, Tắt, Xoá, Tắt gói trên giao diện và hỗ trợ chuyển riêng từng luồng
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/switcher/split_pool.go`, `booster/internal/switcher/engine.go`, `booster/internal/server/server.go`, `booster/internal/server/ui/index.html`, `booster/internal/switcher/split_mode_manual_test.go`, `booster/internal/server/server_test.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/switcher ./internal/server -run "TestSplit|TestServer_SplitPoolAndTotals|TestControlCenterUI"`
