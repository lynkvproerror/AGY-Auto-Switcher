# Tasks: AS OAuth Booster

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Khởi tạo module Go `booster/` và bộ trích xuất thông số OAuth động lúc chạy (không lưu cứng khóa bí mật, phủ `AC-5`)
  - **Covers:** AC-5
  - **Files:** `booster/go.mod`, `booster/internal/pecred/extractor_test.go`, `booster/internal/pecred/extractor.go`
  - **Verify:** `"C:\Program Files\Go\bin\go.exe" -C "<repo-root>\booster" test -v ./internal/pecred`
- [x] **T2:** Xây dựng TDD phân hệ quản lý kho `vault` (đọc/ghi chuẩn `StoredAccountEnvelope`, đồng bộ đa kho và dọn sạch thẻ rác `[Cần OAuth]`, phủ `AC-4`, `AC-5`)
  - **Covers:** AC-4, AC-5
  - **Files:** `booster/internal/vault/store_test.go`, `booster/internal/vault/store.go`
  - **Verify:** `"C:\Program Files\Go\bin\go.exe" -C "<repo-root>\booster" test -v ./internal/vault`
- [x] **T3:** Xây dựng TDD phân hệ `oauthflow` (sinh URL 7 scopes, kiểm tra CSRF `state`, local callback listener, dán callback thủ công, nạp hàng loạt `refresh_token` / JSON qua Proxy, phủ `AC-1`, `AC-2`, `AC-3`)
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/oauthflow/flow_test.go`, `booster/internal/oauthflow/flow.go`
  - **Verify:** `"C:\Program Files\Go\bin\go.exe" -C "<repo-root>\booster" test -v ./internal/oauthflow`
- [x] **T4:** Xây dựng máy chủ API cục bộ, giao diện Web Tiếng Việt nhúng sẵn, biên dịch `AS-OAuth-Booster.exe` và script khởi chạy 1-chạm (phủ `AC-1`, `AC-2`, `AC-3`, `AC-4`, `AC-5`)
  - **Covers:** AC-1, AC-2, AC-3, AC-4, AC-5
  - **Files:** `booster/internal/server/ui/index.html`, `booster/internal/server/server.go`, `booster/internal/server/server_test.go`, `booster/cmd/as-oauth-booster/main.go`, `Mo-AS-OAuth-Booster.bat`
  - **Verify:** `"C:\Program Files\Go\bin\go.exe" -C "<repo-root>\booster" test -v ./...`
- [x] **T5:** Mở khóa trực tiếp nút `[Cần OAuth]` trong nhị phân `AS_Auto_Switcher_Pro.exe`, hỗ trợ `login_hint` và trình đón sự kiện nền `guiwatch` + gói chạy `Chay-AS-Auto-Pro.bat` (phủ `AC-6`)
  - **Covers:** AC-6
  - **Files:** `booster/internal/guiwatch/guiwatch_test.go`, `booster/internal/guiwatch/patcher.go`, `booster/internal/guiwatch/watcher.go`, `booster/internal/oauthflow/flow.go`, `Chay-AS-Auto-Pro.bat`
  - **Verify:** `"C:\Program Files\Go\bin\go.exe" -C "<repo-root>\booster" test -v -count=1 ./...`
