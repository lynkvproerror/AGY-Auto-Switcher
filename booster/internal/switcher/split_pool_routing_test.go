package switcher_test

import (
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"as-oauth-booster/internal/ccpaproxy"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestSplitPool_ConfigNormalizationAndEffectivePool(t *testing.T) {
	cs := switcher.NewConfigStore(filepath.Join(t.TempDir(), "cfg.json"))
	c := cs.Get()
	c.QuotaPoolMode = "split"
	u, err := cs.Update(c)
	if err != nil || u.QuotaPoolMode != switcher.PoolModeSplit {
		t.Fatalf("expected quota_pool_mode=split preserved, got %+v err=%v", u, err)
	}
	if got := switcher.ResolveEffectivePool(switcher.PoolModeSplit, "claude"); got != switcher.PoolModeGemini {
		t.Fatalf("expected split primary slot effective pool = gemini, got %q", got)
	}
}

func TestSplitPool_EngineRotatesClaudeSlotWithoutTouchingIDEIdentity(t *testing.T) {
	now := time.Now().UTC()
	var mu sync.Mutex
	var calls []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var env map[string]any
		_ = json.Unmarshal(raw, &env)
		model, _ := env["model"].(string)
		mu.Lock()
		calls = append(calls, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")+"|"+model)
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("data: {}\n\n"))
	}))
	defer upstream.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, a := range []struct{ email, tok, tier string }{
		{"gem.main@example.com", "tok-gem-main", "PRO"},
		{"claude.rich@example.com", "tok-claude-rich", "PRO"},
		{"free.nogpt@example.com", "tok-free", "FREE"},
	} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: a.email, AccessToken: a.tok, RefreshToken: "rt-" + a.tok, Expiry: now.Add(2 * time.Hour),
			Tier: a.tier, ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := switcher.DefaultConfig()
	cfg.QuotaPoolMode = switcher.PoolModeSplit
	cfg.QuotaThreshold = 0.20
	cfg.WeeklyQuotaThreshold = 0.02
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	rst := now.Add(48 * time.Hour).Format(time.RFC3339)
	// Primary IDE account: plenty of Gemini, Claude 5h BELOW the 20% threshold
	qs.Set(switcher.AccountQuota{Email: "gem.main@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.80, FiveHourFraction: 0.90, WeeklyReset: rst, FiveHourReset: rst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.60, ClaudeFiveHourFraction: 0.10, ClaudeWeeklyReset: rst, ClaudeFiveHourReset: rst, LastUpdated: now})
	qs.Set(switcher.AccountQuota{Email: "claude.rich@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.30, FiveHourFraction: 0.30, WeeklyReset: rst, FiveHourReset: rst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.95, ClaudeFiveHourFraction: 0.95, ClaudeWeeklyReset: rst, ClaudeFiveHourReset: rst, LastUpdated: now})
	qs.Set(switcher.AccountQuota{Email: "free.nogpt@example.com", Tier: "FREE", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 1.0, FiveHourFraction: 1.0, WeeklyReset: rst, LastUpdated: now})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "gem.main@example.com", ActiveModelPool: "gemini"}
		},
	})
	p := eng.AttachNewCloudCodeProxy(upstream.URL)
	srv := httptest.NewServer(p)
	defer srv.Close()
	p.SetTarget(ccpaproxy.TargetAccount{Email: "gem.main@example.com", AccessToken: "tok-gem-main", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})

	post := func(model string) {
		resp, err := http.Post(srv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json",
			strings.NewReader(`{"project":"x","model":"`+model+`","request":{"contents":[]}}`))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
	}

	post("claude-opus-5-5-high")
	post("gemini-4-neon-high")

	mu.Lock()
	got := strings.Join(calls, ",")
	mu.Unlock()
	if got != "tok-claude-rich|claude-opus-5-5-high,tok-gem-main|gemini-4-neon-high" {
		t.Fatalf("expected Claude on claude.rich and Gemini on gem.main, got %s", got)
	}
	if cur, _ := p.CurrentTarget(); cur.Email != "gem.main@example.com" {
		t.Fatalf("expected IDE primary slot untouched, got %+v", cur)
	}
	if ct, ok := p.CurrentPoolTarget(ccpaproxy.PoolClaude); !ok || ct.Email != "claude.rich@example.com" {
		t.Fatalf("expected claude slot = claude.rich@example.com, got %+v ok=%v", ct, ok)
	}
	if eng.IsDeferredWinCredPending() {
		t.Fatal("expected Claude slot rotation to NOT schedule a WinCred / IDE identity commit")
	}
	// Quota of the primary must NOT be zeroed just because it was below the configured Claude threshold
	if q, _ := qs.Get("gem.main@example.com"); math.Abs(q.ClaudeFiveHourFraction-0.10) > 1e-9 {
		t.Fatalf("expected primary Claude 5h quota preserved at 0.10, got %v", q.ClaudeFiveHourFraction)
	}
	found := false
	for _, ev := range eng.Status().Events {
		if strings.Contains(ev.Message, "Claude·GPT") && ev.ToEmail == "claude.rich@example.com" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected PROXY_POOL_SWITCH event for claude.rich@example.com, got %+v", eng.Status().Events)
	}
}

func TestPoolTotals_AggregatesActiveAccountsPerPool(t *testing.T) {
	views := []switcher.Candidate{
		{Email: "a", Tier: "PRO", Status: "on", WeeklyFraction: 0.50, FiveHourFraction: 0.40, HasClaudeQuota: true, ClaudeWeeklyFraction: 1.0, ClaudeFiveHourFraction: 0.80},
		{Email: "b", Tier: "PRO", Status: "on", WeeklyFraction: 0.30, FiveHourFraction: 0.20, HasClaudeQuota: true, ClaudeWeeklyFraction: 0.60, ClaudeFiveHourFraction: 0.40},
		{Email: "c", Tier: "FREE", Status: "on", WeeklyFraction: 1.0, FiveHourFraction: 1.0},                  // weekly-only FREE: counts Gemini weekly, not 5h
		{Email: "d", Tier: "PRO", Status: "off", WeeklyFraction: 1.0, FiveHourFraction: 1.0, HasClaudeQuota: true}, // off: excluded
		{Email: "e", Tier: "PRO", Status: "on", IsForbidden: true, WeeklyFraction: 1.0, FiveHourFraction: 1.0},    // forbidden: excluded
	}
	pt := switcher.ComputePoolTotals(views)
	if pt.Gemini.Accounts != 3 || pt.Gemini.FiveHourAccounts != 2 || pt.Claude.Accounts != 2 {
		t.Fatalf("unexpected account counts: %+v", pt)
	}
	if pt.Gemini.WeeklyPct != 60.0 || pt.Gemini.WeeklyEquiv != 1.8 || pt.Gemini.FiveHourPct != 30.0 || pt.Gemini.FiveHourEquiv != 0.6 {
		t.Fatalf("unexpected Gemini totals: %+v", pt.Gemini)
	}
	if pt.Claude.WeeklyPct != 80.0 || pt.Claude.FiveHourPct != 60.0 || pt.Claude.WeeklyEquiv != 1.6 || pt.Claude.FiveHourEquiv != 1.2 {
		t.Fatalf("unexpected Claude totals: %+v", pt.Claude)
	}
}
