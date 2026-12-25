package switcher_test

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestTierDowngrade_DetectionAndStoreSync_AndDisabledAccountQuotaRefresh(t *testing.T) {
	now := time.Now().UTC()
	wkRst := now.Add(6 * 24 * time.Hour).Format(time.RFC3339)
	fhRst := now.Add(4 * time.Hour).Format(time.RFC3339)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case strings.HasSuffix(r.URL.Path, ":loadCodeAssist"):
			switch tok {
			case "tok-enabled-drop":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
					"paidTier":                map[string]any{"id": "free-tier", "name": "Antigravity Starter Quota"},
				})
			case "tok-disabled-drop":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "aicode-consumers",
					"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
					"paidTier":                map[string]any{"id": "g1-plus-tier", "name": "Google AI Plus"},
				})
			default:
				_ = json.NewEncoder(w).Encode(map[string]any{
					"cloudaicompanionProject": "proj-pro",
					"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
				})
			}
		case strings.HasSuffix(r.URL.Path, ":retrieveUserQuotaSummary"):
			switch tok {
			case "tok-enabled-drop":
				// Exact Free-tier shape: only gemini-weekly, no gemini-5h, no Claude group
				_ = json.NewEncoder(w).Encode(map[string]any{
					"groups": []map[string]any{
						{
							"displayName": "Gemini Models",
							"buckets": []map[string]any{
								{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.28, "resetTime": wkRst, "description": "used"},
							},
						},
					},
				})
			case "tok-disabled-drop":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"groups": []map[string]any{
						{
							"displayName": "Gemini Models",
							"buckets": []map[string]any{
								{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.64, "resetTime": wkRst, "description": "used"},
							},
						},
					},
				})
			case "tok-disabled-pro":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"groups": []map[string]any{
						{
							"displayName": "Gemini Models",
							"buckets": []map[string]any{
								{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.72, "resetTime": wkRst, "description": "used"},
								{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 0.91, "resetTime": fhRst, "description": "used"},
							},
						},
						{
							"displayName": "Claude and GPT models",
							"buckets": []map[string]any{
								{"bucketId": "3p-weekly", "window": "weekly", "remainingFraction": 0.95, "resetTime": wkRst, "description": "used"},
								{"bucketId": "3p-5h", "window": "5h", "remainingFraction": 0.95, "resetTime": fhRst, "description": "used"},
							},
						},
					},
				})
			default:
				_ = json.NewEncoder(w).Encode(map[string]any{
					"groups": []map[string]any{
						{
							"displayName": "Gemini Models",
							"buckets": []map[string]any{
								{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.85, "resetTime": wkRst, "description": "used"},
								{"bucketId": "gemini-5h", "window": "5h", "remainingFraction": 1.0, "resetTime": fhRst, "description": "used"},
							},
						},
						{
							"displayName": "Claude and GPT models",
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
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        email,
			AccessToken:  tok,
			RefreshToken: "rt-" + tok,
			Expiry:       time.Now().Add(1 * time.Hour),
			Tier:         "PRO", // Stale stored PRO tier before subscription expired!
			Status:       status,
		}); err != nil {
			t.Fatal(err)
		}
		if status == "off" {
			if err := vStore.SetAccountStatus(email, "off"); err != nil {
				t.Fatal(err)
			}
		}
	}

	seed("enabled_drop@example.com", "tok-enabled-drop", "on")
	seed("disabled_drop@example.com", "tok-disabled-drop", "off")
	seed("disabled_pro@example.com", "tok-disabled-pro", "off")
	seed("enabled_pro@example.com", "tok-enabled-pro", "on")

	qLogDir := filepath.Join(tmp, "qlog")
	qs := switcher.NewQuotaStore(qLogDir, srv.URL)
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           cfgStore,
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		Refresher: func(_ context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			return oauthflow.AuthorizedAccount{
				AccessToken:  strings.TrimPrefix(rt, "rt-"),
				RefreshToken: rt,
				Expiry:       time.Now().Add(time.Hour),
			}, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return nil
		},
	})

	if _, err := eng.RefreshQuotas(context.Background(), ""); err != nil {
		t.Fatalf("RefreshQuotas failed: %v", err)
	}

	// 1. Verify EngineStatus.Accounts reflects live FREE tiers, updated quotas on OFF accounts, preserved OFF status, and 0% Claude on FREE
	byEmail := map[string]switcher.Candidate{}
	for _, c := range eng.Status().Accounts {
		byEmail[c.Email] = c
	}

	enDrop := byEmail["enabled_drop@example.com"]
	if enDrop.Tier != "FREE" {
		t.Fatalf("expected enabled_drop@example.com Tier=FREE immediately after refresh, got %q", enDrop.Tier)
	}
	if !enDrop.Eligible || enDrop.SkipReason != "" {
		t.Fatalf("expected enabled_drop@example.com (FREE) to remain eligible by default when AllowFree=true (ranked behind PRO), got %+v", enDrop)
	}
	if enDrop.HasClaudeQuota || enDrop.ClaudeWeeklyFraction != 0.0 || enDrop.ClaudeFiveHourFraction != 0.0 {
		t.Fatalf("expected FREE account to report 0%% Claude quota, got %+v", enDrop)
	}
	_, _ = cfgStore.Modify(func(cur switcher.Config) switcher.Config {
		cur.AllowFree = false
		return cur
	})
	for _, c := range eng.Status().Accounts {
		if c.Email == "enabled_drop@example.com" && (c.Eligible || c.SkipReason != "tier_disabled") {
			t.Fatalf("expected enabled_drop@example.com to become ineligible (tier_disabled) when AllowFree=false, got %+v", c)
		}
	}
	_, _ = cfgStore.Modify(func(cur switcher.Config) switcher.Config {
		cur.AllowFree = true
		return cur
	})

	disDrop := byEmail["disabled_drop@example.com"]
	if disDrop.Tier != "PLUS" || disDrop.Status != "off" {
		t.Fatalf("expected disabled_drop@example.com (g1-plus-tier) Tier=PLUS and Status=off, got %+v", disDrop)
	}
	if math.Abs(disDrop.WeeklyFraction-0.64) > 0.001 {
		t.Fatalf("expected disabled_drop@example.com WeeklyFraction=0.64 updated while off, got %v", disDrop.WeeklyFraction)
	}

	disPro := byEmail["disabled_pro@example.com"]
	if disPro.Tier != "PRO" || disPro.Status != "off" {
		t.Fatalf("expected disabled_pro@example.com Tier=PRO and Status=off, got %+v", disPro)
	}
	if math.Abs(disPro.WeeklyFraction-0.72) > 0.001 || math.Abs(disPro.FiveHourFraction-0.91) > 0.001 {
		t.Fatalf("expected disabled_pro@example.com quotas updated (0.72/0.91) while off, got %+v", disPro)
	}

	// 2. Verify MultiStore on disk also updated Tier="FREE" while preserving Status="off"!
	ov, err := vStore.Inspect()
	if err != nil {
		t.Fatal(err)
	}
	storeMap := map[string]vault.StoredSummary{}
	for _, a := range ov.Accounts {
		storeMap[a.Email] = a
	}
	if storeMap["enabled_drop@example.com"].Tier != "FREE" || storeMap["enabled_drop@example.com"].Status != "on" {
		t.Fatalf("expected on-disk store Tier=FREE Status=on for enabled_drop, got %+v", storeMap["enabled_drop@example.com"])
	}
	if storeMap["disabled_drop@example.com"].Tier != "PLUS" || storeMap["disabled_drop@example.com"].Status != "off" {
		t.Fatalf("expected on-disk store Tier=PLUS Status=off for disabled_drop (g1-plus-tier), got %+v", storeMap["disabled_drop@example.com"])
	}

	// 3. Verify HydrateFromDisk preserves 0% Claude on FREE accounts across restarts
	qsReload := switcher.NewQuotaStore(qLogDir, srv.URL)
	qsReload.HydrateFromDisk()
	qFreeReload, ok := qsReload.Get("enabled_drop@example.com")
	if !ok || qFreeReload.Tier != "FREE" || qFreeReload.ClaudeWeeklyFraction != 0.0 {
		t.Fatalf("expected reloaded FREE account to preserve Tier=FREE & ClaudeWeeklyFraction=0.0, got %+v", qFreeReload)
	}
}

