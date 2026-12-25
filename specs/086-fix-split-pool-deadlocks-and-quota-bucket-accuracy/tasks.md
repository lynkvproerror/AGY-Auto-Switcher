# Tasks: Fix Split Pool Deadlocks And Quota Bucket Accuracy (`086`)

- [x] **T1 — Chống kẹt 2 chiều chế độ Tách riêng (`split`): mở khóa tài khoản chính `0%` Gemini khi rảnh, fallback vùng vét (`> 0%`) cho nhánh Claude·GPT, tự học model động + nhận diện `haiku/o1/o3/o4`, và ép flush đĩa nhánh Claude (AC-1, AC-4)**
  - Files:
    - `booster/internal/idlegate/ls_rpc.go`
    - `booster/internal/switcher/sorter.go`
    - `booster/internal/switcher/split_pool.go`
    - `booster/internal/switcher/engine.go`
  - Tests:
    - `booster/internal/switcher/split_deadlock_and_accuracy_test.go`
  - Verify: `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestSplitDeadlock_" ./internal/switcher`

- [x] **T2 — Khử số ảo & sai lệch bình Giờ (5h) / Tuần: đối chiếu trực tiếp mốc `WeeklyReset`/`FiveHourReset` trong `5h15p` cuối tuần, giữ bình `prev` khi API khuyết 1 bình, phục hồi bình đã qua giờ Reset khi khởi động, và loại bỏ số giả định `50%/100%` khỏi `Σ Tổng quota` (AC-2, AC-4)**
  - Files:
    - `booster/internal/switcher/quota.go`
    - `booster/internal/switcher/sorter.go`
    - `booster/internal/switcher/pool_totals.go`
  - Tests:
    - `booster/internal/switcher/split_deadlock_and_accuracy_test.go`
  - Verify: `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestQuotaAccuracy_" ./internal/switcher`

- [x] **T3 — Nâng cấp `ObserverVersion = 13` tự đồng bộ `quotaSnap` ngay khi hot-upgrade trên `preload.js` cũ đang mở và bỏ điều kiện chặn `effEm !== qs.email` để mở khóa ô chat live không cần Restart IDE (AC-3, AC-4)**
  - Files:
    - `booster/internal/uisync/observer.go`
  - Tests:
    - `booster/internal/uisync/uisync_test.go`
  - Verify: `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestObserverVersion13_|TestObserverV11_|TestObserverVersion12_" ./internal/uisync`
