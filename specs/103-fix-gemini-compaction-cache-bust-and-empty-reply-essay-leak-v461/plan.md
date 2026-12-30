# Plan: Fix Gemini Proactive-Compaction Cache Busting & Premature `⟦CH_E⟧` Essay Leak (`v4.6.1`)

- **Feature:** `103-fix-gemini-compaction-cache-bust-and-empty-reply-essay-leak-v461`
- **Profile:** `refactor`

## Existing Assets to Reuse

- `booster/internal/ccpaproxy/claude_context_opt.go`:
  - Raise `DefaultGeminiProactiveMaxBytes` from `3_400_000` to `7_200_000` (keeping `DefaultClaudeProactiveMaxBytes = 3_400_000`).
- `booster/internal/ccpaproxy/claude_tool_bridge.go`:
  - Bump `ClaudeEngineVersion = "4.6.1-dual-zero-quota"`.
- `booster/internal/ccpaproxy/claude_sse_cutter.go`:
  - Add `discardingPrematureEssay bool` state on `CCPASSECutEngine`.
  - When `next.kind == "end" || next.kind == "fuzzy_end"` and `!e.HasNonThoughtOutput()`: inspect `strings.TrimLeft(after, " \t\r\n")`. If it starts with `"Software Engineering Glossary"` (or is a partial prefix thereof, held until disambiguated), enter `discardingPrematureEssay = true` so the accidental glossary essay is stripped cleanly (`BytesStripped += ...`, `TextCharsEmitted == 0`) instead of dumping 250 words of glossary filler into the user's chat UI!
- `booster/internal/ccpaproxy/claude_request_adapter.go`:
  - Refine `buildGeminiUnbufferedBridgeDirective` and `appendRecencyAnchorToLastUserTurn` (`geminiStreamCut && bridgedTools`) so 0-action turns explicitly require writing the complete non-empty user-facing answer FIRST (`NEVER output ⟦CH_E⟧ on an empty reply`).

## Verification Commands

- `go test -C booster -count=1 ./internal/ccpaproxy/... ./internal/server/... && go vet -C booster ./internal/ccpaproxy/... ./internal/server/...`
