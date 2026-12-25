package switcher_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestTierToggles_ConfigDefaultsLegacyAndAllOffPersistence(t *testing.T) {
	def := switcher.DefaultConfig()
	if !def.AllowUltra || !def.AllowPro || !def.AllowPlus || !def.AllowTrial || !def.AllowFree || !def.TiersConfigured {
		t.Fatalf("expected DefaultConfig to enable all 5 tiers (incl. PLUS) with TiersConfigured=true, got %+v", def)
	}
	if switcher.CanonicalTierGroup("PLUS") != switcher.TierGroupPlus {
		t.Fatalf("expected CanonicalTierGroup(PLUS)=%q, got %q", switcher.TierGroupPlus, switcher.CanonicalTierGroup("PLUS"))
	}
	for _, tier := range []string{"ULTRA", "ENTERPRISE", "PRO", "PLUS", "STANDARD", "", "PRO_TRIAL", "TRIAL", "FREE"} {
		if !def.IsTierEnabled(tier) {
			t.Fatalf("expected DefaultConfig().IsTierEnabled(%q)=true", tier)
		}
	}

	// Zero-value Go struct literal must treat all 4 tiers as enabled for backward compatibility
	zeroCfg := switcher.Config{QuotaThreshold: 0.15}
	for _, tier := range []string{"ULTRA", "PRO", "PRO_TRIAL", "FREE"} {
		if !zeroCfg.IsTierEnabled(tier) {
			t.Fatalf("expected zero-value Config.IsTierEnabled(%q)=true", tier)
		}
	}

	// Partial positive Go struct literal enables only explicitly set tiers
	onlyFreeCfg := switcher.Config{QuotaThreshold: 0.15, AllowFree: true}
	if !onlyFreeCfg.IsTierEnabled("FREE") || onlyFreeCfg.IsTierEnabled("PRO") || onlyFreeCfg.IsTierEnabled("ULTRA") || onlyFreeCfg.IsTierEnabled("PRO_TRIAL") {
		t.Fatalf("expected Config{AllowFree:true} to enable ONLY FREE, got ultra=%v pro=%v trial=%v free=%v",
			onlyFreeCfg.IsTierEnabled("ULTRA"), onlyFreeCfg.IsTierEnabled("PRO"), onlyFreeCfg.IsTierEnabled("PRO_TRIAL"), onlyFreeCfg.IsTierEnabled("FREE"))
	}

	// Legacy JSON without allow_plus (even with tiers_configured=true) inherits AllowPlus=true!
	cfgPath := filepath.Join(t.TempDir(), "switcher_config.json")
	legacyJSON := `{"auto_switch_enabled":true,"quota_threshold":0.10,"weekly_quota_threshold":0.01,"prefer_ultra":true}`
	if err := os.WriteFile(cfgPath, []byte(legacyJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	cs := switcher.NewConfigStore(cfgPath)
	loaded := cs.Get()
	if !loaded.AllowUltra || !loaded.AllowPro || !loaded.AllowPlus || !loaded.AllowTrial || !loaded.AllowFree {
		t.Fatalf("expected legacy config without allow_* fields to enable all 5 tiers, got %+v", loaded)
	}

	// Explicitly turning ALL 5 tiers OFF must persist and reload as all-false (never reset back to all-true!)
	allOff, err := cs.Modify(func(cur switcher.Config) switcher.Config {
		cur.AllowUltra = false
		cur.AllowPro = false
		cur.AllowPlus = false
		cur.AllowTrial = false
		cur.AllowFree = false
		cur.TiersConfigured = true
		return cur
	})
	if err != nil {
		t.Fatalf("Modify all tiers off failed: %v", err)
	}
	for _, tier := range []string{"ULTRA", "PRO", "PLUS", "PRO_TRIAL", "FREE"} {
		if allOff.IsTierEnabled(tier) {
			t.Fatalf("expected allOff.IsTierEnabled(%q)=false", tier)
		}
	}
	reloadedAllOff := switcher.NewConfigStore(cfgPath).Get()
	for _, tier := range []string{"ULTRA", "PRO", "PLUS", "PRO_TRIAL", "FREE"} {
		if reloadedAllOff.IsTierEnabled(tier) {
			t.Fatalf("expected reloadedAllOff.IsTierEnabled(%q)=false, got %+v", tier, reloadedAllOff)
		}
	}
}

func TestTierToggles_FreeAllowedByDefaultAndPerTierFiltering(t *testing.T) {
	now := time.Now().UTC()
	creds := []vault.StoredCredential{
		{Email: "active@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt-act"},
		{Email: "ultra@example.com", Tier: "ULTRA", Status: "on", RefreshToken: "rt-ult"},
		{Email: "pro@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt-pro"},
		{Email: "trial@example.com", Tier: "PRO_TRIAL", Status: "on", RefreshToken: "rt-tri"},
		{Email: "free@example.com", Tier: "FREE", Status: "on", RefreshToken: "rt-free"},
	}
	quotas := map[string]switcher.AccountQuota{
		"active@example.com": {Email: "active@example.com", Tier: "PRO", WeeklyFraction: 0.05, FiveHourFraction: 0.05, HasClaudeQuota: true},
		"ultra@example.com":  {Email: "ultra@example.com", Tier: "ULTRA", WeeklyFraction: 0.90, FiveHourFraction: 0.90, HasClaudeQuota: true, WeeklyReset: now.Add(5 * 24 * time.Hour).Format(time.RFC3339)},
		"pro@example.com":    {Email: "pro@example.com", Tier: "PRO", WeeklyFraction: 0.85, FiveHourFraction: 0.85, HasClaudeQuota: true, WeeklyReset: now.Add(4 * 24 * time.Hour).Format(time.RFC3339)},
		"trial@example.com":  {Email: "trial@example.com", Tier: "PRO_TRIAL", WeeklyFraction: 0.95, FiveHourFraction: 0.95, HasClaudeQuota: false, WeeklyReset: now.Add(3 * 24 * time.Hour).Format(time.RFC3339)},
		"free@example.com":   {Email: "free@example.com", Tier: "FREE", WeeklyFraction: 1.00, FiveHourFraction: 1.00, HasClaudeQuota: false, WeeklyReset: now.Add(2 * 24 * time.Hour).Format(time.RFC3339)},
	}

	// 1. DefaultConfig: FREE is Eligible=true (NOT skipped as free_tier!) and ranks naturally ULTRA -> PRO -> TRIAL -> FREE
	defCfg := switcher.DefaultConfig()
	views := switcher.BuildAccountViewsForPool(creds, quotas, nil, "active@example.com", defCfg, "gemini")
	viewMap := map[string]switcher.Candidate{}
	for _, v := range views {
		viewMap[v.Email] = v
	}
	if !viewMap["free@example.com"].Eligible || viewMap["free@example.com"].SkipReason != "" {
		t.Fatalf("expected free@example.com to be Eligible=true under DefaultConfig, got %+v", viewMap["free@example.com"])
	}
	ranked := switcher.RankCandidatesForPool(creds, quotas, nil, "active@example.com", defCfg, "gemini")
	if len(ranked) != 4 {
		t.Fatalf("expected 4 eligible candidates [ultra, pro, trial, free], got %d: %+v", len(ranked), ranked)
	}
	wantOrder := []string{"ultra@example.com", "pro@example.com", "trial@example.com", "free@example.com"}
	for i, want := range wantOrder {
		if ranked[i].Email != want {
			t.Fatalf("rank[%d] = %s, want %s (full=%+v)", i, ranked[i].Email, want, ranked)
		}
	}

	// 2. When ULTRA, PRO, and TRIAL drop below threshold, healthy FREE steps up to #1 immediately!
	lowPaidQuotas := map[string]switcher.AccountQuota{
		"active@example.com": {Email: "active@example.com", Tier: "PRO", WeeklyFraction: 0.01, FiveHourFraction: 0.01},
		"ultra@example.com":  {Email: "ultra@example.com", Tier: "ULTRA", WeeklyFraction: 0.05, FiveHourFraction: 0.05},
		"pro@example.com":    {Email: "pro@example.com", Tier: "PRO", WeeklyFraction: 0.08, FiveHourFraction: 0.08},
		"trial@example.com":  {Email: "trial@example.com", Tier: "PRO_TRIAL", WeeklyFraction: 0.04, FiveHourFraction: 0.04},
		"free@example.com":   {Email: "free@example.com", Tier: "FREE", WeeklyFraction: 0.80, FiveHourFraction: 0.80},
	}
	rankedFallbackToFree := switcher.RankCandidatesForPool(creds, lowPaidQuotas, nil, "active@example.com", defCfg, "gemini")
	if len(rankedFallbackToFree) == 0 || rankedFallbackToFree[0].Email != "free@example.com" {
		t.Fatalf("expected healthy FREE account to step up as #1 when paid accounts are below threshold, got %+v", rankedFallbackToFree)
	}

	// 3. Disabling ULTRA, PRO, and TRIAL leaves ONLY FREE eligible!
	onlyFree := defCfg
	onlyFree.AllowUltra = false
	onlyFree.AllowPro = false
	onlyFree.AllowTrial = false
	onlyFree.AllowFree = true
	viewsOnlyFree := switcher.BuildAccountViewsForPool(creds, quotas, nil, "active@example.com", onlyFree, "gemini")
	for _, v := range viewsOnlyFree {
		switch v.Email {
		case "ultra@example.com", "pro@example.com", "trial@example.com":
			if v.Eligible || v.SkipReason != "tier_disabled" {
				t.Fatalf("expected %s to have Eligible=false SkipReason=tier_disabled, got %+v", v.Email, v)
			}
		case "free@example.com":
			if !v.Eligible {
				t.Fatalf("expected free@example.com Eligible=true when AllowFree=true, got %+v", v)
			}
		}
	}
	rankedOnlyFree := switcher.RankCandidatesForPool(creds, quotas, nil, "active@example.com", onlyFree, "gemini")
	if len(rankedOnlyFree) != 1 || rankedOnlyFree[0].Email != "free@example.com" {
		t.Fatalf("expected only [free@example.com] ranked when paid tiers disabled, got %+v", rankedOnlyFree)
	}

	// 4. Even when all accounts are below threshold, disabled tiers NEVER leak into below_threshold fallback!
	allLow := map[string]switcher.AccountQuota{
		"active@example.com": {Email: "active@example.com", Tier: "PRO", WeeklyFraction: 0.01, FiveHourFraction: 0.01},
		"ultra@example.com":  {Email: "ultra@example.com", Tier: "ULTRA", WeeklyFraction: 0.10, FiveHourFraction: 0.10},
		"pro@example.com":    {Email: "pro@example.com", Tier: "PRO", WeeklyFraction: 0.10, FiveHourFraction: 0.10},
		"trial@example.com":  {Email: "trial@example.com", Tier: "PRO_TRIAL", WeeklyFraction: 0.10, FiveHourFraction: 0.10},
		"free@example.com":   {Email: "free@example.com", Tier: "FREE", WeeklyFraction: 0.10, FiveHourFraction: 0.10},
	}
	rankedLowOnlyFree := switcher.RankCandidatesForPool(creds, allLow, nil, "active@example.com", onlyFree, "gemini")
	if len(rankedLowOnlyFree) != 1 || rankedLowOnlyFree[0].Email != "free@example.com" {
		t.Fatalf("expected disabled tiers excluded from below_threshold fallback too, got %+v", rankedLowOnlyFree)
	}

	// 5. In Claude pool, FREE without HasClaudeQuota gets SkipReason="no_claude_on_free" and is excluded from Claude ranking
	claudeViews := switcher.BuildAccountViewsForPool(creds, quotas, nil, "active@example.com", defCfg, "claude")
	for _, v := range claudeViews {
		if v.Email == "free@example.com" && (v.Eligible || v.SkipReason != "no_claude_on_free") {
			t.Fatalf("expected free@example.com SkipReason=no_claude_on_free in Claude pool, got %+v", v)
		}
	}
	rankedClaude := switcher.RankCandidatesForPool(creds, quotas, nil, "active@example.com", defCfg, "claude")
	for _, r := range rankedClaude {
		if r.Email == "free@example.com" || r.Email == "trial@example.com" {
			t.Fatalf("expected FREE/TRIAL without Claude quota excluded from Claude pool candidates, got %+v", rankedClaude)
		}
	}
}

func TestTierToggles_WatchLoopKeepsFreeActiveWhenAllowed_AndEvacuatesWhenFreeDisabled(t *testing.T) {
	now := time.Now().UTC()
	wkRst := now.Add(5 * 24 * time.Hour).Format(time.RFC3339)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			if strings.Contains(tok, "pro") {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                nil,
				"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
			})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.85, "resetTime": wkRst, "description": "used"},
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, acc := range []struct{ email, tok, tier string }{
		{"free.active@example.com", "tok-free-act", "FREE"},
		{"pro.backup@example.com", "tok-pro-bak", "PRO"},
	} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: acc.email, AccessToken: acc.tok, RefreshToken: "rt-" + acc.tok,
			Expiry: now.Add(time.Hour), ProjectID: "aicode-consumers", Tier: acc.tier, Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), srv.URL)
	qs.Set(switcher.AccountQuota{Email: "free.active@example.com", Tier: "FREE", ProjectID: "aicode-consumers", WeeklyFraction: 0.85, FiveHourFraction: 0.85, WeeklyReset: wkRst})
	qs.Set(switcher.AccountQuota{Email: "pro.backup@example.com", Tier: "PRO", ProjectID: "aicode-consumers", WeeklyFraction: 0.92, FiveHourFraction: 0.92, HasClaudeQuota: true, WeeklyReset: wkRst})

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	_, _ = cfgStore.Modify(func(cur switcher.Config) switcher.Config {
		cur.AutoSwitchEnabled = true
		cur.AllowFree = true
		cur.AllowPro = true
		cur.AutoPrimeTimers = false
		cur.PollIntervalSec = 300
		return cur
	})

	var activeEmail atomic.Value
	activeEmail.Store("free.active@example.com")

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			activeEmail.Store(target)
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{
				Email:               activeEmail.Load().(string),
				ActiveModelPool:     "gemini",
				ActiveModelFraction: 0.85,
				HasActiveModelQuota: true,
				GeminiMinFraction:   0.85,
				HasGeminiQuota:      true,
			}
		},
	})

	runCtx, cancelRun := context.WithCancel(context.Background())
	defer cancelRun()
	go eng.Run(runCtx)

	// 1. With AllowFree=true, WatchLoop MUST NOT evacuate free.active@example.com across multiple 1.5s watch ticks!
	time.Sleep(3500 * time.Millisecond)
	if got := activeEmail.Load().(string); got != "free.active@example.com" {
		t.Fatalf("expected FREE account to remain active when AllowFree=true, got yanked to %q", got)
	}

	// 2. When user toggles AllowFree=false, WatchLoop confirms FREE and evacuates onto pro.backup@example.com!
	_, _ = cfgStore.Modify(func(cur switcher.Config) switcher.Config {
		cur.AllowFree = false
		return cur
	})
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) && activeEmail.Load().(string) != "pro.backup@example.com" {
		time.Sleep(100 * time.Millisecond)
	}
	if got := activeEmail.Load().(string); got != "pro.backup@example.com" {
		t.Fatalf("expected WatchLoop to evacuate FREE onto pro.backup@example.com after AllowFree=false, still on %q", got)
	}
}

