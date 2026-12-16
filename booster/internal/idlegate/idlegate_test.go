package idlegate

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestDetector_IdentifiesActiveRanAndIgnoresSidecarHelpers(t *testing.T) {
	now := time.Date(2026, 11, 29, 18, 30, 0, 0, time.UTC)

	t.Run("ignores permanent conhost, sidecar_sdk, and multi-hop MCP server helpers", func(t *testing.T) {
		procs := []ProcessInfo{
			{PID: 15928, PPID: 10020, ExeName: "Antigravity.exe"},
			{PID: 36184, PPID: 15928, ExeName: "language_server.exe"},
			{PID: 14984, PPID: 36184, ExeName: "conhost.exe", CommandLine: `\??\C:\WINDOWS\system32\conhost.exe 0x4`},
			{PID: 40684, PPID: 36184, ExeName: "cmd.exe", CommandLine: `C:\WINDOWS\system32\cmd.exe /c ""agy-node.cmd" --import=file:///.../sidecar_sdk/register_loader.js main.mjs"`},
			{PID: 40685, PPID: 40684, ExeName: "node.exe", CommandLine: `node.exe main.mjs`},
			{PID: 46388, PPID: 36184, ExeName: "node.exe", CommandLine: `node.exe C:\Users\...\chrome-devtools-mcp\chrome-devtools-mcp.js`},
			{PID: 47288, PPID: 36184, ExeName: "python.exe", CommandLine: `C:\Python313\python.exe -m fl_studio_mcp.server`},
			{PID: 36032, PPID: 36184, ExeName: "node.exe", CommandLine: `node.exe C:\Users\...\gitnexus\dist\cli\index.js mcp`},
			{PID: 49716, PPID: 36184, ExeName: "windows-mcp.exe", CommandLine: `C:\Users\Developer\.local\bin\windows-mcp.exe serve`},
			{PID: 48756, PPID: 49716, ExeName: "python.exe", CommandLine: `C:\...\python.exe "C:\...\windows-mcp.exe" serve`},
			{PID: 9436, PPID: 36184, ExeName: "cmd.exe", CommandLine: `cmd.exe /c "codegraph.cmd serve --mcp"`},
			{PID: 34576, PPID: 9436, ExeName: "node.exe", CommandLine: `node.exe codegraph.js`},
		}
		det := NewDetector(
			WithProcessScanner(func() ([]ProcessInfo, error) { return procs, nil }),
			WithTurnQuerier(func(time.Time) (int, error) { return 0, nil }),
			WithClock(func() time.Time { return now }),
		)
		st := det.Probe()
		if st.Busy {
			t.Fatalf("expected IDLE when only permanent sidecar/MCP/conhost helpers exist, got BUSY (%s) pids=%v", st.Reason, st.ActiveRanPIDs)
		}
		if len(st.ActiveRanPIDs) != 0 {
			t.Fatalf("expected 0 active RAN PIDs, got %v", st.ActiveRanPIDs)
		}
	})

	t.Run("detects transient pwsh and python RAN descendants under language_server", func(t *testing.T) {
		procs := []ProcessInfo{
			{PID: 15928, PPID: 10020, ExeName: "Antigravity.exe"},
			{PID: 21280, PPID: 15928, ExeName: "language_server.exe"},
			{PID: 41436, PPID: 21280, ExeName: "pwsh.exe", CommandLine: `pwsh.exe -Command "go test ./..."`},
			{PID: 40880, PPID: 41436, ExeName: "go.exe"},
		}
		det := NewDetector(
			WithProcessScanner(func() ([]ProcessInfo, error) { return procs, nil }),
			WithTurnQuerier(func(time.Time) (int, error) { return 0, nil }),
			WithClock(func() time.Time { return now }),
		)
		st := det.Probe()
		if !st.Busy {
			t.Fatalf("expected BUSY when pwsh/go RAN child exists, got IDLE")
		}
		if len(st.ActiveRanPIDs) == 0 {
			t.Fatalf("expected non-empty ActiveRanPIDs, got empty")
		}
	})

	t.Run("detects fresh running DB turn and ignores stale crashed rows", func(t *testing.T) {
		detFresh := NewDetector(
			WithProcessScanner(func() ([]ProcessInfo, error) { return nil, nil }),
			WithTurnQuerier(func(cutoff time.Time) (int, error) { return 1, nil }),
			WithClock(func() time.Time { return now }),
		)
		stFresh := detFresh.Probe()
		if !stFresh.Busy || stFresh.ActiveTurnCount != 1 {
			t.Fatalf("expected BUSY with ActiveTurnCount=1, got %+v", stFresh)
		}
	})

	t.Run("ignores unreadable cross-IL MCP processes with empty CommandLine but still detects RAN shells", func(t *testing.T) {
		procsIdleCrossIL := []ProcessInfo{
			{PID: 21280, PPID: 15928, ExeName: "language_server.exe"},
			{PID: 46388, PPID: 21280, ExeName: "node.exe", CommandLine: ""},
			{PID: 47288, PPID: 21280, ExeName: "python.exe", CommandLine: ""},
			{PID: 36032, PPID: 21280, ExeName: "node.exe", CommandLine: ""},
			{PID: 9436, PPID: 21280, ExeName: "cmd.exe", CommandLine: ""},
			{PID: 34576, PPID: 9436, ExeName: "node.exe", CommandLine: ""},
		}
		detIdle := NewDetector(
			WithProcessScanner(func() ([]ProcessInfo, error) { return procsIdleCrossIL, nil }),
			WithTurnQuerier(func(time.Time) (int, error) { return 0, nil }),
			WithClock(func() time.Time { return now }),
		)
		if st := detIdle.Probe(); st.Busy || len(st.ActiveRanPIDs) != 0 {
			t.Fatalf("expected IDLE when only unreadable cross-IL MCP processes exist, got Busy=%v pids=%v", st.Busy, st.ActiveRanPIDs)
		}

		procsRanCrossIL := append(procsIdleCrossIL,
			ProcessInfo{PID: 50880, PPID: 21280, ExeName: "pwsh.exe", CommandLine: ""},
			ProcessInfo{PID: 51111, PPID: 50880, ExeName: "python.exe", CommandLine: ""},
		)
		detRan := NewDetector(
			WithProcessScanner(func() ([]ProcessInfo, error) { return procsRanCrossIL, nil }),
			WithTurnQuerier(func(time.Time) (int, error) { return 0, nil }),
			WithClock(func() time.Time { return now }),
		)
		stRan := detRan.Probe()
		if !stRan.Busy || len(stRan.ActiveRanPIDs) != 2 {
			t.Fatalf("expected BUSY with 2 PIDs (pwsh + child python), got Busy=%v pids=%v", stRan.Busy, stRan.ActiveRanPIDs)
		}
	})
}

