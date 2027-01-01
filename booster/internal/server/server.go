package server

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"as-oauth-booster/internal/autostart"
	"as-oauth-booster/internal/browserscan"
	"as-oauth-booster/internal/ccpaproxy"
	"as-oauth-booster/internal/guiwatch"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/systray"
	"as-oauth-booster/internal/uisync"
	"as-oauth-booster/internal/vault"
)

//go:embed ui/index.html
var embeddedUI embed.FS

// defaultAsyncEvacuationTimeout matches Engine.Run's 25-minute turn-boundary budget so
// user-triggered tier disables, Ultra promotions, and account-off evacuations do not abort early.
const (
	defaultAsyncEvacuationTimeout = 25 * time.Minute
	defaultStatusWaitBudget       = 1800 * time.Millisecond
	defaultStatusUnhealthyStale   = 20 * time.Second
	maxGoroutineDumpBytes         = 1 << 20
)

type cachedStatusSnapshot struct {
	payload map[string]any
	builtAt time.Time
}

// BrowserOpener opens a URL in the user's browser or frameless app window.
type BrowserOpener func(url string) error

// Server exposes the local Control Center Dashboard and JSON API for AGY Auto Switcher (Pure-Go).
type Server struct {
	store          *vault.MultiStore
	flow           *oauthflow.Manager
	idleGate       *idlegate.Gate
	deleteTracker  *vault.DeleteSyncTracker
	healthMonitor  *vault.HealthMonitor
	continuity     *guiwatch.ContinuityCoordinator
	switcherEngine *switcher.Engine
	switcherConfig *switcher.ConfigStore
	browserScanner *browserscan.Scanner
	uiSyncHub         *uisync.Hub
	uiBridgeMgr       *uisync.BridgeManager
	uiActivatePending atomic.Bool
	cloudCodeProxy    *ccpaproxy.Proxy
	autostartMgr      *autostart.Manager
	systrayCtrl       systray.Controller
	creditsQuerier    func() *idlegate.UserQuotaCreditsSummary
	restartHandler    func()
	openBrowser       BrowserOpener

	creditsFlightMu      sync.Mutex
	creditsInFlight      *creditsFlight
	systrayFlightMu      sync.Mutex
	systrayInFlight      *systrayFlight
	statusFlightMu       sync.Mutex
	statusInFlight       *statusFlight
	lastStatusSnapshot   atomic.Pointer[cachedStatusSnapshot]
	statusWaitBudget     time.Duration
	statusUnhealthyStale time.Duration
	statusExtraProbe     func()
}

type creditsFlight struct {
	done chan struct{}
	res  *idlegate.UserQuotaCreditsSummary
}

type systrayFlight struct {
	done chan struct{}
	res  systray.Status
}

type statusFlight struct {
	done chan struct{}
	res  statusBuildResult
}

type statusBuildResult struct {
	code    int
	rawJSON []byte
	payload map[string]any
	err     error
}

// SetStatusWaitBudget overrides the synchronous /api/status wait budget before serving a stale cached snapshot.
func (s *Server) SetStatusWaitBudget(d time.Duration) {
	s.statusFlightMu.Lock()
	s.statusWaitBudget = d
	s.statusFlightMu.Unlock()
}

// SetStatusUnhealthyStaleAfter overrides how old a stale snapshot must be before status_meta.stale_unhealthy flips true.
func (s *Server) SetStatusUnhealthyStaleAfter(d time.Duration) {
	s.statusFlightMu.Lock()
	s.statusUnhealthyStale = d
	s.statusFlightMu.Unlock()
}

// SetStatusExtraProbeForTest injects an optional hook into /api/status snapshot building for resilience tests.
func (s *Server) SetStatusExtraProbeForTest(fn func()) {
	s.statusFlightMu.Lock()
	s.statusExtraProbe = fn
	s.statusFlightMu.Unlock()
}

// New constructs an AGY Auto Switcher HTTP server.
func New(store *vault.MultiStore, flow *oauthflow.Manager, opener BrowserOpener) *Server {
	return &Server{
		store:       store,
		flow:        flow,
		openBrowser: opener,
	}
}

// SetIdleGate attaches the live Safe Idle-Gate Switch coordinator to the HTTP server.
func (s *Server) SetIdleGate(gate *idlegate.Gate) {
	s.idleGate = gate
}

// SetDeleteTracker attaches the cross-store deletion propagation tracker to the HTTP server.
func (s *Server) SetDeleteTracker(tracker *vault.DeleteSyncTracker) {
	s.deleteTracker = tracker
}

// SetHealthMonitor attaches the background token health monitor to the HTTP server.
func (s *Server) SetHealthMonitor(monitor *vault.HealthMonitor) {
	s.healthMonitor = monitor
}

// SetContinuityCoordinator attaches post-switch RAM verification and conditional auto-resume telemetry.
func (s *Server) SetContinuityCoordinator(coord *guiwatch.ContinuityCoordinator) {
	s.continuity = coord
}

// SetSwitcherEngine attaches the Pure-Go account switcher engine and its dynamic ConfigStore.
func (s *Server) SetSwitcherEngine(eng *switcher.Engine, cfg *switcher.ConfigStore) {
	s.switcherEngine = eng
	s.switcherConfig = cfg
}

// SetCreditsQuerier attaches the live AI credits and minimum model quota summary reader for /api/status.
func (s *Server) SetCreditsQuerier(fn func() *idlegate.UserQuotaCreditsSummary) {
	s.creditsQuerier = fn
}

// SetBrowserScanner attaches the browser profile discovery and Pro-only onboarding scanner.
func (s *Server) SetBrowserScanner(sc *browserscan.Scanner) {
	s.browserScanner = sc
}

// SetUISync attaches the zero-reload UI status sync hub and archive bridge manager.
func (s *Server) SetUISync(hub *uisync.Hub, mgr *uisync.BridgeManager) {
	s.uiSyncHub = hub
	s.uiBridgeMgr = mgr
}

// SetCloudCodeProxy mounts the local loopback CCPA per-step account proxy at /cloudcode-pa/.
func (s *Server) SetCloudCodeProxy(p *ccpaproxy.Proxy) {
	s.cloudCodeProxy = p
}

// SetAutostartManager attaches the Windows Startup manager for live Control Center toggling.
func (s *Server) SetAutostartManager(mgr *autostart.Manager) {
	s.autostartMgr = mgr
}

// SetSystrayController attaches the Windows System Tray & App Window Toggle controller.
func (s *Server) SetSystrayController(ctrl systray.Controller) {
	s.systrayCtrl = ctrl
}

// SetRestartHandler attaches an asynchronous self-restart trigger invoked by loopback POST /api/daemon/restart.
func (s *Server) SetRestartHandler(fn func()) {
	s.restartHandler = fn
}

func encodeJSONBytes(payload any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeRawJSON(w http.ResponseWriter, status int, raw []byte) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(raw)
}

