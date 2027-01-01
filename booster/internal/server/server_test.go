package server_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/autostart"
	"as-oauth-booster/internal/browserscan"
	"as-oauth-booster/internal/ccpaproxy"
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

	// Zero-delete vault policy: POST /api/accounts/delete on an authenticated account MUST be rejected with 403 Forbidden
	// and MUST keep <email>.json intact across all stores!
	respRefused, err := http.Post(ts.URL+"/api/accounts/delete", "application/json", strings.NewReader(`{"email":"delete.via.api@gmail.com"}`))
	if err != nil || respRefused.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden when attempting to delete authenticated account, got %v %v", respRefused, err)
	}
	_ = respRefused.Body.Close()

	overview, err := ms.Inspect()
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	if len(overview.Accounts) != 1 || overview.Accounts[0].Email != "delete.via.api@gmail.com" {
		t.Fatalf("expected authenticated account preserved intact under zero-delete policy, got accs=%+v", overview.Accounts)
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

	if !strings.Contains(html, "🔄 Làm mới") {
		t.Fatal("expected Control Center UI to display compact unified button '🔄 Làm mới'")
	}
	for _, removed := range []string{
		"🩺 Kiểm tra Token",
		"🔄 Đồng bộ kho",
		"Làm mới tất cả Quota",
		"Model IDE:",
		"Gemini (RAM):",
		"Claude·GPT (RAM):",
		"Pool kiểm tra:",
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

func TestServer_RotationPoolSelector_APIAndControlCenterUI(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "pool.active@example.com", AccessToken: "tok-pool", RefreshToken: "rt-pool",
		Expiry: time.Now().Add(time.Hour), Tier: "PRO", ProjectID: "p", Status: "on",
	})
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "switcher_config.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{Email: "pool.active@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.8, FiveHourFraction: 0.8, ClaudeWeeklyFraction: 0.9, ClaudeFiveHourFraction: 0.9, HasClaudeQuota: true})
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "pool.active@example.com", ActiveModelPool: "gemini"}
		},
	})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. API: forcing quota_pool_mode=claude persists and /api/status reports effective_pool=claude even though IDE pool is gemini
	resp, err := http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(`{"quota_pool_mode":"claude"}`))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST quota_pool_mode failed: %v %v", resp, err)
	}
	var cfg switcher.Config
	_ = json.NewDecoder(resp.Body).Decode(&cfg)
	_ = resp.Body.Close()
	if cfg.QuotaPoolMode != switcher.PoolModeClaude {
		t.Fatalf("expected quota_pool_mode=claude, got %+v", cfg)
	}
	stResp, err := http.Get(ts.URL + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	var st struct {
		Switcher struct {
			EffectivePool string `json:"effective_pool"`
		} `json:"switcher"`
	}
	_ = json.NewDecoder(stResp.Body).Decode(&st)
	_ = stResp.Body.Close()
	if st.Switcher.EffectivePool != switcher.PoolModeClaude {
		t.Fatalf("expected effective_pool=claude after forcing pool mode, got %q", st.Switcher.EffectivePool)
	}

	// 2. UI: Control Center exposes the rotation pool selector and a 0.1%-capable weekly threshold input
	uiResp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(uiResp.Body)
	_ = uiResp.Body.Close()
	html := buf.String()
	for _, want := range []string{
		`id="cfgPoolMode"`,
		`<option value="split"`,
		`<option value="auto"`,
		`Chế độ xoay`,
		`id="thSortGemini"`,
		`id="thSortClaude"`,
		`toggleTableSortPool('gemini')`,
		`toggleTableSortPool('claude')`,
		`quota_pool_mode: effectiveSavePoolMode`,
		`sw.config.quota_pool_mode`,
		`id="cfgWeeklyThresholdPct" min="0.1"`,
		`step="0.1"`,
		`Math.max(0.001, Math.min(0.95, wkPct / 100.0))`,
		`Math.max(0.1, Math.min(95, v))`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("expected Control Center HTML to contain %q", want)
		}
	}
	for _, redundant := range []string{
		`<option value="gemini"`,
		`<option value="claude"`,
		`<option value="both"`,
	} {
		if strings.Contains(html, redundant) {
			t.Fatalf("expected redundant Option-A-removed dropdown entry %q to be absent from #cfgPoolMode", redundant)
		}
	}
	if strings.Contains(html, `id="cfgWeeklyThresholdPct" min="1"`) || strings.Contains(html, `Math.max(0.01, Math.min(0.95, wkPct / 100.0))`) {
		t.Fatal("expected obsolete 1% weekly floor to be removed from Control Center HTML")
	}
}

func TestServer_SplitPoolAndTotals_APIAndControlCenterUI(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"tot.a@example.com", "tot.b@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: time.Now().Add(time.Hour), Tier: "PRO", ProjectID: "p", Status: "on",
		})
	}
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "switcher_config.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{Email: "tot.a@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.5, FiveHourFraction: 0.4, HasClaudeQuota: true, ClaudeWeeklyFraction: 1.0, ClaudeFiveHourFraction: 0.8})
	qs.Set(switcher.AccountQuota{Email: "tot.b@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.3, FiveHourFraction: 0.2, HasClaudeQuota: true, ClaudeWeeklyFraction: 0.6, ClaudeFiveHourFraction: 0.4})
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "tot.a@example.com", ActiveModelPool: "gemini"}
		},
	})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	resp, err := http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(`{"quota_pool_mode":"split"}`))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST split failed: %v %v", resp, err)
	}
	var cfg switcher.Config
	_ = json.NewDecoder(resp.Body).Decode(&cfg)
	_ = resp.Body.Close()
	if cfg.QuotaPoolMode != switcher.PoolModeSplit {
		t.Fatalf("expected quota_pool_mode=split, got %+v", cfg)
	}

	stResp, err := http.Get(ts.URL + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	var st struct {
		Switcher struct {
			PoolTotals switcher.PoolTotals `json:"pool_totals"`
		} `json:"switcher"`
	}
	_ = json.NewDecoder(stResp.Body).Decode(&st)
	_ = stResp.Body.Close()
	if st.Switcher.PoolTotals.Gemini.Accounts != 2 || st.Switcher.PoolTotals.Gemini.WeeklyPct != 40.0 || st.Switcher.PoolTotals.Gemini.WeeklyTotalPct != 80.0 || st.Switcher.PoolTotals.Gemini.WeeklyMaxPct != 200.0 || st.Switcher.PoolTotals.Gemini.FiveHourTotalPct != 60.0 || st.Switcher.PoolTotals.Claude.FiveHourPct != 60.0 || st.Switcher.PoolTotals.Claude.FiveHourTotalPct != 120.0 {
		t.Fatalf("expected /api/status pool_totals cumulative+avg (Gemini wk 80%%/200%% avg 40%%, 5h 60%%, Claude 5h 120%% avg 60%%), got %+v", st.Switcher.PoolTotals)
	}

	uiResp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(uiResp.Body)
	_ = uiResp.Body.Close()
	html := buf.String()
	for _, want := range []string{
		`<option value="split"`,
		`id="poolTotalsBar"`,
		`sw.pool_totals`,
		`weekly_total_pct`,
		`five_hour_total_pct`,
		`claude_target_email`,
		`effPool === 'split'`,
		`Gem & Claude`,
		// SDD 076 + 084: two independent stream panels, per-cell stream highlight, streamlined 2-mode Option A definitions & column sort
		`stream-box stream-gem`,
		`stream-box stream-cl`,
		`Luồng Gemini`,
		`Luồng Claude·GPT`,
		`stream-gem-live`,
		`stream-cl-live`,
		`streams: [gemStreamEmail, claudeStreamEmail]`,
		`id="poolModeHelp"`,
		`function renderPoolModeHelp(`,
		`const POOL_MODE_HELP`,
		`không phải từng chat`,
		`2 luồng tài khoản ĐỘC LẬP`,
		`<option value="split"`,
		`<option value="auto"`,
		`id="thSortGemini"`,
		`id="thSortClaude"`,
		// SDD 077 + 078: per-stream active & switch buttons aware of asymmetric / simultaneous exhaustion
		`◆ Đang chạy Claude`,
		`✦ Đang chạy Gem`,
		`✦+◆ Đang chạy cả 2`,
		`✓ Sẵn sàng cả 2`,
		`✦ Chỉ còn Gem`,
		`◆ Chỉ còn Claude`,
		`✦ Gem: Đang dùng`,
		`✦ Chuyển Gem`,
		`✦ Hết Gem`,
		`◆ Claude: Đang dùng`,
		`◆ Chuyển Claude`,
		`◆ Hết Claude`,
		`◆ Ko Claude`,
		`⚡ Cả 2`,
		`⚡ Đổi Gem`,
		`⚡ Đổi Claude`,
		`switchAccount(`,
		`'claude'`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("expected Control Center HTML to contain %q", want)
		}
	}
	if strings.Contains(html, `id="splitClaudeTargetLabel"`) {
		t.Fatal("expected legacy #splitClaudeTargetLabel to be replaced by the Claude stream panel")
	}

	// SDD 077 API: attach CCPA proxy in split mode, switch ONLY Claude stream to tot.b via pool="claude",
	// verify primary stays tot.a, then toggle tot.b OFF and verify Claude stream immediately evacuates off tot.b!
	eng.AttachNewCloudCodeProxy("http://127.0.0.1:1")
	swClResp, err := http.Post(ts.URL+"/api/switcher/switch", "application/json", strings.NewReader(`{"email":"tot.b@example.com","pool":"claude"}`))
	if err != nil || swClResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/switch pool=claude failed: %v %v", swClResp, err)
	}
	_ = swClResp.Body.Close()

	stAfterCl, err := http.Get(ts.URL + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	var stSnap1 struct {
		Switcher struct {
			ActiveEmail string `json:"active_email"`
			ProxyStats  struct {
				ClaudeTargetEmail string `json:"claude_target_email"`
			} `json:"proxy_stats"`
		} `json:"switcher"`
	}
	_ = json.NewDecoder(stAfterCl.Body).Decode(&stSnap1)
	_ = stAfterCl.Body.Close()
	if stSnap1.Switcher.ActiveEmail != "tot.a@example.com" || stSnap1.Switcher.ProxyStats.ClaudeTargetEmail != "tot.b@example.com" {
		t.Fatalf("expected active=tot.a and claude_target=tot.b, got %+v", stSnap1.Switcher)
	}

	offResp, err := http.Post(ts.URL+"/api/switcher/toggle-account", "application/json", strings.NewReader(`{"email":"tot.b@example.com","status":"off"}`))
	if err != nil || offResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/toggle-account off failed: %v %v", offResp, err)
	}
	_ = offResp.Body.Close()

	stAfterOff, err := http.Get(ts.URL + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	var stSnap2 struct {
		Switcher struct {
			ActiveEmail string `json:"active_email"`
			ProxyStats  struct {
				ClaudeTargetEmail string `json:"claude_target_email"`
			} `json:"proxy_stats"`
		} `json:"switcher"`
	}
	_ = json.NewDecoder(stAfterOff.Body).Decode(&stSnap2)
	_ = stAfterOff.Body.Close()
	if stSnap2.Switcher.ActiveEmail != "tot.a@example.com" || strings.EqualFold(stSnap2.Switcher.ProxyStats.ClaudeTargetEmail, "tot.b@example.com") {
		t.Fatalf("expected disabled Claude-slot account tot.b evicted immediately while primary tot.a stays untouched, got %+v", stSnap2.Switcher)
	}
}

