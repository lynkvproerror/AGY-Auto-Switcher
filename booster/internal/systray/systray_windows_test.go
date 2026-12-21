//go:build windows

package systray

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestWin32StructLayouts_64BitABI(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) == 8 {
		var nid notifyIconDataW
		if got := unsafe.Sizeof(nid); got != 976 {
			t.Fatalf("NOTIFYICONDATAW size on 64-bit Windows must be 976, got %d", got)
		}
		if off := unsafe.Offsetof(nid.HWnd); off != 8 {
			t.Fatalf("NOTIFYICONDATAW.HWnd offset must be 8, got %d", off)
		}
		if off := unsafe.Offsetof(nid.HIcon); off != 32 {
			t.Fatalf("NOTIFYICONDATAW.HIcon offset must be 32, got %d", off)
		}
		if off := unsafe.Offsetof(nid.SzTip); off != 40 {
			t.Fatalf("NOTIFYICONDATAW.SzTip offset must be 40, got %d", off)
		}
		if off := unsafe.Offsetof(nid.GuidItem); off != 952 {
			t.Fatalf("NOTIFYICONDATAW.GuidItem offset must be 952, got %d", off)
		}
		if off := unsafe.Offsetof(nid.HBalloonIcon); off != 968 {
			t.Fatalf("NOTIFYICONDATAW.HBalloonIcon offset must be 968, got %d", off)
		}
		if got := unsafe.Sizeof(winMsg{}); got != 48 {
			t.Fatalf("MSG size on 64-bit Windows must be 48, got %d", got)
		}
		if got := unsafe.Sizeof(wndClassExW{}); got != 80 {
			t.Fatalf("WNDCLASSEXW size on 64-bit Windows must be 80, got %d", got)
		}
	}
}

func createDummyTargetWindow(t *testing.T, title string) (uintptr, func()) {
	t.Helper()
	readyCh := make(chan uintptr, 1)
	doneCh := make(chan struct{})

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(doneCh)

		clsName, _ := syscall.UTF16PtrFromString("STATIC")
		winTitle, _ := syscall.UTF16PtrFromString(title)
		// WS_OVERLAPPEDWINDOW without WS_VISIBLE initially, then ShowWindow(SW_SHOWNOACTIVATE) so we don't steal user focus during go test!
		hwnd, _, _ := procCreateWindowExW.Call(
			uintptr(wsExToolWindow),
			uintptr(unsafe.Pointer(clsName)),
			uintptr(unsafe.Pointer(winTitle)),
			uintptr(wsOverlappedWindow),
			0, 0, 120, 80,
			0, 0, 0, 0,
		)
		if hwnd == 0 {
			readyCh <- 0
			return
		}
		_, _, _ = procShowWindow.Call(hwnd, swShowNoActivate)
		readyCh <- hwnd

		var m winMsg
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			if m.Message == wmClose {
				_, _, _ = procDestroyWindow.Call(hwnd)
				break
			}
			_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()

	hwnd := <-readyCh
	if hwnd == 0 {
		t.Fatal("failed to create dummy target window")
	}
	cleanup := func() {
		if isWindowValid(hwnd) {
			_, _, _ = procPostMessageW.Call(hwnd, wmClose, 0, 0)
		}
		select {
		case <-doneCh:
		case <-time.After(2 * time.Second):
		}
	}
	return hwnd, cleanup
}

