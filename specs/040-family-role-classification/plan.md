# Plan: Family Role Classification

- **Profile:** `fullstack`
- **Spec:** [spec.md](./spec.md)

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Pure Go standard library (`encoding/json`, `bytes`, `io`, `os`, `path/filepath`, `strings`, `net/http`) + Vanilla HTML/CSS/JS trong `booster/internal/server/ui/index.html`. Không thêm bất kỳ dependency ngoài nào.
- **Existing Modules / Schemas:**
  - `vault.MultiStore` (`booster/internal/vault/store.go`): Mở rộng `AccountInput`, `StoredCredential`, `StoredSummary`, `storedEnvelopeJSON` thêm `FamilyRole` (`"owner"` | `"member"` | `"individual"` | `""`), `FamilyOwner` (email chủ nhóm khi là thành viên), và `FamilyNote` (ghi chú ngắn như số thành viên/slot trống); thêm `SetAccountFamilyInfo(email, role, owner, note string, overwrite bool)`.
  - `browserscan.Scanner` (`booster/internal/browserscan/scanner.go`): Mở rộng `Scan()` thêm bước đọc an toàn tín hiệu URL lịch sử trình duyệt (`/family/createconfirmation`, `/family/invitemembers`, `family-educational-confirmation-page` → `"owner"`; `/family/join/success`, `/family/join/` → `"member"`) và gọi `Store.SetAccountFamilyInfo(..., overwrite=false)` cho các tài khoản kết nối chưa được gắn nhãn.
  - `switcher.Candidate` (`booster/internal/switcher/sorter.go`): Truyền `FamilyRole`, `FamilyOwner`, `FamilyNote` từ `vault.StoredCredential` sang `Candidate` trong `BuildAccountViewsForPool`.
  - `server.Server` (`booster/internal/server/server.go` & `ui/index.html`): Thêm endpoint `POST /api/accounts/family` để cập nhật nhanh vai trò + chủ nhóm từ UI, hiển thị huy hiệu phụ cạnh `● PRO` / `✦ ULTRA` cả ở thẻ Hero đang dùng, thống kê tóm tắt đầu bảng và từng dòng bảng tài khoản, kèm hộp thoại/popover chỉnh sửa nhanh khi bấm vào huy hiệu.

## Architecture & File Layout
- `booster/internal/vault/store.go` & `store_test.go`:
  - Chuẩn hóa `NormalizeFamilyRole(role string) string` (`owner`, `member`, `individual`, hoặc `""`).
  - Bảo toàn `family_role`, `family_owner`, `family_note` trong `SaveAuthenticatedAccount`, `ListAccountCredentials`, `Inspect`, `SyncExistingAccountsAcrossStores`, `SetAccountStatus`, `UpdateAccountTierAndProject`.
  - Cung cấp `SetAccountFamilyInfo(email, role, owner, note string, overwrite bool) (bool, error)`.
- `booster/internal/browserscan/scanner.go` & `scanner_test.go`:
  - Thêm `detectHistoryFamilyRole(historyPath string) string` đọc tối đa 64 MiB tệp `History` và nhận diện `"owner"` vs `"member"` (nếu cùng Profile từng rời nhóm cũ rồi tạo nhóm mới hoặc ngược lại, ưu tiên dấu hiệu khớp rõ ràng).
  - Tự động đồng bộ nhẹ (`overwrite=false`) cho các tài khoản đã kết nối trong `sc.cfg.Store`.
- `booster/internal/switcher/sorter.go`:
  - Bổ sung `FamilyRole`, `FamilyOwner`, `FamilyNote` vào `Candidate`.
- `booster/internal/server/server.go`, `server_test.go` & `ui/index.html`:
  - Endpoint `POST /api/accounts/family` nhận `{ "email", "family_role", "family_owner", "family_note" }`.
  - Huy hiệu `.fam-badge` (`👑 Chủ Fam`, `👨‍👩‍👧 Fam`, `👤 Cá nhân`, hoặc nút mảnh `+ Fam` khi hover đối với nick Pro chưa phân loại) ngay cạnh huy hiệu Gói, cùng thống kê tóm tắt số lượng Chủ Fam / Thành viên Fam trên thanh `#summaryBadge`.

## Commands & Verification Strategy
- **Unit & Integration Tests:** `cd booster && go test ./...`
- **Build:** `cd booster && go build -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **Audit SDD:** `python -m unittest` / `cd booster && go test ./...`

## Risks & Mitigations
- **Rủi ro mất nhãn Family khi token tự refresh:** Lưu trực tiếp trong envelope JSON gốc của tài khoản và kế thừa tự động trong `SaveAuthenticatedAccount` khi tham số đầu vào để trống, có unit test kiểm chứng vòng đời refresh.
- **Rủi ro vỡ bố cục cột Gói trên màn hình hẹp:** Đặt `.tier-cell-stack` gọn gàng (`display:inline-flex; align-items:center; gap:4px; flex-wrap:nowrap`) và kiểm tra trực quan qua Playwright ở cả Desktop & Split-Pane.
