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

func TestVerifyRequired_DowngradesExpiredTrialToFree_DistinguishesLockedJioFromPro_KeepsHealthClean_AndPrunesGhosts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			switch tok {
			case "tok-expired-jio-verify", "tok-new-free-verify":
				// Exact real Google Cloud Code response when Jio/Pro expired AND account requires Verify:
				// paidTier is null, currentTier is null, ineligibleTiers only lists free-tier!
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                nil,
					"currentTier":             nil,
					"ineligibleTiers": []map[string]any{
						{
							"reasonCode":    "VALIDATION_REQUIRED",
							"tierId":        "free-tier",
							"tierName":      "Antigravity",
							"validationUrl": "https://accounts.google.com/v3/signin/continue?plt=free_verify_tok",
						},
					},
				})
			case "tok-normal-null-paid-drop":
				// Active account whose paid subscription expired cleanly: paidTier is null, currentTier is free-tier
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                nil,
					"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
				})
			case "tok-locked-jio", "tok-locked-real-pro":
				// Both return generic Google AI Pro in loadCodeAssist while locked behind 403 VerifyRequired
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
				})
			}
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			if tok == "tok-normal-null-paid-drop" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"groups": []map[string]any{
						{
							"displayName": "Gemini Models",
							"buckets": []map[string]any{
								{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.75},
							},
						},
					},
				})
				return
			}
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{
					"code":    403,
					"message": "Verify your account to continue.",
					"details": []map[string]any{
						{"reason": "VALIDATION_REQUIRED", "metadata": map[string]any{"validation_url": "https://accounts.google.com/v3/signin/continue?plt=v1"}},
					},
				},
			})
		case strings.HasSuffix(r.URL.Path, ":fetchAvailableModels"):
			switch tok {
			case "tok-locked-jio":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"defaultAgentModelId": "gemini-4-hydrogen-high",
					"models": map[string]any{
						"gemini-4-hydrogen-high":     map[string]any{"displayName": "Gemini 4 Hydrogen"},
						"gemini-4-carbon-disabled":   map[string]any{"disabled": true},
						"gemini-4-neon-disabled":     map[string]any{"disabled": true},
						"claude-opus-5-5-disabled":   map[string]any{"disabled": true},
						"claude-sonnet-5-5-disabled": map[string]any{"disabled": true},
					},
				})
			case "tok-locked-real-pro":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"defaultAgentModelId": "gemini-4-neon-high",
					"models": map[string]any{
						"gemini-4-hydrogen-high": map[string]any{"displayName": "Gemini 4 Hydrogen"},
						"gemini-4-carbon-high":   map[string]any{"displayName": "Gemini 4 Carbon"},
						"gemini-4-neon-high":     map[string]any{"displayName": "Gemini 4 Neon"},
						"claude-opus-5-5-high":   map[string]any{"displayName": "Claude Opus 5.5"},
						"claude-sonnet-5-5-high": map[string]any{"displayName": "Claude Sonnet 5.5"},
					},
				})
			default:
				http.NotFound(w, r)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	seed := func(email, tok, initialTier string) {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        email,
			AccessToken:  tok,
			RefreshToken: "rt-" + tok,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         initialTier,
			Status:       "on",
		}); err != nil {
			t.Fatal(err)
		}
	}
	seed("expired.jio@example.com", "tok-expired-jio-verify", "PRO_TRIAL")
	seed("new.free@example.com", "tok-new-free-verify", "")
	seed("normal.drop@example.com", "tok-normal-null-paid-drop", "PRO")
	seed("locked.jio@example.com", "tok-locked-jio", "PRO")
	seed("locked.realpro@example.com", "tok-locked-real-pro", "PRO")

	qLogDir := filepath.Join(tmp, "qlog")
	qs := switcher.NewQuotaStore(qLogDir, srv.URL)
	// Seed 2 orphaned ghost entries from previously deleted accounts
	qs.Set(switcher.AccountQuota{Email: "ghost.deleted1@example.com", Tier: "PRO", WeeklyFraction: 1.0})
	qs.Set(switcher.AccountQuota{Email: "ghost.deleted2@example.com", Tier: "FREE", WeeklyFraction: 0.5})
	_ = qs.SaveToDisk()

	healthMon := vault.NewHealthMonitor(vStore, nil)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:              vStore,
		Config:             switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:             qs,
		Health:             healthMon,
		WriteCredentials:   func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary { return nil },
	})

	// 1. Single-account refresh on expired Jio + VerifyRequired downgrades to FREE immediately, persists to disk, and keeps TokenHealth healthy
	_, _ = eng.RefreshQuotas(context.Background(), "expired.jio@example.com")
	qSingle, ok := eng.GetAccountQuota("expired.jio@example.com")
	if !ok || qSingle.Tier != "FREE" || qSingle.Status != "VerifyRequired" {
		t.Fatalf("expected single refresh on expired.jio to downgrade Tier=FREE with VerifyRequired, got %+v", qSingle)
	}
	qsSingleReload := switcher.NewQuotaStore(qLogDir, srv.URL)
	qsSingleReload.HydrateFromDisk()
	if qDisk, okD := qsSingleReload.Get("expired.jio@example.com"); !okD || qDisk.Tier != "FREE" {
		t.Fatalf("expected single-account 403 refresh to flush Tier=FREE to quota_log on disk, got %+v", qDisk)
	}
	if th := healthMon.Snapshot()["expired.jio@example.com"]; th.Status != vault.HealthHealthy {
		t.Fatalf("expected 403 VerifyRequired account to keep TokenHealth=%q (not network_error), got %+v", vault.HealthHealthy, th)
	}

	// 2. Full batch refresh resolves all 5 tiers accurately, keeps all 403 health states healthy, and prunes ghost records
	_, err := eng.RefreshQuotas(context.Background(), "")
	if err != nil {
		t.Fatalf("batch RefreshQuotas failed: %v", err)
	}

	wantTiers := map[string]string{
		"expired.jio@example.com":    "FREE",
		"new.free@example.com":       "FREE",
		"normal.drop@example.com":    "FREE",
		"locked.jio@example.com":     "PRO_TRIAL",
		"locked.realpro@example.com": "PRO",
	}
	byEmail := map[string]switcher.Candidate{}
	for _, c := range eng.Status().Accounts {
		byEmail[c.Email] = c
	}
	for em, want := range wantTiers {
		if got := byEmail[em].Tier; got != want {
			t.Fatalf("account %s: expected live Candidate.Tier=%q, got %q (full=%+v)", em, want, got, byEmail[em])
		}
	}

	// Verify on-disk MultiStore also synced all downgraded tiers
	ov, _ := vStore.Inspect()
	for _, a := range ov.Accounts {
		if want, okW := wantTiers[a.Email]; okW && a.Tier != want {
			t.Fatalf("account %s: expected MultiStore on-disk Tier=%q, got %q", a.Email, want, a.Tier)
		}
	}

	// Verify TokenHealth has ZERO network_error entries for valid OAuth tokens hitting 403 VerifyRequired
	hSnap := healthMon.Snapshot()
	for em := range wantTiers {
		if hSnap[em].Status != vault.HealthHealthy {
			t.Fatalf("account %s: expected TokenHealth=%q, got %+v", em, vault.HealthHealthy, hSnap[em])
		}
	}

	// Verify orphaned ghost records were pruned from both RAM and on-disk quota_log
	if _, ghostExists := qs.Get("ghost.deleted1@example.com"); ghostExists {
		t.Fatal("expected ghost.deleted1@example.com to be pruned from QuotaStore RAM after batch refresh")
	}
	qsBatchReload := switcher.NewQuotaStore(qLogDir, srv.URL)
	if loaded := qsBatchReload.HydrateFromDisk(); loaded != len(wantTiers) {
		t.Fatalf("expected on-disk quota_log to contain exactly %d active store accounts (ghosts pruned), got %d", len(wantTiers), loaded)
	}

	// Verify RemoveAccountQuota deletes immediately from RAM & disk
	eng.RemoveAccountQuota("new.free@example.com")
	if _, exists := eng.GetAccountQuota("new.free@example.com"); exists {
		t.Fatal("expected RemoveAccountQuota to remove account from QuotaStore immediately")
	}
}