func TestServer_RefreshAllQuotasAlsoPrimesFreeAndUntickedAccounts_AndDynamicPrimeTimeout(t *testing.T) {
	var mu sync.Mutex
	primedToks := map[string]bool{}
	cloudSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
			})
		case strings.HasSuffix(r.URL.Path, ":generateContent"):
			mu.Lock()
			primedToks[tok] = true
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"response": map[string]any{}})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			mu.Lock()
			isPrimed := primedToks[tok]
			mu.Unlock()
			now := time.Now().UTC()
			rst := now.Add(7 * 24 * time.Hour).Format(time.RFC3339)
			desc := ""
			frac := 1.0
			if isPrimed {
				rst = now.Add(7*24*time.Hour - 3*time.Minute).Format(time.RFC3339)
				desc = "You have used some of your weekly limit."
				frac = 0.999996
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": frac, "resetTime": rst, "description": desc},
						},
					},
				},
			})
		}
	}))
	defer cloudSrv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	// Seed 50 FREE accounts (1 "on" with real token + 49 "off" so RecommendedPrimeTimeout scales across 50 accounts quickly)
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "free.live@example.com", AccessToken: "tok-free-live", RefreshToken: "rt-free-live",
		Expiry: time.Now().Add(time.Hour), ProjectID: "aicode-consumers", Tier: "FREE", Status: "on",
	})
	for i := 0; i < 49; i++ {
		em := filepath.Base(tmp) + "_" + string(rune('a'+(i%26))) + string(rune('0'+(i/26))) + "@example.com"
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-off", RefreshToken: "rt-off",
			Expiry: time.Now().Add(time.Hour), ProjectID: "aicode-consumers", Tier: "FREE", Status: "off",
		})
		_ = vStore.SetAccountStatus(em, "off")
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	// Even when AllowFree=false AND AutoPrimeTimers=false, clicking global "🔄 Làm mới" (POST /api/switcher/refresh-quota {"email":""})
	// MUST anchor untouched Weekly timers on status="on" FREE accounts!
	cfg := switcher.DefaultConfig()
	cfg.AllowFree = false
	cfg.AutoPrimeTimers = false
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), cloudSrv.URL)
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

	if gotTimeout := eng.RecommendedPrimeTimeout(); gotTimeout < 5*time.Minute {
		t.Fatalf("expected RecommendedPrimeTimeout for 50 accounts >= 5m, got %v", gotTimeout)
	}

	flowMgr := oauthflow.NewManager(oauthflow.Config{ClientID: "cid", ClientSecret: "sec"})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	resp, err := http.Post(ts.URL+"/api/switcher/refresh-quota", "application/json", strings.NewReader(`{"email":""}`))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/refresh-quota failed: %v %v", resp, err)
	}
	_ = resp.Body.Close()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if q, ok := qs.Get("free.live@example.com"); ok && q.WeeklyReset != "" {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	qAfter, _ := qs.Get("free.live@example.com")
	t.Fatalf("expected global POST /api/switcher/refresh-quota to prime untouched FREE account WeeklyReset, got %+v", qAfter)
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
			// 4. If user previously had allow_ultra=false, allow_pro=true and toggles prefer_ultra=true alone,
			// server automatically ensures both allow_ultra=true and allow_pro=true so Ultra->Pro fallback is armed!
			_, _ = http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(`{"prefer_ultra":false,"allow_ultra":false,"allow_pro":true}`))
			respReArm, errRe := http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(`{"prefer_ultra":true}`))
			if errRe != nil || respReArm.StatusCode != http.StatusOK {
				t.Fatalf("POST /api/switcher/config re-arm prefer_ultra failed: %v %v", respReArm, errRe)
			}
			var reArmed switcher.Config
			_ = json.NewDecoder(respReArm.Body).Decode(&reArmed)
			_ = respReArm.Body.Close()
			if !reArmed.PreferUltra || !reArmed.AllowUltra || !reArmed.AllowPro {
				t.Fatalf("expected enabling prefer_ultra=true to arm both AllowUltra=true and AllowPro=true, got %+v", reArmed)
			}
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

	// 2b. POST /api/ui-sync/activate with {"when_idle":true} returns 202 Accepted immediately while busy and fires automatically once IdleGate unlocks!
	actDeferred, err := http.Post(ts.URL+"/api/ui-sync/activate", "application/json", strings.NewReader(`{"when_idle":true,"quiet_ms":50}`))
	if err != nil {
		t.Fatalf("POST /api/ui-sync/activate when_idle failed: %v", err)
	}
	var defBody struct {
		Scheduled bool `json:"scheduled"`
	}
	_ = json.NewDecoder(actDeferred.Body).Decode(&defBody)
	_ = actDeferred.Body.Close()
	if actDeferred.StatusCode != http.StatusAccepted || !defBody.Scheduled {
		t.Fatalf("expected 202 Accepted scheduled=true when busy with when_idle=true, got status=%d body=%+v", actDeferred.StatusCode, defBody)
	}
	mu.Lock()
	if restartedUI {
		mu.Unlock()
		t.Fatal("must NOT restart UI while IdleGate is still busy")
	}
	busyRan = false
	mu.Unlock()
	gate.EvaluateOnce()

	defDeadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(defDeadline) {
		mu.Lock()
		done := restartedUI
		mu.Unlock()
		if done {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	mu.Lock()
	didRestart := restartedUI
	mu.Unlock()
	if !didRestart {
		t.Fatal("expected deferred when_idle activation to fire RestartUIWindow automatically once IdleGate became idle")
	}

	// 3. When TurnSource is authoritative language_server_rpc with 0 running turns, persistent background child processes
	// in ActiveRanPIDs MUST NOT block when_idle activation forever!
	liveTurns := 1
	restartedRPC := false
	detRPC := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) {
			return []idlegate.ProcessInfo{
				{PID: 40396, PPID: 1, ExeName: "language_server.exe"},
				{PID: 31644, PPID: 40396, ExeName: "python.exe", CommandLine: "python.exe custom_persistent_helper.py"},
			}, nil
		}),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			n := liveTurns
			mu.Unlock()
			return n, 0, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gateRPC, gErr := idlegate.NewGate(detRPC, idlegate.GateConfig{
		MutexName: fmt.Sprintf(`Local\ASUISyncRPCTest_%d`, time.Now().UnixNano()),
		Enabled:   true,
	})
	if gErr != nil {
		t.Fatalf("NewGate RPC: %v", gErr)
	}
	defer gateRPC.Close()
	gateRPC.EvaluateOnce()

	bridgeRPC := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:   filepath.Join(tmp, "nonexistent_rpc", "app.asar"),
		BoosterURL: "http://127.0.0.1:18990",
		RestartUIWindow: func(_ context.Context) error {
			mu.Lock()
			restartedRPC = true
			mu.Unlock()
			return nil
		},
	})
	appSrvRPC := server.New(vStore, flowMgr, nil)
	appSrvRPC.SetIdleGate(gateRPC)
	appSrvRPC.SetUISync(uiHub, bridgeRPC)
	tsRPC := httptest.NewServer(appSrvRPC.Handler())
	defer tsRPC.Close()

	resRPC, err := http.Post(tsRPC.URL+"/api/ui-sync/activate", "application/json", strings.NewReader(`{"when_idle":true,"quiet_ms":40}`))
	if err != nil || resRPC.StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202 Accepted while liveTurns=1, got %v %v", resRPC, err)
	}
	_ = resRPC.Body.Close()

	// Active turn finishes (liveTurns=0), while python.exe & node.exe MCP servers remain alive:
	mu.Lock()
	liveTurns = 0
	mu.Unlock()
	gateRPC.EvaluateOnce()

	rpcDeadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(rpcDeadline) {
		mu.Lock()
		done := restartedRPC
		mu.Unlock()
		if done {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	mu.Lock()
	gotRPC := restartedRPC
	mu.Unlock()
	if !gotRPC {
		t.Fatal("expected when_idle activation to fire as soon as language_server_rpc active turns drop to 0 despite persistent python/node MCP children")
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
	for _, cls := range []string{"tier-badge", "tier-ultra", "tier-pro", "tier-plus", "tier-trial", "tier-free"} {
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
		`stepThreshold(`,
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

	// 1. Direct POST /api/accounts/sync-family returns graceful JSON summary immediately without dialing host DevToolsActivePort
	t0Sync := time.Now()
	respSync, err := http.Post(ts.URL+"/api/accounts/sync-family", "application/json", strings.NewReader(`{}`))
	if err != nil || respSync.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/accounts/sync-family failed: %v %v", respSync, err)
	}
	var syncSummary browserscan.FamilySyncSummary
	_ = json.NewDecoder(respSync.Body).Decode(&syncSummary)
	_ = respSync.Body.Close()
	if syncElapsed := time.Since(t0Sync); syncElapsed > 2*time.Second {
		t.Fatalf("expected POST /api/accounts/sync-family with empty CustomBrowsers to return immediately without hanging on live Chrome CDP, took %v", syncElapsed)
	}
	if syncSummary.Available || !strings.Contains(syncSummary.Note, "chưa bật cổng gỡ lỗi") {
		t.Fatalf("expected POST /api/accounts/sync-family with empty CustomBrowsers to skip live host DevToolsActivePort, got %+v", syncSummary)
	}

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

	// 2. Attempting to delete the authenticated account via POST /api/accounts/delete MUST be refused (403) and keep account + quota intact
	delResp, err := http.Post(ts.URL+"/api/accounts/delete", "application/json", strings.NewReader(`{"email":"single.verify@example.com"}`))
	if err != nil || delResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected POST /api/accounts/delete to refuse deleting authenticated account with 403, got %v %v", delResp, err)
	}
	_ = delResp.Body.Close()

	if !vStore.HasAuthenticatedAccount("single.verify@example.com") {
		t.Fatal("expected single.verify@example.com to remain preserved in MultiStore")
	}
}

func TestControlCenterUI_HeadlessChromiumDOM_Banned403TabPartitionAndNoDeleteButtons(t *testing.T) {
	browserBin := findHeadlessChromiumBinary()
	if browserBin == "" {
		t.Skip("headless Chromium/Edge binary not found on host; skipping live browser DOM E2E test")
	}

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, acc := range []struct{ email, tier, st string }{
		{"active.clean@gmail.com", "PRO", "on"},
		{"standby.clean@gmail.com", "PRO", "on"},
		{"banned.tos1@gmail.com", "PRO", "off"},
		{"banned.403generic@gmail.com", "FREE", "off"},
	} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: acc.email, AccessToken: "tok-" + acc.email, RefreshToken: "1//rt_" + acc.email,
			Expiry: time.Now().Add(time.Hour), Tier: acc.tier, Status: acc.st,
		})
	}
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{Email: "active.clean@gmail.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.90, FiveHourFraction: 0.95})
	qs.Set(switcher.AccountQuota{Email: "standby.clean@gmail.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.80, FiveHourFraction: 0.85})
	qs.Set(switcher.AccountQuota{
		Email: "banned.tos1@gmail.com", Tier: "PRO", ProjectID: "p",
		IsForbidden: true, TosBlocked: true, Status: "TosRestricted",
		ValidationURL: "https://antigravity.google.com/appeal",
		ErrorMessage:  "This service has been disabled in this account for violation of Terms of Service.",
	})
	qs.Set(switcher.AccountQuota{
		Email: "banned.403generic@gmail.com", Tier: "FREE", ProjectID: "p",
		IsForbidden: true, TosBlocked: false, Status: "Forbidden",
		ErrorMessage: "Caller does not have permission (HTTP 403).",
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "active.clean@gmail.com", ActiveModelPool: "gemini"}
		},
	})
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	userDataDir, err := os.MkdirTemp("", "agy-headless-403tab-*")
	if err != nil {
		t.Fatalf("create headless profile dir: %v", err)
	}
	var cdp *miniCDPConn
	cmd := exec.CommandContext(ctx, browserBin,
		"--headless=new", "--disable-gpu", "--no-first-run", "--no-default-browser-check",
		"--disable-extensions", "--disable-background-networking", "--disable-sync",
		"--window-size=1200,820", "--remote-debugging-port=0", "--user-data-dir="+userDataDir, ts.URL+"/",
	)
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(userDataDir)
		t.Fatalf("launch headless chromium: %v", err)
	}
	defer func() {
		if cdp != nil {
			_, _ = cdp.call("Browser.close", map[string]any{})
			cdp.close()
		}
		if cmd.Process != nil {
			_ = exec.Command("taskkill", "/F", "/T", "/PID", fmt.Sprintf("%d", cmd.Process.Pid)).Run()
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
		for i := 0; i < 15; i++ {
			if os.RemoveAll(userDataDir) == nil {
				break
			}
			time.Sleep(80 * time.Millisecond)
		}
	}()

	dtPortFile := filepath.Join(userDataDir, "DevToolsActivePort")
	var cdpPort int
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if raw, rErr := os.ReadFile(dtPortFile); rErr == nil {
			lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
			if len(lines) >= 1 {
				if p, pErr := strconv.Atoi(strings.TrimSpace(lines[0])); pErr == nil && p > 0 {
					cdpPort = p
					break
				}
			}
		}
		time.Sleep(80 * time.Millisecond)
	}
	var pageWS string
	for time.Now().Before(deadline) {
		resp, gErr := http.Get(fmt.Sprintf("http://127.0.0.1:%d/json/list", cdpPort))
		if gErr == nil {
			var targets []struct {
				Type string `json:"type"`
				URL  string `json:"url"`
				WS   string `json:"webSocketDebuggerUrl"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&targets)
			_ = resp.Body.Close()
			for _, tg := range targets {
				if tg.Type == "page" && strings.HasPrefix(tg.URL, ts.URL) && tg.WS != "" {
					pageWS = tg.WS
					break
				}
			}
			if pageWS != "" {
				break
			}
		}
		time.Sleep(80 * time.Millisecond)
	}
	cdp, err = dialMiniCDP(ctx, pageWS)
	if err != nil {
		t.Fatalf("dialMiniCDP: %v", err)
	}

	var activeTabSnap struct {
		Ready      bool   `json:"ready"`
		ActCnt     string `json:"actCnt"`
		BanCnt     string `json:"banCnt"`
		TableText  string `json:"tableText"`
		HasBanner  bool   `json:"hasBanner"`
		DeleteBtns int    `json:"deleteBtns"`
	}
	for attempt := 0; attempt < 40; attempt++ {
		_ = cdp.evalJSON(`
			const rows = Array.from(document.querySelectorAll('#accountsTbody tr'));
			if (rows.length !== 2 || !rows[0].innerText.includes('active.clean@gmail.com')) return { ready: false };
			return {
				ready: true,
				actCnt: document.getElementById('tabActivePoolCount').textContent,
				banCnt: document.getElementById('tabBanned403Count').textContent,
				tableText: document.getElementById('accountsTbody').innerText,
				hasBanner: document.getElementById('tosRestrictedBanner').classList.contains('visible'),
				deleteBtns: document.querySelectorAll('#accountsTbody button[onclick*="deleteAccount"]').length
			};
		`, &activeTabSnap)
		if activeTabSnap.Ready {
			break
		}
		time.Sleep(80 * time.Millisecond)
	}
	if !activeTabSnap.Ready || activeTabSnap.ActCnt != "2" || activeTabSnap.BanCnt != "2" || !activeTabSnap.HasBanner || activeTabSnap.DeleteBtns != 0 {
		t.Fatalf("expected Active tab to show 2 clean accounts, banned badge=2, visible alert banner, and 0 delete buttons, got %+v", activeTabSnap)
	}
	if strings.Contains(activeTabSnap.TableText, "banned.tos1@gmail.com") || strings.Contains(activeTabSnap.TableText, "banned.403generic@gmail.com") {
		t.Fatalf("expected Active tab to exclude 403 accounts, got:\n%s", activeTabSnap.TableText)
	}

	// Switch to Restricted / Banned 403 Tab
	if err := cdp.evalJSON(`document.getElementById('tabAccountsBanned').click(); return true;`, nil); err != nil {
		t.Fatalf("click tabAccountsBanned: %v", err)
	}
	var bannedTabSnap struct {
		Ready      bool   `json:"ready"`
		InfoVis    bool   `json:"infoVis"`
		TableText  string `json:"tableText"`
		DeleteBtns int    `json:"deleteBtns"`
	}
	for attempt := 0; attempt < 40; attempt++ {
		_ = cdp.evalJSON(`
			const rows = Array.from(document.querySelectorAll('#accountsTbody tr'));
			if (rows.length !== 2 || !document.getElementById('accountsTbody').innerText.includes('banned.tos1@gmail.com')) return { ready: false };
			return {
				ready: true,
				infoVis: document.getElementById('bannedTabInfoBar').classList.contains('visible'),
				tableText: document.getElementById('accountsTbody').innerText,
				deleteBtns: document.querySelectorAll('#accountsTbody button[onclick*="deleteAccount"]').length
			};
		`, &bannedTabSnap)
		if bannedTabSnap.Ready {
			break
		}
		time.Sleep(80 * time.Millisecond)
	}
	if !bannedTabSnap.Ready || !bannedTabSnap.InfoVis || bannedTabSnap.DeleteBtns != 0 {
		t.Fatalf("expected Banned 403 tab to render 2 banned accounts with info bar and 0 delete buttons, got %+v", bannedTabSnap)
	}
	if !strings.Contains(bannedTabSnap.TableText, "banned.tos1@gmail.com") ||
		!strings.Contains(bannedTabSnap.TableText, "banned.403generic@gmail.com") ||
		!strings.Contains(bannedTabSnap.TableText, "Kháng nghị") ||
		!strings.Contains(bannedTabSnap.TableText, "Ghi chú") {
		t.Fatalf("expected Banned 403 tab to render appeal + note actions for both 403 accounts, got:\n%s", bannedTabSnap.TableText)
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

func TestSwitcherConfigAPI_AndControlCenterUI_SeparateWeeklyAndHourlyQuotaThresholds(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, acc := range []struct{ email, tier string }{
		{"active.ultra@example.com", "ULTRA"},
		{"standby.ultra.lowwk@example.com", "ULTRA"},
		{"standby.pro.lowwk@example.com", "PRO"},
		{"standby.pro.low5h@example.com", "PRO"},
		{"standby.pro.exhaustedwk@example.com", "PRO"},
	} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        acc.email,
			AccessToken:  "tok-" + acc.email,
			RefreshToken: "rt-" + acc.email,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         acc.tier,
			Status:       "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "switcher_config.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{Email: "active.ultra@example.com", Tier: "ULTRA", ProjectID: "p", WeeklyFraction: 0.052049, FiveHourFraction: 0.867118})
	qs.Set(switcher.AccountQuota{Email: "standby.ultra.lowwk@example.com", Tier: "ULTRA", ProjectID: "p", WeeklyFraction: 0.085, FiveHourFraction: 0.95})
	qs.Set(switcher.AccountQuota{Email: "standby.pro.lowwk@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.085, FiveHourFraction: 0.95})
	qs.Set(switcher.AccountQuota{Email: "standby.pro.low5h@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.82, FiveHourFraction: 0.085})
	qs.Set(switcher.AccountQuota{Email: "standby.pro.exhaustedwk@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.015, FiveHourFraction: 0.95})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "active.ultra@example.com", ActiveModelPool: "gemini"}
		},
	})

	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. POST /api/switcher/config updates separated quota_threshold (5h=0.10) and weekly_quota_threshold (Weekly=0.02)
	r1, err := http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(`{"quota_threshold":0.10,"weekly_quota_threshold":0.02}`))
	if err != nil || r1.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/config failed: %v %v", r1, err)
	}
	var c1 switcher.Config
	_ = json.NewDecoder(r1.Body).Decode(&c1)
	_ = r1.Body.Close()
	if c1.QuotaThreshold != 0.10 || c1.WeeklyQuotaThreshold != 0.02 {
		t.Fatalf("expected 5h=0.10 & Weekly=0.02, got %+v", c1)
	}

	// 2. Partial POST /api/switcher/config with only weekly_quota_threshold=0.01 preserves quota_threshold=0.10
	r2, err := http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(`{"weekly_quota_threshold":0.01}`))
	if err != nil || r2.StatusCode != http.StatusOK {
		t.Fatalf("partial POST /api/switcher/config failed: %v %v", r2, err)
	}
	var c2 switcher.Config
	_ = json.NewDecoder(r2.Body).Decode(&c2)
	_ = r2.Body.Close()
	if c2.QuotaThreshold != 0.10 || c2.WeeklyQuotaThreshold != 0.01 {
		t.Fatalf("expected partial patch to keep 5h=0.10 and update Weekly=0.01, got %+v", c2)
	}

	// 2b. Fractional sub-percent weekly_quota_threshold=0.015 (1.5%) and five_hour_quota_threshold alias are supported
	rFrac, err := http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(`{"five_hour_quota_threshold":0.12,"weekly_quota_threshold":0.015}`))
	if err != nil || rFrac.StatusCode != http.StatusOK {
		t.Fatalf("fractional POST /api/switcher/config failed: %v %v", rFrac, err)
	}
	var cFrac switcher.Config
	_ = json.NewDecoder(rFrac.Body).Decode(&cFrac)
	_ = rFrac.Body.Close()
	if cFrac.QuotaThreshold != 0.12 || cFrac.WeeklyQuotaThreshold != 0.015 {
		t.Fatalf("expected 5h=0.12 & Weekly=0.015 preserved, got %+v", cFrac)
	}

	// 3. API keeps sub-1% weekly_quota_threshold down to 0.001 (0.1%), and clamps 0 / below-0.1% safely to 0.001!
	for rawPatch, want := range map[string]float64{
		`{"weekly_quota_threshold":0.002}`:  0.002,
		`{"weekly_quota_threshold":0.0005}`: 0.001,
		`{"weekly_quota_threshold":0}`:      0.001,
	} {
		rClamp, _ := http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(rawPatch))
		var cClamp switcher.Config
		_ = json.NewDecoder(rClamp.Body).Decode(&cClamp)
		_ = rClamp.Body.Close()
		if cClamp.WeeklyQuotaThreshold != want {
			t.Fatalf("expected API %s -> %v, got %+v", rawPatch, want, cClamp)
		}
	}
	_, _ = http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(`{"quota_threshold":0.10,"weekly_quota_threshold":0.02}`))

	// 4. Verify /api/status evaluates candidate eligibility strictly by Weekly vs 5h windows across ALL tiers (NOT PRO vs ULTRA)!
	stResp, err := http.Get(ts.URL + "/api/status")
	if err != nil || stResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/status failed: %v %v", stResp, err)
	}
	var st struct {
		Switcher switcher.EngineStatus `json:"switcher"`
	}
	_ = json.NewDecoder(stResp.Body).Decode(&st)
	_ = stResp.Body.Close()
	if st.Switcher.Config.QuotaThreshold != 0.10 || st.Switcher.Config.WeeklyQuotaThreshold != 0.02 {
		t.Fatalf("expected /api/status config 5h=0.10 & Weekly=0.02, got %+v", st.Switcher.Config)
	}
	byEm := map[string]switcher.Candidate{}
	for _, a := range st.Switcher.Accounts {
		byEm[a.Email] = a
	}
	if !byEm["standby.ultra.lowwk@example.com"].Eligible {
		t.Fatalf("expected standby ULTRA (Weekly=8.5%%>2%%, 5h=95%%>10%%) to be Eligible=true, got %+v", byEm["standby.ultra.lowwk@example.com"])
	}
	if !byEm["standby.pro.lowwk@example.com"].Eligible {
		t.Fatalf("expected standby PRO (Weekly=8.5%%>2%%, 5h=95%%>10%%) to ALSO be Eligible=true (window-based, not tier-based!), got %+v", byEm["standby.pro.lowwk@example.com"])
	}
	if byEm["standby.pro.low5h@example.com"].Eligible || byEm["standby.pro.low5h@example.com"].SkipReason != "below_threshold" {
		t.Fatalf("expected standby PRO with 5h=8.5%% (<=10%%) to be below_threshold even with Weekly=82%%, got %+v", byEm["standby.pro.low5h@example.com"])
	}
	if byEm["standby.pro.exhaustedwk@example.com"].Eligible || byEm["standby.pro.exhaustedwk@example.com"].SkipReason != "below_threshold" {
		t.Fatalf("expected standby PRO with Weekly=1.5%% (<=2%%) to be below_threshold even with 5h=95%%, got %+v", byEm["standby.pro.exhaustedwk@example.com"])
	}

	// 5. Control Center HTML exposes separated Quota Giờ (5h) & Quota Tuần controls, window-specific low-quota badges,
	// 1-decimal sub-15% formatting, and ZERO tier-split threshold controls!
	uiResp, err := http.Get(ts.URL + "/")
	if err != nil || uiResp.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v", err)
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(uiResp.Body)
	_ = uiResp.Body.Close()
	html := buf.String()
	for _, want := range []string{
		`id="cfgThresholdPct"`,
		`id="cfgWeeklyThresholdPct"`,
		`id="btnWeeklyThrDec"`,
		`id="btnWeeklyThrInc"`,
		`stepWeeklyThreshold(`,
		`weekly_quota_threshold:`,
		`Giờ (5h)`,
		`Tuần ≤`,
		`Chạm ngưỡng Tuần`,
		`Chạm ngưỡng 5h`,
		`function roundPctInput(`,
		`function formatQuotaPct(`,
		`function quotaPctValue(`,
		`.toFixed(1)`,
		`formatQuotaPct(acc.weekly_fraction`,
		`configEditSeq`,
		`clampWeeklyThresholdInput(false)`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("expected Control Center HTML to contain %q", want)
		}
	}
	for _, forbidden := range []string{
		`cfgUltraThresholdPct`,
		`ultra_quota_threshold`,
		`setUltraThresholdPreset`,
		`● PRO ≤`,
		`✦ ULTRA ≤`,
		`quota_pool_mode: 'auto'`,
		`auto_prime_timers: true`,
	} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("expected obsolete tier-split UI string %q to be completely removed from Control Center HTML", forbidden)
		}
	}
}

func findHeadlessChromiumBinary() string {
	var edgeCandidates, chromeCandidates []string
	for _, envName := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		if base := strings.TrimSpace(os.Getenv(envName)); base != "" {
			edgeCandidates = append(edgeCandidates,
				filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
			)
			chromeCandidates = append(chromeCandidates,
				filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
			)
		}
	}
	for _, p := range append(edgeCandidates, chromeCandidates...) {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

type miniCDPConn struct {
	conn   net.Conn
	br     *bufio.Reader
	nextID int64
}

func dialMiniCDP(ctx context.Context, wsURL string) (*miniCDPConn, error) {
	u, err := url.Parse(wsURL)
	if err != nil {
		return nil, err
	}
	if _, port, pErr := net.SplitHostPort(u.Host); pErr == nil && strings.TrimSpace(port) == "9222" {
		return nil, fmt.Errorf("refusing to dial live host DevTools port 9222 in test (%s)", wsURL)
	}
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", u.Host)
	if err != nil {
		return nil, err
	}
	var keyBytes [16]byte
	_, _ = rand.Read(keyBytes[:])
	secKey := base64.StdEncoding.EncodeToString(keyBytes[:])
	req := fmt.Sprintf("GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: %s\r\n\r\n",
		u.RequestURI(), u.Host, secKey)
	if _, err := conn.Write([]byte(req)); err != nil {
		_ = conn.Close()
		return nil, err
	}
	br := bufio.NewReaderSize(conn, 256*1024)
	status, err := br.ReadString('\n')
	if err != nil || !strings.Contains(status, "101") {
		_ = conn.Close()
		return nil, fmt.Errorf("ws upgrade failed: %s %v", strings.TrimSpace(status), err)
	}
	sum := sha1.Sum([]byte(secKey + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	_ = base64.StdEncoding.EncodeToString(sum[:])
	for {
		line, hErr := br.ReadString('\n')
		if hErr != nil {
			_ = conn.Close()
			return nil, hErr
		}
		if strings.TrimSpace(line) == "" {
			break
		}
	}
	return &miniCDPConn{conn: conn, br: br}, nil
}

func (c *miniCDPConn) close() {
	if c != nil && c.conn != nil {
		_ = c.conn.Close()
	}
}

func (c *miniCDPConn) call(method string, params map[string]any) (json.RawMessage, error) {
	c.nextID++
	id := c.nextID
	raw, _ := json.Marshal(map[string]any{"id": id, "method": method, "params": params})
	var hdr []byte
	hdr = append(hdr, 0x81)
	n := len(raw)
	switch {
	case n < 126:
		hdr = append(hdr, 0x80|byte(n))
	case n <= 65535:
		hdr = append(hdr, 0x80|126, byte(n>>8), byte(n))
	default:
		hdr = append(hdr, 0x80|127, 0, 0, 0, 0, byte(n>>24), byte(n>>16), byte(n>>8), byte(n))
	}
	var mask [4]byte
	_, _ = rand.Read(mask[:])
	hdr = append(hdr, mask[:]...)
	masked := make([]byte, n)
	for i := range raw {
		masked[i] = raw[i] ^ mask[i%4]
	}
	_ = c.conn.SetDeadline(time.Now().Add(10 * time.Second))
	defer c.conn.SetDeadline(time.Time{})
	if _, err := c.conn.Write(hdr); err != nil {
		return nil, err
	}
	if _, err := c.conn.Write(masked); err != nil {
		return nil, err
	}
	for {
		fh := make([]byte, 2)
		if _, err := io.ReadFull(c.br, fh); err != nil {
			return nil, err
		}
		opcode := fh[0] & 0x0F
		isMasked := (fh[1] & 0x80) != 0
		length := uint64(fh[1] & 0x7F)
		if length == 126 {
			ext := make([]byte, 2)
			if _, err := io.ReadFull(c.br, ext); err != nil {
				return nil, err
			}
			length = uint64(binary.BigEndian.Uint16(ext))
		} else if length == 127 {
			ext := make([]byte, 8)
			if _, err := io.ReadFull(c.br, ext); err != nil {
				return nil, err
			}
			length = binary.BigEndian.Uint64(ext)
		}
		var skey [4]byte
		if isMasked {
			if _, err := io.ReadFull(c.br, skey[:]); err != nil {
				return nil, err
			}
		}
		payload := make([]byte, length)
		if _, err := io.ReadFull(c.br, payload); err != nil {
			return nil, err
		}
		if isMasked {
			for i := range payload {
				payload[i] ^= skey[i%4]
			}
		}
		if opcode == 0x8 {
			return nil, io.EOF
		}
		if opcode != 0x1 {
			continue
		}
		var msg struct {
			ID     int64           `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(payload, &msg) == nil && msg.ID == id {
			if msg.Error != nil {
				return nil, fmt.Errorf("cdp %s: %s", method, msg.Error.Message)
			}
			return msg.Result, nil
		}
	}
}

func (c *miniCDPConn) evalJSON(expr string, out any) error {
	res, err := c.call("Runtime.evaluate", map[string]any{
		"expression":    fmt.Sprintf("(async () => { %s })().then(v => JSON.stringify(v))", expr),
		"awaitPromise":  true,
		"returnByValue": true,
	})
	if err != nil {
		return err
	}
	var wrap struct {
		Result struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		} `json:"result"`
		ExceptionDetails *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails"`
	}
	if err := json.Unmarshal(res, &wrap); err != nil {
		return err
	}
	if wrap.ExceptionDetails != nil {
		return fmt.Errorf("js exception: %s", wrap.ExceptionDetails.Text)
	}
	if out == nil || wrap.Result.Value == "" {
		return nil
	}
	return json.Unmarshal([]byte(wrap.Result.Value), out)
}

func TestControlCenterUI_HeadlessChromiumDOM_PresetsSteppersRaceAndViewportWrap(t *testing.T) {
	browserBin := findHeadlessChromiumBinary()
	if browserBin == "" {
		t.Skip("headless Chromium/Edge binary not found on host; skipping live browser DOM E2E test")
	}

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, acc := range []struct{ email, tier string }{
		{"active.ultra@example.com", "ULTRA"},
		{"standby.ultra.lowwk@example.com", "ULTRA"},
		{"standby.pro.lowwk@example.com", "PRO"},
		{"standby.pro.low5h@example.com", "PRO"},
		{"standby.pro.exhaustedwk@example.com", "PRO"},
	} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: acc.email, AccessToken: "tok-" + acc.email, RefreshToken: "rt-" + acc.email,
			Expiry: time.Now().Add(time.Hour), Tier: acc.tier, Status: "on",
		})
	}
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "switcher_config.json"))
	initCfg := cfgStore.Get()
	initCfg.QuotaThreshold = 0.10       // Giờ (5h) <= 10%
	initCfg.WeeklyQuotaThreshold = 0.02 // Tuần <= 2%
	initCfg.QuotaPoolMode = switcher.PoolModeGemini
	initCfg.AutoPrimeTimers = false
	initCfg.PreWarm5hCount = 4
	_, _ = cfgStore.Update(initCfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{Email: "active.ultra@example.com", Tier: "ULTRA", ProjectID: "p", WeeklyFraction: 0.0521, FiveHourFraction: 0.8671})
	qs.Set(switcher.AccountQuota{Email: "standby.ultra.lowwk@example.com", Tier: "ULTRA", ProjectID: "p", WeeklyFraction: 0.085, FiveHourFraction: 0.95})
	qs.Set(switcher.AccountQuota{Email: "standby.pro.lowwk@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.085, FiveHourFraction: 0.95})
	qs.Set(switcher.AccountQuota{Email: "standby.pro.low5h@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.82, FiveHourFraction: 0.085})
	qs.Set(switcher.AccountQuota{Email: "standby.pro.exhaustedwk@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.015, FiveHourFraction: 0.95})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "active.ultra@example.com", ActiveModelPool: "gemini"}
		},
	})

	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	baseHandler := appSrv.Handler()

	var configDelayMs atomic.Int64
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/api/switcher/config" {
			if d := configDelayMs.Load(); d > 0 {
				time.Sleep(time.Duration(d) * time.Millisecond)
			}
		}
		baseHandler.ServeHTTP(w, r)
	}))
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	userDataDir, err := os.MkdirTemp("", "agy-headless-dom-*")
	if err != nil {
		t.Fatalf("create headless profile dir: %v", err)
	}
	var cdp *miniCDPConn
	// Use --remote-debugging-port=0 and read <userDataDir>/DevToolsActivePort so the OS atomically assigns
	// an isolated port strictly to our spawned child browser (zero port-allocation TOCTOU and never port 9222).
	cmd := exec.CommandContext(ctx, browserBin,
		"--headless=new",
		"--disable-gpu",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-extensions",
		"--disable-background-networking",
		"--disable-sync",
		"--window-size=1120,820",
		"--remote-debugging-port=0",
		"--user-data-dir="+userDataDir,
		ts.URL+"/",
	)
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(userDataDir)
		t.Fatalf("launch headless chromium: %v", err)
	}
	defer func() {
		if cdp != nil {
			_, _ = cdp.call("Browser.close", map[string]any{})
			cdp.close()
		}
		if cmd.Process != nil {
			_ = exec.Command("taskkill", "/F", "/T", "/PID", fmt.Sprintf("%d", cmd.Process.Pid)).Run()
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
		for i := 0; i < 15; i++ {
			if os.RemoveAll(userDataDir) == nil {
				break
			}
			time.Sleep(80 * time.Millisecond)
		}
	}()

	dtPortFile := filepath.Join(userDataDir, "DevToolsActivePort")
	var cdpPort int
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if raw, rErr := os.ReadFile(dtPortFile); rErr == nil {
			lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
			if len(lines) >= 1 {
				if p, pErr := strconv.Atoi(strings.TrimSpace(lines[0])); pErr == nil && p > 0 {
					cdpPort = p
					break
				}
			}
		}
		time.Sleep(80 * time.Millisecond)
	}
	if cdpPort == 0 || cdpPort == 9222 {
		t.Fatalf("failed to read isolated non-9222 DevToolsActivePort from %s: got %d", dtPortFile, cdpPort)
	}

	var pageWS string
	for time.Now().Before(deadline) {
		resp, gErr := http.Get(fmt.Sprintf("http://127.0.0.1:%d/json/list", cdpPort))
		if gErr == nil {
			var targets []struct {
				Type string `json:"type"`
				URL  string `json:"url"`
				WS   string `json:"webSocketDebuggerUrl"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&targets)
			_ = resp.Body.Close()
			for _, tg := range targets {
				if tg.Type == "page" && strings.HasPrefix(tg.URL, ts.URL) && tg.WS != "" {
					pageWS = tg.WS
					break
				}
			}
			if pageWS != "" {
				break
			}
		}
		time.Sleep(80 * time.Millisecond)
	}
	if pageWS == "" {
		t.Fatalf("timed out waiting for headless Chromium page target on port %d", cdpPort)
	}

	cdp, err = dialMiniCDP(ctx, pageWS)
	if err != nil {
		t.Fatalf("dialMiniCDP: %v", err)
	}

	// Wait for initial refreshStatus() to populate #accountsTbody with all 5 accounts
	var initDOM struct {
		FhVal      string `json:"fhVal"`
		WkVal      string `json:"wkVal"`
		ActivePill string `json:"activePill"`
		TableText  string `json:"tableText"`
		Overflow   bool   `json:"overflow"`
	}
	for attempt := 0; attempt < 40; attempt++ {
		_ = cdp.evalJSON(`
			const rows = document.querySelectorAll('#accountsTbody tr');
			if (rows.length < 5) return { fhVal: '', wkVal: '', activePill: '', tableText: '', overflow: false };
			return {
				fhVal: document.getElementById('cfgThresholdPct').value,
				wkVal: document.getElementById('cfgWeeklyThresholdPct').value,
				activePill: document.getElementById('activeQuotaPills').innerText,
				tableText: document.getElementById('accountsTbody').innerText,
				overflow: document.documentElement.scrollWidth > window.innerWidth + 1
			};
		`, &initDOM)
		if initDOM.TableText != "" {
			break
		}
		time.Sleep(80 * time.Millisecond)
	}
	if initDOM.FhVal != "10" || initDOM.WkVal != "2" {
		t.Fatalf("expected live DOM inputs fh=10 & wk=2, got %+v", initDOM)
	}
	if initDOM.Overflow {
		t.Fatalf("expected zero horizontal overflow at 1120px viewport")
	}
	if !strings.Contains(initDOM.ActivePill, "Tuần 5.2%") || !strings.Contains(initDOM.ActivePill, "Giờ (5h) 86.7%") {
		t.Fatalf("expected active pill to show 1-decimal 'Tuần 5.2%%' and 'Giờ (5h) 86.7%%', got %q", initDOM.ActivePill)
	}
	for _, wantBadge := range []string{"Chạm ngưỡng 5h (Gemini)", "Chạm ngưỡng Tuần (Gemini)"} {
		if !strings.Contains(initDOM.TableText, wantBadge) {
			t.Fatalf("expected rendered table DOM to contain %q, got:\n%s", wantBadge, initDOM.TableText)
		}
	}

	// Verify narrow viewport (<720px: 680x820) flex-wrap layout of .cfg-param-bar without horizontal clipping
	_, err = cdp.call("Emulation.setDeviceMetricsOverride", map[string]any{
		"width": 680, "height": 820, "deviceScaleFactor": 1, "mobile": false,
	})
	if err != nil {
		t.Fatalf("setDeviceMetricsOverride(680x820): %v", err)
	}
	var wrapCheck struct {
		Wrapped    bool    `json:"wrapped"`
		Clipped    bool    `json:"clipped"`
		BarRight   float64 `json:"barRight"`
		WkRight    float64 `json:"wkRight"`
	}
	if err := cdp.evalJSON(`
		const bar = document.querySelector('.cfg-param-bar').getBoundingClientRect();
		const fh = document.getElementById('thresholdControlGroup').getBoundingClientRect();
		const wk = document.getElementById('weeklyThresholdControlGroup').getBoundingClientRect();
		return {
			wrapped: wk.top > fh.top + 4 || fh.top > bar.top + 24,
			clipped: wk.right > bar.right + 2 || fh.right > bar.right + 2,
			barRight: bar.right,
			wkRight: wk.right
		};
	`, &wrapCheck); err != nil {
		t.Fatalf("eval wrapCheck: %v", err)
	}
	if wrapCheck.Clipped {
		t.Fatalf("expected .cfg-param-bar controls to fit cleanly at 680px without horizontal clipping, got %+v", wrapCheck)
	}
	_, _ = cdp.call("Emulation.clearDeviceMetricsOverride", map[string]any{})

	// Click stepper buttons in real DOM: #btnThrInc (+2%) & #btnWeeklyThrDec (-1%)
	var afterSteppers struct {
		SaveBadge string  `json:"saveBadge"`
		FhVal     float64 `json:"fhVal"`
		WkVal     float64 `json:"wkVal"`
	}
	if err := cdp.evalJSON(`
		return new Promise(resolve => {
			document.getElementById('cfgThresholdPct').value = '13';
			document.getElementById('btnThrInc').click();
			document.getElementById('cfgWeeklyThresholdPct').value = '2';
			document.getElementById('btnWeeklyThrDec').click();
			const check = () => {
				const b = document.getElementById('cfgSaveStateBadge').textContent;
				if (b.includes('15%') && b.includes('1%')) {
					resolve({
						saveBadge: b,
						fhVal: parseFloat(document.getElementById('cfgThresholdPct').value),
						wkVal: parseFloat(document.getElementById('cfgWeeklyThresholdPct').value)
					});
				} else {
					setTimeout(check, 30);
				}
			};
			check();
		});
	`, &afterSteppers); err != nil {
		t.Fatalf("stepper click DOM eval failed: %v", err)
	}
	if afterSteppers.FhVal != 15 || afterSteppers.WkVal != 1 {
		t.Fatalf("expected 15%% 5h & 1%% Weekly values after stepper clicks, got %+v", afterSteppers)
	}
	gotCfg := cfgStore.Get()
	if math.Abs(gotCfg.QuotaThreshold-0.15) > 1e-9 || math.Abs(gotCfg.WeeklyQuotaThreshold-0.01) > 1e-9 {
		t.Fatalf("expected persisted config 5h=0.15 & Weekly=0.01 after DOM preset clicks, got %+v", gotCfg)
	}
	if gotCfg.QuotaPoolMode != switcher.PoolModeGemini || gotCfg.AutoPrimeTimers != false || gotCfg.PreWarm5hCount != 4 {
		t.Fatalf("UI saveSwitcherConfig clobbered non-UI config fields! expected pool=gemini auto_prime=false pre_warm=4, got %+v", gotCfg)
	}

	// Test rapid stepper clicks across in-flight POST /api/switcher/config latency (1% -> 2% -> 3%)
	configDelayMs.Store(170)
	var finalWkVal string
	if err := cdp.evalJSON(`
		return new Promise(resolve => {
			const btn = document.getElementById('btnWeeklyThrInc');
			btn.click(); // 1% -> 2% (schedules save after 120ms; at 145ms POST #1 is in-flight inside 170ms server handler)
			setTimeout(() => {
				btn.click(); // 2% -> 3% WHILE POST #1 is still in-flight!
				setTimeout(() => {
					resolve(document.getElementById('cfgWeeklyThresholdPct').value);
				}, 550);
			}, 145);
		});
	`, &finalWkVal); err != nil {
		t.Fatalf("rapid stepper DOM eval failed: %v", err)
	}
	configDelayMs.Store(0)
	if finalWkVal != "3" || math.Abs(cfgStore.Get().WeeklyQuotaThreshold-0.03) > 1e-9 {
		t.Fatalf("expected rapid in-flight stepper clicks (1%%->2%%->3%%) to settle cleanly at 3%% (0.03), got DOM=%q server=%v",
			finalWkVal, cfgStore.Get().WeeklyQuotaThreshold)
	}
}

func TestServer_UISyncStatusAndSystrayStatusEndpoints_AndOutOfSyncWaitResync(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	flowMgr := oauthflow.NewManager(oauthflow.Config{ClientID: "cid", ClientSecret: "sec"})
	defer flowMgr.CancelPending()

	uiHub := uisync.NewHub()
	uiHub.SeedEmail("seeded@example.com")
	bridgeMgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:     filepath.Join(tmp, "missing-app.asar"),
		IsAppRunning: func() bool { return true },
	})
	fakeTray := &fakeTrayController{windowExists: true, windowVisible: false}

	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetUISync(uiHub, bridgeMgr)
	appSrv.SetSystrayController(fakeTray)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. GET /api/systray/status returns 200 JSON with systray runtime state
	trResp, err := http.Get(ts.URL + "/api/systray/status")
	if err != nil {
		t.Fatalf("GET /api/systray/status err: %v", err)
	}
	defer trResp.Body.Close()
	if trResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK from /api/systray/status, got %d", trResp.StatusCode)
	}
	var trSt systray.Status
	if err := json.NewDecoder(trResp.Body).Decode(&trSt); err != nil {
		t.Fatalf("decode /api/systray/status: %v", err)
	}
	if !trSt.Supported || !trSt.Running || !trSt.WindowExists {
		t.Fatalf("expected healthy systray status, got %+v", trSt)
	}

	// 2. GET /api/ui-sync/status returns 200 JSON with V2 bridge marker, monotonic seq, and seeded email
	uiResp, err := http.Get(ts.URL + "/api/ui-sync/status")
	if err != nil {
		t.Fatalf("GET /api/ui-sync/status err: %v", err)
	}
	defer uiResp.Body.Close()
	if uiResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK from /api/ui-sync/status, got %d", uiResp.StatusCode)
	}
	var uiSt struct {
		State        string `json:"state"`
		Seq          uint64 `json:"seq"`
		Email        string `json:"email"`
		BridgeMarker string `json:"bridge_marker"`
	}
	if err := json.NewDecoder(uiResp.Body).Decode(&uiSt); err != nil {
		t.Fatalf("decode /api/ui-sync/status: %v", err)
	}
	if uiSt.Seq == 0 || uiSt.Email != "seeded@example.com" || uiSt.BridgeMarker != uisync.BridgeMarker {
		t.Fatalf("unexpected /api/ui-sync/status payload: %+v", uiSt)
	}

	// 3. Fast focus/interval pre-sync poll GET /api/ui-sync/wait?since=0&timeout_ms=150 returns immediately (<100ms)
	t0 := time.Now()
	wResp, err := http.Get(ts.URL + "/api/ui-sync/wait?since=0&timeout_ms=150")
	if err != nil || wResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/ui-sync/wait failed: %v %v", wResp, err)
	}
	var ev uisync.SyncEvent
	_ = json.NewDecoder(wResp.Body).Decode(&ev)
	_ = wResp.Body.Close()
	if time.Since(t0) > 120*time.Millisecond || ev.Email != "seeded@example.com" || ev.Seq != uiSt.Seq || ev.ObserverVersion != uisync.ObserverVersion {
		t.Fatalf("expected instant (<120ms) seeded wait response with observer_ver=%d, took %v ev=%+v", uisync.ObserverVersion, time.Since(t0), ev)
	}

	// 4. GET /api/ui-sync/observer.js serves live version-idempotent main-world observer script with no-store headers
	obsResp, err := http.Get(ts.URL + "/api/ui-sync/observer.js")
	if err != nil || obsResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/ui-sync/observer.js failed: %v %v", obsResp, err)
	}
	obsBytes, _ := io.ReadAll(obsResp.Body)
	_ = obsResp.Body.Close()
	if !strings.Contains(obsResp.Header.Get("Content-Type"), "javascript") || obsResp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected /api/ui-sync/observer.js headers: %v", obsResp.Header)
	}
	if string(obsBytes) != uisync.RenderMainWorldObserverJS() {
		t.Fatalf("expected /api/ui-sync/observer.js body to match RenderMainWorldObserverJS")
	}
}

func TestServer_PerTierTogglesConfigEvacuationAndUI(t *testing.T) {
	var mu sync.Mutex
	activeEmail := "pro@example.com"

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, acc := range []struct{ email, tier string }{
		{"pro@example.com", "PRO"},
		{"ultra@example.com", "ULTRA"},
		{"trial@example.com", "PRO_TRIAL"},
		{"free@example.com", "FREE"},
	} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: acc.email, AccessToken: "tok-" + acc.email, RefreshToken: "rt-" + acc.email,
			Expiry: time.Now().Add(time.Hour), Tier: acc.tier, Status: "on",
		})
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	_, _ = cfgStore.Modify(func(cur switcher.Config) switcher.Config {
		cur.PreferUltra = false
		return cur
	})
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{Email: "pro@example.com", Tier: "PRO", WeeklyFraction: 0.90, FiveHourFraction: 0.90})
	qs.Set(switcher.AccountQuota{Email: "ultra@example.com", Tier: "ULTRA", WeeklyFraction: 0.95, FiveHourFraction: 0.95})
	qs.Set(switcher.AccountQuota{Email: "trial@example.com", Tier: "PRO_TRIAL", WeeklyFraction: 0.92, FiveHourFraction: 0.92})
	qs.Set(switcher.AccountQuota{Email: "free@example.com", Tier: "FREE", WeeklyFraction: 0.88, FiveHourFraction: 0.88})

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

	// 1. Control Center HTML includes all 4 per-tier toggle inputs and disabled-tier badge text
	respUI, err := http.Get(ts.URL + "/")
	if err != nil || respUI.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v", err)
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(respUI.Body)
	_ = respUI.Body.Close()
	html := buf.String()
	for _, needle := range []string{`id="cfgAllowUltra"`, `id="cfgAllowPro"`, `id="cfgAllowPlus"`, `id="cfgAllowTrial"`, `id="cfgAllowFree"`, `tier_disabled`, `Đã tắt gói`} {
		if !strings.Contains(html, needle) {
			t.Fatalf("expected %q in Control Center HTML", needle)
		}
	}

	// 2. GET /api/status reports all 4 tiers enabled by default and free@example.com Eligible=true!
	stResp, err := http.Get(ts.URL + "/api/status")
	if err != nil || stResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/status failed: %v", err)
	}
	var stPayload struct {
		Switcher struct {
			Config   switcher.Config      `json:"config"`
			Accounts []switcher.Candidate `json:"accounts"`
		} `json:"switcher"`
	}
	_ = json.NewDecoder(stResp.Body).Decode(&stPayload)
	_ = stResp.Body.Close()
	if !stPayload.Switcher.Config.AllowUltra || !stPayload.Switcher.Config.AllowPro || !stPayload.Switcher.Config.AllowTrial || !stPayload.Switcher.Config.AllowFree {
		t.Fatalf("expected all 4 tiers enabled by default in /api/status, got %+v", stPayload.Switcher.Config)
	}
	foundFreeEligible := false
	for _, a := range stPayload.Switcher.Accounts {
		if a.Email == "free@example.com" && a.Eligible {
			foundFreeEligible = true
		}
	}
	if !foundFreeEligible {
		t.Fatalf("expected free@example.com Eligible=true in /api/status, got %+v", stPayload.Switcher.Accounts)
	}

	// 3. POST /api/switcher/config disabling ULTRA, PRO, PLUS, and TRIAL (leaving ONLY FREE enabled) immediately evacuates active pro@example.com onto free@example.com!
	patchRes, err := http.Post(ts.URL+"/api/switcher/config", "application/json",
		strings.NewReader(`{"allow_ultra":false,"allow_pro":false,"allow_plus":false,"allow_trial":false,"allow_free":true}`))
	if err != nil || patchRes.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/config failed: %v %v", patchRes, err)
	}
	var updatedCfg switcher.Config
	_ = json.NewDecoder(patchRes.Body).Decode(&updatedCfg)
	_ = patchRes.Body.Close()
	if updatedCfg.AllowUltra || updatedCfg.AllowPro || updatedCfg.AllowPlus || updatedCfg.AllowTrial || !updatedCfg.AllowFree {
		t.Fatalf("unexpected updated config: %+v", updatedCfg)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		cur := activeEmail
		mu.Unlock()
		if cur == "free@example.com" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	mu.Lock()
	curAfterEvac := activeEmail
	mu.Unlock()
	if curAfterEvac != "free@example.com" {
		t.Fatalf("expected disabling PRO/ULTRA/TRIAL to auto-evacuate active session onto free@example.com, got %q", curAfterEvac)
	}

	// 4. Manual switch onto disabled PRO tier returns 400 Bad Request
	swRes, err := http.Post(ts.URL+"/api/switcher/switch", "application/json", strings.NewReader(`{"email":"pro@example.com"}`))
	if err != nil {
		t.Fatalf("POST /api/switcher/switch err: %v", err)
	}
	_ = swRes.Body.Close()
	if swRes.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request switching manually onto disabled PRO tier, got %d", swRes.StatusCode)
	}

	// 5. Disabling all 4 tiers persists all-false and marks all standby accounts tier_disabled
	allOffRes, err := http.Post(ts.URL+"/api/switcher/config", "application/json",
		strings.NewReader(`{"allow_free":false}`))
	if err != nil || allOffRes.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/config all-off failed: %v %v", allOffRes, err)
	}
	_ = json.NewDecoder(allOffRes.Body).Decode(&updatedCfg)
	_ = allOffRes.Body.Close()
	if updatedCfg.AllowUltra || updatedCfg.AllowPro || updatedCfg.AllowPlus || updatedCfg.AllowTrial || updatedCfg.AllowFree {
		t.Fatalf("expected all 5 tiers false when disabled, got %+v", updatedCfg)
	}
	stResp2, _ := http.Get(ts.URL + "/api/status")
	_ = json.NewDecoder(stResp2.Body).Decode(&stPayload)
	_ = stResp2.Body.Close()
	for _, a := range stPayload.Switcher.Accounts {
		if !a.IsActive && (a.Eligible || a.SkipReason != "tier_disabled") {
			t.Fatalf("expected non-active account %s to have SkipReason=tier_disabled when all tiers off, got %+v", a.Email, a)
		}
	}
}

func TestServer_HeadlessChromiumDOM_PerTierTogglesRapidClickScanAndViewport430(t *testing.T) {
	browserBin := findHeadlessChromiumBinary()
	if browserBin == "" {
		t.Skip("headless Chromium/Edge binary not found on host; skipping live browser DOM tier toggle E2E test")
	}

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, acc := range []struct{ email, tier string }{
		{"active.pro@example.com", "PRO"},
		{"standby.ultra@example.com", "ULTRA"},
		{"standby.trial@example.com", "TRIAL"},
		{"standby.free8@example.com", "FREE"},
	} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: acc.email, AccessToken: "tok-" + acc.email, RefreshToken: "rt-" + acc.email,
			Expiry: time.Now().Add(time.Hour), Tier: acc.tier, Status: "on",
		})
	}
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "switcher_config.json"))
	_, _ = cfgStore.Modify(func(cur switcher.Config) switcher.Config {
		cur.QuotaThreshold = 0.10       // Giờ 5h <= 10%
		cur.WeeklyQuotaThreshold = 0.01 // Tuần <= 1%
		cur.PreferUltra = false
		cur.AutoPrimeTimers = false
		return cur
	})

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{Email: "active.pro@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.70, FiveHourFraction: 0.70})
	qs.Set(switcher.AccountQuota{Email: "standby.ultra@example.com", Tier: "ULTRA", ProjectID: "p", WeeklyFraction: 0.90, FiveHourFraction: 0.90})
	qs.Set(switcher.AccountQuota{Email: "standby.trial@example.com", Tier: "TRIAL", ProjectID: "p", WeeklyFraction: 0.85, FiveHourFraction: 0.85})
	// FREE weekly-only account at 8% (< 10% 5h threshold, > 1% Weekly threshold)
	qs.Set(switcher.AccountQuota{Email: "standby.free8@example.com", Tier: "FREE", ProjectID: "p", WeeklyFraction: 0.08, FiveHourFraction: 0.08})

	var mu sync.Mutex
	activeEmail := "active.pro@example.com"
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

	// Configure BrowserScanner with 1 previously-skipped high-signal FREE Gmail profile and 1 403 profile
	writeTestJSON := func(p string, v any) {
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		raw, _ := json.Marshal(v)
		if wErr := os.WriteFile(p, raw, 0o644); wErr != nil {
			t.Fatal(wErr)
		}
	}
	chromeUD := filepath.Join(tmp, "ChromeUD")
	writeTestJSON(filepath.Join(chromeUD, "Local State"), map[string]any{
		"profile": map[string]any{
			"info_cache": map[string]any{
				"Profile 1": map[string]any{"name": "FreeHigh", "user_name": "prev.free@gmail.com"},
				"Profile 2": map[string]any{"name": "Forbid403", "user_name": "forbid.403@gmail.com"},
			},
		},
	})
	for _, pd := range []string{"Profile 1", "Profile 2"} {
		writeTestJSON(filepath.Join(chromeUD, pd, "Preferences"), map[string]any{})
	}
	_ = os.WriteFile(filepath.Join(chromeUD, "Profile 1", "History"),
		[]byte("SQLite format 3 ... https://one.google.com/welcome?g1_landing_page=75&utm_source=gemini ..."), 0o644)
	verdictPath := filepath.Join(tmp, "verdicts.json")
	writeTestJSON(verdictPath, map[string]any{
		"prev.free@gmail.com": map[string]any{
			"verdict":       "skipped_free",
			"detected_tier": "FREE",
			"note":          "Gói FREE — đã tự động bỏ qua, không nạp vào Switcher",
			"checked_at":    time.Now().Add(-time.Hour).UTC(),
		},
		"forbid.403@gmail.com": map[string]any{
			"verdict":       "skipped_forbidden",
			"detected_tier": "403",
			"note":          "403 Không hỗ trợ",
			"checked_at":    time.Now().Add(-time.Hour).UTC(),
		},
	})
	sc := browserscan.NewScanner(browserscan.ScannerConfig{
		Store:     vStore,
		Flow:      flowMgr,
		Quotas:    qs,
		Config:    cfgStore,
		CachePath: verdictPath,
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: chromeUD, IsDefaultUserData: false},
		},
		OpenProfileURL: func(browserscan.BrowserSpec, string, string) error { return nil },
	})
	_, _ = sc.Scan(context.Background())

	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetBrowserScanner(sc)
	baseHandler := appSrv.Handler()

	var configDelayMs atomic.Int64
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/api/switcher/config" {
			if d := configDelayMs.Load(); d > 0 {
				time.Sleep(time.Duration(d) * time.Millisecond)
			}
		}
		baseHandler.ServeHTTP(w, r)
	}))
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 22*time.Second)
	defer cancel()

	userDataDir, err := os.MkdirTemp("", "agy-headless-tier-dom-*")
	if err != nil {
		t.Fatalf("create headless profile dir: %v", err)
	}
	var cdp *miniCDPConn
	cmd := exec.CommandContext(ctx, browserBin,
		"--headless=new",
		"--disable-gpu",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-extensions",
		"--disable-background-networking",
		"--disable-sync",
		"--window-size=1120,820",
		"--remote-debugging-port=0",
		"--user-data-dir="+userDataDir,
		ts.URL+"/",
	)
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(userDataDir)
		t.Fatalf("launch headless chromium: %v", err)
	}
	defer func() {
		if cdp != nil {
			_, _ = cdp.call("Browser.close", map[string]any{})
			cdp.close()
		}
		if cmd.Process != nil {
			_ = exec.Command("taskkill", "/F", "/T", "/PID", fmt.Sprintf("%d", cmd.Process.Pid)).Run()
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
		for i := 0; i < 15; i++ {
			if os.RemoveAll(userDataDir) == nil {
				break
			}
			time.Sleep(80 * time.Millisecond)
		}
	}()

	dtPortFile := filepath.Join(userDataDir, "DevToolsActivePort")
	var cdpPort int
	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		if raw, rErr := os.ReadFile(dtPortFile); rErr == nil {
			lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
			if len(lines) >= 1 {
				if p, pErr := strconv.Atoi(strings.TrimSpace(lines[0])); pErr == nil && p > 0 {
					cdpPort = p
					break
				}
			}
		}
		time.Sleep(80 * time.Millisecond)
	}
	if cdpPort == 0 || cdpPort == 9222 {
		t.Fatalf("failed to read isolated non-9222 DevToolsActivePort from %s: got %d", dtPortFile, cdpPort)
	}

	var pageWS string
	for time.Now().Before(deadline) {
		resp, gErr := http.Get(fmt.Sprintf("http://127.0.0.1:%d/json/list", cdpPort))
		if gErr == nil {
			var targets []struct {
				Type string `json:"type"`
				URL  string `json:"url"`
				WS   string `json:"webSocketDebuggerUrl"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&targets)
			_ = resp.Body.Close()
			for _, tg := range targets {
				if tg.Type == "page" && strings.HasPrefix(tg.URL, ts.URL) && tg.WS != "" {
					pageWS = tg.WS
					break
				}
			}
			if pageWS != "" {
				break
			}
		}
		time.Sleep(80 * time.Millisecond)
	}
	if pageWS == "" {
		t.Fatalf("timed out waiting for headless Chromium page target on port %d", cdpPort)
	}

	cdp, err = dialMiniCDP(ctx, pageWS)
	if err != nil {
		t.Fatalf("dialMiniCDP: %v", err)
	}

	// 1. Verify initial DOM: 1 ULTRA, 1 PRO, 1 TRIAL (raw "TRIAL" alias!), 1 FREE; FREE at 8% Weekly is "✓ Sẵn sàng" (no fake 5h warning);
	// and Browser Scan shows prev.free@gmail.com with "➕ Nạp gói FREE" & #scanCandidateCount == "1"!
	var initSnap struct {
		Ready       bool   `json:"ready"`
		Counts      string `json:"counts"`
		FreeRowText string `json:"freeRowText"`
		TrialRowTxt string `json:"trialRowTxt"`
		ScanCandCnt string `json:"scanCandCnt"`
		ScanTblText string `json:"scanTblText"`
		ProbeDis    bool   `json:"probeDis"`
	}
	for attempt := 0; attempt < 40; attempt++ {
		_ = cdp.evalJSON(`
			const rows = Array.from(document.querySelectorAll('#accountsTbody tr'));
			if (rows.length < 4) return { ready: false };
			if (document.getElementById('toolDrawer') && !document.getElementById('toolDrawer').classList.contains('open')) {
				openToolDrawer('scan');
			}
			const freeRow = rows.find(r => r.innerText.includes('standby.free8@example.com'));
			const trialRow = rows.find(r => r.innerText.includes('standby.trial@example.com'));
			return {
				ready: true,
				counts: ['tierCntUltra','tierCntPro','tierCntTrial','tierCntFree'].map(id => document.getElementById(id).textContent).join(','),
				freeRowText: freeRow ? freeRow.innerText : '',
				trialRowTxt: trialRow ? trialRow.innerText : '',
				scanCandCnt: document.getElementById('scanCandidateCount').textContent,
				scanTblText: document.getElementById('browserScanTbody').innerText,
				probeDis: document.getElementById('btnProbeCandidates').disabled
			};
		`, &initSnap)
		if initSnap.Ready && strings.Contains(initSnap.ScanTblText, "prev.free@gmail.com") {
			break
		}
		time.Sleep(80 * time.Millisecond)
	}
	if initSnap.Counts != "1,1,1,1" {
		t.Fatalf("expected tier counts 1,1,1,1 (including raw TRIAL alias), got %q", initSnap.Counts)
	}
	if !strings.Contains(initSnap.TrialRowTxt, "TRIAL") {
		t.Fatalf("expected raw TRIAL row to render ◐ TRIAL badge, got %q", initSnap.TrialRowTxt)
	}
	if !strings.Contains(initSnap.FreeRowText, "Sẵn sàng") || !strings.Contains(initSnap.FreeRowText, "Chu kỳ Tuần (không chia bình 5h)") || strings.Contains(initSnap.FreeRowText, "Chạm ngưỡng 5h") {
		t.Fatalf("expected FREE 8%% Weekly row to render 'Sẵn sàng' + weekly-only caption without false 5h warning, got:\n%s", initSnap.FreeRowText)
	}
	if initSnap.ScanCandCnt != "1" || initSnap.ProbeDis || !strings.Contains(initSnap.ScanTblText, "➕ Nạp gói FREE") {
		t.Fatalf("expected Browser Scan drawer to surface prev.free@gmail.com with '➕ Nạp gói FREE' and enabled probe button, got %+v", initSnap)
	}

	// 2. Rapidly click all 5 tier toggle chips OFF in sequence while POST /api/switcher/config has 180ms server latency:
	// configSaveQueued MUST coalesce and persist all 5 false without losing rapid clicks, #tierAllOffWarn must become visible,
	// and prev.free@gmail.com must automatically hide from Browser Scan!
	configDelayMs.Store(180)
	if err := cdp.evalJSON(`
		document.getElementById('tileAllowUltra').click();
		document.getElementById('tileAllowPro').click();
		document.getElementById('tileAllowPlus').click();
		document.getElementById('tileAllowTrial').click();
		document.getElementById('tileAllowFree').click();
		return true;
	`, nil); err != nil {
		t.Fatalf("rapid click all 5 tier chips off: %v", err)
	}

	var allOffDOM struct {
		WarnVisible bool   `json:"warnVisible"`
		States      string `json:"states"`
		TableText   string `json:"tableText"`
		ScanCandCnt string `json:"scanCandCnt"`
		ScanTblText string `json:"scanTblText"`
	}
	waitDeadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(waitDeadline) {
		_ = cdp.evalJSON(`
			return {
				warnVisible: document.getElementById('tierAllOffWarn').classList.contains('visible'),
				states: ['ttStateUltra','ttStatePro','ttStatePlus','ttStateTrial','ttStateFree'].map(id => document.getElementById(id).textContent).join(','),
				tableText: document.getElementById('accountsTbody').innerText,
				scanCandCnt: document.getElementById('scanCandidateCount').textContent,
				scanTblText: document.getElementById('browserScanTbody').innerText
			};
		`, &allOffDOM)
		saved := cfgStore.Get()
		if !saved.AllowUltra && !saved.AllowPro && !saved.AllowPlus && !saved.AllowTrial && !saved.AllowFree &&
			allOffDOM.WarnVisible && strings.Contains(allOffDOM.TableText, "Đã tắt gói FREE") &&
			!strings.Contains(allOffDOM.ScanTblText, "prev.free@gmail.com") {
			break
		}
		time.Sleep(80 * time.Millisecond)
	}
	savedAllOff := cfgStore.Get()
	if savedAllOff.AllowUltra || savedAllOff.AllowPro || savedAllOff.AllowPlus || savedAllOff.AllowTrial || savedAllOff.AllowFree {
		t.Fatalf("RAPID CLICK RACE BUG: expected all 5 tiers persisted false in ConfigStore, got %+v", savedAllOff)
	}
	if !allOffDOM.WarnVisible || allOffDOM.States != "✕,✕,✕,✕,✕" {
		t.Fatalf("expected #tierAllOffWarn visible and states ✕,✕,✕,✕,✕, got %+v", allOffDOM)
	}
	if allOffDOM.ScanCandCnt != "0" || strings.Contains(allOffDOM.ScanTblText, "prev.free@gmail.com") {
		t.Fatalf("expected prev.free@gmail.com hidden from Browser Scan when FREE toggled off, got %+v", allOffDOM)
	}

	// 3. Re-enable ONLY FREE (#tileAllowFree.click()) -> active.pro@example.com auto-evacuates onto standby.free8@example.com
	// and fast-polling updates the live DOM active label to standby.free8@example.com!
	configDelayMs.Store(0)
	if err := cdp.evalJSON(`document.getElementById('tileAllowFree').click(); return true;`, nil); err != nil {
		t.Fatalf("click tileAllowFree on: %v", err)
	}
	var afterFreeOn struct {
		ActiveLabel string `json:"activeLabel"`
		ActivePill  string `json:"activePill"`
		WarnVisible bool   `json:"warnVisible"`
	}
	evacDeadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(evacDeadline) {
		_ = cdp.evalJSON(`
			return {
				activeLabel: document.getElementById('activeEmailLabel').textContent,
				activePill: document.getElementById('activeQuotaPills').innerText,
				warnVisible: document.getElementById('tierAllOffWarn').classList.contains('visible')
			};
		`, &afterFreeOn)
		if afterFreeOn.ActiveLabel == "standby.free8@example.com" {
			break
		}
		time.Sleep(80 * time.Millisecond)
	}
	if afterFreeOn.ActiveLabel != "standby.free8@example.com" || afterFreeOn.WarnVisible {
		t.Fatalf("expected active session evacuated onto standby.free8@example.com and warning cleared, got %+v", afterFreeOn)
	}
	if strings.Contains(afterFreeOn.ActivePill, "Giờ (5h)") || !strings.Contains(afterFreeOn.ActivePill, "Tuần 8.0%") {
		t.Fatalf("expected active FREE pill to show 'Tuần 8.0%%' without misleading 'Giờ (5h)', got %q", afterFreeOn.ActivePill)
	}

	// 4. Verify narrow mobile viewport (<480px: 430x820) flex-wrap layout of #tierAllowBar without horizontal clipping
	_, err = cdp.call("Emulation.setDeviceMetricsOverride", map[string]any{
		"width": 430, "height": 820, "deviceScaleFactor": 1, "mobile": false,
	})
	if err != nil {
		t.Fatalf("setDeviceMetricsOverride(430x820): %v", err)
	}
	var tierBarLayout struct {
		Clipped bool `json:"clipped"`
	}
	if err := cdp.evalJSON(`
		const bar = document.getElementById('tierAllowBar').getBoundingClientRect();
		const chips = Array.from(document.querySelectorAll('#tierAllowBar .tier-toggle-chip'));
		const clipped = chips.some(ch => {
			const r = ch.getBoundingClientRect();
			return r.right > bar.right + 2 || r.left < bar.left - 2;
		});
		return { clipped };
	`, &tierBarLayout); err != nil {
		t.Fatalf("evalJSON 430px tierAllowBar layout: %v", err)
	}
	if tierBarLayout.Clipped {
		t.Fatalf("expected zero horizontal chip clipping inside #tierAllowBar at 430px viewport")
	}
}

