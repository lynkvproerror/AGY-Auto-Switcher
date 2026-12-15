//go:build windows

package switcher

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestLiveWindowsNonExplorerSnapshotFallbackAndMSIXRejection(t *testing.T) {
	if CurrentProcessIntegrityRID() < IntegrityRIDMedium {
		t.Skip("requires interactive desktop session >= Medium IL")
	}

	// 1. Simulate explorer.exe temporarily killed/restarting by disabling both GetShellWindow()
	// and explorer.exe snapshot matching: openInteractiveMediumUserPrimaryTokenWithOptions(false, false)
	// must locate a clean unpackaged Win32 desktop host (sihost.exe / taskhostw.exe) at 0x2000, Elevated=0!
	hTok, err := openInteractiveMediumUserPrimaryTokenWithOptions(false, false)
	if err != nil || hTok == 0 {
		t.Fatalf("expected non-Explorer desktop host fallback (sihost.exe/taskhostw.exe) to yield clean Medium-IL user token, got hTok=0x%X err=%v", hTok, err)
	}
	defer procCloseHandle.Call(hTok)

	rid, ridErr := queryTokenIntegrityRID(hTok)
	if ridErr != nil || rid != IntegrityRIDMedium {
		t.Fatalf("expected fallback duplicated token RID 0x%X (Medium), got 0x%X (err=%v)", IntegrityRIDMedium, rid, ridErr)
	}
	var isElev, isAppC, retLen uint32
	if ok, _, _ := procGetTokenInfoSw.Call(hTok, tokenInfoClassElevation, uintptr(unsafe.Pointer(&isElev)), 4, uintptr(unsafe.Pointer(&retLen))); ok == 0 || isElev != 0 {
		t.Fatalf("expected fallback duplicated token TokenIsElevated=0, got ok=%d isElev=%d", ok, isElev)
	}
	if ok, _, _ := procGetTokenInfoSw.Call(hTok, tokenInfoClassIsAppContainer, uintptr(unsafe.Pointer(&isAppC)), 4, uintptr(unsafe.Pointer(&retLen))); ok != 0 && isAppC != 0 {
		t.Fatalf("expected fallback duplicated token TokenIsAppContainer=0, got %d", isAppC)
	}

	// 2. Any running MSIX/AppContainer shell experience hosts (StartMenuExperienceHost.exe, ShellExperienceHost.exe)
	// MUST be rejected by duplicateMediumUnelevatedPrimaryTokenFromPID even if passed directly by PID!
	snap, _, _ := procCreateToolhelp32SnapshotSw.Call(uintptr(th32csSnapProcessSw), 0)
	if snap != 0 && snap != ^uintptr(0) {
		defer procCloseHandle.Call(snap)
		var entry onboardingProcessEntry32W
		entry.Size = uint32(unsafe.Sizeof(entry))
		if ret, _, _ := procProcess32FirstWSw.Call(snap, uintptr(unsafe.Pointer(&entry))); ret != 0 {
			for {
				exe := exeBaseName(syscall.UTF16ToString(entry.ExeFile[:]))
				if entry.ProcessID != 0 && (strings.EqualFold(exe, "StartMenuExperienceHost.exe") || strings.EqualFold(exe, "ShellExperienceHost.exe")) {
					if badTok, ok := duplicateMediumUnelevatedPrimaryTokenFromPID(entry.ProcessID, 0); ok {
						_, _, _ = procCloseHandle.Call(badTok)
						t.Fatalf("CRITICAL: duplicateMediumUnelevatedPrimaryTokenFromPID accepted MSIX/AppContainer host %s (PID %d)!", exe, entry.ProcessID)
					}
				}
				entry.Size = uint32(unsafe.Sizeof(entry))
				if more, _, _ := procProcess32NextWSw.Call(snap, uintptr(unsafe.Pointer(&entry))); more == 0 {
					break
				}
			}
		}
	}
}

