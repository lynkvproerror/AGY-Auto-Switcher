package switcher_test

import (
	"context"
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

// TestPostLoadCodeAssist_HealsPeriodicSixMinuteAuthResetBeforeNextGenerationStep reproduces the exact 90e8252f step-6112
// timing window:
//  1. Account A (exhausted.resident@example.com) is still resident in language_server.exe RAM with 0% 5h quota & 0 AI credits,
//     while Per-Step Proxy has switched to healthy Account B (healthy.proxy@example.com) with WinCred commit
//     deferred because a background render task is busy.
//  2. Every ~5-6 minutes (:16), language_server.exe's internal authStatusCache TTL expires, running ValidateAndOnboardAccount
//     which sends /v1internal:loadCodeAssist through ccpaproxy and <2ms later calls UpdateEndpointURL() to silently reset
//     endpointURL in RAM back to https://daily-cloudcode-pa.googleapis.com (with 0 log lines written).
//  3. Engine MUST re-lock SetCloudCodeURL within <200ms of that :loadCodeAssist completion so the very first subsequent
//     streamGenerateContent step routes through ccpaproxy with Account B instead of leaking directly to upstream with
//     Account A and failing with HTTP 429 Error 2008.
func TestPostLoadCodeAssist_HealsPeriodicSixMinuteAuthResetBeforeNextGenerationStep(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, acc := range []vault.AccountInput{
		{
			Email: "exhausted.resident@example.com", AccessToken: "tok-linh-exhausted", RefreshToken: "rt-linh",
			Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		},
		{
			Email: "healthy.proxy@example.com", AccessToken: "tok-lynkv-healthy", RefreshToken: "rt-lynkv",
			Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		},
	} {
		if err := vStore.SaveAuthenticatedAccount(acc); err != nil {
			t.Fatal(err)
		}
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{
		Email: "exhausted.resident@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		FiveHourFraction: 0.0, WeeklyFraction: 0.42, MinModelFraction: 0.0,
		FiveHourReset: now.Add(90 * time.Minute).Format(time.RFC3339),
		WeeklyReset:   now.Add(4 * 24 * time.Hour).Format(time.RFC3339),
		LastUpdated:   now,
	})
	qs.Set(switcher.AccountQuota{
		Email: "healthy.proxy@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		FiveHourFraction: 0.50, WeeklyFraction: 0.54, MinModelFraction: 0.50,
		FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339),
		WeeklyReset:   now.Add(5 * 24 * time.Hour).Format(time.RFC3339),
		LastUpdated:   now,
	})

	var directLeak2008 atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		bodyBytes, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		if strings.Contains(r.URL.Path, ":streamGenerateContent") {
			if strings.Contains(auth, "tok-linh-exhausted") || strings.Contains(string(bodyBytes), "enabledCreditTypes") {
				directLeak2008.Add(1)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":{"code":429,"message":"Your AI credits balance is too low to continue.","status":"RESOURCE_EXHAUSTED","details":[{"reason":"INSUFFICIENT_G1_CREDITS_BALANCE"}]}}`))
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"cloudaicompanionProject":"aicode-consumers","ok":true}`))
	}))
	defer upstream.Close()

	var mu sync.Mutex
	lsEndpointURL := upstream.URL
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			// Background FL64.exe task keeps session busy so WinCred commit is deferred
			return 1, 0, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASPostLoadCA_%d`, time.Now().UnixNano()),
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
		ReadStoredEmail:  func() string { return "exhausted.resident@example.com" },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{
				Email:             "exhausted.resident@example.com",
				UserTierID:        "g1-pro-tier",
				UserTierName:      "Google AI Pro",
				GeminiMinFraction: 0.0,
				MinModelFraction:  0.0,
				ActiveModelPool:   "gemini",
			}
		},
		BindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			mu.Lock()
			lsEndpointURL = url
			mu.Unlock()
			return []uint32{22688}, nil
		},
		ForceBindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			mu.Lock()
			lsEndpointURL = url
			mu.Unlock()
			return []uint32{22688}, nil
		},
	})

	proxyRef := eng.AttachNewCloudCodeProxy(upstream.URL)
	proxyHTTP := httptest.NewServer(proxyRef)
	defer proxyHTTP.Close()
	wantProxyURL := proxyHTTP.URL + ccpaproxy.DefaultMountPrefix
	eng.SetProxyEndpointURL(wantProxyURL)

	// Trigger per-step proxy switch to healthy.proxy@example.com while session is busy
	res, err := eng.SwitchManualWithOptions(context.Background(), "healthy.proxy@example.com", switcher.ManualSwitchOptions{})
	if err != nil || !strings.EqualFold(res.ToEmail, "healthy.proxy@example.com") {
		t.Fatalf("expected per-step proxy switch to healthy.proxy@example.com, res=%+v err=%v", res, err)
	}

	// Wait past SchedulePostUISyncProxyRelock's +860ms window, then simulate the 1-time cold-cache :loadCodeAssist
	// rebuild caused by the latest SetCloudCodeURL so the steady-state 6-minute :16 idle gap is tested cleanly.
	time.Sleep(1050 * time.Millisecond)
	initResp, err := http.Post(wantProxyURL+"/v1internal:loadCodeAssist", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(initResp.Body)
	_ = initResp.Body.Close()

	// Now simulate the 6-minute :16 internal ValidateAndOnboardAccount cycle:
	// language_server.exe sends :loadCodeAssist to its current lsEndpointURL, and 1ms after response returns,
	// UpdateEndpointURL() silently resets lsEndpointURL in RAM back to upstream.URL!
	mu.Lock()
	curBeforeTick := lsEndpointURL
	mu.Unlock()
	tickResp, err := http.Post(curBeforeTick+"/v1internal:loadCodeAssist", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(tickResp.Body)
	_ = tickResp.Body.Close()

	time.Sleep(1 * time.Millisecond)
	mu.Lock()
	lsEndpointURL = upstream.URL // Silent UpdateEndpointURL() reset inside language_server.exe RAM
	mu.Unlock()

	// Wait up to 220ms for Post-LoadCodeAssist Guard to re-lock lsEndpointURL BEFORE step 6112 fires
	deadline := time.Now().Add(220 * time.Millisecond)
	for time.Now().Before(deadline) {
		mu.Lock()
		cur := lsEndpointURL
		mu.Unlock()
		if cur == wantProxyURL {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Background task finishes and step 6112 fires using whatever lsEndpointURL is currently in language_server.exe RAM
	// along with stale in-RAM token tok-linh-exhausted and unstripped enabledCreditTypes!
	mu.Lock()
	stepBaseURL := lsEndpointURL
	mu.Unlock()
	req, err := http.NewRequest(
		http.MethodPost,
		stepBaseURL+"/v1internal:streamGenerateContent?alt=sse",
		strings.NewReader(`{"project":"aicode-consumers","model":"gemini-4-carbon-high","enabledCreditTypes":["GOOGLE_ONE_AI"],"request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer tok-linh-exhausted")
	req.Header.Set("Content-Type", "application/json")
	stepResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	stepBody, _ := io.ReadAll(stepResp.Body)
	_ = stepResp.Body.Close()

	if directLeak2008.Load() != 0 || stepResp.StatusCode != http.StatusOK {
		t.Fatalf("CRITICAL: step 6112 leaked directly to upstream after :16 reset (leaks=%d status=%d baseURL=%q body=%s)",
			directLeak2008.Load(), stepResp.StatusCode, stepBaseURL, string(stepBody))
	}
}

// TestPostLoadCodeAssist_OnePermitCacheRebuildAndAntiOscillationNeverLoop proves:
//  1. When ForceBindCloudCodeURL triggers language_server.exe's own cold-cache :loadCodeAssist + :fetchAvailableModels
//     rebuild, the 1-token permit absorbs that rebuild cleanly (total rebinds == 1, zero infinite loop).
//  2. If an explicit rebind (e.g. UI-Sync/Lease) happens at :15 (consuming its 1 rebuild permit) and a real :16 auth
//     validation :loadCodeAssist fires 400ms later and resets lsEndpointURL, Engine STILL relocks promptly.
//  3. Pathological back-to-back :loadCodeAssist bursts within 2.5s after an auto-relock cannot oscillate.
func TestPostLoadCodeAssist_OnePermitCacheRebuildAndAntiOscillationNeverLoop(t *testing.T) {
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

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"cloudaicompanionProject":"aicode-consumers"}`))
	}))
	defer upstream.Close()

	var mu sync.Mutex
	lsEndpointURL := upstream.URL
	var forceBindCalls atomic.Int32
	var autoRebuildEnabled atomic.Bool

	fireColdCacheRebuild := func(targetURL string) {
		go func() {
			time.Sleep(80 * time.Millisecond)
			for _, ep := range []string{"/v1internal:loadCodeAssist", "/v1internal:fetchAvailableModels"} {
				resp, err := http.Post(targetURL+ep, "application/json", strings.NewReader(`{}`))
				if err == nil {
					_, _ = io.ReadAll(resp.Body)
					_ = resp.Body.Close()
				}
			}
		}()
	}

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		BindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			mu.Lock()
			lsEndpointURL = url
			mu.Unlock()
			if autoRebuildEnabled.Load() {
				fireColdCacheRebuild(url)
			}
			return []uint32{22688}, nil
		},
		ForceBindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			forceBindCalls.Add(1)
			mu.Lock()
			lsEndpointURL = url
			mu.Unlock()
			if autoRebuildEnabled.Load() {
				fireColdCacheRebuild(url)
			}
			return []uint32{22688}, nil
		},
	})

	proxyRef := eng.AttachNewCloudCodeProxy(upstream.URL)
	proxyHTTP := httptest.NewServer(proxyRef)
	defer proxyHTTP.Close()
	wantProxyURL := proxyHTTP.URL + ccpaproxy.DefaultMountPrefix

	autoRebuildEnabled.Store(true)
	eng.SetProxyEndpointURL(wantProxyURL)
	// Wait for SetProxyEndpointURL's initial cold-cache rebuild to finish
	time.Sleep(260 * time.Millisecond)
	forceBindCalls.Store(0)

	// Case 1: External :16 auth validation :loadCodeAssist resets lsEndpointURL -> triggers 1 relock,
	// which triggers 1 cold-cache :loadCodeAssist + :fetchAvailableModels rebuild -> MUST stop at 1 relock (0 loop)!
	resp1, err := http.Post(wantProxyURL+"/v1internal:loadCodeAssist", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp1.Body)
	_ = resp1.Body.Close()
	mu.Lock()
	lsEndpointURL = upstream.URL
	mu.Unlock()

	time.Sleep(550 * time.Millisecond)
	mu.Lock()
	gotURL1 := lsEndpointURL
	mu.Unlock()
	if gotURL1 != wantProxyURL {
		t.Fatalf("expected lsEndpointURL relocked to %q, got %q", wantProxyURL, gotURL1)
	}
	if calls := forceBindCalls.Load(); calls != 1 {
		t.Fatalf("expected exactly 1 ForceBindCloudCodeURL call (0 cascade loop on cold-cache rebuild), got %d", calls)
	}

	// Case 2: Pathological burst of 3 extra :loadCodeAssist calls within the 2.5s anti-oscillation floor -> 0 additional relocks
	for i := 0; i < 3; i++ {
		r, err := http.Post(wantProxyURL+"/v1internal:loadCodeAssist", "application/json", strings.NewReader(`{}`))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.ReadAll(r.Body)
		_ = r.Body.Close()
	}
	time.Sleep(220 * time.Millisecond)
	if calls := forceBindCalls.Load(); calls != 1 {
		t.Fatalf("expected 2.5s anti-oscillation floor to cap pathological burst at 1 total call, got %d", calls)
	}

	// Case 3: Wait past 2.5s floor; trigger an explicit ForceRebindCloudCodeProxy at :15 (which triggers & consumes its 1 rebuild),
	// then 350ms later trigger a real :16 auth-validation :loadCodeAssist reset -> MUST still relock!
	time.Sleep(2400 * time.Millisecond)
	forceBindCalls.Store(0)
	if !eng.ForceRebindCloudCodeProxy(context.Background()) {
		t.Fatal("expected explicit ForceRebindCloudCodeProxy to succeed")
	}
	// Let the explicit rebind's cold-cache rebuild run & consume its 1 permit
	time.Sleep(260 * time.Millisecond)
	if calls := forceBindCalls.Load(); calls != 1 {
		t.Fatalf("expected explicit rebind + rebuild to stay at 1 call, got %d", calls)
	}

	// Now 350ms after the explicit :15 rebind, the :16 auth validation fires :loadCodeAssist and resets lsEndpointURL!
	resp3, err := http.Post(wantProxyURL+"/v1internal:loadCodeAssist", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp3.Body)
	_ = resp3.Body.Close()
	mu.Lock()
	lsEndpointURL = upstream.URL
	mu.Unlock()

	time.Sleep(500 * time.Millisecond)
	mu.Lock()
	gotURL3 := lsEndpointURL
	mu.Unlock()
	if gotURL3 != wantProxyURL {
		t.Fatalf("expected :16 auth reset right after :15 explicit rebind to still be relocked to %q, got %q", wantProxyURL, gotURL3)
	}
	if calls := forceBindCalls.Load(); calls != 2 {
		t.Fatalf("expected 2 total ForceBindCloudCodeURL calls (1 explicit + 1 :16 heal), got %d", calls)
	}
}
