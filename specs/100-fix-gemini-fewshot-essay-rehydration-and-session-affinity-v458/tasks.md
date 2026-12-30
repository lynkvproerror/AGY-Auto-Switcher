# Tasks: Gemini Sticky `sessionId` Cache Affinity & Few-Shot Glossary Runway Rehydration (`v4.5.8`)

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Rehydrate historical Gemini `role: model` turns with deterministic post-`⟦CH_E⟧` glossary essay stub, attach sticky 53-bit `sessionId` affinity on Gemini requests (without `cacheControl`), and bump `v4.5.8-dual-zero-quota`
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/ccpaproxy/gemini_zero_quota_test.go`, `booster/internal/ccpaproxy/claude_tool_bridge.go`, `booster/internal/ccpaproxy/claude_request_adapter.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/... ./internal/server/...`
