package switcher_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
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

// TestConcurrentMultiAgentStream_ImmediateProxyRebindPreventsDirect443Error2008 reproduces the exact MAIL SERVER
// Steps 826 & 829 Error 2008 scenario: Conversation A holds an open SSE stream while background GetAuthStatus /
// UpdateEndpointURL resets language_server.exe's endpointURL to direct :443 (where stale RAM account ais0861241406
// has 0% 5h quota & 0 AI credits). Engine MUST immediately re-lock SetCloudCodeURL without waiting for Conversation A's
// stream to finish, and MUST keep WinCred writes == 0 mid-turn so neither conversation is interrupted.
func TestConcurrentMultiAgentStream_ImmediateProxyRebindPreventsDirect443Error2008(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"ais0861241406@gmail.com", "melosy.chill@gmail.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	// Direct :443 upstream rejects stale WinCred account with Error 2008 if enabledCreditTypes is present or token is stale!
	direct443 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"code":429,"status":"RESOURCE_EXHAUSTED","details":[{"reason":"INSUFFICIENT_G1_CREDITS_BALANCE","metadata":{"error_number":"2008"}}]}}`))
	}))
	defer direct443.Close()

	convAStarted := make(chan struct{})
	releaseConvA := make(chan struct{})
	var firstOnce sync.Once

	cloudUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		if r.Header.Get("Authorization") != "Bearer tok-melosy.chill@gmail.com" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if strings.Contains(string(raw), "enabledCreditTypes") {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":429,"reason":"INSUFFICIENT_G1_CREDITS_BALANCE"}}`))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		if fl, ok := w.(http.Flusher); ok {
			_, _ = w.Write([]byte("data: {\"ok\":true}\n\n"))
			fl.Flush()
		}
		if strings.Contains(string(raw), `"conv":"A"`) {
			firstOnce.Do(func() {
				close(convAStarted)
				<-releaseConvA
			})
		}
	}))
	defer cloudUpstream.Close()

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			return 2, 0, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASConcurrent2008_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), cloudUpstream.URL)
	qs.Set(switcher.AccountQuota{
		Email: "melosy.chill@gmail.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.76, FiveHourFraction: 0.88, AICreditsAmount: 0, AICreditsMinUse: 50,
		WeeklyReset: now.Add(72 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(3 * time.Hour).Format(time.RFC3339),
	})

	var urlMu sync.Mutex
	lsEndpointURL := direct443.URL
	var winCredWrites atomic.Int32

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:    vStore,
		Config:   cfgStore,
		Quotas:   qs,
		IdleGate: gate,
		WriteCredentials: func(vault.StoredCredential) error {
			winCredWrites.Add(1)
			return nil
		},
		BindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			urlMu.Lock()
			lsEndpointURL = url
			urlMu.Unlock()
			return []uint32{28116}, nil
		},
		ForceBindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			urlMu.Lock()
			lsEndpointURL = url
			urlMu.Unlock()
			return []uint32{28116}, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "ais0861241406@gmail.com", ActiveModelPool: "gemini"}
		},
	})

	proxyRef := eng.AttachNewCloudCodeProxy(cloudUpstream.URL)
	proxySrv := httptest.NewServer(proxyRef)
	defer proxySrv.Close()
	wantProxyURL := proxySrv.URL + ccpaproxy.DefaultMountPrefix
	eng.SetProxyEndpointURL(wantProxyURL)

	// Per-step switch to melosy.chill@gmail.com while busy (deferred WinCred pending).
	if _, _, err := eng.QueueOrExecuteManualSwitch(context.Background(), "melosy.chill@gmail.com", switcher.ManualSwitchOptions{}, 30*time.Millisecond); err != nil {
		t.Fatal(err)
	}

	// Conversation A starts streaming (InFlightSteps == 1).
	convADone := make(chan error, 1)
	go func() {
		urlMu.Lock()
		curURL := lsEndpointURL
		urlMu.Unlock()
		resp, pErr := http.Post(curURL+"/v1internal:streamGenerateContent?alt=sse", "application/json",
			strings.NewReader(`{"project":"aicode-consumers","model":"gemini-4-neon-high","enabledCreditTypes":["GOOGLE_ONE_AI"],"request":{"conv":"A"}}`))
		if pErr != nil {
			convADone <- pErr
			return
		}
		_, _ = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			convADone <- fmt.Errorf("conv A status=%d", resp.StatusCode)
			return
		}
		convADone <- nil
	}()
	<-convAStarted

	// Simulate language_server.exe AntigravityHubAuthProvider.UpdateEndpointURL() resetting endpointURL to direct :443!
	urlMu.Lock()
	lsEndpointURL = direct443.URL
	urlMu.Unlock()

	// Fast proxy guard runs while Conversation A is STILL streaming (InFlightSteps == 1):
	eng.RebindCloudCodeProxyWhenStepIdle(context.Background())

	// Conversation B (MAIL SERVER Step 826) immediately fires a new LLM step using lsEndpointURL while Conv A is still open:
	urlMu.Lock()
	convBURL := lsEndpointURL
	urlMu.Unlock()
	respB, err := http.Post(convBURL+"/v1internal:streamGenerateContent?alt=sse", "application/json",
		strings.NewReader(`{"project":"aicode-consumers","model":"gemini-4-carbon-high","enabledCreditTypes":["GOOGLE_ONE_AI"],"request":{"conv":"B"}}`))
	if err != nil {
		close(releaseConvA)
		t.Fatal(err)
	}
	bodyB, _ := io.ReadAll(respB.Body)
	_ = respB.Body.Close()
	if respB.StatusCode != http.StatusOK {
		close(releaseConvA)
		t.Fatalf("Conversation B escaped to direct :443 and hit Error 2008! status=%d body=%s", respB.StatusCode, string(bodyB))
	}

	if gotWrites := winCredWrites.Load(); gotWrites != 0 {
		close(releaseConvA)
		t.Fatalf("expected 0 mid-turn WinCred writes while conversations active, got %d", gotWrites)
	}

	close(releaseConvA)
	if errA := <-convADone; errA != nil {
		t.Fatalf("Conversation A stream disturbed: %v", errA)
	}
}

