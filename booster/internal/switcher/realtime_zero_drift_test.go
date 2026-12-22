package switcher_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/ccpaproxy"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestZeroDrift_UrgentProxyRelockCoalescesBurstsAndRebindsPromptly(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "active@example.com", AccessToken: "tok-active", RefreshToken: "rt-active",
		Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
	}); err != nil {
		t.Fatal(err)
	}
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")

	var mu sync.Mutex
	lsEndpointURL := ccpaproxy.DefaultUpstreamBaseURL
	var forceCalls atomic.Int32

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS:        func(_ context.Context, target string) (string, bool, error) { return target, true, nil },
		BindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			mu.Lock()
			lsEndpointURL = url
			mu.Unlock()
			return []uint32{44112}, nil
		},
		ForceBindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			forceCalls.Add(1)
			mu.Lock()
			lsEndpointURL = url
			mu.Unlock()
			return []uint32{44112}, nil
		},
	})

	proxyRef := eng.AttachNewCloudCodeProxy("http://127.0.0.1:1")
	proxyHTTP := httptest.NewServer(proxyRef)
	defer proxyHTTP.Close()
	wantProxyURL := proxyHTTP.URL + ccpaproxy.DefaultMountPrefix
	eng.SetProxyEndpointURL(wantProxyURL)
	forceCalls.Store(0)

	// Simulate workbench /GetAuthStatus resetting lsEndpointURL to direct upstream and Observer v11 firing a rapid burst
	mu.Lock()
	lsEndpointURL = ccpaproxy.DefaultUpstreamBaseURL
	mu.Unlock()

	t0 := time.Now()
	for i := 0; i < 6; i++ {
		eng.RequestUrgentProxyRelock()
	}

	deadline := time.Now().Add(400 * time.Millisecond)
	for time.Now().Before(deadline) {
		mu.Lock()
		cur := lsEndpointURL
		mu.Unlock()
		if cur == wantProxyURL {
			break
		}
		time.Sleep(8 * time.Millisecond)
	}
	elapsed := time.Since(t0)

	mu.Lock()
	gotURL := lsEndpointURL
	mu.Unlock()
	if gotURL != wantProxyURL {
		t.Fatalf("expected RequestUrgentProxyRelock to re-bind lsEndpointURL to %q, got %q", wantProxyURL, gotURL)
	}
	if elapsed > 250*time.Millisecond {
		t.Fatalf("expected urgent proxy relock within <250ms, took %v", elapsed)
	}
	time.Sleep(80 * time.Millisecond)
	if calls := forceCalls.Load(); calls != 1 {
		t.Fatalf("expected burst of 6 RequestUrgentProxyRelock calls to coalesce into 1 ForceBindCloudCodeURL call, got %d", calls)
	}
}