func TestWin32TrayLifecycle_LeftClickToggle_DoubleClickDebounce_AndRealWindowControl(t *testing.T) {
	uniqueTitle := fmt.Sprintf("AGY_Systray_UnitTest_Target_%d", time.Now().UnixNano())
	targetHWND, cleanupWin := createDummyTargetWindow(t, uniqueTitle)
	defer cleanupWin()

	var launchCount atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mgr := New(Config{
		Tooltip: "AGY Auto Switcher Test Tray",
		UIURL:   "http://127.0.0.1:18990",
		WindowMatcher: func(title, className string) bool {
			return title == uniqueTitle
		},
		OpenAppWindow: func(url string) error {
			launchCount.Add(1)
			return nil
		},
		StateProvider: func() MenuState {
			return MenuState{
				ActiveEmail:       "tester@example.com",
				AutoSwitchEnabled: true,
				AutostartEnabled:  true,
			}
		},
	})

	if err := mgr.Start(ctx); err != nil {
		t.Fatalf("mgr.Start failed: %v", err)
	}
	defer mgr.Close()

	st := mgr.Status()
	if !st.Supported || !st.Running || !st.WindowExists || !st.WindowVisible {
		t.Fatalf("expected running tray + visible target window, got %+v", st)
	}
	trayHWND := mgr.HWND()
	if trayHWND == 0 {
		t.Fatal("expected non-zero tray HWND")
	}
	if !allowTrayUIPIMessages(trayHWND) {
		t.Fatal("expected ChangeWindowMessageFilterEx(MSGFLT_ALLOW) to succeed on tray HWND for High-IL UIPI Explorer compatibility")
	}

	// 1. Single left-click while visible -> hides target window to tray!
	_, _, _ = procSendMessageW.Call(trayHWND, wmTrayCallback, trayIconUID, wmLButtonUp)
	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) && mgr.Status().WindowVisible {
		time.Sleep(15 * time.Millisecond)
	}
	if mgr.Status().WindowVisible {
		t.Fatal("expected first tray left-click to hide visible window")
	}

	// Wait past single-click debounce window
	time.Sleep(380 * time.Millisecond)

	// 2. Next single left-click while hidden -> restores/shows existing hidden window WITHOUT launching duplicate process!
	_, _, _ = procSendMessageW.Call(trayHWND, wmTrayCallback, trayIconUID, wmLButtonUp)
	deadline = time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) && !mgr.Status().WindowVisible {
		time.Sleep(15 * time.Millisecond)
	}
	if !mgr.Status().WindowVisible {
		t.Fatal("expected second tray left-click to unhide window")
	}
	if got := launchCount.Load(); got != 0 {
		t.Fatalf("expected 0 duplicate browser launches when unhiding existing window, got %d", got)
	}

	// 3. Minimized window -> ToggleWindow MUST restore it (not hide it!)
	_, _, _ = procShowWindow.Call(targetHWND, swMinimize)
	time.Sleep(40 * time.Millisecond)
	vis, err := mgr.ToggleWindow()
	if err != nil || !vis {
		t.Fatalf("expected ToggleWindow on minimized window to restore it (vis=true), got vis=%v err=%v", vis, err)
	}
	if isWindowMinimized(targetHWND) {
		t.Fatal("expected minimized window to be restored out of iconic state")
	}

	// 4. Fast double-click sequence (WM_LBUTTONUP -> WM_LBUTTONDBLCLK -> WM_LBUTTONUP) while hidden MUST end up VISIBLE!
	if _, err := mgr.HideWindow(); err != nil {
		t.Fatalf("HideWindow failed: %v", err)
	}
	time.Sleep(380 * time.Millisecond)
	_, _, _ = procSendMessageW.Call(trayHWND, wmTrayCallback, trayIconUID, wmLButtonUp)
	_, _, _ = procSendMessageW.Call(trayHWND, wmTrayCallback, trayIconUID, wmLButtonDblClk)
	_, _, _ = procSendMessageW.Call(trayHWND, wmTrayCallback, trayIconUID, wmLButtonUp)
	time.Sleep(120 * time.Millisecond)
	if !mgr.Status().WindowVisible {
		t.Fatal("expected fast double-click sequence to leave window VISIBLE without re-hiding")
	}

	// 5. Simulate Explorer restart (TaskbarCreated broadcast) + Tooltip update
	if tbMsg := mgr.TaskbarCreatedMsg(); tbMsg != 0 {
		_, _, _ = procSendMessageW.Call(trayHWND, uintptr(tbMsg), 0, 0)
	}
	mgr.UpdateTooltip("AGY Auto Switcher • Đã đồng bộ khay Taskbar")

	// 6. Hide window and call Close() twice -> hidden app window is closed cleanly (no invisible orphan) and Close is idempotent!
	_, _ = mgr.HideWindow()
	if err := mgr.Close(); err != nil {
		t.Fatalf("first Close failed: %v", err)
	}
	if err := mgr.Close(); err != nil {
		t.Fatalf("second Close (idempotency) failed: %v", err)
	}
	if mgr.Status().Running {
		t.Fatal("expected Running=false after Close")
	}
	deadline = time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) && isWindowValid(targetHWND) {
		time.Sleep(20 * time.Millisecond)
	}
	if isWindowValid(targetHWND) {
		t.Fatal("expected hidden app window to receive WM_CLOSE when tray manager closes so no invisible window leaks")
	}
}

