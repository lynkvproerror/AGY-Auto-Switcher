package oauthflow

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	DefaultAuthURL     = "https://accounts.google.com/o/oauth2/v2/auth"
	DefaultTokenURL    = "https://oauth2.googleapis.com/token"
	DefaultUserInfoURL = "https://www.googleapis.com/oauth2/v2/userinfo"
	NativeOAuthUA      = "vscode/1.X.X (Antigravity/4.3.0)"
)

var defaultScopes = []string{
	"openid",
	"https://www.googleapis.com/auth/cloud-platform",
	"https://www.googleapis.com/auth/userinfo.email",
	"https://www.googleapis.com/auth/userinfo.profile",
	"https://www.googleapis.com/auth/cclog",
	"https://www.googleapis.com/auth/experimentsandconfigs",
	"https://www.googleapis.com/auth/aicode",
}

var reRefreshTokenCandidate = regexp.MustCompile(`1//[A-Za-z0-9._-]{20,}|1/[A-Za-z0-9._-]{25,}`)

// Config configures the Antigravity OAuth2 flow manager.
type Config struct {
	ClientID     string
	ClientSecret string
	AuthURL      string
	TokenURL     string
	UserInfoURL  string
	OnAuthorized func(AuthorizedAccount) error
}

// AuthorizedAccount contains verified OAuth credentials and identity.
type AuthorizedAccount struct {
	Email         string    `json:"email"`
	DisplayName   string    `json:"display_name,omitempty"`
	Tier          string    `json:"tier,omitempty"`
	ProjectID     string    `json:"project_id,omitempty"`
	InitialStatus string    `json:"initial_status,omitempty"`
	AccessToken   string    `json:"access_token"`
	RefreshToken  string    `json:"refresh_token"`
	IDToken       string    `json:"id_token,omitempty"`
	ExpiresIn     int64     `json:"expires_in"`
	Expiry        time.Time `json:"expiry"`
}

// PendingSession describes an active local OAuth callback session.
type PendingSession struct {
	AuthURL     string `json:"auth_url"`
	RedirectURI string `json:"redirect_uri"`
	State       string `json:"state"`
	LoginHint   string `json:"login_hint,omitempty"`
	ProxyURL    string `json:"proxy_url,omitempty"`
}

// FailedImport records a failed token import item.
type FailedImport struct {
	TokenPreview string `json:"token_preview"`
	Reason       string `json:"reason"`
}

// SkippedImport records an account skipped by a tier filter (e.g., FREE or 403 when Pro-only is active).
type SkippedImport struct {
	Email  string `json:"email"`
	Reason string `json:"reason"`
}

// BatchVerifyFunc inspects a verified AuthorizedAccount and returns whether to import it plus tier/reason detail.
type BatchVerifyFunc func(ctx context.Context, acc AuthorizedAccount) (keep bool, detail string, err error)

// BatchImportReport summarizes a batch refresh_token import run.
type BatchImportReport struct {
	Imported []AuthorizedAccount `json:"imported"`
	Skipped  []SkippedImport     `json:"skipped,omitempty"`
	Failed   []FailedImport      `json:"failed"`
}

// ProbeCallbackResult describes the outcome of a custom tier-gated OAuth probe session.
type ProbeCallbackResult struct {
	Saved   bool   `json:"saved"`
	Tier    string `json:"tier,omitempty"`
	Title   string `json:"title,omitempty"`
	Message string `json:"message,omitempty"`
}

type pendingState struct {
	session  PendingSession
	listener net.Listener
	server   *http.Server
}

// Manager coordinates browser OAuth sessions, manual callbacks, and batch token imports.
type Manager struct {
	cfg     Config
	mu      sync.Mutex
	pending *pendingState
	lastAcc *AuthorizedAccount
	lastErr string
}

// NewManager creates an OAuth flow manager.
func NewManager(cfg Config) *Manager {
	if strings.TrimSpace(cfg.AuthURL) == "" {
		cfg.AuthURL = DefaultAuthURL
	}
	if strings.TrimSpace(cfg.TokenURL) == "" {
		cfg.TokenURL = DefaultTokenURL
	}
	if strings.TrimSpace(cfg.UserInfoURL) == "" {
		cfg.UserInfoURL = DefaultUserInfoURL
	}
	return &Manager{cfg: cfg}
}

