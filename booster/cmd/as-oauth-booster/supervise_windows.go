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

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/lifecycle"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/watchdog"
)

const (
	createNewProcessGroup          = 0x00000200
	detachedProcess                = 0x00000008
	createBreakawayFromJob         = 0x01000000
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
	for _, path := range []string{"/api/healthz", "/api/status"} {
		resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d%s", port, path))
		if err != nil {
			return false
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			return true
		}
		if path == "/api/healthz" && resp.StatusCode == http.StatusNotFound {
			continue
		}
		return false
	}
	return false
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
					if probeLocalDaemonHTTP(port, 2500*time.Millisecond) {
						httpUnreachableStreak = 0
						return true
					}
					httpUnreachableStreak++
					if httpUnreachableStreak >= defaultWedgedHTTPMaxFailures {
						killed := terminateWedgedPeerProcesses(selfExe, selfPID)
						lg.Logf("daemon mutex held but HTTP http://127.0.0.1:%d/api/healthz hung for %d probes -> terminated %d wedged process(es)", port, httpUnreachableStreak, killed)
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