func (s *Server) queryCreditsBoundedCoalesced(fn func() *idlegate.UserQuotaCreditsSummary, maxWait time.Duration) *idlegate.UserQuotaCreditsSummary {
	if fn == nil {
		return nil
	}
	if maxWait <= 0 {
		return fn()
	}
	s.creditsFlightMu.Lock()
	flight := s.creditsInFlight
	if flight == nil {
		flight = &creditsFlight{done: make(chan struct{})}
		s.creditsInFlight = flight
		go func(f *creditsFlight) {
			defer func() {
				s.creditsFlightMu.Lock()
				if s.creditsInFlight == f {
					s.creditsInFlight = nil
				}
				s.creditsFlightMu.Unlock()
				close(f.done)
			}()
			f.res = fn()
		}(flight)
	}
	s.creditsFlightMu.Unlock()

	timer := time.NewTimer(maxWait)
	defer timer.Stop()
	select {
	case <-flight.done:
		return flight.res
	case <-timer.C:
		return nil
	}
}

func (s *Server) querySystrayStatusBoundedCoalesced(ctrl systray.Controller, maxWait time.Duration) *systray.Status {
	if ctrl == nil {
		return nil
	}
	if maxWait <= 0 {
		st := ctrl.Status()
		return &st
	}
	s.systrayFlightMu.Lock()
	flight := s.systrayInFlight
	if flight == nil {
		flight = &systrayFlight{done: make(chan struct{})}
		s.systrayInFlight = flight
		go func(f *systrayFlight) {
			defer func() {
				s.systrayFlightMu.Lock()
				if s.systrayInFlight == f {
					s.systrayInFlight = nil
				}
				s.systrayFlightMu.Unlock()
				close(f.done)
			}()
			f.res = ctrl.Status()
		}(flight)
	}
	s.systrayFlightMu.Unlock()

	timer := time.NewTimer(maxWait)
	defer timer.Stop()
	select {
	case <-flight.done:
		cp := flight.res
		return &cp
	case <-timer.C:
		fallback := systray.Status{Supported: true, Running: true}
		return &fallback
	}
}

