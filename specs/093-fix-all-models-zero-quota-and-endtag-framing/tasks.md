# Tasks: All-Model Zero-Quota Stream Framing & 15ms HTTP/2 `RST_STREAM` Flush (`v4.5.1`)

- [x] T1: Implement standalone end-tag framing, role-scoped `SanitizeClaudeContents`, post-tool hallucinated `[tool_result:]` 0ms cut, Flash/Lite fuzzy variants & fenced `turn_commit` cut, and 15ms HTTP/2 `RST_STREAM(CANCEL)` flush
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/ccpaproxy/claude_sse_cutter.go`, `booster/internal/ccpaproxy/claude_request_adapter.go`, `booster/internal/ccpaproxy/claude_runtime.go`, `booster/internal/ccpaproxy/claude_tool_bridge.go`, `booster/internal/ccpaproxy/gemini_zero_quota_test.go`
  - **Verify:** `go test -C booster ./internal/ccpaproxy/... ./internal/server/... ./internal/switcher/... ./cmd/as-oauth-booster/...`
