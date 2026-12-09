package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"as-oauth-booster/internal/autostart"
	"as-oauth-booster/internal/browserscan"
	"as-oauth-booster/internal/guiwatch"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/server"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/systray"
	"as-oauth-booster/internal/uisync"
	"as-oauth-booster/internal/vault"
)

func TestServerAPIEndToEnd(t *testing.T) {
	// Mock Google OAuth server
	googleMux := http.NewServeMux()
	googleMux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "ya29.e2e_tok",
			"refresh_token": "1//0g_e2e_refresh_tok",
			"expires_in":    3599,
			"token_type":    "Bearer",
		})
	})
	googleMux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"email": "e2e.booster@gmail.com"})
	})
	googleSrv := httptest.NewServer(googleMux)
	defer googleSrv.Close()

	storeDir := filepath.Join(t.TempDir(), "antigravity_store")
	discDir := filepath.Join(storeDir, "discovered_accounts")
	_ = os.MkdirAll(discDir, 0o700)
	_ = os.WriteFile(filepath.Join(discDir, "auto-@share.html.json"), []byte(`{"email":"auto-@share.html","scanned_at":1}`), 0o600)

	vStore := vault.NewMultiStore([]string{storeDir})
	flowMgr := oauthflow.NewManager(oauthflow.Config{
		ClientID:     "mock-cid.apps.googleusercontent.com",
		ClientSecret: "GOCSPX-mock_secret_28_chars_12345678",
		AuthURL:      googleSrv.URL + "/auth",
		TokenURL:     googleSrv.URL + "/token",
		UserInfoURL:  googleSrv.URL + "/userinfo",
		OnAuthorized: func(acc oauthflow.AuthorizedAccount) error {
			return vStore.SaveAuthenticatedAccount(vault.AccountInput{
				Email:        acc.Email,
				AccessToken:  acc.AccessToken,
				RefreshToken: acc.RefreshToken,
				IDToken:      acc.IDToken,
				ExpiresIn:    acc.ExpiresIn,
				Expiry:       acc.Expiry,
			})
		},
	})
	defer flowMgr.CancelPending()

	appSrv := server.New(vStore, flowMgr, nil)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. UI Index HTML loads in UTF-8 Vietnamese
	respUI, err := http.Get(ts.URL + "/")
	if err != nil || respUI.StatusCode != 200 {
		t.Fatalf("GET / failed: %v", err)
	}
	_ = respUI.Body.Close()

	// 2. Start OAuth session (open_browser=false) & complete via manual-callback
	startBody, _ := json.Marshal(map[string]any{"open_browser": false})
	respStart, err := http.Post(ts.URL+"/api/oauth/start", "application/json", bytes.NewReader(startBody))
	if err != nil || respStart.StatusCode != 200 {
		t.Fatalf("POST /api/oauth/start failed: %v", err)
	}
	var startRes map[string]any
	_ = json.NewDecoder(respStart.Body).Decode(&startRes)
	_ = respStart.Body.Close()
	cbURL := startRes["redirect_uri"].(string) + "?code=ok_code&state=" + startRes["state"].(string)

	manualBody, _ := json.Marshal(map[string]any{"callback_url": cbURL})
	respManual, err := http.Post(ts.URL+"/api/oauth/manual-callback", "application/json", bytes.NewReader(manualBody))
	if err != nil || respManual.StatusCode != 200 {
		t.Fatalf("POST /api/oauth/manual-callback failed: %v", err)
	}
	_ = respManual.Body.Close()

	// 3. Cleanup unauth drafts (auto-@share.html.json) while keeping e2e.booster@gmail.com
	respClean, err := http.Post(ts.URL+"/api/store/cleanup-drafts", "application/json", strings.NewReader(`{}`))
	if err != nil || respClean.StatusCode != 200 {
		t.Fatalf("POST /api/store/cleanup-drafts failed: %v", err)
	}
	_ = respClean.Body.Close()

	// 4. Verify /api/status shows 1 authenticated account and 0 drafts
	respStatus, err := http.Get(ts.URL + "/api/status")
	if err != nil || respStatus.StatusCode != 200 {
		t.Fatalf("GET /api/status failed: %v", err)
	}
	var st map[string]any
	_ = json.NewDecoder(respStatus.Body).Decode(&st)
	_ = respStatus.Body.Close()
	accs := st["accounts"].([]any)
	drafts := st["unauth_drafts"].([]any)
	if len(accs) != 1 || len(drafts) != 0 {
		t.Fatalf("expected 1 account and 0 drafts, got accs=%d drafts=%d", len(accs), len(drafts))
	}
}