// TestDeferredPerStepProxy_LiveSummaryAttributionAndPostStepInstantAutoSwitch verifies AC-3:
// 1) 1.5s live GetUserStatus quota fractions routed through the per-step proxy clamp QuotaStore and appear in
//    eng.EffectiveActiveSummary() even while raw.Email is still the stale WinCred email;
// 2) Completing a generation step through ccpaproxy triggers an immediate sub-2s active quota refresh & auto-switch
//    wakeup without waiting 8s-25s.
func TestDeferredPerStepProxy_LiveSummaryAttributionAndPostStepInstantAutoSwitch(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"stale-ram@example.com", "active-proxy@example.com", "healthy-backup@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	proxy5hReset := now.Add(3*time.Hour + 20*time.Minute).Truncate(time.Second).Format(time.RFC3339)
	stale5hReset := now.Add(1*time.Hour + 5*time.Minute).Truncate(time.Second).Format(time.RFC3339)
	wkReset := now.Add(96 * time.Hour).Truncate(time.Second).Format(time.RFC3339)

	var active5hBits atomic.Uint64
	active5hBits.Store(uint64(0x3fc1eb851eb851ec)) // ~0.14 initially
	setCloud5h := func(v float64) {
		var buf [8]byte
		_ = buf
		// store thousandths in int64 for simplicity
	}
	_ = setCloud5h
	var cloud5hMilli atomic.Int64
	cloud5hMilli.Store(140) // 14.0%

	cloudServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		switch {
		case strings.Contains(r.URL.Path, ":loadCodeAssist"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"cloudaicompanionProject":"aicode-consumers","paidTier":{"id":"g1-pro-tier","name":"Google AI Pro","availableCredits":[{"creditType":"GOOGLE_ONE_AI","creditAmount":"0","minimumCreditAmountForUsage":"50"}]}}`))
		case strings.Contains(r.URL.Path, ":retrieveUserQuotaSummary"):
			fh := 0.85
			rst := now.Add(4 * time.Hour).Format(time.RFC3339)
			if auth == "Bearer tok-active-proxy@example.com" {
				fh = float64(cloud5hMilli.Load()) / 1000.0
				rst = proxy5hReset
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"buckets": []map[string]any{
					{"bucketId": "gemini-weekly", "remainingFraction": 0.70, "resetTime": wkReset},
					{"bucketId": "gemini-5h", "remainingFraction": fh, "resetTime": rst},
				},
			})
		case strings.Contains(r.URL.Path, ":streamGenerateContent"):
			// Burn active-proxy down to 4.0% (below 5% threshold) during this step!
			if auth == "Bearer tok-active-proxy@example.com" {
				cloud5hMilli.Store(40)
			}
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("data: {\"done\":true}\n\n"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer cloudServer.Close()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	initCfg := cfgStore.Get()
	initCfg.AutoSwitchEnabled = true
	initCfg.QuotaThreshold = 0.05
	initCfg.WeeklyQuotaThreshold = 0.01
	initCfg.AllowPro = true
	initCfg.AllowUltra = false
	initCfg.PollIntervalSec = 300
	_, _ = cfgStore.Update(initCfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), cloudServer.URL)
	qs.Set(switcher.AccountQuota{
		Email: "stale-ram@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.60, FiveHourFraction: 0.0, WeeklyReset: wkReset, FiveHourReset: stale5hReset,
	})
	qs.Set(switcher.AccountQuota{
		Email: "active-proxy@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.70, FiveHourFraction: 0.14, WeeklyReset: wkReset, FiveHourReset: proxy5hReset,
	})
	qs.Set(switcher.AccountQuota{
		Email: "healthy-backup@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.82, FiveHourFraction: 0.92, WeeklyReset: wkReset, FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339),
	})

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			return 2, 0, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASRealtimeQuota_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	var liveFracMilli atomic.Int64
	liveFracMilli.Store(78) // 7.8% reported by GetUserStatus routed through proxy for active-proxy@example.com!

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:                 vStore,
		Config:                cfgStore,
		Quotas:                qs,
		IdleGate:              gate,
		WriteCredentials:      func(vault.StoredCredential) error { return nil },
		BindCloudCodeURL:      func(context.Context, string) ([]uint32, error) { return []uint32{28116}, nil },
		ForceBindCloudCodeURL: func(context.Context, string) ([]uint32, error) { return []uint32{28116}, nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			f := float64(liveFracMilli.Load()) / 1000.0
			return &idlegate.UserQuotaCreditsSummary{
				Email:                     "stale-ram@example.com",
				ActiveModelID:             "MODEL_PLACEHOLDER_M427",
				ActiveModelLabel:          "Gemini Carbon (High)",
				ActiveModelPool:           "gemini",
				ActiveModelFraction:       f,
				ActiveModelResetTime:      proxy5hReset,
				HasActiveModelQuota:       true,
				GeminiMinFraction:         f,
				HasGeminiQuota:            true,
				GeminiFiveHourMinFraction: f,
				HasGeminiFiveHourQuota:    true,
				MinModelFraction:          f,
				HasModelQuota:             true,
			}
		},
	})

	proxyRef := eng.AttachNewCloudCodeProxy(cloudServer.URL)
	proxySrv := httptest.NewServer(proxyRef)
	defer proxySrv.Close()
	eng.SetProxyEndpointURL(proxySrv.URL + ccpaproxy.DefaultMountPrefix)

	// Switch to active-proxy@example.com under deferred WinCred mode.
	if _, _, err := eng.QueueOrExecuteManualSwitch(context.Background(), "active-proxy@example.com", switcher.ManualSwitchOptions{}, 30*time.Millisecond); err != nil {
		t.Fatal(err)
	}

	// 1. EffectiveActiveSummary MUST attribute GetUserStatus's 7.8% (matching proxy5hReset) to active-proxy@example.com!
	effSum := eng.EffectiveActiveSummary()
	if effSum == nil || effSum.Email != "active-proxy@example.com" {
		t.Fatalf("expected EffectiveActiveSummary email=active-proxy@example.com, got %+v", effSum)
	}
	if effSum.GeminiFiveHourMinFraction > 0.085 {
		t.Fatalf("expected live 7.8%% GetUserStatus quota to clamp EffectiveActiveSummary immediately (<=0.085), got %.4f", effSum.GeminiFiveHourMinFraction)
	}
	qClamped, _ := qs.Get("active-proxy@example.com")
	if qClamped.FiveHourFraction > 0.085 {
		t.Fatalf("expected QuotaStore FiveHourFraction for active-proxy@example.com to clamp to 7.8%% in real time, got %.4f", qClamped.FiveHourFraction)
	}

	// 2. Start Engine.Run and execute a generation step that burns active-proxy down to 4.0% (<= 5%):
	//    Post-step hook MUST refresh quota and auto-switch to healthy-backup@example.com in < 3.8s (far below old 8s-12s lag)!
	runCtx, cancelRun := context.WithCancel(context.Background())
	defer cancelRun()
	go eng.Run(runCtx)

	// Wait past the 3s per-step switch cooldown before firing a FAST (<100ms) burn step so "start" and "done"
	// occur <100ms apart — "done" MUST NOT be dropped by "start"'s cooldown!
	time.Sleep(3100 * time.Millisecond)
	stepStart := time.Now()
	resp, err := http.Post(
		proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"aicode-consumers","model":"gemini-4-carbon-high","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	switchedFast := false
	deadline := time.Now().Add(950 * time.Millisecond)
	for time.Now().Before(deadline) {
		if st := eng.Status(); st.ActiveEmail == "healthy-backup@example.com" {
			switchedFast = true
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	if !switchedFast {
		t.Fatalf("expected sub-2s post-step quota refresh + auto-switch to healthy-backup@example.com (elapsed=%v), current active=%q",
			time.Since(stepStart), eng.Status().ActiveEmail)
	}
}

// TestSupportsRequiredModelsAndPreGenValidation_BidirectionalWireSlugAndPlaceholder verifies AC-4:
// Wire model slugs ("gemini-4-carbon-high") match internal enum placeholders ("MODEL_PLACEHOLDER_M427")
// in both SupportedModels, UnsupportedModels, RankCandidatesForPoolAndModels, and pre-generation proxy validation.
func TestSupportsRequiredModelsAndPreGenValidation_BidirectionalWireSlugAndPlaceholder(t *testing.T) {
	qCompatible := switcher.AccountQuota{
		Email:            "supports-carbon@example.com",
		Tier:             "PRO",
		WeeklyFraction:   0.70,
		FiveHourFraction: 0.75,
		SupportedModels:  []string{"MODEL_PLACEHOLDER_M532", "MODEL_PLACEHOLDER_M427"},
	}
	qUnsupported := switcher.AccountQuota{
		Email:             "melosy.pop@example.com",
		Tier:              "PRO",
		WeeklyFraction:    0.80,
		FiveHourFraction:  0.85,
		SupportedModels:   []string{"MODEL_PLACEHOLDER_M532"},
		UnsupportedModels: []string{"MODEL_PLACEHOLDER_M427"},
	}

	if !qCompatible.SupportsRequiredModels([]string{"gemini-4-carbon-high"}) {
		t.Fatal("expected account with MODEL_PLACEHOLDER_M427 in SupportedModels to support wire slug gemini-4-carbon-high")
	}
	if qUnsupported.SupportsRequiredModels([]string{"gemini-4-carbon-high"}) {
		t.Fatal("expected account with MODEL_PLACEHOLDER_M427 in UnsupportedModels to reject wire slug gemini-4-carbon-high")
	}

	now := time.Now().UTC()
	creds := []vault.StoredCredential{
		{Email: "melosy.pop@example.com", AccessToken: "tok-pop", RefreshToken: "rt-pop", Expiry: now.Add(time.Hour), Tier: "PRO", Status: "on"},
		{Email: "supports-carbon@example.com", AccessToken: "tok-ok", RefreshToken: "rt-ok", Expiry: now.Add(time.Hour), Tier: "PRO", Status: "on"},
	}
	quotas := map[string]switcher.AccountQuota{
		"melosy.pop@example.com":      qUnsupported,
		"supports-carbon@example.com": qCompatible,
	}
	cfg := switcher.DefaultConfig()
	cfg.AllowPro = true
	ranked := switcher.RankCandidatesForPoolAndModels(creds, quotas, nil, "exhausted@example.com", cfg, "gemini", []string{"gemini-4-carbon-high"})
	if len(ranked) < 2 || ranked[0].Email != "supports-carbon@example.com" {
		t.Fatalf("expected supports-carbon@example.com ranked #1 ahead of melosy.pop@example.com (which lacks M427), got %+v", ranked)
	}
}
