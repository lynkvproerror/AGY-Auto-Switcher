# Tasks: Fix Split Stream Stale 404 Loop And Ide Quota Lock (`085`)

- [x] **T1 — Tự chữa lành `UnsupportedModels` mâu thuẫn/quá hạn, chặn gán nhầm `OnModelIncompatible` trước khi chuyển, bảo toàn quota trước `pre_gen_*`/`split_*`, cô lập `reqModels` theo nhánh `split` và chặn failover vào tài khoản `0%` (AC-1, AC-2, AC-3, AC-5)**
  - Files:
    - `booster/internal/switcher/sorter.go`
    - `booster/internal/switcher/quota.go`
    - `booster/internal/switcher/engine.go`
    - `booster/internal/switcher/split_pool.go`
    - `booster/internal/guiwatch/continuity.go`
  - Tests:
    - `booster/internal/switcher/split_stream_bugfix_test.go`
    - `booster/internal/guiwatch/continuity_test.go`
  - Verify: `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestSplitStream_|TestHotSwapContinuity_" ./internal/switcher ./internal/guiwatch`

- [x] **T2 — Đồng bộ hạn mức khả dụng của cả 2 luồng (Gemini + Claude·GPT) vào `/api/ui-sync/status` và `/api/ui-sync/wait` trong chế độ `split` để chống khóa khung chat IDE (`Insufficient AI Credits`) và kiểm thử hồi quy (AC-4, AC-5)**
  - Files:
    - `booster/internal/switcher/split_pool.go`
    - `booster/internal/server/server.go`
  - Tests:
    - `booster/internal/server/realtime_relock_test.go`
  - Verify: `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestUISyncRealtimeQuota_" ./internal/server`
