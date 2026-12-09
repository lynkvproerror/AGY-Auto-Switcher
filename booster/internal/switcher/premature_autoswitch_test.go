package switcher_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestDegradedLoadCodeAssist_BothShapesAndRetry912_NeverFalselyDowngradePaidOrUltraToFree(t *testing.T) {
	now := time.Now().UTC()
	wkRst := now.Add(5 * 24 * time.Hour).Format(time.RFC3339)
	fhRst := now.Add(3 * time.Hour).Format(time.RFC3339)

	var retryCAHits atomic.Int32
	var retryQuotaHits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			switch tok {
			case "tok-ultra-shape-a":
				// Shape A transient glitch: paidTier explicitly reports free-tier / Starter Quota on every call
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
					"paidTier":                map[string]any{"id": "free-tier", "name": "Antigravity Starter Quota"},
				})
			case "tok-ultra-shape-b":
				// Shape B transient glitch: paidTier is null, only currentTier: free-tier
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                nil,
					"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
				})
			case "tok-ultra-retry-912":
				// First call degrades to Shape B FREE; retry at quota.go:912 returns full g1-ultra-tier + 2500 credits!
				hit := retryCAHits.Add(1)
				if hit == 1 {
					_ = json.NewEncoder(w).Encode(map[string]any{
						"cloudaicompanionProject": "aicode-consumers",
						"paidTier":                nil,
						"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
					})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "proj-ultra-healed",
					"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
					"paidTier": map[string]any{
						"id":   "g1-ultra-tier",
						"name": "Google AI Ultra",
						"availableCredits": []map[string]any{
							{"creditType": "GOOGLE_ONE_AI", "creditAmount": "2500", "minimumCreditAmountForUsage": "50"},
						},
					},
				})
			case "tok-genuine-free-drop":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                nil,
					"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
				})
			default:
				http.NotFound(w, r)
			}

		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			switch tok {
			case "tok-ultra-shape-a", "tok-ultra-shape-b":
				// Same poll returns paid buckets (gemini-5h + Claude·GPT + Carbon/Neon) that FREE accounts NEVER possess!
				_ = json.NewEncoder(w).Encode(map[string]any{
					"groups": []map[string]any{
						{
							"displayName": "Gemini Models",
							"description": "Models within this group: Gemini 4 Neon, Gemini 4 Carbon, Gemini 4 Hydrogen",
							"buckets": []map[string]any{
								{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.2423, "resetTime": wkRst, "description": "used"},
								{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 0.8064, "resetTime": fhRst, "description": "used"},
							},
						},
						{
							"displayName": "Claude and GPT models",
							"buckets": []map[string]any{
								{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 1.0},
								{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 1.0},
							},
						},
					},
				})
			case "tok-ultra-retry-912":
				qHit := retryQuotaHits.Add(1)
				if qHit == 1 {
					// Initial burst degradation omits Gemini group (!hasWk && !hasFh), triggering line 905 retry loop
					_ = json.NewEncoder(w).Encode(map[string]any{
						"groups": []map[string]any{
							{
								"displayName": "Claude and GPT models",
								"buckets": []map[string]any{
									{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 0.96, "resetTime": wkRst, "description": "used"},
								},
							},
						},
					})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{
					"groups": []map[string]any{
						{
							"displayName": "Gemini Models",
							"description": "Models within this group: Gemini 4 Neon, Gemini 4 Carbon",
							"buckets": []map[string]any{
								{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.61, "resetTime": wkRst, "description": "used"},
								{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 0.88, "resetTime": fhRst, "description": "used"},
							},
						},
						{
							"displayName": "Claude and GPT models",
							"buckets": []map[string]any{
								{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 0.96, "resetTime": wkRst, "description": "used"},
								{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 0.96, "resetTime": fhRst, "description": "used"},
							},
						},
					},
				})
			case "tok-genuine-free-drop":
				// Genuine Free shape: only gemini-weekly, NO gemini-5h, NO Claude group
				_ = json.NewEncoder(w).Encode(map[string]any{
					"groups": []map[string]any{
						{
							"displayName": "Gemini Models",
							"buckets": []map[string]any{
								{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.45, "resetTime": wkRst, "description": "used"},
							},
						},
					},
				})
			default:
				http.NotFound(w, r)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	seed := func(email, tok, initialTier string) {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        email,
			AccessToken:  tok,
			RefreshToken: "rt-" + tok,
			Expiry:       time.Now().Add(time.Hour),
			ProjectID:    "aicode-consumers",
			Tier:         initialTier,
			Status:       "on",
		}); err != nil {
			t.Fatal(err)
		}
	}
	seed("ultra.shape.a@example.com", "tok-ultra-shape-a", "ULTRA")
	seed("ultra.shape.b@example.com", "tok-ultra-shape-b", "ULTRA")
	seed("new.retry912@example.com", "tok-ultra-retry-912", "")
	seed("genuine.drop@example.com", "tok-genuine-free-drop", "PRO")

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), srv.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:              vStore,
		Config:             switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:             qs,
		WriteCredentials:   func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary { return nil },
	})

	if _, err := eng.RefreshQuotas(context.Background(), ""); err != nil {
		t.Fatalf("RefreshQuotas failed: %v", err)
	}

	// 1. Both Shape A and Shape B transient glitches MUST reject false FREE and preserve ULTRA in RAM and on disk!
	for _, em := range []string{"ultra.shape.a@example.com", "ultra.shape.b@example.com"} {
		q, ok := eng.GetAccountQuota(em)
		if !ok || q.Tier != "ULTRA" {
			t.Fatalf("%s: expected false FREE rejected and Tier=ULTRA preserved, got %+v", em, q)
		}
		cred, err := vStore.GetAccountCredential(em)
		if err != nil || cred.Tier != "ULTRA" {
			t.Fatalf("%s: expected on-disk credential Tier=ULTRA untouched, got %+v (err=%v)", em, cred, err)
		}
	}

	// 2. Retry at line 912 MUST re-parse loadCodeAssist response (Tier=ULTRA, AICreditsAmount=2500) instead of discarding it!
	qRetry, ok := eng.GetAccountQuota("new.retry912@example.com")
	if !ok || qRetry.Tier != "ULTRA" || qRetry.AICreditsAmount != 2500 {
		t.Fatalf("new.retry912@example.com: expected healed Tier=ULTRA and AICreditsAmount=2500 from loadCodeAssist retry, got %+v", qRetry)
	}
	credRetry, _ := vStore.GetAccountCredential("new.retry912@example.com")
	if credRetry.Tier != "ULTRA" {
		t.Fatalf("expected on-disk Tier=ULTRA persisted after verified retry, got %q", credRetry.Tier)
	}

	// 3. Genuine downgrade (no 5h bucket, no Claude bucket) MUST still downgrade to FREE!
	qDrop, ok := eng.GetAccountQuota("genuine.drop@example.com")
	if !ok || qDrop.Tier != "FREE" {
		t.Fatalf("expected genuine.drop@example.com to downgrade to FREE, got %+v", qDrop)
	}

	// 4. UpdateFromLiveSummary heals unverified RAM FREE when live language_server userTier confirms g1-ultra-tier
	qs.Set(switcher.AccountQuota{
		Email:            "active.heal@example.com",
		Tier:             "FREE",
		WeeklyFraction:   0.35,
		FiveHourFraction: 0.85,
	})
	qs.UpdateFromLiveSummary(&idlegate.UserQuotaCreditsSummary{
		Email:            "active.heal@example.com",
		UserTierID:       "g1-ultra-tier",
		UserTierName:     "Google AI Ultra",
		MinModelFraction: 0.35,
		HasModelQuota:    true,
	})
	qHealed, _ := qs.Get("active.heal@example.com")
	if qHealed.Tier != "ULTRA" {
		t.Fatalf("expected UpdateFromLiveSummary with g1-ultra-tier to heal unverified RAM FREE -> ULTRA, got %+v", qHealed)
	}
}

