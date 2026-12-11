package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/server"
	"as-oauth-booster/internal/systray"
	"as-oauth-booster/internal/vault"
)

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
