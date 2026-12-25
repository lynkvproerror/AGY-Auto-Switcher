package switcher_test

import (
	"context"
	"encoding/json"
	"io"
	"math"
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

// TestSplitDeadlock_ClaudeFallbackDrainAndDynamicThirdPartyModels verifies AC-1:
// 1. When the active split Claude slot is at 0% Claude and the ONLY remaining PRO backup accounts have Claude in the
//    below-threshold drain zone (e.g. 9% <= 15% threshold), Claude generation steps MUST hop onto the 9% drain-zone
//    backup (NEVER getting stranded on the 0% account to die with HTTP 429)!
// 2. Third-party models beyond the static 23-entry table — including claude-haiku-4-5, o3-mini, o4-mini-high, and
//    dynamically learned MODEL_PLACEHOLDER_M999 ("Claude 5.6 Opus Preview") — MUST all route through the dedicated
//    Claude·GPT split slot instead of misrouting to the 0%-Gemini primary slot!
func TestSplitDeadlock_ClaudeFallbackDrainAndDynamicThirdPartyModels(t *testing.T) {
	now := time.Now().UTC()
	var mu sync.Mutex
	var seenAuthByModel = map[string]string{}

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if strings.Contains(r.URL.Path, ":streamGenerateContent") {
			modelID := ccpaproxy.ExtractEnvelopeModelID(raw, false)
			auth := r.Header.Get("Authorization")
			mu.Lock()
			seenAuthByModel[modelID] = auth
			mu.Unlock()
			if strings.Contains(auth, "tok-primary-0cld") {
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":{"code":429,"message":"Individual quota reached"}}`))
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("data: {\"candidates\":[{}]}\n\n"))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer upstream.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, a := range []struct{ email, tok string }{
		{"primary.0cld@example.com", "tok-primary-0cld"},
		{"drain.9pct.cld@example.com", "tok-drain-9cld"},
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
	cfg.AllowPro = true
	cfg.QuotaThreshold = 0.15 // 15% 5h threshold
	cfg.WeeklyQuotaThreshold = 0.01
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), upstream.URL)
	rst := now.Add(3 * time.Hour).Format(time.RFC3339)
	rstWk := now.Add(48 * time.Hour).Format(time.RFC3339)
	// Primary account: 0% Gemini AND 0% Claude!
	qs.Set(switcher.AccountQuota{
		Email: "primary.0cld@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.70, FiveHourFraction: 0.0, WeeklyReset: rstWk, FiveHourReset: rst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.50, ClaudeFiveHourFraction: 0.0, ClaudeWeeklyReset: rstWk, ClaudeFiveHourReset: rst,
		LastUpdated: now,
	})
	// Only remaining Claude backup: 9.0% Claude 5h (below 15% threshold, but strictly > 0%!) and 80% Gemini!
	qs.Set(switcher.AccountQuota{
		Email: "drain.9pct.cld@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.80, FiveHourFraction: 0.80, WeeklyReset: rstWk, FiveHourReset: rst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.45, ClaudeFiveHourFraction: 0.09, ClaudeWeeklyReset: rstWk, ClaudeFiveHourReset: rst,
		LastUpdated: now,
	})

	// Register dynamically learned model metadata (simulating live GetUserStatus discovery of a new placeholder M999)
	switcher.RegisterDynamicModelMetadata("claude-opus-5-6-preview", "MODEL_PLACEHOLDER_M999", "Claude 5.6 Opus Preview")

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "primary.0cld@example.com", ActiveModelPool: "claude"}
		},
	})
	p := eng.AttachNewCloudCodeProxy(upstream.URL)
	srv := httptest.NewServer(p)
	defer srv.Close()
	p.SetTarget(ccpaproxy.TargetAccount{
		Email: "primary.0cld@example.com", AccessToken: "tok-primary-0cld", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour),
	})

	for _, mod := range []string{"claude-haiku-4-5", "o3-mini", "o4-mini-high", "MODEL_PLACEHOLDER_M999"} {
		resp, err := http.Post(srv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json",
			strings.NewReader(`{"project":"aicode-consumers","model":"`+mod+`","request":{"contents":[]}}`))
		if err != nil {
			t.Fatalf("POST model=%s failed: %v", mod, err)
		}
		_, _ = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK via 9%% drain-zone Claude fallback for model=%s, got HTTP %d", mod, resp.StatusCode)
		}
		mu.Lock()
		gotAuth := seenAuthByModel[mod]
		mu.Unlock()
		if !strings.Contains(gotAuth, "tok-drain-9cld") {
			t.Fatalf("expected model=%s routed to split Claude fallback drain.9pct.cld@example.com, got auth=%q", mod, gotAuth)
		}
	}

	// Verify EffectiveUISyncQuotaSnapshot advertises the 9% drain-zone Claude backup even when PoolClaude is cleared or mode is Auto!
	p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
	snapSplit := eng.EffectiveUISyncQuotaSnapshot("primary.0cld@example.com")
	if !snapSplit.QuotaFresh || math.Abs(snapSplit.ClaudeMinFraction-0.09) > 1e-4 {
		t.Fatalf("expected EffectiveUISyncQuotaSnapshot in Split mode to advertise 9%% drain-zone Claude backup (0.09), got %+v", snapSplit)
	}
	cfgAuto := cfgStore.Get()
	cfgAuto.QuotaPoolMode = switcher.PoolModeAuto
	_, _ = cfgStore.Update(cfgAuto)
	snapAuto := eng.EffectiveUISyncQuotaSnapshot("primary.0cld@example.com")
	if !snapAuto.QuotaFresh || math.Abs(snapAuto.ClaudeMinFraction-0.09) > 1e-4 || math.Abs(snapAuto.GeminiMinFraction-0.80) > 1e-4 {
		t.Fatalf("expected EffectiveUISyncQuotaSnapshot in Auto mode to advertise positive backup quotas for 0%% pools, got %+v", snapAuto)
	}
}

