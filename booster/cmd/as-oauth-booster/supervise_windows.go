//go:build windows

package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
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
	defaultWedgedHTTPProbeEvery    = 8                // probe HTTP /api/status every ~2.8s while checking kernel mutex every 350ms
	defaultWedgedHTTPMaxFailures   = 10               // ~28s sustained HTTP /api/status hang triggers automatic wedged-daemon recycle
	defaultStartupGracePeriod      = 60 * time.Second // absorb slow cold-start econnrefused before counting wedged streak
	defaultWedgedRecycleBaseWait   = 45 * time.Second // minimum cooldown between consecutive wedged kills (scales up to 180s)
	defaultWedgedRecycleMaxWait    = 180 * time.Second
	tcpTableOwnerPIDListener       = 3 // TCP_TABLE_OWNER_PID_LISTENER
	mibTCPStateListen              = 2 // MIB_TCP_STATE_LISTEN
	afInet                         = 2
	errInsufficientBufferWin32     = 122
)

var (
	kernel32Wd                     = syscall.NewLazyDLL("kernel32.dll")
	iphlpapiWd                     = syscall.NewLazyDLL("iphlpapi.dll")
	procCreateToolhelp32SnapshotWd = kernel32Wd.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstWWd          = kernel32Wd.NewProc("Process32FirstW")
	procProcess32NextWWd           = kernel32Wd.NewProc("Process32NextW")
	procOpenProcessWd              = kernel32Wd.NewProc("OpenProcess")
	procTerminateProcessWd         = kernel32Wd.NewProc("TerminateProcess")
	procWaitForSingleObjectWd      = kernel32Wd.NewProc("WaitForSingleObject")
	procCloseHandleWd              = kernel32Wd.NewProc("CloseHandle")
	procGetExtendedTcpTableWd      = iphlpapiWd.NewProc("GetExtendedTcpTable")
)

type probeResult struct {
	OK         bool
	Reason     string
	StatusCode int
	Err        string
}

type statusProbeEnvelope struct {
	StatusMeta *struct {
		Stale          bool `json:"stale"`
		StaleUnhealthy bool `json:"stale_unhealthy"`
	} `json:"status_meta"`
}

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
	return probeLocalDaemonHTTPDetailed(port, timeout).OK
}

func probeLocalDaemonHTTPDetailed(port int, timeout time.Duration) probeResult {
	if port <= 0 {
		return probeResult{OK: true, Reason: "ok"}
	}
	tr := &http.Transport{DisableKeepAlives: true}
	defer tr.CloseIdleConnections()
	client := &http.Client{
		Transport: tr,
		Timeout:   timeout,
	}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/api/status", port))
	if err != nil {
		var netErr net.Error
		if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
			return probeResult{OK: false, Reason: "timeout", Err: err.Error()}
		}
		errLower := strings.ToLower(err.Error())
		if strings.Contains(errLower, "refused") || strings.Contains(errLower, "connectex") {
			return probeResult{OK: false, Reason: "econnrefused", Err: err.Error()}
		}
		return probeResult{OK: false, Reason: "io_error", Err: err.Error()}
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	_ = resp.Body.Close()
	if resp.StatusCode >= 500 {
		return probeResult{OK: false, Reason: "http_5xx", StatusCode: resp.StatusCode}
	}
	if resp.StatusCode != http.StatusOK {
		return probeResult{OK: false, Reason: "http_4xx", StatusCode: resp.StatusCode}
	}
	var env statusProbeEnvelope
	if json.Unmarshal(body, &env) == nil && env.StatusMeta != nil && env.StatusMeta.StaleUnhealthy {
		return probeResult{OK: false, Reason: "status_stale", StatusCode: resp.StatusCode}
	}
	return probeResult{OK: true, Reason: "ok", StatusCode: resp.StatusCode}
}

func shouldCountWedgedFailure(reason string, uptime time.Duration, grace time.Duration) bool {
	if reason == "econnrefused" && uptime < grace {
		return false
	}
	return true
}

func shouldAllowWedgedRecycle(now time.Time, lastRecycleAt time.Time, consecutiveKills int) bool {
	if lastRecycleAt.IsZero() {
		return true
	}
	wait := defaultWedgedRecycleBaseWait
	for i := 1; i < consecutiveKills && wait < defaultWedgedRecycleMaxWait; i++ {
		wait *= 2
		if wait > defaultWedgedRecycleMaxWait {
			wait = defaultWedgedRecycleMaxWait
		}
	}
	return now.Sub(lastRecycleAt) >= wait
}

func captureHangDiagnostics(port int, logsDir string, reason string) string {
	if port <= 0 || strings.TrimSpace(logsDir) == "" {
		return ""
	}
	tr := &http.Transport{DisableKeepAlives: true}
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr, Timeout: 2 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/debug/goroutines", port))
	var dump []byte
	var dumpNote string
	if err == nil {
		dump, _ = io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		dumpNote = fmt.Sprintf("http=%d bytes=%d", resp.StatusCode, len(dump))
	} else {
		dumpNote = "capture_err=" + err.Error()
	}
	if err := os.MkdirAll(logsDir, 0o755); err != nil {
		return ""
	}
	ts := time.Now().Format("20060102_150405.000")
	outPath := filepath.Join(logsDir, fmt.Sprintf("daemon_hang_%s.txt", ts))
	header := fmt.Sprintf("timestamp=%s port=%d reason=%s %s\n---\n", time.Now().Format(time.RFC3339Nano), port, reason, dumpNote)
	content := append([]byte(header), dump...)
	if err := os.WriteFile(outPath, content, 0o644); err != nil {
		return ""
	}
	return outPath
}

