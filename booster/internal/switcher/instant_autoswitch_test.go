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
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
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

func TestShouldDeferProactiveAutoSwitchWhileBusy_ProtectsLiveRunningChatsAboveEmergencyFloor(t *testing.T) {
	cfg := switcher.DefaultConfig()
	cfg.QuotaThreshold = 0.20       // User configured 20% proactive 5h threshold
	cfg.WeeklyQuotaThreshold = 0.02 // 2% weekly threshold

	sum := &idlegate.UserQuotaCreditsSummary{
		Email:               "cur@example.com",
		ActiveModelPool:     "gemini",
		ActiveModelFraction: 0.187,
		HasActiveModelQuota: true,
	}
	qProactive := switcher.AccountQuota{
		Email:            "cur@example.com",
		Tier:             "PRO",
		ProjectID:        "proj",
		WeeklyFraction:   0.329,
		FiveHourFraction: 0.187, // 18.7% <= 20% threshold, well above 6% emergency floor
		WeeklyReset:      time.Now().UTC().Add(72 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    time.Now().UTC().Add(3 * time.Hour).Format(time.RFC3339),
	}

	// 1. Active turn running (agentBusy=true), 18.7% 5h left, normal 30k context, 5s elapsed -> MUST defer!
	if !switcher.ShouldDeferProactiveAutoSwitchWhileBusy(sum, qProactive, true, cfg, false, true, 1, 0, 30000, 5*time.Second) {
		t.Fatal("expected 18.7% proactive switch to defer while agent turn is actively streaming")
	}

	// 2. Turn finished (agentBusy=false) -> MUST NOT defer!
	if switcher.ShouldDeferProactiveAutoSwitchWhileBusy(sum, qProactive, true, cfg, false, false, 0, 0, 30000, 0) {
		t.Fatal("expected immediate switch once agent turn is idle")
	}

	// 3. Max busy grace elapsed (>= 45s) -> MUST NOT defer indefinitely!
	if switcher.ShouldDeferProactiveAutoSwitchWhileBusy(sum, qProactive, true, cfg, false, true, 1, 0, 30000, 46*time.Second) {
		t.Fatal("expected deferral to release after 45s max grace window")
	}

	// 4. Quota stalled (429 / 0%) -> MUST NOT defer!
	if switcher.ShouldDeferProactiveAutoSwitchWhileBusy(sum, qProactive, true, cfg, true, true, 1, 0, 30000, 2*time.Second) {
		t.Fatal("expected quotaStalled emergency to never defer")
	}

	// 5. Moderate/low remaining 5h quota (13% under 432k mega-context, or 5% / 2% above 0.5% near-zero exhaustion floor)
	// MUST STILL DEFER while turn is actively running (!quotaStalled) so v2.40.1 never aborts an active turn mid-flight!
	qLowButUsable5h := qProactive
	qLowButUsable5h.FiveHourFraction = 0.05
	if !switcher.ShouldDeferProactiveAutoSwitchWhileBusy(sum, qLowButUsable5h, true, cfg, false, true, 1, 0, 30000, 2*time.Second) {
		t.Fatal("expected 5% remaining 5h quota (!quotaStalled) to finish current active turn without mid-turn abort")
	}
	qMega115 := qProactive
	qMega115.FiveHourFraction = 0.1152 // Exact reproduction of 16:23:06 melosy.vinahouse 11.52% mid-turn cutoff
	sumMega := *sum
	sumMega.ActiveModelFraction = 0.1152
	if !switcher.ShouldDeferProactiveAutoSwitchWhileBusy(&sumMega, qMega115, true, cfg, false, true, 1, 0, 450000, 2*time.Second) {
		t.Fatal("expected 11.52% quota under 450k mega-context to defer until turn finishes instead of cutting off mid-turn")
	}

	// 5b. Even at 0.4% / 0.1% remaining 5h or Weekly quota, as long as !quotaStalled and agent turn is actively
	// running, ShouldDeferProactiveAutoSwitchWhileBusy MUST STILL DEFER so v2.40.1 CascadeManager.CancelAllActive()
	// never aborts in-flight chats; only actual quotaStalled (or turn idle / stall timeout) releases!
	qNearZero5h := qProactive
	qNearZero5h.FiveHourFraction = 0.004
	sumNearZero := *sum
	sumNearZero.ActiveModelFraction = 0.004
	if !switcher.ShouldDeferProactiveAutoSwitchWhileBusy(&sumNearZero, qNearZero5h, true, cfg, false, true, 1, 0, 450000, 2*time.Second) {
		t.Fatal("expected 0.4% (!quotaStalled) active turn to keep deferring until turn finishes or quotaStalled")
	}

	// 6. Weekly bucket at 1.8% or 0.4% (!quotaStalled) ALSO defers until turn finishes!
	qLowWeekly := qProactive
	qLowWeekly.WeeklyFraction = 0.018
	if !switcher.ShouldDeferProactiveAutoSwitchWhileBusy(sum, qLowWeekly, true, cfg, false, true, 1, 0, 30000, 2*time.Second) {
		t.Fatal("expected 1.8% weekly bucket (!quotaStalled) to finish active turn before switching")
	}
	qZeroWeekly := qProactive
	qZeroWeekly.WeeklyFraction = 0.004
	if !switcher.ShouldDeferProactiveAutoSwitchWhileBusy(sum, qZeroWeekly, true, cfg, false, true, 1, 0, 30000, 2*time.Second) {
		t.Fatal("expected 0.4% weekly bucket (!quotaStalled) to finish active turn instead of triggering CancelAllActive")
	}
}

func TestAdvanceBusyDeferralWindow_ExtendsMultiMinuteActiveTurnsUntilStallOrHardCap(t *testing.T) {
	cfg := switcher.DefaultConfig()
	cfg.QuotaThreshold = 0.10
	cfg.WeeklyQuotaThreshold = 0.01

	// Under >300k context, proactive 5h threshold is 20% while single-turn emergency floor is 15% (+2% for 1 subagent = 17%).
	// Simulate an active coding turn + subagent running for 2.5 minutes at 19.4% -> 18.2% (comfortably > 17% floor).
	t0 := time.Date(2026, 12, 15, 7, 0, 0, 0, time.UTC)
	var st switcher.BusyDeferralState

	sig1 := switcher.ComputeBusyActivitySignature(0, 1, []uint32{60580}, 410910, 0.1940)
	el0 := switcher.AdvanceBusyDeferralWindow(t0, "cur@example.com", sig1, &st)
	if el0 != 0 {
		t.Fatalf("expected 0s elapsed on initial deferral start, got %v", el0)
	}

	// +30s with same signature -> 30s no-progress (< 45s) -> still defers
	el30 := switcher.AdvanceBusyDeferralWindow(t0.Add(30*time.Second), "cur@example.com", sig1, &st)
	if el30 != 30*time.Second {
		t.Fatalf("expected 30s no-progress elapsed, got %v", el30)
	}

	// +35s: subagent spawns new tool process PID 61200 -> progress resets no-progress timer to 0s!
	sig2 := switcher.ComputeBusyActivitySignature(0, 1, []uint32{61200}, 410910, 0.1940)
	el35 := switcher.AdvanceBusyDeferralWindow(t0.Add(35*time.Second), "cur@example.com", sig2, &st)
	if el35 != 0 {
		t.Fatalf("expected active tool PID progress at +35s to reset no-progress elapsed to 0, got %v", el35)
	}

	// +70s (well past 45s wall-clock start!): LLM step completes, context grows to 418500 & quota moves to 18.6% (> 17% floor)
	sig3 := switcher.ComputeBusyActivitySignature(0, 1, nil, 418500, 0.1860)
	el70 := switcher.AdvanceBusyDeferralWindow(t0.Add(70*time.Second), "cur@example.com", sig3, &st)
	if el70 != 0 {
		t.Fatalf("expected LLM step progress at +70s to reset no-progress elapsed to 0, got %v", el70)
	}
	sum186 := &idlegate.UserQuotaCreditsSummary{
		Email:               "cur@example.com",
		ActiveModelPool:     "gemini",
		ActiveModelFraction: 0.186,
		HasActiveModelQuota: true,
	}
	q186 := switcher.AccountQuota{
		Email:            "cur@example.com",
		Tier:             "PRO",
		ProjectID:        "proj",
		WeeklyFraction:   0.35,
		FiveHourFraction: 0.186,
		WeeklyReset:      t0.Add(72 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    t0.Add(3 * time.Hour).Format(time.RFC3339),
	}
	if !switcher.ShouldDeferProactiveAutoSwitchWhileBusy(sum186, q186, true, cfg, false, true, 0, 1, 418500, el70) {
		t.Fatal("expected actively progressing 2-minute subagent turn at 18.6% (>17% floor) to continue deferring mid-turn switch")
	}

	// Even at 11.5% under 418k context, MUST continue deferring while !quotaStalled; only <=0.5% (0.4%) preempts mid-turn!
	q115 := q186
	q115.FiveHourFraction = 0.115
	sum115 := *sum186
	sum115.ActiveModelFraction = 0.115
	if !switcher.ShouldDeferProactiveAutoSwitchWhileBusy(&sum115, q115, true, cfg, false, true, 0, 1, 418500, 0) {
		t.Fatal("expected 11.5% remaining quota during active subagent turn to keep deferring until turn finishes")
	}
	q004 := q186
	q004.FiveHourFraction = 0.004
	sum004 := *sum186
	sum004.ActiveModelFraction = 0.004
	if !switcher.ShouldDeferProactiveAutoSwitchWhileBusy(&sum004, q004, true, cfg, false, true, 0, 1, 418500, 0) {
		t.Fatal("expected 0.4% (!quotaStalled) active subagent turn to keep deferring instead of triggering CancelAllActive")
	}

	// +116s (46s with ZERO progress after +70s) -> returns 46s (>= 45s MaxBusyProactiveDeferral) -> releases deferral!
	el116 := switcher.AdvanceBusyDeferralWindow(t0.Add(116*time.Second), "cur@example.com", sig3, &st)
	if el116 < switcher.MaxBusyProactiveDeferral {
		t.Fatalf("expected 46s without progress to exceed MaxBusyProactiveDeferral, got %v", el116)
	}
	if switcher.ShouldDeferProactiveAutoSwitchWhileBusy(sum186, q186, true, cfg, false, true, 0, 1, 418500, el116) {
		t.Fatal("expected 46s stalled busy state to release proactive deferral")
	}

	// Hard cap check: even if progress changes right at MaxBusyActiveTurnHardCap + 1s, MUST release!
	sigCap := switcher.ComputeBusyActivitySignature(1, 0, []uint32{99999}, 420000, 0.1850)
	elHard := switcher.AdvanceBusyDeferralWindow(t0.Add(switcher.MaxBusyActiveTurnHardCap+time.Second), "cur@example.com", sigCap, &st)
	if elHard < switcher.MaxBusyProactiveDeferral {
		t.Fatalf("expected hard cap (%v) to force deferral release even on new progress, got %v", switcher.MaxBusyActiveTurnHardCap, elHard)
	}

	// Edge cases: unordered identical PIDs must NOT count as new progress; account change resets state; nil state & clock skew are safe.
	var stEdge switcher.BusyDeferralState
	sigUnorderedA := switcher.ComputeBusyActivitySignature(1, 1, []uint32{500, 200}, 50000, 0.1900)
	sigUnorderedB := switcher.ComputeBusyActivitySignature(1, 1, []uint32{200, 500}, 50000, 0.1900)
	if sigUnorderedA != sigUnorderedB {
		t.Fatalf("expected PID order invariance, got %q vs %q", sigUnorderedA, sigUnorderedB)
	}
	_ = switcher.AdvanceBusyDeferralWindow(t0, "acc1@example.com", sigUnorderedA, &stEdge)
	if elSkew := switcher.AdvanceBusyDeferralWindow(t0.Add(-2*time.Second), "acc1@example.com", sigUnorderedB, &stEdge); elSkew != 0 {
		t.Fatalf("expected backward clock skew clamped to 0, got %v", elSkew)
	}
	if elSame := switcher.AdvanceBusyDeferralWindow(t0.Add(20*time.Second), "acc1@example.com", sigUnorderedB, &stEdge); elSame != 20*time.Second {
		t.Fatalf("expected identical unordered PIDs to accumulate 20s stall, got %v", elSame)
	}
	if elNewAcc := switcher.AdvanceBusyDeferralWindow(t0.Add(25*time.Second), "acc2@example.com", sigUnorderedB, &stEdge); elNewAcc != 0 {
		t.Fatalf("expected switching active account to reset deferral elapsed to 0, got %v", elNewAcc)
	}
	if elNil := switcher.AdvanceBusyDeferralWindow(t0, "acc2@example.com", sigUnorderedB, nil); elNil != 0 {
		t.Fatalf("expected nil BusyDeferralState to safely return 0, got %v", elNil)
	}
}

func TestEffectiveBusyStallElapsed_ProtectsLongLiveRPCThinkingTurnsWhilePreservingFallbackAndEmergency(t *testing.T) {
	cfg := switcher.DefaultConfig()
	cfg.QuotaThreshold = 0.20
	cfg.WeeklyQuotaThreshold = 0.02

	sum195 := &idlegate.UserQuotaCreditsSummary{
		Email:               "thinker@example.com",
		ActiveModelPool:     "gemini",
		ActiveModelFraction: 0.195,
		HasActiveModelQuota: true,
	}
	q195 := switcher.AccountQuota{
		Email:            "thinker@example.com",
		Tier:             "PRO",
		ProjectID:        "proj",
		WeeklyFraction:   0.799,
		FiveHourFraction: 0.195, // Exact 19.50% reproduction of 15:33:29 mid-thinking subagent switch
		WeeklyReset:      time.Now().UTC().Add(72 * time.Hour).Format(time.RFC3339),
		FiveHourReset:    time.Now().UTC().Add(3 * time.Hour).Format(time.RFC3339),
	}

	// 1. Live language_server_rpc confirms 1 subagent RUNNING during a 90s / 15m deep LLM thinking step (no child PID or token change yet):
	// EffectiveBusyStallElapsed MUST clamp stall to 0 so ShouldDeferProactiveAutoSwitchWhileBusy keeps protecting the turn!
	for _, rawStall := range []time.Duration{50 * time.Second, 90 * time.Second, 15 * time.Minute} {
		eff := switcher.EffectiveBusyStallElapsed(rawStall, idlegate.TurnSourceLanguageServerRPC, 0, 1)
		if eff != 0 {
			t.Fatalf("expected live RPC running subagent at %v thinking time to clamp effective stall to 0, got %v", rawStall, eff)
		}
		if !switcher.ShouldDeferProactiveAutoSwitchWhileBusy(sum195, q195, true, cfg, false, true, 0, 1, 120000, eff) {
			t.Fatalf("expected 19.5%% proactive switch to remain deferred at %v live-RPC thinking duration", rawStall)
		}
	}

	// 2. Once live-RPC stall exceeds MaxBusyLiveRPCStallDeferral (zombie trajectory), deferral MUST release!
	effZombie := switcher.EffectiveBusyStallElapsed(switcher.MaxBusyLiveRPCStallDeferral+time.Second, idlegate.TurnSourceLanguageServerRPC, 0, 1)
	if effZombie < switcher.MaxBusyProactiveDeferral {
		t.Fatalf("expected zombie live-RPC trajectory past %v to release deferral, got %v", switcher.MaxBusyLiveRPCStallDeferral, effZombie)
	}
	if switcher.ShouldDeferProactiveAutoSwitchWhileBusy(sum195, q195, true, cfg, false, true, 0, 1, 120000, effZombie) {
		t.Fatal("expected zombie live-RPC trajectory past MaxBusyLiveRPCStallDeferral to release proactive deferral")
	}

	// 3. Non-RPC heuristic sources (sqlite_fallback / transcript_mid_turn) or 0 live agents/subagents MUST preserve 45s stall release!
	effFallback := switcher.EffectiveBusyStallElapsed(50*time.Second, idlegate.TurnSourceSQLiteFallback, 1, 0)
	if effFallback != 50*time.Second {
		t.Fatalf("expected sqlite_fallback 50s stall unchanged, got %v", effFallback)
	}
	if switcher.ShouldDeferProactiveAutoSwitchWhileBusy(sum195, q195, true, cfg, false, true, 1, 0, 120000, effFallback) {
		t.Fatal("expected sqlite_fallback past 45s without progress to release deferral")
	}
	effZeroRunning := switcher.EffectiveBusyStallElapsed(50*time.Second, idlegate.TurnSourceLanguageServerRPC, 0, 0)
	if effZeroRunning != 50*time.Second {
		t.Fatalf("expected 0 active agents/subagents to leave 50s stall unchanged, got %v", effZeroRunning)
	}

	// 4. Even at 0.4% (!quotaStalled), live-RPC thinking turn stays protected; quotaStalled=true switches immediately (0s)!
	qNearZero := q195
	qNearZero.FiveHourFraction = 0.004
	sumNearZero := *sum195
	sumNearZero.ActiveModelFraction = 0.004
	effLive := switcher.EffectiveBusyStallElapsed(90*time.Second, idlegate.TurnSourceLanguageServerRPC, 0, 1)
	if !switcher.ShouldDeferProactiveAutoSwitchWhileBusy(&sumNearZero, qNearZero, true, cfg, false, true, 0, 1, 120000, effLive) {
		t.Fatal("expected 0.4%% (!quotaStalled) live-RPC subagent turn to stay protected until turn finishes or stalls")
	}
	if switcher.ShouldDeferProactiveAutoSwitchWhileBusy(&sumNearZero, qNearZero, true, cfg, true, true, 0, 1, 120000, effLive) {
		t.Fatal("expected quotaStalled=true to release immediately in 0s")
	}
}

func TestEngine_ManualSwitchWaitsForLiveRPCTurnBoundary_WithSupersedeAndForce(t *testing.T) {
	var mu sync.Mutex
	activeEmail := "cur@example.com"
	liveAgents := 1
	var hotSwaps []string

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"cur@example.com", "target1@example.com", "target2@example.com", "forced@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: time.Now().Add(time.Hour), Tier: "PRO", Status: "on",
		})
	}
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			n := liveAgents
			mu.Unlock()
			return n, 0, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASLiveRPCManualWait_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		IdleGate:         gate,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			activeEmail = target
			hotSwaps = append(hotSwaps, target)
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

	// 1. Start SwitchManual("target1") while liveAgents=1 -> MUST wait without calling HotSwapLS mid-turn!
	errCh1 := make(chan error, 1)
	go func() {
		_, e1 := eng.SwitchManual(context.Background(), "target1@example.com")
		errCh1 <- e1
	}()
	time.Sleep(80 * time.Millisecond)
	mu.Lock()
	if len(hotSwaps) != 0 {
		mu.Unlock()
		t.Fatalf("SwitchManual must NOT call HotSwapLS while live RPC turn is running, got %v", hotSwaps)
	}
	mu.Unlock()
	if eng.Status().State != switcher.StateWaitingIdle {
		t.Fatalf("expected StateWaitingIdle while waiting for live RPC turn boundary, got %s", eng.Status().State)
	}

	// 2. Newer SwitchManual("target2") MUST supersede and cancel waiting SwitchManual("target1")!
	resCh2 := make(chan switcher.SwitchResult, 1)
	errCh2 := make(chan error, 1)
	go func() {
		r2, e2 := eng.SwitchManual(context.Background(), "target2@example.com")
		if e2 != nil {
			errCh2 <- e2
			return
		}
		resCh2 <- r2
	}()
	select {
	case e1 := <-errCh1:
		if e1 == nil {
			t.Fatal("expected superseded SwitchManual(target1) to return cancellation error")
		}
	case <-time.After(time.Second):
		t.Fatal("expected SwitchManual(target2) to immediately supersede waiting SwitchManual(target1)")
	}

	// 3. Turn finishes (liveAgents=0) -> SwitchManual("target2") completes cleanly!
	mu.Lock()
	liveAgents = 0
	mu.Unlock()
	select {
	case e2 := <-errCh2:
		t.Fatalf("SwitchManual(target2) failed after turn ended: %v", e2)
	case r2 := <-resCh2:
		if r2.ToEmail != "target2@example.com" {
			t.Fatalf("expected switched to target2@example.com, got %q", r2.ToEmail)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("SwitchManual(target2) did not complete after live RPC turn became idle")
	}

	// 4. Force=true switches immediately even while liveAgents=1!
	mu.Lock()
	liveAgents = 1
	mu.Unlock()
	gate.EvaluateOnce()
	rForce, errForce := eng.SwitchManualWithOptions(context.Background(), "forced@example.com", switcher.ManualSwitchOptions{Force: true})
	if errForce != nil || rForce.ToEmail != "forced@example.com" {
		t.Fatalf("expected Force=true manual switch to execute immediately, got res=%+v err=%v", rForce, errForce)
	}
}

