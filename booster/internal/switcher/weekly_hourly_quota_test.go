package switcher_test

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestWeeklyAndHourlyQuotaThresholds_ConfigNormalizationMigrationAndBackwardCompat(t *testing.T) {
	// 1. DefaultConfig preserves backward-compatible EffectiveWeeklyThreshold == EffectiveFiveHourThreshold == 0.20 when WeeklyQuotaThreshold is unset (0)
	def := switcher.DefaultConfig()
	if math.Abs(def.QuotaThreshold-0.20) > 1e-9 {
		t.Fatalf("expected DefaultConfig().QuotaThreshold=0.20, got %v", def.QuotaThreshold)
	}
	if math.Abs(def.EffectiveFiveHourThreshold()-0.20) > 1e-9 || math.Abs(def.EffectiveWeeklyThreshold()-0.20) > 1e-9 {
		t.Fatalf("expected unset WeeklyQuotaThreshold to inherit EffectiveFiveHourThreshold=0.20, got 5h=%v wk=%v",
			def.EffectiveFiveHourThreshold(), def.EffectiveWeeklyThreshold())
	}

	// 2. Explicit separation: 5h=10% (0.10) and Weekly=2% (0.02) persists & reloads identically across ALL accounts (tier-independent)
	cfgPath := filepath.Join(t.TempDir(), "switcher_config.json")
	cs := switcher.NewConfigStore(cfgPath)
	next := cs.Get()
	next.QuotaThreshold = 0.10
	next.WeeklyQuotaThreshold = 0.02
	updated, err := cs.Update(next)
	if err != nil {
		t.Fatalf("Update(5h=0.10, wk=0.02) failed: %v", err)
	}
	if math.Abs(updated.EffectiveFiveHourThreshold()-0.10) > 1e-9 || math.Abs(updated.EffectiveWeeklyThreshold()-0.02) > 1e-9 {
		t.Fatalf("expected 5h=0.10 & Weekly=0.02, got %+v", updated)
	}
	reloaded := switcher.NewConfigStore(cfgPath).Get()
	if math.Abs(reloaded.QuotaThreshold-0.10) > 1e-9 || math.Abs(reloaded.WeeklyQuotaThreshold-0.02) > 1e-9 {
		t.Fatalf("reloaded mismatch: %+v", reloaded)
	}

	// 3. Boundary clamping: Weekly [0.1%..95%] (0.001..0.95), 5h [2%..95%] (0.02..0.95)
	next.WeeklyQuotaThreshold = 0.01
	if u, _ := cs.Update(next); math.Abs(u.WeeklyQuotaThreshold-0.01) > 1e-9 {
		t.Fatalf("expected Weekly=0.01 preserved, got %v", u.WeeklyQuotaThreshold)
	}
	next.WeeklyQuotaThreshold = 0.003
	if u, _ := cs.Update(next); math.Abs(u.WeeklyQuotaThreshold-0.003) > 1e-9 {
		t.Fatalf("expected Weekly 0.003 (0.3%%) preserved, got %v", u.WeeklyQuotaThreshold)
	}
	next.WeeklyQuotaThreshold = 0.001
	if u, _ := cs.Update(next); math.Abs(u.WeeklyQuotaThreshold-0.001) > 1e-9 || math.Abs(u.EffectiveWeeklyThreshold()-0.001) > 1e-9 {
		t.Fatalf("expected Weekly 0.001 (0.1%%) preserved with EffectiveWeeklyThreshold=0.001, got %+v", u)
	}
	next.WeeklyQuotaThreshold = 0.0005
	if u, _ := cs.Update(next); math.Abs(u.WeeklyQuotaThreshold-0.001) > 1e-9 {
		t.Fatalf("expected Weekly 0.0005 clamped to 0.001, got %v", u.WeeklyQuotaThreshold)
	}
	next.WeeklyQuotaThreshold = -0.25
	if u, _ := cs.Update(next); math.Abs(u.WeeklyQuotaThreshold-0.001) > 1e-9 {
		t.Fatalf("expected Weekly -0.25 clamped to 0.001, got %v", u.WeeklyQuotaThreshold)
	}
	next.WeeklyQuotaThreshold = 0.99
	if u, _ := cs.Update(next); math.Abs(u.WeeklyQuotaThreshold-0.95) > 1e-9 {
		t.Fatalf("expected Weekly 0.99 clamped to 0.95, got %v", u.WeeklyQuotaThreshold)
	}
	// 5h decimal threshold down to 0.1% (0.001)
	next.QuotaThreshold = 0.005 // 0.5%
	if u, _ := cs.Update(next); math.Abs(u.QuotaThreshold-0.005) > 1e-9 || math.Abs(u.EffectiveFiveHourThreshold()-0.005) > 1e-9 {
		t.Fatalf("expected 5h QuotaThreshold 0.005 (0.5%%) preserved, got %+v", u)
	}

	// FREE weekly-only account (<5h remaining before weekly reset -> GetUserStatus classifies resetTime as "5h"!):
	// UpdateFromLiveSummary MUST clamp WeeklyFraction + FiveHourFraction together so IsFreeWeeklyOnlyGemini NEVER flips false!
	qsFree := switcher.NewQuotaStore(filepath.Join(t.TempDir(), "qfree"), "http://127.0.0.1:1")
	qsFree.Set(switcher.AccountQuota{
		Email:            "free.near.reset@example.com",
		Tier:             "FREE",
		TierVerified:     true,
		ProjectID:        "aicode-consumers",
		WeeklyFraction:   0.64,
		FiveHourFraction: 0.64,
		WeeklyReset:      time.Now().UTC().Add(3 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    "",
	})
	qsFree.UpdateFromLiveSummary(&idlegate.UserQuotaCreditsSummary{
		Email:                     "free.near.reset@example.com",
		HasGeminiQuota:            true,
		GeminiMinFraction:         0.582,
		HasGeminiFiveHourQuota:    true,
		GeminiFiveHourMinFraction: 0.582,
	})
	qFreeAfter, _ := qsFree.Get("free.near.reset@example.com")
	if math.Abs(qFreeAfter.WeeklyFraction-0.582) > 1e-6 || math.Abs(qFreeAfter.FiveHourFraction-0.582) > 1e-6 || qFreeAfter.FiveHourReset != "" {
		t.Fatalf("FREE account desynced FiveHourFraction from WeeklyFraction: %+v", qFreeAfter)
	}
	if !switcher.IsFreeWeeklyOnlyGemini(qFreeAfter.Tier, qFreeAfter.WeeklyFraction, qFreeAfter.FiveHourFraction, qFreeAfter.FiveHourReset) {
		t.Fatalf("expected IsFreeWeeklyOnlyGemini=true after live summary clamp, got false for %+v", qFreeAfter)
	}

	// 4. Legacy switcher_config.json without weekly_quota_threshold (from 044) inherits quota_threshold;
	// transitional switcher_config.json with ultra_quota_threshold (from draft 045) migrates cleanly into WeeklyQuotaThreshold!
	legacy044Path := filepath.Join(t.TempDir(), "legacy044.json")
	_ = os.WriteFile(legacy044Path, []byte(`{"auto_switch_enabled":true,"quota_threshold":0.15}`), 0o600)
	c044 := switcher.NewConfigStore(legacy044Path).Get()
	if math.Abs(c044.EffectiveFiveHourThreshold()-0.15) > 1e-9 || math.Abs(c044.EffectiveWeeklyThreshold()-0.15) > 1e-9 {
		t.Fatalf("expected legacy 044 config to preserve 0.15 on both windows until separated, got %+v", c044)
	}

	draft045Path := filepath.Join(t.TempDir(), "draft045.json")
	_ = os.WriteFile(draft045Path, []byte(`{"auto_switch_enabled":true,"quota_threshold":0.10,"ultra_quota_threshold":0.02}`), 0o600)
	c045 := switcher.NewConfigStore(draft045Path).Get()
	if math.Abs(c045.EffectiveFiveHourThreshold()-0.10) > 1e-9 || math.Abs(c045.EffectiveWeeklyThreshold()-0.02) > 1e-9 {
		t.Fatalf("expected draft 045 config to migrate ultra_quota_threshold=0.02 into WeeklyQuotaThreshold=0.02 (5h=0.10), got %+v", c045)
	}
}

func TestWindowSeparatedAutoSwitch_AppliesUniformlyAcrossProAndUltra_WithExplicitWindowReason(t *testing.T) {
	now := time.Now().UTC()
	cfg := switcher.DefaultConfig()
	cfg.QuotaThreshold = 0.10       // Ngưỡng Quota Giờ (5h) = 10%
	cfg.WeeklyQuotaThreshold = 0.02 // Ngưỡng Quota Tuần = 2%
	cfg.LastMileDrain = true
	cfg.PreferUltra = true

	// 1. BOTH PRO and ULTRA accounts with Weekly=5.2%..9.5% (> 2% Weekly threshold) and 5h=86.7%..99% (> 10% 5h threshold)
	// MUST stay active without switching — even under 3 root agents + 4 subagents + 432,161 prompt tokens!
	for _, tc := range []struct {
		email    string
		tier     string
		tierID   string
		tierName string
		wk       float64
		fh       float64
	}{
		{"pro.drain@example.com", "PRO", "g1-pro-tier", "Google AI Pro", 0.085, 0.96},
		{"ultra.drain@example.com", "ULTRA", "g1-ultra-tier", "Google AI Ultra", 0.052, 0.867},
		{"trial.drain@example.com", "PRO_TRIAL", "g1-pro-tier", "Google AI Pro", 0.095, 0.99},
	} {
		q := switcher.AccountQuota{
			Email:                  tc.email,
			Tier:                   tc.tier,
			ProjectID:              "aicode-consumers",
			WeeklyFraction:         tc.wk,
			FiveHourFraction:       tc.fh,
			ClaudeWeeklyFraction:   0.99,
			ClaudeFiveHourFraction: 1.0,
			HasClaudeQuota:         tc.tier != "PRO_TRIAL",
			WeeklyReset:            now.Add(62 * time.Hour).Format(time.RFC3339),
			FiveHourReset:          now.Add(4 * time.Hour).Format(time.RFC3339),
		}
		sum := &idlegate.UserQuotaCreditsSummary{
			Email:               tc.email,
			UserTierID:          tc.tierID,
			UserTierName:        tc.tierName,
			ActiveModelPool:     "gemini",
			ActiveModelFraction: tc.wk, // GetUserStatus reports min(wk, 5h) = wk!
			HasActiveModelQuota: true,
			GeminiMinFraction:   tc.wk,
			HasGeminiQuota:      true,
		}
		if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(sum, q, true, cfg, false, 1, 0, 35000); reason != "" {
			t.Fatalf("[%s %s] expected Weekly=%.1f%% (>2%%) & 5h=%.1f%% (>10%%) NOT to switch, got %q", tc.tier, tc.email, tc.wk*100, tc.fh*100, reason)
		}
		if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(sum, q, true, cfg, false, 3, 4, 432161); reason != "" {
			t.Fatalf("[%s %s] expected Weekly=%.1f%% (>2%%) & 5h=%.1f%% NOT to switch under 3ag+4sub+432k context, got %q", tc.tier, tc.email, tc.wk*100, tc.fh*100, reason)
		}

		// Intra-poll Weekly drop (e.g. 8.5% -> 4.8% while 5h=86.7%..99%) MUST be attributed to Weekly (> 2%), NEVER false-triggering 5h!
		sumDrop := *sum
		sumDrop.ActiveModelFraction = tc.wk - 0.025
		sumDrop.GeminiMinFraction = tc.wk - 0.025
		if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(&sumDrop, q, true, cfg, false, 3, 4, 432161); reason != "" {
			t.Fatalf("[%s %s] expected intra-poll Weekly burn %.1f%%->%.1f%% NOT to misattribute to 5h, got %q",
				tc.tier, tc.email, tc.wk*100, (tc.wk-0.025)*100, reason)
		}
	}

	// 2. When 5h (Quota Giờ) drops to <= 10% (e.g. 9.2%) EVEN IF Weekly is 80%, BOTH PRO and ULTRA MUST switch immediately with a "5h" reason!
	for _, tier := range []string{"PRO", "ULTRA"} {
		q5hLow := switcher.AccountQuota{
			Email: "low5h." + strings.ToLower(tier) + "@example.com", Tier: tier, ProjectID: "aicode-consumers",
			WeeklyFraction: 0.80, FiveHourFraction: 0.092,
			WeeklyReset: now.Add(72 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(3 * time.Hour).Format(time.RFC3339),
		}
		sum5hLow := &idlegate.UserQuotaCreditsSummary{
			Email: q5hLow.Email, ActiveModelPool: "gemini",
			ActiveModelFraction: 0.092, HasActiveModelQuota: true, GeminiMinFraction: 0.092, HasGeminiQuota: true,
		}
		_, reason := switcher.EvaluateAutoSwitchTriggerWithContext(sum5hLow, q5hLow, true, cfg, false, 1, 0, 0)
		if reason == "" || !strings.Contains(reason, "5h") {
			t.Fatalf("[%s] expected 5h=9.2%% <= 10%% (with Weekly=80%%) to trigger with explicit '5h' reason, got %q", tier, reason)
		}
	}

	// 3. When Weekly (Quota Tuần) drops to <= 2% (e.g. 1.8%) EVEN IF 5h is 95%, BOTH PRO and ULTRA MUST switch immediately with a "Tuần" reason!
	for _, tier := range []string{"PRO", "ULTRA"} {
		qWkLow := switcher.AccountQuota{
			Email: "lowwk." + strings.ToLower(tier) + "@example.com", Tier: tier, ProjectID: "aicode-consumers",
			WeeklyFraction: 0.018, FiveHourFraction: 0.95,
			WeeklyReset: now.Add(72 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(3 * time.Hour).Format(time.RFC3339),
		}
		sumWkLow := &idlegate.UserQuotaCreditsSummary{
			Email: qWkLow.Email, ActiveModelPool: "gemini",
			ActiveModelFraction: 0.018, HasActiveModelQuota: true, GeminiMinFraction: 0.018, HasGeminiQuota: true,
		}
		_, reason := switcher.EvaluateAutoSwitchTriggerWithContext(sumWkLow, qWkLow, true, cfg, false, 1, 0, 0)
		if reason == "" || !strings.Contains(reason, "Tuần") {
			t.Fatalf("[%s] expected Weekly=1.8%% <= 2%% (with 5h=95%%) to trigger with explicit 'Tuần' reason, got %q", tier, reason)
		}
	}

	// 4. Claude and PoolModeBoth honor separated Weekly (2%) vs 5h (10%) identically
	cfgBoth := cfg
	cfgBoth.QuotaPoolMode = switcher.PoolModeBoth
	qClaudeDrainingWk := switcher.AccountQuota{
		Email: "pro.claude@example.com", Tier: "PRO", ProjectID: "p",
		WeeklyFraction: 0.85, FiveHourFraction: 0.92,
		ClaudeWeeklyFraction: 0.065, ClaudeFiveHourFraction: 0.88, HasClaudeQuota: true,
		WeeklyReset: now.Add(60 * time.Hour).Format(time.RFC3339), ClaudeWeeklyReset: now.Add(60 * time.Hour).Format(time.RFC3339),
	}
	sumClaudeDrainingWk := &idlegate.UserQuotaCreditsSummary{
		Email: "pro.claude@example.com", ActiveModelPool: "claude",
		GeminiMinFraction: 0.85, HasGeminiQuota: true,
		ClaudeMinFraction: 0.065, HasClaudeQuota: true,
	}
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(sumClaudeDrainingWk, qClaudeDrainingWk, true, cfgBoth, false, 1, 0, 0); reason != "" {
		t.Fatalf("expected PRO in PoolModeBoth with ClaudeWeekly=6.5%% (>2%%) & Claude5h=88%% (>10%%) NOT to switch, got %q", reason)
	}
	// Once Claude 5h drops to 8.5% (<= 10%), PoolModeBoth triggers with "5h" reason!
	qClaudeLow5h := qClaudeDrainingWk
	qClaudeLow5h.ClaudeFiveHourFraction = 0.085
	sumClaudeLow5h := *sumClaudeDrainingWk
	sumClaudeLow5h.ClaudeMinFraction = 0.065
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(&sumClaudeLow5h, qClaudeLow5h, true, cfgBoth, false, 1, 0, 0); reason == "" || !strings.Contains(reason, "5h") {
		t.Fatalf("expected PoolModeBoth with Claude5h=8.5%% <= 10%% to trigger with '5h' reason, got %q", reason)
	}
}

func TestWindowSeparatedRanking_SmartBurn_RuntimeExit_AndProactiveUltraZeroPingPong(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})

	for _, acc := range []struct{ email, tier string }{
		{"active_exhausted@example.com", "PRO"},
		{"pro_lowwk8_high5h@example.com", "PRO"},
		{"ultra_lowwk7_high5h@example.com", "ULTRA"},
		{"pro_highwk80_low5h8@example.com", "PRO"},
		{"pro_exhaustedwk15@example.com", "PRO"},
	} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        acc.email,
			AccessToken:  "tok-" + acc.email,
			RefreshToken: "rt-" + acc.email,
			Expiry:       now.Add(time.Hour),
			Tier:         acc.tier,
			Status:       "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := cfgStore.Get()
	cfg.QuotaThreshold = 0.10       // 5h <= 10%
	cfg.WeeklyQuotaThreshold = 0.02 // Weekly <= 2%
	cfg.PreferUltra = true
	cfg.SmartBurnRate = true
	cfg.LastMileDrain = true
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{
		Email: "active_exhausted@example.com", Tier: "PRO", ProjectID: "p",
		WeeklyFraction: 0.50, FiveHourFraction: 0.04,
	})
	// PRO with Weekly=8.5% (> 2% Weekly!) and 5h=95% (> 10% 5h!) -> MUST be Eligible=true (NOT rejected by tier!)
	qs.Set(switcher.AccountQuota{
		Email: "pro_lowwk8_high5h@example.com", Tier: "PRO", ProjectID: "p",
		WeeklyFraction: 0.085, FiveHourFraction: 0.95,
		WeeklyReset: now.Add(24 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339),
	})
	// ULTRA with Weekly=7.5% (> 2% Weekly!) and 5h=96% (> 10% 5h!) -> MUST also be Eligible=true!
	qs.Set(switcher.AccountQuota{
		Email: "ultra_lowwk7_high5h@example.com", Tier: "ULTRA", ProjectID: "p",
		WeeklyFraction: 0.075, FiveHourFraction: 0.96,
		WeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339),
	})
	// PRO with Weekly=80% (> 2%) BUT 5h=8.5% (<= 10% 5h threshold!) -> MUST be SkipReason="below_threshold"!
	qs.Set(switcher.AccountQuota{
		Email: "pro_highwk80_low5h8@example.com", Tier: "PRO", ProjectID: "p",
		WeeklyFraction: 0.80, FiveHourFraction: 0.085,
		WeeklyReset: now.Add(72 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(3 * time.Hour).Format(time.RFC3339),
	})
	// PRO with Weekly=1.5% (<= 2% Weekly threshold!) and 5h=95% -> MUST be SkipReason="below_threshold"!
	qs.Set(switcher.AccountQuota{
		Email: "pro_exhaustedwk15@example.com", Tier: "PRO", ProjectID: "p",
		WeeklyFraction: 0.015, FiveHourFraction: 0.95,
		WeeklyReset: now.Add(72 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339),
	})

	creds, _ := vStore.ListAccountCredentials()
	views := switcher.BuildAccountViewsForPool(creds, qs.Snapshot(), nil, "active_exhausted@example.com", cfgStore.Get(), "gemini")
	byEmail := map[string]switcher.Candidate{}
	for _, v := range views {
		byEmail[v.Email] = v
	}

	if !byEmail["pro_lowwk8_high5h@example.com"].Eligible {
		t.Fatalf("expected PRO with Weekly=8.5%% (>2%%) & 5h=95%% (>10%%) to be Eligible=true, got %+v", byEmail["pro_lowwk8_high5h@example.com"])
	}
	if strings.Contains(byEmail["pro_lowwk8_high5h@example.com"].PriorityHint, "⏳") {
		t.Fatalf("expected PRO with Weekly=8.5%% (>5%% runway) & 5h=95%% to be in healthy runwayTier=1 without thin-runway warning, got hint=%q",
			byEmail["pro_lowwk8_high5h@example.com"].PriorityHint)
	}
	if !byEmail["ultra_lowwk7_high5h@example.com"].Eligible {
		t.Fatalf("expected ULTRA with Weekly=7.5%% (>2%%) & 5h=96%% (>10%%) to be Eligible=true, got %+v", byEmail["ultra_lowwk7_high5h@example.com"])
	}
	if byEmail["pro_highwk80_low5h8@example.com"].Eligible || byEmail["pro_highwk80_low5h8@example.com"].SkipReason != "below_threshold" {
		t.Fatalf("expected PRO with 5h=8.5%% (<=10%%) to be below_threshold even if Weekly=80%%, got %+v", byEmail["pro_highwk80_low5h8@example.com"])
	}
	if byEmail["pro_exhaustedwk15@example.com"].Eligible || byEmail["pro_exhaustedwk15@example.com"].SkipReason != "below_threshold" {
		t.Fatalf("expected PRO with Weekly=1.5%% (<=2%%) to be below_threshold even if 5h=95%%, got %+v", byEmail["pro_exhaustedwk15@example.com"])
	}

	// Proactive ULTRA promotion & anti-ping-pong across both low (2%) and high-ceiling (95%) configs
	activeEmail := "pro_lowwk8_high5h@example.com"
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			activeEmail = target
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: activeEmail, ActiveModelPool: "gemini"}
		},
		QueryMaxContextTokens: func() int { return 400000 },
	})

	// ULTRA at Weekly=7.5% (>= 6% hysteresis runway) & 5h=96% promotes cleanly without triggering exit!
	promoted, toEm, err := eng.PromoteToUltraIfPreferred(context.Background())
	if err != nil || !promoted || toEm != "ultra_lowwk7_high5h@example.com" {
		t.Fatalf("expected PromoteToUltraIfPreferred to promote to ultra_lowwk7_high5h@example.com, got promoted=%v to=%q err=%v", promoted, toEm, err)
	}
	qUNow, _ := eng.GetAccountQuota("ultra_lowwk7_high5h@example.com")
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(
		&idlegate.UserQuotaCreditsSummary{Email: "ultra_lowwk7_high5h@example.com", ActiveModelPool: "gemini", GeminiMinFraction: 0.075, HasGeminiQuota: true},
		qUNow, true, cfgStore.Get(), false, 2, 3, 400000,
	); reason != "" {
		t.Fatalf("expected zero ping-pong exit after promoting onto ULTRA at 7.5%% Weekly / 96%% 5h, got %q", reason)
	}

	// High-ceiling 95% anti-ping-pong: when both 5h=95% and Weekly=95% and ULTRA sits at 95.0%, PromoteToUltraIfPreferred MUST NOT promote!
	cfg95 := cfgStore.Get()
	cfg95.QuotaThreshold = 0.95
	cfg95.WeeklyQuotaThreshold = 0.95
	_, _ = cfgStore.Update(cfg95)
	activeEmail = "pro_lowwk8_high5h@example.com"
	qs.Set(switcher.AccountQuota{Email: "ultra_lowwk7_high5h@example.com", Tier: "ULTRA", ProjectID: "p", WeeklyFraction: 0.95, FiveHourFraction: 0.95})
	if prom95, _, pErr := eng.PromoteToUltraIfPreferred(context.Background()); pErr != nil || prom95 {
		t.Fatalf("PING-PONG BUG: PromoteToUltraIfPreferred promoted onto 95%% ULTRA when exit threshold is 95%%!")
	}

	// Emergency all-below-threshold fallback floor: ANY tier (PRO or ULTRA) with Weekly > 1% and 5h > 2% survives fallback,
	// whereas Weekly <= 1% or 5h <= 2% is excluded!
	fbCfg := switcher.DefaultConfig()
	fbCfg.QuotaThreshold = 0.15
	fbCfg.WeeklyQuotaThreshold = 0.05
	fbCreds := []vault.StoredCredential{
		{Email: "act@example.com", Tier: "PRO", Status: "on", RefreshToken: "r0"},
		{Email: "pro_wk16_5h80@example.com", Tier: "PRO", Status: "on", RefreshToken: "r1"},
		{Email: "pro_wk50_5h15@example.com", Tier: "PRO", Status: "on", RefreshToken: "r2"},
		{Email: "ultra_wk08_5h80@example.com", Tier: "ULTRA", Status: "on", RefreshToken: "r3"},
	}
	fbQuotas := map[string]switcher.AccountQuota{
		"act@example.com":             {Email: "act@example.com", Tier: "PRO", WeeklyFraction: 0.005, FiveHourFraction: 0.005},
		"pro_wk16_5h80@example.com":   {Email: "pro_wk16_5h80@example.com", Tier: "PRO", WeeklyFraction: 0.016, FiveHourFraction: 0.80},
		"pro_wk50_5h15@example.com":   {Email: "pro_wk50_5h15@example.com", Tier: "PRO", WeeklyFraction: 0.50, FiveHourFraction: 0.015},
		"ultra_wk08_5h80@example.com": {Email: "ultra_wk08_5h80@example.com", Tier: "ULTRA", WeeklyFraction: 0.008, FiveHourFraction: 0.80},
	}
	fbRanked := switcher.RankCandidatesForPool(fbCreds, fbQuotas, nil, "act@example.com", fbCfg, "gemini")
	if len(fbRanked) != 1 || fbRanked[0].Email != "pro_wk16_5h80@example.com" {
		t.Fatalf("expected PRO with Weekly=1.6%% (>1%%) & 5h=80%% (>2%%) to be the sole valid emergency fallback, got %+v", fbRanked)
	}
}