func TestServer_ManualSwitchSurvivesCallerHTTPClientDisconnectWithoutRollback(t *testing.T) {
	var mu sync.Mutex
	activeEmail := "alpha@example.com"
	writtenEmail := activeEmail

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"alpha@example.com", "beta@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: time.Now().Add(time.Hour), Tier: "PRO", Status: "on",
		})
	}
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	hotSwapEntered := make(chan struct{})
	doneCh := make(chan string, 1)

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:  vStore,
		Config: cfgStore,
		Quotas: qs,
		WriteCredentials: func(c vault.StoredCredential) error {
			mu.Lock()
			writtenEmail = c.Email
			mu.Unlock()
			return nil
		},
		HotSwapLS: func(ctx context.Context, target string) (string, bool, error) {
			select {
			case <-hotSwapEntered:
			default:
				close(hotSwapEntered)
			}
			// Simulate 120ms RAM verification after caller HTTP client disconnects mid-request
			select {
			case <-ctx.Done():
				return "", false, ctx.Err()
			case <-time.After(120 * time.Millisecond):
				mu.Lock()
				activeEmail = target
				mu.Unlock()
				return target, true, nil
			}
		},
		RecycleLSWithReassert: func(ctx context.Context, target string, _ func() error) (string, error) {
			return "", ctx.Err()
		},
		OnHotSwitched: func(target string) {
			select {
			case doneCh <- target:
			default:
			}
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

	reqCtx, cancelCaller := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, ts.URL+"/api/switcher/switch", strings.NewReader(`{"email":"beta@example.com"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	go func() {
		_, _ = http.DefaultClient.Do(req)
	}()

	<-hotSwapEntered
	// Simulate browser reload or canceled tool subprocess closing HTTP socket mid-HotSwap!
	cancelCaller()

	select {
	case switchedTo := <-doneCh:
		if switchedTo != "beta@example.com" {
			t.Fatalf("expected HotSwap committed to beta@example.com, got %q", switchedTo)
		}
	case <-time.After(1500 * time.Millisecond):
		mu.Lock()
		gotWritten := writtenEmail
		gotActive := activeEmail
		mu.Unlock()
		t.Fatalf("expected manual switch to complete despite HTTP client disconnect; got active=%q written=%q", gotActive, gotWritten)
	}
}

func TestServer_ManualSwitchWaitsOnLiveRPCTurnUnlessForced(t *testing.T) {
	var mu sync.Mutex
	activeEmail := "cur@example.com"
	liveAgents := 1

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"cur@example.com", "next@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: time.Now().Add(time.Hour), Tier: "PRO", Status: "on",
		})
	}
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			n := liveAgents
			mu.Unlock()
			return n, 0, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASServerManualForce_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 15 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		IdleGate:         gate,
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
	appSrv.SetIdleGate(gate)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// POST /api/switcher/switch with {"email":"next@example.com","force":true} executes immediately while liveAgents=1!
	resp, err := http.Post(ts.URL+"/api/switcher/switch", "application/json", strings.NewReader(`{"email":"next@example.com","force":true}`))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/switch force=true failed: %v %v", resp, err)
	}
	_ = resp.Body.Close()
	mu.Lock()
	got := activeEmail
	mu.Unlock()
	if got != "next@example.com" {
		t.Fatalf("expected force=true switch to commit immediately, got active=%q", got)
	}
}

func TestServer_UISyncActivateHonorsReleaseDebounceUnderLanguageServerRPC(t *testing.T) {
	var mu sync.Mutex
	liveTurns := 1
	restarted := false

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) {
			return []idlegate.ProcessInfo{{PID: 900, PPID: 1, ExeName: "language_server.exe"}}, nil
		}),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			n := liveTurns
			mu.Unlock()
			return n, 0, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASUISyncDebounceTest_%d`, time.Now().UnixNano()),
		ReleaseDebounce: 300 * time.Millisecond,
		Enabled:         true,
	})
	if err != nil {
		t.Fatalf("NewGate: %v", err)
	}
	defer gate.Close()
	gate.EvaluateOnce() // locks gate while liveTurns == 1

	// Turn drops 1 -> 0, entering the 300ms ReleaseDebounce window (Busy=false, GateLocked=true):
	mu.Lock()
	liveTurns = 0
	mu.Unlock()
	gate.EvaluateOnce()
	if st := gate.Status(); st.Busy || !st.GateLocked {
		t.Fatalf("expected Busy=false GateLocked=true during ReleaseDebounce, got %+v", st)
	}

	uiHub := uisync.NewHub()
	bridgeMgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:   filepath.Join(tmp, "nonexistent", "app.asar"),
		BoosterURL: "http://127.0.0.1:18990",
		RestartUIWindow: func(_ context.Context) error {
			mu.Lock()
			restarted = true
			mu.Unlock()
			return nil
		},
	})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetIdleGate(gate)
	appSrv.SetUISync(uiHub, bridgeMgr)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// Must reject synchronous UI restart while GateLocked holds ReleaseDebounce (protecting subagent handoff gaps)!
	resDebounce, err := http.Post(ts.URL+"/api/ui-sync/activate", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	_ = resDebounce.Body.Close()
	if resDebounce.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 Conflict during ReleaseDebounce window, got %d", resDebounce.StatusCode)
	}

	// Once ReleaseDebounce expires, activation succeeds cleanly!
	time.Sleep(340 * time.Millisecond)
	gate.EvaluateOnce()
	resOK, err := http.Post(ts.URL+"/api/ui-sync/activate", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	_ = resOK.Body.Close()
	if resOK.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK after ReleaseDebounce expired, got %d", resOK.StatusCode)
	}
	mu.Lock()
	gotRestart := restarted
	mu.Unlock()
	if !gotRestart {
		t.Fatal("expected RestartUIWindow to run once ReleaseDebounce unlocked")
	}
}

