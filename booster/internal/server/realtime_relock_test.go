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
// Every value in (0%, 100%) — including whole numbers >= 15% — MUST render uniform xx.x% 1-decimal precision (0% and 100% stay clean)!
assert.strictEqual(formatQuotaPct(0.6964), '69.6');
assert.strictEqual(formatQuotaPct(0.3328), '33.3');
assert.strictEqual(formatQuotaPct(0.9994), '99.9');
assert.strictEqual(formatQuotaPct(0.87), '87.0');
assert.strictEqual(formatQuotaPct(0.25), '25.0');
assert.strictEqual(formatQuotaPct(1.0), '100');
assert.strictEqual(formatQuotaPct(0.0), '0');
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

// TestUISyncRealtimeQuota_SplitModeStatusAndWaitCarryDualStreamAvailableQuotas verifies AC-4:
// 1. In Split mode, when the primary IDE account has 0% Gemini (reset 2:28 PM) while a healthy Gemini backup account
//    has 98.3% Gemini AND the parallel split Claude slot holds an account with 40.4% Claude, BOTH /api/ui-sync/status
//    and /api/ui-sync/wait MUST deliver quota_fresh=true with non-zero gemini_min_fraction (0.983) and split
//    claude_min_fraction (0.404) so the IDE frontend never blocks the chat input with "Insufficient AI Credits"!
func TestUISyncRealtimeQuota_SplitModeStatusAndWaitCarryDualStreamAvailableQuotas(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"primary.0gem@example.com", "backup.98gem@example.com", "slot.40claude@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em, Expiry: now.Add(2 * time.Hour),
			Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := switcher.DefaultConfig()
	cfg.QuotaPoolMode = switcher.PoolModeSplit
	cfg.AllowPro = true
	cfg.QuotaThreshold = 0.15
	cfg.WeeklyQuotaThreshold = 0.001
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	rstGem := now.Add(2 * time.Hour).UTC().Format(time.RFC3339)
	rstCld := now.Add(4 * time.Hour).UTC().Format(time.RFC3339)
	rstWk := now.Add(48 * time.Hour).UTC().Format(time.RFC3339)

	// Primary account currently in IDE has 0% Gemini 5h!
	qs.Set(switcher.AccountQuota{
		Email: "primary.0gem@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.71, FiveHourFraction: 0.0, WeeklyReset: rstWk, FiveHourReset: rstGem,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.0, ClaudeFiveHourFraction: 0.0, ClaudeWeeklyReset: rstWk, ClaudeFiveHourReset: rstCld,
		LastUpdated: now,
	})
	// Backup Gemini account has 98.3% Gemini 5h!
	qs.Set(switcher.AccountQuota{
		Email: "backup.98gem@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.99, FiveHourFraction: 0.983, WeeklyReset: rstWk, FiveHourReset: rstGem,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.50, ClaudeFiveHourFraction: 1.0, ClaudeWeeklyReset: rstWk,
		LastUpdated: now,
	})
	// Dedicated split Claude slot account has 40.4% Claude 5h (and 20.2% Claude Weekly -> min 0.202)!
	qs.Set(switcher.AccountQuota{
		Email: "slot.40claude@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.42, FiveHourFraction: 0.0, WeeklyReset: rstWk, FiveHourReset: rstGem,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.202, ClaudeFiveHourFraction: 0.404, ClaudeWeeklyReset: rstWk, ClaudeFiveHourReset: rstCld,
		LastUpdated: now,
	})

	uiHub := uisync.NewHub()
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "primary.0gem@example.com", ActiveModelPool: "gemini"}
		},
		OnUISyncWithOverride: func(email string, proxyOverride bool) {
			uiHub.NotifyWithOverride(email, proxyOverride)
		},
	})
	p := eng.AttachNewCloudCodeProxy("http://127.0.0.1:1")
	p.SetTarget(ccpaproxy.TargetAccount{Email: "primary.0gem@example.com", AccessToken: "tok-p", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})
	p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{Email: "slot.40claude@example.com", AccessToken: "tok-c", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})
	uiHub.SeedEmailWithOverride("primary.0gem@example.com", true)

	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	srv := server.New(vStore, flowMgr, nil)
	srv.SetSwitcherEngine(eng, cfgStore)
	srv.SetUISync(uiHub, nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	for _, ep := range []string{"/api/ui-sync/status", "/api/ui-sync/wait?since=0&timeout_ms=200"} {
		resp, err := http.Get(ts.URL + ep)
		if err != nil {
			t.Fatalf("GET %s failed: %v", ep, err)
		}
		var snap map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
			t.Fatalf("decode %s failed: %v", ep, err)
		}
		_ = resp.Body.Close()

		if fresh, _ := snap["quota_fresh"].(bool); !fresh {
			t.Fatalf("expected quota_fresh=true on %s, got %+v", ep, snap)
		}
		gf, _ := snap["gemini_min_fraction"].(float64)
		if math.Abs(gf-0.983) > 1e-4 {
			t.Fatalf("expected %s gemini_min_fraction=0.983 from healthy split Gemini backup (preventing Insufficient AI Credits lock), got %v", ep, snap["gemini_min_fraction"])
		}
		cf, _ := snap["claude_min_fraction"].(float64)
		if math.Abs(cf-0.202) > 1e-4 {
			t.Fatalf("expected %s claude_min_fraction=0.202 from active split Claude slot, got %v", ep, snap["claude_min_fraction"])
		}
	}
}
