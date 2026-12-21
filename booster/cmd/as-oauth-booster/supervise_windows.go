//go:build windows

package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"as-oauth-booster/internal/autostart"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/lifecycle"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/watchdog"
)

const (
	createNewProcessGroup          = 0x00000200
	detachedProcess                = 0x00000008
	createBreakawayFromJob         = 0x01000000
	createNoWindowWd               = 0x08000000
	th32csSnapProcessWd            = 0x00000002
	processTerminateWd             = 0x0001
	processSyncWd                  = 0x00100000
	defaultWatchdogPollInterval    = 350 * time.Millisecond
	defaultWatchdogDeadConfirms    = 2
	defaultWatchdogMinBackoff      = 400 * time.Millisecond
	defaultWedgedTCPProbeThreshold = 85 // ~30s total wedged-socket tolerance at 350ms probes
	defaultWedgedHTTPProbeEvery    = 8  // probe HTTP /api/status every ~2.8s while checking kernel mutex every 350ms
	defaultWedgedHTTPMaxFailures   = 10 // ~28s sustained HTTP /api/status hang triggers automatic wedged-daemon recycle
)

var (
	kernel32Wd                     = syscall.NewLazyDLL("kernel32.dll")
	procCreateToolhelp32SnapshotWd = kernel32Wd.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstWWd          = kernel32Wd.NewProc("Process32FirstW")
	procProcess32NextWWd           = kernel32Wd.NewProc("Process32NextW")
	procOpenProcessWd              = kernel32Wd.NewProc("OpenProcess")
	procTerminateProcessWd         = kernel32Wd.NewProc("TerminateProcess")
	procWaitForSingleObjectWd      = kernel32Wd.NewProc("WaitForSingleObject")
	procCloseHandleWd              = kernel32Wd.NewProc("CloseHandle")
)

type wdProcessEntry32W struct {
	Size            uint32
	CntUsage        uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	CntThreads      uint32
	ParentProcessID uint32
	PriClassBase    int32
	Flags           uint32
	ExeFile         [260]uint16
}

func lifecycleLogsDir(repoRoot string) string {
	root := strings.TrimSpace(repoRoot)
	if root == "" {
		if exe, err := os.Executable(); err == nil {
			root = filepath.Dir(exe)
		}
	}
	return filepath.Join(root, "logs")
}

// daemonRelaunchArgs are the args the watchdog uses to resurrect the daemon (same as the Startup launcher).
func daemonRelaunchArgs(repoRoot string, port int) []string {
	args := []string{"--production", "--no-browser"}
	if port > 0 {
		args = append(args, "--port", strconv.Itoa(port))
	}
	if strings.TrimSpace(repoRoot) != "" {
		args = append(args, "--repo", repoRoot)
	}
	return args
}

func watchdogArgs(repoRoot string, port int) []string {
	args := []string{"--watchdog"}
	if port > 0 {
		args = append(args, "--port", strconv.Itoa(port))
	}
	if strings.TrimSpace(repoRoot) != "" {
		args = append(args, "--repo", repoRoot)
	}
	return args
}

// listenDaemonTCP binds the requested local TCP port, retrying up to maxWait so a dying predecessor
// releasing port 18990 never forces an ephemeral port fallback that would leave 127.0.0.1:18990 dead.
func listenDaemonTCP(port int, maxWait time.Duration) (net.Listener, error) {
	if port <= 0 {
		return net.Listen("tcp", "127.0.0.1:0")
	}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	deadline := time.Now().Add(maxWait)
	for {
		ln, err := net.Listen("tcp", addr)
		if err == nil {
			return ln, nil
		}
		if time.Now().After(deadline) {
			return nil, err
		}
		time.Sleep(80 * time.Millisecond)
	}
}