func TestTierToggles_EvacuateIfActiveTierDisabled_ManualGuard_ImportAndPrime(t *testing.T) {
	now := time.Now().UTC()
	var mu sync.Mutex
	var primedTokens []string
	primedSet := map[string]bool{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			switch tok {
			case "tok-ultra":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                map[string]any{"id": "g1-ultra-tier", "name": "Google AI Ultra"},
				})
			case "tok-trial":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro", "upgradeSubscriptionText": "Free trial"},
				})
			case "tok-free":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                nil,
					"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
				})
			default:
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
				})
			}
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			mu.Lock()
			isPrimed := primedSet[tok]
			mu.Unlock()
			wkRst, fhRst, desc := "", "", ""
			frac := 1.0
			if isPrimed {
				wkRst = now.Add(7*24*time.Hour - 2*time.Minute).Format(time.RFC3339)
				fhRst = now.Add(5*time.Hour - 2*time.Minute).Format(time.RFC3339)
				desc = "You have used some of your limit."
				frac = 0.999996
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": frac, "resetTime": wkRst, "description": desc},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": frac, "resetTime": fhRst, "description": desc},
						},
					},
				},
			})
		case strings.HasSuffix(r.URL.Path, ":generateContent"):
			mu.Lock()
			primedTokens = append(primedTokens, tok)
			primedSet[tok] = true
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"candidates": []any{map[string]any{}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, acc := range []struct{ email, tok, tier string }{
		{"pro.active@example.com", "tok-pro", "PRO"},
		{"trial.standby@example.com", "tok-trial", "PRO_TRIAL"},
		{"ultra.standby@example.com", "tok-ultra", "ULTRA"},
		{"free.standby@example.com", "tok-free", "FREE"},
	} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: acc.email, AccessToken: acc.tok, RefreshToken: "rt-" + acc.tok,
			Expiry: now.Add(time.Hour), ProjectID: "aicode-consumers", Tier: acc.tier, Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), srv.URL)
	qs.Set(switcher.AccountQuota{Email: "pro.active@example.com", Tier: "PRO", ProjectID: "aicode-consumers", WeeklyFraction: 1.0, FiveHourFraction: 1.0})
	qs.Set(switcher.AccountQuota{Email: "trial.standby@example.com", Tier: "PRO_TRIAL", ProjectID: "aicode-consumers", WeeklyFraction: 1.0, FiveHourFraction: 1.0})
	qs.Set(switcher.AccountQuota{Email: "ultra.standby@example.com", Tier: "ULTRA", ProjectID: "aicode-consumers", WeeklyFraction: 1.0, FiveHourFraction: 1.0})
	qs.Set(switcher.AccountQuota{Email: "free.standby@example.com", Tier: "FREE", ProjectID: "aicode-consumers", WeeklyFraction: 0.90, FiveHourFraction: 0.90})

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	active := "pro.active@example.com"
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		PrimeStepDelay:   1 * time.Millisecond,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			active = target
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: active, ActiveModelPool: "gemini"}
		},
	})

	// 1. Disable PRO, TRIAL, and ULTRA (leaving ONLY FREE enabled) -> EvacuateIfActiveTierDisabled switches active PRO session onto FREE!
	_, _ = cfgStore.Modify(func(cur switcher.Config) switcher.Config {
		cur.AllowUltra = false
		cur.AllowPro = false
		cur.AllowTrial = false
		cur.AllowFree = true
		return cur
	})
	evac, toEmail, err := eng.EvacuateIfActiveTierDisabled(context.Background())
	if err != nil || !evac || toEmail != "free.standby@example.com" {
		t.Fatalf("expected EvacuateIfActiveTierDisabled to evacuate disabled PRO onto free.standby@example.com, got evac=%v to=%q err=%v", evac, toEmail, err)
	}

	// 2. SwitchManual onto a disabled tier must return a descriptive error and preserve active session
	if _, mErr := eng.SwitchManual(context.Background(), "pro.active@example.com"); mErr == nil {
		t.Fatal("expected SwitchManual onto disabled PRO tier to fail")
	}
	if active != "free.standby@example.com" {
		t.Fatalf("expected active session to remain free.standby@example.com, got %q", active)
	}

	// 3. VerifyAndHydrateImportedAccount (proOnly=false) honors enabled tiers: allows FREE, skips disabled PRO_TRIAL
	keepFree, tierFree, err := eng.VerifyAndHydrateImportedAccount(context.Background(), oauthflow.AuthorizedAccount{
		Email: "imp.free@example.com", AccessToken: "tok-free", RefreshToken: "rt-free", Expiry: now.Add(time.Hour),
	}, false)
	if err != nil || !keepFree || tierFree != "FREE" {
		t.Fatalf("expected imported FREE account kept when AllowFree=true, got keep=%v detail=%q err=%v", keepFree, tierFree, err)
	}
	keepTrial, detailTrial, err := eng.VerifyAndHydrateImportedAccount(context.Background(), oauthflow.AuthorizedAccount{
		Email: "imp.trial@example.com", AccessToken: "tok-trial", RefreshToken: "rt-trial", Expiry: now.Add(time.Hour),
	}, false)
	if err != nil || keepTrial {
		t.Fatalf("expected imported PRO_TRIAL account skipped when AllowTrial=false, got keep=%v detail=%q err=%v", keepTrial, detailTrial, err)
	}

	// 4. PrimeUntouchedTimers Pass 1 anchors untouched 100% Weekly clocks for ALL status="on" accounts (including
	// disabled auto-switch tiers PRO/TRIAL and untouched FREE if 100%), while Pass 2 5h pre-warm strictly honors IsTierEnabled!
	// Wait briefly if background TriggerAutoPrimeAsync from step 3 already anchored them, then verify idempotent manual PrimeUntouchedTimers!
	_, _ = cfgStore.Modify(func(cur switcher.Config) switcher.Config {
		cur.AllowUltra = true
		cur.AllowPro = false
		cur.AllowTrial = false
		cur.AllowFree = true
		return cur
	})
	rep, pErr := eng.PrimeUntouchedTimers(context.Background(), true)
	if pErr != nil {
		t.Fatalf("PrimeUntouchedTimers failed: %v", pErr)
	}
	_ = rep
	mu.Lock()
	gotPrimed := append([]string(nil), primedTokens...)
	mu.Unlock()
	if len(gotPrimed) != 3 {
		t.Fatalf("expected each of the 3 untouched 100%% Weekly accounts (ultra, pro, trial) primed once without duplicate re-priming, got calls=%+v rep=%+v", gotPrimed, rep)
	}
	wantPrimed := map[string]bool{"tok-ultra": true, "tok-pro": true, "tok-trial": true}
	for _, tok := range gotPrimed {
		if !wantPrimed[tok] {
			t.Fatalf("unexpected prime token %q (all=%+v)", tok, gotPrimed)
		}
		delete(wantPrimed, tok)
	}
	if len(wantPrimed) > 0 {
		t.Fatalf("missing expected Pass 1 weekly primes: %+v (got=%+v)", wantPrimed, gotPrimed)
	}
}