func TestServer_IdleGateStatusAndToggle(t *testing.T) {
	storeDir := filepath.Join(t.TempDir(), "antigravity_store")
	vStore := vault.NewMultiStore([]string{storeDir})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) {
			return []idlegate.ProcessInfo{
				{PID: 100, PPID: 1, ExeName: "language_server.exe"},
				{PID: 101, PPID: 100, ExeName: "pwsh.exe"},
			}, nil
		}),
		idlegate.WithTurnQuerier(func(time.Time) (int, error) { return 0, nil }),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName: fmt.Sprintf(`Local\ASBoosterServerTest_%d`, time.Now().UnixNano()),
		Enabled:   true,
	})
	if err != nil {
		t.Fatalf("NewGate: %v", err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetIdleGate(gate)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// Verify /api/status exposes live busy/locked idle_gate snapshot
	resp, err := http.Get(ts.URL + "/api/status")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("GET /api/status failed: %v", err)
	}
	var st struct {
		IdleGate *idlegate.GateStatus `json:"idle_gate"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&st)
	_ = resp.Body.Close()
	if st.IdleGate == nil || !st.IdleGate.Enabled || !st.IdleGate.Busy || !st.IdleGate.GateLocked {
		t.Fatalf("expected active busy locked idle_gate in /api/status, got %+v", st.IdleGate)
	}

	// Verify POST /api/idle-gate toggles protection off and unlocks mutex
	respToggle, err := http.Post(ts.URL+"/api/idle-gate", "application/json", strings.NewReader(`{"enabled":false}`))
	if err != nil || respToggle.StatusCode != 200 {
		t.Fatalf("POST /api/idle-gate failed: %v", err)
	}
	var toggled idlegate.GateStatus
	_ = json.NewDecoder(respToggle.Body).Decode(&toggled)
	_ = respToggle.Body.Close()
	if toggled.Enabled || toggled.GateLocked {
		t.Fatalf("expected Enabled=false and GateLocked=false after disable toggle, got %+v", toggled)
	}
}

func TestServer_DeleteAccountEndpoint(t *testing.T) {
	dirA := filepath.Join(t.TempDir(), "store_a")
	dirB := filepath.Join(t.TempDir(), "store_b")
	ms := vault.NewMultiStore([]string{dirA, dirB})
	_ = ms.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "delete.via.api@gmail.com",
		AccessToken:  "ya29.del",
		RefreshToken: "1//del",
	})

	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(ms, flowMgr, nil)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// Reject GET & bad payload cleanly
	respGet, err := http.Get(ts.URL + "/api/accounts/delete")
	if err != nil || respGet.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET /api/accounts/delete, got %v %v", respGet, err)
	}
	_ = respGet.Body.Close()

	respBad, err := http.Post(ts.URL+"/api/accounts/delete", "application/json", strings.NewReader(`{"email":""}`))
	if err != nil || respBad.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty email, got %v %v", respBad, err)
	}
	_ = respBad.Body.Close()

	// Valid POST deletes everywhere
	respOK, err := http.Post(ts.URL+"/api/accounts/delete", "application/json", strings.NewReader(`{"email":"delete.via.api@gmail.com"}`))
	if err != nil || respOK.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/accounts/delete failed: %v %v", respOK, err)
	}
	var delRes vault.DeleteResult
	_ = json.NewDecoder(respOK.Body).Decode(&delRes)
	_ = respOK.Body.Close()
	if delRes.RemovedAccountFiles != 2 || delRes.RemovedDiscoveredFiles != 2 {
		t.Fatalf("expected 2 account + 2 discovered files removed, got %+v", delRes)
	}

	overview, err := ms.Inspect()
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	if len(overview.Accounts) != 0 || len(overview.UnauthDrafts) != 0 {
		t.Fatalf("expected empty store after complete delete, got accs=%d drafts=%d", len(overview.Accounts), len(overview.UnauthDrafts))
	}
}

func TestServer_WaitIdleAndCheckHealthEndpoints(t *testing.T) {
	storeDir := filepath.Join(t.TempDir(), "antigravity_store")
	vStore := vault.NewMultiStore([]string{storeDir})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "health.api@example.com",
		AccessToken:  "ya29.old",
		RefreshToken: "1//revoked_token",
		Expiry:       time.Now().Add(-5 * time.Minute),
	})

	googleMux := http.NewServeMux()
	googleMux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "invalid_grant"})
	})
	googleSrv := httptest.NewServer(googleMux)
	defer googleSrv.Close()

	flowMgr := oauthflow.NewManager(oauthflow.Config{
		ClientID:     "mock-cid",
		ClientSecret: "mock-secret",
		TokenURL:     googleSrv.URL + "/token",
	})
	defer flowMgr.CancelPending()

	busy := true
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) {
			if busy {
				return []idlegate.ProcessInfo{
					{PID: 100, PPID: 1, ExeName: "language_server.exe"},
					{PID: 101, PPID: 100, ExeName: "pwsh.exe"},
				}, nil
			}
			return nil, nil
		}),
		idlegate.WithTurnQuerier(func(time.Time) (int, error) { return 0, nil }),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASBoosterWaitTest_%d`, time.Now().UnixNano()),
		PollInterval:    20 * time.Millisecond,
		ReleaseDebounce: 25 * time.Millisecond,
		Enabled:         true,
	})
	if err != nil {
		t.Fatalf("NewGate: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go gate.Run(ctx)

	mon := vault.NewHealthMonitor(vStore, func(c context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
		return flowMgr.RefreshAccessToken(c, rt, "")
	})

	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetIdleGate(gate)
	appSrv.SetHealthMonitor(mon)
	coord := guiwatch.NewContinuityCoordinator(guiwatch.ContinuityConfig{DaemonDir: t.TempDir()})
	appSrv.SetContinuityCoordinator(coord)
	appSrv.SetCreditsQuerier(func() *idlegate.UserQuotaCreditsSummary {
		return &idlegate.UserQuotaCreditsSummary{
			Email:                  "active@example.com",
			AvailablePromptCredits: 500,
			AvailableFlowCredits:   100,
			MinModelFraction:       0.45,
		}
	})
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// Wait until gate locks, then call /api/idle-gate/wait-idle asynchronously and release
	deadline := time.Now().Add(800 * time.Millisecond)
	for time.Now().Before(deadline) && !gate.Status().GateLocked {
		time.Sleep(15 * time.Millisecond)
	}
	go func() {
		time.Sleep(60 * time.Millisecond)
		busy = false
	}()

	respWait, err := http.Get(ts.URL + "/api/idle-gate/wait-idle?timeout_ms=2000")
	if err != nil || respWait.StatusCode != 200 {
		t.Fatalf("GET /api/idle-gate/wait-idle failed: %v %v", respWait, err)
	}
	var waitSt idlegate.GateStatus
	_ = json.NewDecoder(respWait.Body).Decode(&waitSt)
	_ = respWait.Body.Close()
	if waitSt.Busy || waitSt.GateLocked {
		t.Fatalf("expected wait-idle to return unlocked IDLE status, got %+v", waitSt)
	}

	// Trigger POST /api/accounts/check-health and verify "revoked" surfaces in /api/status
	respChk, err := http.Post(ts.URL+"/api/accounts/check-health", "application/json", strings.NewReader(`{}`))
	if err != nil || respChk.StatusCode != 200 {
		t.Fatalf("POST /api/accounts/check-health failed: %v %v", respChk, err)
	}
	_ = respChk.Body.Close()

	respStatus, err := http.Get(ts.URL + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	var statusBody struct {
		TokenHealth   map[string]vault.TokenHealth        `json:"token_health"`
		Continuity    *guiwatch.ContinuityStatus          `json:"continuity"`
		CreditsStatus *idlegate.UserQuotaCreditsSummary   `json:"credits_status"`
	}
	_ = json.NewDecoder(respStatus.Body).Decode(&statusBody)
	_ = respStatus.Body.Close()
	if statusBody.TokenHealth["health.api@example.com"].Status != vault.HealthRevoked {
		t.Fatalf("expected revoked health status in /api/status, got %+v", statusBody.TokenHealth)
	}
	if statusBody.Continuity == nil || !statusBody.Continuity.Enabled {
		t.Fatalf("expected continuity.enabled=true in /api/status, got %+v", statusBody.Continuity)
	}
	if statusBody.CreditsStatus == nil || statusBody.CreditsStatus.AvailablePromptCredits != 500 {
		t.Fatalf("expected credits_status in /api/status, got %+v", statusBody.CreditsStatus)
	}
}

func TestServer_PureGoSwitcherConfigAndManualSwitchEndpoints(t *testing.T) {
	tmp := t.TempDir()
	storeDir := filepath.Join(tmp, "accounts_store")
	vStore := vault.NewMultiStore([]string{storeDir})
	for _, em := range []string{"cur@example.com", "backup@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29." + em,
			RefreshToken: "1//rt_" + em,
			ExpiresIn:    3600,
			Tier:         "PRO",
		}); err != nil {
			t.Fatal(err)
		}
	}

	flowMgr := oauthflow.NewManager(oauthflow.Config{ClientID: "cid", ClientSecret: "sec"})
	defer flowMgr.CancelPending()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "switcher_config.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "quota_log"), "")
	qs.Set(switcher.AccountQuota{Email: "backup@example.com", Tier: "PRO", WeeklyFraction: 0.96, FiveHourFraction: 0.92})

	active := "cur@example.com"
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		RecycleLS: func(_ context.Context, target string) (string, error) {
			active = target
			return target, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: active, MinModelFraction: 0.50}
		},
	})

	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. Update dynamic config via POST /api/switcher/config (including quota_pool_mode)
	respCfg, err := http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(`{"quota_threshold":0.25,"prefer_high_weekly":true,"quota_pool_mode":"claude"}`))
	if err != nil || respCfg.StatusCode != 200 {
		t.Fatalf("POST /api/switcher/config failed: %v %v", respCfg, err)
	}
	var gotCfg switcher.Config
	_ = json.NewDecoder(respCfg.Body).Decode(&gotCfg)
	_ = respCfg.Body.Close()
	if gotCfg.QuotaThreshold != 0.25 || !gotCfg.PreferHighWeekly || gotCfg.QuotaPoolMode != switcher.PoolModeClaude {
		t.Fatalf("unexpected updated config: %+v", gotCfg)
	}

	// 2. Smart manual switch via POST /api/switcher/switch (empty email -> picks backup@example.com)
	respSw, err := http.Post(ts.URL+"/api/switcher/switch", "application/json", strings.NewReader(`{}`))
	if err != nil || respSw.StatusCode != 200 {
		t.Fatalf("POST /api/switcher/switch failed: %v %v", respSw, err)
	}
	var swRes switcher.SwitchResult
	_ = json.NewDecoder(respSw.Body).Decode(&swRes)
	_ = respSw.Body.Close()
	if swRes.ToEmail != "backup@example.com" {
		t.Fatalf("expected smart switch to backup@example.com, got %+v", swRes)
	}

	// 3. Toggle account status via POST /api/switcher/toggle-account
	respTog, err := http.Post(ts.URL+"/api/switcher/toggle-account", "application/json", strings.NewReader(`{"email":"cur@example.com","status":"off"}`))
	if err != nil || respTog.StatusCode != 200 {
		t.Fatalf("POST /api/switcher/toggle-account failed: %v %v", respTog, err)
	}
	_ = respTog.Body.Close()
}

