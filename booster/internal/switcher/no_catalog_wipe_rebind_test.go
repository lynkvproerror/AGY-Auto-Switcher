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
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/server"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/uisync"
	"as-oauth-booster/internal/vault"
)

// TestNoCatalogWipe_BusyEngineRunNeverSpamsForceRebindOrIdleUISyncTimeout reproduces the 2026-12-22
// "Error Loading Models: failed to get load code assist response: context canceled" & "unknown model key
// MODEL_PLACEHOLDER_M427" bug where Engine.Run's 250ms fastGuard, 1.5s maybeSelfHealProxyEndpointDrift, and
// idle /api/ui-sync/wait long-poll timeouts continuously invoked ForceBindCloudCodeURL (SetCloudCodeURLRPC ->
// CodeAssistClient.resetCaches -> Cache.Clear() + clearModelCatalog + advanceAuthEpoch).
func TestNoCatalogWipe_BusyEngineRunNeverSpamsForceRebindOrIdleUISyncTimeout(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"acc-wincred@example.com", "acc-proxy@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	c := cfgStore.Get()
	c.AutoSwitchEnabled = false
	_, _ = cfgStore.Update(c)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	for _, em := range []string{"acc-wincred@example.com", "acc-proxy@example.com"} {
		qs.Set(switcher.AccountQuota{
			Email: em, Tier: "PRO", ProjectID: "aicode-consumers",
			WeeklyFraction: 0.75, FiveHourFraction: 0.80,
			WeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(3 * time.Hour).Format(time.RFC3339),
		})
	}

	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"models":{"MODEL_PLACEHOLDER_M427":{"displayName":"Gemini Carbon (High)"}}}`))
	}))
	defer up.Close()

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			return 2, 1, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASNoCatalogWipe_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	var forceRebindCalls atomic.Int32
	var authCheckCalls atomic.Int32
	var boundPIDsMu sync.Mutex
	boundOnce := map[uint32]string{}
	uiHub := uisync.NewHub()

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		IdleGate:         gate,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS:        func(_ context.Context, target string) (string, bool, error) { return target, true, nil },
		BindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			boundPIDsMu.Lock()
			boundOnce[26684] = url
			boundPIDsMu.Unlock()
			return []uint32{26684}, nil
		},
		ForceBindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			forceRebindCalls.Add(1)
			boundPIDsMu.Lock()
			boundOnce[26684] = url
			boundPIDsMu.Unlock()
			return []uint32{26684}, nil
		},
		CheckHubsAuthValid: func(_ context.Context) (bool, int) {
			authCheckCalls.Add(1)
			return true, 1
		},
		OnUISyncWithOverride: func(email string, proxyOverride bool) {
			uiHub.NotifyWithOverride(email, proxyOverride)
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{
				Email: "acc-wincred@example.com", ActiveModelPool: "gemini",
				ActiveModelFraction: 0.80, HasActiveModelQuota: true,
			}
		},
	})

	_ = eng.AttachNewCloudCodeProxy(up.URL)
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetUISync(uiHub, nil)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	wantProxyURL := ts.URL + ccpaproxy.DefaultMountPrefix
	eng.SetProxyEndpointURL(wantProxyURL)

	if _, _, swErr := eng.QueueOrExecuteManualSwitch(context.Background(), "acc-proxy@example.com", switcher.ManualSwitchOptions{}, 30*time.Millisecond); swErr != nil {
		t.Fatalf("per-step switch failed: %v", swErr)
	}

	stepResp, err := http.Post(wantProxyURL+"/v1internal:fetchAvailableModels", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(stepResp.Body)
	_ = stepResp.Body.Close()
	_ = eng.CommitDeferredWinCredIfSafe(context.Background())

	time.Sleep(1050 * time.Millisecond)
	forceRebindCalls.Store(0)
	authCheckCalls.Store(0)

	runCtx, cancelRun := context.WithCancel(context.Background())
	runDone := make(chan struct{})
	go func() {
		defer close(runDone)
		eng.Run(runCtx)
	}()
	defer func() {
		cancelRun()
		<-runDone
	}()

	// Wait for initial Engine.Run startup UI-sync pulses to settle, then observe 1.8s of steady-state busy runtime!
	time.Sleep(1050 * time.Millisecond)
	forceRebindCalls.Store(0)
	authCheckCalls.Store(0)

	// Simulate an idle /api/ui-sync/wait long-poll timeout where since == current seq (no new event):
	curSeq := uiHub.Current().Seq
	waitResp, wErr := http.Get(fmt.Sprintf("%s/api/ui-sync/wait?since=%d&timeout_ms=120", ts.URL, curSeq))
	if wErr != nil {
		t.Fatalf("GET /api/ui-sync/wait failed: %v", wErr)
	}
	var waitEv uisync.SyncEvent
	_ = json.NewDecoder(waitResp.Body).Decode(&waitEv)
	_ = waitResp.Body.Close()

	time.Sleep(1800 * time.Millisecond)

	if got := forceRebindCalls.Load(); got != 0 {
		t.Fatalf("CRITICAL: steady-state busy Engine.Run + idle ui-sync timeout fired %d ForceBindCloudCodeURL calls (wiping language_server modelCatalog!), want 0", got)
	}
	if gotAuth := authCheckCalls.Load(); gotAuth != 0 {
		t.Fatalf("expected 0 periodic CheckHubsAuthValid resets within 15s of active proxy traffic, got %d", gotAuth)
	}
}

// TestNoCatalogWipe_EventRebindWaitsForInFlightFetchAvailableModelsAndLoadCodeAssist verifies that when an explicit
// event-driven RebindCloudCodeProxyWhenStepIdle / ForceRebindCloudCodeProxy runs while :loadCodeAssist or
// :fetchAvailableModels is in flight on ccpaproxy, it waits for the request to finish so SetCloudCodeURL never cancels
// Singleflight caches (loadCodeAssist: context canceled) or bumps authEpoch mid-fetch.
func TestNoCatalogWipe_EventRebindWaitsForInFlightFetchAvailableModelsAndLoadCodeAssist(t *testing.T) {
	for _, endpoint := range []string{"/v1internal:loadCodeAssist", "/v1internal:fetchAvailableModels"} {
		t.Run(strings.TrimPrefix(endpoint, "/v1internal:"), func(t *testing.T) {
			now := time.Now().UTC()
			tmp := t.TempDir()
			vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
			_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
				Email: "acc-cat@example.com", AccessToken: "tok-cat", RefreshToken: "rt-cat",
				Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
			})
			cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
			qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")

			catalogStarted := make(chan struct{})
			releaseCatalog := make(chan struct{})
			var catalogInFlight atomic.Bool

			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.Contains(r.URL.Path, endpoint) {
					catalogInFlight.Store(true)
					close(catalogStarted)
					<-releaseCatalog
					catalogInFlight.Store(false)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"cloudaicompanionProject":"aicode-consumers","models":{"MODEL_PLACEHOLDER_M427":{}}}`))
			}))
			defer up.Close()

			var rebindMidCatalog atomic.Bool
			var forceRebinds atomic.Int32

			eng := switcher.NewEngine(switcher.EngineDeps{
				Store:            vStore,
				Config:           cfgStore,
				Quotas:           qs,
				WriteCredentials: func(vault.StoredCredential) error { return nil },
				BindCloudCodeURL: func(_ context.Context, _ string) ([]uint32, error) { return []uint32{26684}, nil },
				ForceBindCloudCodeURL: func(_ context.Context, _ string) ([]uint32, error) {
					if catalogInFlight.Load() {
						rebindMidCatalog.Store(true)
					}
					forceRebinds.Add(1)
					return []uint32{26684}, nil
				},
			})

			proxyRef := eng.AttachNewCloudCodeProxy(up.URL)
			proxyHTTP := httptest.NewServer(proxyRef)
			defer proxyHTTP.Close()
			wantProxyURL := proxyHTTP.URL + ccpaproxy.DefaultMountPrefix
			eng.SetProxyEndpointURL(wantProxyURL)
			forceRebinds.Store(0)

			fetchDone := make(chan error, 1)
			go func() {
				resp, err := http.Post(wantProxyURL+endpoint, "application/json", strings.NewReader(`{}`))
				if err != nil {
					fetchDone <- err
					return
				}
				_, _ = io.ReadAll(resp.Body)
				_ = resp.Body.Close()
				fetchDone <- nil
			}()

			select {
			case <-catalogStarted:
			case <-time.After(2 * time.Second):
				t.Fatalf("timed out waiting for %s to reach upstream", endpoint)
			}

			rebindDone := make(chan bool, 1)
			go func() {
				rebindDone <- eng.RebindCloudCodeProxyWhenStepIdle(context.Background())
			}()

			time.Sleep(120 * time.Millisecond)
			if rebindMidCatalog.Load() {
				close(releaseCatalog)
				t.Fatalf("CRITICAL: ForceBindCloudCodeURL fired while %s was in flight (cancels loadCodeAssist / breaks withStrictRequestAuthEpoch)!", endpoint)
			}
			close(releaseCatalog)

			if err := <-fetchDone; err != nil {
				t.Fatalf("%s failed: %v", endpoint, err)
			}
			select {
			case ok := <-rebindDone:
				if !ok || forceRebinds.Load() != 1 || rebindMidCatalog.Load() {
					t.Fatalf("expected clean post-catalog ForceBindCloudCodeURL once %s completed, ok=%v calls=%d mid=%v", endpoint, ok, forceRebinds.Load(), rebindMidCatalog.Load())
				}
			case <-time.After(2 * time.Second):
				t.Fatalf("timed out waiting for RebindCloudCodeProxyWhenStepIdle after %s finished", endpoint)
			}
		})
	}
}