func TestQueryConversationDB_WinsqliteWAL(t *testing.T) {
	if _, err := exec.LookPath("python"); err != nil {
		t.Skip("python required to seed test WAL SQLite database")
	}
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "conversation_summaries.db")
	nowUTC := time.Now().UTC()
	freshTS := nowUTC.Add(-20 * time.Second).Format("2006-01-02 15:04:05.000000+00:00")
	staleTS := nowUTC.Add(-45 * time.Minute).Format("2006-01-02 15:04:05.000000+00:00")

	script := fmt.Sprintf(`
import sqlite3
conn = sqlite3.connect(%q)
conn.execute("PRAGMA journal_mode=WAL;")
conn.execute("""CREATE TABLE conversation_summaries (
    conversation_id TEXT PRIMARY KEY,
    status TEXT NOT NULL DEFAULT '',
    not_fully_idle NUMERIC NOT NULL DEFAULT 0,
    killed NUMERIC NOT NULL DEFAULT 0,
    last_modified_time DATETIME NOT NULL
)""")
conn.executemany(
    "INSERT INTO conversation_summaries VALUES (?, ?, ?, ?, ?)",
    [
        ("c-idle", "CASCADE_RUN_STATUS_IDLE", 0, 0, %q),
        ("c-killed", "CASCADE_RUN_STATUS_RUNNING", 1, 1, %q),
        ("c-stale", "CASCADE_RUN_STATUS_RUNNING", 1, 0, %q),
        ("c-fresh", "CASCADE_RUN_STATUS_RUNNING", 1, 0, %q),
    ],
)
conn.commit()
# Leave WAL active by doing another write without checkpointing if possible
conn.close()
`, dbPath, freshTS, freshTS, staleTS, freshTS)

	if out, err := exec.Command("python", "-c", script).CombinedOutput(); err != nil {
		t.Fatalf("seed sqlite db: %v\n%s", err, string(out))
	}

	count, err := QueryActiveRunningTurns(dbPath, nowUTC.Add(-15*time.Minute))
	if err != nil {
		t.Fatalf("QueryActiveRunningTurns failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 fresh running un-killed conversation, got %d", count)
	}
}

