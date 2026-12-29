# Tasks: Feat Bypassquota Coop Chain Unified And Split

> Execute **one task at a time** (small diff `<= 5` production files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** Implement CCPA Proxy Co-op Relay discovery (`:18995` / `:18991` `/healthz`), Anthropic Claude stream chaining with `X-Agy-*` headers, Co-op v4.2 `Stats` telemetry, transparent Google Direct failover when Relay drops, and mid-stream unexpected-EOF abort propagation
  - **Covers:** AC-1, AC-4
  - **Files:** `booster/internal/ccpaproxy/coop_relay_test.go`, `booster/internal/ccpaproxy/proxy.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestCoopRelay_|TestProxy" ./internal/ccpaproxy`
- [x] **T2:** Implement Relay-aware background Auto-Prime Claude suppression and Relay-aware quota threshold/rotation harmony across both Unified (`auto`) and Split (`split`) modes
  - **Covers:** AC-2, AC-3
  - **Files:** `booster/internal/switcher/coop_relay_modes_test.go`, `booster/internal/switcher/primer.go`, `booster/internal/switcher/concurrency_cadence.go`, `booster/internal/switcher/split_pool.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestCoopRelayModes_" ./internal/switcher`
- [x] **T3:** Implement 0ms `DetachCloudCodeProxy` handoff to live `BypassQuota Relay` endpoint on exit, wire default Co-op Relay URLs in `cmd/as-oauth-booster/main.go`, and verify `/api/status` Co-op v4.2 JSON contract end-to-end
  - **Covers:** AC-1, AC-4
  - **Files:** `booster/internal/switcher/coop_detach_handoff_test.go`, `booster/cmd/as-oauth-booster/main_test.go`, `booster/internal/ccpaproxy/proxy.go`, `booster/internal/switcher/engine.go`, `booster/cmd/as-oauth-booster/main.go`
  - **Verify:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 -run "TestCoopDetachHandoff_" ./internal/switcher ./cmd/as-oauth-booster`