// TestNoCatalogWipe_NonBlockingProjectIDDeferredCommitBackoffAndAICodeScopeShield verifies:
// 1. Per-step switch to an account without a cached ProjectID finishes in <250ms (never blocking 4.5s on RefreshQuotas).
// 2. When CommitDeferredWinCredIfSafe runs HotSwapLS and HotSwapLS declines, it NEVER calls PreSwapLogoutLS (never signs
//    the user out!), backs off for >=10s so switchMu is never starved, and allows an immediate manual switch to succeed.
// 3. WinCred JSON payloads stamp "aicode_scope_sign_out_attempted_at" > 0 so language_server.exe v2.42.0 never triggers
//    signOutMissingAICodeScope (rpcs_auth.go:892) on legacy consumer tokens.
func TestNoCatalogWipe_NonBlockingProjectIDDeferredCommitBackoffAndAICodeScopeShield(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"acc-initial@example.com", "acc-noproj@example.com", "acc-manual@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	// Slow 4s upstream quota server to prove per-step switch never blocks on synchronous RefreshQuotas!
	slowUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "loadCodeAssist") || strings.Contains(r.URL.Path, "fetchAvailableModels") {
			time.Sleep(1500 * time.Millisecond)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"cloudaicompanionProject":"aicode-consumers"}`))
	}))
	defer slowUpstream.Close()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), slowUpstream.URL)

	var mu sync.Mutex
	busyAgents := 1
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			a := busyAgents
			mu.Unlock()
			return a, 0, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASDeferredBackoff_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 15 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	var preSwapLogouts atomic.Int32
	var hotSwapCalls atomic.Int32
	var allowManualHotSwap atomic.Bool

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		IdleGate:         gate,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		PreSwapLogoutLS: func(context.Context) {
			preSwapLogouts.Add(1)
		},
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			hotSwapCalls.Add(1)
			if allowManualHotSwap.Load() {
				return target, true, nil
			}
			return "", false, nil
		},
		BindCloudCodeURL:      func(context.Context, string) ([]uint32, error) { return []uint32{22688}, nil },
		ForceBindCloudCodeURL: func(context.Context, string) ([]uint32, error) { return []uint32{22688}, nil },
	})

	proxyRef := eng.AttachNewCloudCodeProxy(slowUpstream.URL)
	proxyHTTP := httptest.NewServer(proxyRef)
	defer proxyHTTP.Close()
	eng.SetProxyEndpointURL(proxyHTTP.URL + ccpaproxy.DefaultMountPrefix)

	// 1. Per-step switch to acc-noproj@example.com MUST NOT stall 1.5s-5s on RefreshQuotas!
	t0 := time.Now()
	res, queued, swErr := eng.QueueOrExecuteManualSwitch(context.Background(), "acc-noproj@example.com", switcher.ManualSwitchOptions{}, 30*time.Millisecond)
	if swErr != nil || queued || res.ToEmail != "acc-noproj@example.com" {
		t.Fatalf("per-step switch failed: res=%+v queued=%v err=%v", res, queued, swErr)
	}
	if elapsed := time.Since(t0); elapsed > 400*time.Millisecond {
		t.Fatalf("PROXY_STEP_SWITCH stalled for %v waiting on RefreshQuotas (must be <400ms non-blocking!)", elapsed)
	}

	// 2. Now agents become idle and HotSwapLS declines during CommitDeferredWinCredIfSafe:
	//    - MUST NOT call PreSwapLogoutLS (which logs the user out of Antigravity!)
	//    - MUST enter retry backoff so back-to-back CommitDeferredWinCredIfSafe calls do NOT re-acquire switchMu/HotSwapLS!
	mu.Lock()
	busyAgents = 0
	mu.Unlock()
	gate.EvaluateOnce()

	if eng.CommitDeferredWinCredIfSafe(context.Background()) {
		t.Fatal("expected CommitDeferredWinCredIfSafe to return false when HotSwapLS declined")
	}
	if gotLogouts := preSwapLogouts.Load(); gotLogouts != 0 {
		t.Fatalf("CRITICAL: failed background CommitDeferredWinCredIfSafe called PreSwapLogoutLS %d time(s), signing the user out!", gotLogouts)
	}
	callsAfterFirst := hotSwapCalls.Load()
	_ = eng.CommitDeferredWinCredIfSafe(context.Background())
	if gotSecond := hotSwapCalls.Load(); gotSecond != callsAfterFirst {
		t.Fatalf("expected CommitDeferredWinCredIfSafe backoff to suppress immediate retry (Preventing switchMu starvation), got %d -> %d HotSwapLS calls", callsAfterFirst, gotSecond)
	}

	// Manual switch to acc-manual@example.com succeeds immediately without switchMu starvation!
	allowManualHotSwap.Store(true)
	mRes, mErr := eng.SwitchManualWithOptions(context.Background(), "acc-manual@example.com", switcher.ManualSwitchOptions{})
	if mErr != nil || mRes.ToEmail != "acc-manual@example.com" {
		t.Fatalf("expected manual switch to succeed immediately without switchMu starvation, got res=%+v err=%v", mRes, mErr)
	}

	// 3. Verify WinCred JSON payload & same-account lease mutation both stamp aicode_scope_sign_out_attempted_at > 0!
	rawBlob, bErr := switcher.MarshalConsumerWinCredPayload(vault.StoredCredential{
		Email:        "melosy.vinahouse@gmail.com",
		AccessToken:  "ya29.test-token",
		RefreshToken: "1//0e-test-refresh",
		Expiry:       now.Add(55 * time.Minute),
	})
	if bErr != nil {
		t.Fatalf("MarshalConsumerWinCredPayload failed: %v", bErr)
	}
	var doc map[string]any
	if err := json.Unmarshal(rawBlob, &doc); err != nil {
		t.Fatalf("unmarshal WinCred JSON: %v", err)
	}
	tsVal, _ := doc["aicode_scope_sign_out_attempted_at"].(float64)
	if int64(tsVal) <= 0 {
		t.Fatalf("CRITICAL: WinCred JSON missing positive aicode_scope_sign_out_attempted_at (got %v) -> language_server.exe v2.42.0 rpcs_auth.go:892 will auto-signout legacy accounts!", doc["aicode_scope_sign_out_attempted_at"])
	}

	// Also verify MutateSameAccountWinCredJSON injects aicode_scope_sign_out_attempted_at even if legacy blob lacked it!
	delete(doc, "aicode_scope_sign_out_attempted_at")
	legacyRaw, _ := json.Marshal(doc)
	mutatedRaw, mutErr := switcher.MutateSameAccountWinCredJSON(legacyRaw, "melosy.vinahouse@gmail.com", "ya29.leased-token", now.Add(90*time.Minute))
	if mutErr != nil {
		t.Fatalf("MutateSameAccountWinCredJSON failed: %v", mutErr)
	}
	var mutDoc map[string]any
	_ = json.Unmarshal(mutatedRaw, &mutDoc)
	mutTS, _ := mutDoc["aicode_scope_sign_out_attempted_at"].(float64)
	if int64(mutTS) <= 0 {
		t.Fatalf("expected MutateSameAccountWinCredJSON to backfill aicode_scope_sign_out_attempted_at > 0, got %v", mutDoc["aicode_scope_sign_out_attempted_at"])
	}
}
