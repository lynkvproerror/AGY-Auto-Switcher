package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"as-oauth-booster/internal/browserscan"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/server"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

const serverTosViolation403JSON = `{
  "error": {
    "code": 403,
    "message": "This service has been disabled in this account for violation of Terms of Service. Please submit an appeal to continue using this product.",
    "status": "PERMISSION_DENIED",
    "details": [
      {
        "@type": "type.googleapis.com/google.rpc.ErrorInfo",
        "reason": "TOS_VIOLATION",
        "domain": "cloudcode-pa.googleapis.com",
        "metadata": {
          "appeal_url": "https://antigravity.google.com/appeal",
          "appeal_url_link_text": "Submit Appeal",
          "uiMessage": "true"
        }
      }
    ]
  }
}`

func TestTosRestricted_ServerEndpointsAppealLauncherAndRedBottomUI(t *testing.T) {
	tosTokens := map[string]bool{
		"tok-yocreator": true,
		"tok-linh25002": true,
		"tok-lynkvwork": true,
	}
	cloudSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.75},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 1.0},
						},
					},
				},
			})
		case strings.HasSuffix(r.URL.Path, ":onboardUser"):
			if tosTokens[tok] {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(serverTosViolation403JSON))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":400,"status":"INVALID_ARGUMENT"}}`))
		case strings.HasSuffix(r.URL.Path, ":fetchAvailableModels"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"models": map[string]any{
					"gemini-4-carbon-high": map[string]any{"displayName": "Gemini Carbon (High)"},
					"claude-opus-5-5-high": map[string]any{"displayName": "Claude Opus 5.5 (High)"},
				},
			})
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer cloudSrv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	seed := []struct {
		email  string
		tok    string
		status string
	}{
		{"yocreatorhub@gmail.com", "tok-yocreator", "off"},
		{"linh25002@gmail.com", "tok-linh25002", "on"},
		{"lynkv.work@gmail.com", "tok-lynkvwork", "off"},
		{"disabled.clean@gmail.com", "tok-dis", "off"},
		{"active.clean@gmail.com", "tok-act", "on"},
	}
	for _, item := range seed {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        item.email,
			AccessToken:  item.tok,
			RefreshToken: "rt-" + item.tok,
			Expiry:       time.Now().Add(2 * time.Hour),
			Tier:         "PRO",
			ProjectID:    "aicode-consumers",
			Status:       item.status,
		}); err != nil {
			t.Fatal(err)
		}
		if item.status == "off" {
			_ = vStore.SetAccountStatus(item.email, "off")
		}
	}

	chromeUD := filepath.Join(tmp, "ChromeUD")
	_ = os.MkdirAll(filepath.Join(chromeUD, "Profile 12"), 0o755)
	lsRaw, _ := json.Marshal(map[string]any{
		"profile": map[string]any{
			"info_cache": map[string]any{
				"Profile 12": map[string]any{
					"name":      "YoCreator",
					"user_name": "yocreatorhub@gmail.com",
				},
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
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "active.clean@gmail.com", ActiveModelPool: "gemini"}
		},
	})
	_, _ = eng.RefreshQuotas(t.Context(), "")

	flowMgr := oauthflow.NewManager(oauthflow.Config{ClientID: "cid", ClientSecret: "sec"})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetBrowserScanner(sc)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. Single-account POST /api/switcher/refresh-quota on yocreatorhub@gmail.com exposes tos_blocked + error_message + appeal URL.
	rqResp, err := http.Post(ts.URL+"/api/switcher/refresh-quota", "application/json", strings.NewReader(`{"email":"yocreatorhub@gmail.com"}`))
	if err != nil || rqResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/refresh-quota failed: %v %v", rqResp, err)
	}
	var rqOut struct {
		Email         string `json:"email"`
		Tier          string `json:"tier"`
		QuotaStatus   string `json:"quota_status"`
		IsForbidden   bool   `json:"is_forbidden"`
		TosBlocked    bool   `json:"tos_blocked"`
		ValidationURL string `json:"validation_url"`
		ErrorMessage  string `json:"error_message"`
	}
	_ = json.NewDecoder(rqResp.Body).Decode(&rqOut)
	_ = rqResp.Body.Close()
	if !rqOut.TosBlocked || !rqOut.IsForbidden || rqOut.QuotaStatus != "TosRestricted" || rqOut.ValidationURL != "https://antigravity.google.com/appeal" || !strings.Contains(rqOut.ErrorMessage, "Terms of Service") {
		t.Fatalf("expected refresh-quota to return tos_blocked=true TosRestricted + appeal URL + error_message, got %+v", rqOut)
	}

	// 2. POST /api/switcher/open-verify on yocreatorhub@gmail.com opens https://antigravity.google.com/appeal on Profile 12.
	ovResp, err := http.Post(ts.URL+"/api/switcher/open-verify", "application/json", strings.NewReader(`{"email":"yocreatorhub@gmail.com"}`))
	if err != nil || ovResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/open-verify failed: %v %v", ovResp, err)
	}
	var ovOut struct {
		Opened          bool   `json:"opened"`
		AlreadyVerified bool   `json:"already_verified"`
		TosBlocked      bool   `json:"tos_blocked"`
		QuotaStatus     string `json:"quota_status"`
		TargetURL       string `json:"target_url"`
		ProfileDir      string `json:"profile_dir"`
		MatchedProfile  bool   `json:"matched_profile"`
	}
	_ = json.NewDecoder(ovResp.Body).Decode(&ovOut)
	_ = ovResp.Body.Close()
	if !ovOut.Opened || ovOut.AlreadyVerified || !ovOut.TosBlocked || ovOut.QuotaStatus != "TosRestricted" || ovOut.TargetURL != "https://antigravity.google.com/appeal" {
		t.Fatalf("expected open-verify to launch appeal URL with tos_blocked=true, got %+v", ovOut)
	}
	if !ovOut.MatchedProfile || launchedProfile != "Profile 12" || launchedURL != "https://antigravity.google.com/appeal" {
		t.Fatalf("expected appeal URL launched in Profile 12, got profile=%q url=%q", launchedProfile, launchedURL)
	}

	// 3. GET /api/status orders [active.clean, disabled.clean, linh25002, lynkv.work, yocreatorhub] with ToS at the very bottom.
	stResp, err := http.Get(ts.URL + "/api/status")
	if err != nil || stResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/status failed: %v %v", stResp, err)
	}
	var stDoc struct {
		Switcher switcher.EngineStatus `json:"switcher"`
	}
	_ = json.NewDecoder(stResp.Body).Decode(&stDoc)
	_ = stResp.Body.Close()
	if stDoc.Switcher.TosRestrictedCount != 3 || len(stDoc.Switcher.Accounts) != 5 {
		t.Fatalf("expected TosRestrictedCount=3 and 5 accounts in /api/status, got count=%d len=%d", stDoc.Switcher.TosRestrictedCount, len(stDoc.Switcher.Accounts))
	}
	if stDoc.Switcher.Accounts[0].Email != "active.clean@gmail.com" || stDoc.Switcher.Accounts[1].Email != "disabled.clean@gmail.com" {
		t.Fatalf("expected active.clean first and disabled.clean ABOVE ToS accounts, got [0]=%s [1]=%s", stDoc.Switcher.Accounts[0].Email, stDoc.Switcher.Accounts[1].Email)
	}
	for idx := 2; idx < 5; idx++ {
		if !stDoc.Switcher.Accounts[idx].TosBlocked || stDoc.Switcher.Accounts[idx].SkipReason != "tos_restricted" {
			t.Fatalf("expected bottom row[%d] to be tos_restricted, got %+v", idx, stDoc.Switcher.Accounts[idx])
		}
	}

	// 4. GET / serves red-highlighted .tos-restricted-row, #tosRestrictedBanner, bottom column sort, and openAppealAccount UI.
	uiResp, err := http.Get(ts.URL + "/")
	if err != nil || uiResp.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: %v", err)
	}
	var uiBuf bytes.Buffer
	_, _ = uiBuf.ReadFrom(uiResp.Body)
	_ = uiResp.Body.Close()
	html := uiBuf.String()
	for _, token := range []string{
		"tos-restricted-row",
		"tosRestrictedBanner",
		"isTosRestrictedRowJs",
		"isBanned403RowJs",
		"tabAccountsActive",
		"tabAccountsBanned",
		"switchAccountViewTab",
		"openAppealAccount",
		"Kháng nghị",
	} {
		if !strings.Contains(html, token) {
			t.Fatalf("expected Control Center HTML to contain %q", token)
		}
	}
	if strings.Contains(html, `onclick="deleteAccount(`) {
		t.Fatal("expected Control Center HTML NOT to render destructive deleteAccount buttons on account rows")
	}
}
