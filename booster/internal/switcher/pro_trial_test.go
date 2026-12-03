package switcher_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestProTrialJio_DetectionFromQuotaGroupAndTrialName_AndVerifyRequiredStatus(t *testing.T) {
	now := time.Now().UTC()
	wkRst := now.Add(6 * 24 * time.Hour).Format(time.RFC3339)
	fhRst := now.Add(4 * time.Hour).Format(time.RFC3339)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			switch tok {
			case "tok-jio-generic-name":
				// Replica returning generic "Google AI Pro" name even for Jio account
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
					"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
				})
			case "tok-jio-explicit-trial":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier": map[string]any{
						"id":                      "g1-pro-tier",
						"name":                    "Google AI Pro · Trial",
						"upgradeSubscriptionText": "Your Google AI Pro trial has lower rate limits and fewer models than paid Pro.",
					},
				})
			case "tok-verify-pro":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
				})
			default:
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
				})
			}
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			switch tok {
			case "tok-jio-generic-name", "tok-jio-explicit-trial":
				// Exact Jio signature: gemini-weekly + gemini-5h with ONLY "Gemini 4 Hydrogen" and NO Claude group
				_ = json.NewEncoder(w).Encode(map[string]any{
					"groups": []map[string]any{
						{
							"displayName": "Gemini Models",
							"description": "Models within this group: Gemini 4 Hydrogen",
							"buckets": []map[string]any{
								{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 1.0, "resetTime": now.Add(7 * 24 * time.Hour).Format(time.RFC3339)},
								{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 1.0, "resetTime": now.Add(5 * time.Hour).Format(time.RFC3339)},
							},
						},
					},
				})
			case "tok-verify-pro":
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"error": map[string]any{
						"code":    403,
						"message": "Verify your account to continue.",
						"status":  "PERMISSION_DENIED",
						"details": []map[string]any{
							{"reason": "VALIDATION_REQUIRED"},
						},
					},
				})
			default:
				_ = json.NewEncoder(w).Encode(map[string]any{
					"groups": []map[string]any{
						{
							"displayName": "Gemini Models",
							"description": "Models within this group: Gemini 4 Neon, Gemini 4 Carbon, Gemini 4 Hydrogen",
							"buckets": []map[string]any{
								{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.82, "resetTime": wkRst, "description": "used"},
								{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 0.90, "resetTime": fhRst, "description": "used"},
							},
						},
						{
							"displayName": "Claude and GPT models",
							"description": "Models within this group: Claude Opus 5.5, Claude Sonnet 5.5",
							"buckets": []map[string]any{
								{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 1.0, "resetTime": wkRst, "description": "used"},
								{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 1.0, "resetTime": fhRst, "description": "used"},
							},
						},
					},
				})
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	seed := func(email, tok, status string) {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        email,
			AccessToken:  tok,
			RefreshToken: "rt-" + tok,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         "PRO",
			Status:       status,
		})
		if status == "off" {
			_ = vStore.SetAccountStatus(email, "off")
		}
	}
	seed("jio_disabled@example.com", "tok-jio-generic-name", "off")
	seed("jio_explicit@example.com", "tok-jio-explicit-trial", "on")
	seed("verify_pro@example.com", "tok-verify-pro", "on")
	seed("paid_pro@example.com", "tok-paid-pro", "on")

	qLogDir := filepath.Join(tmp, "qlog")
	qs := switcher.NewQuotaStore(qLogDir, srv.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return nil
		},
	})

	_, _ = eng.RefreshQuotas(context.Background(), "")

	byEmail := map[string]switcher.Candidate{}
	for _, c := range eng.Status().Accounts {
		byEmail[c.Email] = c
	}

	jioDis := byEmail["jio_disabled@example.com"]
	if jioDis.Tier != "PRO_TRIAL" || jioDis.Status != "off" {
		t.Fatalf("expected jio_disabled Tier=PRO_TRIAL Status=off, got %+v", jioDis)
	}
	if jioDis.HasClaudeQuota || jioDis.ClaudeWeeklyFraction != 0.0 {
		t.Fatalf("expected PRO_TRIAL to have 0%% Claude quota, got %+v", jioDis)
	}

	jioExp := byEmail["jio_explicit@example.com"]
	if jioExp.Tier != "PRO_TRIAL" {
		t.Fatalf("expected jio_explicit Tier=PRO_TRIAL, got %+v", jioExp)
	}

	verPro := byEmail["verify_pro@example.com"]
	if verPro.Tier != "PRO" || verPro.QuotaStatus != "VerifyRequired" || verPro.SkipReason != "verify_required" {
		t.Fatalf("expected verify_pro Tier=PRO QuotaStatus=VerifyRequired SkipReason=verify_required, got %+v", verPro)
	}

	paidPro := byEmail["paid_pro@example.com"]
	if paidPro.Tier != "PRO" || !paidPro.HasClaudeQuota {
		t.Fatalf("expected paid_pro Tier=PRO HasClaudeQuota=true, got %+v", paidPro)
	}

	// Verify on-disk store updated to PRO_TRIAL
	ov, _ := vStore.Inspect()
	for _, a := range ov.Accounts {
		if a.Email == "jio_disabled@example.com" && a.Tier != "PRO_TRIAL" {
			t.Fatalf("expected on-disk store Tier=PRO_TRIAL for jio_disabled, got %+v", a)
		}
	}

	// Verify HydrateFromDisk preserves PRO_TRIAL and 0% Claude
	qsReload := switcher.NewQuotaStore(qLogDir, srv.URL)
	qsReload.HydrateFromDisk()
	qJio, ok := qsReload.Get("jio_disabled@example.com")
	if !ok || qJio.Tier != "PRO_TRIAL" || qJio.ClaudeWeeklyFraction != 0.0 {
		t.Fatalf("expected reloaded PRO_TRIAL with 0%% Claude, got %+v", qJio)
	}
}

