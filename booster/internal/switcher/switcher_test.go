package switcher_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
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

func TestConfigStore_LoadSaveAndValidation(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "switcher_config.json")
	cs := switcher.NewConfigStore(cfgPath)

	def := cs.Get()
	if !def.AutoSwitchEnabled || def.QuotaThreshold != 0.20 || !def.PreferHighWeekly || def.LowCreditsThreshold != 50 {
		t.Fatalf("unexpected default config: %+v", def)
	}

	updated, err := cs.Update(switcher.Config{
		AutoSwitchEnabled:   true,
		QuotaThreshold:      0.28,
		LowCreditsThreshold: 80,
		PreferHighWeekly:    false,
		AutoResumeStalled:   true,
		PollIntervalSec:     120,
	})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.QuotaThreshold != 0.28 || updated.PreferHighWeekly {
		t.Fatalf("unexpected updated config: %+v", updated)
	}

	reloaded := switcher.NewConfigStore(cfgPath).Get()
	if reloaded.QuotaThreshold != 0.28 || reloaded.PreferHighWeekly || reloaded.LowCreditsThreshold != 80 {
		t.Fatalf("reloaded config mismatch: %+v", reloaded)
	}
}

func TestRankCandidates_WeeklyThen5hAndDynamicToggle(t *testing.T) {
	creds := []vault.StoredCredential{
		{Email: "active@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt1"},
		{Email: "disabled@example.com", Tier: "PRO", Status: "off", RefreshToken: "rt2"},
		{Email: "lowweek@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt3"},
		{Email: "highweek_mid5h@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt4"},
		{Email: "highweek_high5h@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt5"},
		{Email: "ultra@example.com", Tier: "ULTRA", Status: "on", RefreshToken: "rt6"},
	}
	quotas := map[string]switcher.AccountQuota{
		"active@example.com":          {Email: "active@example.com", Tier: "PRO", WeeklyFraction: 0.10, FiveHourFraction: 0.10},
		"disabled@example.com":        {Email: "disabled@example.com", Tier: "PRO", WeeklyFraction: 0.99, FiveHourFraction: 0.99},
		"lowweek@example.com":         {Email: "lowweek@example.com", Tier: "PRO", WeeklyFraction: 0.34, FiveHourFraction: 0.95},
		"highweek_mid5h@example.com":  {Email: "highweek_mid5h@example.com", Tier: "PRO", WeeklyFraction: 0.94, FiveHourFraction: 0.80},
		"highweek_high5h@example.com": {Email: "highweek_high5h@example.com", Tier: "PRO", WeeklyFraction: 0.94, FiveHourFraction: 0.98},
		"ultra@example.com":           {Email: "ultra@example.com", Tier: "ULTRA", WeeklyFraction: 0.70, FiveHourFraction: 0.70},
	}

	rankedWeekly := switcher.RankCandidates(creds, quotas, nil, "active@example.com", switcher.Config{
		QuotaThreshold:   0.20,
		PreferHighWeekly: true,
		PreferUltra:      true,
	})
	if len(rankedWeekly) != 4 {
		t.Fatalf("expected 4 eligible candidates, got %d (%+v)", len(rankedWeekly), rankedWeekly)
	}
	wantOrder := []string{
		"ultra@example.com",
		"highweek_high5h@example.com",
		"highweek_mid5h@example.com",
		"lowweek@example.com",
	}
	for i, want := range wantOrder {
		if rankedWeekly[i].Email != want {
			t.Fatalf("Weekly-first rank[%d] = %s, want %s (full=%+v)", i, rankedWeekly[i].Email, want, rankedWeekly)
		}
	}

	ranked5h := switcher.RankCandidates(creds, quotas, nil, "active@example.com", switcher.Config{
		QuotaThreshold:   0.20,
		PreferHighWeekly: false,
		PreferUltra:      true,
	})
	wantOrder5h := []string{
		"ultra@example.com",
		"highweek_high5h@example.com",
		"lowweek@example.com",
		"highweek_mid5h@example.com",
	}
	for i, want := range wantOrder5h {
		if ranked5h[i].Email != want {
			t.Fatalf("5h-first rank[%d] = %s, want %s", i, ranked5h[i].Email, want)
		}
	}
}

