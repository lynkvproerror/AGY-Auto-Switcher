package switcher_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestDeferredProxy_EffectiveActiveSummary_NeverContaminates5hWithWeeklyOrTriggers13sPingPong(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})

	for _, em := range []string{
		"tannhan1994@example.com",
		"yocreatorhub@example.com",
		"lynkv.operationchannels@example.com",
	} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "tok-" + em,
			RefreshToken: "rt-" + em,
			Expiry:       now.Add(time.Hour),
			Tier:         "PRO",
			ProjectID:    "aicode-consumers",
			Status:       "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := cfgStore.Get()
	cfg.AutoSwitchEnabled = true
	cfg.QuotaThreshold = 0.20       // Giờ (5h) <= 20%
	cfg.WeeklyQuotaThreshold = 0.01 // Tuần <= 1%
	cfg.AutoPrimeTimers = false
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	// Old in-RAM LS account has 5h exhausted (16% <= 20%) and a <6h 5h reset timestamp!
	qs.Set(switcher.AccountQuota{
		Email:            "tannhan1994@example.com",
		Tier:             "PRO",
		ProjectID:        "aicode-consumers",
		WeeklyFraction:   0.142,
		FiveHourFraction: 0.164,
		WeeklyReset:      now.Add(6 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    now.Add(2 * time.Hour).Format(time.RFC3339),
	})
	// Both standby PRO accounts have Weekly ~24% (> 1%) and 5h ~64%-75% (>> 20%)!
	qs.Set(switcher.AccountQuota{
		Email:            "yocreatorhub@example.com",
		Tier:             "PRO",
		ProjectID:        "aicode-consumers",
		WeeklyFraction:   0.245,
		FiveHourFraction: 0.748,
		WeeklyReset:      now.Add(8 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    now.Add(3 * time.Hour).Format(time.RFC3339),
	})
	qs.Set(switcher.AccountQuota{
		Email:            "lynkv.operationchannels@example.com",
		Tier:             "PRO",
		ProjectID:        "aicode-consumers",
		WeeklyFraction:   0.244,
		FiveHourFraction: 0.644,
		WeeklyReset:      now.Add(8 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    now.Add(3 * time.Hour).Format(time.RFC3339),
	})

	upSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer upSrv.Close()

	var rebindSeq []string
	var seqMu sync.Mutex

	// Simulate busy multi-agent chat (2 agents, 2 subagents, 434k prompt tokens) so WinCred commit is deferred!
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			return 2, 2, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASStrictThr_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		IdleGate:         gate,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			return target, true, nil
		},
		BindCloudCodeURL: func(_ context.Context, _ string) ([]uint32, error) {
			return []uint32{35388}, nil
		},
		ForceBindCloudCodeURL: func(_ context.Context, _ string) ([]uint32, error) {
			seqMu.Lock()
			rebindSeq = append(rebindSeq, "force_rebind")
			seqMu.Unlock()
			return []uint32{35388}, nil
		},
		RefreshHubModels: func(_ context.Context) {
			seqMu.Lock()
			rebindSeq = append(rebindSeq, "refresh_models")
			seqMu.Unlock()
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			// language_server.exe RAM STILL holds tannhan1994 with a <6h ActiveModelResetTime ("5h")!
			return &idlegate.UserQuotaCreditsSummary{
				Email:                    "tannhan1994@example.com",
				UserTierID:               "g1-pro-tier",
				UserTierName:             "Google AI Pro",
				ActiveModelID:            "MODEL_PLACEHOLDER_M532",
				ActiveModelLabel:         "Gemini Neon (High)",
				ActiveModelPool:          "gemini",
				ActiveModelFraction:      0.164,
				ActiveModelResetTime:     now.Add(2 * time.Hour).Format(time.RFC3339),
				HasActiveModelQuota:      true,
				GeminiMinFraction:        0.142,
				HasGeminiQuota:           true,
				GeminiWeeklyMinFraction:  0.142,
				HasGeminiWeeklyQuota:     true,
				GeminiFiveHourMinFraction: 0.164,
				HasGeminiFiveHourQuota:   true,
			}
		},
		QueryMaxContextTokens: func() int { return 434130 },
	})
	_ = eng.AttachNewCloudCodeProxy(upSrv.URL)
	eng.SetProxyEndpointURL("http://127.0.0.1:18990/cloudcode-pa")

	// Execute first switch off exhausted tannhan1994 -> yocreatorhub (deferred proxy switch!)
	res1, err := eng.TriggerAutoSwitch(context.Background(), "quota Gemini (5h) 16.4% <= 20.0%")
	if err != nil {
		t.Fatalf("initial TriggerAutoSwitch failed: %v", err)
	}
	if res1.ToEmail != "yocreatorhub@example.com" && res1.ToEmail != "lynkv.operationchannels@example.com" {
		t.Fatalf("unexpected initial switch target %q", res1.ToEmail)
	}
	firstTarget := res1.ToEmail

	// Wait for async RefreshHubModels goroutine to complete and verify ForceRebindCloudCodeProxy ran AFTER RefreshHubModels!
	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) {
		seqMu.Lock()
		n := len(rebindSeq)
		last := ""
		if n > 0 {
			last = rebindSeq[n-1]
		}
		seqMu.Unlock()
		if n >= 3 && last == "force_rebind" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	seqMu.Lock()
	gotSeq := append([]string(nil), rebindSeq...)
	seqMu.Unlock()
	hasRefreshThenRebind := false
	for i := 0; i+1 < len(gotSeq); i++ {
		if gotSeq[i] == "refresh_models" && gotSeq[i+1] == "force_rebind" {
			hasRefreshThenRebind = true
			break
		}
	}
	if !hasRefreshThenRebind {
		t.Fatalf("expected ForceRebindCloudCodeProxy immediately AFTER RefreshHubModels to prevent endpoint drift, got sequence=%v", gotSeq)
	}

	// Run Engine.Run watch loop across switchCooldown (>14s simulated or direct ticks):
	// Wait: Engine.Run has 12s switchCooldown, so run Engine.Run for 14.5s OR verify both Status/effective summary AND Engine.Run!
	// Let's run Engine.Run for 14.2s? No, keep test fast (<3.5s) by starting Engine.Run directly when proxyActiveEmail is already active!
	runCtx, cancel := context.WithCancel(context.Background())
	// Seed fresh engine with persisted proxy breadcrumb? Even better: wait 0s on a second engine or check after cooldown?
	// Wait: switchCooldown in Engine.Run is local variable `lastAutoAttempt` inside `Run(ctx)`!
	// Calling `eng.TriggerAutoSwitch` BEFORE `go eng.Run(runCtx)` leaves `lastAutoAttempt` inside `Run` ZERO!
	// So `Engine.Run`'s VERY FIRST tick (at 1.5s) immediately evaluates `EvaluateAutoSwitchTriggerWithContext` with ZERO cooldown!
	var extraSwitches atomic.Int32
	go eng.Run(runCtx)
	time.Sleep(2300 * time.Millisecond)
	cancel()

	st := eng.Status()
	if st.ActiveEmail != firstTarget {
		extraSwitches.Add(1)
		t.Fatalf("13s PING-PONG BUG: Engine.Run immediately switched away from %s (Wk=24.5%%>1%%, 5h=74.8%%>20%%) to %s! events=%+v",
			firstTarget, st.ActiveEmail, st.Events)
	}
	if len(st.Events) != 1 {
		t.Fatalf("expected strictly 1 switch event (zero false follow-up switches), got %d events: %+v", len(st.Events), st.Events)
	}
}

