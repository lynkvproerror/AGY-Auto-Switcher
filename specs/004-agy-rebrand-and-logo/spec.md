# Spec: AGY Rebrand, Custom Logo & Clean GitHub Export
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-29`

## Objective (What & Why)
- **What:** Rebrand the toolset, launcher, documentation, web dashboard, and patched desktop executable from "AS Auto Switcher" / "AS OAuth Booster" to **AGY Auto Switcher** / **AGY OAuth Booster** with a new custom geometric AGY emblem across all UI/icon sizes (`16`–`256` px, `.svg`, `.png`, `.ico`), and publish the sanitized source repository cleanly to GitHub with zero personal account data or binaries.
- **Why:** Align product naming and visual identity cleanly across desktop, taskbar, web dashboard, and public GitHub source tree without leaking user credentials, tokens, or emails.
- **Target Users:** Antigravity operators and repository contributors cloning/building **AGY Auto Switcher**.

## Boundaries
- **Always do:** Preserve compatibility with Windows switch boundary synchronization and stock PE patching; scrub all real personal emails/paths/tokens from tracked files; run full Go test suite after edits.
- **Ask first:** Changes that force-push unrelated branches or expose local `.env`/stores.
- **Never do:** Stage or push `.exe`/`.msi`, `accounts_store/`, `release_pkg/`, `logs/`, real OAuth credentials, or personal email addresses.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (AGY Binary Branding & Embedded Multi-Size Logo Patch):**
  - **Given** a stock binary input,
  - **When** the patcher builds the Pro executable,
  - **Then** all desktop UI `app_title` JSON entries, window-title strings, embedded `.data` icon slots (`16, 24, 32, 48, 64, 128, 256`), and Windows PE `.rsrc` icon slots are replaced cleanly with **AGY Auto Switcher** branding and the custom AGY logo, while passing `IsFullyPatchedProBinary` and `--version`.
- **AC-2 (Booster UI, Launcher & Source Rebranding):**
  - **Given** the Booster backend, embedded web dashboard (`index.html`), OAuth callback template, and Windows batch launcher (`AGY-Auto-Switcher.bat`),
  - **When** compiled or opened by the user,
  - **Then** titles, headers, favicon, SVG logo, and launcher messages consistently display **AGY Auto Switcher** / **AGY OAuth Booster**.
- **AC-3 (Zero-PII Clean GitHub Repository Export):**
  - **Given** the local workspace containing real stores (`accounts_store/`, `release_pkg/`, `logs/`) and local test fixtures,
  - **When** `.gitignore` rules, test-fixture scrubbing, initial commit, and `git push` execute targeting the GitHub remote,
  - **Then** the pushed commit history contains **zero** real user emails, **zero** real tokens, **zero** local user directory paths (`C:\Users\<USER>`), and **zero** `.exe`/`.msi` binaries.

## Clarifications & Open Questions
- Resolved via operator confirmation: self-designed geometric **AGY** lightning/switch-orbit icon (dark slate-violet + cyan gradient), full clean source push excluding binaries and personal stores.