func TestQuotaStore_HydratesQuotaLogAndFetchesCloudCode(t *testing.T) {
	tmp := t.TempDir()
	qLogDir := filepath.Join(tmp, "logs", "quota_log")
	if err := os.MkdirAll(qLogDir, 0o700); err != nil {
		t.Fatal(err)
	}
	seedJSON := `{
  "saved_at": "2026-11-30T01:00:00Z",
  "account_count": 1,
  "matrix": {
    "seeded@example.com": {
      "email": "seeded@example.com",
      "tier": "PRO",
      "gemini": {
        "weekly_fraction": 0.88,
        "five_hour_fraction": 0.96
      },
      "status": "Plentiful",
      "last_updated": "2026-11-30T01:00:00Z"
    }
  }
}`
	if err := os.WriteFile(filepath.Join(qLogDir, "2026-11-30_quota_log.json"), []byte(seedJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1internal:loadCodeAssist", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"cloudaicompanionProject": "aicode-consumers",
			"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
			"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
		})
	})
	mux.HandleFunc("/v1internal:retrieveUserQuotaSummary", func(w http.ResponseWriter, r *http.Request) {
		// Exact production Google Cloud Code schema: nested groups[].buckets[] with bucketId,
		// plus proto3 omitted remainingFraction (= 0.0 exhausted!) when resetTime is present.
		_ = json.NewEncoder(w).Encode(map[string]any{
			"groups": []map[string]any{
				{
					"displayName": "Gemini Models",
					"buckets": []map[string]any{
						{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.214, "resetTime": "2026-12-04T04:00:00Z"},
						{"bucketId": "gemini-5h", "window": "5h", "resetTime": "2026-11-30T04:43:44Z", "description": "You have exhausted your 5-hour limit."},
					},
				},
				{
					"displayName": "Claude and GPT models",
					"buckets": []map[string]any{
						{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 0.50},
						{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 1.0},
					},
				},
			},
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	qs := switcher.NewQuotaStore(qLogDir, srv.URL)
	if n := qs.HydrateFromDisk(); n != 1 {
		t.Fatalf("expected 1 hydrated account, got %d", n)
	}
	gotSeed, ok := qs.Get("seeded@example.com")
	if !ok || gotSeed.WeeklyFraction != 0.88 || gotSeed.FiveHourFraction != 0.96 {
		t.Fatalf("unexpected hydrated quota: %+v ok=%v", gotSeed, ok)
	}

	fetched, err := qs.FetchAccountQuota(context.Background(), vault.StoredCredential{
		Email:        "fresh@example.com",
		AccessToken:  "ya29.valid",
		RefreshToken: "1//rt",
		Expiry:       time.Now().Add(30 * time.Minute),
	}, nil)
	if err != nil {
		t.Fatalf("FetchAccountQuota failed: %v", err)
	}
	if fetched.WeeklyFraction != 0.214 || fetched.FiveHourFraction != 0.0 || fetched.Tier != "PRO" {
		t.Fatalf("expected Weekly=0.214, FiveHour=0.0 (proto3 zero), Tier=PRO, got %+v", fetched)
	}
	if fetched.ClaudeWeeklyFraction != 0.50 || fetched.ClaudeFiveHourFraction != 1.0 {
		t.Fatalf("expected ClaudeWeekly=0.50, ClaudeFiveHour=1.0, got %+v", fetched)
	}
}

func TestEngine_ManualSwitchAndAutoSwitchWaitIdle(t *testing.T) {
	tmp := t.TempDir()
	storeDir := filepath.Join(tmp, "accounts_store", "antigravity")
	timelineDir := filepath.Join(tmp, "logs", "switch_timeline")
	vStore := vault.NewMultiStore([]string{storeDir})

	for _, acc := range []vault.AccountInput{
		{Email: "cur@example.com", AccessToken: "ya29.cur", RefreshToken: "1//cur", ExpiresIn: 3600, Tier: "PRO"},
		{Email: "lowwk@example.com", AccessToken: "ya29.low", RefreshToken: "1//low", ExpiresIn: 3600, Tier: "PRO"},
		{Email: "bestwk@example.com", AccessToken: "ya29.expired", RefreshToken: "1//best", Expiry: time.Now().Add(-5 * time.Minute), Tier: "PRO"},
	} {
		if err := vStore.SaveAuthenticatedAccount(acc); err != nil {
			t.Fatal(err)
		}
	}

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "logs", "quota_log"), "")
	qs.Set(switcher.AccountQuota{Email: "cur@example.com", Tier: "PRO", WeeklyFraction: 0.12, FiveHourFraction: 0.12})
	qs.Set(switcher.AccountQuota{Email: "lowwk@example.com", Tier: "PRO", WeeklyFraction: 0.35, FiveHourFraction: 0.99})
	qs.Set(switcher.AccountQuota{Email: "bestwk@example.com", Tier: "PRO", WeeklyFraction: 0.95, FiveHourFraction: 0.90})

	var mu sync.Mutex
	busyFlag := true
	activeEmail := "cur@example.com"
	activeFraction := 0.12
	var writtenEmail, writtenAccess string
	var switchedTo []string

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) {
			mu.Lock()
			b := busyFlag
			mu.Unlock()
			if b {
				return []idlegate.ProcessInfo{
					{PID: 100, PPID: 1, ExeName: "language_server.exe"},
					{PID: 101, PPID: 100, ExeName: "pwsh.exe"},
				}, nil
			}
			return nil, nil
		}),
		idlegate.WithTurnQuerier(func(time.Time) (int, error) { return 0, nil }),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASSwitcherEngineTest_%d`, time.Now().UnixNano()),
		PollInterval:    15 * time.Millisecond,
		ReleaseDebounce: 20 * time.Millisecond,
		Enabled:         true,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go gate.Run(ctx)
	time.Sleep(40 * time.Millisecond)
	if !gate.Status().GateLocked {
		t.Fatal("expected gate locked while busyFlag=true")
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "switcher_config.json"))
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:        vStore,
		Config:       cfgStore,
		Quotas:       qs,
		IdleGate:     gate,
		TimelineDirs: []string{timelineDir},
		Refresher: func(_ context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			return oauthflow.AuthorizedAccount{
				AccessToken:  "ya29.refreshed_" + rt,
				RefreshToken: rt,
				ExpiresIn:    3600,
				Expiry:       time.Now().Add(time.Hour),
			}, nil
		},
		WriteCredentials: func(cred vault.StoredCredential) error {
			mu.Lock()
			writtenEmail = cred.Email
			writtenAccess = cred.AccessToken
			mu.Unlock()
			return nil
		},
		RecycleLS: func(_ context.Context, targetEmail string) (string, error) {
			mu.Lock()
			activeEmail = targetEmail
			activeFraction = 0.95
			mu.Unlock()
			return targetEmail, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			defer mu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{
				Email:                  activeEmail,
				AvailablePromptCredits: 500,
				AvailableFlowCredits:   100,
				MinModelFraction:       activeFraction,
			}
		},
		OnSwitched: func(targetEmail string) {
			mu.Lock()
			switchedTo = append(switchedTo, targetEmail)
			mu.Unlock()
		},
	})

	// 1. Manual switch MUST succeed immediately even while IDLE_GATE is locked!
	resMan, err := eng.SwitchManual(ctx, "lowwk@example.com")
	if err != nil {
		t.Fatalf("SwitchManual failed while IDLE_GATE locked: %v", err)
	}
	if resMan.ToEmail != "lowwk@example.com" {
		t.Fatalf("unexpected SwitchManual target: %+v", resMan)
	}

	// Reset active back to cur@example.com (12% <= 20%) to test Auto-Switch waiting on IDLE_GATE
	mu.Lock()
	activeEmail = "cur@example.com"
	activeFraction = 0.12
	mu.Unlock()

	doneAuto := make(chan error, 1)
	go func() {
		_, aErr := eng.TriggerAutoSwitch(ctx, "min_model_fraction=12% <= 20%")
		doneAuto <- aErr
	}()

	// Wait briefly and verify Engine reports StateWaitingIdle (NOT an error!) while busyFlag=true
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) && eng.Status().State != switcher.StateWaitingIdle {
		time.Sleep(15 * time.Millisecond)
	}
	stWait := eng.Status()
	if stWait.State != switcher.StateWaitingIdle || stWait.LastError != "" {
		t.Fatalf("expected calm StateWaitingIdle with empty LastError, got %+v", stWait)
	}

	// Release IDLE_GATE -> Auto-Switch must unblock and pick bestwk@example.com (95% Weekly > 35% Weekly) AND refresh its expired token!
	mu.Lock()
	busyFlag = false
	mu.Unlock()

	select {
	case aErr := <-doneAuto:
		if aErr != nil {
			t.Fatalf("TriggerAutoSwitch returned error: %v", aErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("TriggerAutoSwitch did not complete after IDLE_GATE unlocked")
	}

	mu.Lock()
	gotWritten := writtenEmail
	gotToken := writtenAccess
	gotCallbacks := append([]string(nil), switchedTo...)
	mu.Unlock()

	if gotWritten != "bestwk@example.com" || !strings.HasPrefix(gotToken, "ya29.refreshed_") {
		t.Fatalf("expected bestwk@example.com with refreshed access token, got email=%s token=%s", gotWritten, gotToken)
	}
	if len(gotCallbacks) < 2 || gotCallbacks[len(gotCallbacks)-1] != "bestwk@example.com" {
		t.Fatalf("expected OnSwitched callback for bestwk@example.com, got %v", gotCallbacks)
	}

	// Verify switch_timeline log recorded SWITCH_SUCCESS
	entries, _ := os.ReadDir(timelineDir)
	if len(entries) == 0 {
		t.Fatal("expected timeline log file written")
	}
	logRaw, _ := os.ReadFile(filepath.Join(timelineDir, entries[0].Name()))
	if !strings.Contains(string(logRaw), "[SWITCH_SUCCESS  ]") || !strings.Contains(string(logRaw), "bestwk@example.com") {
		t.Fatalf("unexpected timeline log content:\n%s", string(logRaw))
	}
}

func TestQuotaStore_ParsesGoogleOneAICreditsAndPersistsZeroClaude(t *testing.T) {
	qLogDir := filepath.Join(t.TempDir(), "quota_log")
	creditBalance := "" // first request: omitted Proto3 zero!

	mux := http.NewServeMux()
	mux.HandleFunc("/v1internal:loadCodeAssist", func(w http.ResponseWriter, r *http.Request) {
		credObj := map[string]any{
			"creditType":                  "GOOGLE_ONE_AI",
			"minimumCreditAmountForUsage": "50",
		}
		if creditBalance != "" {
			credObj["creditAmount"] = creditBalance
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"cloudaicompanionProject": "aicode-consumers",
			"paidTier": map[string]any{
				"id":               "g1-pro-tier",
				"name":             "Google AI Pro",
				"availableCredits": []any{credObj},
			},
		})
	})
	mux.HandleFunc("/v1internal:retrieveUserQuotaSummary", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"groups": []map[string]any{
				{
					"displayName": "Gemini Models",
					"buckets": []map[string]any{
						{"bucketId": "gemini-weekly", "remainingFraction": 0.90},
						{"bucketId": "gemini-5h", "remainingFraction": 0.95},
					},
				},
				{
					"displayName": "Claude and GPT models",
					"buckets": []map[string]any{
						{"bucketId": "3p-weekly", "resetTime": "2026-12-03T00:00:00Z"},
						{"bucketId": "3p-5h", "resetTime": "2026-11-30T08:00:00Z"},
					},
				},
			},
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	qs := switcher.NewQuotaStore(qLogDir, srv.URL)
	qZero, err := qs.FetchAccountQuota(context.Background(), vault.StoredCredential{
		Email:       "zero.credits@example.com",
		AccessToken: "ya29.ok",
		Expiry:      time.Now().Add(time.Hour),
	}, nil)
	if err != nil {
		t.Fatalf("FetchAccountQuota(zero) failed: %v", err)
	}
	if qZero.AICreditsAmount != 0 || qZero.AICreditsMinUse != 50 {
		t.Fatalf("expected AICreditsAmount=0 AICreditsMinUse=50, got %+v", qZero)
	}
	if qZero.ClaudeWeeklyFraction != 0.0 || qZero.ClaudeFiveHourFraction != 0.0 {
		t.Fatalf("expected exhausted Claude 0.0/0.0, got %+v", qZero)
	}

	creditBalance = "1280"
	qPaid, err := qs.FetchAccountQuota(context.Background(), vault.StoredCredential{
		Email:       "paid.credits@example.com",
		AccessToken: "ya29.ok",
		Expiry:      time.Now().Add(time.Hour),
	}, nil)
	if err != nil {
		t.Fatalf("FetchAccountQuota(paid) failed: %v", err)
	}
	if qPaid.AICreditsAmount != 1280 || qPaid.AICreditsMinUse != 50 {
		t.Fatalf("expected AICreditsAmount=1280 AICreditsMinUse=50, got %+v", qPaid)
	}

	// Verify HydrateFromDisk preserves AICreditsAmount AND does NOT overwrite 0.0 Claude quota with 1.0!
	qsReload := switcher.NewQuotaStore(qLogDir, srv.URL)
	if n := qsReload.HydrateFromDisk(); n != 2 {
		t.Fatalf("expected 2 hydrated entries, got %d", n)
	}
	reZero, ok := qsReload.Get("zero.credits@example.com")
	if !ok || reZero.ClaudeWeeklyFraction != 0.0 || reZero.ClaudeFiveHourFraction != 0.0 || reZero.AICreditsMinUse != 50 {
		t.Fatalf("expected hydrated 0.0 Claude quota and minUse=50 preserved, got %+v", reZero)
	}
	rePaid, ok := qsReload.Get("paid.credits@example.com")
	if !ok || rePaid.AICreditsAmount != 1280 {
		t.Fatalf("expected hydrated AICreditsAmount=1280, got %+v", rePaid)
	}
}

func TestRankCandidatesForPool_ClaudeGeminiAndBothModes(t *testing.T) {
	creds := []vault.StoredCredential{
		{Email: "active@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt0"},
		{Email: "gem_top_claude_zero@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt1"},
		{Email: "claude_mid_wk@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt2"},
		{Email: "claude_top_wk@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt3"},
	}
	quotas := map[string]switcher.AccountQuota{
		"active@example.com":              {Email: "active@example.com", Tier: "PRO", WeeklyFraction: 0.90, FiveHourFraction: 0.90, ClaudeWeeklyFraction: 0.05, ClaudeFiveHourFraction: 0.05, HasClaudeQuota: true},
		"gem_top_claude_zero@example.com": {Email: "gem_top_claude_zero@example.com", Tier: "PRO", WeeklyFraction: 0.99, FiveHourFraction: 0.99, ClaudeWeeklyFraction: 0.0, ClaudeFiveHourFraction: 0.0, HasClaudeQuota: true},
		"claude_mid_wk@example.com":       {Email: "claude_mid_wk@example.com", Tier: "PRO", WeeklyFraction: 0.40, FiveHourFraction: 0.40, ClaudeWeeklyFraction: 0.65, ClaudeFiveHourFraction: 0.98, HasClaudeQuota: true},
		"claude_top_wk@example.com":       {Email: "claude_top_wk@example.com", Tier: "PRO", WeeklyFraction: 0.50, FiveHourFraction: 0.50, ClaudeWeeklyFraction: 0.92, ClaudeFiveHourFraction: 0.85, HasClaudeQuota: true},
	}

	// 1. Auto mode with active Claude model -> filters out gem_top_claude_zero (0% Claude) and ranks claude_top_wk (92%) first!
	rankedClaude := switcher.RankCandidatesForPool(creds, quotas, nil, "active@example.com", switcher.Config{
		QuotaThreshold:   0.20,
		PreferHighWeekly: true,
		QuotaPoolMode:    switcher.PoolModeAuto,
	}, "claude")
	if len(rankedClaude) != 2 || rankedClaude[0].Email != "claude_top_wk@example.com" || rankedClaude[1].Email != "claude_mid_wk@example.com" {
		t.Fatalf("expected [claude_top_wk, claude_mid_wk] for Claude pool, got %+v", rankedClaude)
	}

	// 2. Auto mode with active Gemini model -> ranks gem_top_claude_zero (99% Gemini) first!
	rankedGemini := switcher.RankCandidatesForPool(creds, quotas, nil, "active@example.com", switcher.Config{
		QuotaThreshold:   0.20,
		PreferHighWeekly: true,
		QuotaPoolMode:    switcher.PoolModeAuto,
	}, "gemini")
	if len(rankedGemini) != 3 || rankedGemini[0].Email != "gem_top_claude_zero@example.com" {
		t.Fatalf("expected gem_top_claude_zero first for Gemini pool, got %+v", rankedGemini)
	}

	// 3. Both mode -> requires BOTH Gemini > 20% AND Claude > 20%, ranking min(GemWk, ClaudeWk) DESC!
	rankedBoth := switcher.RankCandidatesForPool(creds, quotas, nil, "active@example.com", switcher.Config{
		QuotaThreshold:   0.20,
		PreferHighWeekly: true,
		QuotaPoolMode:    switcher.PoolModeBoth,
	}, "gemini")
	if len(rankedBoth) != 2 || rankedBoth[0].Email != "claude_top_wk@example.com" {
		t.Fatalf("expected [claude_top_wk, claude_mid_wk] in PoolModeBoth, got %+v", rankedBoth)
	}
}

func TestEvaluateAutoSwitchTrigger_ClaudePoolAndZeroAICreditsNoFalseTrigger(t *testing.T) {
	cfg := switcher.DefaultConfig() // QuotaThreshold=0.20, QuotaPoolMode="auto"

	// 1. Zero Google One AI Credits + stubbed low prompt credits MUST NOT false-trigger while active Gemini pool is 80%
	pool, reason := switcher.EvaluateAutoSwitchTrigger(&idlegate.UserQuotaCreditsSummary{
		Email:                  "pro@example.com",
		AvailablePromptCredits: 10, // even if stubbed low
		AICreditsAmount:        0,
		AICreditsMinUse:        50,
		HasAICreditsInfo:       true,
		ActiveModelPool:        "gemini",
		ActiveModelFraction:    0.80,
		HasActiveModelQuota:    true,
		GeminiMinFraction:      0.80,
		HasGeminiQuota:         true,
		ClaudeMinFraction:      1.0,
		HasClaudeQuota:         true,
	}, switcher.AccountQuota{}, false, cfg, false)
	if pool != "gemini" || reason != "" {
		t.Fatalf("expected zero trigger when Gemini=80%% and AICredits=0, got pool=%q reason=%q", pool, reason)
	}

	// 2. Active model is Claude Opus at 0% (Proto3 zero!) while Gemini is 95% -> MUST trigger auto-switch on Claude pool!
	pool2, reason2 := switcher.EvaluateAutoSwitchTrigger(&idlegate.UserQuotaCreditsSummary{
		Email:               "pro@example.com",
		AICreditsAmount:     0,
		HasAICreditsInfo:    true,
		ActiveModelPool:     "claude",
		ActiveModelLabel:    "Claude Opus 5.5 (High)",
		ActiveModelFraction: 0.0,
		HasActiveModelQuota: true,
		GeminiMinFraction:   0.95,
		HasGeminiQuota:      true,
		ClaudeMinFraction:   0.0,
		HasClaudeQuota:      true,
		MinModelFraction:    0.0,
		HasModelQuota:       true,
	}, switcher.AccountQuota{}, false, cfg, false)
	if pool2 != "claude" || !strings.Contains(strings.ToLower(reason2), "claude") {
		t.Fatalf("expected Claude auto-switch trigger when Claude=0%%, got pool=%q reason=%q", pool2, reason2)
	}

	// 3. PoolModeBoth triggers when Claude=12% even if active model is Gemini=90%
	cfgBoth := cfg
	cfgBoth.QuotaPoolMode = switcher.PoolModeBoth
	pool3, reason3 := switcher.EvaluateAutoSwitchTrigger(&idlegate.UserQuotaCreditsSummary{
		Email:               "pro@example.com",
		ActiveModelPool:     "gemini",
		ActiveModelFraction: 0.90,
		HasActiveModelQuota: true,
		GeminiMinFraction:   0.90,
		HasGeminiQuota:      true,
		ClaudeMinFraction:   0.12,
		HasClaudeQuota:      true,
	}, switcher.AccountQuota{}, false, cfgBoth, false)
	if pool3 != "both" || reason3 == "" {
		t.Fatalf("expected PoolModeBoth trigger when Claude=12%%, got pool=%q reason=%q", pool3, reason3)
	}

	// 4. Default override model (Neon) still shows 28% in RAM, while another Gemini model (Carbon=19%) or Cloud Code 5h/Weekly bucket (18%) is <= 20% -> MUST trigger!
	pool4, reason4 := switcher.EvaluateAutoSwitchTrigger(&idlegate.UserQuotaCreditsSummary{
		Email:               "pro@example.com",
		ActiveModelPool:     "gemini",
		ActiveModelFraction: 0.28,
		HasActiveModelQuota: true,
		GeminiMinFraction:   0.25,
		HasGeminiQuota:      true,
	}, switcher.AccountQuota{
		Email:            "pro@example.com",
		WeeklyFraction:   0.41,
		FiveHourFraction: 0.18,
		FiveHourReset:    "2026-11-30T15:00:00Z",
	}, true, cfg, false)
	if pool4 != "gemini" || reason4 == "" {
		t.Fatalf("expected auto-switch trigger when Cloud Code 5h=18%% <= 20%% even if cached RAM override=28%%, got pool=%q reason=%q", pool4, reason4)
	}
}

func TestEngine_SmartSwitchFailoverAlreadyActiveNoOpAndPreSwitchSnapshot(t *testing.T) {
	tmp := t.TempDir()
	storeDir := filepath.Join(tmp, "accounts_store")
	vStore := vault.NewMultiStore([]string{storeDir})

	for _, acc := range []vault.AccountInput{
		{Email: "cur@example.com", AccessToken: "ya29.cur", RefreshToken: "1//cur", Expiry: time.Now().Add(time.Hour), Tier: "PRO"},
		{Email: "badtoken@example.com", AccessToken: "", RefreshToken: "1//revoked", Expiry: time.Now().Add(-time.Hour), Tier: "PRO"},
		{Email: "goodbackup@example.com", AccessToken: "ya29.soon", RefreshToken: "1//good", Expiry: time.Now().Add(5 * time.Minute), Tier: "PRO"},
	} {
		if err := vStore.SaveAuthenticatedAccount(acc); err != nil {
			t.Fatal(err)
		}
	}

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "quota_log"), "")
	qs.Set(switcher.AccountQuota{Email: "cur@example.com", Tier: "PRO", WeeklyFraction: 0.15, FiveHourFraction: 0.15})
	qs.Set(switcher.AccountQuota{Email: "badtoken@example.com", Tier: "PRO", WeeklyFraction: 0.99, FiveHourFraction: 0.99})
	qs.Set(switcher.AccountQuota{Email: "goodbackup@example.com", Tier: "PRO", WeeklyFraction: 0.92, FiveHourFraction: 0.90})

	active := "cur@example.com"
	recycledCount := 0
	snapshottedBeforeRecycle := false
	capturedCalled := false
	var resumedThreadsCount int

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:  vStore,
		Config: switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas: qs,
		Refresher: func(_ context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			if rt == "1//revoked" {
				return oauthflow.AuthorizedAccount{}, fmt.Errorf("oauth refresh failed: invalid_grant")
			}
			return oauthflow.AuthorizedAccount{
				AccessToken:  "ya29.fresh_" + rt,
				RefreshToken: rt,
				ExpiresIn:    3600,
				Expiry:       time.Now().Add(time.Hour),
			}, nil
		},
		WriteCredentials: func(cred vault.StoredCredential) error {
			return nil
		},
		RecycleLSWithReassert: func(_ context.Context, targetEmail string, reassert func() error) (string, error) {
			if !capturedCalled {
				t.Fatal("CapturePreSwitch must run BEFORE RecycleLSWithReassert")
			}
			snapshottedBeforeRecycle = true
			if reassert != nil {
				if err := reassert(); err != nil {
					return "", err
				}
			}
			recycledCount++
			active = targetEmail
			return targetEmail, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: active, MinModelFraction: 0.15, HasModelQuota: true}
		},
		CapturePreSwitch: func(_ context.Context) int {
			capturedCalled = true
			return 2
		},
		OnSwitched: func(targetEmail string) {
			resumedThreadsCount = 2
		},
	})

	// 1. Clicking "Chuyển" on the ALREADY active account is a fast safe no-op (zero LS recycle!)
	noopRes, err := eng.SwitchManual(context.Background(), "cur@example.com")
	if err != nil {
		t.Fatalf("expected already-active SwitchManual to succeed as no-op, got %v", err)
	}
	if noopRes.ToEmail != "cur@example.com" || recycledCount != 0 {
		t.Fatalf("expected 0 LS recycles on already-active switch, got recycled=%d res=%+v", recycledCount, noopRes)
	}

	// 2. Smart Switch ("") skips badtoken@example.com on refresh failure and fails over to goodbackup@example.com!
	smartRes, err := eng.SwitchManual(context.Background(), "")
	if err != nil {
		t.Fatalf("expected Smart Switch failover to succeed, got %v", err)
	}
	if smartRes.ToEmail != "goodbackup@example.com" || !snapshottedBeforeRecycle || resumedThreadsCount != 2 {
		t.Fatalf("expected failover to goodbackup@example.com with pre-switch snapshot, got res=%+v snapBefore=%v resumed=%d",
			smartRes, snapshottedBeforeRecycle, resumedThreadsCount)
	}
}

func TestUnifiedRefresh_SyncsStoresRetries401AndUpdatesHealth(t *testing.T) {
	tmp := t.TempDir()
	storeA := filepath.Join(tmp, "store_a")
	storeB := filepath.Join(tmp, "store_b")

	// Seed an account ONLY in storeA first to verify unified RefreshQuotas("") syncs it into storeB!
	onlyA := vault.NewMultiStore([]string{storeA})
	if err := onlyA.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "stale401@example.com",
		AccessToken:  "ya29.stale_cached_tok",
		RefreshToken: "1//valid_rt_401",
		ExpiresIn:    3600,
		Expiry:       time.Now().Add(45 * time.Minute),
		Tier:         "PRO",
	}); err != nil {
		t.Fatal(err)
	}
	if err := onlyA.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "revoked_on@example.com",
		AccessToken:  "",
		RefreshToken: "1//revoked_on_rt",
		Tier:         "PRO",
	}); err != nil {
		t.Fatal(err)
	}
	if err := onlyA.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "revoked_off@example.com",
		AccessToken:  "",
		RefreshToken: "1//revoked_off_rt",
		Tier:         "PRO",
	}); err != nil {
		t.Fatal(err)
	}
	_ = onlyA.SetAccountStatus("revoked_off@example.com", "off")

	// Mock Cloud Code server rejecting ya29.stale_cached_tok with 401 and accepting ya29.fresh_401
	ccMux := http.NewServeMux()
	ccMux.HandleFunc("/v1internal:loadCodeAssist", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer ya29.fresh_401" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"cloudaicompanionProject": "proj-unified",
			"paidTier": map[string]any{
				"id":   "g1-pro-tier",
				"name": "Google AI Pro",
				"availableCredits": []map[string]any{
					{"creditType": "GOOGLE_ONE_AI", "creditAmount": "250", "minimumCreditAmountForUsage": "50"},
				},
			},
		})
	})
	ccMux.HandleFunc("/v1internal:retrieveUserQuotaSummary", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer ya29.fresh_401" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"groups": []map[string]any{
				{
					"buckets": []map[string]any{
						{"bucketId": "gemini-weekly", "remainingFraction": 0.88},
						{"bucketId": "gemini-5h", "remainingFraction": 0.77},
						{"bucketId": "3p-weekly", "remainingFraction": 0.95},
						{"bucketId": "3p-5h", "remainingFraction": 0.90},
					},
				},
			},
		})
	})
	ccSrv := httptest.NewServer(ccMux)
	defer ccSrv.Close()

	vStore := vault.NewMultiStore([]string{storeA, storeB})
	refresher := func(_ context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
		if strings.Contains(rt, "revoked") {
			return oauthflow.AuthorizedAccount{}, &oauthflow.TokenRefreshError{
				StatusCode: 400,
				Revoked:    true,
				Err:        fmt.Errorf("invalid_grant"),
			}
		}
		return oauthflow.AuthorizedAccount{
			AccessToken:  "ya29.fresh_401",
			RefreshToken: rt,
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
		}, nil
	}
	healthMon := vault.NewHealthMonitor(vStore, refresher)
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "quota_log"), ccSrv.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:     vStore,
		Config:    switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:    qs,
		Health:    healthMon,
		Refresher: refresher,
	})

	updated, err := eng.RefreshQuotas(context.Background(), "")
	if err != nil {
		t.Fatalf("RefreshQuotas failed: %v", err)
	}
	if updated != 1 {
		t.Fatalf("expected 1 healthy enabled account quota updated (401 retried), got %d", updated)
	}

	// Verify storeB received synchronized account files automatically!
	if _, statErr := os.Stat(filepath.Join(storeB, "stale401@example.com.json")); statErr != nil {
		t.Fatalf("expected RefreshQuotas to sync accounts across stores into storeB, got %v", statErr)
	}

	// Verify TokenHealth snapshot reflects refreshed stale401 AND revoked status for both ON and OFF accounts!
	hSnap := healthMon.Snapshot()
	if hSnap["stale401@example.com"].Status != vault.HealthRefreshed && hSnap["stale401@example.com"].Status != vault.HealthHealthy {
		t.Fatalf("expected stale401 health to be refreshed/healthy after 401 retry, got %+v", hSnap["stale401@example.com"])
	}
	if hSnap["revoked_on@example.com"].Status != vault.HealthRevoked {
		t.Fatalf("expected revoked_on health to be revoked, got %+v", hSnap["revoked_on@example.com"])
	}
	if hSnap["revoked_off@example.com"].Status != vault.HealthRevoked {
		t.Fatalf("expected disabled revoked_off health to also be marked revoked, got %+v", hSnap["revoked_off@example.com"])
	}
}

func TestAutoSwitch_BoundedWaitSwitchesAtStepBoundaryDuringContinuousMultiAgentRun(t *testing.T) {
	tmp := t.TempDir()
	storeDir := filepath.Join(tmp, "store")
	vStore := vault.NewMultiStore([]string{storeDir})
	for _, em := range []string{"cur@example.com", "fresh@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29." + em,
			RefreshToken: "1//rt_" + em,
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         "PRO",
		})
	}
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "")
	qs.Set(switcher.AccountQuota{Email: "fresh@example.com", Tier: "PRO", WeeklyFraction: 1.0, FiveHourFraction: 1.0})

	// Continuous autonomous background agent keeps turns > 0 indefinitely (never reaches full 6s IDLE!)
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithTurnQuerier(func(time.Time) (int, error) { return 2, nil }),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASBoundedAutoTest_%d`, time.Now().UnixNano()),
		PollInterval:    15 * time.Millisecond,
		ReleaseDebounce: 50 * time.Millisecond,
		Enabled:         true,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go gate.Run(ctx)
	time.Sleep(30 * time.Millisecond)

	snapped := false
	resumed := ""
	active := "cur@example.com"
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:           qs,
		IdleGate:         gate,
		MaxAutoWaitIdle:  90 * time.Millisecond,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		RecycleLS: func(_ context.Context, target string) (string, error) {
			active = target
			return target, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: active, MinModelFraction: 0.14, HasModelQuota: true}
		},
		CapturePreSwitch: func(context.Context) int {
			snapped = true
			return 2
		},
		OnSwitched: func(target string) {
			resumed = target
		},
	})

	res, err := eng.TriggerAutoSwitch(ctx, "quota Gemini 14.0% <= 20%")
	if err != nil {
		t.Fatalf("expected bounded auto-switch to proceed cleanly instead of hanging forever, got %v", err)
	}
	if res.ToEmail != "fresh@example.com" || !snapped || resumed != "fresh@example.com" {
		t.Fatalf("expected switch to fresh@example.com with snapshot & resume during continuous multi-agent run, got res=%+v snapped=%v resumed=%q", res, snapped, resumed)
	}
}

