# Tasks: Accurate Tier And Badge Sync

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Chuẩn hóa phân giải gói trực tiếp (`FREE` / `PRO_TRIAL` / `PRO` / `ULTRA`) kể cả khi dính `403 VerifyRequired` (qua `loadCodeAssist` + `fetchAvailableModels`) và tự động dọn sạch bản ghi mồ côi trong `QuotaStore`
  - **Covers:** AC-1, AC-2, AC-5
  - **Files:** `booster/internal/switcher/pro_trial_test.go`, `booster/internal/switcher/quota.go`, `booster/internal/switcher/engine.go`, `booster/internal/browserscan/scanner.go`
  - **Verify:** `cd booster && go test ./internal/switcher ./internal/browserscan`
- [x] **T2:** Giữ nguyên sức khỏe token `healthy`/`refreshed` trên tài khoản `403`, xóa trạng thái sức khỏe/quota khi xóa tài khoản, và cho phép làm mới lẻ `POST /api/switcher/refresh-quota` trên dòng `403` trả về `HTTP 200` kèm gói & link xác minh mới
  - **Covers:** AC-3, AC-5
  - **Files:** `booster/internal/vault/health.go`, `booster/internal/vault/health_test.go`, `booster/internal/server/server.go`, `booster/internal/server/server_test.go`
  - **Verify:** `cd booster && go test ./internal/vault ./internal/server`
- [x] **T3:** Chuẩn hóa hiển thị huy hiệu trạng thái trên giao diện Control Center (`🚫 Bị chặn (403)`, cảnh báo lỗi trên dòng `⚡ Đang dùng`, thông báo làm mới lẻ dòng `403`, giữ tắt quét Chrome CDP mặc định) và kiểm định toàn bộ hệ thống
  - **Covers:** AC-3, AC-4
  - **Files:** `booster/internal/switcher/sorter.go`, `booster/internal/server/ui/index.html`, `booster/internal/server/server_test.go`
  - **Verify:** `cd booster && go test ./... && go vet ./...`
