package oauthflow_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"as-oauth-booster/internal/oauthflow"
)

func newMockGoogleServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		grant := r.FormValue("grant_type")
		switch grant {
		case "authorization_code":
			code := r.FormValue("code")
			if code == "code_no_refresh" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"access_token": "ya29.no_refresh",
					"expires_in":   3599,
					"token_type":   "Bearer",
				})
				return
			}
			if code != "valid_auth_code" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": "invalid_grant"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  "ya29.browser_oauth_access",
				"refresh_token": "1//0g_browser_oauth_refresh",
				"id_token":      "eyJ_browser_id_token",
				"expires_in":    3599,
				"token_type":    "Bearer",
			})
		case "refresh_token":
			rt := r.FormValue("refresh_token")
			if strings.HasPrefix(rt, "1//valid_") {
				suffix := strings.TrimPrefix(rt, "1//valid_")
				_ = json.NewEncoder(w).Encode(map[string]any{
					"access_token": "ya29.refreshed_" + suffix,
					"expires_in":   3599,
					"token_type":   "Bearer",
				})
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "invalid_grant"})
		default:
			http.Error(w, "unsupported grant_type", http.StatusBadRequest)
		}
	})

	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		switch auth {
		case "Bearer ya29.browser_oauth_access":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"email": "browser.user@gmail.com",
				"name":  "Browser User",
			})
		case "Bearer ya29.refreshed_acc1":
			_ = json.NewEncoder(w).Encode(map[string]any{"email": "acc1@gmail.com"})
		case "Bearer ya29.refreshed_acc2":
			_ = json.NewEncoder(w).Encode(map[string]any{"email": "acc2@gmail.com"})
		default:
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		}
	})

	return httptest.NewServer(mux)
}

func TestBrowserCallbackAndStateValidation(t *testing.T) {
	mockSrv := newMockGoogleServer(t)
	defer mockSrv.Close()

	var captured *oauthflow.AuthorizedAccount
	doneCh := make(chan struct{}, 1)

	mgr := oauthflow.NewManager(oauthflow.Config{
		ClientID:     "mock-client-id.apps.googleusercontent.com",
		ClientSecret: "GOCSPX-mock_secret_28_chars_12345678",
		AuthURL:      mockSrv.URL + "/auth",
		TokenURL:     mockSrv.URL + "/token",
		UserInfoURL:  mockSrv.URL + "/userinfo",
		OnAuthorized: func(acc oauthflow.AuthorizedAccount) error {
			captured = &acc
			select {
			case doneCh <- struct{}{}:
			default:
			}
			return nil
		},
	})
	defer mgr.CancelPending()

	session, err := mgr.StartBrowserSession("")
	if err != nil {
		t.Fatalf("StartBrowserSession: %v", err)
	}
	parsedAuth, err := url.Parse(session.AuthURL)
	if err != nil {
		t.Fatalf("parse AuthURL: %v", err)
	}
	q := parsedAuth.Query()
	if q.Get("access_type") != "offline" || q.Get("prompt") != "consent" {
		t.Fatalf("missing offline/consent params: %v", session.AuthURL)
	}
	if !strings.Contains(q.Get("scope"), "aicode") || !strings.Contains(q.Get("scope"), "cloud-platform") {
		t.Fatalf("missing required Antigravity scopes: %s", q.Get("scope"))
	}

	// AC-2: Wrong state must be rejected
	_, err = mgr.CompleteManualCallback(session.RedirectURI+"?code=valid_auth_code&state=wrong_state", "")
	if err == nil {
		t.Fatal("expected error for mismatched CSRF state")
	}

	// AC-2: Missing refresh_token must give actionable Vietnamese guidance
	session2, err := mgr.StartBrowserSession("")
	if err != nil {
		t.Fatal(err)
	}
	_, err = mgr.CompleteManualCallback(session2.RedirectURI+"?code=code_no_refresh&state="+session2.State, "")
	if err == nil || !strings.Contains(err.Error(), "myaccount.google.com/permissions") {
		t.Fatalf("expected permissions guidance when refresh_token missing, got: %v", err)
	}

	// AC-1: Live HTTP callback to local listener succeeds and triggers OnAuthorized
	session3, err := mgr.StartBrowserSession("")
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get(session3.RedirectURI + "?code=valid_auth_code&state=" + session3.State)
	if err != nil {
		t.Fatalf("GET callback listener: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK from callback listener, got %d", resp.StatusCode)
	}

	select {
	case <-doneCh:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for OnAuthorized callback")
	}
	if captured == nil || captured.Email != "browser.user@gmail.com" || captured.RefreshToken != "1//0g_browser_oauth_refresh" {
		t.Fatalf("unexpected captured account: %+v", captured)
	}
}

