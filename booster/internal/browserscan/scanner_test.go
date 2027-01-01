package browserscan_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"as-oauth-booster/internal/browserscan"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

const deElevBrowserProbeSentinel = "agy-browserscan-deelev-probe-sentinel"

func init() {
	for _, a := range os.Args[1:] {
		if strings.Contains(a, deElevBrowserProbeSentinel) {
			var elev uint32
			k32 := syscall.NewLazyDLL("kernel32.dll")
			adv := syscall.NewLazyDLL("advapi32.dll")
			if hProc, _, _ := k32.NewProc("GetCurrentProcess").Call(); hProc != 0 {
				var hTok uintptr
				if ok, _, _ := adv.NewProc("OpenProcessToken").Call(hProc, 0x0008, uintptr(unsafe.Pointer(&hTok))); ok != 0 && hTok != 0 {
					var needed uint32
					_, _, _ = adv.NewProc("GetTokenInformation").Call(hTok, 20, uintptr(unsafe.Pointer(&elev)), 4, uintptr(unsafe.Pointer(&needed)))
					_, _, _ = k32.NewProc("CloseHandle").Call(hTok)
				}
			}
			for _, arg := range os.Args[1:] {
				if strings.HasPrefix(arg, "--user-data-dir=") {
					ud := strings.TrimPrefix(arg, "--user-data-dir=")
					out := filepath.Join(ud, "launched_report.json")
					raw, _ := json.Marshal(map[string]any{
						"rid":      switcher.CurrentProcessIntegrityRID(),
						"elevated": elev != 0,
						"args":     os.Args[1:],
					})
					_ = os.WriteFile(out+".tmp", raw, 0o644)
					_ = os.Rename(out+".tmp", out)
					break
				}
			}
			os.Exit(0)
		}
	}
}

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

func TestScanner_DoesNotInferStaleFamilyRoleFromBrowserHistory(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})

	for _, em := range []string{"left.fam@gmail.com", "locked.role@gmail.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29." + em,
			RefreshToken: "1//rt_" + em,
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         "PRO",
		})
	}
	_, _ = vStore.SetAccountFamilyInfo("locked.role@gmail.com", "owner", "", "Verified Owner", true)

	chromeUD := filepath.Join(tmp, "ChromeUD")
	writeJSONFile(t, filepath.Join(chromeUD, "Local State"), map[string]any{
		"profile": map[string]any{
			"info_cache": map[string]any{
				"Default":   map[string]any{"name": "Def", "user_name": "left.fam@gmail.com"},
				"Profile 2": map[string]any{"name": "P2", "user_name": "locked.role@gmail.com"},
			},
		},
	})
	for pdir, histContent := range map[string]string{
		"Default":   "https://myaccount.google.com/u/1/family/join/success/",
		"Profile 2": "https://myaccount.google.com/family/join/success/",
	} {
		_ = os.MkdirAll(filepath.Join(chromeUD, pdir), 0o755)
		_ = os.WriteFile(filepath.Join(chromeUD, pdir, "History"), []byte(histContent), 0o644)
	}

	sc := browserscan.NewScanner(browserscan.ScannerConfig{
		Store: vStore,
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: chromeUD, IsDefaultUserData: true},
		},
	})
	if _, err := sc.Scan(context.Background()); err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	cLeft, _ := vStore.GetAccountCredential("left.fam@gmail.com")
	cLocked, _ := vStore.GetAccountCredential("locked.role@gmail.com")

	if cLeft.FamilyRole != "" {
		t.Fatalf("expected stale History URL not to auto-tag left.fam@gmail.com, got %q", cLeft.FamilyRole)
	}
	if cLocked.FamilyRole != "owner" {
		t.Fatalf("expected locked.role@gmail.com FamilyRole=owner preserved, got %q", cLocked.FamilyRole)
	}
}

