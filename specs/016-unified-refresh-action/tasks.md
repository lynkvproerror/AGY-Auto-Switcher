# Tasks: Unified Account Refresh Action & Streamlined Control Center

- [x] **T1 (AC-1, AC-2, AC-3 — RED Tests):** Add failing tests in `booster/internal/switcher/switcher_test.go` and `booster/internal/server/server_test.go` verifying unified cross-store sync, 401 token retry, revoked token health propagation during `RefreshQuotas`, and updated Control Center UI button labels (`🔄 Cập nhật toàn bộ` without `🩺 Kiểm tra Token` / `🔄 Đồng bộ kho`).
  - Files: `booster/internal/switcher/switcher_test.go`, `booster/internal/server/server_test.go`
  - Verify: `cd booster && go test -run "TestUnifiedRefresh|TestControlCenterUI_UnifiedRefreshButton" ./...`
- [x] **T2 (AC-2 — Backend Unified Pipeline):** Add `HealthMonitor.RecordOutcome` & `CheckAccount` in `booster/internal/vault/health.go`, add zero-expiry refresh + 401 token retry in `booster/internal/switcher/quota.go`, and wire store sync + health tracking into `Engine.RefreshQuotas` in `booster/internal/switcher/engine.go`.
  - Files: `booster/internal/vault/health.go`, `booster/internal/switcher/quota.go`, `booster/internal/switcher/engine.go`
  - Verify: `cd booster && go test ./internal/vault ./internal/switcher`
- [x] **T3 (AC-1, AC-3 — Streamlined UI & Live Verification):** Rename `#btnRefreshAllQuota` to `🔄 Cập nhật toàn bộ` and remove redundant `🩺 Kiểm tra Token` / `🔄 Đồng bộ kho` buttons in `booster/internal/server/ui/index.html`, run full `go test ./...`, rebuild and restart `AGY-OAuth-Booster.exe`, and verify live dashboard HTML & API.
  - Files: `booster/internal/server/ui/index.html`
  - Verify: `cd booster && go test -count=1 ./...`
