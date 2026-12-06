package browserscan_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"as-oauth-booster/internal/browserscan"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func writeJSONFile(t *testing.T, path string, data any) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanner_ScanAuxTokensSignalRankingAndProOnlyProbe(t *testing.T) {
	tmp := t.TempDir()
	storeDir := filepath.Join(tmp, "store")
	vStore := vault.NewMultiStore([]string{storeDir})

	// Seed 1 already-connected account
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "connected@gmail.com",
		AccessToken:  "ya29.conn",
		RefreshToken: "1//rt_conn",
		ExpiresIn:    3600,
		Expiry:       time.Now().Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}

	// Mock Google OAuth + Cloud Code server
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		switch r.FormValue("grant_type") {
		case "refresh_token":
			rt := r.FormValue("refresh_token")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "ya29.for_" + strings.TrimPrefix(rt, "1//"),
				"expires_in":   3600,
				"token_type":   "Bearer",
			})
		case "authorization_code":
			code := r.FormValue("code")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  "ya29.code_" + code,
				"refresh_token": "1//rt_code_" + code,
				"expires_in":    3600,
				"token_type":    "Bearer",
			})
		}
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		switch auth {
		case "Bearer ya29.code_pro_cand":
			_ = json.NewEncoder(w).Encode(map[string]any{"email": "high.cand@gmail.com", "name": "Pro Cand"})
		case "Bearer ya29.code_free_cand":
			_ = json.NewEncoder(w).Encode(map[string]any{"email": "med.cand@gmail.com", "name": "Free Cand"})
		default:
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		}
	})
	mux.HandleFunc("/v1internal:loadCodeAssist", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		switch auth {
		case "Bearer ya29.for_aux_pro", "Bearer ya29.code_pro_cand":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "proj-pro",
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "proj-free",
				"currentTier":             map[string]any{"id": "free-tier", "name": "Free"},
			})
		}
	})
	mux.HandleFunc("/v1internal:retrieveUserQuotaSummary", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"groups": []map[string]any{
				{
					"displayName": "Gemini Models",
					"buckets": []map[string]any{
						{"bucketId": "gemini_weekly", "window": "WEEKLY", "remainingFraction": 0.90},
						{"bucketId": "gemini_5h", "window": "FIVE_HOUR", "remainingFraction": 1.0},
					},
				},
			},
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	flowMgr := oauthflow.NewManager(oauthflow.Config{
		ClientID:     "mock-cid.apps.googleusercontent.com",
		ClientSecret: "GOCSPX-mock_secret_28_chars_12345678",
		AuthURL:      srv.URL + "/auth",
		TokenURL:     srv.URL + "/token",
		UserInfoURL:  srv.URL + "/userinfo",
	})
	quotaStore := switcher.NewQuotaStore(filepath.Join(tmp, "qlogs"), srv.URL)

	// Setup mock Chrome User Data with 5 profiles
	chromeUD := filepath.Join(tmp, "ChromeUserData")
	writeJSONFile(t, filepath.Join(chromeUD, "Local State"), map[string]any{
		"profile": map[string]any{
			"info_cache": map[string]any{
				"Default":    map[string]any{"name": "Connected", "user_name": "connected@gmail.com"},
				"Profile 8":  map[string]any{"name": "AuxFree", "user_name": "auxfree@gmail.com"},
				"Profile 9":  map[string]any{"name": "AuxPro", "user_name": "auxpro@gmail.com"},
				"Profile 52": map[string]any{"name": "WsAdmin", "user_name": "admin@workspace-corp.co"},
				"Profile 53": map[string]any{"name": "WsStaff", "user_name": "staff@workspace-corp.co"},
				"Profile 60": map[string]any{"name": "MedCand", "user_name": "med.cand@gmail.com"},
				"Profile 61": map[string]any{"name": "HighCand", "user_name": "high.cand@gmail.com"},
				"Profile 97": map[string]any{"name": "LowCand", "user_name": "low@gmail.com"},
			},
		},
	})
	// high.cand@gmail.com also appears as secondary account in Default -> scanner MUST still pick Profile 61 (its primary profile)!
	writeJSONFile(t, filepath.Join(chromeUD, "Default", "Preferences"), map[string]any{
		"account_info": []map[string]any{
			{"email": "connected@gmail.com"},
			{"email": "high.cand@gmail.com"},
		},
	})
	for _, pd := range []string{"Profile 8", "Profile 9", "Profile 60", "Profile 61", "Profile 97"} {
		writeJSONFile(t, filepath.Join(chromeUD, pd, "Preferences"), map[string]any{})
	}
	_ = os.WriteFile(filepath.Join(chromeUD, "Profile 61", "History"),
		[]byte("SQLite format 3 ... https://one.google.com/welcome?g1_landing_page=75&utm_source=gemini ..."), 0o644)
	_ = os.WriteFile(filepath.Join(chromeUD, "Profile 60", "History"),
		[]byte("SQLite format 3 ... https://one.google.com/manage-membership ... Manage your Google One membership ..."), 0o644)

	// Setup AuxTokenDir with 1 PRO token and 1 FREE token
	auxDir := filepath.Join(tmp, "aux_tokens")
	writeJSONFile(t, filepath.Join(auxDir, "a1.json"), map[string]any{
		"email": "auxpro@gmail.com",
		"token": map[string]any{"refresh_token": "1//aux_pro"},
	})
	writeJSONFile(t, filepath.Join(auxDir, "a2.json"), map[string]any{
		"email": "auxfree@gmail.com",
		"token": map[string]any{"refresh_token": "1//aux_free"},
	})

	type openedCall struct {
		profileDir string
		authURL    string
	}
	var openedMu sync.Mutex
	var opened []openedCall

	sc := browserscan.NewScanner(browserscan.ScannerConfig{
		Store:      vStore,
		Flow:       flowMgr,
		Quotas:     quotaStore,
		CachePath:  filepath.Join(tmp, "verdicts.json"),
		AuxDirs:    []string{auxDir},
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: chromeUD, IsDefaultUserData: true},
		},
		Refresher: func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			return flowMgr.RefreshAccessToken(ctx, rt, "")
		},
		OpenProfileURL: func(spec browserscan.BrowserSpec, profileDir string, targetURL string) error {
			openedMu.Lock()
			opened = append(opened, openedCall{profileDir: profileDir, authURL: targetURL})
			openedMu.Unlock()
			return nil
		},
	})

	snap, err := sc.Scan(context.Background())
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	// 1. auxpro@gmail.com should have been auto-imported into MultiStore with 0 clicks!
	creds, _ := vStore.ListAccountCredentials()
	credMap := map[string]vault.StoredCredential{}
	for _, c := range creds {
		credMap[c.Email] = c
	}
	if _, ok := credMap["auxpro@gmail.com"]; !ok {
		t.Fatalf("expected auxpro@gmail.com to be auto-imported into MultiStore, got %+v", credMap)
	}
	if _, ok := credMap["auxfree@gmail.com"]; ok {
		t.Fatal("expected auxfree@gmail.com NOT to be imported into MultiStore")
	}

	// 2. Check candidate ordering & primary profile selection
	candByEmail := map[string]browserscan.ProfileCandidate{}
	for _, c := range snap.Candidates {
		candByEmail[c.Email] = c
	}
	highCand, ok := candByEmail["high.cand@gmail.com"]
	if !ok || highCand.ProfileDir != "Profile 61" || highCand.SignalLevel != "high" {
		t.Fatalf("expected high.cand@gmail.com on Profile 61 with high signal, got %+v", highCand)
	}
	medCand, ok := candByEmail["med.cand@gmail.com"]
	if !ok || medCand.ProfileDir != "Profile 60" || medCand.SignalLevel != "medium" {
		t.Fatalf("expected med.cand@gmail.com on Profile 60 with medium signal, got %+v", medCand)
	}
	freeAux, ok := candByEmail["auxfree@gmail.com"]
	if !ok || freeAux.Verdict != "skipped_free" {
		t.Fatalf("expected auxfree@gmail.com verdict skipped_free, got %+v", freeAux)
	}
	if _, wsFound := candByEmail["admin@workspace-corp.co"]; wsFound {
		t.Fatal("expected Workspace domain admin@workspace-corp.co to be skipped by Gmail-only scanner")
	}
	if _, wsFound2 := candByEmail["staff@workspace-corp.co"]; wsFound2 {
		t.Fatal("expected Workspace domain staff@workspace-corp.co to be skipped by Gmail-only scanner")
	}

	// 3. Probe high + medium candidates concurrently ("high.cand@gmail.com" -> PRO, "med.cand@gmail.com" -> FREE)
	launched, err := sc.ProbeEmails([]string{"high.cand@gmail.com", "med.cand@gmail.com"}, "")
	if err != nil || len(launched) != 2 {
		t.Fatalf("ProbeEmails failed: launched=%d err=%v", len(launched), err)
	}

	openedMu.Lock()
	calls := append([]openedCall(nil), opened...)
	openedMu.Unlock()
	if len(calls) != 2 {
		t.Fatalf("expected 2 browser profile launches, got %d", len(calls))
	}

	// Simulate user clicking Continue in both Chrome profile windows
	for _, call := range calls {
		u, _ := url.Parse(call.authURL)
		redir := u.Query().Get("redirect_uri")
		state := u.Query().Get("state")
		code := "free_cand"
		if call.profileDir == "Profile 61" {
			code = "pro_cand"
		}
		resp, gErr := http.Get(redir + "?code=" + code + "&state=" + url.QueryEscape(state))
		if gErr != nil {
			t.Fatalf("callback GET failed for %s: %v", call.profileDir, gErr)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on callback for %s, got %d", call.profileDir, resp.StatusCode)
		}
	}

	// Verify PRO account was saved to MultiStore while FREE account was skipped!
	credsAfter, _ := vStore.ListAccountCredentials()
	afterMap := map[string]bool{}
	for _, c := range credsAfter {
		afterMap[c.Email] = true
	}
	if !afterMap["high.cand@gmail.com"] {
		t.Fatal("expected PRO candidate high.cand@gmail.com to be saved in MultiStore")
	}
	if afterMap["med.cand@gmail.com"] {
		t.Fatal("expected FREE candidate med.cand@gmail.com NOT to be saved in MultiStore")
	}

	stAfter := sc.Status()
	afterCands := map[string]browserscan.ProfileCandidate{}
	for _, c := range stAfter.Candidates {
		afterCands[c.Email] = c
	}
	if afterCands["high.cand@gmail.com"].Verdict != "added_pro" {
		t.Fatalf("expected added_pro verdict, got %+v", afterCands["high.cand@gmail.com"])
	}
	if afterCands["med.cand@gmail.com"].Verdict != "skipped_free" {
		t.Fatalf("expected skipped_free verdict, got %+v", afterCands["med.cand@gmail.com"])
	}
}