func TestGate_HoldsNamedMutexWhileBusyAndReleasesOnIdle(t *testing.T) {
	mutexName := fmt.Sprintf(`Local\ASBoosterTestIdleGate_%d`, time.Now().UnixNano())
	busyFlag := false
	det := NewDetector(
		WithProcessScanner(func() ([]ProcessInfo, error) {
			if busyFlag {
				return []ProcessInfo{
					{PID: 100, PPID: 1, ExeName: "language_server.exe"},
					{PID: 101, PPID: 100, ExeName: "pwsh.exe"},
				}, nil
			}
			return nil, nil
		}),
		WithTurnQuerier(func(time.Time) (int, error) { return 0, nil }),
	)

	gate, err := NewGate(det, GateConfig{
		MutexName:       mutexName,
		PollInterval:    25 * time.Millisecond,
		ReleaseDebounce: 40 * time.Millisecond,
		Enabled:         true,
	})
	if err != nil {
		t.Fatalf("NewGate failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go gate.Run(ctx)

	// Wait initial startup IDLE tick: external caller MUST be able to acquire mutex
	time.Sleep(50 * time.Millisecond)
	acquired, rel, err := TryAcquireNamedMutex(mutexName)
	if err != nil || !acquired {
		t.Fatalf("expected mutex free while IDLE, got acquired=%v err=%v", acquired, err)
	}
	rel()

	// Transition to BUSY -> Gate MUST hold mutex so external TryAcquireNamedMutex sees busy (acquired=false)
	busyFlag = true
	deadline := time.Now().Add(800 * time.Millisecond)
	for time.Now().Before(deadline) {
		if gate.Status().GateLocked {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if !gate.Status().GateLocked {
		t.Fatalf("expected GateLocked=true while RAN busy")
	}

	acquiredWhileBusy, relBusy, err := TryAcquireNamedMutex(mutexName)
	if err != nil {
		t.Fatalf("TryAcquireNamedMutex while busy errored: %v", err)
	}
	if acquiredWhileBusy {
		relBusy()
		t.Fatalf("expected external TryAcquireNamedMutex to be BLOCKED while gate holds RAN mutex")
	}

	// Transition back to IDLE -> Gate MUST release cleanly after debounce
	busyFlag = false
	deadline = time.Now().Add(800 * time.Millisecond)
	for time.Now().Before(deadline) {
		if !gate.Status().GateLocked {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if gate.Status().GateLocked {
		t.Fatalf("expected GateLocked=false once IDLE debounce elapsed")
	}

	acquiredAfterIdle, relAfter, err := TryAcquireNamedMutex(mutexName)
	if err != nil || !acquiredAfterIdle {
		t.Fatalf("expected mutex free after returning IDLE, got acquired=%v err=%v", acquiredAfterIdle, err)
	}
	relAfter()
}

func TestAcquireSingletonMutex_BlocksSecondInstance(t *testing.T) {
	name := fmt.Sprintf(`Local\AGYBoosterSingletonTest_%d`, time.Now().UnixNano())
	lock1, already1, err := AcquireSingletonMutex(name)
	if err != nil || already1 || lock1 == nil {
		t.Fatalf("first AcquireSingletonMutex failed: lock=%v already=%v err=%v", lock1, already1, err)
	}

	lock2, already2, err := AcquireSingletonMutex(name)
	if err != nil || !already2 || lock2 != nil {
		t.Fatalf("expected second AcquireSingletonMutex alreadyRunning=true, got lock=%v already=%v err=%v", lock2, already2, err)
	}

	_ = lock1.Close()

	lock3, already3, err := AcquireSingletonMutex(name)
	if err != nil || already3 || lock3 == nil {
		t.Fatalf("expected AcquireSingletonMutex to succeed after first Close: lock=%v already=%v err=%v", lock3, already3, err)
	}
	_ = lock3.Close()
}

func TestGate_WaitUntilIdle_UnblocksOnRelease(t *testing.T) {
	mutexName := fmt.Sprintf(`Local\ASBoosterWaitIdleTest_%d`, time.Now().UnixNano())
	busyFlag := true
	det := NewDetector(
		WithProcessScanner(func() ([]ProcessInfo, error) {
			if busyFlag {
				return []ProcessInfo{
					{PID: 100, PPID: 1, ExeName: "language_server.exe"},
					{PID: 101, PPID: 100, ExeName: "pwsh.exe"},
				}, nil
			}
			return nil, nil
		}),
		WithTurnQuerier(func(time.Time) (int, error) { return 0, nil }),
	)
	gate, err := NewGate(det, GateConfig{
		MutexName:       mutexName,
		PollInterval:    20 * time.Millisecond,
		ReleaseDebounce: 30 * time.Millisecond,
		Enabled:         true,
	})
	if err != nil {
		t.Fatalf("NewGate failed: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go gate.Run(ctx)

	deadline := time.Now().Add(800 * time.Millisecond)
	for time.Now().Before(deadline) && !gate.Status().GateLocked {
		time.Sleep(15 * time.Millisecond)
	}
	if !gate.Status().GateLocked {
		t.Fatalf("expected initial GateLocked=true")
	}

	type waitRes struct {
		st idlegateStatusAlias
		ok bool
	}
	_ = waitRes{}
	doneCh := make(chan bool, 1)
	waitCtx, waitCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer waitCancel()
	go func() {
		st, ok := gate.WaitUntilIdle(waitCtx)
		doneCh <- (ok && !st.GateLocked && !st.Busy)
	}()

	time.Sleep(60 * time.Millisecond)
	busyFlag = false

	select {
	case passed := <-doneCh:
		if !passed {
			t.Fatalf("WaitUntilIdle returned busy/locked status unexpectedly")
		}
	case <-time.After(1500 * time.Millisecond):
		t.Fatal("WaitUntilIdle did not unblock after returning IDLE")
	}
}

type idlegateStatusAlias = GateStatus

func TestQueryConversationDB_IgnoresNotFullyIdleZeroAndWaiting(t *testing.T) {
	if _, err := exec.LookPath("python"); err != nil {
		t.Skip("python required to seed test WAL SQLite database")
	}
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "conversation_summaries.db")
	nowUTC := time.Now().UTC()
	freshTS := nowUTC.Add(-15 * time.Second).Format("2006-01-02 15:04:05.000000+00:00")

	script := fmt.Sprintf(`
import sqlite3
conn = sqlite3.connect(%q)
conn.execute("""CREATE TABLE conversation_summaries (
    conversation_id TEXT PRIMARY KEY,
    status TEXT NOT NULL DEFAULT '',
    not_fully_idle NUMERIC NOT NULL DEFAULT 0,
    killed NUMERIC NOT NULL DEFAULT 0,
    last_modified_time DATETIME NOT NULL
)""")
conn.executemany(
    "INSERT INTO conversation_summaries VALUES (?, ?, ?, ?, ?)",
    [
        ("c-nfi-zero", "CASCADE_RUN_STATUS_RUNNING", 0, 0, %q),
        ("c-waiting", "CASCADE_RUN_STATUS_WAITING_FOR_USER", 1, 0, %q),
        ("c-true-active", "CASCADE_RUN_STATUS_RUNNING", 1, 0, %q),
    ],
)
conn.commit()
conn.close()
`, dbPath, freshTS, freshTS, freshTS)
	if out, err := exec.Command("python", "-c", script).CombinedOutput(); err != nil {
		t.Fatalf("seed sqlite db: %v\n%s", err, string(out))
	}

	count, err := QueryActiveRunningTurns(dbPath, nowUTC.Add(-90*time.Second))
	if err != nil {
		t.Fatalf("QueryActiveRunningTurns failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 active running turn (ignoring not_fully_idle=0 and WAITING), got %d", count)
	}
}

func TestQueryProcessCommandLineWin32_ReadsCurrentProcess(t *testing.T) {
	cmd := queryProcessCommandLineWin32(uint32(os.Getpid()))
	if strings.TrimSpace(cmd) == "" {
		t.Fatalf("expected non-empty command line for current test PID %d", os.Getpid())
	}
}

func TestInspectBrainMidTurnTurns_ProtectsInterStepPauseUnlessTerminalQuotaOrDone(t *testing.T) {
	now := time.Now().UTC()
	writeTranscript := func(root, convID string, mtime time.Time, lines ...string) {
		p := filepath.Join(root, convID, ".system_generated", "logs", "transcript.jsonl")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		content := strings.Join(lines, "\n") + "\n"
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(p, mtime, mtime)
	}

	// 1. Recent tool output (MODEL/GENERIC DONE) awaiting next planner step -> mid-turn BUSY!
	brainBusy := t.TempDir()
	writeTranscript(brainBusy, "conv-mid", now.Add(-4*time.Second),
		`{"step_index":10,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","tool_calls":[{"name":"edit_file"}]}`,
		`{"step_index":11,"source":"MODEL","type":"GENERIC","status":"DONE","created_at":"`+now.Add(-4*time.Second).Format(time.RFC3339)+`"}`,
	)
	if n := InspectBrainMidTurnTurns(brainBusy, now, 20*time.Second); n != 1 {
		t.Fatalf("expected 1 mid-turn conversation after recent tool output, got %d", n)
	}

	// 2. Clean planner text-only reply (no tool_calls) -> turn genuinely completed -> 0!
	brainDone := t.TempDir()
	writeTranscript(brainDone, "conv-done", now.Add(-4*time.Second),
		`{"step_index":12,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","content":"All done"}`,
	)
	if n := InspectBrainMidTurnTurns(brainDone, now, 20*time.Second); n != 0 {
		t.Fatalf("expected 0 mid-turn count after final PLANNER_RESPONSE, got %d", n)
	}

	// 3. Quota exhaustion error -> must NOT block switch -> 0!
	brainQuota := t.TempDir()
	writeTranscript(brainQuota, "conv-quota", now.Add(-3*time.Second),
		`{"step_index":13,"source":"SYSTEM","type":"ERROR_MESSAGE","status":"DONE","error":"HTTP 429 RESOURCE_EXHAUSTED quota exhausted"}`,
	)
	if n := InspectBrainMidTurnTurns(brainQuota, now, 20*time.Second); n != 0 {
		t.Fatalf("expected 0 mid-turn count on quota error so switch proceeds, got %d", n)
	}

	// 4. Stale GENERIC entry (> 20s) -> timed out -> 0!
	brainStale := t.TempDir()
	writeTranscript(brainStale, "conv-stale", now.Add(-45*time.Second),
		`{"step_index":14,"source":"MODEL","type":"GENERIC","status":"DONE"}`,
	)
	if n := InspectBrainMidTurnTurns(brainStale, now, 20*time.Second); n != 0 {
		t.Fatalf("expected 0 mid-turn count for stale transcript, got %d", n)
	}

	// Wire through Detector.WithMidTurnChecker cleanly
	det := NewDetector(
		WithProcessScanner(func() ([]ProcessInfo, error) { return nil, nil }),
		WithHybridTurnQuerier(func(time.Time) (int, string, error) { return 0, TurnSourceLanguageServerRPC, nil }),
		WithMidTurnChecker(func(n time.Time) (int, error) { return InspectBrainMidTurnTurns(brainBusy, n, 20*time.Second), nil }),
		WithClock(func() time.Time { return now }),
	)
	st := det.Probe()
	if !st.Busy || st.ActiveTurnCount != 1 {
		t.Fatalf("expected Detector BUSY from mid-turn inter-step pause, got %+v", st)
	}
}

func TestGate_UnlocksImmediatelyWhenAICreditsOrQuotaStalled(t *testing.T) {
	now := time.Now().UTC()
	brainStalled := t.TempDir()
	tp := filepath.Join(brainStalled, "conv-credits", ".system_generated", "logs", "transcript.jsonl")
	if err := os.MkdirAll(filepath.Dir(tp), 0o755); err != nil {
		t.Fatal(err)
	}
	line := `{"step_index":20,"source":"SYSTEM","type":"ERROR_MESSAGE","status":"DONE","error":"Your AI credits balance is too low to continue."}` + "\n"
	if err := os.WriteFile(tp, []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}

	mid, stalled := InspectBrainTurnActivity(brainStalled, now, 20*time.Second)
	if mid != 0 || !stalled {
		t.Fatalf("expected mid=0 and stalled=true on AI credits exhaustion, got mid=%d stalled=%v", mid, stalled)
	}

	busy := true
	stalledFlag := false
	det := NewDetector(
		WithProcessScanner(func() ([]ProcessInfo, error) { return nil, nil }),
		WithHybridTurnQuerier(func(time.Time) (int, string, error) {
			if busy {
				return 1, TurnSourceLanguageServerRPC, nil
			}
			return 0, TurnSourceLanguageServerRPC, nil
		}),
		WithQuotaStalledChecker(func(time.Time) (bool, error) { return stalledFlag, nil }),
		WithClock(func() time.Time { return now }),
	)
	gate, err := NewGate(det, GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASQuotaStallUnlock_%d`, time.Now().UnixNano()),
		PollInterval:    20 * time.Millisecond,
		ReleaseDebounce: 10 * time.Second, // Very long debounce that MUST be bypassed on quota stall!
		Enabled:         true,
	})
	if err != nil {
		t.Fatalf("NewGate: %v", err)
	}
	defer gate.Close()

	gate.EvaluateOnce()
	if !gate.Status().GateLocked {
		t.Fatal("expected gate locked while BUSY")
	}

	busy = false
	stalledFlag = true
	gate.EvaluateOnce()
	stGate := gate.Status()
	if stGate.GateLocked {
		t.Fatalf("expected immediate unlock on QuotaStalled despite 10s ReleaseDebounce, still locked: %+v", stGate)
	}
}

func TestIsAntigravityDesktopProcess_ExcludesHeadlessNodeSidecarsWhileProtectingDesktopUI(t *testing.T) {
	cases := []struct {
		name string
		exe  string
		cmd  string
		want bool
	}{
		{
			name: "Electron main process",
			exe:  "Antigravity.exe",
			cmd:  `"C:\Users\Dev\AppData\Local\Programs\Antigravity\Antigravity.exe"`,
			want: true,
		},
		{
			name: "Electron main with workspace path containing mcp/codegraph keywords",
			exe:  `C:\Users\Dev\AppData\Local\Programs\Antigravity\Antigravity.exe`,
			cmd:  `"C:\Users\Dev\AppData\Local\Programs\Antigravity\Antigravity.exe" "D:\projects\codegraph-mcp-server"`,
			want: true,
		},
		{
			name: "Electron renderer holding app.asar",
			exe:  "Antigravity.exe",
			cmd:  `"C:\Users\Dev\AppData\Local\Programs\Antigravity\Antigravity.exe" --type=renderer --app-path="C:\Users\Dev\AppData\Local\Programs\Antigravity\resources\app.asar"`,
			want: true,
		},
		{
			name: "Unreadable cross-IL command line fails closed as desktop process",
			exe:  "Antigravity.exe",
			cmd:  "",
			want: true,
		},
		{
			name: "Orphaned agy-node.cmd ELECTRON_RUN_AS_NODE sidecar_sdk worker",
			exe:  "Antigravity.exe",
			cmd:  `"C:\Users\Dev\AppData\Local\Programs\Antigravity\Antigravity.exe"  --import=file:///C:/Users/Dev/.gemini/antigravity/lib/node_modules/sidecar_sdk/register_loader.js main.mjs`,
			want: false,
		},
		{
			name: "Non-Antigravity executable",
			exe:  "node.exe",
			cmd:  `"C:\Program Files\nodejs\node.exe" index.js`,
			want: false,
		},
	}
	for _, tc := range cases {
		if got := IsAntigravityDesktopProcess(tc.exe, tc.cmd); got != tc.want {
			t.Fatalf("%s: IsAntigravityDesktopProcess(%q, %q) = %v, want %v", tc.name, tc.exe, tc.cmd, got, tc.want)
		}
	}
}

func TestInspectHotSwapDropReason_HandlesCanceledErrorAndCleanBoundaries(t *testing.T) {
	brainDir := t.TempDir()
	write := func(id, body string) {
		p := filepath.Join(brainDir, id, ".system_generated", "logs", "transcript.jsonl")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("clean-done", `{"source":"USER","type":"USER_INPUT","text":"hi"}`+"\n"+
		`{"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","tool_calls":[]}`+"\n")
	write("awaiting-first-step", `{"source":"USER","type":"USER_INPUT","text":"hi"}`+"\n")
	write("mid-tool-call", `{"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","tool_calls":[{"name":"read_file"}]}`+"\n")
	write("generic-error-no-field", `{"source":"MODEL","type":"GENERIC","status":"ERROR","content":"FAIL interrupted"}`+"\n")
	write("generic-canceled", `{"source":"MODEL","type":"GENERIC","status":"CANCELED","content":"Step was canceled"}`+"\n")
	write("planner-cancelled-uk", `{"source":"MODEL","type":"PLANNER_RESPONSE","status":"CANCELLED","content":"aborted"}`+"\n")

	if r := InspectHotSwapDropReason("", "clean-done", true); r != "" {
		t.Fatalf("expected empty brainDir -> empty reason, got %q", r)
	}
	if r := InspectHotSwapDropReason(brainDir, "missing-conv", true); r != "" {
		t.Fatalf("expected missing transcript -> empty reason, got %q", r)
	}
	if r := InspectHotSwapDropReason(brainDir, "clean-done", true); r != "" {
		t.Fatalf("expected clean PLANNER_RESPONSE completion -> empty reason, got %q", r)
	}
	if r := InspectHotSwapDropReason(brainDir, "awaiting-first-step", true); r != "" {
		t.Fatalf("expected bare USER_INPUT -> empty reason, got %q", r)
	}
	if r := InspectHotSwapDropReason(brainDir, "mid-tool-call", false); r != "interrupted" {
		t.Fatalf("expected mid-tool-call -> interrupted, got %q", r)
	}
	if r := InspectHotSwapDropReason(brainDir, "generic-error-no-field", false); r == "" {
		t.Fatal("expected generic status=ERROR without error field to report drop reason")
	}
	if r := InspectConversationInterruptReason(brainDir, "generic-error-no-field"); r == "" {
		t.Fatal("expected InspectConversationInterruptReason to detect generic status=ERROR")
	}
	if r := InspectHotSwapDropReason(brainDir, "generic-canceled", true); r == "" {
		t.Fatal("expected allowCanceled=true to detect CANCELED step during hot-swap window")
	}
	if r := InspectHotSwapDropReason(brainDir, "planner-cancelled-uk", true); r == "" {
		t.Fatal("expected allowCanceled=true to detect UK-spelled CANCELLED step during hot-swap window")
	}
	if r := InspectHotSwapDropReason(brainDir, "generic-canceled", false); r != "" {
		t.Fatalf("expected allowCanceled=false to ignore manual user CANCELED step, got %q", r)
	}
}

func TestDetector_IgnoresPersistentMCPStdioChildren(t *testing.T) {
	det := NewDetector(
		WithProcessScanner(func() ([]ProcessInfo, error) {
			return []ProcessInfo{
				{PID: 40396, PPID: 1, ExeName: "language_server.exe", CommandLine: "language_server.exe --port 50274"},
				{PID: 24400, PPID: 40396, ExeName: "python.exe", CommandLine: `C:\Python313\python.exe -m litmatch_web_mcp.mcp_server`},
				{PID: 9340, PPID: 40396, ExeName: "node.exe", CommandLine: `C:\Users\Dev\scoop\apps\nodejs-lts\current\node.exe C:\Users\Dev\scoop\apps\rea-agents\node_modules\rea-agents\scripts\rea.mjs mcp`},
				{PID: 18800, PPID: 40396, ExeName: "cua.exe", CommandLine: `C:\Users\Dev\.cua\bin\cua.exe mcp`},
				{PID: 19900, PPID: 40396, ExeName: "fastsh.exe", CommandLine: `C:\Users\Dev\AppData\Local\fastsh\fastsh.exe mcp`},
			}, nil
		}),
		WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			return 0, 0, TurnSourceLanguageServerRPC, nil
		}),
	)

	st := det.Probe()
	if st.Busy || st.ActiveRanCount != 0 {
		t.Fatalf("expected persistent MCP stdio servers to be ignored by IdleGate, got Busy=%v ActiveRanPIDs=%v Reason=%q", st.Busy, st.ActiveRanPIDs, st.Reason)
	}
}

func TestQueryDetailedLiveTurnsFromDir_ProtectsMultiMinuteDeepThinkingBeyond90sWhileKeepingSQLite90sCutoff(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 22, 21, 0, time.UTC)
	sqliteCutoff := now.Add(-90 * time.Second) // 90s default Detector turnFreshWindow

	// Exact reproduction of 19:22:21 incident: subagent started deep thinking step 100s ago (> 90s sqliteCutoff, < 30m LiveRPCTurnFreshWindow),
	// while an orphaned zombie trajectory has not modified for 45 minutes (> 30m LiveRPCTurnFreshWindow).
	thinkingStarted := now.Add(-100 * time.Second).Format(time.RFC3339Nano)
	zombieStarted := now.Add(-45 * time.Minute).Format(time.RFC3339Nano)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"trajectorySummaries": map[string]any{
				"parent-idle": map[string]any{
					"status":             "CASCADE_RUN_STATUS_IDLE",
					"lastModifiedTime":   thinkingStarted,
					"trajectoryMetadata": map[string]any{"rootConversationId": "parent-idle"},
				},
				"subagent-deep-thinking-100s": map[string]any{
					"status":             "CASCADE_RUN_STATUS_RUNNING",
					"lastModifiedTime":   thinkingStarted,
					"trajectoryMetadata": map[string]any{"rootConversationId": "parent-idle"},
				},
				"zombie-45m": map[string]any{
					"status":             "CASCADE_RUN_STATUS_RUNNING",
					"lastModifiedTime":   zombieStarted,
					"trajectoryMetadata": map[string]any{"rootConversationId": "zombie-45m"},
				},
			},
		})
	}))
	defer srv.Close()

	var port int
	if _, err := fmt.Sscanf(srv.URL, "http://127.0.0.1:%d", &port); err != nil {
		t.Fatalf("parse port from %q: %v", srv.URL, err)
	}
	daemonDir := t.TempDir()
	hubRaw := fmt.Sprintf(`{"pid":4242,"httpPort":%d,"csrfToken":"csrf-test"}`, port)
	if err := os.WriteFile(filepath.Join(daemonDir, "hub_4242.json"), []byte(hubRaw), 0o600); err != nil {
		t.Fatal(err)
	}

	roots, subs, src, err := QueryDetailedLiveTurnsFromDir(
		daemonDir,
		func(pid uint32) bool { return pid == 4242 },
		now,
		sqliteCutoff,
		func(gotCutoff time.Time) (int, error) {
			t.Fatalf("sqliteFallback must not run when live RPC hub responds")
			return 0, nil
		},
	)
	if err != nil {
		t.Fatalf("QueryDetailedLiveTurnsFromDir failed: %v", err)
	}
	if src != TurnSourceLanguageServerRPC || roots != 0 || subs != 1 {
		t.Fatalf("expected 100s deep-thinking subagent to remain active (roots=0, subs=1, src=language_server_rpc) and 45m zombie filtered, got roots=%d subs=%d src=%q", roots, subs, src)
	}

	// When no live hub is alive, fallback MUST still receive the strict 90s sqliteCutoff!
	var fallbackGotCutoff time.Time
	rootsFB, subsFB, srcFB, errFB := QueryDetailedLiveTurnsFromDir(
		daemonDir,
		func(uint32) bool { return false },
		now,
		sqliteCutoff,
		func(gotCutoff time.Time) (int, error) {
			fallbackGotCutoff = gotCutoff
			return 1, nil
		},
	)
	if errFB != nil || srcFB != TurnSourceSQLiteFallback || rootsFB != 1 || subsFB != 0 || !fallbackGotCutoff.Equal(sqliteCutoff) {
		t.Fatalf("expected SQLite fallback with strict 90s cutoff %v, got roots=%d subs=%d src=%q cutoff=%v err=%v", sqliteCutoff, rootsFB, subsFB, srcFB, fallbackGotCutoff, errFB)
	}
}

