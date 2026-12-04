# Tasks: Intuitive Hero Cards And Live Controls

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Viết kiểm thử thất bại trước (RED) `TestControlCenterUI_IntuitiveHeroCardsAndAutoSave` kiểm định cấu trúc 2 thẻ điều khiển mới, lưới Switch Tiles 2×2, bộ tăng giảm/preset ngưỡng `%`, loại bỏ nút `💾 Lưu` thủ công và thuật ngữ khó hiểu
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/server/server_test.go`
  - **Verify:** `cd booster && go test ./internal/server -run TestControlCenterUI_IntuitiveHeroCardsAndAutoSave`
- [x] **T2:** Triển khai thiết kế mới cho Thẻ Tài khoản đang chạy & Thẻ Tự động Luân chuyển (Switch Tiles 2×2, Stepper/Preset ngưỡng `%`, Auto-Save Badge, dòng điều khiển hệ thống gắn nút trực tiếp, ngôn ngữ tiếng Việt tự nhiên)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/server/ui/index.html`, `booster/internal/switcher/engine.go`, `booster/internal/idlegate/detector.go`
  - **Verify:** `cd booster && go test ./...`
- [x] **T3:** Build bản thực thi mới, hot-reload daemon `AGY-OAuth-Booster.exe` (giữ nguyên toàn bộ phiên Antigravity đang chạy), chụp ảnh kiểm tra Visual QA thực tế trên Desktop & Mobile viewport và đồng bộ GitHub
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `AGY-OAuth-Booster.exe`, `specs/038-intuitive-hero-cards-and-live-controls/tasks.md`
  - **Verify:** `cd booster && go test ./... && go build -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