func TestServer_SwitcherConfigAndToggleAccount_Use25MinuteEvacuationBudget(t *testing.T) {
	type deadlineCapture struct {
		hasDeadline bool
		remaining   time.Duration
		ctxErr      error
		target      string
	}

	setupEnv := func(t *testing.T, activeEmail string, missFirstActiveCheck bool) (http.Handler, *switcher.Engine, <-chan deadlineCapture, <-chan struct{}) {
		t.Helper()
		tmp := t.TempDir()
		vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
		for _, acc := range []struct {
			email string
			tier  string
		}{
			{"free@example.com", "FREE"},
			{"pro@example.com", "PRO"},
			{"backup@example.com", "PRO"},
		} {
			if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
				Email:        acc.email,
				AccessToken:  "tok-" + acc.email,
				RefreshToken: "rt-" + acc.email,
				Expiry:       time.Now().Add(2 * time.Hour),
				Tier:         acc.tier,
				Status:       "on",
			}); err != nil {
				t.Fatalf("SaveAuthenticatedAccount(%s): %v", acc.email, err)
			}
		}

		cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "switcher_config.json"))
		if _, err := cfgStore.Modify(func(c switcher.Config) switcher.Config {
			c.AutoSwitchEnabled = true
			c.AutoPrimeTimers = false
			c.AutoResumeStalled = true
			c.AllowUltra = true
			c.AllowPro = true
			c.AllowTrial = true
			c.AllowFree = true
			return c
		}); err != nil {
			t.Fatalf("cfgStore.Modify: %v", err)
		}

		qs := switcher.NewQuotaStore(filepath.Join(tmp, "quota_log"), "")
		qs.Set(switcher.AccountQuota{Email: "free@example.com", Tier: "FREE", WeeklyFraction: 0.90, FiveHourFraction: 0.90})
		qs.Set(switcher.AccountQuota{Email: "pro@example.com", Tier: "PRO", WeeklyFraction: 0.95, FiveHourFraction: 0.95})
		qs.Set(switcher.AccountQuota{Email: "backup@example.com", Tier: "PRO", WeeklyFraction: 0.92, FiveHourFraction: 0.92})

		var mu sync.Mutex
		curActive := activeEmail
		var queryCalls atomic.Int32
		capturedCh := make(chan deadlineCapture, 4)
		doneCh := make(chan struct{}, 4)

		eng := switcher.NewEngine(switcher.EngineDeps{
			Store:            vStore,
			Config:           cfgStore,
			Quotas:           qs,
			WriteCredentials: func(vault.StoredCredential) error { return nil },
			HotSwapLS: func(ctx context.Context, target string) (string, bool, error) {
				dl, ok := ctx.Deadline()
				capturedCh <- deadlineCapture{
					hasDeadline: ok,
					remaining:   time.Until(dl),
					ctxErr:      ctx.Err(),
					target:      target,
				}
				mu.Lock()
				curActive = target
				mu.Unlock()
				return target, true, nil
			},
			OnHotSwitched: func(string) {
				select {
				case doneCh <- struct{}{}:
				default:
				}
			},
			QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
				n := queryCalls.Add(1)
				if missFirstActiveCheck && n == 1 {
					return nil
				}
				mu.Lock()
				em := curActive
				mu.Unlock()
				return &idlegate.UserQuotaCreditsSummary{Email: em, ActiveModelPool: "gemini"}
			},
		})

		flowMgr := oauthflow.NewManager(oauthflow.Config{})
		t.Cleanup(flowMgr.CancelPending)
		appSrv := server.New(vStore, flowMgr, nil)
		appSrv.SetSwitcherEngine(eng, cfgStore)
		return appSrv.Handler(), eng, capturedCh, doneCh
	}

	t.Run("config_tier_disable_evacuation_uses_25m_deadline", func(t *testing.T) {
		handler, _, capturedCh, doneCh := setupEnv(t, "free@example.com", false)
		ts := httptest.NewServer(handler)
		defer ts.Close()

		resp, err := http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(`{"allow_free":false}`))
		if err != nil {
			t.Fatalf("POST /api/switcher/config: %v", err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
		}

		select {
		case got := <-capturedCh:
			if !got.hasDeadline || got.remaining < 20*time.Minute {
				t.Fatalf("expected >=20m evacuation deadline from /api/switcher/config, got hasDeadline=%v remaining=%v", got.hasDeadline, got.remaining)
			}
			if got.ctxErr != nil {
				t.Fatalf("expected non-cancelled context, got %v", got.ctxErr)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for /api/switcher/config async evacuation")
		}
		select {
		case <-doneCh:
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for async evacuation goroutine completion")
		}
	})

	t.Run("toggle_account_active_off_uses_25m_deadline", func(t *testing.T) {
		handler, _, capturedCh, doneCh := setupEnv(t, "pro@example.com", false)
		ts := httptest.NewServer(handler)
		defer ts.Close()

		resp, err := http.Post(ts.URL+"/api/switcher/toggle-account", "application/json", strings.NewReader(`{"email":"pro@example.com","status":"off"}`))
		if err != nil {
			t.Fatalf("POST /api/switcher/toggle-account: %v", err)
		}
		var body struct {
			EvacuatingActive bool `json:"evacuating_active"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK || !body.EvacuatingActive {
			t.Fatalf("expected 200 OK with evacuating_active=true, got status=%d body=%+v", resp.StatusCode, body)
		}

		select {
		case got := <-capturedCh:
			if !got.hasDeadline || got.remaining < 20*time.Minute {
				t.Fatalf("expected >=20m evacuation deadline from /api/switcher/toggle-account, got hasDeadline=%v remaining=%v", got.hasDeadline, got.remaining)
			}
			if got.ctxErr != nil {
				t.Fatalf("expected non-cancelled context, got %v", got.ctxErr)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for /api/switcher/toggle-account async evacuation")
		}
		select {
		case <-doneCh:
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for async toggle-account goroutine completion")
		}
	})

	t.Run("toggle_account_else_branch_detaches_cancelled_request_ctx_with_25m_deadline", func(t *testing.T) {
		handler, _, capturedCh, _ := setupEnv(t, "pro@example.com", true)

		reqCtx, cancelReq := context.WithCancel(context.Background())
		cancelReq() // Simulate HTTP client disconnect before/during fallback evacuation

		req := httptest.NewRequest(http.MethodPost, "/api/switcher/toggle-account", strings.NewReader(`{"email":"pro@example.com","status":"off"}`)).WithContext(reqCtx)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
		}
		var body struct {
			EvacuatingActive bool `json:"evacuating_active"`
		}
		_ = json.NewDecoder(rec.Body).Decode(&body)
		if body.EvacuatingActive {
			t.Fatalf("expected evacuating_active=false on else branch when initial IsActiveEmail missed active account")
		}

		select {
		case got := <-capturedCh:
			if got.ctxErr != nil {
				t.Fatalf("expected else branch to detach cancelled request context via context.WithoutCancel, got ctxErr=%v", got.ctxErr)
			}
			if !got.hasDeadline || got.remaining < 20*time.Minute {
				t.Fatalf("expected >=20m evacuation deadline on else branch, got hasDeadline=%v remaining=%v", got.hasDeadline, got.remaining)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("expected else branch to run EvacuateIfActiveDisabled")
		}
	})
}

func TestServer_MinimalistControlCenterUI(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "active@example.com", AccessToken: "tok-a", RefreshToken: "rt-a",
		Expiry: time.Now().Add(time.Hour), Tier: "ULTRA", Status: "on",
	})
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{Email: "active@example.com", Tier: "ULTRA", WeeklyFraction: 0.88, FiveHourFraction: 0.95})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "active@example.com", ActiveModelPool: "gemini"}
		},
	})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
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

	// Static structural assertions across all 4 simplified areas (AC-1..AC-4)
	for _, mustContain := range []string{
		`id="btnAddAccountDrawer"`,
		`Thêm tài khoản`,
		`⚡ Đổi ngay`,
		`🔄 Làm mới`,
		`class="sys-strip"`,
		`Cùng Win`,
	} {
		if !strings.Contains(html, mustContain) {
			t.Fatalf("expected minimalist Control Center HTML to contain %q", mustContain)
		}
	}
	for _, mustNotContain := range []string{
		`class="preset-chip"`,
		`class="st-sub"`,
		`Điều phối tài khoản Antigravity tự động · Đổi mượt không ngắt phiên làm việc`,
		`⚡ Chuyển thông minh ngay`,
	} {
		if strings.Contains(html, mustNotContain) {
			t.Fatalf("expected cluttered UI element/copy %q removed from minimalist Control Center HTML", mustNotContain)
		}
	}

	browserBin := findHeadlessChromiumBinary()
	if browserBin == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	userDataDir, err := os.MkdirTemp("", "agy-minimalist-ui-dom-*")
	if err != nil {
		t.Fatal(err)
	}
	var cdp *miniCDPConn
	cmd := exec.CommandContext(ctx, browserBin,
		"--headless=new", "--disable-gpu", "--no-first-run", "--no-default-browser-check",
		"--disable-extensions", "--window-size=1180,820", "--remote-debugging-port=0",
		"--user-data-dir="+userDataDir, ts.URL+"/",
	)
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(userDataDir)
		t.Fatalf("launch headless browser: %v", err)
	}
	defer func() {
		if cdp != nil {
			_, _ = cdp.call("Browser.close", map[string]any{})
			cdp.close()
		}
		if cmd.Process != nil {
			_ = exec.Command("taskkill", "/F", "/T", "/PID", fmt.Sprintf("%d", cmd.Process.Pid)).Run()
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
		for i := 0; i < 12; i++ {
			if os.RemoveAll(userDataDir) == nil {
				break
			}
			time.Sleep(60 * time.Millisecond)
		}
	}()

	dtPortFile := filepath.Join(userDataDir, "DevToolsActivePort")
	var cdpPort int
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if raw, rErr := os.ReadFile(dtPortFile); rErr == nil {
			lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
			if len(lines) >= 1 {
				if p, pErr := strconv.Atoi(strings.TrimSpace(lines[0])); pErr == nil && p > 0 {
					cdpPort = p
					break
				}
			}
		}
		time.Sleep(60 * time.Millisecond)
	}
	if cdpPort == 0 {
		t.Fatalf("missing DevToolsActivePort")
	}
	var pageWS string
	for time.Now().Before(deadline) {
		r, gErr := http.Get(fmt.Sprintf("http://127.0.0.1:%d/json/list", cdpPort))
		if gErr == nil {
			var targets []struct {
				Type string `json:"type"`
				URL  string `json:"url"`
				WS   string `json:"webSocketDebuggerUrl"`
			}
			_ = json.NewDecoder(r.Body).Decode(&targets)
			_ = r.Body.Close()
			for _, tg := range targets {
				if tg.Type == "page" && strings.HasPrefix(tg.URL, ts.URL) && tg.WS != "" {
					pageWS = tg.WS
					break
				}
			}
			if pageWS != "" {
				break
			}
		}
		time.Sleep(60 * time.Millisecond)
	}
	cdp, err = dialMiniCDP(ctx, pageWS)
	if err != nil {
		t.Fatalf("dialMiniCDP: %v", err)
	}

	var domCheck struct {
		PresetCount       int    `json:"presetCount"`
		SubCopyCount      int    `json:"subCopyCount"`
		TabsInsideDrawer  bool   `json:"tabsInsideDrawer"`
		SaveOpacityIdle   string `json:"saveOpacityIdle"`
		TtStateDisplay    string `json:"ttStateDisplay"`
		DrawerOpenedOAuth bool   `json:"drawerOpenedOAuth"`
		SwitchedToImport  bool   `json:"switchedToImport"`
		NoHorizOverflow   bool   `json:"noHorizOverflow"`
		AutoResumeHidden  bool   `json:"autoResumeHidden"`
		ThreeTilesOneRow  bool   `json:"threeTilesOneRow"`
	}
	for i := 0; i < 35; i++ {
		_ = cdp.evalJSON(`
			if (typeof toggleAddAccountDrawer !== 'function' || document.readyState !== 'complete') {
				return { tabsInsideDrawer: false };
			}
			const drawer = document.getElementById('toolDrawer');
			const saveEl = document.getElementById('cfgSaveStateBadge');
			const ttEl = document.getElementById('ttStateUltra');
			const arTile = document.getElementById('tileAutoResume');
			const t1 = document.getElementById('tileAutoSwitch').getBoundingClientRect();
			const t3 = document.getElementById('tileLastMileDrain').getBoundingClientRect();
			const addBtn = document.getElementById('btnAddAccountDrawer');
			const idleOpacity = saveEl ? getComputedStyle(saveEl).opacity : '1';
			if (addBtn && !drawer.classList.contains('open')) addBtn.click();
			const openedOAuth = drawer.classList.contains('open') && document.getElementById('drawerOAuth').classList.contains('active');
			document.getElementById('tabBtnImport').click();
			const switchedImport = document.getElementById('drawerImport').classList.contains('active');
			return {
				presetCount: document.querySelectorAll('.preset-chip').length,
				subCopyCount: document.querySelectorAll('.st-sub').length,
				tabsInsideDrawer: !!(drawer && drawer.contains(document.getElementById('tabBtnOAuth')) && drawer.contains(document.getElementById('tabBtnImport')) && drawer.contains(document.getElementById('tabBtnScan'))),
				saveOpacityIdle: idleOpacity,
				ttStateDisplay: ttEl ? getComputedStyle(ttEl).display : '',
				drawerOpenedOAuth: openedOAuth,
				switchedToImport: switchedImport,
				noHorizOverflow: document.documentElement.scrollWidth <= document.documentElement.clientWidth + 2,
				autoResumeHidden: !arTile || getComputedStyle(arTile).display === 'none',
				threeTilesOneRow: Math.abs(t1.top - t3.top) < 4
			};
		`, &domCheck)
		if domCheck.TabsInsideDrawer {
			break
		}
		time.Sleep(60 * time.Millisecond)
	}
	if domCheck.PresetCount != 0 || domCheck.SubCopyCount != 0 {
		t.Fatalf("expected 0 preset-chip and 0 st-sub elements, got %+v", domCheck)
	}
	if !domCheck.AutoResumeHidden || !domCheck.ThreeTilesOneRow {
		t.Fatalf("expected #tileAutoResume hidden and 3 visible switches on 1 row, got %+v", domCheck)
	}
	if !domCheck.TabsInsideDrawer || !domCheck.DrawerOpenedOAuth || !domCheck.SwitchedToImport {
		t.Fatalf("expected unified #btnAddAccountDrawer with internal tabs switching cleanly, got %+v", domCheck)
	}
	if domCheck.SaveOpacityIdle != "0" || domCheck.TtStateDisplay != "none" || !domCheck.NoHorizOverflow {
		t.Fatalf("expected quiet idle save pill (opacity 0), hidden .tt-state box, and zero overflow, got %+v", domCheck)
	}
}

func TestServer_AsyncQueuedManualSwitchCancelAndPendingUI(t *testing.T) {
	var mu sync.Mutex
	activeEmail := "cur@example.com"
	liveAgents := 3
	liveSubs := 2

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"cur@example.com", "queued@example.com", "forced@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: time.Now().Add(time.Hour), Tier: "ULTRA", Status: "on",
		})
	}
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnStepTitleQuerier(func(time.Time) (int, int, int, []string, string, error) {
			mu.Lock()
			a, s := liveAgents, liveSubs
			mu.Unlock()
			var titles []string
			if a > 0 {
				titles = []string{"Hòa âm Thiền định", "Phối khí Jazz Ballad"}
			}
			return a, s, 250, titles, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASServerAsyncQueue_%d`, time.Now().UnixNano()),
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
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		IdleGate:         gate,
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
	appSrv.SetIdleGate(gate)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. POST /api/switcher/switch with async_when_busy=true MUST return queued=true in <500ms without blocking!
	fastClient := &http.Client{Timeout: 3 * time.Second}
	t0 := time.Now()
	respQ, err := fastClient.Post(ts.URL+"/api/switcher/switch", "application/json", strings.NewReader(`{"email":"queued@example.com","async_when_busy":true}`))
	if err != nil || respQ.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/switch async_when_busy failed: %v %v", respQ, err)
	}
	var qPayload struct {
		Queued        bool   `json:"queued"`
		ToEmail       string `json:"to_email"`
		StatusMessage string `json:"status_message"`
	}
	_ = json.NewDecoder(respQ.Body).Decode(&qPayload)
	_ = respQ.Body.Close()
	if !qPayload.Queued || qPayload.ToEmail != "queued@example.com" || time.Since(t0) > 700*time.Millisecond {
		t.Fatalf("expected fast queued=true response for queued@example.com, got %+v dur=%v", qPayload, time.Since(t0))
	}

	// 2. GET /api/status MUST expose idle_gate.active_titles + switcher.pending_target_email!
	stResp, err := http.Get(ts.URL + "/api/status")
	if err != nil || stResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/status failed: %v %v", stResp, err)
	}
	var stData struct {
		IdleGate struct {
			ActiveTitles []string `json:"active_titles"`
		} `json:"idle_gate"`
		Switcher struct {
			State              string `json:"state"`
			PendingTargetEmail string `json:"pending_target_email"`
			PendingMode        string `json:"pending_mode"`
		} `json:"switcher"`
	}
	_ = json.NewDecoder(stResp.Body).Decode(&stData)
	_ = stResp.Body.Close()
	if stData.Switcher.State != switcher.StateWaitingIdle || stData.Switcher.PendingTargetEmail != "queued@example.com" || stData.Switcher.PendingMode != "manual" {
		t.Fatalf("expected /api/status pending_target_email=queued@example.com in WAITING_IDLE, got %+v", stData.Switcher)
	}
	if len(stData.IdleGate.ActiveTitles) != 2 || stData.IdleGate.ActiveTitles[0] != "Hòa âm Thiền định" {
		t.Fatalf("expected /api/status idle_gate.active_titles populated, got %#v", stData.IdleGate.ActiveTitles)
	}

	// 3. POST /api/switcher/cancel-wait MUST cancel the queued switch cleanly and restore IDLE!
	respC, err := http.Post(ts.URL+"/api/switcher/cancel-wait", "application/json", strings.NewReader(`{}`))
	if err != nil || respC.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/cancel-wait failed: %v %v", respC, err)
	}
	var cPayload struct {
		Canceled bool   `json:"canceled"`
		State    string `json:"state"`
	}
	_ = json.NewDecoder(respC.Body).Decode(&cPayload)
	_ = respC.Body.Close()
	if !cPayload.Canceled || cPayload.State != switcher.StateIdle {
		t.Fatalf("expected canceled=true and state=IDLE, got %+v", cPayload)
	}

	// 4. Verify index.html embeds #pendingSwitchBar, cancelPendingSwitch, and forceSwitchAccount!
	htmlResp, err := http.Get(ts.URL + "/")
	if err != nil || htmlResp.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v %v", htmlResp, err)
	}
	rawHTML := make([]byte, 256*1024)
	nRead, _ := htmlResp.Body.Read(rawHTML)
	_ = htmlResp.Body.Close()
	// Read entire body safely
	htmlResp2, _ := http.Get(ts.URL + "/")
	var buf strings.Builder
	tmpBuf := make([]byte, 8192)
	for {
		nr, rErr := htmlResp2.Body.Read(tmpBuf)
		if nr > 0 {
			buf.Write(tmpBuf[:nr])
		}
		if rErr != nil {
			break
		}
	}
	_ = htmlResp2.Body.Close()
	_ = nRead
	page := buf.String()
	for _, marker := range []string{"pendingSwitchBar", "cancelPendingSwitch", "forceSwitchAccount", "async_when_busy"} {
		if !strings.Contains(page, marker) {
			t.Fatalf("expected Control Center UI HTML to include %q", marker)
		}
	}
}

