# Implementation Plan: Sửa Triệt Để Cơ Chế Tắt Hoàn Toàn Tài Khoản (Nút "Tắt")

## 1. Kiến trúc Khắc phục 4 Nguyên nhân gốc
- **`booster/internal/vault/store.go` & `booster/internal/vault/health.go` (Khắc phục tự bật lại `"on"` & lệch đa kho):**
  - Bổ sung trường `Status string` vào `vault.AccountInput`. Trong `SaveAuthenticatedAccount`: nếu `in.Status` được truyền rõ (`"on"`/`"off"`) thì dùng giá trị đó; nếu `in.Status == ""` mà tệp hiện có trên đĩa đang là `"off"`, **bảo toàn `"off"`** thay vì gán cứng `"on"`.
  - Trong `HealthMonitor.CheckAll` (`health.go`): truyền `Status: c.Status` vào `SaveAuthenticatedAccount` (đồng nhất với `CheckAccount`).
  - Trong `ListAccountCredentials` & `Inspect` (`store.go`): ưu tiên bản ghi có `SavedAt` mới nhất (`cred.SavedAt > prev.SavedAt || (cred.SavedAt == prev.SavedAt && cred.Expiry.After(prev.Expiry))`), chặn lỗi bản `"on"` cũ có `Expiry` lệch vài giây ghi đè bản `"off"` vừa bấm.
  - Trong `SyncExistingAccountsAcrossStores` (`store.go`): ghi đè sang kho phụ cả khi tệp đích có `SavedAt < rec.savedAt` hoặc lệch `status`, đảm bảo cả 3 kho luôn đồng nhất `"off"`.
  - Trong `SetAccountStatus` (`store.go`): quét cập nhật mọi tệp `.json` khớp tên chuẩn hoặc khớp trường `email` bên trong JSON trên tất cả các kho (và chép sang kho còn thiếu).
- **`booster/internal/switcher/engine.go` & `booster/internal/server/server.go` (Khắc phục sơ tán tài khoản đang chạy & khóa chuyển nhầm):**
  - Trong `SwitchManual`: nếu `target != ""` và tài khoản đích đang `"off"`, trả lỗi rõ ràng yêu cầu bật trước khi chuyển.
  - Bổ sung `Engine.EvacuateIfActiveDisabled(ctx context.Context, disabledEmail string) (bool, string, error)`: xóa `pinnedEmail` nếu trùng `disabledEmail`; nếu tài khoản đang chạy trong IDE trùng `disabledEmail`, tự động sơ tán ngay sang ứng viên `"on"` số 1 (qua cổng chờ an toàn `IdleGate`).
  - Trong `Engine.Run`: bổ sung kiểm tra liên tục nếu tài khoản đang chạy trong IDE mang `status == "off"` thì lập tức kích hoạt `TriggerAutoSwitch` sơ tán ra ngoài.
  - Trong `/api/switcher/toggle-account` (`server.go`): khi `status == "off"`, kiểm tra nếu trùng tài khoản đang chạy thì gọi `EvacuateIfActiveDisabled` bất đồng bộ và trả `"evacuating_active": true`.
- **`booster/internal/server/ui/index.html` (Trực quan hóa trạng thái Tắt hoàn toàn):**
  - Thêm style `tr.disabled-row { opacity: 0.56; }`, khóa nút `[⚡ Chuyển]` khi `a.status === 'off'`, hiển thị `⏳ Đang tắt & sơ tán...` nếu tài khoản vừa tắt đang chuyển ra, và hiện thông báo toast rõ ràng khi bấm **Tắt** / **Bật**.

## 2. Danh sách File tác động
1. `booster/internal/vault/store.go`
2. `booster/internal/vault/health.go`
3. `booster/internal/switcher/engine.go`
4. `booster/internal/server/server.go`
5. `booster/internal/server/ui/index.html`
6. `booster/internal/vault/health_test.go`
7. `booster/internal/switcher/switcher_test.go`

## 3. Chiến lược Kiểm chứng
- TDD `RED -> GREEN` trên `health_test.go` và `switcher_test.go`.
- `go test -count=1 ./...` pass 100%, `sdd_helper.py audit` đạt `6/6` cho `024`.
- Build, triển khai live và push lên `origin/main`.
