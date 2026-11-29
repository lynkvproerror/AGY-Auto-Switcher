# Plan: Safe Idle-Gate Switch (Option B)

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Pure Go `1.25.7` standard library (`booster/go.mod`, zero external dependencies) + Windows system DLLs (`kernel32.dll`, `winsqlite3.dll`) via `syscall.NewLazySystemDLL`.
- **Existing Modules to Reuse:**
  - `booster/internal/guiwatch/patcher.go`: `vaToFileOffset`, `mustHex`, `BuildProBinary`, `IsFullyPatchedProBinary` (already patches Sites 1–5 safely and idempotently).
  - `booster/internal/guiwatch/watcher.go`: `TimelineWatcher` event callback & `switch_timeline/*.log` observer (note `[Cần OAuth]` flow reads `SWITCH_START`, which only triggers when `!HasAuthenticatedAccount`, completely independent when Idle Gate is idle).
  - `booster/internal/server/server.go` + `booster/internal/server/ui/index.html`: Existing local HTTP dashboard (`127.0.0.1:18990`) and `/api/status` polling pattern.
  - Target Pro binary mutex contract (verified at `switch_gate.go:113` / `0x1409e2ba0` & `lock_windows.go`): `Local\AntigravitySwitch_CallerBoundary_<SanitizedUsername>` (`\` and `/` replaced with `_`, trimmed).

## Architecture & Data Model
1. **Continuation Prompt Suppression (`booster/internal/guiwatch/patcher.go`):**
   - **Site 6 (`skipDesktopDispatchVA = 0x1406275E3`, in `SwitchAccountWithOptions`):** Replace `75 07` (`jne +7`) with `90 90` (`nop; nop`), forcing unconditional fall-through to `xor edx, edx; jmp 0x1406277FE` (`RecordSwitchCompleted`) so `continuation.(*Service).Dispatch` is never invoked on Desktop switch while completion bookkeeping stays intact.
   - **Site 7 (`skipCliRelaunchVA = 0x1405DEA52`, in `clireloader.RelaunchAndContinue`):** Right after `*RelaunchResult` is initialized at `[rsp+1F8h]` and before thread iteration, replace the 8-byte `lea rdi, [rsp+7B0h]` (`48 8d bc 24 b0 07 00 00`) with `e9 ce 13 00 00 90 90 90` (`jmp 0x1405DFE25; nop; nop; nop`), jumping cleanly to the zero-thread return epilogue so all 4 `RelaunchAndContinue` call sites receive an empty `*RelaunchResult` (`err=nil`) without injecting `"Continue if you still have unfinished work..."`.
2. **Active `RAN` & Conversation Turn Detector (`booster/internal/idlegate/detector.go`, `detector_windows.go`):**
   - **Process Tree Signal (`CreateToolhelp32Snapshot`):** Enumerate running processes in `< 2ms`; locate `language_server*.exe` ancestors and inspect descendants. Ignore permanent console/sidecar helpers (`conhost.exe`, and cached `cmd.exe`/`node.exe` processes whose command line contains `sidecar_sdk`, `mcp`, or `language_server`). Count active transient command/build/test runners (`pwsh.exe`, `powershell.exe`, `cmd.exe` non-sidecar, `bash.exe`, `sh.exe`, `python*.exe`, `go.exe`, `node.exe` non-sidecar, `npm.exe`, `pytest.exe`, `cargo.exe`, `rustc.exe`, etc.).
   - **Conversation DB Signal (`winsqlite3.dll` read-only on `%USERPROFILE%\.gemini\antigravity\conversation_summaries.db`):** Query `status = 'CASCADE_RUN_STATUS_RUNNING' AND not_fully_idle = 1 AND killed = 0` modified within an active freshness window (e.g. `last_modified_time >= now - 10m`) using `SQLITE_OPEN_READONLY | SQLITE_OPEN_URI` so WAL updates are visible with zero lock contention.
   - Aggregate both signals into immutable `State { Enabled, Busy, Reason, GateLocked, ActiveRanPIDs, ActiveTurnCount, DeferredEvents, MutexError, LastTransitionAt, CheckedAt }`.
3. **Safe Switch Gate Coordinator (`booster/internal/idlegate/gate.go`, `mutex_windows.go`):**
   - Mutex name matches target Pro binary: `Local\AntigravitySwitch_CallerBoundary_<SanitizedUsername>`.
   - On `Start()`: pre-create/open mutex at Medium IL (before Pro launches Elevated) and release immediately if not currently busy.
   - Poll interval `500ms` (with optional hysteresis debounce `1s` after returning IDLE? No extra stall needed — 1s or 0s configurable; default `1s` stabilization on `BUSY -> IDLE` before releasing mutex avoids switching cleanly between back-to-back tool steps of one turn!).
   - Acquire mutex ONLY when `Enabled && Busy`; release immediately when `!Enabled || !Busy || ctx.Done()`.
   - Record transition events into `DeferredEvents` buffer (latest 20 transitions).
4. **Server & Dashboard Integration (`booster/internal/server/server.go`, `ui/index.html`, `cmd/as-oauth-booster/main.go`, `AS-Auto-Switcher.bat`):**
   - `Server` exposes optional `SetIdleGate(*idlegate.Gate)` (backward-compatible `New(store, flow, opener)` signature preserved!).
   - `/api/status` appends `"idle_gate": s.idleGate.Status()`.
   - `POST /api/idle-gate` accepts `{"enabled": bool}` and returns updated status (`400` on bad JSON, `503` if gate uninitialized).
   - `index.html` adds a live **Safe Idle-Gate Switch** status card (`BUSY / IDLE`, active `RAN` count, lock status, pause/resume toggle, recent deferral log).
   - `AS-Auto-Switcher.bat` launches `AS-OAuth-Booster.exe --production --no-browser` *before* starting/elevating `AS_Auto_Switcher_Pro.exe` so the shared mutex is created at Medium IL and accessible to both processes.

## API / Interface Contracts
- `GET /api/status` — `200 OK` includes `"idle_gate": { "enabled": bool, "busy": bool, "gate_locked": bool, "reason": string, "active_ran_count": int, "active_ran_pids": []uint32, "active_turn_count": int, "mutex_name": string, "mutex_error": string, "deferred_events": []TransitionEvent }`
- `POST /api/idle-gate` — Request `{ "enabled": bool }` | Response `200 OK` updated gate status | Errors `400`, `405`, `503`

## Commands & Verification Strategy
- **Build:** `cd <repo-root>\booster && go build -o ..\AS-OAuth-Booster.exe .\cmd\as-oauth-booster`
- **Test:** `cd <repo-root>\booster && go test -v -count=1 ./...`
- **Prepare Pro Binary:** `..\AS-OAuth-Booster.exe --production --prepare-pro`
- **Verifier Checks:** `AS_Auto_Switcher_Pro.exe --version`, PowerShell AST check on `AS-Auto-Switcher.bat`, joint sandbox E2E, `sdd_helper.py audit`.

## Risks & Mitigations
- **Risk 1 (Medium vs High Integrity Mutex Lockout):** If `AS_Auto_Switcher_Pro.exe` (High IL) creates the named mutex before `AS-OAuth-Booster.exe` (Medium IL), Medium could get `ACCESS_DENIED`.
  - *Mitigation:* `AS-Auto-Switcher.bat` starts `AS-OAuth-Booster.exe` first to pre-create the mutex at Medium IL; Booster surfaces any `mutex_error` loudly in `/api/status` and UI instead of swallowing it.
- **Risk 2 (Inter-step `IDLE` flicker between LLM turn steps):** Between a quick `RAN` command ending and the next step starting in the same turn, child PID briefly vanishes.
  - *Mitigation:* Combine BOTH process-tree check AND `conversation_summaries.db` `CASCADE_RUN_STATUS_RUNNING` (`not_fully_idle=1`), plus a `1.5s` `releaseDebounce` when transitioning `BUSY -> IDLE`.
- **Risk 3 (Stale `RUNNING` row after crash):** A closed/crashed conversation might leave `status='CASCADE_RUN_STATUS_RUNNING'` forever.
  - *Mitigation:* Require DB rows to match `last_modified_time` within `15m` OR have an active `RAN` child process alive (so long-running >15m commands still hold the gate via process tree!).