func TestServer_CloudCodeProxyMountedOnDaemonMuxAndInstantPerStepSwitch(t *testing.T) {
	var mu sync.Mutex
	lsEmail := "cur@example.com"
	liveAgents := 3
	liveSubs := 2
	winCredWrites := 0

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "data: {\"auth\":%q,\"raw\":%s}\n\n", r.Header.Get("Authorization"), string(raw))
	}))
	defer upstream.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "cur@example.com", AccessToken: "tok-cur", RefreshToken: "rt-cur",
		Expiry: time.Now().Add(time.Hour), ProjectID: "proj-cur", Tier: "ULTRA", Status: "on",
	})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "next@example.com", AccessToken: "tok-next", RefreshToken: "rt-next",
		Expiry: time.Now().Add(time.Hour), ProjectID: "proj-next", Tier: "ULTRA", Status: "on",
	})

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
		MutexName:       fmt.Sprintf(`Local\ASServerCCPA_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	uiHub := uisync.NewHub()
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), upstream.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:    vStore,
		Config:   cfgStore,
		Quotas:   qs,
		IdleGate: gate,
		WriteCredentials: func(vault.StoredCredential) error {
			mu.Lock()
			winCredWrites++
			mu.Unlock()
			return nil
		},
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			lsEmail = target
			mu.Unlock()
			return target, true, nil
		},
		BindCloudCodeURL: func(_ context.Context, _ string) ([]uint32, error) {
			return []uint32{53188}, nil
		},
		OnUISyncWithOverride: func(email string, override bool) {
			uiHub.NotifyWithOverride(email, override)
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			em := lsEmail
			mu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{Email: em, ActiveModelPool: "gemini"}
		},
	})

	ccpaProxy := eng.AttachNewCloudCodeProxy(upstream.URL)
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetIdleGate(gate)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetUISync(uiHub, nil)
	appSrv.SetCloudCodeProxy(ccpaProxy)

	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()
	eng.SetProxyEndpointURL(ts.URL + "/cloudcode-pa")

	// 1. POST /api/switcher/switch while 3 Agents + 2 Subagents run -> instant per_step_proxy_handoff (queued=false)!
	respSw, err := http.Post(ts.URL+"/api/switcher/switch", "application/json", strings.NewReader(`{"email":"next@example.com","async_when_busy":true}`))
	if err != nil || respSw.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/switch failed: %v %v", respSw, err)
	}
	var swBody struct {
		Queued  bool   `json:"queued"`
		ToEmail string `json:"to_email"`
		Reason  string `json:"reason"`
	}
	_ = json.NewDecoder(respSw.Body).Decode(&swBody)
	_ = respSw.Body.Close()
	if swBody.Queued || swBody.ToEmail != "next@example.com" || swBody.Reason != "per_step_proxy_handoff" {
		t.Fatalf("expected instant per_step_proxy_handoff (queued=false), got %+v", swBody)
	}
	mu.Lock()
	writes := winCredWrites
	mu.Unlock()
	if writes != 0 {
		t.Fatalf("expected 0 WinCred writes while busy, got %d", writes)
	}

	// 2. POST /cloudcode-pa/v1internal:streamGenerateContent?alt=sse on daemon HTTP server stamps next@example.com!
	respStep, err := http.Post(ts.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json", strings.NewReader(`{"project":"proj-cur","request":{}}`))
	if err != nil || respStep.StatusCode != http.StatusOK {
		t.Fatalf("POST /cloudcode-pa/... failed: %v %v", respStep, err)
	}
	stepOut, _ := io.ReadAll(respStep.Body)
	_ = respStep.Body.Close()
	if !strings.Contains(string(stepOut), "Bearer tok-next") || !strings.Contains(string(stepOut), `"project":"proj-next"`) {
		t.Fatalf("expected daemon /cloudcode-pa/ to stamp tok-next & proj-next, got %s", string(stepOut))
	}

	// 3. Verify /api/ui-sync/status reports proxy_override=true and email=next@example.com
	respUI, err := http.Get(ts.URL + "/api/ui-sync/status")
	if err != nil || respUI.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/ui-sync/status failed: %v %v", respUI, err)
	}
	var uiSnap struct {
		Email         string `json:"email"`
		ProxyOverride bool   `json:"proxy_override"`
	}
	_ = json.NewDecoder(respUI.Body).Decode(&uiSnap)
	_ = respUI.Body.Close()
	if !uiSnap.ProxyOverride || uiSnap.Email != "next@example.com" {
		t.Fatalf("expected /api/ui-sync/status proxy_override=true email=next@example.com, got %+v", uiSnap)
	}
}

func TestServer_HeadlessChromiumDOM_DisabledAccountReEnableInSplitPane920(t *testing.T) {
	browserBin := findHeadlessChromiumBinary()
	if browserBin == "" {
		t.Skip("headless Chromium/Edge binary not found on host; skipping split-pane re-enable DOM test")
	}

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "hoanguyengptbusiness@gmail.com", AccessToken: "tok-hoa", RefreshToken: "rt-hoa",
		Expiry: time.Now().Add(time.Hour), Tier: "ULTRA", Status: "on",
	})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "kiemay.kma@gmail.com", AccessToken: "tok-km", RefreshToken: "rt-km",
		Expiry: time.Now().Add(time.Hour), Tier: "ULTRA", Status: "on",
	})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "thinkbigwithlinh@gmail.com", AccessToken: "tok-tb", RefreshToken: "rt-tb",
		Expiry: time.Now().Add(time.Hour), Tier: "ULTRA", Status: "off",
	})

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	for _, em := range []string{"hoanguyengptbusiness@gmail.com", "kiemay.kma@gmail.com", "thinkbigwithlinh@gmail.com"} {
		qs.Set(switcher.AccountQuota{
			Email: em, Tier: "ULTRA", TierVerified: true,
			WeeklyFraction: 0.82, FiveHourFraction: 1.0, ClaudeWeeklyFraction: 1.0, ClaudeFiveHourFraction: 1.0, HasClaudeQuota: true,
		})
	}

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS:        func(_ context.Context, target string) (string, bool, error) { return target, true, nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "hoanguyengptbusiness@gmail.com", ActiveModelPool: "gemini"}
		},
	})
	flowMgr := oauthflow.NewManager(oauthflow.Config{
		ClientID:     "test-id",
		ClientSecret: "test-secret",
		AuthURL:      "http://127.0.0.1:1/auth",
		TokenURL:     "http://127.0.0.1:1/token",
		UserInfoURL:  "http://127.0.0.1:1/userinfo",
	})
	srv := server.New(vStore, flowMgr, nil)
	srv.SetSwitcherEngine(eng, cfgStore)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 22*time.Second)
	defer cancel()

	userDataDir, err := os.MkdirTemp("", "agy-headless-reenable-920-*")
	if err != nil {
		t.Fatal(err)
	}
	var cdp *miniCDPConn
	cmd := exec.CommandContext(ctx, browserBin,
		"--headless=new",
		"--disable-gpu",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-extensions",
		"--disable-background-networking",
		"--disable-sync",
		"--window-size=920,820",
		"--remote-debugging-port=0",
		"--user-data-dir="+userDataDir,
		ts.URL+"/",
	)
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(userDataDir)
		t.Fatalf("launch headless chromium: %v", err)
	}
	defer func() {
		if cdp != nil {
			_, _ = cdp.call("Browser.close", map[string]any{})
			cdp.close()
		}
		if cmd.Process != nil {
			_ = exec.Command("taskkill", "/F", "/T", "/PID", fmt.Sprintf("%d", cmd.Process.Pid)).Run()
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
		for i := 0; i < 15; i++ {
			if os.RemoveAll(userDataDir) == nil {
				break
			}
			time.Sleep(80 * time.Millisecond)
		}
	}()

	dtPortFile := filepath.Join(userDataDir, "DevToolsActivePort")
	var cdpPort int
	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		if raw, rErr := os.ReadFile(dtPortFile); rErr == nil {
			lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
			if len(lines) >= 1 {
				if p, pErr := strconv.Atoi(strings.TrimSpace(lines[0])); pErr == nil && p > 0 {
					cdpPort = p
					break
				}
			}
		}
		time.Sleep(80 * time.Millisecond)
	}
	if cdpPort == 0 {
		t.Fatalf("failed to read DevToolsActivePort from %s", dtPortFile)
	}
	var pageWS string
	for time.Now().Before(deadline) {
		resp, gErr := http.Get(fmt.Sprintf("http://127.0.0.1:%d/json/list", cdpPort))
		if gErr == nil {
			var targets []struct {
				Type string `json:"type"`
				URL  string `json:"url"`
				WS   string `json:"webSocketDebuggerUrl"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&targets)
			_ = resp.Body.Close()
			for _, tg := range targets {
				if tg.Type == "page" && strings.HasPrefix(tg.URL, ts.URL) && tg.WS != "" {
					pageWS = tg.WS
					break
				}
			}
			if pageWS != "" {
				break
			}
		}
		time.Sleep(80 * time.Millisecond)
	}
	if pageWS == "" {
		t.Fatalf("timed out waiting for page target on port %d", cdpPort)
	}
	cdp, err = dialMiniCDP(ctx, pageWS)
	if err != nil {
		t.Fatalf("dialMiniCDP: %v", err)
	}

	// 1. Inspect thinkbigwithlinh@gmail.com row at 920px split-pane width
	var snap struct {
		Ready           bool    `json:"ready"`
		InnerWidth      float64 `json:"innerWidth"`
		HasStatusBtn    bool    `json:"hasStatusBtn"`
		StatusBtnRight  float64 `json:"statusBtnRight"`
		ActionLeft      float64 `json:"actionLeft"`
		PrimaryBtnText  string  `json:"primaryBtnText"`
		PrimaryDisabled bool    `json:"primaryDisabled"`
		ActionRight     float64 `json:"actionRight"`
		ActionPos       string  `json:"actionPos"`
	}
	for attempt := 0; attempt < 40; attempt++ {
		_ = cdp.evalJSON(`
			const rows = Array.from(document.querySelectorAll('#accountsTbody tr'));
			const row = rows.find(r => r.innerText.includes('thinkbigwithlinh@gmail.com'));
			if (!row) return { ready: false };
			const statusTd = row.children[6];
			const actionTd = row.children[7];
			const statusBtn = statusTd ? statusTd.querySelector('.badge-enable-pill') : null;
			const primaryBtn = actionTd ? actionTd.querySelector('button') : null;
			const sRect = statusBtn ? statusBtn.getBoundingClientRect() : null;
			const tdRect = actionTd ? actionTd.getBoundingClientRect() : null;
			const aRect = primaryBtn ? primaryBtn.getBoundingClientRect() : null;
			return {
				ready: true,
				innerWidth: window.innerWidth,
				hasStatusBtn: !!statusBtn,
				statusBtnRight: sRect ? sRect.right : 99999,
				actionLeft: tdRect ? tdRect.left : 0,
				primaryBtnText: primaryBtn ? primaryBtn.innerText.trim() : '',
				primaryDisabled: primaryBtn ? primaryBtn.disabled : true,
				actionRight: aRect ? aRect.right : 99999,
				actionPos: actionTd ? getComputedStyle(actionTd).position : ''
			};
		`, &snap)
		if snap.Ready {
			break
		}
		time.Sleep(80 * time.Millisecond)
	}
	if !snap.Ready {
		t.Fatal("thinkbigwithlinh@gmail.com row never rendered")
	}
	if !snap.HasStatusBtn {
		t.Fatalf("expected clickable .badge-enable-pill in Status column for disabled account, got %+v", snap)
	}
	if snap.PrimaryDisabled || !strings.Contains(snap.PrimaryBtnText, "Bật lại") {
		t.Fatalf("expected enabled primary '▶️ Bật lại' button in Action column instead of disabled 'Đã tắt', got %+v", snap)
	}
	if snap.ActionPos != "sticky" || snap.ActionRight > snap.InnerWidth+1 || snap.StatusBtnRight > snap.ActionLeft+1 {
		t.Fatalf("expected both Status pill (right=%.1f <= actionLeft=%.1f) and sticky Action column (right=%.1f <= width=%.1f, pos=%q) simultaneously visible in 920px split-pane", snap.StatusBtnRight, snap.ActionLeft, snap.ActionRight, snap.InnerWidth, snap.ActionPos)
	}

	// 2. Click the Status badge (.badge-enable-pill) directly -> account must immediately turn back ON!
	if err := cdp.evalJSON(`
		const row = Array.from(document.querySelectorAll('#accountsTbody tr')).find(r => r.innerText.includes('thinkbigwithlinh@gmail.com'));
		row.children[6].querySelector('.badge-enable-pill').click();
		return true;
	`, nil); err != nil {
		t.Fatalf("click status badge-enable-pill: %v", err)
	}
	waitOn := func(stage string) {
		t.Helper()
		dl := time.Now().Add(4 * time.Second)
		for time.Now().Before(dl) {
			cred, gErr := vStore.GetAccountCredential("thinkbigwithlinh@gmail.com")
			var rowTxt string
			_ = cdp.evalJSON(`
				const row = Array.from(document.querySelectorAll('#accountsTbody tr')).find(r => r.innerText.includes('thinkbigwithlinh@gmail.com'));
				return row ? row.innerText : '';
			`, &rowTxt)
			if gErr == nil && cred.Status == "on" && strings.Contains(rowTxt, "Sẵn sàng") && strings.Contains(rowTxt, "Chuyển") {
				return
			}
			time.Sleep(60 * time.Millisecond)
		}
		t.Fatalf("%s: expected thinkbigwithlinh@gmail.com re-enabled to status=on with '✓ Sẵn sàng' & '⚡ Chuyển'", stage)
	}
	waitOn("click-status-pill")

	// 3. Turn it OFF via ⏸️ button, then click the primary '▶️ Bật lại' button in Action column -> must turn back ON!
	if err := cdp.evalJSON(`
		const row = Array.from(document.querySelectorAll('#accountsTbody tr')).find(r => r.innerText.includes('thinkbigwithlinh@gmail.com'));
		const pauseBtn = Array.from(row.children[7].querySelectorAll('button')).find(b => b.innerText.includes('⏸'));
		pauseBtn.click();
		return true;
	`, nil); err != nil {
		t.Fatalf("click pause button: %v", err)
	}
	dlOff := time.Now().Add(4 * time.Second)
	for time.Now().Before(dlOff) {
		cred, gErr := vStore.GetAccountCredential("thinkbigwithlinh@gmail.com")
		var btnTxt string
		_ = cdp.evalJSON(`
			const row = Array.from(document.querySelectorAll('#accountsTbody tr')).find(r => r.innerText.includes('thinkbigwithlinh@gmail.com'));
			const b = row && row.children[7] ? row.children[7].querySelector('button') : null;
			return b ? b.innerText : '';
		`, &btnTxt)
		if gErr == nil && cred.Status == "off" && strings.Contains(btnTxt, "Bật lại") {
			break
		}
		time.Sleep(60 * time.Millisecond)
	}
	if err := cdp.evalJSON(`
		const row = Array.from(document.querySelectorAll('#accountsTbody tr')).find(r => r.innerText.includes('thinkbigwithlinh@gmail.com'));
		row.children[7].querySelector('button').click();
		return true;
	`, nil); err != nil {
		t.Fatalf("click primary Bật lại button: %v", err)
	}
	waitOn("click-action-bat-lai")
}

