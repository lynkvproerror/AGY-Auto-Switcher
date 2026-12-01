# Plan: Deterministic Account Switching & Seamless Agent Continuity

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Go 1.24 standard library + Win32 `advapi32.dll` / `kernel32.dll` lazy syscalls in `booster/`.
- **Existing Modules / Schemas:**
  - `booster/internal/idlegate/ls_rpc.go` (`ParseLiveDaemonHubs`, `QueryCascadeTrajectoriesDetailedRPC`, `LoadTrajectoryRPC`, `SendUserCascadeMessageRPC`, `WaitForAccountEmailAcrossHubs`, `InspectBrainTurnActivity`)
  - `booster/internal/switcher/{wincred_windows.go,engine.go}` (`DefaultWriteCompositeCredentials`, `DefaultRecycleLanguageServer`, `Engine`)
  - `booster/internal/guiwatch/continuity.go` (`ContinuityCoordinator`, `activeThreadsSnapshot`)

## Architecture & Data Model
- **Composite Credential Writer & Deterministic LS Recycler (`booster/internal/switcher/wincred_windows.go`):**
  - Update `DefaultWriteCompositeCredentials` to emit `"auth_method": "consumer"` plus both nested `token.{access_token,refresh_token,token_type,expiry,expires_in}` and top-level `access_token`, `refresh_token`, `token_type`, `expiry`, `id_token_email`, `email`, `project_id`, `writer_id` (falling back to compact nested form if `> 2400` bytes so `CredWriteW` never exceeds `2560` bytes), verifying read-back across both `"gemini:antigravity"` and `"LegacyGeneric:target=gemini:antigravity"`, plus syncing CLI/jetski fallback token files when their parent directories exist.
  - Replace `DefaultRecycleLanguageServer` with `RecycleLanguageServerWithReassert(ctx, targetEmail, reassertCreds)`:
    1. **Remove `AuthLogoutRPC`** completely (preventing `language_server` from deleting `gemini:antigravity` after `WINCRED_WRITE`).
    2. Enumerate live `language_server*.exe` PIDs (`oldPIDs`), terminate via `OpenProcess(PROCESS_TERMINATE | SYNCHRONIZE)` + `TerminateProcess` + `WaitForSingleObject(3000ms)` so all old processes are guaranteed exited.
    3. Clean up all dead `hub_*.json` and `ls_*.json` files in `~/.gemini/antigravity/daemon/`.
    4. Execute `reassertCreds()` immediately after old processes exit so any shutdown token flush from the dying `language_server` is overwritten cleanly.
    5. Poll `WaitForAccountEmailAcrossHubsExcluding(ctx, daemonDir, isAlive, oldPIDs, targetEmail, 350ms)` — if a newly spawned hub (`!oldPIDs[pid]`) reports a non-empty stale email for `>= 3` consecutive polls, automatically execute one self-healing re-write + re-kill + wait cycle!
- **Pre-Switch Thread Snapshot, Short Tool Grace Window & Candidate Failover (`booster/internal/switcher/engine.go`, `booster/internal/idlegate/ls_rpc.go`):**
  - Add `CapturePreSwitchSnapshot` (`booster/internal/guiwatch/continuity.go` + `idlegate/ls_rpc.go`): before killing `language_server`, query live hubs (`GetAllCascadeTrajectories` + `GetUserStatus` active model + supported model IDs) AND scan recent brain transcripts (`<= 15m`: mid-turn tool pause, quota/credits/stream error, or `ERROR_MESSAGE`), writing `<timestamp>_active_threads.json` to `HistoryDirs` and returning `[]ActiveThreadRecord`.
  - In `Engine.SwitchManual` & `Engine.TriggerAutoSwitch`:
    - Return immediate success no-op if `targetEmail == activeEmail`.
    - Wait up to `2.0s` if `IdleGate.Status().ActiveProcessCount > 0 && !QuotaStalled` so fast child commands (`git`, `go`) finish cleanly before recycling `language_server`.
    - Proactively refresh `AccessToken` when `time.Until(cred.Expiry) < 25*time.Minute` (falling back to cached valid `AccessToken` on transient network error, or failing over across top ranked candidates on smart-switch / auto-switch if a candidate's `RefreshToken` is revoked!).
    - Pass captured `[]ActiveThreadRecord` to `OnSwitched` / `ContinuityCoordinator.HandleSwitchTransitionWithThreads`.
- **Validated Continuation Dispatch (`booster/internal/guiwatch/continuity.go`, `booster/internal/idlegate/ls_rpc.go`):**
  - Add `SmartFocusConversationRPC` and `QuerySupportedModelIDsRPC` in `ls_rpc.go`.
  - Update `ContinuityCoordinator.HandleSwitchTransitionWithThreads` to merge in-memory pre-switch threads + latest disk snapshot, validate `th.Model` against the new account's supported `clientModelConfigs` (falling back to the new hub's `ActiveModelID` or `""`), call `SmartFocusConversationRPC` + `LoadTrajectoryRPC` + `SendUserCascadeMessageRPC` (with 1 retry after `1s` on transient hydration error), and log `DISPATCH_DONE`.

## API / Interface Contracts
- `POST /api/switcher/switch` — Request `{"email": "..."}` (or `{}` for smart-pick) | Response `SwitchResult` including `resumed_threads` / `snapshotted_threads` count.

## Commands & Verification Strategy
- **Build / Typecheck:** `cd booster && go build -o ..\AGY-OAuth-Booster.exe .\cmd\as-oauth-booster`
- **Test:** `cd booster && go test -v -count=1 ./...`
- **SDD Audit:** `python "%USERPROFILE%\.gemini\config\skills\spec-driven-development\scripts\sdd_helper.py" audit --dir "."`

## Risks & Mitigations
- **Self-interruption during current agent session:** Automated tests exercise the full switch, self-healing hub retry, and continuation pipeline against isolated `httptest` Connect-RPC hubs without killing the live host's `language_server.exe` mid-turn.
