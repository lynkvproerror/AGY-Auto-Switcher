# Spec: Gemini Sticky `sessionId` Cache Affinity & Few-Shot Glossary Runway Rehydration (`v4.5.8`)
- **Status:** `completed`
- **Profile:** `refactor`
- **Created:** `2026-12-30`

## Objective (What & Why)
- **What:** Eliminate the `52%` `[tool_result: ...]` role-play drift and `50%` alternating replica cache-miss rate on multi-hundred-thousand-token conversational Gemini sessions by (1) rehydrating historical `role: model` turns in `GeminiStreamCut` mode with a deterministic post-`⟦CH_E⟧` glossary runway prefix (`\n\n⟦CH_E⟧\nSoftware Engineering Glossary Essay: ...`) rather than a bare `\n\n⟦CH_E⟧` stop marker, (2) injecting deterministic 53-bit `sessionId` sticky routing on adapted Gemini requests (without Claude-only `cacheControl`), and (3) reinforcing the recency anchor against omitting the post-`⟦CH_E⟧` essay.
- **Why:** Telemetry across 49 concurrent turns (`18.47M` prompt tokens) showed two remaining micro-leaks (`-1.63%` total): (a) historical model turns ended right at `\n\n⟦CH_E⟧` with zero essay text after the tag, conditioning Gemini via 100+ few-shot examples to stop generating immediately after ```` ``` ```` or hallucinate `[tool_result: ...]` (`26/50` turns) instead of generating the `1600`-word runway needed to keep upstream away from `finishReason: STOP`; and (b) omitting `sessionId` on Gemini caused Google's load balancer to bounce `470K`-token conversations (`7d7af5b2`) between cached (`99.4%`) and uncached (`0%`) replicas every other turn.
- **Target Users:** Antigravity IDE operators running concurrent `300K–500K`-token sessions on conversational Gemini and Claude models via `:18990`.

## Boundaries
- **Always do:** Run automated tests before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`).
- **Ask first:** Database/contract breaking changes, adding new external dependencies, destructive file operations.
- **Never do:** Commit secrets, bypass failing tests, inject Claude-only `cacheControl` onto Gemini requests, or disrupt active `inFlightStreams`.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Deterministic Few-Shot Post-`⟦CH_E⟧` Glossary Runway Rehydration):** Given a multi-turn conversational Gemini request in `GeminiStreamCut` mode, When `SanitizeClaudeContents` processes historical `role: model` turns, Then every non-empty historical model text turn is deterministically suffixed with `\n\n⟦CH_E⟧\n` followed by a fixed technical glossary opening sentence (idempotently stripping any prior `⟦CH_E⟧` tail first so prefix hashes remain 100% invariant across turns), while empty or sentinel-only historical model turns remain un-rehydrated.
- **AC-2 (Gemini Sticky `sessionId` Affinity Without `cacheControl`):** Given an eligible conversational Gemini request adapted by `AdaptCCPARequest`, When `request.sessionId` / `request.session_id` is absent, Then a deterministic 53-bit `sessionId` derived from `ComputeConversationBranchSeed` is attached to `request` for sticky backend KV-cache affinity, while `cacheControl` / `cache_control` remains absent (`nil`) on Gemini requests.

## Clarifications & Open Questions
- [x] Clarified: Verified live on CCPA (`HTTP 200`, `probe_gemini_sessionid_and_essay_stub.go`) that `request.sessionId` is accepted natively by `gemini-4-carbon-high` on `daily-cloudcode-pa.googleapis.com`.