func TestStrictThreshold_Decoupled5hAndWeeklyHonoredWithoutHiddenContextOrConcurrencyInflation(t *testing.T) {
	now := time.Now().UTC()
	cfg := switcher.DefaultConfig()
	cfg.QuotaThreshold = 0.20       // Giờ (5h) <= 20%
	cfg.WeeklyQuotaThreshold = 0.01 // Tuần <= 1%
	cfg.LastMileDrain = false

	// Account has 5h = 24% (> 20%!) and Weekly = 6.6% (> 1%!).
	// Under 2 agents + 2 subagents + 434k prompt tokens, old code inflated 5h threshold to 35.5% and falsely switched at 24%!
	q := switcher.AccountQuota{
		Email:            "levanlinh@example.com",
		Tier:             "PRO",
		ProjectID:        "aicode-consumers",
		WeeklyFraction:   0.066,
		FiveHourFraction: 0.240,
		WeeklyReset:      now.Add(6 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    now.Add(2 * time.Hour).Format(time.RFC3339),
	}
	wkThr, fhThr := switcher.ComputePoolWindowThresholds("PRO", q, true, "gemini", cfg, 2, 2, 434130, now)
	if wkThr < 0.0099 || wkThr > 0.0101 {
		t.Fatalf("expected strict Weekly threshold = 1.0%% (0.01), got %.4f", wkThr)
	}
	if fhThr < 0.1999 || fhThr > 0.2001 {
		t.Fatalf("expected strict decoupled 5h threshold = 20.0%% (0.20) without +15.5%% inflation, got %.4f", fhThr)
	}

	sum := &idlegate.UserQuotaCreditsSummary{
		Email:                     "levanlinh@example.com",
		ActiveModelPool:           "gemini",
		ActiveModelFraction:       0.066,
		ActiveModelResetTime:      q.WeeklyReset,
		HasActiveModelQuota:       true,
		GeminiWeeklyMinFraction:   0.066,
		HasGeminiWeeklyQuota:      true,
		GeminiFiveHourMinFraction: 0.240,
		HasGeminiFiveHourQuota:    true,
	}
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(sum, q, true, cfg, false, 2, 2, 434130); reason != "" {
		t.Fatalf("expected 5h=24%% (>20%%) and Weekly=6.6%% (>1%%) NOT to switch even under 2ag+2sub+434k tokens, got %q", reason)
	}

	// Once 5h genuinely reaches <= 20.0% (e.g. 19.8%), it MUST trigger immediately!
	qBelow5h := q
	qBelow5h.FiveHourFraction = 0.198
	sumBelow5h := *sum
	sumBelow5h.GeminiFiveHourMinFraction = 0.198
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(&sumBelow5h, qBelow5h, true, cfg, false, 2, 2, 434130); reason == "" || !strings.Contains(reason, "5h") {
		t.Fatalf("expected 5h=19.8%% <= 20.0%% to trigger on 5h, got %q", reason)
	}

	// Once Weekly genuinely reaches <= 1.0% (e.g. 0.9%), it MUST trigger immediately on Tuần!
	qBelowWk := q
	qBelowWk.WeeklyFraction = 0.009
	sumBelowWk := *sum
	sumBelowWk.GeminiWeeklyMinFraction = 0.009
	sumBelowWk.ActiveModelFraction = 0.009
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(&sumBelowWk, qBelowWk, true, cfg, false, 2, 2, 434130); reason == "" || !strings.Contains(reason, "Tuần") {
		t.Fatalf("expected Weekly=0.9%% <= 1.0%% to trigger on Tuần, got %q", reason)
	}
}

func TestProxyFailover_ZerosNearExhaustedWeeklyBucketAndSetsSuppressAICreditsOnZeroCreditTarget(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, acc := range []struct{ email, tier string }{
		{"ultra.last1pct@example.com", "ULTRA"},
		{"pro.backup@example.com", "PRO"},
	} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: acc.email, AccessToken: "tok-" + acc.email, RefreshToken: "rt-" + acc.email,
			Expiry: now.Add(time.Hour), Tier: acc.tier, ProjectID: "aicode-consumers", Status: "on",
		})
	}
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	c := cfgStore.Get()
	c.QuotaThreshold = 0.20
	c.WeeklyQuotaThreshold = 0.01
	c.PreferUltra = true
	_, _ = cfgStore.Update(c)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	// Ultra account had Weekly=1.6% (>1%) and 5h=96%, 0 AI credits, then a 400k-token turn hit HTTP 429 INSUFFICIENT_G1_CREDITS_BALANCE!
	qs.Set(switcher.AccountQuota{
		Email: "ultra.last1pct@example.com", Tier: "ULTRA", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.016, FiveHourFraction: 0.96, AICreditsAmount: 0, AICreditsMinUse: 50,
		WeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339),
	})
	qs.Set(switcher.AccountQuota{
		Email: "pro.backup@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.85, FiveHourFraction: 0.90, AICreditsAmount: 0, AICreditsMinUse: 50,
		WeeklyReset: now.Add(72 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339),
	})

	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer tok-ultra.last1pct@example.com" {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":429,"status":"RESOURCE_EXHAUSTED"}}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer up.Close()

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:                 vStore,
		Config:                cfgStore,
		Quotas:                qs,
		WriteCredentials:      func(vault.StoredCredential) error { return nil },
		BindCloudCodeURL:      func(context.Context, string) ([]uint32, error) { return []uint32{111}, nil },
		ForceBindCloudCodeURL: func(context.Context, string) ([]uint32, error) { return []uint32{111}, nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "ultra.last1pct@example.com", ActiveModelPool: "gemini"}
		},
	})
	px := eng.AttachNewCloudCodeProxy(up.URL)
	eng.SetProxyEndpointURL("http://127.0.0.1:18990/cloudcode-pa")
	pxSrv := httptest.NewServer(px)
	defer pxSrv.Close()

	resp, err := http.Post(pxSrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json",
		strings.NewReader(`{"project":"p","model":"gemini-4-neon-high","enabledCreditTypes":["GOOGLE_ONE_AI"],"request":{}}`))
	if err != nil {
		t.Fatalf("proxy post failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK failover from exhausted Ultra to Pro backup, got %d", resp.StatusCode)
	}

	curTgt, okTgt := px.CurrentTarget()
	if !okTgt || curTgt.Email != "pro.backup@example.com" || !curTgt.SuppressAICredits {
		t.Fatalf("expected proxy target switched to pro.backup@example.com with SuppressAICredits=true, got %+v", curTgt)
	}
	qFailed, _ := qs.Get("ultra.last1pct@example.com")
	if qFailed.WeeklyFraction != 0 {
		t.Fatalf("expected near-exhausted Ultra WeeklyFraction (1.6%%) zeroed to 0 on 429 so PromoteToUltra never bounces back onto it, got %.4f", qFailed.WeeklyFraction)
	}
}