func TestTierToggles_FreeWeeklyOnlyQuotaHonorsSeparatedWeeklyThreshold_AndRawTrialAlias(t *testing.T) {
	// User's real production config: 5h threshold = 10% (0.10), Weekly threshold = 1% (0.01)
	cfg := switcher.DefaultConfig()
	cfg.QuotaThreshold = 0.10
	cfg.WeeklyQuotaThreshold = 0.01

	creds := []vault.StoredCredential{
		{Email: "active.pro@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt-act"},
		{Email: "alias.trial@example.com", Tier: "TRIAL", Status: "on", RefreshToken: "rt-tri"},
		{Email: "free.wk8@example.com", Tier: "FREE", Status: "on", RefreshToken: "rt-free8"},
	}
	// Genuine FREE account has only gemini-weekly (8%), so quota.go mirrors FiveHourFraction = WeeklyFraction = 0.08 with FiveHourReset = "".
	quotas := map[string]switcher.AccountQuota{
		"active.pro@example.com":  {Email: "active.pro@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.005, FiveHourFraction: 0.05},
		"alias.trial@example.com": {Email: "alias.trial@example.com", Tier: "TRIAL", ProjectID: "p", WeeklyFraction: 0.50, FiveHourFraction: 0.50},
		"free.wk8@example.com":    {Email: "free.wk8@example.com", Tier: "FREE", ProjectID: "p", WeeklyFraction: 0.08, FiveHourFraction: 0.08, WeeklyReset: time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339)},
	}

	// 1. FREE account at 8% Weekly (> 1% Weekly threshold, < 10% 5h threshold) MUST remain Eligible=true and NOT get fake "⏳ Hồi 5h" hint!
	views := switcher.BuildAccountViewsForPool(creds, quotas, nil, "active.pro@example.com", cfg, "gemini")
	byEm := map[string]switcher.Candidate{}
	for _, v := range views {
		byEm[v.Email] = v
	}
	freeView := byEm["free.wk8@example.com"]
	if !freeView.Eligible || freeView.SkipReason != "" {
		t.Fatalf("expected FREE account at 8%% Weekly to be Eligible=true when WeeklyQuotaThreshold=1%% (even with 5h=10%%), got %+v", freeView)
	}
	if strings.Contains(freeView.PriorityHint, "5h") {
		t.Fatalf("expected FREE weekly-only account NOT to display fake 5h recovery hint, got %q", freeView.PriorityHint)
	}

	// 2. Raw "TRIAL" tier alias must rank ahead of FREE (rank 2 > rank 1) and be skipped in Claude pool with no_claude_on_trial!
	ranked := switcher.RankCandidatesForPool(creds, quotas, nil, "active.pro@example.com", cfg, "gemini")
	if len(ranked) != 2 || ranked[0].Email != "alias.trial@example.com" || ranked[1].Email != "free.wk8@example.com" {
		t.Fatalf("expected raw TRIAL alias ranked ahead of FREE [alias.trial, free.wk8], got %+v", ranked)
	}
	claudeViews := switcher.BuildAccountViewsForPool(creds, quotas, nil, "active.pro@example.com", cfg, "claude")
	for _, cv := range claudeViews {
		if cv.Email == "alias.trial@example.com" && (cv.Eligible || cv.SkipReason != "no_claude_on_trial") {
			t.Fatalf("expected raw TRIAL alias to get SkipReason=no_claude_on_trial in Claude pool, got %+v", cv)
		}
	}

	// 3. Active FREE session at 8% Weekly (or 22% Weekly under 350k prompt context!) MUST NOT prematurely auto-switch on 5h threshold;
	// it must only trigger auto-switch when Weekly drops <= 1% (0.01)!
	sum8 := &idlegate.UserQuotaCreditsSummary{
		Email:               "free.wk8@example.com",
		ActiveModelPool:     "gemini",
		ActiveModelFraction: 0.08,
		HasActiveModelQuota: true,
		GeminiMinFraction:   0.08,
		HasGeminiQuota:      true,
	}
	_, reasonAt8 := switcher.EvaluateAutoSwitchTriggerWithContext(sum8, quotas["free.wk8@example.com"], true, cfg, false, 2, 2, 350000)
	if reasonAt8 != "" {
		t.Fatalf("expected active FREE account at 8%% Weekly NOT to trigger premature 5h auto-switch when WeeklyQuotaThreshold=1%%, got reason=%q", reasonAt8)
	}
	qFreeAt1 := quotas["free.wk8@example.com"]
	qFreeAt1.WeeklyFraction = 0.01
	qFreeAt1.FiveHourFraction = 0.01
	sum1 := *sum8
	sum1.ActiveModelFraction = 0.01
	sum1.GeminiMinFraction = 0.01
	_, reasonAt1 := switcher.EvaluateAutoSwitchTriggerWithContext(&sum1, qFreeAt1, true, cfg, false, 1, 0, 0)
	if reasonAt1 == "" || !strings.Contains(reasonAt1, "Tuần") {
		t.Fatalf("expected active FREE account at 1%% Weekly to trigger Weekly auto-switch, got reason=%q", reasonAt1)
	}
}