func TestAdaptiveMultiAgentSwitch_HeadroomAndSubagentCompletionPriority(t *testing.T) {
	cfg := switcher.DefaultConfig() // QuotaThreshold = 0.20

	// 1. Single agent (1 root, 0 subagents): threshold stays 20%, generous 30s idle wait
	plan1 := switcher.ComputeAdaptiveSwitchPlan(cfg, 1, 0, 0.19)
	if plan1.EffectiveThreshold < 0.199 || plan1.EffectiveThreshold > 0.201 || plan1.MaxIdleWait < 25*time.Second {
		t.Fatalf("expected single-agent threshold=0.20 and wait>=25s, got %+v", plan1)
	}

	// 2. Heavy parallel workload (3 root agents + 2 subagents): proactive threshold increases above 25% so switch begins early!
	planHeavy := switcher.ComputeAdaptiveSwitchPlan(cfg, 3, 2, 0.24)
	if planHeavy.EffectiveThreshold < 0.26 {
		t.Fatalf("expected heavy concurrency (3 agents + 2 subagents) to raise proactive threshold >= 26%%, got %+v", planHeavy)
	}
	_, reasonHeavy := switcher.EvaluateAutoSwitchTriggerWithCounts(&idlegate.UserQuotaCreditsSummary{
		Email:               "cur@example.com",
		ActiveModelPool:     "gemini",
		ActiveModelFraction: 0.24,
		HasActiveModelQuota: true,
		GeminiMinFraction:   0.24,
		HasGeminiQuota:      true,
	}, switcher.AccountQuota{}, false, cfg, false, 3, 2)
	if reasonHeavy == "" {
		t.Fatal("expected 24% quota under 3 agents + 2 subagents to trigger proactive adaptive switch")
	}

	// 3. Subagent completion priority: while root agent loops continuously, switcher waits for ActiveSubagentCount -> 0 before cutting LS!
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"cur@example.com", "fresh@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "ya29." + em, RefreshToken: "1//rt_" + em, ExpiresIn: 3600, Expiry: time.Now().Add(time.Hour), Tier: "PRO",
		})
	}
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "")
	qs.Set(switcher.AccountQuota{Email: "fresh@example.com", Tier: "PRO", WeeklyFraction: 1.0, FiveHourFraction: 1.0})

	var mu sync.Mutex
	subagentsRunning := 2
	subagentsAtRecycle := -1
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			defer mu.Unlock()
			return 2, subagentsRunning, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASSubagentPriorityTest_%d`, time.Now().UnixNano()),
		PollInterval:    15 * time.Millisecond,
		ReleaseDebounce: 40 * time.Millisecond,
		Enabled:         true,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go gate.Run(ctx)
	time.Sleep(25 * time.Millisecond)

	// Subagents finish after 90ms while 2 root agents keep running continuously!
	go func() {
		time.Sleep(90 * time.Millisecond)
		mu.Lock()
		subagentsRunning = 0
		mu.Unlock()
	}()

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:           qs,
		IdleGate:         gate,
		MaxAutoWaitIdle:  40 * time.Millisecond,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		RecycleLS: func(_ context.Context, target string) (string, error) {
			mu.Lock()
			subagentsAtRecycle = subagentsRunning
			mu.Unlock()
			return target, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "cur@example.com", MinModelFraction: 0.16, HasModelQuota: true, ActiveModelFraction: 0.16, HasActiveModelQuota: true}
		},
	})

	res, err := eng.TriggerAutoSwitch(ctx, "adaptive multi-agent")
	if err != nil || res.ToEmail != "fresh@example.com" {
		t.Fatalf("expected adaptive switch to fresh@example.com, got res=%+v err=%v", res, err)
	}
	if subagentsAtRecycle != 0 {
		t.Fatalf("expected switcher to wait until ActiveSubagentCount==0 before recycling LS, got subagents=%d", subagentsAtRecycle)
	}
}

func TestEngine_HotSwapInRAMSkipsRecycleAndPromptInjection(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{tmp})
	for _, em := range []string{"cur@example.com", "next@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29.ok-" + em,
			RefreshToken: "1//ok-" + em,
			Expiry:       time.Now().Add(50 * time.Minute),
			Tier:         "PRO",
		}); err != nil {
			t.Fatal(err)
		}
	}

	recycleCalls := 0
	promptSnapCalls := 0
	normalResumeCalls := 0
	hotSwapMonitorCalls := 0

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:           switcher.NewQuotaStore(tmp, ""),
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			return target, true, nil
		},
		RecycleLSWithReassert: func(_ context.Context, target string, _ func() error) (string, error) {
			recycleCalls++
			return target, nil
		},
		CapturePreSwitch: func(context.Context) int {
			promptSnapCalls++
			return 2
		},
		OnSwitched: func(string) {
			normalResumeCalls++
		},
		OnHotSwitched: func(string) {
			hotSwapMonitorCalls++
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "cur@example.com"}
		},
	})

	res, err := eng.SwitchManual(context.Background(), "next@example.com")
	if err != nil {
		t.Fatalf("SwitchManual via HotSwap failed: %v", err)
	}
	if !res.HotSwapped || res.ToEmail != "next@example.com" {
		t.Fatalf("expected HotSwapped=true to next@example.com, got %+v", res)
	}
	if recycleCalls != 0 {
		t.Fatalf("expected 0 KILL_LS recycleCalls when RAM HotSwap succeeded, got %d", recycleCalls)
	}
	if promptSnapCalls != 0 || normalResumeCalls != 0 {
		t.Fatalf("expected 0 pre-switch snapshots / prompt injections on clean RAM HotSwap, got snap=%d resume=%d", promptSnapCalls, normalResumeCalls)
	}
	if hotSwapMonitorCalls != 1 {
		t.Fatalf("expected 1 OnHotSwitched monitor call, got %d", hotSwapMonitorCalls)
	}
}

func TestRankCandidatesForPoolAndModels_PrioritizesCohortCompatibleAccounts(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{tmp})
	for _, em := range []string{"cur@example.com", "acc9727@example.com", "accccbd@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29.ok-" + em,
			RefreshToken: "1//ok-" + em,
			Expiry:       time.Now().Add(50 * time.Minute),
			Tier:         "PRO",
		}); err != nil {
			t.Fatal(err)
		}
	}

	qs := switcher.NewQuotaStore(tmp, "")
	// acc9727 has higher raw quota (95%), but rejected MODEL_PLACEHOLDER_M427; accccbd (80%) supports M427!
	qs.Set(switcher.AccountQuota{
		Email:            "acc9727@example.com",
		Tier:             "PRO",
		WeeklyFraction:   0.95,
		FiveHourFraction: 0.95,
	})
	qs.RecordUnsupportedModel("acc9727@example.com", "MODEL_PLACEHOLDER_M427")
	qs.Set(switcher.AccountQuota{
		Email:            "accccbd@example.com",
		Tier:             "PRO",
		WeeklyFraction:   0.80,
		FiveHourFraction: 0.80,
		SupportedModels:  []string{"MODEL_PLACEHOLDER_M427", "MODEL_PLACEHOLDER_M525"},
	})

	// Verify persistence across SaveToDisk + HydrateFromDisk
	if err := qs.SaveToDisk(); err != nil {
		t.Fatal(err)
	}
	qsReloaded := switcher.NewQuotaStore(tmp, "")
	qsReloaded.HydrateFromDisk()

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:           qsReloaded,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "cur@example.com", MinModelFraction: 0.12, HasModelQuota: true}
		},
		QueryActiveModels: func() []string {
			return []string{"MODEL_PLACEHOLDER_M427"}
		},
	})

	res, err := eng.TriggerAutoSwitch(context.Background(), "cohort-aware switch")
	if err != nil {
		t.Fatalf("TriggerAutoSwitch failed: %v", err)
	}
	if res.ToEmail != "accccbd@example.com" {
		t.Fatalf("expected cohort-compatible acccccbd@example.com prioritized over M427-incompatible acc9727@example.com, got %q", res.ToEmail)
	}
}

func TestEngine_AntiTokenDriftHealsRAMWithoutRedundantSwitch(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{tmp})
	for _, em := range []string{"stale@example.com", "pinned@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29.tok-" + em,
			RefreshToken: "1//rt-" + em,
			Expiry:       time.Now().Add(50 * time.Minute),
			Tier:         "PRO",
		})
	}

	var mu sync.Mutex
	ramEmail := "stale@example.com"
	wincredToken := ""
	wincredEmail := ""
	preLogoutCalls := 0
	hotSwapCalls := 0
	hotSwitchRescueCalls := 0

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:  vStore,
		Config: switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas: switcher.NewQuotaStore(tmp, ""),
		PreSwapLogoutLS: func(_ context.Context) {
			mu.Lock()
			preLogoutCalls++
			mu.Unlock()
		},
		WriteCredentials: func(c vault.StoredCredential) error {
			mu.Lock()
			wincredToken = c.AccessToken
			wincredEmail = c.Email
			mu.Unlock()
			return nil
		},
		ReadStoredAccessToken: func() string {
			mu.Lock()
			defer mu.Unlock()
			return wincredToken
		},
		ReadStoredEmail: func() string {
			mu.Lock()
			defer mu.Unlock()
			return wincredEmail
		},
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			hotSwapCalls++
			ramEmail = target
			mu.Unlock()
			return target, true, nil
		},
		OnHotSwitched: func(_ string) {
			mu.Lock()
			hotSwitchRescueCalls++
			mu.Unlock()
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			em := ramEmail
			mu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{Email: em, MinModelFraction: 0.80, HasModelQuota: true}
		},
	})

	// 1. Switch pins pinned@example.com in WinCred & RAM via zero-logout atomic HotSwap (no up-front AuthLogoutRPC blackout)
	if _, err := eng.SwitchManual(context.Background(), "pinned@example.com"); err != nil {
		t.Fatal(err)
	}
	if preLogoutCalls != 0 {
		t.Fatalf("expected zero-logout atomic HotSwap to skip PreSwapLogoutLS when direct sync succeeds, got %d", preLogoutCalls)
	}

	// 2. Simulate background RefreshQuotas rotating pinned@example.com's access_token in Store (reproducing 18:43:43 -> 18:44:54!)
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "pinned@example.com",
		AccessToken:  "ya29.ROTATED-IN-STORE-ONLY",
		RefreshToken: "1//rt-pinned@example.com",
		Expiry:       time.Now().Add(59 * time.Minute),
		Tier:         "PRO",
	})

	// 3. Simulate minute-55 onTokenRefreshed callback mutating RAM back to stale@example.com while WinCred still holds pinned@example.com
	mu.Lock()
	ramEmail = "stale@example.com"
	mu.Unlock()

	healed := eng.ReconcilePinnedAccount(context.Background(), "stale@example.com")
	if !healed {
		t.Fatal("expected ReconcilePinnedAccount to detect and heal RAM token drift even after Store access_token rotation")
	}
	mu.Lock()
	gotRAM := ramEmail
	gotCalls := hotSwapCalls
	gotRescues := hotSwitchRescueCalls
	gotLogouts := preLogoutCalls
	mu.Unlock()
	if gotRAM != "pinned@example.com" || gotCalls != 2 || gotRescues != 2 || gotLogouts != 1 {
		t.Fatalf("expected RAM healed back to pinned@example.com with drift-only PreSwapLogout+HotSwap+OnHotSwitched rescue, got ram=%q calls=%d rescues=%d logouts=%d",
			gotRAM, gotCalls, gotRescues, gotLogouts)
	}
}

func TestRefreshQuotas_ParallelPoolAndSingleflight(t *testing.T) {
	var mu sync.Mutex
	quotaCalls := 0
	refreshTokenCalls := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(65 * time.Millisecond)
		auth := r.Header.Get("Authorization")
		// Simulate acc-00 returning HTTP 401 on its initial cached token before refresh
		if strings.Contains(auth, "stale-401") {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		switch r.URL.Path {
		case "/v1internal:loadCodeAssist":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier": map[string]any{
					"id":   "g1-pro-tier",
					"name": "Google AI Pro",
					"availableCredits": []any{
						map[string]any{"creditType": "GOOGLE_ONE_AI", "creditAmount": "200", "minimumCreditAmountForUsage": "50"},
					},
				},
			})
		case "/v1internal:retrieveUserQuotaSummary":
			if !strings.Contains(r.Header.Get("User-Agent"), "aidev_client") || !strings.Contains(r.Header.Get("User-Agent"), "cl=1003475615") {
				http.Error(w, "missing aidev_client cl=1003475615 User-Agent", http.StatusBadRequest)
				return
			}
			mu.Lock()
			quotaCalls++
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"buckets": []any{
					map[string]any{"bucketId": "gemini-weekly", "remainingFraction": 0.85},
					map[string]any{"bucketId": "gemini-5h", "remainingFraction": 0.90},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	storeDir := filepath.Join(tmp, "store")
	qlogDir := filepath.Join(tmp, "qlog")
	vStore := vault.NewMultiStore([]string{storeDir})

	const totalAccs = 16
	for i := 0; i < totalAccs; i++ {
		em := fmt.Sprintf("acc-%02d@example.com", i)
		tok := fmt.Sprintf("ya29.ok-%02d", i)
		if i == 0 {
			tok = "ya29.stale-401"
		}
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  tok,
			RefreshToken: fmt.Sprintf("1//rt-%02d", i),
			Expiry:       time.Now().Add(45 * time.Minute),
			Tier:         "PRO",
			ProjectID:    "aicode-consumers",
		}); err != nil {
			t.Fatal(err)
		}
	}

	qs := switcher.NewQuotaStore(qlogDir, srv.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "acc-05@example.com"}
		},
		Refresher: func(_ context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			mu.Lock()
			refreshTokenCalls++
			mu.Unlock()
			return oauthflow.AuthorizedAccount{
				AccessToken:  "ya29.fresh-" + rt,
				RefreshToken: rt,
				ExpiresIn:    3600,
				Expiry:       time.Now().Add(time.Hour),
			}, nil
		},
	})

	start := time.Now()
	var wg sync.WaitGroup
	var u1, u2 int
	var e1, e2 error
	seenTotal := 0

	wg.Add(2)
	go func() {
		defer wg.Done()
		u1, e1 = eng.RefreshQuotas(context.Background(), "")
	}()
	go func() {
		defer wg.Done()
		time.Sleep(25 * time.Millisecond)
		st := eng.Status()
		mu.Lock()
		seenTotal = st.RefreshTotal
		mu.Unlock()
		u2, e2 = eng.RefreshQuotas(context.Background(), "")
	}()
	wg.Wait()
	elapsed := time.Since(start)

	if e1 != nil || e2 != nil || u1 != totalAccs || u2 != totalAccs {
		t.Fatalf("expected both coalesced RefreshQuotas calls to return %d, got u1=%d(%v) u2=%d(%v)", totalAccs, u1, e1, u2, e2)
	}
	// Sequential 16 * 130ms + 15 * 350ms = ~7.3s; 8-worker parallel pool + concurrent RPCs finishes in ~200-350ms!
	if elapsed > 650*time.Millisecond {
		t.Fatalf("expected 16-account parallel refresh to finish in <650ms, took %v", elapsed)
	}
	mu.Lock()
	gotQCalls := quotaCalls
	gotRefCalls := refreshTokenCalls
	gotSeenTotal := seenTotal
	mu.Unlock()

	if gotSeenTotal != totalAccs {
		t.Fatalf("expected Status().RefreshTotal=%d while in-flight, got %d", totalAccs, gotSeenTotal)
	}
	if gotRefCalls != 1 {
		t.Fatalf("expected exactly 1 token refresh for the single 401 account, got %d", gotRefCalls)
	}
	// 16 accounts + at most 1 retry for acc-00 after 401 == <= 17 (proving singleflight coalesced the 2nd batch!)
	if gotQCalls > totalAccs+1 {
		t.Fatalf("expected singleflight to prevent duplicate batch quota calls (<=%d), got %d", totalAccs+1, gotQCalls)
	}

	reloaded := switcher.NewQuotaStore(qlogDir, srv.URL)
	if n := reloaded.HydrateFromDisk(); n != totalAccs {
		t.Fatalf("expected %d accounts persisted to disk once at batch completion, got %d", totalAccs, n)
	}
}

func TestNormalizeActiveResetTime_AndFetchFiltering(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	// 1. Consumed 5h bucket (< 100%) keeps exact resetTime
	got := switcher.NormalizeActiveResetTime("2026-12-01T04:01:52Z", 0.82, "5h", now, true)
	if got != "2026-12-01T04:01:52Z" {
		t.Fatalf("expected consumed 5h resetTime to be preserved, got %q", got)
	}

	// 2. Untouched 100% 5h bucket with synthetic now+5h placeholder is cleared to ""
	got = switcher.NormalizeActiveResetTime("2026-12-01T05:00:00Z", 1.0, "5h", now, false)
	if got != "" {
		t.Fatalf("expected untouched 100%% 5h synthetic now+5h resetTime to be cleared, got %q", got)
	}

	// 3. Untouched 100% weekly bucket with synthetic now+7d placeholder is cleared to ""
	got = switcher.NormalizeActiveResetTime("2026-12-08T00:00:00Z", 1.0, "weekly", now, false)
	if got != "" {
		t.Fatalf("expected untouched 100%% weekly synthetic now+7d resetTime to be cleared, got %q", got)
	}

	// 4. Open weekly cycle anchored to an earlier start (1d 12h left) at rounded 100% is preserved!
	got = switcher.NormalizeActiveResetTime("2026-12-02T12:00:00Z", 1.0, "weekly", now, false)
	if got != "2026-12-02T12:00:00Z" {
		t.Fatalf("expected anchored open weekly resetTime (1d12h left) to be preserved, got %q", got)
	}
}

func TestRefreshExpiredResetBuckets_AutoRollover(t *testing.T) {
	var mu sync.Mutex
	quotaFetches := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1internal:loadCodeAssist":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		case "/v1internal:retrieveUserQuotaSummary":
			if !strings.Contains(r.Header.Get("User-Agent"), "aidev_client") || !strings.Contains(r.Header.Get("User-Agent"), "cl=1003475615") {
				http.Error(w, "missing aidev_client cl=1003475615 User-Agent", http.StatusBadRequest)
				return
			}
			mu.Lock()
			quotaFetches++
			mu.Unlock()
			nowUTC := time.Now().UTC()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []any{
					map[string]any{
						"displayName": "Gemini Models",
						"buckets": []any{
							map[string]any{
								"bucketId":          "gemini-weekly",
								"window":            "weekly",
								"remainingFraction": 0.75,
								"resetTime":         nowUTC.Add(48 * time.Hour).Format(time.RFC3339),
								"description":       "You have used some of your weekly limit.",
							},
							map[string]any{
								"bucketId":          "gemini-5h",
								"window":            "5h",
								"remainingFraction": 1.0,
								"resetTime":         nowUTC.Add(5 * time.Hour).Format(time.RFC3339),
							},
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
	em := "rollover@example.com"
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        em,
		AccessToken:  "ya29.valid",
		RefreshToken: "1//rt-valid",
		Expiry:       time.Now().Add(time.Hour),
		Tier:         "PRO",
		ProjectID:    "aicode-consumers",
	}); err != nil {
		t.Fatal(err)
	}

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), srv.URL)
	// Seed an account whose 5h bucket was at 18% and whose resetTime passed 5 seconds ago
	qs.Set(switcher.AccountQuota{
		Email:            em,
		Tier:             "PRO",
		WeeklyFraction:   0.75,
		WeeklyReset:      time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339),
		FiveHourFraction: 0.18,
		FiveHourReset:    time.Now().UTC().Add(-5 * time.Second).Format(time.RFC3339),
		MinModelFraction: 0.18,
		LastUpdated:      time.Now().UTC().Add(-10 * time.Minute),
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:              vStore,
		Config:             switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:             qs,
		WriteCredentials:   func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary { return nil },
	})

	refreshed := eng.RefreshExpiredResetBuckets(context.Background())
	if refreshed != 1 {
		t.Fatalf("expected 1 expired-bucket account auto-refreshed, got %d", refreshed)
	}
	updatedQ, ok := qs.Get(em)
	if !ok || updatedQ.FiveHourFraction < 0.999 {
		t.Fatalf("expected 5h fraction restored to 1.0 after auto-rollover, got %+v", updatedQ)
	}
	if updatedQ.FiveHourReset != "" {
		t.Fatalf("expected restored 100%% 5h synthetic resetTime to be cleared to empty, got %q", updatedQ.FiveHourReset)
	}

	// Immediate second check within 45s cooldown should be a no-op (0 calls)
	if again := eng.RefreshExpiredResetBuckets(context.Background()); again != 0 {
		t.Fatalf("expected 0 refreshes within cooldown window & after reset cleared, got %d", again)
	}
}

func TestSmartBurnRate_PrioritizesExpiringCohortAndAvoids5hPingPong(t *testing.T) {
	now := time.Now().UTC()
	creds := []vault.StoredCredential{
		{Email: "active@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt0"},
		{Email: "cohort-6d@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt1"},
		{Email: "cohort-3d@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt2"},
		{Email: "pristine-untouched@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt3"},
		{Email: "thin-5h-nap@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt4"},
		{Email: "expiring-5h-harvest@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt5"},
	}
	quotas := map[string]switcher.AccountQuota{
		"active@example.com": {
			Email: "active@example.com", Tier: "PRO",
			WeeklyFraction: 0.15, FiveHourFraction: 0.15,
			WeeklyReset: now.Add(72 * time.Hour).Format(time.RFC3339),
		},
		// 75% left over 6.2 days (~12.1%/day) — should NOT beat 3-day cohort!
		"cohort-6d@example.com": {
			Email: "cohort-6d@example.com", Tier: "PRO",
			WeeklyFraction: 0.75, FiveHourFraction: 1.0,
			WeeklyReset: now.Add(148 * time.Hour).Format(time.RFC3339),
		},
		// 67% left over 3.1 days (~21.6%/day) — high burn urgency!
		"cohort-3d@example.com": {
			Email: "cohort-3d@example.com", Tier: "PRO",
			WeeklyFraction: 0.67, FiveHourFraction: 1.0,
			WeeklyReset: now.Add(74 * time.Hour).Format(time.RFC3339),
		},
		// 100% untouched (clock not started -> 168h, conserved below 21.6%/day!)
		"pristine-untouched@example.com": {
			Email: "pristine-untouched@example.com", Tier: "PRO",
			WeeklyFraction: 1.0, FiveHourFraction: 1.0,
		},
		// High weekly urgency (70% / 3d), BUT 5h tank is thin (23%, resets in 3h) -> rests in lower runway tier to avoid ping-pong!
		"thin-5h-nap@example.com": {
			Email: "thin-5h-nap@example.com", Tier: "PRO",
			WeeklyFraction: 0.70, FiveHourFraction: 0.23,
			WeeklyReset:   now.Add(72 * time.Hour).Format(time.RFC3339),
			FiveHourReset: now.Add(3 * time.Hour).Format(time.RFC3339),
		},
		// 60% over 3.2d (~18.8%/day) PLUS 5h=60% resetting in 20 minutes -> gets 5h harvest bonus to burn free 5h quota right before reset!
		"expiring-5h-harvest@example.com": {
			Email: "expiring-5h-harvest@example.com", Tier: "PRO",
			WeeklyFraction: 0.60, FiveHourFraction: 0.60,
			WeeklyReset:   now.Add(76 * time.Hour).Format(time.RFC3339),
			FiveHourReset: now.Add(20 * time.Minute).Format(time.RFC3339),
		},
	}

	cfg := switcher.DefaultConfig()
	if !cfg.SmartBurnRate || !cfg.LastMileDrain {
		t.Fatalf("expected DefaultConfig to enable SmartBurnRate and LastMileDrain by default: %+v", cfg)
	}

	ranked := switcher.RankCandidates(creds, quotas, nil, "active@example.com", cfg)
	if len(ranked) != 5 {
		t.Fatalf("expected 5 eligible candidates, got %d", len(ranked))
	}

	// Expected order:
	// 1. expiring-5h-harvest (~18.8%/day + ~6.7 5h-expiry bonus => ~24+)
	// 2. cohort-3d (~21.7%/day)
	// 3. pristine-untouched (14.3%/day * 0.92 seal conservation => ~13.1)
	// 4. cohort-6d (~12.1%/day)
	// 5. thin-5h-nap (RunwayTier=0 because 5h=23% < 32% entry floor)
	wantOrder := []string{
		"expiring-5h-harvest@example.com",
		"cohort-3d@example.com",
		"pristine-untouched@example.com",
		"cohort-6d@example.com",
		"thin-5h-nap@example.com",
	}
	for i, want := range wantOrder {
		if ranked[i].Email != want {
			t.Fatalf("SmartBurnRate rank[%d] = %s (score=%.2f hint=%q), want %s", i, ranked[i].Email, ranked[i].SmartScore, ranked[i].PriorityHint, want)
		}
	}
	if ranked[1].BurnRatePctPerDay < 19.0 || ranked[1].PriorityHint == "" {
		t.Fatalf("expected cohort-3d to populate BurnRatePctPerDay (>19) and PriorityHint, got %.2f / %q", ranked[1].BurnRatePctPerDay, ranked[1].PriorityHint)
	}
}

func TestSmartBurnRate_HardeningEdgeCases(t *testing.T) {
	now := time.Now().UTC()
	cfg := switcher.DefaultConfig() // QuotaThreshold = 0.20, SmartBurnRate = true, LastMileDrain = true

	// Part A: Anti-ping-pong against thin Weekly runway (21% wk / 18h left -> only 1% session runway!)
	// and thin Last-Mile 5h (3h left, wk=30%, 5h=8.5% -> only 2.5% runway above 6% floor!)
	creds := []vault.StoredCredential{
		{Email: "active@example.com", Tier: "PRO", Status: "on", RefreshToken: "r0"},
		{Email: "trap-21wk@example.com", Tier: "PRO", Status: "on", RefreshToken: "r1"},
		{Email: "trap-lastmile-8pct5h@example.com", Tier: "PRO", Status: "on", RefreshToken: "r2"},
		{Email: "healthy-3d@example.com", Tier: "PRO", Status: "on", RefreshToken: "r3"},
	}
	quotas := map[string]switcher.AccountQuota{
		"active@example.com": {Email: "active@example.com", WeeklyFraction: 0.10, FiveHourFraction: 0.10},
		"trap-21wk@example.com": {
			Email: "trap-21wk@example.com", Tier: "PRO",
			WeeklyFraction: 0.21, FiveHourFraction: 1.0,
			WeeklyReset: now.Add(18 * time.Hour).Format(time.RFC3339),
		},
		"trap-lastmile-8pct5h@example.com": {
			Email: "trap-lastmile-8pct5h@example.com", Tier: "PRO",
			WeeklyFraction: 0.30, FiveHourFraction: 0.085,
			WeeklyReset:   now.Add(3 * time.Hour).Format(time.RFC3339),
			FiveHourReset: now.Add(2 * time.Hour).Format(time.RFC3339),
		},
		"healthy-3d@example.com": {
			Email: "healthy-3d@example.com", Tier: "PRO",
			WeeklyFraction: 0.67, FiveHourFraction: 1.0,
			HasClaudeQuota: true,
			WeeklyReset:    now.Add(74 * time.Hour).Format(time.RFC3339),
		},
	}

	ranked := switcher.RankCandidates(creds, quotas, nil, "active@example.com", cfg)
	if len(ranked) == 0 || ranked[0].Email != "healthy-3d@example.com" {
		t.Fatalf("expected healthy-3d to rank #1 ahead of 1%%-runway and 8.5%%-5h traps, got %+v", ranked)
	}
	if !ranked[0].HasClaudeQuota {
		t.Fatalf("expected HasClaudeQuota to be preserved on Candidate")
	}
	for _, c := range ranked {
		if c.Email == "trap-lastmile-8pct5h@example.com" {
			t.Fatalf("expected trap-lastmile-8pct5h (5h=8.5%% < 12%% min floor) NOT to be unlocked into primary eligible list")
		}
	}

	// Part B: Fallback bottleneck scaling when all accounts are < 20% threshold:
	// (18% wk, 19% 5h) MUST beat (18% wk, 3% 5h with sooner reset)!
	fbCreds := []vault.StoredCredential{
		{Email: "active@example.com", Tier: "PRO", Status: "on", RefreshToken: "f0"},
		{Email: "choked-3pct5h@example.com", Tier: "PRO", Status: "on", RefreshToken: "f1"},
		{Email: "usable-19pct5h@example.com", Tier: "PRO", Status: "on", RefreshToken: "f2"},
	}
	fbQuotas := map[string]switcher.AccountQuota{
		"active@example.com":         {Email: "active@example.com", WeeklyFraction: 0.02, FiveHourFraction: 0.02},
		"choked-3pct5h@example.com":  {Email: "choked-3pct5h@example.com", WeeklyFraction: 0.18, FiveHourFraction: 0.03, WeeklyReset: now.Add(12 * time.Hour).Format(time.RFC3339)},
		"usable-19pct5h@example.com": {Email: "usable-19pct5h@example.com", WeeklyFraction: 0.18, FiveHourFraction: 0.19, WeeklyReset: now.Add(36 * time.Hour).Format(time.RFC3339)},
	}
	fbRanked := switcher.RankCandidates(fbCreds, fbQuotas, nil, "active@example.com", cfg)
	if len(fbRanked) != 2 || fbRanked[0].Email != "usable-19pct5h@example.com" {
		t.Fatalf("expected fallback to pick usable-19pct5h ahead of choked-3pct5h, got %+v", fbRanked)
	}

	// Part C: PoolModeBoth takes max urgency across Gemini & Claude while enforcing min runway across both
	bothCfg := cfg
	bothCfg.QuotaPoolMode = switcher.PoolModeBoth
	bCreds := []vault.StoredCredential{
		{Email: "active@example.com", Tier: "PRO", Status: "on", RefreshToken: "b0"},
		{Email: "gem-6d-claude-pristine@example.com", Tier: "PRO", Status: "on", RefreshToken: "b1"},
		{Email: "gem-2d-urgent-claude-68@example.com", Tier: "PRO", Status: "on", RefreshToken: "b2"},
	}
	bQuotas := map[string]switcher.AccountQuota{
		"active@example.com": {Email: "active@example.com", WeeklyFraction: 0.05, FiveHourFraction: 0.05, ClaudeWeeklyFraction: 0.05, ClaudeFiveHourFraction: 0.05, HasClaudeQuota: true},
		"gem-6d-claude-pristine@example.com": {
			Email: "gem-6d-claude-pristine@example.com", WeeklyFraction: 0.72, FiveHourFraction: 1.0,
			WeeklyReset:          now.Add(148 * time.Hour).Format(time.RFC3339),
			ClaudeWeeklyFraction: 1.0, ClaudeFiveHourFraction: 1.0, HasClaudeQuota: true,
		},
		"gem-2d-urgent-claude-68@example.com": {
			Email: "gem-2d-urgent-claude-68@example.com", WeeklyFraction: 0.70, FiveHourFraction: 1.0,
			WeeklyReset:          now.Add(48 * time.Hour).Format(time.RFC3339),
			ClaudeWeeklyFraction: 0.68, ClaudeFiveHourFraction: 1.0, HasClaudeQuota: true,
		},
	}
	bRanked := switcher.RankCandidates(bCreds, bQuotas, nil, "active@example.com", bothCfg)
	if len(bRanked) != 2 || bRanked[0].Email != "gem-2d-urgent-claude-68@example.com" {
		t.Fatalf("expected PoolModeBoth to capture 2-day Gemini urgency (not hide it behind 68%% untouched Claude), got %+v", bRanked)
	}
}

func TestLastMileDrain_SubagentHeadroomAndProactiveRescue(t *testing.T) {
	now := time.Now().UTC()
	cfg := switcher.DefaultConfig() // QuotaThreshold = 0.20, SmartBurnRate = true, LastMileDrain = true

	// 1. Full multi-subagent headroom preserved during Last-Mile Drain:
	// 1 root agent + 3 subagents => extraHeadroom = 3 * 0.02 = 0.06 => drainFloor = 0.06 + 0.06 = 0.12 (12%)!
	qLastMile := switcher.AccountQuota{
		Email:            "multi-sub@example.com",
		ProjectID:        "aicode-consumers",
		WeeklyFraction:   0.105,
		FiveHourFraction: 0.80,
		WeeklyReset:      now.Add(3 * time.Hour).Format(time.RFC3339),
	}
	// Single agent at 10.5% does NOT switch yet (10.5% > 6%):
	if _, r1 := switcher.EvaluateAutoSwitchTriggerWithCounts(nil, qLastMile, true, cfg, false, 1, 0); r1 != "" {
		t.Fatalf("expected single agent at 10.5%% in Last-Mile to keep draining, got %q", r1)
	}
	// 1 root + 3 subagents at 10.5% DOES switch safely (10.5% <= 12.0% full subagent cushion!):
	if _, rMulti := switcher.EvaluateAutoSwitchTriggerWithCounts(nil, qLastMile, true, cfg, false, 1, 3); rMulti == "" {
		t.Fatalf("expected 1 root + 3 subagents at 10.5%% (<= 12%% Last-Mile multi-agent cushion) to trigger safe switch!")
	}

	// 2. Proactive Last-Mile Rescue detects expiring <6h background candidate while sitting on a 6-day active account!
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, acc := range []vault.AccountInput{
		{Email: "long-6d@example.com", AccessToken: "t1", RefreshToken: "r1", Expiry: now.Add(time.Hour), Tier: "PRO"},
		{Email: "dying-4h@example.com", AccessToken: "t2", RefreshToken: "r2", Expiry: now.Add(time.Hour), Tier: "PRO"},
	} {
		if err := vStore.SaveAuthenticatedAccount(acc); err != nil {
			t.Fatal(err)
		}
	}
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{
		Email: "long-6d@example.com", Tier: "PRO",
		WeeklyFraction: 0.75, FiveHourFraction: 0.90,
		WeeklyReset: now.Add(144 * time.Hour).Format(time.RFC3339),
	})
	qs.Set(switcher.AccountQuota{
		Email: "dying-4h@example.com", Tier: "PRO",
		WeeklyFraction: 0.42, FiveHourFraction: 1.0,
		WeeklyReset: now.Add(4 * time.Hour).Format(time.RFC3339),
	})
	cs := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:              vStore,
		Config:             cs,
		Quotas:             qs,
		WriteCredentials:   func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary { return nil },
	})

	activeQ, _ := qs.Get("long-6d@example.com")
	cand, ok := eng.FindProactiveLastMileRescueCandidate("long-6d@example.com", switcher.PoolModeGemini, activeQ, now)
	if !ok || cand.Email != "dying-4h@example.com" {
		t.Fatalf("expected FindProactiveLastMileRescueCandidate to select dying-4h@example.com, got ok=%v cand=%+v", ok, cand)
	}

	// Once switched onto dying-4h@example.com (which is already in Last-Mile), rescue MUST return false (no oscillation!)
	dyingQ, _ := qs.Get("dying-4h@example.com")
	if _, ok2 := eng.FindProactiveLastMileRescueCandidate("dying-4h@example.com", switcher.PoolModeGemini, dyingQ, now); ok2 {
		t.Fatalf("expected FindProactiveLastMileRescueCandidate to return false when active account is already in Last-Mile")
	}
}

func TestFetchAccountQuota_RetriesWhenGeminiGroupOmittedAndDisplaysTrueBurnRate(t *testing.T) {
	var mu sync.Mutex
	summaryAttempts := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1internal:loadCodeAssist":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		case "/v1internal:retrieveUserQuotaSummary":
			if !strings.Contains(r.Header.Get("User-Agent"), "aidev_client") || !strings.Contains(r.Header.Get("User-Agent"), "cl=1003475615") {
				http.Error(w, "missing aidev_client cl=1003475615 User-Agent", http.StatusBadRequest)
				return
			}
			mu.Lock()
			summaryAttempts++
			attempt := summaryAttempts
			mu.Unlock()
			// Simulate Google intermittently omitting the "Gemini Models" group on attempt #1 under burst load!
			if attempt == 1 {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"groups": []any{
						map[string]any{
							"displayName": "Claude and GPT models",
							"buckets": []any{
								map[string]any{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 1.0},
								map[string]any{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 1.0},
							},
						},
					},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []any{
					map[string]any{
						"displayName": "Gemini Models",
						"buckets": []any{
							map[string]any{
								"bucketId":          "gemini-weekly",
								"window":            "weekly",
								"remainingFraction": 0.66,
								"resetTime":         time.Now().UTC().Add(72 * time.Hour).Format(time.RFC3339),
								"description":       "You have used some of your weekly limit.",
							},
							map[string]any{
								"bucketId":          "gemini-5h",
								"window":            "5h",
								"remainingFraction": 1.0,
								// Simulate 5h reset boundary rolled over 20m ago (4h40m remaining, no description)
								"resetTime": time.Now().UTC().Add(4*time.Hour + 40*time.Minute).Format(time.RFC3339),
							},
						},
					},
					map[string]any{
						"displayName": "Claude and GPT models",
						"buckets": []any{
							map[string]any{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 1.0},
							map[string]any{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 1.0},
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	qs := switcher.NewQuotaStore(t.TempDir(), srv.URL)
	got, err := qs.FetchAccountQuota(context.Background(), vault.StoredCredential{
		Email:       "partial@example.com",
		AccessToken: "ya29.valid",
		Expiry:      time.Now().Add(time.Hour),
		Tier:        "PRO",
		ProjectID:   "aicode-consumers",
	}, nil)
	if err != nil {
		t.Fatalf("FetchAccountQuota failed: %v", err)
	}
	if math.Abs(got.WeeklyFraction-0.66) > 1e-4 {
		t.Fatalf("expected retry to recover real Gemini WeeklyFraction=0.66 instead of fake 1.0, got %.4f (attempts=%d)", got.WeeklyFraction, summaryAttempts)
	}
	if got.FiveHourReset != "" {
		t.Fatalf("expected untouched 100%% 5h bucket (no usage description, 4h40m boundary) to clear FiveHourReset, got %q", got.FiveHourReset)
	}

	// Also verify displayed BurnRatePctPerDay equals true 66% / 3.0d = 22.0%/day (not 20.0% after subtracting 6% floor!)
	views := switcher.BuildAccountViews([]vault.StoredCredential{{Email: "partial@example.com", Tier: "PRO", Status: "on"}}, qs.Snapshot(), nil, "", switcher.DefaultConfig())
	if len(views) != 1 || math.Abs(views[0].BurnRatePctPerDay-22.0) > 0.3 {
		t.Fatalf("expected displayed BurnRatePctPerDay ~22.0%%/day (66%%/3d), got %+v", views)
	}
}

func TestSwitcher_DisableActiveAccountEvacuatesAndBlocksManualSwitchIntoOff(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"active-now@example.com", "backup-on@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29.tok-" + em,
			RefreshToken: "1//rt-" + em,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         "PRO",
		}); err != nil {
			t.Fatal(err)
		}
	}

	var mu sync.Mutex
	currentRAM := "active-now@example.com"
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:           switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1"),
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			currentRAM = target
			mu.Unlock()
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			defer mu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{Email: currentRAM}
		},
	})

	// Turn active-now@example.com OFF and trigger EvacuateIfActiveDisabled
	if err := vStore.SetAccountStatus("active-now@example.com", "off"); err != nil {
		t.Fatal(err)
	}
	evacuated, toEmail, err := eng.EvacuateIfActiveDisabled(context.Background(), "active-now@example.com")
	if err != nil || !evacuated || toEmail != "backup-on@example.com" {
		t.Fatalf("expected disabling active account to evacuate onto backup-on@example.com, got evacuated=%v to=%q err=%v", evacuated, toEmail, err)
	}

	// Manual switch directly into a disabled ("off") account MUST be rejected cleanly!
	if _, err := eng.SwitchManual(context.Background(), "active-now@example.com"); err == nil {
		t.Fatalf("expected SwitchManual into status=off account to be rejected, but succeeded!")
	}
}

func TestLastMileDrain_LowersThresholdBeforeWeeklyOr5hReset(t *testing.T) {
	now := time.Now().UTC()
	cfg := switcher.DefaultConfig() // QuotaThreshold = 0.20, LastMileDrain = true

	// 1. Normal account (Weekly resets in 72h, 5h resets in 3h) at 14% -> SHOULD trigger switch (14% <= 20%)
	qNormal := switcher.AccountQuota{
		Email:            "normal@example.com",
		ProjectID:        "aicode-consumers",
		WeeklyFraction:   0.50,
		FiveHourFraction: 0.14,
		WeeklyReset:      now.Add(72 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    now.Add(3 * time.Hour).Format(time.RFC3339),
	}
	_, reasonNorm := switcher.EvaluateAutoSwitchTriggerWithCounts(nil, qNormal, true, cfg, false, 1, 0)
	if reasonNorm == "" {
		t.Fatalf("expected normal 14%% account (far from reset) to trigger switch at 20%% threshold")
	}

	// 2. Last-Mile Weekly (< 6h until Weekly reset!) at 14% -> should NOT switch yet (drains down to ~6%)!
	qLastMileWk := switcher.AccountQuota{
		Email:            "lastmile-wk@example.com",
		ProjectID:        "aicode-consumers",
		WeeklyFraction:   0.14,
		FiveHourFraction: 0.40,
		WeeklyReset:      now.Add(3 * time.Hour).Format(time.RFC3339),
	}
	_, reasonWk14 := switcher.EvaluateAutoSwitchTriggerWithCounts(nil, qLastMileWk, true, cfg, false, 1, 0)
	if reasonWk14 != "" {
		t.Fatalf("expected Last-Mile Weekly (3h left, 14%%) to keep draining down to ~6%%, got trigger=%q", reasonWk14)
	}
	// Once it reaches 5.5% (<= 6%), it safely triggers switch!
	qLastMileWk.WeeklyFraction = 0.055
	_, reasonWk5 := switcher.EvaluateAutoSwitchTriggerWithCounts(nil, qLastMileWk, true, cfg, false, 1, 0)
	if reasonWk5 == "" {
		t.Fatalf("expected Last-Mile Weekly at 5.5%% (<= 6%% floor) to trigger safe switch")
	}

	// 3. Last-Mile 5h (< 45m until 5h reset AND Weekly plentiful >= 35%) at 12% -> keeps draining free 5h!
	qLastMile5h := switcher.AccountQuota{
		Email:            "lastmile-5h@example.com",
		ProjectID:        "aicode-consumers",
		WeeklyFraction:   0.62,
		FiveHourFraction: 0.12,
		WeeklyReset:      now.Add(72 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    now.Add(25 * time.Minute).Format(time.RFC3339),
	}
	_, reason5h12 := switcher.EvaluateAutoSwitchTriggerWithCounts(nil, qLastMile5h, true, cfg, false, 1, 0)
	if reason5h12 != "" {
		t.Fatalf("expected Last-Mile 5h (25m left, 12%% 5h, 62%% wk) to keep draining down to ~6%%, got %q", reason5h12)
	}

	// 4. Candidate with 14% Weekly and only 2h until Weekly Reset is unlocked as Eligible under LastMileDrain!
	creds := []vault.StoredCredential{
		{Email: "active@example.com", Tier: "PRO", Status: "on", RefreshToken: "r0"},
		{Email: "dying-14pct@example.com", Tier: "PRO", Status: "on", RefreshToken: "r1"},
	}
	qMap := map[string]switcher.AccountQuota{
		"active@example.com":      {Email: "active@example.com", WeeklyFraction: 0.05, FiveHourFraction: 0.05},
		"dying-14pct@example.com": {Email: "dying-14pct@example.com", WeeklyFraction: 0.14, FiveHourFraction: 0.80, WeeklyReset: now.Add(2 * time.Hour).Format(time.RFC3339)},
	}
	cands := switcher.RankCandidates(creds, qMap, nil, "active@example.com", cfg)
	if len(cands) != 1 || cands[0].Email != "dying-14pct@example.com" || !cands[0].Eligible {
		t.Fatalf("expected 14%% candidate with 2h until Weekly Reset to be unlocked as Eligible for Last-Mile Drain, got %+v", cands)
	}
}

func TestOnboarding_SyncAppStorageAndAutoDismissOnSwitch(t *testing.T) {
	tmp := t.TempDir()
	appStorage := filepath.Join(tmp, "app_storage.json")

	// Seed existing app_storage.json with unrelated keys + old email + legacy jetski key
	seed := map[string]any{
		"agy.homeGreeting.next":               1,
		"agy.onboarding.lastLoginUsername":    "old@example.com",
		"agy.onboarding.lastLoginIsGcpTos":    "true",
		"jetski.onboarding.lastLoginUsername": "legacy@example.com",
		"customLayoutKey":                     "keep_me_intact",
	}
	rawSeed, _ := json.MarshalIndent(seed, "", "  ")
	if err := os.WriteFile(appStorage, rawSeed, 0o644); err != nil {
		t.Fatal(err)
	}

	changed, err := switcher.SyncAppStorageOnboardingEmail(appStorage, "Next.Account@example.com")
	if err != nil || !changed {
		t.Fatalf("expected SyncAppStorageOnboardingEmail changed=true err=nil, got changed=%v err=%v", changed, err)
	}

	// Second call with same email must be a no-op (changed=false)
	changed2, err2 := switcher.SyncAppStorageOnboardingEmail(appStorage, "next.account@example.com")
	if err2 != nil || changed2 {
		t.Fatalf("expected idempotent no-op changed=false, got changed=%v err=%v", changed2, err2)
	}

	afterRaw, _ := os.ReadFile(appStorage)
	var afterMap map[string]any
	if err := json.Unmarshal(afterRaw, &afterMap); err != nil {
		t.Fatalf("invalid app_storage.json after sync: %v", err)
	}
	if afterMap["agy.onboarding.lastLoginUsername"] != "next.account@example.com" {
		t.Fatalf("unexpected lastLoginUsername: %v", afterMap["agy.onboarding.lastLoginUsername"])
	}
	if afterMap["agy.onboarding.lastLoginIsGcpTos"] != "false" {
		t.Fatalf("unexpected lastLoginIsGcpTos: %v", afterMap["agy.onboarding.lastLoginIsGcpTos"])
	}
	if _, hasLegacy := afterMap["jetski.onboarding.lastLoginUsername"]; hasLegacy {
		t.Fatal("expected legacy jetski.onboarding.lastLoginUsername removed")
	}
	if afterMap["customLayoutKey"] != "keep_me_intact" {
		t.Fatal("expected unrelated keys in app_storage.json preserved intact")
	}

	// Corrupt file must NOT be overwritten
	corruptPath := filepath.Join(tmp, "corrupt_storage.json")
	_ = os.WriteFile(corruptPath, []byte("{corrupt_json"), 0o644)
	if _, cErr := switcher.SyncAppStorageOnboardingEmail(corruptPath, "next@example.com"); cErr == nil {
		t.Fatal("expected error when app_storage.json is corrupt rather than clobbering file")
	}

	// Verify Engine SwitchManual updates app_storage.json BEFORE hot-swap AND invokes DismissOnboarding!
	storeDir := filepath.Join(tmp, "store")
	vStore := vault.NewMultiStore([]string{storeDir})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "switched.target@example.com",
		AccessToken:  "ya29.tok",
		RefreshToken: "1//rt_tok",
		Tier:         "PRO",
		ExpiresIn:    3600,
		Expiry:       time.Now().Add(time.Hour),
	})

	dismissCh := make(chan struct{}, 1)
	var storageEmailAtHotSwap string
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		AppStoragePath:   appStorage,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(ctx context.Context, targetEmail string) (string, bool, error) {
			b, _ := os.ReadFile(appStorage)
			var m map[string]any
			_ = json.Unmarshal(b, &m)
			storageEmailAtHotSwap, _ = m["agy.onboarding.lastLoginUsername"].(string)
			return targetEmail, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "old@example.com"}
		},
		DismissOnboarding: func(ctx context.Context) (int, error) {
			select {
			case dismissCh <- struct{}{}:
			default:
			}
			return 1, nil
		},
	})

	res, swErr := eng.SwitchManual(context.Background(), "switched.target@example.com")
	if swErr != nil || res.ToEmail != "switched.target@example.com" {
		t.Fatalf("SwitchManual failed: res=%+v err=%v", res, swErr)
	}
	if storageEmailAtHotSwap != "switched.target@example.com" {
		t.Fatalf("expected app_storage.json updated BEFORE HotSwapLS/RecycleLS, got %q", storageEmailAtHotSwap)
	}
	select {
	case <-dismissCh:
	case <-time.After(2 * time.Second):
		t.Fatal("expected DismissOnboarding to be triggered after switch")
	}
}

func TestReconcilePinnedAccount_DefeatsForeignWriterIDHijack(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"stale.old@example.com", "chosen.target@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29." + em,
			RefreshToken: "1//rt_" + em,
			Tier:         "PRO",
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
		}); err != nil {
			t.Fatal(err)
		}
	}

	wincredEmail := "stale.old@example.com"
	wincredWriter := "agy-purego-100"
	ramEmail := "stale.old@example.com"

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store: vStore,
		WriteCredentials: func(c vault.StoredCredential) error {
			wincredEmail = c.Email
			wincredWriter = "agy-purego-200"
			return nil
		},
		ReadStoredEmail:    func() string { return wincredEmail },
		ReadStoredWriterID: func() string { return wincredWriter },
		HotSwapLS: func(ctx context.Context, targetEmail string) (string, bool, error) {
			ramEmail = targetEmail
			return targetEmail, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: ramEmail}
		},
	})

	// 1. Operator clicks [⚡ Chuyển] to chosen.target@example.com
	if _, err := eng.SwitchManual(context.Background(), "chosen.target@example.com"); err != nil {
		t.Fatalf("SwitchManual failed: %v", err)
	}
	if ramEmail != "chosen.target@example.com" {
		t.Fatalf("expected ramEmail=chosen.target@example.com, got %s", ramEmail)
	}

	// 2. 42s later, language_server.exe's stale onTokenRefreshed overwrites BOTH WinCred AND RAM with foreign writer_id!
	wincredEmail = "stale.old@example.com"
	wincredWriter = "a3GrfrlkVQY1FcHLBafixk1bCypbHC3hmmpHIG_iiNI"
	ramEmail = "stale.old@example.com"

	healed := eng.ReconcilePinnedAccount(context.Background(), ramEmail)
	if !healed {
		t.Fatal("expected ReconcilePinnedAccount to detect foreign writer_id hijack and heal back to chosen.target@example.com!")
	}
	if wincredEmail != "chosen.target@example.com" || ramEmail != "chosen.target@example.com" {
		t.Fatalf("expected WinCred & RAM restored to chosen.target@example.com, got wincred=%s ram=%s", wincredEmail, ramEmail)
	}
}
