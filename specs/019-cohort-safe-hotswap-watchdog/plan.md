# Implementation Plan: Cohort-Safe Candidate Selection, StepOffset Error Detection, 90s Post-Switch Watchdog & Anti-Drift Guard

## 1. Architecture & Reusable Assets
- **`booster/internal/idlegate/ls_rpc.go`:**
  - Extend `UserQuotaCreditsSummary` with `SupportedModels []string` populated from enabled `ClientModelConfigs` in `QueryUserStatusSummaryRPC`.
  - Add `RefreshModelConfigDataRPC(ctx, baseURL, csrfToken)` calling `/exa.language_server_pb.LanguageServerService/GetCascadeModelConfigData` to force `CodeAssistClient` model catalog refresh during hot-swap.
  - Add `QueryActiveConversationModelsRPC(ctx, baseURL, csrfToken)` and `QueryDefaultActiveConversationModels()` inspecting active/recent root conversations via `GetCascadeTrajectorySteps` with `stepOffset = max(0, stepCount - 6)` to discover live `generatorModel` IDs (`MODEL_PLACEHOLDER_M427`, etc.).
  - Add `TrajectoryErrorDetail` + `DetectRecentTrajectoryErrorDetailRPC(ctx, baseURL, csrfToken, cascadeID, stepCount)` passing `"stepOffset": max(0, stepCount - 6)` (keeping `DetectRecentTrajectoryErrorRPC` as a backward-compatible wrapper), classifying `"requested entity was not found"` / `"not_found (code 404)"` / `"http 404 not found"` as `"model_mismatch"`, and extracting `FailedModel` + `CreatedAt` + `ErrorStepIndex`.
  - Add `ResolveAlternateModelExcluding(failedModel, modelSlug string, cat ModelCatalog) string` in `ls_rpc.go` that maps `failedModel` (via `ModelToLabel` / `modelSlug` thinking tier `low|medium|high|xhigh`) to an enabled sibling model strictly `!= failedModel`.
- **`booster/internal/switcher/sorter.go` & `booster/internal/switcher/quota.go`:**
  - Extend `AccountQuota` (and disk persistence in `quota.go`) with `SupportedModels []string` and `UnsupportedModels []string`, plus `QuotaStore.RecordUnsupportedModel(email, modelID)` and `UpdateFromLiveSummary` capture of `sum.SupportedModels`.
  - Add `AccountQuota.SupportsRequiredModels(required []string) (compatible bool, known bool)` and `RankCandidatesForPoolAndModels(...)` in `sorter.go` so accounts compatible with active `requiredModels` always outrank accounts known to lack/reject any active model.
- **`booster/internal/switcher/wincred_windows.go` & `booster/internal/switcher/engine.go`:**
  - In `DefaultTryHotSwapLanguageServer`, invoke `RefreshModelConfigDataRPC` alongside `HasAuthTokenRPC` + `GetAuthStatusRPC`, and invoke `DefaultPreSwapLogoutLanguageServer` (`AuthLogoutRPC`) immediately before writing WinCred to cancel stale `postAuthInit` / `RefreshingTokenSource` goroutines.
  - Add `DefaultReadWinCredAccessToken()` + `DefaultReadWinCredEmail()` (reading `gemini:antigravity` `id_token_email` from WinCred so `RefreshQuotas` token rotation never desyncs drift checks) and wire `PreSwapLogoutLS`, `QueryActiveModels`, and `ReadStoredEmail` into `EngineDeps`.
  - In `Engine`, pass active conversation models into candidate ranking; track `pinnedEmail` on credential write; in `Engine.Run`, heal in-RAM `onTokenRefreshed` drift when `sum.Email != pinnedEmail` while WinCred still holds `pinnedEmail`'s token by calling `HotSwapLS(ctx, pinnedEmail)` instead of triggering a bogus auto-switch.
- **`booster/internal/guiwatch/continuity.go` & `booster/cmd/as-oauth-booster/main.go`:**
  - Extend `ContinuityConfig` with `HotSwapWatchWindow` (default `90s`), `HotSwapWatchInterval` (default `3s`), and `OnModelIncompatible func(email, modelID string)`.
  - Upgrade `HandleHotSwapTransition` with switch-generation cancellation (`hotSwapSeq`) so a newer switch cancels any older watchdog, polling every `HotSwapWatchInterval` up to `HotSwapWatchWindow` with `DetectRecentTrajectoryErrorDetailRPC(..., info.StepCount)`, filtering to post-switch errors (`CreatedAt >= switchStartedAt - 2s` or `StepCount` advanced), deduplicating by `(threadID, errorStepIndex)`, remapping away from `FailedModel` via `ResolveAlternateModelExcluding`, and invoking `OnModelIncompatible(targetEmail, detail.FailedModel)`.
  - Wire `OnModelIncompatible: quotaStore.RecordUnsupportedModel` in `main.go`.

## 2. File Touch List
1. `booster/internal/idlegate/ls_rpc.go` (`+ ls_rpc_test.go`)
2. `booster/internal/guiwatch/continuity.go` (`+ continuity_test.go`)
3. `booster/internal/switcher/sorter.go`
4. `booster/internal/switcher/quota.go`
5. `booster/internal/switcher/engine.go`
6. `booster/internal/switcher/wincred_windows.go` (`+ switcher_test.go`)
7. `booster/cmd/as-oauth-booster/main.go`

## 3. Verification
- Test-First TDD (`RED -> GREEN -> REFACTOR`) across `idlegate`, `guiwatch`, and `switcher`, `go test -count=1 ./...`, `sdd_helper.py audit` (`6/6`), live `AGY-OAuth-Booster.exe` deployment, and `git push origin main`.