func randomHex(byteLen int) (string, error) {
	b := make([]byte, byteLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

var (
	sharedTransportsMu sync.Mutex
	sharedTransports   = map[string]*http.Transport{}
)

func buildHTTPClient(proxyRaw string, timeout time.Duration) (*http.Client, error) {
	proxyTrim := strings.TrimSpace(proxyRaw)
	if proxyTrim != "" && !strings.Contains(proxyTrim, "://") {
		proxyTrim = "http://" + proxyTrim
	}
	var parsedProxy *url.URL
	if proxyTrim != "" {
		var err error
		parsedProxy, err = url.Parse(proxyTrim)
		if err != nil {
			return nil, fmt.Errorf("địa chỉ Proxy không hợp lệ (%s): %w", proxyRaw, err)
		}
	}

	sharedTransportsMu.Lock()
	tr, ok := sharedTransports[proxyTrim]
	if !ok {
		tr = http.DefaultTransport.(*http.Transport).Clone()
		tr.ForceAttemptHTTP2 = true
		tr.MaxIdleConns = 32
		tr.MaxIdleConnsPerHost = 16
		tr.IdleConnTimeout = 90 * time.Second
		if parsedProxy != nil {
			tr.Proxy = http.ProxyURL(parsedProxy)
		}
		sharedTransports[proxyTrim] = tr
	}
	sharedTransportsMu.Unlock()

	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
	}, nil
}

// CancelPending stops any running ephemeral callback server.
func (m *Manager) CancelPending() {
	m.mu.Lock()
	p := m.pending
	m.pending = nil
	m.mu.Unlock()

	if p != nil && p.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		_ = p.server.Shutdown(ctx)
	}
}

// CurrentStatus returns current pending OAuth session info and last callback status.
func (m *Manager) CurrentStatus() (pending *PendingSession, lastAcc *AuthorizedAccount, lastErr string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pending != nil {
		cp := m.pending.session
		pending = &cp
	}
	if m.lastAcc != nil {
		ca := *m.lastAcc
		lastAcc = &ca
	}
	return pending, lastAcc, m.lastErr
}

// StartBrowserSession spins up a loopback callback listener on 127.0.0.1:<ephemeral_port>/oauth-callback.
func (m *Manager) StartBrowserSession(proxyURL string) (PendingSession, error) {
	return m.StartBrowserSessionWithHint(proxyURL, "")
}