func TestProTrialJio_RanksBelowPaidProAndBlocksClaudeCarbonNeonSessions(t *testing.T) {
	creds := []vault.StoredCredential{
		{Email: "active@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt1"},
		{Email: "jio@example.com", Tier: "PRO_TRIAL", Status: "on", RefreshToken: "rt2"},
		{Email: "paid@example.com", Tier: "PRO", Status: "on", RefreshToken: "rt3"},
	}
	quotas := map[string]switcher.AccountQuota{
		"active@example.com": {Email: "active@example.com", Tier: "PRO", WeeklyFraction: 0.05, FiveHourFraction: 0.05, HasClaudeQuota: true},
		"jio@example.com":    {Email: "jio@example.com", Tier: "PRO_TRIAL", WeeklyFraction: 1.0, FiveHourFraction: 1.0, HasClaudeQuota: false},
		"paid@example.com":   {Email: "paid@example.com", Tier: "PRO", WeeklyFraction: 0.60, FiveHourFraction: 0.70, ClaudeWeeklyFraction: 0.90, ClaudeFiveHourFraction: 0.90, HasClaudeQuota: true},
	}

	// 1. In Gemini pool (Hydrogen session), Paid PRO (60%) MUST rank ahead of PRO_TRIAL (100%)!
	rankedGem := switcher.RankCandidatesForPoolAndModels(creds, quotas, nil, "active@example.com", switcher.DefaultConfig(), "gemini", []string{"MODEL_PLACEHOLDER_M525"})
	if len(rankedGem) < 2 || rankedGem[0].Email != "paid@example.com" || rankedGem[1].Email != "jio@example.com" {
		t.Fatalf("expected paid@example.com ranked ahead of jio@example.com, got %+v", rankedGem)
	}

	// 2. When active conversation requires Carbon (M427) or Neon (M532), PRO_TRIAL is rejected by SupportsRequiredModels
	if quotas["jio@example.com"].SupportsRequiredModels([]string{"MODEL_PLACEHOLDER_M532"}) {
		t.Fatal("expected PRO_TRIAL to reject Neon model M532")
	}
	if quotas["jio@example.com"].SupportsRequiredModels([]string{"gemini-4-carbon-high"}) {
		t.Fatal("expected PRO_TRIAL to reject Carbon model")
	}
	if !quotas["jio@example.com"].SupportsRequiredModels([]string{"MODEL_PLACEHOLDER_M525"}) {
		t.Fatal("expected PRO_TRIAL to support Hydrogen model M525")
	}

	// 3. In Claude pool, PRO_TRIAL is completely ineligible!
	rankedClaude := switcher.RankCandidatesForPool(creds, quotas, nil, "active@example.com", switcher.DefaultConfig(), "claude")
	for _, c := range rankedClaude {
		if c.Email == "jio@example.com" {
			t.Fatalf("expected PRO_TRIAL account to be excluded from Claude pool candidates, got %+v", rankedClaude)
		}
	}
}