func TestActiveAccountDowngradedToFree_EvacuatesToProCandidate(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"dropped_active@example.com", "pro_backup@example.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29." + em,
			RefreshToken: "1//rt_" + em,
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         "PRO",
			Status:       "on",
		})
	}
	_ = vStore.UpdateAccountTierAndProject("dropped_active@example.com", "FREE", "aicode-consumers")

	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), "")
	qs.Set(switcher.AccountQuota{Email: "dropped_active@example.com", Tier: "FREE", WeeklyFraction: 1.0, FiveHourFraction: 1.0})
	qs.Set(switcher.AccountQuota{Email: "pro_backup@example.com", Tier: "PRO", WeeklyFraction: 0.90, FiveHourFraction: 0.95})

	active := "dropped_active@example.com"
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:            vStore,
		Config:           switcher.NewConfigStore(filepath.Join(tmp, "cfg.json")),
		Quotas:           qs,
		WriteCredentials: func(vault.StoredCredential) error { return nil },
		HotSwapLS: func(_ context.Context, target string) (string, bool, error) {
			active = target
			return target, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: active, ActiveModelPool: "gemini"}
		},
	})

	evacuated, toEmail, err := eng.EvacuateIfActiveDowngraded(context.Background(), "dropped_active@example.com")
	if err != nil {
		t.Fatalf("EvacuateIfActiveDowngraded failed: %v", err)
	}
	if !evacuated || toEmail != "pro_backup@example.com" {
		t.Fatalf("expected active FREE account to evacuate to pro_backup@example.com, got evacuated=%v to=%q", evacuated, toEmail)
	}
}
