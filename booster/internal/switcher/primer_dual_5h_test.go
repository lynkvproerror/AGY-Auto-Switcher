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
	"testing"
	"time"

	"as-oauth-booster/internal/ccpaproxy"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func writeTestFile(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0o600)
}

type dual5hMockAcc struct {
	tier     string
	gemWk    float64
	gem5h    float64
	gemWkRst string
	gem5hRst string
	clWk     float64
	cl5h     float64
	clWkRst  string
	cl5hRst  string
}

func newDual5hCloudServer(t *testing.T, mu *sync.Mutex, states map[string]*dual5hMockAcc) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		mu.Lock()
		st, ok := states[tok]
		mu.Unlock()
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		case strings.HasSuffix(r.URL.Path, ":generateContent"):
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			model, _ := body["model"].(string)
			mu.Lock()
			tNow := time.Now().UTC()
			if strings.Contains(model, "claude") {
				if st.clWkRst == "" {
					st.clWkRst = tNow.Add(7 * 24 * time.Hour).Format(time.RFC3339)
				}
				if st.cl5hRst == "" {
					st.cl5hRst = tNow.Add(5 * time.Hour).Format(time.RFC3339)
				}
			} else {
				if st.gemWkRst == "" {
					st.gemWkRst = tNow.Add(7 * 24 * time.Hour).Format(time.RFC3339)
				}
				if st.gem5hRst == "" {
					st.gem5hRst = tNow.Add(5 * time.Hour).Format(time.RFC3339)
				}
			}
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"response": map[string]any{}})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			mu.Lock()
			gemWkDesc, gem5hDesc := "", ""
			if st.gemWkRst != "" {
				gemWkDesc = "You have used some of your weekly limit."
			}
			if st.gem5hRst != "" {
				gem5hDesc = "You have used some of your 5-hour limit."
			}
			gem5hOut := st.gem5hRst
			if gem5hOut == "" {
				gem5hOut = time.Now().UTC().Add(5 * time.Hour).Format(time.RFC3339)
			}
			clWkDesc, cl5hDesc := "", ""
			if st.clWkRst != "" {
				clWkDesc = "You have used some of your weekly limit."
			}
			if st.cl5hRst != "" {
				cl5hDesc = "You have used some of your 5-hour limit."
			}
			cl5hOut := st.cl5hRst
			if cl5hOut == "" {
				cl5hOut = time.Now().UTC().Add(5 * time.Hour).Format(time.RFC3339)
			}
			resp := map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": st.gemWk, "resetTime": st.gemWkRst, "description": gemWkDesc},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": st.gem5h, "resetTime": gem5hOut, "description": gem5hDesc},
						},
					},
					{
						"displayName": "Claude and GPT models",
						"buckets": []map[string]any{
							{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": st.clWk, "resetTime": st.clWkRst, "description": clWkDesc},
							{"bucketId": "3p-5h", "window": "5h", "remainingFraction": st.cl5h, "resetTime": cl5hOut, "description": cl5hDesc},
						},
					},
				},
			}
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(resp)
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestPrimeTimers_SplitAndDualStreamPreWarmsClaude5hAndActiveSlots_AndSupportsAll999(t *testing.T) {
	now := time.Now().UTC()
	wkRst := now.Add(48 * time.Hour).Format(time.RFC3339)
	fhRst := now.Add(4 * time.Hour).Format(time.RFC3339)

	var mu sync.Mutex
	states := map[string]*dual5hMockAcc{
		// Active account: Gemini 5h already ticking, Claude Weekly anchored (50%), Claude 5h UNTOUCHED ("")!
		"tok-p1": {tier: "PRO", gemWk: 0.828, gem5h: 0.360, gemWkRst: wkRst, gem5hRst: fhRst, clWk: 0.500, cl5h: 1.0, clWkRst: wkRst, cl5hRst: ""},
		// Standby 1..3: Weekly anchored on both pools, 5h untouched on Claude (and untouched on Gemini for p3/p4)!
		"tok-p2": {tier: "PRO", gemWk: 1.0, gem5h: 1.0, gemWkRst: wkRst, gem5hRst: fhRst, clWk: 0.517, cl5h: 1.0, clWkRst: now.Add(20 * time.Hour).Format(time.RFC3339), cl5hRst: ""},
		"tok-p3": {tier: "PRO", gemWk: 1.0, gem5h: 1.0, gemWkRst: wkRst, gem5hRst: "", clWk: 0.500, cl5h: 1.0, clWkRst: now.Add(22 * time.Hour).Format(time.RFC3339), cl5hRst: ""},
		"tok-p4": {tier: "PRO", gemWk: 1.0, gem5h: 1.0, gemWkRst: wkRst, gem5hRst: "", clWk: 0.548, cl5h: 1.0, clWkRst: now.Add(96 * time.Hour).Format(time.RFC3339), cl5hRst: ""},
	}
	srv := newDual5hCloudServer(t, &mu, states)
	defer srv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, item := range []struct{ email, tok string }{
		{"p1@example.com", "tok-p1"},
		{"p2@example.com", "tok-p2"},
		{"p3@example.com", "tok-p3"},
		{"p4@example.com", "tok-p4"},
	} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: item.email, AccessToken: item.tok, RefreshToken: "rt-" + item.tok,
			Expiry: now.Add(2 * time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := switcher.DefaultConfig()
	cfg.QuotaPoolMode = switcher.PoolModeSplit
	cfg.PreWarm5hCount = 2
	if _, err := cfgStore.Update(cfg); err != nil {
		t.Fatal(err)
	}

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), srv.URL)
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
	p := eng.AttachNewCloudCodeProxy(srv.URL)
	p.SetTarget(ccpaproxy.TargetAccount{Email: "p1@example.com", AccessToken: "tok-p1", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour)})

	ctx := context.Background()
	if _, err := eng.RefreshQuotas(ctx, ""); err != nil {
		t.Fatal(err)
	}

	// 1. In PoolModeSplit with PreWarm5hCount=2:
	//    - Active p1@example.com's untouched Claude 5h clock MUST be anchored!
	//    - Top 2 Claude standby accounts (p2, p3 by earliest reset) MUST also have Claude 5h pre-warmed!
	//    - Tail p4@example.com (rank #3 > PreWarm5hCount=2) stays un-warmed on Claude 5h until PreWarm5hAll=999!
	repSplit, err := eng.PrimeUntouchedTimers(ctx, false)
	if err != nil {
		t.Fatalf("PrimeUntouchedTimers in split mode failed: %v", err)
	}
	if repSplit.PrimedClaude < 3 || repSplit.PreWarmed5h < 3 {
		t.Fatalf("expected split mode to pre-warm active p1 + top-2 standby Claude 5h timers (>=3), got %+v", repSplit)
	}
	for _, em := range []string{"p1@example.com", "p2@example.com", "p3@example.com"} {
		q, _ := qs.Get(em)
		if q.ClaudeFiveHourReset == "" {
			t.Fatalf("expected %s ClaudeFiveHourReset anchored in split mode, got empty: %+v", em, q)
		}
	}
	if q4, _ := qs.Get("p4@example.com"); q4.ClaudeFiveHourReset != "" {
		t.Fatalf("expected tail p4@example.com beyond PreWarm5hCount=2 to stay un-warmed on Claude 5h, got %+v", q4)
	}

	// 2. Setting PreWarm5hCount = switcher.PreWarm5hAll (999) MUST persist 999 (not clamped to 10)
	//    and PrimeTimersWithOptions(Pool: "both", IncludeActive: true) MUST warm all remaining 5h clocks (including p4)!
	cfg.PreWarm5hCount = switcher.PreWarm5hAll
	savedCfg, err := cfgStore.Update(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if savedCfg.PreWarm5hCount != switcher.PreWarm5hAll {
		t.Fatalf("expected PreWarm5hCount=%d to persist without clamping to 10, got %d", switcher.PreWarm5hAll, savedCfg.PreWarm5hCount)
	}

	repAll, err := eng.PrimeTimersWithOptions(ctx, switcher.PrimeOptions{
		Manual:        true,
		Pool:          switcher.PoolModeBoth,
		IncludeActive: true,
	})
	if err != nil {
		t.Fatalf("PrimeTimersWithOptions(PreWarm5hAll) failed: %v", err)
	}
	if repAll.PrimedClaude < 1 || repAll.PrimedGemini < 1 {
		t.Fatalf("expected remaining p4 Gemini & Claude 5h clocks to be warmed under PreWarm5hAll=999, got %+v", repAll)
	}
	for _, em := range []string{"p1@example.com", "p2@example.com", "p3@example.com", "p4@example.com"} {
		q, _ := qs.Get(em)
		if q.FiveHourReset == "" || q.ClaudeFiveHourReset == "" {
			t.Fatalf("expected %s BOTH Gemini & Claude 5h clocks warmed under PreWarm5hAll, got %+v", em, q)
		}
	}
}