func TestScanner_DefaultOpenProfileURL_SpawnsBrowserAtMediumIntegrityEvenFromHighILDaemon(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows-only Medium-IL browser launch verification")
	}
	selfRID := switcher.CurrentProcessIntegrityRID()
	if selfRID < switcher.IntegrityRIDMedium {
		t.Skipf("unexpected low integrity token 0x%X", selfRID)
	}
	selfExe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}

	tmp := t.TempDir()
	customUD := filepath.Join(tmp, "CustomChromeUD")
	reportPath := filepath.Join(customUD, "launched_report.json")
	writeJSONFile(t, filepath.Join(customUD, "Local State"), map[string]any{
		"profile": map[string]any{
			"info_cache": map[string]any{
				"Profile 7": map[string]any{"name": "P7", "user_name": "reauth.target@gmail.com"},
			},
		},
	})
	writeJSONFile(t, filepath.Join(customUD, "Profile 7", "Preferences"), map[string]any{})

	// Omit OpenProfileURL so Scanner uses production defaultOpenProfileURL!
	sc := browserscan.NewScanner(browserscan.ScannerConfig{
		CustomBrowsers: []browserscan.BrowserSpec{
			{
				Name:              "Google Chrome",
				ExePath:           selfExe,
				UserDataDir:       customUD,
				IsDefaultUserData: false,
			},
		},
	})

	verifyURL := "https://accounts.google.com/signin/v2/challenge?hl=vi&probe=" + deElevBrowserProbeSentinel
	bName, pDir, matched, err := sc.OpenURLForEmail(context.Background(), "reauth.target@gmail.com", verifyURL)
	if err != nil || !matched || bName != "Google Chrome" || pDir != "Profile 7" {
		t.Fatalf("OpenURLForEmail failed: matched=%v bName=%q pDir=%q err=%v", matched, bName, pDir, err)
	}

	var rep struct {
		RID      uint32   `json:"rid"`
		Elevated bool     `json:"elevated"`
		Args     []string `json:"args"`
	}
	deadline := time.Now().Add(25 * time.Second)
	loaded := false
	for time.Now().Before(deadline) {
		if raw, rErr := os.ReadFile(reportPath); rErr == nil && len(raw) > 0 {
			if json.Unmarshal(raw, &rep) == nil {
				loaded = true
				break
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !loaded {
		t.Fatalf("timed out waiting for Medium-IL browser probe report at %s", reportPath)
	}
	if rep.RID != switcher.IntegrityRIDMedium {
		t.Fatalf("CRITICAL: defaultOpenProfileURL spawned browser at RID=0x%X (elevated=%v) from parent RID=0x%X; want Medium IL 0x%X!", rep.RID, rep.Elevated, selfRID, switcher.IntegrityRIDMedium)
	}
	if rep.Elevated {
		t.Fatalf("CRITICAL: defaultOpenProfileURL spawned browser with TokenIsElevated=true!")
	}
	wantArgs := strings.Join([]string{"--profile-directory=Profile 7", "--user-data-dir=" + customUD, verifyURL}, "\n")
	if strings.Join(rep.Args, "\n") != wantArgs {
		t.Fatalf("unexpected browser args:\ngot:  %v\nwant: %v", rep.Args, strings.Split(wantArgs, "\n"))
	}
}

func TestScanner_ConfigStorePerTierAllowAndRecheckSkippedFree(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})

	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		val := r.Form.Get("code") + r.Form.Get("refresh_token")
		switch {
		case strings.Contains(val, "free"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  "ya29.free_tok",
				"refresh_token": "1//rt_free_tok",
				"expires_in":    3600,
			})
		case strings.Contains(val, "pro"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  "ya29.pro_tok",
				"refresh_token": "1//rt_pro_tok",
				"expires_in":    3600,
			})
		}
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		em := "probe.free@gmail.com"
		if strings.Contains(auth, "pro_tok") {
			em = "probe.pro@gmail.com"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"email": em})
	})
	mux.HandleFunc("/v1internal:loadCodeAssist", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if strings.Contains(auth, "pro_tok") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "proj-pro",
				"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"cloudaicompanionProject": "proj-free",
			"paidTier":                nil,
			"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
		})
	})
	mux.HandleFunc("/v1internal:retrieveUserQuotaSummary", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"groups": []map[string]any{
				{
					"displayName": "Gemini Models",
					"buckets": []map[string]any{
						{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 0.88},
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
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))

	chromeUD := filepath.Join(tmp, "ChromeUD")
	writeJSONFile(t, filepath.Join(chromeUD, "Local State"), map[string]any{
		"profile": map[string]any{
			"info_cache": map[string]any{
				"Profile 1": map[string]any{"name": "P1", "user_name": "aux.prevfree@gmail.com"},
				"Profile 2": map[string]any{"name": "P2", "user_name": "probe.free@gmail.com"},
				"Profile 3": map[string]any{"name": "P3", "user_name": "probe.pro@gmail.com"},
			},
		},
	})
	for _, pd := range []string{"Profile 1", "Profile 2", "Profile 3"} {
		writeJSONFile(t, filepath.Join(chromeUD, pd, "Preferences"), map[string]any{})
	}

	auxDir := filepath.Join(tmp, "aux_tokens")
	writeJSONFile(t, filepath.Join(auxDir, "f1.json"), map[string]any{
		"email": "aux.prevfree@gmail.com",
		"token": map[string]any{"refresh_token": "1//aux_free_prev"},
	})
	// Pre-seed stale skipped_free verdict on disk from older Pro-only scanner
	verdictPath := filepath.Join(tmp, "verdicts.json")
	writeJSONFile(t, verdictPath, map[string]any{
		"aux.prevfree@gmail.com": map[string]any{
			"verdict":       "skipped_free",
			"detected_tier": "FREE",
			"note":          "Đã kiểm tra ngầm token cục bộ: Gói FREE",
			"checked_at":    time.Now().Add(-time.Hour).UTC(),
		},
	})

	type openedCall struct {
		profileDir string
		authURL    string
	}
	var openedMu sync.Mutex
	var opened []openedCall

	sc := browserscan.NewScanner(browserscan.ScannerConfig{
		Store:     vStore,
		Flow:      flowMgr,
		Quotas:    quotaStore,
		Config:    cfgStore,
		CachePath: verdictPath,
		AuxDirs:   []string{auxDir},
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: chromeUD, IsDefaultUserData: false},
		},
		Refresher: func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			return flowMgr.RefreshAccessToken(ctx, rt, "")
		},
		OpenProfileURL: func(_ browserscan.BrowserSpec, profileDir string, targetURL string) error {
			openedMu.Lock()
			opened = append(opened, openedCall{profileDir: profileDir, authURL: targetURL})
			openedMu.Unlock()
			return nil
		},
	})

	// 1. Scan with AllowFree=true (default) re-evaluates stale skipped_free aux token and auto-imports aux.prevfree@gmail.com!
	if _, err := sc.Scan(context.Background()); err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if !vStore.HasAuthenticatedAccount("aux.prevfree@gmail.com") {
		t.Fatal("expected aux.prevfree@gmail.com to be auto-imported when AllowFree=true")
	}

	// 2. Disable PRO tier (AllowPro=false, AllowFree=true) and probe BOTH probe.free@gmail.com and probe.pro@gmail.com:
	// FREE must be saved into MultiStore while disabled PRO must be skipped!
	_, _ = cfgStore.Modify(func(cur switcher.Config) switcher.Config {
		cur.AllowPro = false
		cur.AllowFree = true
		return cur
	})
	launched, err := sc.ProbeEmails([]string{"probe.free@gmail.com", "probe.pro@gmail.com"}, "")
	if err != nil || len(launched) != 2 {
		t.Fatalf("ProbeEmails failed: launched=%v err=%v", launched, err)
	}
	openedMu.Lock()
	calls := append([]openedCall(nil), opened...)
	openedMu.Unlock()
	for _, c := range calls {
		u, _ := url.Parse(c.authURL)
		code := "free_code"
		if c.profileDir == "Profile 3" {
			code = "pro_code"
		}
		resp, gErr := http.Get(u.Query().Get("redirect_uri") + "?code=" + code + "&state=" + url.QueryEscape(u.Query().Get("state")))
		if gErr != nil {
			t.Fatalf("callback failed: %v", gErr)
		}
		_ = resp.Body.Close()
	}

	if !vStore.HasAuthenticatedAccount("probe.free@gmail.com") {
		t.Fatal("expected probe.free@gmail.com (FREE) to be saved when AllowFree=true")
	}
	if vStore.HasAuthenticatedAccount("probe.pro@gmail.com") {
		t.Fatal("expected probe.pro@gmail.com (PRO) to be skipped when AllowPro=false")
	}

	// 3. Previously skipped high-signal candidate (probe.pro@gmail.com, verdict=skipped_tier) must NOT appear in CandidateEmailsBySignal while AllowPro=false,
	// and MUST immediately re-appear at #1 in Status() & CandidateEmailsBySignal as soon as AllowPro is toggled back to true!
	writeErr := os.WriteFile(filepath.Join(chromeUD, "Profile 3", "History"),
		[]byte("SQLite format 3 ... https://one.google.com/welcome?g1_landing_page=75&utm_source=gemini ..."), 0o644)
	if writeErr != nil {
		t.Fatal(writeErr)
	}
	_, _ = sc.Scan(context.Background())
	for _, em := range sc.CandidateEmailsBySignal(true) {
		if em == "probe.pro@gmail.com" {
			t.Fatal("expected probe.pro@gmail.com excluded from CandidateEmailsBySignal while AllowPro=false")
		}
	}
	_, _ = cfgStore.Modify(func(cur switcher.Config) switcher.Config {
		cur.AllowPro = true
		return cur
	})
	stReenabled := sc.Status()
	if stReenabled.HighSignalCount < 1 {
		t.Fatalf("expected Status().HighSignalCount >= 1 immediately after re-enabling PRO tier, got %+v", stReenabled)
	}
	foundInSignalList := false
	for _, em := range sc.CandidateEmailsBySignal(true) {
		if em == "probe.pro@gmail.com" {
			foundInSignalList = true
		}
	}
	if !foundInSignalList {
		t.Fatalf("expected re-enabled tier candidate probe.pro@gmail.com in CandidateEmailsBySignal, got %v", sc.CandidateEmailsBySignal(true))
	}
}

