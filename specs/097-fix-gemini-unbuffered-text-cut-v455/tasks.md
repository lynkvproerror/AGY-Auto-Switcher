# Tasks: Gemini Unbuffered Pure-Text Stream Cut (`v4.5.5`)

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Switch Gemini adaptation & stream cutting from `ForcedTurnCommit` (`mode: "ANY"`) to unbuffered pure-text `GeminiStreamCut` (`1600`-word default, `1200`-word min, state `v9` auto-migration, zero `tools`/`toolConfig` sent upstream, historical `\n\n⟦CH_E⟧` rehydration, glitch suppression, and `420ms`/`850ms` silence guard)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/ccpaproxy/gemini_zero_quota_test.go`, `booster/internal/ccpaproxy/claude_tool_bridge.go`, `booster/internal/ccpaproxy/claude_request_adapter.go`, `booster/internal/ccpaproxy/claude_sse_cutter.go`, `booster/internal/ccpaproxy/claude_runtime.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/...`
- [x] **T2:** Update Control Center Web UI `#clCfgGeminiAppendixWords` (`min=1200`, `value=1600`) and verify full server + switcher test suites
  - **Covers:** AC-2, AC-3
  - **Files:** `booster/internal/server/claude_relay_api_test.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/... ./internal/server/...`
