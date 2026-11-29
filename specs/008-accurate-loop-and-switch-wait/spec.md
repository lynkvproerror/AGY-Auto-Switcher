# Spec: Accurate Executor Loop Check & AutoSwitch Gate Retry Expansion

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-29`

## Objective (What & Why)
- **What:** Fix the slow `1%` auto-switch delay & fallback congestion cleanly:
  1. **Expanded AutoSwitch Busy Retry Window (`3 -> 120` iterations = `240s`):** Expand `OnTelemetryUpdate`'s Safe Idle-Gate retry cap in `AGY_Auto_Switcher_Pro.exe` from `3 * 2s = 6s` to `120 * 2s = 240s`, allowing AutoSwitch to wait safely until an active `RAN`/chat turn finishes and then switch within `<= 2s` instead of aborting after `6s`.
  2. **Lightweight Unary LS-RPC Timeout (`1200ms`) Without Stream Contention:** Keep `QueryCascadeTrajectoriesRPC` purely unary (`GetAllCascadeTrajectories`) with a `1200ms` RPC budget (avoiding heavy `StreamAgentStateUpdates` rehydration locks on large trajectories) so `language_server_rpc` stays fast and reliable.
- **Why:** Previously, a dormant background conversation kept Safe Idle-Gate locked while `OnTelemetryUpdate` aborted its switch attempt after only 6 seconds of `ErrSwitchGateBusy`, leaving accounts sitting at `1%` until the next long telemetry cycle or forcing a manual switch.
- **Target Users:** AGY Auto Switcher operators relying on hands-free AutoSwitch (`<= 2%`) alongside Safe Idle-Gate protection.

## Boundaries
- **Always do:** Preserve fail-safe protection when `executorLoopStatus == CASCADE_RUN_STATUS_RUNNING` or when a `RAN` child process exists; preserve exit-on-cancel (`monitorCtx.Err()`, controller disabled, or manual switch active) inside the expanded retry loop; pass `go test -v -count=1 ./...`.
- **Ask first:** Changing AutoSwitch threshold (`<= 2%`) or touching non-switcher Antigravity processes.
- **Never do:** Suppress active `RUNNING` turns just to switch faster; commit binaries or PII.

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Fast Unary `GetAllCascadeTrajectories` Without Stream Contention):** Given a live `language_server` hub answering `GetAllCascadeTrajectories`, when `defaultQueryLiveTurns` queries with a `1200ms` budget without opening heavy `StreamAgentStateUpdates` rehydration streams every poll tick, then `turn_source` remains `language_server_rpc` reliably with zero rehydration stall.
- **AC-2 (Extended Busy Retry Window in `patcher.go`):** Given stock `AS_Auto_Switcher.exe`, when `BuildProBinary` runs, then both retry limit instructions inside `_AutomationController_OnTelemetryUpdate_func1` (`0x1409E4919` and `0x1409E4963`) are updated from `cmp rcx, 3` (`0x03`) to `cmp rcx, 120` (`0x78`), bringing total verified patch sites idempotently from `16` to `18` (`11` code + `5` text/branding + `2` icon packs) while `--version` passes.

## Clarifications & Open Questions
- None blocking: both changes directly match verified disassembly (`0x1409E4919`, `0x1409E4963`) and observed live Connect-RPC behavior (`StreamAgentStateUpdates`).
