package switcher_test

import (
	"context"
	"fmt"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestInstantAutoSwitch_HotSwapsImmediatelyWithoutWaiting30sOnLockedIdleGate(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"cur@example.com", "fresh@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29." + em,
			RefreshToken: "1//rt_" + em,
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         "PRO",
		}); err != nil {
			t.Fatal(err)
		}
	}
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "")
	qs.Set(switcher.AccountQuota{Email: "cur@example.com", Tier: "PRO", ProjectID: "proj", WeeklyFraction: 0.40, FiveHourFraction: 0.10})
	qs.Set(switcher.AccountQuota{Email: "fresh@example.com", Tier: "PRO", ProjectID: "proj", WeeklyFraction: 0.90, FiveHourFraction: 1.0})

	// Simulate 4 continuous FL64.exe child processes locking IdleGate indefinitely
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) {
			return []idlegate.ProcessInfo{
				{PID: 100, PPID: 1, ExeName: "language_server.exe"},
				{PID: 201, PPID: 100, ExeName: "FL64.exe"},
				{PID: 202, PPID: 100, ExeName: "FL64.exe"},
			}, nil
		}),
		idlegate.WithTurnQuerier(func(time.Time) (int, error) { return 2, nil }),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASInstantHotSwap_%d`, time.Now().UnixNano()),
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
	time.Sleep(35 * time.Millisecond)

	active := "cur@example.com"
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:           qs,
		IdleGate:         gate,
		MaxAutoWaitIdle:  4 * time.Second, // Would stall 4s if TriggerAutoSwitch waited before HotSwapLS!
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			active = target
			return target, true, nil
		},
		RecycleLS: func(_ context.Context, target string) (string, error) {
			t.Fatalf("RecycleLS must not be called when HotSwapLS succeeds")
			return target, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{
				Email:               active,
				ActiveModelPool:     "gemini",
				ActiveModelFraction: 0.999998, // Simulate stale LS fraction
				HasActiveModelQuota: true,
			}
		},
	})

	start := time.Now()
	res, err := eng.TriggerAutoSwitch(ctx, "quota Gemini 10.0% <= 18.0%")
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("TriggerAutoSwitch failed: %v", err)
	}
	if !res.HotSwapped || res.ToEmail != "fresh@example.com" {
		t.Fatalf("expected instant HotSwap to fresh@example.com, got %+v", res)
	}
	if elapsed >= 800*time.Millisecond {
		t.Fatalf("expected instant HotSwap (<800ms) without waiting on FL64 IdleGate lock, took %v", elapsed)
	}
}

func TestInstantAutoSwitch_FallbackRecycleStillWaitsBoundedIdleGate(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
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
	qs.Set(switcher.AccountQuota{Email: "cur@example.com", Tier: "PRO", ProjectID: "proj", WeeklyFraction: 0.40, FiveHourFraction: 0.12})
	qs.Set(switcher.AccountQuota{Email: "fresh@example.com", Tier: "PRO", ProjectID: "proj", WeeklyFraction: 0.90, FiveHourFraction: 1.0})

	var busy atomic.Bool
	busy.Store(true)
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) {
			if busy.Load() {
				return []idlegate.ProcessInfo{
					{PID: 100, PPID: 1, ExeName: "language_server.exe"},
					{PID: 201, PPID: 100, ExeName: "pwsh.exe"},
				}, nil
			}
			return nil, nil
		}),
		idlegate.WithTurnQuerier(func(time.Time) (int, error) {
			if busy.Load() {
				return 1, nil
			}
			return 0, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASFallbackRecycleWait_%d`, time.Now().UnixNano()),
		PollInterval:    15 * time.Millisecond,
		ReleaseDebounce: 25 * time.Millisecond,
		Enabled:         true,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go gate.Run(ctx)
	time.Sleep(35 * time.Millisecond)

	go func() {
		time.Sleep(110 * time.Millisecond)
		busy.Store(false)
	}()

	wasBusyAtRecycle := true
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:           qs,
		IdleGate:         gate,
		MaxAutoWaitIdle:  1500 * time.Millisecond,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, _ string) (string, bool, error) {
			return "", false, fmt.Errorf("mock hot-swap unavailable")
		},
		RecycleLS: func(_ context.Context, target string) (string, error) {
			wasBusyAtRecycle = busy.Load()
			return target, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "cur@example.com", ActiveModelPool: "gemini"}
		},
	})

	res, err := eng.TriggerAutoSwitch(ctx, "quota low")
	if err != nil {
		t.Fatalf("TriggerAutoSwitch fallback failed: %v", err)
	}
	if res.HotSwapped || res.ToEmail != "fresh@example.com" {
		t.Fatalf("expected fallback RecycleLS switch, got %+v", res)
	}
	if wasBusyAtRecycle {
		t.Fatalf("expected fallback RecycleLS to wait until IdleGate became idle before killing LS")
	}
}

func TestLargeContextHeadroom_RaisesThresholdAndLastMileFloorFor430kTokens(t *testing.T) {
	cfg := switcher.DefaultConfig()
	cfg.QuotaThreshold = 0.10 // User configured low 10% threshold
	cfg.LastMileDrain = true

	sum := &idlegate.UserQuotaCreditsSummary{
		Email:               "cur@example.com",
		ActiveModelPool:     "gemini",
		ActiveModelFraction: 0.999998, // Stale LS fraction must not mask real CloudCode 16% fraction
		HasActiveModelQuota: true,
	}

	// 1. Normal context (30k tokens): 16% > 10% threshold -> does NOT trigger
	qNormal := switcher.AccountQuota{
		Email:            "cur@example.com",
		Tier:             "PRO",
		ProjectID:        "proj",
		WeeklyFraction:   0.50,
		FiveHourFraction: 0.16,
		WeeklyReset:      time.Now().UTC().Add(72 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    time.Now().UTC().Add(3 * time.Hour).Format(time.RFC3339),
	}
	_, reasonSmall := switcher.EvaluateAutoSwitchTriggerWithContext(sum, qNormal, true, cfg, false, 1, 0, 30000)
	if reasonSmall != "" {
		t.Fatalf("expected 16%% with small 30k context to stay above 10%% threshold, got %q", reasonSmall)
	}

	// 2. Mega-context (432,161 tokens, ~12%/turn burn): 16% MUST trigger proactively (>= 20% effective threshold)!
	_, reasonMega := switcher.EvaluateAutoSwitchTriggerWithContext(sum, qNormal, true, cfg, false, 1, 0, 432161)
	if reasonMega == "" {
		t.Fatal("expected 16% quota under 432k-token mega-context to trigger proactive switch before 0% crash")
	}

	// 3. Even inside Last-Mile Drain (<45m 5h reset), mega-context (432k tokens) raises drain floor to 15% so 13% switches safely!
	qLastMile := switcher.AccountQuota{
		Email:            "cur@example.com",
		Tier:             "PRO",
		ProjectID:        "proj",
		WeeklyFraction:   0.55,
		FiveHourFraction: 0.13,
		WeeklyReset:      time.Now().UTC().Add(72 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    time.Now().UTC().Add(20 * time.Minute).Format(time.RFC3339),
	}
	_, reasonDrainMega := switcher.EvaluateAutoSwitchTriggerWithContext(sum, qLastMile, true, cfg, false, 1, 0, 432161)
	if reasonDrainMega == "" {
		t.Fatal("expected 13% quota during Last-Mile Drain under 432k-token context to switch safely at 15% floor")
	}
}