func TestEngineRun_ColdStartHydratesCloudBucketsBeforeComparingMinSummaryAgainst5hThreshold(t *testing.T) {
	now := time.Now().UTC()
	// Cloud Code returns Weekly=5.2% (> 2% Weekly threshold) and 5h=86.7% (> 10% 5h threshold)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.052, "resetTime": now.Add(60 * time.Hour).Format(time.RFC3339)},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 0.867, "resetTime": now.Add(4 * time.Hour).Format(time.RFC3339)},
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
	for _, em := range []string{"active.cold@example.com", "standby.full@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: now.Add(time.Hour), Tier: "PRO", Status: "on", ProjectID: "aicode-consumers",
		})
	}
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	c := cfgStore.Get()
	c.QuotaThreshold = 0.10       // 5h <= 10%
	c.WeeklyQuotaThreshold = 0.02 // Weekly <= 2%
	c.AutoPrimeTimers = false
	_, _ = cfgStore.Update(c)

	// Empty quota log directory (cold start: zero pre-existing Cloud Code buckets in memory/disk!)
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "empty_qlog"), srv.URL)
	var switchCount atomic.Int32
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			switchCount.Add(1)
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			// language_server GetUserStatus only reports combined min(5.2%, 86.7%) = 5.2% (<= 10% 5h threshold, > 2% Weekly threshold)!
			return &idlegate.UserQuotaCreditsSummary{
				Email:               "active.cold@example.com",
				UserTierID:          "g1-pro-tier",
				ActiveModelPool:     "gemini",
				ActiveModelFraction: 0.052,
				HasActiveModelQuota: true,
				GeminiMinFraction:   0.052,
				HasGeminiQuota:      true,
			}
		},
	})

	runCtx, cancel := context.WithCancel(context.Background())
	go eng.Run(runCtx)
	time.Sleep(2100 * time.Millisecond) // Span past initial 1500ms Engine.Run tick
	cancel()

	if got := switchCount.Load(); got != 0 {
		t.Fatalf("expected cold-start Engine.Run NOT to false-switch active account with Weekly=5.2%% (>2%%) & 5h=86.7%% (>10%%), got %d switches", got)
	}
}