func TestTierResolution_EdgeCases_IneligibleNonVerify_PlaceholderModels_Model403Fallback_AndNoUnverifiedDiskPro(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			switch tok {
			case "tok-inel-nonverify":
				// Account is explicitly INELIGIBLE for g1-pro-tier (not VALIDATION_REQUIRED) and requires validation on Antigravity (no free-tier ID)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                nil,
					"currentTier":             nil,
					"ineligibleTiers": []map[string]any{
						{
							"reasonCode": "INELIGIBLE_ACCOUNT",
							"tierId":     "g1-pro-tier",
							"tierName":   "Google AI Pro",
						},
						{
							"reasonCode":    "VALIDATION_REQUIRED",
							"tierName":      "Antigravity",
							"validationUrl": "https://accounts.google.com/v3/signin/continue?plt=antig_free",
						},
					},
				})
			case "tok-placeholder-pro", "tok-known-jio-m403":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
				})
			case "tok-ca-503":
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"error":"unavailable"}`))
			}
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			if tok == "tok-ca-503" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"groups": []map[string]any{
						{
							"displayName": "Gemini Models",
							"buckets": []map[string]any{
								{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.8},
							},
						},
					},
				})
				return
			}
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{
					"code":    403,
					"message": "Verify your account to continue.",
					"details": []map[string]any{{"reason": "VALIDATION_REQUIRED"}},
				},
			})
		case strings.HasSuffix(r.URL.Path, ":fetchAvailableModels"):
			switch tok {
			case "tok-placeholder-pro":
				// Paid Neon placeholder ID without literal "neon"/"carbon"/"claude" string alongside Hydrogen
				_ = json.NewEncoder(w).Encode(map[string]any{
					"models": map[string]any{
						"gemini-4-hydrogen-high": map[string]any{"displayName": "Gemini 4 Hydrogen"},
						"MODEL_PLACEHOLDER_M532": map[string]any{"displayName": "Preview Paid Model"},
					},
				})
			case "tok-known-jio-m403":
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`{"error":"forbidden"}`))
			default:
				http.NotFound(w, r)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	mustSave := func(email, tok, tier string) {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        email,
			AccessToken:  tok,
			RefreshToken: "rt-" + tok,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         tier,
			Status:       "on",
		}); err != nil {
			t.Fatal(err)
		}
	}
	mustSave("inel.nonverify@example.com", "tok-inel-nonverify", "PRO")
	mustSave("placeholder.pro@example.com", "tok-placeholder-pro", "PRO")
	mustSave("known.jio@example.com", "tok-known-jio-m403", "PRO_TRIAL")
	mustSave("ca503.new@example.com", "tok-ca-503", "")

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), srv.URL)
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{
				Email:            "unmanaged.external@example.com",
				MinModelFraction: 0.9,
			}
		},
	})

	if _, err := eng.RefreshQuotas(context.Background(), ""); err != nil {
		t.Fatalf("RefreshQuotas failed: %v", err)
	}

	if q, ok := eng.GetAccountQuota("inel.nonverify@example.com"); !ok || q.Tier != "FREE" {
		t.Fatalf("expected non-VALIDATION_REQUIRED g1-pro-tier in ineligibleTiers NOT to grant PRO (want FREE), got %+v", q)
	}
	if q, ok := eng.GetAccountQuota("placeholder.pro@example.com"); !ok || q.Tier != "PRO" {
		t.Fatalf("expected MODEL_PLACEHOLDER_M532 + Hydrogen to classify as paid PRO (not PRO_TRIAL), got %+v", q)
	}
	if q, ok := eng.GetAccountQuota("known.jio@example.com"); !ok || q.Tier != "PRO_TRIAL" {
		t.Fatalf("expected known PRO_TRIAL to be preserved when fetchAvailableModels also returns 403, got %+v", q)
	}
	credCA503, err := vStore.GetAccountCredential("ca503.new@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if credCA503.Tier != "" {
		t.Fatalf("expected transient loadCodeAssist 503 NOT to persist unverified PRO tier to disk, got Tier=%q", credCA503.Tier)
	}

	// Status() with unmanaged active IDE account must NOT leak ghost entry into QuotaStore
	_ = eng.Status()
	if _, leaked := eng.GetAccountQuota("unmanaged.external@example.com"); leaked {
		t.Fatal("expected unmanaged IDE active email NOT to be inserted into QuotaStore")
	}

	// Candidate view must expose IsForbidden=true for TosBlocked accounts even when disabled ("off")
	_ = vStore.SetAccountStatus("known.jio@example.com", "off")
	qs.Set(switcher.AccountQuota{
		Email:      "known.jio@example.com",
		Tier:       "PRO_TRIAL",
		TosBlocked: true,
	})
	for _, c := range eng.Status().Accounts {
		if c.Email == "known.jio@example.com" && !c.IsForbidden {
			t.Fatalf("expected Candidate.IsForbidden=true when TosBlocked=true and status=off, got %+v", c)
		}
	}
}

