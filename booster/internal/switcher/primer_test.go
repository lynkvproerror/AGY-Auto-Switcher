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

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestConfigAutoPrimeDefaults(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "switcher_config.json")

	// Legacy config file lacking auto_prime_timers and pre_warm_5h_count should inherit defaults (true, 3)
	legacyJSON := `{"auto_switch_enabled":true,"quota_threshold":0.20,"smart_burn_rate":true}`
	if err := os.WriteFile(cfgPath, []byte(legacyJSON), 0o600); err != nil {
		t.Fatalf("write legacy config: %v", err)
	}

	cs := switcher.NewConfigStore(cfgPath)
	got := cs.Get()
	if !got.AutoPrimeTimers {
		t.Fatalf("expected AutoPrimeTimers=true by default for legacy config, got false")
	}
	if got.PreWarm5hCount != 3 {
		t.Fatalf("expected PreWarm5hCount=3 by default, got %d", got.PreWarm5hCount)
	}

	updated, err := cs.Update(switcher.Config{
		AutoSwitchEnabled: true,
		QuotaThreshold:    0.20,
		SmartBurnRate:     true,
		AutoPrimeTimers:   false,
		PreWarm5hCount:    2,
		PollIntervalSec:   180,
	})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.AutoPrimeTimers || updated.PreWarm5hCount != 2 {
		t.Fatalf("unexpected updated config: %+v", updated)
	}

	reloaded := switcher.NewConfigStore(cfgPath).Get()
	if reloaded.AutoPrimeTimers || reloaded.PreWarm5hCount != 2 {
		t.Fatalf("reloaded config mismatch: %+v", reloaded)
	}
}

func TestHydratePreservesPrimedResetTimestamps(t *testing.T) {
	logDir := t.TempDir()
	qs1 := switcher.NewQuotaStore(logDir, "http://127.0.0.1:1")

	now := time.Now().UTC()
	gemWkRst := now.Add(6*24*time.Hour + 23*time.Hour + 59*time.Minute).Format(time.RFC3339)
	gem5hRst := now.Add(4*time.Hour + 59*time.Minute).Format(time.RFC3339)
	clWkRst := now.Add(6*24*time.Hour + 23*time.Hour + 58*time.Minute).Format(time.RFC3339)
	expired5h := now.Add(-10 * time.Minute).Format(time.RFC3339)

	qs1.Set(switcher.AccountQuota{
		Email:                  "primed@example.com",
		Tier:                   "PRO",
		WeeklyFraction:         0.999996,
		FiveHourFraction:       0.999998,
		ClaudeWeeklyFraction:   0.999994,
		ClaudeFiveHourFraction: 1.0,
		HasClaudeQuota:         true,
		WeeklyReset:            gemWkRst,
		FiveHourReset:          gem5hRst,
		ClaudeWeeklyReset:      clWkRst,
		ClaudeFiveHourReset:    expired5h,
		LastUpdated:            now,
	})
	if err := qs1.SaveToDisk(); err != nil {
		t.Fatalf("SaveToDisk: %v", err)
	}

	qs2 := switcher.NewQuotaStore(logDir, "http://127.0.0.1:1")
	if n := qs2.HydrateFromDisk(); n != 1 {
		t.Fatalf("expected 1 hydrated account, got %d", n)
	}
	got, ok := qs2.Get("primed@example.com")
	if !ok {
		t.Fatalf("missing hydrated account")
	}
	if got.WeeklyReset != gemWkRst {
		t.Fatalf("WeeklyReset wiped on hydrate: got %q, want %q", got.WeeklyReset, gemWkRst)
	}
	if got.FiveHourReset != gem5hRst {
		t.Fatalf("FiveHourReset wiped on hydrate: got %q, want %q", got.FiveHourReset, gem5hRst)
	}
	if got.ClaudeWeeklyReset != clWkRst {
		t.Fatalf("ClaudeWeeklyReset wiped on hydrate: got %q, want %q", got.ClaudeWeeklyReset, clWkRst)
	}
	if got.ClaudeFiveHourReset != "" {
		t.Fatalf("expected expired ClaudeFiveHourReset to clear on hydrate, got %q", got.ClaudeFiveHourReset)
	}
}

type mockCloudAccountState struct {
	tier     string
	gemWk    float64
	gem5h    float64
	gemWkRst string
	gem5hRst string
	gemUsed  bool
	clWk     float64
	cl5h     float64
	clWkRst  string
	cl5hRst  string
	clUsed   bool
	credits  int
}