// StartBrowserSessionWithHint spins up a loopback callback listener with an optional Google login_hint email.
func (m *Manager) StartBrowserSessionWithHint(proxyURL string, loginHint string) (PendingSession, error) {
	if _, err := buildHTTPClient(proxyURL, 15*time.Second); err != nil {
		return PendingSession{}, err
	}
	m.CancelPending()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return PendingSession{}, fmt.Errorf("không thể mở cổng callback cục bộ: %w", err)
	}

	state, err := randomHex(16)
	if err != nil {
		_ = ln.Close()
		return PendingSession{}, err
	}

	port := ln.Addr().(*net.TCPAddr).Port
	redirectURI := fmt.Sprintf("http://127.0.0.1:%d/oauth-callback", port)

	u, err := url.Parse(m.cfg.AuthURL)
	if err != nil {
		_ = ln.Close()
		return PendingSession{}, err
	}
	hintTrim := strings.TrimSpace(loginHint)
	q := u.Query()
	q.Set("client_id", m.cfg.ClientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	q.Set("scope", strings.Join(defaultScopes, " "))
	q.Set("access_type", "offline")
	q.Set("prompt", "consent")
	q.Set("include_granted_scopes", "true")
	q.Set("state", state)
	if hintTrim != "" && strings.Contains(hintTrim, "@") {
		q.Set("login_hint", hintTrim)
	}
	u.RawQuery = q.Encode()

	sess := PendingSession{
		AuthURL:     u.String(),
		RedirectURI: redirectURI,
		State:       state,
		LoginHint:   hintTrim,
		ProxyURL:    strings.TrimSpace(proxyURL),
	}

	mux := http.NewServeMux()
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	mux.HandleFunc("/oauth-callback", func(w http.ResponseWriter, r *http.Request) {
		acc, cbErr := m.processCallbackQuery(r.Context(), r.URL.Query(), sess)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if cbErr != nil {
			m.mu.Lock()
			m.lastErr = cbErr.Error()
			m.mu.Unlock()
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `<!doctype html><html><head><meta charset="utf-8"><title>Lỗi Ủy Quyền</title></head>
<body style="font-family:system-ui,sans-serif;background:#0f172a;color:#f8fafc;text-align:center;padding:56px;">
<h2 style="color:#f87171;">❌ Ủy quyền không thành công</h2>
<p style="max-width:560px;margin:16px auto;line-height:1.6;color:#cbd5e1;">%s</p>
</body></html>`, html.EscapeString(cbErr.Error()))
			return
		}

		_, _ = fmt.Fprintf(w, `<!doctype html><html><head><meta charset="utf-8"><title>Thành Công</title></head>
<body style="font-family:system-ui,sans-serif;background:#0f172a;color:#f8fafc;text-align:center;padding:56px;">
<h2 style="color:#4ade80;">✅ Đã thêm tài khoản thành công!</h2>
<p style="color:#e2e8f0;font-size:18px;"><b>%s</b> đã sẵn sàng ở trạng thái <code>[✓ Đã OAuth]</code>.</p>
<p style="color:#94a3b8;">Bạn có thể đóng tab này và bấm "Làm mới danh sách" trong AGY Auto Switcher.</p>
<script>setTimeout(function(){ window.close(); }, 2200);</script>
</body></html>`, html.EscapeString(acc.Email))

		go m.CancelPending()
	})

	m.mu.Lock()
	m.lastErr = ""
	m.pending = &pendingState{
		session:  sess,
		listener: ln,
		server:   srv,
	}
	m.mu.Unlock()

	go func() {
		_ = srv.Serve(ln)
	}()

	return sess, nil
}