func TestWeeklyThreshold_NeverInflatedBy5hContextOrSubagents_AndUltra5hScaled(t *testing.T) {
	now := time.Now().UTC()
	cfg := switcher.DefaultConfig()
	cfg.QuotaThreshold = 0.10
	cfg.LastMileDrain = true
	cfg.PreferUltra = true

	// 1. Exact production reproduction: ULTRA account with Weekly=24.23%, 5h=80.64%, language_server GetUserStatus min=24.23%,
	// 3 root agents + 4 subagents + 432,161 prompt tokens -> MUST NOT trigger while Weekly > 10%!
	sumUltra := &idlegate.UserQuotaCreditsSummary{
		Email:               "ultra.active@example.com",
		UserTierID:          "g1-ultra-tier",
		UserTierName:        "Google AI Ultra",
		ActiveModelPool:     "gemini",
		ActiveModelFraction: 0.2423,
		HasActiveModelQuota: true,
		GeminiMinFraction:   0.2423,
		HasGeminiQuota:      true,
		ClaudeMinFraction:   1.0,
		HasClaudeQuota:      true,
	}
	qUltra := switcher.AccountQuota{
		Email:                  "ultra.active@example.com",
		Tier:                   "ULTRA",
		ProjectID:              "aicode-consumers",
		WeeklyFraction:         0.2423,
		FiveHourFraction:       0.8064,
		ClaudeWeeklyFraction:   1.0,
		ClaudeFiveHourFraction: 1.0,
		HasClaudeQuota:         true,
		WeeklyReset:            now.Add(96 * time.Hour).Format(time.RFC3339),
		FiveHourReset:          now.Add(3 * time.Hour).Format(time.RFC3339),
	}
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(sumUltra, qUltra, true, cfg, false, 3, 4, 432161); reason != "" {
		t.Fatalf("expected ULTRA at Weekly=24.23%%, 5h=80.64%% (threshold 10%%) NOT to switch under 432k tokens + 4 subagents, got %q", reason)
	}

	// 2. Even when ULTRA 5h bucket is at 22% under 432k tokens + 4 subagents, scaled ULTRA 5h headroom (~14%) MUST NOT prematurely eject at 22%!
	qUltra5h22 := qUltra
	qUltra5h22.FiveHourFraction = 0.22
	sumUltra22 := *sumUltra
	sumUltra22.ActiveModelFraction = 0.22
	sumUltra22.GeminiMinFraction = 0.22
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(&sumUltra22, qUltra5h22, true, cfg, false, 3, 4, 432161); reason != "" {
		t.Fatalf("expected ULTRA at Weekly=24.23%%, 5h=22%% (threshold 10%%) NOT to eject prematurely, got %q", reason)
	}

	// 3. Once ULTRA Weekly genuinely reaches <= 10.0% (e.g. 9.8%), it MUST trigger auto-switch cleanly!
	qUltraLowWk := qUltra
	qUltraLowWk.WeeklyFraction = 0.098
	sumUltraLow := *sumUltra
	sumUltraLow.ActiveModelFraction = 0.098
	sumUltraLow.GeminiMinFraction = 0.098
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(&sumUltraLow, qUltraLowWk, true, cfg, false, 1, 0, 0); reason == "" {
		t.Fatal("expected ULTRA at Weekly=9.8% (<= 10% threshold) to trigger auto-switch")
	}

	// 4. Paid PRO account with Weekly=24.23% and plentiful 5h=80.64% (language_server min=24.23%) MUST ALSO honor 10% Weekly threshold!
	sumPro := &idlegate.UserQuotaCreditsSummary{
		Email:               "pro.active@example.com",
		UserTierID:          "g1-pro-tier",
		ActiveModelPool:     "gemini",
		ActiveModelFraction: 0.2423,
		HasActiveModelQuota: true,
		GeminiMinFraction:   0.2423,
		HasGeminiQuota:      true,
	}
	qPro := switcher.AccountQuota{
		Email:            "pro.active@example.com",
		Tier:             "PRO",
		ProjectID:        "aicode-consumers",
		WeeklyFraction:   0.2423,
		FiveHourFraction: 0.8064,
		WeeklyReset:      now.Add(72 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    now.Add(4 * time.Hour).Format(time.RFC3339),
	}
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(sumPro, qPro, true, cfg, false, 2, 3, 432161); reason != "" {
		t.Fatalf("expected PRO at Weekly=24.23%%, 5h=80.64%% (threshold 10%%) NOT to misattribute 24.23%% Weekly as 5h exhaustion, got %q", reason)
	}

	// 5. Stale post-HotSwap RAM summary from previous exhausted account (different email) MUST NOT trigger switch on fresh target!
	stalePrevSum := &idlegate.UserQuotaCreditsSummary{
		Email:               "old.exhausted@example.com",
		ActiveModelPool:     "gemini",
		ActiveModelFraction: 0.0,
		HasActiveModelQuota: true,
		GeminiMinFraction:   0.0,
		HasGeminiQuota:      true,
	}
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(stalePrevSum, qUltra, true, cfg, false, 1, 0, 0); reason != "" {
		t.Fatalf("expected stale previous-email GetUserStatus summary NOT to false-trigger fresh account, got %q", reason)
	}
}

func TestAntiPingPong_CandidateSelectionAndUltraPromotion_AlignWithWindowThresholds(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})

	for _, acc := range []struct{ email, tier string }{
		{"pro_cur@example.com", "PRO"},
		{"pro_low5h@example.com", "PRO"},
		{"pro_healthy5h@example.com", "PRO"},
		{"ultra_target@example.com", "ULTRA"},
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
	_ = vStore.SetAccountStatus("ultra_target@example.com", "off")

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := cfgStore.Get()
	cfg.QuotaThreshold = 0.10
	cfg.PreferUltra = true
	cfg.SmartBurnRate = true
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{
		Email: "pro_cur@example.com", Tier: "PRO", ProjectID: "p",
		WeeklyFraction: 0.55, FiveHourFraction: 0.08,
		WeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(3 * time.Hour).Format(time.RFC3339),
	})
	// pro_low5h has higher Weekly (92% & expiring sooner => higher static SmartScore!), YET its 5h is 16% (below 20% 400k-context 5h exit threshold!)
	qs.Set(switcher.AccountQuota{
		Email: "pro_low5h@example.com", Tier: "PRO", ProjectID: "p",
		WeeklyFraction: 0.92, FiveHourFraction: 0.16,
		WeeklyReset: now.Add(24 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(3 * time.Hour).Format(time.RFC3339),
	})
	// pro_healthy5h clears both Weekly (10%) and 400k-context 5h (20%) thresholds comfortably!
	qs.Set(switcher.AccountQuota{
		Email: "pro_healthy5h@example.com", Tier: "PRO", ProjectID: "p",
		WeeklyFraction: 0.70, FiveHourFraction: 0.91,
		WeeklyReset: now.Add(96 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339),
	})
	qs.Set(switcher.AccountQuota{
		Email: "ultra_target@example.com", Tier: "ULTRA", ProjectID: "p",
		WeeklyFraction: 0.2423, FiveHourFraction: 0.8064,
		WeeklyReset: now.Add(96 * time.Hour).Format(time.RFC3339), FiveHourReset: now.Add(4 * time.Hour).Format(time.RFC3339),
	})

	activeEmail := "pro_cur@example.com"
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

	// 1. TriggerAutoSwitch under 400k context MUST skip pro_low5h (5h=16% <= 20% exit threshold) and pick pro_healthy5h (5h=91%)!
	res, err := eng.TriggerAutoSwitch(context.Background(), "quota Gemini 8.0% <= 20.0%")
	if err != nil {
		t.Fatalf("TriggerAutoSwitch failed: %v", err)
	}
	if res.ToEmail != "pro_healthy5h@example.com" {
		t.Fatalf("expected anti-ping-pong candidate filter to pick pro_healthy5h@example.com over pro_low5h (5h=16%%), got %q", res.ToEmail)
	}

	// 2. Re-enable ultra_target (Weekly=24.23% >= 18% wk runway, 5h=80.64% >= 28% 5h runway under 400k context & 10% threshold):
	// PromoteToUltraIfPreferred MUST promote to ultra_target AND EvaluateAutoSwitchTriggerWithContext MUST NOT kick it back out!
	_ = vStore.SetAccountStatus("ultra_target@example.com", "on")
	promoted, toUltra, err := eng.PromoteToUltraIfPreferred(context.Background())
	if err != nil || !promoted || toUltra != "ultra_target@example.com" {
		t.Fatalf("expected PromoteToUltraIfPreferred to promote onto ultra_target@example.com (Wk=24.23%%, 5h=80.64%%, thr=10%%), got promoted=%v to=%q err=%v", promoted, toUltra, err)
	}
	qU, _ := eng.GetAccountQuota("ultra_target@example.com")
	if _, reason := switcher.EvaluateAutoSwitchTriggerWithContext(
		&idlegate.UserQuotaCreditsSummary{Email: "ultra_target@example.com", ActiveModelPool: "gemini", GeminiMinFraction: 0.2423, HasGeminiQuota: true},
		qU, true, cfgStore.Get(), false, 2, 3, 400000,
	); reason != "" {
		t.Fatalf("expected zero ping-pong exit trigger after promoting to ultra_target, got %q", reason)
	}
}

