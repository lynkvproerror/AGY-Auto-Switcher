# Spec: All-Model Zero-Quota Stream Framing, Pre-Commit Preface Runway, and 15ms HTTP/2 `RST_STREAM` Flush (`v4.5.2`)
- **Status:** `completed`
- **Profile:** `refactor`
- **Created:** `2026-12-29`

## Objective (What & Why)
Guarantee **100% Zero-Quota early cuts (`68/68` live turns across all 33 Claude & Gemini conversational models/levels + `/compact`)** and zero prose/context truncation against Google Cloud Code PA:
1. **150-Word Plain-Text Preface Runway Before `turn_commit` (`ForcedTurnCommit`):** Prevent Google's TPU serving layer from coalescing the final text chunk containing `⟦CH_E⟧` with the buffered `1800`-word `turn_commit(pad)` payload, ensuring `⟦CH_E⟧` always flushes in an early SSE chunk `10–30s` before `turn_commit` completes.
2. **15ms HTTP/2 `RST_STREAM(CANCEL=0x8)` Wire Flush Before `SO_LINGER=0` TCP `RST`:** Allow Go's `http2ClientConn` writer goroutine `15ms` on both Claude and Gemini early cuts so the TLS-encrypted HTTP/2 `RST_STREAM(CANCEL)` frame reaches Google Front End before `SetLinger(0)` resets the dedicated TCP socket.
3. **Standalone End-Tag Lexical Framing & Role-Scoped Sanitization:** Prevent mid-sentence backticked/quoted `⟦CH_E⟧` mentions from truncating assistant prose or corrupting `role: "user"` `<CONTEXT_SUMMARY>` turns, while still cutting trailing same-line ` ⟦CH_E⟧` at EOF and post-tool `\n⟦CH_E⟧Glossary...` lines on Flash/Flash-Lite models.
4. **Post-Tool Hallucinated `[tool_result:]` & Fenced `turn_commit` 0ms Cut:** Cut immediately at `0ms` whenever a model that has already emitted real tool call(s) drifts into role-playing `[tool_result: ...]`, emits Flash-Lite fuzzy variants (`⟦CH_ETE⟧`, `⟦CH_E¤`), or writes `"turn_commit"` inside a fenced ```` ```tool_call ```` block (scoped strictly to the current fence so preceding real tool calls in the same chunk always synthesize first).

## Acceptance Criteria (BDD)
- **AC-1 (Pre-Commit Preface Runway & 15ms HTTP/2 `RST_STREAM` Flush):**
  - *Given* an active Claude or Gemini HTTP/2 SSE stream across all 33 conversational models and thinking levels,
  - *When* `AdaptCCPARequest` applies `ForcedTurnCommit` and `executeEarlyCut` cancels the stream,
  - *Then* `⟦CH_E⟧` flushes ahead of `turn_commit`, `RST_STREAM(CANCEL=0x8)` flushes over TLS for `15ms` before `SO_LINGER=0` socket reset, and `100%` of live turns cut with `~0.00%` quota burn.
- **AC-2 (Standalone End-Tag Framing & User-Role Context Summary Preservation):**
  - *Given* assistant prose mentioning `` `⟦CH_E⟧` `` or `"⟦CH_E⟧"` mid-sentence, or a `role: "user"` turn (`<CONTEXT_SUMMARY>`) containing `⟦CH_E⟧`,
  - *When* `CCPASSECutEngine` streams chunks or `SanitizeClaudeContents` prepares history,
  - *Then* mid-sentence mentions and user-role turns remain 100% intact while standalone `⟦CH_E⟧` lines and trailing ` ⟦CH_E⟧` at EOF cut and strip cleanly.
- **AC-3 (Post-Tool Hallucinated `[tool_result:]` & Flash/Lite Fenced `turn_commit` 0ms Cut):**
  - *Given* a bridged tool turn where the model emits real tool call(s) and then either hallucinates `[tool_result: ...]` or emits `⟦CH_ETE⟧` / fenced `"turn_commit"`,
  - *When* `CCPASSECutEngine` processes the chunk,
  - *Then* all real tool calls are synthesized first and the stream cuts immediately at `0ms` with zero sentinel leakage downstream.