// TestSplitDeadlock_PrimaryZeroGeminiAutoUnlocksWhenIdleAndGeminiSelected verifies AC-1:
// When Split mode has no recent Gemini proxy traffic (>10m pause or after running Claude), yet the IDE active model
// pool is "gemini", the session is IDLE, the primary account is at 0% Gemini 5h, AND a positive-quota Gemini backup
// exists, SplitPrimaryZeroLockoutTriggerAllowed MUST allow WatchLoop to evacuate the 0%-Gemini primary onto the
// healthy Gemini backup (while anchoring the old primary's healthy Claude quota into PoolClaude)!
func TestSplitDeadlock_PrimaryZeroGeminiAutoUnlocksWhenIdleAndGeminiSelected(t *testing.T) {
	now := time.Now().UTC()
	rst := now.Add(2 * time.Hour).Format(time.RFC3339)
	zeroGemQ := switcher.AccountQuota{
		Email: "zero.gem@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.75, FiveHourFraction: 0.0, WeeklyReset: rst, FiveHourReset: rst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.60, ClaudeFiveHourFraction: 0.90, ClaudeWeeklyReset: rst,
	}
	nonZeroLowGemQ := switcher.AccountQuota{
		Email: "low.gem@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.75, FiveHourFraction: 0.08, WeeklyReset: rst, FiveHourReset: rst,
	}

	// 1. Verified 0% Gemini + idle + IDE active pool == "gemini" + backup exists -> MUST allow auto-switch to unlock IDE!
	if !switcher.SplitPrimaryZeroLockoutTriggerAllowed(switcher.PoolModeSplit, false, false, false, "gemini", zeroGemQ, true, true) {
		t.Fatal("expected SplitPrimaryZeroLockoutTriggerAllowed=true when primary Gemini=0%, idle, activePool=gemini, and backup exists")
	}
	// 2. Non-zero low Gemini (8% > 0%) with gemRecent=false -> MUST still respect manual selection (return false)!
	if switcher.SplitPrimaryZeroLockoutTriggerAllowed(switcher.PoolModeSplit, false, false, false, "gemini", nonZeroLowGemQ, true, true) {
		t.Fatal("expected SplitPrimaryZeroLockoutTriggerAllowed=false when primary Gemini is 8% (> 0%) and gemRecent=false")
	}
	// 3. When NO positive Gemini backup exists (all accounts 0% Gemini, e.g. user running Claude only) -> MUST return false!
	if switcher.SplitPrimaryZeroLockoutTriggerAllowed(switcher.PoolModeSplit, false, false, false, "gemini", zeroGemQ, true, false) {
		t.Fatal("expected SplitPrimaryZeroLockoutTriggerAllowed=false when no positive Gemini backup exists")
	}
	// 4. While busy running a Claude turn (gateBusy=true, gemRecent=false) -> MUST NOT yank primary mid-turn!
	if switcher.SplitPrimaryZeroLockoutTriggerAllowed(switcher.PoolModeSplit, false, false, true, "gemini", zeroGemQ, true, true) {
		t.Fatal("expected SplitPrimaryZeroLockoutTriggerAllowed=false while gateBusy=true with gemRecent=false")
	}
}