// StartIndependentProbeSession spins up an isolated loopback callback listener on 127.0.0.1:0/oauth-callback
// that does NOT cancel m.pending or interfere with concurrent browser profile probes.
func (m *Manager) StartIndependentProbeSession(
	proxyURL string,
	loginHint string,
	onVerified func(ctx context.Context, acc AuthorizedAccount) (ProbeCallbackResult, error),
) (PendingSession, func(), error) {
	if _, err := buildHTTPClient(proxyURL, 15*time.Second); err != nil {
		return PendingSession{}, nil, err
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return PendingSession{}, nil, fmt.Errorf("không thể mở cổng callback cục bộ: %w", err)
	}

	state, err := randomHex(16)
	if err != nil {
		_ = ln.Close()
		return PendingSession{}, nil, err
	}

	port := ln.Addr().(*net.TCPAddr).Port
	redirectURI := fmt.Sprintf("http://127.0.0.1:%d/oauth-callback", port)

	u, err := url.Parse(m.cfg.AuthURL)
	if err != nil {
		_ = ln.Close()
		return PendingSession{}, nil, err
	}
	hintTrim := strings.TrimSpace(loginHint)
	q := u.Query()
	q.Set("client_id", m.cfg.ClientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	q.Set("scope", strings.Join(defaultScopes, " "))
	q.Set("access_type", "offline")
	q.Set("prompt", "consent")
	q.Set("include_granted_scopes", "true")
	q.Set("state", state)
	if hintTrim != "" && strings.Contains(hintTrim, "@") {
		q.Set("login_hint", hintTrim)
	}
	u.RawQuery = q.Encode()

	sess := PendingSession{
		AuthURL:     u.String(),
		RedirectURI: redirectURI,
		State:       state,
		LoginHint:   hintTrim,
		ProxyURL:    strings.TrimSpace(proxyURL),
	}

	var closeOnce sync.Once
	mux := http.NewServeMux()
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	closeFn := func() {
		closeOnce.Do(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
			defer cancel()
			_ = srv.Shutdown(ctx)
		})
	}

	mux.HandleFunc("/oauth-callback", func(w http.ResponseWriter, r *http.Request) {
		acc, cbErr := m.exchangeCodeToAccount(r.Context(), r.URL.Query(), sess)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if cbErr != nil {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `<!doctype html><html><head><meta charset="utf-8"><title>Lỗi Kiểm Tra</title></head>
<body style="font-family:system-ui,sans-serif;background:#0f172a;color:#f8fafc;text-align:center;padding:56px;">
<h2 style="color:#f87171;">❌ Kiểm tra tài khoản không thành công</h2>
<p style="max-width:560px;margin:16px auto;line-height:1.6;color:#cbd5e1;">%s</p>
</body></html>`, html.EscapeString(cbErr.Error()))
			go closeFn()
			return
		}

		var res ProbeCallbackResult
		if onVerified != nil {
			var vErr error
			res, vErr = onVerified(r.Context(), acc)
			if vErr != nil {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = fmt.Fprintf(w, `<!doctype html><html><head><meta charset="utf-8"><title>Lỗi Xác Thực Gói</title></head>
<body style="font-family:system-ui,sans-serif;background:#0f172a;color:#f8fafc;text-align:center;padding:56px;">
<h2 style="color:#f87171;">❌ Không thể xác minh gói thuê bao</h2>
<p style="max-width:560px;margin:16px auto;line-height:1.6;color:#cbd5e1;">%s</p>
</body></html>`, html.EscapeString(vErr.Error()))
				go closeFn()
				return
			}
		}

		headingColor := "#fbbf24"
		title := res.Title
		if title == "" {
			if res.Saved {
				title = "✅ Đã phát hiện gói PRO & tự động nạp!"
			} else {
				title = "ℹ️ Không phải gói PRO — Đã tự động bỏ qua"
			}
		}
		if res.Saved {
			headingColor = "#4ade80"
		}
		msg := res.Message
		if msg == "" {
			msg = acc.Email
		}
		_, _ = fmt.Fprintf(w, `<!doctype html><html><head><meta charset="utf-8"><title>%s</title></head>
<body style="font-family:system-ui,sans-serif;background:#0f172a;color:#f8fafc;text-align:center;padding:56px;">
<h2 style="color:%s;">%s</h2>
<p style="color:#e2e8f0;font-size:17px;max-width:600px;margin:14px auto;line-height:1.5;">%s</p>
<p style="color:#94a3b8;font-size:13px;">Cửa sổ này sẽ tự đóng sau giây lát...</p>
<script>setTimeout(function(){ window.close(); }, 2200);</script>
</body></html>`, html.EscapeString(title), headingColor, html.EscapeString(title), html.EscapeString(msg))

		go closeFn()
	})

	go func() {
		_ = srv.Serve(ln)
	}()
	time.AfterFunc(10*time.Minute, closeFn)

	return sess, closeFn, nil
}

// CompleteManualCallback parses a pasted callback URL (from Incognito / another browser) and completes token exchange.
func (m *Manager) CompleteManualCallback(rawCallback string, proxyOverride string) (AuthorizedAccount, error) {
	m.mu.Lock()
	var sess PendingSession
	if m.pending != nil {
		sess = m.pending.session
	}
	m.mu.Unlock()

	if sess.State == "" || sess.RedirectURI == "" {
		return AuthorizedAccount{}, errors.New("chưa có phiên chờ OAuth nào đang mở — hãy bấm 'Bắt đầu đăng nhập' hoặc 'Tạo Link OAuth' trước")
	}
	if strings.TrimSpace(proxyOverride) != "" {
		sess.ProxyURL = strings.TrimSpace(proxyOverride)
	}

	trimmed := strings.TrimSpace(rawCallback)
	if trimmed == "" {
		return AuthorizedAccount{}, errors.New("đường dẫn callback không được để trống")
	}

	var parsed *url.URL
	var err error
	switch {
	case strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://"):
		parsed, err = url.Parse(trimmed)
	case strings.HasPrefix(trimmed, "/"):
		base, _ := url.Parse(sess.RedirectURI)
		parsed, err = url.Parse(fmt.Sprintf("%s://%s%s", base.Scheme, base.Host, trimmed))
	default:
		parsed, err = url.Parse(sess.RedirectURI + "?" + strings.TrimPrefix(trimmed, "?"))
	}
	if err != nil {
		return AuthorizedAccount{}, fmt.Errorf("không thể phân tích đường dẫn callback: %w", err)
	}

	acc, err := m.processCallbackQuery(context.Background(), parsed.Query(), sess)
	if err != nil {
		m.mu.Lock()
		m.lastErr = err.Error()
		m.mu.Unlock()
		return AuthorizedAccount{}, err
	}
	m.CancelPending()
	return acc, nil
}

