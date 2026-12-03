# Implementation Plan: Fullwidth Layout And Tier Badge Redesign

## 1. Architecture & Reusable Assets
- **`booster/internal/switcher/quota.go`**:
  - Mở rộng parser `caResp.IneligibleTiers` đọc thêm `tierId`, `tierName` và `tier.{id,name}` khi `reasonCode == "VALIDATION_REQUIRED"`, giúp các tài khoản trả phí đang chờ xác minh không bị rơi xuống `currentTier` (`FREE`) một cách sai lệch.
- **`booster/internal/server/ui/index.html` (Full-Viewport Operational Dashboard & Unified `.tier-badge` System)**:
  - **Bố cục Full-Bleed Tận dụng 100% Khung nhìn (`AC-1`)**:
    - `body`: giảm `padding` từ `22px 18px 44px` xuống `8px 12px 10px`.
    - `.wrap`: gỡ bỏ `max-width: 1260px; margin: 0 auto;` -> `width: 100%; max-width: none; margin: 0;`.
    - Thu gọn nhịp dọc của `header` (`padding-bottom: 8px; margin-bottom: 8px;`), `.hero-grid` (`gap: 10px; margin-bottom: 10px;`), `.card` (`padding: 11px 14px; margin-bottom: 0;`) và `table.acc-table th, td` (`padding: 6px 10px;`).
    - `.qbar-wrap`: `width: 100%; min-width: 136px; max-width: 260px;` để co giãn linh hoạt trên mọi độ rộng màn hình, triệt tiêu thanh cuộn ngang làm khuất cụm nút `Thao tác`.
  - **Chuẩn hóa Hệ thống Thẻ Huy hiệu Cột "Gói" (`AC-2`)**:
    - Thiết kế lớp `.tier-badge` đồng nhất (`min-width: 68px; height: 22px; border-radius: 6px; font-size: 11px; font-weight: 800; letter-spacing: 0.3px;`) với 4 biến thể sắc độ rõ nét, không dùng emoji vuông lệch màu:
      - `.tier-ultra` (`✦ ULTRA`) — Tím thạch anh nổi bật.
      - `.tier-pro` (`● PRO`) — Xanh lam sáng chuẩn xác (thay thế chữ `PRO` trơn thiếu khung trước đây).
      - `.tier-trial` (`◐ TRIAL`) — Vàng hổ phách gọn gàng đồng kích thước 68px (thay cho `PRO · TRIAL` quá dài).
      - `.tier-free` (`○ FREE`) — Xám trung tính sạch sẽ (bỏ hoàn toàn emoji mũi tên vuông xanh `⬇️` lệch tông).
  - **Tách bạch Cột "Gói" và Cột "Trạng thái" (`AC-3`)**:
    - Xóa huy hiệu lặp `⬇️ FREE` / `Jio/Trial` bên cạnh `⏸️ Đã tắt` ở cột `Trạng thái`.
    - Trên dòng `FREE` đang bật: hiển thị `⚪ Dự phòng Free` gọn nhẹ và ẩn dòng gợi ý `🛡️ Chưa khui tuần` không cần thiết.
    - Trên dòng `VerifyRequired`: ẩn dòng `0.0%/ngày` dư thừa, hiển thị `🔐 Cần Verify` rõ ràng ngay cả khi tài khoản đang tạm tắt, và điều chỉnh câu nhắc phù hợp theo gói.

## 2. Verification & Risks
- **Unit & Integration Tests (`go test ./...`)**:
  - `booster/internal/switcher/pro_trial_test.go`: Kiểm tra `TestVerifyRequired_PreservesPaidTierFromIneligibleTiers`.
  - `booster/internal/server/server_test.go`: Kiểm tra CSS full-width (`max-width: none`), lớp `.tier-badge`, `tier-pro`, `tier-ultra`, `tier-trial`, `tier-free`, và xác nhận không còn chuỗi `FREE ⬇️` lỗi thẩm mỹ.
