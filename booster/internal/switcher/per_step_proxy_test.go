package switcher_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"as-oauth-booster/internal/ccpaproxy"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestPerStepProxy_InstantSwitchWhileBusyDefersWinCredAndRescues401WithoutCancelAllActive(t *testing.T) {
	var mu sync.Mutex
	lsAuthEmail := "acc-a@example.com"
	liveAgents := 3
	liveSubs := 3
	var winCredWrites []string
	var hotSwapCalls []string
	var boundURLs []string
	var uiSyncEvents []string

	upstreamCCPA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		switch {
		case strings.Contains(r.URL.Path, ":loadCodeAssist"):
			proj := "proj-default"
			if strings.Contains(auth, "tok-acc-b") {
				proj = "proj-b"
			} else if strings.Contains(auth, "tok-acc-c") {
				proj = "proj-c"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": proj,
				"currentTier":             map[string]any{"id": "g1-ultra-tier", "name": "Google AI Ultra"},
			})
		case strings.Contains(r.URL.Path, ":retrieveUserQuotaSummary"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"buckets": []any{
					map[string]any{
						"modelId":           "gemini-2.5-pro",
						"remainingFraction": 0.92,
						"resetTime":         time.Now().UTC().Add(4 * time.Hour).Format(time.RFC3339),
					},
				},
			})
		case strings.Contains(r.URL.Path, ":streamGenerateContent"):
			if strings.Contains(auth, "tok-acc-b-revoked") {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":{"code":401,"status":"UNAUTHENTICATED"}}`))
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprintf(w, "data: {\"auth\":%q,\"body\":%s}\n\n", auth, string(raw))
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{})
		}
	}))
	defer upstreamCCPA.Close()

	tmp := t.TempDir()
	timelineDir := filepath.Join(tmp, "timeline")
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, item := range []struct {
		email string
		tok   string
		proj  string
	}{
		{"acc-a@example.com", "tok-acc-a", "proj-a"},
		{"acc-b@example.com", "tok-acc-b", "proj-b"},
		{"acc-c@example.com", "tok-acc-c", "proj-c"},
	} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: item.email, AccessToken: item.tok, RefreshToken: "rt-" + item.email,
			Expiry: time.Now().Add(time.Hour), ProjectID: item.proj, Tier: "ULTRA", Status: "on",
		})
	}

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			a, s := liveAgents, liveSubs
			mu.Unlock()
			return a, s, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASPerStepProxy_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), upstreamCCPA.URL)
	for _, item := range []struct {
		em string
		fh float64
	}{
		{"acc-a@example.com", 0.15},
		{"acc-b@example.com", 0.95},
		{"acc-c@example.com", 0.98},
	} {
		qs.Set(switcher.AccountQuota{
			Email: item.em, Tier: "ULTRA", TierVerified: true, ProjectID: "proj-" + string(item.em[4]),
			WeeklyFraction: 0.90, FiveHourFraction: item.fh,
			ClaudeWeeklyFraction: 1.0, ClaudeFiveHourFraction: 1.0, HasClaudeQuota: true,
		})
	}
	healthMon := vault.NewHealthMonitor(vStore, func(_ context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
		if strings.Contains(rt, "acc-b") {
			return oauthflow.AuthorizedAccount{}, &oauthflow.TokenRefreshError{
				Revoked: true,
				Err:     errors.New(`oauth2: "invalid_grant" "Bad Request"`),
			}
		}
		em := strings.TrimPrefix(rt, "rt-")
		return oauthflow.AuthorizedAccount{
			Email: em, AccessToken: "tok-" + strings.Split(em, "@")[0], RefreshToken: rt, Expiry: time.Now().Add(time.Hour),
		}, nil
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:          vStore,
		Config:         cfgStore,
		Quotas:         qs,
		IdleGate:       gate,
		Health:         healthMon,
		TimelineDirs:   []string{timelineDir},
		ProxyStatePath: filepath.Join(tmp, "proxy_active_target.json"),
		Refresher: func(_ context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			if strings.Contains(rt, "acc-b") {
				return oauthflow.AuthorizedAccount{}, &oauthflow.TokenRefreshError{
					Revoked: true,
					Err:     errors.New(`oauth2: "invalid_grant" "Bad Request"`),
				}
			}
			em := strings.TrimPrefix(rt, "rt-")
			return oauthflow.AuthorizedAccount{
				Email: em, AccessToken: "tok-" + strings.Split(em, "@")[0], RefreshToken: rt, Expiry: time.Now().Add(time.Hour),
			}, nil
		},
		WriteCredentials: func(c vault.StoredCredential) error {
			mu.Lock()
			winCredWrites = append(winCredWrites, c.Email)
			mu.Unlock()
			return nil
		},
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			lsAuthEmail = target
			hotSwapCalls = append(hotSwapCalls, target)
			mu.Unlock()
			return target, true, nil
		},
		BindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			mu.Lock()
			boundURLs = append(boundURLs, url)
			mu.Unlock()
			return []uint32{53188}, nil
		},
		CheckHubsAuthValid: func(_ context.Context) (bool, int) {
			return true, 1
		},
		OnUISyncWithOverride: func(em string, override bool) {
			mu.Lock()
			uiSyncEvents = append(uiSyncEvents, fmt.Sprintf("%s:%v", em, override))
			mu.Unlock()
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			em := lsAuthEmail
			mu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{
				Email: em, ActiveModelPool: "gemini", ActiveModelFraction: 0.90, HasActiveModelQuota: true,
			}
		},
	})

	ccpaProxy := eng.AttachNewCloudCodeProxy(upstreamCCPA.URL)
	proxyHTTP := httptest.NewServer(ccpaProxy)
	defer proxyHTTP.Close()
	eng.SetProxyEndpointURL(proxyHTTP.URL + ccpaproxy.DefaultMountPrefix)

	runCtx, cancelRun := context.WithCancel(context.Background())
	runDone := make(chan struct{})
	go func() {
		defer close(runDone)
		eng.Run(runCtx)
	}()
	defer func() {
		cancelRun()
		<-runDone
		time.Sleep(50 * time.Millisecond)
	}()

	// 1. Switch to acc-b@example.com WHILE 3 Agents & 3 Subagents are busy!
	// MUST execute immediately (<300ms, queued=false) via Per-Step Proxy WITHOUT calling WriteCredentials or HotSwapLS!
	t0 := time.Now()
	res, queued, err := eng.QueueOrExecuteManualSwitch(context.Background(), "acc-b@example.com", switcher.ManualSwitchOptions{}, 80*time.Millisecond)
	if err != nil || queued || res.ToEmail != "acc-b@example.com" || res.Reason != "per_step_proxy_handoff" || time.Since(t0) > 500*time.Millisecond {
		t.Fatalf("expected instant per-step switch without WAITING_IDLE queue, got res=%+v queued=%v err=%v dur=%v", res, queued, err, time.Since(t0))
	}

	mu.Lock()
	gotWritesWhileBusy := len(winCredWrites)
	gotSwapsWhileBusy := len(hotSwapCalls)
	mu.Unlock()
	if gotWritesWhileBusy != 0 || gotSwapsWhileBusy != 0 {
		t.Fatalf("CRITICAL: WinCred/HotSwapLS MUST NOT run while agents are active (would trigger CancelAllActive!), got writes=%d swaps=%d", gotWritesWhileBusy, gotSwapsWhileBusy)
	}

	stBusy := eng.Status()
	if stBusy.ActiveEmail != "acc-b@example.com" || !stBusy.DeferredWinCredPending || !stBusy.PerStepProxyActive {
		t.Fatalf("expected Status() to reflect acc-b@example.com with DeferredWinCredPending=true & PerStepProxyActive=true, got active=%q deferred=%v proxy=%v", stBusy.ActiveEmail, stBusy.DeferredWinCredPending, stBusy.PerStepProxyActive)
	}

	// Verify next LLM step goes out with acc-b's token & proj-b!
	stepResp, err := http.Post(proxyHTTP.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json", strings.NewReader(`{"project":"proj-a","request":{"contents":[]}}`))
	if err != nil {
		t.Fatalf("step through proxy failed: %v", err)
	}
	stepBody, _ := io.ReadAll(stepResp.Body)
	_ = stepResp.Body.Close()
	if !strings.Contains(string(stepBody), "Bearer tok-acc-b") || !strings.Contains(string(stepBody), `"project":"proj-b"`) {
		t.Fatalf("expected step stamped with tok-acc-b and proj-b, got %s", string(stepBody))
	}

	// 2. Simulate acc-b suddenly getting 401 invalid_grant mid-run (like thinkbigwithlinh at 06:41:04)!
	// Proxy + Engine MUST transparently rescue onto acc-c@example.com on the very same HTTP step (<300ms)!
	ccpaProxy.SetTarget(ccpaproxy.TargetAccount{
		Email: "acc-b@example.com", AccessToken: "tok-acc-b-revoked", ProjectID: "proj-b", Expiry: time.Now().Add(time.Hour),
	})
	rescueResp, err := http.Post(proxyHTTP.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json", strings.NewReader(`{"project":"proj-a","request":{"contents":[]}}`))
	if err != nil {
		t.Fatalf("rescue step failed: %v", err)
	}
	rescueBody, _ := io.ReadAll(rescueResp.Body)
	_ = rescueResp.Body.Close()
	if rescueResp.StatusCode != http.StatusOK || !strings.Contains(string(rescueBody), "Bearer tok-acc-c") || !strings.Contains(string(rescueBody), `"project":"proj-c"`) {
		t.Fatalf("expected transparent 401 invalid_grant failover to acc-c@example.com, got status=%d body=%s", rescueResp.StatusCode, string(rescueBody))
	}
	if eng.Status().ActiveEmail != "acc-c@example.com" {
		t.Fatalf("expected ActiveEmail promoted to acc-c@example.com after 401 rescue, got %q", eng.Status().ActiveEmail)
	}

	// 3. Now all running Agents & Subagents finish naturally -> Engine.Run MUST commit acc-c@example.com to WinCred + HotSwapLS!
	mu.Lock()
	liveAgents = 0
	liveSubs = 0
	mu.Unlock()
	gate.EvaluateOnce()

	commitDeadline := time.Now().Add(3500 * time.Millisecond)
	for time.Now().Before(commitDeadline) {
		if !eng.Status().DeferredWinCredPending {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	stIdle := eng.Status()
	mu.Lock()
	finalLS := lsAuthEmail
	writesCopy := append([]string(nil), winCredWrites...)
	uiCopy := append([]string(nil), uiSyncEvents...)
	mu.Unlock()
	if stIdle.DeferredWinCredPending || finalLS != "acc-c@example.com" || len(writesCopy) == 0 || writesCopy[len(writesCopy)-1] != "acc-c@example.com" {
		t.Fatalf("expected deferred WinCred commit to acc-c@example.com once idle, got deferred=%v ls=%q writes=%v", stIdle.DeferredWinCredPending, finalLS, writesCopy)
	}

	// 4. DetachCloudCodeProxy restores DefaultUpstreamBaseURL on user quit!
	eng.DetachCloudCodeProxy(context.Background())
	mu.Lock()
	lastBound := boundURLs[len(boundURLs)-1]
	mu.Unlock()
	if lastBound != ccpaproxy.DefaultUpstreamBaseURL {
		t.Fatalf("expected DetachCloudCodeProxy to restore %q, got %q", ccpaproxy.DefaultUpstreamBaseURL, lastBound)
	}
	if len(uiCopy) == 0 {
		t.Fatal("expected UI sync override events emitted")
	}
	_ = os.RemoveAll(timelineDir)
}

func TestMutateSameAccountWinCredJSON_PreservesAllMetadataAndUpdatesOnlyTokenAndExpiry(t *testing.T) {
	origExp := time.Date(2026, 12, 16, 7, 42, 28, 0, time.UTC)
	newExp := origExp.Add(90 * time.Minute)
	raw := []byte(`{
  "token": {
    "access_token": "ya29.old-token",
    "token_type": "Bearer",
    "refresh_token": "1//0g-immutable-refresh-token",
    "expiry": "` + origExp.Format(time.RFC3339Nano) + `",
    "expires_in": 3598
  },
  "access_token": "ya29.old-token",
  "refresh_token": "1//0g-immutable-refresh-token",
  "token_type": "Bearer",
  "expiry": "` + origExp.Format(time.RFC3339Nano) + `",
  "auth_method": "consumer",
  "id_token_email": "kiemay.kma@gmail.com",
  "email": "kiemay.kma@gmail.com",
  "user_tier": "g1-ultra-tier",
  "custom_ls_field": {"keep": true},
  "writer_id": "agy-purego-1797378149455710000"
}`)

	updated, err := switcher.MutateSameAccountWinCredJSON(raw, "kiemay.kma@gmail.com", "ya29.new-lease-token", newExp)
	if err != nil {
		t.Fatalf("MutateSameAccountWinCredJSON failed: %v", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal(updated, &parsed); err != nil {
		t.Fatalf("unmarshal mutated JSON: %v", err)
	}
	tokObj, _ := parsed["token"].(map[string]any)
	if tokObj["access_token"] != "ya29.new-lease-token" || parsed["access_token"] != "ya29.new-lease-token" {
		t.Fatalf("expected access_token updated in nested & top-level fields, got tok=%v top=%v", tokObj["access_token"], parsed["access_token"])
	}
	if tokObj["refresh_token"] != "1//0g-immutable-refresh-token" || parsed["refresh_token"] != "1//0g-immutable-refresh-token" {
		t.Fatalf("refresh_token MUST remain untouched so syncedStorageKey stays identical!")
	}
	if parsed["writer_id"] != "agy-purego-1797378149455710000" || parsed["user_tier"] != "g1-ultra-tier" || parsed["id_token_email"] != "kiemay.kma@gmail.com" {
		t.Fatalf("metadata fields MUST remain untouched so hasStoredMetadataChanged stays false, got %+v", parsed)
	}
	gotExp, pErr := time.Parse(time.RFC3339Nano, fmt.Sprint(tokObj["expiry"]))
	if pErr != nil || !gotExp.Equal(newExp) {
		t.Fatalf("expected nested token.expiry=%v, got %v (err=%v)", newExp, tokObj["expiry"], pErr)
	}

	// Reject mismatched account email!
	if _, err := switcher.MutateSameAccountWinCredJSON(raw, "other@example.com", "ya29.bad", newExp); err == nil {
		t.Fatal("expected error when expectedEmail does not match WinCred id_token_email")
	}
}

func TestMaintainWinCredSessionLease_RevokedWinCredAccountWhileBusySwitchesProxyExtendsLeaseAndHealsAuthBrokenWithoutCancelAllActive(t *testing.T) {
	var mu sync.Mutex
	lsAuthEmail := "acc-a@example.com"
	wcState := switcher.WinCredLeaseState{
		Email:        "acc-a@example.com",
		AccessToken:  "tok-acc-a-initial",
		RefreshToken: "rt-acc-a@example.com",
		Expiry:       time.Now().Add(10 * time.Minute),
		WriterID:     "agy-purego-initial",
	}
	lsAuthValid := true
	liveAgents := 2
	liveSubs := 3
	var fullWinCredWrites []string
	var hotSwapCalls []string
	var leaseExtensions []switcher.WinCredLeaseState
	var sameAccountSyncs int

	upstreamCCPA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		switch {
		case strings.Contains(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "proj-live",
				"currentTier":             map[string]any{"id": "g1-ultra-tier", "name": "Google AI Ultra"},
			})
		case strings.Contains(r.URL.Path, ":retrieveUserQuotaSummary"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"buckets": []any{
					map[string]any{
						"modelId":           "gemini-2.5-pro",
						"remainingFraction": 0.90,
						"resetTime":         time.Now().UTC().Add(4 * time.Hour).Format(time.RFC3339),
					},
				},
			})
		case strings.Contains(r.URL.Path, ":streamGenerateContent"):
			switch {
			case strings.Contains(auth, "tok-acc-b"):
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`{"error":{"code":403,"status":"PERMISSION_DENIED","message":"Verify required"}}`))
				return
			case strings.Contains(auth, "tok-acc-c"):
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":{"code":429,"status":"RESOURCE_EXHAUSTED"}}`))
				return
			default:
				w.Header().Set("Content-Type", "text/event-stream")
				w.WriteHeader(http.StatusOK)
				_, _ = fmt.Fprintf(w, "data: {\"auth\":%q,\"body\":%s}\n\n", auth, string(raw))
			}
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{})
		}
	}))
	defer upstreamCCPA.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, item := range []struct {
		em   string
		tok  string
		proj string
		exp  time.Time
	}{
		{"acc-a@example.com", "tok-acc-a-initial", "proj-a", time.Now().Add(10 * time.Minute)},
		{"acc-b@example.com", "tok-acc-b", "proj-b", time.Now().Add(55 * time.Minute)},
		{"acc-c@example.com", "tok-acc-c", "proj-c", time.Now().Add(55 * time.Minute)},
		{"acc-d@example.com", "tok-acc-d", "proj-d", time.Now().Add(55 * time.Minute)},
	} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: item.em, AccessToken: item.tok, RefreshToken: "rt-" + item.em,
			Expiry: item.exp, ProjectID: item.proj, Tier: "ULTRA", Status: "on",
		})
	}

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			a, s := liveAgents, liveSubs
			mu.Unlock()
			return a, s, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASLeaseKeepalive_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), upstreamCCPA.URL)
	for _, item := range []struct {
		em string
		fh float64
	}{
		{"acc-a@example.com", 0.90},
		{"acc-b@example.com", 0.99},
		{"acc-c@example.com", 0.96},
		{"acc-d@example.com", 0.93},
	} {
		qs.Set(switcher.AccountQuota{
			Email: item.em, Tier: "ULTRA", TierVerified: true, ProjectID: "proj-" + string(item.em[4]),
			WeeklyFraction: 0.92, FiveHourFraction: item.fh,
			ClaudeWeeklyFraction: 1.0, ClaudeFiveHourFraction: 1.0, HasClaudeQuota: true,
		})
	}

	refresher := func(_ context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
		if strings.Contains(rt, "acc-a") {
			return oauthflow.AuthorizedAccount{}, &oauthflow.TokenRefreshError{
				Revoked: true,
				Err:     errors.New(`oauth2: "invalid_grant" "Bad Request"`),
			}
		}
		em := strings.TrimPrefix(rt, "rt-")
		return oauthflow.AuthorizedAccount{
			Email: em, AccessToken: "tok-" + strings.Split(em, "@")[0], RefreshToken: rt, Expiry: time.Now().Add(time.Hour),
		}, nil
	}
	healthMon := vault.NewHealthMonitor(vStore, refresher)

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:          vStore,
		Config:         cfgStore,
		Quotas:         qs,
		IdleGate:       gate,
		Health:         healthMon,
		ProxyStatePath: filepath.Join(tmp, "proxy_active_target.json"),
		Refresher:      refresher,
		ReadWinCredState: func() (switcher.WinCredLeaseState, bool) {
			mu.Lock()
			defer mu.Unlock()
			return wcState, true
		},
		ExtendWinCredLease: func(email string, newAccessToken string, newExpiry time.Time) error {
			mu.Lock()
			defer mu.Unlock()
			if !strings.EqualFold(email, wcState.Email) {
				return fmt.Errorf("mismatch %s vs %s", email, wcState.Email)
			}
			wcState.AccessToken = newAccessToken
			wcState.Expiry = newExpiry
			leaseExtensions = append(leaseExtensions, wcState)
			return nil
		},
		SyncSameAccountSessionLS: func(_ context.Context) int {
			mu.Lock()
			sameAccountSyncs++
			lsAuthValid = true // UpdateSession clears r.invalidated and sets new Expiry in RAM!
			mu.Unlock()
			return 1
		},
		WriteCredentials: func(c vault.StoredCredential) error {
			mu.Lock()
			fullWinCredWrites = append(fullWinCredWrites, c.Email)
			wcState = switcher.WinCredLeaseState{
				Email: c.Email, AccessToken: c.AccessToken, RefreshToken: c.RefreshToken, Expiry: c.Expiry,
			}
			mu.Unlock()
			return nil
		},
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			lsAuthEmail = target
			lsAuthValid = true
			hotSwapCalls = append(hotSwapCalls, target)
			mu.Unlock()
			return target, true, nil
		},
		BindCloudCodeURL: func(_ context.Context, _ string) ([]uint32, error) {
			return []uint32{53188}, nil
		},
		CheckHubsAuthValid: func(_ context.Context) (bool, int) {
			mu.Lock()
			v := lsAuthValid
			mu.Unlock()
			return v, 1
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			em := lsAuthEmail
			mu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{
				Email: em, ActiveModelPool: "gemini", ActiveModelFraction: 0.90, HasActiveModelQuota: true,
			}
		},
	})

	ccpaProxy := eng.AttachNewCloudCodeProxy(upstreamCCPA.URL)
	proxyHTTP := httptest.NewServer(ccpaProxy)
	defer proxyHTTP.Close()
	eng.SetProxyEndpointURL(proxyHTTP.URL + ccpaproxy.DefaultMountPrefix)

	// 1. Before language_server.exe hits its 5m expiryDelta (acc-a has 10m left), MaintainWinCredSessionLease runs!
	// It MUST detect acc-a's invalid_grant, instantly switch Per-Step Proxy to acc-b@example.com, AND extend acc-a's
	// placeholder WinCred lease (>= +80m) + SyncSameAccountSessionLS WITHOUT calling WriteCredentials/HotSwapLS!
	if !eng.MaintainWinCredSessionLease(context.Background()) {
		t.Fatal("expected MaintainWinCredSessionLease to handle expiring revoked acc-a@example.com")
	}

	st1 := eng.Status()
	mu.Lock()
	gotFullWrites := len(fullWinCredWrites)
	gotHotSwaps := len(hotSwapCalls)
	gotExts := append([]switcher.WinCredLeaseState(nil), leaseExtensions...)
	gotSyncs := sameAccountSyncs
	mu.Unlock()
	if st1.ActiveEmail != "acc-b@example.com" || !st1.DeferredWinCredPending {
		t.Fatalf("expected Per-Step Proxy immediately switched to acc-b@example.com with DeferredWinCredPending=true, got active=%q deferred=%v", st1.ActiveEmail, st1.DeferredWinCredPending)
	}
	if gotFullWrites != 0 || gotHotSwaps != 0 {
		t.Fatalf("CRITICAL: full WriteCredentials/HotSwapLS MUST NOT run while agents are busy! got writes=%d swaps=%d", gotFullWrites, gotHotSwaps)
	}
	if len(gotExts) == 0 || gotSyncs == 0 || time.Until(gotExts[len(gotExts)-1].Expiry) < 75*time.Minute {
		t.Fatalf("expected same-account WinCred lease extended >= +75m and SyncSameAccountSessionLS called, got exts=%+v syncs=%d", gotExts, gotSyncs)
	}

	// 2. Simulate language_server.exe auth briefly reporting invalid (authBroken=true) while agents are STILL busy!
	// CommitDeferredWinCredIfSafe MUST self-heal acc-a via UpdateSession (0 HotSwapLS / 0 CancelAllActive)!
	mu.Lock()
	lsAuthValid = false
	mu.Unlock()
	committedWhileBusy := eng.CommitDeferredWinCredIfSafe(context.Background())
	mu.Lock()
	healedValid := lsAuthValid
	gotHotSwapsAfterHeal := len(hotSwapCalls)
	mu.Unlock()
	if committedWhileBusy || !healedValid || gotHotSwapsAfterHeal != 0 {
		t.Fatalf("expected busy authBroken to self-heal via same-account UpdateSession without HotSwapLS! committed=%v healedValid=%v hotSwaps=%d", committedWhileBusy, healedValid, gotHotSwapsAfterHeal)
	}

	// 3. Multi-hop pre-stream failover: acc-b returns 403 Forbidden -> acc-c returns 429 Exhausted -> acc-d returns 200 OK!
	// Must succeed in 1 transparent HTTP step without ever re-selecting acc-b or acc-c!
	stepResp, err := http.Post(proxyHTTP.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json", strings.NewReader(`{"project":"proj-a","request":{"contents":[]}}`))
	if err != nil {
		t.Fatalf("multi-hop failover step failed: %v", err)
	}
	stepBody, _ := io.ReadAll(stepResp.Body)
	_ = stepResp.Body.Close()
	if stepResp.StatusCode != http.StatusOK || !strings.Contains(string(stepBody), "Bearer tok-acc-d") || !strings.Contains(string(stepBody), `"project":"proj-d"`) {
		t.Fatalf("expected 403->429->200 transparent rescue onto acc-d@example.com, got status=%d body=%s", stepResp.StatusCode, string(stepBody))
	}
	if eng.Status().ActiveEmail != "acc-d@example.com" {
		t.Fatalf("expected ActiveEmail promoted to acc-d@example.com, got %q", eng.Status().ActiveEmail)
	}

	// 4. Now agents finish -> CommitDeferredWinCredIfSafe commits acc-d@example.com to WinCred + HotSwapLS!
	mu.Lock()
	liveAgents = 0
	liveSubs = 0
	mu.Unlock()
	gate.EvaluateOnce()
	if !eng.CommitDeferredWinCredIfSafe(context.Background()) {
		t.Fatal("expected CommitDeferredWinCredIfSafe to commit acc-d@example.com once idle")
	}
	mu.Lock()
	finalLS := lsAuthEmail
	mu.Unlock()
	if finalLS != "acc-d@example.com" || eng.Status().DeferredWinCredPending {
		t.Fatalf("expected final idle WinCred commit to acc-d@example.com, got ls=%q deferred=%v", finalLS, eng.Status().DeferredWinCredPending)
	}
}

