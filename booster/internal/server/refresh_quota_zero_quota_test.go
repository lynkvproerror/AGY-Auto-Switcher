package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/server"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestRefreshQuotaAll_ZeroQuotaActiveNeverSendsUncutPrimingRequests(t *testing.T) {
	var primeGenerateCalls atomic.Int32
	var quotaSummaryCalls atomic.Int32

	upSrv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "proj-untouched",
				"currentTier":             map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		case strings.Contains(r.URL.Path, ":retrieveUserQuotaSummary"):
			quotaSummaryCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 1.0},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 1.0},
						},
					},
					{
						"displayName": "Claude and GPT models",
						"buckets": []map[string]any{
							{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 1.0},
							{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 1.0},
						},
					},
				},
			})
		case strings.Contains(r.URL.Path, ":retrieveUserQuota"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"buckets": []map[string]any{
					{"modelId": "gemini-4-carbon-high", "remainingFraction": 1.0},
					{"modelId": "claude-opus-5-5-high", "remainingFraction": 1.0},
				},
			})
		case strings.Contains(r.URL.Path, ":fetchAvailableModels"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"models": map[string]any{
					"gemini-4-carbon-low":   map[string]any{"displayName": "Gemini Carbon (Low)"},
					"claude-sonnet-5-5-low": map[string]any{"displayName": "Claude Sonnet 5.5 (Low)"},
				},
			})
		case strings.Contains(r.URL.Path, ":generateContent"):
			primeGenerateCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"response": map[string]any{
					"candidates": []map[string]any{
						{"content": map[string]any{"role": "model", "parts": []map[string]any{{"text": "1"}}}, "finishReason": "STOP"},
					},
				},
			})
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	upSrv.Start()
	defer upSrv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "untouched.pro@example.com",
		AccessToken:  "tok-untouched",
		RefreshToken: "rt-untouched",
		Expiry:       time.Now().Add(2 * time.Hour),
		Tier:         "PRO",
		ProjectID:    "proj-untouched",
		Status:       "on",
	}); err != nil {
		t.Fatal(err)
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := switcher.DefaultConfig()
	cfg.AutoPrimeTimers = true
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), upSrv.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:                 vStore,
		Config:                cfgStore,
		Quotas:                qs,
		PrimeStepDelay:        1 * time.Millisecond,
		EnableNativeClaudeCut: true,
		NativeClaudeInsecure:  true,
		WriteCredentials:      func(vault.StoredCredential) error { return nil },
	})
	ccpaProxy := eng.AttachNewCloudCodeProxyWithRelay(upSrv.URL, []string{"off"})
	defer func() {
		if nc := ccpaProxy.NativeClaudeEngine(); nc != nil {
			nc.Close()
		}
	}()

	if !eng.IsClaudeRelayActive() || !eng.IsGeminiZeroQuotaActive() {
		t.Fatalf("expected both Claude and Gemini Zero-Quota protection active")
	}

	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetCloudCodeProxy(ccpaProxy)

	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	resp, err := http.Post(ts.URL+"/api/switcher/refresh-quota", "application/json", strings.NewReader(`{"email":""}`))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/switcher/refresh-quota failed: %v %v", resp, err)
	}
	_ = resp.Body.Close()

	// Wait for background RefreshQuotas + PrimeUntouchedTimers goroutine to finish
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if quotaSummaryCalls.Load() >= 1 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(200 * time.Millisecond)

	if got := primeGenerateCalls.Load(); got != 0 {
		t.Fatalf("CRITICAL: global refresh-quota sent %d un-cut :generateContent priming requests while Zero-Quota protection was active (expected 0)!", got)
	}
}
