# Tasks: Fix Gemini Pre-Fence UI Glitch Tokens, Runaway Thinking Headroom, and Forgotten-Tag Quota Burn (`v4.5.4`)

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Eliminate single/split-chunk pre-fence glitch & divider UI leaks (`लैंड`, `Calendar`, `⎯⎯⎯...`), fix `ForcedTurnCommit` native `turn_commit` declaration + historical `role: model` end-tag rehydration, fix Python `str.replace(` dedup wipe, bound Gemini `maxOutputTokens` headroom (`16384..32768`), and upgrade to `800`-word `v8` runway + `420ms`/`850ms` silence cut
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/ccpaproxy/gemini_zero_quota_test.go`, `booster/internal/ccpaproxy/claude_cut_adapter_test.go`, `booster/internal/ccpaproxy/claude_tool_bridge.go`, `booster/internal/ccpaproxy/claude_sse_cutter.go`, `booster/internal/ccpaproxy/claude_request_adapter.go`, `booster/internal/ccpaproxy/claude_context_opt.go`, `booster/internal/ccpaproxy/claude_runtime.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/...`
- [x] **T2:** Add static & dynamic `MODEL_PLACEHOLDER_M*` Gemini/Claude interception across `ccpaproxy` and `switcher`, update Control Center UI `#clCfgGeminiAppendixWords` (`min=600`, `value=800`), and verify full test suite + live `:18990` `0.00%` quota-burn build
  - **Covers:** AC-3, AC-4
  - **Files:** `booster/internal/ccpaproxy/gemini_zero_quota_test.go`, `booster/internal/server/claude_relay_api_test.go`, `booster/internal/ccpaproxy/proxy.go`, `booster/internal/ccpaproxy/claude_request_adapter.go`, `booster/internal/switcher/sorter.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/... && go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 -run "TestClaudeRelayAPIAndLogTab|TestRefreshQuotaAll_ZeroQuotaActive" ./internal/server/... && go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 -run "TestSplitDeadlock|TestProTrial|TestNoCatalogWipe|TestCoop" ./internal/switcher/...`
