package switcher_test

import (
	"context"
	"io"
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

func TestSplitMode_PrimaryTriggerGateIsSplitAndGeminiActivityAware(t *testing.T) {
	cases := []struct {
		mode               string
		gemRecent, stalled bool
		want               bool
	}{
		{switcher.PoolModeSplit, false, false, false},
		{switcher.PoolModeSplit, true, false, true},
		{switcher.PoolModeSplit, false, true, true},
		{switcher.PoolModeClaude, false, false, true},
		{switcher.PoolModeAuto, false, false, true},
		{switcher.PoolModeGemini, false, false, true},
		{switcher.PoolModeBoth, false, false, true},
	}
	for _, c := range cases {
		if got := switcher.SplitPrimaryTriggerAllowed(c.mode, c.gemRecent, c.stalled); got != c.want {
			t.Fatalf("SplitPrimaryTriggerAllowed(%q, gem=%v, stalled=%v) = %v, want %v", c.mode, c.gemRecent, c.stalled, got, c.want)
		}
	}
}

func TestSplitMode_ManualSwitchSmartPickAndTableFollowClaudeActivity(t *testing.T) {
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
		{"cur.active@example.com", "tok-cur"},
		{"claude.rich@example.com", "tok-claude-rich"},
		{"claude.other@example.com", "tok-claude-other"},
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
	cfg.QuotaPoolMode = switcher.PoolModeSplit
	cfg.QuotaThreshold = 0.20
	cfg.WeeklyQuotaThreshold = 0.02
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	rst := now.Add(48 * time.Hour).Format(time.RFC3339)
	// Gemini exhausted on EVERY account; only Claude has quota
	set := func(email string, cwk, cfh float64) {
		qs.Set(switcher.AccountQuota{Email: email, Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
			WeeklyFraction: 0, FiveHourFraction: 0, WeeklyReset: rst, FiveHourReset: rst,
			HasClaudeQuota: true, ClaudeWeeklyFraction: cwk, ClaudeFiveHourFraction: cfh, ClaudeWeeklyReset: rst, ClaudeFiveHourReset: rst, LastUpdated: now})
	}
	set("cur.active@example.com", 0.40, 0.40)
	set("claude.rich@example.com", 0.95, 0.95)
	set("claude.other@example.com", 0.60, 0.60)

	var mu sync.Mutex
	active := "cur.active@example.com"
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		PrimeStepDelay:   time.Millisecond,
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
	})
	p := eng.AttachNewCloudCodeProxy(upstream.URL)
	srv := httptest.NewServer(p)
	defer srv.Close()
	p.SetTarget(ccpaproxy.TargetAccount{Email: "cur.active@example.com", AccessToken: "tok-cur", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})

	// Record a Claude-only generation step through the proxy
	resp, err := http.Post(srv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json",
		strings.NewReader(`{"project":"x","model":"claude-opus-5-5-high","request":{"contents":[]}}`))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	gemRecent, clRecent := eng.RecentPoolActivity(10 * time.Minute)
	if gemRecent || !clRecent {
		t.Fatalf("expected RecentPoolActivity gemini=false claude=true, got gemini=%v claude=%v", gemRecent, clRecent)
	}

	// AC-4: table in split mode reports effective_pool=split and Claude-capable accounts as eligible despite Gemini=0
	st := eng.Status()
	if st.EffectivePool != switcher.PoolModeSplit {
		t.Fatalf("expected Status().EffectivePool=split, got %q", st.EffectivePool)
	}
	for _, a := range st.Accounts {
		if a.Email == "claude.rich@example.com" && !a.Eligible {
			t.Fatalf("expected claude.rich@example.com eligible in split table (Claude 95%%), got %+v", a)
		}
	}

	// AC-1: pre-assign a Claude slot, then a manual switch must reset it
	p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{Email: "claude.other@example.com", AccessToken: "tok-claude-other", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})

	// AC-3: "Đổi ngay" (empty target) must rank by Claude activity and pick claude.rich instead of failing on Gemini=0
	res, err := eng.SwitchManual(context.Background(), "")
	if err != nil || res.ToEmail != "claude.rich@example.com" {
		t.Fatalf("expected smart pick onto claude.rich@example.com in split mode, got res=%+v err=%v", res, err)
	}
	if ct, ok := p.CurrentPoolTarget(ccpaproxy.PoolClaude); ok {
		t.Fatalf("expected Claude slot reset after manual switch so it follows the chosen account, still %+v", ct)
	}
}