func probeLocalTCPPort(port int, timeout time.Duration) bool {
	if port <= 0 {
		return true
	}
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func shouldRunWedgedHTTPProbe(probeTick int) bool {
	return probeTick > 0 && probeTick%defaultWedgedHTTPProbeEvery == 0
}

func probeLocalDaemonHTTP(port int, timeout time.Duration) bool {
	if port <= 0 {
		return true
	}
	tr := &http.Transport{DisableKeepAlives: true}
	defer tr.CloseIdleConnections()
	client := &http.Client{
		Transport: tr,
		Timeout:   timeout,
	}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/api/status", port))
	if err != nil {
		return false
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func terminateWedgedPeerProcesses(selfExe string, selfPID uint32) int {
	targetBase := filepath.Base(strings.TrimSpace(selfExe))
	if targetBase == "" || targetBase == "." {
		targetBase = "AGY-OAuth-Booster.exe"
	}
	snap, _, _ := procCreateToolhelp32SnapshotWd.Call(uintptr(th32csSnapProcessWd), 0)
	if snap == 0 || snap == ^uintptr(0) {
		return 0
	}
	defer procCloseHandleWd.Call(snap)

	var entry wdProcessEntry32W
	entry.Size = uint32(unsafe.Sizeof(entry))
	ret, _, _ := procProcess32FirstWWd.Call(snap, uintptr(unsafe.Pointer(&entry)))
	if ret == 0 {
		return 0
	}
	killed := 0
	for {
		exe := syscall.UTF16ToString(entry.ExeFile[:])
		pid := entry.ProcessID
		if pid != 0 && pid != selfPID && strings.EqualFold(exe, targetBase) {
			hProc, _, _ := procOpenProcessWd.Call(processTerminateWd|processSyncWd, 0, uintptr(pid))
			if hProc != 0 {
				ok, _, _ := procTerminateProcessWd.Call(hProc, 1)
				if ok != 0 {
					_, _, _ = procWaitForSingleObjectWd.Call(hProc, 1500)
					killed++
				}
				_, _, _ = procCloseHandleWd.Call(hProc)
			}
		}
		entry.Size = uint32(unsafe.Sizeof(entry))
		nxt, _, _ := procProcess32NextWWd.Call(snap, uintptr(unsafe.Pointer(&entry)))
		if nxt == 0 {
			break
		}
	}
	return killed
}

// spawnDetached starts exe fully detached (no console, own process group, outside the parent's job when allowed)
// so the child survives the parent being force-killed.
func spawnDetached(exe string, args []string, dir string) (int, error) {
	start := func(flags uint32) (int, error) {
		cmd := exec.Command(exe, args...)
		if strings.TrimSpace(dir) != "" {
			cmd.Dir = dir
		}
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: flags}
		if err := cmd.Start(); err != nil {
			return 0, err
		}
		pid := cmd.Process.Pid
		_ = cmd.Process.Release()
		return pid, nil
	}
	base := uint32(detachedProcess | createNewProcessGroup)
	if pid, err := start(base | createBreakawayFromJob); err == nil {
		return pid, nil
	}
	return start(base)
}

// ensureWatchdogRunning spawns the crash-recovery watchdog if none holds its singleton mutex.
func ensureWatchdogRunning(selfExe, repoRoot string, port int, lg *lifecycle.Logger) {
	if strings.TrimSpace(selfExe) == "" || idlegate.SingletonMutexExists(idlegate.DefaultWatchdogMutexName()) {
		return
	}
	pid, err := spawnDetached(selfExe, watchdogArgs(repoRoot, port), repoRoot)
	if err != nil {
		lg.Logf("watchdog spawn failed: %v", err)
		return
	}
	lg.Logf("watchdog spawned pid=%d", pid)
}

// superviseWatchdog keeps the watchdog alive from inside the daemon (mutual supervision, AC-3).
func superviseWatchdog(ctx context.Context, selfExe, repoRoot string, port int, lg *lifecycle.Logger, every time.Duration) {
	ensureWatchdogRunning(selfExe, repoRoot, port, lg)
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			ensureWatchdogRunning(selfExe, repoRoot, port, lg)
		}
	}
}

func ensureDaemonAndWatchdogWith(
	selfExe, repoRoot string,
	port int,
	logsDir string,
	daemonAlive func() bool,
	watchdogAlive func() bool,
	spawner func(exe string, args []string, dir string) (int, error),
) {
	if strings.TrimSpace(selfExe) == "" || lifecycle.UserQuitRequested(logsDir) {
		return
	}
	lg := lifecycle.New(logsDir, "watchdog-ensure")
	if !daemonAlive() {
		if pid, err := spawner(selfExe, daemonRelaunchArgs(repoRoot, port), repoRoot); err == nil {
			lg.Logf("resurrected missing daemon pid=%d", pid)
		} else {
			lg.Logf("failed to resurrect daemon: %v", err)
		}
	}
	if !watchdogAlive() {
		if pid, err := spawner(selfExe, watchdogArgs(repoRoot, port), repoRoot); err == nil {
			lg.Logf("resurrected missing watchdog pid=%d", pid)
		} else {
			lg.Logf("failed to resurrect watchdog: %v", err)
		}
	}
}

// runWatchdogEnsureOnce performs a <5ms check invoked every minute by Windows Task Scheduler to guarantee
// recovery even if both daemon and persistent watchdog were terminated simultaneously.
func runWatchdogEnsureOnce(selfExe, repoRoot string, port int) {
	logsDir := lifecycleLogsDir(repoRoot)
	ensureDaemonAndWatchdogWith(
		selfExe,
		repoRoot,
		port,
		logsDir,
		func() bool { return idlegate.SingletonMutexExists(idlegate.DefaultBoosterSingletonMutexName()) },
		func() bool { return idlegate.SingletonMutexExists(idlegate.DefaultWatchdogMutexName()) },
		spawnDetached,
	)
}

