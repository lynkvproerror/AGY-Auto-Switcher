# Plan: Realtime Chrome Family Sync

- **Profile:** `fullstack`
- **Spec:** [spec.md](./spec.md)

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** 100% Pure Go standard library (`net`, `bufio`, `crypto/rand`, `crypto/sha1`, `encoding/base64`, `encoding/binary`, `encoding/json`, `regexp`, `strings`, `context`, `os/exec`) — không thêm bất kỳ dependency bên ngoài nào vào `go.mod`.
- **Existing Modules / Schemas:**
  - `vault.MultiStore.SetAccountFamilyInfo` & `ListAccountCredentials` (`booster/internal/vault/store.go` từ SDD 040): Đã hỗ trợ lưu bền vững `family_role`, `family_owner`, `family_note` trên mọi kho.
  - `browserscan.Scanner` (`booster/internal/browserscan/scanner.go`): Đã có sẵn ánh xạ `specByEm` & `profByEm` (email → trình duyệt & thư mục `Profile N`).
  - `server.Server` (`booster/internal/server/server.go` & `ui/index.html`): Đã có luồng `POST /api/switcher/refresh-quota` (`email == ""`) khi bấm `#btnRefreshAllQuota` (**🔄 Cập nhật toàn bộ**) và polling `GET /api/status` mỗi 2 giây.

## Architecture & File Layout
- `booster/internal/browserscan/cdp_ws.go`:
  - Bộ client WebSocket RFC 6455 nhẹ bằng Pure Go (`dialCDPWebSocket`, gửi text frame có mask 4 byte ngẫu nhiên, đọc text frame có hỗ trợ payload 7-bit / 16-bit / 64-bit và xử lý ping/pong), kèm bộ điều phối JSON-RPC `cdpClient` (`call`, đăng ký/hủy theo `id`, giữ kết nối bền vững tái sử dụng giữa các lần bấm **Cập nhật toàn bộ** để người dùng chỉ cần bấm *Cho phép* trên Chrome đúng 1 lần duy nhất).
- `booster/internal/browserscan/family_sync.go`:
  - `FamilyPageResult` & `ParseGoogleFamilyPage(selfEmail, finalURL, innerText, rawHTML string) FamilyPageResult`:
    - Nhận diện trạng thái chưa đăng nhập (`ServiceLogin` / `v3/signin`) → `Unauthenticated: true`.
    - Nhận diện tài khoản độc lập (`/family/create`, *"Tạo nhóm gia đình"*, *"Create a family group"*, không có *"Người quản lý gia đình"* / *"Family manager"* / *"Rời khỏi nhóm gia đình"* / *"Xóa nhóm gia đình"*) → `Role: "individual"`.
    - Nhận diện `Role: "owner"` (*"Xóa nhóm gia đình"* / *"Delete family group"* / *"Gửi lời mời"* / *"Send invitations"*, hoặc bản thân đứng cạnh *"Người quản lý gia đình"* / *"Family manager"*) vs `Role: "member"` (*"Rời khỏi nhóm gia đình"* / *"Leave family group"*, hoặc email khác giữ vai trò *"Người quản lý gia đình"*).
    - Trích xuất toàn bộ email thành viên trong nhóm từ cả `innerText` lẫn khối dữ liệu `AF_initDataCallback` trong `rawHTML`, xác định chính xác `OwnerEmail` và danh sách `MemberEmails`.
  - `ApplyFamilySyncResults(store *vault.MultiStore, results []FamilyPageResult) int`:
    - Cập nhật `owner`, `member` (kèm `family_owner`), `individual`.
    - Lan truyền tự động sang toàn bộ tài khoản thành viên có trong `store` ngay từ kết quả của 1 nick trong nhóm.
    - Tự động thu hồi/xóa nhãn `member` cũ cho bất kỳ tài khoản nào trước đó ghi `family_owner == X` nhưng không còn xuất hiện trong danh sách thành viên hiện tại của `X`!
  - `(sc *Scanner) SyncFamilyRolesWithOptions(ctx context.Context, allowLaunch bool) (FamilySyncSummary, error)`:
    - Khi gọi từ **🔄 Cập nhật toàn bộ** (`allowLaunch = false`): Tuyệt đối KHÔNG gọi `exec.Command(chrome.exe)` (tránh việc Chrome tự khôi phục các cửa sổ cũ `restore_on_startup` của 20+ Profile làm bung đầy màn hình!). Thay vào đó, chỉ dùng CDP `Target.getTargets` lấy các `browserContextId` đang mở sẵn trên RAM, gọi `Target.createTarget({url, browserContextId, background: true})` hoàn toàn ẩn trong nền rồi gọi `Target.closeTarget` ngay khi đọc xong.
    - Khi gọi chế độ quét sâu (`allowLaunch = true` hoặc test mock): Chụp danh sách toàn bộ `targetId` trước khi mở và đóng sạch **mọi** `targetId` mới phát sinh (kể cả các tab khôi phục phiên của Profile đó) ngay trong khối `defer`.
- `booster/internal/server/server.go` & `booster/internal/server/ui/index.html`:
  - Khi gọi `POST /api/switcher/refresh-quota` với `email == ""` (**🔄 Cập nhật toàn bộ**), kích hoạt đồng thời `s.browserScanner.SyncFamilyRoles` và trả trạng thái `family_sync` trong `GET /api/status` + thêm endpoint `POST /api/accounts/sync-family`.
  - Hiển thị trạng thái đồng bộ Family ngay trên nút / thông báo của Control Center.

## Commands & Verification Strategy
- **Unit & Integration Tests:** `cd booster && go test ./...`
- **Build:** `cd booster && go build -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **Audit SDD:** `cd booster && go test ./...`

## Risks & Mitigations
- **Rủi ro Chrome hỏi lại quyền gỡ lỗi nhiều lần:** Giữ kết nối `cdpClient` sống trên `Scanner` (`persistentCDP`) và tự kết nối lại chỉ khi socket đóng.
- **Rủi ro cửa sổ tạm hiện lên màn hình:** Luôn truyền `--window-position=-32000,-32000 --window-size=640,480` và gọi `Target.closeTarget` trong khối `defer` ngay sau khi đọc xong DOM.
