# Spec: Safe Idle-Gate Switch (Option B)
- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-29`

## Objective (What & Why)
- **What:** Protect active coding-agent turns and running command/test executions (`RAN`) from interruption when an account switch is triggered (automatically or manually), deferring switches until the agent reaches an idle state (`IDLE`), and permanently suppress automatic post-switch continuation prompt injection (`Continue if you still have unfinished work in progress...`).
- **Why:** Previously, switching accounts terminated active agent background processes mid-execution and injected a generic continuation prompt into recent chats—disrupting running commands/tests and spamming idle conversations.
- **Target Users:** Antigravity operators running automated tests, builds, or multi-step workflows alongside `AS_Auto_Switcher_Pro` and `AS-OAuth-Booster`.

## Boundaries
- **Always do:** Run automated tests before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`); test strictly against isolated temp directories/synthetic processes rather than terminating live user Antigravity sessions.
- **Ask first:** Changes that force-kill active user sessions or alter account token encryption formats.
- **Never do:** Bypass failing tests, modify unrelated existing binary patch sites, leave dangling test processes running, or emit unrequested continuation prompts after switching.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (No Continuation Prompt Dispatch):**
  - **Given** a patched application binary produced by the build pipeline,
  - **When** an account switch completes after being idle or deferred,
  - **Then** neither desktop nor CLI continuation handlers dispatch `"Continue if you still have unfinished work in progress. If all tasks are already completed, reply with: Currently there is no work to do."`, while switch completion records still finalize cleanly and the binary runs normally (`--version` / patched check).
- **AC-2 (Active `RAN` / Turn Detection):**
  - **Given** an active agent command execution (`RAN` child process) OR an active running conversation state marked not fully idle within the active session window,
  - **When** the idle detector polls workspace and process state,
  - **Then** it classifies the environment as **BUSY** with a human-readable reason, and does **not** misclassify permanent background host helpers or historical killed/idle records as active `RAN` work.
- **AC-3 (Deferral Gate While Busy -> Release on `IDLE`):**
  - **Given** an environment detected as **BUSY** (`RAN` command or turn running),
  - **When** the Safe Idle Gate evaluates state,
  - **Then** it holds the switch boundary lock so auto-switch (`<= 2%` quota or `429`) and manual clicks cannot terminate active processes mid-execution; and as soon as all `RAN` processes and turns transition to **IDLE**, the gate releases the switch lock promptly without dropping future `[Cần OAuth]` flows.
- **AC-4 (Observability & Control API / UI):**
  - **Given** the Booster local server is running,
  - **When** a client queries `/api/status` or interacts with `/api/idle-gate` (or opens the web dashboard),
  - **Then** the response includes live Safe Idle-Gate status (`enabled`, `busy`, `reason`, `gate_locked`, `active_ran_count`, `active_turn_count`, `deferred_events`), and toggling safe-gate protection updates runtime behavior without restarting the app.
- **AC-5 (Launcher Coordination):**
  - **Given** the user launches `AS-Auto-Switcher.bat`,
  - **When** starting `AS-OAuth-Booster.exe` (Medium integrity) and `AS_Auto_Switcher_Pro.exe` (High integrity),
  - **Then** the Booster starts prior to launching/elevating the Pro binary so shared synchronization boundaries are initialized consistently without privilege lockouts.

## Clarifications & Open Questions
- None blocking: Option B (`Safe Idle-Gate Switch` + suppression of `"Continue if you still have unfinished work..."`) was explicitly selected by the user; fail-closed safety guarantees no `RAN` interruption and fail-open behavior when safe-gate is explicitly disabled by the operator.
