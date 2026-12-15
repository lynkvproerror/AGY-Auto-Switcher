package switcher

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/vault"
)

func TestIsOnboardingWatcherProcess_StrictSignatureAndSafety(t *testing.T) {
	const selfPID uint32 = 1000
	owned := map[uint32]struct{}{2001: {}}

	legacyV1Cmd := `powershell.exe -NoLogo -NoProfile -NonInteractive -ExecutionPolicy Bypass -Command "` +
		`Add-Type -AssemblyName UIAutomationClient; ` +
		`function Test-IsTermsModalContainer($container) { return $false }; ` +
		`function Invoke-OnceOnboardingDismiss() { return 0 }; while ($true) { Invoke-OnceOnboardingDismiss }"`

	v2Cmd := `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe -NoLogo -NoProfile -NonInteractive -ExecutionPolicy Bypass -Command "` +
		uiaPersistentWatchScript + `"`

	cases := []struct {
		name    string
		exe     string
		cmd     string
		pid     uint32
		wantHit bool
	}{
		{
			name:    "matches orphaned legacy V1 watcher powershell.exe",
			exe:     "powershell.exe",
			cmd:     legacyV1Cmd,
			pid:     31708,
			wantHit: true,
		},
		{
			name:    "matches orphaned V2 watcher with full Windows path and mixed case",
			exe:     `C:\Windows\System32\WindowsPowerShell\v1.0\PowerShell.EXE`,
			cmd:     v2Cmd,
			pid:     19196,
			wantHit: true,
		},
		{
			name:    "NEVER matches Antigravity.exe even if cmdline contains watcher tokens",
			exe:     "Antigravity.exe",
			cmd:     legacyV1Cmd,
			pid:     60208,
			wantHit: false,
		},
		{
			name:    "NEVER matches language_server.exe or language_server_windows_x64.exe",
			exe:     "language_server_windows_x64.exe",
			cmd:     legacyV1Cmd,
			pid:     51200,
			wantHit: false,
		},
		{
			name:    "NEVER matches AGY-OAuth-Booster.exe",
			exe:     "AGY-OAuth-Booster.exe",
			cmd:     legacyV1Cmd,
			pid:     63456,
			wantHit: false,
		},
		{
			name:    "NEVER matches pwsh.exe or cmd.exe",
			exe:     "pwsh.exe",
			cmd:     legacyV1Cmd,
			pid:     41000,
			wantHit: false,
		},
		{
			name:    "NEVER matches unrelated user powershell terminal",
			exe:     "powershell.exe",
			cmd:     `powershell.exe -NoExit -Command "cd D:\Music; Get-ChildItem"`,
			pid:     42000,
			wantHit: false,
		},
		{
			name:    "NEVER matches diagnostic powershell querying watcher command lines",
			exe:     "powershell.exe",
			cmd:     `powershell.exe -NoProfile -Command "Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -match 'Invoke-OnceOnboardingDismiss' -and $_.CommandLine -match 'Test-IsTermsModalContainer' }"`,
			pid:     43000,
			wantHit: false,
		},
		{
			name:    "NEVER matches selfPID",
			exe:     "powershell.exe",
			cmd:     legacyV1Cmd,
			pid:     selfPID,
			wantHit: false,
		},
		{
			name:    "NEVER matches active child PID owned by this daemon",
			exe:     "powershell.exe",
			cmd:     v2Cmd,
			pid:     2001,
			wantHit: false,
		},
		{
			name:    "NEVER matches pid 0",
			exe:     "powershell.exe",
			cmd:     legacyV1Cmd,
			pid:     0,
			wantHit: false,
		},
	}

	for _, tc := range cases {
		got := IsOnboardingWatcherProcess(tc.exe, tc.cmd, tc.pid, selfPID, owned)
		if got != tc.wantHit {
			t.Fatalf("%s: IsOnboardingWatcherProcess(%q, pid=%d) = %v, want %v", tc.name, tc.exe, tc.pid, got, tc.wantHit)
		}
	}

	// Verify cleanupOrphanOnboardingWatchersWith terminates ONLY matching orphan PIDs.
	var killed []uint32
	mockProcs := [] onboardingProcCandidate{
		{PID: 60208, ExeName: "Antigravity.exe", CommandLine: legacyV1Cmd},
		{PID: 51200, ExeName: "language_server.exe", CommandLine: legacyV1Cmd},
		{PID: 31708, ExeName: "powershell.exe", CommandLine: legacyV1Cmd},
		{PID: 2001, ExeName: "powershell.exe", CommandLine: v2Cmd},
		{PID: 43000, ExeName: "powershell.exe", CommandLine: `powershell.exe -Command "Get-Process"`},
		{PID: 27968, ExeName: "powershell.exe", CommandLine: v2Cmd},
	}
	count := cleanupOrphanOnboardingWatchersWith(mockProcs, selfPID, owned, func(pid uint32) error {
		killed = append(killed, pid)
		return nil
	})
	if count != 2 || len(killed) != 2 || killed[0] != 31708 || killed[1] != 27968 {
		t.Fatalf("expected strictly orphan PIDs [31708 27968] terminated, got count=%d killed=%v", count, killed)
	}
}