func TestMaintainWinCredSessionLease_HealthyPreRefreshUpdatesSameAccountInPlaceWithoutFailoverOrHotSwap(t *testing.T) {
	var mu sync.Mutex
	wcState := switcher.WinCredLeaseState{
		Email:        "healthy-active@example.com",
		AccessToken:  "tok-old-48m",
		RefreshToken: "rt-healthy-active",
		Expiry:       time.Now().Add(11 * time.Minute),
	}
	var extended []switcher.WinCredLeaseState
	var syncCalls int
	var hotSwaps int

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "healthy-active@example.com",
		AccessToken:  "tok-old-48m",
		RefreshToken: "rt-healthy-active",
		Expiry:       time.Now().Add(11 * time.Minute),
		ProjectID:    "proj-healthy",
		Tier:         "ULTRA",
		Status:       "on",
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:          vStore,
		Config:         switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:         switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1"),
		ProxyStatePath: filepath.Join(tmp, "proxy_active_target.json"),
		Refresher: func(_ context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			return oauthflow.AuthorizedAccount{
				Email:        "healthy-active@example.com",
				AccessToken:  "tok-fresh-60m",
				RefreshToken: rt,
				Expiry:       time.Now().Add(60 * time.Minute),
			}, nil
		},
		ReadWinCredState: func() (switcher.WinCredLeaseState, bool) {
			mu.Lock()
			defer mu.Unlock()
			return wcState, true
		},
		ExtendWinCredLease: func(email string, newAccessToken string, newExpiry time.Time) error {
			mu.Lock()
			defer mu.Unlock()
			wcState.AccessToken = newAccessToken
			wcState.Expiry = newExpiry
			extended = append(extended, wcState)
			return nil
		},
		SyncSameAccountSessionLS: func(_ context.Context) int {
			mu.Lock()
			syncCalls++
			mu.Unlock()
			return 1
		},
		WriteCredentials: func(_ vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			hotSwaps++
			mu.Unlock()
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "healthy-active@example.com"}
		},
	})
	ccpaProxy := eng.AttachNewCloudCodeProxy("http://127.0.0.1:1")
	ccpaProxy.SetTarget(ccpaproxy.TargetAccount{
		Email:       "healthy-active@example.com",
		AccessToken: "tok-old-48m",
		ProjectID:   "proj-healthy",
		Expiry:      time.Now().Add(11 * time.Minute),
	})

	if !eng.MaintainWinCredSessionLease(context.Background()) {
		t.Fatal("expected MaintainWinCredSessionLease to proactively refresh healthy-active@example.com before 5m expiryDelta")
	}

	mu.Lock()
	gotExt := append([]switcher.WinCredLeaseState(nil), extended...)
	gotSyncs := syncCalls
	gotHot := hotSwaps
	mu.Unlock()

	if len(gotExt) != 1 || gotExt[0].AccessToken != "tok-fresh-60m" || time.Until(gotExt[0].Expiry) < 55*time.Minute {
		t.Fatalf("expected WinCred lease updated in-place with tok-fresh-60m (+60m), got %+v", gotExt)
	}
	if gotSyncs != 1 || gotHot != 0 {
		t.Fatalf("expected 1 SyncSameAccountSessionLS (UpdateSession) and 0 HotSwapLS, got syncs=%d hotSwaps=%d", gotSyncs, gotHot)
	}
	if curT, ok := ccpaProxy.CurrentTarget(); !ok || curT.AccessToken != "tok-fresh-60m" {
		t.Fatalf("expected proxy target updated to tok-fresh-60m, got %+v ok=%v", curT, ok)
	}
	// Second immediate call must be a no-op since lease now has ~60m left!
	if eng.MaintainWinCredSessionLease(context.Background()) {
		t.Fatal("expected second immediate MaintainWinCredSessionLease call to skip when 60m lease is fresh")
	}
}