func (m *Manager) exchangeCodeToAccount(ctx context.Context, q url.Values, sess PendingSession) (AuthorizedAccount, error) {
	if oauthErr := strings.TrimSpace(q.Get("error")); oauthErr != "" {
		return AuthorizedAccount{}, fmt.Errorf("Google từ chối ủy quyền: %s", oauthErr)
	}
	gotState := strings.TrimSpace(q.Get("state"))
	if gotState == "" || gotState != sess.State {
		return AuthorizedAccount{}, errors.New("mã bảo vệ state không khớp — vui lòng dùng đúng liên kết OAuth vừa tạo")
	}
	code := strings.TrimSpace(q.Get("code"))
	if code == "" {
		return AuthorizedAccount{}, errors.New("không tìm thấy mã ủy quyền (code) trong đường dẫn phản hồi")
	}

	client, err := buildHTTPClient(sess.ProxyURL, 20*time.Second)
	if err != nil {
		return AuthorizedAccount{}, err
	}

	form := url.Values{}
	form.Set("client_id", m.cfg.ClientID)
	form.Set("client_secret", m.cfg.ClientSecret)
	form.Set("code", code)
	form.Set("redirect_uri", sess.RedirectURI)
	form.Set("grant_type", "authorization_code")

	tokResp, err := m.postTokenForm(ctx, client, form)
	if err != nil {
		return AuthorizedAccount{}, err
	}
	if strings.TrimSpace(tokResp.RefreshToken) == "" {
		return AuthorizedAccount{}, errors.New("Google không trả về refresh_token (do tài khoản đã cấp quyền cũ). Hãy mở https://myaccount.google.com/permissions gỡ quyền ứng dụng rồi thử lại")
	}

	uinfo, err := m.fetchUserInfo(ctx, client, tokResp.AccessToken)
	if err != nil {
		return AuthorizedAccount{}, err
	}

	expSecs := tokResp.ExpiresIn
	if expSecs <= 0 {
		expSecs = 3599
	}
	return AuthorizedAccount{
		Email:        strings.ToLower(strings.TrimSpace(uinfo.Email)),
		DisplayName:  strings.TrimSpace(uinfo.Name),
		AccessToken:  tokResp.AccessToken,
		RefreshToken: tokResp.RefreshToken,
		IDToken:      tokResp.IDToken,
		ExpiresIn:    expSecs,
		Expiry:       time.Now().Add(time.Duration(expSecs) * time.Second),
	}, nil
}

func (m *Manager) processCallbackQuery(ctx context.Context, q url.Values, sess PendingSession) (AuthorizedAccount, error) {
	acc, err := m.exchangeCodeToAccount(ctx, q, sess)
	if err != nil {
		return AuthorizedAccount{}, err
	}

	if m.cfg.OnAuthorized != nil {
		if saveErr := m.cfg.OnAuthorized(acc); saveErr != nil {
			return AuthorizedAccount{}, saveErr
		}
	}

	m.mu.Lock()
	m.lastAcc = &acc
	m.lastErr = ""
	m.mu.Unlock()
	return acc, nil
}

type tokenEndpointResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

type userInfoResponse struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

// TokenRefreshError classifies OAuth refresh failures between revoked credentials and transient errors.
type TokenRefreshError struct {
	StatusCode int
	Revoked    bool
	Err        error
}