func TestSplitMode_UIAccountChangesIsolateGeminiAndClaudeStreams(t *testing.T) {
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
	seedAcc := func(email, tok, tier string) {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: email, AccessToken: tok, RefreshToken: "rt-" + tok, Expiry: now.Add(2 * time.Hour),
			Tier: tier, ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}
	seedAcc("gem.primary@example.com", "tok-gem-primary", "ULTRA")
	seedAcc("claude.b@example.com", "tok-claude-b", "PRO")
	seedAcc("claude.c@example.com", "tok-claude-c", "PRO")
	seedAcc("free.only@example.com", "tok-free-only", "FREE")

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := switcher.DefaultConfig()
	cfg.QuotaPoolMode = switcher.PoolModeSplit
	cfg.QuotaThreshold = 0.20
	cfg.WeeklyQuotaThreshold = 0.02
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	rst := now.Add(48 * time.Hour).Format(time.RFC3339)
	setPro := func(email string, gwk, gfh, cwk, cfh float64, tier string, hasClaude bool) {
		qs.Set(switcher.AccountQuota{
			Email: email, Tier: tier, TierVerified: true, ProjectID: "aicode-consumers",
			WeeklyFraction: gwk, FiveHourFraction: gfh, WeeklyReset: rst, FiveHourReset: rst,
			HasClaudeQuota: hasClaude, ClaudeWeeklyFraction: cwk, ClaudeFiveHourFraction: cfh, ClaudeWeeklyReset: rst, ClaudeFiveHourReset: rst,
			LastUpdated: now,
		})
	}
	setPro("gem.primary@example.com", 0.90, 0.90, 0.10, 0.10, "ULTRA", true) // low Claude -> split
	setPro("claude.b@example.com", 0.25, 0.25, 0.92, 0.92, "PRO", true)
	setPro("claude.c@example.com", 0.25, 0.25, 0.80, 0.80, "PRO", true)
	setPro("free.only@example.com", 0.99, 0.99, 0, 0, "FREE", false)

	var mu sync.Mutex
	active := "gem.primary@example.com"
	hotSwaps := 0
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:          vStore,
		Config:         cfgStore,
		Quotas:         qs,
		PrimeStepDelay: time.Millisecond,
		WriteCredentials: func(vault.StoredCredential) error {
			return nil
		},
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			active = target
			hotSwaps++
			mu.Unlock()
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			em := active
			mu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{Email: em, ActiveModelPool: "gemini"}
		},
	})
	p := eng.AttachNewCloudCodeProxy(upstream.URL)
	p.SetTarget(ccpaproxy.TargetAccount{Email: "gem.primary@example.com", AccessToken: "tok-gem-primary", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})

	// AC-4a: Switch ONLY the Claude slot via SwitchClaudePoolManual without touching IDE HotSwapLS
	swCl, err := eng.SwitchClaudePoolManual(context.Background(), "claude.b@example.com")
	if err != nil || swCl.ToEmail != "claude.b@example.com" {
		t.Fatalf("SwitchClaudePoolManual failed: res=%+v err=%v", swCl, err)
	}
	if hotSwaps != 0 {
		t.Fatalf("SwitchClaudePoolManual MUST NOT touch IDE HotSwapLS, got %d hotSwaps", hotSwaps)
	}
	if ct, ok := p.CurrentPoolTarget(ccpaproxy.PoolClaude); !ok || ct.Email != "claude.b@example.com" {
		t.Fatalf("expected Claude slot = claude.b@example.com, got %+v ok=%v", ct, ok)
	}

	// AC-1a: Turning OFF claude.b@example.com evacuates ONLY the Claude slot onto claude.c@example.com (0 IDE HotSwapLS)
	if err := vStore.SetAccountStatus("claude.b@example.com", "off"); err != nil {
		t.Fatal(err)
	}
	evac, nextCl := eng.EvacuateSplitClaudeSlotIfInvalid(context.Background(), "account_toggled_off")
	if !evac || nextCl != "claude.c@example.com" {
		t.Fatalf("expected Claude slot evacuation onto claude.c@example.com, got evac=%v next=%q", evac, nextCl)
	}
	if hotSwaps != 0 {
		t.Fatalf("Claude slot evacuation MUST NOT touch IDE HotSwapLS, got %d hotSwaps", hotSwaps)
	}

	// AC-3: Manual primary switch to FREE (non-Claude-capable) account MUST preserve the healthy Claude slot (claude.c)
	resFree, err := eng.SwitchManual(context.Background(), "free.only@example.com")
	if err != nil || resFree.ToEmail != "free.only@example.com" {
		t.Fatalf("SwitchManual to free.only failed: %+v %v", resFree, err)
	}
	if ct, ok := p.CurrentPoolTarget(ccpaproxy.PoolClaude); !ok || ct.Email != "claude.c@example.com" {
		t.Fatalf("expected healthy Claude slot claude.c@example.com preserved when primary switched to FREE, got %+v ok=%v", ct, ok)
	}

	// AC-4b: Manual Gemini-only switch (Pool="gemini") onto a Claude-capable account still keeps the dedicated Claude slot untouched
	_ = vStore.SetAccountStatus("claude.b@example.com", "on")
	resGemOnly, err := eng.SwitchManualWithOptions(context.Background(), "claude.b@example.com", switcher.ManualSwitchOptions{Pool: switcher.PoolModeGemini})
	if err != nil || resGemOnly.ToEmail != "claude.b@example.com" {
		t.Fatalf("SwitchManualWithOptions(Pool=gemini) failed: %+v %v", resGemOnly, err)
	}
	if ct, ok := p.CurrentPoolTarget(ccpaproxy.PoolClaude); !ok || ct.Email != "claude.c@example.com" {
		t.Fatalf("expected Pool=gemini manual switch to leave Claude slot on claude.c@example.com, got %+v ok=%v", ct, ok)
	}

	// AC-2: Disabling PRO tier while primary is ULTRA (switch primary back to ULTRA first) evicts PRO Claude slot
	_, err = eng.SwitchManualWithOptions(context.Background(), "gem.primary@example.com", switcher.ManualSwitchOptions{Pool: switcher.PoolModeGemini})
	if err != nil {
		t.Fatal(err)
	}
	cfgNoPro := cfgStore.Get()
	cfgNoPro.AllowPro = false
	_, _ = cfgStore.Update(cfgNoPro)
	evacTier, nextAfterTier := eng.EvacuateSplitClaudeSlotIfInvalid(context.Background(), "tier_disabled")
	if !evacTier || nextAfterTier != "" {
		t.Fatalf("expected PRO Claude slot evicted when AllowPro=false (no other Claude tier eligible), got evac=%v next=%q", evacTier, nextAfterTier)
	}
	if ct, ok := p.CurrentPoolTarget(ccpaproxy.PoolClaude); ok {
		t.Fatalf("expected Claude slot cleared after PRO disabled, got %+v", ct)
	}

	// AC-1b: Re-enable PRO, assign claude.c, then delete claude.c from store + RemoveAccountQuota -> slot rotates to claude.b
	cfgNoPro.AllowPro = true
	_, _ = cfgStore.Update(cfgNoPro)
	if _, err := eng.SwitchClaudePoolManual(context.Background(), "claude.c@example.com"); err != nil {
		t.Fatal(err)
	}
	if _, err := vStore.DeleteAccountEverywhere("claude.c@example.com"); err != nil {
		t.Fatal(err)
	}
	eng.RemoveAccountQuota("claude.c@example.com")
	if ct, ok := p.CurrentPoolTarget(ccpaproxy.PoolClaude); !ok || ct.Email != "claude.b@example.com" {
		t.Fatalf("expected deleted Claude-slot account evacuated onto claude.b@example.com, got %+v ok=%v", ct, ok)
	}

	// AC-4c: Smart-pick ONLY Gemini stream (email="", Pool="gemini") picks top Gemini account even when recent activity was Claude-only
	srv := httptest.NewServer(p)
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json",
		strings.NewReader(`{"project":"x","model":"claude-opus-5-5-high","request":{"contents":[]}}`))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	// Switch primary away from gem.primary onto claude.b first (Gemini=25%), and add claude.high.lowgem (Gemini=5% <= 20%, Claude=95%)
	seedAcc("claude.high.lowgem@example.com", "tok-chlg", "PRO")
	setPro("claude.high.lowgem@example.com", 0.05, 0.05, 0.95, 0.95, "PRO", true)
	_, err = eng.SwitchManualWithOptions(context.Background(), "claude.b@example.com", switcher.ManualSwitchOptions{Pool: switcher.PoolModeGemini})
	if err != nil {
		t.Fatal(err)
	}
	// Now smart-pick Gemini-only (email="", Pool="gemini"): must pick gem.primary (ULTRA Gemini 90%, Claude 10%) NOT claude.high.lowgem!
	smartGem, err := eng.SwitchManualWithOptions(context.Background(), "", switcher.ManualSwitchOptions{Pool: switcher.PoolModeGemini})
	if err != nil || smartGem.ToEmail != "gem.primary@example.com" {
		t.Fatalf("expected Gemini-only smart pick onto gem.primary@example.com (ULTRA Gemini 90%%, Claude 10%%), got %+v err=%v", smartGem, err)
	}
}

