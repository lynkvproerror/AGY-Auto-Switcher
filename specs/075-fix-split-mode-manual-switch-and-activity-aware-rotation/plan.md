# Plan: Split-Mode Manual Switch and Activity-Aware Rotation

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Go 1.24+ standard library (`sync/atomic`, `time`); Control Center HTML/JS — 0 thư viện mới.
- **Existing Modules / Helpers:**
  - `switcher/engine.go`: `SwitchManualWithOptions`, `selectAndPrepareCandidate`, `rankCandidatesWithConfig`, `handleProxyGenerationStep(email, modelID, phase)`, vòng giám sát `Run` (`EvaluateAutoSwitchTriggerWithContext`, `FindProactiveLastMileRescueCandidate`, `PromoteToUltraIfPreferred`), `Status()` / `BuildAccountViewsForPool`.
  - `switcher/split_pool.go`: `splitClaudeConfig`, `claudeSlotRejectReason`, `inferPoolFromRequestModel`.
  - `ccpaproxy`: `SetPoolTarget(PoolClaude, TargetAccount{})` để xóa khe Claude.
  - `index.html`: `describeLowQuotaWindowBadge(acc, effPool, ...)`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Mọi chế độ khác `split`: không thay đổi hành vi (trigger, smart pick, bảng, `effective_pool`).
  - Failover từng bước của proxy cho request Gemini/Claude giữ nguyên.
- **Structural Changes:**
  1. `split_pool.go`: thêm `poolActivityWindow = 10m`; `Engine.recordPoolActivity(modelID)`, `RecentPoolActivity(window) (gemini, claude bool)`, `splitActivityPool(activeModelPool)`, hàm thuần `SplitPrimaryTriggerAllowed(mode, geminiRecent, quotaStalled)`, `resetSplitClaudeSlot()`, `splitViewsMerged(...)`.
  2. `engine.go`: trường atomic `geminiStepNano` / `claudeStepNano`; `handleProxyGenerationStep` ghi nhận hoạt động ở pha `start`; `SwitchManualWithOptions` (target rỗng) dùng cấu hình theo nhánh hoạt động khi split và xóa khe Claude sau khi chuyển tay thành công; vòng `Run` chặn trigger Gemini của khe chính (và các nâng cấp chủ động Ultra / Last-Mile) khi `!SplitPrimaryTriggerAllowed`; `Status()` dùng bảng hợp nhất 2 nhánh và `EffectivePool = "split"`.
  3. `index.html`: `describeLowQuotaWindowBadge` hỗ trợ `effPool === 'split'`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:** Trước: chế độ split + Gemini cạn → trigger lặp mỗi 1.5s, "Đổi ngay" lỗi, bảng toàn cảnh báo Gemini, chuyển tay không áp cho Claude. Sau: 0 trigger Gemini khi không dùng Gemini, "Đổi ngay" chọn theo Claude, bảng đánh giá cả hai nhánh, chuyển tay áp cho cả 2 khe.
- **Rollback Plan:** `git revert` commit SDD 075 + `/api/daemon/restart`, hoặc chọn chế độ khác `split`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`
- **Test:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./...`
- **Lint:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`

## Risks & Mitigations
- **Gemini đột ngột được dùng lại trên tài khoản cạn Gemini:** pre-gen `pre_gen_gemini_zero` vẫn failover khe chính ngay ở request đầu, đồng thời ghi nhận hoạt động Gemini để mở lại trigger.
- **Bảng hợp nhất làm sai thứ tự xếp hạng:** thứ tự lấy theo nhánh hoạt động; chỉ cờ `eligible` được hợp nhất (OR).