func TestEngine_RunDisplaysDeferredStatusWhileBusyAndSwitchesImmediatelyOnTurnEnd(t *testing.T) {
	var mu sync.Mutex
	activeEmail := "cur@example.com"
	liveAgents := 1
	liveFh := 0.085 // 8.5% <= 10.0% configured 5h threshold!

	cloudSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		fh := liveFh
		mu.Unlock()
		switch {
		case strings.Contains(r.URL.Path, "loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "proj-1",
				"currentTier":             map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		case strings.Contains(r.URL.Path, "retrieveUserQuota"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"buckets": []map[string]any{
					{"modelId": "gemini-2.5-pro", "remainingFraction": fh, "resetTime": time.Now().UTC().Add(2 * time.Hour).Format(time.RFC3339)},
					{"modelId": "gemini-2.5-pro", "remainingFraction": 0.45, "resetTime": time.Now().UTC().Add(72 * time.Hour).Format(time.RFC3339)},
				},
			})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{})
		}
	}))
	defer cloudSrv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"cur@example.com", "backup@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: time.Now().Add(time.Hour), Tier: "PRO", Status: "on",
		})
	}
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	_, _ = cfgStore.Modify(func(c switcher.Config) switcher.Config {
		c.AutoSwitchEnabled = true
		c.QuotaThreshold = 0.10
		c.WeeklyQuotaThreshold = 0.01
		return c
	})
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), cloudSrv.URL)
	qs.Set(switcher.AccountQuota{
		Email: "cur@example.com", Tier: "PRO", TierVerified: true, ProjectID: "proj-1",
		WeeklyFraction: 0.45, FiveHourFraction: 0.14, // Stale 14% in store until live turn ends!
		WeeklyReset:   time.Now().UTC().Add(72 * time.Hour).Format(time.RFC3339),
		FiveHourReset: time.Now().UTC().Add(2 * time.Hour).Format(time.RFC3339),
	})
	qs.Set(switcher.AccountQuota{
		Email: "backup@example.com", Tier: "PRO", TierVerified: true, ProjectID: "proj-2",
		WeeklyFraction: 0.85, FiveHourFraction: 0.95,
		WeeklyReset:   time.Now().UTC().Add(96 * time.Hour).Format(time.RFC3339),
		FiveHourReset: time.Now().UTC().Add(4 * time.Hour).Format(time.RFC3339),
	})

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			n := liveAgents
			mu.Unlock()
			return n, 0, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASRunPostTurn_%d`, time.Now().UnixNano()),
		Enabled:         true,
		PollInterval:    80 * time.Millisecond,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	runCtx, cancelRun := context.WithCancel(context.Background())
	defer cancelRun()
	go gate.Run(runCtx)

	switchedCh := make(chan string, 1)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		IdleGate:         gate,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			activeEmail = target
			mu.Unlock()
			select {
			case switchedCh <- target:
			default:
			}
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			em := activeEmail
			fh := liveFh
			mu.Unlock()
			if em != "cur@example.com" {
				fh = 0.95
			}
			return &idlegate.UserQuotaCreditsSummary{
				Email:                     em,
				ActiveModelPool:           "gemini",
				ActiveModelFraction:       fh,
				HasActiveModelQuota:       true,
				GeminiFiveHourMinFraction: fh,
				HasGeminiFiveHourQuota:    true,
			}
		},
	})
	go eng.Run(runCtx)

	// 1. Wait 1.8s for first Engine.Run tick while liveAgents=1 and 5h=8.5% <= 10%:
	// MUST NOT switch mid-turn, and StatusMessage MUST surface deferred wait indicator!
	deadlineMsg := time.Now().Add(3600 * time.Millisecond)
	sawDeferredMsg := false
	for time.Now().Before(deadlineMsg) {
		st := eng.Status()
		if strings.Contains(st.StatusMessage, "⏳") {
			sawDeferredMsg = true
			break
		}
		time.Sleep(60 * time.Millisecond)
	}
	if !sawDeferredMsg {
		t.Fatalf("expected Control Center StatusMessage to show ⏳ deferred wait while busy below 10%%, got %q", eng.Status().StatusMessage)
	}
	select {
	case got := <-switchedCh:
		t.Fatalf("must NOT auto-switch mid-turn while liveAgents=1, switched prematurely to %q", got)
	default:
	}

	// 2. Turn finishes (liveAgents=0) -> Engine.Run MUST immediately refresh & switch on the very next 1.5s tick (without waiting 25s)!
	mu.Lock()
	liveAgents = 0
	mu.Unlock()
	select {
	case got := <-switchedCh:
		if got != "backup@example.com" {
			t.Fatalf("expected post-turn auto-switch to backup@example.com, got %q", got)
		}
	case <-time.After(3500 * time.Millisecond):
		t.Fatal("expected immediate (<3.5s) post-turn auto-switch once liveAgents dropped to 0")
	}
}

func TestSwitchAndAutoSwitch_BlocksDuringOAuthRefreshTOCTOUAndTranscriptMidTurnWithoutDeadlock(t *testing.T) {
	var mu sync.Mutex
	activeEmail := "cur@example.com"
	liveAgents := 0
	liveSubs := 0
	midTurns := 0
	var hotSwaps []string
	var credWrites []string

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"cur@example.com", "target1@example.com", "target2@example.com", "auto@example.com"} {
		exp := time.Now().Add(time.Hour)
		if em == "target1@example.com" {
			// Force prepareCredential to invoke Refresher after initial waitLiveRPCTurnBoundary!
			exp = time.Now().Add(5 * time.Minute)
		}
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: exp, Tier: "PRO", Status: "on",
		})
	}

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			a, s := liveAgents, liveSubs
			mu.Unlock()
			return a, s, idlegate.TurnSourceLanguageServerRPC, nil
		}),
		idlegate.WithMidTurnChecker(func(time.Time) (int, error) {
			mu.Lock()
			m := midTurns
			mu.Unlock()
			return m, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASTOCTOUPreWrite_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 15 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	for _, em := range []string{"cur@example.com", "target1@example.com", "target2@example.com", "auto@example.com"} {
		fh := 0.95
		if em == "cur@example.com" {
			fh = 0.05
		}
		qs.Set(switcher.AccountQuota{Email: em, Tier: "PRO", TierVerified: true, ProjectID: "p", WeeklyFraction: 0.90, FiveHourFraction: fh})
	}

	refresherEntered := make(chan struct{}, 1)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:    vStore,
		Config:   cfgStore,
		Quotas:   qs,
		IdleGate: gate,
		Refresher: func(_ context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			// While OAuth HTTPS refresh is in flight, a chat enters TurnSourceTranscriptMidTurn!
			mu.Lock()
			midTurns = 1
			mu.Unlock()
			select {
			case refresherEntered <- struct{}{}:
			default:
			}
			time.Sleep(80 * time.Millisecond)
			return oauthflow.AuthorizedAccount{
				AccessToken:  "refreshed-" + rt,
				RefreshToken: rt,
				ExpiresIn:    3600,
				Expiry:       time.Now().Add(time.Hour),
			}, nil
		},
		WriteCredentials: func(c vault.StoredCredential) error {
			mu.Lock()
			credWrites = append(credWrites, c.Email)
			mu.Unlock()
			return nil
		},
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			activeEmail = target
			hotSwaps = append(hotSwaps, target)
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

	// 1. Launch SwitchManual(target1) when initially IDLE -> turn starts during OAuth refresh (TurnSourceTranscriptMidTurn)!
	errCh1 := make(chan error, 1)
	go func() {
		_, e1 := eng.SwitchManual(context.Background(), "target1@example.com")
		errCh1 <- e1
	}()
	<-refresherEntered
	time.Sleep(150 * time.Millisecond)

	mu.Lock()
	if len(credWrites) != 0 || len(hotSwaps) != 0 {
		wCopy, hCopy := append([]string(nil), credWrites...), append([]string(nil), hotSwaps...)
		mu.Unlock()
		t.Fatalf("must NOT write WinCred or call HotSwapLS when a turn started during OAuth refresh (transcript_mid_turn), got writes=%v hotSwaps=%v", wCopy, hCopy)
	}
	// Transition from transcript_mid_turn to live subagent RUNNING
	midTurns = 0
	liveSubs = 1
	mu.Unlock()

	// 2. Newer SwitchManual(target2) arrives while target1 is waiting inside executePreparedSwitchLocked -> MUST supersede without switchMu deadlock!
	resCh2 := make(chan switcher.SwitchResult, 1)
	errCh2 := make(chan error, 1)
	go func() {
		r2, e2 := eng.SwitchManual(context.Background(), "target2@example.com")
		if e2 != nil {
			errCh2 <- e2
			return
		}
		resCh2 <- r2
	}()
	select {
	case e1 := <-errCh1:
		if e1 == nil {
			t.Fatal("expected superseded target1 switch to return cancellation error")
		}
	case <-time.After(time.Second):
		t.Fatal("deadlock: SwitchManual(target2) failed to supersede target1 waiting post-prepareCredential")
	}

	// Still busy (liveSubs=1) -> target2 MUST NOT fire yet!
	time.Sleep(80 * time.Millisecond)
	mu.Lock()
	if len(hotSwaps) != 0 {
		mu.Unlock()
		t.Fatalf("target2 must NOT call HotSwapLS while liveSubs=1, got %v", hotSwaps)
	}
	liveSubs = 0
	mu.Unlock()

	select {
	case e2 := <-errCh2:
		t.Fatalf("SwitchManual(target2) failed: %v", e2)
	case r2 := <-resCh2:
		if r2.ToEmail != "target2@example.com" {
			t.Fatalf("expected switched to target2@example.com, got %q", r2.ToEmail)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("SwitchManual(target2) did not complete after liveSubs dropped to 0")
	}

	// 3. Direct TriggerAutoSwitch while liveSubs=1 (TurnSourceLanguageServerRPC) MUST also wait for subagent completion!
	_ = vStore.SetAccountStatus("target1@example.com", "off")
	_ = vStore.SetAccountStatus("cur@example.com", "off")
	mu.Lock()
	liveSubs = 1
	hotSwaps = nil
	mu.Unlock()
	gate.EvaluateOnce()

	autoDone := make(chan switcher.SwitchResult, 1)
	autoErr := make(chan error, 1)
	go func() {
		rAuto, eAuto := eng.TriggerAutoSwitch(context.Background(), "quota Gemini 5h 5.0% <= 10.0%")
		if eAuto != nil {
			autoErr <- eAuto
			return
		}
		autoDone <- rAuto
	}()
	time.Sleep(100 * time.Millisecond)
	mu.Lock()
	if len(hotSwaps) != 0 {
		mu.Unlock()
		t.Fatalf("TriggerAutoSwitch must NOT call HotSwapLS while live RPC subagent is running, got %v", hotSwaps)
	}
	liveSubs = 0
	mu.Unlock()

	select {
	case eA := <-autoErr:
		t.Fatalf("TriggerAutoSwitch failed: %v", eA)
	case rA := <-autoDone:
		if rA.ToEmail != "auto@example.com" {
			t.Fatalf("expected TriggerAutoSwitch to land on auto@example.com after subagent finished, got %q", rA.ToEmail)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("TriggerAutoSwitch did not complete after live RPC subagent finished")
	}
}

func TestReconcilePinnedAccount_DefersWhileLiveTurnBusyAndHealsOnceIdle(t *testing.T) {
	var mu sync.Mutex
	activeEmail := "cur@example.com"
	storedEmail := "cur@example.com"
	storedWriter := "agy-purego-1"
	liveSubs := 0
	logoutCalls := 0
	hotSwapCalls := 0

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"cur@example.com", "pinned@example.com", "drifted@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: time.Now().Add(time.Hour), Tier: "PRO", Status: "on",
		})
	}

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			s := liveSubs
			mu.Unlock()
			return 0, s, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASReconcileGuard_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 15 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:    vStore,
		Config:   switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:   switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1"),
		IdleGate: gate,
		PreSwapLogoutLS: func(context.Context) {
			mu.Lock()
			logoutCalls++
			mu.Unlock()
		},
		WriteCredentials: func(c vault.StoredCredential) error {
			mu.Lock()
			storedEmail = c.Email
			storedWriter = "agy-purego-test"
			mu.Unlock()
			return nil
		},
		ReadStoredEmail: func() string {
			mu.Lock()
			defer mu.Unlock()
			return storedEmail
		},
		ReadStoredWriterID: func() string {
			mu.Lock()
			defer mu.Unlock()
			return storedWriter
		},
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			hotSwapCalls++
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

	// 1. Pin onto pinned@example.com while idle
	if _, err := eng.SwitchManual(context.Background(), "pinned@example.com"); err != nil {
		t.Fatalf("initial SwitchManual failed: %v", err)
	}

	// 2. Simulate RAM drift to drifted@example.com while a subagent is actively RUNNING!
	mu.Lock()
	activeEmail = "drifted@example.com"
	liveSubs = 1
	hotSwapCalls = 0
	logoutCalls = 0
	mu.Unlock()
	gate.EvaluateOnce()

	if healed := eng.ReconcilePinnedAccount(context.Background(), "drifted@example.com"); healed {
		t.Fatal("ReconcilePinnedAccount MUST defer while live RPC subagent turn is running")
	}
	mu.Lock()
	if hotSwapCalls != 0 || logoutCalls != 0 {
		mu.Unlock()
		t.Fatalf("expected 0 HotSwapLS and 0 PreSwapLogoutLS while subagent running, got hotSwap=%d logout=%d", hotSwapCalls, logoutCalls)
	}
	// 3. Subagent finishes -> ReconcilePinnedAccount heals cleanly back to pinned@example.com once idle!
	liveSubs = 0
	mu.Unlock()
	gate.EvaluateOnce()

	if healed := eng.ReconcilePinnedAccount(context.Background(), "drifted@example.com"); !healed {
		t.Fatal("expected ReconcilePinnedAccount to heal back to pinned@example.com once subagent is idle")
	}
	mu.Lock()
	gotActive, gotHot, gotLogout := activeEmail, hotSwapCalls, logoutCalls
	mu.Unlock()
	if gotActive != "pinned@example.com" || gotHot != 1 || gotLogout != 1 {
		t.Fatalf("expected post-turn heal to pinned@example.com with hotSwap=1 and logout=1, got active=%q hotSwap=%d logout=%d", gotActive, gotHot, gotLogout)
	}
}

func TestEffectiveBusyStallElapsed_ProtectsTranscriptMidTurnAndReconcileSerializesWithSwitchMu(t *testing.T) {
	// 1. TurnSourceTranscriptMidTurn (<20s inter-step tool->LLM window) MUST be protected up to MaxBusyLiveRPCStallDeferral
	// instead of dropping proactive deferral at 45s!
	if got := switcher.EffectiveBusyStallElapsed(50*time.Second, idlegate.TurnSourceTranscriptMidTurn, 1, 0); got != 0 {
		t.Fatalf("expected EffectiveBusyStallElapsed=0 for 50s TurnSourceTranscriptMidTurn with activeAgent=1, got %v", got)
	}

	// 2. ReconcilePinnedAccount MUST NOT race an in-flight SwitchManual holding switchMu during prepareCredential OAuth refresh!
	var mu sync.Mutex
	activeEmail := "pinned@example.com"
	storedEmail := "pinned@example.com"
	reconcileLogouts := 0

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"pinned@example.com", "target@example.com", "drifted@example.com"} {
		exp := time.Now().Add(time.Hour)
		if em == "target@example.com" {
			exp = time.Now().Add(5 * time.Minute)
		}
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: exp, Tier: "PRO", Status: "on",
		})
	}

	inRefresher := make(chan struct{})
	releaseRefresher := make(chan struct{})
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:  vStore,
		Config: switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas: switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1"),
		Refresher: func(_ context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			close(inRefresher)
			<-releaseRefresher
			return oauthflow.AuthorizedAccount{
				AccessToken: "new-" + rt, RefreshToken: rt, ExpiresIn: 3600, Expiry: time.Now().Add(time.Hour),
			}, nil
		},
		PreSwapLogoutLS: func(context.Context) {
			mu.Lock()
			reconcileLogouts++
			mu.Unlock()
		},
		WriteCredentials: func(c vault.StoredCredential) error {
			mu.Lock()
			storedEmail = c.Email
			mu.Unlock()
			return nil
		},
		ReadStoredEmail: func() string {
			mu.Lock()
			defer mu.Unlock()
			return storedEmail
		},
		ReadStoredWriterID: func() string { return "agy-purego-1" },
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

	if _, err := eng.SwitchManual(context.Background(), "pinned@example.com"); err != nil {
		t.Fatalf("seed SwitchManual(pinned): %v", err)
	}

	swDone := make(chan error, 1)
	go func() {
		_, err := eng.SwitchManual(context.Background(), "target@example.com")
		swDone <- err
	}()
	<-inRefresher

	// While SwitchManual(target) holds switchMu inside Refresher (state is still IDLE!), ReconcilePinnedAccount MUST back off!
	if healed := eng.ReconcilePinnedAccount(context.Background(), "drifted@example.com"); healed {
		close(releaseRefresher)
		t.Fatal("ReconcilePinnedAccount must NOT run concurrently while SwitchManual holds switchMu in prepareCredential")
	}
	mu.Lock()
	gotLogouts := reconcileLogouts
	mu.Unlock()
	close(releaseRefresher)
	if err := <-swDone; err != nil {
		t.Fatalf("SwitchManual(target) failed: %v", err)
	}
	if gotLogouts != 0 {
		t.Fatalf("expected 0 PreSwapLogoutLS calls from concurrent ReconcilePinnedAccount, got %d", gotLogouts)
	}
}

func TestEngine_PostSwitchStaleQuotaStallDoesNotChainSwitchesAndAutoSwitchYieldsToManualSwitch(t *testing.T) {
	var mu sync.Mutex
	activeEmail := "cur@example.com"
	liveAgents := 0
	var stallAt time.Time
	var hotSwaps []string

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"cur@example.com", "backup1@example.com", "backup2@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: time.Now().Add(time.Hour), Tier: "PRO", Status: "on",
		})
	}
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	_, _ = cfgStore.Modify(func(c switcher.Config) switcher.Config {
		c.AutoSwitchEnabled = true
		c.AutoResumeStalled = false
		return c
	})
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	qs.Set(switcher.AccountQuota{Email: "cur@example.com", Tier: "PRO", TierVerified: true, ProjectID: "p", WeeklyFraction: 0.90, FiveHourFraction: 0.04})
	qs.Set(switcher.AccountQuota{Email: "backup1@example.com", Tier: "PRO", TierVerified: true, ProjectID: "p", WeeklyFraction: 0.96, FiveHourFraction: 0.96})
	qs.Set(switcher.AccountQuota{Email: "backup2@example.com", Tier: "PRO", TierVerified: true, ProjectID: "p", WeeklyFraction: 0.94, FiveHourFraction: 0.94})

	stallAt = time.Now().Add(-3 * time.Second)
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			a := liveAgents
			mu.Unlock()
			return a, 0, idlegate.TurnSourceLanguageServerRPC, nil
		}),
		idlegate.WithQuotaStalledDetailedChecker(func(time.Time) (bool, time.Time, error) {
			mu.Lock()
			at := stallAt
			mu.Unlock()
			return !at.IsZero(), at, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASNoStaleChain_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 25 * time.Millisecond,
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
			mu.Lock()
			activeEmail = target
			hotSwaps = append(hotSwaps, target)
			mu.Unlock()
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			em := activeEmail
			mu.Unlock()
			fh := 0.96
			if em == "cur@example.com" {
				fh = 0.04
			}
			return &idlegate.UserQuotaCreditsSummary{
				Email: em, ActiveModelPool: "gemini", ActiveModelFraction: fh, HasActiveModelQuota: true,
			}
		},
	})

	// 1. Switch from cur@example.com -> backup1@example.com resolves the pre-switch stallAt timestamp!
	res, err := eng.TriggerAutoSwitch(context.Background(), "quota_stalled")
	if err != nil || res.ToEmail != "backup1@example.com" {
		t.Fatalf("expected initial switch to backup1@example.com, got res=%+v err=%v", res, err)
	}
	gate.EvaluateOnce()
	if gate.Status().QuotaStalled {
		t.Fatal("expected IdleGate QuotaStalled=false on backup1@example.com despite untouched pre-switch stalled transcript")
	}

	// 2. Start a live RPC turn on backup1@example.com, queue BOTH TriggerAutoSwitch and SwitchManual(backup2@example.com):
	// both must wait for the turn to complete, and once SwitchManual lands on backup2@example.com, TriggerAutoSwitch must bow out without double-switching!
	mu.Lock()
	liveAgents = 1
	mu.Unlock()
	gate.EvaluateOnce()

	manualDone := make(chan error, 1)
	autoDone := make(chan switcher.SwitchResult, 1)
	go func() {
		_, mErr := eng.SwitchManual(context.Background(), "backup2@example.com")
		manualDone <- mErr
	}()
	time.Sleep(80 * time.Millisecond)
	go func() {
		aRes, _ := eng.TriggerAutoSwitch(context.Background(), "queued_auto")
		autoDone <- aRes
	}()
	time.Sleep(120 * time.Millisecond)

	mu.Lock()
	if len(hotSwaps) != 1 {
		hsCopy := append([]string(nil), hotSwaps...)
		mu.Unlock()
		t.Fatalf("expected zero mid-turn switches while liveAgents=1 on backup1@example.com, got hotSwaps=%v", hsCopy)
	}
	liveAgents = 0
	mu.Unlock()

	if mErr := <-manualDone; mErr != nil {
		t.Fatalf("SwitchManual(backup2) failed after turn finished: %v", mErr)
	}
	<-autoDone

	mu.Lock()
	finalActive := activeEmail
	finalSwaps := append([]string(nil), hotSwaps...)
	mu.Unlock()
	if finalActive != "backup2@example.com" || len(finalSwaps) != 2 {
		t.Fatalf("expected exactly 2 total hot-swaps ([backup1 backup2]) with TriggerAutoSwitch yielding to completed manual switch, got active=%q swaps=%v", finalActive, finalSwaps)
	}
}

func TestPendingSwitch_DynamicCountersTimelineCancelQueueAndLiveQuotaRefresh(t *testing.T) {
	var mu sync.Mutex
	activeEmail := "cur@example.com"
	liveAgents := 4
	liveSubs := 3
	countingActiveFetches := false
	quotaFetchCalls := 0

	qSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isActiveTok := strings.Contains(r.Header.Get("Authorization"), "tok-cur@example.com")
		switch {
		case strings.Contains(r.URL.Path, "loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "proj-1",
				"currentTier":             map[string]any{"id": "g1-ultra-tier", "name": "Google AI Ultra"},
			})
		case strings.Contains(r.URL.Path, "retrieveUserQuotaSummary"):
			mu.Lock()
			if countingActiveFetches && isActiveTok {
				quotaFetchCalls++
			}
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"buckets": []any{
					map[string]any{
						"modelId":           "gemini-2.5-pro",
						"remainingFraction": 0.78,
						"resetTime":         time.Now().UTC().Add(3 * time.Hour).Format(time.RFC3339),
					},
				},
			})
		case strings.Contains(r.URL.Path, "fetchAvailableModels"):
			_ = json.NewEncoder(w).Encode(map[string]any{})
		default:
			http.NotFound(w, r)
		}
	}))
	defer qSrv.Close()

	tmp := t.TempDir()
	timelineDir := filepath.Join(tmp, "timeline")
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"cur@example.com", "next@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email: em, AccessToken: "tok-" + em, RefreshToken: "rt-" + em,
			Expiry: time.Now().Add(time.Hour), Tier: "ULTRA", Status: "on",
		})
	}
	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			a, s := liveAgents, liveSubs
			mu.Unlock()
			return a, s, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASPendingObs_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 20 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), qSrv.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		IdleGate:         gate,
		TimelineDirs:     []string{timelineDir},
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
			return &idlegate.UserQuotaCreditsSummary{
				Email: em, ActiveModelPool: "gemini", ActiveModelFraction: 0.78, HasActiveModelQuota: true,
			}
		},
	})

	runCtx, cancelRun := context.WithCancel(context.Background())
	runDone := make(chan struct{})
	go func() {
		defer close(runDone)
		eng.Run(runCtx)
	}()
	defer func() {
		cancelRun()
		<-runDone
		time.Sleep(50 * time.Millisecond)
	}()

	// 1. QueueOrExecuteManualSwitch MUST return queued=true in <400ms without blocking while 4 Agents & 3 Subagents are active!
	t0 := time.Now()
	qRes, queued, qErr := eng.QueueOrExecuteManualSwitch(context.Background(), "next@example.com", switcher.ManualSwitchOptions{}, 80*time.Millisecond)
	if qErr != nil || !queued || qRes.ToEmail != "next@example.com" || time.Since(t0) > 600*time.Millisecond {
		t.Fatalf("expected non-blocking queued=true for next@example.com, got queued=%v res=%+v err=%v dur=%v", queued, qRes, qErr, time.Since(t0))
	}

	st1 := eng.Status()
	if st1.State != switcher.StateWaitingIdle || st1.PendingTargetEmail != "next@example.com" || st1.PendingMode != "manual" || st1.WaitingSince.IsZero() {
		t.Fatalf("expected WAITING_IDLE with PendingTargetEmail=next@example.com PendingMode=manual, got state=%q target=%q mode=%q since=%v", st1.State, st1.PendingTargetEmail, st1.PendingMode, st1.WaitingSince)
	}
	if !strings.Contains(st1.StatusMessage, "4 Agent, 3 Subagent") {
		t.Fatalf("expected initial 4 Agent, 3 Subagent in StatusMessage, got %q", st1.StatusMessage)
	}

	// 2. When active turns drop to 2 Agent, 1 Subagent, StatusMessage MUST dynamically update AND Engine.Run MUST still refresh active quota!
	mu.Lock()
	countingActiveFetches = true
	quotaFetchCalls = 0
	liveAgents = 2
	liveSubs = 1
	mu.Unlock()

	deadline := time.Now().Add(2500 * time.Millisecond)
	sawDynamicMsg := false
	for time.Now().Before(deadline) {
		stNow := eng.Status()
		if strings.Contains(stNow.StatusMessage, "2 Agent, 1 Subagent") {
			sawDynamicMsg = true
		}
		mu.Lock()
		fetches := quotaFetchCalls
		mu.Unlock()
		if sawDynamicMsg && fetches > 0 {
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	if !sawDynamicMsg {
		t.Fatalf("expected StatusMessage to dynamically update to 2 Agent, 1 Subagent, got %q", eng.Status().StatusMessage)
	}
	mu.Lock()
	gotFetches := quotaFetchCalls
	mu.Unlock()
	if gotFetches == 0 {
		t.Fatal("expected Engine.Run to keep polling active account Cloud Code quota while in WAITING_IDLE")
	}

	// 3. CancelPendingManualSwitch MUST cancel the queued manual switch cleanly and restore StateIdle + log WAIT_IDLE_START & WAIT_IDLE_CANCEL!
	if !eng.CancelPendingManualSwitch() {
		t.Fatal("expected CancelPendingManualSwitch()=true while manual switch is waiting")
	}
	time.Sleep(90 * time.Millisecond)
	stAfterCancel := eng.Status()
	if stAfterCancel.State != switcher.StateIdle || stAfterCancel.PendingTargetEmail != "" || stAfterCancel.PendingMode != "" {
		t.Fatalf("expected clean StateIdle after CancelPendingManualSwitch, got state=%q target=%q mode=%q msg=%q", stAfterCancel.State, stAfterCancel.PendingTargetEmail, stAfterCancel.PendingMode, stAfterCancel.StatusMessage)
	}

	entries, _ := os.ReadDir(timelineDir)
	var logContent string
	for _, ent := range entries {
		raw, _ := os.ReadFile(filepath.Join(timelineDir, ent.Name()))
		logContent += string(raw)
	}
	if !strings.Contains(logContent, "WAIT_IDLE_START") || !strings.Contains(logContent, "WAIT_IDLE_CANCEL") {
		t.Fatalf("expected switch_timeline log to record WAIT_IDLE_START and WAIT_IDLE_CANCEL, got:\n%s", logContent)
	}

	// 4. Re-queue and let turns finish -> switch MUST auto-complete and clear pending metadata!
	_, queued2, qErr2 := eng.QueueOrExecuteManualSwitch(context.Background(), "next@example.com", switcher.ManualSwitchOptions{}, 60*time.Millisecond)
	if qErr2 != nil || !queued2 {
		t.Fatalf("expected second queue=true, got queued=%v err=%v", queued2, qErr2)
	}
	mu.Lock()
	liveAgents = 0
	liveSubs = 0
	mu.Unlock()

	doneDeadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(doneDeadline) {
		mu.Lock()
		curAct := activeEmail
		mu.Unlock()
		if curAct == "next@example.com" && eng.Status().State == switcher.StateIdle {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	mu.Lock()
	finalEmail := activeEmail
	mu.Unlock()
	stFinal := eng.Status()
	if finalEmail != "next@example.com" || stFinal.PendingTargetEmail != "" || stFinal.PendingMode != "" {
		t.Fatalf("expected queued switch to complete to next@example.com and clear pending fields, got active=%q state=%q pending=%q", finalEmail, stFinal.State, stFinal.PendingTargetEmail)
	}
}