// runWatchdogMode is the body of `AGY-OAuth-Booster.exe --watchdog`.
func runWatchdogMode(selfExe, repoRoot string, port int) {
	logsDir := lifecycleLogsDir(repoRoot)
	lg := lifecycle.New(logsDir, "watchdog")
	lock, already, err := idlegate.AcquireSingletonMutex(idlegate.DefaultWatchdogMutexName())
	if err != nil || already {
		return
	}
	defer func() { _ = lock.Close() }()
	if f, cErr := lg.InstallCrashOutput(); cErr == nil {
		defer f.Close()
	}
	lg.Logf("watchdog start exe=%q repo=%q port=%d integrityRID=0x%x", selfExe, repoRoot, port, switcher.CurrentProcessIntegrityRID())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case s := <-sigCh:
			lg.Logf("watchdog received signal %v", s)
			cancel()
		case <-ctx.Done():
		}
	}()

	daemonMutex := idlegate.DefaultBoosterSingletonMutexName()
	selfPID := uint32(os.Getpid())
	httpUnreachableStreak := 0
	probeTick := 0
	res := watchdog.Run(ctx, watchdog.Config{
		Interval:     defaultWatchdogPollInterval,
		DeadConfirms: defaultWatchdogDeadConfirms,
		MinBackoff:   defaultWatchdogMinBackoff,
		MaxBackoff:   60 * time.Second,
		HealthyReset: 120 * time.Second,
		DaemonAlive: func() bool {
			if !idlegate.SingletonMutexExists(daemonMutex) {
				httpUnreachableStreak = 0
				probeTick = 0
				return false
			}
			if port > 0 {
				probeTick++
				if shouldRunWedgedHTTPProbe(probeTick) {
					if probeLocalDaemonHTTP(port, 4500*time.Millisecond) {
						httpUnreachableStreak = 0
						return true
					}
					httpUnreachableStreak++
					if httpUnreachableStreak >= defaultWedgedHTTPMaxFailures {
						killed := terminateWedgedPeerProcesses(selfExe, selfPID)
						lg.Logf("daemon mutex held but HTTP http://127.0.0.1:%d/api/status hung for %d probes -> terminated %d wedged process(es)", port, httpUnreachableStreak, killed)
						httpUnreachableStreak = 0
						return false
					}
				}
			}
			return true
		},
		UserQuit: func() bool { return lifecycle.UserQuitRequested(logsDir) },
		Launch: func() error {
			httpUnreachableStreak = 0
			probeTick = 0
			pid, lErr := spawnDetached(selfExe, daemonRelaunchArgs(repoRoot, port), repoRoot)
			if lErr == nil {
				lg.Logf("daemon relaunched pid=%d", pid)
			}
			return lErr
		},
		OnEvent: func(msg string) { lg.Logf("%s", msg) },
	})
	lg.Logf("watchdog exit: %s", res)
}

