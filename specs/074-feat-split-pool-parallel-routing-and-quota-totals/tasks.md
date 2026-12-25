# Tasks: Split-Pool Parallel Routing and Aggregate Quota Totals

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Proxy 2 khe (khe chính + khe Claude) định tuyến theo model request, failover / validate / refresh theo khe
  - **Covers:** AC-1, AC-2
  - **Files:** `booster/internal/ccpaproxy/proxy_test.go`, `booster/internal/ccpaproxy/proxy.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/ccpaproxy`
- [x] **T2:** Chế độ `split` trong engine: config, `ResolveEffectivePool`, `handleProxyPoolFailover`, `validateProxyPoolTarget` không chạm danh tính IDE
  - **Covers:** AC-3
  - **Files:** `booster/internal/switcher/split_pool_routing_test.go`, `booster/internal/switcher/config.go`, `booster/internal/switcher/sorter.go`, `booster/internal/switcher/engine.go`, `booster/internal/switcher/split_pool.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/switcher -run "TestSplitPool"`
- [x] **T3:** Tổng % quota Tuần / 5h (`ComputePoolTotals`, `pool_totals`) và giao diện split + thanh tổng
  - **Covers:** AC-4, AC-5
  - **Files:** `booster/internal/switcher/split_pool_routing_test.go`, `booster/internal/server/server_test.go`, `booster/internal/switcher/pool_totals.go`, `booster/internal/switcher/engine.go`, `booster/internal/server/ui/index.html`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./internal/switcher ./internal/server -run "TestSplitPool|TestPoolTotals|TestServer_SplitPoolAndTotals|TestServer_RotationPoolSelector"`
