# Plan: Feat Bypassquota Coop Chain Unified And Split

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.25 standard library (`net/http`, `sync/atomic`, `encoding/json`, `compress/gzip`, `net/http/httptest`). Không thêm bất kỳ thư viện ngoài nào.
- **Existing Modules / Schemas:**
  - `booster/internal/ccpaproxy/proxy.go` (`Proxy`, `Config`, `Stats`, `TargetAccount`, `ExtractEnvelopeModelID`, `RewriteEnvelopeForTarget`).
  - `booster/internal/switcher/primer.go` (`runBackgroundAutoPrime`, `PrimeOptions`, `PrimeUntouchedTimers`, `PrimePoolTimers`).
  - `booster/internal/switcher/concurrency_cadence.go` (`ResolveRuntimeEffectivePool`, `isPoolAtOrBelowBurstThreshold`).
  - `booster/internal/switcher/split_pool.go` (`ProactiveRotateSplitClaudeSlotIfNeeded`, `EvacuateSplitClaudeSlotIfInvalid`, `validateProxyPoolTarget`).
  - `booster/internal/switcher/engine.go` (`NewCloudCodeProxy`, `WatchLoop`, `validateProxyTargetBeforeGeneration`, `DetachCloudCodeProxy`, `inferPoolFromRequestModel`).
- **Shared Utilities:** `CanonicalModelAliases`, `ResolveEffectivePool`, `ComputePoolWindowThresholds`.

## Architecture & Data Model
- **1. CCPA Proxy Co-op Relay Discovery & Chaining (`booster/internal/ccpaproxy/proxy.go`):**
  - Mở rộng `ccpaproxy.Config` với `ClaudeRelayURLs []string` và `DisableDefaultClaudeRelay bool`. Khi chạy production (`UpstreamBaseURL == ""` hoặc `DefaultUpstreamBaseURL`) và không tắt cờ này, tự nạp danh sách ứng viên từ `CLAUDE_RELAY_URL` / `CLAUDE_RELAY_PORT` hoặc mặc định `["http://127.0.0.1:18995", "http://127.0.0.1:18991"]`. Khi unit test truyền mock `UpstreamBaseURL` khác mặc định mà không khai báo `ClaudeRelayURLs`, danh sách ứng viên để rỗng để đảm bảo tính cô lập 100%.
  - Hàm `probeClaudeRelay()` kiểm tra nhanh `/healthz` (timeout 200ms, cache TTL 2s, xác thực JSON `{"ok":true, "mountPrefix":"..."}`) để nhận diện đúng `BypassQuota Relay` và lưu cache trạng thái `ActiveClaudeRelayEndpoint()` / `IsClaudeRelayActive()`.
  - Nâng `IdleConnTimeout` của transport mặc định lên `330 * time.Second` (nhỏ hơn `360s` `serverKeepAliveTimeoutMs` của `BypassQuota v4.2`) để giữ ấm kết nối loopback qua các quãng nghỉ suy nghĩ dài.
  - Hàm `IsAnthropicClaudeModel(modelID string) bool`: nhận diện chính xác họ Anthropic Claude (`claude`, `sonnet`, `opus`, `haiku`, `anthropic`) — tách biệt khỏi `gpt/o1/o3/o4` vì `BypassQuota` chỉ cắt SSE cho Anthropic Claude.
  - Trong `Proxy.ServeHTTP`: với yêu cầu `:streamGenerateContent` có `IsAnthropicClaudeModel(reqModelID)` và Relay đang sống, gửi request đã đóng dấu `Authorization`, `project` và gắn header Co-op (`X-Agy-Target-Email`, `X-Agy-Primary-Email`, `X-Agy-Offloaded: 0|1`, `X-Agy-Coop-Source: agy-auto-switcher`) sang Relay. Nếu kết nối TCP tới Relay thất bại trước khi nhận header phản hồi, xóa cache Relay tức thì và fallback trong suốt ngay trên cùng lượt gọi đó về `p.upstreamBase` (`https://daily-cloudcode-pa.googleapis.com`).
  - Khi đọc luồng SSE trả về mà gặp lỗi đứt kết nối bất thường giữa chừng (`rErr != nil && rErr != io.EOF && r.Context().Err() == nil`), kích hoạt `panic(http.ErrAbortHandler)` chuẩn `net/http` để hủy framing chunked downstream thay vì gửi `0\r\n\r\n` giả tạo, giúp Antigravity IDE tự retry đúng thiết kế của `BypassQuota`.
- **2. Mở rộng Telemetry Co-op v4.2 trên `ccpaproxy.Stats`:**
  - Bổ sung các trường JSON khớp 100% với `probeBoosterCoopCapability` của `BypassQuota`:
    - `claude_relay_chain_active` (`bool`)
    - `claude_relay_endpoint` (`string,omitempty`)
    - `claude_relay_chained_steps` (`uint64`)
    - `claude_3p_target_email` (`string,omitempty` — phản ánh `ClaudeTargetEmail` khi có nhánh tách riêng, hoặc `TargetEmail` khi gộp chung)
    - `claude_3p_offloaded_steps` (`uint64` — tăng khi bước Claude được phục vụ bởi tài khoản nhánh khác tài khoản chính IDE).
