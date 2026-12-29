# Plan: Fix Entity404 And Context Overflow Rescue

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go standard library (`bytes`, `compress/gzip`, `context`, `encoding/json`, `io`, `net/http`, `strings`, `time`, `testing`) — zero external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/ccpaproxy/proxy.go` — `Proxy.ServeHTTP`, `isEntityNotFound`, `peekResponseBody`, `RewriteEnvelopeForTarget`, `ExtractEnvelopeModelID`.
  - `booster/internal/ccpaproxy/proxy_test.go` & `coop_relay_test.go` — `TestProxy_GeminiEntity404*`, `TestCoopRelay_*`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Toàn bộ assertion trong `TestProxy_GeminiEntity404`, `TestProxy_GeminiEntity404Boundaries`, `TestProxy_GeminiEntity404Interrupted`, `TestCoopRelay_*`, và `TestSplitPoolRouting_*` phải giữ xanh 100%.
  - Mọi lượt hội thoại được giữ lại nguyên vẹn (`contents[0]` và đuôi hội thoại gần nhất) được bảo toàn ở mức `json.RawMessage` để không thay đổi dù chỉ 1 byte `thoughtSignature` hay thứ tự khóa JSON.
- **Structural / Language Changes:**
  1. **`booster/internal/ccpaproxy/proxy.go` (AC-1):**
     - Nâng cấp `isEntityNotFound(resp *http.Response) bool`: sau khi đọc tối đa `limit+1` bytes qua `peekResponseBody`, chuẩn hóa phần thân (bóc tiền tố dòng `data:` nếu là khung SSE đơn, hoặc giải bọc mảng JSON 1 phần tử `[{...}]`), rồi dùng `json.NewDecoder` với `DisallowUnknownFields()` trên `{Error: {Code, Status, Message}}` — nhờ đó các phản hồi lỗi có `details` (`MODEL_NOT_FOUND`) vẫn đi thẳng sang `model_404` failover, trong khi lỗi thực thể thuần túy dạng JSON / mảng JSON / SSE đều được nhận diện chính xác.
     - Mở rộng điều kiện `entity404` trong `ServeHTTP` cho mọi `reqModelID != ""` trên `/v1internal:streamGenerateContent` và `/v1internal:generateContent` (thay vì chỉ `strings.HasPrefix(..., "gemini-")`).
     - Trong `switcher/engine.go` (`ResolveProjectID`) và `ccpaproxy/proxy.go`: khi `ResolveProjectID` được gọi và chưa có `ProjectID` trong bộ nhớ đệm, tự động gọi nhanh `RefreshQuotas` (`<= 4s`) để nạp `cloudaicompanionProject` thật thay vì trả cứng `"aicode-consumers"`; và trong `ServeHTTP`, nếu gặp `HTTP 403` (`"do not have a valid license"` / `"PERMISSION_DENIED"`, không phải `VALIDATION_REQUIRED`) khi `curTarget.ProjectID == "" || curTarget.ProjectID == "aicode-consumers"`, gọi `p.resolveProject` lấy `ProjectID` thật và phát lại ngay trước khi kết luận `forbidden_403`!
  2. **`booster/internal/ccpaproxy/context_guard.go` + `proxy.go` (AC-2):**
     - Thêm `isContextOverflowResponse(resp *http.Response) bool` nhận diện `HTTP 400` / `413` chứa thông báo vượt trần token đầu vào (`"input token count exceeds"`, `"maximum number of tokens"`, `"prompt is too long"`, `"context_length_exceeded"`, `"too many tokens"`).
     - Thêm `CompactEnvelopeForContextOverflow(rawBody []byte, isGzip bool, targetMaxBytes int, aggressive bool) ([]byte, bool, bool)`:
       - Giữ nguyên toàn bộ trường cấp cao nhất và `request` ngoài `contents` bằng `map[string]json.RawMessage`.
       - Gom nhóm nguyên tử `contents[]` (`[]json.RawMessage`) sao cho lượt `model` có `functionCall` luôn gắn chặt với các lượt `user` chứa `functionResponse` kế tiếp.
       - Giữ nguyên byte-for-byte `json.RawMessage` của nhóm `0` và nhóm các lượt đuôi gần nhất; thu gọn chuỗi `functionResponse` / `text` quá khổ ở nhóm giữa và gộp các nhóm giữa cũ nhất cho tới khi kích thước JSON `<= targetMaxBytes`, bảo đảm luân phiên vai trò `user <-> model` hợp lệ.
     - Tích hợp vào `ServeHTTP`: khi gặp `isContextOverflowResponse(upResp)` trước khi gửi header về IDE, tự động thu gọn tối đa 2 cấp (`42%` rồi `20%` dung lượng hiện tại) và phát lại ngay trên cùng bước.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:** Cứu sống 100% lỗi `404` thực thể trên `MODEL_PLACEHOLDER_*` / mảng JSON / SSE / dự án cũ và 100% lỗi `400` vượt `1.048.576` token (kể cả `/compact`).
- **Rollback Plan:** Khôi phục `proxy.go` qua Git và xóa `context_guard.go`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -o "../AGY-OAuth-Booster.exe" ./cmd/as-oauth-booster`
- **Test:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 -run "TestEntity404_|TestContextOverflow_|TestProxy_GeminiEntity404|TestCoopRelay_" ./internal/ccpaproxy`
- **Lint:** `go vet -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" ./internal/ccpaproxy`

## Risks & Mitigations
- **Risk:** Lỗi `404` có `details: [{"reason": "MODEL_NOT_FOUND"}]` bị nhầm là lỗi thực thể tạm thời.
  - **Mitigation:** Giữ nguyên `dec.DisallowUnknownFields()` trên cấu trúc `Error` sau khi bóc lớp vỏ SSE `data:` hoặc mảng `[{...}]`, nên bất kỳ trường `details` nào cũng đi đúng sang nhánh xoay vòng `model_404`.
