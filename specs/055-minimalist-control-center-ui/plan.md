# Technical Plan: Minimalist Control Center UI

## 1. Existing Assets & Architecture Reuse
- **Embedded Control Center UI (`booster/internal/server/ui/index.html`):** Single-file vanilla HTML5/CSS3/JS dashboard embedded via `//go:embed ui/index.html` in `booster/internal/server/server.go`. Zero external dependencies, zero API changes needed.
- **Headless Chromium DOM & Responsive Test Harness (`booster/internal/server/server_test.go`):** Existing `miniCDPConn` tests verify DOM state synchronization, rapid tier chip clicks (`#tileAllowUltra/Pro/Trial/Free`, `#ttState*`, `#tierAllOffWarn`), 5h/Weekly threshold persistence (`#cfgThresholdPct`, `#cfgWeeklyThresholdPct`), and viewport clipping at `680px` and `430px`.

## 2. Four-Region Minimalist UI Refactoring (`index.html`)
1. **Header (`<header>` — `AC-1`):**
   - Remove `<p>` marketing subtitle under `<h1>`; keep single-row flex bar (`30x30` SVG icon + `<h1>⚡ AGY Auto Switcher</h1>` + compact `#engineStateBadge` pill + `#summaryBadge`).
   - Shorten right-side system chips: `#btnToggleAutostart` (`🚀 Cùng Win` / `⚪ Cùng Win` with full status tooltip) and `#btnHideToTray` (`📥 Khay`, `title="Thu xuống khay hệ thống"`).
2. **Active Account Card (`AC-2`):**
   - Shorten header action buttons: `#btnSmartSwitch` (`⚡ Đổi ngay`) and `#btnRefreshAllQuota` (`🔄 Làm mới`, `⏳ x/y...` while refreshing).
   - Replace the 2 stacked `.sys-row` cards with a single slim `.sys-strip` footer bar containing `#idleGateRow` (`#idleGateReasonText` compact 1-line summary + mini `#btnToggleIdleGate` `Tạm tắt` / `Bật lại`) on the left and `#uiSyncRow` (`#uiSyncDoneBadge` `⚡ IDE Sync ✓` quiet pill when connected, or `#uiSyncStatusText` + `#btnActivateUiSync` only when pending activation) on the right.
3. **Auto-Switch Config Card (`AC-3`):**
   - Make `#cfgSaveStateBadge` quiet/hidden (`opacity: 0`) at rest, appearing transiently (`saving` / `saved` / `err`) on config edits and auto-fading after `1.6s`.
   - Convert all 4 `.switch-tile` elements (`#tileAutoSwitch`, `#tilePreferUltra` `"💎 Ưu tiên gói Ultra"`, `#tileLastMileDrain`, `#tileAutoResume`) into compact 1-line rows (`padding: 5px 10px`, `.st-sub` removed and moved to `title` attributes).
   - Shorten `#tierAllowBar` label to `🎟️ Gói:`, hide `.tt-state` checkmark boxes visually (`display: none` while keeping `#ttState*` text updated for state/test introspection) so chips show `✦ ULTRA 2`, `● PRO 37`, `◐ TRIAL 0`, `○ FREE 0`.
   - Remove all 8 `.preset-chip` buttons (`10% 15% 20% 30%` and `1% 2% 5% 10%`) from `.cfg-param-bar` so `#cfgRankStrategy`, `#thresholdControlGroup` (`⏱️ Giờ (5h) ≤ [− % +]`), and `#weeklyThresholdControlGroup` (`📅 Tuần ≤ [− % +]`) sit cleanly on 1 horizontal row without clipping.
4. **Account List Toolbar & Unified Add-Account Drawer (`AC-4`):**
   - Shorten `#rankingDescLabel` to a concise 1-line summary.
   - Replace the 3 outer toolbar buttons with **1 unified `#btnAddAccountDrawer` (`➕ Thêm tài khoản`)** carrying a live candidate/pending badge (`#addDrawerBadge`) plus `#btnCleanup` (when `draftCount > 0`).
   - Move `#tabBtnOAuth` (`🔑 OAuth 1-Click` + `#oauthPendingBadge`), `#tabBtnImport` (`📥 Nạp Token`), and `#tabBtnScan` (`🔍 Quét Trình duyệt` + `#scanCandidateCount`) into a sleek segmented tab bar inside `#toolDrawer`'s `.drawer-head`. Clicking `#btnAddAccountDrawer` toggles `#toolDrawer` (defaulting to `'scan'` if actionable browser candidates > 0 and no pending OAuth, else `'oauth'`).

## 3. Verification Strategy
- **Unit & Headless Chromium DOM Tests (`go test -count=1 ./internal/server`):** Assert 0 `.preset-chip` buttons in HTML, 1 unified `#btnAddAccountDrawer` outside `#toolDrawer` with `#tabBtnOAuth`/`#tabBtnImport`/`#tabBtnScan` inside `#toolDrawer`, stepper button threshold updates, compact labels, and 0 horizontal overflow at `1120px`, `680px`, and `430px`.
- **Live Build, Hot-Deploy & Browser Visual QA:** Compile windowless `AGY-OAuth-Booster.exe`, hot-deploy via `\AGY-Auto-Switcher-Watchdog`, and capture a real screenshot of `http://127.0.0.1:18990/` to verify visual polish across all 4 panels.
