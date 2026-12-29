package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"as-oauth-booster/internal/ccpaproxy"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/server"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/systray"
	"as-oauth-booster/internal/vault"
)

const deElevAppWinProbeSentinel = "agy-main-deelev-appwin-sentinel"

func init() {
	for _, a := range os.Args[1:] {
		if strings.Contains(a, deElevAppWinProbeSentinel) {
			var elev uint32
			if runtime.GOOS == "windows" {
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
			}
			for _, arg := range os.Args[1:] {
				if strings.HasPrefix(arg, "--user-data-dir=") {
					ud := strings.TrimPrefix(arg, "--user-data-dir=")
					_ = os.MkdirAll(ud, 0o755)
					out := filepath.Join(ud, "edge_report.json")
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

type fakeFileInfo struct {
	name string
	dir  bool
}

func (f fakeFileInfo) Name() string       { return f.name }
func (f fakeFileInfo) Size() int64        { return 1024 }
func (f fakeFileInfo) Mode() os.FileMode  { return 0o755 }
func (f fakeFileInfo) ModTime() time.Time { return time.Now() }
func (f fakeFileInfo) IsDir() bool        { return f.dir }
func (f fakeFileInfo) Sys() any           { return nil }

func TestResolveDesktopAppWindowCommand_EdgePriorityAndChromeFallbackIsolation(t *testing.T) {
	const uiURL = "http://127.0.0.1:18990"
	envMap := map[string]string{
		"ProgramFiles(x86)": `C:\Prog86`,
		"ProgramFiles":      `C:\Prog`,
		"LOCALAPPDATA":      `C:\Users\Tester\AppData\Local`,
	}
	getenv := func(k string) string { return envMap[k] }

	edgeExe := filepath.Join(`C:\Prog86`, "Microsoft", "Edge", "Application", "msedge.exe")
	chromeExe := filepath.Join(`C:\Prog`, "Google", "Chrome", "Application", "chrome.exe")
	defaultChromeUD := filepath.Join(envMap["LOCALAPPDATA"], "Google", "Chrome", "User Data")
	defaultEdgeUD := filepath.Join(envMap["LOCALAPPDATA"], "Microsoft", "Edge", "User Data")

	// 1. Both Edge and Chrome present -> prefers Edge with dedicated isolated Edge profile
	filesBoth := map[string]bool{edgeExe: true, chromeExe: true}
	statBoth := func(p string) (os.FileInfo, error) {
		if filesBoth[p] {
			return fakeFileInfo{name: filepath.Base(p)}, nil
		}
		return nil, os.ErrNotExist
	}
	exe1, args1, prof1, ok1 := resolveDesktopAppWindowCommand(uiURL, getenv, statBoth, `C:\TempFallback`)
	if !ok1 || exe1 != edgeExe {
		t.Fatalf("expected Edge preferred when both installed, got ok=%v exe=%q", ok1, exe1)
	}
	wantEdgeProf := filepath.Join(envMap["LOCALAPPDATA"], "AGY-OAuth-Booster", "control-center-edge-profile")
	if prof1 != wantEdgeProf || strings.EqualFold(prof1, defaultEdgeUD) || strings.EqualFold(prof1, defaultChromeUD) {
		t.Fatalf("expected isolated Edge app profile %q, got %q", wantEdgeProf, prof1)
	}
	joined1 := strings.Join(args1, " ")
	for _, flag := range []string{"--app=" + uiURL, "--no-first-run", "--no-default-browser-check", "--user-data-dir=" + wantEdgeProf} {
		if !strings.Contains(joined1, flag) {
			t.Fatalf("expected Edge launch args %q to contain %q", joined1, flag)
		}
	}

	// 2. Edge absent, Chrome present -> falls back to Chrome with dedicated isolated Chrome profile (never default User Data!)
	filesChromeOnly := map[string]bool{chromeExe: true}
	statChromeOnly := func(p string) (os.FileInfo, error) {
		if filesChromeOnly[p] {
			return fakeFileInfo{name: filepath.Base(p)}, nil
		}
		return nil, os.ErrNotExist
	}
	exe2, args2, prof2, ok2 := resolveDesktopAppWindowCommand(uiURL, getenv, statChromeOnly, `C:\TempFallback`)
	if !ok2 || exe2 != chromeExe {
		t.Fatalf("expected Chrome fallback when Edge missing, got ok=%v exe=%q", ok2, exe2)
	}
	wantChromeProf := filepath.Join(envMap["LOCALAPPDATA"], "AGY-OAuth-Booster", "control-center-chrome-profile")
	if prof2 != wantChromeProf || prof2 == prof1 || strings.EqualFold(prof2, defaultChromeUD) {
		t.Fatalf("expected isolated Chrome app profile %q distinct from default User Data and Edge profile, got %q", wantChromeProf, prof2)
	}
	joined2 := strings.Join(args2, " ")
	for _, flag := range []string{"--app=" + uiURL, "--no-first-run", "--no-default-browser-check", "--user-data-dir=" + wantChromeProf} {
		if !strings.Contains(joined2, flag) {
			t.Fatalf("expected Chrome fallback args %q to contain %q", joined2, flag)
		}
	}

	// 3. Empty LOCALAPPDATA -> falls back cleanly to tempDir (never relative path or default User Data)
	getenvNoLocal := func(k string) string {
		if k == "LOCALAPPDATA" {
			return ""
		}
		return envMap[k]
	}
	_, _, prof3, ok3 := resolveDesktopAppWindowCommand(uiURL, getenvNoLocal, statChromeOnly, `C:\TempFallback`)
	wantTempProf := filepath.Join(`C:\TempFallback`, "agy-control-center-chrome-profile")
	if !ok3 || prof3 != wantTempProf {
		t.Fatalf("expected tempDir profile %q when LOCALAPPDATA empty, got ok=%v prof=%q", wantTempProf, ok3, prof3)
	}

	// 4. Neither Edge nor Chrome present -> ok=false so caller falls back to openBrowserURL
	statNone := func(string) (os.FileInfo, error) { return nil, os.ErrNotExist }
	if _, _, _, ok4 := resolveDesktopAppWindowCommand(uiURL, getenv, statNone, `C:\TempFallback`); ok4 {
		t.Fatal("expected ok=false when neither Edge nor Chrome exists")
	}
}

func TestChromeFallbackIsolatedProfile_MatchesControlCenterWindowTitleWithoutPort9222(t *testing.T) {
	// Exercise the real chrome.exe binary (when installed) in --headless=new mode with a fresh isolated
	// temporary --user-data-dir and --remote-debugging-port=0, proving the Edge-less Chrome fallback renders
	// a document title matched by systray.IsControlCenterAppWindow without touching default User Data or port 9222.
	var chromeBin string
	for _, envName := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
		if base := strings.TrimSpace(os.Getenv(envName)); base != "" {
			cand := filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe")
			if st, err := os.Stat(cand); err == nil && !st.IsDir() {
				chromeBin = cand
				break
			}
		}
	}
	if chromeBin == "" {
		t.Skip("chrome.exe not installed on host; skipping live isolated Chrome fallback title verification")
	}

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	userDataDir, err := os.MkdirTemp("", "agy-chrome-fallback-test-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, chromeBin,
		"--headless=new",
		"--disable-gpu",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-extensions",
		"--disable-background-networking",
		"--disable-sync",
		"--remote-debugging-port=0",
		"--user-data-dir="+userDataDir,
		ts.URL+"/",
	)
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(userDataDir)
		t.Fatalf("start isolated headless chrome: %v", err)
	}
	defer func() {
		if cmd.Process != nil {
			_ = exec.Command("taskkill", "/F", "/T", "/PID", fmt.Sprintf("%d", cmd.Process.Pid)).Run()
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
		for i := 0; i < 15; i++ {
			if os.RemoveAll(userDataDir) == nil {
				break
			}
			time.Sleep(80 * time.Millisecond)
		}
	}()

	dtPath := filepath.Join(userDataDir, "DevToolsActivePort")
	var cdpPort int
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if raw, rErr := os.ReadFile(dtPath); rErr == nil {
			lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
			if len(lines) >= 1 {
				if p, pErr := strconv.Atoi(strings.TrimSpace(lines[0])); pErr == nil && p > 0 {
					cdpPort = p
					break
				}
			}
		}
		time.Sleep(80 * time.Millisecond)
	}
	if cdpPort == 0 || cdpPort == 9222 {
		t.Fatalf("expected isolated non-9222 DevToolsActivePort in %s, got %d", dtPath, cdpPort)
	}

	var pageTitle string
	for time.Now().Before(deadline) {
		resp, gErr := http.Get(fmt.Sprintf("http://127.0.0.1:%d/json/list", cdpPort))
		if gErr == nil {
			var targets []struct {
				Type  string `json:"type"`
				URL   string `json:"url"`
				Title string `json:"title"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&targets)
			_ = resp.Body.Close()
			for _, tg := range targets {
				if tg.Type == "page" && strings.HasPrefix(tg.URL, ts.URL) && strings.TrimSpace(tg.Title) != "" && !strings.HasPrefix(tg.Title, "127.0.0.1") {
					pageTitle = tg.Title
					break
				}
			}
			if pageTitle != "" {
				break
			}
		}
		time.Sleep(80 * time.Millisecond)
	}
	if !systray.IsControlCenterAppWindow(pageTitle, "Chrome_WidgetWin_1") {
		t.Fatalf("expected isolated Chrome --app title %q to match systray.IsControlCenterAppWindow", pageTitle)
	}
}

func TestShouldDaemonCheckUIPI_SkipsShortLivedCLIFlags(t *testing.T) {
	if !shouldDaemonCheckUIPI(18990, "", false) {
		t.Fatal("expected daemon mode (--port=18990, no short-lived CLI flags) to check UIPI integrity")
	}
	if shouldDaemonCheckUIPI(0, "", false) {
		t.Fatal("expected --port=0 test/ephemeral mode to skip UIPI elevation")
	}
	if shouldDaemonCheckUIPI(18990, "tokens.txt", false) {
		t.Fatal("expected --import-file CLI batch mode to skip UIPI elevation")
	}
	if shouldDaemonCheckUIPI(18990, "", true) {
		t.Fatal("expected short-lived CLI flags (--version/--prepare-pro/--cleanup-drafts/--enable-autostart) to skip UIPI elevation")
	}
}

func TestOpenDesktopAppWindow_SpawnsAtMediumIntegrityAndBrowserURLRejectsUnsafeScheme(t *testing.T) {
	// 1. Unsafe scheme rejected by openBrowserURL / openDesktopAppWindow before spawning any process
	if err := openBrowserURL("notaurl-agy-invalid://nonexistent.invalid/noop"); err == nil {
		t.Fatal("expected openBrowserURL to reject non-http(s) URL")
	}
	if err := openDesktopAppWindow("notaurl-agy-invalid://nonexistent.invalid/noop"); err == nil {
		t.Fatal("expected openDesktopAppWindow to reject non-http(s) URL")
	}

	if runtime.GOOS != "windows" {
		return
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
	localApp := filepath.Join(tmp, "LocalApp")
	fakeEdgeCand := filepath.Join(`C:\Prog86`, "Microsoft", "Edge", "Application", "msedge.exe")
	fakeEnv := func(k string) string {
		switch k {
		case "ProgramFiles(x86)":
			return `C:\Prog86`
		case "LOCALAPPDATA":
			return localApp
		default:
			return ""
		}
	}
	fakeStat := func(p string) (os.FileInfo, error) {
		if p == fakeEdgeCand {
			return fakeFileInfo{name: "msedge.exe"}, nil
		}
		return nil, os.ErrNotExist
	}

	wantProf := filepath.Join(localApp, "AGY-OAuth-Booster", "control-center-edge-profile")
	reportPath := filepath.Join(wantProf, "edge_report.json")
	uiURL := "http://127.0.0.1:18990/?" + deElevAppWinProbeSentinel
	err = openDesktopAppWindowLauncher(uiURL, func(cleanURL string) (string, []string, string, bool) {
		_, args, prof, ok := resolveDesktopAppWindowCommand(cleanURL, fakeEnv, fakeStat, tmp)
		return selfExe, args, prof, ok
	})
	if err != nil {
		t.Fatalf("openDesktopAppWindowLauncher(%q) failed: %v", uiURL, err)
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
		t.Fatalf("timed out waiting for Medium-IL app window probe report at %s", reportPath)
	}
	if rep.RID != switcher.IntegrityRIDMedium {
		t.Fatalf("CRITICAL: openDesktopAppWindow spawned app browser at RID=0x%X (elevated=%v) from parent RID=0x%X; want Medium IL 0x%X!", rep.RID, rep.Elevated, selfRID, switcher.IntegrityRIDMedium)
	}
	if rep.Elevated {
		t.Fatal("CRITICAL: openDesktopAppWindow spawned app browser with TokenIsElevated=true!")
	}
	joined := strings.Join(rep.Args, " ")
	if !strings.Contains(joined, "--app="+uiURL) || !strings.Contains(joined, "--user-data-dir="+wantProf) {
		t.Fatalf("unexpected app window args: %v", rep.Args)
	}
}

func TestDispatchAutoSwitchToggleEvacuation_Uses25MinuteDeadlineAndCancelsWithParent(t *testing.T) {
	newTestEngine := func(t *testing.T, hotSwapFn func(ctx context.Context, target string) (string, bool, error), onDone func()) (*switcher.Engine, switcher.Config) {
		t.Helper()
		tmp := t.TempDir()
		vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
		for _, acc := range []struct {
			email string
			tier  string
		}{
			{"free@example.com", "FREE"},
			{"pro@example.com", "PRO"},
		} {
			if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
				Email:        acc.email,
				AccessToken:  "tok-" + acc.email,
				RefreshToken: "rt-" + acc.email,
				Expiry:       time.Now().Add(2 * time.Hour),
				Tier:         acc.tier,
				Status:       "on",
			}); err != nil {
				t.Fatalf("SaveAuthenticatedAccount(%s): %v", acc.email, err)
			}
		}

		cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "switcher_config.json"))
		updated, err := cfgStore.Modify(func(c switcher.Config) switcher.Config {
			c.AutoSwitchEnabled = true
			c.AutoPrimeTimers = false
			c.AutoResumeStalled = true
			c.AllowUltra = true
			c.AllowPro = true
			c.AllowTrial = true
			c.AllowFree = false
			return c
		})
		if err != nil {
			t.Fatalf("cfgStore.Modify: %v", err)
		}

		qs := switcher.NewQuotaStore(filepath.Join(tmp, "quota_log"), "")
		qs.Set(switcher.AccountQuota{Email: "free@example.com", Tier: "FREE", WeeklyFraction: 0.90, FiveHourFraction: 0.90})
		qs.Set(switcher.AccountQuota{Email: "pro@example.com", Tier: "PRO", WeeklyFraction: 0.95, FiveHourFraction: 0.95})

		var mu sync.Mutex
		activeEmail := "free@example.com"
		eng := switcher.NewEngine(switcher.EngineDeps{
			Store:            vStore,
			Config:           cfgStore,
			Quotas:           qs,
			WriteCredentials: func(vault.StoredCredential) error { return nil },
			HotSwapLS: func(ctx context.Context, target string) (string, bool, error) {
				em, ok, hErr := hotSwapFn(ctx, target)
				if ok {
					mu.Lock()
					activeEmail = target
					mu.Unlock()
				}
				return em, ok, hErr
			},
			OnHotSwitched: func(string) {
				if onDone != nil {
					onDone()
				}
			},
			QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
				mu.Lock()
				em := activeEmail
				mu.Unlock()
				return &idlegate.UserQuotaCreditsSummary{Email: em, ActiveModelPool: "gemini"}
			},
		})
		return eng, updated
	}

	t.Run("supplies_25m_deadline", func(t *testing.T) {
		type res struct {
			hasDeadline bool
			remaining   time.Duration
			ctxErr      error
		}
		gotCh := make(chan res, 1)
		doneCh := make(chan struct{}, 1)

		parentCtx, cancelParent := context.WithCancel(context.Background())
		defer cancelParent()

		eng, updated := newTestEngine(t, func(ctx context.Context, target string) (string, bool, error) {
			dl, ok := ctx.Deadline()
			gotCh <- res{hasDeadline: ok, remaining: time.Until(dl), ctxErr: ctx.Err()}
			return target, true, nil
		}, func() {
			select {
			case doneCh <- struct{}{}:
			default:
			}
		})

		dispatchAutoSwitchToggleEvacuation(parentCtx, eng, updated)

		select {
		case got := <-gotCh:
			if !got.hasDeadline || got.remaining < 20*time.Minute {
				t.Fatalf("expected >=20m evacuation deadline, got hasDeadline=%v remaining=%v", got.hasDeadline, got.remaining)
			}
			if got.ctxErr != nil {
				t.Fatalf("expected nil ctxErr, got %v", got.ctxErr)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for dispatchAutoSwitchToggleEvacuation")
		}
		select {
		case <-doneCh:
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for evacuation completion")
		}
	})

	t.Run("cancels_cleanly_when_parent_ctx_cancels", func(t *testing.T) {
		startedCh := make(chan struct{}, 1)
		cancelledCh := make(chan error, 1)

		parentCtx, cancelParent := context.WithCancel(context.Background())
		defer cancelParent()

		eng, updated := newTestEngine(t, func(ctx context.Context, target string) (string, bool, error) {
			select {
			case startedCh <- struct{}{}:
			default:
			}
			<-ctx.Done()
			cancelledCh <- ctx.Err()
			return "", false, ctx.Err()
		}, nil)

		dispatchAutoSwitchToggleEvacuation(parentCtx, eng, updated)

		select {
		case <-startedCh:
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for evacuation goroutine to enter HotSwapLS")
		}

		cancelParent()

		select {
		case err := <-cancelledCh:
			if err != context.Canceled {
				t.Fatalf("expected context.Canceled after parent cancel, got %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for child context cancellation")
		}

		// Wait until EvacuateIfActiveTierDisabled has recorded the failed switch and released autoMu.
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if len(eng.Status().Events) > 0 {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
	})
}

func TestCoopDetachHandoff_MainRelayWiringAndStatusContract(t *testing.T) {
	// 1. Verify CLI / env default Co-op Relay candidate resolution
	defURLs := resolveClaudeRelayURLs("")
	found18995, found18991 := false, false
	for _, u := range defURLs {
		if u == "http://127.0.0.1:18995" {
			found18995 = true
		}
		if u == "http://127.0.0.1:18991" {
			found18991 = true
		}
	}
	if !found18995 || !found18991 {
		t.Fatalf("expected default Co-op Relay candidates to include :18995 and :18991, got %v", defURLs)
	}
	customURLs := resolveClaudeRelayURLs("http://127.0.0.1:19995, http://127.0.0.1:19996")
	if len(customURLs) < 2 || customURLs[0] != "http://127.0.0.1:19995" || customURLs[1] != "http://127.0.0.1:19996" {
		t.Fatalf("expected custom Co-op Relay URLs prioritized first, got %v", customURLs)
	}
	offURLs := resolveClaudeRelayURLs("off")
	if len(offURLs) != 1 || offURLs[0] != "off" {
		t.Fatalf("expected resolveClaudeRelayURLs(\"off\") -> [\"off\"], got %v", offURLs)
	}

	// 2. End-to-end /api/status Co-op v4.2 JSON contract across Unified (auto) -> Split (split) -> Unified (auto) + 0ms Detach
	var relayMu sync.Mutex
	relayAlive := true
	var lastTargetHdr, lastPrimaryHdr, lastOffloadedHdr string
	relaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		relayMu.Lock()
		alive := relayAlive
		relayMu.Unlock()
		if !alive {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/healthz" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true,"port":18995,"mountPrefix":"/cloudcode-pa","toolMode":"native_tool_pad"}`))
			return
		}
		if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/cloudcode-pa/v1internal:streamGenerateContent") {
			relayMu.Lock()
			lastTargetHdr = r.Header.Get("X-Agy-Target-Email")
			lastPrimaryHdr = r.Header.Get("X-Agy-Primary-Email")
			lastOffloadedHdr = r.Header.Get("X-Agy-Offloaded")
			relayMu.Unlock()
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"ok_coop\"}]}}]}}\n\n"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer relaySrv.Close()

	upstreamSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"ok_google\"}]}}]}}\n\n"))
	}))
	defer upstreamSrv.Close()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "accounts_store")})
	now := time.Now()
	for _, em := range []string{"primary@example.com", "claude.slot@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "tok-" + em,
			RefreshToken: "rt-" + em,
			Expiry:       now.Add(time.Hour),
			Tier:         "PRO",
			Status:       "on",
		}); err != nil {
			t.Fatalf("SaveAuthenticatedAccount(%s): %v", em, err)
		}
	}
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "switcher_config.json"))
	_, _ = cfgStore.Modify(func(c switcher.Config) switcher.Config {
		c.AutoSwitchEnabled = true
		c.QuotaPoolMode = switcher.PoolModeAuto
		return c
	})
	qStore := switcher.NewQuotaStore(filepath.Join(tmp, "quota_log"), "")
	qStore.Set(switcher.AccountQuota{
		Email:                  "primary@example.com",
		Tier:                   "PRO",
		WeeklyFraction:         0.85,
		FiveHourFraction:       0.85,
		HasClaudeQuota:         true,
		ClaudeWeeklyFraction:   0.90,
		ClaudeFiveHourFraction: 0.90,
		ProjectID:              "proj-primary",
	})
	qStore.Set(switcher.AccountQuota{
		Email:                  "claude.slot@example.com",
		Tier:                   "PRO",
		WeeklyFraction:         0.80,
		FiveHourFraction:       0.80,
		HasClaudeQuota:         true,
		ClaudeWeeklyFraction:   1.00,
		ClaudeFiveHourFraction: 1.00,
		ProjectID:              "proj-claude-slot",
	})

	var boundURLMu sync.Mutex
	var lastBoundCloudCodeURL string
	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:  vStore,
		Config: cfgStore,
		Quotas: qStore,
		WriteCredentials: func(_ vault.StoredCredential) error {
			return nil
		},
		ReadStoredEmail: func() string {
			return "primary@example.com"
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "primary@example.com", ActiveModelPool: "claude"}
		},
		ForceBindCloudCodeURL: func(_ context.Context, cloudCodeURL string) ([]uint32, error) {
			boundURLMu.Lock()
			lastBoundCloudCodeURL = cloudCodeURL
			boundURLMu.Unlock()
			return []uint32{777}, nil
		},
	})
	ccpaProxy := eng.AttachNewCloudCodeProxyWithRelay(upstreamSrv.URL, resolveClaudeRelayURLs(relaySrv.URL))
	ccpaProxy.SetTarget(ccpaproxy.TargetAccount{
		Email:       "primary@example.com",
		AccessToken: "tok-primary@example.com",
		ProjectID:   "proj-primary",
		Expiry:      now.Add(time.Hour),
	})

	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetCloudCodeProxy(ccpaProxy)

	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()
	eng.SetProxyEndpointURL(ts.URL + "/cloudcode-pa")

	fetchProxyStats := func() map[string]any {
		t.Helper()
		resp, err := http.Get(ts.URL + "/api/status")
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("GET /api/status failed: %v %v", resp, err)
		}
		defer resp.Body.Close()
		var payload map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			t.Fatalf("decode /api/status: %v", err)
		}
		sw, _ := payload["switcher"].(map[string]any)
		if sw == nil {
			t.Fatalf("missing switcher in /api/status: %+v", payload)
		}
		ps, _ := sw["proxy_stats"].(map[string]any)
		if ps == nil {
			t.Fatalf("missing switcher.proxy_stats in /api/status: %+v", sw)
		}
		return ps
	}

	// Verify initial Co-op v4.2 contract keys required by BypassQuota's probeBoosterCoopCapability
	psInit := fetchProxyStats()
	for _, reqKey := range []string{"claude_relay_chain_active", "claude_relay_chained_steps", "claude_3p_offloaded_steps"} {
		if _, exists := psInit[reqKey]; !exists {
			t.Fatalf("missing required Co-op v4.2 key %q in /api/status proxy_stats: %+v", reqKey, psInit)
		}
	}
	if psInit["claude_relay_chain_active"] != true || psInit["claude_relay_endpoint"] != relaySrv.URL+"/cloudcode-pa" {
		t.Fatalf("expected active Co-op Relay endpoint in /api/status, got %+v", psInit)
	}

	// Send Claude generation step in Unified (auto) mode
	respAuto, err := http.Post(
		ts.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"old","model":"claude-sonnet-4-6","request":{"contents":[]}}`),
	)
	if err != nil || respAuto.StatusCode != http.StatusOK {
		t.Fatalf("Unified Claude stream failed: %v %v", respAuto, err)
	}
	bodyAuto, _ := io.ReadAll(respAuto.Body)
	_ = respAuto.Body.Close()
	if !strings.Contains(string(bodyAuto), "ok_coop") {
		t.Fatalf("expected unified Claude stream chained via BypassQuota Relay, got %s", string(bodyAuto))
	}
	relayMu.Lock()
	if lastTargetHdr != "primary@example.com" || lastPrimaryHdr != "primary@example.com" || lastOffloadedHdr != "0" {
		relayMu.Unlock()
		t.Fatalf("unexpected unified headers: target=%q primary=%q offloaded=%q", lastTargetHdr, lastPrimaryHdr, lastOffloadedHdr)
	}
	relayMu.Unlock()

	psAuto := fetchProxyStats()
	if psAuto["claude_relay_chained_steps"] != float64(1) || psAuto["claude_3p_offloaded_steps"] != float64(0) || psAuto["claude_3p_target_email"] != "primary@example.com" {
		t.Fatalf("unexpected proxy_stats after unified step: %+v", psAuto)
	}

	// Switch to Split (split) mode and assign dedicated Claude slot
	_, _ = cfgStore.Modify(func(c switcher.Config) switcher.Config {
		c.QuotaPoolMode = switcher.PoolModeSplit
		return c
	})
	ccpaProxy.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{
		Email:       "claude.slot@example.com",
		AccessToken: "tok-claude.slot@example.com",
		ProjectID:   "proj-claude-slot",
		Expiry:      now.Add(time.Hour),
	})
	respSplit, err := http.Post(
		ts.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"old","model":"claude-opus-4-6-thinking","request":{"contents":[]}}`),
	)
	if err != nil || respSplit.StatusCode != http.StatusOK {
		t.Fatalf("Split Claude stream failed: %v %v", respSplit, err)
	}
	bodySplit, _ := io.ReadAll(respSplit.Body)
	_ = respSplit.Body.Close()
	if !strings.Contains(string(bodySplit), "ok_coop") {
		t.Fatalf("expected split Claude stream chained via BypassQuota Relay, got %s", string(bodySplit))
	}
	relayMu.Lock()
	if lastTargetHdr != "claude.slot@example.com" || lastPrimaryHdr != "primary@example.com" || lastOffloadedHdr != "1" {
		relayMu.Unlock()
		t.Fatalf("unexpected split headers: target=%q primary=%q offloaded=%q", lastTargetHdr, lastPrimaryHdr, lastOffloadedHdr)
	}
	relayMu.Unlock()

	psSplit := fetchProxyStats()
	if psSplit["claude_relay_chained_steps"] != float64(2) || psSplit["claude_3p_offloaded_steps"] != float64(1) || psSplit["claude_3p_target_email"] != "claude.slot@example.com" {
		t.Fatalf("unexpected proxy_stats after split step: %+v", psSplit)
	}

	// Switch back from Split -> Unified (auto): /api/status must IMMEDIATELY report primary@example.com as claude_3p_target_email!
	_, _ = cfgStore.Modify(func(c switcher.Config) switcher.Config {
		c.QuotaPoolMode = switcher.PoolModeAuto
		return c
	})
	psBackToAuto := fetchProxyStats()
	if psBackToAuto["claude_3p_target_email"] != "primary@example.com" {
		t.Fatalf("expected /api/status claude_3p_target_email to immediately revert to primary@example.com on split->auto, got %+v", psBackToAuto)
	}

	// Verify 0ms DetachCloudCodeProxy handoff to live Relay, and fallback to Google when Relay stops
	eng.DetachCloudCodeProxy(context.Background())
	boundURLMu.Lock()
	gotBoundLive := lastBoundCloudCodeURL
	boundURLMu.Unlock()
	if gotBoundLive != relaySrv.URL+"/cloudcode-pa" {
		t.Fatalf("expected 0ms DetachCloudCodeProxy handoff to live Relay %q, got %q", relaySrv.URL+"/cloudcode-pa", gotBoundLive)
	}

	relayMu.Lock()
	relayAlive = false
	relayMu.Unlock()
	eng.DetachCloudCodeProxy(context.Background())
	boundURLMu.Lock()
	gotBoundStopped := lastBoundCloudCodeURL
	boundURLMu.Unlock()
	if gotBoundStopped != ccpaproxy.DefaultUpstreamBaseURL {
		t.Fatalf("expected DetachCloudCodeProxy fallback to %q when Relay is stopped, got %q", ccpaproxy.DefaultUpstreamBaseURL, gotBoundStopped)
	}
}