func TestWindowSeparatedThresholds_HigherWeeklyThan5h_AndRuntimeExitFilter(t *testing.T) {
	now := time.Now().UTC()
	// Reverse direction: user configures Weekly <= 25% (conserving Weekly) while 5h <= 10%
	cfg := switcher.DefaultConfig()
	cfg.QuotaThreshold = 0.10       // 5h <= 10%
	cfg.WeeklyQuotaThreshold = 0.25 // Weekly <= 25%
	cfg.LastMileDrain = false

	qWk20 := switcher.AccountQuota{
		Email: "p@example.com", Tier: "PRO", ProjectID: "p",
		WeeklyFraction: 0.20, FiveHourFraction: 0.90,
		WeeklyReset: now.Add(72 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(3 * time.Hour).Format(time.RFC3339),
	}
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(nil, qWk20, true, cfg, false, 1, 0, 0); reason == "" || !strings.Contains(reason, "Tuần") {
		t.Fatalf("expected Weekly=20%% <= 25%% (with 5h=90%%) to trigger on 'Tuần', got %q", reason)
	}
	qWk40Fh15 := switcher.AccountQuota{
		Email: "p2@example.com", Tier: "PRO", ProjectID: "p",
		WeeklyFraction: 0.40, FiveHourFraction: 0.15,
		WeeklyReset: now.Add(72 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(3 * time.Hour).Format(time.RFC3339),
	}
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(nil, qWk40Fh15, true, cfg, false, 1, 0, 30000); reason != "" {
		t.Fatalf("expected Weekly=40%% (>25%%) & 5h=15%% (>10%%) NOT to switch under normal context, got %q", reason)
	}

	// FilterCandidatesAboveRuntimeExitForModels with 5h=20%, Weekly=2% under 400k context (strict decoupled 5h threshold = 20%, Weekly = 2%):
	// PRO with Weekly=8.5% (>2%+2%) and 5h=88% (>20%+2%) MUST beat PRO with Weekly=90% and 5h=16% (<=20% 5h threshold)!
	// And PRO with 5h=24% (>20% configured!) MUST NOT false-trigger auto-switch under 400k context!
	cfgDeepWk := switcher.DefaultConfig()
	cfgDeepWk.QuotaThreshold = 0.20
	cfgDeepWk.WeeklyQuotaThreshold = 0.02
	qStrict24 := switcher.AccountQuota{
		Email: "strict24@example.com", Tier: "PRO", ProjectID: "p",
		WeeklyFraction: 0.085, FiveHourFraction: 0.24,
		WeeklyReset: now.Add(72 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(3 * time.Hour).Format(time.RFC3339),
	}
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(nil, qStrict24, true, cfgDeepWk, false, 2, 2, 400000); reason != "" {
		t.Fatalf("expected decoupled 5h=24%% (>20%% configured) & Weekly=8.5%% (>2%%) NOT to false-trigger under 400k context, got %q", reason)
	}
	creds := []vault.StoredCredential{
		{Email: "act@example.com", Tier: "PRO", Status: "on", RefreshToken: "r0"},
		{Email: "pro_highwk_thin5h@example.com", Tier: "PRO", Status: "on", RefreshToken: "r1"},
		{Email: "pro_lowwk8_full5h@example.com", Tier: "PRO", Status: "on", RefreshToken: "r2"},
	}
	quotas := map[string]switcher.AccountQuota{
		"act@example.com":               {Email: "act@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.01, FiveHourFraction: 0.05},
		"pro_highwk_thin5h@example.com": {Email: "pro_highwk_thin5h@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.90, FiveHourFraction: 0.16, WeeklyReset: now.Add(20 * time.Hour).Format(time.RFC3339)},
		"pro_lowwk8_full5h@example.com": {Email: "pro_lowwk8_full5h@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.085, FiveHourFraction: 0.88, WeeklyReset: now.Add(96 * time.Hour).Format(time.RFC3339)},
	}
	ranked := switcher.RankCandidatesForPool(creds, quotas, nil, "act@example.com", cfgDeepWk, "gemini")
	filtered := switcher.FilterCandidatesAboveRuntimeExitForModels(ranked, quotas, cfgDeepWk, "gemini", nil, 1, 0, 400000, now)
	if len(filtered) == 0 || filtered[0].Email != "pro_lowwk8_full5h@example.com" {
		t.Fatalf("expected pro_lowwk8_full5h (Weekly=8.5%%>2%%, 5h=88%%>20%%) to win runtime exit filter over 16%%-5h candidate, got %+v", filtered)
	}
}

func TestColdStartCloudCodeOutage_DoesNotFalseSwitchOrPollute5h_UntilSeparatedBucketsHydrate(t *testing.T) {
	now := time.Now().UTC()
	var cloudHealthy atomic.Bool // Starts FALSE: simulates HTTP 502 outage on cold start!

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !cloudHealthy.Load() {
			http.Error(w, "upstream 502 bad gateway", http.StatusBadGateway)
			return
		}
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
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.052, "resetTime": now.Add(60 * time.Hour).Format(time.RFC3339)},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 0.867, "resetTime": now.Add(4 * time.Hour).Format(time.RFC3339)},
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
	for _, em := range []string{"active.outage@example.com", "standby.full@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: now.Add(time.Hour), Tier: "PRO", Status: "on", ProjectID: "aicode-consumers",
		})
	}
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	c := cfgStore.Get()
	c.QuotaThreshold = 0.10       // 5h <= 10%
	c.WeeklyQuotaThreshold = 0.02 // Weekly <= 2%
	c.AutoPrimeTimers = false
	_, _ = cfgStore.Update(c)

	qLogDir := filepath.Join(tmp, "empty_qlog")
	qs := switcher.NewQuotaStore(qLogDir, srv.URL)
	var switchCount atomic.Int32
	var curMinFrac atomic.Uint64
	curMinFrac.Store(math.Float64bits(0.052)) // 5.2% > 2% Weekly threshold, <= 10% 5h threshold

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			switchCount.Add(1)
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			f := math.Float64frombits(curMinFrac.Load())
			return &idlegate.UserQuotaCreditsSummary{
				Email:               "active.outage@example.com",
				UserTierID:          "g1-pro-tier",
				ActiveModelPool:     "gemini",
				ActiveModelFraction: f,
				HasActiveModelQuota: true,
				GeminiMinFraction:   f,
				HasGeminiQuota:      true,
				MinModelFraction:    f,
				HasModelQuota:       true,
			}
		},
	})

	runCtx, cancel := context.WithCancel(context.Background())
	go eng.Run(runCtx)
	time.Sleep(3000 * time.Millisecond) // Span past 1500ms tick + 3x 502 retry backoff (750ms) + trigger evaluation!

	// 1. During Cloud Code 502 outage, unseparated min(Weekly, 5h)=5.2% (> 2% Weekly threshold) MUST NOT false-switch!
	if got := switchCount.Load(); got != 0 {
		cancel()
		t.Fatalf("expected 0 false switches during cold-start Cloud Code 502 outage (min=5.2%% > 2%% Weekly), got %d", got)
	}
	qDuringOutage, hasQOutage := qs.Get("active.outage@example.com")
	if !hasQOutage || !qDuringOutage.FromLiveSummaryOnly {
		cancel()
		t.Fatalf("expected active.outage@example.com to be marked FromLiveSummaryOnly during Cloud Code outage, got has=%v q=%+v", hasQOutage, qDuringOutage)
	}
	if _, rOutage := switcher.EvaluateAutoSwitchTriggerWithContext(&idlegate.UserQuotaCreditsSummary{
		Email: "active.outage@example.com", ActiveModelPool: "gemini",
		ActiveModelFraction: 0.052, HasActiveModelQuota: true, GeminiMinFraction: 0.052, HasGeminiQuota: true,
	}, qDuringOutage, true, cfgStore.Get(), false, 1, 0, 0); rOutage != "" {
		cancel()
		t.Fatalf("expected unhydrated live-summary 5.2%% (> 2%% Weekly) NOT to false-trigger 5h switch, got %q", rOutage)
	}

	// 2. Synthetic live-summary entry (even if flushed via SaveToDisk + HydrateFromDisk) MUST NOT falsely disqualify
	// the account as below_threshold against 10% 5h when viewed as a standby candidate!
	_ = qs.SaveToDisk()
	qsReloaded := switcher.NewQuotaStore(qLogDir, srv.URL)
	qsReloaded.HydrateFromDisk()
	creds, _ := vStore.ListAccountCredentials()
	views := switcher.BuildAccountViewsForPool(creds, qsReloaded.Snapshot(), nil, "standby.full@example.com", cfgStore.Get(), "gemini")
	for _, v := range views {
		if v.Email == "active.outage@example.com" && (!v.Eligible || v.SkipReason == "below_threshold" || strings.HasPrefix(v.PriorityHint, "⏳ Hồi 5h")) {
			cancel()
			t.Fatalf("expected unhydrated live-summary entry (min=5.2%% > 2%% Weekly) NOT to be falsely marked below_threshold or 'Hồi 5h' after disk round-trip, got %+v", v)
		}
	}

	// 3. Even during Cloud Code outage, if unseparated min(Weekly, 5h) drops to <= 2% (e.g. 1.5%), a breach is 100% certain so it MUST switch!
	curMinFrac.Store(math.Float64bits(0.015))
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) && switchCount.Load() == 0 {
		time.Sleep(50 * time.Millisecond)
	}
	cancel()
	if got := switchCount.Load(); got == 0 {
		t.Fatalf("expected guaranteed switch when unseparated min(Weekly, 5h)=1.5%% <= min(2%%, 10%%) even during Cloud Code outage")
	}
}