func TestWin32HiddenDesktopJobProcess_LifecycleAndCSharpCompile(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows-only Win32 CreateProcessW + Job Object test")
	}

	// 1. Structural assertions on V2 watcher script: scoped C# EnumWindows, Dispose(), FromHandle, Hub theme-standalone root cache, 300ms poll, 30m/120MB self-exit.
	for _, must := range []string{
		"EnumWindows",
		"IsWindowVisible",
		"GetClassNameW",
		"GetWindowThreadProcessId",
		`GetProcessesByName("Antigravity")`,
		".Dispose()",
		"FromHandle",
		"Resolve-AgyHubSearchRoot",
		"$hwnd.ToInt64()",
		"theme-standalone",
		"Start-Sleep -Milliseconds 300",
		"AddMinutes(30)",
		"125829120",
	} {
		if !strings.Contains(uiaPersistentWatchScript, must) {
			t.Fatalf("expected uiaPersistentWatchScript to contain %q", must)
		}
	}
	for _, forbidden := range []string{
		"Get-Process -Name 'Antigravity'",
		"$root.FindAll([System.Windows.Automation.TreeScope]::Children",
	} {
		if strings.Contains(uiaPersistentWatchScript, forbidden) {
			t.Fatalf("uiaPersistentWatchScript must not contain legacy leak pattern %q", forbidden)
		}
	}

	// 2. Compile and invoke uiaSharedFunctions in real Windows PowerShell 5.1 via Win32 CreateProcessW(WinSta0\Default) + Job Object!
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := runHiddenDesktopPowerShellOutput(ctx, uiaSharedFunctions+"\nWrite-Output ([AgyWin32Finder]::GetCurrentWorkingSetBytes())\n")
	if err != nil {
		t.Fatalf("runHiddenDesktopPowerShellOutput failed compiling C# uiaSharedFunctions: %v (out=%q)", err, out)
	}
	fields := strings.Fields(strings.TrimSpace(out))
	if len(fields) == 0 {
		t.Fatalf("expected WorkingSet64 output from AgyWin32Finder, got empty output")
	}
	wsBytes, convErr := strconv.ParseInt(fields[len(fields)-1], 10, 64)
	if convErr != nil || wsBytes <= 64*1024 {
		t.Fatalf("expected positive WorkingSet64 bytes from compiled C# helper, got %q (err=%v)", out, convErr)
	}

	// 3. Prove fast-exiting stdout capture never truncates pipe output and context cancellation terminates cleanly without handle races!
	for i := 0; i < 3; i++ {
		fastOut, fastErr := runHiddenDesktopPowerShellOutput(ctx, `Write-Output 'FAST_PIPE_OK_42'`)
		if fastErr != nil || strings.TrimSpace(fastOut) != "FAST_PIPE_OK_42" {
			t.Fatalf("fast-exit pipe drain #%d failed: out=%q err=%v", i, fastOut, fastErr)
		}
	}
	cancelCtx, cancelNow := context.WithTimeout(context.Background(), 180*time.Millisecond)
	waitErr := runHiddenDesktopPowerShellWait(cancelCtx, `Start-Sleep -Seconds 30`)
	cancelNow()
	if waitErr == nil {
		t.Fatal("expected canceled context error from runHiddenDesktopPowerShellWait")
	}

	// 4. Prove JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE immediately terminates child process when job handle closes!
	proc, err := startHiddenDesktopJobProcess(`Start-Sleep -Seconds 60`, false)
	if err != nil {
		t.Fatalf("startHiddenDesktopJobProcess failed: %v", err)
	}
	childPID := proc.pid
	if childPID == 0 || !idlegate.IsProcessAlive(childPID) {
		_ = proc.Close()
		t.Fatalf("expected spawned child PID %d to be alive", childPID)
	}

	// Close ONLY via proc.Close() (closing the Job Object with KILL_ON_JOB_CLOSE) and verify child dies immediately!
	if err := proc.Close(); err != nil {
		t.Fatalf("proc.Close() failed: %v", err)
	}
	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) && idlegate.IsProcessAlive(childPID) {
		time.Sleep(25 * time.Millisecond)
	}
	if idlegate.IsProcessAlive(childPID) {
		_ = terminateAndWaitProcessWin32(childPID, 500)
		t.Fatalf("JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE failed: child PID %d still alive after Job handle closed!", childPID)
	}
}

