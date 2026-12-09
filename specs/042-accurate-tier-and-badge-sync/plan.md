# Plan: Accurate Tier And Badge Sync

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go standard library (`net/http`, `encoding/json`, `sync`, `strings`, `testing`, `net/http/httptest`) và Vanilla JS SPA nhúng sẵn trong `booster/internal/server/ui/index.html` — không thêm bất kỳ dependency ngoài nào.
- **Existing Modules / Schemas:**
  - `booster/internal/switcher/quota.go`: Tái sử dụng `QuotaStore.postCloudCode`, `normalizeTierName`, `extractGoogleValidationURL`, `QuotaStore.SaveToDisk`, `QuotaStore.HydrateFromDisk`.
  - `booster/internal/switcher/engine.go`: Tái sử dụng `Engine.RefreshQuotas`, `Engine.executeParallelRefreshBatch`, `Engine.syncAccountTierToStore`.
  - `booster/internal/vault/health.go`: Tái sử dụng `HealthMonitor.RecordOutcome` và bổ sung `HealthMonitor.Remove(email)`.
  - `booster/internal/server/server.go` & `ui/index.html`: Tái sử dụng `/api/switcher/refresh-quota`, `/api/accounts/delete`, và hàm render bảng `refreshStatus()`.
- **Shared Utilities:** `vault.MultiStore.ListAccountCredentials()`, `vault.StoredCredential`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Toàn bộ chữ ký hàm công khai hiện có (`FetchAccountQuota`, `FetchAccountQuotaNoSave`, `RefreshQuotas`, `BuildAccountViewsForPool`, `RankCandidatesForPoolAndModels`) giữ nguyên tương thích 100%.
  - Tài khoản `PRO` / `ULTRA` đang hoạt động bình thường hoặc dính `403 VerifyRequired` nhưng vẫn còn gói trả phí thật tiếp tục giữ nguyên nhãn `PRO` / `ULTRA` và link `validation_url`.
  - Chế độ quét nhóm Family qua Chrome CDP mặc định TẮT hoàn toàn khi bấm `🔄 Cập nhật toàn bộ` (`sync_family` mặc định `false`) để Chrome không bao giờ hiện thanh cảnh báo tự động hóa.
- **Structural / Language Changes:**
  1. `quota.go`:
     - Không nạp mồi `cred.Tier` trước khi phân tích phản hồi `HTTP 200` của `/v1internal:loadCodeAssist`. Khi `caStatus == 200`, phân giải `liveTier` thuần túy từ `PaidTier` -> `IneligibleTiers` (ưu tiên gói trả phí bị chặn `VALIDATION_REQUIRED`, fallback về `free-tier`) -> `CurrentTier` -> `"FREE"`. Chỉ fallback về `cred.Tier` / `"PRO"` khi `loadCodeAssist` không trả `HTTP 200`.
     - Khi `retrieveUserQuotaSummary` trả `HTTP 403` và `tier == "PRO"`, gọi nhẹ `/v1internal:fetchAvailableModels` thông qua helper `classifyProVsTrialFromModels`: nếu danh mục mô hình có mô hình cơ bản hoặc đánh dấu `*-disabled` / `disabled: true` cho toàn bộ nhóm `carbon`/`neon`/`claude` mà không có mô hình trả phí nào mở thì hạ chính xác xuống `"PRO_TRIAL"`.
     - Trong `FetchAccountQuota`, gọi `qs.SaveToDisk()` cả khi `out.IsForbidden == true` để làm mới lẻ lưu ngay nhãn gói và `validation_url` mới xuống đĩa.
     - Bổ sung `QuotaStore.Delete(email)` và `QuotaStore.PruneCredentials(creds)` để loại bỏ bản ghi hạn mức không còn nằm trong `MultiStore`.
  2. `engine.go` & `scanner.go` & `health.go`:
     - Trong `RefreshQuotas` (đơn lẻ) và `executeParallelRefreshBatch` (toàn kho): khi `q.IsForbidden` là `true`, truyền `nil` vào `HealthMonitor.RecordOutcome` để khóa OAuth hợp lệ được ghi nhận `healthy`/`refreshed` thay vì `network_error`; đồng thời luôn poll nhanh tài khoản đang active định kỳ kể cả khi tạm tắt `AutoSwitchEnabled`.
     - Bổ sung `Engine.RemoveAccountQuota(email)` và gọi `Quotas.PruneCredentials(creds)` khi khởi động `Engine.Run` cũng như cuối mỗi đợt `executeParallelRefreshBatch`; xóa ngay bản ghi tạm khỏi `QuotaStore` khi `VerifyAndHydrateImportedAccount` hoặc `browserscan.Scanner` bỏ qua ứng viên `FREE`/`403`.
     - Bổ sung `HealthMonitor.Remove(email)` khi xóa tài khoản.
  3. `server.go` & `ui/index.html`:
     - Trong `POST /api/switcher/refresh-quota` (khi `email != ""`): nếu tài khoản trả về trạng thái `IsForbidden` (`VerifyRequired` hoặc `Forbidden`), vẫn trả `HTTP 200` kèm `tier`, `quota_status`, `is_forbidden`, `validation_url` thay vì `HTTP 400`.
     - Trong `POST /api/accounts/delete`: gọi `switcherEngine.RemoveAccountQuota` và `healthMonitor.Remove`.
     - Trong `ui/index.html`: bổ sung nhánh `isForbiddenOrTos` (`🚫 Bị chặn (403)`, khóa nút `⚡ Chuyển`, ẩn burn-rate giả) và hiển thị kèm huy hiệu cảnh báo + nút thao tác (`🔑 Re-OAuth` / `🔐 Mở Verify`) ngay cả khi `a.is_active == true`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - Hiện tại: tài khoản mất gói dùng thử báo sai `PRO`, 15 tài khoản `VerifyRequired` bị gán `network_error` mỗi 180s, `quota_log` phình 53 bản ghi cho 39 tài khoản, nút `🔄` lẻ báo lỗi `HTTP 400` trên mọi dòng `VerifyRequired`.
  - Mục tiêu: 39/39 tài khoản khớp 100% gói thực tế trên Google Cloud Code (`1 ULTRA`, `37 PRO`, `1 FREE`), `0` lỗi `network_error` giả trên tài khoản `403`, `quota_log` đúng chuẩn `39` bản ghi, toàn bộ `go test ./...` và `go vet ./...` xanh 100%.
- **Rollback Plan:** Hoàn tác commit / diff trên 6 tệp Go + 1 tệp HTML và build lại `AGY-OAuth-Booster.exe` từ nhánh `HEAD` hiện tại nếu phát sinh sai lệch tương thích.

## Commands & Verification Strategy
- **Build / Typecheck:** `cd booster && go build -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **Test:** `cd booster && go test ./...`
- **Lint:** `cd booster && go vet ./...`

## Risks & Mitigations
- **Mock test cũ không đăng ký `/v1internal:fetchAvailableModels` khi test `403`:** Nếu `/v1internal:fetchAvailableModels` trả mã khác `200` hoặc danh sách rỗng, `classifyProVsTrialFromModels` giữ nguyên `tier` từ `loadCodeAssist` (`"PRO"`), đảm bảo tương thích ngược 100% với mọi test hiện có và chống suy giảm khi mạng chập chờn.
- **Tệp thực thi Windows đang chạy giữ khóa file `AGY-OAuth-Booster.exe`:** Dừng tiến trình `AGY-OAuth-Booster` đang chạy trước khi ghi đè binary mới, sau đó khởi động lại nền với `--production --no-browser` và xác minh trực tiếp qua `http://127.0.0.1:18990/api/status`.