func TestControlCenterUI_UnifiedRefreshButton(t *testing.T) {
	vStore := vault.NewMultiStore([]string{filepath.Join(t.TempDir(), "store")})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("GET / failed: %v", err)
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	_ = resp.Body.Close()
	html := buf.String()

	if !strings.Contains(html, "🔄 Cập nhật toàn bộ") {
		t.Fatal("expected Control Center UI to display renamed unified button '🔄 Cập nhật toàn bộ'")
	}
	for _, removed := range []string{
		"🩺 Kiểm tra Token",
		"🔄 Đồng bộ kho",
		"Làm mới tất cả Quota",
		"Model IDE:",
		"Gemini (RAM):",
		"Claude·GPT (RAM):",
		"Pool kiểm tra:",
		`id="cfgPoolMode"`,
	} {
		if strings.Contains(html, removed) {
			t.Fatalf("expected redundant UI element %q to be removed from Control Center HTML", removed)
		}
	}
	if !strings.Contains(html, ">AI Credits</th>") {
		t.Fatal("expected single-line 'AI Credits' column header in Control Center HTML")
	}
	if !strings.Contains(html, "white-space: nowrap") || !strings.Contains(html, "inline-flex") {
		t.Fatal("expected non-wrapping inline-flex badge & table header CSS rules")
	}
}

func TestServer_PrimeTimersAndConfigPatchEndpoint(t *testing.T) {
	cloudSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "proj-srv",
				"paidTier":                map[string]any{"id": "PRO", "name": "PRO"},
			})
		case strings.HasSuffix(r.URL.Path, ":generateContent"):
			_ = json.NewEncoder(w).Encode(map[string]any{"response": map[string]any{}})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			now := time.Now().UTC()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.999998, "resetTime": now.Add(7 * 24 * time.Hour).Format(time.RFC3339), "description": "used"},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 0.999998, "resetTime": now.Add(5 * time.Hour).Format(time.RFC3339), "description": "used"},
						},
					},
					{
						"displayName": "Claude and GPT models",
						"buckets": []map[string]any{
							{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 0.999994, "resetTime": now.Add(7 * 24 * time.Hour).Format(time.RFC3339), "description": "used"},
							{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 0.999989, "resetTime": now.Add(5 * time.Hour).Format(time.RFC3339), "description": "used"},
						},
					},
				},
			})
		}
	}))
	defer cloudSrv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "prime.srv@example.com",
		AccessToken:  "tok-srv",
		RefreshToken: "rt-srv",
		Expiry:       time.Now().Add(1 * time.Hour),
		Tier:         "PRO",
		Status:       "on",
	})

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), cloudSrv.URL)
	qs.Set(switcher.AccountQuota{
		Email:                  "prime.srv@example.com",
		Tier:                   "PRO",
		ProjectID:              "proj-srv",
		WeeklyFraction:         1.0,
		FiveHourFraction:       1.0,
		ClaudeWeeklyFraction:   1.0,
		ClaudeFiveHourFraction: 1.0,
		HasClaudeQuota:         true,
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		PrimeStepDelay:   1 * time.Millisecond,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return nil
		},
	})

	flowMgr := oauthflow.NewManager(oauthflow.Config{ClientID: "cid", ClientSecret: "sec"})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. Patch auto_prime_timers and pre_warm_5h_count via POST /api/switcher/config
	respCfg, err := http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(`{"auto_prime_timers":false,"pre_warm_5h_count":4}`))
	if err != nil || respCfg.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/config failed: %v %v", respCfg, err)
	}
	var gotCfg switcher.Config
	_ = json.NewDecoder(respCfg.Body).Decode(&gotCfg)
	_ = respCfg.Body.Close()
	if gotCfg.AutoPrimeTimers || gotCfg.PreWarm5hCount != 4 {
		t.Fatalf("expected AutoPrimeTimers=false, PreWarm5hCount=4, got %+v", gotCfg)
	}

	// 2. Manual POST /api/switcher/prime-timers still runs even when auto_prime_timers=false
	respPrime, err := http.Post(ts.URL+"/api/switcher/prime-timers", "application/json", strings.NewReader(`{}`))
	if err != nil || respPrime.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/prime-timers failed: %v %v", respPrime, err)
	}
	var rep switcher.PrimeReport
	_ = json.NewDecoder(respPrime.Body).Decode(&rep)
	_ = respPrime.Body.Close()
	if rep.PrimedGemini != 1 || rep.PrimedClaude != 1 {
		t.Fatalf("expected 1 Gemini + 1 Claude primed via HTTP endpoint, got %+v", rep)
	}

	// 3. UI HTML removes manual #btnPrimeTimers button (fully automatic background priming)
	respUI, err := http.Get(ts.URL + "/")
	if err != nil || respUI.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v", err)
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(respUI.Body)
	_ = respUI.Body.Close()
	uiHTML := buf.String()
	if strings.Contains(uiHTML, `id="btnPrimeTimers"`) || strings.Contains(uiHTML, "⏱️ Mồi đồng hồ") {
		t.Fatalf("expected manual #btnPrimeTimers button to be removed from Control Center UI HTML")
	}
}

