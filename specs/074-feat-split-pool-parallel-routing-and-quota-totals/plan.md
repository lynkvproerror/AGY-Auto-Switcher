# Plan: Split-Pool Parallel Routing and Aggregate Quota Totals

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Go 1.24+ standard library; Control Center HTML/JS nhúng — 0 thư viện mới.
- **Existing Modules / Helpers:**
  - `ccpaproxy/proxy.go`: `TargetAccount`, `SetTarget` / `CurrentTarget` (atomic.Pointer), `prepareFreshTarget`, vòng `ServeHTTP` với `validateGenerationTarget` / `failoverAccount`, `ExtractEnvelopeModelID`, `UpdateTargetCreditsPolicyIfEmail`, `Stats`.
  - `switcher/engine.go`: `AttachNewCloudCodeProxy`, `handleProxyStepFailover` (khối ghi nhận lỗi quota 401/403/404/429), `validateProxyTargetBeforeGeneration`, `inferPoolFromRequestModel`, `selectAndPrepareCandidate`, `buildProxyTarget`, `logTimeline`, `appendEvent`, `EngineStatus`.
  - `switcher/config.go` + `sorter.go`: `normalizePoolMode`, `ResolveEffectivePool`, `IsFreeWeeklyOnlyGemini`, `Candidate`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Khi `SplitPoolRouting` không bật (mọi chế độ khác `split`), `ServeHTTP` hoạt động byte-for-byte như cũ (1 khe).
  - Khe Claude không bao giờ áp dụng cho request không phải sinh nội dung.
  - Xoay khe Claude không chạm `proxyActiveEmail` / `pinnedEmail` / `pendingWinCredCommit` / UI-sync / rebind.
- **Structural Changes:**
  1. `ccpaproxy/proxy.go`: thêm `PoolClaude`, Config `SplitPoolRouting func() bool`, `ClassifyRequestPool func(string) string`, `FailoverPoolAccount`, `ValidatePoolTarget`; trường `claudeTarget atomic.Pointer[TargetAccount]`; `SetPoolTarget` / `CurrentPoolTarget`; `Stats.ClaudeTargetEmail`. `ServeHTTP` chọn khe theo model request, dùng các closure `getTarget/setTarget/validate/failover` theo khe; `prepareFreshTarget` nhận setter + failover theo khe; `UpdateTargetCreditsPolicyIfEmail` cập nhật cả 2 khe.
  2. `switcher/config.go` / `sorter.go`: `PoolModeSplit = "split"`; `normalizePoolMode` nhận `split`; `ResolveEffectivePool(split) = gemini`.
  3. `switcher/engine.go`: tách `recordProxyStepFailure`; thêm `handleProxyPoolFailover` và `validateProxyPoolTarget` (thêm kiểm tra ngưỡng Claude + FREE không có Claude); nối 4 callback mới vào `AttachNewCloudCodeProxy`; `EngineStatus.PoolTotals`.
  4. `switcher/pool_totals.go` (mới): `PoolWindowTotals`, `PoolTotals`, `ComputePoolTotals([]Candidate)`.
  5. `index.html`: option `split`, `#poolTotalsBar`, `#splitClaudeTargetLabel`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:** Trước: 1 khe dùng chung, chạy song song Gemini + Claude gây ping-pong. Sau: chế độ split — 2 khe độc lập, 0 lần khe chính đổi vì request Claude.
- **Rollback Plan:** Chọn lại chế độ khác `split` trên UI (tắt tức thì), hoặc `git revert` commit SDD 074 và `/api/daemon/restart`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`
- **Test:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./...`
- **Lint:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`

## Risks & Mitigations
- **Khe Claude kẹt khi mọi ứng viên Claude dưới ngưỡng:** `FailoverPoolAccount` trả `false` → proxy vẫn gửi bằng khe hiện tại (giống hành vi cũ), không chặn request.
- **Ghi đè quota sai khi từ chối do ngưỡng:** lý do `split_*` không đi qua `recordProxyStepFailure`.
- **Token khe Claude hết hạn:** `prepareFreshTarget` theo khe tự refresh và ghi lại đúng khe.