func TestPrimeUntouchedTimers_WeeklyAndStandby5hAndTierProtection(t *testing.T) {
	now := time.Now().UTC()
	anchoredWk := now.Add(5 * 24 * time.Hour).Format(time.RFC3339)
	anchored5h := now.Add(3 * time.Hour).Format(time.RFC3339)

	var mu sync.Mutex
	states := map[string]*mockCloudAccountState{
		"tok-active": {
			tier: "PRO", gemWk: 0.85, gem5h: 0.82, gemWkRst: anchoredWk, gem5hRst: anchored5h, gemUsed: true,
			clWk: 1.0, cl5h: 1.0,
		},
		"tok-fresh-pro": {
			tier: "PRO", gemWk: 1.0, gem5h: 1.0, clWk: 1.0, cl5h: 1.0,
		},
		"tok-standby1": {
			tier: "PRO", gemWk: 0.80, gem5h: 1.0, gemWkRst: now.Add(36 * time.Hour).Format(time.RFC3339), gemUsed: true,
			clWk: 0.90, cl5h: 1.0, clWkRst: anchoredWk, clUsed: true,
		},
		"tok-standby2": {
			tier: "PRO", gemWk: 0.80, gem5h: 1.0, gemWkRst: now.Add(96 * time.Hour).Format(time.RFC3339), gemUsed: true,
			clWk: 0.90, cl5h: 1.0, clWkRst: anchoredWk, clUsed: true,
		},
		"tok-low-wk": {
			tier: "PRO", gemWk: 0.15, gem5h: 1.0, gemWkRst: anchoredWk, gemUsed: true,
			clWk: 0.90, cl5h: 0.90, clWkRst: anchoredWk, cl5hRst: anchored5h, clUsed: true,
		},
		"tok-free": {
			tier: "FREE", gemWk: 1.0, gem5h: 1.0, clWk: 1.0, cl5h: 1.0,
		},
		"tok-disabled": {
			tier: "PRO", gemWk: 1.0, gem5h: 1.0, clWk: 1.0, cl5h: 1.0,
		},
		"tok-depleted": {
			tier: "PRO", gemWk: 0.0, gem5h: 0.0, gemWkRst: anchoredWk, gem5hRst: anchored5h, gemUsed: true,
			clWk: 0.0, cl5h: 0.0, clWkRst: anchoredWk, cl5hRst: anchored5h, clUsed: true,
			credits: 500,
		},
	}

	type genCall struct {
		token string
		model string
	}
	var genCalls []genCall

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
				"cloudaicompanionProject": "proj-test",
				"paidTier": map[string]any{
					"id":   st.tier,
					"name": st.tier,
					"availableCredits": []map[string]any{
						{"creditType": "GOOGLE_ONE_AI", "creditAmount": st.credits, "minimumCreditAmountForUsage": 50},
					},
				},
			})
		case strings.HasSuffix(r.URL.Path, ":fetchAvailableModels"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"defaultAgentModelId": "gemini-4-neon-low",
				"models": map[string]any{
					"gemini-4-neon-low":     map[string]any{"displayName": "Gemini 4 Neon (Low)"},
					"claude-sonnet-5-5-low": map[string]any{"displayName": "Claude Sonnet 5.5 (Low)"},
				},
			})
		case strings.HasSuffix(r.URL.Path, ":generateContent"):
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if _, hasCredits := body["enabledCreditTypes"]; hasCredits {
				t.Errorf("generateContent MUST NOT enable overage credit consumption, got %+v", body)
			}
			reqObj, _ := body["request"].(map[string]any)
			genCfg, _ := reqObj["generationConfig"].(map[string]any)
			if maxTok, _ := genCfg["maxOutputTokens"].(float64); int(maxTok) != 1 {
				t.Errorf("expected maxOutputTokens=1, got %v", genCfg["maxOutputTokens"])
			}
			model, _ := body["model"].(string)
			// Simulate cohort 404 on gemini-4-hydrogen-low to verify clean fallback to gemini-4-neon-low
			if model == "gemini-4-hydrogen-low" {
				http.Error(w, `{"error":{"code":404,"message":"model not found"}}`, http.StatusNotFound)
				return
			}
			mu.Lock()
			genCalls = append(genCalls, genCall{token: tok, model: model})
			tNow := time.Now().UTC()
			if strings.Contains(model, "gemini") {
				if st.gemWkRst == "" {
					st.gemWkRst = tNow.Add(7 * 24 * time.Hour).Format(time.RFC3339)
					st.gemWk = 0.999998
				}
				if st.gem5hRst == "" {
					st.gem5hRst = tNow.Add(5 * time.Hour).Format(time.RFC3339)
					st.gem5h = 0.999998
				}
				st.gemUsed = true
			} else if strings.Contains(model, "claude") {
				if st.clWkRst == "" {
					st.clWkRst = tNow.Add(7 * 24 * time.Hour).Format(time.RFC3339)
					st.clWk = 0.999994
				}
				if st.cl5hRst == "" {
					st.cl5hRst = tNow.Add(5 * time.Hour).Format(time.RFC3339)
					st.cl5h = 0.999989
				}
				st.clUsed = true
			}
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"response": map[string]any{
					"candidates": []map[string]any{{"finishReason": "MAX_TOKENS"}},
				},
			})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			mu.Lock()
			gemWkDesc, gem5hDesc := "", ""
			if st.gemWkRst != "" {
				gemWkDesc = "You have used some of your weekly limit."
			}
			if st.gem5hRst != "" {
				gem5hDesc = "You have used some of your 5-hour limit."
			}
			gem5hResetOut := st.gem5hRst
			if gem5hResetOut == "" {
				// Simulate CloudCode rolling synthetic placeholder on untouched 5h bucket
				gem5hResetOut = time.Now().UTC().Add(5 * time.Hour).Format(time.RFC3339)
			}
			clWkDesc, cl5hDesc := "", ""
			if st.clWkRst != "" {
				clWkDesc = "You have used some of your weekly limit."
			}
			if st.cl5hRst != "" {
				cl5hDesc = "You have used some of your 5-hour limit."
			}
			resp := map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": st.gemWk, "resetTime": st.gemWkRst, "description": gemWkDesc},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": st.gem5h, "resetTime": gem5hResetOut, "description": gem5hDesc},
						},
					},
					{
						"displayName": "Claude and GPT models",
						"buckets": []map[string]any{
							{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": st.clWk, "resetTime": st.clWkRst, "description": clWkDesc},
							{"bucketId": "3p-5h", "window": "5h", "remainingFraction": st.cl5h, "resetTime": st.cl5hRst, "description": cl5hDesc},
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
	defer srv.Close()

	storeDir := filepath.Join(t.TempDir(), "store")
	vStore := vault.NewMultiStore([]string{storeDir})

	saveAcc := func(email, tok, tier, status string) {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        email,
			AccessToken:  tok,
			RefreshToken: "rt-" + tok,
			Expiry:       time.Now().Add(1 * time.Hour),
			Tier:         tier,
			Status:       status,
		}); err != nil {
			t.Fatalf("save %s: %v", email, err)
		}
	}
	saveAcc("active@example.com", "tok-active", "PRO", "on")
	saveAcc("fresh_pro@example.com", "tok-fresh-pro", "PRO", "on")
	saveAcc("standby1@example.com", "tok-standby1", "PRO", "on")
	saveAcc("standby2@example.com", "tok-standby2", "PRO", "on")
	saveAcc("low_wk@example.com", "tok-low-wk", "PRO", "on")
	saveAcc("free@example.com", "tok-free", "FREE", "on")
	saveAcc("disabled@example.com", "tok-disabled", "PRO", "off")
	saveAcc("depleted@example.com", "tok-depleted", "PRO", "on")
	_ = vStore.SetAccountStatus("disabled@example.com", "off")

	cfgStore := switcher.NewConfigStore(filepath.Join(t.TempDir(), "cfg.json"))
	_, _ = cfgStore.Update(switcher.Config{
		AutoSwitchEnabled: true,
		QuotaThreshold:    0.20,
		SmartBurnRate:     true,
		AutoPrimeTimers:   true,
		PreWarm5hCount:    1, // Only pre-warm top 1 standby 5h candidate!
		PollIntervalSec:   180,
	})
	qs := switcher.NewQuotaStore(t.TempDir(), srv.URL)

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:          vStore,
		Config:         cfgStore,
		Quotas:         qs,
		PrimeStepDelay: 1 * time.Millisecond,
		Refresher: func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			tok := strings.TrimPrefix(rt, "rt-")
			return oauthflow.AuthorizedAccount{AccessToken: tok, RefreshToken: rt, Expiry: time.Now().Add(1 * time.Hour)}, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{
				Email:           "active@example.com",
				ActiveModelPool: "gemini",
			}
		},
		WriteCredentials: func(cred vault.StoredCredential) error { return nil },
	})

	ctx := context.Background()
	if _, err := eng.RefreshQuotas(ctx, ""); err != nil {
		t.Fatalf("RefreshQuotas: %v", err)
	}

	rep, err := eng.PrimeUntouchedTimers(ctx, true)
	if err != nil {
		t.Fatalf("PrimeUntouchedTimers failed: %v", err)
	}

	// Expected primes:
	// 1. active@example.com -> Claude Weekly (1)
	// 2. fresh_pro@example.com -> Gemini Weekly (1) + Claude Weekly (1)
	// 3. standby1@example.com -> top-1 standby Gemini 5h pre-warm (1)
	// Total PrimedGemini = 2 (fresh_pro weekly + standby1 5h), PrimedClaude = 2 (active + fresh_pro), PreWarmed5h = 1
	if rep.PrimedGemini != 2 || rep.PrimedClaude != 2 || rep.PreWarmed5h != 1 {
		t.Fatalf("unexpected PrimeReport: %+v (calls=%+v)", rep, genCalls)
	}

	mu.Lock()
	defer mu.Unlock()
	for _, c := range genCalls {
		if c.token == "tok-free" || c.token == "tok-disabled" || c.token == "tok-depleted" || c.token == "tok-low-wk" || c.token == "tok-standby2" {
			t.Fatalf("forbidden/unintended prime call fired on %+v", c)
		}
	}

	// Verify QuotaStore now holds anchored reset timestamps for fresh_pro and standby1!
	qFresh, _ := qs.Get("fresh_pro@example.com")
	if qFresh.WeeklyReset == "" || qFresh.FiveHourReset == "" || qFresh.ClaudeWeeklyReset == "" || qFresh.ClaudeFiveHourReset == "" {
		t.Fatalf("expected all 4 reset clocks anchored on fresh_pro@example.com, got %+v", qFresh)
	}
	qStandby1, _ := qs.Get("standby1@example.com")
	if qStandby1.FiveHourReset == "" {
		t.Fatalf("expected standby1@example.com 5h clock pre-warmed, got %+v", qStandby1)
	}
	qStandby2, _ := qs.Get("standby2@example.com")
	if qStandby2.FiveHourReset != "" {
		t.Fatalf("expected standby2@example.com (beyond PreWarm5hCount=1) to stay un-warmed, got %+v", qStandby2)
	}
}