func (e *TokenRefreshError) Error() string {
	if e == nil || e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

func (e *TokenRefreshError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func isRevokedTokenResponse(statusCode int, body string) bool {
	if statusCode == http.StatusUnauthorized {
		return true
	}
	if statusCode != http.StatusBadRequest {
		return false
	}
	low := strings.ToLower(body)
	return strings.Contains(low, "invalid_grant") ||
		strings.Contains(low, "unauthorized_client") ||
		strings.Contains(low, "invalid_token")
}

func (m *Manager) postTokenForm(ctx context.Context, client *http.Client, form url.Values) (tokenEndpointResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return tokenEndpointResponse{}, &TokenRefreshError{Err: err}
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", NativeOAuthUA)

	resp, err := client.Do(req)
	if err != nil {
		return tokenEndpointResponse{}, &TokenRefreshError{
			Revoked: false,
			Err:     fmt.Errorf("lỗi kết nối máy chủ Google Token: %w", err),
		}
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if resp.StatusCode != http.StatusOK {
		bodyStr := strings.TrimSpace(string(body))
		return tokenEndpointResponse{}, &TokenRefreshError{
			StatusCode: resp.StatusCode,
			Revoked:    isRevokedTokenResponse(resp.StatusCode, bodyStr),
			Err:        fmt.Errorf("máy chủ Google trả mã lỗi %d: %s", resp.StatusCode, bodyStr),
		}
	}

	var parsed tokenEndpointResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return tokenEndpointResponse{}, &TokenRefreshError{
			StatusCode: resp.StatusCode,
			Err:        fmt.Errorf("lỗi đọc phản hồi token JSON: %w", err),
		}
	}
	if strings.TrimSpace(parsed.AccessToken) == "" {
		return tokenEndpointResponse{}, &TokenRefreshError{
			StatusCode: resp.StatusCode,
			Err:        errors.New("phản hồi Google thiếu access_token"),
		}
	}
	return parsed, nil
}

// RefreshAccessToken exchanges a stored refresh_token for a fresh access_token without hitting /userinfo.
func (m *Manager) RefreshAccessToken(ctx context.Context, refreshToken string, proxyURL string) (AuthorizedAccount, error) {
	rt := strings.TrimSpace(refreshToken)
	if rt == "" {
		return AuthorizedAccount{}, &TokenRefreshError{Revoked: true, Err: errors.New("thiếu refresh_token")}
	}
	client, err := buildHTTPClient(proxyURL, 20*time.Second)
	if err != nil {
		return AuthorizedAccount{}, &TokenRefreshError{Err: err}
	}

	form := url.Values{}
	form.Set("client_id", m.cfg.ClientID)
	form.Set("client_secret", m.cfg.ClientSecret)
	form.Set("refresh_token", rt)
	form.Set("grant_type", "refresh_token")

	tokResp, err := m.postTokenForm(ctx, client, form)
	if err != nil {
		return AuthorizedAccount{}, err
	}
	finalRefresh := rt
	if strings.TrimSpace(tokResp.RefreshToken) != "" {
		finalRefresh = strings.TrimSpace(tokResp.RefreshToken)
	}
	expSecs := tokResp.ExpiresIn
	if expSecs <= 0 {
		expSecs = 3599
	}
	return AuthorizedAccount{
		AccessToken:  tokResp.AccessToken,
		RefreshToken: finalRefresh,
		IDToken:      tokResp.IDToken,
		ExpiresIn:    expSecs,
		Expiry:       time.Now().Add(time.Duration(expSecs) * time.Second),
	}, nil
}

func (m *Manager) fetchUserInfo(ctx context.Context, client *http.Client, accessToken string) (userInfoResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.cfg.UserInfoURL, nil)
	if err != nil {
		return userInfoResponse{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", NativeOAuthUA)

	resp, err := client.Do(req)
	if err != nil {
		return userInfoResponse{}, fmt.Errorf("lỗi truy vấn thông tin tài khoản: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if resp.StatusCode != http.StatusOK {
		return userInfoResponse{}, fmt.Errorf("không lấy được email tài khoản (HTTP %d)", resp.StatusCode)
	}
	var info userInfoResponse
	if err := json.Unmarshal(body, &info); err != nil || strings.TrimSpace(info.Email) == "" {
		return userInfoResponse{}, errors.New("phản hồi userinfo không chứa email hợp lệ")
	}
	return info, nil
}

func isRefreshTokenJSONKey(k string) bool {
	switch strings.ToLower(strings.TrimSpace(k)) {
	case "refresh_token", "refreshtoken", "refresh-token", "rt":
		return true
	default:
		return false
	}
}

func maybeUnescapeTokenString(s string) string {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "%2F") || strings.Contains(s, "%2f") {
		if dec, err := url.QueryUnescape(s); err == nil && strings.TrimSpace(dec) != "" {
			return strings.TrimSpace(dec)
		}
	}
	return s
}

func collectRefreshTokensFromJSON(v any, out *[]string) {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			if isRefreshTokenJSONKey(k) {
				if s, ok := val.(string); ok && strings.TrimSpace(s) != "" {
					*out = append(*out, maybeUnescapeTokenString(s))
				}
			} else {
				collectRefreshTokensFromJSON(val, out)
			}
		}
	case []any:
		for _, item := range x {
			collectRefreshTokensFromJSON(item, out)
		}
	}
}

func tryDecodeBase64Payload(s string) string {
	t := strings.TrimSpace(s)
	if len(t) < 24 || strings.ContainsAny(t, " \t\r\n{}|:") {
		return ""
	}
	encodings := []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	}
	for _, enc := range encodings {
		raw, err := enc.DecodeString(t)
		if err != nil || len(raw) == 0 {
			continue
		}
		str := string(raw)
		low := strings.ToLower(str)
		if strings.Contains(str, "1//") || strings.Contains(str, "1/") || strings.Contains(low, "refresh") {
			return str
		}
	}
	return ""
}