func isLoopbackRemoteAddr(remoteAddr string) bool {
	host := strings.TrimSpace(remoteAddr)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func cloneMapShallow(src map[string]any) map[string]any {
	dst := make(map[string]any, len(src)+1)
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func queryCreditsBounded(fn func() *idlegate.UserQuotaCreditsSummary, maxWait time.Duration) *idlegate.UserQuotaCreditsSummary {
	if fn == nil {
		return nil
	}
	if maxWait <= 0 {
		return fn()
	}
	ch := make(chan *idlegate.UserQuotaCreditsSummary, 1)
	go func() {
		ch <- fn()
	}()
	timer := time.NewTimer(maxWait)
	defer timer.Stop()
	select {
	case res := <-ch:
		return res
	case <-timer.C:
		return nil
	}
}

func querySystrayStatusBounded(ctrl systray.Controller, maxWait time.Duration) *systray.Status {
	if ctrl == nil {
		return nil
	}
	ch := make(chan systray.Status, 1)
	go func() {
		ch <- ctrl.Status()
	}()
	timer := time.NewTimer(maxWait)
	defer timer.Stop()
	select {
	case st := <-ch:
		return &st
	case <-timer.C:
		fallback := systray.Status{Supported: true, Running: true}
		return &fallback
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(payload)
}

// Handler returns the HTTP handler routing UI and API endpoints.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	if s.cloudCodeProxy != nil {
		mux.Handle(ccpaproxy.DefaultMountPrefix+"/", s.cloudCodeProxy)
		mux.Handle(ccpaproxy.DefaultMountPrefix, s.cloudCodeProxy)
	}

	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, _ *http.Request) {
		if len(systray.EmbeddedIconICO) == 0 {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "image/x-icon")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(systray.EmbeddedIconICO)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		raw, err := embeddedUI.ReadFile("ui/index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(raw)
	})

	buildUISyncSnapshot := func(precomputedActiveEmail *string) map[string]any {
		if s.uiSyncHub == nil && s.uiBridgeMgr == nil {
			return nil
		}
		var bSt uisync.BridgeStatus
		if s.uiBridgeMgr != nil {
			bSt = s.uiBridgeMgr.Status()
		}
		conn := s.uiSyncHub != nil && s.uiSyncHub.IsClientConnected()
		clients := 0
		var curEv uisync.SyncEvent
		if s.uiSyncHub != nil {
			clients = s.uiSyncHub.ConnectedClients()
			curEv = s.uiSyncHub.Current()
		}
		curEmail := curEv.Email
		proxyOverride := curEv.ProxyOverride
		displayName := curEv.DisplayName
		avatarURL := curEv.AvatarURL
		if s.switcherEngine != nil {
			if curEmail == "" {
				if precomputedActiveEmail != nil {
					curEmail = *precomputedActiveEmail
				} else {
					curEmail = s.switcherEngine.Status().ActiveEmail
				}
			}
			if !proxyOverride && s.switcherEngine.IsDeferredWinCredPending() {
				proxyOverride = true
			}
			if curEmail != "" && displayName == "" && avatarURL == "" {
				displayName, avatarURL = s.switcherEngine.AccountProfile(curEmail)
			}
		}
		mode := "unavailable"
		switch {
		case conn:
			mode = "connected"
		case bSt.AsarPatched:
			mode = "patched_awaiting_window"
		case bSt.StagedReady:
			mode = "staged_pending_restart"
		}
		out := map[string]any{
			"state":             mode,
			"connected_clients": clients,
			"asar_patched":      bSt.AsarPatched,
			"staged_ready":      bSt.StagedReady,
			"backup_ready":      bSt.BackupReady,
			"last_message":      bSt.LastMessage,
			"seq":               curEv.Seq,
			"email":             curEmail,
			"display_name":      displayName,
			"avatar_url":        avatarURL,
			"proxy_override":    proxyOverride,
			"observer_ver":      uisync.ObserverVersion,
			"bridge_marker":     uisync.BridgeMarker,
			"quota_fresh":       false,
		}
		applyUISyncQuotaFields := func(dst map[string]any, email string) {
			if s.switcherEngine == nil || strings.TrimSpace(email) == "" {
				return
			}
			qSnap := s.switcherEngine.EffectiveUISyncQuotaSnapshot(email)
			if !qSnap.QuotaFresh {
				return
			}
			dst["quota_fresh"] = true
			dst["gemini_min_fraction"] = qSnap.GeminiMinFraction
			dst["gemini_reset_time"] = qSnap.GeminiResetTime
			dst["has_claude_quota"] = qSnap.HasClaudeQuota
			if qSnap.HasClaudeQuota {
				dst["claude_min_fraction"] = qSnap.ClaudeMinFraction
				dst["claude_reset_time"] = qSnap.ClaudeResetTime
			}
		}
		applyUISyncQuotaFields(out, curEmail)
		return out
	}

	mux.HandleFunc("/api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/daemon/restart", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.restartHandler == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "restart handler chưa khởi tạo"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "restarting": true})
		go func() {
			time.Sleep(40 * time.Millisecond)
			s.restartHandler()
		}()
	})

	mux.HandleFunc("/debug/goroutines", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !isLoopbackRemoteAddr(r.RemoteAddr) {
			http.Error(w, "forbidden: loopback only", http.StatusForbidden)
			return
		}
		buf := make([]byte, maxGoroutineDumpBytes)
		n := runtime.Stack(buf, true)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf[:n])
	})

	buildStatusPayload := func() statusBuildResult {
		s.statusFlightMu.Lock()
		extraProbe := s.statusExtraProbe
		s.statusFlightMu.Unlock()
		if extraProbe != nil {
			extraProbe()
		}
		overview, err := s.store.Inspect()
		if err != nil {
			return statusBuildResult{code: http.StatusInternalServerError, err: err}
		}
		pending, lastAcc, lastErr := s.flow.CurrentStatus()
		var lastSummary any
		if lastAcc != nil {
			lastSummary = map[string]any{
				"email":        lastAcc.Email,
				"display_name": lastAcc.DisplayName,
			}
		}
		var gateStatus *idlegate.GateStatus
		if s.idleGate != nil {
			st := s.idleGate.Status()
			gateStatus = &st
		}
		var tokenHealth map[string]vault.TokenHealth
		if s.healthMonitor != nil {
			tokenHealth = s.healthMonitor.Snapshot()
		}
		var continuityStatus *guiwatch.ContinuityStatus
		if s.continuity != nil {
			cst := s.continuity.Status()
			continuityStatus = &cst
		}
		var creditsStatus *idlegate.UserQuotaCreditsSummary
		var switcherStatus *switcher.EngineStatus
		if s.switcherEngine != nil {
			swSt, effSum := s.switcherEngine.StatusAndActiveSummaryBounded(450 * time.Millisecond)
			switcherStatus = &swSt
			if effSum != nil && strings.TrimSpace(effSum.Email) != "" {
				creditsStatus = effSum
			} else if !swSt.DeferredWinCredPending && s.creditsQuerier != nil {
				creditsStatus = s.queryCreditsBoundedCoalesced(s.creditsQuerier, 350*time.Millisecond)
			}
		} else if s.creditsQuerier != nil {
			creditsStatus = s.queryCreditsBoundedCoalesced(s.creditsQuerier, 450*time.Millisecond)
		}
		var browserScanStatus *browserscan.ScanSummary
		var familySyncStatus *browserscan.FamilySyncSummary
		if s.browserScanner != nil {
			bsSt := s.browserScanner.Status()
			browserScanStatus = &bsSt
			fsSt := s.browserScanner.FamilySyncStatus()
			familySyncStatus = &fsSt
		}
		var uiSyncInfo any
		var preActiveEmail *string
		if switcherStatus != nil {
			em := switcherStatus.ActiveEmail
			preActiveEmail = &em
		}
		if snap := buildUISyncSnapshot(preActiveEmail); snap != nil {
			uiSyncInfo = snap
		}
		var autostartInfo *autostart.Status
		if s.autostartMgr != nil {
			aSt := s.autostartMgr.Status()
			autostartInfo = &aSt
		}
		systrayInfo := s.querySystrayStatusBoundedCoalesced(s.systrayCtrl, 350*time.Millisecond)
		payload := map[string]any{
			"store_dirs":      overview.StoreDirs,
			"accounts":        overview.Accounts,
			"unauth_drafts":   overview.UnauthDrafts,
			"pending_session": pending,
			"last_authorized": lastSummary,
			"last_error":      lastErr,
			"idle_gate":       gateStatus,
			"token_health":    tokenHealth,
			"continuity":      continuityStatus,
			"credits_status":  creditsStatus,
			"switcher":        switcherStatus,
			"browser_scan":    browserScanStatus,
			"family_sync":     familySyncStatus,
			"ui_sync":         uiSyncInfo,
			"autostart":       autostartInfo,
			"systray":         systrayInfo,
		}
		return statusBuildResult{code: http.StatusOK, payload: payload}
	}

	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		s.statusFlightMu.Lock()
		waitBudget := s.statusWaitBudget
		if waitBudget <= 0 {
			waitBudget = defaultStatusWaitBudget
		}
		staleUnhealthyAfter := s.statusUnhealthyStale
		if staleUnhealthyAfter <= 0 {
			staleUnhealthyAfter = defaultStatusUnhealthyStale
		}
		flight := s.statusInFlight
		if flight == nil {
			flight = &statusFlight{done: make(chan struct{})}
			s.statusInFlight = flight
			go func(f *statusFlight) {
				defer func() {
					if r := recover(); r != nil {
						f.res = statusBuildResult{
							code: http.StatusInternalServerError,
							err:  fmt.Errorf("status build panic: %v", r),
						}
					}
					s.statusFlightMu.Lock()
					if s.statusInFlight == f {
						s.statusInFlight = nil
					}
					s.statusFlightMu.Unlock()
					close(f.done)
				}()
				res := buildStatusPayload()
				if res.code == http.StatusOK && res.err == nil && res.payload != nil {
					if raw, mErr := encodeJSONBytes(res.payload); mErr == nil {
						res.rawJSON = raw
						s.lastStatusSnapshot.Store(&cachedStatusSnapshot{
							payload: res.payload,
							builtAt: time.Now(),
						})
					} else {
						res = statusBuildResult{code: http.StatusInternalServerError, err: mErr}
					}
				}
				f.res = res
			}(flight)
		}
		s.statusFlightMu.Unlock()

		timer := time.NewTimer(waitBudget)
		defer timer.Stop()
		select {
		case <-flight.done:
			res := flight.res
			if res.err != nil {
				writeJSON(w, res.code, map[string]any{"error": res.err.Error()})
				return
			}
			if len(res.rawJSON) > 0 {
				writeRawJSON(w, res.code, res.rawJSON)
				return
			}
			writeJSON(w, res.code, res.payload)
		case <-timer.C:
			if snap := s.lastStatusSnapshot.Load(); snap != nil {
				age := time.Since(snap.builtAt)
				out := cloneMapShallow(snap.payload)
				out["status_meta"] = map[string]any{
					"stale":             true,
					"age_ms":            age.Milliseconds(),
					"refresh_in_flight": true,
					"stale_unhealthy":   age >= staleUnhealthyAfter,
				}
				writeJSON(w, http.StatusOK, out)
				return
			}
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{
				"error": "status snapshot timed out before initial build",
				"status_meta": map[string]any{
					"stale":             true,
					"refresh_in_flight": true,
					"stale_unhealthy":   true,
				},
			})
		}
	})

	handleWindowAction := func(action func(systray.Controller) (bool, error)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
				return
			}
			if s.systrayCtrl == nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "System Tray Controller chưa khởi tạo"})
				return
			}
			acted, err := action(s.systrayCtrl)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
				return
			}
			st := s.systrayCtrl.Status()
			writeJSON(w, http.StatusOK, map[string]any{
				"supported":       st.Supported,
				"running":         st.Running,
				"icon_registered": st.IconRegistered,
				"icon_promoted":   st.IconPromoted,
				"window_exists":   st.WindowExists,
				"window_visible":  st.WindowVisible,
				"acted":           acted,
			})
		}
	}
	mux.HandleFunc("/api/window/show", handleWindowAction(func(c systray.Controller) (bool, error) { return c.ShowWindow() }))
	mux.HandleFunc("/api/window/hide", handleWindowAction(func(c systray.Controller) (bool, error) { return c.HideWindow() }))
	mux.HandleFunc("/api/window/toggle", handleWindowAction(func(c systray.Controller) (bool, error) { return c.ToggleWindow() }))
	mux.HandleFunc("/api/systray/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.systrayCtrl == nil {
			writeJSON(w, http.StatusOK, systray.Status{})
			return
		}
		if st := querySystrayStatusBounded(s.systrayCtrl, 350*time.Millisecond); st != nil {
			writeJSON(w, http.StatusOK, *st)
			return
		}
		writeJSON(w, http.StatusOK, systray.Status{})
	})

	mux.HandleFunc("/api/autostart", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.autostartMgr == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Autostart Manager chưa khởi tạo"})
			return
		}
		var req struct {
			Enabled bool `json:"enabled"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "dữ liệu JSON không hợp lệ"})
			return
		}
		st, err := s.autostartMgr.SetEnabled(req.Enabled)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, st)
	})

	mux.HandleFunc("/api/switcher/config", func(w http.ResponseWriter, r *http.Request) {
		if s.switcherConfig == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Switcher ConfigStore chưa được khởi tạo"})
			return
		}
		if r.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, s.switcherConfig.Get())
			return
		}
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		var patch struct {
			AutoSwitchEnabled      *bool    `json:"auto_switch_enabled"`
			QuotaThreshold         *float64 `json:"quota_threshold"`
			FiveHourQuotaThreshold *float64 `json:"five_hour_quota_threshold"`
			WeeklyQuotaThreshold   *float64 `json:"weekly_quota_threshold"`
			LowCreditsThreshold    *int     `json:"low_credits_threshold"`
			PreferHighWeekly       *bool    `json:"prefer_high_weekly"`
			PreferUltra            *bool    `json:"prefer_ultra"`
			AllowUltra             *bool    `json:"allow_ultra"`
			AllowPro               *bool    `json:"allow_pro"`
			AllowPlus              *bool    `json:"allow_plus"`
			AllowTrial             *bool    `json:"allow_trial"`
			AllowFree              *bool    `json:"allow_free"`
			SmartBurnRate          *bool    `json:"smart_burn_rate"`
			LastMileDrain          *bool    `json:"last_mile_drain"`
			QuotaPoolMode          *string  `json:"quota_pool_mode"`
			AutoResumeStalled      *bool    `json:"auto_resume_stalled"`
			AutoPrimeTimers        *bool    `json:"auto_prime_timers"`
			PreWarm5hCount         *int     `json:"pre_warm_5h_count"`
			PollIntervalSec        *int     `json:"poll_interval_sec"`
		}
		if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "dữ liệu JSON không hợp lệ"})
			return
		}
		updated, err := s.switcherConfig.Modify(func(cur switcher.Config) switcher.Config {
			if patch.AutoSwitchEnabled != nil {
				cur.AutoSwitchEnabled = *patch.AutoSwitchEnabled
			}
			if patch.FiveHourQuotaThreshold != nil {
				fh := *patch.FiveHourQuotaThreshold
				if fh < switcher.MinFiveHourQuotaThreshold {
					fh = switcher.MinFiveHourQuotaThreshold
				}
				cur.QuotaThreshold = fh
			}
			if patch.QuotaThreshold != nil {
				fh := *patch.QuotaThreshold
				if fh < switcher.MinFiveHourQuotaThreshold {
					fh = switcher.MinFiveHourQuotaThreshold
				}
				cur.QuotaThreshold = fh
			}
			if patch.WeeklyQuotaThreshold != nil {
				wk := *patch.WeeklyQuotaThreshold
				if wk < switcher.MinWeeklyQuotaThreshold {
					wk = switcher.MinWeeklyQuotaThreshold
				}
				cur.WeeklyQuotaThreshold = wk
			}
			if patch.LowCreditsThreshold != nil {
				cur.LowCreditsThreshold = *patch.LowCreditsThreshold
			}
			if patch.PreferHighWeekly != nil {
				cur.PreferHighWeekly = *patch.PreferHighWeekly
			}
			wasPreferUltra := cur.PreferUltra
			if patch.PreferUltra != nil {
				cur.PreferUltra = *patch.PreferUltra
			}
			if patch.AllowUltra != nil {
				cur.AllowUltra = *patch.AllowUltra
				cur.TiersConfigured = true
			}
			if patch.AllowPro != nil {
				cur.AllowPro = *patch.AllowPro
				cur.TiersConfigured = true
			}
			// Turning PreferUltra ON ("Dùng hết gói Ultra trước khi chuyển sang gói Pro") arms both ULTRA and PRO
			// unless the caller explicitly turned either tier OFF in the exact same request.
			if patch.PreferUltra != nil && *patch.PreferUltra && !wasPreferUltra {
				if patch.AllowUltra == nil {
					cur.AllowUltra = true
				}
				if patch.AllowPro == nil {
					cur.AllowPro = true
				}
			}
			if patch.AllowPlus != nil {
				cur.AllowPlus = *patch.AllowPlus
				cur.TiersConfigured = true
				cur.PlusConfigured = true
			}
			if patch.AllowTrial != nil {
				cur.AllowTrial = *patch.AllowTrial
				cur.TiersConfigured = true
			}
			if patch.AllowFree != nil {
				cur.AllowFree = *patch.AllowFree
				cur.TiersConfigured = true
			}
			if patch.SmartBurnRate != nil {
				cur.SmartBurnRate = *patch.SmartBurnRate
			}
			if patch.LastMileDrain != nil {
				cur.LastMileDrain = *patch.LastMileDrain
			}
			if patch.QuotaPoolMode != nil {
				cur.QuotaPoolMode = *patch.QuotaPoolMode
			}
			if patch.AutoResumeStalled != nil {
				cur.AutoResumeStalled = *patch.AutoResumeStalled
			}
			if patch.AutoPrimeTimers != nil {
				cur.AutoPrimeTimers = *patch.AutoPrimeTimers
			}
			if patch.PreWarm5hCount != nil {
				cur.PreWarm5hCount = *patch.PreWarm5hCount
				cur.PreWarm5hConfigured = true
			}
			if patch.PollIntervalSec != nil {
				cur.PollIntervalSec = *patch.PollIntervalSec
			}
			return cur
		})
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		if s.switcherEngine != nil {
			// Immediately clear or rotate any split-mode Claude slot invalidated by a mode or tier toggle
			sCtx, cancelS := context.WithTimeout(context.WithoutCancel(r.Context()), 8*time.Second)
			_, _ = s.switcherEngine.EvacuateSplitClaudeSlotIfInvalid(sCtx, "config_updated")
			cancelS()
			if updated.AutoPrimeTimers && (patch.PreWarm5hCount != nil || patch.QuotaPoolMode != nil || patch.AutoPrimeTimers != nil || patch.AllowUltra != nil || patch.AllowPro != nil || patch.AllowPlus != nil || patch.AllowTrial != nil) {
				s.switcherEngine.TriggerAutoPrimeAsync()
			}
		}
		if updated.AutoSwitchEnabled && s.switcherEngine != nil {
			anyTierDisabled := !updated.AllowUltra || !updated.AllowPro || !updated.AllowPlus || !updated.AllowTrial || !updated.AllowFree
			needUltraPromo := updated.PreferUltra && updated.AllowUltra
			if anyTierDisabled || needUltraPromo {
				go func(checkDisabled, checkUltra bool) {
					uCtx, cancel := context.WithTimeout(context.Background(), defaultAsyncEvacuationTimeout)
					defer cancel()
					if checkDisabled {
						evac, _, _ := s.switcherEngine.EvacuateIfActiveTierDisabled(uCtx)
						if evac {
							return
						}
					}
					if checkUltra {
						_, _, _ = s.switcherEngine.PromoteToUltraIfPreferred(uCtx)
					}
				}(anyTierDisabled, needUltraPromo)
			}
		}
		writeJSON(w, http.StatusOK, updated)
	})

	mux.HandleFunc("/api/switcher/switch", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.switcherEngine == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Switcher Engine chưa được khởi tạo"})
			return
		}
		var req struct {
			Email         string `json:"email"`
			Force         bool   `json:"force"`
			AsyncWhenBusy bool   `json:"async_when_busy"`
			Pool          string `json:"pool"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		target := strings.TrimSpace(req.Email)
		pool := strings.ToLower(strings.TrimSpace(req.Pool))
		if pool == switcher.PoolModeClaude {
			ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 15*time.Second)
			defer cancel()
			res, err := s.switcherEngine.SwitchClaudePoolManual(ctx, target)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, res)
			return
		}
		if req.AsyncWhenBusy && !req.Force {
			res, queued, err := s.switcherEngine.QueueOrExecuteManualSwitch(r.Context(), target, switcher.ManualSwitchOptions{
				Force: req.Force,
				Pool:  pool,
			}, 100*time.Millisecond)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
			if queued {
				st := s.switcherEngine.Status()
				writeJSON(w, http.StatusOK, map[string]any{
					"queued":               true,
					"from_email":           res.FromEmail,
					"to_email":             res.ToEmail,
					"mode":                 res.Mode,
					"reason":               res.Reason,
					"state":                st.State,
					"status_message":       st.StatusMessage,
					"pending_target_email": st.PendingTargetEmail,
					"pending_mode":         st.PendingMode,
				})
				return
			}
			writeJSON(w, http.StatusOK, res)
			return
		}
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), switcher.MaxBusyActiveTurnHardCap)
		defer cancel()
		res, err := s.switcherEngine.SwitchManualWithOptions(ctx, target, switcher.ManualSwitchOptions{
			Force: req.Force,
			Pool:  pool,
		})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("/api/switcher/cancel-wait", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.switcherEngine == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Switcher Engine chưa được khởi tạo"})
			return
		}
		canceled := s.switcherEngine.CancelPendingManualSwitch()
		st := s.switcherEngine.Status()
		writeJSON(w, http.StatusOK, map[string]any{
			"canceled":       canceled,
			"state":          st.State,
			"status_message": st.StatusMessage,
		})
	})

	mux.HandleFunc("/api/switcher/toggle-account", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		var req struct {
			Email  string `json:"email"`
			Status string `json:"status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "dữ liệu JSON không hợp lệ"})
			return
		}
		if err := s.store.SetAccountStatus(req.Email, req.Status); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		evacuating := false
		if strings.EqualFold(strings.TrimSpace(req.Status), "off") && s.switcherEngine != nil {
			// If the disabled account was holding the parallel Claude·GPT slot, evacuate ONLY the Claude slot immediately
			sCtx, cancelS := context.WithTimeout(context.WithoutCancel(r.Context()), 8*time.Second)
			_, _ = s.switcherEngine.EvacuateSplitClaudeSlotIfInvalid(sCtx, "account_toggled_off")
			cancelS()
			if s.switcherEngine.IsActiveEmail(req.Email) {
				evacuating = true
				targetOff := req.Email
				go func() {
					evCtx, cancel := context.WithTimeout(context.Background(), defaultAsyncEvacuationTimeout)
					defer cancel()
					_, _, _ = s.switcherEngine.EvacuateIfActiveDisabled(evCtx, targetOff)
				}()
			} else {
				evCtx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), defaultAsyncEvacuationTimeout)
				defer cancel()
				_, _, _ = s.switcherEngine.EvacuateIfActiveDisabled(evCtx, req.Email)
			}
		} else if strings.EqualFold(strings.TrimSpace(req.Status), "on") && s.switcherEngine != nil {
			targetOn := strings.TrimSpace(req.Email)
			go func() {
				if _, ok := s.switcherEngine.GetAccountQuota(targetOn); !ok {
					rCtx, cancel := context.WithTimeout(context.Background(), 14*time.Second)
					_, _ = s.switcherEngine.RefreshQuotas(rCtx, targetOn)
					cancel()
				}
				s.switcherEngine.TriggerAutoPrimeAsync()
			}()
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"email":             req.Email,
			"status":            req.Status,
			"evacuating_active": evacuating,
		})
	})

	mux.HandleFunc("/api/switcher/refresh-quota", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.switcherEngine == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Switcher Engine chưa được khởi tạo"})
			return
		}
		var req struct {
			Email      string `json:"email"`
			SyncFamily bool   `json:"sync_family"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		email := strings.TrimSpace(req.Email)
		if email == "" {
			// Run full staggered quota refresh purely via OAuth APIs (NEVER attach to Chrome CDP unless explicitly requested via sync_family:true)
			famTriggered := req.SyncFamily && s.browserScanner != nil
			go func() {
				timeout := s.switcherEngine.RecommendedPrimeTimeout()
				ctx, cancel := context.WithTimeout(context.Background(), timeout)
				defer cancel()
				_, _ = s.switcherEngine.RefreshQuotas(ctx, "")
				pCtx, cancelP := context.WithTimeout(context.Background(), timeout)
				defer cancelP()
				_, _ = s.switcherEngine.PrimeUntouchedTimers(pCtx, true)
			}()
			if famTriggered {
				go func() {
					fCtx, cancelF := context.WithTimeout(context.Background(), 3*time.Minute)
					defer cancelF()
					_, _ = s.browserScanner.SyncFamilyRoles(fCtx)
				}()
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"started":               true,
				"mode":                  "all_staggered",
				"family_sync_triggered": famTriggered,
			})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		updated, err := s.switcherEngine.RefreshQuotas(ctx, email)
		if err != nil {
			if errors.Is(err, switcher.ErrQuotaForbidden) {
				if qSnap, hasQ := s.switcherEngine.GetAccountQuota(email); hasQ && qSnap.IsForbidden {
					isTos := qSnap.TosBlocked || strings.EqualFold(strings.TrimSpace(qSnap.Status), "TosRestricted")
					writeJSON(w, http.StatusOK, map[string]any{
						"updated":        1,
						"email":          strings.ToLower(strings.TrimSpace(email)),
						"tier":           qSnap.Tier,
						"quota_status":   qSnap.Status,
						"is_forbidden":   true,
						"tos_blocked":    isTos,
						"validation_url": qSnap.ValidationURL,
						"error_message":  qSnap.ErrorMessage,
					})
					return
				}
			}
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		var tierNow string
		if qSnap, hasQ := s.switcherEngine.GetAccountQuota(email); hasQ {
			tierNow = qSnap.Tier
		}
		s.switcherEngine.TriggerAutoPrimeAsync()
		writeJSON(w, http.StatusOK, map[string]any{"updated": updated, "email": email, "tier": tierNow})
	})

	mux.HandleFunc("/api/switcher/prime-timers", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.switcherEngine == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Switcher Engine chưa được khởi tạo"})
			return
		}
		opts := switcher.PrimeOptions{
			Manual:        true,
			IncludeActive: true,
		}
		if r.Body != nil {
			var req struct {
				Pool          string `json:"pool"`
				Count         *int   `json:"count"`
				IncludeActive *bool  `json:"include_active"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err == nil {
				opts.Pool = strings.TrimSpace(req.Pool)
				if req.Count != nil && *req.Count > 0 {
					opts.CountOverride = *req.Count
				}
				if req.IncludeActive != nil {
					opts.IncludeActive = *req.IncludeActive
				}
			}
		}
		ctx, cancel := context.WithTimeout(r.Context(), s.switcherEngine.RecommendedPrimeTimeout())
		defer cancel()
		rep, err := s.switcherEngine.PrimeTimersWithOptions(ctx, opts)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, rep)
	})

	mux.HandleFunc("/api/switcher/open-verify", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.switcherEngine == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Switcher Engine chưa được khởi tạo"})
			return
		}
		var req struct {
			Email string `json:"email"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Email) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "thiếu email tài khoản cần xác minh"})
			return
		}
		email := strings.ToLower(strings.TrimSpace(req.Email))

		// Refresh once up front to mint a fresh non-expired plt=... validation_url (or detect if already unlocked!)
		rCtx, cancelR := context.WithTimeout(r.Context(), 14*time.Second)
		_, _ = s.switcherEngine.RefreshQuotas(rCtx, email)
		cancelR()

		q, hasQ := s.switcherEngine.GetAccountQuota(email)
		isTos := hasQ && (q.TosBlocked || strings.EqualFold(strings.TrimSpace(q.Status), "TosRestricted"))
		if hasQ && !q.IsForbidden && !isTos {
			s.switcherEngine.TriggerAutoPrimeAsync()
			writeJSON(w, http.StatusOK, map[string]any{
				"opened":           false,
				"already_verified": true,
				"email":            email,
				"tier":             q.Tier,
			})
			return
		}

		verifyURL := strings.TrimSpace(q.ValidationURL)
		if verifyURL == "" {
			if isTos {
				verifyURL = "https://antigravity.google.com/appeal"
			} else {
				verifyURL = "https://accounts.google.com/AccountChooser?Email=" + url.QueryEscape(email) + "&continue=https%3A%2F%2Fdevelopers.google.com%2Fgemini-code-assist%2Fauth%2Fauth_success_gemini"
			}
		}

		var browserName, profileDir string
		matchedProfile := false
		if s.browserScanner != nil {
			bName, pDir, matched, openErr := s.browserScanner.OpenURLForEmail(r.Context(), email, verifyURL)
			if matched && openErr == nil {
				browserName = bName
				profileDir = pDir
				matchedProfile = true
			}
		}
		if !matchedProfile && s.openBrowser != nil {
			if err := s.openBrowser(verifyURL); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
				return
			}
		}

		// Background watcher: poll every 6s for up to 90s so the moment user completes Google Verify in browser,
		// the account automatically unlocks to 100% and primes its 7-day reset clock with 0 extra clicks!
		go func(targetEmail string) {
			for i := 0; i < 15; i++ {
				time.Sleep(6 * time.Second)
				pCtx, cancelP := context.WithTimeout(context.Background(), 12*time.Second)
				_, err := s.switcherEngine.RefreshQuotas(pCtx, targetEmail)
				cancelP()
				if err == nil {
					if qNow, ok := s.switcherEngine.GetAccountQuota(targetEmail); ok && !qNow.IsForbidden {
						s.switcherEngine.TriggerAutoPrimeAsync()
						return
					}
				}
			}
		}(email)

		writeJSON(w, http.StatusOK, map[string]any{
			"opened":           true,
			"already_verified": false,
			"email":            email,
			"tos_blocked":      isTos,
			"quota_status":     q.Status,
			"target_url":       verifyURL,
			"browser_name":     browserName,
			"profile_dir":      profileDir,
			"matched_profile":  matchedProfile,
		})
	})

	mux.HandleFunc("/api/idle-gate/wait-idle", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.idleGate == nil {
			writeJSON(w, http.StatusOK, map[string]any{"enabled": false, "busy": false, "gate_locked": false})
			return
		}
		timeout := 90 * time.Second
		if rawMs := r.URL.Query().Get("timeout_ms"); rawMs != "" {
			if ms, err := strconv.Atoi(rawMs); err == nil && ms > 0 && ms <= 300000 {
				timeout = time.Duration(ms) * time.Millisecond
			}
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		st, ok := s.idleGate.WaitUntilIdle(ctx)
		if !ok {
			writeJSON(w, http.StatusRequestTimeout, st)
			return
		}
		writeJSON(w, http.StatusOK, st)
	})

	mux.HandleFunc("/api/idle-gate", func(w http.ResponseWriter, r *http.Request) {
		if s.idleGate == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Safe Idle-Gate chưa được khởi tạo"})
			return
		}
		if r.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, s.idleGate.Status())
			return
		}
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		var req struct {
			Enabled bool `json:"enabled"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "dữ liệu JSON không hợp lệ"})
			return
		}
		s.idleGate.SetEnabled(req.Enabled)
		writeJSON(w, http.StatusOK, s.idleGate.Status())
	})

	mux.HandleFunc("/api/oauth/start", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		var req struct {
			ProxyURL    string `json:"proxy_url"`
			OpenBrowser bool   `json:"open_browser"`
			LoginHint   string `json:"login_hint"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)

		sess, err := s.flow.StartBrowserSessionWithHint(req.ProxyURL, req.LoginHint)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		var browserName, profileDir string
		matchedProfile := false
		if req.OpenBrowser {
			hintEmail := strings.TrimSpace(req.LoginHint)
			if hintEmail != "" && s.browserScanner != nil {
				bName, pDir, matched, openErr := s.browserScanner.OpenURLForEmail(r.Context(), hintEmail, sess.AuthURL)
				if matched && openErr == nil {
					browserName = bName
					profileDir = pDir
					matchedProfile = true
				}
			}
			if !matchedProfile && s.openBrowser != nil {
				_ = s.openBrowser(sess.AuthURL)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"auth_url":        sess.AuthURL,
			"redirect_uri":    sess.RedirectURI,
			"state":           sess.State,
			"login_hint":      sess.LoginHint,
			"proxy_url":       sess.ProxyURL,
			"browser_name":    browserName,
			"profile_dir":     profileDir,
			"matched_profile": matchedProfile,
		})
	})

	mux.HandleFunc("/api/oauth/manual-callback", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		var req struct {
			CallbackURL string `json:"callback_url"`
			ProxyURL    string `json:"proxy_url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "dữ liệu JSON không hợp lệ"})
			return
		}
		acc, err := s.flow.CompleteManualCallback(req.CallbackURL, req.ProxyURL)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if s.healthMonitor != nil {
			s.healthMonitor.RecordOutcome(acc.Email, acc.Expiry, true, nil)
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"account": map[string]any{
				"email":        acc.Email,
				"display_name": acc.DisplayName,
			},
			"store_dirs": s.store.StoreDirs(),
		})
	})

	mux.HandleFunc("/api/import/tokens", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		var req struct {
			RawInput        string `json:"raw_input"`
			ProxyURL        string `json:"proxy_url"`
			ProOnly         bool   `json:"pro_only"`
			IncludeAllTiers bool   `json:"include_all_tiers"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "dữ liệu JSON không hợp lệ"})
			return
		}
		var verifyFn oauthflow.BatchVerifyFunc
		if s.switcherEngine != nil && !req.IncludeAllTiers {
			proOnly := req.ProOnly
			verifyFn = func(ctx context.Context, acc oauthflow.AuthorizedAccount) (bool, string, error) {
				return s.switcherEngine.VerifyAndHydrateImportedAccount(ctx, acc, proOnly)
			}
		}
		report := s.flow.BatchImportWithOptions(r.Context(), req.RawInput, req.ProxyURL, verifyFn)
		writeJSON(w, http.StatusOK, report)
	})

	mux.HandleFunc("/api/store/cleanup-drafts", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		res, err := s.store.CleanupUnauthDrafts()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("/api/store/sync-all", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		copied, err := s.store.SyncExistingAccountsAcrossStores()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"copied_count": copied})
	})

	mux.HandleFunc("/api/accounts/delete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		var req struct {
			Email string `json:"email"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "dữ liệu JSON không hợp lệ"})
			return
		}
		normEm := strings.ToLower(strings.TrimSpace(req.Email))
		if normEm == "" || !strings.Contains(normEm, "@") {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "email tài khoản không hợp lệ"})
			return
		}
		if s.store != nil && s.store.HasAuthenticatedAccount(normEm) {
			writeJSON(w, http.StatusForbidden, map[string]any{
				"error": "chế độ bảo vệ kho đã khóa tính năng xoá tài khoản trong ứng dụng (hãy dùng Tạm tắt hoặc quản lý trong Tab Bị hạn chế 403)",
			})
			return
		}
		res, err := s.store.DeleteAccountEverywhere(normEm)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("/api/accounts/check-health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.healthMonitor == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "HealthMonitor chưa được khởi tạo"})
			return
		}
		req := struct {
			Force *bool `json:"force"`
		}{}
		_ = json.NewDecoder(r.Body).Decode(&req)
		force := true
		if req.Force != nil {
			force = *req.Force
		}
		snap := s.healthMonitor.CheckAll(r.Context(), force)
		writeJSON(w, http.StatusOK, map[string]any{"token_health": snap})
	})

	mux.HandleFunc("/api/browser-profiles/scan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.browserScanner == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Bộ quét trình duyệt chưa được khởi tạo"})
			return
		}
		var req struct {
			IncludeAllTiers bool `json:"include_all_tiers"`
		}
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&req)
		}
		ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
		defer cancel()
		snap, err := s.browserScanner.ScanWithOptions(ctx, browserscan.ScanOptions{
			IncludeAllTiers: req.IncludeAllTiers,
		})
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, snap)
	})

	mux.HandleFunc("/api/browser-profiles/probe", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.browserScanner == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Bộ quét trình duyệt chưa được khởi tạo"})
			return
		}
		var req struct {
			Emails          []string `json:"emails"`
			Mode            string   `json:"mode"`
			ProxyURL        string   `json:"proxy_url"`
			IncludeAllTiers bool     `json:"include_all_tiers"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		targets := req.Emails
		if len(targets) == 0 {
			if req.IncludeAllTiers || strings.EqualFold(strings.TrimSpace(req.Mode), "all") {
				targets = s.browserScanner.AllUnconnectedCandidateEmails()
			} else {
				includeMedium := !strings.EqualFold(strings.TrimSpace(req.Mode), "high_only")
				targets = s.browserScanner.CandidateEmailsBySignal(includeMedium)
			}
		}
		if len(targets) == 0 {
			msg := "Không còn ứng viên khả dụng nào (theo các loại gói đang BẬT) chưa kiểm tra"
			if req.IncludeAllTiers || strings.EqualFold(strings.TrimSpace(req.Mode), "all") {
				msg = "Toàn bộ các Profile trình duyệt đã được nạp vào AGY!"
			}
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": msg})
			return
		}
		launched, err := s.browserScanner.ProbeEmailsWithOptions(targets, req.ProxyURL, browserscan.ProbeOptions{
			IncludeAllTiers: req.IncludeAllTiers,
		})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"launched": launched,
			"status":   s.browserScanner.Status(),
		})
	})

	mux.HandleFunc("/api/ui-sync/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		snap := buildUISyncSnapshot(nil)
		if snap == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "UI Sync chưa khởi tạo"})
			return
		}
		writeJSON(w, http.StatusOK, snap)
	})

	mux.HandleFunc("/api/ui-sync/wait", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if s.uiSyncHub == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "UI Sync Hub chưa khởi tạo"})
			return
		}
		var since uint64
		if rawSince := strings.TrimSpace(r.URL.Query().Get("since")); rawSince != "" {
			if parsed, err := strconv.ParseUint(rawSince, 10, 64); err == nil {
				since = parsed
			}
		}
		timeout := 24 * time.Second
		if rawMs := strings.TrimSpace(r.URL.Query().Get("timeout_ms")); rawMs != "" {
			if ms, err := strconv.Atoi(rawMs); err == nil && ms >= 100 && ms <= 30000 {
				timeout = time.Duration(ms) * time.Millisecond
			}
		}
		ev := s.uiSyncHub.Wait(r.Context(), since, timeout)
		if s.switcherEngine != nil {
			if ev.Email == "" {
				ev.Email = s.switcherEngine.Status().ActiveEmail
			}
			if !ev.ProxyOverride && s.switcherEngine.IsDeferredWinCredPending() {
				ev.ProxyOverride = true
			}
			if ev.Email != "" && ev.DisplayName == "" && ev.AvatarURL == "" {
				ev.DisplayName, ev.AvatarURL = s.switcherEngine.AccountProfile(ev.Email)
			}
			if ev.Seq > since || (since == 0 && ev.Email != "") {
				s.switcherEngine.SchedulePostUISyncProxyRelock()
			}
		}
		payload := map[string]any{
			"seq":          ev.Seq,
			"email":        ev.Email,
			"observer_ver": ev.ObserverVersion,
			"updated_at":   ev.UpdatedAt,
			"quota_fresh":  false,
		}
		if ev.DisplayName != "" {
			payload["display_name"] = ev.DisplayName
		}
		if ev.AvatarURL != "" {
			payload["avatar_url"] = ev.AvatarURL
		}
		if ev.ProxyOverride {
			payload["proxy_override"] = true
		}
		if s.switcherEngine != nil && strings.TrimSpace(ev.Email) != "" {
			qSnap := s.switcherEngine.EffectiveUISyncQuotaSnapshot(ev.Email)
			if qSnap.QuotaFresh {
				payload["quota_fresh"] = true
				payload["gemini_min_fraction"] = qSnap.GeminiMinFraction
				payload["gemini_reset_time"] = qSnap.GeminiResetTime
				payload["has_claude_quota"] = qSnap.HasClaudeQuota
				if qSnap.HasClaudeQuota {
					payload["claude_min_fraction"] = qSnap.ClaudeMinFraction
					payload["claude_reset_time"] = qSnap.ClaudeResetTime
				}
			}
		}
		writeJSON(w, http.StatusOK, payload)
	})

	mux.HandleFunc("/api/ui-sync/observer.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(uisync.RenderMainWorldObserverJS()))
	})

	mux.HandleFunc("/api/ui-sync/relock-proxy", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.switcherEngine != nil {
			s.switcherEngine.RequestUrgentProxyRelock()
		}
		w.WriteHeader(http.StatusNoContent)
	})

	isTurnBusyForUIActivate := func(gst idlegate.GateStatus) bool {
		if gst.ActiveAgentCount > 0 || gst.ActiveSubagentCount > 0 || gst.ActiveTurnCount > 0 {
			return true
		}
		if gst.Enabled && !gst.Busy && gst.GateLocked && !gst.QuotaStalled {
			return true
		}
		if gst.TurnSource == idlegate.TurnSourceLanguageServerRPC {
			return false
		}
		return gst.Busy || gst.ActiveRanCount > 0 || (gst.Enabled && gst.GateLocked && !gst.QuotaStalled)
	}
	waitForUIActivateIdle := func(ctx context.Context) bool {
		if s.idleGate == nil {
			return true
		}
		for {
			s.idleGate.EvaluateOnce()
			if !isTurnBusyForUIActivate(s.idleGate.Status()) {
				return true
			}
			select {
			case <-ctx.Done():
				return false
			case <-time.After(200 * time.Millisecond):
			}
		}
	}

	mux.HandleFunc("/api/ui-sync/activate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.uiBridgeMgr == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "BridgeManager chưa khởi tạo"})
			return
		}
		var req struct {
			WhenIdle bool `json:"when_idle"`
			QuietMs  int  `json:"quiet_ms"`
		}
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&req)
		}
		if s.idleGate != nil {
			s.idleGate.EvaluateOnce()
			gst := s.idleGate.Status()
			if isTurnBusyForUIActivate(gst) {
				if !req.WhenIdle {
					writeJSON(w, http.StatusConflict, map[string]any{
						"error": fmt.Sprintf("Đang bảo vệ tiến trình hoạt động (%s) — cầu nối sẽ tự kích hoạt ngay khi rảnh hoặc lần mở lại kế tiếp!", gst.Reason),
					})
					return
				}
				quietDur := 1500 * time.Millisecond
				if req.QuietMs > 0 {
					quietDur = time.Duration(req.QuietMs) * time.Millisecond
				}
				if s.uiActivatePending.CompareAndSwap(false, true) {
					go func() {
						defer s.uiActivatePending.Store(false)
						bgCtx, cancelBg := context.WithTimeout(context.Background(), 25*time.Minute)
						defer cancelBg()
						if !waitForUIActivateIdle(bgCtx) {
							return
						}
						time.Sleep(quietDur)
						if !waitForUIActivateIdle(bgCtx) {
							return
						}
						actCtx, cancelAct := context.WithTimeout(context.Background(), 3*time.Minute)
						defer cancelAct()
						_, _ = s.uiBridgeMgr.ActivateNow(actCtx)
					}()
				}
				writeJSON(w, http.StatusAccepted, map[string]any{
					"scheduled": true,
					"message":   "Đã lên lịch tự động áp dụng cầu nối app.asar và khởi động lại Antigravity ngay khi lượt Agent hiện tại kết thúc!",
				})
				return
			}
		}
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 3*time.Minute)
		defer cancel()
		st, err := s.uiBridgeMgr.ActivateNow(ctx)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, st)
	})

	mux.HandleFunc("/api/accounts/family", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.store == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Store chưa khởi tạo"})
			return
		}
		var req struct {
			Email       string `json:"email"`
			FamilyRole  string `json:"family_role"`
			FamilyOwner string `json:"family_owner"`
			FamilyNote  string `json:"family_note"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "dữ liệu JSON không hợp lệ"})
			return
		}
		changed, err := s.store.SetAccountFamilyInfo(req.Email, req.FamilyRole, req.FamilyOwner, req.FamilyNote, true)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"email":        strings.ToLower(strings.TrimSpace(req.Email)),
			"family_role":  vault.NormalizeFamilyRole(req.FamilyRole),
			"family_owner": strings.ToLower(strings.TrimSpace(req.FamilyOwner)),
			"family_note":  strings.TrimSpace(req.FamilyNote),
			"changed":      changed,
		})
	})

	mux.HandleFunc("/api/accounts/sync-family", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.browserScanner == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Browser Scanner chưa khởi tạo"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
		defer cancel()
		sum, err := s.browserScanner.SyncFamilyRoles(ctx)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, sum)
	})

	return mux
}
