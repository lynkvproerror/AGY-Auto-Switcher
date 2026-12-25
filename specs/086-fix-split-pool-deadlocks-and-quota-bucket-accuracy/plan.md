# Plan: Fix Split Pool Deadlocks And Quota Bucket Accuracy

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.24 standard library + Node.js `vm`/`assert` harness for main-world JS observer unit tests.
- **Existing Modules / Schemas:**
  - `booster/internal/idlegate/ls_rpc.go` (`UserQuotaCreditsSummary`, `QueryUserStatusSummaryRPC`, `ClassifyModelPool`, `ClassifyQuotaResetWindow`).
  - `booster/internal/switcher/sorter.go` (`wireSlugToPlaceholder`, `CanonicalModelAliases`, `Candidate`, `BuildAccountViewsForPool`).
  - `booster/internal/switcher/split_pool.go` (`SplitPrimaryTriggerAllowed`, `validateProxyPoolTarget`, `handleProxyPoolFailover`, `pickBestValidSplitClaudeTarget`, `EvacuateSplitClaudeSlotIfInvalid`).
  - `booster/internal/switcher/engine.go` (`WatchLoop`, `inferPoolFromRequestModel`, `triggerFastActiveQuotaRefreshWithMode`).
  - `booster/internal/switcher/quota.go` (`UpdateFromLiveSummaryWithFallbackTier`, `HydrateFromDisk`, `FetchAccountQuotaNoSave`).
  - `booster/internal/switcher/pool_totals.go` (`ComputePoolTotals`).
  - `booster/internal/uisync/observer.go` (`ObserverVersion`, `RenderMainWorldObserverJSWithBase`, `renderPreloadObserverSnippet`).
- **Shared Utilities:** `ParseResetTimestamp`, `IsFreeWeeklyOnlyGemini`, `CanonicalTierGroup`, `ModelsEquivalent`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - `SplitPrimaryTriggerAllowed` giữ nguyên chữ ký và hành vi cho bài test hiện hữu; khi toàn kho đều `0%` Gemini và người dùng đang chạy Claude, không tự ý xoay vòng vô ích tài khoản chính.
  - Các bài test `ComputePoolTotals` khởi tạo trực tiếp `[]Candidate` vẫn tính tổng bình thường (chỉ gắn cờ `UnhydratedPlaceholder: true` cho tài khoản trong `BuildAccountViewsForPool` khi `!hasQ`).
- **Structural / Language Changes:**
  - **T1:** Thêm `ModelAliases` / `ModelPools` / `LiveObservations` trên `UserQuotaCreditsSummary` (`ls_rpc.go`); thêm registry học động `RegisterDynamicModelMetadata` + `LookupDynamicModelPool` (`sorter.go`); mở rộng `inferPoolFromRequestModel` (`haiku`, `o1-`, `o3-`, `o4-`, `3p`, `anthropic`, `openai` + dynamic pool); bổ sung `SplitPrimaryZeroLockoutTriggerAllowed`, fallback vùng vét `> 0%` cho nhánh Claude (`claudeSlotFallbackInvalidReason`, `hasClaudeCandidateAboveThreshold`), đánh thức `notifyUISync` khi nhánh Claude đổi slot, và flush đĩa tức thời khi nhánh Claude `<= 20%`.
  - **T2:** Đối chiếu trực tiếp mốc `resetTime` của `LiveObservations` với `cur.WeeklyReset`/`cur.FiveHourReset` và `cur.ClaudeWeeklyReset`/`cur.ClaudeFiveHourReset` trong `UpdateFromLiveSummaryWithFallbackTier`; giữ giá trị bình `prev` khi `retrieveUserQuotaSummary` khuyết 1 bình trên tài khoản trả phí; phục hồi bình đã qua giờ Reset trong `HydrateFromDisk`; gắn `UnhydratedPlaceholder` và bỏ qua trong `ComputePoolTotals`.
  - **T3:** Nâng `ObserverVersion = 13`, thêm `__agyPreloadHandlesQuota`, tách cập nhật `applyLiveQuota(d)` độc lập khỏi `hk.proxySeq` trong `syncProxyState()`, tự đồng bộ `syncProxyState()` ngay khi hot-upgrade / `fire()` / `GetUserStatus`, và bỏ điều kiện tự khóa `effEm === qs.email.toLowerCase()` trong `patchStatusObj`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:** 0 trường hợp khóa ô chat khi nghỉ >10 phút trên acc `0%` Gemini, 100% tận dụng vùng vét `0% < Claude <= ngưỡng`, 0% sai lệch kéo tụt bình 5h trong `5h15p` cuối tuần, và hot-upgrade live sang Observer v13 trong `< 1s` không cần restart IDE.
- **Rollback Plan:** `git checkout -- booster/internal/idlegate booster/internal/switcher booster/internal/uisync` và biên dịch lại `AGY-OAuth-Booster.exe`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./cmd/as-oauth-booster`
- **Test:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/idlegate ./internal/switcher ./internal/uisync ./internal/server`
- **Lint:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`

## Risks & Mitigations
- **Rủi ro đối chiếu lệch vài giây giữa `resetTime` của `GetUserStatus` và Cloud Code:** Dùng ngưỡng sai số `<= 15 * time.Minute` (nhỏ hơn nhiều so với khoảng cách 5h vs 7d hoặc giữa 2 chu kỳ, nhưng dư sức hấp thụ độ lệch làm tròn giây của Google).
- **Rủi ro `HydrateFromDisk` phục hồi `1.0` trên tài khoản `FREE` hết cả bình Tuần:** Chỉ phục hồi bình nào có chuỗi `reset` **khác rỗng** trên đĩa và thời điểm `reset` đó đã thực sự đi qua (`!t.After(nowUTC)`), đồng thời `RefreshExpiredResetBuckets` sẽ xác thực lại từ Cloud Code ngay ở tick đầu tiên.
