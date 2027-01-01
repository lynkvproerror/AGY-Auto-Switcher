package switcher_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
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

const sampleTosViolation403JSON = `{
  "error": {
    "code": 403,
    "message": "This service has been disabled in this account for violation of Terms of Service. Please submit an appeal to continue using this product.",
    "status": "PERMISSION_DENIED",
    "details": [
      {
        "@type": "type.googleapis.com/google.rpc.ErrorInfo",
        "reason": "TOS_VIOLATION",
        "domain": "cloudcode-pa.googleapis.com",
        "metadata": {
          "appeal_url": "https://antigravity.google.com/appeal",
          "appeal_url_link_text": "Submit Appeal",
          "uiMessage": "true"
        }
      }
    ]
  }
}`

func TestTosRestricted_DetectedViaOnboardProbeEvenWhenQuotaSummaryAndLoadCodeAssistReturn200(t *testing.T) {
	tosTokens := map[string]bool{
		"tok-yocreator": true,
		"tok-linh25002": true,
		"tok-lynkvwork": true,
	}
	var generateCalls atomic.Int32
	var mu sync.Mutex
	genTokens := map[string]int{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			rst := time.Now().UTC().Add(5 * 24 * time.Hour).Format(time.RFC3339)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.643, "resetTime": rst, "description": "used"},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 1.0},
						},
					},
					{
						"displayName": "Claude and GPT models",
						"buckets": []map[string]any{
							{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 1.0},
							{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 1.0},
						},
					},
				},
			})
		case strings.HasSuffix(r.URL.Path, ":fetchAvailableModels"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"models": map[string]any{
					"gemini-4-carbon-high": map[string]any{"displayName": "Gemini Carbon (High)"},
					"claude-opus-5-5-high": map[string]any{"displayName": "Claude Opus 5.5 (High)"},
				},
			})
		case strings.HasSuffix(r.URL.Path, ":onboardUser"):
			if tosTokens[tok] {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(sampleTosViolation403JSON))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":400,"message":"Request contains an invalid argument.","status":"INVALID_ARGUMENT"}}`))
		case strings.HasSuffix(r.URL.Path, ":generateContent"):
			generateCalls.Add(1)
			mu.Lock()
			genTokens[tok]++
			mu.Unlock()
			if tosTokens[tok] || tok == "tok-unhydrated-tos" {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(sampleTosViolation403JSON))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"response": map[string]any{}})
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	seed := []struct {
		email  string
		tok    string
		status string
	}{
		{"yocreatorhub@gmail.com", "tok-yocreator", "off"},
		{"linh25002@gmail.com", "tok-linh25002", "on"},
		{"lynkv.work@gmail.com", "tok-lynkvwork", "off"},
		{"healthy.pro@gmail.com", "tok-healthy", "on"},
	}
	for _, item := range seed {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        item.email,
			AccessToken:  item.tok,
			RefreshToken: "rt-" + item.tok,
			Expiry:       time.Now().Add(2 * time.Hour),
			Tier:         "PRO",
			ProjectID:    "aicode-consumers",
			Status:       item.status,
		}); err != nil {
			t.Fatal(err)
		}
		if item.status == "off" {
			_ = vStore.SetAccountStatus(item.email, "off")
		}
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), srv.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:          vStore,
		Config:         cfgStore,
		Quotas:         qs,
		PrimeStepDelay: time.Millisecond,
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "healthy.pro@gmail.com", ActiveModelPool: "gemini"}
		},
	})

	if _, err := eng.RefreshQuotas(context.Background(), ""); err != nil {
		t.Fatalf("RefreshQuotas batch failed: %v", err)
	}
	if gotGen := generateCalls.Load(); gotGen != 0 {
		t.Fatalf("expected 0 :generateContent calls during RefreshQuotas (zero token burn), got %d", gotGen)
	}

	for _, em := range []string{"yocreatorhub@gmail.com", "linh25002@gmail.com", "lynkv.work@gmail.com"} {
		q, ok := eng.GetAccountQuota(em)
		if !ok {
			t.Fatalf("missing quota entry for %s", em)
		}
		if !q.TosBlocked || !q.IsForbidden || q.Status != "TosRestricted" {
			t.Fatalf("%s: expected TosBlocked=true IsForbidden=true Status=TosRestricted, got %+v", em, q)
		}
		if q.Tier != "PRO" {
			t.Fatalf("%s: expected paid PRO tier preserved, got %q", em, q.Tier)
		}
		if q.ValidationURL != "https://antigravity.google.com/appeal" {
			t.Fatalf("%s: expected ValidationURL=https://antigravity.google.com/appeal, got %q", em, q.ValidationURL)
		}
		if !strings.Contains(q.ErrorMessage, "Terms of Service") {
			t.Fatalf("%s: expected ErrorMessage to contain Terms of Service reason, got %q", em, q.ErrorMessage)
		}
	}

	qHealthy, ok := eng.GetAccountQuota("healthy.pro@gmail.com")
	if !ok || qHealthy.TosBlocked || qHealthy.IsForbidden {
		t.Fatalf("expected healthy.pro@gmail.com unaffected by :onboardUser 400 probe, got %+v", qHealthy)
	}

	// Priming must completely skip all 3 ToS-restricted accounts.
	_, _ = eng.PrimeUntouchedTimers(context.Background(), true)
	mu.Lock()
	for _, tok := range []string{"tok-yocreator", "tok-linh25002", "tok-lynkvwork"} {
		if genTokens[tok] > 0 {
			mu.Unlock()
			t.Fatalf("expected 0 priming calls for restricted token %s, got %d", tok, genTokens[tok])
		}
	}
	mu.Unlock()

	// Direct PrimeAccountPool on an unhydrated ToS account must short-circuit on the first 403 and record TosRestricted.
	_, pErr := qs.PrimeAccountPool(context.Background(), vault.StoredCredential{
		Email:       "unhydrated.tos@gmail.com",
		AccessToken: "tok-unhydrated-tos",
		Expiry:      time.Now().Add(time.Hour),
		Tier:        "PRO",
		ProjectID:   "aicode-consumers",
	}, "aicode-consumers", switcher.PoolModeGemini, nil)
	if !errors.Is(pErr, switcher.ErrQuotaForbidden) {
		t.Fatalf("expected PrimeAccountPool on 403 TOS_VIOLATION to return ErrQuotaForbidden, got %v", pErr)
	}
	mu.Lock()
	unhydratedAttempts := genTokens["tok-unhydrated-tos"]
	mu.Unlock()
	if unhydratedAttempts != 1 {
		t.Fatalf("expected PrimeAccountPool to short-circuit after 1st 403 TOS_VIOLATION attempt, got %d attempts", unhydratedAttempts)
	}
	if qUnhyd, okU := qs.Get("unhydrated.tos@gmail.com"); !okU || !qUnhyd.TosBlocked || qUnhyd.Status != "TosRestricted" {
		t.Fatalf("expected PrimeAccountPool to persist TosBlocked=true Status=TosRestricted, got %+v", qUnhyd)
	}
}

