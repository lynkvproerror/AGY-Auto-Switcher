package switcher_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/ccpaproxy"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

// TestSplitStream_HydrateHealsContradictedLegacyUnsupportedModelsAndPreservesQuotaOnPreGen verifies AC-1 & AC-2:
// 1. Legacy disk entries with UnsupportedModels=["MODEL_PLACEHOLDER_M427"] (no fresh UnsupportedModelAt timestamp)
//    that ALSO have "MODEL_PLACEHOLDER_M427" in SupportedModels on a paid PRO account self-heal immediately on HydrateFromDisk!
// 2. Even if an account carries a fresh UnsupportedModels entry, pre_gen_model_404 MUST NEVER wipe its FiveHourFraction
//    to 0%, MUST NEVER hop onto a verified 0%-exhausted account, and MUST send the request upstream when no other
//    positive-quota compatible candidate exists!
func TestSplitStream_HydrateHealsContradictedLegacyUnsupportedModelsAndPreservesQuotaOnPreGen(t *testing.T) {
	now := time.Now().UTC()
	var upstreamGenCalls atomic.Int32
	var mu sync.Mutex
	var upstreamAuthTokens []string

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		if strings.Contains(r.URL.Path, ":streamGenerateContent") {
			upstreamGenCalls.Add(1)
			mu.Lock()
			upstreamAuthTokens = append(upstreamAuthTokens, r.Header.Get("Authorization"))
			mu.Unlock()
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
	qLogDir := filepath.Join(tmp, "qlog")
	if err := os.MkdirAll(qLogDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Simulate exact 2026-12-25_quota_log.json state:
	// - melosy.pop (98.1% Gem 5h) & melosy.vinahouse (98.3% Gem 5h): PRO accounts whose SupportedModels INCLUDE M427,
	//   yet carry legacy sticky UnsupportedModels=["MODEL_PLACEHOLDER_M427"] with no timestamp!
	// - exhausted.pro (0% Gem 5h, 53% Claude): verified 0% Gemini 5h account!
	rst5h := now.Add(2*time.Hour + 35*time.Minute).Format(time.RFC3339)
	rstWk := now.Add(40 * time.Hour).Format(time.RFC3339)
	diskDoc := map[string]any{
		"matrix": map[string]any{
			"melosy.pop@gmail.com": map[string]any{
				"email": "melosy.pop@gmail.com",
				"tier":  "PRO",
				"gemini": map[string]any{
					"model_id":           "gemini-weekly",
					"weekly_fraction":    0.99,
					"five_hour_fraction": 0.981,
					"weekly_reset":       rstWk,
					"five_hour_reset":    rst5h,
					"weekly_anchored":    true,
					"five_hour_anchored": true,
				},
				"claude": map[string]any{
					"model_id":           "claude-weekly",
					"weekly_fraction":    0.513,
					"five_hour_fraction": 1.0,
					"weekly_reset":       rstWk,
					"weekly_anchored":    true,
				},
				"project_id":         "aicode-consumers",
				"supported_models":   []string{"MODEL_PLACEHOLDER_M427", "MODEL_PLACEHOLDER_M525"},
				"unsupported_models": []string{"MODEL_PLACEHOLDER_M427"},
				"last_updated":       now,
			},
			"melosy.vinahouse@gmail.com": map[string]any{
				"email": "melosy.vinahouse@gmail.com",
				"tier":  "PRO",
				"gemini": map[string]any{
					"model_id":           "gemini-weekly",
					"weekly_fraction":    0.99,
					"five_hour_fraction": 0.983,
					"weekly_reset":       rstWk,
					"five_hour_reset":    rst5h,
					"weekly_anchored":    true,
					"five_hour_anchored": true,
				},
				"claude": map[string]any{
					"model_id":           "claude-weekly",
					"weekly_fraction":    0.50,
					"five_hour_fraction": 1.0,
					"weekly_reset":       rstWk,
					"weekly_anchored":    true,
				},
				"project_id":         "aicode-consumers",
				"supported_models":   []string{"MODEL_PLACEHOLDER_M427", "MODEL_PLACEHOLDER_M525"},
				"unsupported_models": []string{"MODEL_PLACEHOLDER_M427"},
				"last_updated":       now,
			},
			"exhausted.pro@gmail.com": map[string]any{
				"email": "exhausted.pro@gmail.com",
				"tier":  "PRO",
				"gemini": map[string]any{
					"model_id":           "gemini-weekly",
					"weekly_fraction":    0.76,
					"five_hour_fraction": 0.0,
					"weekly_reset":       rstWk,
					"five_hour_reset":    rst5h,
					"weekly_anchored":    true,
					"five_hour_anchored": true,
				},
				"claude": map[string]any{
					"model_id":           "claude-weekly",
					"weekly_fraction":    0.536,
					"five_hour_fraction": 1.0,
					"weekly_reset":       rstWk,
					"weekly_anchored":    true,
				},
				"project_id":       "aicode-consumers",
				"supported_models": []string{"MODEL_PLACEHOLDER_M427", "MODEL_PLACEHOLDER_M525"},
				"last_updated":     now,
			},
		},
	}
	rawDisk, _ := json.Marshal(diskDoc)
	if err := os.WriteFile(filepath.Join(qLogDir, "2026-12-25_quota_log.json"), rawDisk, 0o600); err != nil {
		t.Fatal(err)
	}

	qs := switcher.NewQuotaStore(qLogDir, upstream.URL)
	if n := qs.HydrateFromDisk(); n != 3 {
		t.Fatalf("expected 3 hydrated accounts, got %d", n)
	}

	// AC-1: HydrateFromDisk MUST self-heal legacy un-timestamped UnsupportedModels contradicted by SupportedModels on PRO!
	for _, em := range []string{"melosy.pop@gmail.com", "melosy.vinahouse@gmail.com"} {
		q, ok := qs.Get(em)
		if !ok {
			t.Fatalf("missing quota for %s", em)
		}
		if len(q.UnsupportedModels) != 0 {
			t.Fatalf("expected legacy contradicted UnsupportedModels pruned on HydrateFromDisk for %s, got %v", em, q.UnsupportedModels)
		}
		if !q.SupportsRequiredModels([]string{"gemini-4-carbon-high"}) {
			t.Fatalf("expected %s to support gemini-4-carbon-high after self-heal", em)
		}
	}

	// Set up Engine in Split mode with these 3 accounts
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, a := range []struct{ email, tok string }{
		{"melosy.pop@gmail.com", "tok-pop"},
		{"melosy.vinahouse@gmail.com", "tok-vinahouse"},
		{"exhausted.pro@gmail.com", "tok-exhausted-0pct"},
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
	cfg.AllowUltra = false
	cfg.AllowFree = false
	cfg.AllowPlus = false
	cfg.AllowTrial = false
	cfg.QuotaThreshold = 0.15
	cfg.WeeklyQuotaThreshold = 0.001
	_, _ = cfgStore.Update(cfg)

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		PrimeStepDelay:   time.Millisecond,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "melosy.pop@gmail.com", ActiveModelPool: "gemini"}
		},
	})
	p := eng.AttachNewCloudCodeProxy(upstream.URL)
	srv := httptest.NewServer(p)
	defer srv.Close()
	p.SetTarget(ccpaproxy.TargetAccount{
		Email: "melosy.pop@gmail.com", AccessToken: "tok-pop", ProjectID: "aicode-consumers", Expiry: now.Add(2 * time.Hour),
	})

	// AC-2: Now simulate BOTH healthy accounts receiving a fresh RecordUnsupportedModel("MODEL_PLACEHOLDER_M427") while
	// the ONLY other account (exhausted.pro@gmail.com) is at 0% Gemini 5h!
	// Sending a gemini-4-carbon-high generation step MUST:
	// - NOT wipe melosy.pop or melosy.vinahouse FiveHourFraction to 0%!
	// - NOT hop onto exhausted.pro@gmail.com (0% Gemini 5h)!
	// - Try upstream directly on a healthy-quota account and clear the stale UnsupportedModel on HTTP 200!
	qs.RecordUnsupportedModel("melosy.pop@gmail.com", "MODEL_PLACEHOLDER_M427")
	qs.RecordUnsupportedModel("melosy.vinahouse@gmail.com", "MODEL_PLACEHOLDER_M427")

	resp, err := http.Post(srv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json",
		strings.NewReader(`{"project":"aicode-consumers","model":"gemini-4-carbon-high","request":{"contents":[]}}`))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK from upstream, got %d", resp.StatusCode)
	}

	mu.Lock()
	gotTokens := append([]string(nil), upstreamAuthTokens...)
	mu.Unlock()
	for _, tok := range gotTokens {
		if strings.Contains(tok, "tok-exhausted-0pct") {
			t.Fatalf("CRITICAL: proxy hopped onto 0%% Gemini-exhausted account exhausted.pro@gmail.com! tokens=%v", gotTokens)
		}
	}

	for _, em := range []string{"melosy.pop@gmail.com", "melosy.vinahouse@gmail.com"} {
		qAfter, _ := qs.Get(em)
		if qAfter.FiveHourFraction < 0.90 {
			t.Fatalf("CRITICAL: pre-gen check wiped %s FiveHourFraction to %.3f (must preserve ~0.98)!", em, qAfter.FiveHourFraction)
		}
	}
}