func TestWin32MenuCommandDispatch_ActionsAndQuit(t *testing.T) {
	uniqueTitle := fmt.Sprintf("AGY_Systray_MenuQuit_Target_%d", time.Now().UnixNano())
	targetHWND, cleanupWin := createDummyTargetWindow(t, uniqueTitle)
	defer cleanupWin()

	var (
		autoSwitchToggled atomic.Bool
		autostartToggled  atomic.Bool
		quotasRefreshed   atomic.Bool
		browserOpened     atomic.Bool
		quitCalled        atomic.Bool
	)

	mgr := New(Config{
		Tooltip: "AGY Menu Test",
		UIURL:   "http://127.0.0.1:18990",
		WindowMatcher: func(title, _ string) bool {
			return title == uniqueTitle
		},
		OpenBrowserTab: func(u string) error {
			if u == "http://127.0.0.1:18990" {
				browserOpened.Store(true)
			}
			return nil
		},
		StateProvider: func() MenuState {
			return MenuState{
				ActiveEmail:       "menu@example.com",
				AutoSwitchEnabled: autoSwitchToggled.Load(),
			}
		},
		OnToggleAutoSwitch: func() (bool, error) {
			next := !autoSwitchToggled.Load()
			autoSwitchToggled.Store(next)
			return next, nil
		},
		OnToggleAutostart: func() (bool, error) {
			next := !autostartToggled.Load()
			autostartToggled.Store(next)
			return next, nil
		},
		OnRefreshQuotas: func() {
			quotasRefreshed.Store(true)
		},
		OnQuit: func() {
			quitCalled.Store(true)
		},
	})

	if err := mgr.Start(context.Background()); err != nil {
		t.Fatalf("mgr.Start failed: %v", err)
	}
	defer mgr.Close()

	mgr.dispatchMenuCommand(cmdHideWindow)
	if mgr.Status().WindowVisible {
		t.Fatal("expected cmdHideWindow to hide target window")
	}
	mgr.dispatchMenuCommand(cmdShowWindow)
	if !mgr.Status().WindowVisible {
		t.Fatal("expected cmdShowWindow to show target window")
	}
	mgr.dispatchMenuCommand(cmdToggleAutoSwitch)
	mgr.dispatchMenuCommand(cmdToggleAutostart)
	mgr.dispatchMenuCommand(cmdRefreshQuotas)
	mgr.dispatchMenuCommand(cmdOpenBrowserTab)

	if !autoSwitchToggled.Load() || !autostartToggled.Load() || !quotasRefreshed.Load() || !browserOpened.Load() {
		t.Fatalf("expected all menu callbacks to fire: auto=%v start=%v refresh=%v browser=%v",
			autoSwitchToggled.Load(), autostartToggled.Load(), quotasRefreshed.Load(), browserOpened.Load())
	}

	// cmdQuitApp must close EVEN a currently visible app window, invoke OnQuit, and shut down the tray icon!
	mgr.dispatchMenuCommand(cmdQuitApp)
	if !quitCalled.Load() {
		t.Fatal("expected OnQuit callback on cmdQuitApp")
	}
	if mgr.Status().Running {
		t.Fatal("expected tray Running=false after cmdQuitApp")
	}
	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) && isWindowValid(targetHWND) {
		time.Sleep(20 * time.Millisecond)
	}
	if isWindowValid(targetHWND) {
		t.Fatal("expected visible app window to close cleanly on explicit cmdQuitApp")
	}
}