func TestReconcilePinnedAccount_SyncsOnboardingStorageAndTriggersUIAAndInitialSeed(t *testing.T) {
	tmp := t.TempDir()
	storagePath := filepath.Join(tmp, "Antigravity", "app_storage.json")
	if err := os.MkdirAll(filepath.Dir(storagePath), 0o755); err != nil {
		t.Fatal(err)
	}
	// Pre-populate stale email + legacy jetski keys in app_storage.json
	initialStorage := map[string]any{
		"agy.onboarding.lastLoginUsername":    "stale.old@example.com",
		"agy.onboarding.lastLoginIsGcpTos":    "true",
		"jetski.onboarding.lastLoginUsername": "legacy@example.com",
		"runInBackground":                     "true",
	}
	rawInit, _ := json.Marshal(initialStorage)
	if err := os.WriteFile(storagePath, rawInit, 0o644); err != nil {
		t.Fatal(err)
	}

	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"stale.old@example.com", "pinned.target@example.com"} {
		if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29." + em,
			RefreshToken: "1//rt_" + em,
			Tier:         "PRO",
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
		}); err != nil {
			t.Fatal(err)
		}
	}

	wincredEmail := "stale.old@example.com"
	wincredWriter := "agy-purego-100"
	ramEmail := "stale.old@example.com"

	var dismissCalls atomic.Int32
	var uiSyncMu sync.Mutex
	var uiSyncEmails []string

	eng := NewEngine(EngineDeps{
		Store:          vStore,
		AppStoragePath: storagePath,
		DismissOnboarding: func(ctx context.Context) (int, error) {
			dismissCalls.Add(1)
			return 1, nil
		},
		OnUISync: func(targetEmail string) {
			uiSyncMu.Lock()
			uiSyncEmails = append(uiSyncEmails, targetEmail)
			uiSyncMu.Unlock()
		},
		WriteCredentials: func(c vault.StoredCredential) error {
			wincredEmail = c.Email
			wincredWriter = "agy-purego-200"
			return nil
		},
		ReadStoredEmail:    func() string { return wincredEmail },
		ReadStoredWriterID: func() string { return wincredWriter },
		HotSwapLS: func(ctx context.Context, targetEmail string) (string, bool, error) {
			ramEmail = targetEmail
			return targetEmail, true, nil
		},
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			if ramEmail == "" {
				return nil
			}
			return &idlegate.UserQuotaCreditsSummary{Email: ramEmail}
		},
	})

	if gotInit := eng.InitialActiveEmail(); gotInit != "stale.old@example.com" {
		t.Fatalf("expected InitialActiveEmail=stale.old@example.com, got %q", gotInit)
	}
	ramEmail = ""
	if gotFallback := eng.InitialActiveEmail(); gotFallback != "stale.old@example.com" {
		t.Fatalf("expected InitialActiveEmail WinCred fallback=stale.old@example.com, got %q", gotFallback)
	}
	wincredEmail = ""
	if gotStorageFallback := eng.InitialActiveEmail(); gotStorageFallback != "stale.old@example.com" {
		t.Fatalf("expected InitialActiveEmail app_storage.json fallback=stale.old@example.com, got %q", gotStorageFallback)
	}
	wincredEmail = "stale.old@example.com"
	ramEmail = "stale.old@example.com"

	// Verify ensureOnboardingForActiveEmail after cold boot updates OnUISync so Hub.lastEmail is never stranded empty.
	eng.ensureOnboardingForActiveEmail("coldboot.active@example.com")
	uiSyncMu.Lock()
	coldSync := append([]string(nil), uiSyncEmails...)
	uiSyncEmails = nil
	uiSyncMu.Unlock()
	if len(coldSync) == 0 || coldSync[len(coldSync)-1] != "coldboot.active@example.com" {
		t.Fatalf("expected ensureOnboardingForActiveEmail to notify OnUISync(coldboot.active@example.com), got %v", coldSync)
	}

	// 1. Switch to pinned.target@example.com
	if _, err := eng.SwitchManual(context.Background(), "pinned.target@example.com"); err != nil {
		t.Fatalf("SwitchManual failed: %v", err)
	}

	// Simulate external drift corrupting app_storage.json + LS RAM back to stale.old@example.com
	_ = os.WriteFile(storagePath, rawInit, 0o644)
	dismissCalls.Store(0)
	uiSyncMu.Lock()
	uiSyncEmails = nil
	uiSyncMu.Unlock()
	ramEmail = "stale.old@example.com"

	// 2. ReconcilePinnedAccount must heal RAM AND resync app_storage.json + trigger DismissOnboarding + OnUISync!
	if !eng.ReconcilePinnedAccount(context.Background(), "stale.old@example.com") {
		t.Fatal("expected ReconcilePinnedAccount to heal drifted RAM back to pinned.target@example.com")
	}

	afterBytes, err := os.ReadFile(storagePath)
	if err != nil {
		t.Fatalf("read app_storage.json: %v", err)
	}
	var afterMap map[string]any
	if err := json.Unmarshal(afterBytes, &afterMap); err != nil {
		t.Fatalf("unmarshal app_storage.json: %v", err)
	}
	if afterMap["agy.onboarding.lastLoginUsername"] != "pinned.target@example.com" || afterMap["agy.onboarding.lastLoginIsGcpTos"] != "false" {
		t.Fatalf("expected app_storage.json synced to pinned.target@example.com after ReconcilePinnedAccount, got %+v", afterMap)
	}
	if _, hasLegacy := afterMap["jetski.onboarding.lastLoginUsername"]; hasLegacy {
		t.Fatalf("expected legacy jetski.onboarding key deleted, got %+v", afterMap)
	}
	if afterMap["runInBackground"] != "true" {
		t.Fatalf("expected unrelated app_storage.json key preserved, got %+v", afterMap)
	}

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && dismissCalls.Load() == 0 {
		time.Sleep(15 * time.Millisecond)
	}
	if dismissCalls.Load() == 0 {
		t.Fatal("expected ReconcilePinnedAccount to trigger DismissOnboarding UIA fallback")
	}
	uiSyncMu.Lock()
	gotSync := append([]string(nil), uiSyncEmails...)
	uiSyncMu.Unlock()
	if len(gotSync) == 0 || gotSync[len(gotSync)-1] != "pinned.target@example.com" {
		t.Fatalf("expected OnUISync(pinned.target@example.com), got %v", gotSync)
	}
}

