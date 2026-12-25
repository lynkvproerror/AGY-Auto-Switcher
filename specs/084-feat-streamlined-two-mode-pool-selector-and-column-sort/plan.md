# Implementation Plan: Streamlined 2-Mode Rotation Architecture (Option A) & Interactive Column Sort (`084`)

## 1. Architecture & Reuse Survey
- **`booster/internal/switcher/config.go` & `booster/cmd/as-oauth-booster/main.go`:**
  - Add `PoolModeV2Migrated bool` (`json:"pool_mode_v2_migrated,omitempty"`) to `switcher.Config`.
  - Add `(cs *ConfigStore) EnsureRecommendedSplitDefault() (Config, bool)`: atomically upgrades `QuotaPoolMode` from `""` / `PoolModeAuto` / `PoolModeBoth` to `PoolModeSplit` once when `!PoolModeV2Migrated`, setting `PoolModeV2Migrated = true` and saving to disk.
  - Invoke `cfgStore.EnsureRecommendedSplitDefault()` on production startup in `booster/cmd/as-oauth-booster/main.go` right after `switcher.NewConfigStore(...)`.
- **`booster/internal/server/ui/index.html`:**
  - Update `#cfgPoolMode` label to `🎯 Chế độ xoay:` and render strictly 2 `<option>` entries:
    1. `<option value="split" selected>🔀 Tách riêng 2 luồng (Khuyên dùng)</option>`
    2. `<option value="auto">🔗 Gộp chung 1 tài khoản (Theo IDE)</option>`
  - Track `let serverQuotaPoolMode = 'split'` and `let poolModeEditedByUser = false`:
    - On `#cfgPoolMode` `change`, set `poolModeEditedByUser = true`.
    - In `refreshStatus()` config hydration: store `serverQuotaPoolMode = pm`, set `poolEl.value = (pm === 'split') ? 'split' : 'auto'`, and call `renderPoolModeHelp(pm)`.
    - In `saveSwitcherConfig()`: if `!poolModeEditedByUser && ['gemini', 'claude', 'both'].includes(serverQuotaPoolMode)`, send `quota_pool_mode: serverQuotaPoolMode` (zero clobber on legacy API configs during stepper clicks); otherwise send `poolModeVal` (`'split'` or `'auto'`).
  - Update `POOL_MODE_HELP` with concise, crystal-clear explanations for `split` and `auto` (and a graceful note when viewing a legacy API-locked `gemini`/`claude`/`both` config).
  - Add interactive column sort headers `#thSortGemini` and `#thSortClaude` (`toggleTableSortPool('gemini' | 'claude')`):
    - Maintain `let tableSortPool = ''` (`''` | `'gemini'` | `'claude'`), included in `lastTbodySignature` (`sig`) so clicking re-renders `accountsTbody` immediately (preserving loading-empty-error empty-table safety).
    - When `tableSortPool === 'gemini'` or `'claude'`, keep active stream rows (`a.is_active` or `isGemStreamRow` / `isClStreamRow` in split mode) pinned at top, then sort remaining rows by eligibility/status -> clicked pool's `5h` & `Weekly` quota (`compareRowsByColumnPool`), updating header `.th-sortable.is-sorted` indicator and `#rankingDescLabel`.

## 2. Verification Strategy
- TDD unit & Chromium CDP DOM tests in `booster/internal/switcher/primer_dual_5h_test.go` and `booster/internal/server/server_test.go` verifying:
  1. `EnsureRecommendedSplitDefault()` migrates `"auto"` / `"both"` -> `"split"` once and preserves subsequent `"auto"` user choice.
  2. Streamlined 2-option `#cfgPoolMode` HTML + legacy API backward compatibility + zero-clobber Chromium stepper test + interactive `#thSortGemini` / `#thSortClaude` column sorting & loading-empty-error DOM safety in real headless Chromium.
- Build & hot-swap live `AGY-OAuth-Booster.exe` and verify `/api/status` (`quota_pool_mode: "split"`) and live rendered HTML.