func TestWin32ExternalWMClose_GracefullyQuitsDaemonAndCleansHiddenOrphan(t *testing.T) {
	uniqueTitle := fmt.Sprintf("AGY_Systray_WMClose_Target_%d", time.Now().UnixNano())
	targetHWND, cleanupWin := createDummyTargetWindow(t, uniqueTitle)
	defer cleanupWin()

	quitCh := make(chan struct{}, 1)
	mgr := New(Config{
		Tooltip: "AGY External WM_CLOSE Test",
		UIURL:   "http://127.0.0.1:18990",
		WindowMatcher: func(title, _ string) bool {
			return title == uniqueTitle
		},
		OnQuit: func() {
			select {
			case quitCh <- struct{}{}:
			default:
			}
		},
	})
	if err := mgr.Start(context.Background()); err != nil {
		t.Fatalf("mgr.Start failed: %v", err)
	}
	defer mgr.Close()

	trayHWND := mgr.HWND()
	if trayHWND == 0 {
		t.Fatal("expected non-zero tray HWND")
	}
	if !allowTrayUIPIMessages(trayHWND) {
		t.Fatal("expected ChangeWindowMessageFilterEx(MSGFLT_ALLOW) to succeed on tray HWND for High-IL UIPI Explorer compatibility")
	}

	// Verify WM_QUERYENDSESSION returns TRUE (1) so Windows shutdown is never blocked
	if r, _, _ := procSendMessageW.Call(trayHWND, wmQueryEndSession, 0, 0); r != 1 {
		t.Fatalf("expected WM_QUERYENDSESSION to return 1, got %d", r)
	}

	// Hide app window to tray (SW_HIDE), then post external WM_CLOSE (as taskkill without /F does)
	if _, err := mgr.HideWindow(); err != nil {
		t.Fatalf("HideWindow failed: %v", err)
	}
	_, _, _ = procPostMessageW.Call(trayHWND, wmClose, 0, 0)

	select {
	case <-quitCh:
	case <-time.After(2 * time.Second):
		t.Fatal("expected external WM_CLOSE on tray HWND to trigger OnQuit callback so daemon does not become headless zombie")
	}

	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) && (mgr.Status().Running || isWindowValid(targetHWND)) {
		time.Sleep(20 * time.Millisecond)
	}
	if mgr.Status().Running {
		t.Fatal("expected tray Running=false after external WM_CLOSE")
	}
	if isWindowValid(targetHWND) {
		t.Fatal("expected hidden SW_HIDE app window to close on external WM_CLOSE so no invisible window leaks")
	}
}

func TestGetWindowTextAndStatus_NeverBlocksOnHungCrossProcessTopLevelWindow(t *testing.T) {
	// Spawn a separate process that creates a top-level HWND and immediately freezes its UI thread without pumping messages.
	psScript := `Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class HungWin { [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern IntPtr CreateWindowExW(int ex, string cls, string title, int style, int x, int y, int w, int h, IntPtr p, IntPtr m, IntPtr i, IntPtr l); }'; $h = [HungWin]::CreateWindowExW(0, 'STATIC', 'AGY_HUNG_FOREIGN_WINDOW_TEST', 0x10CF0000, 0, 0, 120, 60, [IntPtr]::Zero, [IntPtr]::Zero, [IntPtr]::Zero, [IntPtr]::Zero); Write-Output $h.ToInt64(); [Console]::Out.Flush(); Start-Sleep -Seconds 15`
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", psScript)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Skipf("powershell unavailable: %v", err)
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
		}
	}()

	var hwndInt int64
	if _, err := fmt.Fscan(stdout, &hwndInt); err != nil || hwndInt == 0 {
		t.Fatalf("failed reading hung child HWND: err=%v hwnd=%d", err, hwndInt)
	}
	hungHWND := uintptr(hwndInt)

	// Wait slightly so Windows marks the non-pumping cross-process UI thread hung, then verify getWindowText & Status() return in <250ms!
	time.Sleep(250 * time.Millisecond)
	t0 := time.Now()
	gotTitle := getWindowTextNonBlocking(hungHWND)
	elapsed := time.Since(t0)
	if elapsed > 300*time.Millisecond {
		t.Fatalf("getWindowTextNonBlocking blocked for %v on hung cross-process HWND", elapsed)
	}
	if !strings.Contains(gotTitle, "AGY_HUNG_FOREIGN_WINDOW_TEST") {
		t.Fatalf("expected kernel window title read via InternalGetWindowText, got %q", gotTitle)
	}
}

