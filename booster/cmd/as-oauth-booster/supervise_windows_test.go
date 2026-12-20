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

func TestProbeLocalDaemonHTTP_PrefersFastHealthzAndMaintains25sWedgedPatience(t *testing.T) {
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
	if !probeLocalDaemonHTTP(port, 150*time.Millisecond) {
		t.Fatal("expected probeLocalDaemonHTTP to succeed in <150ms via /api/healthz even while /api/status is waiting on upstream")
	}
}