func TestModel404Failover_RecordsUnsupportedModelInferredPoolAndSkipsIncompatibleCandidates(t *testing.T) {
	upstreamCCPA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		switch {
		case strings.Contains(r.URL.Path, ":streamGenerateContent"):
			if strings.Contains(auth, "tok-acc-a") {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":{"code":404,"status":"NOT_FOUND","message":"Requested entity was not found."}}`))
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprintf(w, "data: {\"auth\":%q}\n\n", auth)
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{})
		}
	}))
	defer upstreamCCPA.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"acc-a@example.com", "acc-b@example.com", "acc-c@example.com", "acc-d@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "tok-" + strings.Split(em, "@")[0],
			RefreshToken: "rt-" + em,
			Expiry:       time.Now().Add(time.Hour),
			ProjectID:    "proj-" + string(em[4]),
			Tier:         "PRO",
			Status:       "on",
		})
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), upstreamCCPA.URL)
	// acc-a: currently active, about to hit 404 on claude-sonnet-5-5-high
	qs.Set(switcher.AccountQuota{
		Email: "acc-a@example.com", Tier: "PRO", TierVerified: true, ProjectID: "proj-a",
		WeeklyFraction: 0.90, FiveHourFraction: 0.90, ClaudeWeeklyFraction: 0.90, ClaudeFiveHourFraction: 0.90, HasClaudeQuota: true,
	})
	// acc-b: high quota, BUT already recorded UnsupportedModels=["claude-sonnet-5-5-high"] -> MUST be skipped!
	qs.Set(switcher.AccountQuota{
		Email: "acc-b@example.com", Tier: "PRO", TierVerified: true, ProjectID: "proj-b",
		WeeklyFraction: 0.99, FiveHourFraction: 0.99, ClaudeWeeklyFraction: 0.99, ClaudeFiveHourFraction: 0.99, HasClaudeQuota: true,
		UnsupportedModels: []string{"claude-sonnet-5-5-high"},
	})
	// acc-c: high Gemini 5h (0.98), BUT low Claude 5h (0.02 < 0.10 threshold!) -> MUST be skipped via inferred Claude pool!
	qs.Set(switcher.AccountQuota{
		Email: "acc-c@example.com", Tier: "PRO", TierVerified: true, ProjectID: "proj-c",
		WeeklyFraction: 0.98, FiveHourFraction: 0.98, ClaudeWeeklyFraction: 0.80, ClaudeFiveHourFraction: 0.02, HasClaudeQuota: true,
	})
	// acc-d: healthy Claude quota & supports claude-sonnet-5-5-high -> MUST be chosen directly!
	qs.Set(switcher.AccountQuota{
		Email: "acc-d@example.com", Tier: "PRO", TierVerified: true, ProjectID: "proj-d",
		WeeklyFraction: 0.92, FiveHourFraction: 0.92, ClaudeWeeklyFraction: 0.92, ClaudeFiveHourFraction: 0.92, HasClaudeQuota: true,
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		ProxyStatePath:   filepath.Join(tmp, "proxy_active_target.json"),
		WriteCredentials: func(_ vault.StoredCredential) error { return nil },
		HotSwapLS:        func(_ context.Context, target string) (string, bool, error) { return target, true, nil },
		BindCloudCodeURL: func(_ context.Context, _ string) ([]uint32, error) { return []uint32{53188}, nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			// Simulate GetUserStatus still reporting ActiveModelPool="gemini" while a Subagent invokes Claude!
			return &idlegate.UserQuotaCreditsSummary{Email: "acc-a@example.com", ActiveModelPool: "gemini"}
		},
	})
	ccpaProxy := eng.AttachNewCloudCodeProxy(upstreamCCPA.URL)
	proxyHTTP := httptest.NewServer(ccpaProxy)
	defer proxyHTTP.Close()
	eng.SetProxyEndpointURL(proxyHTTP.URL + ccpaproxy.DefaultMountPrefix)

	resp, err := http.Post(
		proxyHTTP.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"proj-a","model":"claude-sonnet-5-5-high","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatalf("proxy POST failed: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "Bearer tok-acc-d") {
		t.Fatalf("expected 404 model cohort failover directly onto acc-d@example.com (skipping acc-b unsupported & acc-c low Claude 5h), got status=%d body=%s", resp.StatusCode, string(body))
	}
	qA, okA := qs.Get("acc-a@example.com")
	if !okA || len(qA.UnsupportedModels) != 1 || qA.UnsupportedModels[0] != "claude-sonnet-5-5-high" {
		t.Fatalf("expected acc-a@example.com recorded with UnsupportedModels=[claude-sonnet-5-5-high], got %+v", qA.UnsupportedModels)
	}
}

