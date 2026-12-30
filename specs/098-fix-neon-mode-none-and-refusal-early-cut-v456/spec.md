# Spec: Gemini Native-FC Decoder Lock (`mode: "NONE"`) & Early Refusal Stream Termination (`v4.5.6`)
- **Status:** `completed`
- **Profile:** `refactor`
- **Created:** `2026-12-30`

## Objective (What & Why)
- **What:** Harden conversational Gemini stream adaptation (`GeminiStreamCut`) with an explicit `toolConfig.functionCallingConfig = {mode: "NONE"}` decoder constraint, early chunk-1 stream termination on deterministic refusal prefixes, and Gemini context sanitization of retry/policy system notices so multi-hundred-thousand-token sessions never fail with `MALFORMED_FUNCTION_CALL` or burn repeated cold-cache turns on refusal loops.
- **Why:** Live telemetry on `14b2e4a9-1c17-4eca-9213-fe4e94989350` showed two edge-case non-cut leaks: (1) `gemini-4-neon-xhigh` occasionally emits internal `call:...` protobuf tokens when `tools` and `toolConfig` are both absent, triggering `finishReason: MALFORMED_FUNCTION_CALL` + automatic retry; and (2) plain-text refusal responses omit `⟦CH_E⟧` and close with `finishReason: STOP`, then re-run when a workspace `Stop` hook injects `<SYSTEM_MESSAGE>Stop hook blocked termination...</SYSTEM_MESSAGE>`.
- **Target Users:** Antigravity IDE operators running conversational Gemini (`Carbon`, `Neon`, `Helium`, `Hydrogen`, `Argon`, `Flash`, `Orchestrator`) and Claude models via `:18990`.

## Boundaries
- **Always do:** Run automated tests before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`).
- **Ask first:** Database/contract breaking changes, adding new external dependencies, destructive file operations.
- **Never do:** Commit secrets, bypass failing tests, disrupt running `Antigravity.exe` or `language_server.exe`.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (`mode: "NONE"` Decoder Lock & Retry-Notice Sanitization on Gemini):** Given any eligible conversational Gemini request in non-passthrough mode, When `AdaptCCPARequest` transforms the envelope, Then `tools` and `tool_config` are removed, `toolConfig` is set to `{"functionCallingConfig":{"mode":"NONE"}}` to mask native `call:...` token generation at the decoder level, and poisoned `<SYSTEM_MESSAGE>Stop hook blocked termination...` / filter-retry user notices are scrubbed cleanly when `SanitizeSystemForClaude` is enabled.
- **AC-2 (Chunk-1 Refusal Prefix Early Stream Cut):** Given an active `GeminiStreamCut` stream with zero prior tool calls, When the leading model text starts with an unambiguous refusal prefix (`"Sorry, I cannot fulfill your request."`, `"I'm sorry, I cannot fulfill"`, `"I cannot fulfill your request."`, `"I cannot fulfill this request."`), Then `CCPASSECutEngine` emits the leading chunk and triggers an immediate `refusal_prefix_early_cut` (`RST_STREAM(CANCEL)`) before upstream finishes the paragraph and reaches `finishReason: STOP`, while normal technical prose mentioning `"Sorry"` or `"cannot"` mid-paragraph is never cut prematurely.

## Clarifications & Open Questions
- [x] Clarified: Verified live on CCPA (`HTTP 200`, `verdict=false`, clean streaming) that `toolConfig: {"functionCallingConfig":{"mode":"NONE"}}` is accepted without a `tools` array on `gemini-4-neon-xhigh`, preventing `MALFORMED_FUNCTION_CALL`.