func TestTosRestricted_SortedAtAbsoluteBottomBelowDisabledAndExcludedFromTotalsAndRotation(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	accounts := []struct {
		email  string
		tier   string
		status string
	}{
		{"linh25002@gmail.com", "PRO", "on"},
		{"yocreatorhub@gmail.com", "PRO", "off"},
		{"lynkv.work@gmail.com", "PRO", "off"},
		{"disabled.pro@gmail.com", "PRO", "off"},
		{"disabled.free@gmail.com", "FREE", "off"},
		{"verify.pro@gmail.com", "PRO", "on"},
		{"low.pro@gmail.com", "PRO", "on"},
		{"healthy.pro@gmail.com", "PRO", "on"},
		{"active.pro@gmail.com", "PRO", "on"},
	}
	for _, a := range accounts {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        a.email,
			AccessToken:  "tok-" + a.email,
			RefreshToken: "rt-" + a.email,
			Expiry:       time.Now().Add(2 * time.Hour),
			Tier:         a.tier,
			ProjectID:    "aicode-consumers",
			Status:       a.status,
		}); err != nil {
			t.Fatal(err)
		}
		if a.status == "off" {
			_ = vStore.SetAccountStatus(a.email, "off")
		}
	}

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "http://127.0.0.1:1")
	rst := time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339)

	for _, tosEm := range []string{"linh25002@gmail.com", "yocreatorhub@gmail.com", "lynkv.work@gmail.com"} {
		qs.Set(switcher.AccountQuota{
			Email:                  tosEm,
			Tier:                   "PRO",
			ProjectID:              "aicode-consumers",
			WeeklyFraction:         1.0,
			FiveHourFraction:       1.0,
			ClaudeWeeklyFraction:   1.0,
			ClaudeFiveHourFraction: 1.0,
			HasClaudeQuota:         true,
			IsForbidden:            true,
			TosBlocked:             true,
			Status:                 "TosRestricted",
			ErrorMessage:           "This service has been disabled in this account for violation of Terms of Service.",
			ValidationURL:          "https://antigravity.google.com/appeal",
			LastUpdated:            time.Now().UTC(),
		})
	}
	qs.Set(switcher.AccountQuota{
		Email: "disabled.pro@gmail.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.90, FiveHourFraction: 0.90, ClaudeWeeklyFraction: 0.90, ClaudeFiveHourFraction: 0.90, HasClaudeQuota: true, WeeklyReset: rst,
	})
	qs.Set(switcher.AccountQuota{
		Email: "disabled.free@gmail.com", Tier: "FREE", ProjectID: "aicode-consumers",
		WeeklyFraction: 1.0, FiveHourFraction: 1.0, WeeklyReset: rst,
	})
	qs.Set(switcher.AccountQuota{
		Email: "verify.pro@gmail.com", Tier: "PRO", ProjectID: "aicode-consumers",
		IsForbidden: true, Status: "VerifyRequired", ValidationURL: "https://accounts.google.com/verify",
	})
	qs.Set(switcher.AccountQuota{
		Email: "low.pro@gmail.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.50, FiveHourFraction: 0.05, ClaudeWeeklyFraction: 0.50, ClaudeFiveHourFraction: 0.05, HasClaudeQuota: true, WeeklyReset: rst, FiveHourReset: rst,
	})
	qs.Set(switcher.AccountQuota{
		Email: "healthy.pro@gmail.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.95, FiveHourFraction: 0.95, ClaudeWeeklyFraction: 0.95, ClaudeFiveHourFraction: 0.95, HasClaudeQuota: true, WeeklyReset: rst, FiveHourReset: rst,
	})
	qs.Set(switcher.AccountQuota{
		Email: "active.pro@gmail.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.80, FiveHourFraction: 0.80, ClaudeWeeklyFraction: 0.80, ClaudeFiveHourFraction: 0.80, HasClaudeQuota: true, WeeklyReset: rst, FiveHourReset: rst,
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:  vStore,
		Config: cfgStore,
		Quotas: qs,
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "active.pro@gmail.com", ActiveModelPool: "gemini", MinModelFraction: 0.80, GeminiMinFraction: 0.80, HasGeminiQuota: true}
		},
	})

	for _, mode := range []string{switcher.PoolModeAuto, switcher.PoolModeSplit} {
		_, _ = cfgStore.Modify(func(c switcher.Config) switcher.Config {
			c.QuotaPoolMode = mode
			return c
		})
		st := eng.Status()
		wantTosEmails := []string{"linh25002@gmail.com", "lynkv.work@gmail.com", "yocreatorhub@gmail.com"}
		if st.TosRestrictedCount != 3 || !reflect.DeepEqual(st.TosRestrictedEmails, wantTosEmails) {
			t.Fatalf("mode=%s: expected TosRestrictedCount=3 emails=%v, got count=%d emails=%v", mode, wantTosEmails, st.TosRestrictedCount, st.TosRestrictedEmails)
		}
		if len(st.Accounts) != 9 {
			t.Fatalf("mode=%s: expected 9 accounts, got %d", mode, len(st.Accounts))
		}
		// Last 3 rows MUST be the 3 ToS-restricted accounts (below both disabled.pro and disabled.free)!
		tail := st.Accounts[len(st.Accounts)-3:]
		for i, c := range tail {
			if !c.TosBlocked || !c.IsForbidden || c.QuotaStatus != "TosRestricted" || c.SkipReason != "tos_restricted" || c.Eligible {
				t.Fatalf("mode=%s tail[%d]: expected TosBlocked=true QuotaStatus=TosRestricted SkipReason=tos_restricted Eligible=false, got %+v", mode, i, c)
			}
			if c.ValidationURL != "https://antigravity.google.com/appeal" || !strings.Contains(c.ErrorMessage, "Terms of Service") {
				t.Fatalf("mode=%s tail[%d]: expected appeal URL + error_message on Candidate, got %+v", mode, i, c)
			}
		}
		for i := 0; i < len(st.Accounts)-3; i++ {
			if st.Accounts[i].TosBlocked {
				t.Fatalf("mode=%s: found ToS account %s above non-ToS/disabled rows at index %d", mode, st.Accounts[i].Email, i)
			}
		}
		// PoolTotals must only count the 3 enabled non-forbidden accounts (active.pro, healthy.pro, low.pro).
		if st.PoolTotals.Gemini.Accounts != 3 || st.PoolTotals.Claude.Accounts != 3 {
			t.Fatalf("mode=%s: expected PoolTotals to exclude all ToS/Verify/disabled accounts (want 3), got %+v", mode, st.PoolTotals)
		}
	}

	creds, _ := vStore.ListAccountCredentials()
	ranked := switcher.RankCandidatesForPool(creds, qs.Snapshot(), nil, "active.pro@gmail.com", cfgStore.Get(), "gemini")
	for _, r := range ranked {
		if r.TosBlocked || strings.Contains(r.Email, "linh25002") || strings.Contains(r.Email, "yocreatorhub") || strings.Contains(r.Email, "lynkv.work") {
			t.Fatalf("CRITICAL: RankCandidatesForPool included ToS-restricted account: %+v", r)
		}
	}
}

