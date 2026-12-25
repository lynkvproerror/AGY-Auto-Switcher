# Plan: Split Stream Highlight and Pool Mode Definitions

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Control Center HTML/JS nhúng (`booster/internal/server/ui/index.html`), kiểm thử chuỗi HTML + CDP trong `server_test.go` — 0 thư viện mới.
- **Existing Modules / Helpers:** `refreshStatus()`, `#activeQuotaPills` + `.mini-qpill`, `quotaPctValue`, `formatQuotaPct`, `barColor`, `isFreeWeeklyOnlyGeminiJs`, `canonicalTierGroupJs`, chữ ký `sig` của bảng, `gemCellHtml` / `claudeCellHtml`, `#cfgPoolMode`, `sw.proxy_stats.claude_target_email`, `sw.config.quota_pool_mode`.

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):** Chuỗi `Tuần x%` và `Giờ (5h) y%` vẫn xuất hiện trong `#activeQuotaPills`; nhãn bảng `Chạm ngưỡng 5h (Gemini)` / `Chạm ngưỡng Tuần (Gemini)` giữ nguyên ở chế độ auto; không có tràn ngang ở viewport 1120px / 680px.
- **Structural Changes (`index.html`):**
  1. CSS: `.stream-box`, `.stream-gem`, `.stream-cl`, `td.stream-gem-live`, `td.stream-cl-live`, `.stream-tag`, `tr.claude-stream-row`.
  2. Xóa `#splitClaudeTargetLabel`; `refreshStatus` tính `gemStreamEmail` / `claudeStreamEmail`, render 2 khối luồng trong `#activeQuotaPills`.
  3. Bảng: thêm class highlight cho ô Gemini / Claude theo luồng; `sig` thêm `streams`.
  4. Thêm `#poolModeHelp`, hằng `POOL_MODE_HELP`, hàm `renderPoolModeHelp(mode)`, `title` cho từng `<option>`.

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:** Trước: 1 dòng "đang dùng", nhãn Claude rời rạc, không có định nghĩa chế độ. Sau: 2 luồng tách bạch + highlight theo ô + định nghĩa hiển thị tại chỗ.
- **Rollback Plan:** `git revert` commit SDD 076 + `/api/daemon/restart`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`
- **Test:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./...`
- **Lint:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`

## Risks & Mitigations
- **Phá kiểm thử CDP hiện có:** giữ nguyên định dạng `Tuần` / `Giờ (5h)` và chạy toàn bộ `./internal/server`.
- **Tràn ngang do 2 khối luồng:** `flex-wrap` + `max-width` cho email, kiểm chứng bằng kiểm thử viewport sẵn có.
