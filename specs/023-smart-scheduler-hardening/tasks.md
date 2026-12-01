# Tasks: Gia cố Toàn diện Chiến lược Ưu tiên Smart Burn-Rate & Cứu hộ Vét cạn

- [x] **T1:** Viết unit test TDD (`RED`) trong `switcher_test.go` kiểm chứng chặn bẫy `21%` Tuần sát ngưỡng & `8.5%` 5h giờ vét cạn, phạt bình nghẽn ở `fallback`, `PoolModeBoth` + `HasClaudeQuota`, giữ nguyên phần bù đa subagent khi vét cạn và chủ động cứu hộ ứng viên `< 6h` (`FindProactiveLastMileRescueCandidate`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/switcher_test.go`
  - **Verify:** `cd booster && go test -v -run "TestSmartBurnRate_Hardening|TestLastMileDrain_SubagentHeadroomAndProactiveRescue" ./internal/switcher`
- [x] **T2:** Cài đặt toán học hành trình hai bình (`sessionRunway`), suy giảm bình nghẽn `fallback`, `PoolModeBoth` trong `sorter.go` và giữ bù đa subagent + `FindProactiveLastMileRescueCandidate` trong `engine.go` (`GREEN`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/sorter.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `cd booster && go test -count=1 ./internal/switcher`
- [x] **T3:** Gắn khóa `configDirty` cho `#cfgRankStrategy`, làm dịu màu huy hiệu khi ở chế độ Cổ điển trên `index.html`, kiểm định SDD `6/6`, triển khai live và push lên `origin/main`
  - **Covers:** AC-4
  - **Files:** `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test -count=1 ./...`
