package server_test

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os/exec"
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

func TestRelockProxyAndUISyncRealtimeQuota_EndpointContractAndCoalescing(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "live@example.com", AccessToken: "tok-live", RefreshToken: "rt-live",
		Expiry: now.Add(time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
	}); err != nil {
		t.Fatal(err)
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	gemReset := now.Add(3 * time.Hour).Format(time.RFC3339)
	cldReset := now.Add(48 * time.Hour).Format(time.RFC3339)
	qs.Set(switcher.AccountQuota{
		Email:                  "live@example.com",
		Tier:                   "PRO",
		TierVerified:           true,
		ProjectID:              "aicode-consumers",
		WeeklyFraction:         0.634,
		FiveHourFraction:       0.516,
		ClaudeWeeklyFraction:   0.942,
		ClaudeFiveHourFraction: 0.980,
		HasClaudeQuota:         true,
		MinModelFraction:       0.516,
		WeeklyReset:            now.Add(96 * time.Hour).Format(time.RFC3339),
		FiveHourReset:          gemReset,
		ClaudeWeeklyReset:      cldReset,
		LastUpdated:            now,
	})

	var mu sync.Mutex
	lsEndpointURL := ccpaproxy.DefaultUpstreamBaseURL
	var forceCalls atomic.Int32

	uiHub := uisync.NewHub()
	uiHub.Notify("live@example.com")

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
			return []uint32{71001}, nil
		},
		ForceBindCloudCodeURL: func(_ context.Context, url string) ([]uint32, error) {
			forceCalls.Add(1)
			mu.Lock()
			lsEndpointURL = url
			mu.Unlock()
			return []uint32{71001}, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{
				Email:               "live@example.com",
				ActiveModelPool:     "gemini",
				ActiveModelFraction: 0.99993336,
				MinModelFraction:    0.99993336,
				HasModelQuota:       true,
				HasActiveModelQuota: true,
			}
		},
	})
	_ = eng.AttachNewCloudCodeProxy("http://127.0.0.1:1")

	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	srv := server.New(vStore, flowMgr, nil)
	srv.SetSwitcherEngine(eng, cfgStore)
	srv.SetUISync(uiHub, nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	wantProxyURL := ts.URL + ccpaproxy.DefaultMountPrefix
	eng.SetProxyEndpointURL(wantProxyURL)
	forceCalls.Store(0)

	// 1. OPTIONS + POST /api/ui-sync/relock-proxy MUST return 204 No Content with CORS * and re-lock drifted lsEndpointURL!
	optReq, _ := http.NewRequest(http.MethodOptions, ts.URL+"/api/ui-sync/relock-proxy", nil)
	optResp, err := http.DefaultClient.Do(optReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = optResp.Body.Close()
	if optResp.StatusCode != http.StatusNoContent || optResp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("expected OPTIONS /api/ui-sync/relock-proxy 204 + CORS *, got %d hdr=%q", optResp.StatusCode, optResp.Header.Get("Access-Control-Allow-Origin"))
	}

	mu.Lock()
	lsEndpointURL = ccpaproxy.DefaultUpstreamBaseURL
	mu.Unlock()

	postResp, err := http.Post(ts.URL+"/api/ui-sync/relock-proxy", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	_ = postResp.Body.Close()
	if postResp.StatusCode != http.StatusNoContent || postResp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("expected POST /api/ui-sync/relock-proxy 204 + CORS *, got %d", postResp.StatusCode)
	}

	deadline := time.Now().Add(350 * time.Millisecond)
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
	gotURL := lsEndpointURL
	mu.Unlock()
	if gotURL != wantProxyURL {
		t.Fatalf("expected POST /api/ui-sync/relock-proxy to re-lock lsEndpointURL to %q, got %q", wantProxyURL, gotURL)
	}

	// 2. GET /api/ui-sync/status MUST include live quota_fresh, gemini_min_fraction, gemini_reset_time, claude_min_fraction, claude_reset_time, has_claude_quota!
	stResp, err := http.Get(ts.URL + "/api/ui-sync/status")
	if err != nil {
		t.Fatal(err)
	}
	var snap map[string]any
	if err := json.NewDecoder(stResp.Body).Decode(&snap); err != nil {
		t.Fatal(err)
	}
	_ = stResp.Body.Close()
	if fresh, _ := snap["quota_fresh"].(bool); !fresh {
		t.Fatalf("expected quota_fresh=true in /api/ui-sync/status, got %+v", snap)
	}
	if gf, _ := snap["gemini_min_fraction"].(float64); math.Abs(gf-0.516) > 1e-6 {
		t.Fatalf("expected gemini_min_fraction=0.516, got %v", snap["gemini_min_fraction"])
	}
	if gr, _ := snap["gemini_reset_time"].(string); gr != gemReset {
		t.Fatalf("expected gemini_reset_time=%q, got %v", gemReset, snap["gemini_reset_time"])
	}
	if cf, _ := snap["claude_min_fraction"].(float64); math.Abs(cf-0.942) > 1e-6 {
		t.Fatalf("expected claude_min_fraction=0.942, got %v", snap["claude_min_fraction"])
	}
	if cr, _ := snap["claude_reset_time"].(string); cr != cldReset {
		t.Fatalf("expected claude_reset_time=%q, got %v", cldReset, snap["claude_reset_time"])
	}
	if hc, _ := snap["has_claude_quota"].(bool); !hc {
		t.Fatalf("expected has_claude_quota=true, got %v", snap["has_claude_quota"])
	}
}

func TestUISyncRealtimeQuota_ControlCenterSubPercentPrecisionPreservingWholeIntegers(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	srv := server.New(vStore, flowMgr, nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	rawHTML, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	html := string(rawHTML)

	startIdx := strings.Index(html, "function quotaPctValue(frac)")
	endIdx := strings.Index(html, "function formatLocalResetTooltip(")
	if startIdx < 0 || endIdx <= startIdx {
		t.Fatal("could not locate quotaPctValue and formatQuotaPct in index.html")
	}

	js := html[startIdx:endIdx] + `
const assert = require('assert');
// Fractional values >= 15% MUST render 0.1% precision so real-time token burn is immediately visible!
assert.strictEqual(formatQuotaPct(0.6964), '69.6');
assert.strictEqual(formatQuotaPct(0.3328), '33.3');
assert.strictEqual(formatQuotaPct(0.9994), '99.9');
// Whole numbers >= 15% and 0% / 100% MUST preserve clean integer strings!
assert.strictEqual(formatQuotaPct(0.87), '87');
assert.strictEqual(formatQuotaPct(1.0), '100');
assert.strictEqual(formatQuotaPct(0.0), '0');
// Sub-15% values MUST preserve 1-decimal formatting including X.0 (e.g. '8.0', '5.2', '0.1')!
assert.strictEqual(formatQuotaPct(0.08), '8.0');
assert.strictEqual(formatQuotaPct(0.052), '5.2');
assert.strictEqual(formatQuotaPct(0.0002), '0.1');
`
	cmd := exec.Command("node", "-e", js)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Control Center formatQuotaPct verification failed: %v\n%s", err, string(out))
	}
}