func TestTosRestricted_ProxyFailoverPersistsTosAndActiveAccountEvacuates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		case strings.Contains(r.URL.Path, ":retrieveUserQuotaSummary"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets": []map[string]any{
							{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.90},
							{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 0.90},
						},
					},
				},
			})
		case strings.Contains(r.URL.Path, ":onboardUser"):
			if strings.Contains(auth, "tok-linh25002") {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(sampleTosViolation403JSON))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":400,"status":"INVALID_ARGUMENT"}}`))
		case strings.Contains(r.URL.Path, ":streamGenerateContent"):
			if strings.Contains(auth, "tok-linh25002") {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(sampleTosViolation403JSON))
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("data: {\"served_by\":\"" + auth + "\"}\n\n"))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "linh25002@gmail.com", AccessToken: "tok-linh25002", RefreshToken: "rt-linh",
		Expiry: time.Now().Add(2 * time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
	})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "healthy.backup@gmail.com", AccessToken: "tok-backup", RefreshToken: "rt-backup",
		Expiry: time.Now().Add(2 * time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
	})

	var activeMu sync.Mutex
	activeEmail := "linh25002@gmail.com"

	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), srv.URL)
	qs.Set(switcher.AccountQuota{
		Email: "linh25002@gmail.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.90, FiveHourFraction: 0.90, ClaudeWeeklyFraction: 0.90, ClaudeFiveHourFraction: 0.90, HasClaudeQuota: true,
	})
	qs.Set(switcher.AccountQuota{
		Email: "healthy.backup@gmail.com", Tier: "PRO", ProjectID: "aicode-consumers",
		WeeklyFraction: 0.95, FiveHourFraction: 0.95, ClaudeWeeklyFraction: 0.95, ClaudeFiveHourFraction: 0.95, HasClaudeQuota: true,
	})

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, targetEmail string) (string, bool, error) {
			activeMu.Lock()
			activeEmail = targetEmail
			activeMu.Unlock()
			return targetEmail, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			activeMu.Lock()
			em := activeEmail
			activeMu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{
				Email:             em,
				ActiveModelPool:   "gemini",
				UserTierID:        "g1-pro-tier",
				UserTierName:      "Google AI Pro",
				HasGeminiQuota:    true,
				GeminiMinFraction: 0.90,
				MinModelFraction:  0.90,
			}
		},
	})
	proxy := eng.AttachNewCloudCodeProxy(srv.URL)
	proxy.SetTarget(ccpaproxy.TargetAccount{
		Email:       "linh25002@gmail.com",
		AccessToken: "tok-linh25002",
		ProjectID:   "aicode-consumers",
		Expiry:      time.Now().Add(time.Hour),
	})
	proxySrv := httptest.NewServer(proxy)
	defer proxySrv.Close()

	resp, err := http.Post(
		proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"aicode-consumers","model":"gemini-4-carbon-high","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(bodyBytes), "tok-backup") {
		t.Fatalf("expected transparent 403 ToS failover to tok-backup, got HTTP %d body=%s", resp.StatusCode, string(bodyBytes))
	}

	// Wait briefly for any background RefreshQuotas spawned by recordProxyStepFailure and run UpdateFromLiveSummary:
	// linh25002@gmail.com MUST remain TosBlocked=true, Status=TosRestricted!
	time.Sleep(80 * time.Millisecond)
	qs.UpdateFromLiveSummaryWithFallbackTier(&idlegate.UserQuotaCreditsSummary{
		Email:             "linh25002@gmail.com",
		UserTierID:        "g1-pro-tier",
		UserTierName:      "Google AI Pro",
		HasGeminiQuota:    true,
		GeminiMinFraction: 0.90,
		MinModelFraction:  0.90,
	}, "PRO")

	qLinh, ok := eng.GetAccountQuota("linh25002@gmail.com")
	if !ok || !qLinh.TosBlocked || !qLinh.IsForbidden || qLinh.Status != "TosRestricted" {
		t.Fatalf("expected linh25002@gmail.com to stay TosBlocked=true Status=TosRestricted after failover + background refresh, got %+v", qLinh)
	}

	// Since handleProxyStepFailover already switched the live per-step proxy session to healthy.backup@gmail.com,
	// verify Status().ActiveEmail reflects healthy.backup@gmail.com immediately.
	if gotAct := eng.Status().ActiveEmail; gotAct != "healthy.backup@gmail.com" {
		t.Fatalf("expected active session already rescued to healthy.backup@gmail.com, got %q", gotAct)
	}

	// Now test EvacuateIfActiveTosRestricted when an idle active IDE account (e.g. yocreatorhub@gmail.com) is detected
	// as TosRestricted during a periodic RefreshQuotas pass.
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "yocreatorhub@gmail.com", AccessToken: "tok-yocreator", RefreshToken: "rt-yo",
		Expiry: time.Now().Add(2 * time.Hour), Tier: "PRO", ProjectID: "aicode-consumers", Status: "on",
	})
	qs.Set(switcher.AccountQuota{
		Email: "yocreatorhub@gmail.com", Tier: "PRO", ProjectID: "aicode-consumers",
		IsForbidden: true, TosBlocked: true, Status: "TosRestricted",
		ValidationURL: "https://antigravity.google.com/appeal",
	})
	engIdle := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, targetEmail string) (string, bool, error) {
			activeMu.Lock()
			activeEmail = targetEmail
			activeMu.Unlock()
			return targetEmail, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			activeMu.Lock()
			em := activeEmail
			activeMu.Unlock()
			return &idlegate.UserQuotaCreditsSummary{Email: em, ActiveModelPool: "gemini"}
		},
	})
	activeMu.Lock()
	activeEmail = "yocreatorhub@gmail.com"
	activeMu.Unlock()
	evac, toEm, evErr := engIdle.EvacuateIfActiveTosRestricted(context.Background(), "yocreatorhub@gmail.com")
	if evErr != nil || !evac || toEm != "healthy.backup@gmail.com" {
		t.Fatalf("expected EvacuateIfActiveTosRestricted -> healthy.backup@gmail.com, got evac=%v to=%q err=%v", evac, toEm, evErr)
	}
}