func TestQueryDetailedLiveTurnsFromDirWithSummaryDB_ProtectsNotFullyIdleHandoffsAndZeroTimestampSQLite(t *testing.T) {
	if _, err := exec.LookPath("python"); err != nil {
		t.Skip("python required to seed test SQLite database")
	}
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "conversation_summaries.db")
	nowUTC := time.Date(2026, 12, 15, 14, 38, 0, 0, time.UTC)
	freshSQLiteTS := nowUTC.Add(-20 * time.Second).Format("2006-01-02 15:04:05.000000+00:00")
	staleSQLiteTS := nowUTC.Add(-45 * time.Minute).Format("2006-01-02 15:04:05.000000+00:00")
	freshRPCTS := nowUTC.Add(-20 * time.Second).Format(time.RFC3339Nano)
	staleRPCTS := nowUTC.Add(-45 * time.Minute).Format(time.RFC3339Nano)

	script := fmt.Sprintf(`
import sqlite3
conn = sqlite3.connect(%q)
conn.execute("""CREATE TABLE conversation_summaries (
    conversation_id TEXT PRIMARY KEY,
    parent_conversation_id TEXT NOT NULL DEFAULT '',
    nesting_depth INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT '',
    not_fully_idle NUMERIC NOT NULL DEFAULT 0,
    killed NUMERIC NOT NULL DEFAULT 0,
    last_modified_time DATETIME NOT NULL
)""")
conn.executemany(
    "INSERT INTO conversation_summaries VALUES (?, ?, ?, ?, ?, ?, ?)",
    [
        ("root-handoff", "", 0, "CASCADE_RUN_STATUS_IDLE", 1, 0, %q),
        ("sub-l1-handoff", "root-handoff", 1, "CASCADE_RUN_STATUS_IDLE", 1, 0, %q),
        ("sub-zero-running", "sub-l1-handoff", 2, "CASCADE_RUN_STATUS_RUNNING", 1, 0, "0001-01-01 00:00:00+00:00"),
        ("stale-orphan-nfi", "", 0, "CASCADE_RUN_STATUS_IDLE", 1, 0, %q),
        ("killed-nfi", "", 0, "CASCADE_RUN_STATUS_IDLE", 1, 1, %q),
        ("unknown-not-in-ls", "", 0, "CASCADE_RUN_STATUS_IDLE", 1, 0, %q),
        ("fully-idle-done", "", 0, "CASCADE_RUN_STATUS_IDLE", 0, 0, %q),
    ],
)
conn.commit()
conn.close()
`, dbPath, freshSQLiteTS, freshSQLiteTS, staleSQLiteTS, freshSQLiteTS, freshSQLiteTS, freshSQLiteTS)
	if out, err := exec.Command("python", "-c", script).CombinedOutput(); err != nil {
		t.Fatalf("seed sqlite db: %v\n%s", err, string(out))
	}

	// 1. SQLite fallback QueryActiveRunningTurns MUST count newly spawned subagent with 0001-01-01 zero timestamp!
	runCount, err := QueryActiveRunningTurns(dbPath, nowUTC.Add(-90*time.Second))
	if err != nil || runCount != 1 {
		t.Fatalf("expected QueryActiveRunningTurns=1 for 0001-01-01 running subagent, got count=%d err=%v", runCount, err)
	}

	// 2. Simulate subagent->parent send_message handoff gap: sub-zero-running just finished (IDLE in LS), while
	// root-handoff and sub-l1-handoff both have status=CASCADE_RUN_STATUS_IDLE in GetAllCascadeTrajectories
	// and not_fully_idle=1 in conversation_summaries.db (BL/DIL queued reactive wakeup)!
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"trajectorySummaries": map[string]any{
					"root-handoff": map[string]any{
						"status":             "CASCADE_RUN_STATUS_IDLE",
						"lastModifiedTime":   freshRPCTS,
						"trajectoryMetadata": map[string]any{"rootConversationId": "root-handoff"},
					},
					"sub-l1-handoff": map[string]any{
						"status":             "CASCADE_RUN_STATUS_IDLE",
						"lastModifiedTime":   freshRPCTS,
						"trajectoryMetadata": map[string]any{"rootConversationId": "root-handoff"},
					},
					"stale-orphan-nfi": map[string]any{
						"status":             "CASCADE_RUN_STATUS_IDLE",
						"lastModifiedTime":   staleRPCTS,
						"trajectoryMetadata": map[string]any{"rootConversationId": "stale-orphan-nfi"},
					},
					"fully-idle-done": map[string]any{
						"status":             "CASCADE_RUN_STATUS_IDLE",
						"lastModifiedTime":   freshRPCTS,
						"trajectoryMetadata": map[string]any{"rootConversationId": "fully-idle-done"},
					},
				},
			})
		case "/exa.language_server_pb.LanguageServerService/ListBackgroundTasks":
			_ = json.NewEncoder(w).Encode(map[string]any{})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	var port int
	if _, err := fmt.Sscanf(srv.URL, "http://127.0.0.1:%d", &port); err != nil {
		t.Fatalf("parse port: %v", err)
	}
	daemonDir := t.TempDir()
	hubRaw := fmt.Sprintf(`{"pid":7777,"httpPort":%d,"csrfToken":"csrf-test"}`, port)
	if err := os.WriteFile(filepath.Join(daemonDir, "hub_7777.json"), []byte(hubRaw), 0o600); err != nil {
		t.Fatal(err)
	}

	roots, subs, src, err := QueryDetailedLiveTurnsFromDirWithSummaryDB(
		daemonDir,
		dbPath,
		func(pid uint32) bool { return pid == 7777 },
		nowUTC,
		nowUTC.Add(-90*time.Second),
		nil,
	)
	if err != nil {
		t.Fatalf("QueryDetailedLiveTurnsFromDirWithSummaryDB failed: %v", err)
	}
	if src != TurnSourceLanguageServerRPC || roots != 1 || subs != 1 {
		t.Fatalf("expected roots=1 (root-handoff) and subs=1 (sub-l1-handoff) during IDLE+not_fully_idle=1 handoff with stale/killed/unknown filtered, got roots=%d subs=%d src=%q", roots, subs, src)
	}
}