func TestPreferUltra_AutoFallsBackToProWhenAllUltraExhaustedEvenIfAllowProUnchecked_AndDisabled5hBucketParsed(t *testing.T) {
	now := time.Now().UTC()
	// 1. Verify quota.go parses disabled:true on gemini-5h when gemini-weekly hits 0.0 (live kiemay.kma@gmail.com shape)
	qSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                map[string]any{"id": "g1-ultra-tier", "name": "Google AI Ultra"},
			})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{
								"bucketId":    "gemini-weekly",
								"window":      "weekly",
								"description": "You have hit your weekly limit",
								"isExhausted": true,
								"resetTime":   now.Add(72 * time.Hour).Format(time.RFC3339),
							},
							{
								"bucketId":          "gemini-5h",
								"window":            "5h",
								"remainingFraction": 0.898867,
								"disabled":          true,
								"resetTime":         now.Add(3 * time.Hour).Format(time.RFC3339),
							},
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer qSrv.Close()

	qs := switcher.NewQuotaStore(filepath.Join(t.TempDir(), "qlog"), qSrv.URL)
	gotQ, err := qs.FetchAccountQuota(context.Background(), vault.StoredCredential{
		Email: "kiemay.kma@gmail.com", AccessToken: "tok-ult", RefreshToken: "rt-ult",
		Expiry: now.Add(time.Hour), Tier: "ULTRA", ProjectID: "aicode-consumers", Status: "on",
	}, nil)
	if err != nil {
		t.Fatalf("FetchAccountQuota failed: %v", err)
	}
	if gotQ.WeeklyFraction != 0 || gotQ.FiveHourFraction != 0 {
		t.Fatalf("expected disabled:true gemini-5h bucket on 0%% weekly Ultra account to evaluate as exhausted (0, 0), got Wk=%.4f 5h=%.4f",
			gotQ.WeeklyFraction, gotQ.FiveHourFraction)
	}

	// 2. Verify PreferUltra=true + AllowUltra=true + AllowPro=false automatically steps down to PRO when all ULTRA accounts are below threshold!
	creds := []vault.StoredCredential{
		{Email: "ultra1@example.com", Tier: "ULTRA", Status: "on", RefreshToken: "r1"},
		{Email: "ultra2@example.com", Tier: "ULTRA", Status: "on", RefreshToken: "r2"},
		{Email: "pro1@example.com", Tier: "PRO", Status: "on", RefreshToken: "r3"},
		{Email: "free1@example.com", Tier: "FREE", Status: "on", RefreshToken: "r4"},
	}
	cfg := switcher.DefaultConfig()
	cfg.QuotaThreshold = 0.20
	cfg.WeeklyQuotaThreshold = 0.01
	cfg.PreferUltra = true
	cfg.AllowUltra = true
	cfg.AllowPro = false   // User unchecked PRO thinking PreferUltra alone handles Ultra->Pro!
	cfg.AllowTrial = false // Trial & Free remain strictly off
	cfg.AllowFree = false
	cfg.TiersConfigured = true

	// Case A: Ultra2 still has quota (Wk=24%, 5h=80%) -> ONLY Ultra2 is ranked; PRO is not needed yet
	quotasUltraHealthy := map[string]switcher.AccountQuota{
		"ultra1@example.com": {Email: "ultra1@example.com", Tier: "ULTRA", WeeklyFraction: 0.0, FiveHourFraction: 0.0},
		"ultra2@example.com": {Email: "ultra2@example.com", Tier: "ULTRA", WeeklyFraction: 0.24, FiveHourFraction: 0.80, WeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339)},
		"pro1@example.com":   {Email: "pro1@example.com", Tier: "PRO", WeeklyFraction: 0.90, FiveHourFraction: 0.95, WeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339)},
		"free1@example.com":  {Email: "free1@example.com", Tier: "FREE", WeeklyFraction: 1.0, FiveHourFraction: 1.0},
	}
	rankedWhileUltraAlive := switcher.RankCandidatesForPool(creds, quotasUltraHealthy, nil, "ultra1@example.com", cfg, "gemini")
	if len(rankedWhileUltraAlive) == 0 || rankedWhileUltraAlive[0].Email != "ultra2@example.com" {
		t.Fatalf("expected ultra2@example.com #1 while healthy Ultra remains, got %+v", rankedWhileUltraAlive)
	}

	// Case B: ALL Ultra accounts are exhausted (<= 1% Weekly) -> PreferUltra MUST automatically unlock PRO fallback (pro1@example.com), NEVER FREE!
	quotasAllUltraExhausted := map[string]switcher.AccountQuota{
		"ultra1@example.com": {Email: "ultra1@example.com", Tier: "ULTRA", WeeklyFraction: 0.0, FiveHourFraction: 0.0},
		"ultra2@example.com": {Email: "ultra2@example.com", Tier: "ULTRA", WeeklyFraction: 0.008, FiveHourFraction: 0.73},
		"pro1@example.com":   {Email: "pro1@example.com", Tier: "PRO", WeeklyFraction: 0.90, FiveHourFraction: 0.95, WeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339)},
		"free1@example.com":  {Email: "free1@example.com", Tier: "FREE", WeeklyFraction: 1.0, FiveHourFraction: 1.0},
	}
	rankedFallbackToPro := switcher.RankCandidatesForPool(creds, quotasAllUltraExhausted, nil, "ultra2@example.com", cfg, "gemini")
	if len(rankedFallbackToPro) != 1 || rankedFallbackToPro[0].Email != "pro1@example.com" {
		t.Fatalf("expected PreferUltra to auto-fallback to [pro1@example.com] (and exclude FREE) when all Ultra accounts are exhausted, got %+v", rankedFallbackToPro)
	}
}

