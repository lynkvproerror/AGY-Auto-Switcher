# Tasks: Decoder-Locked Gemini Forced Turn Commit (`mode: ANY`) Zero-Quota Engine

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Implement `ForcedTurnCommit` (`mode: "ANY"`, `allowedFunctionNames: ["turn_commit"]`) Gemini request adaptation, historical `functionCall` `thoughtSignature` preservation, and structured-JSON passthrough guard
  - **Covers:** AC-1, AC-3, AC-4
  - **Files:** `booster/internal/ccpaproxy/gemini_zero_quota_test.go`, `booster/internal/ccpaproxy/claude_tool_bridge.go`, `booster/internal/ccpaproxy/claude_request_adapter.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -v -run "TestGeminiZeroQuota_ModelEligibilityAndSchemaSafeAdaptation" ./internal/ccpaproxy/...`
- [x] **T2:** Implement thread-safe three-tier `ForcedTurnCommit` SSE cutter (`0ms` `⟦CH_E⟧` cut + `FlushForForcedCommitCut` post-output silence-window cut + `SetLinger(0)` `TCP RST`) in `claude_sse_cutter.go` and `claude_runtime.go`
  - **Covers:** AC-2, AC-3, AC-4
  - **Files:** `booster/internal/ccpaproxy/gemini_zero_quota_test.go`, `booster/internal/ccpaproxy/claude_sse_cutter.go`, `booster/internal/ccpaproxy/claude_runtime.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy/... ./internal/server/... ./internal/switcher/... ./cmd/as-oauth-booster/...`