func TestQueryDetailedLiveTurnsFromDirWithSummaryDB_LongWaitAncestorHandoffAndBackgroundTaskWakeup(t *testing.T) {
	if _, err := exec.LookPath("python"); err != nil {
		t.Skip("python required to seed test SQLite database")
	}
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "conversation_summaries.db")
	nowUTC := time.Date(2026, 12, 15, 15, 45, 0, 0, time.UTC)
	root65mAgoSQL := nowUTC.Add(-65 * time.Minute).Format("2006-01-02 15:04:05.000000+00:00")
	subL135mAgoSQL := nowUTC.Add(-35 * time.Minute).Format("2006-01-02 15:04:05.000000+00:00")
	bg45mAgoSQL := nowUTC.Add(-45 * time.Minute).Format("2006-01-02 15:04:05.000000+00:00")
	orphan45mAgoSQL := nowUTC.Add(-45 * time.Minute).Format("2006-01-02 15:04:05.000000+00:00")

	root65mAgoRPC := nowUTC.Add(-65 * time.Minute).Format(time.RFC3339Nano)
	subL135mAgoRPC := nowUTC.Add(-35 * time.Minute).Format(time.RFC3339Nano)
	subL22sAgoRPC := nowUTC.Add(-2 * time.Second).Format(time.RFC3339Nano)
	bg45mAgoRPC := nowUTC.Add(-45 * time.Minute).Format(time.RFC3339Nano)
	orphan45mAgoRPC := nowUTC.Add(-45 * time.Minute).Format(time.RFC3339Nano)

	script := fmt.Sprintf(`
import sqlite3
conn = sqlite3.connect(%q)
conn.execute("""CREATE TABLE conversation_summaries (
    conversation_id TEXT PRIMARY KEY,
    parent_conversation_id TEXT NOT NULL DEFAULT '',
    nesting_depth INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT '',
    not_fully_idle NUMERIC NOT NULL DEFAULT 0,
    killed NUMERIC NOT NULL DEFAULT 0,
    last_modified_time DATETIME NOT NULL
)""")
conn.executemany(
    "INSERT INTO conversation_summaries VALUES (?, ?, ?, ?, ?, ?, ?)",
    [
        ("root-long-wait", "", 0, "CASCADE_RUN_STATUS_IDLE", 1, 0, %q),
        ("sub-l1-long-wait", "root-long-wait", 1, "CASCADE_RUN_STATUS_IDLE", 1, 0, %q),
        ("sub-l2-just-done", "sub-l1-long-wait", 2, "CASCADE_RUN_STATUS_IDLE", 0, 0, %q),
        ("root-bg-45m", "", 0, "CASCADE_RUN_STATUS_IDLE", 1, 0, %q),
        ("stale-orphan-45m", "", 0, "CASCADE_RUN_STATUS_IDLE", 1, 0, %q),
    ],
)
conn.commit()
conn.close()
`, dbPath, root65mAgoSQL, subL135mAgoSQL, subL22sAgoRPC, bg45mAgoSQL, orphan45mAgoSQL)
	if out, err := exec.Command("python", "-c", script).CombinedOutput(); err != nil {
		t.Fatalf("seed sqlite db: %v\n%s", err, string(out))
	}

	var mu sync.Mutex
	bgTaskActive := true
	rootStatus := "CASCADE_RUN_STATUS_IDLE"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		curBG := bgTaskActive
		curRootSt := rootStatus
		mu.Unlock()
		switch r.URL.Path {
		case "/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"trajectorySummaries": map[string]any{
					"root-long-wait": map[string]any{
						"status":             curRootSt,
						"stepCount":          9757,
						"lastModifiedTime":   root65mAgoRPC,
						"trajectoryMetadata": map[string]any{"rootConversationId": "root-long-wait"},
					},
					"sub-l1-long-wait": map[string]any{
						"status":           "CASCADE_RUN_STATUS_IDLE",
						"stepCount":        12,
						"lastModifiedTime": subL135mAgoRPC,
						"trajectoryMetadata": map[string]any{
							"parentConversationId": "root-long-wait",
							"rootConversationId":   "root-long-wait",
							"nestingDepth":         1,
						},
					},
					"sub-l2-just-done": map[string]any{
						"status":           "CASCADE_RUN_STATUS_IDLE",
						"stepCount":        45,
						"lastModifiedTime": subL22sAgoRPC,
						"trajectoryMetadata": map[string]any{
							"parentConversationId": "sub-l1-long-wait",
							"rootConversationId":   "root-long-wait",
							"nestingDepth":         2,
						},
					},
					"root-bg-45m": map[string]any{
						"status":             "CASCADE_RUN_STATUS_IDLE",
						"stepCount":          8,
						"lastModifiedTime":   bg45mAgoRPC,
						"trajectoryMetadata": map[string]any{"rootConversationId": "root-bg-45m"},
					},
					"stale-orphan-45m": map[string]any{
						"status":             "CASCADE_RUN_STATUS_IDLE",
						"stepCount":          3,
						"lastModifiedTime":   orphan45mAgoRPC,
						"trajectoryMetadata": map[string]any{"rootConversationId": "stale-orphan-45m"},
					},
				},
			})
		case "/exa.language_server_pb.LanguageServerService/ListBackgroundTasks":
			if curBG {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"tasks": []any{map[string]any{"conversationId": "root-bg-45m"}},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	var port int
	if _, err := fmt.Sscanf(srv.URL, "http://127.0.0.1:%d", &port); err != nil {
		t.Fatalf("parse port: %v", err)
	}
	daemonDir := t.TempDir()
	hubRaw := fmt.Sprintf(`{"pid":8888,"httpPort":%d,"csrfToken":"csrf-test"}`, port)
	if err := os.WriteFile(filepath.Join(daemonDir, "hub_8888.json"), []byte(hubRaw), 0o600); err != nil {
		t.Fatal(err)
	}

	// Poll 1: sub-l2-just-done finished 2s ago (IDLE, not_fully_idle=0), handing off to sub-l1-long-wait (35m old)
	// and root-long-wait (65m old), while root-bg-45m owns a running background task.
	roots1, subs1, src1, err1 := QueryDetailedLiveTurnsFromDirWithSummaryDB(
		daemonDir, dbPath, func(pid uint32) bool { return pid == 8888 }, nowUTC, nowUTC.Add(-90*time.Second), nil,
	)
	if err1 != nil || src1 != TurnSourceLanguageServerRPC || roots1 != 2 || subs1 != 1 {
		t.Fatalf("poll 1 expected roots=2 (root-long-wait + root-bg-45m) and subs=1 (sub-l1-long-wait) with stale-orphan-45m excluded, got roots=%d subs=%d src=%q err=%v", roots1, subs1, src1, err1)
	}

	// Poll 2 (50ms later): 45m background task just finished (ListBackgroundTasks empty) while root-bg-45m is in
	// not_fully_idle=1 wakeup handoff, and root-long-wait just flipped to RUNNING before committing a new step timestamp!
	mu.Lock()
	bgTaskActive = false
	rootStatus = "CASCADE_RUN_STATUS_RUNNING"
	mu.Unlock()

	roots2, subs2, src2, err2 := QueryDetailedLiveTurnsFromDirWithSummaryDB(
		daemonDir, dbPath, func(pid uint32) bool { return pid == 8888 }, nowUTC.Add(50*time.Millisecond), nowUTC.Add(-90*time.Second), nil,
	)
	if err2 != nil || src2 != TurnSourceLanguageServerRPC || roots2 != 2 || subs2 != 1 {
		t.Fatalf("poll 2 expected roots=2 (root-long-wait post-wakeup RUNNING + root-bg-45m post-task wakeup handoff) and subs=1, got roots=%d subs=%d src=%q err=%v", roots2, subs2, src2, err2)
	}
}

