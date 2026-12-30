# Tasks: Fix Gemini Role-Play Result Priming, 24576 MAX_TOKENS Truncation, and Read-Only Dedup Wiping (`v4.5.9`)

- **Feature:** `101-fix-gemini-action-output-max-tokens-and-dedup-v459`
- **Profile:** `refactor`

## Task List

- [x] T1: Implement `<workspace_result>` serialization, dual-envelope leak cutting, 65536 Gemini output headroom, ~90-word essay rehydration stub, and read-only `curl`/`find`/`diff` dedup preservation (`v4.5.9`)
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:**
    - `booster/internal/ccpaproxy/claude_tool_bridge.go`
    - `booster/internal/ccpaproxy/claude_request_adapter.go`
    - `booster/internal/ccpaproxy/claude_sse_cutter.go`
    - `booster/internal/ccpaproxy/claude_context_opt.go`
    - `booster/internal/ccpaproxy/claude_cut_adapter_test.go`
    - `booster/internal/ccpaproxy/gemini_zero_quota_test.go`
  - **Verify:** `go test -C booster -count=1 ./internal/ccpaproxy/... ./internal/server/... && go vet -C booster ./internal/ccpaproxy/... ./internal/server/...`