func TestServer_UISyncWaitDeliveryRelocksDriftedCloudCodeProxy(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "pro-sync@example.com", AccessToken: "tok-pro-sync", RefreshToken: "rt-pro-sync",
		Expiry: time.Now().Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
	})

	var mu sync.Mutex
	lsEndpointURL := ccpaproxy.DefaultUpstreamBaseURL
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	uiHub := uisync.NewHub()
	uiHub.Notify("pro-sync@example.com")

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
			return []uint32{35388}, nil
		},
		ForceBindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			mu.Lock()
			lsEndpointURL = url
			mu.Unlock()
			return []uint32{35388}, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "pro-sync@example.com", ActiveModelPool: "gemini"}
		},
	})
	_ = eng.AttachNewCloudCodeProxy("http://127.0.0.1:1")
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetUISync(uiHub, nil)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	wantProxyURL := ts.URL + ccpaproxy.DefaultMountPrefix
	eng.SetProxyEndpointURL(wantProxyURL)

	// Simulate an Electron window freshly connecting via GET /api/ui-sync/wait?since=0, and when it receives the
	// initial sync event (+50ms later), its status refresh calls GetAuthStatus -> resetting lsEndpointURL to Google default!
	mu.Lock()
	lsEndpointURL = ccpaproxy.DefaultUpstreamBaseURL
	mu.Unlock()

	resp, err := http.Get(ts.URL + "/api/ui-sync/wait?since=0&timeout_ms=500")
	if err != nil {
		t.Fatalf("GET /api/ui-sync/wait failed: %v", err)
	}
	var ev uisync.SyncEvent
	_ = json.NewDecoder(resp.Body).Decode(&ev)
	_ = resp.Body.Close()
	if ev.Seq == 0 || ev.Email != "pro-sync@example.com" {
		t.Fatalf("expected non-zero sync event for pro-sync@example.com, got %+v", ev)
	}

	// Simulate Electron's delayed +250ms GetAuthStatus reset right after /api/ui-sync/wait returned!
	time.Sleep(240 * time.Millisecond)
	mu.Lock()
	lsEndpointURL = ccpaproxy.DefaultUpstreamBaseURL
	mu.Unlock()

	deadline := time.Now().Add(950 * time.Millisecond)
	for time.Now().Before(deadline) {
		mu.Lock()
		cur := lsEndpointURL
		mu.Unlock()
		if cur == wantProxyURL {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	mu.Lock()
	gotFinal := lsEndpointURL
	mu.Unlock()
	if gotFinal != wantProxyURL {
		t.Fatalf("expected /api/ui-sync/wait delivery to trigger staggered proxy re-lock defeating delayed Electron GetAuthStatus reset, got %q (want %q)", gotFinal, wantProxyURL)
	}
}

func TestServer_HealthzFastLivenessAndDeduplicatedStatusQuery(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "fast@example.com", AccessToken: "tok-fast", RefreshToken: "rt-fast",
		Expiry: time.Now().Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
	})
	var summaryCalls atomic.Int32
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	uiHub := uisync.NewHub()
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS:        func(_ context.Context, target string) (string, bool, error) { return target, true, nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			summaryCalls.Add(1)
			return &idlegate.UserQuotaCreditsSummary{Email: "fast@example.com", ActiveModelPool: "gemini"}
		},
	})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetUISync(uiHub, nil)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. /api/healthz responds 200 {"ok":true} without invoking QueryActiveSummary at all!
	summaryCalls.Store(0)
	hzResp, err := http.Get(ts.URL + "/api/healthz")
	if err != nil {
		t.Fatalf("GET /api/healthz failed: %v", err)
	}
	hzBody, _ := io.ReadAll(hzResp.Body)
	_ = hzResp.Body.Close()
	if hzResp.StatusCode != http.StatusOK || !strings.Contains(string(hzBody), `"ok":true`) {
		t.Fatalf("expected /api/healthz 200 ok=true, got status=%d body=%s", hzResp.StatusCode, string(hzBody))
	}
	if got := summaryCalls.Load(); got != 0 {
		t.Fatalf("expected /api/healthz to make 0 QueryActiveSummary calls, got %d", got)
	}

	// 2. /api/status deduplicates switcherEngine.Status() across switcher + buildUISyncSnapshot (1 QueryActiveSummary call, not 2)!
	stResp, err := http.Get(ts.URL + "/api/status")
	if err != nil {
		t.Fatalf("GET /api/status failed: %v", err)
	}
	_, _ = io.ReadAll(stResp.Body)
	_ = stResp.Body.Close()
	if stResp.StatusCode != http.StatusOK {
		t.Fatalf("expected /api/status 200 OK, got %d", stResp.StatusCode)
	}
	if got := summaryCalls.Load(); got != 1 {
		t.Fatalf("expected /api/status to invoke QueryActiveSummary once (deduplicated), got %d", got)
	}
}

