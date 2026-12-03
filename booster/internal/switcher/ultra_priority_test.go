package switcher_test

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestPreferUltra_DefaultAndLegacyConfig(t *testing.T) {
	def := switcher.DefaultConfig()
	if !def.PreferUltra {
		t.Fatalf("expected DefaultConfig().PreferUltra=true, got false")
	}

	cfgPath := filepath.Join(t.TempDir(), "switcher_config.json")
	if err := os.WriteFile(cfgPath, []byte(`{"auto_switch_enabled":true,"quota_threshold":0.20,"smart_burn_rate":true}`), 0o600); err != nil {
		t.Fatalf("write legacy config: %v", err)
	}
	cs := switcher.NewConfigStore(cfgPath)
	if !cs.Get().PreferUltra {
		t.Fatalf("expected legacy config missing prefer_ultra to inherit PreferUltra=true")
	}

	next := cs.Get()
	next.PreferUltra = false
	updated, err := cs.Update(next)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.PreferUltra {
		t.Fatalf("expected updated.PreferUltra=false, got true")
	}
	if switcher.NewConfigStore(cfgPath).Get().PreferUltra {
		t.Fatalf("expected reloaded PreferUltra=false, got true")
	}
}

func TestPreferUltra_RankingToggleBetweenStrictUltraAndEqualBurnRate(t *testing.T) {
	now := time.Now().UTC()
	creds := []vault.StoredCredential{
		{Email: "active@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt-act"},
		{Email: "ultra@example.com", Tier: "ULTRA", Status: "on", RefreshToken: "rt-ult"},
		{Email: "pro_expiring@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt-pro"},
		{Email: "trial@example.com", Tier: "PRO_TRIAL", Status: "on", RefreshToken: "rt-tri"},
		{Email: "free@example.com", Tier: "FREE", Status: "on", RefreshToken: "rt-free"},
	}
	quotas := map[string]switcher.AccountQuota{
		"active@example.com": {
			Email: "active@example.com", Tier: "PRO", WeeklyFraction: 0.15, FiveHourFraction: 0.15,
		},
		"ultra@example.com": {
			Email: "ultra@example.com", Tier: "ULTRA", WeeklyFraction: 0.92, FiveHourFraction: 1.0,
			WeeklyReset: now.Add(6 * 24 * time.Hour).Format(time.RFC3339),
		},
		"pro_expiring@example.com": {
			Email: "pro_expiring@example.com", Tier: "PRO", WeeklyFraction: 0.72, FiveHourFraction: 1.0,
			WeeklyReset: now.Add(30 * time.Hour).Format(time.RFC3339), // ~52%/day urgent burn pressure!
		},
		"trial@example.com": {
			Email: "trial@example.com", Tier: "PRO_TRIAL", WeeklyFraction: 0.95, FiveHourFraction: 1.0,
			WeeklyReset: now.Add(12 * time.Hour).Format(time.RFC3339),
		},
		"free@example.com": {
			Email: "free@example.com", Tier: "FREE", WeeklyFraction: 1.0, FiveHourFraction: 1.0,
		},
	}

	// 1. PreferUltra = true -> ULTRA strictly ranks #1 ahead of expiring PRO
	rankedUltraFirst := switcher.RankCandidates(creds, quotas, nil, "active@example.com", switcher.Config{
		QuotaThreshold: 0.20,
		SmartBurnRate:  true,
		LastMileDrain:  true,
		PreferUltra:    true,
	})
	if len(rankedUltraFirst) < 3 {
		t.Fatalf("expected >= 3 eligible candidates, got %d", len(rankedUltraFirst))
	}
	if rankedUltraFirst[0].Email != "ultra@example.com" || rankedUltraFirst[1].Email != "pro_expiring@example.com" {
		t.Fatalf("PreferUltra=true expected ultra first then pro_expiring, got [%s, %s]", rankedUltraFirst[0].Email, rankedUltraFirst[1].Email)
	}

	// 2. PreferUltra = false -> ULTRA and PRO share full-paid tier rank, so higher burn-rate pro_expiring ranks #1,
	// while PRO_TRIAL still stays below both ULTRA and PRO!
	rankedEqual := switcher.RankCandidates(creds, quotas, nil, "active@example.com", switcher.Config{
		QuotaThreshold: 0.20,
		SmartBurnRate:  true,
		LastMileDrain:  true,
		PreferUltra:    false,
	})
	if len(rankedEqual) < 3 {
		t.Fatalf("expected >= 3 eligible candidates, got %d", len(rankedEqual))
	}
	if rankedEqual[0].Email != "pro_expiring@example.com" || rankedEqual[1].Email != "ultra@example.com" || rankedEqual[2].Email != "trial@example.com" {
		t.Fatalf("PreferUltra=false expected [pro_expiring, ultra, trial], got [%s, %s, %s]",
			rankedEqual[0].Email, rankedEqual[1].Email, rankedEqual[2].Email)
	}
}