func TestPerStepProxy_ForceRebindsEndpointAfterHotSwapUpdateSessionAndDrift(t *testing.T) {
	var mu sync.Mutex
	lsAuthEmail := "acc-a@example.com"
	lsEndpointURL := ccpaproxy.DefaultUpstreamBaseURL
	cachedBoundURL := ""
	liveAgents := 0
	liveSubs := 0

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"acc-a@example.com", "acc-b@example.com", "acc-c@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + strings.Split(em, "@")[0], RefreshToken: "rt-" + em,
			Expiry: time.Now().Add(10 * time.Minute), ProjectID: "proj-" + string(em[4]), Tier: "ULTRA", Status: "on",
		})
	}

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			a, s := liveAgents, liveSubs
			mu.Unlock()
			return a, s, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASProxyRebind_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	for _, em := range []string{"acc-a@example.com", "acc-b@example.com", "acc-c@example.com"} {
		qs.Set(switcher.AccountQuota{
			Email: em, Tier: "ULTRA", TierVerified: true, ProjectID: "proj-" + string(em[4]),
			WeeklyFraction: 0.90, FiveHourFraction: 0.95, ClaudeWeeklyFraction: 1.0, ClaudeFiveHourFraction: 1.0, HasClaudeQuota: true,
		})
	}

	wcState := switcher.WinCredLeaseState{
		Email: "acc-a@example.com", AccessToken: "tok-acc-a", RefreshToken: "rt-acc-a@example.com", Expiry: time.Now().Add(10 * time.Minute),
	}

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:          vStore,
		Config:         cfgStore,
		Quotas:         qs,
		IdleGate:       gate,
		ProxyStatePath: filepath.Join(tmp, "proxy_active_target.json"),
		Refresher: func(_ context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			em := strings.TrimPrefix(rt, "rt-")
			return oauthflow.AuthorizedAccount{
				Email: em, AccessToken: "tok-fresh-" + strings.Split(em, "@")[0], RefreshToken: rt, Expiry: time.Now().Add(time.Hour),
			}, nil
		},
		ReadWinCredState: func() (switcher.WinCredLeaseState, bool) {
			mu.Lock()
			defer mu.Unlock()
			return wcState, true
		},
		ExtendWinCredLease: func(email string, newTok string, newExp time.Time) error {
			mu.Lock()
			wcState.Email = email
			wcState.AccessToken = newTok
			wcState.Expiry = newExp
			mu.Unlock()
			return nil
		},
		SyncSameAccountSessionLS: func(_ context.Context) int {
			// Real language_server.exe: AuthClient.updateSessionLocked calls UpdateEndpointURL(), resetting endpointURL!
			mu.Lock()
			lsEndpointURL = ccpaproxy.DefaultUpstreamBaseURL
			mu.Unlock()
			return 1
		},
		WriteCredentials: func(c vault.StoredCredential) error {
			mu.Lock()
			wcState = switcher.WinCredLeaseState{Email: c.Email, AccessToken: c.AccessToken, RefreshToken: c.RefreshToken, Expiry: c.Expiry}
			mu.Unlock()
			return nil
		},
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			// Real language_server.exe: AuthClient.hydrateStoredToken calls UpdateEndpointURL(), resetting endpointURL!
			mu.Lock()
			lsAuthEmail = target
			lsEndpointURL = ccpaproxy.DefaultUpstreamBaseURL
			mu.Unlock()
			return target, true, nil
		},
		// Cached BindCloudCodeURL (models DefaultBindCloudCodeURLAcrossHubs per-PID cache)
		BindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			mu.Lock()
			defer mu.Unlock()
			if cachedBoundURL != url {
				cachedBoundURL = url
				lsEndpointURL = url
			}
			return []uint32{53188}, nil
		},
		// ForceBindCloudCodeURL bypasses the per-PID cache and always calls SetCloudCodeURLRPC!
		ForceBindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			mu.Lock()
			defer mu.Unlock()
			cachedBoundURL = url
			lsEndpointURL = url
			return []uint32{53188}, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			em := lsAuthEmail
			mu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{Email: em, ActiveModelPool: "gemini"}
		},
	})

	ccpaProxy := eng.AttachNewCloudCodeProxy("http://127.0.0.1:1")
	wantProxyURL := "http://127.0.0.1:18990/cloudcode-pa"
	eng.SetProxyEndpointURL(wantProxyURL)

	// 1. MaintainWinCredSessionLease triggers SyncSameAccountSessionLS (which resets lsEndpointURL in LS RAM) -> Engine MUST immediately rebind!
	if !eng.MaintainWinCredSessionLease(context.Background()) {
		t.Fatal("expected MaintainWinCredSessionLease to refresh expiring WinCred token")
	}
	mu.Lock()
	gotAfterLease := lsEndpointURL
	mu.Unlock()
	if gotAfterLease != wantProxyURL {
		t.Fatalf("expected lsEndpointURL rebound to %q right after SyncSameAccountSessionLS reset, got %q", wantProxyURL, gotAfterLease)
	}

	// 2. Idle manual/auto switch runs HotSwapLS (like 00:37:20 switch to hoanguyengptbusiness) -> resets lsEndpointURL -> Engine MUST immediately rebind!
	gate.EvaluateOnce()
	if _, err := eng.SwitchManualWithOptions(context.Background(), "acc-b@example.com", switcher.ManualSwitchOptions{}); err != nil {
		t.Fatalf("idle switch to acc-b failed: %v", err)
	}
	mu.Lock()
	gotAfterHotSwap := lsEndpointURL
	mu.Unlock()
	if gotAfterHotSwap != wantProxyURL {
		t.Fatalf("expected lsEndpointURL rebound to %q right after HotSwapLS reset, got %q", wantProxyURL, gotAfterHotSwap)
	}
	if curT, okT := ccpaProxy.CurrentTarget(); !okT || curT.Email != "acc-b@example.com" {
		t.Fatalf("expected proxy target synced to acc-b@example.com after idle HotSwapLS, got %+v ok=%v", curT, okT)
	}

	// 3. Even if language_server.exe internally reset lsEndpointURL on a background timer while 5 Agents + 6 Subagents are busy,
	// triggering a Per-Step Proxy switch (like 02:01:21 switch to kiemay.kma) MUST force-rebind lsEndpointURL immediately!
	mu.Lock()
	lsEndpointURL = ccpaproxy.DefaultUpstreamBaseURL
	liveAgents = 5
	liveSubs = 6
	mu.Unlock()
	gate.EvaluateOnce()

	res, queued, err := eng.QueueOrExecuteManualSwitch(context.Background(), "acc-c@example.com", switcher.ManualSwitchOptions{}, 50*time.Millisecond)
	if err != nil || queued || res.ToEmail != "acc-c@example.com" {
		t.Fatalf("expected instant per-step switch to acc-c, got res=%+v queued=%v err=%v", res, queued, err)
	}
	mu.Lock()
	gotAfterPerStep := lsEndpointURL
	mu.Unlock()
	if gotAfterPerStep != wantProxyURL {
		t.Fatalf("CRITICAL: Per-Step switch MUST force-rebind lsEndpointURL to %q so traffic actually hits acc-c instead of old RAM account! got %q", wantProxyURL, gotAfterPerStep)
	}
	_ = ccpaProxy
}

