package switcher_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/ccpaproxy"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

// TestNoFalseUserCancel_PersistentAuthInvalidNeverForceCommitsHotSwapWhilePerStepProxyBusy reproduces the exact
// 21:34:26 production bug where real language_server.exe GetAuthStatus continued returning valid=false after
// healBusyWinCredPlaceholderLease wrote a synthetic .agy-lease-N token, causing CommitDeferredWinCredIfSafe to set
// authBroken=true, bypass busy=true, and invoke HotSwapLS -> CancelAllActive() (EXECUTOR_TERMINATION_REASON_USER_CANCELED).
func TestNoFalseUserCancel_PersistentAuthInvalidNeverForceCommitsHotSwapWhilePerStepProxyBusy(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	now := time.Now()
	for _, em := range []string{"stale-ram@example.com", "active-proxy@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "tok-" + em,
			RefreshToken: "rt-" + em,
			Expiry:       now.Add(time.Hour),
			ProjectID:    "aicode-consumers",
			Tier:         "PRO",
			Status:       "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	var mu sync.Mutex
	liveAgents := 1
	fullWrites := 0
	hotSwaps := 0
	leaseExts := 0
	wcState := switcher.WinCredLeaseState{
		Email:        "stale-ram@example.com",
		AccessToken:  "tok-stale-ram",
		RefreshToken: "rt-stale-ram",
		Expiry:       now.Add(-2 * time.Minute),
	}

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			defer mu.Unlock()
			return liveAgents, 0, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASNoFalseCancelAuth_%d`, time.Now().UnixNano()),
		PollInterval:    15 * time.Millisecond,
		ReleaseDebounce: 15 * time.Millisecond,
		Enabled:         true,
	})
	if err != nil {
		t.Fatal(err)
	}
	gate.EvaluateOnce()

	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"ok\":true}\n\n")
	}))
	defer up.Close()

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:    vStore,
		Config:   switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:   switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), ""),
		IdleGate: gate,
		ReadStoredEmail: func() string {
			mu.Lock()
			defer mu.Unlock()
			return wcState.Email
		},
		ReadWinCredState: func() (switcher.WinCredLeaseState, bool) {
			mu.Lock()
			defer mu.Unlock()
			return wcState, true
		},
		ExtendWinCredLease: func(email string, newTok string, newExp time.Time) error {
			mu.Lock()
			leaseExts++
			wcState.Email = email
			wcState.AccessToken = newTok
			wcState.Expiry = newExp
			mu.Unlock()
			return nil
		},
		SyncSameAccountSessionLS: func(context.Context) int {
			// Real language_server.exe still keeps GetAuthStatus == invalid for a revoked/synthetic placeholder token!
			return 1
		},
		CheckHubsAuthValid: func(context.Context) (bool, int) {
			// Persistently returns invalid (false, 1) even after placeholder lease extension!
			return false, 1
		},
		WriteCredentials: func(cred vault.StoredCredential) error {
			mu.Lock()
			fullWrites++
			wcState.Email = cred.Email
			wcState.AccessToken = cred.AccessToken
			wcState.Expiry = cred.Expiry
			mu.Unlock()
			return nil
		},
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			hotSwaps++
			mu.Unlock()
			return target, true, nil
		},
		BindCloudCodeURL: func(context.Context, string) ([]uint32, error) {
			return []uint32{28116}, nil
		},
		ForceBindCloudCodeURL: func(context.Context, string) ([]uint32, error) {
			return []uint32{28116}, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			mu.Lock()
			em := wcState.Email
			mu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{Email: em, ActiveModelPool: "gemini"}
		},
	})

	proxyRef := eng.AttachNewCloudCodeProxy(up.URL)
	proxyHTTP := httptest.NewServer(proxyRef)
	defer proxyHTTP.Close()
	eng.SetProxyEndpointURL(proxyHTTP.URL + ccpaproxy.DefaultMountPrefix)

	// Switch to active-proxy@example.com while busy -> deferred WinCred pending
	if _, err := eng.SwitchManualWithOptions(context.Background(), "active-proxy@example.com", switcher.ManualSwitchOptions{}); err != nil {
		t.Fatalf("per-step switch failed: %v", err)
	}

	// CommitDeferredWinCredIfSafe runs while agent is BUSY and CheckHubsAuthValid persistently returns false:
	// MUST NOT force-commit or call HotSwapLS (which triggers CancelAllActive -> USER_CANCELED)!
	if committed := eng.CommitDeferredWinCredIfSafe(context.Background()); committed {
		t.Fatal("CRITICAL: CommitDeferredWinCredIfSafe force-committed cross-account WinCred while agent was BUSY and per-step proxy was active!")
	}
	mu.Lock()
	gotWritesWhileBusy := fullWrites
	gotSwapsWhileBusy := hotSwaps
	mu.Unlock()
	if gotWritesWhileBusy != 0 || gotSwapsWhileBusy != 0 || !eng.Status().DeferredWinCredPending {
		t.Fatalf("expected 0 fullWrites and 0 hotSwaps while busy (preventing CancelAllActive), got writes=%d swaps=%d deferred=%v", gotWritesWhileBusy, gotSwapsWhileBusy, eng.Status().DeferredWinCredPending)
	}

	// Once the agent finishes naturally, CommitDeferredWinCredIfSafe commits cleanly!
	mu.Lock()
	liveAgents = 0
	mu.Unlock()
	gate.EvaluateOnce()
	if !eng.CommitDeferredWinCredIfSafe(context.Background()) {
		t.Fatal("expected CommitDeferredWinCredIfSafe to commit once agent became idle")
	}
	mu.Lock()
	gotSwapsIdle := hotSwaps
	mu.Unlock()
	if gotSwapsIdle != 1 || eng.Status().DeferredWinCredPending {
		t.Fatalf("expected 1 clean idle HotSwapLS after turn finished, got swaps=%d deferred=%v", gotSwapsIdle, eng.Status().DeferredWinCredPending)
	}
}

// TestNoFalseUserCancel_SQLiteFallbackAndInFlightStreamBlockDeferredCommitAndReconcile verifies that neither a 2.5s
// GetAllCascadeTrajectories RPC timeout falling back to TurnSourceSQLiteFallback nor an active SSE stream in flight
// through ccpaproxy allows CommitDeferredWinCredIfSafe or ReconcilePinnedAccount to fire HotSwapLS/PreSwapLogoutLS mid-turn.
func TestNoFalseUserCancel_SQLiteFallbackAndInFlightStreamBlockDeferredCommitAndReconcile(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	now := time.Now()
	for _, em := range []string{"pinned@example.com", "rogue-ram@example.com", "proxy-next@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "tok-" + em,
			RefreshToken: "rt-" + em,
			Expiry:       now.Add(time.Hour),
			ProjectID:    "aicode-consumers",
			Tier:         "PRO",
			Status:       "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	var mu sync.Mutex
	turnCount := 1
	turnSrc := idlegate.TurnSourceSQLiteFallback
	storedEmail := "pinned@example.com"
	hotSwaps := 0
	logouts := 0

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			mu.Lock()
			defer mu.Unlock()
			return turnCount, 0, turnSrc, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASNoFalseCancelSQLite_%d`, time.Now().UnixNano()),
		PollInterval:    15 * time.Millisecond,
		ReleaseDebounce: 15 * time.Millisecond,
		Enabled:         true,
	})
	if err != nil {
		t.Fatal(err)
	}
	gate.EvaluateOnce()

	streamStarted := make(chan struct{})
	releaseStream := make(chan struct{})
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "data: {\"chunk\":1}\n\n")
		if fl, ok := w.(http.Flusher); ok {
			fl.Flush()
		}
		select {
		case <-streamStarted:
		default:
			close(streamStarted)
		}
		<-releaseStream
		_, _ = io.WriteString(w, "data: {\"chunk\":2}\n\n")
	}))
	defer up.Close()

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:    vStore,
		Config:   switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:   switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), ""),
		IdleGate: gate,
		ReadStoredEmail: func() string {
			mu.Lock()
			defer mu.Unlock()
			return storedEmail
		},
		ReadStoredWriterID: func() string {
			return "agy-purego-v2"
		},
		PreSwapLogoutLS: func(context.Context) {
			mu.Lock()
			logouts++
			mu.Unlock()
		},
		WriteCredentials: func(cred vault.StoredCredential) error {
			mu.Lock()
			storedEmail = cred.Email
			mu.Unlock()
			return nil
		},
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			mu.Lock()
			hotSwaps++
			mu.Unlock()
			return target, true, nil
		},
		BindCloudCodeURL: func(context.Context, string) ([]uint32, error) {
			return []uint32{28116}, nil
		},
		ForceBindCloudCodeURL: func(context.Context, string) ([]uint32, error) {
			return []uint32{28116}, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "pinned@example.com", ActiveModelPool: "gemini"}
		},
	})

	proxyRef := eng.AttachNewCloudCodeProxy(up.URL)
	proxyHTTP := httptest.NewServer(proxyRef)
	defer proxyHTTP.Close()
	eng.SetProxyEndpointURL(proxyHTTP.URL + ccpaproxy.DefaultMountPrefix)

	// Seed pinnedEmail = pinned@example.com, then test ReconcilePinnedAccount against rogue-ram@example.com
	// while TurnSource == TurnSourceSQLiteFallback and turnCount == 1: MUST NOT call PreSwapLogoutLS / HotSwapLS!
	_ = eng.ReconcilePinnedAccount(context.Background(), "pinned@example.com")
	if reconciled := eng.ReconcilePinnedAccount(context.Background(), "rogue-ram@example.com"); reconciled {
		t.Fatal("CRITICAL: ReconcilePinnedAccount fired PreSwapLogoutLS/HotSwapLS while TurnSourceSQLiteFallback reported 1 active turn!")
	}

	// Switch to proxy-next@example.com while TurnSource == TurnSourceSQLiteFallback (1 active turn):
	// MUST take the 0-cancel Per-Step Proxy switch path (hotSwaps == 0, DeferredWinCredPending == true)!
	if _, err := eng.SwitchManualWithOptions(context.Background(), "proxy-next@example.com", switcher.ManualSwitchOptions{}); err != nil {
		t.Fatalf("SwitchManualWithOptions failed: %v", err)
	}
	if !eng.Status().DeferredWinCredPending {
		t.Fatal("expected SwitchManualWithOptions during TurnSourceSQLiteFallback busy turn to use Per-Step Proxy and defer WinCred!")
	}
	if eng.CommitDeferredWinCredIfSafe(context.Background()) {
		t.Fatal("CRITICAL: CommitDeferredWinCredIfSafe committed during TurnSourceSQLiteFallback active turn!")
	}

	// Now simulate IdleGate momentarily reporting 0 turns (inter-step RPC race), WHILE an active SSE stream is in flight!
	mu.Lock()
	turnCount = 0
	turnSrc = idlegate.TurnSourceLanguageServerRPC
	mu.Unlock()
	gate.EvaluateOnce()

	reqErrCh := make(chan error, 1)
	go func() {
		resp, postErr := http.Post(
			proxyHTTP.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
			"application/json",
			strings.NewReader(`{"project":"aicode-consumers","request":{"contents":[]}}`),
		)
		if postErr != nil {
			reqErrCh <- postErr
			return
		}
		_, _ = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		reqErrCh <- nil
	}()
	<-streamStarted

	if proxyRef.InFlightSteps() != 1 {
		t.Fatalf("expected InFlightSteps == 1 while SSE stream open, got %d", proxyRef.InFlightSteps())
	}
	if eng.CommitDeferredWinCredIfSafe(context.Background()) {
		close(releaseStream)
		t.Fatal("CRITICAL: CommitDeferredWinCredIfSafe committed while an SSE generation stream was actively in flight!")
	}
	mu.Lock()
	gotSwapsMidStream := hotSwaps
	gotLogoutsMidStream := logouts
	mu.Unlock()
	if gotSwapsMidStream != 0 || gotLogoutsMidStream != 0 {
		close(releaseStream)
		t.Fatalf("expected 0 HotSwapLS and 0 PreSwapLogoutLS across SQLite fallback + in-flight stream, got swaps=%d logouts=%d", gotSwapsMidStream, gotLogoutsMidStream)
	}

	close(releaseStream)
	if rErr := <-reqErrCh; rErr != nil {
		t.Fatalf("SSE stream failed: %v", rErr)
	}
	if !eng.CommitDeferredWinCredIfSafe(context.Background()) {
		t.Fatal("expected CommitDeferredWinCredIfSafe to succeed once stream closed and turns == 0")
	}
}