func TestBatchImportPlainAndCockpitJSON(t *testing.T) {
	mockSrv := newMockGoogleServer(t)
	defer mockSrv.Close()

	mgr := oauthflow.NewManager(oauthflow.Config{
		ClientID:     "mock-client-id.apps.googleusercontent.com",
		ClientSecret: "GOCSPX-mock_secret_28_chars_12345678",
		TokenURL:     mockSrv.URL + "/token",
		UserInfoURL:  mockSrv.URL + "/userinfo",
	})

	// Mix plain refresh_token lines, Cockpit-style JSON snippet, and an invalid token (AC-3)
	rawInput := `
1//valid_acc1
{"email": "ignored@old.com", "token": {"refresh_token": "1//valid_acc2"}}
1//invalid_revoked_token
`
	report := mgr.BatchImportTokens(context.Background(), rawInput, "")
	if len(report.Imported) != 2 {
		t.Fatalf("expected 2 imported accounts, got %d (%+v, failed=%+v)", len(report.Imported), report.Imported, report.Failed)
	}
	if len(report.Failed) != 1 {
		t.Fatalf("expected 1 failed token, got %d (%+v)", len(report.Failed), report.Failed)
	}
	if report.Imported[0].Email != "acc1@gmail.com" || report.Imported[1].Email != "acc2@gmail.com" {
		t.Fatalf("unexpected imported emails: %+v", report.Imported)
	}
}

func TestRefreshAccessToken_DistinguishesValidRevokedAndNetworkError(t *testing.T) {
	mockSrv := newMockGoogleServer(t)
	mgr := oauthflow.NewManager(oauthflow.Config{
		ClientID:     "mock-client-id.apps.googleusercontent.com",
		ClientSecret: "GOCSPX-mock_secret_28_chars_12345678",
		TokenURL:     mockSrv.URL + "/token",
		UserInfoURL:  mockSrv.URL + "/userinfo",
	})

	acc, err := mgr.RefreshAccessToken(context.Background(), "1//valid_acc1", "")
	if err != nil || acc.AccessToken != "ya29.refreshed_acc1" || acc.ExpiresIn != 3599 {
		t.Fatalf("expected valid refresh, got acc=%+v err=%v", acc, err)
	}

	_, err = mgr.RefreshAccessToken(context.Background(), "1//revoked_token", "")
	var revErr *oauthflow.TokenRefreshError
	if !errors.As(err, &revErr) || !revErr.Revoked {
		t.Fatalf("expected TokenRefreshError{Revoked:true}, got err=%v", err)
	}

	mockSrv.Close()
	_, err = mgr.RefreshAccessToken(context.Background(), "1//valid_acc1", "")
	var netErr *oauthflow.TokenRefreshError
	if !errors.As(err, &netErr) || netErr.Revoked {
		t.Fatalf("expected non-revoked network error when server closed, got err=%v", err)
	}
}

