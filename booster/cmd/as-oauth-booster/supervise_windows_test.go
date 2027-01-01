//go:build windows

package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/lifecycle"
	"as-oauth-booster/internal/systray"
)

func TestShouldMarkUserQuit(t *testing.T) {
	cases := map[string]bool{
		systray.QuitReasonTrayMenu:   true,
		systray.QuitReasonEndSession: true,
		systray.QuitReasonWMClose:    false, // unknown external close => auto-recover
		"":                           false,
	}
	for reason, want := range cases {
		if got := shouldMarkUserQuit(reason); got != want {
			t.Errorf("shouldMarkUserQuit(%q)=%v want %v", reason, got, want)
		}
	}
}

func TestRelaunchArgs(t *testing.T) {
	got := strings.Join(daemonRelaunchArgs(`D:\Thư mục`, 18990), "|")
	if got != `--production|--no-browser|--port|18990|--repo|D:\Thư mục` {
		t.Fatalf("daemon args=%q", got)
	}
	if strings.Join(daemonRelaunchArgs("", 0), "|") != "--production|--no-browser" {
		t.Fatal("empty repo and port=0 must omit --port and --repo")
	}
	if watchdogArgs("x", 18990)[0] != "--watchdog" {
		t.Fatal("watchdog flag missing")
	}
	if lifecycleLogsDir(`C:\r`) != filepath.Join(`C:\r`, "logs") {
		t.Fatal("logs dir")
	}
}