func TestPerStepProxy_RestoresDeferredOverrideAndProfileOnRestart(t *testing.T) {
	userInfoSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer tok-kiemay" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"email":"kiemay.kma@gmail.com","name":"Kiếm Ấy","picture":"https://lh3.googleusercontent.com/kiemay"}`))
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer userInfoSrv.Close()

	tmp := t.TempDir()
	proxyStateFile := filepath.Join(tmp, "proxy_active_target.json")
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "hoanguyengptbusiness@gmail.com", AccessToken: "tok-hoa", RefreshToken: "rt-hoa",
		Expiry: time.Now().Add(time.Hour), ProjectID: "proj-hoa", Tier: "ULTRA", Status: "on",
	})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "kiemay.kma@gmail.com", AccessToken: "tok-kiemay", RefreshToken: "rt-kiemay",
		Expiry: time.Now().Add(time.Hour), ProjectID: "proj-kiemay", Tier: "ULTRA", Status: "on",
	})

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			return 3, 4, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASProxyProfile_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{
		Email: "kiemay.kma@gmail.com", Tier: "ULTRA", TierVerified: true, ProjectID: "proj-kiemay",
		WeeklyFraction: 0.96, FiveHourFraction: 0.97, ClaudeWeeklyFraction: 1.0, ClaudeFiveHourFraction: 1.0, HasClaudeQuota: true,
	})

	var profMu sync.Mutex
	var gotName, gotAvatar string
	eng1 := switcher.NewEngine(switcher.EngineDeps{
		Store:          vStore,
		Config:         cfgStore,
		Quotas:         qs,
		IdleGate:       gate,
		ProxyStatePath: proxyStateFile,
		UserInfoURL:    userInfoSrv.URL,
		OnUIProfile: func(email, displayName, avatarURL string) {
			if email == "kiemay.kma@gmail.com" {
				profMu.Lock()
				gotName = displayName
				gotAvatar = avatarURL
				profMu.Unlock()
			}
		},
		WriteCredentials: func(_ vault.StoredCredential) error { return nil },
		HotSwapLS:        func(_ context.Context, target string) (string, bool, error) { return target, true, nil },
		BindCloudCodeURL: func(_ context.Context, _ string) ([]uint32, error) { return []uint32{53188}, nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "hoanguyengptbusiness@gmail.com", ActiveModelPool: "gemini"}
		},
	})
	_ = eng1.AttachNewCloudCodeProxy("http://127.0.0.1:1")
	eng1.SetProxyEndpointURL("http://127.0.0.1:18990/cloudcode-pa")

	res, queued, sErr := eng1.QueueOrExecuteManualSwitch(context.Background(), "kiemay.kma@gmail.com", switcher.ManualSwitchOptions{}, 40*time.Millisecond)
	if sErr != nil || queued || res.ToEmail != "kiemay.kma@gmail.com" {
		t.Fatalf("expected busy per-step switch to kiemay.kma@gmail.com, got res=%+v queued=%v err=%v", res, queued, sErr)
	}
	if !eng1.IsDeferredWinCredPending() {
		t.Fatal("expected IsDeferredWinCredPending() == true after busy per-step switch")
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		profMu.Lock()
		n, a := gotName, gotAvatar
		profMu.Unlock()
		if n == "Kiếm Ấy" && a == "https://lh3.googleusercontent.com/kiemay" {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	n1, a1 := eng1.AccountProfile("kiemay.kma@gmail.com")
	if n1 != "Kiếm Ấy" || a1 != "https://lh3.googleusercontent.com/kiemay" {
		t.Fatalf("expected cached AccountProfile for kiemay, got name=%q avatar=%q", n1, a1)
	}

	// Simulate daemon restart while DeferredWinCredPending is still active on disk
	var bootProfileName, bootProfileAvatar string
	eng2 := switcher.NewEngine(switcher.EngineDeps{
		Store:          vStore,
		Config:         cfgStore,
		Quotas:         qs,
		IdleGate:       gate,
		ProxyStatePath: proxyStateFile,
		UserInfoURL:    userInfoSrv.URL,
		OnUIProfile: func(email, displayName, avatarURL string) {
			if email == "kiemay.kma@gmail.com" {
				profMu.Lock()
				bootProfileName = displayName
				bootProfileAvatar = avatarURL
				profMu.Unlock()
			}
		},
		BindCloudCodeURL: func(_ context.Context, _ string) ([]uint32, error) { return []uint32{53188}, nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "hoanguyengptbusiness@gmail.com", ActiveModelPool: "gemini"}
		},
	})
	if !eng2.IsDeferredWinCredPending() || eng2.InitialActiveEmail() != "kiemay.kma@gmail.com" {
		t.Fatalf("expected restored deferred pending=true email=kiemay.kma@gmail.com on boot, got pending=%v email=%q", eng2.IsDeferredWinCredPending(), eng2.InitialActiveEmail())
	}
	_ = eng2.AttachNewCloudCodeProxy("http://127.0.0.1:1")
	eng2.SetProxyEndpointURL("http://127.0.0.1:18990/cloudcode-pa")

	deadline2 := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline2) {
		profMu.Lock()
		n, a := bootProfileName, bootProfileAvatar
		profMu.Unlock()
		if n == "Kiếm Ấy" && a == "https://lh3.googleusercontent.com/kiemay" {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	n2, a2 := eng2.AccountProfile("kiemay.kma@gmail.com")
	if n2 != "Kiếm Ấy" || a2 != "https://lh3.googleusercontent.com/kiemay" {
		t.Fatalf("expected restored daemon to resolve kiemay profile on boot, got name=%q avatar=%q", n2, a2)
	}
}
