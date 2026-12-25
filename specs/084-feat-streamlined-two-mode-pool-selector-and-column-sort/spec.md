# Feature Specification: Streamlined 2-Mode Rotation Architecture (Option A) & Interactive Column Sort (`084`)

- **Status:** `completed`

## 1. Overview (What & Why)
- **What:**
  1. **Streamline `#cfgPoolMode` (`🎯 Chế độ xoay`) from 5 overlapping options down to 2 core architectural modes (Option A):**
     - **`🔀 Tách riêng 2 luồng (Khuyên dùng)`** (`value="split"`): Gemini (`✦ Luồng Gemini` on IDE) and Claude·GPT (`◆ Luồng Claude·GPT` via proxy) operate on 2 independent slots. Covers single-model usage (idle stream stays untouched), parallel multi-agent/subagent dual-model bursts (zero ping-pong), asymmetric exhaustion (`100%` Gem + `0%` Claude), and `FREE / PLUS / TRIAL` accounts on the Gemini stream.
     - **`🔗 Gộp chung 1 tài khoản (Theo IDE)`** (`value="auto"`): Unifies `auto` + `both` into a single 1-account mode where all IDE requests share one email and `ResolveRuntimeEffectivePool` automatically adapts to Gemini, Claude·GPT, or concurrent Gemini+Claude usage.
  2. **Production one-time default upgrade (`ConfigStore.EnsureRecommendedSplitDefault`):**
     - Upgrade production `switcher_config.json` once (`PoolModeV2Migrated`) from legacy `"auto"` / `"both"` to `"split"` (`🔀 Tách riêng 2 luồng (Khuyên dùng)`), while preserving 100% backward compatibility at the API/backend level for `"auto"`, `"split"`, `"gemini"`, `"claude"`, and `"both"`, and honoring any subsequent user switch back to `"auto"`.
  3. **Interactive Table Column Sort (`#thSortGemini` & `#thSortClaude`) in `booster/internal/server/ui/index.html`:**
     - Allow clicking the `Gemini (Tuần / 5h)` or `Claude·GPT (Tuần / 5h)` column header in `#accountsTable` to toggle visual table sorting by that column's remaining quota (with active indicator & `#rankingDescLabel` status, and clean loading-empty-error table states when 0 accounts exist) without mutating the backend routing mode.
- **Why:**
  - The previous 5-item `#cfgPoolMode` mixed routing architecture (`split` vs shared 1-account) with single-column filters (`gemini`, `claude`) and an obsolete `both` mode that wasted single-branch quota and excluded `FREE` accounts. Option A eliminates redundancy and confusion while keeping full flexibility.

## 2. Acceptance Criteria (BDD: Given / When / Then)
- **AC-1 (Streamlined 2-Option `#cfgPoolMode` UI & Zero-Clobber Legacy API Compatibility):**
  - **Given** the Control Center dashboard at `GET /`
  - **When** `#cfgPoolMode` renders in browser DOM
  - **Then** `#cfgPoolMode` contains only the 2 core options (`value="split"` `🔀 Tách riêng 2 luồng` first/recommended, and `value="auto"` `🔗 Gộp chung 1 tài khoản`), removes redundant `<option value="both">`, `<option value="gemini">`, `<option value="claude">` from the dropdown, still accepts all 5 modes over `POST /api/switcher/config` for backward compatibility, and never clobbers an API-configured legacy `quota_pool_mode` during unrelated threshold stepper saves unless the user explicitly changes `#cfgPoolMode`.
- **AC-2 (One-Time Production Upgrade to Recommended `split` Mode):**
  - **Given** a production `switcher_config.json` with `pool_mode_v2_migrated == false` and `quota_pool_mode` equal to `"auto"` or `"both"`
  - **When** `EnsureRecommendedSplitDefault()` runs on daemon startup
  - **Then** `quota_pool_mode` upgrades to `"split"` with `pool_mode_v2_migrated = true` persisted to disk; if the user later selects `"auto"`, subsequent startups preserve `"auto"` without re-overwriting.
- **AC-3 (Interactive `Gemini` / `Claude·GPT` Table Column Sort & Loading-Empty-Error Safety):**
  - **Given** the `#accountsTable` in the dashboard UI (across populated, loading, empty, and error states)
  - **When** the user clicks `#thSortGemini` or `#thSortClaude` (and clicks again to reset)
  - **Then** standby rows re-order immediately by the clicked column's quota (keeping active stream rows pinned at the top, updating header sort badge `▼` and `#rankingDescLabel`), clicking the active header again restores default smart ranking, and `sw.config.quota_pool_mode` is not mutated.

## 3. Edge Cases & Non-Goals
- **Edge Cases:**
  - `DefaultConfig().QuotaPoolMode` in Go unit-test struct initialization stays `PoolModeAuto` so all existing `internal/switcher` unit tests remain deterministic without behavioral drift; only `EnsureRecommendedSplitDefault()` (invoked by `cmd/as-oauth-booster/main.go`) performs the one-time production default migration.
  - Clicking column headers when `accounts` is empty (`0` rows) updates header state cleanly without JS errors.
- **Non-Goals:**
  - Removing backend support for `PoolModeGemini`, `PoolModeClaude`, or `PoolModeBoth` in `ResolveEffectivePool` or `POST /api/switcher/config`.
