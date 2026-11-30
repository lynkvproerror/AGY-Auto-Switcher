# Tasks: Điều phối Tối ưu Hạn mức & Thời gian Reset (Smart EDF Burn-Rate + 5h Pipeline + Last-Mile Drain)

- [x] **T1:** Viết unit test TDD (`RED`) trong `switcher_test.go` kiểm chứng xếp hạng `Smart Burn-Rate` (ưu tiên `67%/3d` trên `75%/6d` và trên `100%` chưa khui, chống ping-pong bình `5h` mỏng, thưởng vét bình `5h < 60p`) và hạ ngưỡng `Last-Mile Drain` xuống `~6%` khi còn `< 6h` Reset Tuần hoặc `< 45p` Reset 5h
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/switcher_test.go`
  - **Verify:** `cd booster && go test -v -run "TestSmartBurnRate|TestLastMileDrain" ./internal/switcher`
- [x] **T2:** Cài đặt `SmartBurnRate` & `LastMileDrain` trong `config.go`, thuật toán điểm ưu tiên & chống ping-pong trong `sorter.go`, hạ ngưỡng vét cạn trong `engine.go`, và mở rộng API `/api/switcher/config` trong `server.go` (`GREEN`)
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/switcher/config.go`, `booster/internal/switcher/sorter.go`, `booster/internal/switcher/engine.go`, `booster/internal/server/server.go`
  - **Verify:** `cd booster && go test -count=1 ./internal/switcher ./internal/server`
- [x] **T3:** Bổ sung bộ chọn chiến lược xếp hạng, công tắc `Vét cạn phút chót` và huy hiệu tốc độ đốt (`🔥 X%/ngày` / `🔥 Vét <6h` / `⚡ Vét 5h`) trên `index.html`, kiểm định SDD `6/6`, triển khai live và push lên `origin/main`
  - **Covers:** AC-4
  - **Files:** `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test -count=1 ./...`