// ExtractCandidateRefreshTokens extracts unique Google OAuth refresh_token values across plain lines,
// delimited MMO exports (pipe/colon/quad-dash/CSV), snake_case & camelCase JSON, concatenated JSON streams,
// URL-encoded query strings, .env assignments, and Base64-encoded JSON/token blobs.
func ExtractCandidateRefreshTokens(raw string) []string {
	var candidates []string
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}

	sources := []string{trimmed}
	if decoded := tryDecodeBase64Payload(trimmed); decoded != "" {
		sources = append([]string{decoded}, sources...)
	}

	for _, src := range sources {
		// 1. Try streaming JSON decoder (handles single JSON object, JSON array, or multiple concatenated JSON objects)
		dec := json.NewDecoder(strings.NewReader(src))
		decodedAnyJSON := false
		for dec.More() {
			var v any
			if err := dec.Decode(&v); err != nil {
				break
			}
			decodedAnyJSON = true
			collectRefreshTokensFromJSON(v, &candidates)
		}
		if decodedAnyJSON && len(candidates) > 0 {
			break
		}

		// 2. Scan line-by-line across mixed formats
		for _, line := range strings.Split(src, "\n") {
			l := strings.TrimSpace(line)
			if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "//") {
				continue
			}
			if b64Line := tryDecodeBase64Payload(l); b64Line != "" {
				var b64Obj any
				if json.Unmarshal([]byte(b64Line), &b64Obj) == nil {
					collectRefreshTokensFromJSON(b64Obj, &candidates)
					continue
				}
				l = b64Line
			}
			l = maybeUnescapeTokenString(l)

			var lineObj any
			if (strings.HasPrefix(l, "{") || strings.HasPrefix(l, "[")) && json.Unmarshal([]byte(l), &lineObj) == nil {
				collectRefreshTokensFromJSON(lineObj, &candidates)
				continue
			}
			if matches := reRefreshTokenCandidate.FindAllString(l, -1); len(matches) > 0 {
				candidates = append(candidates, matches...)
				continue
			}
			// Preserve short mock tokens or raw single-token inputs without delimiters
			cleaned := strings.Trim(l, "\"'`,; ")
			if strings.HasPrefix(cleaned, "1//") || strings.HasPrefix(cleaned, "1/") || !strings.ContainsAny(cleaned, "|=& ") {
				candidates = append(candidates, cleaned)
			}
		}
		if len(candidates) > 0 {
			break
		}
	}

	seen := map[string]bool{}
	unique := make([]string, 0, len(candidates))
	for _, c := range candidates {
		c = strings.TrimSpace(c)
		if c != "" && !seen[c] {
			seen[c] = true
			unique = append(unique, c)
		}
	}
	return unique
}