func TestEvacuateDowngraded_BlockedByLivePaidUserTier_AndSwitchRollbackOnTimeout(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, acc := range []struct{ email, tier string }{
		{"ultra_live@example.com", "ULTRA"},
		{"pro_backup@example.com", "PRO"},
	} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: acc.email, AccessToken: "tok-" + acc.email, RefreshToken: "rt-" + acc.email,
			Expiry: time.Now().Add(time.Hour), Tier: acc.tier, Status: "on",
		})
	}

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	// Simulate unhealed FREE entry in QuotaStore while live language_server GetUserStatus still confirms g1-ultra-tier!
	qs.Set(switcher.AccountQuota{Email: "ultra_live@example.com", Tier: "FREE", WeeklyFraction: 0.40, FiveHourFraction: 0.85})
	qs.Set(switcher.AccountQuota{Email: "pro_backup@example.com", Tier: "PRO", WeeklyFraction: 0.90, FiveHourFraction: 0.95})

	var lastWrittenEmail string
	active := "ultra_live@example.com"
	liveTierID := "g1-ultra-tier"

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) {
			return []idlegate.ProcessInfo{
				{PID: 100, PPID: 1, ExeName: "language_server.exe"},
				{PID: 201, PPID: 100, ExeName: "pwsh.exe"},
			}, nil
		}),
		idlegate.WithTurnQuerier(func(time.Time) (int, error) { return 1, nil }),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       "Local\\ASTestRollbackGate_" + time.Now().Format("150405000"),
		PollInterval:    15 * time.Millisecond,
		ReleaseDebounce: 25 * time.Millisecond,
		Enabled:         true,
	})
	if err != nil {
		t.Fatal(err)
	}
	gCtx, gCancel := context.WithCancel(context.Background())
	defer gCancel()
	go gate.Run(gCtx)
	time.Sleep(35 * time.Millisecond)

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:           vStore,
		Config:          switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:          qs,
		IdleGate:        gate,
		MaxAutoWaitIdle: 2 * time.Second,
		WriteCredentials: func(c vault.StoredCredential) error {
			lastWrittenEmail = c.Email
			return nil
		},
		ReadStoredEmail: func() string { return lastWrittenEmail },
		HotSwapLS: func(_ context.Context, _ string) (string, bool, error) {
			return "", false, nil // Force fallback to waitAutoIdleIfBusy
		},
		RecycleLS: func(_ context.Context, target string) (string, error) {
			active = target
			return target, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{
				Email:           active,
				UserTierID:      liveTierID,
				ActiveModelPool: "gemini",
			}
		},
	})

	// 1. Live language_server UserTierID="g1-ultra-tier" MUST block EvacuateIfActiveDowngraded!
	evac, _, err := eng.EvacuateIfActiveDowngraded(context.Background(), "ultra_live@example.com")
	if err != nil || evac {
		t.Fatalf("expected live g1-ultra-tier in GetUserStatus to block FREE evacuation, got evac=%v err=%v", evac, err)
	}

	// 2. Seed initial pinnedEmail = ultra_live@example.com, then trigger an auto-switch whose context expires during waitAutoIdleIfBusy:
	// pinnedEmail & WinCred MUST roll back to ultra_live@example.com and Engine.State MUST return to StateIdle!
	lastWrittenEmail = "ultra_live@example.com"
	_ = eng.ReconcilePinnedAccount(context.Background(), "ultra_live@example.com")

	shortCtx, cancelShort := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancelShort()
	_, swErr := eng.TriggerAutoSwitch(shortCtx, "test timeout rollback")
	if swErr == nil {
		t.Fatal("expected TriggerAutoSwitch with 80ms context to fail during waitAutoIdleIfBusy")
	}
	if st := eng.Status().State; st != switcher.StateIdle {
		t.Fatalf("expected Engine.State reset to StateIdle after waitAutoIdleIfBusy timeout, got %q", st)
	}
	if lastWrittenEmail != "ultra_live@example.com" {
		t.Fatalf("expected WinCred rolled back to ultra_live@example.com after aborted switch, got %q", lastWrittenEmail)
	}
	if eng.ReconcilePinnedAccount(context.Background(), "ultra_live@example.com") {
		t.Fatal("expected pinnedEmail rolled back to ultra_live@example.com (no drift heal toward aborted target)")
	}
}