func TestZeroDrift_LogSentinelDetectsDirectUpstreamAndEmptySchemeWithZeroHealthyRPCs(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	logPath := filepath.Join(tmp, "language_server.log")
	// Pre-existing historical lines BEFORE sentinel initialization MUST NOT trigger any relock!
	initialLog := "I1222 03:46:16 http_helpers.go:844] URL: https://daily-cloudcode-pa.googleapis.com/v1internal:loadCodeAssist\n"
	if err := os.WriteFile(logPath, []byte(initialLog), 0o644); err != nil {
		t.Fatal(err)
	}

	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "active@example.com", AccessToken: "tok-active", RefreshToken: "rt-active",
		Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
	})
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")

	var mu sync.Mutex
	lsEndpointURL := ""
	var forceCalls atomic.Int32

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS:        func(_ context.Context, target string) (string, bool, error) { return target, true, nil },
		BindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			mu.Lock()
			lsEndpointURL = url
			mu.Unlock()
			return []uint32{55200}, nil
		},
		ForceBindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			forceCalls.Add(1)
			mu.Lock()
			lsEndpointURL = url
			mu.Unlock()
			return []uint32{55200}, nil
		},
	})
	proxyRef := eng.AttachNewCloudCodeProxy("http://127.0.0.1:1")
	proxyHTTP := httptest.NewServer(proxyRef)
	defer proxyHTTP.Close()
	wantProxyURL := proxyHTTP.URL + ccpaproxy.DefaultMountPrefix
	eng.SetProxyEndpointURL(wantProxyURL)
	forceCalls.Store(0)

	// 1. First call anchors at current EOF -> 0 RPCs
	if eng.CheckLogEndpointDriftOnce(logPath) || forceCalls.Load() != 0 {
		t.Fatalf("expected initial EOF anchor to fire 0 ForceBindCloudCodeURL calls, got %d", forceCalls.Load())
	}

	// 2. Appending healthy loopback proxy lines -> 0 RPCs
	appendLine := func(line string) {
		f, err := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.WriteString(line + "\n")
		_ = f.Close()
	}
	appendLine("I1222 04:10:01 http_helpers.go:844] URL: " + wantProxyURL + "/v1internal:streamGenerateContent?alt=sse")
	if eng.CheckLogEndpointDriftOnce(logPath) || forceCalls.Load() != 0 {
		t.Fatalf("expected 0 ForceBindCloudCodeURL calls on healthy loopback log traffic, got %d", forceCalls.Load())
	}

	// 3. Appending direct Google upstream drift line -> immediately detects and relocks!
	mu.Lock()
	lsEndpointURL = ccpaproxy.DefaultUpstreamBaseURL
	mu.Unlock()
	appendLine("I1222 04:10:17 http_helpers.go:844] URL: https://daily-cloudcode-pa.googleapis.com/v1internal:loadCodeAssist")
	if !eng.CheckLogEndpointDriftOnce(logPath) {
		t.Fatal("expected CheckLogEndpointDriftOnce to detect direct daily-cloudcode-pa.googleapis.com drift")
	}
	deadline := time.Now().Add(400 * time.Millisecond)
	for time.Now().Before(deadline) {
		mu.Lock()
		cur := lsEndpointURL
		mu.Unlock()
		if cur == wantProxyURL {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	gotAfterDirect := lsEndpointURL
	mu.Unlock()
	if gotAfterDirect != wantProxyURL {
		t.Fatalf("expected log sentinel to relock drifted URL to %q, got %q", wantProxyURL, gotAfterDirect)
	}

	// 4. Appending empty-scheme error (from malformed external SetCloudCodeURL "") -> detects and heals back to wantProxyURL!
	mu.Lock()
	lsEndpointURL = ""
	mu.Unlock()
	appendLine(`E1222 04:20:24 errorreport.go:271] agent executor error: Post "/v1internal:loadCodeAssist": unsupported protocol scheme ""`)
	if !eng.CheckLogEndpointDriftOnce(logPath) {
		t.Fatal("expected CheckLogEndpointDriftOnce to detect empty-scheme Post \"/v1internal:...\" corruption")
	}
	deadline2 := time.Now().Add(400 * time.Millisecond)
	for time.Now().Before(deadline2) {
		mu.Lock()
		cur := lsEndpointURL
		mu.Unlock()
		if cur == wantProxyURL {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	gotAfterEmpty := lsEndpointURL
	mu.Unlock()
	if gotAfterEmpty != wantProxyURL {
		t.Fatalf("expected log sentinel to heal empty endpointURL back to %q, got %q", wantProxyURL, gotAfterEmpty)
	}
}

func TestZeroDrift_SuppressesRecurring45sSelfProbeAndIgnoresBypassedStallOnHealthyProxyAccount(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"stale-ram@example.com", "healthy-proxy@example.com", "backup-next@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	for _, em := range []string{"healthy-proxy@example.com", "backup-next@example.com"} {
		qs.Set(switcher.AccountQuota{
			Email: em, Tier: "PRO", ProjectID: "aicode-consumers",
			WeeklyFraction: 0.68, FiveHourFraction: 0.75, MinModelFraction: 0.68,
			WeeklyReset: now.Add(72 * time.Hour).Format(time.RFC3339),
			FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339),
			LastUpdated: now,
		})
	}

	var mu sync.Mutex
	wcExpiry := now.Add(55 * time.Minute)
	lsEndpointURL := ""
	var authValidCalls atomic.Int32
	activeRootAgents := 1
	stalledActive := false
	var stalledAt time.Time

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			roots := activeRootAgents
			mu.Unlock()
			return roots, 0, idlegate.TurnSourceLanguageServerRPC, nil
		}),
		idlegate.WithQuotaStalledDetailedChecker(func(time.Time) (bool, time.Time, error) {
			mu.Lock()
			st := stalledActive
			ts := stalledAt
			mu.Unlock()
			return st, ts, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASZeroDriftStall_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		IdleGate:         gate,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS:        func(_ context.Context, target string) (string, bool, error) { return target, true, nil },
		ReadWinCredState: func() (switcher.WinCredLeaseState, bool) {
			mu.Lock()
			exp := wcExpiry
			mu.Unlock()
			return switcher.WinCredLeaseState{Email: "stale-ram@example.com", AccessToken: "tok-stale", Expiry: exp}, true
		},
		CheckHubsAuthValid: func(_ context.Context) (bool, int) {
			authValidCalls.Add(1)
			return true, 1
		},
		BindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			mu.Lock()
			lsEndpointURL = url
			mu.Unlock()
			return []uint32{61200}, nil
		},
		ForceBindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			mu.Lock()
			lsEndpointURL = url
			mu.Unlock()
			return []uint32{61200}, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "stale-ram@example.com", ActiveModelPool: "gemini"}
		},
	})

	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"cloudaicompanionProject":"aicode-consumers"}`))
	}))
	defer up.Close()

	proxyRef := eng.AttachNewCloudCodeProxy(up.URL)
	proxyHTTP := httptest.NewServer(proxyRef)
	defer proxyHTTP.Close()
	wantProxyURL := proxyHTTP.URL + ccpaproxy.DefaultMountPrefix
	eng.SetProxyEndpointURL(wantProxyURL)

	// Per-step switch while busy -> healthy-proxy@example.com is active on proxy with pendingWinCredCommit=true
	if _, err := eng.SwitchManualWithOptions(context.Background(), "healthy-proxy@example.com", switcher.ManualSwitchOptions{}); err != nil {
		t.Fatalf("per-step switch failed: %v", err)
	}

	// First CommitDeferredWinCredIfSafe runs initial 1-time CheckHubsAuthValid
	_ = eng.CommitDeferredWinCredIfSafe(context.Background())
	if got := authValidCalls.Load(); got != 1 {
		t.Fatalf("expected 1 initial CheckHubsAuthValid call, got %d", got)
	}

	// Backdate lastAuthValidCheck by 2 minutes while WinCred lease still has >50m remaining:
	// CommitDeferredWinCredIfSafe MUST NOT fire recurring 45s CheckHubsAuthValid self-probes!
	eng.BackdateLastAuthValidCheckForTest(time.Now().Add(-2 * time.Minute))
	_ = eng.CommitDeferredWinCredIfSafe(context.Background())
	if got := authValidCalls.Load(); got != 1 {
		t.Fatalf("CRITICAL: recurring 45s CheckHubsAuthValid fired despite healthy >5m WinCred lease (got %d calls, want 1)!", got)
	}

	// Now simulate a bypassed Error 2008 halting the active turn (activeRootAgents -> 0, QuotaStalled -> true)
	// while lsEndpointURL drifted and proxyActiveEmail is STILL healthy (75% 5h, 68% weekly)
	time.Sleep(30 * time.Millisecond)
	mu.Lock()
	lsEndpointURL = ccpaproxy.DefaultUpstreamBaseURL
	activeRootAgents = 0
	stalledActive = true
	stalledAt = time.Now()
	mu.Unlock()
	gate.EvaluateOnce()
	if !gate.Status().QuotaStalled {
		t.Fatal("expected bypassed Error 2008 to set QuotaStalled=true before drift-aware guard runs")
	}

	// Keep activeRootAgents == 0 so the stalled turn remains QuotaStalled == true when Engine.Run ticks at 1500ms!
	runCtx, cancelRun := context.WithCancel(context.Background())
	runDone := make(chan struct{})
	go func() {
		defer close(runDone)
		eng.Run(runCtx)
	}()
	stallClearDeadline := time.Now().Add(2600 * time.Millisecond)
	for time.Now().Before(stallClearDeadline) {
		if !gate.Status().QuotaStalled {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	cancelRun()
	<-runDone

	// Engine MUST relock lsEndpointURL, mark the bypassed stall handled, and keep healthy-proxy@example.com active!
	if gotActive := eng.Status().ActiveEmail; gotActive != "healthy-proxy@example.com" {
		t.Fatalf("CRITICAL: bypassed Error 2008 caused spurious auto-switch away from healthy-proxy@example.com to %q!", gotActive)
	}
	mu.Lock()
	gotRebound := lsEndpointURL
	mu.Unlock()
	if gotRebound != wantProxyURL {
		t.Fatalf("expected drift-aware stall guard to re-lock lsEndpointURL to %q, got %q", wantProxyURL, gotRebound)
	}
	if gate.Status().QuotaStalled {
		t.Fatal("expected drift-aware stall guard to clear QuotaStalled via MarkQuotaStallHandled")
	}
}

func TestRealtimeQuota_Stale5MinGetUserStatusNeverInflatesHydratedQuotaAndPostStepSettlesUnder2s(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "active@example.com", AccessToken: "tok-active", RefreshToken: "rt-active",
		Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
	}); err != nil {
		t.Fatal(err)
	}

	var current5hBits atomic.Uint64
	current5hBits.Store(math.Float64bits(0.516))

	ccpaUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, ":loadCodeAssist"):
			_, _ = w.Write([]byte(`{"cloudaicompanionProject":"aicode-consumers","currentTier":{"id":"g1-pro-tier","name":"Google AI Pro"}}`))
		case strings.Contains(r.URL.Path, ":retrieveUserQuotaSummary"):
			fh := math.Float64frombits(current5hBits.Load())
			_ = json.NewEncoder(w).Encode(map[string]any{
				"buckets": []map[string]any{
					{"bucketId": "gemini-5h", "remainingFraction": fh, "resetTime": now.Add(3 * time.Hour).Format(time.RFC3339)},
					{"bucketId": "gemini-weekly", "remainingFraction": 0.631, "resetTime": now.Add(96 * time.Hour).Format(time.RFC3339)},
				},
			})
		case strings.Contains(r.URL.Path, ":fetchAvailableModels"):
			fh := math.Float64frombits(current5hBits.Load())
			_ = json.NewEncoder(w).Encode(map[string]any{
				"models": map[string]any{
					"MODEL_PLACEHOLDER_M532": map[string]any{
						"displayName": "Gemini 4 Carbon (High)",
						"quotaInfo": map[string]any{
							"remainingFraction": fh,
							"resetTime":         now.Add(3 * time.Hour).Format(time.RFC3339),
						},
					},
				},
			})
		case strings.Contains(r.URL.Path, ":streamGenerateContent"):
			// Simulate token burn completing ~150ms after stream closes on Google's quota ledger!
			go func() {
				time.Sleep(150 * time.Millisecond)
				current5hBits.Store(math.Float64bits(0.472))
			}()
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("data: {\"candidates\":[]}\n\n"))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer ccpaUpstream.Close()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), ccpaUpstream.URL)
	qs.Set(switcher.AccountQuota{
		Email:            "active@example.com",
		Tier:             "PRO",
		TierVerified:     true,
		ProjectID:        "aicode-consumers",
		WeeklyFraction:   0.631,
		FiveHourFraction: 0.516,
		MinModelFraction: 0.516,
		WeeklyReset:      now.Add(96 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    now.Add(3 * time.Hour).Format(time.RFC3339),
		LastUpdated:      now,
	})

	// 1. Stale 5-minute language_server GetUserStatus summary (0.99993336) MUST NEVER inflate MinModelFraction or hydrated buckets upward!
	staleSum := &idlegate.UserQuotaCreditsSummary{
		Email:                     "active@example.com",
		ActiveModelID:             "MODEL_PLACEHOLDER_M532",
		ActiveModelLabel:          "Gemini 4 Carbon (High)",
		ActiveModelPool:           "gemini",
		ActiveModelFraction:       0.99993336,
		MinModelFraction:          0.99993336,
		GeminiMinFraction:         0.99993336,
		GeminiFiveHourMinFraction: 0.99993336,
		GeminiWeeklyMinFraction:   0.99993336,
		HasModelQuota:             true,
		HasActiveModelQuota:       true,
		HasGeminiQuota:            true,
		HasGeminiFiveHourQuota:    true,
		HasGeminiWeeklyQuota:      true,
	}
	qs.UpdateFromLiveSummaryWithFallbackTier(staleSum, "PRO")
	afterStale, ok := qs.Get("active@example.com")
	if !ok {
		t.Fatal("missing active@example.com in QuotaStore")
	}
	if math.Abs(afterStale.FiveHourFraction-0.516) > 1e-6 || math.Abs(afterStale.MinModelFraction-0.516) > 1e-6 {
		t.Fatalf("CRITICAL: stale 5-min GetUserStatus inflated QuotaStore! got 5h=%.6f minModel=%.6f (want 0.516)", afterStale.FiveHourFraction, afterStale.MinModelFraction)
	}

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS:        func(_ context.Context, target string) (string, bool, error) { return target, true, nil },
		BindCloudCodeURL: func(_ context.Context, _ string) ([]uint32, error) { return []uint32{77100}, nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			cp := *staleSum
			return &cp
		},
	})

	// 2. Even when pendingWinCredCommit == false (already committed in RAM!), EffectiveActiveSummary MUST overlay authoritative
	// hydrated QuotaStore fractions (0.516) instead of exposing stale 0.99993336 from GetUserStatus!
	eff := eng.EffectiveActiveSummary()
	if eff == nil || math.Abs(eff.ActiveModelFraction-0.516) > 1e-6 || math.Abs(eff.MinModelFraction-0.516) > 1e-6 {
		t.Fatalf("expected EffectiveActiveSummary to overlay hydrated 0.516 over stale 0.99993336 even when !deferred, got %+v", eff)
	}

	// 3. Post-step settlement refresh: streaming a generation step whose token depletion lands +150ms after stream end
	// MUST settle to 0.472 within <= 2.3s via trailing settlement refresh!
	proxyRef := eng.AttachNewCloudCodeProxy(ccpaUpstream.URL)
	proxyHTTP := httptest.NewServer(proxyRef)
	defer proxyHTTP.Close()
	wantProxyURL := proxyHTTP.URL + ccpaproxy.DefaultMountPrefix
	eng.SetProxyEndpointURL(wantProxyURL)

	resp, err := http.Post(wantProxyURL+"/v1internal:streamGenerateContent?alt=sse", "application/json", strings.NewReader(`{"project":"aicode-consumers","model":"gemini-4-carbon-high","request":{"contents":[]}}`))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	settleDeadline := time.Now().Add(2400 * time.Millisecond)
	settled := false
	for time.Now().Before(settleDeadline) {
		if qNow, okNow := qs.Get("active@example.com"); okNow && math.Abs(qNow.FiveHourFraction-0.472) < 1e-4 {
			settled = true
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	if !settled {
		qNow, _ := qs.Get("active@example.com")
		t.Fatalf("expected post-step settlement poll to update FiveHourFraction to 0.472 within <2.4s, got %.6f", qNow.FiveHourFraction)
	}
}