// TestSpawnDetachedSurvivesAndIsDetached spawns a real detached child and verifies it runs independently.
func TestSpawnDetachedRunsChild(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "spawned.txt")
	cmdExe := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	pid, err := spawnDetached(cmdExe, []string{"/c", "echo ok>" + marker}, "")
	if err != nil || pid == 0 {
		t.Fatalf("spawn: pid=%d err=%v", pid, err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if _, statErr := os.Stat(marker); statErr == nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("detached child did not run")
}

func TestWatchdogMutexProbeIndependentOfDaemon(t *testing.T) {
	name := fmt.Sprintf(`Local\AGY_Test_WD_%d`, time.Now().UnixNano())
	if idlegate.SingletonMutexExists(name) {
		t.Fatal("unexpected")
	}
}

func TestListenDaemonTCP_RetriesTransientBusyPortAndNeverSilentlySwitchesPort(t *testing.T) {
	blocker, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	busyPort := blocker.Addr().(*net.TCPAddr).Port

	// 1. If fixed port stays occupied past deadline, must return error (NEVER bind random port!)
	if ln, lErr := listenDaemonTCP(busyPort, 180*time.Millisecond); lErr == nil {
		_ = ln.Close()
		_ = blocker.Close()
		t.Fatalf("expected error when fixed port %d stays busy, got listener on %s", busyPort, ln.Addr())
	}

	// 2. If dying predecessor releases fixed port within retry window, must bind exact fixed port!
	go func() {
		time.Sleep(150 * time.Millisecond)
		_ = blocker.Close()
	}()
	ln, err := listenDaemonTCP(busyPort, 1500*time.Millisecond)
	if err != nil {
		t.Fatalf("expected retry to acquire released port %d: %v", busyPort, err)
	}
	defer ln.Close()
	if got := ln.Addr().(*net.TCPAddr).Port; got != busyPort {
		t.Fatalf("bound wrong port %d, want exact %d", got, busyPort)
	}
}

func TestWatchdogEnsureOnce_RespectsUserQuitAndSpawnsWhenMissing(t *testing.T) {
	logsDir := filepath.Join(t.TempDir(), "logs")
	if err := lifecycle.MarkUserQuit(logsDir, systray.QuitReasonTrayMenu); err != nil {
		t.Fatal(err)
	}
	var spawned [][]string
	fakeSpawn := func(_ string, args []string, _ string) (int, error) {
		spawned = append(spawned, append([]string(nil), args...))
		return 4242, nil
	}

	// User quit present -> 0 spawns
	ensureDaemonAndWatchdogWith(
		`C:\AGY.exe`, `C:\repo`, 18990, logsDir,
		func() bool { return false },
		func() bool { return false },
		fakeSpawn,
	)
	if len(spawned) != 0 {
		t.Fatalf("expected 0 spawns when user quit marker exists, got %v", spawned)
	}

	// Clear user quit -> spawns both missing daemon and missing watchdog
	if err := lifecycle.ClearUserQuit(logsDir); err != nil {
		t.Fatal(err)
	}
	ensureDaemonAndWatchdogWith(
		`C:\AGY.exe`, `C:\repo`, 18990, logsDir,
		func() bool { return false },
		func() bool { return false },
		fakeSpawn,
	)
	if len(spawned) != 2 {
		t.Fatalf("expected 2 spawns (daemon + watchdog), got %d: %v", len(spawned), spawned)
	}
}

func TestSubsecondWatchdogPolicyAndGracefulDrainOrder(t *testing.T) {
	detectionBudget := defaultWatchdogPollInterval * time.Duration(defaultWatchdogDeadConfirms)
	if detectionBudget > 800*time.Millisecond {
		t.Fatalf("expected watchdog crash detection <= 800ms, got %v (interval=%v confirms=%d)", detectionBudget, defaultWatchdogPollInterval, defaultWatchdogDeadConfirms)
	}
	if defaultWatchdogDeadConfirms < 2 {
		t.Fatalf("expected DeadConfirms >= 2 to absorb UIPI ShellExecuteExW handoff gap, got %d", defaultWatchdogDeadConfirms)
	}
	wedgedPatience := defaultWatchdogPollInterval * time.Duration(defaultWedgedTCPProbeThreshold)
	if wedgedPatience < 25*time.Second {
		t.Fatalf("expected wedged TCP probe patience >= 25s, got %v", wedgedPatience)
	}

	var steps []string
	gracefulDrainProxyAndServer(
		time.Second,
		time.Second,
		time.Second,
		func(_ context.Context) { steps = append(steps, "detach_proxy") },
		func(_ context.Context) bool {
			steps = append(steps, "wait_inflight")
			return true
		},
		func() { steps = append(steps, "cancel_watch") },
		func(_ context.Context) error {
			steps = append(steps, "shutdown_http")
			return nil
		},
	)
	gotOrder := strings.Join(steps, "->")
	wantOrder := "detach_proxy->wait_inflight->cancel_watch->shutdown_http"
	if gotOrder != wantOrder {
		t.Fatalf("unexpected graceful drain order: got %q, want %q", gotOrder, wantOrder)
	}
}

func TestProbeLocalDaemonHTTP_DetectsWedgedStatusEndpointEvenWhenTCPAcceptSucceeds(t *testing.T) {
	unblock := make(chan struct{})
	defer close(unblock)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, _ *http.Request) {
		<-unblock
		w.WriteHeader(http.StatusOK)
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	port := ln.Addr().(*net.TCPAddr).Port
	// Raw TCP accept succeeds immediately even though /api/status is deadlocked!
	if !probeLocalTCPPort(port, 200*time.Millisecond) {
		t.Fatal("expected raw TCP connect to succeed on listening socket")
	}
	// HTTP /api/status liveness probe MUST return false within timeout so watchdog auto-recovers the wedged daemon!
	if probeLocalDaemonHTTP(port, 150*time.Millisecond) {
		t.Fatal("expected probeLocalDaemonHTTP to return false when /api/status hangs")
	}
}

func TestProbeLocalDaemonHTTP_DetectsWedgedStatusEndpointEvenWhenHealthzStillResponds200(t *testing.T) {
	wedgedHTTPPatience := defaultWatchdogPollInterval * time.Duration(defaultWedgedHTTPProbeEvery*defaultWedgedHTTPMaxFailures)
	if wedgedHTTPPatience < 25*time.Second {
		t.Fatalf("expected wedged HTTP patience >= 25s, got %v", wedgedHTTPPatience)
	}
	if shouldRunWedgedHTTPProbe(1) {
		t.Fatal("expected shouldRunWedgedHTTPProbe(1) == false so transient failures never collapse probe interval to 350ms")
	}
	if !shouldRunWedgedHTTPProbe(defaultWedgedHTTPProbeEvery) {
		t.Fatalf("expected shouldRunWedgedHTTPProbe(%d) == true", defaultWedgedHTTPProbeEvery)
	}

	// Exact reproduction of 2026-12-21 port-18990 freeze: /api/healthz answered 200 OK in 30ms
	// while /api/status was deadlocked forever! Watchdog MUST return false so it recycles the wedged daemon!
	unblockStatus := make(chan struct{})
	defer close(unblockStatus)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, _ *http.Request) {
		<-unblockStatus
		w.WriteHeader(http.StatusOK)
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	port := ln.Addr().(*net.TCPAddr).Port
	if probeLocalDaemonHTTP(port, 180*time.Millisecond) {
		t.Fatal("CRITICAL: probeLocalDaemonHTTP returned true from /api/healthz while /api/status was completely deadlocked!")
	}
}

func TestProbeLocalDaemonHTTP_SucceedsWhenStatusRespondsWithinColdCacheWindow(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(40 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"switcher":{"state":"IDLE"}}`))
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	port := ln.Addr().(*net.TCPAddr).Port
	if !probeLocalDaemonHTTP(port, 250*time.Millisecond) {
		t.Fatal("expected probeLocalDaemonHTTP to succeed when /api/status responds 200 OK within timeout")
	}
}

func TestRestartDaemon_PrefersScheduledTaskOutsideJobObjectAndFallsBackToDetachedSpawn(t *testing.T) {
	// 1. Scheduled task succeeds and resurrects daemon + watchdog outside caller's kill-on-close Job Object:
	// fallback direct spawner MUST NOT run!
	var ranTasks []string
	daemonUp := false
	watchdogUp := false
	fallbackDaemonSpawns := 0
	fallbackWatchdogSpawns := 0

	usedTask, err := launchViaScheduledTaskOrFallback(
		`\AGY-Auto-Switcher-Watchdog`,
		400*time.Millisecond,
		func(tn string) error {
			ranTasks = append(ranTasks, tn)
			go func() {
				time.Sleep(40 * time.Millisecond)
				daemonUp = true
				watchdogUp = true
			}()
			return nil
		},
		func() bool { return daemonUp },
		func() bool { return watchdogUp },
		func() error {
			fallbackDaemonSpawns++
			return nil
		},
		func() {
			fallbackWatchdogSpawns++
		},
	)
	if err != nil || !usedTask {
		t.Fatalf("expected scheduled task launch to succeed (usedTask=%v err=%v)", usedTask, err)
	}
	if len(ranTasks) != 1 || ranTasks[0] != `\AGY-Auto-Switcher-Watchdog` {
		t.Fatalf("expected schtasks /Run on \\AGY-Auto-Switcher-Watchdog, got %v", ranTasks)
	}
	if fallbackDaemonSpawns != 0 || fallbackWatchdogSpawns != 0 {
		t.Fatalf("expected 0 fallback spawns when scheduled task resurrected daemon+watchdog, got daemon=%d watchdog=%d", fallbackDaemonSpawns, fallbackWatchdogSpawns)
	}

	// 2. If scheduled task is unregistered or fails, MUST fall back to direct detached spawn cleanly!
	daemonUp = false
	watchdogUp = false
	usedTask2, err2 := launchViaScheduledTaskOrFallback(
		`\AGY-Auto-Switcher-Watchdog`,
		120*time.Millisecond,
		func(string) error {
			return fmt.Errorf("ERROR: The system cannot find the file specified")
		},
		func() bool { return daemonUp },
		func() bool { return watchdogUp },
		func() error {
			fallbackDaemonSpawns++
			daemonUp = true
			return nil
		},
		func() {
			fallbackWatchdogSpawns++
			watchdogUp = true
		},
	)
	if err2 != nil || usedTask2 {
		t.Fatalf("expected clean fallback when scheduled task unavailable (usedTask=%v err=%v)", usedTask2, err2)
	}
	if fallbackDaemonSpawns != 1 || fallbackWatchdogSpawns != 1 {
		t.Fatalf("expected fallback to spawn both daemon and watchdog once, got daemon=%d watchdog=%d", fallbackDaemonSpawns, fallbackWatchdogSpawns)
	}
}

func TestRestartDaemon_HTTPFirstStartupServesBeforeAppWindowCallback(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"switcher":{"state":"IDLE"}}`))
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: mux}
	defer srv.Close()

	port := ln.Addr().(*net.TCPAddr).Port
	var windowSawLiveHTTP bool
	serveErrCh := startHTTPServerBeforeUIAndBackgroundTasks(
		srv,
		ln,
		func() {
			// Simulates opening --app-window: HTTP /api/status MUST ALREADY respond 200 OK!
			windowSawLiveHTTP = probeLocalDaemonHTTP(port, 500*time.Millisecond)
		},
	)
	if !windowSawLiveHTTP {
		t.Fatal("CRITICAL: --app-window callback executed BEFORE http.Server began serving /api/status (causes startup freeze / ERR_CONNECTION_REFUSED)!")
	}
	_ = srv.Close()
	if sErr := <-serveErrCh; sErr != nil && sErr != http.ErrServerClosed {
		t.Fatalf("unexpected http server error: %v", sErr)
	}
}