func TestStartIndependentProbeSession_ConcurrentWithoutCancelingEachOther(t *testing.T) {
	mockSrv := newMockGoogleServer(t)
	defer mockSrv.Close()

	globalCalled := false
	mgr := oauthflow.NewManager(oauthflow.Config{
		ClientID:     "mock-client-id.apps.googleusercontent.com",
		ClientSecret: "GOCSPX-mock_secret_28_chars_12345678",
		AuthURL:      mockSrv.URL + "/auth",
		TokenURL:     mockSrv.URL + "/token",
		UserInfoURL:  mockSrv.URL + "/userinfo",
		OnAuthorized: func(acc oauthflow.AuthorizedAccount) error {
			globalCalled = true
			return nil
		},
	})

	sess1, close1, err := mgr.StartIndependentProbeSession("", "cand1@gmail.com", func(ctx context.Context, acc oauthflow.AuthorizedAccount) (oauthflow.ProbeCallbackResult, error) {
		return oauthflow.ProbeCallbackResult{
			Saved:   true,
			Tier:    "PRO",
			Title:   "Đã nạp gói PRO",
			Message: "Đã thêm " + acc.Email,
		}, nil
	})
	if err != nil {
		t.Fatalf("StartIndependentProbeSession 1: %v", err)
	}
	defer close1()

	sess2, close2, err := mgr.StartIndependentProbeSession("", "cand2@gmail.com", func(ctx context.Context, acc oauthflow.AuthorizedAccount) (oauthflow.ProbeCallbackResult, error) {
		return oauthflow.ProbeCallbackResult{
			Saved:   false,
			Tier:    "FREE",
			Title:   "Đã bỏ qua gói FREE",
			Message: "Bỏ qua " + acc.Email,
		}, nil
	})
	if err != nil {
		t.Fatalf("StartIndependentProbeSession 2: %v", err)
	}
	defer close2()

	if sess1.RedirectURI == sess2.RedirectURI {
		t.Fatalf("expected distinct ports for concurrent probe sessions, got %s", sess1.RedirectURI)
	}

	// Complete sess1 even AFTER sess2 was started (proving sess2 did not cancel sess1!)
	cb1 := sess1.RedirectURI + "?code=valid_auth_code&state=" + url.QueryEscape(sess1.State)
	r1, err := http.Get(cb1)
	if err != nil {
		t.Fatalf("GET cb1: %v", err)
	}
	_ = r1.Body.Close()
	if r1.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for cb1, got %d", r1.StatusCode)
	}

	cb2 := sess2.RedirectURI + "?code=valid_auth_code&state=" + url.QueryEscape(sess2.State)
	r2, err := http.Get(cb2)
	if err != nil {
		t.Fatalf("GET cb2: %v", err)
	}
	_ = r2.Body.Close()
	if r2.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for cb2, got %d", r2.StatusCode)
	}

	if globalCalled {
		t.Fatal("expected global OnAuthorized NOT to be called during independent probe sessions")
	}
}

func TestExtractCandidateRefreshTokens_AllFormatsAndProOnlyBatchImport(t *testing.T) {
	rawMulti := `
# 1. MMO pipe & quad-dash formats
user1@gmail.com|secretPass|1//valid_acc1_01234567890123456789
user2@gmail.com----pass----1//valid_acc2_01234567890123456789
# 2. URL-encoded query string
https://localhost/cb?refresh_token=1%2F%2Fvalid_urlenc_0123456789012345&state=xyz
# 3. Concatenated camelCase & snake_case JSON
{"refreshToken": "1//valid_camel_01234567890123456789"}
{"nested": {"rt": "1//valid_shortkey_012345678901234"}}
`
	toks := oauthflow.ExtractCandidateRefreshTokens(rawMulti)
	if len(toks) != 5 {
		t.Fatalf("expected 5 extracted multi-format tokens, got %d: %v", len(toks), toks)
	}

	// Base64 JSON blob test
	b64Input := "eyJhY2NvdW50cyI6W3sicmVmcmVzaFRva2VuIjoiMS8vdmFsaWRfYjY0XzAxMjM0NTY3ODkwMTIzNDU2NzgifV19"
	b64Toks := oauthflow.ExtractCandidateRefreshTokens(b64Input)
	if len(b64Toks) != 1 || b64Toks[0] != "1//valid_b64_0123456789012345678" {
		t.Fatalf("expected Base64 JSON token extraction, got %v", b64Toks)
	}

	// BatchImportWithOptions Pro-only filter test
	mockSrv := newMockGoogleServer(t)
	defer mockSrv.Close()

	mgr := oauthflow.NewManager(oauthflow.Config{
		ClientID:     "mock-client-id.apps.googleusercontent.com",
		ClientSecret: "GOCSPX-mock_secret_28_chars_12345678",
		TokenURL:     mockSrv.URL + "/token",
		UserInfoURL:  mockSrv.URL + "/userinfo",
	})

	report := mgr.BatchImportWithOptions(context.Background(), "1//valid_acc1\n1//valid_acc2", "", func(ctx context.Context, acc oauthflow.AuthorizedAccount) (bool, string, error) {
		if acc.Email == "acc1@gmail.com" {
			return true, "PRO", nil
		}
		return false, "Gói FREE — đã tự động bỏ qua", nil
	})
	if len(report.Imported) != 1 || report.Imported[0].Email != "acc1@gmail.com" {
		t.Fatalf("expected only PRO acc1@gmail.com imported, got %+v", report.Imported)
	}
	if len(report.Skipped) != 1 || report.Skipped[0].Email != "acc2@gmail.com" {
		t.Fatalf("expected FREE acc2@gmail.com in Skipped, got %+v", report.Skipped)
	}
}

