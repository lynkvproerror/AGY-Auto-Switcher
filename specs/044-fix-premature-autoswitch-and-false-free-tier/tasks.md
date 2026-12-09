# Tasks: Fix Premature Autoswitch And False Free Tier

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Nâng giới hạn client RPC cục bộ khỏi mức cứng `1.5s`, trích xuất `userStatus.userTier` vào `UserQuotaCreditsSummary` và loại bỏ các model `-disabled` khỏi phép tính `MinModelFraction`
  - **Covers:** AC-1, AC-2, AC-5
  - **Files:** `booster/internal/idlegate/ls_rpc_test.go`, `booster/internal/idlegate/ls_rpc.go`
  - **Verify:** `cd booster && go test -count=1 ./internal/idlegate`
- [x] **T2:** Chống nhận nhầm `FREE` tạm thời trên cả 2 biến thể `loadCodeAssist` suy giảm (Shape A & Shape B), sửa lỗi bỏ rơi kết quả retry `loadCodeAssist`, và chữa lành nhãn RAM từ `userTier` trực tiếp
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/switcher/premature_autoswitch_test.go`, `booster/internal/switcher/quota.go`
  - **Verify:** `cd booster && go test -count=1 ./internal/switcher`
- [x] **T3:** Phân tách ngưỡng tự chuyển Bình Tuần (`10%`) khỏi biên đệm 5h, đồng bộ ngưỡng chọn ứng viên chống Ping-Pong, thêm xác nhận kép 2 lượt quét trước sơ tán `FREE`, chuẩn hóa nhịp quét `8s/25s` theo agent đang chạy và khóa chống chuyển kép TOCTOU / hoàn tác `pinnedEmail`
  - **Covers:** AC-2, AC-3, AC-4, AC-5
  - **Files:** `booster/internal/switcher/premature_autoswitch_test.go`, `booster/internal/switcher/engine.go`, `booster/internal/switcher/sorter.go`
  - **Verify:** `cd booster && go vet ./... && go test -count=1 ./...`
- [x] **T4:** Lọc bỏ hội thoại đã dừng khỏi phép đo token ngữ cảnh 5h, bảo toàn phân vùng tương thích model & Last-Mile khi lọc ngưỡng thoát, vô hiệu hóa luồng xác nhận `FREE` cũ bằng `switchSeq` và nâng ngân sách timeout `90s` tại HTTP Server / Khay hệ thống
  - **Covers:** AC-2, AC-3, AC-4, AC-5
  - **Files:** `booster/internal/idlegate/context_tokens.go`, `booster/internal/idlegate/context_tokens_test.go`, `booster/internal/server/server.go`, `booster/cmd/as-oauth-booster/main.go`, `booster/internal/switcher/wincred_windows.go`
  - **Verify:** `cd booster && go vet ./... && go test -count=1 ./...`
