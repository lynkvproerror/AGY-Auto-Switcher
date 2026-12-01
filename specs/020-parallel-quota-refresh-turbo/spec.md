# Spec: Parallel Worker Pool, Concurrent Account RPCs & Live Progress for Bulk Quota Refresh

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-12-01`

## Objective (What & Why)
- **What:** Accelerate full-catalog quota and token refresh (`Cập nhật toàn bộ`) from `~45s` down to `~2–4s` across `23+` accounts by (1) replacing sequential `1`-by-`1` iteration and `350ms` inter-account sleeps with a bounded `8`-worker concurrent pool, (2) executing `loadCodeAssist` and `retrieveUserQuotaSummary` in parallel within each account once its project identifier is known while reusing warm persistent connections, (3) coalescing concurrent full-refresh triggers (`singleflight`) and flushing the quota matrix to disk once at the end of a batch, and (4) exposing live `(X/N)` completion counters with fast adaptive UI polling during active refresh.
- **Why:** Iterating `23` accounts sequentially with a `350ms` sleep per account, `3` serialized remote round-trips per account (especially after overnight sleep when every access token has expired), and `23` redundant full-file disk writes forced operators to wait `40–55 seconds` on `"Đang cập nhật..."`.
- **Target Users:** Operators managing multi-account pools who click `"Cập nhật toàn bộ"` (especially after waking from overnight sleep) and expect near-instant table updates.

## Boundaries
- **Always do:** Bound concurrent account workers (`<= 8`) to avoid upstream rate limits; prioritize refreshing the active account first; update in-memory quota and health entries immediately as each worker finishes; coalesce overlapping full-catalog refreshes so manual and background triggers never duplicate work; write the aggregated quota log once per full batch; preserve `401` token-refresh retry and disabled-account health checks.
- **Ask first:** Changing background poll interval defaults stored in user configuration.
- **Never do:** Lose per-account `supported_models` / `unsupported_models` cohort data during concurrent updates; mark transient network hiccups as revoked tokens; log raw email addresses or tokens.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given `16` enabled accounts where each remote endpoint has a simulated `80ms` round-trip latency and known `project_id`, When `RefreshQuotas(ctx, "")` runs, Then bounded worker concurrency (`8` workers) plus parallel per-account `loadCodeAssist` + `retrieveUserQuotaSummary` completes all `16` accounts in `< 450ms` (vs `> 7,500ms` under sequential `1`-by-`1` + `350ms` sleep) and persists the complete matrix to disk.
- **AC-2:** Given an account whose `project_id` is already known (`"aicode-consumers"`) and whose cached `access_token` is rejected with `HTTP 401` before refresh, When `FetchAccountQuota` runs, Then it refreshes the token once via `refresher` and retries cleanly without duplicate refresh calls, returning accurate Gemini, Claude, and credit values.
- **AC-3:** Given a full-catalog `RefreshQuotas(ctx, "")` already in flight when a second caller invokes `RefreshQuotas(ctx, "")`, When both calls execute concurrently, Then the second call joins the in-flight refresh batch (`singleflight`) rather than spawning duplicate upstream requests, while `Status()` exposes live `RefreshDone` / `RefreshTotal` progress counters.
- **AC-4:** Given the Control Center UI when the operator clicks `"🔄 Cập nhật toàn bộ"`, When `switcher.state === "REFRESHING_QUOTA"`, Then the UI polls `/api/status` at fast `450ms` intervals, renders live `"⏳ Đang cập nhật (X/N)..."` progress on the button, and restores `"🔄 Cập nhật toàn bộ"` with a completion toast as soon as the batch finishes.

## Clarifications & Open Questions
- **Resolved:** Operator approved immediate implementation (`"Triển khai"`) of all 4 acceleration layers; verified exact `aidev_client; os_type=windows; arch=amd64; cl=1003475615` `User-Agent` header on `retrieveUserQuotaSummary` so all Gemini 4 Mendel cohorts return 100% complete quota buckets.
