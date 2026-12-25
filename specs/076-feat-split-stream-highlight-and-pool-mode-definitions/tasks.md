# Tasks: Split Stream Highlight and Pool Mode Definitions

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Hai khối luồng Gemini / Claude·GPT, highlight theo ô trong bảng, và định nghĩa chế độ Model xoay
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/server/server_test.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/server`
