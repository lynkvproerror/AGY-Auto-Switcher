package switcher_test

import (
	"context"
	"io"
	"math"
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

func TestConcurrencyRefreshCadence_ScalesInverselyWithAgentsSubagentsAndInFlightSteps(t *testing.T) {
	c1 := switcher.ComputeConcurrencyRefreshCadence(1, 0, 0)
	c2 := switcher.ComputeConcurrencyRefreshCadence(1, 1, 0)
	c4 := switcher.ComputeConcurrencyRefreshCadence(2, 2, 0)
	c6 := switcher.ComputeConcurrencyRefreshCadence(1, 1, 6)

	if c1.Load != 1 || c2.Load != 2 || c4.Load != 4 || c6.Load != 6 {
		t.Fatalf("unexpected loads: c1=%d c2=%d c4=%d c6=%d", c1.Load, c2.Load, c4.Load, c6.Load)
	}
	if !(c6.ActivePollInterval < c4.ActivePollInterval && c4.ActivePollInterval < c2.ActivePollInterval && c2.ActivePollInterval < c1.ActivePollInterval) {
		t.Fatalf("expected ActivePollInterval to decrease strictly with load: 1=%v 2=%v 4=%v 6=%v",
			c1.ActivePollInterval, c2.ActivePollInterval, c4.ActivePollInterval, c6.ActivePollInterval)
	}
	if !(c6.DoneStepMinInterval < c4.DoneStepMinInterval && c4.DoneStepMinInterval < c2.DoneStepMinInterval && c2.DoneStepMinInterval < c1.DoneStepMinInterval) {
		t.Fatalf("expected DoneStepMinInterval to decrease strictly with load: 1=%v 2=%v 4=%v 6=%v",
			c1.DoneStepMinInterval, c2.DoneStepMinInterval, c4.DoneStepMinInterval, c6.DoneStepMinInterval)
	}
	if !(c6.ProxySwitchCooldown < c4.ProxySwitchCooldown && c4.ProxySwitchCooldown < c1.ProxySwitchCooldown) {
		t.Fatalf("expected ProxySwitchCooldown to decrease with load: 1=%v 4=%v 6=%v",
			c1.ProxySwitchCooldown, c4.ProxySwitchCooldown, c6.ProxySwitchCooldown)
	}
	if c6.ActivePollInterval > 650*time.Millisecond || c6.DoneStepMinInterval > 220*time.Millisecond || c6.ProxySwitchCooldown > 650*time.Millisecond {
		t.Fatalf("expected high-concurrency (N>=6) cadence <= 650ms poll / <= 220ms done / <= 650ms cooldown, got %+v", c6)
	}
	if ccpaproxy.MaxFailoverAttempts < 24 {
		t.Fatalf("expected ccpaproxy.MaxFailoverAttempts >= 24 for large multi-agent pools, got %d", ccpaproxy.MaxFailoverAttempts)
	}
}

func TestAutoPoolEscalatesToBothUnderConcurrentGeminiAndClaude_PreventingPingPong(t *testing.T) {
	now := time.Now().UTC()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("data: {}\n\n"))
	}))
	defer upstream.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, a := range []struct{ email, tok string }{
		{"active.lowgem@example.com", "tok-lowgem"},
		{"gem.only.clzero@example.com", "tok-clzero"},
		{"dual.healthy@example.com", "tok-dual"},
	} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: a.email, AccessToken: a.tok, RefreshToken: "rt-" + a.tok, Expiry: now.Add(2 * time.Hour),
			Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := switcher.DefaultConfig()
	cfg.QuotaPoolMode = switcher.PoolModeAuto
	cfg.QuotaThreshold = 0.20
	cfg.WeeklyQuotaThreshold = 0.01
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	rst := now.Add(36 * time.Hour).Format(time.RFC3339)
	// Current account has Gemini 5h <= 20% (needs auto-switch).
	qs.Set(switcher.AccountQuota{
		Email: "active.lowgem@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.80, FiveHourFraction: 0.12, WeeklyReset: rst, FiveHourReset: rst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.80, ClaudeFiveHourFraction: 0.90, ClaudeWeeklyReset: rst, ClaudeFiveHourReset: rst, LastUpdated: now,
	})
	// Candidate 1 has higher Gemini burn urgency (100% Gem) BUT Claude 5h = 0% (like ulsavan95 in 03:28 ping-pong log!).
	qs.Set(switcher.AccountQuota{
		Email: "gem.only.clzero@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 1.00, FiveHourFraction: 1.00, WeeklyReset: rst, FiveHourReset: now.Add(2 * time.Hour).Format(time.RFC3339),
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.50, ClaudeFiveHourFraction: 0.00, ClaudeWeeklyReset: rst, ClaudeFiveHourReset: rst, LastUpdated: now,
	})
	// Candidate 2 has BOTH Gemini (88%/100%) and Claude (60%/100%) healthy!
	qs.Set(switcher.AccountQuota{
		Email: "dual.healthy@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.88, FiveHourFraction: 1.00, WeeklyReset: rst, FiveHourReset: rst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.60, ClaudeFiveHourFraction: 1.00, ClaudeWeeklyReset: rst, ClaudeFiveHourReset: rst, LastUpdated: now,
	})

	active := "active.lowgem@example.com"
	var mu sync.Mutex
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			active = target
			mu.Unlock()
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			em := active
			mu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{Email: em, ActiveModelPool: "gemini"}
		},
		BindCloudCodeURL: func(_ context.Context, _ string) ([]uint32, error) { return []uint32{1234}, nil },
	})
	p := eng.AttachNewCloudCodeProxy(upstream.URL)
	srv := httptest.NewServer(p)
	defer srv.Close()
	eng.SetProxyEndpointURL(srv.URL + "/cloudcode-pa")
	p.SetTarget(ccpaproxy.TargetAccount{Email: "active.lowgem@example.com", AccessToken: "tok-lowgem", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})

	// Simulate concurrent Gemini + Claude agent/subagent steps passing through ccpaproxy in PoolModeAuto!
	for _, model := range []string{"gemini-4-carbon-high", "claude-opus-5-5-high"} {
		resp, err := http.Post(srv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json",
			strings.NewReader(`{"project":"aicode-consumers","model":"`+model+`","request":{"contents":[]}}`))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
	}

	if gotPool := eng.ResolveRuntimeEffectivePool(cfg, "gemini"); gotPool != switcher.PoolModeBoth {
		t.Fatalf("expected PoolModeAuto with recent Gemini+Claude steps to escalate to %q, got %q", switcher.PoolModeBoth, gotPool)
	}

	res, err := eng.TriggerAutoSwitch(context.Background(), "quota_low_5h")
	if err != nil {
		t.Fatalf("TriggerAutoSwitch failed: %v", err)
	}
	if res.ToEmail != "dual.healthy@example.com" {
		t.Fatalf("expected auto-switch under dual Gemini+Claude activity to pick dual.healthy@example.com (avoiding Claude-zero ping-pong), got %q", res.ToEmail)
	}
}

