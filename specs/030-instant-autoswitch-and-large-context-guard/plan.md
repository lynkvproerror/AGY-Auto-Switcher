# Plan: Instant Autoswitch And Large Context Guard

- **Profile:** `fullstack`

## Existing Assets to Reuse (Verified via CodeGraph / GitNexus / Repo)
- **Stack & Libraries:** Go 1.24+ standard library (`os`, `io`, `path/filepath`, `encoding/json`, `sync`, `time`). Zero external dependencies.
- **Existing Modules / Schemas:**
  - `booster/internal/idlegate/ls_rpc.go`: `DefaultBrainDir()` and trajectory helpers.
  - `booster/internal/switcher/engine.go`: `Engine`, `EngineDeps`, `TriggerAutoSwitch`, `executePreparedSwitchLocked`, `EvaluateAutoSwitchTriggerWithCounts`, `ComputeAdaptiveSwitchPlan`, `Run`.
  - `booster/internal/switcher/quota.go`: `QuotaStore.Get` for canonical Cloud Code fractions.

## Architecture & Data Model
1. **Fast Tail-Only Active Context Token Reader (`booster/internal/idlegate/context_tokens.go`):**
   - `QueryMaxActiveContextTokens(brainDir string, maxAge time.Duration) int`:
     - Lists `<brainDir>/<conv-id>/.system_generated/logs/transcript.jsonl` modified within `maxAge` (`15m`).
     - Seeks to the last `16 KB` of each file, parses `"type":"PLANNER_RESPONSE"` lines from newest to oldest, and computes `input_tokens + cache_read_tokens`.
     - Returns the maximum token count across active conversations.
   - `QueryDefaultMaxActiveContextTokens() int`: cached wrapper (`10s` TTL mutex cache) over `DefaultBrainDir()` so `1.5s` engine ticks incur zero disk I/O overhead.
2. **Instant Hot-Swap Path in `TriggerAutoSwitch` (`booster/internal/switcher/engine.go`):**
   - When `e.deps.HotSwapLS != nil`: skip the pre-switch `IdleGate.WaitUntilIdle` block in `TriggerAutoSwitch` and enter `executePreparedSwitchLocked` immediately so `HotSwapLS` completes in `~1.2s` even while `FL64.exe` / long daemon tasks hold `IdleGate` busy.
   - If `HotSwapLS` returns `swapped == false` inside `executePreparedSwitchLocked` (`mode == "auto"`), run bounded `IdleGate.WaitUntilIdle` + `waitOptimalSwitchBoundary` right before `RecycleLSWithReassert`, using `e.realActivePoolFraction(sum)` (true minimum of Cloud Code `QuotaStore` and live summary) instead of stale `sum.ActiveModelFraction`.
   - When `e.deps.HotSwapLS == nil` (legacy `RecycleLS`-only configurations/tests), preserve existing pre-switch `WaitUntilIdle` behavior.
3. **Large-Context Surge Headroom & Busy-Aware Polling (`booster/internal/switcher/engine.go`):**
   - `ComputeContextTokenHeadroom(maxPromptTokens int) (extraHeadroom float64, minThreshold float64, minDrainFloor float64)`:
     - `< 150,000`: `(0, 0, 0.06)`
     - `150,000 .. 299,999`: `(+0.05, 0.15, 0.12)`
     - `>= 300,000`: `(+0.10, 0.20, 0.15)`
   - Wire `EngineDeps.QueryMaxContextTokens func() int` into `EvaluateAutoSwitchTriggerWithContext` (preserving backward-compatible `EvaluateAutoSwitchTrigger` & `EvaluateAutoSwitchTriggerWithCounts` signatures).
   - In `Engine.Run`: compute `idleNow` before active-account polling; use `8s` active poll interval + `12s` post-switch guard when `!idleNow` (`25s` / `30s` when `idleNow`).

## API / Interface Contracts
- Internal Go API extensions (100% backward-compatible with existing HTTP endpoints & tests):
  - `idlegate.QueryMaxActiveContextTokens(brainDir string, maxAge time.Duration) int`
  - `switcher.ComputeContextTokenHeadroom(maxPromptTokens int) (float64, float64, float64)`
  - `switcher.EvaluateAutoSwitchTriggerWithContext(..., maxPromptTokens int) (string, string)`

## Commands & Verification Strategy
- **Build / Typecheck:** `cd booster && go build -ldflags="-s -w" -o ../AGY-OAuth-Booster.exe ./cmd/as-oauth-booster`
- **Test:** `cd booster && go test ./...`
- **Lint:** `cd booster && go vet -unsafeptr=false ./...`

## Risks & Mitigations
- **Risk:** Large `transcript.jsonl` files (50MB+) slowing down token inspection.
  - **Mitigation:** `os.File.Seek(-16384, io.SeekEnd)` reads at most `16 KB` per active conversation, cached for `10s`.
- **Risk:** Breaking fallback `RecycleLS` safety when `HotSwapLS` fails while subagents run.
  - **Mitigation:** `executePreparedSwitchLocked` still enforces bounded `IdleGate` + `waitOptimalSwitchBoundary` inside `if !hotSwapped` before touching `language_server.exe`.
