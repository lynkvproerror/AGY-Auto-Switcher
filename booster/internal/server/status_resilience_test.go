package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/systray"
	"as-oauth-booster/internal/vault"
)

type blockingSystrayCtrl struct {
	calls   atomic.Int32
	entered chan struct{}
	release chan struct{}
}

func (b *blockingSystrayCtrl) Start() error              { return nil }
func (b *blockingSystrayCtrl) Stop()                     {}
func (b *blockingSystrayCtrl) ShowWindow() (bool, error)   { return true, nil }
func (b *blockingSystrayCtrl) HideWindow() (bool, error)   { return true, nil }
func (b *blockingSystrayCtrl) ToggleWindow() (bool, error) { return true, nil }
func (b *blockingSystrayCtrl) RefreshTooltip()             {}
func (b *blockingSystrayCtrl) Status() systray.Status {
	b.calls.Add(1)
	select {
	case b.entered <- struct{}{}:
	default:
	}
	<-b.release
	return systray.Status{Supported: true, Running: true, WindowVisible: true}
}

func newTestResilienceServer(t *testing.T) (*Server, *vault.MultiStore) {
	t.Helper()
	store := vault.NewMultiStore([]string{filepath.Join(t.TempDir(), "antigravity")})
	flow := oauthflow.NewManager(oauthflow.Config{
		ClientID:     "cid",
		ClientSecret: "csec",
	})
	return New(store, flow, nil), store
}

func TestQueryCreditsBounded_SingleflightCoalescesSlowCalls(t *testing.T) {
	var calls atomic.Int32
	release := make(chan struct{})
	fn := func() *idlegate.UserQuotaCreditsSummary {
		calls.Add(1)
		<-release
		return &idlegate.UserQuotaCreditsSummary{Email: "ok@example.com"}
	}

	s, _ := newTestResilienceServer(t)
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := s.queryCreditsBoundedCoalesced(fn, 60*time.Millisecond); got != nil {
				t.Errorf("expected nil on timeout, got %+v", got)
			}
		}()
	}
	wg.Wait()
	if got := calls.Load(); got != 1 {
		close(release)
		t.Fatalf("expected singleflight to invoke slow credits querier once, got %d", got)
	}
	close(release)
	time.Sleep(25 * time.Millisecond)
	if got := s.queryCreditsBoundedCoalesced(fn, 100*time.Millisecond); got == nil || got.Email != "ok@example.com" {
		t.Fatalf("expected subsequent healthy call to succeed, got %+v", got)
	}
}

func TestQuerySystrayStatusBounded_SingleflightCoalescesSlowCalls(t *testing.T) {
	ctrl := &blockingSystrayCtrl{
		entered: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
	s, _ := newTestResilienceServer(t)
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			st := s.querySystrayStatusBoundedCoalesced(ctrl, 60*time.Millisecond)
			if st == nil || !st.Running {
				t.Errorf("expected fallback Running=true status, got %+v", st)
			}
		}()
	}
	wg.Wait()
	if got := ctrl.calls.Load(); got != 1 {
		close(ctrl.release)
		t.Fatalf("expected singleflight to invoke slow systray.Status once, got %d", got)
	}
	close(ctrl.release)
	time.Sleep(25 * time.Millisecond)
}

func TestStatusResilience_ServesStaleSnapshotWhenDependencyStalls(t *testing.T) {
	s, store := newTestResilienceServer(t)
	if err := store.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "cached@example.com",
		AccessToken:  "ya29.tok",
		RefreshToken: "1//rt",
		ExpiresIn:    3600,
		Expiry:       time.Now().Add(time.Hour),
		Tier:         "PRO",
		Status:       "on",
	}); err != nil {
		t.Fatal(err)
	}
	s.SetStatusWaitBudget(120 * time.Millisecond)
	s.SetStatusUnhealthyStaleAfter(200 * time.Millisecond)

	// 1. Prime a healthy snapshot
	h := s.Handler()
	req1 := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("initial /api/status failed: %d %s", rec1.Code, rec1.Body.String())
	}

	// 2. Inject a blocked status dependency beyond wait budget
	release := make(chan struct{})
	s.SetStatusExtraProbeForTest(func() { <-release })
	defer close(release)

	start := time.Now()
	req2 := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if elapsed := time.Since(start); elapsed > 600*time.Millisecond {
		t.Fatalf("expected stale /api/status fallback promptly, took %v", elapsed)
	}
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 stale snapshot, got %d %s", rec2.Code, rec2.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec2.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	meta, _ := payload["status_meta"].(map[string]any)
	if meta == nil || meta["stale"] != true {
		t.Fatalf("expected status_meta.stale=true, got %+v", payload["status_meta"])
	}

	// 3. After exceeding unhealthy stale threshold, status_meta.stale_unhealthy MUST flip true
	time.Sleep(240 * time.Millisecond)
	req3 := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	if err := json.Unmarshal(rec3.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	meta, _ = payload["status_meta"].(map[string]any)
	if meta == nil || meta["stale_unhealthy"] != true {
		t.Fatalf("expected status_meta.stale_unhealthy=true after prolonged hang, got %+v", payload["status_meta"])
	}
}

