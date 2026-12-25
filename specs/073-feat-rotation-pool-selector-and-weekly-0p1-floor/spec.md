# Spec: Rotation Pool Selector and Weekly 0.1% Threshold Floor
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-25`

## Objective (What & Why)
- **What:** (1) Bổ sung ô chọn **Model xoay** trên Control Center để người dùng chủ động chọn nhánh hạn mức điều khiển việc tự động luân chuyển: `Tự động (theo model IDE)`, `Gemini`, `Claude·GPT`, hoặc `Cả hai`, lưu qua trường `quota_pool_mode` có sẵn. (2) Hạ ngưỡng tối thiểu của **Tuần ≤** từ `1%` xuống `0.1%` (bước chỉnh `0.1%` khi dưới `1%`) xuyên suốt cấu hình, API và giao diện.
- **Why:** Backend đã hỗ trợ `QuotaPoolMode` nhưng UI không có điều khiển, nên người dùng không thể ép xoay theo Claude khi làm việc chủ yếu với Claude (hoặc ngược lại). Ngưỡng Tuần bị kẹp cứng `1%` khiến mỗi tài khoản bỏ phí tới ~1% hạn mức Tuần chưa vét.
- **Target Users:** Người dùng AGY Auto Switcher vận hành kho nhiều tài khoản muốn vét sâu hạn mức Tuần và chọn nhánh model xoay chủ động.

## Boundaries
- **Always do:** Giữ tương thích ngược cấu hình cũ (`quota_pool_mode` mặc định `auto`, `weekly_quota_threshold` cũ giữ nguyên giá trị); chạy toàn bộ kiểm thử; không khởi động lại `Antigravity.exe`.
- **Ask first:** Đổi định dạng `switcher_config.json` hoặc thêm thư viện.
- **Never do:** Cho phép ngưỡng Tuần `<= 0` (phải kẹp tối thiểu `0.001`), hay thay đổi ngưỡng tối thiểu `2%` của bình 5h.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Weekly 0.1% Floor in Config Store):** Given `ConfigStore.Update` nhận `WeeklyQuotaThreshold` = `0.003` / `0.001` / `0.0005` / `-0.25`, When chuẩn hóa cấu hình, Then giá trị `0.003` và `0.001` được giữ nguyên, còn `0.0005` và `-0.25` bị kẹp về `0.001`, và `EffectiveWeeklyThreshold()` trả về đúng `0.001` khi cấu hình `0.001`.
- **AC-2 (Weekly 0.1% Floor via HTTP API):** Given `POST /api/switcher/config` với `weekly_quota_threshold` = `0.002`, `0.0005`, hoặc `0`, When API áp dụng bản vá, Then giá trị lưu lần lượt là `0.002`, `0.001`, `0.001` (không bị đẩy lên `0.01`).
- **AC-3 (Rotation Pool Selector via API & UI):** Given Control Center, When người dùng mở trang và chọn **Model xoay**, Then HTML chứa ô chọn `id="cfgPoolMode"` với các giá trị `auto`, `gemini`, `claude`, `both`, payload lưu gửi `quota_pool_mode`, và `POST /api/switcher/config` với `{"quota_pool_mode":"claude"}` trả về `quota_pool_mode == "claude"` đồng thời `/api/status` phản ánh `effective_pool == "claude"`.
- **AC-4 (Weekly Input Allows 0.1%):** Given ô nhập `#cfgWeeklyThresholdPct`, When người dùng nhập hoặc bấm `−` xuống dưới `1%`, Then ô nhập cho phép `min="0.1"` với `step="0.1"`, bước `−/+` tự chuyển sang `0.1%` khi giá trị `≤ 1%`, và payload gửi `weekly_quota_threshold` tối thiểu `0.001`.

## Clarifications & Open Questions
- [x] Clarified: Giữ thêm tùy chọn `Tự động` (mặc định hiện tại, theo model đang dùng trong IDE) và `Cả hai` bên cạnh `Gemini` / `Claude·GPT` vì backend `ResolveEffectivePool` đã hỗ trợ sẵn cả 4 chế độ; ngưỡng tối thiểu mới là `0.1%` (`0.001`).
