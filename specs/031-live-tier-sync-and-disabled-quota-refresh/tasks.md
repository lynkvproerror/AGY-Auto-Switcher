# Tasks: Live Tier Sync And Disabled Quota Refresh

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** TDD & triển khai `UpdateAccountTierAndProject` trong `vault.MultiStore`, sửa `Inspect()` lấy `Tier` mới nhất và chuẩn hóa nhận diện `FREE` (`free-tier` / `Starter` / `Plus`, `0%` Claude) trong `quota.go`
  - **Covers:** AC-1, AC-3
  - **Files:** `booster/internal/vault/store.go`, `booster/internal/switcher/quota.go`, `booster/internal/switcher/tier_sync_test.go`
  - **Verify:** `cd booster && go test -v ./internal/switcher -run "TestTierDowngrade_DetectionAndStoreSync"`
- [x] **T2:** TDD & triển khai làm mới đầy đủ Quota + Gói cho cả tài khoản `Đã tắt ("off")`, ưu tiên `q.Tier` tức thời trong `sorter.go` và tự sơ tán nếu tài khoản đang chạy bị rớt xuống `FREE`
  - **Covers:** AC-1, AC-2, AC-4
  - **Files:** `booster/internal/switcher/sorter.go`, `booster/internal/switcher/engine.go`, `booster/internal/switcher/tier_sync_test.go`
  - **Verify:** `cd booster && go test -v ./internal/switcher -run "TestTierDowngrade|TestActiveAccountDowngradedToFree"`
- [x] **T3:** Cập nhật hiển thị huy hiệu `FREE ⬇️`, bộ đếm `PRO · FREE` và cột Claude trên giao diện Control Center + kiểm thử toàn dự án & kiểm định SDD `031` (`6/6`)
  - **Covers:** AC-1, AC-3, AC-4
  - **Files:** `booster/internal/server/ui/index.html`, `booster/internal/server/server_test.go`, `specs/031-live-tier-sync-and-disabled-quota-refresh/spec.md`, `specs/031-live-tier-sync-and-disabled-quota-refresh/tasks.md`
  - **Verify:** `cd booster && go test ./... && go vet -unsafeptr=false ./...`