func TestWin32OnboardingBurstEvent_WakesWarmCSharpWatcherUnder80ms(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows-only Win32 Named Event -> C# EventWaitHandle test")
	}
	testEventName := "Local\\AGY_Onboarding_TestBurst_" + strconv.Itoa(os.Getpid()) + "_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Spawn warm PowerShell + compiled C# process that blocks up to 8s on EventWaitHandle,
	// signals READY by creating a temp marker file, and measures wakeup latency once Go calls signalNamedEventWin32!
	readyFile := filepath.Join(t.TempDir(), "ready.txt")
	ps := uiaSharedFunctions + "\n" +
		`$null = [AgyWin32Finder]::InvokeOnceDismiss($false)` + "\n" +
		`$ewh = New-Object System.Threading.EventWaitHandle($false, [System.Threading.EventResetMode]::AutoReset, '` + testEventName + `')` + "\n" +
		`[System.IO.File]::WriteAllText('` + strings.ReplaceAll(readyFile, `'`, `''`) + `', '1')` + "\n" +
		`$sw = [System.Diagnostics.Stopwatch]::StartNew()` + "\n" +
		`$woke = $ewh.WaitOne(8000)` + "\n" +
		`$waitMs = [int]$sw.ElapsedMilliseconds` + "\n" +
		`$ewh.Dispose()` + "\n" +
		`$scanSw = [System.Diagnostics.Stopwatch]::StartNew()` + "\n" +
		`$scanRes = [AgyWin32Finder]::InvokeOnceDismiss($true)` + "\n" +
		`$fastMs = [int]$scanSw.ElapsedMilliseconds` + "\n" +
		`$scanSw.Restart()` + "\n" +
		`$fullRes = [AgyWin32Finder]::InvokeOnceDismiss($false)` + "\n" +
		`$fullMs = [int]$scanSw.ElapsedMilliseconds` + "\n" +
		`Write-Output ("WOKE=" + $woke + " MS=" + $waitMs + " FAST_MS=" + $fastMs + " FULL_MS=" + $fullMs + " SCAN=" + ($scanRes + $fullRes))` + "\n"

	type resPair struct {
		out string
		err error
	}
	doneCh := make(chan resPair, 1)
	go func() {
		o, e := runHiddenDesktopPowerShellOutput(ctx, ps)
		doneCh <- resPair{out: o, err: e}
	}()

	// Wait for C# load + warm hub cache + ready marker
	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(readyFile); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := os.Stat(readyFile); err != nil {
		t.Fatalf("timed out waiting for warm C# watcher ready marker: %v", err)
	}
	time.Sleep(40 * time.Millisecond)

	sigStart := time.Now()
	if !signalNamedEventWin32(testEventName) {
		t.Fatalf("expected signalNamedEventWin32(%q) to succeed", testEventName)
	}

	res := <-doneCh
	wokeElapsed := time.Since(sigStart)
	if res.err != nil {
		t.Fatalf("warm C# watcher failed: %v (out=%q)", res.err, res.out)
	}
	if !strings.Contains(res.out, "WOKE=True") || !strings.Contains(res.out, "SCAN=") || strings.Contains(res.out, "SCAN=\r") || strings.HasSuffix(strings.TrimSpace(res.out), "SCAN=") {
		t.Fatalf("expected C# EventWaitHandle to wake and compiled InvokeOnceDismiss to return integer count, got %q", res.out)
	}
	// Verify post-signal portal-scoped scan + process teardown completes rapidly (no 1.8s #root full-tree stall!)
	if wokeElapsed > 450*time.Millisecond {
		t.Fatalf("expected sub-80ms scan + fast pipe teardown after signalNamedEventWin32, took %v (out=%q)", wokeElapsed, res.out)
	}
	for _, tok := range strings.Fields(res.out) {
		if strings.HasPrefix(tok, "FAST_MS=") {
			ms, convErr := strconv.Atoi(strings.TrimPrefix(tok, "FAST_MS="))
			if convErr != nil || ms > 80 {
				t.Fatalf("expected warm C# burst InvokeOnceDismiss($true) scan <= 80ms even with live Antigravity open, got %s (out=%q)", tok, res.out)
			}
		}
		if strings.HasPrefix(tok, "FULL_MS=") {
			ms, convErr := strconv.Atoi(strings.TrimPrefix(tok, "FULL_MS="))
			if convErr != nil || ms > 250 {
				t.Fatalf("expected warm C# InvokeOnceDismiss($false) scan <= 250ms (no 1.8s #root walk), got %s (out=%q)", tok, res.out)
			}
		}
	}
}