// TestQuotaAccuracy_NoFalse5hClampNearWeeklyReset_NoCrossCopy_ExpiredHydrate_NoPhantomTotals verifies AC-2:
// 1. Final <5h15m before Weekly Reset: PRO account has Weekly=6% (resets in 3h) and 5h=95% (resets in 4h30m).
//    UpdateFromLiveSummary with GetUserStatus reporting 6% at the Weekly reset timestamp MUST clamp Weekly (<=6%)
//    and MUST NEVER falsely drag FiveHourFraction down from 95% to 6%!
// 2. Partial retrieveUserQuotaSummary response omitting gemini-5h (or 3p-5h) on an already-hydrated PRO account MUST
//    preserve prev.FiveHourFraction (e.g. 4.0%) instead of copying WeeklyFraction (76.0%) into FiveHourFraction!
// 3. HydrateFromDisk when FiveHourReset has ALREADY elapsed while PC/daemon was off MUST restore FiveHourFraction to 1.0
//    instead of stranding it at 0% with an empty reset timer!
// 4. Unhydrated accounts (no QuotaStore entry yet) MUST NOT inject fake 50%/100% into ComputePoolTotals!
func TestQuotaAccuracy_NoFalse5hClampNearWeeklyReset_NoCrossCopy_ExpiredHydrate_NoPhantomTotals(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()

	// --- Subtest 1: <5h15m before Weekly Reset must NOT clamp 5h bucket! ---
	wkResetSoon := now.Add(3 * time.Hour).UTC().Format(time.RFC3339)              // Weekly resets in 3h (< 5h15m!)
	fhResetLater := now.Add(4*time.Hour + 30*time.Minute).UTC().Format(time.RFC3339) // 5h resets in 4h30m
	cldWkResetSoon := now.Add(2 * time.Hour).UTC().Format(time.RFC3339)           // Claude Weekly resets in 2h (< 5h15m!)
	cldFhResetLater := now.Add(4 * time.Hour).UTC().Format(time.RFC3339)

	qs1 := switcher.NewQuotaStore(filepath.Join(tmp, "q1"), "http://127.0.0.1:1")
	qs1.Set(switcher.AccountQuota{
		Email: "near.weekly@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.08, FiveHourFraction: 0.95, WeeklyReset: wkResetSoon, FiveHourReset: fhResetLater,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.07, ClaudeFiveHourFraction: 0.92,
		ClaudeWeeklyReset: cldWkResetSoon, ClaudeFiveHourReset: cldFhResetLater,
		LastUpdated: now,
	})
	// Simulate GetUserStatus returning remainingFraction=0.06 with resetTime=wkResetSoon (which ClassifyQuotaResetWindow
	// alone would label "5h" because 3h <= 5h15m!) and Claude remainingFraction=0.05 with resetTime=cldWkResetSoon!
	qs1.UpdateFromLiveSummaryWithFallbackTier(&idlegate.UserQuotaCreditsSummary{
		Email:                     "near.weekly@example.com",
		HasModelQuota:             true,
		MinModelFraction:          0.05,
		HasGeminiQuota:            true,
		GeminiMinFraction:         0.06,
		HasGeminiFiveHourQuota:    true,
		GeminiFiveHourMinFraction: 0.06,
		HasClaudeQuota:            true,
		ClaudeMinFraction:         0.05,
		HasClaudeFiveHourQuota:    true,
		ClaudeFiveHourMinFraction: 0.05,
		LiveObservations: []idlegate.LivePoolQuotaObservation{
			{Pool: "gemini", Fraction: 0.06, ResetTime: wkResetSoon},
			{Pool: "claude", Fraction: 0.05, ResetTime: cldWkResetSoon},
		},
	}, "PRO")

	got1, _ := qs1.Get("near.weekly@example.com")
	if math.Abs(got1.WeeklyFraction-0.06) > 1e-6 {
		t.Fatalf("expected WeeklyFraction clamped to 0.06 from matching WeeklyReset, got %.4f", got1.WeeklyFraction)
	}
	if math.Abs(got1.FiveHourFraction-0.95) > 1e-6 {
		t.Fatalf("CRITICAL: 5h bucket was falsely dragged down to %.4f by Weekly bucket resetting in 3h (want 0.95)!", got1.FiveHourFraction)
	}
	if math.Abs(got1.ClaudeWeeklyFraction-0.05) > 1e-6 {
		t.Fatalf("expected ClaudeWeeklyFraction clamped to 0.05 from matching ClaudeWeeklyReset, got %.4f", got1.ClaudeWeeklyFraction)
	}
	if math.Abs(got1.ClaudeFiveHourFraction-0.92) > 1e-6 {
		t.Fatalf("CRITICAL: Claude 5h bucket was falsely dragged down to %.4f by Claude Weekly resetting in 2h (want 0.92)!", got1.ClaudeFiveHourFraction)
	}

	// --- Subtest 2: Partial Cloud Code response omitting 5h bucket preserves prev.FiveHourFraction (no fake copy from Weekly)! ---
	partialSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, ":loadCodeAssist") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
			return
		}
		// Degraded response returns ONLY gemini-weekly (76%) and 3p-weekly (51%), omitting gemini-5h and 3p-5h!
		_ = json.NewEncoder(w).Encode(map[string]any{
			"buckets": []any{
				map[string]any{"bucketId": "gemini-weekly", "remainingFraction": 0.76, "resetTime": now.Add(48 * time.Hour).Format(time.RFC3339)},
				map[string]any{"bucketId": "3p-weekly", "remainingFraction": 0.51, "resetTime": now.Add(48 * time.Hour).Format(time.RFC3339)},
			},
		})
	}))
	defer partialSrv.Close()

	qs2 := switcher.NewQuotaStore(filepath.Join(tmp, "q2"), partialSrv.URL)
	prevFhRst := now.Add(2 * time.Hour).Format(time.RFC3339)
	qs2.Set(switcher.AccountQuota{
		Email: "partial.pro@example.com", Tier: "PRO", TierVerified: true, ProjectID: "aicode-consumers",
		WeeklyFraction: 0.78, FiveHourFraction: 0.04, WeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339), FiveHourReset: prevFhRst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.52, ClaudeFiveHourFraction: 0.03, ClaudeWeeklyReset: now.Add(48 * time.Hour).Format(time.RFC3339), ClaudeFiveHourReset: prevFhRst,
		LastUpdated: now,
	})
	qFetched, err := qs2.FetchAccountQuotaNoSave(context.Background(), vault.StoredCredential{
		Email: "partial.pro@example.com", AccessToken: "tok-p", Tier: "PRO", ProjectID: "aicode-consumers",
	}, nil)
	if err != nil {
		t.Fatalf("FetchAccountQuotaNoSave failed: %v", err)
	}
	if math.Abs(qFetched.FiveHourFraction-0.04) > 1e-6 {
		t.Fatalf("CRITICAL: omitted gemini-5h copied Weekly 76%% instead of preserving prev 4%%! got %.4f", qFetched.FiveHourFraction)
	}
	if math.Abs(qFetched.ClaudeFiveHourFraction-0.03) > 1e-6 {
		t.Fatalf("CRITICAL: omitted 3p-5h copied Claude Weekly 51%% instead of preserving prev 3%%! got %.4f", qFetched.ClaudeFiveHourFraction)
	}

	// --- Subtest 3: HydrateFromDisk restores already-elapsed 5h reset window instead of stranding 0% with empty timer! ---
	q3Dir := filepath.Join(tmp, "q3")
	_ = os.MkdirAll(q3Dir, 0o755)
	past5h := now.Add(-20 * time.Minute).Format(time.RFC3339)
	futureWk := now.Add(36 * time.Hour).Format(time.RFC3339)
	rawQ3, _ := json.Marshal(map[string]any{
		"matrix": map[string]any{
			"elapsed5h@example.com": map[string]any{
				"email": "elapsed5h@example.com",
				"tier":  "PRO",
				"gemini": map[string]any{
					"model_id":           "gemini-weekly",
					"weekly_fraction":    0.72,
					"five_hour_fraction": 0.0,
					"weekly_reset":       futureWk,
					"five_hour_reset":    past5h,
					"weekly_anchored":    true,
					"five_hour_anchored": true,
				},
				"claude": map[string]any{
					"model_id":           "3p-weekly",
					"weekly_fraction":    0.50,
					"five_hour_fraction": 0.0,
					"weekly_reset":       futureWk,
					"five_hour_reset":    past5h,
					"weekly_anchored":    true,
					"five_hour_anchored": true,
				},
				"project_id":   "aicode-consumers",
				"last_updated": now.Add(-1 * time.Hour),
			},
		},
	})
	_ = os.WriteFile(filepath.Join(q3Dir, "2026-12-25_quota_log.json"), rawQ3, 0o600)
	qs3 := switcher.NewQuotaStore(q3Dir, "http://127.0.0.1:1")
	qs3.HydrateFromDisk()
	got3, _ := qs3.Get("elapsed5h@example.com")
	if got3.FiveHourFraction < 0.999 || got3.FiveHourReset != "" {
		t.Fatalf("expected elapsed Gemini 5h reset restored to 1.0 with empty reset on HydrateFromDisk, got frac=%.3f rst=%q", got3.FiveHourFraction, got3.FiveHourReset)
	}
	if got3.ClaudeFiveHourFraction < 0.999 || got3.ClaudeFiveHourReset != "" {
		t.Fatalf("expected elapsed Claude 5h reset restored to 1.0 with empty reset on HydrateFromDisk, got frac=%.3f rst=%q", got3.ClaudeFiveHourFraction, got3.ClaudeFiveHourReset)
	}

	// --- Subtest 4: Unhydrated accounts must NOT add phantom 50% / 100% to ComputePoolTotals! ---
	creds := []vault.StoredCredential{
		{Email: "hydrated.pro@example.com", Tier: "PRO", Status: "on"},
		{Email: "brand.new.unhydrated@example.com", Tier: "PRO", Status: "on"},
	}
	qMap := map[string]switcher.AccountQuota{
		"hydrated.pro@example.com": {
			Email: "hydrated.pro@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
			WeeklyFraction: 0.80, FiveHourFraction: 0.60, WeeklyReset: futureWk,
			HasClaudeQuota: true, ClaudeWeeklyFraction: 0.40, ClaudeFiveHourFraction: 1.0, ClaudeWeeklyReset: futureWk,
		},
	}
	views := switcher.BuildAccountViews(creds, qMap, nil, "hydrated.pro@example.com", switcher.DefaultConfig())
	totals := switcher.ComputePoolTotals(views)
	if totals.Gemini.Accounts != 1 || math.Abs(totals.Gemini.WeeklyTotalPct-80.0) > 1e-6 {
		t.Fatalf("expected ComputePoolTotals to exclude unhydrated placeholder account (want 1 acc, 80.0%%), got %+v", totals.Gemini)
	}
	if totals.Claude.Accounts != 1 || math.Abs(totals.Claude.WeeklyTotalPct-40.0) > 1e-6 {
		t.Fatalf("expected ComputePoolTotals Claude to exclude unhydrated placeholder account (want 1 acc, 40.0%%), got %+v", totals.Claude)
	}
}