func TestScanner_IncludeAllTiersOnboardsFreeAndVerifyRequiredWhenTierDisabled(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})

	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		val := r.Form.Get("code") + r.Form.Get("refresh_token")
		switch {
		case strings.Contains(val, "aux_free_ok"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  "ya29.aux_free_ok",
				"refresh_token": "1//aux_free_ok",
				"expires_in":    3600,
			})
		case strings.Contains(val, "aux_free_verify"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  "ya29.aux_free_verify",
				"refresh_token": "1//aux_free_verify",
				"expires_in":    3600,
			})
		case strings.Contains(val, "probe_low_free"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  "ya29.probe_low_free",
				"refresh_token": "1//rt_probe_low_free",
				"expires_in":    3600,
			})
		default:
			http.Error(w, "bad_grant", http.StatusBadRequest)
		}
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		switch {
		case strings.Contains(auth, "probe_low_free"):
			_ = json.NewEncoder(w).Encode(map[string]any{"email": "probe.lowfree@gmail.com"})
		default:
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		}
	})
	mux.HandleFunc("/v1internal:loadCodeAssist", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"cloudaicompanionProject": "proj-free",
			"paidTier":                nil,
			"currentTier":             map[string]any{"id": "free-tier", "name": "Antigravity"},
		})
	})
	mux.HandleFunc("/v1internal:retrieveUserQuotaSummary", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if strings.Contains(auth, "aux_free_verify") {
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{
					"code":    403,
					"message": "Verify your account to continue.",
					"status":  "PERMISSION_DENIED",
					"details": []map[string]any{
						{
							"reason":   "VALIDATION_REQUIRED",
							"metadata": map[string]any{"validation_url": "https://accounts.google.com/v3/signin/continue?plt=v1"},
						},
					},
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"groups": []map[string]any{
				{
					"displayName": "Gemini Models",
					"buckets": []map[string]any{
						{"bucketId": "gemini-weekly", "window": "weekly", "remainingFraction": 1.0},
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
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	// Simulate user's live rotation filter: ONLY ULTRA enabled, PRO/TRIAL/FREE disabled
	_, _ = cfgStore.Modify(func(cur switcher.Config) switcher.Config {
		cur.AllowUltra = true
		cur.AllowPro = false
		cur.AllowTrial = false
		cur.AllowFree = false
		return cur
	})

	chromeUD := filepath.Join(tmp, "ChromeUD")
	writeJSONFile(t, filepath.Join(chromeUD, "Local State"), map[string]any{
		"profile": map[string]any{
			"info_cache": map[string]any{
				"Profile 1":   map[string]any{"name": "P1", "user_name": "aux.free@gmail.com"},
				"Profile 5":   map[string]any{"name": "P5", "user_name": "aux.freeverify@gmail.com"},
				"Profile 103": map[string]any{"name": "P103", "user_name": "probe.lowfree@gmail.com"},
			},
		},
	})
	for _, pd := range []string{"Profile 1", "Profile 5", "Profile 103"} {
		writeJSONFile(t, filepath.Join(chromeUD, pd, "Preferences"), map[string]any{})
	}

	auxDir := filepath.Join(tmp, "aux_tokens")
	writeJSONFile(t, filepath.Join(auxDir, "f_ok.json"), map[string]any{
		"email": "aux.free@gmail.com",
		"token": map[string]any{"refresh_token": "1//aux_free_ok"},
	})
	writeJSONFile(t, filepath.Join(auxDir, "f_ver.json"), map[string]any{
		"email": "aux.freeverify@gmail.com",
		"token_data": map[string]any{
			"token": map[string]any{"refresh_token": "1//aux_free_verify"},
		},
	})

	// Seed stale skipped verdicts on disk to ensure IncludeAllTiers bypasses stale skip cache
	verdictPath := filepath.Join(tmp, "verdicts.json")
	writeJSONFile(t, verdictPath, map[string]any{
		"aux.free@gmail.com": map[string]any{
			"verdict":       "skipped_free",
			"detected_tier": "FREE",
			"checked_at":    time.Now().Add(-time.Hour).UTC(),
		},
		"aux.freeverify@gmail.com": map[string]any{
			"verdict":       "skipped_forbidden",
			"detected_tier": "403",
			"checked_at":    time.Now().Add(-time.Hour).UTC(),
		},
		"probe.lowfree@gmail.com": map[string]any{
			"verdict":       "skipped_free",
			"detected_tier": "FREE",
			"checked_at":    time.Now().Add(-time.Hour).UTC(),
		},
	})

	type openedCall struct {
		profileDir string
		authURL    string
	}
	var openedMu sync.Mutex
	var opened []openedCall

	sc := browserscan.NewScanner(browserscan.ScannerConfig{
		Store:     vStore,
		Flow:      flowMgr,
		Quotas:    quotaStore,
		Config:    cfgStore,
		CachePath: verdictPath,
		AuxDirs:   []string{auxDir},
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: chromeUD, IsDefaultUserData: false},
		},
		Refresher: func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			return flowMgr.RefreshAccessToken(ctx, rt, "")
		},
		OpenProfileURL: func(_ browserscan.BrowserSpec, profileDir string, targetURL string) error {
			openedMu.Lock()
			opened = append(opened, openedCall{profileDir: profileDir, authURL: targetURL})
			openedMu.Unlock()
			return nil
		},
	})

	// 1. ScanWithOptions(IncludeAllTiers: true) auto-imports BOTH FREE (HTTP 200) and FREE+VerifyRequired aux tokens even with AllowFree=false!
	snap, err := sc.ScanWithOptions(context.Background(), browserscan.ScanOptions{IncludeAllTiers: true})
	if err != nil {
		t.Fatalf("ScanWithOptions failed: %v", err)
	}
	if snap.AutoImportedCount != 2 {
		t.Fatalf("expected AutoImportedCount=2, got %+v", snap)
	}
	if !vStore.HasAuthenticatedAccount("aux.free@gmail.com") {
		t.Fatal("expected aux.free@gmail.com to be auto-imported when IncludeAllTiers=true")
	}
	if !vStore.HasAuthenticatedAccount("aux.freeverify@gmail.com") {
		t.Fatal("expected aux.freeverify@gmail.com (VerifyRequired) to be auto-imported when IncludeAllTiers=true")
	}
	qVer, okVer := quotaStore.Get("aux.freeverify@gmail.com")
	if !okVer || qVer.Tier != "FREE" || qVer.Status != "VerifyRequired" {
		t.Fatalf("expected QuotaStore entry for aux.freeverify@gmail.com with Tier=FREE Status=VerifyRequired, got ok=%v q=%+v", okVer, qVer)
	}

	// 2. AllUnconnectedCandidateEmails returns remaining low-signal / previously-skipped candidate probe.lowfree@gmail.com
	rem := sc.AllUnconnectedCandidateEmails()
	if len(rem) != 1 || rem[0] != "probe.lowfree@gmail.com" {
		t.Fatalf("expected AllUnconnectedCandidateEmails=[probe.lowfree@gmail.com], got %v", rem)
	}

	// 3. ProbeEmailsWithOptions(..., IncludeAllTiers: true) saves FREE account into MultiStore without altering AllowFree=false!
	launched, pErr := sc.ProbeEmailsWithOptions(rem, "", browserscan.ProbeOptions{IncludeAllTiers: true})
	if pErr != nil || len(launched) != 1 {
		t.Fatalf("ProbeEmailsWithOptions failed: launched=%v err=%v", launched, pErr)
	}
	openedMu.Lock()
	calls := append([]openedCall(nil), opened...)
	openedMu.Unlock()
	if len(calls) != 1 || calls[0].profileDir != "Profile 103" {
		t.Fatalf("expected Profile 103 opened, got %+v", calls)
	}
	u, _ := url.Parse(calls[0].authURL)
	resp, gErr := http.Get(u.Query().Get("redirect_uri") + "?code=probe_low_free&state=" + url.QueryEscape(u.Query().Get("state")))
	if gErr != nil {
		t.Fatalf("callback failed: %v", gErr)
	}
	_ = resp.Body.Close()

	if !vStore.HasAuthenticatedAccount("probe.lowfree@gmail.com") {
		t.Fatal("expected probe.lowfree@gmail.com (FREE) to be saved by ProbeEmailsWithOptions(IncludeAllTiers: true)")
	}
	if cfgStore.Get().AllowFree {
		t.Fatal("expected AllowFree rotation config to remain false after onboarding all tiers")
	}
}

func TestScanner_IncludeAllTiersOnboards403BannedAccountAsOffForManagementTab(t *testing.T) {
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})

	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "ya29.banned_403_tok",
			"refresh_token": "1//rt_banned_403_tok",
			"expires_in":    3600,
			"token_type":    "Bearer",
		})
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"email": "banned.403.scan@gmail.com"})
	})
	mux.HandleFunc("/v1internal:loadCodeAssist", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"cloudaicompanionProject": "aicode-consumers",
			"paidTier":                map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
			"currentTier":             map[string]any{"id": "g1-pro-tier", "name": "Google AI Pro"},
		})
	})
	mux.HandleFunc("/v1internal:retrieveUserQuotaSummary", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"code":403,"status":"PERMISSION_DENIED","message":"This service has been disabled in this account for violation of Terms of Service.","details":[{"reason":"TOS_VIOLATION","metadata":{"appeal_url":"https://antigravity.google.com/appeal"}}]}}`))
	})
	mux.HandleFunc("/v1internal:onboardUser", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"code":403,"status":"PERMISSION_DENIED","message":"This service has been disabled in this account for violation of Terms of Service.","details":[{"reason":"TOS_VIOLATION","metadata":{"appeal_url":"https://antigravity.google.com/appeal"}}]}}`))
	})
	mux.HandleFunc("/v1internal:fetchAvailableModels", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"models": map[string]any{"gemini-4-carbon-high": map[string]any{"disabled": false}},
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
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))

	chromeUD := filepath.Join(tmp, "ChromeUD")
	writeJSONFile(t, filepath.Join(chromeUD, "Local State"), map[string]any{
		"profile": map[string]any{
			"info_cache": map[string]any{
				"Profile 9": map[string]any{"name": "P9", "user_name": "banned.403.scan@gmail.com"},
			},
		},
	})
	writeJSONFile(t, filepath.Join(chromeUD, "Profile 9", "Preferences"), map[string]any{})

	var authURL string
	sc := browserscan.NewScanner(browserscan.ScannerConfig{
		Store:     vStore,
		Flow:      flowMgr,
		Quotas:    quotaStore,
		Config:    cfgStore,
		CachePath: filepath.Join(tmp, "verdicts.json"),
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: chromeUD},
		},
		Refresher: func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			return flowMgr.RefreshAccessToken(ctx, rt, "")
		},
		OpenProfileURL: func(_ browserscan.BrowserSpec, _ string, targetURL string) error {
			authURL = targetURL
			return nil
		},
	})

	_, _ = sc.Scan(context.Background())
	launched, err := sc.ProbeEmailsWithOptions([]string{"banned.403.scan@gmail.com"}, "", browserscan.ProbeOptions{IncludeAllTiers: true})
	if err != nil || len(launched) != 1 || authURL == "" {
		t.Fatalf("ProbeEmailsWithOptions failed: launched=%v err=%v url=%q", launched, err, authURL)
	}
	u, _ := url.Parse(authURL)
	resp, gErr := http.Get(u.Query().Get("redirect_uri") + "?code=ban403&state=" + url.QueryEscape(u.Query().Get("state")))
	if gErr != nil {
		t.Fatalf("callback failed: %v", gErr)
	}
	_ = resp.Body.Close()

	cred, cErr := vStore.GetAccountCredential("banned.403.scan@gmail.com")
	if cErr != nil || cred.Status != "off" {
		t.Fatalf("expected 403 account onboarded into MultiStore with status='off', got cred=%+v err=%v", cred, cErr)
	}
	q, ok := quotaStore.Get("banned.403.scan@gmail.com")
	if !ok || !q.IsForbidden || !q.TosBlocked {
		t.Fatalf("expected QuotaStore hydrated with IsForbidden=true TosBlocked=true, got ok=%v q=%+v", ok, q)
	}
}