func TestOpenURLForEmail_MatchesConnectedAccountProfile(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "verify.conn@example.com",
		AccessToken:  "ya29.conn",
		RefreshToken: "1//rt_conn",
		ExpiresIn:    3600,
		Expiry:       time.Now().Add(time.Hour),
		Tier:         "PRO",
	})

	chromeUD := filepath.Join(tmp, "ChromeUserData")
	writeJSONFile(t, filepath.Join(chromeUD, "Local State"), map[string]any{
		"profile": map[string]any{
			"info_cache": map[string]any{
				"Profile 36": map[string]any{
					"name":      "Verify Profile",
					"user_name": "verify.conn@example.com",
				},
			},
		},
	})
	_ = os.MkdirAll(filepath.Join(chromeUD, "Profile 36"), 0o755)

	var gotBrowser, gotProfile, gotURL string
	sc := browserscan.NewScanner(browserscan.ScannerConfig{
		Store:            vStore,
		IncludeWorkspace: true,
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: chromeUD, IsDefaultUserData: true},
		},
		OpenProfileURL: func(spec browserscan.BrowserSpec, profileDir string, targetURL string) error {
			gotBrowser = spec.Name
			gotProfile = profileDir
			gotURL = targetURL
			return nil
		},
	})

	// Even WITHOUT calling sc.Scan() beforehand, OpenURLForEmail should discover Profile 36 for the connected account!
	verifyLink := "https://accounts.google.com/v3/signin/continue?plt=fresh"
	bName, pDir, matched, err := sc.OpenURLForEmail(context.Background(), "verify.conn@example.com", verifyLink)
	if err != nil {
		t.Fatalf("OpenURLForEmail failed: %v", err)
	}
	if !matched || bName != "Google Chrome" || pDir != "Profile 36" || gotBrowser != "Google Chrome" || gotProfile != "Profile 36" || gotURL != verifyLink {
		t.Fatalf("unexpected profile launch: matched=%v bName=%q pDir=%q got=(%q, %q, %q)", matched, bName, pDir, gotBrowser, gotProfile, gotURL)
	}
}

