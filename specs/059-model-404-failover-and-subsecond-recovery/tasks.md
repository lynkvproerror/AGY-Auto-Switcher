# Tasks: Model 404 Failover And Subsecond Recovery (`SDD 059`)

- **Spec:** `specs/059-model-404-failover-and-subsecond-recovery/spec.md`
- **Plan:** `specs/059-model-404-failover-and-subsecond-recovery/plan.md`

## Task List

- [x] **T1 (`AC-1`, `AC-2`, `AC-3`):** Viết bộ unit test TDD (RED) cho cứu hộ `404` lệch model, chuỗi nhảy 8 chặng, tự thử lại khi đứt socket nhàn rỗi, `WaitInFlight` xả luồng SSE và chu kỳ watchdog `<0.8s` + tách proxy trước khi dừng/nâng quyền UIPI.
  - **Files:** `booster/internal/ccpaproxy/proxy_test.go`, `booster/internal/switcher/per_step_proxy_test.go`, `booster/cmd/as-oauth-booster/main_test.go`
  - **Verify:** `go test -count=1 ./internal/ccpaproxy ./internal/switcher ./cmd/as-oauth-booster`

- [x] **T2 (`AC-1`, `AC-2`, `AC-3`):** Nâng cấp `ccpaproxy` (`DefaultResponseHeaderTimeout = 5m`, `MaxFailoverAttempts = 8`, `ExtractEnvelopeModelID`, cứu hộ `404` trên `:streamGenerateContent`/`:generateContent`, retry socket chết 1 lần, và `InFlightSteps`/`WaitInFlight`).
  - **Files:** `booster/internal/ccpaproxy/proxy.go`
  - **Verify:** `go test -v -count=1 ./internal/ccpaproxy`

- [x] **T3 (`AC-1`, `AC-2`):** Mở rộng `Engine.handleProxyStepFailover` và `selectAndPrepareCandidateWithModels` ghi nhận `RecordUnsupportedModel` khi gặp `404`, suy luận đúng pool model từ request đang bay và loại trừ tức thì tài khoản không hỗ trợ model.
  - **Files:** `booster/internal/switcher/engine.go`
  - **Verify:** `go test -v -count=1 -run "TestPerStepProxy|TestMaintainWinCredSessionLease|TestModel404" ./internal/switcher`

- [x] **T4 (`AC-3`):** Rút ngắn chu kỳ khôi phục crash của `--watchdog` xuống `<0.8s` (`350ms`, `DeadConfirms = 1`) và chuẩn hóa `gracefulDrainProxyAndServer` tách proxy + chờ `WaitInFlight` trên mọi nhánh dừng/UIPI handoff; chạy full test, `sdd_helper.py audit` và hot-deploy live.
  - **Files:** `booster/cmd/as-oauth-booster/supervise_windows.go`, `booster/cmd/as-oauth-booster/main.go`, `AGY-OAuth-Booster.exe`, `specs/059-model-404-failover-and-subsecond-recovery/tasks.md`
  - **Verify:** `go test -count=1 ./internal/ccpaproxy ./internal/idlegate ./internal/uisync ./internal/switcher ./internal/server ./internal/watchdog ./cmd/as-oauth-booster`
