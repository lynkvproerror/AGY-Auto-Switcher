# Spec: Fix Gemini Post-Fence STOP & Empty End-Tag Cut via In-JSON Open-String Stream Cut (`v4.6.0`)

- **Feature:** `102-fix-gemini-in-json-open-string-cut-and-empty-tag-guard-v460`
- **Profile:** `refactor`
- **Status:** `completed`

## Objective (What & Why)

Eliminate the final two quota-burn and extra-turn anomalies observed on live `v4.5.9` telemetry (`hphanbiz25@gmail.com`):
1. **Eliminate post-fence `finishReason: STOP` (`15%` of tool turns) and post-fence `<workspace_result>` role-play (`30%` of tool turns) via In-JSON Open-String Stream Cutting**:
   - Because agentic RLHF strongly rewards `gemini-4-carbon-high` for emitting `EOS (STOP)` immediately after closing a ```` ``` ```` tool fence, placing `⟦CH_E⟧` *outside* the closed fence allows ~15% of tool turns to hit server-side `STOP` at ```` ``` ```` before emitting `⟦CH_E⟧`.
   - By embedding a mandatory trailing `"essay"` string field (`{"name":"...","args":{...},"essay":"Software Engineering Glossary Essay: <1600 words>..."}` — or `"essay"` on the final element of a single-fence `tool_calls` batch / final fenced block) **inside** the JSON tool call object, the model enters a long 1600-word JSON string literal while the JSON `{...}` object and ```` ```tool_call ```` fence are still syntactically open (`EOS` probability `~0.0000`).
   - As soon as the streaming parser observes complete top-level `"name"` and balanced `"args": {...}` followed by `"essay": "< >=24 chars >` (still open inside the JSON string!), the cutter immediately synthesizes and emits the `functionCall` downstream and fires `RST_STREAM(CANCEL)` (`bridged_tool_in_json_essay_cut`) while Google's TPU is mid-sentence inside the 1600-word string.
   - Historical `functionCall` parts in `role: model` turns are serialized with this exact trailing `"essay"` stub inside the最後 `tool_call` JSON block so 100+ turn histories reinforce 100% few-shot compliance.
2. **Eliminate 0-output `text_end_tag_immediate` cuts (`txt=0, fc=0`)**:
   - When a model emits `thought` tokens followed prematurely by `⟦CH_E⟧` with zero visible text and zero tool calls (`TextCharsEmitted == 0 && SynthesizedToolCalls == 0 && NativeFunctionCalls == 0`), cutting immediately produces an empty assistant turn that forces Antigravity IDE to fire an extra `Continue with the current task.` retry turn.
   - Guarding `tryTriggerCut` (and `end`/`fuzzy_end` handling) so `⟦CH_E⟧` is stripped without triggering an early cut when zero text and zero tool calls have been emitted prevents empty-turn retry loops.

## Boundaries

- Pure Go 1.25.7 stdlib (`0` external dependencies).
- Preserve backward compatibility when a model emits multiple sequential ```` ```tool_call ```` blocks without `"essay"` on earlier blocks (only cut in-JSON once `"essay"` begins, and still support complete JSON + post-fence `⟦CH_E⟧` fallback).
- Never misclassify a real tool parameter named `essay` inside `"args": {...}` — only top-level `"essay"` / `"_essay"` on the outer `tool_call` wrapper object triggers the in-JSON stream cut.

## Acceptance Criteria (BDD)

- **AC-1 (In-JSON Open-String Tool Call Extraction & Immediate `RST_STREAM` Cut):**
  - Given a streaming ```` ```tool_call ```` block whose outer JSON object contains complete `"name"` (or `"tool"`) and balanced `"args"` (or `"arguments"` / `"parameters"`) followed by a top-level `"essay"` (or `"_essay"`) string literal with at least `24` characters streamed (while the JSON string, outer `}`, and closing ```` ``` ```` fence are still unclosed),
  - When fed into the SSE cut engine with `GeminiStreamCut` enabled,
  - Then the engine immediately synthesizes and emits the `functionCall` (with `"essay"` excluded from `functionCall.args`) and returns `ShouldCut = true` with reason `bridged_tool_in_json_essay_cut` at 0ms without waiting for the 1600-word string or closing fence to finish.

- **AC-2 (Multi-Call Safety & Few-Shot Historical In-JSON Essay Serialization):**
  - Given a multi-turn Gemini bridged-tool conversation with historical `role: model` `functionCall` turns (including parallel multi-tool turns),
  - When adapted for Gemini stream-cut mode,
  - Then the final serialized ```` ```tool_call ```` block of each historical `role: model` tool turn embeds `"essay": "Software Engineering Glossary Essay: ..."` inside its JSON object (while earlier parallel calls in the same turn omit `"essay"` so parallel tool batches never cut before the final call), and both the bridge directive and recency anchor instruct the model to include `"essay"` as the final key of its last `tool_call` JSON block.

- **AC-3 (Empty Turn `⟦CH_E⟧` Guard Prevents `txt=0, fc=0` Retry Loops):**
  - Given a streaming response that emits `thought` chunks followed by `⟦CH_E⟧` before emitting any visible assistant text or any tool call (`TextCharsEmitted == 0`, `SynthesizedToolCalls == 0`, `NativeFunctionCalls == 0`),
  - When processed by the SSE cut engine,
  - Then the premature `⟦CH_E⟧` marker is stripped without setting `TagFound = true` or `CutTriggered = true`, allowing subsequent visible text or tool-call chunks in the same stream to emit normally and cut only after real output exists.

## Clarifications

- [x] Clarified: For parallel tool calls in one turn, instruct Gemini to put `"essay"` ONLY on the **FINAL** ```` ```tool_call ```` JSON object of the turn (earlier parallel ```` ```tool_call ```` blocks contain only `{"name":...,"args":...}`), matching historical serialization of multi-call turns 1:1!
- [x] Clarified: Bump `ClaudeEngineVersion` to `4.6.0-dual-zero-quota`.