func TestSplitMode_AsymmetricAndSimultaneousExhaustion_AnchorsOrSplitsBothStreams(t *testing.T) {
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
	seed := func(email, tok, tier string) {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: email, AccessToken: tok, RefreshToken: "rt-" + tok, Expiry: now.Add(2 * time.Hour),
			Tier: tier, ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}
	seed("shared.start@example.com", "tok-shared", "PRO")
	seed("gem.only.free@example.com", "tok-free-gem", "FREE")
	seed("claude.only.pro@example.com", "tok-claude-pro", "PRO")
	seed("zero.claude@example.com", "tok-zero-cl", "PRO")

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := switcher.DefaultConfig()
	cfg.QuotaPoolMode = switcher.PoolModeSplit
	cfg.QuotaThreshold = 0.20
	cfg.WeeklyQuotaThreshold = 0.02
	cfg.AllowFree = true
	cfg.AllowPro = true
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	rst := now.Add(48 * time.Hour).Format(time.RFC3339)
	putQ := func(email, tier string, gwk, gfh float64, hasCl bool, cwk, cfh float64) {
		qs.Set(switcher.AccountQuota{
			Email: email, Tier: tier, TierVerified: true, ProjectID: "aicode-consumers",
			WeeklyFraction: gwk, FiveHourFraction: gfh, WeeklyReset: rst, FiveHourReset: rst,
			HasClaudeQuota: hasCl, ClaudeWeeklyFraction: cwk, ClaudeFiveHourFraction: cfh, ClaudeWeeklyReset: rst, ClaudeFiveHourReset: rst,
			LastUpdated: now,
		})
	}
	// Case 1 (Asymmetric - Gemini exhausted first on shared.start, Claude still 88% healthy):
	// Best Gemini backup is gem.only.free (100% Gemini, NO Claude); claude.only.pro has 0% Gemini, 95% Claude.
	putQ("shared.start@example.com", "PRO", 0.05, 0.05, true, 0.88, 0.88)
	putQ("gem.only.free@example.com", "FREE", 1.00, 1.00, false, 0, 0)
	putQ("claude.only.pro@example.com", "PRO", 0.00, 0.00, true, 0.95, 0.95)
	putQ("zero.claude@example.com", "PRO", 0.50, 0.50, true, 0.00, 0.00)

	var mu sync.Mutex
	active := "shared.start@example.com"
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		PrimeStepDelay:   time.Millisecond,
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
	})
	p := eng.AttachNewCloudCodeProxy(upstream.URL)
	p.SetTarget(ccpaproxy.TargetAccount{Email: "shared.start@example.com", AccessToken: "tok-shared", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})

	// AC-4: Manual Claude assignment onto a hydrated 0% Claude account MUST be rejected
	if _, err := eng.SwitchClaudePoolManual(context.Background(), "zero.claude@example.com"); err == nil {
		t.Fatal("expected SwitchClaudePoolManual onto 0% Claude account zero.claude@example.com to be rejected")
	}

	// AC-2a: Auto-switch when shared.start runs out of Gemini ONLY (Claude still 88%):
	// Primary moves to zero.claude (PRO 50% Gemini) or gem.only.free, while Claude slot MUST anchor onto shared.start (88% Claude)!
	putQ("zero.claude@example.com", "PRO", 0.00, 0.00, true, 0.00, 0.00) // zero out both on zero.claude so gem.only.free is #1 Gemini
	autoRes, err := eng.TriggerAutoSwitch(context.Background(), "gemini_5h_below_threshold")
	if err != nil || autoRes.ToEmail != "gem.only.free@example.com" {
		t.Fatalf("expected Gemini primary auto-switch onto gem.only.free@example.com, got %+v err=%v", autoRes, err)
	}
	if ct, ok := p.CurrentPoolTarget(ccpaproxy.PoolClaude); !ok || ct.Email != "shared.start@example.com" {
		t.Fatalf("expected Claude slot anchored onto shared.start@example.com (88%% Claude left), got %+v ok=%v", ct, ok)
	}

	// AC-2b: Now shared.start ALSO drops below Claude threshold (10% <= 20%) -> ProactiveRotateSplitClaudeSlotIfNeeded rotates Claude slot to claude.only.pro!
	putQ("shared.start@example.com", "PRO", 0.05, 0.05, true, 0.10, 0.10)
	rotated, nextCl := eng.ProactiveRotateSplitClaudeSlotIfNeeded(context.Background())
	if !rotated || nextCl != "claude.only.pro@example.com" {
		t.Fatalf("expected ProactiveRotateSplitClaudeSlotIfNeeded onto claude.only.pro@example.com, got rotated=%v next=%q", rotated, nextCl)
	}

	// AC-3: Reset to shared.start with BOTH Gemini=0% AND Claude=0% ("đều hết cùng lúc trên một tài khoản") and no single account having both:
	// Calling SwitchManualWithOptions("", Pool="both") ("⚡ Đổi cả 2") must place Gemini on gem.only.free AND Claude on claude.only.pro!
	mu.Lock()
	active = "shared.start@example.com"
	mu.Unlock()
	p.SetTarget(ccpaproxy.TargetAccount{Email: "shared.start@example.com", AccessToken: "tok-shared", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})
	p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
	putQ("shared.start@example.com", "PRO", 0.00, 0.00, true, 0.00, 0.00)

	dualRes, err := eng.SwitchManualWithOptions(context.Background(), "", switcher.ManualSwitchOptions{Pool: switcher.PoolModeBoth})
	if err != nil || dualRes.ToEmail != "gem.only.free@example.com" {
		t.Fatalf("expected Pool=both smart pick primary onto gem.only.free@example.com when no single account has both, got %+v err=%v", dualRes, err)
	}
	if ct, ok := p.CurrentPoolTarget(ccpaproxy.PoolClaude); !ok || ct.Email != "claude.only.pro@example.com" {
		t.Fatalf("expected Pool=both smart pick to simultaneously assign Claude slot to claude.only.pro@example.com, got %+v ok=%v", ct, ok)
	}
}