// TestGetWindowTextAndFindWindow_NeverDeadlocksOnEmptyTitleNonPumpingWindowBefore5sHungFlag reproduces the exact
// Windows 11 WorkerW production deadlock: a foreign top-level window has an EMPTY title (InternalGetWindowText == 0)
// and immediately freezes its thread WITHOUT pumping messages (< 5s, so Windows IsHungAppWindow STILL returns FALSE!).
// Previously, getWindowTextNonBlocking fell through to synchronous GetWindowTextLengthW -> cross-process WM_GETTEXTLENGTH,
// deadlocking winMu, /api/systray/status, /api/status, and the tray icon message loop forever!
// TestHideShowToggleAndStatus_NeverDeadlocksOnFrozenTargetWindow reproduces the exact live port-18990 freeze where
// the target Control Center window freezes its UI thread (before IsHungAppWindow turns true) while HideWindow / ShowWindow
// holds winMu: synchronous ShowWindow / SetWindowPos deadlocked winMu, permanently freezing Status() (/api/status & /api/systray/status)!
func TestHideShowToggleAndStatus_NeverDeadlocksOnFrozenTargetWindow(t *testing.T) {
	uniqueTitle := fmt.Sprintf("AGY_Frozen_Target_%d", time.Now().UnixNano())
	psScript := fmt.Sprintf(`Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public class FrozenTargetWin { [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern IntPtr CreateWindowExW(int ex, string cls, string title, int style, int x, int y, int w, int h, IntPtr p, IntPtr m, IntPtr i, IntPtr l); }'; $h = [FrozenTargetWin]::CreateWindowExW(0, 'STATIC', '%s', 0x10CF0000, 0, 0, 140, 80, [IntPtr]::Zero, [IntPtr]::Zero, [IntPtr]::Zero, [IntPtr]::Zero); Write-Output $h.ToInt64(); [Console]::Out.Flush(); Start-Sleep -Seconds 15`, uniqueTitle)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", psScript)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Skipf("powershell unavailable: %v", err)
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
		}
	}()

	var hwndInt int64
	if _, err := fmt.Fscan(stdout, &hwndInt); err != nil || hwndInt == 0 {
		t.Fatalf("failed reading frozen target HWND: err=%v hwnd=%d", err, hwndInt)
	}

	mgr := New(Config{
		Tooltip: "AGY Frozen Target Test",
		UIURL:   "http://127.0.0.1:18990",
		WindowMatcher: func(title, _ string) bool {
			return strings.TrimSpace(title) == uniqueTitle
		},
	})

	doneCh := make(chan struct{})
	go func() {
		_, _ = mgr.HideWindow()
		_, _ = mgr.ShowWindow()
		_ = mgr.Status()
		close(doneCh)
	}()

	select {
	case <-doneCh:
	case <-time.After(450 * time.Millisecond):
		t.Fatal("CRITICAL DEADLOCK: HideWindow / ShowWindow / Status blocked >450ms on frozen cross-process target HWND (reproducing port 18990 /api/status hang)!")
	}

	// 2. Also verify Status() NEVER blocks on winMu even when another goroutine holds winMu (e.g. during window launch or Win32 focus transfer)!
	mgr.winMu.Lock()
	statusCh := make(chan Status, 1)
	go func() {
		statusCh <- mgr.Status()
	}()
	select {
	case st := <-statusCh:
		mgr.winMu.Unlock()
		if !st.Supported {
			t.Fatalf("expected Supported=true while winMu contended, got %+v", st)
		}
	case <-time.After(150 * time.Millisecond):
		mgr.winMu.Unlock()
		t.Fatal("CRITICAL DEADLOCK: Manager.Status() blocked >150ms waiting on contended winMu (would wedge /api/systray/status and /api/status)!")
	}
}