func TestTosRestricted_BatchImportOnboards403AndTosAccountsAsOffInsteadOfRejecting(t *testing.T) {
	cloudSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			if tok == "tok-tos-free" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"currentTier":             map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			if tok == "tok-generic-403" {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`{"error":{"code":403,"status":"PERMISSION_DENIED","message":"Caller does not have permission"}}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{
					{
						"displayName": "Gemini Models",
						"buckets":     []map[string]any{{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.9}},
					},
				},
			})
		case strings.HasSuffix(r.URL.Path, ":onboardUser"):
			if tok == "tok-tos-pro" || tok == "tok-tos-free" {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(sampleTosViolation403JSON))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":400}}`))
		case strings.HasSuffix(r.URL.Path, ":fetchAvailableModels"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"models": map[string]any{"gemini-4-carbon-high": map[string]any{"disabled": false}},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer cloudSrv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	// Disable FREE tier in rotation config to prove 403/ToS accounts are STILL imported into the 403 management vault!
	_, _ = cfgStore.Modify(func(c switcher.Config) switcher.Config {
		c.AllowPro = true
		c.AllowFree = false
		return c
	})
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), cloudSrv.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
	})

	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/token":
			_ = r.ParseForm()
			rt := r.FormValue("refresh_token")
			tok := "tok-tos-pro"
			switch rt {
			case "1//rt_tos_free_banned_account_00001":
				tok = "tok-tos-free"
			case "1//rt_generic_403_banned_acc_00002":
				tok = "tok-generic-403"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": tok,
				"expires_in":   3600,
				"token_type":   "Bearer",
			})
		case "/userinfo":
			auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			em := "tos.pro@gmail.com"
			switch auth {
			case "tok-tos-free":
				em = "tos.free@gmail.com"
			case "tok-generic-403":
				em = "generic.403@gmail.com"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"email": em, "name": em})
		}
	}))
	defer oauthSrv.Close()

	flowMgr := oauthflow.NewManager(oauthflow.Config{
		ClientID:     "cid",
		ClientSecret: "sec",
		TokenURL:     oauthSrv.URL + "/token",
		UserInfoURL:  oauthSrv.URL + "/userinfo",
		OnAuthorized: func(acc oauthflow.AuthorizedAccount) error {
			return vStore.SaveAuthenticatedAccount(vault.AccountInput{
				Email:        acc.Email,
				AccessToken:  acc.AccessToken,
				RefreshToken: acc.RefreshToken,
				ExpiresIn:    acc.ExpiresIn,
				Expiry:       acc.Expiry,
				Tier:         acc.Tier,
				ProjectID:    acc.ProjectID,
				Status:       acc.InitialStatus,
			})
		},
	})

	rawTokens := strings.Join([]string{
		"1//rt_tos_pro_banned_account_00000",
		"1//rt_tos_free_banned_account_00001",
		"1//rt_generic_403_banned_acc_00002",
	}, "\n")
	rep := flowMgr.BatchImportWithOptions(context.Background(), rawTokens, "", func(ctx context.Context, acc oauthflow.AuthorizedAccount) (bool, string, error) {
		return eng.VerifyAndHydrateImportedAccount(ctx, acc, false)
	})
	if len(rep.Imported) != 3 || len(rep.Skipped) != 0 || len(rep.Failed) != 0 {
		t.Fatalf("expected all 3 banned 403 refresh_tokens imported (0 skipped, 0 failed), got imported=%d skipped=%+v failed=%+v",
			len(rep.Imported), rep.Skipped, rep.Failed)
	}

	for _, em := range []string{"tos.pro@gmail.com", "tos.free@gmail.com", "generic.403@gmail.com"} {
		cred, err := vStore.GetAccountCredential(em)
		if err != nil {
			t.Fatalf("expected %s persisted in MultiStore: %v", em, err)
		}
		if cred.Status != "off" {
			t.Fatalf("expected imported 403 account %s saved with safe status='off', got %q", em, cred.Status)
		}
		q, ok := eng.GetAccountQuota(em)
		if !ok || !q.IsForbidden {
			t.Fatalf("expected QuotaStore hydrated with IsForbidden=true for %s, got ok=%v q=%+v", em, ok, q)
		}
	}
}

