package server

import (
	"embed"
	"encoding/json"
	"net/http"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/vault"
)

//go:embed ui/index.html
var embeddedUI embed.FS

// BrowserOpener opens a URL in the user's default system browser.
type BrowserOpener func(url string) error

// Server exposes the local Web Dashboard and JSON API for AS OAuth Booster.
type Server struct {
	store         *vault.MultiStore
	flow          *oauthflow.Manager
	idleGate      *idlegate.Gate
	deleteTracker *vault.DeleteSyncTracker
	openBrowser   BrowserOpener
}

// New constructs an AS OAuth Booster HTTP server.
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

	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		overview, err := s.store.Inspect()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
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
		writeJSON(w, http.StatusOK, map[string]any{
			"store_dirs":      overview.StoreDirs,
			"accounts":        overview.Accounts,
			"unauth_drafts":   overview.UnauthDrafts,
			"pending_session": pending,
			"last_authorized": lastSummary,
			"last_error":      lastErr,
			"idle_gate":       gateStatus,
		})
	})

	mux.HandleFunc("/api/idle-gate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		if s.idleGate == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Safe Idle-Gate chưa được khởi tạo"})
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
			LoginHint   string `json:"login_hint"`
			OpenBrowser bool   `json:"open_browser"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)

		sess, err := s.flow.StartBrowserSessionWithHint(req.ProxyURL, req.LoginHint)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if req.OpenBrowser && s.openBrowser != nil {
			_ = s.openBrowser(sess.AuthURL)
		}
		writeJSON(w, http.StatusOK, sess)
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
			RawInput string `json:"raw_input"`
			ProxyURL string `json:"proxy_url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "dữ liệu JSON không hợp lệ"})
			return
		}
		report := s.flow.BatchImportTokens(r.Context(), req.RawInput, req.ProxyURL)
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
		res, err := s.store.DeleteAccountEverywhere(req.Email)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if s.deleteTracker != nil {
			s.deleteTracker.MarkDeleted(res.Email)
		}
		writeJSON(w, http.StatusOK, res)
	})

	return mux
}
