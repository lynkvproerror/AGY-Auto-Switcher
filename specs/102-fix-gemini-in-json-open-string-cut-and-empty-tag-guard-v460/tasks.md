# Tasks: Fix Gemini Post-Fence STOP & Empty End-Tag Cut via In-JSON Open-String Stream Cut (`v4.6.0`)

- **Feature:** `102-fix-gemini-in-json-open-string-cut-and-empty-tag-guard-v460`
- **Profile:** `refactor`

## Task List

- [x] T1: Implement In-JSON open-string `"essay"` tool-call extraction & 0ms stream cut, historical final-call `"essay"` serialization, and empty-turn `⟦CH_E⟧` (`txt=0, fc=0`) guard (`v4.6.0`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:**
    - `booster/internal/ccpaproxy/claude_tool_bridge.go`
    - `booster/internal/ccpaproxy/claude_sse_cutter.go`
    - `booster/internal/ccpaproxy/claude_request_adapter.go`
    - `booster/internal/ccpaproxy/gemini_zero_quota_test.go`
  - **Verify:** `go test -C booster -count=1 ./internal/ccpaproxy/... ./internal/server/... && go vet -C booster ./internal/ccpaproxy/... ./internal/server/...`
