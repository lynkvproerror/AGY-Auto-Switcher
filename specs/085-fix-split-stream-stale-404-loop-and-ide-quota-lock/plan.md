# Plan: Fix Split Stream Stale 404 Loop And Ide Quota Lock

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.24 standard library (`net/http`, `encoding/json`, `sync`, `time`, `math`, `strings`).
- **Existing Modules / Schemas:**
  - `booster/internal/switcher/quota.go` (`QuotaStore`, `HydrateFromDisk`, `Set`, `RecordUnsupportedModel`, `UpdateFromLiveSummary`, `SaveToDisk`).
  - `booster/internal/switcher/sorter.go` (`AccountQuota`, `CanonicalModelAliases`, `ModelsEquivalent`, `SupportsRequiredModels`, `CanonicalTierGroup`, `isBlockedOnProTrial`).
  - `booster/internal/switcher/engine.go` (`rankCandidatesWithConfig`, `selectAndPrepareCandidate`, `validateProxyTargetBeforeGeneration`, `handleProxyStepFailover`, `WatchLoop`).
  - `booster/internal/switcher/split_pool.go` (`handleProxyPoolFailover`, `validateProxyPoolTarget`, `claudeSlotCandidateInvalidReason`).
  - `booster/internal/guiwatch/continuity.go` (`rescueRecentPostSwitchErrors`).
  - `booster/internal/server/server.go` (`buildUISyncSnapshot`, `/api/ui-sync/status`, `/api/ui-sync/wait`).
- **Shared Utilities:** `ModelsEquivalent`, `CanonicalModelAliases`, `inferPoolFromRequestModel`, `IsFreeWeeklyOnlyGemini`, `splitFailoverReasonAndModel`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Tài khoản thật sự vừa trả về HTTP 404 model trong vòng TTL (`6h`) vẫn được ghi nhận trong `UnsupportedModels` và xếp sau tài khoản tương thích (`TestEngine_ModelCohortCompatibility_PrioritizesSupportedAccountOn404` & `TestHotSwapContinuity_DelayedPostSwitch404Watchdog`).
  - Gói `PRO_TRIAL` vẫn chặn cứng các model Carbon/Neon/Claude qua `isBlockedOnProTrial`.
  - Khi người dùng chỉ chạy Claude trong chế độ `split`, tài khoản chọn tay không bị tự ý giật khỏi phiên (`SplitPrimaryTriggerAllowed`).
- **Structural / Language Changes:**
  - Bổ sung `UnsupportedModelAt map[string]time.Time` (`unsupported_model_at,omitempty`) + `UnsupportedModelTTL = 6 * time.Hour` + `ClearUnsupportedModel` và hàm dọn mục mâu thuẫn/hết hạn trong `sorter.go` & `quota.go`.
  - Trong `continuity.go`, chỉ gọi `OnModelIncompatible(targetEmail, ...)` khi `detail.CreatedAt.IsZero() || !detail.CreatedAt.Before(switchStartedAt)`; nếu lỗi thuộc tài khoản trước (`detail.CreatedAt.Before(switchStartedAt)`) và `catalog` của tài khoản mới hỗ trợ `detail.FailedModel`, giữ nguyên model gốc khi resume.
  - Trong `engine.go` & `split_pool.go`: chặn `recordProxyStepFailure` cho mọi lý do `pre_gen_*` / `split_*` / `*_threshold`; lọc `reqModels` theo pool đích trong `split`; chỉ trả `pre_gen_model_404` khi có ít nhất 1 tài khoản dự phòng khác tương thích và còn quota `> 0`; không chọn tài khoản đã xác thực `0%` trong `selectAndPrepareCandidate` khi failover bước sinh; tự mở khóa tài khoản chính `0%` Gemini khi đang nhàn rỗi và IDE chọn model Gemini.
  - Bổ sung `Engine.EffectiveUISyncQuotaSnapshot(primaryEmail string)` trong `split_pool.go` và nhúng chung vào cả `/api/ui-sync/status` lẫn `/api/ui-sync/wait` trong `server.go`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:** Từ >90 lần `PROXY_FAILOVER (pre_gen_model_404)` mỗi 15 phút và tự xóa quota 98% về 0% xuống **0 vòng lặp giả**, **0 lần ghi đè 0% sai**, và cập nhật `quota_fresh` tức thì (<50ms) qua `/api/ui-sync/wait`.
- **Rollback Plan:** `git checkout -- booster/internal/switcher booster/internal/guiwatch booster/internal/server` và biên dịch lại binary `AGY-OAuth-Booster.exe`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go build ./cmd/as-oauth-booster`
- **Test:** `go test ./internal/switcher ./internal/guiwatch ./internal/uisync ./internal/server`
- **Lint:** `go vet ./internal/switcher ./internal/guiwatch ./internal/uisync ./internal/server`

## Risks & Mitigations
- **Rủi ro làm vỡ bài kiểm thử `RecordUnsupportedModel` không có `SupportedModels`:** Chỉ tự gỡ mục legacy chưa có `UnsupportedModelAt` khi `SupportedModels` khác rỗng và chứa tường minh model đó trên tài khoản không phải `PRO_TRIAL`; mọi lệnh gọi `RecordUnsupportedModel` mới đều gắn `UnsupportedModelAt = now` nên tồn tại đủ 6h trừ khi được `ClearUnsupportedModel`.
- **Rủi ro `/api/ui-sync/wait` mất trường JSON cũ của `SyncEvent`:** Giữ nguyên 100% các khóa `seq`, `email`, `display_name`, `avatar_url`, `proxy_override`, `observer_ver`, `updated_at` và chỉ bổ sung các khóa quota (`quota_fresh`, `gemini_min_fraction`, `gemini_reset_time`, `has_claude_quota`, `claude_min_fraction`, `claude_reset_time`).
