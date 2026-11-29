package server_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/server"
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
