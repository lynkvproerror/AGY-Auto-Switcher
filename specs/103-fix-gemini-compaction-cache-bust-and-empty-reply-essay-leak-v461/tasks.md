# Tasks: Fix Gemini Proactive-Compaction Cache Busting & Premature `⟦CH_E⟧` Essay Leak (`v4.6.1`)

- **Feature:** `103-fix-gemini-compaction-cache-bust-and-empty-reply-essay-leak-v461`
- **Profile:** `refactor`

## Task List

- [x] T1: Raise `DefaultGeminiProactiveMaxBytes` to 7.2 MB, block premature 0-text `⟦CH_E⟧` glossary essay UI spillover, and clarify 0-action non-empty reply directive (`v4.6.1`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:**
    - `booster/internal/ccpaproxy/claude_context_opt.go`
    - `booster/internal/ccpaproxy/claude_tool_bridge.go`
    - `booster/internal/ccpaproxy/claude_sse_cutter.go`
    - `booster/internal/ccpaproxy/claude_request_adapter.go`
    - `booster/internal/ccpaproxy/gemini_zero_quota_test.go`
  - **Verify:** `go test -C booster -count=1 ./internal/ccpaproxy/... ./internal/server/... && go vet -C booster ./internal/ccpaproxy/... ./internal/server/...`
