# Plan: Fix Gemini Role-Play Result Priming, 24576 MAX_TOKENS Truncation, and Read-Only Dedup Wiping (`v4.5.9`)

- **Feature:** `101-fix-gemini-action-output-max-tokens-and-dedup-v459`
- **Profile:** `refactor`

## Existing Assets to Reuse

- `booster/internal/ccpaproxy/claude_tool_bridge.go`:
  - Constants `ToolResultLeakOpen`, `ToolResultLeakClose`, `HistoricalGlossaryRehydrationStub`, `ClaudeEngineVersion`.
  - `findRealToolResultLeakOpen`: extend to detect both `[tool_result:` and `<workspace_result` at line start (including split-chunk prefix hold).
- `booster/internal/ccpaproxy/claude_sse_cutter.go`:
  - `inLeakBlock` state machine (`L718-785` and `L952-984`): support closing tag `</workspace_result>` alongside `[/tool_result]` so pre-tool leaked `<workspace_result ...>...</workspace_result>` blocks are stripped and post-tool leaked `<workspace_result` triggers `bridged_tool_hallucinated_result_cut` at 0ms.
- `booster/internal/ccpaproxy/claude_request_adapter.go`:
  - `EnsureClaudeGenerationHeadroom`: update Gemini bounds from `minFloor = max(thinkingBudget+8192, 16384)` / `maxCap = 24576` to `minFloor = max(thinkingBudget+24576, 32768)` (bounded `<= 65536`) and `maxCap = 65536` while keeping `thinkingBudget <= 8192`.
  - `serializeFunctionResponsePart`: emit `<workspace_result tool="%s"%s>\n%s\n</workspace_result>` (`id="..."` when present).
  - `stripEchoedToolResultBlocks`: strip both `[tool_result: ...]...[/tool_result]` and `<workspace_result ...>...</workspace_result>` from historical `role: model` text.
  - `buildGeminiUnbufferedBridgeDirective`, `buildTextToolBridgeDirective`, `appendRecencyAnchorToLastUserTurn`: remove literal `[tool_result: ...]` priming text and explicitly forbid stopping immediately after a closing ```` ``` ```` fence without emitting `\n\n⟦CH_E⟧\n` and the 1600-word glossary essay.
- `booster/internal/ccpaproxy/claude_context_opt.go`:
  - `isReadOnlyShellCommand`: safely recognize read-only `curl` (`curl ` without `-x post`, `-x put`, `-x patch`, `-x delete`, `--request`, `-d `, `--data`, `-f `, `--form`, `--json`, `-o `, `--output`, `-t `, `--upload-file`), read-only `find ` (without `-delete`, `-exec`, `-execdir`, `-ok`, `-fls`, `-fprint`), and `diff `, `stat `, `file `, `du `.

## Verification Commands

- **Unit & Integration Tests:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 ./internal/ccpaproxy/... ./internal/server/...`
- **Static Vet:** `go vet -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy/... ./internal/server/...`
- **Production Build & Safe Hot-Swap:** Build `AGY-OAuth-Booster.exe`, drain `inFlightStreams == 0`, `--restart` `:18990`, sync `BypassQuota/booster-coop/AGY-OAuth-Booster.exe`, and verify `version == "4.5.9-dual-zero-quota"` on `GET http://127.0.0.1:18990/api/claude-relay/state`.