func TestPrimeAfterExpiredWeeklyRollover(t *testing.T) {
	var mu sync.Mutex
	rolledOver := true
	gemWkRst := ""
	gem5hRst := ""
	primeCount := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "proj-rollover",
				"paidTier":                map[string]any{"id": "PRO", "name": "PRO"},
			})
		case strings.HasSuffix(r.URL.Path, ":generateContent"):
			mu.Lock()
			primeCount++
			tNow := time.Now().UTC()
			gemWkRst = tNow.Add(7 * 24 * time.Hour).Format(time.RFC3339)
			gem5hRst = tNow.Add(5 * time.Hour).Format(time.RFC3339)
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"response": map[string]any{}})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			mu.Lock()
			wkDesc, fhDesc := "", ""
			if gemWkRst != "" {
				wkDesc = "You have used some of your weekly limit."
				fhDesc = "You have used some of your 5-hour limit."
			}
			_ = rolledOver
			resp := map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 1.0, "resetTime": gemWkRst, "description": wkDesc},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 1.0, "resetTime": gem5hRst, "description": fhDesc},
						},
					},
					{
						"displayName": "Claude and GPT models",
						"buckets": []map[string]any{
							{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 0.85, "resetTime": time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339), "description": "used"},
							{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 0.85, "resetTime": time.Now().UTC().Add(3 * time.Hour).Format(time.RFC3339), "description": "used"},
						},
					},
				},
			}
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(resp)
		}
	}))
	defer srv.Close()

	storeDir := filepath.Join(t.TempDir(), "store")
	vStore := vault.NewMultiStore([]string{storeDir})
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "rollover@example.com",
		AccessToken:  "tok-roll",
		RefreshToken: "rt-roll",
		Expiry:       time.Now().Add(1 * time.Hour),
		Tier:         "PRO",
		Status:       "on",
	}); err != nil {
		t.Fatalf("SaveAuthenticatedAccount: %v", err)
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(t.TempDir(), "cfg.json"))
	qs := switcher.NewQuotaStore(t.TempDir(), srv.URL)
	// Seed expired weekly bucket (-5s ago)
	qs.Set(switcher.AccountQuota{
		Email:                "rollover@example.com",
		Tier:                 "PRO",
		WeeklyFraction:       0.12,
		FiveHourFraction:     0.12,
		WeeklyReset:          time.Now().UTC().Add(-5 * time.Second).Format(time.RFC3339),
		ClaudeWeeklyFraction: 0.85,
		ClaudeWeeklyReset:    time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339),
		HasClaudeQuota:       true,
		LastUpdated:          time.Now().UTC().Add(-10 * time.Minute),
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		PrimeStepDelay:   1 * time.Millisecond,
		WriteCredentials: func(cred vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return nil
		},
	})

	n := eng.RefreshExpiredResetBuckets(context.Background())
	if n != 1 {
		t.Fatalf("expected 1 expired bucket refreshed, got %d", n)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if q, ok := qs.Get("rollover@example.com"); ok && q.WeeklyReset != "" && q.WeeklyFraction >= 0.999 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	qAfter, _ := qs.Get("rollover@example.com")
	if qAfter.WeeklyReset == "" {
		t.Fatalf("expected rollover@example.com new weekly cycle auto-primed, got %+v (primeCount=%d)", qAfter, primeCount)
	}
}

