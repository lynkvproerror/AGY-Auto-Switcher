# Spec: Fix Gemini Role-Play Result Priming, 24576 MAX_TOKENS Truncation, and Read-Only Dedup Wiping (`v4.5.9`)

- **Feature:** `101-fix-gemini-action-output-max-tokens-and-dedup-v459`
- **Profile:** `refactor`
- **Status:** `completed`

## Objective (What & Why)

Eliminate the three remaining live Gemini 5-hour and weekly quota-drain vectors observed on `v4.5.8` across 430K–500K-token multi-agent sessions:
1. **Eliminate `[tool_result: ...]` autoregressive priming and bare-fence `STOP` commits (`54%` hallucinated-result rate)**: Historical user tool responses serialized as `[tool_result: name id=...]...[/tool_result]` combined with system/anchor instructions repeating the literal token `[tool_result: ...]` prime autoregressive models on 100+ turn histories to emit short `[tool_result: ...]` blocks or bare closing fences and hit server-side `STOP` ~15ms before SSE chunks reach the proxy. Replacing user-turn response serialization with a passive XML data envelope (`<workspace_result tool="..." id="...">...</workspace_result>`), removing `[tool_result: ...]` priming strings from Gemini directives/anchors, forbidding bare-fence termination, enriching the multi-sentence historical glossary rehydration stub (~90 words), and detecting both legacy `[tool_result:` and `<workspace_result` leaks in the streaming cutter removes the priming loop while preserving two-layer early-cut safety.
2. **Eliminate `finishReason: MAX_TOKENS` truncation & retry storms on large file edits**: Raising Gemini `maxOutputTokens` bounds from `[16384, 24576]` to `[32768, 65536]` (while keeping explicit `thinkingBudget <= 8192`) gives large `write_file`/`edit_file` payloads (18K–30K code tokens) ample room to close their fence, emit `⟦CH_E⟧`, and stream the 1600-word glossary runway instead of truncating at `24576` tokens and triggering automatic IDE retries.
3. **Prevent `DedupRepeatedFileReads` cache wiping on read-only CLI inspection commands**: Expanding read-only command recognition (`curl` GETs without body/upload/output flags, `find`, `stat`, `file`, `du`, `diff`) keeps `liveReads` intact across diagnostic `fastsh` batches so repeated `read_file` payloads are deduplicated instead of bloating sessions to 500K tokens.

## Boundaries

- Pure Go 1.25.7 standard library only (`0` external dependencies).
- Preserve existing `[tool_result:` streaming and historical scrubbing backward compatibility alongside `<workspace_result` detection.
- Preserve Claude generation headroom rules (`thinkingBudget + 4096`, `[8192, 64000]`) and Gemini `thinkingBudget <= 8192` cap.
- Zero disruption to active in-flight streams on `:18990` during hot binary swap.

## Acceptance Criteria (BDD)

- **AC-1 (Passive `<workspace_result>` Serialization & Zero Priming Directives):**
  - Given a multi-turn Gemini or bridged-tool conversation containing historical `functionResponse` parts and active workspace tools,
  - When the request is adapted for upstream streaming,
  - Then historical `functionResponse` parts are serialized using `<workspace_result tool="..." id="...">\n...\n</workspace_result>`, neither the Gemini bridge directive nor the Gemini recency anchor contains the literal priming substring `[tool_result:`, and historical non-empty `role: model` turns are rehydrated with `\n\n⟦CH_E⟧\n` followed by a multi-sentence (~85+ word) glossary essay stub.

- **AC-2 (Dual-Envelope Streaming & Historical Leak Detection):**
  - Given a streaming model response or historical model turn that echoes either a legacy `[tool_result: ...]` block or a `<workspace_result ...>` block after emitting a synthesized tool call (or before text),
  - When processed by the SSE cut engine or content sanitizer,
  - Then the echoed block is stripped cleanly without leaking into downstream assistant prose and immediately triggers `bridged_tool_hallucinated_result_cut` when tool calls were already synthesized.

- **AC-3 (65,536 Output Token Headroom for Large Gemini File Edits):**
  - Given a Gemini zero-quota eligible request with default, low (`4096`), or high (`65536` / `100000`) `maxOutputTokens` and optional excessive `thinkingBudget` (`24576`),
  - When generation headroom is enforced,
  - Then explicit `thinkingBudget` remains capped at `8192` while `maxOutputTokens` is raised to at least `32768` and capped at `65536` so 20K-token file edits never hit `MAX_TOKENS` at `24576`.

- **AC-4 (Read-Only `curl` & Inspection CLI Preservation in `DedupRepeatedFileReads`):**
  - Given a multi-turn trajectory where `read_file` reads a `>= 1KB` file, followed by read-only `fastsh` commands (`curl -s http://127.0.0.1:18990/api/status`, `diff -u a.go b.go`, `stat main.go`, `find . -maxdepth 2`), followed by an identical `read_file` on the same file,
  - When repeated file-read deduplication runs,
  - Then `liveReads` is not wiped by the read-only commands and the duplicate `read_file` response is deduplicated losslessly (while mutating `curl -X POST`, `curl -d`, `curl -o`, or `find ... -delete` commands still invalidate `liveReads`).

## Clarifications

- [x] Clarified: Keep `[tool_result:` detection active in both `findRealToolResultLeakOpen` and `stripEchoedToolResultBlocks` alongside `<workspace_result` so in-flight legacy transcripts with prior turns remain 100% protected.
- [x] Clarified: Bump `ClaudeEngineVersion` to `4.5.9-dual-zero-quota`.
