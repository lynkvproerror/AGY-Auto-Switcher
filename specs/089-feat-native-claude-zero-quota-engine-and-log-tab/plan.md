# Plan: Feat Native Claude Zero Quota Engine And Log Tab

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Pure Go `1.25.7` standard library (`net/http`, `crypto/tls`, `crypto/sha256`, `compress/gzip`, `encoding/json`, `embed`, `sync/atomic`) — zero external dependencies in `booster/go.mod`.
- **Existing Modules / Schemas:**
  - `booster/internal/ccpaproxy/proxy.go` — Per-step OAuth token stamping, split-pool Claude target routing, pre-stream `401`/`403`/`404`/`429`/Error `2008` failover loop, and Co-op stats (`Stats`).
  - `booster/internal/ccpaproxy/context_guard.go` — `marshalNoEscapeHTML`, `CompactEnvelopeForContextOverflow`, `isContextOverflowResponse`.
  - `booster/internal/switcher/engine.go` & `primer.go` — `AttachNewCloudCodeProxyWithRelay`, `DetachCloudCodeProxy`, `IsClaudeRelayActive` integration that already protects `> 0%` Claude accounts and suppresses background Claude prime pings.
  - `booster/internal/server/server.go` & `booster/internal/server/ui/index.html` — Control Center HTTP mux, `writeJSON`, embedded single-page dashboard UI.

## Architecture & Data Model
1. **`internal/ccpaproxy` Native Claude Zero-Quota Engine (`v4.3.0` 1:1 Port):**
   - `claude_tool_bridge.go`: TypeScript v3 tool signature formatter (`FormatToolSignatureV3`), JSON schema index (`BuildToolSchemaIndex`), canonical argument alias & primitive type coercion (`CoerceToolArgs`), loose JSON control-char & trailing-comma repair (`RepairLooseJSON`), balanced JSON object/array scanner (`ScanBalancedJSONValue`), and tool-call parser (`ParseToolCallsFromJSON` with `strictJsonFallback`).
   - `claude_context_opt.go`: `ClaudeContextOptimizer` with bounded LRU sessions (`256`), append-only `CanonicalizeToolsAppendOnly`, volatile-metadata-normalized `StabilizeSystemInstruction` (single & multi-part), and lossless prefix-order `DedupRepeatedFileReads` (`>= 1024B`, SHA-256 slice tracking, path invalidation on write/edit/multi-agent/non-readonly shell or `fastsh` commands).
   - `claude_request_adapter.go`: `IsClaudeModel` / `IsAnthropicClaudeModel`, `/swarm` fork-aware `ComputeConversationBranchSeed`, `EnsureClaudeGenerationHeadroom`, RAM-only `SanitizeClaudeSystemInstruction` (`<RULE>`, `anti-bot`, `# re-patcher-mcp`, `binary-patcher-and-keygen`), `SanitizeClaudeContents` (consecutive `thought: true` merging + signature-only `thoughtSignature` preservation + safety-poison scrubbing + tool-to-text serialization + `turn_commit` stripping), `EnsureClaudePromptCacheHints` (`cacheControl: AUTO` + deterministic 53-bit `sessionId`), and `AdaptCCPARequest` across all 4 modes + `recencyAnchor`.
   - `claude_sse_cutter.go`: `CCPASSECutEngine` streaming state machine with exact `⟦CH_E⟧` + standalone `FUZZY_END_TAG_VARIANTS` detection and prefix holdback, fenced/JSON/XML tool call synthesis, `turn_commit` native cut, synthetic `STOP` event builder, and `AggregateSSETranscriptToJSONResponse` for synchronous `:generateContent` -> `:streamGenerateContent?alt=sse` early-cut upgrades.
   - `claude_h2_pool.go`: `H2WarmPool` managing pre-warmed dedicated single-connection `*http.Transport` / TLS (`NextProtos: ["h2"]` or plain HTTP/1.1/H2 test servers) sessions so each active Claude stream gets exclusive connection ownership; cancelling the per-attempt context / closing `resp.Body` triggers Go stdlib `http2clientStream` `RST_STREAM(http2ErrCodeCancel = 0x8)` immediately and tears down the dedicated connection `15ms` later without disturbing sibling `/swarm` streams, while background replenishment keeps `readyCount == warmPoolSize`.
   - `claude_runtime.go`: `NativeClaudeEngine` orchestrating persistent state (`logs/claude_relay_state.json`), rotating log (`logs/claude_relay.log`), `logs/last_noncut_diag.json`, `logs/last_safety_diag.json`, 2-layer `SAFETY` retry-loop & rapid-burst shield (`0ms`, `0` tokens), per-session safety circuit breakers + pre-commit `text_tool_bridge -> raw_passthrough` fallback, TTFT/idle stall watchdogs, live `inFlightStreams` registry, and recent event ring buffer (`50` events).
   - `proxy.go` integration: When `NativeClaude` is attached & enabled (and no external HTTP Co-op relay overrides it), `ServeHTTP` intercepts Claude `:streamGenerateContent` and `:generateContent` requests inside the existing account-stamping & failover loop: pre-stream HTTP errors (`401`, `403`, `404`, `429`, Error `2008`, `400` context-overflow) return directly into `Proxy`'s multi-account failover loop before any downstream headers commit, while `200` streams run through `NativeClaudeEngine`!