func TestServer_OpenVerifyEndpoint_LaunchesMatchingProfileAndAutoUnlocks(t *testing.T) {
	var mu sync.Mutex
	verified := false
	freshLink := "https://accounts.google.com/v3/signin/continue?plt=fresh_minted_token"

	cloudSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			mu.Lock()
			isVer := verified
			mu.Unlock()
			if !isVer {
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"error": map[string]any{
						"code":    403,
						"message": "Verify your account to continue.",
						"details": []map[string]any{
							{"reason": "VALIDATION_REQUIRED", "metadata": map[string]any{"validation_url": freshLink}},
						},
					},
				})
				return
			}
			now := time.Now().UTC()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"description": "Models within this group: Gemini 4 Neon, Gemini 4 Carbon, Gemini 4 Hydrogen",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 1.0, "resetTime": now.Add(7 * 24 * time.Hour).Format(time.RFC3339), "description": "used"},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 1.0, "resetTime": now.Add(5 * time.Hour).Format(time.RFC3339), "description": "used"},
						},
					},
					{
						"displayName": "Claude and GPT models",
						"buckets": []map[string]any{
							{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 1.0, "resetTime": now.Add(7 * 24 * time.Hour).Format(time.RFC3339), "description": "used"},
							{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 1.0, "resetTime": now.Add(5 * time.Hour).Format(time.RFC3339), "description": "used"},
						},
					},
				},
			})
		}
	}))
	defer cloudSrv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "verify.srv@example.com",
		AccessToken:  "tok-vsrv",
		RefreshToken: "rt-vsrv",
		Expiry:       time.Now().Add(time.Hour),
		Tier:         "PRO",
		Status:       "on",
	})

	chromeUD := filepath.Join(tmp, "ChromeUD")
	_ = os.MkdirAll(filepath.Join(chromeUD, "Profile 36"), 0o755)
	lsRaw, _ := json.Marshal(map[string]any{
		"profile": map[string]any{
			"info_cache": map[string]any{
				"Profile 36": map[string]any{"name": "P36", "user_name": "verify.srv@example.com"},
			},
		},
	})
	_ = os.WriteFile(filepath.Join(chromeUD, "Local State"), lsRaw, 0o644)

	var launchedProfile, launchedURL string
	sc := browserscan.NewScanner(browserscan.ScannerConfig{
		Store:            vStore,
		IncludeWorkspace: true,
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: chromeUD, IsDefaultUserData: true},
		},
		OpenProfileURL: func(_ browserscan.BrowserSpec, profileDir string, targetURL string) error {
			launchedProfile = profileDir
			launchedURL = targetURL
			return nil
		},
	})

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), cloudSrv.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:              vStore,
		Config:             cfgStore,
		Quotas:             qs,
		WriteCredentials:   func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary { return nil },
	})

	flowMgr := oauthflow.NewManager(oauthflow.Config{ClientID: "cid", ClientSecret: "sec"})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetBrowserScanner(sc)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. Call POST /api/switcher/open-verify while locked -> opens Profile 36 with freshly minted validation_url
	resp, err := http.Post(ts.URL+"/api/switcher/open-verify", "application/json", strings.NewReader(`{"email":"verify.srv@example.com"}`))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/open-verify failed: %v %v", resp, err)
	}
	var out struct {
		Opened          bool   `json:"opened"`
		AlreadyVerified bool   `json:"already_verified"`
		BrowserName     string `json:"browser_name"`
		ProfileDir      string `json:"profile_dir"`
		MatchedProfile  bool   `json:"matched_profile"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	_ = resp.Body.Close()
	if !out.Opened || out.AlreadyVerified || !out.MatchedProfile || out.ProfileDir != "Profile 36" || launchedProfile != "Profile 36" || launchedURL != freshLink {
		t.Fatalf("unexpected open-verify response: %+v launched=(%q, %q)", out, launchedProfile, launchedURL)
	}

	// 2. Once user completes verification in Chrome, calling open-verify returns already_verified=true and unlocks 100% quota!
	mu.Lock()
	verified = true
	mu.Unlock()
	resp2, err := http.Post(ts.URL+"/api/switcher/open-verify", "application/json", strings.NewReader(`{"email":"verify.srv@example.com"}`))
	if err != nil || resp2.StatusCode != http.StatusOK {
		t.Fatalf("second POST /api/switcher/open-verify failed: %v %v", resp2, err)
	}
	_ = json.NewDecoder(resp2.Body).Decode(&out)
	_ = resp2.Body.Close()
	if !out.AlreadyVerified {
		t.Fatalf("expected already_verified=true once Google unlocks account, got %+v", out)
	}
	qAfter, ok := eng.GetAccountQuota("verify.srv@example.com")
	if !ok || qAfter.IsForbidden || qAfter.WeeklyFraction < 0.999 {
		t.Fatalf("expected unlocked 100%% quota after verification, got %+v", qAfter)
	}

	// 3. Control Center HTML serves openVerifyAccount & Mở Verify UI controls
	uiResp, err := http.Get(ts.URL + "/")
	if err != nil || uiResp.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v", err)
	}
	var uiBuf bytes.Buffer
	_, _ = uiBuf.ReadFrom(uiResp.Body)
	_ = uiResp.Body.Close()
	if !strings.Contains(uiBuf.String(), "openVerifyAccount") || !strings.Contains(uiBuf.String(), "Mở Verify") {
		t.Fatalf("expected Control Center HTML to include openVerifyAccount and Mở Verify button")
	}
}

func TestServer_AutoPrimeOnLifecycleEvents(t *testing.T) {
	var mu sync.Mutex
	primed := map[string]bool{}

	cloudSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "proj-life",
				"paidTier":                map[string]any{"id": "PRO", "name": "PRO"},
			})
		case strings.HasSuffix(r.URL.Path, ":generateContent"):
			mu.Lock()
			primed[tok] = true
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"response": map[string]any{}})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			mu.Lock()
			ok := primed[tok]
			mu.Unlock()
			wkRst, desc := "", ""
			if ok {
				wkRst = time.Now().UTC().Add(7 * 24 * time.Hour).Format(time.RFC3339)
				desc = "used"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 1.0, "resetTime": wkRst, "description": desc},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 1.0, "resetTime": wkRst, "description": desc},
						},
					},
				},
			})
		}
	}))
	defer cloudSrv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "reenable@example.com", AccessToken: "tok-reenable", RefreshToken: "rt-reenable",
		Expiry: time.Now().Add(time.Hour), Tier: "PRO", Status: "off",
	})
	_ = vStore.SetAccountStatus("reenable@example.com", "off")
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "singleref@example.com", AccessToken: "tok-singleref", RefreshToken: "rt-singleref",
		Expiry: time.Now().Add(time.Hour), Tier: "PRO", Status: "on",
	})

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), cloudSrv.URL)
	qs.Set(switcher.AccountQuota{Email: "reenable@example.com", Tier: "PRO", WeeklyFraction: 1.0, FiveHourFraction: 1.0})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:              vStore,
		Config:             cfgStore,
		Quotas:             qs,
		PrimeStepDelay:     1 * time.Millisecond,
		WriteCredentials:   func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary { return nil },
	})
	flowMgr := oauthflow.NewManager(oauthflow.Config{ClientID: "cid", ClientSecret: "sec"})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. Re-enabling a paused PRO account via toggle-account ("status":"on") automatically primes its Weekly timer
	resp1, err := http.Post(ts.URL+"/api/switcher/toggle-account", "application/json", strings.NewReader(`{"email":"reenable@example.com","status":"on"}`))
	if err != nil || resp1.StatusCode != http.StatusOK {
		t.Fatalf("toggle-account failed: %v %v", resp1, err)
	}
	_ = resp1.Body.Close()

	// 2. Single-account refresh-quota (e.g. 00:00 countdown expiry) automatically primes untouched Weekly timer
	resp2, err := http.Post(ts.URL+"/api/switcher/refresh-quota", "application/json", strings.NewReader(`{"email":"singleref@example.com"}`))
	if err != nil || resp2.StatusCode != http.StatusOK {
		t.Fatalf("single refresh-quota failed: %v %v", resp2, err)
	}
	_ = resp2.Body.Close()

	deadline := time.Now().Add(2500 * time.Millisecond)
	for time.Now().Before(deadline) {
		q1, ok1 := eng.GetAccountQuota("reenable@example.com")
		q2, ok2 := eng.GetAccountQuota("singleref@example.com")
		if ok1 && ok2 && q1.WeeklyReset != "" && q2.WeeklyReset != "" {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	q1, _ := eng.GetAccountQuota("reenable@example.com")
	q2, _ := eng.GetAccountQuota("singleref@example.com")
	t.Fatalf("expected both lifecycle events to auto-prime timers: reenable=%+v singleref=%+v", q1, q2)
}

func TestControlCenterUI_StreamlinedLayoutAndSmartDrawer(t *testing.T) {
	vStore := vault.NewMultiStore([]string{filepath.Join(t.TempDir(), "store")})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v", err)
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	_ = resp.Body.Close()
	html := buf.String()

	// 1. Removed cluttered elements (#btnPrimeTimers, #storesBar)
	for _, removed := range []string{
		`id="btnPrimeTimers"`,
		`id="storesBar"`,
		"Kho lưu trữ chuẩn:",
		"⏱️ Mồi đồng hồ",
	} {
		if strings.Contains(html, removed) {
			t.Fatalf("expected removed clutter %q to be absent from Control Center HTML", removed)
		}
	}

	// 2. Smart Tool Drawer & 3 Onboarding/Scan buttons exist and are positioned ABOVE #accountsTbody (not at page bottom!)
	idxAccounts := strings.Index(html, `id="accountsTbody"`)
	if idxAccounts <= 0 {
		t.Fatal("missing #accountsTbody in HTML")
	}
	for _, id := range []string{
		`id="tabBtnOAuth"`,
		`id="tabBtnImport"`,
		`id="tabBtnScan"`,
		`id="toolDrawer"`,
		`id="drawerOAuth"`,
		`id="drawerImport"`,
		`id="drawerScan"`,
	} {
		pos := strings.Index(html, id)
		if pos <= 0 {
			t.Fatalf("expected %s in Control Center HTML", id)
		}
		if pos > idxAccounts {
			t.Fatalf("expected %s (pos=%d) to be placed ABOVE #accountsTbody (pos=%d)", id, pos, idxAccounts)
		}
	}
}

func TestServer_PreferUltraConfigAndUI(t *testing.T) {
	var mu sync.Mutex
	activeEmail := "pro@example.com"

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "pro@example.com", AccessToken: "tok-pro", RefreshToken: "rt-pro",
		Expiry: time.Now().Add(time.Hour), Tier: "PRO", Status: "on",
	})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "ultra@example.com", AccessToken: "tok-ultra", RefreshToken: "rt-ultra",
		Expiry: time.Now().Add(time.Hour), Tier: "ULTRA", Status: "on",
	})

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{Email: "pro@example.com", Tier: "PRO", WeeklyFraction: 0.85, FiveHourFraction: 0.80})
	qs.Set(switcher.AccountQuota{Email: "ultra@example.com", Tier: "ULTRA", WeeklyFraction: 1.0, FiveHourFraction: 1.0})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			activeEmail = target
			mu.Unlock()
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			em := activeEmail
			mu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{Email: em, ActiveModelPool: "gemini"}
		},
	})

	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. UI HTML includes #cfgPreferUltra and Ultra priority label
	respUI, err := http.Get(ts.URL + "/")
	if err != nil || respUI.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v", err)
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(respUI.Body)
	_ = respUI.Body.Close()
	html := buf.String()
	if !strings.Contains(html, `id="cfgPreferUltra"`) || !strings.Contains(html, "Ưu tiên gói Ultra") {
		t.Fatalf("expected #cfgPreferUltra and 'Ưu tiên gói Ultra' in Control Center HTML")
	}

	// 2. Patching prefer_ultra=false keeps active session on pro@example.com
	respOff, err := http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(`{"prefer_ultra":false}`))
	if err != nil || respOff.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/config (false) failed: %v %v", respOff, err)
	}
	var gotCfg switcher.Config
	_ = json.NewDecoder(respOff.Body).Decode(&gotCfg)
	_ = respOff.Body.Close()
	if gotCfg.PreferUltra {
		t.Fatalf("expected PreferUltra=false, got true")
	}

	// 3. Patching prefer_ultra=true immediately triggers background promotion onto ultra@example.com!
	respOn, err := http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(`{"prefer_ultra":true}`))
	if err != nil || respOn.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/config (true) failed: %v %v", respOn, err)
	}
	_ = json.NewDecoder(respOn.Body).Decode(&gotCfg)
	_ = respOn.Body.Close()
	if !gotCfg.PreferUltra {
		t.Fatalf("expected PreferUltra=true, got false")
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		cur := activeEmail
		mu.Unlock()
		if cur == "ultra@example.com" {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("expected enabling prefer_ultra=true to auto-promote session onto ultra@example.com")
}

func TestServer_UISyncLongPollAndIdleProtectedActivate(t *testing.T) {
	var mu sync.Mutex
	activeEmail := "pro@example.com"
	busyRan := true
	restartedUI := false

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "pro@example.com", AccessToken: "tok-pro", RefreshToken: "rt-pro",
		Expiry: time.Now().Add(time.Hour), Tier: "PRO", Status: "on",
	})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "ultra@example.com", AccessToken: "tok-ultra", RefreshToken: "rt-ultra",
		Expiry: time.Now().Add(time.Hour), Tier: "ULTRA", Status: "on",
	})

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) {
			mu.Lock()
			busy := busyRan
			mu.Unlock()
			if busy {
				return []idlegate.ProcessInfo{
					{PID: 100, PPID: 1, ExeName: "language_server.exe"},
					{PID: 101, PPID: 100, ExeName: "pwsh.exe"},
				}, nil
			}
			return []idlegate.ProcessInfo{
				{PID: 100, PPID: 1, ExeName: "language_server.exe"},
			}, nil
		}),
		idlegate.WithTurnQuerier(func(time.Time) (int, error) { return 0, nil }),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName: fmt.Sprintf(`Local\ASUISyncTest_%d`, time.Now().UnixNano()),
		Enabled:   true,
	})
	if err != nil {
		t.Fatalf("NewGate: %v", err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	uiHub := uisync.NewHub()
	bridgeMgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:   filepath.Join(tmp, "nonexistent", "app.asar"),
		BoosterURL: "http://127.0.0.1:18990",
		RestartUIWindow: func(_ context.Context) error {
			mu.Lock()
			restartedUI = true
			mu.Unlock()
			return nil
		},
	})

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{Email: "pro@example.com", Tier: "PRO", WeeklyFraction: 0.80, FiveHourFraction: 0.80})
	qs.Set(switcher.AccountQuota{Email: "ultra@example.com", Tier: "ULTRA", WeeklyFraction: 1.0, FiveHourFraction: 1.0})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		OnUISync:         uiHub.Notify,
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			activeEmail = target
			mu.Unlock()
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			em := activeEmail
			mu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{Email: em, ActiveModelPool: "gemini"}
		},
	})

	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetIdleGate(gate)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetUISync(uiHub, bridgeMgr)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. Long-poll GET /api/ui-sync/wait?since=0 wakes instantaneously with CORS header when SwitchManual runs!
	waitDone := make(chan uisync.SyncEvent, 1)
	var corsHdr string
	go func() {
		r, gErr := http.Get(ts.URL + "/api/ui-sync/wait?since=0&timeout_ms=4000")
		if gErr == nil {
			corsHdr = r.Header.Get("Access-Control-Allow-Origin")
			var ev uisync.SyncEvent
			_ = json.NewDecoder(r.Body).Decode(&ev)
			_ = r.Body.Close()
			waitDone <- ev
		}
	}()
	time.Sleep(40 * time.Millisecond)

	swResp, err := http.Post(ts.URL+"/api/switcher/switch", "application/json", strings.NewReader(`{"email":"ultra@example.com"}`))
	if err != nil || swResp.StatusCode != http.StatusOK {
		t.Fatalf("switch failed: %v %v", swResp, err)
	}
	_ = swResp.Body.Close()

	select {
	case ev := <-waitDone:
		if corsHdr != "*" || ev.Seq < 1 || ev.Email != "ultra@example.com" {
			t.Fatalf("unexpected UI sync event: cors=%q ev=%+v", corsHdr, ev)
		}
	case <-time.After(time.Second):
		t.Fatal("GET /api/ui-sync/wait did not wake up on account switch")
	}

	// 2. POST /api/ui-sync/activate MUST refuse with 409 Conflict while agents / child RAN processes are running!
	actBusy, err := http.Post(ts.URL+"/api/ui-sync/activate", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("POST /api/ui-sync/activate request failed: %v", err)
	}
	_ = actBusy.Body.Close()
	if actBusy.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 Conflict when IdleGate is busy, got %d", actBusy.StatusCode)
	}

	// 3. Once IdleGate is completely idle, POST /api/ui-sync/activate succeeds (200 OK)
	mu.Lock()
	busyRan = false
	mu.Unlock()
	gate.EvaluateOnce()

	actIdle, err := http.Post(ts.URL+"/api/ui-sync/activate", "application/json", strings.NewReader(`{}`))
	if err != nil || actIdle.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK when IdleGate is idle, got %v %v", actIdle, err)
	}
	_ = actIdle.Body.Close()
	mu.Lock()
	didRestart := restartedUI
	mu.Unlock()
	if !didRestart {
		t.Fatal("expected RestartUIWindow callback to fire when idle")
	}
}

func TestControlCenterUI_FullWidthAndUnifiedTierBadges(t *testing.T) {
	vStore := vault.NewMultiStore([]string{filepath.Join(t.TempDir(), "store")})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v", err)
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	_ = resp.Body.Close()
	html := buf.String()

	if strings.Contains(html, "max-width: 1260px") {
		t.Fatal("expected cramped max-width: 1260px constraint to be removed")
	}
	if strings.Contains(html, "FREE ⬇️") || strings.Contains(html, "⬇️ Rớt FREE") {
		t.Fatal("expected clashing emoji 'FREE ⬇️' / duplicate '⬇️ Rớt FREE' to be replaced with unified tier-badge system")
	}
	for _, cls := range []string{"tier-badge", "tier-ultra", "tier-pro", "tier-trial", "tier-free"} {
		if !strings.Contains(html, cls) {
			t.Fatalf("expected unified tier badge class %q in Control Center HTML", cls)
		}
	}
}

func TestControlCenterUI_IntuitiveHeroCardsAndAutoSave(t *testing.T) {
	vStore := vault.NewMultiStore([]string{filepath.Join(t.TempDir(), "store")})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v", err)
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	_ = resp.Body.Close()
	html := buf.String()

	// AC-1 & AC-2: Interactive 2x2 switch tiles, active account tier/quota summary, contextual system rows, stepper + presets, auto-save badge
	for _, required := range []string{
		`id="activeTierBadge"`,
		`id="activeQuotaPills"`,
		`id="idleGateRow"`,
		`id="uiSyncRow"`,
		`id="cfgSaveStateBadge"`,
		`class="cfg-switch-grid"`,
		`class="switch-tile"`,
		`id="btnThrDec"`,
		`id="btnThrInc"`,
		`setThresholdPreset(`,
		`:focus-visible`,
	} {
		if !strings.Contains(html, required) {
			t.Fatalf("expected intuitive hero UI element/pattern %q in Control Center HTML", required)
		}
	}

	// Ensure manual save button trap & confusing internal jargon are gone from UI HTML
	for _, forbidden := range []string{
		">💾 Lưu</button>",
		"lệnh RAN",
		"Sẵn sàng chuyển đổi tài khoản Pure-Go",
	} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("expected legacy/jargon UI string %q to be removed from Control Center HTML", forbidden)
		}
	}

	// Verify #idleGateReasonText and #btnToggleIdleGate live inside #idleGateRow BEFORE #uiSyncRow (paired contextually, not separated)
	idxGateRow := strings.Index(html, `id="idleGateRow"`)
	idxGateText := strings.Index(html, `id="idleGateReasonText"`)
	idxGateBtn := strings.Index(html, `id="btnToggleIdleGate"`)
	idxSyncRow := strings.Index(html, `id="uiSyncRow"`)
	idxSyncText := strings.Index(html, `id="uiSyncStatusText"`)
	idxSyncBtn := strings.Index(html, `id="btnActivateUiSync"`)
	if !(idxGateRow > 0 && idxGateRow < idxGateText && idxGateText < idxGateBtn && idxGateBtn < idxSyncRow && idxSyncRow < idxSyncText && idxSyncText < idxSyncBtn) {
		t.Fatalf("expected contextual pairing inside #idleGateRow (%d < %d < %d) followed by #uiSyncRow (%d < %d < %d)",
			idxGateRow, idxGateText, idxGateBtn, idxSyncRow, idxSyncText, idxSyncBtn)
	}
}

func TestServer_AutostartToggleAndUI(t *testing.T) {
	tmp := t.TempDir()
	startupDir := filepath.Join(tmp, "Startup")
	exePath := filepath.Join(tmp, "AGY-OAuth-Booster.exe")
	_ = os.WriteFile(exePath, []byte("MZ"), 0o644)

	autoMgr := autostart.NewManager(autostart.Config{
		StartupDir: startupDir,
		ExePath:    exePath,
		WorkDir:    tmp,
	})

	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetAutostartManager(autoMgr)

	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. UI HTML includes #btnToggleAutostart
	uiResp, err := http.Get(ts.URL + "/")
	if err != nil || uiResp.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v", err)
	}
	var uiBuf bytes.Buffer
	_, _ = uiBuf.ReadFrom(uiResp.Body)
	_ = uiResp.Body.Close()
	if !strings.Contains(uiBuf.String(), `id="btnToggleAutostart"`) {
		t.Fatal("expected #btnToggleAutostart in Control Center HTML")
	}

	// 2. GET /api/status initially reports autostart.enabled = false (without leaking local user path)
	stResp, err := http.Get(ts.URL + "/api/status")
	if err != nil || stResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/status failed: %v", err)
	}
	var stDoc struct {
		Autostart struct {
			Enabled      bool   `json:"enabled"`
			Supported    bool   `json:"supported"`
			LauncherName string `json:"launcher_name"`
		} `json:"autostart"`
	}
	if err := json.NewDecoder(stResp.Body).Decode(&stDoc); err != nil {
		t.Fatal(err)
	}
	_ = stResp.Body.Close()
	if stDoc.Autostart.Enabled || !stDoc.Autostart.Supported || stDoc.Autostart.LauncherName != autostart.DefaultLauncherName {
		t.Fatalf("unexpected initial autostart status: %+v", stDoc.Autostart)
	}

	// 3. POST /api/autostart {"enabled": true} enables startup launcher
	enResp, err := http.Post(ts.URL+"/api/autostart", "application/json", strings.NewReader(`{"enabled":true}`))
	if err != nil || enResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/autostart enable failed: %v", err)
	}
	_ = enResp.Body.Close()
	if !autoMgr.Status().Enabled {
		t.Fatal("expected autostart manager to be enabled after POST /api/autostart")
	}

	// 4. POST /api/autostart {"enabled": false} removes startup launcher
	disResp, err := http.Post(ts.URL+"/api/autostart", "application/json", strings.NewReader(`{"enabled":false}`))
	if err != nil || disResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/autostart disable failed: %v", err)
	}
	_ = disResp.Body.Close()
	if autoMgr.Status().Enabled {
		t.Fatal("expected autostart manager to be disabled after POST /api/autostart false")
	}
}

func TestServer_FamilyRoleEndpointAndCandidateExposure(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "member.ui@example.com",
		AccessToken:  "tok-m",
		RefreshToken: "rt-m",
		Expiry:       time.Now().Add(time.Hour),
		Tier:         "PRO",
		Status:       "on",
	})

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "")
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:              vStore,
		Config:             cfgStore,
		Quotas:             qs,
		WriteCredentials:   func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary { return nil },
	})
	flowMgr := oauthflow.NewManager(oauthflow.Config{ClientID: "cid", ClientSecret: "sec"})
	defer flowMgr.CancelPending()

	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. Update family role via POST /api/accounts/family
	resp, err := http.Post(
		ts.URL+"/api/accounts/family",
		"application/json",
		strings.NewReader(`{"email":"member.ui@example.com","family_role":"member","family_owner":"boss.fam@example.com","family_note":"Nhận share Pro"}`),
	)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/accounts/family failed: %v %v", resp, err)
	}
	_ = resp.Body.Close()

	// 2. Verify GET /api/status exposes family_role & family_owner inside switcher.accounts AND UI HTML has family badge renderer
	stResp, err := http.Get(ts.URL + "/api/status")
	if err != nil || stResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/status failed: %v", err)
	}
	var stDoc struct {
		Switcher struct {
			Accounts []switcher.Candidate `json:"accounts"`
		} `json:"switcher"`
	}
	if err := json.NewDecoder(stResp.Body).Decode(&stDoc); err != nil {
		t.Fatal(err)
	}
	_ = stResp.Body.Close()
	if len(stDoc.Switcher.Accounts) != 1 {
		t.Fatalf("expected 1 switcher candidate, got %d", len(stDoc.Switcher.Accounts))
	}
	got := stDoc.Switcher.Accounts[0]
	if got.FamilyRole != "member" || got.FamilyOwner != "boss.fam@example.com" || got.FamilyNote != "Nhận share Pro" {
		t.Fatalf("expected candidate family fields populated, got %+v", got)
	}

	uiResp, _ := http.Get(ts.URL + "/")
	var uiBuf bytes.Buffer
	_, _ = uiBuf.ReadFrom(uiResp.Body)
	_ = uiResp.Body.Close()
	if !strings.Contains(uiBuf.String(), "/api/accounts/family") || !strings.Contains(uiBuf.String(), "Chủ Fam") {
		t.Fatal("expected Control Center UI HTML to include /api/accounts/family and Chủ Fam badge UI")
	}
}

func TestServer_RefreshAllQuotaAlsoTriggersRealtimeFamilySyncEndpoint(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "solo.refreshall@gmail.com",
		AccessToken:  "tok-r",
		RefreshToken: "rt-r",
		Expiry:       time.Now().Add(time.Hour),
		Tier:         "PRO",
		Status:       "on",
	})

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "")
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:              vStore,
		Config:             cfgStore,
		Quotas:             qs,
		WriteCredentials:   func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary { return nil },
	})
	sc := browserscan.NewScanner(browserscan.ScannerConfig{
		Store:          vStore,
		CustomBrowsers: []browserscan.BrowserSpec{}, // no DevToolsActivePort -> graceful no-op without failing refresh!
	})
	flowMgr := oauthflow.NewManager(oauthflow.Config{ClientID: "cid", ClientSecret: "sec"})
	defer flowMgr.CancelPending()

	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetBrowserScanner(sc)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. Direct POST /api/accounts/sync-family returns graceful JSON summary
	respSync, err := http.Post(ts.URL+"/api/accounts/sync-family", "application/json", strings.NewReader(`{}`))
	if err != nil || respSync.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/accounts/sync-family failed: %v %v", respSync, err)
	}
	_ = respSync.Body.Close()

	// 2. POST /api/switcher/refresh-quota with empty email ("Cập nhật toàn bộ") does NOT hook Chrome CDP by default (prevents Chrome automation banner!)
	respAll, err := http.Post(ts.URL+"/api/switcher/refresh-quota", "application/json", strings.NewReader(`{"email":""}`))
	if err != nil || respAll.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/refresh-quota (all) failed: %v %v", respAll, err)
	}
	var allDoc map[string]any
	_ = json.NewDecoder(respAll.Body).Decode(&allDoc)
	_ = respAll.Body.Close()
	if allDoc["family_sync_triggered"] != false {
		t.Fatalf("expected family_sync_triggered=false by default on refresh-all so Chrome CDP banner never appears, got %+v", allDoc)
	}
}

func TestServer_OAuthStartWithLoginHintOpensMatchedBrowserProfileAndUIHasClickableReOAuth(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})

	chromeUD := filepath.Join(tmp, "ChromeUD")
	_ = os.MkdirAll(filepath.Join(chromeUD, "Profile 77"), 0o755)
	lsRaw, _ := json.Marshal(map[string]any{
		"profile": map[string]any{
			"info_cache": map[string]any{
				"Profile 77": map[string]any{
					"name":      "P77",
					"user_name": "revoked.pro@gmail.com",
				},
			},
		},
	})
	_ = os.WriteFile(filepath.Join(chromeUD, "Local State"), lsRaw, 0o644)
	_ = os.WriteFile(filepath.Join(chromeUD, "Profile 77", "Preferences"), []byte(`{}`), 0o644)

	var openedProfileDir, openedURL string
	fallbackCalled := false
	sc := browserscan.NewScanner(browserscan.ScannerConfig{
		Store: vStore,
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: chromeUD, IsDefaultUserData: true},
		},
		OpenProfileURL: func(_ browserscan.BrowserSpec, profileDir string, targetURL string) error {
			openedProfileDir = profileDir
			openedURL = targetURL
			return nil
		},
	})
	flowMgr := oauthflow.NewManager(oauthflow.Config{ClientID: "cid-reoauth", ClientSecret: "sec-reoauth"})
	defer flowMgr.CancelPending()

	appSrv := server.New(vStore, flowMgr, func(u string) error {
		fallbackCalled = true
		return nil
	})
	appSrv.SetBrowserScanner(sc)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	resp, err := http.Post(
		ts.URL+"/api/oauth/start",
		"application/json",
		strings.NewReader(`{"open_browser":true,"login_hint":"revoked.pro@gmail.com"}`),
	)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/oauth/start failed: %v %v", resp, err)
	}
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	_ = resp.Body.Close()

	if out["matched_profile"] != true || out["profile_dir"] != "Profile 77" || openedProfileDir != "Profile 77" {
		t.Fatalf("expected matched_profile=true and Profile 77 opened, got out=%+v openedProfileDir=%q", out, openedProfileDir)
	}
	if fallbackCalled {
		t.Fatal("expected generic fallback openBrowser NOT called when matched browser profile opened")
	}
	if !strings.Contains(openedURL, "login_hint=revoked.pro%40gmail.com") {
		t.Fatalf("expected auth URL to include login_hint, got %q", openedURL)
	}

	uiResp, err := http.Get(ts.URL + "/")
	if err != nil || uiResp.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v %v", uiResp, err)
	}
	var uiBuf bytes.Buffer
	_, _ = uiBuf.ReadFrom(uiResp.Body)
	_ = uiResp.Body.Close()
	html := uiBuf.String()
	if !strings.Contains(html, "async function reOAuthAccount(") || !strings.Contains(html, "reOAuthAccount(") {
		t.Fatal("expected UI HTML to wire clickable reOAuthAccount handler on ⚠️ Cần Re-OAuth badge")
	}
}

func TestServer_SingleRefreshOnVerifyRequiredReturns200WithUpdatedTierAndDeletePurgesQuotaAndHealth(t *testing.T) {
	wantValURL := "https://accounts.google.com/v3/signin/continue?plt=fresh_single_refresh"
	cloudSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			// Account lost paid subscription while locked by VALIDATION_REQUIRED
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                nil,
				"currentTier":             nil,
				"ineligibleTiers": []map[string]any{
					{
						"reasonCode":    "VALIDATION_REQUIRED",
						"tierId":        "free-tier",
						"tierName":      "Antigravity",
						"validationUrl": wantValURL,
					},
				},
			})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{
					"code":    403,
					"message": "Verify your account to continue.",
					"details": []map[string]any{
						{"reason": "VALIDATION_REQUIRED", "metadata": map[string]any{"validation_url": wantValURL}},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer cloudSrv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "single.verify@example.com",
		AccessToken:  "tok-sv",
		RefreshToken: "rt-sv",
		Expiry:       time.Now().Add(time.Hour),
		Tier:         "PRO_TRIAL",
		Status:       "on",
	}); err != nil {
		t.Fatal(err)
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qLogDir := filepath.Join(tmp, "qlog")
	qs := switcher.NewQuotaStore(qLogDir, cloudSrv.URL)
	healthMon := vault.NewHealthMonitor(vStore, nil)
	var revokeNextRefresh bool
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		Health:           healthMon,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		Refresher: func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			if revokeNextRefresh {
				return oauthflow.AuthorizedAccount{}, fmt.Errorf("oauth2: invalid_grant")
			}
			return oauthflow.AuthorizedAccount{
				AccessToken:  "tok-sv",
				RefreshToken: rt,
				ExpiresIn:    3600,
				Expiry:       time.Now().Add(time.Hour),
			}, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary { return nil },
	})
	flowMgr := oauthflow.NewManager(oauthflow.Config{ClientID: "cid", ClientSecret: "sec"})
	defer flowMgr.CancelPending()

	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetHealthMonitor(healthMon)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. Single-row refresh button POST /api/switcher/refresh-quota on a 403 VerifyRequired account MUST return HTTP 200 (not HTTP 400!)
	resp, err := http.Post(ts.URL+"/api/switcher/refresh-quota", "application/json", strings.NewReader(`{"email":"single.verify@example.com"}`))
	if err != nil {
		t.Fatalf("POST /api/switcher/refresh-quota failed: %v", err)
	}
	var refreshOut map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&refreshOut)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected HTTP 200 for single-row refresh on VerifyRequired account, got %d body=%+v", resp.StatusCode, refreshOut)
	}
	if refreshOut["tier"] != "FREE" || refreshOut["quota_status"] != "VerifyRequired" || refreshOut["validation_url"] != wantValURL {
		t.Fatalf("expected tier=FREE quota_status=VerifyRequired validation_url=%q, got %+v", wantValURL, refreshOut)
	}
	if th := healthMon.Snapshot()["single.verify@example.com"]; th.Status != vault.HealthHealthy {
		t.Fatalf("expected TokenHealth=healthy after 403 single refresh, got %+v", th)
	}

	// 1b. If the previously-403 account's token later expires & is REVOKED (invalid_grant), single-row refresh MUST NOT return fake HTTP 200 from stale cached IsForbidden!
	revokeNextRefresh = true
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "single.verify@example.com",
		AccessToken:  "",
		RefreshToken: "rt-sv",
		Expiry:       time.Now().Add(-time.Minute),
		Tier:         "FREE",
		Status:       "on",
	}); err != nil {
		t.Fatal(err)
	}
	revResp, err := http.Post(ts.URL+"/api/switcher/refresh-quota", "application/json", strings.NewReader(`{"email":"single.verify@example.com"}`))
	if err != nil {
		t.Fatalf("POST /api/switcher/refresh-quota (revoked) failed: %v", err)
	}
	_ = revResp.Body.Close()
	if revResp.StatusCode == http.StatusOK {
		t.Fatal("expected HTTP 400 (not fake HTTP 200 from stale IsForbidden cache) when previously-403 account fails with invalid_grant")
	}
	if th := healthMon.Snapshot()["single.verify@example.com"]; th.Status != vault.HealthRevoked {
		t.Fatalf("expected TokenHealth=revoked after invalid_grant on previously-403 account, got %+v", th)
	}

	// 2. Deleting the account via POST /api/accounts/delete MUST purge both QuotaStore (RAM + disk) and HealthMonitor
	delResp, err := http.Post(ts.URL+"/api/accounts/delete", "application/json", strings.NewReader(`{"email":"single.verify@example.com"}`))
	if err != nil || delResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/accounts/delete failed: %v %v", delResp, err)
	}
	_ = delResp.Body.Close()

	if _, ok := eng.GetAccountQuota("single.verify@example.com"); ok {
		t.Fatal("expected deleted account to be purged from QuotaStore RAM")
	}
	if _, ok := healthMon.Snapshot()["single.verify@example.com"]; ok {
		t.Fatal("expected deleted account to be purged from HealthMonitor Snapshot")
	}
	qsReload := switcher.NewQuotaStore(qLogDir, cloudSrv.URL)
	if n := qsReload.HydrateFromDisk(); n != 0 {
		t.Fatalf("expected on-disk quota_log to have 0 entries after deleting sole account, got %d", n)
	}
}

func TestControlCenterUI_ForbiddenBadge_ActiveRowErrorSurface_AndDefaultCdpSyncOff(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	flowMgr := oauthflow.NewManager(oauthflow.Config{ClientID: "cid", ClientSecret: "sec"})
	defer flowMgr.CancelPending()

	appSrv := server.New(vStore, flowMgr, nil)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v %v", resp, err)
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	_ = resp.Body.Close()
	html := buf.String()

	for _, required := range []string{
		"isForbiddenOrTos",
		"🚫 Bị chặn (403)",
		"🚫 Không có quyền (403)",
		"a.is_active && isRevoked",
		"a.is_active && isVerifyReq",
		"a.is_active && isForbiddenOrTos",
		"data.quota_status === 'VerifyRequired'",
	} {
		if !strings.Contains(html, required) {
			t.Fatalf("expected Control Center UI HTML to contain %q", required)
		}
	}
	if strings.Contains(html, "sync_family: true") || strings.Contains(html, "sync_family:true") {
		t.Fatal("expected Control Center UI NOT to enable Chrome CDP sync_family by default")
	}
}

type fakeTrayController struct {
	mu            sync.Mutex
	windowVisible bool
	windowExists  bool
}

func (f *fakeTrayController) Status() systray.Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	return systray.Status{
		Supported:     true,
		Running:       true,
		WindowExists:  f.windowExists,
		WindowVisible: f.windowVisible,
	}
}

func (f *fakeTrayController) ShowWindow() (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.windowExists = true
	f.windowVisible = true
	return true, nil
}

func (f *fakeTrayController) HideWindow() (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.windowVisible = false
	return true, nil
}

func (f *fakeTrayController) ToggleWindow() (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.windowExists = true
	f.windowVisible = !f.windowVisible
	return f.windowVisible, nil
}

func TestServer_SystrayStatus_WindowEndpoints_AndHeaderHideButton(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	flowMgr := oauthflow.NewManager(oauthflow.Config{ClientID: "cid", ClientSecret: "sec"})
	defer flowMgr.CancelPending()

	fakeTray := &fakeTrayController{windowExists: true, windowVisible: true}
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSystrayController(fakeTray)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. GET /api/status exposes systray block
	stResp, err := http.Get(ts.URL + "/api/status")
	if err != nil || stResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/status failed: %v %v", stResp, err)
	}
	var stPayload struct {
		Systray *systray.Status `json:"systray"`
	}
	_ = json.NewDecoder(stResp.Body).Decode(&stPayload)
	_ = stResp.Body.Close()
	if stPayload.Systray == nil || !stPayload.Systray.Running || !stPayload.Systray.WindowVisible {
		t.Fatalf("expected running systray with window_visible=true in /api/status, got %+v", stPayload.Systray)
	}

	// 2. Method guard (GET on POST-only window endpoint -> 405)
	badResp, err := http.Get(ts.URL + "/api/window/toggle")
	if err != nil {
		t.Fatalf("GET /api/window/toggle failed: %v", err)
	}
	_ = badResp.Body.Close()
	if badResp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 Method Not Allowed on GET /api/window/toggle, got %d", badResp.StatusCode)
	}

	// 3. POST /api/window/hide -> window_visible=false
	hideResp, err := http.Post(ts.URL+"/api/window/hide", "application/json", strings.NewReader(`{}`))
	if err != nil || hideResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/window/hide failed: %v %v", hideResp, err)
	}
	var winOut systray.Status
	_ = json.NewDecoder(hideResp.Body).Decode(&winOut)
	_ = hideResp.Body.Close()
	if winOut.WindowVisible {
		t.Fatalf("expected window_visible=false after /api/window/hide, got %+v", winOut)
	}

	// 4. POST /api/window/toggle -> flips false -> true -> false
	tog1, err := http.Post(ts.URL+"/api/window/toggle", "application/json", strings.NewReader(`{}`))
	if err != nil || tog1.StatusCode != http.StatusOK {
		t.Fatalf("first POST /api/window/toggle failed: %v %v", tog1, err)
	}
	_ = json.NewDecoder(tog1.Body).Decode(&winOut)
	_ = tog1.Body.Close()
	if !winOut.WindowVisible {
		t.Fatalf("expected window_visible=true after first toggle, got %+v", winOut)
	}

	// 5. POST /api/window/hide then POST /api/window/show -> window_visible=true
	_, _ = fakeTray.HideWindow()
	showResp, err := http.Post(ts.URL+"/api/window/show", "application/json", strings.NewReader(`{}`))
	if err != nil || showResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/window/show failed: %v %v", showResp, err)
	}
	_ = json.NewDecoder(showResp.Body).Decode(&winOut)
	_ = showResp.Body.Close()
	if !winOut.WindowVisible {
		t.Fatalf("expected window_visible=true after /api/window/show, got %+v", winOut)
	}

	// 6. Control Center HTML includes #btnHideToTray and hideToTray()
	uiResp, err := http.Get(ts.URL + "/")
	if err != nil || uiResp.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v", err)
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(uiResp.Body)
	_ = uiResp.Body.Close()
	html := buf.String()
	for _, want := range []string{`id="btnHideToTray"`, `hideToTray()`, `Thu xuống khay`, `/api/window/hide`} {
		if !strings.Contains(html, want) {
			t.Fatalf("expected Control Center HTML to contain %q", want)
		}
	}
}
