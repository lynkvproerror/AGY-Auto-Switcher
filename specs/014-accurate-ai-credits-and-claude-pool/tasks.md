# Tasks: Accurate Account Credits & Dual-Pool Model Quota Switching

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Write failing TDD tests for `GOOGLE_ONE_AI` credits, active model & Claude/Gemini pool detection in `ls_rpc_test.go`, pool-aware ranking & auto-switch triggers in `switcher_test.go`, and `acc_tmp_*` filtering in `store_test.go`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/idlegate/ls_rpc_test.go`, `booster/internal/switcher/switcher_test.go`, `booster/internal/vault/store_test.go`
  - **Verify:** `cd booster && go test ./internal/idlegate ./internal/switcher ./internal/vault`

- [x] **T2:** Implement `GOOGLE_ONE_AI` credit extraction, `defaultOverrideModelConfig` active model detection, and separate Gemini/Claude pool fractions in `ls_rpc.go`, plus `acc_tmp_*` temp-file hygiene in `vault/store.go`
  - **Covers:** AC-1, AC-2, AC-4
  - **Files:** `booster/internal/idlegate/ls_rpc.go`, `booster/internal/vault/store.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/idlegate ./internal/vault`

- [x] **T3:** Implement `QuotaPoolMode` in `config.go`, `GOOGLE_ONE_AI` Cloud Code parsing & persistence in `quota.go`, pool-aware `RankCandidatesForPool` in `sorter.go`, and pool-aware `EvaluateAutoSwitchTrigger` in `engine.go`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/switcher/config.go`, `booster/internal/switcher/quota.go`, `booster/internal/switcher/sorter.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `cd booster && go test -v -count=1 ./internal/switcher`

- [x] **T4:** Wire `quota_pool_mode` into `server.go` (`POST /api/switcher/config`), update Control Center `ui/index.html` with real Google AI Credits, Active Model badge, Gemini/Claude RAM pills, and Pool Mode selector, and add API tests in `server_test.go`
  - **Covers:** AC-1, AC-2, AC-3
  - **Files:** `booster/internal/server/server.go`, `booster/internal/server/server_test.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `cd booster && go test -v -count=1 ./...`

- [x] **T5:** Clean stale `acc_tmp_*.json` files in production stores, rebuild & restart live `AGY-OAuth-Booster.exe` (`--production --no-browser`), verify live `/api/status`, pass `sdd_helper.py audit`, and push to `origin/main`
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `specs/014-accurate-ai-credits-and-claude-pool/spec.md`, `specs/014-accurate-ai-credits-and-claude-pool/tasks.md`
  - **Verify:** `cd booster && go test -v -count=1 ./...`
