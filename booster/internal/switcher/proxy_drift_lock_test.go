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

func TestProxyDriftLock_StepBoundaryDeferralCheckHubsAuthValidAndActiveTrafficHeal(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"stale-ram@example.com", "active-proxy@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{
		Email: "active-proxy@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.72, FiveHourFraction: 0.85,
		WeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(3 * time.Hour).Format(time.RFC3339),
	})

	streamStarted := make(chan struct{})
	releaseStream := make(chan struct{})
	var firstStepOnce sync.Once
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		if fl, ok := w.(http.Flusher); ok {
			_, _ = w.Write([]byte("data: {\"ok\":true}\n\n"))
			fl.Flush()
		}
		firstStepOnce.Do(func() {
			close(streamStarted)
			<-releaseStream
		})
	}))
	defer up.Close()

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			return 2, 1, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASProxyDriftLock_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	var mu sync.Mutex
	lsEndpointURL := ccpaproxy.DefaultUpstreamBaseURL
	var forceRebindWhileInFlight atomic.Int32
	var proxyRef *ccpaproxy.Proxy

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		IdleGate:         gate,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			return target, true, nil
		},
		BindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			mu.Lock()
			lsEndpointURL = url
			mu.Unlock()
			return []uint32{35388}, nil
		},
		ForceBindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			if proxyRef != nil && proxyRef.InFlightSteps() > 0 {
				forceRebindWhileInFlight.Add(1)
			}
			mu.Lock()
			lsEndpointURL = url
			mu.Unlock()
			return []uint32{35388}, nil
		},
		// Simulate real language_server.exe GetAuthStatus -> evaluateCurrentAuthWithCause -> UpdateEndpointURL() resetting endpointURL!
		CheckHubsAuthValid: func(_ context.Context) (bool, int) {
			mu.Lock()
			lsEndpointURL = ccpaproxy.DefaultUpstreamBaseURL
			mu.Unlock()
			return true, 1
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "stale-ram@example.com", ActiveModelPool: "gemini"}
		},
	})

	proxyRef = eng.AttachNewCloudCodeProxy(up.URL)
	proxyHTTP := httptest.NewServer(proxyRef)
	defer proxyHTTP.Close()
	wantProxyURL := proxyHTTP.URL + ccpaproxy.DefaultMountPrefix
	eng.SetProxyEndpointURL(wantProxyURL)

	// Switch while busy -> deferred WinCred pending, active-proxy@example.com active on proxy
	res, queued, swErr := eng.QueueOrExecuteManualSwitch(context.Background(), "active-proxy@example.com", switcher.ManualSwitchOptions{}, 30*time.Millisecond)
	if swErr != nil || queued || res.ToEmail != "active-proxy@example.com" {
		t.Fatalf("expected instant per-step switch to active-proxy@example.com, got res=%+v queued=%v err=%v", res, queued, swErr)
	}

	// 1. CheckHubsAuthValid inside CommitDeferredWinCredIfSafe resets lsEndpointURL -> Engine MUST immediately heal it back!
	_ = eng.CommitDeferredWinCredIfSafe(context.Background())
	mu.Lock()
	gotAfterAuthCheck := lsEndpointURL
	mu.Unlock()
	if gotAfterAuthCheck != wantProxyURL {
		t.Fatalf("expected CommitDeferredWinCredIfSafe to re-lock lsEndpointURL after CheckHubsAuthValid reset, got %q (want %q)", gotAfterAuthCheck, wantProxyURL)
	}

	// 2. Open an active SSE stream (InFlightSteps == 1), simulate background storage_sync resetting lsEndpointURL mid-stream,
	// and call RebindCloudCodeProxyWhenStepIdle: it MUST NOT call ForceBindCloudCodeURL mid-stream, and MUST auto-rebind
	// the instant the SSE stream finishes (even though LastActivityAt is < 100ms ago, i.e., < 6s)!
	reqDone := make(chan error, 1)
	go func() {
		resp, postErr := http.Post(
			wantProxyURL+"/v1internal:streamGenerateContent?alt=sse",
			"application/json",
			strings.NewReader(`{"project":"aicode-consumers","model":"gemini-3-pro","request":{"contents":[]}}`),
		)
		if postErr != nil {
			reqDone <- postErr
			return
		}
		_, _ = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		reqDone <- nil
	}()

	select {
	case <-streamStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for SSE stream to start")
	}

	mu.Lock()
	lsEndpointURL = ccpaproxy.DefaultUpstreamBaseURL
	mu.Unlock()

	eng.RebindCloudCodeProxyWhenStepIdle(context.Background())
	if got := forceRebindWhileInFlight.Load(); got < 1 {
		t.Fatalf("RebindCloudCodeProxyWhenStepIdle MUST immediately re-lock ForceBindCloudCodeURL even while InFlightSteps > 0 to protect sibling concurrent conversations, got %d", got)
	}
	mu.Lock()
	gotMidStreamLock := lsEndpointURL
	mu.Unlock()
	if gotMidStreamLock != wantProxyURL {
		t.Fatalf("expected immediate mid-stream re-lock to %q while sibling stream is active, got %q", wantProxyURL, gotMidStreamLock)
	}

	close(releaseStream)
	if err := <-reqDone; err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(time.Second)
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
	gotAfterStreamEnd := lsEndpointURL
	mu.Unlock()
	if gotAfterStreamEnd != wantProxyURL {
		t.Fatalf("expected OnStepIdle boundary to re-lock lsEndpointURL immediately when SSE stream ended (<6s activity!), got %q", gotAfterStreamEnd)
	}

	// 3. Even <100ms after proxy traffic (LastActivityAt < 6s!), SchedulePostUISyncProxyRelock MUST re-lock drifted lsEndpointURL!
	mu.Lock()
	lsEndpointURL = ccpaproxy.DefaultUpstreamBaseURL
	mu.Unlock()
	eng.SchedulePostUISyncProxyRelock()

	deadline2 := time.Now().Add(900 * time.Millisecond)
	for time.Now().Before(deadline2) {
		mu.Lock()
		cur := lsEndpointURL
		mu.Unlock()
		if cur == wantProxyURL {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	mu.Lock()
	gotAfterUISync := lsEndpointURL
	mu.Unlock()
	if gotAfterUISync != wantProxyURL {
		t.Fatalf("expected SchedulePostUISyncProxyRelock to heal post-UI-sync GetAuthStatus reset within <900ms, got %q", gotAfterUISync)
	}
}

func TestProxyDriftLock_PreGenerationZeroQuotaTargetRotatesBeforeUpstream429(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"zero-wk@example.com", "healthy-pro@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		})
	}
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	c := cfgStore.Get()
	c.AutoSwitchEnabled = true
	c.QuotaThreshold = 0.20
	c.WeeklyQuotaThreshold = 0.01
	_, _ = cfgStore.Update(c)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{
		Email: "zero-wk@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.0, FiveHourFraction: 0.0, AICreditsAmount: 0, AICreditsMinUse: 50,
		WeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339),
	})
	qs.Set(switcher.AccountQuota{
		Email: "healthy-pro@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.65, FiveHourFraction: 0.88, AICreditsAmount: 0, AICreditsMinUse: 50,
		WeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339),
	})

	var mu sync.Mutex
	var seenAuths []string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seenAuths = append(seenAuths, r.Header.Get("Authorization"))
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer up.Close()

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS:        func(_ context.Context, target string) (string, bool, error) { return target, true, nil },
		BindCloudCodeURL: func(_ context.Context, _ string) ([]uint32, error) { return []uint32{35388}, nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "zero-wk@example.com", ActiveModelPool: "gemini"}
		},
	})
	p := eng.AttachNewCloudCodeProxy(up.URL)
	proxySrv := httptest.NewServer(p)
	defer proxySrv.Close()
	eng.SetProxyEndpointURL(proxySrv.URL + ccpaproxy.DefaultMountPrefix)

	resp, err := http.Post(
		proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"aicode-consumers","model":"gemini-3-pro","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}
	mu.Lock()
	gotAuths := append([]string(nil), seenAuths...)
	mu.Unlock()
	if len(gotAuths) != 1 || gotAuths[0] != "Bearer tok-healthy-pro@example.com" {
		t.Fatalf("expected zero-quota target to rotate BEFORE upstream request (1 hit with healthy-pro), got %v", gotAuths)
	}
}