2. **`internal/switcher` & `cmd/as-oauth-booster` Wiring:**
   - `Engine.AttachNewCloudCodeProxyWithRelay` enables `NativeClaudeEngine` rooted at `logsDir` when `upstreamBaseURL == ""` or explicitly configured via `EnableNativeClaudeEngine`, while keeping legacy mock-upstream tests (`AttachNewCloudCodeProxy(mock.URL)`) untouched unless enabled.
   - `Proxy.IsClaudeRelayActive()` returns `true` when either an external Co-op relay is live OR `NativeClaudeEngine` is enabled & active (`toolMode != "raw_passthrough"`), while `ProbeActiveClaudeRelayEndpoint()` returns only external `http(s)://` relay endpoints so `DetachCloudCodeProxy` restores `DefaultUpstreamBaseURL` cleanly when standalone.
3. **`internal/server` REST API & Control Center Log Tab (`ui/index.html`):**
   - Endpoints: `GET /api/claude-relay/state`, `POST /api/claude-relay/config`, `GET /api/claude-relay/diagnostics`, `POST /api/claude-relay/clear-safety`, `POST /api/claude-relay/reset-stats`, plus `claude_relay` summary in `GET /api/status`.
   - Top-level navigation tabs in `ui/index.html`: **🎛️ Bảng Điều Khiển Tài Khoản** and **📡 Nhật Ký & Claude 0% Quota** (with live cut counter badge in header), rendering the 6 KPI cards, live in-flight Claude streams banner, persistent engine configuration panel, Claude stream events log table, switcher transition log view, and daemon/non-cut/safety diagnostics inspector.

## API / Interface Contracts
- `GET /api/claude-relay/state` — Response `200 { ok, version, enabled, endpointMode, config, stats, lifetime, h2Pool, optimizer, inFlightStreams, safetyCircuitCount, safetyCircuits }`
- `POST /api/claude-relay/config` — Request `{ enabled?, toolMode?, minPadChars?, appendixWords?, warmPoolSize?, sanitizeSystemForClaude?, safetyLoopShieldEnabled?, recencyAnchorEnabled?, prefixFreezeEnabled?, rereadDedupEnabled? }` | Response `200 { ok: true, enabled, config }` | Errors `400`
- `GET /api/claude-relay/diagnostics` — Response `200 { ok, recentClaudeLogs, recentDaemonLogs, lastNonCutDiag, lastSafetyDiag, h2Pool, optimizer }`
- `POST /api/claude-relay/clear-safety` — Response `200 { ok: true, safetyCircuitCount: 0 }`
- `POST /api/claude-relay/reset-stats` — Response `200 { ok: true }`

## Commands & Verification Strategy
- **Build / Typecheck:** `cd "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" && go build -o ..\AGY-OAuth-Booster.exe .\cmd\as-oauth-booster`
- **Test:** `cd "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" && go test ./internal/ccpaproxy/... ./internal/server/... ./internal/switcher/... ./cmd/as-oauth-booster/...`
- **Live Multi-Model E2E:** Stop external Node `:18995`, restart standalone `AGY-OAuth-Booster.exe` on `:18990`, dynamically discover all Claude models from `/v1internal:fetchAvailableModels`, execute streaming + tool-bridge + multi-turn `thoughtSignature` + synchronous `:generateContent` checks across every Claude model, and verify `3p-5h` / `3p-weekly` quota delta `== 0.000000`.

## Risks & Mitigations
- **Existing unit test regressions in `internal/switcher` & `internal/ccpaproxy`:** Enable `NativeClaudeEngine` automatically on production `UpstreamBaseURL` (or when `NativeClaude != nil`), keeping mock-server `ccpaproxy.New(Config{UpstreamBaseURL: mock.URL})` tests 100% raw unless `NativeClaude` is configured, and ensure `ProbeActiveClaudeRelayEndpoint()` only returns external HTTP relay URLs for `DetachCloudCodeProxy`.
- **Multi-turn `thoughtSignature` HTTP 400 on Opus/Sonnet Thinking:** Preserve `{thought: true, text: "", thoughtSignature: "..."}` parts verbatim across both `SanitizeClaudeContents` and `AggregateSSETranscriptToJSONResponse`.
- **Parallel `/swarm` H2 stream contention on `RST_STREAM(CANCEL)`:** Pop dedicated single-connection transports from `H2WarmPool` per Claude stream so cancelling and closing one stream's socket after `15ms` never touches concurrent streams.