func TestPrimeTimers_AutoModeDefaultAllAutomaticallyWarmsBothGeminiAndClaude5h_IncludingLegacyMigration(t *testing.T) {
	now := time.Now().UTC()
	wkRst := now.Add(48 * time.Hour).Format(time.RFC3339)

	// 1. Legacy switcher_config.json with old pre_warm_5h_count=3 and no pre_warm_5h_configured flag
	//    MUST automatically migrate to PreWarm5hAll (999) so 100% of enabled PRO accounts keep 5h timers active!
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "legacy_cfg.json")
	if err := writeTestFile(cfgPath, `{"auto_switch_enabled":true,"quota_threshold":0.15,"quota_pool_mode":"auto","auto_prime_timers":true,"pre_warm_5h_count":3}`); err != nil {
		t.Fatal(err)
	}
	cfgStore := switcher.NewConfigStore(cfgPath)
	if got := cfgStore.Get(); got.PreWarm5hCount != switcher.PreWarm5hAll {
		t.Fatalf("expected legacy pre_warm_5h_count=3 without pre_warm_5h_configured to auto-upgrade to %d, got %d", switcher.PreWarm5hAll, got.PreWarm5hCount)
	}

	// 2. In PoolModeAuto with ActiveModelPool="gemini" and 5 PRO accounts whose 5h clocks expired back to "",
	//    PrimeUntouchedTimers(ctx, false) (the background auto-primer, NO manual button!) MUST automatically
	//    activate BOTH Gemini 5h and Claude 5h across all 5 PRO accounts!
	var mu sync.Mutex
	states := map[string]*dual5hMockAcc{
		"tok-a1": {tier: "PRO", gemWk: 0.85, gem5h: 1.0, gemWkRst: wkRst, gem5hRst: "", clWk: 0.50, cl5h: 1.0, clWkRst: wkRst, cl5hRst: ""},
		"tok-a2": {tier: "PRO", gemWk: 1.00, gem5h: 1.0, gemWkRst: wkRst, gem5hRst: "", clWk: 0.52, cl5h: 1.0, clWkRst: wkRst, cl5hRst: ""},
		"tok-a3": {tier: "PRO", gemWk: 1.00, gem5h: 1.0, gemWkRst: wkRst, gem5hRst: "", clWk: 0.54, cl5h: 1.0, clWkRst: wkRst, cl5hRst: ""},
		"tok-a4": {tier: "PRO", gemWk: 1.00, gem5h: 1.0, gemWkRst: wkRst, gem5hRst: "", clWk: 0.56, cl5h: 1.0, clWkRst: wkRst, cl5hRst: ""},
		"tok-a5": {tier: "PRO", gemWk: 1.00, gem5h: 1.0, gemWkRst: wkRst, gem5hRst: "", clWk: 0.58, cl5h: 1.0, clWkRst: wkRst, cl5hRst: ""},
	}
	srv := newDual5hCloudServer(t, &mu, states)
	defer srv.Close()

	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, item := range []struct{ email, tok string }{
		{"a1@example.com", "tok-a1"},
		{"a2@example.com", "tok-a2"},
		{"a3@example.com", "tok-a3"},
		{"a4@example.com", "tok-a4"},
		{"a5@example.com", "tok-a5"},
	} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: item.email, AccessToken: item.tok, RefreshToken: "rt-" + item.tok,
			Expiry: now.Add(2 * time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), srv.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		PrimeStepDelay:   time.Millisecond,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "a1@example.com", ActiveModelPool: "gemini"}
		},
	})
	ctx := context.Background()
	if _, err := eng.RefreshQuotas(ctx, ""); err != nil {
		t.Fatal(err)
	}

	repAuto, err := eng.PrimeUntouchedTimers(ctx, false)
	if err != nil {
		t.Fatalf("automatic PrimeUntouchedTimers failed: %v", err)
	}
	if repAuto.PrimedGemini != 5 || repAuto.PrimedClaude != 5 || repAuto.PreWarmed5h != 10 {
		t.Fatalf("expected 100%% automatic 5h activation on all 5 PRO accounts across BOTH Gemini & Claude (5+5=10), got %+v", repAuto)
	}
	for _, em := range []string{"a1@example.com", "a2@example.com", "a3@example.com", "a4@example.com", "a5@example.com"} {
		q, _ := qs.Get(em)
		if q.FiveHourReset == "" || q.ClaudeFiveHourReset == "" {
			t.Fatalf("expected %s BOTH Gemini & Claude 5h clocks automatically activated without manual click, got %+v", em, q)
		}
	}
}