func findListeningPIDsOnPort(port int) ([]uint32, error) {
	if port <= 0 {
		return nil, nil
	}
	var size uint32
	ret, _, _ := procGetExtendedTcpTableWd.Call(
		0,
		uintptr(unsafe.Pointer(&size)),
		0,
		uintptr(afInet),
		uintptr(tcpTableOwnerPIDListener),
		0,
	)
	if ret != 0 && ret != errInsufficientBufferWin32 {
		return nil, fmt.Errorf("GetExtendedTcpTable size query failed: %d", ret)
	}
	if size < 4 {
		return nil, nil
	}
	buf := make([]byte, size+64)
	size = uint32(len(buf))
	ret, _, _ = procGetExtendedTcpTableWd.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
		0,
		uintptr(afInet),
		uintptr(tcpTableOwnerPIDListener),
		0,
	)
	if ret != 0 {
		return nil, fmt.Errorf("GetExtendedTcpTable failed: %d", ret)
	}
	// MIB_TCPTABLE_OWNER_PID: DWORD dwNumEntries followed by 24-byte MIB_TCPROW_OWNER_PID rows.
	count := binary.LittleEndian.Uint32(buf[0:4])
	var pids []uint32
	seen := map[uint32]bool{}
	for i := uint32(0); i < count; i++ {
		off := 4 + int(i)*24
		if off+24 > len(buf) {
			break
		}
		state := binary.LittleEndian.Uint32(buf[off : off+4])
		if state != mibTCPStateListen {
			continue
		}
		// Local port is stored in network byte order in the low 16 bits of dwLocalPort (offset +8).
		localPort := binary.BigEndian.Uint16(buf[off+8 : off+10])
		if int(localPort) != port {
			continue
		}
		pid := binary.LittleEndian.Uint32(buf[off+20 : off+24])
		if pid != 0 && !seen[pid] {
			seen[pid] = true
			pids = append(pids, pid)
		}
	}
	return pids, nil
}

func terminatePIDs(pids []uint32, selfPID uint32) int {
	killed := 0
	for _, pid := range pids {
		if pid == 0 || pid == selfPID {
			continue
		}
		hProc, _, _ := procOpenProcessWd.Call(processTerminateWd|processSyncWd, 0, uintptr(pid))
		if hProc == 0 {
			continue
		}
		ok, _, _ := procTerminateProcessWd.Call(hProc, 1)
		if ok != 0 {
			_, _, _ = procWaitForSingleObjectWd.Call(hProc, 1500)
			killed++
		}
		_, _, _ = procCloseHandleWd.Call(hProc)
	}
	return killed
}

func terminateWedgedDaemonByPortOrPeers(port int, selfExe string, selfPID uint32) (int, string) {
	if pids, err := findListeningPIDsOnPort(port); err == nil && len(pids) > 0 {
		var targets []uint32
		for _, p := range pids {
			if p != 0 && p != selfPID {
				targets = append(targets, p)
			}
		}
		if len(targets) > 0 {
			killed := terminatePIDs(targets, selfPID)
			return killed, fmt.Sprintf("port_owner=%v", targets)
		}
	}
	killed := terminateWedgedPeerProcesses(selfExe, selfPID)
	return killed, "fallback_exe_name"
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
	mutexFirstSeenAt := time.Now()
	var lastRecycleAt time.Time
	consecutiveWedgedKills := 0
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
				mutexFirstSeenAt = time.Time{}
				return false
			}
			now := time.Now()
			if mutexFirstSeenAt.IsZero() {
				mutexFirstSeenAt = now
			}
			if port > 0 {
				probeTick++
				if shouldRunWedgedHTTPProbe(probeTick) {
					pr := probeLocalDaemonHTTPDetailed(port, 4500*time.Millisecond)
					if pr.OK {
						httpUnreachableStreak = 0
						if !lastRecycleAt.IsZero() && now.Sub(lastRecycleAt) > 120*time.Second {
							consecutiveWedgedKills = 0
						}
						return true
					}
					uptime := now.Sub(mutexFirstSeenAt)
					if !shouldCountWedgedFailure(pr.Reason, uptime, defaultStartupGracePeriod) {
						lg.Logf("startup grace active (%s on port %d, uptime=%v) -> deferring wedged streak", pr.Reason, port, uptime.Round(time.Second))
						return true
					}
					httpUnreachableStreak++
					if httpUnreachableStreak == 3 || httpUnreachableStreak == defaultWedgedHTTPMaxFailures {
						lg.Logf("HTTP probe failure streak=%d/%d on port %d reason=%s status=%d err=%q", httpUnreachableStreak, defaultWedgedHTTPMaxFailures, port, pr.Reason, pr.StatusCode, pr.Err)
					}
					if httpUnreachableStreak >= defaultWedgedHTTPMaxFailures {
						if !shouldAllowWedgedRecycle(now, lastRecycleAt, consecutiveWedgedKills+1) {
							return true
						}
						dumpPath := captureHangDiagnostics(port, logsDir, pr.Reason)
						killed, scope := terminateWedgedDaemonByPortOrPeers(port, selfExe, selfPID)
						lastRecycleAt = now
						consecutiveWedgedKills++
						lg.Logf("daemon mutex held but HTTP http://127.0.0.1:%d/api/status hung for %d probes (reason=%s scope=%s dump=%q) -> terminated %d wedged process(es)", port, httpUnreachableStreak, pr.Reason, scope, dumpPath, killed)
						httpUnreachableStreak = 0
						mutexFirstSeenAt = time.Time{}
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
			mutexFirstSeenAt = time.Now()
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