func TestProbeLocalDaemonHTTPDetailed_ClassifiesReasons(t *testing.T) {
	// 1. Timeout on hung /api/status
	unblock := make(chan struct{})
	defer close(unblock)
	muxHang := http.NewServeMux()
	muxHang.HandleFunc("/api/status", func(w http.ResponseWriter, _ *http.Request) {
		<-unblock
	})
	ln1, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv1 := &http.Server{Handler: muxHang}
	go func() { _ = srv1.Serve(ln1) }()
	defer srv1.Close()
	resHang := probeLocalDaemonHTTPDetailed(ln1.Addr().(*net.TCPAddr).Port, 120*time.Millisecond)
	if resHang.OK || resHang.Reason != "timeout" {
		t.Fatalf("expected timeout result, got %+v", resHang)
	}

	// 2. HTTP 503 classified as http_5xx
	mux500 := http.NewServeMux()
	mux500.HandleFunc("/api/status", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	ln2, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv2 := &http.Server{Handler: mux500}
	go func() { _ = srv2.Serve(ln2) }()
	defer srv2.Close()
	res500 := probeLocalDaemonHTTPDetailed(ln2.Addr().(*net.TCPAddr).Port, 500*time.Millisecond)
	if res500.OK || res500.Reason != "http_5xx" {
		t.Fatalf("expected http_5xx result, got %+v", res500)
	}

	// 3. HTTP 200 with status_meta.stale_unhealthy=true classified as status_stale
	muxStale := http.NewServeMux()
	muxStale.HandleFunc("/api/status", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"accounts":[],"status_meta":{"stale":true,"stale_unhealthy":true}}`))
	})
	ln3, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv3 := &http.Server{Handler: muxStale}
	go func() { _ = srv3.Serve(ln3) }()
	defer srv3.Close()
	resStale := probeLocalDaemonHTTPDetailed(ln3.Addr().(*net.TCPAddr).Port, 500*time.Millisecond)
	if resStale.OK || resStale.Reason != "status_stale" {
		t.Fatalf("expected status_stale result, got %+v", resStale)
	}

	// 4. Closed port classified as econnrefused
	lnClosed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedPort := lnClosed.Addr().(*net.TCPAddr).Port
	_ = lnClosed.Close()
	resClosed := probeLocalDaemonHTTPDetailed(closedPort, 500*time.Millisecond)
	if resClosed.OK || resClosed.Reason != "econnrefused" {
		t.Fatalf("expected econnrefused result, got %+v", resClosed)
	}
}

func TestWatchdogPolicy_StartupGraceAndHangCooldownAndDump(t *testing.T) {
	// Startup grace absorbs econnrefused during first 60s, but still counts timeout/status_stale
	if shouldCountWedgedFailure("econnrefused", 20*time.Second, defaultStartupGracePeriod) {
		t.Fatal("expected econnrefused during startup grace NOT to increment wedged streak")
	}
	if !shouldCountWedgedFailure("econnrefused", 75*time.Second, defaultStartupGracePeriod) {
		t.Fatal("expected econnrefused after startup grace to increment wedged streak")
	}
	if !shouldCountWedgedFailure("timeout", 20*time.Second, defaultStartupGracePeriod) {
		t.Fatal("expected timeout to count even during startup grace")
	}

	// Backoff cooldown prevents rapid 30s kill storms when repeated hangs happen
	now := time.Now()
	if !shouldAllowWedgedRecycle(now, time.Time{}, 1) {
		t.Fatal("expected first wedged recycle to be allowed")
	}
	if shouldAllowWedgedRecycle(now.Add(15*time.Second), now, 2) {
		t.Fatal("expected cooldown to block second recycle only 15s later")
	}
	if !shouldAllowWedgedRecycle(now.Add(130*time.Second), now, 2) {
		t.Fatal("expected recycle to be allowed after cooldown elapses")
	}

	// Capture goroutine diagnostics writes logs/daemon_hang_*.txt
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/goroutines", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("goroutine 1 [running]:\nmain.main()\n"))
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	logsDir := t.TempDir()
	dumpPath := captureHangDiagnostics(ln.Addr().(*net.TCPAddr).Port, logsDir, "timeout")
	if dumpPath == "" {
		t.Fatal("expected captureHangDiagnostics to write a dump file")
	}
	raw, err := os.ReadFile(dumpPath)
	if err != nil || !strings.Contains(string(raw), "goroutine 1 [running]") {
		t.Fatalf("unexpected hang dump content: path=%s err=%v raw=%q", dumpPath, err, string(raw))
	}
}

func TestFindListeningPIDsOnPort_ReturnsCurrentProcess(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	port := ln.Addr().(*net.TCPAddr).Port
	pids, err := findListeningPIDsOnPort(port)
	if err != nil {
		t.Fatalf("findListeningPIDsOnPort failed: %v", err)
	}
	self := uint32(os.Getpid())
	found := false
	for _, pid := range pids {
		if pid == self {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected current PID %d in listening PIDs for port %d, got %v", self, port, pids)
	}
}