func TestActiveSummaryNeverBlanksOnTransientColdGetUserStatusTimeout(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "yocreatorhub@example.com", AccessToken: "tok-yo", RefreshToken: "rt-yo",
		Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
	})
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{
		Email: "yocreatorhub@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.18, FiveHourFraction: 0.49,
		WeeklyReset: now.Add(8 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(2 * time.Hour).Format(time.RFC3339),
	})

	var returnNil atomic.Bool
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS:        func(_ context.Context, target string) (string, bool, error) { return target, true, nil },
		BindCloudCodeURL: func(_ context.Context, _ string) ([]uint32, error) { return []uint32{35388}, nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			if returnNil.Load() {
				return nil
			}
			return &idlegate.UserQuotaCreditsSummary{
				Email:            "yocreatorhub@example.com",
				ActiveModelLabel: "Gemini Neon (High)",
				ActiveModelPool:  "gemini",
			}
		},
	})
	_ = eng.AttachNewCloudCodeProxy("http://127.0.0.1:1")
	eng.SetProxyEndpointURL("http://127.0.0.1:18990/cloudcode-pa")

	st1 := eng.Status()
	if st1.ActiveEmail != "yocreatorhub@example.com" {
		t.Fatalf("expected initial ActiveEmail=yocreatorhub@example.com, got %q", st1.ActiveEmail)
	}

	// Simulate transient cold-cache GetUserStatus timeout right after SetCloudCodeURL resetCaches while DeferredWinCredPending == false!
	returnNil.Store(true)
	st2 := eng.Status()
	if st2.ActiveEmail != "yocreatorhub@example.com" {
		t.Fatalf("expected Status().ActiveEmail NOT to blank to empty string on transient GetUserStatus timeout, got %q", st2.ActiveEmail)
	}
	hasActiveRow := false
	for _, acc := range st2.Accounts {
		if acc.Email == "yocreatorhub@example.com" && acc.IsActive {
			hasActiveRow = true
			break
		}
	}
	if !hasActiveRow {
		t.Fatal("expected yocreatorhub@example.com to remain marked IsActive=true across transient GetUserStatus timeout")
	}

	// Also verify idlegate.InvalidateDefaultUserStatusSummaryCache is callable without panic.
	idlegate.InvalidateDefaultUserStatusSummaryCache()
}