- **3. Relay-Aware Auto-Prime & Dual-Mode (`auto` + `split`) Quota Harmony (`primer.go`, `concurrency_cadence.go`, `split_pool.go`, `engine.go`):**
  - `Engine.IsClaudeRelayActive() bool` & `Engine.ActiveClaudeRelayEndpoint() string` truy vấn trực tiếp từ `cloudCodeProxy`.
  - Trong `runBackgroundAutoPrime`: khi `!manual && e.IsClaudeRelayActive()`, bỏ qua `needClWk` (Pass 1) và `warmClaude` (Pass 2) để giữ nguyên `100.0%` quota Claude không bị đục thủng bởi request trực tiếp ngoài Relay; giữ nguyên 100% mồi Gemini và giữ nguyên mồi Claude khi `manual == true` hoặc khi Relay tắt.
  - Ở chế độ **Gộp chung (`auto`)** khi `e.IsClaudeRelayActive()`:
    - `ResolveRuntimeEffectivePool`: nếu cả Gemini và Claude cùng hoạt động (`gemRecent && claudeRecent`), đánh giá ngưỡng thoát theo `PoolModeGemini` (thay vì `PoolModeBoth`) miễn là tài khoản chính vẫn còn quota Claude dương (`> 0%`), tránh ép HotSwap IDE chỉ vì Claude đang ở mức thấp nhưng bất tử (`0.00%` drop). Khi thực sự cần xoay vòng tài khoản chính và có `claudeRecent`, vẫn ưu tiên chọn ứng viên có cả Claude `> 0%`.
    - Khi chỉ có Claude hoạt động (`claudeRecent && !gemRecent`, hoặc `effectivePool == PoolModeClaude`), không kích hoạt tự đổi tài khoản chính theo ngưỡng cảnh báo `%` nếu tài khoản hiện tại vẫn còn quota Claude dương (`ClaudeWeeklyFraction > 0 && ClaudeFiveHourFraction > 0`); chỉ đổi ngay khi Claude chạm `<= 0%` hoặc `quotaStalled`.
  - Ở chế độ **Tách riêng (`split`)** và cổng kiểm tra trước bước sinh (`validateProxyTargetBeforeGeneration` / `validateProxyPoolTarget` / `ProactiveRotateSplitClaudeSlotIfNeeded` / `EvacuateSplitClaudeSlotIfInvalid`):
    - Khi `e.IsClaudeRelayActive()`, một tài khoản có `HasClaudeQuota && ClaudeWeeklyFraction > 0 && ClaudeFiveHourFraction > 0` không bị từ chối bởi `pre_gen_claude_burst_threshold` hoặc bị đẩy khỏi slot Claude bởi `split_claude_below_threshold` cho các bước mô hình Anthropic Claude; chỉ xoay vòng khi thực sự chạm `<= 0%`, lỗi `429/403/401`, bị tắt (`off`) hoặc gói bị bỏ chọn.
- **4. Zero-Gap Detach Handoff (`engine.go`):**
  - Trong `DetachCloudCodeProxy(ctx)`: nếu `relayEndpoint := e.ActiveClaudeRelayEndpoint()` khác rỗng, gọi `bindFn(cCtx, relayEndpoint)` để trao quyền trực tiếp sang `http://127.0.0.1:<port>/cloudcode-pa` trong `0ms`; chỉ khi Relay không chạy mới trả về `ccpaproxy.DefaultUpstreamBaseURL`.

## API / Interface Contracts
- `GET /api/status` -> `.switcher.proxy_stats`:
  - Luôn xuất `"claude_relay_chain_active": bool`, `"claude_relay_chained_steps": number`, `"claude_3p_offloaded_steps": number`, cùng `"claude_3p_target_email"` và `"claude_relay_endpoint"` khi có giá trị, giúp `BypassQuota` nhận diện `coopMode: "booster_chained"` tức thì.
- Co-op Request Headers (`Booster :18990 -> Relay :18995/:18991`):
  - `X-Agy-Target-Email: <served_email>`, `X-Agy-Primary-Email: <primary_email>`, `X-Agy-Offloaded: "1"|"0"`, `X-Agy-Coop-Source: "agy-auto-switcher"`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./cmd/as-oauth-booster`
- **Test:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/ccpaproxy ./internal/switcher ./internal/server ./internal/idlegate ./internal/uisync`
- **Lint:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`

## Risks & Mitigations
- **Rủi ro va chạm cổng thật `:18995` khi chạy `go test`:** Chỉ kích hoạt danh sách cổng mặc định `18995/18991` khi `UpstreamBaseURL` là mặc định production (`""` hoặc `DefaultUpstreamBaseURL`) hoặc khi test truyền tường minh `ClaudeRelayURLs`.
- **Rủi ro OpenAI GPT dùng chung bình `Claude·GPT` nhưng không được `BypassQuota` cắt SSE:** Tách rõ `IsAnthropicClaudeModel(modelID)` (chỉ `claude/sonnet/opus/haiku/anthropic`) khi quyết định chuyển tiếp sang Relay và khi miễn trừ ngưỡng burst pre-gen, để các model `gpt/o1/o3/o4` vẫn đi thẳng và tuân thủ ngưỡng cảnh báo bình thường.