type deadlockedTrayStub struct {
	blockCh chan struct{}
}

func (d *deadlockedTrayStub) Status() systray.Status {
	<-d.blockCh
	return systray.Status{Supported: true, Running: true}
}
func (d *deadlockedTrayStub) ShowWindow() (bool, error)   { return false, nil }
func (d *deadlockedTrayStub) HideWindow() (bool, error)   { return false, nil }
func (d *deadlockedTrayStub) ToggleWindow() (bool, error) { return false, nil }

func TestServer_StatusNeverHangsOnWedgedSystrayAndDaemonRestartEndpoint(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "resilient@example.com", AccessToken: "tok-resilient", RefreshToken: "rt-resilient",
		Expiry: time.Now().Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
	})
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS:        func(_ context.Context, target string) (string, bool, error) { return target, true, nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "resilient@example.com", ActiveModelPool: "gemini"}
		},
	})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()

	unblockTray := make(chan struct{})
	defer close(unblockTray)

	var restartTriggered atomic.Int32
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetSystrayController(&deadlockedTrayStub{blockCh: unblockTray})
	appSrv.SetRestartHandler(func() {
		restartTriggered.Add(1)
	})
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. Even if systrayCtrl.Status() is completely deadlocked, GET /api/status MUST return 200 OK in <900ms!
	client := &http.Client{Timeout: 1200 * time.Millisecond}
	t0 := time.Now()
	stResp, err := client.Get(ts.URL + "/api/status")
	if err != nil {
		t.Fatalf("CRITICAL: GET /api/status hung when systray controller blocked: %v", err)
	}
	stBody, _ := io.ReadAll(stResp.Body)
	_ = stResp.Body.Close()
	if stResp.StatusCode != http.StatusOK || !strings.Contains(string(stBody), "resilient@example.com") {
		t.Fatalf("expected /api/status 200 OK with resilient@example.com, got status=%d body=%s", stResp.StatusCode, string(stBody))
	}
	if elapsed := time.Since(t0); elapsed > 900*time.Millisecond {
		t.Fatalf("expected /api/status bounded timeout isolation <900ms, took %v", elapsed)
	}

	// 2. POST /api/daemon/restart triggers SetRestartHandler cleanly
	rResp, rErr := client.Post(ts.URL+"/api/daemon/restart", "application/json", strings.NewReader(`{}`))
	if rErr != nil {
		t.Fatalf("POST /api/daemon/restart failed: %v", rErr)
	}
	_ = rResp.Body.Close()
	if rResp.StatusCode != http.StatusOK {
		t.Fatalf("expected /api/daemon/restart 200 OK, got %d", rResp.StatusCode)
	}
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) && restartTriggered.Load() == 0 {
		time.Sleep(15 * time.Millisecond)
	}
	if restartTriggered.Load() != 1 {
		t.Fatalf("expected SetRestartHandler invoked once, got %d", restartTriggered.Load())
	}
}