func TestPreferUltra_ProactivePromotionAndAntiPingPong(t *testing.T) {
	var mu sync.Mutex
	activeEmail := "pro_active@example.com"
	maxCtxTokens := 0

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, acc := range []struct{ email, tier string }{
		{"pro_active@example.com", "PRO"},
		{"ultra_main@example.com", "ULTRA"},
	} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: acc.email, AccessToken: "tok-" + acc.email, RefreshToken: "rt-" + acc.email,
			Expiry: time.Now().Add(time.Hour), Tier: acc.tier, Status: "on",
		})
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{Email: "pro_active@example.com", Tier: "PRO", WeeklyFraction: 0.86, FiveHourFraction: 0.65})
	qs.Set(switcher.AccountQuota{Email: "ultra_main@example.com", Tier: "ULTRA", WeeklyFraction: 0.34, FiveHourFraction: 0.34})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			activeEmail = target
			mu.Unlock()
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			em := activeEmail
			mu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{Email: em, ActiveModelPool: "gemini"}
		},
		QueryMaxContextTokens: func() int {
			mu.Lock()
			defer mu.Unlock()
			return maxCtxTokens
		},
	})

	// 1. Anti-ping-pong guard: with 350k context tokens (reqThr = 20% + 10% = 30%, minUltraRunway = 38%),
	// ultra_main at 34% MUST NOT preempt pro_active!
	mu.Lock()
	maxCtxTokens = 350000
	mu.Unlock()
	switched, _, err := eng.PromoteToUltraIfPreferred(context.Background())
	if err != nil || switched {
		t.Fatalf("expected anti-ping-pong hysteresis to block promotion at 34%% under 350k context, got switched=%v err=%v", switched, err)
	}

	// 2. Normal context (reqThr = 20%, minUltraRunway = 28%): PreferUltra=false does NOT preempt healthy PRO
	mu.Lock()
	maxCtxTokens = 20000
	mu.Unlock()
	cfgOff := cfgStore.Get()
	cfgOff.PreferUltra = false
	_, _ = cfgStore.Update(cfgOff)
	switched, _, err = eng.PromoteToUltraIfPreferred(context.Background())
	if err != nil || switched {
		t.Fatalf("expected PreferUltra=false not to preempt healthy PRO, got switched=%v err=%v", switched, err)
	}

	// 3. PreferUltra=true with normal context -> proactively promotes PRO session onto ULTRA!
	cfgOn := cfgStore.Get()
	cfgOn.PreferUltra = true
	_, _ = cfgStore.Update(cfgOn)
	switched, toEmail, err := eng.PromoteToUltraIfPreferred(context.Background())
	if err != nil || !switched || toEmail != "ultra_main@example.com" {
		t.Fatalf("expected PreferUltra=true to promote onto ultra_main@example.com, got switched=%v to=%q err=%v", switched, toEmail, err)
	}
}