func TestMultiAgentBurstPreGenThresholdRotatesWithoutZeroingQuota(t *testing.T) {
	now := time.Now().UTC()
	releaseStream1 := make(chan struct{})
	var upstreamLowHits atomic.Int32
	var upstreamRichHits atomic.Int32

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		auth := r.Header.Get("Authorization")
		if strings.Contains(auth, "tok-low") {
			n := upstreamLowHits.Add(1)
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("data: {}\n\n"))
			if fl, ok := w.(http.Flusher); ok {
				fl.Flush()
			}
			if n == 1 {
				<-releaseStream1
			}
			return
		}
		upstreamRichHits.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("data: {}\n\n"))
	}))
	defer upstream.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, a := range []struct{ email, tok string }{
		{"burst.low@example.com", "tok-low"},
		{"burst.rich@example.com", "tok-rich"},
	} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: a.email, AccessToken: a.tok, RefreshToken: "rt-" + a.tok, Expiry: now.Add(2 * time.Hour),
			Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := switcher.DefaultConfig()
	cfg.AutoSwitchEnabled = true
	cfg.QuotaThreshold = 0.20
	cfg.WeeklyQuotaThreshold = 0.01
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	rst := now.Add(24 * time.Hour).Format(time.RFC3339)
	// burst.low is still at 14% 5h (>0%, so single-step wouldn't call it 0%, BUT <= 20% threshold!).
	qs.Set(switcher.AccountQuota{
		Email: "burst.low@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.80, FiveHourFraction: 0.14, WeeklyReset: rst, FiveHourReset: rst, LastUpdated: now,
	})
	qs.Set(switcher.AccountQuota{
		Email: "burst.rich@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.95, FiveHourFraction: 0.95, WeeklyReset: rst, FiveHourReset: rst, LastUpdated: now,
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		BindCloudCodeURL: func(_ context.Context, _ string) ([]uint32, error) { return []uint32{1234}, nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "burst.low@example.com", ActiveModelPool: "gemini"}
		},
	})
	p := eng.AttachNewCloudCodeProxy(upstream.URL)
	srv := httptest.NewServer(p)
	defer srv.Close()
	eng.SetProxyEndpointURL(srv.URL + "/cloudcode-pa")
	p.SetTarget(ccpaproxy.TargetAccount{Email: "burst.low@example.com", AccessToken: "tok-low", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})

	// Agent 1 opens an in-flight streaming step on burst.low.
	done1 := make(chan struct{})
	go func() {
		defer close(done1)
		resp, err := http.Post(srv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json",
			strings.NewReader(`{"project":"aicode-consumers","model":"gemini-4-carbon-high","request":{"contents":[]}}`))
		if err == nil {
			_, _ = io.ReadAll(resp.Body)
			_ = resp.Body.Close()
		}
	}()

	deadline := time.Now().Add(2 * time.Second)
	for p.InFlightSteps() < 1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if p.InFlightSteps() < 1 {
		close(releaseStream1)
		t.Fatal("expected stream 1 to be in flight")
	}

	// Subagent 2 arrives concurrently while InFlightSteps >= 2 (stream 1 + stream 2) and burst.low is at 14% <= 20%:
	// validateProxyTargetBeforeGeneration MUST pre-rotate onto burst.rich BEFORE hitting upstream on burst.low,
	// AND MUST NOT zero burst.low's 14% 5h quota in QuotaStore!
	resp2, err := http.Post(srv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json",
		strings.NewReader(`{"project":"aicode-consumers","model":"gemini-4-carbon-high","request":{"contents":[]}}`))
	if err != nil {
		close(releaseStream1)
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp2.Body)
	_ = resp2.Body.Close()

	close(releaseStream1)
	<-done1

	if upstreamRichHits.Load() != 1 {
		t.Fatalf("expected concurrent subagent step to pre-rotate onto burst.rich (1 hit), got rich=%d low=%d",
			upstreamRichHits.Load(), upstreamLowHits.Load())
	}
	qLowAfter, _ := qs.Get("burst.low@example.com")
	if math.Abs(qLowAfter.FiveHourFraction-0.14) > 1e-6 {
		t.Fatalf("expected pre-gen burst threshold rotation NOT to zero burst.low's 14%% 5h quota, got %.4f", qLowAfter.FiveHourFraction)
	}
}

