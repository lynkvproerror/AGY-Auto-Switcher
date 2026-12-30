# Spec: Gemini Unbuffered Pure-Text Stream Cut (`v4.5.5`)
- **Status:** `completed`
- **Profile:** `refactor`
- **Created:** `2026-12-30`

## Objective (What & Why)
- **What:** Replace the server-buffered `ForcedTurnCommit` constrained function-calling contract on conversational Gemini models with an unbuffered pure-text turn-ending contract (`1600`-word software engineering glossary essay after a standalone `⟦CH_E⟧` marker, minimum `1200` words), while preserving pre-fence glitch suppression, post-output silence cutting (`420ms` after bridged tool blocks / `850ms` after text), immediate `[tool_result:` echo cutting, and historical turn end-tag rehydration.
- **Why:** Forced native tool calling (`mode: "ANY"` on `turn_commit`) triggers an upstream alignment/introspection buffer hold that delays chunk delivery until `finishReason: STOP` on hallucinated tool-result turns, causes high-speed server buffer overruns on `Neon XHigh` with `800`-word pads, and intermittently jumps directly from thinking into `turn_commit` with zero visible text or tool calls (`Error: model output must contain either output text or tool calls`). Removing native tool constraints restores unbuffered token-by-token streaming (`24–48` tokens/chunk) and eliminates empty-output failures.
- **Target Users:** Antigravity IDE operators running conversational Gemini (`Carbon`, `Neon`, `Helium`, `Hydrogen`, `Argon`, `Flash`, `Orchestrator`, and `MODEL_PLACEHOLDER_M*`) and Claude models through `:18990`.

## Boundaries
- **Always do:** Run automated tests before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`); preserve concurrent workspace edits in unrelated modules (`096` TOS account detection).
- **Ask first:** Database/contract breaking changes, adding new external dependencies, destructive file operations.
- **Never do:** Commit secrets, bypass failing tests, disrupt running `Antigravity.exe` or `language_server.exe` processes.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Unbuffered Pure-Text Gemini Adaptation without Native Tool Constraints):** Given an eligible conversational Gemini request (either multi-tool agentic or zero-tool plain text) with non-passthrough mode enabled, When the request adapter transforms the envelope, Then all native `tools`, `toolConfig`, and `tool_config` fields are removed (never sending `mode: "ANY"` or `turn_commit`), workspace tools are bridged via fenced `tool_call` text signatures, historical `thoughtSignature` metadata on both thought and native tool parts is preserved intact, historical non-empty model turns are rehydrated with deterministic `\n\n⟦CH_E⟧` boundaries (never bare tags on empty turns), and structured JSON schema requests remain untouched passthrough.
- **AC-2 (1600-Word Runway Defaults & Automatic State v9 Migration):** Given persisted engine configurations from versions `v1..v8` (including `400`, `800`, or `1200` Gemini appendix words) or fresh initialization, When the runtime loads or updates configuration, Then `DefaultGeminiAppendixWords` is `1600` (clamped to `[1200, 2400]`), legacy persisted values below `1600` automatically migrate to `1600` under state version `9`, and the Control Center UI reflects `min="1200"` and default `1600`.
- **AC-3 (Glitch-Free Streaming, Silence-Cut Guard & Zero Empty-Output Regression):** Given an active unbuffered Gemini stream, When upstream emits pre-fence/inter-fence BPE glitch tokens (`लैंड`, `Calendar`, `⎯⎯⎯...`), standalone `⟦CH_E⟧` / variant markers, hallucinated `[tool_result:` headers, legacy `turn_commit` blocks, or enters sustained post-output silence without `⟦CH_E⟧`, Then the stream cutter suppresses pre/inter-fence glitches with zero leaked characters, cuts immediately on standalone end markers or post-tool `[tool_result:` headers, triggers the `420ms`/`850ms` silence cut when complete tool/text output stalls, and preserves all Claude and Auto-Compact behaviors without regression.

## Clarifications & Open Questions
- [x] Clarified: Confirmed via live empirical probes in `BAO_CAO_PHAN_TICH_RO_RI_QUOTA_09H00_09H30.md` and operator approval (`"triển khai"`) to switch Gemini off `mode: "ANY"` (`turn_commit`) to unbuffered pure-text `⟦CH_E⟧` + `1600`-word glossary runway (`min=1200`), keeping the `420ms`/`850ms` post-output silence guard and `[tool_result:` immediate cut.