// runRestartDaemonCommand recycles a running (or wedged) AGY Auto Switcher daemon + watchdog on port without
// writing a user-quit marker or detaching Antigravity's Per-Step Proxy, auto-elevating via RelaunchSelfElevated
// when the caller is Medium-IL and the target daemon runs at High-IL (0x3000).
func runRestartDaemonCommand(selfExe, repoRoot string, port int, alreadyElevated bool) error {
	if port <= 0 {
		port = 18990
	}
	logsDir := lifecycleLogsDir(repoRoot)
	_ = lifecycle.ClearUserQuit(logsDir)

	if !alreadyElevated {
		tr := &http.Transport{DisableKeepAlives: true}
		client := &http.Client{Transport: tr, Timeout: 1200 * time.Millisecond}
		resp, err := client.Post(fmt.Sprintf("http://127.0.0.1:%d/api/daemon/restart", port), "application/json", strings.NewReader("{}"))
		tr.CloseIdleConnections()
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				deadline := time.Now().Add(8 * time.Second)
				time.Sleep(450 * time.Millisecond)
				for time.Now().Before(deadline) {
					if probeLocalDaemonHTTP(port, 2000*time.Millisecond) {
						return nil
					}
					time.Sleep(150 * time.Millisecond)
				}
			}
		}
	}

	selfPID := uint32(os.Getpid())
	killed := terminateWedgedPeerProcesses(selfExe, selfPID)
	daemonStillHeld := idlegate.SingletonMutexExists(idlegate.DefaultBoosterSingletonMutexName())
	if killed == 0 && daemonStillHeld && !alreadyElevated && switcher.CurrentProcessIntegrityRID() < switcher.IntegrityRIDHigh {
		args := []string{"--restart", "--elevated-relaunch", "--port", strconv.Itoa(port)}
		if strings.TrimSpace(repoRoot) != "" {
			args = append(args, "--repo", repoRoot)
		}
		if err := switcher.RelaunchSelfElevated(selfExe, args, repoRoot); err != nil {
			return fmt.Errorf("cannot elevate to restart High-IL daemon: %w", err)
		}
		deadline := time.Now().Add(12 * time.Second)
		time.Sleep(900 * time.Millisecond)
		for time.Now().Before(deadline) {
			if probeLocalDaemonHTTP(port, 2000*time.Millisecond) {
				return nil
			}
			time.Sleep(200 * time.Millisecond)
		}
		return fmt.Errorf("elevated restart did not bring http://127.0.0.1:%d/api/status healthy within 12s", port)
	}

	waitRelease := time.Now().Add(3 * time.Second)
	for time.Now().Before(waitRelease) && idlegate.SingletonMutexExists(idlegate.DefaultBoosterSingletonMutexName()) {
		time.Sleep(80 * time.Millisecond)
	}

	lg := lifecycle.New(logsDir, "restart")
	usedTask, lErr := launchViaScheduledTaskOrFallback(
		autostart.DefaultWatchdogTaskName,
		3500*time.Millisecond,
		runScheduledTaskWindowless,
		func() bool { return idlegate.SingletonMutexExists(idlegate.DefaultBoosterSingletonMutexName()) },
		func() bool { return idlegate.SingletonMutexExists(idlegate.DefaultWatchdogMutexName()) },
		func() error {
			pid, sErr := spawnDetached(selfExe, daemonRelaunchArgs(repoRoot, port), repoRoot)
			if sErr != nil {
				return sErr
			}
			lg.Logf("daemon restarted via detached fallback pid=%d port=%d (terminated=%d)", pid, port, killed)
			return nil
		},
		func() {
			ensureWatchdogRunning(selfExe, repoRoot, port, lg)
		},
	)
	if lErr != nil {
		return lErr
	}
	if usedTask {
		lg.Logf("daemon+watchdog restarted via scheduled task %s outside caller job object (port=%d terminated=%d)", autostart.DefaultWatchdogTaskName, port, killed)
	}

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if probeLocalDaemonHTTP(port, 2000*time.Millisecond) {
			return nil
		}
		time.Sleep(150 * time.Millisecond)
	}
	return fmt.Errorf("restarted daemon on port %d did not answer /api/status within 10s", port)
}

func runScheduledTaskWindowless(taskName string) error {
	sysRoot := strings.TrimSpace(os.Getenv("SystemRoot"))
	if sysRoot == "" {
		sysRoot = `C:\Windows`
	}
	exe := filepath.Join(sysRoot, "System32", "schtasks.exe")
	if _, err := os.Stat(exe); err != nil {
		exe = "schtasks.exe"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "/Run", "/TN", taskName)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindowWd,
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks /Run /TN %s: %w (%s)", taskName, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// launchViaScheduledTaskOrFallback triggers Windows Task Scheduler (\AGY-Auto-Switcher-Watchdog) first so the
// resurrected daemon + watchdog run under svchost/Schedule completely outside any caller kill-on-close Job Object
// (such as IDE run_command shells), falling back to direct detached process creation when unavailable.
func launchViaScheduledTaskOrFallback(
	taskName string,
	waitBudget time.Duration,
	runTaskFn func(taskName string) error,
	daemonAlive func() bool,
	watchdogAlive func() bool,
	spawnDaemon func() error,
	spawnWatchdog func(),
) (bool, error) {
	if daemonAlive != nil && daemonAlive() {
		if watchdogAlive != nil && !watchdogAlive() && spawnWatchdog != nil {
			spawnWatchdog()
		}
		return false, nil
	}
	if runTaskFn != nil && strings.TrimSpace(taskName) != "" {
		if err := runTaskFn(taskName); err == nil {
			if waitBudget <= 0 {
				waitBudget = 3 * time.Second
			}
			deadline := time.Now().Add(waitBudget)
			for time.Now().Before(deadline) {
				if daemonAlive != nil && daemonAlive() {
					wdDeadline := time.Now().Add(250 * time.Millisecond)
					for watchdogAlive != nil && !watchdogAlive() && time.Now().Before(wdDeadline) {
						time.Sleep(25 * time.Millisecond)
					}
					if watchdogAlive != nil && !watchdogAlive() && spawnWatchdog != nil {
						spawnWatchdog()
					}
					return true, nil
				}
				time.Sleep(40 * time.Millisecond)
			}
		}
	}
	if (daemonAlive == nil || !daemonAlive()) && spawnDaemon != nil {
		if err := spawnDaemon(); err != nil {
			return false, err
		}
	}
	if (watchdogAlive == nil || !watchdogAlive()) && spawnWatchdog != nil {
		spawnWatchdog()
	}
	return false, nil
}

