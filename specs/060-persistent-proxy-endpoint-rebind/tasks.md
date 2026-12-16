# Tasks: Persistent Proxy Endpoint Rebind (`SDD 060`)

- **Spec:** `specs/060-persistent-proxy-endpoint-rebind/spec.md`
- **Plan:** `specs/060-persistent-proxy-endpoint-rebind/plan.md`

## Task List

- [x] **T1 (`AC-1`, `AC-2`, `AC-3`):** Viết RED unit test mô phỏng `language_server.exe` tự reset `endpointURL` về mặc định khi chạy `HotSwapLS` và `SyncSameAccountSessionLS`, chứng minh `Per-Step Proxy Switch` bị lọt thẳng về upstream nếu không force-rebind.
  - **Files:** `booster/internal/switcher/per_step_proxy_test.go`
  - **Verify:** `go test -v -count=1 -run TestPerStepProxy_ForceRebindsEndpointAfterHotSwapUpdateSessionAndDrift ./internal/switcher`

- [x] **T2 (`AC-1`, `AC-2`, `AC-3`):** Bổ sung `LastActivityAt` cho `ccpaproxy`, `InvalidateBoundCloudCodeURLCache` + `DefaultForceBindCloudCodeURLAcrossHubs` trong `wincred_windows.go`, và `ForceRebindCloudCodeProxy` tại mọi điểm `HotSwapLS` / `UpdateSession` / `PerStepSwitch` / `Engine.Run` trong `engine.go`.
  - **Files:** `booster/internal/ccpaproxy/proxy.go`, `booster/internal/switcher/wincred_windows.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go test -v -count=1 ./internal/ccpaproxy ./internal/switcher`

- [x] **T3 (`AC-1`, `AC-2`, `AC-3`):** Kiểm toán `sdd_helper.py audit`, biên dịch `AGY-OAuth-Booster.exe` (`-H=windowsgui`, `PE_SUBSYSTEM = 2`), hot-deploy lên `:18990` và xác nhận trực tiếp trên `language_server.log` + `/api/status` rằng lưu lượng thực tế đã chuyển sang `kiemay.kma@gmail.com`.
  - **Files:** `AGY-OAuth-Booster.exe`, `specs/060-persistent-proxy-endpoint-rebind/tasks.md`
  - **Verify:** `go test -count=1 ./internal/ccpaproxy ./internal/switcher ./cmd/as-oauth-booster`