func maskTokenPreview(tok string) string {
	if len(tok) <= 14 {
		return tok
	}
	return tok[:8] + "..." + tok[len(tok)-5:]
}

// BatchImportTokens validates and imports one or more refresh_tokens (or JSON exports) into the vault.
func (m *Manager) BatchImportTokens(ctx context.Context, rawInput string, proxyURL string) BatchImportReport {
	return m.BatchImportWithOptions(ctx, rawInput, proxyURL, nil)
}

// BatchImportWithOptions validates multi-format refresh_tokens in parallel (4 workers) and applies an optional tier filter.
func (m *Manager) BatchImportWithOptions(ctx context.Context, rawInput string, proxyURL string, verifyFn BatchVerifyFunc) BatchImportReport {
	var report BatchImportReport
	tokens := ExtractCandidateRefreshTokens(rawInput)
	if len(tokens) == 0 {
		report.Failed = append(report.Failed, FailedImport{
			TokenPreview: "(trống)",
			Reason:       "không tìm thấy chuỗi refresh_token nào trong nội dung nhập",
		})
		return report
	}

	client, err := buildHTTPClient(proxyURL, 20*time.Second)
	if err != nil {
		report.Failed = append(report.Failed, FailedImport{
			TokenPreview: "(proxy)",
			Reason:       err.Error(),
		})
		return report
	}

	type slotOutcome struct {
		imported *AuthorizedAccount
		skipped  *SkippedImport
		failed   *FailedImport
	}
	outcomes := make([]slotOutcome, len(tokens))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup

	for idx, rt := range tokens {
		wg.Add(1)
		go func(i int, tokenStr string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			acc, rErr := m.RefreshAccessToken(ctx, tokenStr, proxyURL)
			if rErr != nil {
				outcomes[i].failed = &FailedImport{
					TokenPreview: maskTokenPreview(tokenStr),
					Reason:       rErr.Error(),
				}
				return
			}

			uinfo, uErr := m.fetchUserInfo(ctx, client, acc.AccessToken)
			if uErr != nil {
				outcomes[i].failed = &FailedImport{
					TokenPreview: maskTokenPreview(tokenStr),
					Reason:       uErr.Error(),
				}
				return
			}

			acc.Email = strings.ToLower(strings.TrimSpace(uinfo.Email))
			acc.DisplayName = strings.TrimSpace(uinfo.Name)

			if verifyFn != nil {
				keep, detail, vErr := verifyFn(ctx, acc)
				if vErr != nil {
					outcomes[i].failed = &FailedImport{
						TokenPreview: maskTokenPreview(tokenStr),
						Reason:       vErr.Error(),
					}
					return
				}
				if !keep {
					outcomes[i].skipped = &SkippedImport{
						Email:  acc.Email,
						Reason: detail,
					}
					return
				}
				if detail != "" {
					if strings.HasSuffix(strings.ToLower(detail), "|off") {
						acc.Tier = strings.TrimSpace(detail[:len(detail)-len("|off")])
						acc.InitialStatus = "off"
					} else {
						acc.Tier = detail
					}
				}
			}

			if m.cfg.OnAuthorized != nil {
				if saveErr := m.cfg.OnAuthorized(acc); saveErr != nil {
					outcomes[i].failed = &FailedImport{
						TokenPreview: maskTokenPreview(tokenStr),
						Reason:       saveErr.Error(),
					}
					return
				}
			}
			outcomes[i].imported = &acc
		}(idx, rt)
	}
	wg.Wait()

	for _, o := range outcomes {
		if o.imported != nil {
			report.Imported = append(report.Imported, *o.imported)
		}
		if o.skipped != nil {
			report.Skipped = append(report.Skipped, *o.skipped)
		}
		if o.failed != nil {
			report.Failed = append(report.Failed, *o.failed)
		}
	}
	return report
}
