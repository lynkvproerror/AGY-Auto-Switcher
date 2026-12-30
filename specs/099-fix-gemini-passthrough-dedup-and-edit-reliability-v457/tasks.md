# Tasks: Zero `raw_passthrough` Downgrade on Gemini, Stringified-MCP RereadDedup, Bounded Thinking Budget & Recursive `edit_file` Synthesis (`v4.5.7`)

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Isolate Gemini from `raw_passthrough` safety cooldowns, cap excessive Gemini `thinkingBudget`, fix stringified-MCP `RereadDedup` + restart-safe deterministic `systemInstruction` normalization, add recursive `edit_file` `Edits[]` schema coercion, and wire `NativeClaudeEngine.InFlightCount` into `Proxy.WaitInFlight`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/ccpaproxy/gemini_zero_quota_test.go`, `booster/internal/ccpaproxy/claude_runtime.go`, `booster/internal/ccpaproxy/claude_request_adapter.go`, `booster/internal/ccpaproxy/claude_context_opt.go`, `booster/internal/ccpaproxy/claude_tool_bridge.go`, `booster/internal/ccpaproxy/proxy.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/... ./internal/server/...`