func TestCompiledCSharpUIA_DismissesRealChromiumOnboardingModalAndSkipsDecoyButton(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows-only real Chromium UIA dismissal test")
	}
	var edgeExe string
	for _, envName := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		if base := strings.TrimSpace(os.Getenv(envName)); base != "" {
			cand := filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe")
			if st, err := os.Stat(cand); err == nil && !st.IsDir() {
				edgeExe = cand
				break
			}
		}
	}
	if edgeExe == "" {
		t.Skip("msedge.exe not installed on host; skipping live Chromium UIA modal test")
	}

	localApp := strings.TrimSpace(os.Getenv("LOCALAPPDATA"))
	if localApp == "" {
		localApp = t.TempDir()
	}
	testDir := filepath.Join(localApp, "AGY-OAuth-Booster", "uia-test-"+strconv.FormatInt(time.Now().UnixNano(), 10))
	profDir := filepath.Join(testDir, "prof")
	if err := os.MkdirAll(profDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	defer func() {
		baseTag := filepath.Base(testDir)
		killPS := `Get-CimInstance Win32_Process -Filter "Name='msedge.exe'" | Where-Object { $_.CommandLine -like '*` + baseTag + `*' } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }`
		_ = exec.Command("powershell.exe", "-NoProfile", "-Command", killPS).Run()
		for i := 0; i < 10; i++ {
			if os.RemoveAll(testDir) == nil {
				break
			}
			time.Sleep(80 * time.Millisecond)
		}
	}()

	htmlPath := filepath.Join(testDir, "hub.html")
	htmlContent := `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>AGY Auto Switcher - AgyUiaVerify - Antigravity</title></head>
<body class="theme-standalone dark dark-theme theme-dark" style="min-height:100vh">
  <div id="root">
    <div class="chat-turn">
      <h2>One last thing before getting started…</h2>
      <p>A few things to know, and a couple settings to review.</p>
      <span>Optimized for you</span>
      <button id="decoy-btn" onclick="document.title='DECOY_CLICKED_BUG'">Continue</button>
    </div>
  </div>
  <script>
    setTimeout(function() {
      if (document.title.indexOf('DECOY') !== -1) return;
      var p = document.createElement('div');
      p.id = ':r_terms:';
      p.setAttribute('data-base-ui-portal', '');
      p.innerHTML = '<div role="dialog" tabindex="-1" class="agy-dialog">' +
        '<div tabindex="-1">' +
          '<div data-testid="post-onboarding-terms-body">' +
            '<h2>One last thing before getting started\u2026</h2>' +
            '<p>A few things to know, and a couple settings to review.</p>' +
            '<ul><li><span>Optimized for you</span><span>Customize your experience.</span></li></ul>' +
          '</div>' +
          '<div><button id="modal-cont" onclick="document.title=\'MODAL_DISMISSED_OK\'; p.remove();">Continue</button></div>' +
        '</div>' +
      '</div>';
      document.body.appendChild(p);
      document.title = 'AgyUiaModalReady - Antigravity';
    }, 2200);
  </script>
</body>
</html>`
	if err := os.WriteFile(htmlPath, []byte(htmlContent), 0o644); err != nil {
		t.Fatalf("WriteFile html: %v", err)
	}
	fileURI := "file:///" + strings.ReplaceAll(htmlPath, `\`, `/`)

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	edgeCmd := exec.CommandContext(ctx, edgeExe,
		"--inprivate",
		"--app="+fileURI,
		"--user-data-dir="+profDir,
		"--force-renderer-accessibility",
		"--disable-backgrounding-occluded-windows",
		"--window-position=-32000,-32000",
		"--window-size=900,700",
		"--no-first-run",
		"--no-default-browser-check",
	)
	if err := edgeCmd.Start(); err != nil {
		t.Fatalf("start isolated msedge: %v", err)
	}

	psVerify := uiaSharedFunctions + `
$decoySafe = $false
$modalDismissed = $false
for ($step = 1; $step -le 35; $step++) {
    $p = Get-Process msedge -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowTitle -like '*AgyUia*' -or $_.MainWindowTitle -like '*MODAL_DISMISSED_OK*' -or $_.MainWindowTitle -like '*DECOY_CLICKED_BUG*' } | Select-Object -First 1
    if ($null -ne $p -and $p.MainWindowHandle -ne 0) {
        $title = $p.MainWindowTitle
        if ($title -like '*DECOY_CLICKED_BUG*') {
            Write-Output 'RESULT=DECOY_CLICKED_BUG'
            exit 0
        }
        if ($title -like '*MODAL_DISMISSED_OK*') {
            $modalDismissed = $true
            break
        }
        if ($title -like '*AgyUiaVerify*') {
            $hitDecoy = [AgyWin32Finder]::InvokeOnceDismissOnWindow($p.MainWindowHandle, $false)
            if ($hitDecoy -eq 0) { $decoySafe = $true }
        }
        if ($title -like '*AgyUiaModalReady*') {
            $hitModal = [AgyWin32Finder]::InvokeOnceDismissOnWindow($p.MainWindowHandle, $true)
            if ($hitModal -eq 0) {
                $hitModal = [AgyWin32Finder]::InvokeOnceDismissOnWindow($p.MainWindowHandle, $false)
            }
        }
    }
    Start-Sleep -Milliseconds 250
}
Write-Output ("RESULT=OK DECOY_SAFE=" + $decoySafe + " DISMISSED=" + $modalDismissed)
`
	out, err := runHiddenDesktopPowerShellOutput(ctx, psVerify)
	if err != nil {
		t.Fatalf("UIA Chromium verification script failed: %v (out=%q)", err, out)
	}
	if strings.Contains(out, "DECOY_CLICKED_BUG") {
		t.Fatalf("compiled C# UIA falsely clicked non-modal decoy Continue button! out=%q", out)
	}
	if !strings.Contains(out, "DISMISSED=True") {
		t.Fatalf("expected compiled C# UIA to dismiss real Chromium onboarding modal, got %q", out)
	}
}

func TestExecuteSwitch_CapturesPreSwitchSnapshotBeforeHotSwapWhenAutoResumeEnabled(t *testing.T) {
	tmp := t.TempDir()
	store := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"cur@example.com", "next@example.com"} {
		if err := store.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29." + em,
			RefreshToken: "1//rt_" + em,
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         "PRO",
		}); err != nil {
			t.Fatal(err)
		}
	}
	cfgStore := NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qStore := NewQuotaStore(filepath.Join(tmp, "qlog"), "")

	var order []string
	var hotSwitchedTo string
	eng := NewEngine(EngineDeps{
		Store:          store,
		Config:         cfgStore,
		Quotas:         qStore,
		AppStoragePath: filepath.Join(tmp, "app_storage.json"),
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "cur@example.com", ActiveModelPool: "gemini"}
		},
		CapturePreSwitch: func(_ context.Context) int {
			order = append(order, "disk_snapshot_unexpected")
			return 2
		},
		CapturePreHotSwap: func(_ context.Context) {
			order = append(order, "hot_snapshot")
		},
		PreSwapLogoutLS: func(_ context.Context) {
			order = append(order, "pre_logout")
		},
		WriteCredentials: func(_ vault.StoredCredential) error {
			order = append(order, "write_cred")
			return nil
		},
		HotSwapLS: func(_ context.Context, targetEmail string) (string, bool, error) {
			order = append(order, "hot_swap")
			return targetEmail, true, nil
		},
		OnHotSwitched: func(targetEmail string) {
			hotSwitchedTo = targetEmail
		},
		DismissOnboarding: func(_ context.Context) (int, error) { return 0, nil },
	})

	res, err := eng.SwitchManual(context.Background(), "next@example.com")
	if err != nil {
		t.Fatalf("SwitchManual failed: %v", err)
	}
	if !res.HotSwapped || res.SnapshottedThreads != 0 {
		t.Fatalf("expected HotSwapped=true SnapshottedThreads=0, got %+v", res)
	}
	// Primary atomic HotSwap MUST NOT invoke PreSwapLogoutLS (AuthLogoutRPC) when direct WinCred hydration succeeds!
	if len(order) != 3 || order[0] != "hot_snapshot" || order[1] != "write_cred" || order[2] != "hot_swap" {
		t.Fatalf("expected atomic zero-logout order [hot_snapshot write_cred hot_swap], got order=%v", order)
	}
	if hotSwitchedTo != "next@example.com" {
		t.Fatalf("expected OnHotSwitched(next@example.com), got %q", hotSwitchedTo)
	}
}

func TestEngine_ZeroLogoutAtomicHotSwapFallsBackToPreSwapLogoutOnlyWhenDirectSyncDeclines(t *testing.T) {
	tmp := t.TempDir()
	store := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"cur@example.com", "next@example.com"} {
		if err := store.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "at-" + em,
			RefreshToken: "rt-" + em,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         "PRO",
		}); err != nil {
			t.Fatal(err)
		}
	}
	cfgStore := NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qStore := NewQuotaStore(filepath.Join(tmp, "qlog"), "")

	var order []string
	attempts := 0
	eng := NewEngine(EngineDeps{
		Store:          store,
		Config:         cfgStore,
		Quotas:         qStore,
		AppStoragePath: filepath.Join(tmp, "app_storage.json"),
		QueryActiveSummary: func() *idlegate.UserQuotaCreditsSummary {
			return &idlegate.UserQuotaCreditsSummary{Email: "cur@example.com", ActiveModelPool: "gemini"}
		},
		PreSwapLogoutLS: func(_ context.Context) {
			order = append(order, "fallback_logout")
		},
		WriteCredentials: func(_ vault.StoredCredential) error {
			order = append(order, "write_cred")
			return nil
		},
		HotSwapLS: func(_ context.Context, targetEmail string) (string, bool, error) {
			attempts++
			order = append(order, "hot_swap_"+strconv.Itoa(attempts))
			if attempts == 1 {
				return "", false, nil
			}
			return targetEmail, true, nil
		},
		RecycleLS: func(_ context.Context, targetEmail string) (string, error) {
			t.Fatalf("RecycleLS must not run when fallback logout+HotSwap succeeds")
			return targetEmail, nil
		},
		DismissOnboarding: func(_ context.Context) (int, error) { return 0, nil },
	})

	res, err := eng.SwitchManual(context.Background(), "next@example.com")
	if err != nil {
		t.Fatalf("SwitchManual failed: %v", err)
	}
	if !res.HotSwapped {
		t.Fatalf("expected HotSwapped=true after fallback logout+retry, got %+v", res)
	}
	want := []string{"write_cred", "hot_swap_1", "fallback_logout", "write_cred", "hot_swap_2"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("expected fallback order %v, got %v", want, order)
	}
}