func TestEngineRun_RequiresConsecutiveFreeConfirmation_AndNo8sPollOrContextLookupWhenOnlyChildProcessLocksGate(t *testing.T) {
	now := time.Now().UTC()
	wkRst := now.Add(4 * 24 * time.Hour).Format(time.RFC3339)

	var activeRefreshCalls atomic.Int32
	var forceGenuineFree atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			if tok == "tok-active-test" {
				if forceGenuineFree.Load() {
					_ = json.NewEncoder(w).Encode(map[string]any{
						"cloudaicompanionProject": "aicode-consumers",
						"paidTier":                nil,
						"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
					})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                map[string]any{"id": "g1-ultra-tier", "name": "Google AI Ultra"},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			if tok == "tok-active-test" {
				activeRefreshCalls.Add(1)
				if forceGenuineFree.Load() {
					_ = json.NewEncoder(w).Encode(map[string]any{
						"groups": []map[string]any{
							{
								"displayName": "Gemini Models",
								"buckets": []map[string]any{
									{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.50, "resetTime": wkRst, "description": "used"},
								},
							},
						},
					})
					return
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"description": "Models within this group: Gemini 4 Neon, Gemini 4 Carbon",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.75, "resetTime": wkRst, "description": "used"},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 0.90, "resetTime": wkRst, "description": "used"},
						},
					},
					{
						"displayName": "Claude and GPT models",
						"buckets": []map[string]any{
							{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 1.0},
							{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 1.0},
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
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "active_run@example.com", AccessToken: "tok-active-test", RefreshToken: "rt-act",
		Expiry: now.Add(time.Hour), ProjectID: "aicode-consumers", Tier: "ULTRA", Status: "on",
	})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "backup_pro@example.com", AccessToken: "tok-backup", RefreshToken: "rt-bak",
		Expiry: now.Add(time.Hour), ProjectID: "aicode-consumers", Tier: "PRO", Status: "on",
	})

	// IdleGate has ActiveRanCount=1 (GateLocked=true from idle background pwsh.exe) and ActiveTurnCount=0 (0 running agents!)
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) {
			return []idlegate.ProcessInfo{
				{PID: 100, PPID: 1, ExeName: "language_server.exe"},
				{PID: 205, PPID: 100, ExeName: "pwsh.exe"},
			}, nil
		}),
		idlegate.WithTurnQuerier(func(time.Time) (int, error) { return 0, nil }),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       "Local\\ASTestRunCadence_" + time.Now().Format("150405000"),
		PollInterval:    20 * time.Millisecond,
		ReleaseDebounce: 25 * time.Millisecond,
		Enabled:         true,
	})
	if err != nil {
		t.Fatal(err)
	}
	runCtx, cancelRun := context.WithCancel(context.Background())
	defer cancelRun()
	go gate.Run(runCtx)
	time.Sleep(40 * time.Millisecond)

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := cfgStore.Get()
	cfg.AutoPrimeTimers = false
	cfg.PollIntervalSec = 300
	_, _ = cfgStore.Update(cfg)

	var ctxLookupCalls atomic.Int32
	var swappedTo atomic.Value
	swappedTo.Store("active_run@example.com")

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), srv.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		IdleGate:         gate,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			swappedTo.Store(target)
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{
				Email:           swappedTo.Load().(string),
				ActiveModelPool: "gemini",
			}
		},
		QueryMaxContextTokens: func() int {
			ctxLookupCalls.Add(1)
			return 420000
		},
	})

	go eng.Run(runCtx)
	// Let startup batch refresh + first tick settle (~1.8s)
	time.Sleep(1900 * time.Millisecond)

	// 1. With 0 active agents (even though pwsh.exe holds GateLocked=true!), QueryMaxContextTokens MUST NOT be polled!
	if gotCtxCalls := ctxLookupCalls.Load(); gotCtxCalls != 0 {
		t.Fatalf("expected 0 QueryMaxContextTokens calls when 0 agents are running (despite GateLocked=true), got %d", gotCtxCalls)
	}

	// 2. Inject a single transient unconfirmed FREE snapshot into QuotaStore while backend actually serves ULTRA:
	// Engine.Run MUST trigger a confirmation refresh, heal back to ULTRA, and MUST NOT evacuate!
	qs.Set(switcher.AccountQuota{
		Email:            "active_run@example.com",
		Tier:             "FREE",
		ProjectID:        "aicode-consumers",
		WeeklyFraction:   0.75,
		FiveHourFraction: 0.90,
		LastUpdated:      time.Now().UTC(),
	})
	time.Sleep(2200 * time.Millisecond)
	if cur := swappedTo.Load().(string); cur != "active_run@example.com" {
		t.Fatalf("expected single unconfirmed FREE glitch NOT to evacuate active_run@example.com (healed on confirmation), got switched to %q", cur)
	}
	if qNow, _ := eng.GetAccountQuota("active_run@example.com"); qNow.Tier != "ULTRA" {
		t.Fatalf("expected confirmation poll to heal active_run@example.com back to ULTRA, got %+v", qNow)
	}

	// 3. Now simulate a genuine permanent downgrade (2 consecutive polls return FREE with no paid buckets):
	// Engine.Run MUST confirm across 2 polls and evacuate to backup_pro@example.com!
	forceGenuineFree.Store(true)
	_, _ = eng.RefreshQuotas(runCtx, "active_run@example.com") // Poll #1 -> FREE
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		if swappedTo.Load().(string) == "backup_pro@example.com" {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	if cur := swappedTo.Load().(string); cur != "backup_pro@example.com" {
		t.Fatalf("expected genuine 2-poll confirmed FREE downgrade to evacuate to backup_pro@example.com, still on %q", cur)
	}
}