func TestPrimeTimers_DisabledRowAndExpiredRollover_AutomaticallyPrimes5hWhileKeepingAccountLockedOutOfRotation(t *testing.T) {
	now := time.Now().UTC()
	wkRst := now.Add(46 * time.Hour).Format(time.RFC3339)
	fhRst := now.Add(4 * time.Hour).Format(time.RFC3339)

	var mu sync.Mutex
	states := map[string]*dual5hMockAcc{
		"tok-on":  {tier: "PRO", gemWk: 0.90, gem5h: 0.85, gemWkRst: wkRst, gem5hRst: fhRst, clWk: 0.60, cl5h: 0.95, clWkRst: wkRst, cl5hRst: fhRst},
		"tok-off": {tier: "PRO", gemWk: 1.00, gem5h: 1.00, gemWkRst: wkRst, gem5hRst: "", clWk: 0.50, cl5h: 1.00, clWkRst: wkRst, cl5hRst: ""},
	}
	srv := newDual5hCloudServer(t, &mu, states)
	defer srv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "active.on@example.com", AccessToken: "tok-on", RefreshToken: "rt-on",
		Expiry: now.Add(2 * time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
	}); err != nil {
		t.Fatal(err)
	}
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "ulsavan.off@example.com", AccessToken: "tok-off", RefreshToken: "rt-off",
		Expiry: now.Add(2 * time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "off",
	}); err != nil {
		t.Fatal(err)
	}
	_ = vStore.SetAccountStatus("ulsavan.off@example.com", "off")

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), srv.URL)
	// Seed ulsavan.off@example.com with an EXPIRED 5h reset (-10s) to verify RefreshExpiredResetBuckets ALSO rolls over "off" accounts!
	qs.Set(switcher.AccountQuota{
		Email: "ulsavan.off@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 1.0, FiveHourFraction: 0.12, WeeklyReset: wkRst, FiveHourReset: now.Add(-10 * time.Second).Format(time.RFC3339),
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.50, ClaudeFiveHourFraction: 1.0, ClaudeWeeklyReset: wkRst, ClaudeFiveHourReset: "",
	})
	qs.Set(switcher.AccountQuota{
		Email: "active.on@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.90, FiveHourFraction: 0.85, WeeklyReset: wkRst, FiveHourReset: fhRst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.60, ClaudeFiveHourFraction: 0.95, ClaudeWeeklyReset: wkRst, ClaudeFiveHourReset: fhRst,
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		PrimeStepDelay:   time.Millisecond,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "active.on@example.com", ActiveModelPool: "gemini"}
		},
	})

	// 1. RefreshExpiredResetBuckets MUST refresh expired reset buckets even on status="off" accounts!
	if n := eng.RefreshExpiredResetBuckets(context.Background()); n != 1 {
		t.Fatalf("expected RefreshExpiredResetBuckets to refresh 1 expired status=off account, got %d", n)
	}

	// 2. PrimeUntouchedTimers(ctx, false) MUST automatically warm BOTH Gemini 5h & Claude 5h on ulsavan.off@example.com!
	rep, err := eng.PrimeUntouchedTimers(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	_ = rep
	qOff, _ := qs.Get("ulsavan.off@example.com")
	if qOff.FiveHourReset == "" || qOff.ClaudeFiveHourReset == "" {
		t.Fatalf("expected status=off ulsavan.off@example.com BOTH Gemini & Claude 5h clocks primed, got %+v", qOff)
	}

	// 3. Status MUST remain "off" and account MUST remain strictly ineligible for chat rotation!
	credOff, _ := vStore.GetAccountCredential("ulsavan.off@example.com")
	if !strings.EqualFold(credOff.Status, "off") {
		t.Fatalf("expected ulsavan.off@example.com to stay status=off, got %q", credOff.Status)
	}
	st := eng.Status()
	for _, a := range st.Accounts {
		if strings.EqualFold(a.Email, "ulsavan.off@example.com") && a.Eligible {
			t.Fatalf("CRITICAL: status=off account became Eligible=true for chat rotation: %+v", a)
		}
	}
}

