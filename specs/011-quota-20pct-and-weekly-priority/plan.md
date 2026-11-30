# Plan: 20% Proactive Quota Threshold, High Weekly+5h Priority & Credits Fast-Unlock

- **Spec:** [spec.md](./spec.md)

## Technical Architecture & Code Reuse
1. **Desktop Binary Patches (`booster/internal/guiwatch/patcher.go`):**
   - Update `QuotaDepleteThreshold20Pct` at `.rdata` VA `0x1413A93E0`: `7b14ae47e17a943f` (`0.02`) -> `9a9999999999c93f` (`0.20`), and update diagnostic text patch `"<= 2%"` -> `"<=20%"`.
   - Add **Site 18** (`PreferHighWeeklyQuotaDesc`, `0x1409EA26F` inside `SortCandidatesBurnDownWithTier.func1`): flip `660f2eca0f97c0` (`ucomisd xmm1, xmm2; seta al` = `Weekly ASC`) to `660f2ed10f97c0` (`ucomisd xmm2, xmm1; seta al` = `Weekly DESC`), preserving existing `0x1409EA23D` (`660f2ed10f97c0` = `5h DESC`).

2. **Live Credits Telemetry & Transcript Quota-Stall Signal (`booster/internal/idlegate/ls_rpc.go`, `detector.go`, `detector_windows.go`):**
   - Add `UserQuotaCreditsSummary` and `QueryUserStatusSummaryRPC` calling `/exa.language_server_pb.LanguageServerService/GetUserStatus`; implement `QueryUserStatusRPC` via `QueryUserStatusSummaryRPC` to avoid duplicate RPC/JSON code.
   - Add `QueryDefaultUserStatusSummary()` in `detector_windows.go` reusing `DefaultDaemonDir()`, `ParseLiveDaemonHubs`, and `IsProcessAlive`.
   - Refactor `InspectBrainMidTurnTurns` to wrap `InspectBrainTurnActivity` which also returns `quotaStalled` when recent `ERROR_MESSAGE` matches AI credits/quota strings (`ai credits balance is too low`, `too low to continue`, `resource_exhausted`, `quota exhausted`, `429`).

3. **Instant Quota-Stalled Unlock & `/api/status` Exposure (`booster/internal/idlegate/gate.go`, `booster/internal/server/server.go`, `booster/cmd/as-oauth-booster/main.go`):**
   - Add `QuotaStalled bool` to `idlegate.State` and release the named mutex immediately in `Gate.EvaluateOnce` when `st.QuotaStalled` is true (`!st.Busy`).
   - Add optional `WithCreditsQuerier` on `server.Server` (`SetCreditsQuerier`) so `/api/status` exposes `credits_status` (`email`, `available_prompt_credits`, `available_flow_credits`, `min_model_fraction`, `low_credits_warning`), wired to `idlegate.QueryDefaultUserStatusSummary` in `main.go`.