func TestWindowSeparated_RescueCandidate_SmartSurvivalMargin_PreWarm5h_AndConfigAliasPrecedence(t *testing.T) {
	now := time.Now().UTC()

	// 1. Config alias precedence: explicit "quota_threshold": 0.20 on disk MUST NOT be overwritten by "five_hour_quota_threshold": 0.10
	aliasPath := filepath.Join(t.TempDir(), "alias.json")
	_ = os.WriteFile(aliasPath, []byte(`{"auto_switch_enabled":true,"quota_threshold":0.20,"five_hour_quota_threshold":0.10,"weekly_quota_threshold":0.02}`), 0o600)
	cAlias := switcher.NewConfigStore(aliasPath).Get()
	if math.Abs(cAlias.QuotaThreshold-0.20) > 1e-9 {
		t.Fatalf("expected explicit quota_threshold=0.20 to win over five_hour_quota_threshold=0.10, got %v", cAlias.QuotaThreshold)
	}
	onlyAliasPath := filepath.Join(t.TempDir(), "only_alias.json")
	_ = os.WriteFile(onlyAliasPath, []byte(`{"auto_switch_enabled":true,"five_hour_quota_threshold":0.12,"weekly_quota_threshold":0.02}`), 0o600)
	cOnlyAlias := switcher.NewConfigStore(onlyAliasPath).Get()
	if math.Abs(cOnlyAlias.QuotaThreshold-0.12) > 1e-9 {
		t.Fatalf("expected five_hour_quota_threshold=0.12 to apply when quota_threshold is omitted, got %v", cOnlyAlias.QuotaThreshold)
	}

	// 2. SmartBurnRate runwayTier=0 survivalMargin MUST honor separated (wkExit, fhExit):
	// With Weekly<=25% and 5h<=10%, safe_5h18 (Weekly=80%, 5h=18% -> +8% 5h runway) MUST beat trap_wk255 (Weekly=25.5%, 5h=95% -> +0.5% Weekly trap!)
	cfgHighWk := switcher.DefaultConfig()
	cfgHighWk.QuotaThreshold = 0.10
	cfgHighWk.WeeklyQuotaThreshold = 0.25
	cfgHighWk.SmartBurnRate = true
	cfgHighWk.LastMileDrain = false
	rCreds := []vault.StoredCredential{
		{Email: "act@example.com", Tier: "PRO", Status: "on", RefreshToken: "r0"},
		{Email: "trap_wk255@example.com", Tier: "PRO", Status: "on", RefreshToken: "r1"},
		{Email: "safe_5h18@example.com", Tier: "PRO", Status: "on", RefreshToken: "r2"},
	}
	rQuotas := map[string]switcher.AccountQuota{
		"act@example.com":        {Email: "act@example.com", Tier: "PRO", WeeklyFraction: 0.05, FiveHourFraction: 0.05},
		"trap_wk255@example.com": {Email: "trap_wk255@example.com", Tier: "PRO", WeeklyFraction: 0.255, FiveHourFraction: 0.95, WeeklyReset: now.Add(24 * time.Hour).Format(time.RFC3339)},
		"safe_5h18@example.com":  {Email: "safe_5h18@example.com", Tier: "PRO", WeeklyFraction: 0.80, FiveHourFraction: 0.18, WeeklyReset: now.Add(96 * time.Hour).Format(time.RFC3339)},
	}
	rRanked := switcher.RankCandidatesForPool(rCreds, rQuotas, nil, "act@example.com", cfgHighWk, "gemini")
	if len(rRanked) < 2 || rRanked[0].Email != "safe_5h18@example.com" {
		t.Fatalf("expected safe_5h18 (+8%% 5h runway) to rank #1 ahead of trap_wk255 (+0.5%% Weekly runway), got %+v", rRanked)
	}

	// 3. FindProactiveLastMileRescueCandidate & PrimeUntouchedTimers honor separated WeeklyQuotaThreshold=2% (0.02):
	// A standby PRO account with Weekly=12% (> 1% Last-Mile floor + 6% net rescue) & 5h=100% (<6h until Weekly reset)
	// MUST be both rescued by FindProactiveLastMileRescueCandidate AND eligible for 5h pre-warming!
	var primedModels atomic.Int32
	primeSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, ":generateContent"):
			primedModels.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"candidates": []any{map[string]any{}}})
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
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.12, "resetTime": now.Add(3 * time.Hour).Format(time.RFC3339)},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 0.999, "resetTime": now.Add(5 * time.Hour).Format(time.RFC3339), "description": "used"},
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer primeSrv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"long.active@example.com", "dying.12wk@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: now.Add(time.Hour), Tier: "PRO", Status: "on", ProjectID: "aicode-consumers",
		})
	}
	cs := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cLow := cs.Get()
	cLow.QuotaThreshold = 0.10
	cLow.WeeklyQuotaThreshold = 0.02
	cLow.AutoPrimeTimers = true
	cLow.PreWarm5hCount = 1
	_, _ = cs.Update(cLow)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), primeSrv.URL)
	qs.Set(switcher.AccountQuota{
		Email: "long.active@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.78, FiveHourFraction: 0.92,
		WeeklyReset: now.Add(120 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339),
	})
	qs.Set(switcher.AccountQuota{
		Email: "dying.12wk@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.12, FiveHourFraction: 1.0,
		WeeklyReset: now.Add(3 * time.Hour).Format(time.RFC3339), FiveHourReset: "",
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:          vStore,
		Config:         cs,
		Quotas:         qs,
		PrimeStepDelay: time.Millisecond,
		WriteCredentials: func(vault.StoredCredential) error {
			return nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "long.active@example.com", ActiveModelPool: "gemini"}
		},
	})

	actQ, _ := qs.Get("long.active@example.com")
	rescueCand, okRescue := eng.FindProactiveLastMileRescueCandidate("long.active@example.com", "gemini", actQ, now)
	if !okRescue || rescueCand.Email != "dying.12wk@example.com" {
		t.Fatalf("expected FindProactiveLastMileRescueCandidate to rescue dying.12wk@example.com (Weekly=12%% with 2%% Weekly threshold, 3h left), got ok=%v cand=%+v", okRescue, rescueCand)
	}

	rep, pErr := eng.PrimeUntouchedTimers(context.Background(), true)
	if pErr != nil || rep.PreWarmed5h != 1 || primedModels.Load() != 1 {
		t.Fatalf("expected PrimeUntouchedTimers to pre-warm 5h on dying.12wk@example.com (Weekly=12%% >= 2%%+5%%), got rep=%+v err=%v calls=%d", rep, pErr, primedModels.Load())
	}
}