func TestScanner_AutoDetectsFamilyRoleWithoutClobberingVerifiedRole(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})

	for _, em := range []string{"fam.owner@gmail.com", "fam.member@gmail.com", "locked.role@gmail.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29." + em,
			RefreshToken: "1//rt_" + em,
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         "PRO",
		})
	}
	// Pre-lock locked.role@gmail.com as "individual" so scanner must NOT overwrite it
	_, _ = vStore.SetAccountFamilyInfo("locked.role@gmail.com", "individual", "", "Đã xác thực cá nhân", true)

	chromeUD := filepath.Join(tmp, "ChromeUD")
	writeJSONFile(t, filepath.Join(chromeUD, "Local State"), map[string]any{
		"profile": map[string]any{
			"info_cache": map[string]any{
				"Profile 1": map[string]any{"name": "P1", "user_name": "fam.owner@gmail.com"},
				"Profile 2": map[string]any{"name": "P2", "user_name": "fam.member@gmail.com"},
				"Profile 3": map[string]any{"name": "P3", "user_name": "locked.role@gmail.com"},
			},
		},
	})
	for pdir, histContent := range map[string]string{
		"Profile 1": "https://myaccount.google.com/family/createconfirmation https://myaccount.google.com/family/invitemembers",
		"Profile 2": "https://myaccount.google.com/family/join/token123 https://myaccount.google.com/family/join/success/",
		"Profile 3": "https://myaccount.google.com/family/createconfirmation",
	} {
		_ = os.MkdirAll(filepath.Join(chromeUD, pdir), 0o755)
		_ = os.WriteFile(filepath.Join(chromeUD, pdir, "History"), []byte(histContent), 0o644)
	}

	sc := browserscan.NewScanner(browserscan.ScannerConfig{
		Store:      vStore,
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: chromeUD, IsDefaultUserData: true},
		},
	})
	if _, err := sc.Scan(context.Background()); err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	cOwner, _ := vStore.GetAccountCredential("fam.owner@gmail.com")
	cMember, _ := vStore.GetAccountCredential("fam.member@gmail.com")
	cLocked, _ := vStore.GetAccountCredential("locked.role@gmail.com")

	if cOwner.FamilyRole != "owner" {
		t.Fatalf("expected fam.owner@gmail.com FamilyRole=owner, got %q", cOwner.FamilyRole)
	}
	if cMember.FamilyRole != "member" {
		t.Fatalf("expected fam.member@gmail.com FamilyRole=member, got %q", cMember.FamilyRole)
	}
	if cLocked.FamilyRole != "individual" {
		t.Fatalf("expected locked.role@gmail.com FamilyRole=individual preserved, got %q", cLocked.FamilyRole)
	}
}