func TestLiveWindowsExplorerShellWindowsOpenBroker_SpawnsHiddenHelperAtMediumIntegrity(t *testing.T) {
	if procGetShellWindowSw == nil {
		t.Skip("GetShellWindow unavailable")
	}
	shellHWND, _, _ := procGetShellWindowSw.Call()
	if shellHWND == 0 {
		t.Skip("no interactive Explorer shell window in current session")
	}

	sysRoot := strings.TrimSpace(os.Getenv("SystemRoot"))
	if sysRoot == "" {
		sysRoot = `C:\Windows`
	}
	cmdExe := filepath.Join(sysRoot, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if _, err := os.Stat(cmdExe); err != nil {
		t.Skipf("system powershell.exe unavailable: %v", err)
	}

	tmpDir := t.TempDir()
	probePath := filepath.Join(tmpDir, "shellwindows_broker_report.txt")
	psScript := "$g = (whoami /groups /fo csv | ConvertFrom-Csv); " +
		"$lbl = ($g | Where-Object { $_.'SID' -like 'S-1-16-*' } | Select-Object -First 1).'SID'; " +
		"$adm = [bool]($g | Where-Object { $_.'SID' -eq 'S-1-5-32-544' -and $_.'Attributes' -match 'Enabled' }); " +
		"[System.IO.File]::WriteAllText('" + escapePowerShellSingleQuoted(probePath) + "', \"SID=$lbl`nADMIN_ENABLED=$adm\")"

	rawArgs := []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", psScript}
	var paramBuilder strings.Builder
	for i, a := range rawArgs {
		if i > 0 {
			paramBuilder.WriteByte(' ')
		}
		paramBuilder.WriteString(syscall.EscapeArg(a))
	}

	// showCmd=0 (SW_HIDE) exercises the exact CLSID_ShellWindows IShellDispatch2.ShellExecute("open")
	// fallback path against live Session 1 explorer.exe using a signed System32 binary without desktop flashes.
	if err := invokeExplorerShellWindowsExecute(cmdExe, paramBuilder.String(), filepath.Dir(cmdExe), "open", 0); err != nil {
		t.Fatalf("invokeExplorerShellWindowsExecute(open) failed: %v", err)
	}

	var report string
	deadline := time.Now().Add(25 * time.Second)
	for time.Now().Before(deadline) {
		if raw, rErr := os.ReadFile(probePath); rErr == nil && strings.Contains(string(raw), "ADMIN_ENABLED=") {
			report = string(raw)
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	if report == "" {
		t.Fatalf("timed out waiting for Explorer ShellWindows open broker report at %s", probePath)
	}
	if !strings.Contains(report, "SID=S-1-16-8192") {
		t.Fatalf("expected Explorer ShellWindows open broker child Mandatory Label S-1-16-8192 (0x2000 Medium), got:\n%s", report)
	}
	if !strings.Contains(report, "ADMIN_ENABLED=False") {
		t.Fatalf("expected Explorer ShellWindows open broker child to have BUILTIN\\Administrators disabled (unelevated), got:\n%s", report)
	}
}

func TestOptionalUnifiedTargetIDs_IncludesGeminiPrefixedV2411Slots(t *testing.T) {
	want := map[string]bool{
		"gemini:antigravity-unified":                      false,
		"LegacyGeneric:target=gemini:antigravity-unified": false,
	}
	for _, id := range optionalUnifiedTargetIDs {
		if _, ok := want[id]; ok {
			want[id] = true
		}
	}
	for k, seen := range want {
		if !seen {
			t.Fatalf("missing v2.41.1 slottedTokenStorage WinCred target %q in optionalUnifiedTargetIDs (%v)", k, optionalUnifiedTargetIDs)
		}
	}
}

func TestSyncStandaloneTokenFiles_ConditionalUnifiedMirror(t *testing.T) {
	payload := map[string]any{
		"access_token":   "ya29.test-access",
		"refresh_token":  "1//test-refresh",
		"token_type":     "Bearer",
		"auth_method":    "consumer",
		"id_token_email": "active@example.com",
		"email":          "active@example.com",
		"writer_id":      "agy-purego-123",
	}

	// Nil payload and empty home must be no-ops.
	emptyHome := t.TempDir()
	syncStandaloneTokenFiles("", payload)
	syncStandaloneTokenFiles(emptyHome, nil)
	if _, err := os.Stat(filepath.Join(emptyHome, ".gemini")); !os.IsNotExist(err) {
		t.Fatalf("expected nil payload not to create .gemini, got err=%v", err)
	}

	// (a) When .gemini exists without jetski-standalone-oauth-token-unified,
	// jetski-standalone-oauth-token is written and jetski-standalone-oauth-token-unified is NOT prematurely created.
	home := t.TempDir()
	geminiDir := filepath.Join(home, ".gemini")
	if err := os.MkdirAll(geminiDir, 0o700); err != nil {
		t.Fatalf("mkdir .gemini: %v", err)
	}
	syncStandaloneTokenFiles(home, payload)

	standalonePath := filepath.Join(geminiDir, "jetski-standalone-oauth-token")
	unifiedPath := filepath.Join(geminiDir, "jetski-standalone-oauth-token-unified")
	cliTokPath := filepath.Join(geminiDir, "antigravity-cli", "antigravity-oauth-token")
	jetskiTokPath := filepath.Join(geminiDir, "jetski", "antigravity-oauth-token")

	assertTokenFileEmail := func(path, wantEmail, wantAccess string) {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatalf("unmarshal %s: %v", path, err)
		}
		if doc["email"] != wantEmail || doc["id_token_email"] != wantEmail {
			t.Fatalf("%s email mismatch: got email=%v id_token_email=%v, want %q", path, doc["email"], doc["id_token_email"], wantEmail)
		}
		if doc["access_token"] != wantAccess {
			t.Fatalf("%s access_token mismatch: got %v, want %q", path, doc["access_token"], wantAccess)
		}
	}

	assertTokenFileEmail(standalonePath, "active@example.com", "ya29.test-access")
	if _, err := os.Stat(unifiedPath); !os.IsNotExist(err) {
		t.Fatalf("expected %s NOT to be prematurely created, got err=%v", unifiedPath, err)
	}
	if _, err := os.Stat(cliTokPath); !os.IsNotExist(err) {
		t.Fatalf("expected %s not to be created when antigravity-cli dir absent, got err=%v", cliTokPath, err)
	}
	if _, err := os.Stat(jetskiTokPath); !os.IsNotExist(err) {
		t.Fatalf("expected %s not to be created when jetski dir absent, got err=%v", jetskiTokPath, err)
	}

	// (b) & (c) When jetski-standalone-oauth-token-unified and antigravity-cli / jetski dirs already exist,
	// all of them are atomically updated with the active credential payload.
	if err := os.WriteFile(unifiedPath, []byte(`{"email":"stale@example.com","access_token":"stale"}`), 0o600); err != nil {
		t.Fatalf("seed unified token: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(cliTokPath), 0o700); err != nil {
		t.Fatalf("mkdir antigravity-cli: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(jetskiTokPath), 0o700); err != nil {
		t.Fatalf("mkdir jetski: %v", err)
	}

	updatedPayload := map[string]any{
		"access_token":   "ya29.updated-access",
		"refresh_token":  "1//updated-refresh",
		"token_type":     "Bearer",
		"auth_method":    "consumer",
		"id_token_email": "next@example.com",
		"email":          "next@example.com",
		"writer_id":      "agy-purego-456",
	}
	syncStandaloneTokenFiles(home, updatedPayload)

	assertTokenFileEmail(standalonePath, "next@example.com", "ya29.updated-access")
	assertTokenFileEmail(unifiedPath, "next@example.com", "ya29.updated-access")
	assertTokenFileEmail(cliTokPath, "next@example.com", "ya29.updated-access")
	assertTokenFileEmail(jetskiTokPath, "next@example.com", "ya29.updated-access")
}