func TestCumulativePoolTotals_ExposesTrueSummedPercentagesAlongsideAverages(t *testing.T) {
	views := []switcher.Candidate{
		{
			Email: "p1@example.com", Tier: "PRO", Status: "on",
			WeeklyFraction: 0.905, FiveHourFraction: 0.655, FiveHourReset: "2026-12-25T12:00:00Z",
			HasClaudeQuota: true, ClaudeWeeklyFraction: 0.517, ClaudeFiveHourFraction: 1.0,
		},
		{
			Email: "p2@example.com", Tier: "PRO", Status: "on",
			WeeklyFraction: 0.800, FiveHourFraction: 0.500, FiveHourReset: "2026-12-25T12:00:00Z",
			HasClaudeQuota: true, ClaudeWeeklyFraction: 0.483, ClaudeFiveHourFraction: 0.900,
		},
		{
			Email: "f1@example.com", Tier: "FREE", Status: "on",
			WeeklyFraction: 1.000, FiveHourFraction: 1.000, FiveHourReset: "",
			HasClaudeQuota: false,
		},
		{
			Email: "off@example.com", Tier: "PRO", Status: "off",
			WeeklyFraction: 1.000, FiveHourFraction: 1.000, FiveHourReset: "2026-12-25T12:00:00Z",
			HasClaudeQuota: true, ClaudeWeeklyFraction: 1.0, ClaudeFiveHourFraction: 1.0,
		},
	}

	pt := switcher.ComputePoolTotals(views)
	// Gemini Weekly: 3 ON accounts -> total = (0.905 + 0.800 + 1.000)*100 = 270.5% / 300.0% (avg = 90.2%)
	if pt.Gemini.Accounts != 3 || pt.Gemini.WeeklyTotalPct != 270.5 || pt.Gemini.WeeklyMaxPct != 300.0 || pt.Gemini.WeeklyPct != 90.2 {
		t.Fatalf("unexpected Gemini Weekly cumulative/avg totals: %+v", pt.Gemini)
	}
	// Gemini 5h: 2 non-FREE accounts -> total = (0.655 + 0.500)*100 = 115.5% / 200.0% (avg = 57.8%)
	if pt.Gemini.FiveHourAccounts != 2 || pt.Gemini.FiveHourTotalPct != 115.5 || pt.Gemini.FiveHourMaxPct != 200.0 || pt.Gemini.FiveHourPct != 57.8 {
		t.Fatalf("unexpected Gemini 5h cumulative/avg totals: %+v", pt.Gemini)
	}
	// Claude: 2 PRO accounts -> Weekly total = (0.517 + 0.483)*100 = 100.0% / 200.0% (avg = 50.0%); 5h total = 190.0% / 200.0% (avg = 95.0%)
	if pt.Claude.Accounts != 2 || pt.Claude.WeeklyTotalPct != 100.0 || pt.Claude.WeeklyMaxPct != 200.0 || pt.Claude.FiveHourTotalPct != 190.0 || pt.Claude.FiveHourMaxPct != 200.0 {
		t.Fatalf("unexpected Claude cumulative totals: %+v", pt.Claude)
	}
}