func TestDebugGoroutines_LoopbackOnly(t *testing.T) {
	s, _ := newTestResilienceServer(t)
	h := s.Handler()

	// Non-loopback must be denied
	reqExt := httptest.NewRequest(http.MethodGet, "/debug/goroutines", nil)
	reqExt.RemoteAddr = "192.168.1.50:54321"
	recExt := httptest.NewRecorder()
	h.ServeHTTP(recExt, reqExt)
	if recExt.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-loopback /debug/goroutines, got %d", recExt.Code)
	}

	// Loopback must return goroutine dump text
	reqLocal := httptest.NewRequest(http.MethodGet, "/debug/goroutines", nil)
	reqLocal.RemoteAddr = "127.0.0.1:54321"
	recLocal := httptest.NewRecorder()
	h.ServeHTTP(recLocal, reqLocal)
	if recLocal.Code != http.StatusOK {
		t.Fatalf("expected 200 for loopback /debug/goroutines, got %d", recLocal.Code)
	}
	if !strings.Contains(recLocal.Body.String(), "goroutine ") {
		t.Fatalf("expected runtime stack dump text, got %q", recLocal.Body.String())
	}
}

func TestStatusResilience_ConcurrentBurstReturns200ForAllWaiters(t *testing.T) {
	s, store := newTestResilienceServer(t)
	if err := store.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "burst@example.com",
		AccessToken:  "ya29.tok",
		RefreshToken: "1//rt",
		ExpiresIn:    3600,
		Expiry:       time.Now().Add(time.Hour),
		Tier:         "PRO",
		Status:       "on",
	}); err != nil {
		t.Fatal(err)
	}
	// Make build take ~30ms so all 40 goroutines coalesce onto a single in-flight build
	s.SetStatusExtraProbeForTest(func() { time.Sleep(30 * time.Millisecond) })
	s.SetStatusWaitBudget(2 * time.Second)

	h := s.Handler()
	var wg sync.WaitGroup
	errCh := make(chan string, 40)
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				errCh <- "status code=" + string(rune('0'+rec.Code/100)) + " body=" + rec.Body.String()
				return
			}
			var payload map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				errCh <- "json err=" + err.Error()
				return
			}
			accs, _ := payload["accounts"].([]any)
			if len(accs) != 1 {
				errCh <- "expected 1 account"
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for msg := range errCh {
		t.Fatalf("concurrent /api/status waiter failed (singleflight broadcast bug!): %s", msg)
	}

	// Verify coalesced credits & systray helpers broadcast the REAL result to ALL concurrent waiters
	var cCalls atomic.Int32
	cFn := func() *idlegate.UserQuotaCreditsSummary {
		cCalls.Add(1)
		time.Sleep(25 * time.Millisecond)
		return &idlegate.UserQuotaCreditsSummary{Email: "shared@example.com"}
	}
	var cNilCount atomic.Int32
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := s.queryCreditsBoundedCoalesced(cFn, 500*time.Millisecond); got == nil || got.Email != "shared@example.com" {
				cNilCount.Add(1)
			}
		}()
	}
	wg.Wait()
	if cNilCount.Load() != 0 {
		t.Fatalf("expected all 20 coalesced credits waiters to get result, %d got nil/wrong", cNilCount.Load())
	}

	ctrl := &blockingSystrayCtrl{
		entered: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
	go func() {
		<-ctrl.entered
		time.Sleep(25 * time.Millisecond)
		close(ctrl.release)
	}()
	var sBadCount atomic.Int32
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			st := s.querySystrayStatusBoundedCoalesced(ctrl, 500*time.Millisecond)
			if st == nil || !st.Supported || !st.Running || !st.WindowVisible {
				sBadCount.Add(1)
			}
		}()
	}
	wg.Wait()
	if sBadCount.Load() != 0 {
		t.Fatalf("expected all 20 coalesced systray waiters to get real Status, %d got zero/wrong", sBadCount.Load())
	}
}
