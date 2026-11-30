# Spec: Pure-Go Standalone Account Switcher & Dynamic Control Center

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-30`

## Objective (What & Why)
- **What:** Replace the legacy closed-source desktop binary and all binary hex-patching routines with a 100% native Go account-switching engine, candidate quota manager, composite credential writer, dynamic configuration store, and full-featured Control Center dashboard.
- **Why:** Maintaining binary patches (`DecodeString` / hardcoded offsets) against an external executable is brittle and opaque; moving all manual switching, automatic threshold switching, candidate ranking, and configuration into native source code eliminates every hardcoded hex patch while giving instant runtime control over thresholds and priorities.
- **Target Users:** Operators managing multiple accounts who want transparent, configurable, pure-code account switching without external binary dependencies or elevation prompts.

## Boundaries
- **Always do:** Preserve active agent task protection during automatic switches; allow manual switches immediately on operator command without busy-lock errors; prioritize highest weekly remaining quota then highest 5-hour remaining quota by default; verify with automated unit and integration tests.
- **Ask first:** Removing stored account files or modifying conversation history files.
- **Never do:** Use binary hex-patching (`DecodeString` of machine opcodes), commit personal emails or credentials, or terminate the main IDE window during account switches.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given the repository source code is audited, When searching for binary patching routines, hardcoded machine-code hex strings, or static hash prefixes, Then zero binary-patching files, opcode hex strings, or static hash prefixes remain and client OAuth parameters are discovered dynamically from the installed IDE environment via scope metadata and code co-location.
- **AC-2:** Given multiple enabled accounts with varying tier, weekly remaining quota, and 5-hour remaining quota, When the pure-code candidate ranker evaluates backup accounts under default priority, Then eligible accounts sort by tier first, highest weekly remaining quota second, and highest 5-hour remaining quota third, dynamically respecting runtime configuration changes.
- **AC-3:** Given an operator triggers an explicit manual switch to a target account (or smart-pick) even while an agent task holds the automatic-switch safety lock, When the native switch engine runs, Then it refreshes expiring credentials if needed, writes the composite OS and CLI credential stores with read-back verification, recycles only the background language service, verifies the new identity in memory, and triggers stalled-session continuity without any busy-gate error.
- **AC-4:** Given automatic switching is enabled with a dynamic threshold (defaulting to 20%) and the active account drops at or below the threshold or runs low on credits, When an agent task is running, Then the engine displays a calm waiting state (never a false failure banner), waits until the session becomes safe to switch, and automatically switches to the top-ranked candidate.
- **AC-5:** Given the Control Center dashboard and HTTP API are running, When the operator views accounts, edits the quota threshold or weekly-priority toggle, toggles an account on/off, refreshes quotas, or clicks manual switch, Then grouped weekly and 5-hour remaining percentages (including zero-exhausted buckets and separate model-family pools) display accurately and all configuration changes persist dynamically without recompiling.

## Clarifications & Open Questions
- Resolved: User explicitly selected Option 2 — build the complete Auto-Switch + Manual Switch engine in 100% Pure Go inside Booster and retire `AS_Auto_Switcher.exe` and binary patching completely.
