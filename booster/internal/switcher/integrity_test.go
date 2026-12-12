package switcher

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestIsTargetIDEProcessName(t *testing.T) {
	cases := []struct {
		exe  string
		want bool
	}{
		{"Antigravity.exe", true},
		{`C:\Users\Dev\AppData\Local\Programs\Antigravity\Antigravity.EXE`, true},
		{"language_server.exe", true},
		{"language_server_windows_x64.exe", true},
		{`C:\Program Files\Antigravity\resources\bin\language_server.exe`, true},
		{"AGY-OAuth-Booster.exe", false},
		{"powershell.exe", false},
		{"chrome.exe", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := IsTargetIDEProcessName(tc.exe); got != tc.want {
			t.Fatalf("IsTargetIDEProcessName(%q) = %v, want %v", tc.exe, got, tc.want)
		}
	}
}

func TestShouldRelaunchForUIPI_PolicyMatrix(t *testing.T) {
	cases := []struct {
		name              string
		selfRID           uint32
		targetRID         uint32
		silentAdmin       bool
		alreadyRelaunched bool
		want              bool
	}{
		{
			name:        "Medium daemon MUST elevate when Antigravity runs at High IL (0x2000 < 0x3000)",
			selfRID:     IntegrityRIDMedium,
			targetRID:   IntegrityRIDHigh,
			silentAdmin: false,
			want:        true,
		},
		{
			name:        "Medium daemon pre-elevates on silent UAC admin machine even before Antigravity opens",
			selfRID:     IntegrityRIDMedium,
			targetRID:   0,
			silentAdmin: true,
			want:        true,
		},
		{
			name:        "High IL daemon NEVER re-elevates when matching High IL Antigravity",
			selfRID:     IntegrityRIDHigh,
			targetRID:   IntegrityRIDHigh,
			silentAdmin: true,
			want:        false,
		},
		{
			name:              "Loop guard NEVER re-elevates if --elevated-relaunch already set",
			selfRID:           IntegrityRIDMedium,
			targetRID:         IntegrityRIDHigh,
			silentAdmin:       true,
			alreadyRelaunched: true,
			want:              false,
		},
		{
			name:        "Standard user / non-silent UAC with Medium Antigravity NEVER prompts for elevation",
			selfRID:     IntegrityRIDMedium,
			targetRID:   IntegrityRIDMedium,
			silentAdmin: false,
			want:        false,
		},
		{
			name:        "Unknown selfRID (0) NEVER attempts elevation",
			selfRID:     0,
			targetRID:   IntegrityRIDHigh,
			silentAdmin: true,
			want:        false,
		},
	}
	for _, tc := range cases {
		if got := ShouldRelaunchForUIPI(tc.selfRID, tc.targetRID, tc.silentAdmin, tc.alreadyRelaunched); got != tc.want {
			t.Fatalf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestBuildElevatedRelaunchArgs_IdempotentAndPreservesFlags(t *testing.T) {
	in := []string{"--production", "--no-browser", "--port", "18990"}
	got1 := BuildElevatedRelaunchArgs(in)
	want := []string{"--production", "--no-browser", "--port", "18990", "--elevated-relaunch"}
	if !reflect.DeepEqual(got1, want) {
		t.Fatalf("BuildElevatedRelaunchArgs(%v) = %v, want %v", in, got1, want)
	}
	got2 := BuildElevatedRelaunchArgs(got1)
	if !reflect.DeepEqual(got2, want) {
		t.Fatalf("BuildElevatedRelaunchArgs should be idempotent, got %v", got2)
	}
}

func TestWin32ProcessIntegrityRID_ReadsSelfToken(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows-only token integrity test")
	}
	selfRID := CurrentProcessIntegrityRID()
	if selfRID < 0x1000 {
		t.Fatalf("expected valid Win32 Mandatory Integrity RID >= 0x1000, got 0x%X", selfRID)
	}
	byPID, err := ProcessIntegrityRID(uint32(os.Getpid()))
	if err != nil || byPID != selfRID {
		t.Fatalf("ProcessIntegrityRID(self) = (0x%X, %v), want (0x%X, nil)", byPID, err, selfRID)
	}
}

func TestNeedsExplorerBrokerForRunAs_DetectsDeElevatedFullToken(t *testing.T) {
	// TokenElevationTypeFull (2) or TokenIsElevated==1 while RID==0x2000 (Medium) is produced by
	// launchers like cua-driver that lower TokenIntegrityLevel on an elevated token; direct ShellExecuteExW("runas")
	// inside that process is a no-op because Windows checks TokenIsElevated==1, so Explorer ShellWindows broker is required.
	if !needsExplorerBrokerForRunAs(true, IntegrityRIDMedium) {
		t.Fatal("expected TokenIsElevated=true with Medium RID (0x2000) to require Explorer ShellWindows broker")
	}
	if needsExplorerBrokerForRunAs(false, IntegrityRIDMedium) {
		t.Fatal("expected normal UAC split token (TokenIsElevated=false, Medium RID) to use direct ShellExecuteExW(runas)")
	}
	if needsExplorerBrokerForRunAs(true, IntegrityRIDHigh) {
		t.Fatal("expected already High-IL (0x3000) process never to need Explorer broker")
	}
}

func TestRelaunchSelfElevatedWith_HybridTokenBrokerFailureNeverFallsThroughToPoisonedDirectRunAs(t *testing.T) {
	// Attack Untested Edge Case #1: If Explorer CLSID_ShellWindows broker fails/times out on a launcher-lowered
	// hybrid token (TokenIsElevated==1, RID==0x2000), falling through to direct ShellExecuteExW("runas") would
	// skip AppInfo, spawn a 0x2000 child with --elevated-relaunch, and return fake nil!
	brokerCalls := 0
	directCalls := 0
	err := relaunchSelfElevatedWith(
		`C:\Tools\AGY-OAuth-Booster.exe`,
		[]string{"--production", "--no-browser", "--elevated-relaunch"},
		`C:\Tools`,
		true,
		IntegrityRIDMedium,
		func(exe, params, dir string) error {
			brokerCalls++
			return os.ErrDeadlineExceeded
		},
		func(exe, params, dir string) error {
			directCalls++
			return nil
		},
	)
	if err == nil {
		t.Fatal("expected error when Explorer ShellWindows broker fails on hybrid token, got nil")
	}
	if brokerCalls != 1 || directCalls != 0 {
		t.Fatalf("expected strictly 1 broker call and 0 direct runas fallthrough calls on hybrid token, got broker=%d direct=%d", brokerCalls, directCalls)
	}

	// Normal UAC split token (TokenIsElevated==false, RID==0x2000) must go straight to direct ShellExecuteExW("runas").
	brokerCalls = 0
	directCalls = 0
	err2 := relaunchSelfElevatedWith(
		`C:\Tools\AGY-OAuth-Booster.exe`,
		[]string{"--production", "--no-browser", "--elevated-relaunch"},
		`C:\Tools`,
		false,
		IntegrityRIDMedium,
		func(exe, params, dir string) error {
			brokerCalls++
			return nil
		},
		func(exe, params, dir string) error {
			directCalls++
			return nil
		},
	)
	if err2 != nil || brokerCalls != 0 || directCalls != 1 {
		t.Fatalf("expected normal UAC split token to call directRunAs once without broker, got err=%v broker=%d direct=%d", err2, brokerCalls, directCalls)
	}
}

func TestValidateMediumIntegrityURL_AcceptsHTTPAndRejectsDangerousSchemes(t *testing.T) {
	valid := []string{
		"http://127.0.0.1:18990",
		"https://accounts.google.com/o/oauth2/v2/auth?client_id=abc&redirect_uri=http%3A%2F%2F127.0.0.1%3A51234%2Foauth-callback&response_type=code&scope=openid+email&login_hint=user%40gmail.com",
		"  HTTPS://myaccount.google.com/family/details?hl=vi&agy_fs=123_1  ",
	}
	for _, u := range valid {
		cleaned, err := ValidateMediumIntegrityURL(u)
		if err != nil || cleaned == "" {
			t.Fatalf("expected valid URL %q, got cleaned=%q err=%v", u, cleaned, err)
		}
	}

	invalid := []string{
		"",
		"   ",
		"http://",
		"https://",
		"file:///C:/Windows/System32/calc.exe",
		"javascript:alert(1)",
		`C:\Windows\System32\cmd.exe`,
		`\\attacker\share\payload.exe`,
		"https://accounts.google.com/auth\r\n--evil",
		"https://accounts.google.com/auth\" --gpu-launcher=calc",
		"https://accounts.google.com/auth with raw spaces",
	}
	for _, u := range invalid {
		if cleaned, err := ValidateMediumIntegrityURL(u); err == nil {
			t.Fatalf("expected dangerous/malformed URL %q to be rejected, got cleaned=%q", u, cleaned)
		}
	}
}

func TestStartMediumIntegrityProcessWith_DeElevationPolicyAndFallback(t *testing.T) {
	// 1. Unelevated Medium-IL daemon (0x2000, TokenIsElevated=false) launches directly without token/COM brokering.
	directCalls, tokenCalls, brokerCalls := 0, 0, 0
	pid, err := startMediumIntegrityProcessWith(
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		[]string{"--profile-directory=Profile 1", "https://accounts.google.com"},
		"",
		IntegrityRIDMedium,
		false,
		func(exe string, args []string, dir string) (uint32, error) {
			tokenCalls++
			return 111, nil
		},
		func(exe string, args []string, dir string) error {
			brokerCalls++
			return nil
		},
		func(exe string, args []string, dir string) (uint32, error) {
			directCalls++
			return 222, nil
		},
	)
	if err != nil || pid != 222 || directCalls != 1 || tokenCalls != 0 || brokerCalls != 0 {
		t.Fatalf("Medium-IL daemon should use direct starter once: pid=%d err=%v direct=%d token=%d broker=%d", pid, err, directCalls, tokenCalls, brokerCalls)
	}

	// 1b. Launcher-lowered hybrid token (0x2000 Medium RID, BUT TokenIsElevated=true!) MUST still de-elevate
	// so spawned browsers never inherit TokenIsElevated=1 / BUILTIN\Administrators!
	directCalls, tokenCalls, brokerCalls = 0, 0, 0
	pid, err = startMediumIntegrityProcessWith(
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		[]string{"--profile-directory=Profile 1", "https://accounts.google.com"},
		"",
		IntegrityRIDMedium,
		true,
		func(exe string, args []string, dir string) (uint32, error) {
			tokenCalls++
			return 277, nil
		},
		func(exe string, args []string, dir string) error {
			brokerCalls++
			return nil
		},
		func(exe string, args []string, dir string) (uint32, error) {
			directCalls++
			return 288, nil
		},
	)
	if err != nil || pid != 277 || tokenCalls != 1 || brokerCalls != 0 || directCalls != 0 {
		t.Fatalf("Hybrid-token daemon (0x2000, TokenIsElevated=true) MUST de-elevate via token starter: pid=%d err=%v direct=%d token=%d broker=%d", pid, err, directCalls, tokenCalls, brokerCalls)
	}

	// 2. High-IL daemon (0x3000) MUST use Medium-IL user token starter and NEVER call elevated directStartFn.
	directCalls, tokenCalls, brokerCalls = 0, 0, 0
	pid, err = startMediumIntegrityProcessWith(
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		[]string{"--profile-directory=Profile 1", "https://accounts.google.com"},
		"",
		IntegrityRIDHigh,
		true,
		func(exe string, args []string, dir string) (uint32, error) {
			tokenCalls++
			return 333, nil
		},
		func(exe string, args []string, dir string) error {
			brokerCalls++
			return nil
		},
		func(exe string, args []string, dir string) (uint32, error) {
			directCalls++
			return 444, nil
		},
	)
	if err != nil || pid != 333 || tokenCalls != 1 || brokerCalls != 0 || directCalls != 0 {
		t.Fatalf("High-IL daemon should use Medium-IL token starter without direct elevated spawn: pid=%d err=%v direct=%d token=%d broker=%d", pid, err, directCalls, tokenCalls, brokerCalls)
	}

	// 3. High-IL daemon falls back to Explorer ShellWindows 'open' broker if seclogon/CreateProcessWithTokenW fails,
	// and STILL NEVER calls elevated directStartFn.
	directCalls, tokenCalls, brokerCalls = 0, 0, 0
	pid, err = startMediumIntegrityProcessWith(
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
		[]string{"--app=http://127.0.0.1:18990"},
		"",
		IntegrityRIDHigh,
		true,
		func(exe string, args []string, dir string) (uint32, error) {
			tokenCalls++
			return 0, errors.New("seclogon disabled")
		},
		func(exe string, args []string, dir string) error {
			brokerCalls++
			return nil
		},
		func(exe string, args []string, dir string) (uint32, error) {
			directCalls++
			return 555, nil
		},
	)
	if err != nil || tokenCalls != 1 || brokerCalls != 1 || directCalls != 0 {
		t.Fatalf("High-IL daemon should fall back to ShellWindows open broker: pid=%d err=%v direct=%d token=%d broker=%d", pid, err, directCalls, tokenCalls, brokerCalls)
	}

	// 4. High-IL daemon returns error if BOTH Medium-IL mechanisms fail instead of silently spawning an Admin browser!
	directCalls, tokenCalls, brokerCalls = 0, 0, 0
	_, err = startMediumIntegrityProcessWith(
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		[]string{"https://accounts.google.com"},
		"",
		IntegrityRIDHigh,
		true,
		func(exe string, args []string, dir string) (uint32, error) {
			tokenCalls++
			return 0, errors.New("token failed")
		},
		func(exe string, args []string, dir string) error {
			brokerCalls++
			return errors.New("shell broker failed")
		},
		func(exe string, args []string, dir string) (uint32, error) {
			directCalls++
			return 666, nil
		},
	)
	if err == nil || directCalls != 0 {
		t.Fatalf("High-IL daemon must fail closed rather than spawning elevated browser: err=%v direct=%d", err, directCalls)
	}

	// 5. Empty executable path rejected immediately.
	if _, err := startMediumIntegrityProcessWith("   ", nil, "", IntegrityRIDHigh, true, nil, nil, nil); err == nil {
		t.Fatal("expected empty executable path to fail")
	}
}

type mediumProbeReport struct {
	PID      int      `json:"pid"`
	RID      uint32   `json:"rid"`
	Elevated bool     `json:"elevated"`
	Args     []string `json:"args"`
}

func TestMediumIntegrityChildHelper(t *testing.T) {
	const prefix = "--agy-medium-probe-out="
	var outPath string
	for _, a := range os.Args {
		if strings.HasPrefix(a, prefix) {
			outPath = strings.TrimPrefix(a, prefix)
			break
		}
	}
	if outPath == "" {
		return
	}
	rep := mediumProbeReport{
		PID:      os.Getpid(),
		RID:      CurrentProcessIntegrityRID(),
		Elevated: isCurrentTokenMarkedElevatedForTest(),
		Args:     os.Args,
	}
	raw, err := json.Marshal(rep)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	tmp := outPath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		t.Fatalf("write probe report: %v", err)
	}
	time.Sleep(80 * time.Millisecond)
	if err := os.Rename(tmp, outPath); err != nil {
		t.Fatalf("rename probe report: %v", err)
	}
}

func TestStartMediumIntegrityProcess_LiveHighToMediumDeElevation(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows-only live Medium-IL de-elevation test")
	}
	selfRID := CurrentProcessIntegrityRID()
	if selfRID < IntegrityRIDMedium {
		t.Skipf("unexpected low integrity test token 0x%X", selfRID)
	}
	selfExe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	tmpDir := t.TempDir()
	probePath := filepath.Join(tmpDir, "medium_child_report.json")
	wantArg1 := "--profile-directory=Profile 61"
	wantArg2 := "--app=http://127.0.0.1:18990/?x=1&y=2"

	childPID, err := startMediumIntegrityProcessPID(
		selfExe,
		[]string{
			"-test.run=^TestMediumIntegrityChildHelper$",
			"--",
			"--agy-medium-probe-out=" + probePath,
			wantArg1,
			wantArg2,
		},
		filepath.Dir(selfExe),
	)
	if err != nil {
		t.Fatalf("startMediumIntegrityProcessPID failed from selfRID=0x%X: %v", selfRID, err)
	}

	if childPID != 0 {
		if liveRID, rErr := ProcessIntegrityRID(childPID); rErr == nil && liveRID != IntegrityRIDMedium {
			t.Fatalf("expected live child PID %d Mandatory Integrity RID 0x%X (Medium), got 0x%X (parent selfRID=0x%X)", childPID, IntegrityRIDMedium, liveRID, selfRID)
		}
	}

	var rep mediumProbeReport
	deadline := time.Now().Add(25 * time.Second)
	loaded := false
	for time.Now().Before(deadline) {
		if raw, rErr := os.ReadFile(probePath); rErr == nil && len(raw) > 0 {
			if jErr := json.Unmarshal(raw, &rep); jErr == nil {
				loaded = true
				break
			}
		}
		time.Sleep(40 * time.Millisecond)
	}
	if !loaded {
		t.Fatalf("timed out waiting for Medium-IL child helper report at %s (childPID=%d)", probePath, childPID)
	}
	if rep.RID != IntegrityRIDMedium {
		t.Fatalf("expected child self-reported RID 0x%X (Medium), got 0x%X (parent selfRID=0x%X)", IntegrityRIDMedium, rep.RID, selfRID)
	}
	if rep.Elevated {
		t.Fatalf("expected child TokenIsElevated=false when spawned via StartMediumIntegrityProcess (parent selfRID=0x%X), got true", selfRID)
	}
	joined := strings.Join(rep.Args, "\n")
	if !strings.Contains(joined, wantArg1) || !strings.Contains(joined, wantArg2) {
		t.Fatalf("expected de-elevated child args to preserve spaces and query params (%q, %q), got: %v", wantArg1, wantArg2, rep.Args)
	}
}

func TestDesktopShellHostFallback_ExcludesMSIXPackagedHostsAndVerifiesLiveWin32Tokens(t *testing.T) {
	// MSIX/AppContainer hosts and High-IL ctfmon must NEVER be used as browser token donors.
	for _, rejected := range []string{
		"StartMenuExperienceHost.exe",
		"ShellExperienceHost.exe",
		"ctfmon.exe",
		"RuntimeBroker.exe",
		"Antigravity.exe",
	} {
		if isDesktopShellHostName(rejected) {
			t.Fatalf("expected %q to be excluded from desktop shell host token donors (MSIX/AppContainer/High-IL contamination risk)", rejected)
		}
	}
	for _, allowed := range []string{"sihost.exe", "taskhostw.exe"} {
		if !isDesktopShellHostName(allowed) {
			t.Fatalf("expected unpackaged Win32 desktop host %q to be allowed as fallback token donor", allowed)
		}
	}
}


