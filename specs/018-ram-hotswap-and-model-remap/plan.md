# Implementation Plan: Zero-Restart RAM Hot-Swap, Prompt Deduplication & Cross-Cohort Model Remapping

## 1. Architecture & Reusable Assets
- **`booster/internal/idlegate/ls_rpc.go`:**
  - Add `HasAuthTokenRPC(ctx, baseURL, csrfToken)` and `GetAuthStatusRPC(ctx, baseURL, csrfToken)` Connect-RPC helpers.
  - Enhance `QueryModelCatalogRPC` to respect `"disabled": true` and populate semantic tier-matched codename aliases (`gemini-4-{carbon,hydrogen,argon,neon}-{low,medium,high,xhigh}`).
  - Add `DetectRecentTrajectoryErrorRPC(ctx, baseURL, csrfToken, cascadeID, since)` querying tail steps via `GetCascadeTrajectorySteps` (`startStepIndex`/`endStepIndex` or slice) to spot post-switch `CORTEX_STEP_TYPE_ERROR_MESSAGE` (`unknown model key`, `model not found`, `terminated due to error`, `quota` / `429`).
- **`booster/internal/switcher/wincred_windows.go`:**
  - Add `TryHotSwapLanguageServer(ctx, targetEmail) (string, bool, error)` and sync `~/.gemini/jetski-standalone-oauth-token` (when `.gemini` exists) alongside WinCred `gemini:antigravity`. Call `HasAuthTokenRPC` + `GetAuthStatusRPC` on live hubs and poll `QueryUserStatusRPC` up to `4s` on the existing PID; return `(verifiedEmail, true, nil)` on success or `("", false, err)` to trigger fallback recycle.
- **`booster/internal/switcher/engine.go`:**
  - Add optional `HotSwapLS func(ctx, targetEmail) (string, bool, error)` and `OnHotSwitched func(targetEmail)` to `EngineDeps` (defaulting `HotSwapLS` to `TryHotSwapLanguageServer` in `NewEngine`).
  - In `executePreparedSwitchLocked`, attempt `HotSwapLS` first; log `HOT_SWAP_RAM` on success and skip `KILL_LS` + pre-switch prompt snapshot when `HotSwapLS` succeeds in RAM, invoking `OnHotSwitched` (or only `OnSwitched` on `KILL_LS`).
- **`booster/internal/guiwatch/continuity.go`:**
  - Fix `resumeAndVerifyThreadWakeup` so an accepted `HTTP 200` (`err == nil`) NEVER dispatches a 2nd duplicate prompt.
  - Add `HandleHotSwapTransition(ctx, targetEmail)` (monitors post-swap for error states only, zero prompt injection into healthy sessions) and `ScanPostSwitchErrorThreads` inside `HandleSwitchTransitionWithThreads` so any post-switch `unknown model key` / `terminated due to error` thread (even absent from pre-switch snapshot) is auto-recovered with its remapped model ID.
- **`booster/cmd/as-oauth-booster/main.go`:**
  - Wire `OnHotSwitched: func(targetEmail string) { go continuityCoord.HandleHotSwapTransition(watchCtx, targetEmail) }`.

## 2. File Touch List (`<= 5` production files)
1. `booster/internal/idlegate/ls_rpc.go`
2. `booster/internal/switcher/wincred_windows.go`
3. `booster/internal/switcher/engine.go`
4. `booster/internal/guiwatch/continuity.go`
5. `booster/cmd/as-oauth-booster/main.go`
6. Tests: `ls_rpc_test.go`, `continuity_test.go`, `switcher_test.go`

## 3. Verification
- TDD RED -> GREEN tests for all 4 ACs (`go test -count=1 ./...`), `sdd_helper.py audit` (`6/6`), `git push origin main`, and live hot-swap deployment verification.