func TestServer_StatusCreditsStatusReflectsEffectiveDeferredProxyAccount(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"ais0861241406@gmail.com", "olflinhvan@gmail.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	proxy5hReset := now.Add(3*time.Hour + 50*time.Minute).Truncate(time.Second).Format(time.RFC3339)
	wkReset := now.Add(96 * time.Hour).Truncate(time.Second).Format(time.RFC3339)
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{
		Email: "olflinhvan@gmail.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.67, FiveHourFraction: 0.64, WeeklyReset: wkReset, FiveHourReset: proxy5hReset,
	})

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			return 2, 0, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASServerDeferredCredits_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	rawQuerier := func() *idlegate.UserQuotaCreditsSummary {
		return &idlegate.UserQuotaCreditsSummary{
			Email:                     "ais0861241406@gmail.com",
			ActiveModelID:             "MODEL_PLACEHOLDER_M532",
			ActiveModelLabel:          "Gemini Neon (High)",
			ActiveModelPool:           "gemini",
			ActiveModelFraction:       0.49,
			ActiveModelResetTime:      proxy5hReset,
			HasActiveModelQuota:       true,
			GeminiMinFraction:         0.49,
			HasGeminiQuota:            true,
			GeminiFiveHourMinFraction: 0.49,
			HasGeminiFiveHourQuota:    true,
			MinModelFraction:          0.49,
			HasModelQuota:             true,
		}
	}

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:                 vStore,
		Config:                cfgStore,
		Quotas:                qs,
		IdleGate:              gate,
		WriteCredentials:      func(vault.StoredCredential) error { return nil },
		BindCloudCodeURL:      func(context.Context, string) ([]uint32, error) { return []uint32{28116}, nil },
		ForceBindCloudCodeURL: func(context.Context, string) ([]uint32, error) { return []uint32{28116}, nil },
		QueryActiveSummary:    rawQuerier,
	})
	_ = eng.AttachNewCloudCodeProxy("http://127.0.0.1:1")
	eng.SetProxyEndpointURL("http://127.0.0.1:18990/cloudcode-pa")

	if _, _, err := eng.QueueOrExecuteManualSwitch(context.Background(), "olflinhvan@gmail.com", switcher.ManualSwitchOptions{}, 30*time.Millisecond); err != nil {
		t.Fatal(err)
	}

	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetCreditsQuerier(rawQuerier)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		CreditsStatus *idlegate.UserQuotaCreditsSummary `json:"credits_status"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&payload)
	_ = resp.Body.Close()

	if payload.CreditsStatus == nil {
		t.Fatal("expected non-nil credits_status in /api/status")
	}
	if payload.CreditsStatus.Email != "olflinhvan@gmail.com" {
		t.Fatalf("expected credits_status.email to reflect active deferred proxy account olflinhvan@gmail.com (not stale ais0861241406@gmail.com), got %q", payload.CreditsStatus.Email)
	}
	if payload.CreditsStatus.GeminiFiveHourMinFraction > 0.50 {
		t.Fatalf("expected credits_status 5h fraction clamped to live 49%% from GetUserStatus, got %.4f", payload.CreditsStatus.GeminiFiveHourMinFraction)
	}
}

func TestServer_StatusNeverBlocksOnSlowGetUserStatusRPC(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "linh25002@gmail.com", AccessToken: "tok-linh", RefreshToken: "rt-linh",
		Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
	}); err != nil {
		t.Fatal(err)
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{
		Email: "linh25002@gmail.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.72, FiveHourFraction: 0.84,
		WeeklyReset: now.Add(96 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339),
	})

	blockSummary := make(chan struct{})
	var unblockOnce sync.Once
	unblockSummary := func() {
		unblockOnce.Do(func() { close(blockSummary) })
	}
	defer unblockSummary()

	slowQuerier := func() *idlegate.UserQuotaCreditsSummary {
		<-blockSummary
		return &idlegate.UserQuotaCreditsSummary{Email: "linh25002@gmail.com", ActiveModelPool: "gemini"}
	}

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:              vStore,
		Config:             cfgStore,
		Quotas:             qs,
		WriteCredentials:   func(vault.StoredCredential) error { return nil },
		ReadStoredEmail:    func() string { return "linh25002@gmail.com" },
		QueryActiveSummary: slowQuerier,
	})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetCreditsQuerier(slowQuerier)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// Even when language_server.exe GetUserStatus takes 3.5s-4.5s (cold cache right after SetCloudCodeURL resetCaches),
	// GET /api/status MUST return 200 OK in < 850ms using cached/synthesized summary instead of stalling UI or deploy probes!
	client := &http.Client{Timeout: 1100 * time.Millisecond}
	t0 := time.Now()
	resp, err := client.Get(ts.URL + "/api/status")
	if err != nil {
		unblockSummary()
		t.Fatalf("CRITICAL: GET /api/status stalled on slow GetUserStatus RPC: %v", err)
	}
	var payload struct {
		CreditsStatus *idlegate.UserQuotaCreditsSummary `json:"credits_status"`
		Switcher      *switcher.EngineStatus            `json:"switcher"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&payload)
	_ = resp.Body.Close()

	if elapsed := time.Since(t0); elapsed > 850*time.Millisecond {
		t.Fatalf("expected /api/status < 850ms even on wedged GetUserStatus RPC, took %v", elapsed)
	}
	if payload.Switcher == nil || payload.Switcher.ActiveEmail != "linh25002@gmail.com" {
		t.Fatalf("expected fallback active_email=linh25002@gmail.com while RPC slow, got %+v", payload.Switcher)
	}
	if payload.CreditsStatus == nil || payload.CreditsStatus.Email != "linh25002@gmail.com" {
		t.Fatalf("expected synthesized credits_status for linh25002@gmail.com while RPC slow, got %+v", payload.CreditsStatus)
	}
}

func TestServer_PrimeTimersDual5hAndPreWarmSelector(t *testing.T) {
	now := time.Now().UTC()
	var mu sync.Mutex
	var primedModels []string
	cloudSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		case strings.HasSuffix(r.URL.Path, ":generateContent"):
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			m, _ := body["model"].(string)
			mu.Lock()
			primedModels = append(primedModels, m)
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"response": map[string]any{}})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			rst := now.Add(48 * time.Hour).Format(time.RFC3339)
			fh := now.Add(4 * time.Hour).Format(time.RFC3339)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.99, "resetTime": rst, "description": "used"},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 0.99, "resetTime": fh, "description": "used"},
						},
					},
					{
						"displayName": "Claude and GPT models",
						"buckets": []map[string]any{
							{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 0.99, "resetTime": rst, "description": "used"},
							{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 0.99, "resetTime": fh, "description": "used"},
						},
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
	for _, em := range []string{"active.pro@example.com", "standby.pro@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		})
	}
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "switcher_config.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), cloudSrv.URL)
	wkRst := now.Add(48 * time.Hour).Format(time.RFC3339)
	// Both accounts have Weekly anchored, 5h untouched ("") on BOTH Gemini & Claude!
	for _, em := range []string{"active.pro@example.com", "standby.pro@example.com"} {
		qs.Set(switcher.AccountQuota{
			Email: em, Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
			WeeklyFraction: 0.85, FiveHourFraction: 1.0, WeeklyReset: wkRst, FiveHourReset: "",
			HasClaudeQuota: true, ClaudeWeeklyFraction: 0.50, ClaudeFiveHourFraction: 1.0, ClaudeWeeklyReset: wkRst, ClaudeFiveHourReset: "",
		})
	}
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		PrimeStepDelay:   time.Millisecond,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "active.pro@example.com", ActiveModelPool: "gemini"}
		},
	})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. POST /api/switcher/config accepts pre_warm_5h_count=999 ("Tất cả") without clamping to 10
	respCfg, err := http.Post(ts.URL+"/api/switcher/config", "application/json", strings.NewReader(`{"auto_prime_timers":false,"pre_warm_5h_count":999}`))
	if err != nil || respCfg.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/config(999) failed: %v %v", respCfg, err)
	}
	var gotCfg switcher.Config
	_ = json.NewDecoder(respCfg.Body).Decode(&gotCfg)
	_ = respCfg.Body.Close()
	if gotCfg.PreWarm5hCount != 999 {
		t.Fatalf("expected PreWarm5hCount=999 preserved, got %d", gotCfg.PreWarm5hCount)
	}

	// 2. POST /api/switcher/prime-timers with {"pool":"both","include_active":true} warms BOTH Gemini & Claude 5h on active + standby!
	respPrime, err := http.Post(ts.URL+"/api/switcher/prime-timers", "application/json", strings.NewReader(`{"pool":"both","include_active":true}`))
	if err != nil || respPrime.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/prime-timers(both) failed: %v %v", respPrime, err)
	}
	var rep switcher.PrimeReport
	_ = json.NewDecoder(respPrime.Body).Decode(&rep)
	_ = respPrime.Body.Close()
	if rep.PrimedGemini != 2 || rep.PrimedClaude != 2 || rep.PreWarmed5h != 4 {
		t.Fatalf("expected 2 Gemini + 2 Claude 5h pre-warms (PreWarmed5h=4), got %+v", rep)
	}

	// 3. UI HTML exposes #cfgPreWarm5hCount selector (defaulting to 999 "Tất cả") and has ZERO manual prime button (#btnPrime5hNow removed!)
	respUI, err := http.Get(ts.URL + "/")
	if err != nil || respUI.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v", err)
	}
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(respUI.Body)
	_ = respUI.Body.Close()
	html := buf.String()
	for _, want := range []string{
		`id="cfgPreWarm5hCount"`,
		`<option value="999" selected>`,
		`pre_warm_5h_count`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("expected UI HTML to contain %q", want)
		}
	}
	for _, forbidden := range []string{
		`id="btnPrime5hNow"`,
		`primeTimersNow(`,
		`Kích hoạt giờ 5h`,
	} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("expected manual 5h trigger %q to be removed (100%% automatic priming), still found in HTML", forbidden)
		}
	}
}







