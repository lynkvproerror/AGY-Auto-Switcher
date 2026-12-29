# Tasks: Fix Entity404 And Context Overflow Rescue

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Viết bài test tái hiện (RED) và mở rộng cứu hộ `HTTP 404 Requested entity was not found` cho khung mảng JSON / SSE `data:`, mọi định danh mô hình 1P (`MODEL_PLACEHOLDER_*`, `gemini-*`, giữ xoay vòng cohort cho 3P `claude-*`) và tự làm mới mã dự án lỗi
  - **Covers:** AC-1
  - **Files:** `booster/internal/ccpaproxy/entity404_context_rescue_test.go`, `booster/internal/ccpaproxy/proxy.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 -run "TestEntity404_|TestProxy_GeminiEntity404|TestCoopRelay_" ./internal/ccpaproxy`
- [x] **T2:** Viết bài test tái hiện (RED) và triển khai `context_guard.go` dùng `json.RawMessage` tự động thu gọn bảo toàn chữ ký & cặp công cụ khi gặp `HTTP 400` vượt trần token đầu vào (cứu `/compact`), rồi build đồng bộ `AGY-OAuth-Booster.exe`
  - **Covers:** AC-2
  - **Files:** `booster/internal/ccpaproxy/entity404_context_rescue_test.go`, `booster/internal/ccpaproxy/context_guard.go`, `booster/internal/ccpaproxy/proxy.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 -run "TestEntity404_|TestContextOverflow_|TestProxy_GeminiEntity404|TestCoopRelay_" ./internal/ccpaproxy`
- [x] **T3:** Viết bài test tái hiện (RED) và sửa lỗi `HTTP 403 You do not have a valid license` do đóng dấu nhầm `aicode-consumers` khi tài khoản chưa kịp nạp `ProjectID` thật sau khi khởi động
  - **Covers:** AC-1
  - **Files:** `booster/internal/ccpaproxy/entity404_context_rescue_test.go`, `booster/internal/ccpaproxy/proxy.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go test -C "D:/Music/Ruby/Produce for Customer/Tools/AS-Auto-Switcher-Decompiled/booster" -count=1 -run "TestEntity404_|TestContextOverflow_|TestLicense403_|TestProxy_GeminiEntity404|TestCoopRelay_" ./internal/ccpaproxy`