func TestLiveSummaryWindowClassified5h_ClampsQuotaStoreAndTriggersAt10PctWithoutWeeklyOrLastMileMasking(t *testing.T) {
	now := time.Now().UTC()
	cfg := switcher.DefaultConfig()
	cfg.QuotaThreshold = 0.10       // User configured 10% 5h threshold
	cfg.WeeklyQuotaThreshold = 0.01 // User configured 1% Weekly threshold
	cfg.LastMileDrain = true

	// 1. Exact reproduction of 18:35 / 19:22 bug:
	// Account has Weekly=10.8% (near 10% 5h threshold) and stale cached FiveHour=14.0% (> 10%).
	// Live GetUserStatus reports 5h window remainingFraction=8.5% (0.085 <= 0.10, YET > 0.108 - 0.03 = 0.078!).
	qs := switcher.NewQuotaStore(t.TempDir(), "")
	qs.Set(switcher.AccountQuota{
		Email:                  "low5h.near10wk@example.com",
		Tier:                   "PRO",
		ProjectID:              "aicode-consumers",
		WeeklyFraction:         0.108,
		FiveHourFraction:       0.140,
		ClaudeWeeklyFraction:   0.99,
		ClaudeFiveHourFraction: 1.0,
		HasClaudeQuota:         true,
		WeeklyReset:            now.Add(104 * time.Hour).Format(time.RFC3339),
		FiveHourReset:          now.Add(3 * time.Hour).Format(time.RFC3339),
	})

	liveSum := &idlegate.UserQuotaCreditsSummary{
		Email:                     "low5h.near10wk@example.com",
		ActiveModelPool:           "gemini",
		ActiveModelFraction:       0.085,
		ActiveModelResetTime:      now.Add(3 * time.Hour).Format(time.RFC3339),
		HasActiveModelQuota:       true,
		GeminiMinFraction:         0.085,
		HasGeminiQuota:            true,
		GeminiFiveHourMinFraction: 0.085,
		HasGeminiFiveHourQuota:    true,
		MinModelFraction:          0.085,
		HasModelQuota:             true,
	}

	// Verify EvaluateAutoSwitchTriggerWithContext triggers BEFORE QuotaStore clamping (pure evaluation accuracy)
	preQ, _ := qs.Get("low5h.near10wk@example.com")
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(liveSum, preQ, true, cfg, false, 1, 0, 0); reason == "" || !strings.Contains(reason, "5h") {
		t.Fatalf("expected 8.5%% live 5h fraction (with Weekly=10.8%%) to trigger 10%% 5h switch immediately, got %q", reason)
	}

	// Verify UpdateFromLiveSummaryWithFallbackTier clamps hydrated FiveHourFraction to 0.085 while preserving WeeklyFraction=0.108
	qs.UpdateFromLiveSummaryWithFallbackTier(liveSum, "PRO")
	afterQ, _ := qs.Get("low5h.near10wk@example.com")
	if math.Abs(afterQ.FiveHourFraction-0.085) > 1e-6 {
		t.Fatalf("expected QuotaStore FiveHourFraction clamped from 0.140 to 0.085, got %v", afterQ.FiveHourFraction)
	}
	if math.Abs(afterQ.WeeklyFraction-0.108) > 1e-6 {
		t.Fatalf("expected QuotaStore WeeklyFraction untouched at 0.108, got %v", afterQ.WeeklyFraction)
	}

	// 2. When WeeklyQuotaThreshold > 0 (explicit decoupled 5h=10% & Weekly=1% sliders), LastMileDrain MUST NOT undercut
	// the user's explicit 10% 5h threshold down to 6% — neither during <45m 5h reset NOR during <6h Weekly reset!
	qLastMile5hDecoupled := switcher.AccountQuota{
		Email:            "decoupled.lastmile5h@example.com",
		Tier:             "PRO",
		ProjectID:        "aicode-consumers",
		WeeklyFraction:   0.65,
		FiveHourFraction: 0.085, // 8.5% <= 10% setup!
		WeeklyReset:      now.Add(96 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    now.Add(20 * time.Minute).Format(time.RFC3339),
	}
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(nil, qLastMile5hDecoupled, true, cfg, false, 1, 0, 0); reason == "" || !strings.Contains(reason, "5h") {
		t.Fatalf("expected decoupled 10%% 5h threshold NOT to be overridden down to 6%% during <45m 5h reset, got %q", reason)
	}

	// Even in legacy unified mode (WeeklyQuotaThreshold == 0, QuotaThreshold = 0.10), a <6h WeeklyReset MUST NOT lower
	// fiveHourThreshold to 6% when FiveHourReset is still 4 hours away!
	cfgUnified10 := switcher.DefaultConfig()
	cfgUnified10.QuotaThreshold = 0.10
	cfgUnified10.WeeklyQuotaThreshold = 0
	cfgUnified10.LastMileDrain = true
	qShortWkLong5h := switcher.AccountQuota{
		Email:            "shortwk.long5h@example.com",
		Tier:             "PRO",
		ProjectID:        "aicode-consumers",
		WeeklyFraction:   0.25,
		FiveHourFraction: 0.085, // 8.5% <= 10% 5h threshold, 5h resets in 4h (NOT in 45m last-mile!)
		WeeklyReset:      now.Add(3 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    now.Add(4 * time.Hour).Format(time.RFC3339),
	}
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(nil, qShortWkLong5h, true, cfgUnified10, false, 1, 0, 0); reason == "" || !strings.Contains(reason, "5h") {
		t.Fatalf("expected <6h WeeklyReset NOT to contaminate 5h threshold when 5h reset is 4h away, got %q", reason)
	}
}
