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
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func newMockBypassQuotaRelayServer(t *testing.T, onClaudeStream func(r *http.Request, rawBody []byte)) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/healthz" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true,"port":18995,"mountPrefix":"/cloudcode-pa","toolMode":"native_tool_pad"}`))
			return
		}
		raw, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		if onClaudeStream != nil {
			onClaudeStream(r, raw)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"relay_cut_ok\"}]}}]}\n\n"))
	}))
}

func TestCoopRelayModes_AutoPrimeSuppressesBackgroundClaudePingsWhenRelayActive_PreservesGeminiAndManual(t *testing.T) {
	now := time.Now().UTC()
	var gemPrimes atomic.Int64
	var claudePrimes atomic.Int64

	cloudSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		switch {
		case strings.Contains(r.URL.Path, ":fetchAvailableModels"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"models":{"gemini-3.1-pro-low":{"displayName":"Gemini 3.1 Pro (Low)","model":"gemini-3.1-pro-low","quotaInfo":{"remainingFraction":1.0,"resetTime":"2026-04-21T00:00:00Z"}},"claude-sonnet-4-6":{"displayName":"Claude Sonnet 4.6","model":"claude-sonnet-4-6","quotaInfo":{"remainingFraction":1.0}}}}`))
		case strings.Contains(r.URL.Path, ":retrieveUserQuota"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"buckets":[
				{"bucketId":"gemini-weekly","remainingFraction":1.0},
				{"bucketId":"gemini-5h","remainingFraction":1.0},
				{"bucketId":"3p-weekly","remainingFraction":1.0},
				{"bucketId":"3p-5h","remainingFraction":1.0}
			]}`))
		case strings.Contains(r.URL.Path, ":loadCodeAssist"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"cloudaicompanionProject":"aicode-consumers","paidTier":{"id":"g1-pro-tier","name":"Google AI Pro"},"currentTier":{"id":"g1-pro-tier","name":"Google AI Pro"}}`))
		case strings.Contains(r.URL.Path, ":streamGenerateContent") || strings.Contains(r.URL.Path, ":generateContent"):
			mod := ccpaproxy.ExtractEnvelopeModelID(raw, false)
			if ccpaproxy.IsAnthropicClaudeModel(mod) {
				claudePrimes.Add(1)
			} else {
				gemPrimes.Add(1)
			}
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("data: {\"candidates\":[{}]}\n\n"))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer cloudSrv.Close()

	relaySrv := newMockBypassQuotaRelayServer(t, nil)
	defer relaySrv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "p1@example.com", AccessToken: "tok-p1", RefreshToken: "rt-p1",
		Expiry: now.Add(2 * time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
	}); err != nil {
		t.Fatal(err)
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := switcher.DefaultConfig()
	cfg.QuotaPoolMode = switcher.PoolModeAuto
	cfg.AutoPrimeTimers = true
	cfg.PreWarm5hCount = 2
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), cloudSrv.URL)
	qs.Set(switcher.AccountQuota{
		Email:                  "p1@example.com",
		Tier:                   "PRO",
		TierVerified:           true,
		ProjectID:              "aicode-consumers",
		WeeklyFraction:         1.0,
		FiveHourFraction:       1.0,
		WeeklyReset:            "",
		FiveHourReset:          "",
		HasClaudeQuota:         true,
		ClaudeWeeklyFraction:   1.0,
		ClaudeFiveHourFraction: 1.0,
		ClaudeWeeklyReset:      "",
		ClaudeFiveHourReset:    "",
		LastUpdated:            now,
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		PrimeStepDelay:   time.Millisecond,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "p1@example.com", ActiveModelPool: "gemini"}
		},
	})
	p := eng.AttachNewCloudCodeProxyWithRelay(cloudSrv.URL, []string{relaySrv.URL})
	p.SetTarget(ccpaproxy.TargetAccount{Email: "p1@example.com", AccessToken: "tok-p1", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})

	ctx := context.Background()
	// 1. Background Auto-Prime (Manual=false) while BypassQuota Relay is live:
	// MUST prime Gemini timers normally, and MUST NOT touch Claude 100.0% quota directly!
	if _, err := eng.PrimeTimersWithOptions(ctx, switcher.PrimeOptions{Manual: false}); err != nil {
		t.Fatalf("background PrimeTimersWithOptions failed: %v", err)
	}
	if gemPrimes.Load() == 0 {
		t.Fatalf("expected Gemini untouched timers primed in background even when BypassQuota Relay is active")
	}
	if claudePrimes.Load() != 0 {
		t.Fatalf("expected 0 direct background Claude prime pings when BypassQuota Relay is active, got %d", claudePrimes.Load())
	}

	// 2. Explicit Manual Prime (Manual=true, Pool=claude) still honors operator's manual request!
	if _, err := eng.PrimeTimersWithOptions(ctx, switcher.PrimeOptions{Manual: true, Pool: switcher.PoolModeClaude, IncludeActive: true}); err != nil {
		t.Fatalf("manual PrimeTimersWithOptions failed: %v", err)
	}
	if claudePrimes.Load() == 0 {
		t.Fatalf("expected manual operator-requested Claude prime to still execute")
	}
}

func TestCoopRelayModes_UnifiedAutoMode_KeepsPositiveBelowThresholdClaudeSteady_RotatesOnlyOnZeroOrGeminiDrop(t *testing.T) {
	now := time.Now().UTC()
	wkRst := now.Add(72 * time.Hour).Format(time.RFC3339)
	fhRst := now.Add(3 * time.Hour).Format(time.RFC3339)

	cloudSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"google_gem_ok\"}]}}]}\n\n"))
	}))
	defer cloudSrv.Close()

	var mu sync.Mutex
	var lastRelayTarget string
	var lastRelayOffloaded string
	relaySrv := newMockBypassQuotaRelayServer(t, func(r *http.Request, _ []byte) {
		mu.Lock()
		lastRelayTarget = r.Header.Get("X-Agy-Target-Email")
		lastRelayOffloaded = r.Header.Get("X-Agy-Offloaded")
		mu.Unlock()
	})
	defer relaySrv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, a := range []struct{ email, tok string }{
		{"acc-a@example.com", "tok-a"},
		{"acc-b@example.com", "tok-b"},
	} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: a.email, AccessToken: a.tok, RefreshToken: "rt-" + a.tok,
			Expiry: now.Add(2 * time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := switcher.DefaultConfig()
	cfg.QuotaPoolMode = switcher.PoolModeAuto // Gộp chung 1 tài khoản
	cfg.AutoSwitchEnabled = true
	cfg.QuotaThreshold = 0.15 // 15% warning threshold
	cfg.WeeklyQuotaThreshold = 0.10
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), cloudSrv.URL)
	// acc-a: Gemini healthy (80%), Claude at 6% (below 15% threshold, strictly > 0% immortal via BypassQuota!)
	qA := switcher.AccountQuota{
		Email: "acc-a@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.80, FiveHourFraction: 0.80, WeeklyReset: wkRst, FiveHourReset: fhRst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.50, ClaudeFiveHourFraction: 0.06, ClaudeWeeklyReset: wkRst, ClaudeFiveHourReset: fhRst,
		LastUpdated: now,
	}
	qB := switcher.AccountQuota{
		Email: "acc-b@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.90, FiveHourFraction: 0.90, WeeklyReset: wkRst, FiveHourReset: fhRst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.90, ClaudeFiveHourFraction: 0.90, ClaudeWeeklyReset: wkRst, ClaudeFiveHourReset: fhRst,
		LastUpdated: now,
	}
	qs.Set(qA)
	qs.Set(qB)

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) {
			return []idlegate.ProcessInfo{
				{PID: 100, PPID: 1, ExeName: "language_server.exe"},
			}, nil
		}),
		idlegate.WithTurnQuerier(func(time.Time) (int, error) { return 3, nil }),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASCoopRelayModes_%d`, time.Now().UnixNano()),
		PollInterval:    15 * time.Millisecond,
		ReleaseDebounce: 50 * time.Millisecond,
		Enabled:         true,
	})
	if err != nil {
		t.Fatal(err)
	}
	gateCtx, gateCancel := context.WithCancel(context.Background())
	defer gateCancel()
	go gate.Run(gateCtx)
	time.Sleep(35 * time.Millisecond)

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		IdleGate:         gate,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{
				Email:             "acc-a@example.com",
				ActiveModelPool:   "claude",
				HasClaudeQuota:    true,
				ClaudeMinFraction: 0.06,
			}
		},
	})
	p := eng.AttachNewCloudCodeProxyWithRelay(cloudSrv.URL, []string{relaySrv.URL})
	p.SetTarget(ccpaproxy.TargetAccount{Email: "acc-a@example.com", AccessToken: "tok-a", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})
	eng.SetProxyEndpointURL("http://127.0.0.1:18990/cloudcode-pa")

	boosterSrv := httptest.NewServer(p)
	defer boosterSrv.Close()

	// 1. Send Claude stream on acc-a (6% < 15% threshold, totalLoad=3): MUST stay on acc-a without pre_gen_claude_burst_threshold hop!
	resp1, err := http.Post(
		boosterSrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"aicode-consumers","model":"claude-sonnet-4-6-thinking","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp1.Body)
	_ = resp1.Body.Close()

	mu.Lock()
	gotTarget1, gotOff1 := lastRelayTarget, lastRelayOffloaded
	mu.Unlock()
	if gotTarget1 != "acc-a@example.com" || gotOff1 != "0" {
		t.Fatalf("expected 6%% positive Claude account acc-a to serve steady via Relay in Unified Auto mode, got target=%q offloaded=%q", gotTarget1, gotOff1)
	}

	// WatchLoop trigger evaluation in Unified Auto mode MUST NOT switch away from acc-a while Claude > 0% (6%) and Gemini=80%!
	sumA := &idlegate.UserQuotaCreditsSummary{
		Email: "acc-a@example.com", ActiveModelPool: "claude",
		HasClaudeQuota: true, ClaudeMinFraction: 0.06,
		HasGeminiQuota: true, GeminiMinFraction: 0.80,
	}
	if _, reason := eng.EvaluateAutoSwitchTriggerLive(sumA, qA, true, cfg, false, 3, 0, 0); reason != "" {
		t.Fatalf("expected NO auto-switch trigger on 6%% positive Claude when BypassQuota Relay is active, got reason=%q", reason)
	}

	// Also send a Gemini step (so both gemRecent && claudeRecent are true): MUST still NOT switch while Gemini=80%!
	respGem, err := http.Post(
		boosterSrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"aicode-consumers","model":"gemini-3.1-pro-high","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(respGem.Body)
	_ = respGem.Body.Close()
	if _, reason := eng.EvaluateAutoSwitchTriggerLive(sumA, qA, true, cfg, false, 3, 0, 0); reason != "" {
		t.Fatalf("expected concurrent Gemini(80%%)+Claude(6%%) in Unified Auto mode to stay steady on acc-a, got reason=%q", reason)
	}

	// 2. Now acc-a's Claude hits 0% -> WatchLoop trigger AND pre-gen proxy failover MUST immediately rotate to acc-b!
	qAZeroCl := qA
	qAZeroCl.ClaudeFiveHourFraction = 0.0
	qs.Set(qAZeroCl)
	sumAZero := &idlegate.UserQuotaCreditsSummary{
		Email: "acc-a@example.com", ActiveModelPool: "claude",
		HasClaudeQuota: true, ClaudeMinFraction: 0.0,
		HasGeminiQuota: true, GeminiMinFraction: 0.80,
	}
	if _, reason := eng.EvaluateAutoSwitchTriggerLive(sumAZero, qAZeroCl, true, cfg, false, 1, 0, 0); reason == "" {
		t.Fatalf("expected immediate auto-switch trigger when Unified Auto account hits 0%% Claude")
	}

	resp2, err := http.Post(
		boosterSrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"aicode-consumers","model":"claude-sonnet-4-6-thinking","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp2.Body)
	_ = resp2.Body.Close()
	mu.Lock()
	gotTarget2 := lastRelayTarget
	mu.Unlock()
	if gotTarget2 != "acc-b@example.com" {
		t.Fatalf("expected 0%% Claude on acc-a to pre-gen rescue onto acc-b@example.com and chain through Relay, got %q", gotTarget2)
	}
}

func TestCoopRelayModes_SplitMode_KeepsPositiveBelowThresholdClaudeSlotSteady_WithoutChurn(t *testing.T) {
	now := time.Now().UTC()
	wkRst := now.Add(72 * time.Hour).Format(time.RFC3339)
	fhRst := now.Add(3 * time.Hour).Format(time.RFC3339)

	cloudSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"candidates\":[{}]}\n\n"))
	}))
	defer cloudSrv.Close()

	var mu sync.Mutex
	var seenTarget, seenPrimary, seenOffloaded string
	relaySrv := newMockBypassQuotaRelayServer(t, func(r *http.Request, _ []byte) {
		mu.Lock()
		seenTarget = r.Header.Get("X-Agy-Target-Email")
		seenPrimary = r.Header.Get("X-Agy-Primary-Email")
		seenOffloaded = r.Header.Get("X-Agy-Offloaded")
		mu.Unlock()
	})
	defer relaySrv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, a := range []struct{ email, tok, tier string }{
		{"gem-free@example.com", "tok-gem", "FREE"},
		{"cl-5pct@example.com", "tok-cl5", "PRO"},
		{"cl-90pct@example.com", "tok-cl90", "PRO"},
	} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: a.email, AccessToken: a.tok, RefreshToken: "rt-" + a.tok,
			Expiry: now.Add(2 * time.Hour), Tier: a.tier, ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := switcher.DefaultConfig()
	cfg.QuotaPoolMode = switcher.PoolModeSplit // Tách riêng 2 luồng
	cfg.AutoSwitchEnabled = true
	cfg.AllowFree = true
	cfg.AllowPro = true
	cfg.QuotaThreshold = 0.15 // 15% threshold
	cfg.WeeklyQuotaThreshold = 0.10
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), cloudSrv.URL)
	qs.Set(switcher.AccountQuota{
		Email: "gem-free@example.com", Tier: "FREE", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.95, FiveHourFraction: 0.95, WeeklyReset: wkRst,
		HasClaudeQuota: false, LastUpdated: now,
	})
	qs.Set(switcher.AccountQuota{
		Email: "cl-5pct@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.50, FiveHourFraction: 0.50, WeeklyReset: wkRst, FiveHourReset: fhRst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.40, ClaudeFiveHourFraction: 0.05, ClaudeWeeklyReset: wkRst, ClaudeFiveHourReset: fhRst,
		LastUpdated: now,
	})
	qs.Set(switcher.AccountQuota{
		Email: "cl-90pct@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.90, FiveHourFraction: 0.90, WeeklyReset: wkRst, FiveHourReset: fhRst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.90, ClaudeFiveHourFraction: 0.90, ClaudeWeeklyReset: wkRst, ClaudeFiveHourReset: fhRst,
		LastUpdated: now,
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "gem-free@example.com", ActiveModelPool: "gemini"}
		},
	})
	p := eng.AttachNewCloudCodeProxyWithRelay(cloudSrv.URL, []string{relaySrv.URL})
	p.SetTarget(ccpaproxy.TargetAccount{Email: "gem-free@example.com", AccessToken: "tok-gem", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})
	p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{Email: "cl-5pct@example.com", AccessToken: "tok-cl5", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})

	boosterSrv := httptest.NewServer(p)
	defer boosterSrv.Close()

	ctx := context.Background()
	// Even though cl-90pct (90% > 15%) exists, cl-5pct (5% > 0%) MUST stay steady in Split mode while BypassQuota Relay is active!
	if rotated, _ := eng.EvacuateSplitClaudeSlotIfInvalid(ctx, "periodic"); rotated {
		t.Fatalf("expected 5%% positive Claude slot cl-5pct NOT evicted when BypassQuota Relay is active")
	}
	if rotated, _ := eng.ProactiveRotateSplitClaudeSlotIfNeeded(ctx); rotated {
		t.Fatalf("expected 5%% positive Claude slot cl-5pct NOT proactively rotated when BypassQuota Relay is active")
	}

	resp, err := http.Post(
		boosterSrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"aicode-consumers","model":"claude-opus-4-6-thinking","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	mu.Lock()
	gotT, gotP, gotO := seenTarget, seenPrimary, seenOffloaded
	mu.Unlock()
	if gotT != "cl-5pct@example.com" || gotP != "gem-free@example.com" || gotO != "1" {
		t.Fatalf("expected Split Claude step served by cl-5pct via Relay with primary=gem-free offloaded=1, got target=%q primary=%q offloaded=%q", gotT, gotP, gotO)
	}

	// Verify Stats JSON contract in Split mode
	stJSON, _ := json.Marshal(p.SnapshotStats())
	if !strings.Contains(string(stJSON), `"claude_3p_target_email":"cl-5pct@example.com"`) || !strings.Contains(string(stJSON), `"claude_3p_offloaded_steps":1`) {
		t.Fatalf("expected Split offloaded stats reflected in SnapshotStats JSON, got %s", string(stJSON))
	}

	// Once cl-5pct actually hits 0% Claude, EvacuateSplitClaudeSlotIfInvalid MUST immediately rotate slot to cl-90pct!
	qs.Set(switcher.AccountQuota{
		Email: "cl-5pct@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.50, FiveHourFraction: 0.50, WeeklyReset: wkRst, FiveHourReset: fhRst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.40, ClaudeFiveHourFraction: 0.0, ClaudeWeeklyReset: wkRst, ClaudeFiveHourReset: fhRst,
		LastUpdated: now,
	})
	rotated, nextEmail := eng.EvacuateSplitClaudeSlotIfInvalid(ctx, "zero_check")
	if !rotated || nextEmail != "cl-90pct@example.com" {
		t.Fatalf("expected 0%% Claude slot evicted onto cl-90pct@example.com, got rotated=%v next=%q", rotated, nextEmail)
	}
}
