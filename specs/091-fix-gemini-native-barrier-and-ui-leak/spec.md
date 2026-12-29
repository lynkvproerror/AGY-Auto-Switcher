# Spec: Fix Gemini Native Barrier Cut, Tool-Result UI Leak, and Refresh Auto-Prime Bypass
- **Status:** `completed`
- **Profile:** `refactor`
- **Created:** `2026-12-29`

## Objective (What & Why)
- **What:** Eliminate all remaining live Gemini quota burn during multi-turn tool-calling IDE sessions, prevent echoed `[tool_result: ...] ... [/tool_result]` blocks from leaking into visible assistant chat responses, enforce immediate zero-linger socket abort on early stream cuts, and stop full-pool quota refresh from bypassing Zero-Quota priming suppression.
- **Why:**
  1. Under `text_tool_bridge`, Gemini models stop naturally (`finishReason: "STOP"`) right after closing fenced tool blocks on ~15–20% of multi-tool turns without emitting the trailing end-tag, causing full turn quota deduction on CCPA.
  2. Under `text_tool_bridge`, historical tool results serialized as `[tool_result: ...]` text cause Gemini to echo `[tool_result: ...]` blocks at the start of subsequent assistant turns, polluting the Antigravity chat UI.
  3. Full-pool quota refresh (`POST /api/switcher/refresh-quota` with empty email) invoked timer priming in manual-override mode, sending un-cut priming requests to untouched 100% accounts even while Zero-Quota protection was active.
- **Target Users:** Antigravity IDE operators running Google Gemini (Carbon, Neon, Helium, Hydrogen, Orchestrator, 3 Flash, 2.5 Flash) and Anthropic Claude models through `AGY-Auto-Switcher`.

## Boundaries
- **Always do:** Run automated tests (`RED -> GREEN -> Verify`) before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`); keep Pure Go stdlib (`0` external dependencies); never disrupt running `Antigravity.exe` or `language_server.exe`.
- **Ask first:** Breaking public HTTP API contracts on `:18990`, adding external dependencies, destructive file operations.
- **Never do:** Commit secrets or OAuth tokens, bypass failing tests, apply text-cut directives to image-generation (`*image*`, `*banana*`, `*imagen*`, `*veo*`) or tab-autocomplete (`tab_*`) models.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Gemini Native Two-Step Barrier Cut & Multi-Turn Rehydration):** Given an eligible Gemini generation request with workspace tools enabled, When the Zero-Quota Engine adapts the request and processes the upstream SSE stream, Then it preserves native function calling (`ConvertToolsToText == false`), injects the two-step native sentinel declarations (`turn_barrier` followed by `turn_commit` with the 1200-word pad), rehydrates historical model tool turns with synthetic `turn_barrier` + `turn_commit` call/response pairs so multi-turn compliance remains deterministic while preserving `thoughtSignature`, strips both sentinel calls from downstream output, and triggers an immediate early cut the instant `turn_barrier` (or `turn_commit` / plain-text `⟦CH_E⟧`) arrives.
- **AC-2 (Zero `[tool_result: ...]` Chat UI Leak):** Given any generation turn (Gemini native mode or Claude/bridged mode where an upstream model echoes a `[tool_result: ...]...[/tool_result]` block in assistant text), When the SSE cutter processes assistant text parts, Then Gemini requests never serialize historical `functionResponse` parts into `[tool_result: ...]` text in the first place AND the streaming SSE cutter strips any hallucinated `[tool_result: ...]...[/tool_result]` block from assistant text before emitting downstream chunks.
- **AC-3 (Immediate `TCP RST` `SetLinger(0)` on Early Stream Cut):** Given an early cut on an active upstream HTTPS/HTTP2 stream, When the dedicated session is destroyed on cut, Then the underlying `*net.TCPConn` applies `SetLinger(0)` prior to socket close so the kernel aborts the connection immediately without graceful TLS/TCP flush delay, while preserving full `Claude` Zero-Quota parity.
- **AC-4 (Quota Refresh Respects Zero-Quota Auto-Prime Suppression):** Given Claude or Gemini Zero-Quota protection is active, When a full-pool quota refresh (`POST /api/switcher/refresh-quota` with empty email) runs, Then background timer priming executes with `manual=false` so untouched 100% Gemini and Claude buckets are never chipped by un-cut priming requests.

## Clarifications & Open Questions
- [x] Clarified: Claude models retain `text_tool_bridge` (`100%` proven 0.00% delta across all 8 Claude models), while Gemini tool-enabled requests automatically use native function calling + `turn_barrier` + `turn_commit` (`native_tool_barrier`) when `ToolMode == "text_tool_bridge"` or `"native_tool_pad"`.
- [x] Clarified: Explicit `POST /api/switcher/prime-timers` remains `Manual: true` for intentional user-triggered priming, while `POST /api/switcher/refresh-quota` uses `manual=false`.
