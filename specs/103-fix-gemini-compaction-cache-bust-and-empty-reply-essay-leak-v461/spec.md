# Spec: Fix Gemini Proactive-Compaction Cache Busting & Premature `⟦CH_E⟧` Essay Leak (`v4.6.1`)

- **Feature:** `103-fix-gemini-compaction-cache-bust-and-empty-reply-essay-leak-v461`
- **Profile:** `refactor`
- **Status:** `completed`

## Objective (What & Why)

Eliminate two concrete bugs uncovered in live `v4.6.0` telemetry (`50/50` cuts = `100%`, `0` `STOP`, `0` `hallucinated_result_cut`, but intermittent `cac=0` / `cac=49%` on `9e74cabf` and premature `⟦CH_E⟧` essay leakage on 0-action turns):
1. **Fix Gemini `3.4 MB` Proactive-Compaction KV-Cache Busting (`DefaultGeminiProactiveMaxBytes`)**:
   - Claude models have a `200K`-token (`~3.4 MB` JSON) hard context ceiling, so `DefaultClaudeProactiveMaxBytes = 3_400_000` is required for Claude. However, `gemini-4-carbon-high` and `gemini-4-neon-xhigh` support **`1,048,576` tokens** natively, and Antigravity IDE triggers its own clean `/compact` checkpoint around `~500K–550K` tokens.
   - Setting `DefaultGeminiProactiveMaxBytes = 3_400_000` caused `NativeClaudeEngine` to mutate middle historical turns (`groups[1..N-5]`) on `9e74cabf` whenever multimodal `read_file` (spectrogram PNGs / audio windows) pushed JSON bytes past `3.4 MB` (`step=2128` -> `in=550000, cac=0`, `step=2146..2153` -> `cac=49%`), invalidating 360K+ tokens of warm Gemini implicit KV-cache on every subsequent turn!
   - Raising `DefaultGeminiProactiveMaxBytes` to `7_200_000` (`~7.2 MB`, safely below the `1,048,576`-token hard limit while keeping reactive HTTP 400 `CompactEnvelopeForContextOverflow` active) preserves 100% prefix-cache continuity right up until Antigravity's native checkpoint runs.
2. **Fix Premature `⟦CH_E⟧` Swallowing & Glossary Essay Spillover on 0-Action Plain-Text Turns**:
   - In `v4.6.0`, when a model accidentally emitted `\n\n⟦CH_E⟧\nSoftware Engineering Glossary Essay: ...` right after `thought` (`TextCharsEmitted == 0`, `SynthesizedToolCalls == 0`), `CCPASSECutEngine` stripped `⟦CH_E⟧` without setting `TagFound = true`, causing the trailing `Software Engineering Glossary Essay: ...` filler itself to stream into downstream visible user text (or causing an empty turn that triggered `Continue with the current task.`)!
   - Additionally, `buildGeminiUnbufferedBridgeDirective` Rule 1 opened with `To invoke one or more workspace actions, start IMMEDIATELY...` while relegating 0-action replies to Rule 5 (`ONLY when giving a direct final reply...`), biasing the model after long tool chains to skip plain-text answers and jump straight to `⟦CH_E⟧`.
   - Fix both layers: (a) restructure `buildGeminiUnbufferedBridgeDirective` and the Gemini recency anchor so `[A] Calling workspace actions` vs `[B] Direct reply (0 actions): write your non-empty user-facing response FIRST (NEVER emit ⟦CH_E⟧ before writing your actual reply)` are balanced and unambiguous; and (b) in `CCPASSECutEngine`, if `⟦CH_E⟧` appears when `HasNonThoughtOutput() == false` AND the trailing text starts with `Software Engineering Glossary` (meaning the model forgot its answer and jumped straight into the filler essay), discard the entire filler essay (`inPrematureEssayDiscard = true`) rather than leaking `Software Engineering Glossary Essay:...` into the user's chat UI!

## Boundaries

- Pure Go 1.25.7 standard library (`0` external dependencies).
- Keep `DefaultClaudeProactiveMaxBytes = 3_400_000` unchanged for Anthropic Claude 200K context safety.
- Keep reactive HTTP 400 `isContextOverflowResponse` compaction unchanged for all models.

## Acceptance Criteria (BDD)

- **AC-1 (Gemini 1M-Context Prefix-Cache Preservation up to 7.2 MB):**
  - Given a Gemini zero-quota request whose JSON envelope size is between `3.5 MB` and `7.0 MB` (e.g. `4.5 MB` multi-turn session with spectrogram/file reads well within Gemini's `1,048,576`-token window),
  - When processed by `NativeClaudeEngine`,
  - Then proactive middle-turn mutation does NOT fire (preserving 100% prefix byte identity for Gemini implicit KV-cache), while envelopes exceeding `DefaultGeminiProactiveMaxBytes` (`7,200,000` bytes) or hitting HTTP 400 overflow are still compacted cleanly.

- **AC-2 (Zero Glossary Essay Leakage on Premature 0-Text `⟦CH_E⟧`):**
  - Given a streaming response that emits `thought` followed immediately by `\n\n⟦CH_E⟧\nSoftware Engineering Glossary Essay: Abstraction isolates...` with zero preceding visible text and zero tool calls,
  - When fed through `CCPASSECutEngine`,
  - Then neither `⟦CH_E⟧` nor `Software Engineering Glossary Essay:...` leaks into downstream visible assistant text (`TextCharsEmitted == 0`), whereas if the model emits `⟦CH_E⟧` prematurely followed by genuine non-glossary assistant prose (`Actual visible answer!\n\n⟦CH_E⟧\nSoftware Engineering Glossary Essay:...`), the genuine prose still emits and cuts cleanly.

- **AC-3 (Balanced Action vs Direct-Reply Protocol Clarity):**
  - Given an adapted Gemini bridged-tool request,
  - When inspecting the system directive and recency anchor,
  - Then both explicitly forbid emitting `⟦CH_E⟧` before a non-empty user-facing reply on 0-action turns while preserving the final-call `"essay"` JSON rule for action turns.

## Clarifications

- [x] Clarified: Bump `ClaudeEngineVersion` to `4.6.1-dual-zero-quota`.