func TestVerifyRequired_ExtractsValidationURL(t *testing.T) {
	wantURL := "https://accounts.google.com/v3/signin/continue?plt=AKgnsb_test_token&continue=https://developers.google.com/gemini-code-assist/auth/auth_success_gemini"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{
					"code":    403,
					"message": "Verify your account to continue.",
					"details": []map[string]any{
						{
							"reason":   "VALIDATION_REQUIRED",
							"metadata": map[string]any{"validation_url": wantURL},
						},
					},
				},
			})
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "verify.url@example.com",
		AccessToken:  "tok-v",
		RefreshToken: "rt-v",
		Expiry:       time.Now().Add(time.Hour),
		Tier:         "PRO",
		Status:       "on",
	})

	qLogDir := filepath.Join(tmp, "qlog")
	qs := switcher.NewQuotaStore(qLogDir, srv.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:              vStore,
		Config:             switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:             qs,
		WriteCredentials:   func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary { return nil },
	})

	_, _ = eng.RefreshQuotas(context.Background(), "")
	q, ok := eng.GetAccountQuota("verify.url@example.com")
	if !ok || q.ValidationURL != wantURL {
		t.Fatalf("expected AccountQuota.ValidationURL=%q, got %+v", wantURL, q)
	}
	st := eng.Status()
	if len(st.Accounts) != 1 || st.Accounts[0].ValidationURL != wantURL {
		t.Fatalf("expected Candidate.ValidationURL=%q, got %+v", wantURL, st.Accounts)
	}
}

func TestVerifyRequired_PreservesPaidTierFromIneligibleTiers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "aicode-consumers",
				"currentTier":             map[string]any{"id": "free-tier", "name": "Free"},
				"ineligibleTiers": []map[string]any{
					{
						"reasonCode":    "VALIDATION_REQUIRED",
						"tierId":        "g1-pro-tier",
						"tierName":      "Google AI Pro",
						"validationUrl": "https://accounts.google.com/v3/signin/continue?plt=tok123",
					},
				},
			})
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{"code": 403, "message": "Verify your account to continue."},
			})
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email: "locked.pro@example.com", AccessToken: "tok", RefreshToken: "rt",
		Expiry: time.Now().Add(time.Hour), Tier: "PRO", Status: "on",
	})
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), srv.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:              vStore,
		Config:             switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:             qs,
		WriteCredentials:   func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary { return nil },
	})

	_, _ = eng.RefreshQuotas(context.Background(), "")
	q, ok := eng.GetAccountQuota("locked.pro@example.com")
	if !ok || q.Tier != "PRO" || q.Status != "VerifyRequired" {
		t.Fatalf("expected locked PRO account to keep Tier=PRO & VerifyRequired, got %+v", q)
	}
}
