# Spec: All-Model Zero-Quota Stream Framing, Hallucinated Tool-Result Cut, and 15ms HTTP/2 `RST_STREAM` Flush (`v4.5.1`)
- **Status:** `active`
- **Profile:** `refactor`
- **Created:** `2026-12-29`

## Objective (What & Why)
Ensure **100% Zero-Quota (`0.00000000` 5h & weekly delta)** and zero text/context corruption across **all 33 live Claude & Gemini conversational models and thinking levels** (plus `/compact` and `1M+` context-overflow compaction), fixing four issues uncovered during full-catalog live E2E testing against Cloud Code PA:
1. **HTTP/2 `RST_STREAM(CANCEL=0x8)` Wire Flush Before `SO_LINGER=0` TCP `RST`:** Give Go's `http2ClientConn` writer goroutine `15ms` on Gemini early cuts (matching Claude) so the TLS-authenticated HTTP/2 `RST_STREAM(CANCEL)` frame flushes to Google Front End before `SetLinger(0)` tears down the dedicated TCP socket.
2. **Standalone End-Tag Lexical Framing & Role-Scoped Sanitization:** Prevent inline backticked/quoted prose mentions of `⟦CH_E⟧` from prematurely truncating assistant replies or corrupting user-role `<CONTEXT_SUMMARY>` turns, while still cutting trailing same-line ` ⟦CH_E⟧` at EOF on Flash/Flash-Lite models.
3. **Post-Tool Hallucinated `[tool_result: ...]` 0ms Cut:** Immediately cut at `0ms` whenever a model that has already emitted real tool call(s) drifts into role-playing `[tool_result: ...]` instead of emitting `⟦CH_E⟧`.
4. **Flash / Flash-Lite Fuzzy End-Tag Variants & Fenced `turn_commit` Sentinel Cut:** Recognize standalone Flash/Lite end-tag corruptions (`⟦CH_ETE⟧`, `⟦CH_E¤`, `⟦CH_E`) and cut immediately at `0ms` if a Flash/Lite model writes `"turn_commit"` inside a fenced ```` ```tool_call ```` block instead of invoking it natively.

## Acceptance Criteria (BDD)
- **AC-1 (15ms HTTP/2 `RST_STREAM` Flush + `SO_LINGER=0` Socket Teardown):**
  - *Given* an active Claude or Gemini HTTP/2 SSE stream that triggers an early cut,
  - *When* `executeEarlyCut` cancels the request context and closes the response body,
  - *Then* the engine allows `15ms` for `RST_STREAM(CANCEL=0x8)` to flush over TLS before executing `DestroyWithReset(true)` (`SO_LINGER=0`), achieving `0.00000000` live quota burn.
- **AC-2 (Standalone End-Tag Framing & User-Role Context Summary Preservation):**
  - *Given* assistant prose mentioning `` `⟦CH_E⟧` `` or `"⟦CH_E⟧"` mid-sentence, or a `role: "user"` turn (`<CONTEXT_SUMMARY>`) containing `⟦CH_E⟧`,
  - *When* `CCPASSECutEngine` streams chunks or `SanitizeClaudeContents` prepares history,
  - *Then* mid-sentence mentions and user-role turns are preserved 100% intact while standalone `⟦CH_E⟧` lines (and unquoted trailing ` ⟦CH_E⟧` at EOF) cut and strip cleanly.
- **AC-3 (Post-Tool Hallucinated `[tool_result:]` & Flash/Lite Fenced `turn_commit` 0ms Cut):**
  - *Given* a bridged tool turn where the model emits real tool call(s) and then either hallucinates `[tool_result: ...]` or emits `⟦CH_ETE⟧` / fenced `"turn_commit"`,
  - *When* `CCPASSECutEngine` processes the chunk,
  - *Then* the stream cuts immediately at `0ms` with all real tool calls preserved and zero marker/sentinel leakage downstream.
