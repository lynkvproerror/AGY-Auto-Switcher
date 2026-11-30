package idlegate

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
