package switcher_test

import (
	"context"
	"encoding/json"
	"fmt"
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