// TestNoFalseUserCancel_ZeroMidStreamEndpointEpochResetsDuringEnsureBoundSwitchAndLease verifies that periodic
// EnsureCloudCodeProxyBound, per-step switches, and MaintainWinCredSessionLease do NOT call SetCloudCodeURLRPC
// (which triggers CodeAssistClient.SetEndpointURL -> resetCaches(true) -> advanceAuthEpoch) while InFlightSteps > 0
// on already-bound hubs, and instead flush the rebind at the exact step boundary when InFlightSteps reaches 0.
func TestNoFalseUserCancel_ZeroMidStreamEndpointEpochResetsDuringEnsureBoundSwitchAndLease(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	now := time.Now()
	for _, em := range []string{"cur-pro@example.com", "next-pro@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "tok-" + em,
			RefreshToken: "rt-" + em,
			Expiry:       now.Add(10 * time.Minute),
			ProjectID:    "aicode-consumers",
			Tier:         "PRO",
			Status:       "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	det := idlegate.NewDetector(
		idlegate.WithProcessScanner(func() ([]idlegate.ProcessInfo, error) { return nil, nil }),
		idlegate.WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			return 1, 0, idlegate.TurnSourceLanguageServerRPC, nil
		}),
	)
	gate, err := idlegate.NewGate(det, idlegate.GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASNoFalseCancelStream_%d`, time.Now().UnixNano()),
		PollInterval:    15 * time.Millisecond,
		ReleaseDebounce: 15 * time.Millisecond,
		Enabled:         true,
	})
	if err != nil {
		t.Fatal(err)
	}
	gate.EvaluateOnce()

	streamStarted := make(chan struct{})
	releaseStream := make(chan struct{})
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "data: {\"chunk\":1}\n\n")
		if fl, ok := w.(http.Flusher); ok {
			fl.Flush()
		}
		select {
		case <-streamStarted:
		default:
			close(streamStarted)
		}
		<-releaseStream
		_, _ = io.WriteString(w, "data: {\"chunk\":2}\n\n")
	}))
	defer up.Close()

	var bindCalls atomic.Int32
	wcState := switcher.WinCredLeaseState{
		Email:        "cur-pro@example.com",
		AccessToken:  "tok-cur-pro@example.com",
		RefreshToken: "rt-cur-pro@example.com",
		Expiry:       now.Add(10 * time.Minute),
	}

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:    vStore,
		Config:   switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:   switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), ""),
		IdleGate: gate,
		ReadStoredEmail: func() string {
			return wcState.Email
		},
		ReadWinCredState: func() (switcher.WinCredLeaseState, bool) {
			return wcState, true
		},
		ExtendWinCredLease: func(email, tok string, exp time.Time) error {
			wcState.Email = email
			wcState.AccessToken = tok
			wcState.Expiry = exp
			return nil
		},
		SyncSameAccountSessionLS: func(context.Context) int { return 1 },
		Refresher: func(_ context.Context, _ string) (oauthflow.AuthorizedAccount, error) {
			return oauthflow.AuthorizedAccount{
				AccessToken: "tok-refreshed-cur",
				Expiry:      time.Now().Add(58 * time.Minute),
			}, nil
		},
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			return target, true, nil
		},
		BindCloudCodeURL: func(context.Context, string) ([]uint32, error) {
			bindCalls.Add(1)
			return []uint32{28116}, nil
		},
		ForceBindCloudCodeURL: func(context.Context, string) ([]uint32, error) {
			bindCalls.Add(1)
			return []uint32{28116}, nil
		},
		RefreshHubModels: func(context.Context) {},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "cur-pro@example.com", ActiveModelPool: "gemini"}
		},
	})

	proxyRef := eng.AttachNewCloudCodeProxy(up.URL)
	proxyHTTP := httptest.NewServer(proxyRef)
	defer proxyHTTP.Close()
	eng.SetProxyEndpointURL(proxyHTTP.URL + ccpaproxy.DefaultMountPrefix)

	reqDone := make(chan error, 1)
	go func() {
		resp, postErr := http.Post(
			proxyHTTP.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
			"application/json",
			strings.NewReader(`{"project":"aicode-consumers","request":{"contents":[]}}`),
		)
		if postErr != nil {
			reqDone <- postErr
			return
		}
		_, _ = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		reqDone <- nil
	}()
	<-streamStarted

	// Reset counter once the SSE stream is actively open (InFlightSteps == 1).
	bindCalls.Store(0)

	// 1. Periodic 3s Engine.Run EnsureCloudCodeProxyBound tick while stream is active:
	_ = eng.EnsureCloudCodeProxyBound(context.Background())
	// 2. Busy per-step switch while stream is active:
	if _, swErr := eng.SwitchManualWithOptions(context.Background(), "next-pro@example.com", switcher.ManualSwitchOptions{}); swErr != nil {
		close(releaseStream)
		t.Fatalf("per-step switch during stream failed: %v", swErr)
	}
	// 3. Proactive lease refresh while stream is active:
	_ = eng.MaintainWinCredSessionLease(context.Background())
	time.Sleep(60 * time.Millisecond)

	if midCalls := bindCalls.Load(); midCalls != 0 {
		close(releaseStream)
		t.Fatalf("CRITICAL: expected 0 SetCloudCodeURL bind calls while SSE stream is in flight (InFlightSteps=1), got %d", midCalls)
	}

	// Release stream -> OnStepIdle MUST immediately flush the deferred rebind!
	close(releaseStream)
	if rErr := <-reqDone; rErr != nil {
		t.Fatalf("stream failed: %v", rErr)
	}

	deadline := time.Now().Add(800 * time.Millisecond)
	for time.Now().Before(deadline) && bindCalls.Load() == 0 {
		time.Sleep(15 * time.Millisecond)
	}
	if postCalls := bindCalls.Load(); postCalls < 1 {
		t.Fatalf("expected OnStepIdle to flush deferred SetCloudCodeURL rebind immediately after stream closed, got %d", postCalls)
	}
}