func TestEnsureRecommendedSplitDefault_UpgradesLegacyAutoAndBothOnceWhilePreservingUserChoice(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "switcher_config.json")
	if err := writeTestFile(cfgPath, `{"auto_switch_enabled":true,"quota_threshold":0.15,"quota_pool_mode":"auto"}`); err != nil {
		t.Fatal(err)
	}

	cs := switcher.NewConfigStore(cfgPath)
	cfg1, upgraded1 := cs.EnsureRecommendedSplitDefault()
	if !upgraded1 || cfg1.QuotaPoolMode != switcher.PoolModeSplit || !cfg1.PoolModeV2Migrated {
		t.Fatalf("expected first EnsureRecommendedSplitDefault to upgrade auto -> split with PoolModeV2Migrated=true, got upgraded=%v cfg=%+v", upgraded1, cfg1)
	}

	// If user subsequently chooses "auto" ("🔗 Gộp chung 1 tài khoản") explicitly, next daemon boot MUST preserve "auto"!
	_, err := cs.Modify(func(cur switcher.Config) switcher.Config {
		cur.QuotaPoolMode = switcher.PoolModeAuto
		return cur
	})
	if err != nil {
		t.Fatal(err)
	}

	csReloaded := switcher.NewConfigStore(cfgPath)
	cfg2, upgraded2 := csReloaded.EnsureRecommendedSplitDefault()
	if upgraded2 || cfg2.QuotaPoolMode != switcher.PoolModeAuto {
		t.Fatalf("expected EnsureRecommendedSplitDefault NOT to overwrite user's explicit auto choice after migration, got upgraded=%v cfg=%+v", upgraded2, cfg2)
	}
}