// TestSplitStream_PoolScopedRequiredModels_DoesNotCrossPolluteGeminiAndClaudeSlots verifies AC-3:
// When both a Claude conversation ("claude-opus-5-5-high") and a Gemini conversation ("gemini-4-hydrogen-high") are open
// in Split mode with PRO + FREE enabled, ranking the Gemini primary slot MUST ignore Claude models so a healthy 95% FREE
// Gemini account is NOT demoted behind a low-quota account due to lacking Claude!
func TestSplitStream_PoolScopedRequiredModels_DoesNotCrossPolluteGeminiAndClaudeSlots(t *testing.T) {
	now := time.Now().UTC()
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, a := range []struct{ email, tier string }{
		{"exhausted.cur@example.com", "PRO"},
		{"healthy.free@example.com", "FREE"},
		{"barely.pro@example.com", "PRO"},
	} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: a.email, AccessToken: "tok-" + a.email, RefreshToken: "rt-" + a.email, Expiry: now.Add(2 * time.Hour),
			Tier: a.tier, ProjectID: "aicode-consumers", Status: "on",
		}); err != nil {
			t.Fatal(err)
		}
	}
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	cfg := switcher.DefaultConfig()
	cfg.QuotaPoolMode = switcher.PoolModeSplit
	cfg.AllowPro = true
	cfg.AllowFree = true
	cfg.PreferUltra = false
	cfg.SmartBurnRate = false
	cfg.PreferHighWeekly = true
	cfg.QuotaThreshold = 0.20
	cfg.WeeklyQuotaThreshold = 0.01
	_, _ = cfgStore.Update(cfg)

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	rst := now.Add(48 * time.Hour).Format(time.RFC3339)
	qs.Set(switcher.AccountQuota{
		Email: "exhausted.cur@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.0, FiveHourFraction: 0.0, WeeklyReset: rst, FiveHourReset: rst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.80, ClaudeFiveHourFraction: 0.80, ClaudeWeeklyReset: rst,
	})
	// FREE account supports Gemini Hydrogen (99% quota), does NOT support Claude!
	qs.Set(switcher.AccountQuota{
		Email: "healthy.free@example.com", Tier: "FREE", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.99, FiveHourFraction: 0.99, WeeklyReset: rst,
		SupportedModels: []string{"gemini-4-hydrogen-high"},
	})
	// PRO account only has 8% Gemini (below 20% threshold -> fallback only)
	qs.Set(switcher.AccountQuota{
		Email: "barely.pro@example.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.08, FiveHourFraction: 0.08, WeeklyReset: rst, FiveHourReset: rst,
		HasClaudeQuota: true, ClaudeWeeklyFraction: 0.70, ClaudeFiveHourFraction: 0.70, ClaudeWeeklyReset: rst,
		SupportedModels: []string{"gemini-4-hydrogen-high", "claude-opus-5-5-high"},
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "exhausted.cur@example.com", ActiveModelPool: "gemini"}
		},
		// Both a Gemini conversation AND a Claude conversation are open simultaneously in Split mode!
		QueryActiveModels: func() []string {
			return []string{"gemini-4-hydrogen-high", "claude-opus-5-5-high"}
		},
	})
	_ = eng.AttachNewCloudCodeProxy("http://127.0.0.1:1")

	// Manual smart-pick for Gemini pool in Split mode MUST pick healthy.free@example.com (99% Gemini) without rejecting it
	// for lacking claude-opus-5-5-high (which is served by the parallel Claude slot on exhausted.cur@example.com)!
	res, err := eng.SwitchManualWithOptions(context.Background(), "", switcher.ManualSwitchOptions{Pool: switcher.PoolModeGemini})
	if err != nil {
		t.Fatalf("SwitchManualWithOptions(gemini) failed: %v", err)
	}
	if res.ToEmail != "healthy.free@example.com" {
		t.Fatalf("expected Gemini slot to pick healthy.free@example.com (ignoring open Claude model in Split mode), got %s", res.ToEmail)
	}
}
