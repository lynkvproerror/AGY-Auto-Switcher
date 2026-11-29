# Plan: AS OAuth Booster

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go `1.25.7` (`C:\Program Files\Go\bin\go.exe`) sử dụng 100% thư viện chuẩn (`net/http`, `net/url`, `crypto/rand`, `debug/pe`, `embed`, `encoding/json`, `httptest`) trong module con độc lập `booster/` (`booster/go.mod`) — biên dịch thẳng ra file thực thi Windows độc lập `AS-OAuth-Booster.exe` không phụ thuộc thư viện ngoài.
- **Existing Modules / Schemas:**
  - Tái sử dụng chính xác đặc tả JSON `StoredAccountEnvelope` (`email`, `status: "on"`, `saved_at`, `token_data.token.{access_token, token_type, refresh_token, expiry, expires_in}`, `token_data.auth_method: "consumer"`, `token_data.id_token_email`) đã kiểm chứng từ `internal/engines/antigravity/store/account_store.go` và tệp thực tế do `AS_Auto_Switcher.exe` sinh ra.
  - Tái sử dụng đặc tả `DiscoveredAccountEnvelope` (`discovered_accounts/<email>.json` với `"added": true`) từ `internal/engines/antigravity/store/discovered_store.go`.
  - Tái sử dụng nhị phân gốc `release_pkg/bin/AS_Auto_Switcher.exe` để trích xuất động thông số OAuth Client tại thời điểm chạy (`73` byte `clientID` và `35` byte `clientSecret` qua `debug/pe` + đối chiếu độ dài chuỗi Go `.text`/`.rdata`), đảm bảo **0 khóa bí mật nhúng cứng** trong mã nguồn.
- **Shared Utilities:** Tương thích liền mạch với `Run-Isolated-GUI.bat` (`sandbox_runtime/antigravity_store`) và `release_pkg/accounts_store/antigravity`.

## Architecture & Data Model
- **Module Layout (`booster/`):**
  - `booster/go.mod`: Module `as-oauth-booster` (`go 1.25.7`, zero external deps).
  - `booster/internal/pecred/extractor.go`: Trích xuất an toàn `(ClientID, ClientSecret)` từ PE64 `AS_Auto_Switcher.exe` (hỗ trợ truyền cấu hình giả lập trong unit test).
  - `booster/internal/oauthflow/flow.go`: Quản lý OAuth2 Authorization Code Flow (sinh `state` ngẫu nhiên 32 hex, dựng URL Google OAuth đủ 7 scopes chuẩn kể cả `aicode` với `access_type=offline&prompt=consent`, lắng nghe callback động `http://127.0.0.1:<port>/oauth-callback`, phân tích URL callback dán thủ công, gọi `exchange_code`, `refresh_token`, `userinfo` qua HTTP client có hỗ trợ `HTTP/HTTPS Proxy`).
  - `booster/internal/vault/store.go`: Đọc/ghi nguyên tử (`temp file -> rename`) chuẩn `StoredAccountEnvelope` + cập nhật `discovered_accounts/<email>.json`, đồng bộ đa thư mục kho (`sandbox_runtime/antigravity_store`, `release_pkg/accounts_store/antigravity`, MSI store nếu tồn tại), liệt kê trạng thái kho và dọn sạch toàn bộ thẻ nháp `[Cần OAuth]` / email rác chưa có `refresh_token`.
  - `booster/internal/server/server.go` + `booster/internal/server/ui/index.html`: Máy chủ HTTP cục bộ (`127.0.0.1`) gắn kèm giao diện Web Tiếng Việt hiện đại (Dark Theme đồng bộ phong cách Antigravity) nhúng qua `//go:embed`, tích hợp nút `[🔑 Bấm OAuth]` theo từng dòng thẻ `[Cần OAuth]` với `login_hint`.
  - `booster/internal/guiwatch/patcher.go` + `booster/internal/guiwatch/watcher.go`:
    - `patcher.go`: Mở khóa nhánh `actionMode == 2` (`[Cần OAuth]`) tại `ui/antigravity.(*AccountCardWidget).applyActionAndStatusState + 0x340` (`VA: 0x140a248a0`: chuyển `cmp al, 2; jne +0x8dd` thành `jmp +0x8dd; nop; nop; nop`) để dựng `SwitchTextButton` bấm được trực tiếp trên cửa sổ Fyne gốc, đồng thời Việt hóa 2 thông báo phản hồi khớp đúng độ dài UTF-8 (`51` byte tại `0x13738b0` và `33` byte tại `0x1361510`), xuất ra `release_pkg/bin/AS_Auto_Switcher_Pro.exe` (giữ nguyên SHA-256 của `AS_Auto_Switcher.exe` gốc).
    - `watcher.go`: Theo dõi thời gian thực (`tail` từ cuối tệp) các nhật ký `logs/switch_timeline/*_switch_timeline.log`; ngay khi phát hiện sự kiện `[SWITCH_START]` tới một `<email>` chưa có `refresh_token` hợp lệ trong kho, tự động khởi tạo phiên OAuth kèm `login_hint=<email>` và mở trình duyệt ngay lập tức.
  - `booster/cmd/as-oauth-booster/main.go`: Entrypoint hỗ trợ `--patch-pro`, `--watch-gui` và trình khởi chạy hợp nhất `Chay-AS-Auto-Pro.bat`.

## API / Interface Contracts
- `GET /api/status` — Response `{ "stores": [...], "accounts": [...], "unauth_drafts": [...], "oauth_pending": bool, "auth_url": "..." }`
- `POST /api/oauth/start` — Request `{ "proxy_url": "", "open_browser": true }` | Response `{ "auth_url": "...", "redirect_uri": "...", "state": "..." }`
- `GET /oauth-callback?code=...&state=...` — Callback trực tiếp từ trình duyệt Google OAuth; tự lưu tài khoản vào kho và trả trang HTML thông báo thành công tự đóng sau 2 giây.
- `POST /api/oauth/manual-callback` — Request `{ "callback_url": "...", "proxy_url": "" }` | Response `{ "account": { "email": "..." }, "synced_stores": [...] }` | Errors `400` (sai `state` / thiếu `code` / thiếu `refresh_token`).
- `POST /api/import/tokens` — Request `{ "raw_input": "...", "proxy_url": "" }` (hỗ trợ danh sách `refresh_token` theo dòng hoặc mảng/đối tượng JSON từ `cockpit-tools`) | Response `{ "imported": [...], "failed": [...] }`.
- `POST /api/store/cleanup-drafts` — Request `{}` | Response `{ "removed_count": N, "removed_files": [...] }`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go -C "<repo-root>\booster" build -o "..\AS-OAuth-Booster.exe" ./cmd/as-oauth-booster`
- **Test:** `go -C "<repo-root>\booster" test -v -count=1 ./...`
- **Lint:** `go -C "<repo-root>\booster" vet ./...`

## Risks & Mitigations
- **Google không trả `refresh_token` nếu tài khoản đã từng cấp quyền trước đó mà thiếu `prompt=consent`:** Luôn bắt buộc đính kèm `access_type=offline` và `prompt=consent`; nếu vẫn thiếu `refresh_token`, trả hướng dẫn rõ ràng cách gỡ quyền cũ tại `myaccount.google.com/permissions` (`AC-2`).
- **Người dùng mở AS Auto Switcher ở các chế độ khác nhau (Sandbox Mode 2 vs Bản gốc):** Tự động phát hiện và đồng bộ tệp `.json` vào tất cả các thư mục kho đang hiện diện trên máy để mở chế độ nào cũng nhận ngay `[✓ Đã OAuth]`.
