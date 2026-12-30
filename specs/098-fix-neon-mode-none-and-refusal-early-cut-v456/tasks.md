# Tasks: Gemini Native-FC Decoder Lock (`mode: "NONE"`) & Early Refusal Stream Termination (`v4.5.6`)

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Add `toolConfig.functionCallingConfig = {mode: "NONE"}` decoder lock + Stop-hook poison scrubbing for `GeminiStreamCut`, add chunk-1 `refusal_prefix_early_cut` in `CCPASSECutEngine`, and bump `v4.5.6-dual-zero-quota`
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/ccpaproxy/gemini_zero_quota_test.go`, `booster/internal/ccpaproxy/claude_tool_bridge.go`, `booster/internal/ccpaproxy/claude_request_adapter.go`, `booster/internal/ccpaproxy/claude_sse_cutter.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/... ./internal/server/...`