func TestFilterCandidatesAboveRuntimeExitForModels_PreservesModelCompat_LastMileMegaContext_AndPoolBothFallback(t *testing.T) {
	now := time.Now().UTC()
	cfg := switcher.DefaultConfig()
	cfg.QuotaThreshold = 0.10
	cfg.LastMileDrain = true
	cfg.SmartBurnRate = true

	// 1. Model compatibility preservation: compatible PRO (5h=18% < 20% burst threshold, supports Carbon M427)
	// MUST NEVER be dropped in favor of incompatible PRO_TRIAL (5h=100%, blocks Carbon M427 -> 404 crash)!
	credsCompat := []vault.StoredCredential{
		{Email: "active@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt0"},
		{Email: "compat_pro@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt1"},
		{Email: "jio_trial@example.com", Tier: "PRO_TRIAL", Status: "on", RefreshToken: "rt2"},
	}
	quotasCompat := map[string]switcher.AccountQuota{
		"active@example.com":     {Email: "active@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.05, FiveHourFraction: 0.05},
		"compat_pro@example.com": {Email: "compat_pro@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.80, FiveHourFraction: 0.18, HasClaudeQuota: true},
		"jio_trial@example.com":  {Email: "jio_trial@example.com", Tier: "PRO_TRIAL", ProjectID: "p", WeeklyFraction: 1.0, FiveHourFraction: 1.0},
	}
	reqCarbon := []string{"MODEL_PLACEHOLDER_M427"}
	rankedCompat := switcher.RankCandidatesForPoolAndModels(credsCompat, quotasCompat, nil, "active@example.com", cfg, "gemini", reqCarbon)
	filteredCompat := switcher.FilterCandidatesAboveRuntimeExitForModels(rankedCompat, quotasCompat, cfg, "gemini", reqCarbon, 1, 0, 400000, now)
	if len(filteredCompat) == 0 || filteredCompat[0].Email != "compat_pro@example.com" {
		t.Fatalf("expected compatible compat_pro@example.com preserved at #1 ahead of incompatible PRO_TRIAL, got %+v", filteredCompat)
	}

	// 2. Last-Mile <6h under 400k context + 2 subagents (PRO drainFloor = 19%):
	// 13% Last-Mile PRO candidate MUST NOT bypass filter ahead of healthy 85% PRO (preventing 13% <= 19% Ping-Pong)!
	wkSoon := now.Add(2 * time.Hour).Format(time.RFC3339)
	wkFar := now.Add(96 * time.Hour).Format(time.RFC3339)
	credsLM := []vault.StoredCredential{
		{Email: "act@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt0"},
		{Email: "lm13@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt1"},
		{Email: "healthy85@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt2"},
	}
	quotasLM := map[string]switcher.AccountQuota{
		"act@example.com":       {Email: "act@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.05, FiveHourFraction: 0.05},
		"lm13@example.com":      {Email: "lm13@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.13, FiveHourFraction: 0.13, WeeklyReset: wkSoon},
		"healthy85@example.com": {Email: "healthy85@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.85, FiveHourFraction: 0.85, WeeklyReset: wkFar},
	}
	rankedLM := switcher.RankCandidatesForPool(credsLM, quotasLM, nil, "act@example.com", cfg, "gemini")
	filteredLM := switcher.FilterCandidatesAboveRuntimeExitForModels(rankedLM, quotasLM, cfg, "gemini", nil, 1, 2, 400000, now)
	if len(filteredLM) == 0 || filteredLM[0].Email != "healthy85@example.com" {
		t.Fatalf("expected 13%% Last-Mile candidate skipped when 400k+2sub drainFloor is 19%%, got %+v", filteredLM)
	}

	// 3. PoolModeBoth all-below-burst fallback ordering: Gemini=95%, Claude 5h=11% vs 18% under 400k context (fhThr=20%):
	// fallback MUST pick claude18 (18% Claude 5h) ahead of claude11 (11% Claude 5h, even if claude11 had higher 7d burn score)!
	cfgBoth := cfg
	cfgBoth.QuotaPoolMode = switcher.PoolModeBoth
	credsBoth := []vault.StoredCredential{
		{Email: "act@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt0"},
		{Email: "claude11@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt1"},
		{Email: "claude18@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt2"},
	}
	quotasBoth := map[string]switcher.AccountQuota{
		"act@example.com": {Email: "act@example.com", Tier: "PRO", ProjectID: "p", WeeklyFraction: 0.05, FiveHourFraction: 0.05},
		"claude11@example.com": {
			Email: "claude11@example.com", Tier: "PRO", ProjectID: "p", HasClaudeQuota: true,
			WeeklyFraction: 0.95, FiveHourFraction: 0.95, ClaudeWeeklyFraction: 0.95, ClaudeFiveHourFraction: 0.11,
			WeeklyReset: now.Add(28 * time.Hour).Format(time.RFC3339), ClaudeWeeklyReset: now.Add(28 * time.Hour).Format(time.RFC3339),
		},
		"claude18@example.com": {
			Email: "claude18@example.com", Tier: "PRO", ProjectID: "p", HasClaudeQuota: true,
			WeeklyFraction: 0.70, FiveHourFraction: 0.95, ClaudeWeeklyFraction: 0.70, ClaudeFiveHourFraction: 0.18,
			WeeklyReset: now.Add(140 * time.Hour).Format(time.RFC3339), ClaudeWeeklyReset: now.Add(140 * time.Hour).Format(time.RFC3339),
		},
	}
	rankedBoth := switcher.RankCandidatesForPool(credsBoth, quotasBoth, nil, "act@example.com", cfgBoth, "gemini")
	filteredBoth := switcher.FilterCandidatesAboveRuntimeExitForModels(rankedBoth, quotasBoth, cfgBoth, "gemini", nil, 1, 0, 400000, now)
	if len(filteredBoth) < 2 || filteredBoth[0].Email != "claude18@example.com" {
		t.Fatalf("expected PoolModeBoth fallback to pick claude18@example.com (18%% Claude 5h) over claude11@example.com (11%%), got %+v", filteredBoth)
	}
}

func TestSwitchManual_InvalidatesInFlightFreeConfirmation_AndSelfHealsPollutedStoredFreeWithClaudeBuckets(t *testing.T) {
	now := time.Now().UTC()
	wkRst := now.Add(5 * 24 * time.Hour).Format(time.RFC3339)
	fhRst := now.Add(3 * time.Hour).Format(time.RFC3339)

	confirmEntered := make(chan struct{}, 4)
	releaseConfirm := make(chan struct{})
	var blockConfirm atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			if tok == "tok-free-race" && blockConfirm.Load() {
				select {
				case confirmEntered <- struct{}{}:
				default:
				}
				<-releaseConfirm
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                nil,
				"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
			})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			if tok == "tok-polluted-claude" || tok == "tok-unseeded-claude" {
				desc := ""
				if tok == "tok-polluted-claude" {
					desc = "Models within this group: Gemini 4 Neon, Gemini 4 Carbon, Gemini 4 Hydrogen"
				}
				_ = json.NewEncoder(w).Encode(map[string]any{
					"groups": []map[string]any{
						{
							"displayName": "Gemini Models",
							"description": desc,
							"buckets": []map[string]any{
								{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.68, "resetTime": wkRst, "description": "used"},
								{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 0.92, "resetTime": fhRst, "description": "used"},
							},
						},
						{
							"displayName": "Claude and GPT models",
							"buckets": []map[string]any{
								{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 1.0},
								{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 1.0},
							},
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
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.50, "resetTime": wkRst, "description": "used"},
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
		{"polluted.paid@example.com", "tok-polluted-claude", "FREE"},
		{"unseeded.paid@example.com", "tok-unseeded-claude", ""},
		{"free.race@example.com", "tok-free-race", "FREE"},
		{"pro.standby@example.com", "tok-pro-standby", "PRO"},
	} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: acc.email, AccessToken: acc.tok, RefreshToken: "rt-" + acc.tok,
			Expiry: now.Add(time.Hour), ProjectID: "aicode-consumers", Tier: acc.tier, Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), srv.URL)
	// 1. Account with polluted cred.Tier="FREE" + Carbon/Neon paid buckets AND unseeded cred.Tier="" + Claude·GPT buckets MUST reject false FREE!
	for _, em := range []string{"polluted.paid@example.com", "unseeded.paid@example.com"} {
		credCheck, _ := vStore.GetAccountCredential(em)
		qHealed, err := qs.FetchAccountQuotaNoSave(context.Background(), credCheck, nil)
		if err != nil || qHealed.Tier == "FREE" {
			t.Fatalf("%s: expected false FREE rejected and healed to paid tier (PRO), got %+v err=%v", em, qHealed, err)
		}
	}

	// 2. Concurrent SwitchManual racing against in-flight freeConfirmInFlight goroutine MUST invalidate stale pre-switch confirmation!
	qs.Set(switcher.AccountQuota{Email: "free.race@example.com", Tier: "FREE", ProjectID: "aicode-consumers", WeeklyFraction: 0.50, FiveHourFraction: 0.50})
	qs.Set(switcher.AccountQuota{Email: "pro.standby@example.com", Tier: "PRO", ProjectID: "aicode-consumers", WeeklyFraction: 0.90, FiveHourFraction: 0.90, HasClaudeQuota: true})

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := cfgStore.Get()
	cfg.AutoPrimeTimers = false
	cfg.PollIntervalSec = 300
	_, _ = cfgStore.Update(cfg)

	var activeEmail atomic.Value
	activeEmail.Store("free.race@example.com")
	blockConfirm.Store(true)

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
				Email:           activeEmail.Load().(string),
				ActiveModelPool: "gemini",
			}
		},
	})

	runCtx, cancelRun := context.WithCancel(context.Background())
	defer cancelRun()
	go eng.Run(runCtx)

	select {
	case <-confirmEntered:
	case <-time.After(4 * time.Second):
		t.Fatal("timed out waiting for freeConfirmInFlight poll to enter loadCodeAssist")
	}

	// User manually switches to pro.standby and back to free.race BEFORE the stale pre-switch confirmation poll finishes!
	if _, err := eng.SwitchManual(runCtx, "pro.standby@example.com"); err != nil {
		t.Fatalf("SwitchManual to pro.standby failed: %v", err)
	}
	if _, err := eng.SwitchManual(runCtx, "free.race@example.com"); err != nil {
		t.Fatalf("SwitchManual back to free.race failed: %v", err)
	}

	blockConfirm.Store(false)
	close(releaseConfirm)

	// Across the next 2 ticks (3.2s), neither the stale pre-switch poll nor immediate post-manual evacuation may yank the user off free.race!
	time.Sleep(3200 * time.Millisecond)
	if got := activeEmail.Load().(string); got != "free.race@example.com" {
		t.Fatalf("expected SwitchManual to invalidate stale in-flight FREE confirmation and preserve manual selection during grace window, got yanked to %q", got)
	}
}