func TestIsLanguageServerProcessAlive_RejectsReusedPIDAndMarkQuotaStallHandled(t *testing.T) {
	selfPID := uint32(os.Getpid())
	if !IsProcessAlive(selfPID) {
		t.Fatalf("expected IsProcessAlive(%d)=true for current test process", selfPID)
	}
	if IsLanguageServerProcessAlive(selfPID) {
		t.Fatalf("expected IsLanguageServerProcessAlive(%d)=false for non-language_server test process (PID reuse guard)", selfPID)
	}
	if lsPIDs, err := FindLanguageServerPIDs(); err == nil && len(lsPIDs) > 0 {
		if !IsLanguageServerProcessAlive(lsPIDs[0]) {
			t.Fatalf("expected IsLanguageServerProcessAlive(%d)=true for live language_server PID", lsPIDs[0])
		}
	}

	// Verify InspectBrainTurnActivityDetailed + Gate.MarkQuotaStallHandled suppress pre-switch 429 stalls
	// while still detecting any newer post-switch 429 stall.
	brainDir := t.TempDir()
	tp := filepath.Join(brainDir, "conv-stalled", ".system_generated", "logs", "transcript.jsonl")
	if err := os.MkdirAll(filepath.Dir(tp), 0o700); err != nil {
		t.Fatal(err)
	}
	stallTime1 := time.Now().Add(-10 * time.Second).Truncate(time.Second)
	if err := os.WriteFile(tp, []byte(`{"type":"ERROR_MESSAGE","error":"HTTP 429 RESOURCE_EXHAUSTED"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(tp, stallTime1, stallTime1); err != nil {
		t.Fatal(err)
	}

	_, stalled, gotAt := InspectBrainTurnActivityDetailed(brainDir, time.Now(), 60*time.Second)
	if !stalled || !gotAt.Equal(stallTime1) {
		t.Fatalf("expected stalled=true at %v, got stalled=%v at=%v", stallTime1, stalled, gotAt)
	}

	det := NewDetector(
		WithProcessScanner(func() ([]ProcessInfo, error) { return nil, nil }),
		WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			return 0, 0, TurnSourceLanguageServerRPC, nil
		}),
		WithQuotaStalledDetailedChecker(func(now time.Time) (bool, time.Time, error) {
			_, st, at := InspectBrainTurnActivityDetailed(brainDir, now, 60*time.Second)
			return st, at, nil
		}),
	)
	gate, err := NewGate(det, GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASStallHandled_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 50 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()

	gate.EvaluateOnce()
	if !gate.Status().QuotaStalled {
		t.Fatal("expected initial QuotaStalled=true before switch")
	}

	switchDoneAt := stallTime1.Add(2 * time.Second)
	gate.MarkQuotaStallHandled(switchDoneAt)
	gate.EvaluateOnce()
	if gate.Status().QuotaStalled {
		t.Fatal("expected pre-switch QuotaStalled to be cleared after MarkQuotaStallHandled")
	}

	// A newer post-switch 429 stall MUST re-raise QuotaStalled=true immediately.
	stallTime2 := switchDoneAt.Add(3 * time.Second)
	if err := os.Chtimes(tp, stallTime2, stallTime2); err != nil {
		t.Fatal(err)
	}
	gate.EvaluateOnce()
	if !gate.Status().QuotaStalled {
		t.Fatal("expected newer post-switch 429 error to raise QuotaStalled=true")
	}
}

func TestQueryDetailedLiveTurnsStepsAndTitles_ResolvesActiveRootVietnameseTitles(t *testing.T) {
	if _, err := exec.LookPath("python"); err != nil {
		t.Skip("python required to seed test SQLite database")
	}
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "conversation_summaries.db")
	nowUTC := time.Date(2026, 12, 16, 5, 20, 0, 0, time.UTC)
	freshSQLiteTS := nowUTC.Add(-15 * time.Second).Format("2006-01-02 15:04:05.000000+00:00")
	oldRootSQLiteTS := nowUTC.Add(-3 * time.Hour).Format("2006-01-02 15:04:05.000000+00:00")
	freshRPCTS := nowUTC.Add(-15 * time.Second).Format(time.RFC3339Nano)
	oldRootRPCTS := nowUTC.Add(-3 * time.Hour).Format(time.RFC3339Nano)

	script := fmt.Sprintf(`
import sqlite3
conn = sqlite3.connect(%q)
conn.execute("""CREATE TABLE conversation_summaries (
    conversation_id TEXT PRIMARY KEY,
    title TEXT NOT NULL DEFAULT '',
    parent_conversation_id TEXT NOT NULL DEFAULT '',
    nesting_depth INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT '',
    not_fully_idle NUMERIC NOT NULL DEFAULT 0,
    killed NUMERIC NOT NULL DEFAULT 0,
    last_modified_time DATETIME NOT NULL
)""")
conn.executemany(
    "INSERT INTO conversation_summaries VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
    [
        ("root-meditation", "Phối khí Thiền định & Cân bằng Âm thanh", "", 0, "CASCADE_RUN_STATUS_RUNNING", 1, 0, %q),
        ("root-teamwork", "Hoàn thiện Bản Hòa tấu Jazz Ballad", "", 0, "CASCADE_RUN_STATUS_IDLE", 1, 0, %q),
        ("sub-teamwork-1", "", "root-teamwork", 1, "CASCADE_RUN_STATUS_RUNNING", 1, 0, %q),
        ("root-idle-done", "Phiên đã xong hoàn toàn", "", 0, "CASCADE_RUN_STATUS_IDLE", 0, 0, %q),
    ],
)
conn.commit()
conn.close()
`, dbPath, freshSQLiteTS, oldRootSQLiteTS, freshSQLiteTS, freshSQLiteTS)
	if out, err := exec.Command("python", "-c", script).CombinedOutput(); err != nil {
		t.Fatalf("seed sqlite db: %v\n%s", err, string(out))
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"trajectorySummaries": map[string]any{
					"root-meditation": map[string]any{
						"status":             "CASCADE_RUN_STATUS_RUNNING",
						"stepCount":          120,
						"lastModifiedTime":   freshRPCTS,
						"trajectoryMetadata": map[string]any{"rootConversationId": "root-meditation"},
					},
					"root-teamwork": map[string]any{
						"status":             "CASCADE_RUN_STATUS_IDLE",
						"stepCount":          40,
						"lastModifiedTime":   oldRootRPCTS,
						"trajectoryMetadata": map[string]any{"rootConversationId": "root-teamwork"},
					},
					"sub-teamwork-1": map[string]any{
						"status":           "CASCADE_RUN_STATUS_RUNNING",
						"stepCount":        18,
						"lastModifiedTime": freshRPCTS,
						"trajectoryMetadata": map[string]any{
							"parentConversationId": "root-teamwork",
							"rootConversationId":   "root-teamwork",
							"nestingDepth":         1,
						},
					},
					"root-idle-done": map[string]any{
						"status":             "CASCADE_RUN_STATUS_IDLE",
						"stepCount":          10,
						"lastModifiedTime":   freshRPCTS,
						"trajectoryMetadata": map[string]any{"rootConversationId": "root-idle-done"},
					},
				},
			})
		case "/exa.language_server_pb.LanguageServerService/ListBackgroundTasks":
			_ = json.NewEncoder(w).Encode(map[string]any{})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	var port int
	if _, err := fmt.Sscanf(srv.URL, "http://127.0.0.1:%d", &port); err != nil {
		t.Fatalf("parse port: %v", err)
	}
	daemonDir := t.TempDir()
	hubRaw := fmt.Sprintf(`{"pid":9991,"httpPort":%d,"csrfToken":"csrf-title"}`, port)
	if err := os.WriteFile(filepath.Join(daemonDir, "hub_9991.json"), []byte(hubRaw), 0o600); err != nil {
		t.Fatal(err)
	}

	roots, subs, steps, titles, src, err := QueryDetailedLiveTurnsStepsAndTitlesFromDirWithSummaryDB(
		daemonDir, dbPath, func(pid uint32) bool { return pid == 9991 }, nowUTC, nowUTC.Add(-90*time.Second), nil,
	)
	if err != nil || src != TurnSourceLanguageServerRPC || roots != 2 || subs != 1 || steps != 178 {
		t.Fatalf("expected roots=2 subs=1 steps=178, got roots=%d subs=%d steps=%d src=%q err=%v", roots, subs, steps, src, err)
	}
	if len(titles) != 2 || titles[0] != "Hoàn thiện Bản Hòa tấu Jazz Ballad" || titles[1] != "Phối khí Thiền định & Cân bằng Âm thanh" {
		t.Fatalf("expected 2 Vietnamese root titles sorted cleanly, got %#v", titles)
	}

	det := NewDetector(
		WithProcessScanner(func() ([]ProcessInfo, error) { return nil, nil }),
		WithDetailedTurnStepTitleQuerier(func(cutoff time.Time) (int, int, int, []string, string, error) {
			return QueryDetailedLiveTurnsStepsAndTitlesFromDirWithSummaryDB(
				daemonDir, dbPath, func(pid uint32) bool { return pid == 9991 }, nowUTC, cutoff, nil,
			)
		}),
	)
	gate, err := NewGate(det, GateConfig{
		MutexName:       fmt.Sprintf(`Local\ASTitles_%d`, time.Now().UnixNano()),
		Enabled:         true,
		ReleaseDebounce: 25 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	gate.EvaluateOnce()
	gst := gate.Status()
	if len(gst.ActiveTitles) != 2 || gst.ActiveTitles[0] != "Hoàn thiện Bản Hòa tấu Jazz Ballad" {
		t.Fatalf("expected GateStatus.ActiveTitles populated, got %#v", gst.ActiveTitles)
	}
}