func TestTriggerAutoPrimeAsync_CoalescesAndPrimesOnSwitch(t *testing.T) {
	var mu sync.Mutex
	primedTokens := map[string]bool{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "proj-auto",
				"paidTier":                map[string]any{"id": "PRO", "name": "PRO"},
			})
		case strings.HasSuffix(r.URL.Path, ":generateContent"):
			mu.Lock()
			primedTokens[tok] = true
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"response": map[string]any{}})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			mu.Lock()
			isPrimed := primedTokens[tok]
			mu.Unlock()
			now := time.Now().UTC()
			wkRst := now.Add(6 * 24 * time.Hour).Format(time.RFC3339)
			fhRst := ""
			fhFrac := 1.0
			fhDesc := ""
			if isPrimed || tok == "tok-cur" || tok == "tok-next" {
				fhRst = now.Add(4 * time.Hour).Format(time.RFC3339)
				fhFrac = 0.999998
				fhDesc = "You have used some of your 5-hour limit."
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.90, "resetTime": wkRst, "description": "You have used some of your weekly limit."},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": fhFrac, "resetTime": fhRst, "description": fhDesc},
						},
					},
				},
			})
		}
	}))
	defer srv.Close()

	storeDir := filepath.Join(t.TempDir(), "store")
	vStore := vault.NewMultiStore([]string{storeDir})
	for _, item := range []struct{ email, tok string }{
		{"cur@example.com", "tok-cur"},
		{"next@example.com", "tok-next"},
		{"promoted@example.com", "tok-promoted"},
	} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: item.email, AccessToken: item.tok, RefreshToken: "rt-" + item.tok,
			Expiry: time.Now().Add(time.Hour), Tier: "PRO", Status: "on",
		})
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(t.TempDir(), "cfg.json"))
	_, _ = cfgStore.Update(switcher.Config{
		AutoSwitchEnabled: true, QuotaThreshold: 0.20, SmartBurnRate: true,
		AutoPrimeTimers: true, PreWarm5hCount: 1, PollIntervalSec: 180,
	})
	qs := switcher.NewQuotaStore(t.TempDir(), srv.URL)
	now := time.Now().UTC()
	qs.Set(switcher.AccountQuota{Email: "cur@example.com", Tier: "PRO", WeeklyFraction: 0.15, FiveHourFraction: 0.15, WeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(2 * time.Hour).Format(time.RFC3339)})
	qs.Set(switcher.AccountQuota{Email: "next@example.com", Tier: "PRO", WeeklyFraction: 0.90, FiveHourFraction: 0.90, WeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339)})
	// promoted@example.com has WeeklyReset anchored, 5h untouched; once we switch from cur -> next, promoted becomes #1 standby!
	qs.Set(switcher.AccountQuota{Email: "promoted@example.com", Tier: "PRO", WeeklyFraction: 0.88, FiveHourFraction: 1.0, WeeklyReset: now.Add(72 * time.Hour).Format(time.RFC3339)})

	activeEmail := "cur@example.com"
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		PrimeStepDelay:   1 * time.Millisecond,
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
	})

	// Switching to next@example.com promotes promoted@example.com into Top-1 standby -> should auto-prime its 5h clock!
	if _, err := eng.SwitchManual(context.Background(), "next@example.com"); err != nil {
		t.Fatalf("SwitchManual failed: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if q, ok := qs.Get("promoted@example.com"); ok && q.FiveHourReset != "" {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	qProm, _ := qs.Get("promoted@example.com")
	t.Fatalf("expected promoted@example.com 5h clock to auto-prime after switch without manual button, got %+v", qProm)
}