func TestTierToggles_DowngradedFreeWithoutPaidBackupClearsObservedPaid_AndImportVerifyRequiredHonorsDisabledTier(t *testing.T) {
	now := time.Now().UTC()
	var quotaPollCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			if tok == "tok-verify-free" || tok == "tok-formerly-pro" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                nil,
					"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			if tok == "tok-formerly-pro" {
				quotaPollCalls.Add(1)
			}
			if tok == "tok-verify-free" {
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"error": map[string]any{
						"code":    403,
						"message": "Verify your account to continue.",
						"details": []map[string]any{
							{"reason": "VALIDATION_REQUIRED", "metadata": map[string]any{"validation_url": "https://accounts.google.com/signin/continue?plt=test"}},
						},
					},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.90, "resetTime": now.Add(48 * time.Hour).Format(time.RFC3339), "description": "used"},
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	// Simulate an account stored on disk as PRO from an earlier session that has since expired to FREE,
	// while the only other PRO account in vault is depleted below threshold (0.02 < 0.10).
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "expired.to.free@example.com", AccessToken: "tok-formerly-pro", RefreshToken: "rt-formerly-pro",
		Expiry: now.Add(time.Hour), ProjectID: "aicode-consumers", Tier: "PRO", Status: "on",
	})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "depleted.pro@example.com", AccessToken: "tok-dep-pro", RefreshToken: "rt-dep-pro",
		Expiry: now.Add(time.Hour), ProjectID: "aicode-consumers", Tier: "PRO", Status: "on",
	})

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), srv.URL)
	qs.Set(switcher.AccountQuota{Email: "expired.to.free@example.com", Tier: "FREE", TierVerified: true, ProjectID: "aicode-consumers", WeeklyFraction: 0.90, FiveHourFraction: 0.90, WeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339)})
	qs.Set(switcher.AccountQuota{Email: "depleted.pro@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers", WeeklyFraction: 0.005, FiveHourFraction: 0.02, WeeklyReset: now.Add(24 * time.Hour).Format(time.RFC3339)})

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	_, _ = cfgStore.Modify(func(cur switcher.Config) switcher.Config {
		cur.AutoSwitchEnabled = true
		cur.AllowFree = true
		cur.AllowPro = true
		cur.AutoPrimeTimers = false
		cur.PollIntervalSec = 300
		return cur
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS:        func(_ context.Context, target string) (string, bool, error) { return target, true, nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{
				Email:               "expired.to.free@example.com",
				ActiveModelPool:     "gemini",
				ActiveModelFraction: 0.90,
				HasActiveModelQuota: true,
				GeminiMinFraction:   0.90,
				HasGeminiQuota:      true,
			}
		},
	})

	// 1. Once EvacuateIfActiveDowngraded runs and sees no above-threshold paid backup, it MUST clear observedPaidInSession
	// so WatchLoop does NOT hammer Cloud Code every 3 seconds in an infinite confirmation storm!
	runCtx, cancelRun := context.WithCancel(context.Background())
	go eng.Run(runCtx)
	time.Sleep(7500 * time.Millisecond)
	cancelRun()

	// Initial background RefreshQuotas (1) + 1 confirmation poll (1) = at most 2 polls across 7.5s (vs >= 4+ in an infinite 3s storm).
	if polls := quotaPollCalls.Load(); polls > 2 {
		t.Fatalf("INFINITE POLL STORM BUG: expired.to.free@example.com was polled %d times in 7.5s because observedPaidInSession was never cleared!", polls)
	}

	// 2. VerifyAndHydrateImportedAccount MUST reject VerifyRequired FREE account when AllowFree=false,
	// and preserve resolved Tier="FREE" when AllowFree=true!
	_, _ = cfgStore.Modify(func(cur switcher.Config) switcher.Config {
		cur.AllowFree = false
		return cur
	})
	keepDisabledFree, reasonDis, errDis := eng.VerifyAndHydrateImportedAccount(context.Background(), oauthflow.AuthorizedAccount{
		Email: "verify.free@example.com", AccessToken: "tok-verify-free", RefreshToken: "rt-verify-free", Expiry: now.Add(time.Hour),
	}, false)
	if errDis != nil || keepDisabledFree {
		t.Fatalf("expected VerifyRequired FREE import to be skipped when AllowFree=false, got keep=%v reason=%q err=%v", keepDisabledFree, reasonDis, errDis)
	}
	if _, leaked := eng.GetAccountQuota("verify.free@example.com"); leaked {
		t.Fatal("expected skipped VerifyRequired FREE account deleted from QuotaStore")
	}

	_, _ = cfgStore.Modify(func(cur switcher.Config) switcher.Config {
		cur.AllowFree = true
		return cur
	})
	keepAllowedFree, tierAllowedFree, errAllow := eng.VerifyAndHydrateImportedAccount(context.Background(), oauthflow.AuthorizedAccount{
		Email: "verify.free@example.com", AccessToken: "tok-verify-free", RefreshToken: "rt-verify-free", Expiry: now.Add(time.Hour),
	}, false)
	if errAllow != nil || !keepAllowedFree || tierAllowedFree != "FREE" {
		t.Fatalf("expected VerifyRequired FREE import kept with tier=FREE when AllowFree=true, got keep=%v tier=%q err=%v", keepAllowedFree, tierAllowedFree, errAllow)
	}
}

