package idlegate

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMidTurnTranscriptWindow_ProtectsDeepThinking25sToolErrorAndUserInput(t *testing.T) {
	now := time.Now().UTC()
	if DefaultMidTurnTranscriptWindow < 45*time.Second {
		t.Fatalf("expected DefaultMidTurnTranscriptWindow >= 45s to cover 22s+ deep-thinking pauses, got %v", DefaultMidTurnTranscriptWindow)
	}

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

	// 1. 25s deep-thinking pause after tool result (exact reproduction of 21:34:04 -> 21:34:26 22.0s incident)
	brainDeepThink := t.TempDir()
	writeTranscript(brainDeepThink, "conv-25s-think", now.Add(-25*time.Second),
		`{"step_index":14125,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","tool_calls":[{"name":"call_mcp_tool"}]}`,
		`{"step_index":14126,"source":"MODEL","type":"GENERIC","status":"DONE","content":"[1ms · built-in]"}`,
	)
	if n := InspectBrainMidTurnTurns(brainDeepThink, now, DefaultMidTurnTranscriptWindow); n != 1 {
		t.Fatalf("expected 25s deep-thinking gap after GENERIC DONE to remain BUSY (1), got %d", n)
	}

	// 2. Non-quota tool execution error (MODEL/GENERIC status=ERROR, e.g. pytest failure or PowerShell syntax error)
	// returned to the model for self-correction MUST still be classified as mid-turn BUSY!
	brainToolErr := t.TempDir()
	writeTranscript(brainToolErr, "conv-tool-err", now.Add(-10*time.Second),
		`{"step_index":13837,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","tool_calls":[{"name":"run_command"}]}`,
		`{"step_index":13838,"source":"MODEL","type":"GENERIC","status":"ERROR","error":"exit status 1","content":"Missing type name after '['."}`,
	)
	if n := InspectBrainMidTurnTurns(brainToolErr, now, DefaultMidTurnTranscriptWindow); n != 1 {
		t.Fatalf("expected non-quota tool failure (GENERIC ERROR) awaiting next planner step to be mid-turn BUSY (1), got %d", n)
	}

	// 3. Fresh USER_INPUT step awaiting first PLANNER_RESPONSE during initial deep thinking MUST be protected!
	brainUserPrompt := t.TempDir()
	writeTranscript(brainUserPrompt, "conv-user-prompt", now.Add(-12*time.Second),
		`{"step_index":14389,"source":"USER","type":"USER_INPUT","status":"DONE","content":"<USER_REQUEST>\nDebug vấn đề\n</USER_REQUEST>"}`,
	)
	if n := InspectBrainMidTurnTurns(brainUserPrompt, now, DefaultMidTurnTranscriptWindow); n != 1 {
		t.Fatalf("expected fresh USER_INPUT awaiting initial PLANNER_RESPONSE to be mid-turn BUSY (1), got %d", n)
	}
	// Characterization parity: InspectConversationInterruptReason on bare USER_INPUT must still return ""!
	if reason := InspectConversationInterruptReason(brainUserPrompt, "conv-user-prompt"); reason != "" {
		t.Fatalf("expected InspectConversationInterruptReason on bare USER_INPUT to remain empty, got %q", reason)
	}

	// 4. Quota error in GENERIC or ERROR_MESSAGE must NEVER block failover/switch (0, stalled=true)!
	brainQuota := t.TempDir()
	writeTranscript(brainQuota, "conv-quota", now.Add(-5*time.Second),
		`{"step_index":20,"source":"SYSTEM","type":"ERROR_MESSAGE","status":"DONE","error":"Your AI credits balance is too low to continue."}`,
	)
	midQ, stalledQ := InspectBrainTurnActivity(brainQuota, now, DefaultMidTurnTranscriptWindow)
	if midQ != 0 || !stalledQ {
		t.Fatalf("expected quota exhaustion to report mid=0 stalled=true, got mid=%d stalled=%v", midQ, stalledQ)
	}
}

func TestQueryDetailedLiveTurns_RecoversTimedOutSecondHubViaFallback(t *testing.T) {
	now := time.Now().UTC()
	daemonDir := t.TempDir()

	// Hub 101 responds immediately with 0 active trajectories.
	idleHubSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"trajectorySummaries": map[string]any{
				"idle-conv": map[string]any{
					"status":           "CASCADE_RUN_STATUS_IDLE",
					"lastModifiedTime": now.Add(-10 * time.Minute).Format(time.RFC3339Nano),
				},
			},
		})
	}))
	defer idleHubSrv.Close()
	uIdle := mustParseURL(t, idleHubSrv.URL)

	// Hub 202 fails/times out (503 Service Unavailable) while running an active agent recorded in SQLite fallback!
	busyFailedHubSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "busy serializing trajectory", http.StatusServiceUnavailable)
	}))
	defer busyFailedHubSrv.Close()
	uFailed := mustParseURL(t, busyFailedHubSrv.URL)

	writeHub := func(name string, pid int, hostPort string) {
		_, portStr, _ := strings.Cut(hostPort, ":")
		raw := `{"pid":` + jsonNumber(pid) + `,"httpPort":` + portStr + `,"csrfToken":"csrf-test"}`
		if err := os.WriteFile(filepath.Join(daemonDir, name), []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeHub("hub_101.json", 101, uIdle.Host)
	writeHub("hub_202.json", 202, uFailed.Host)

	fallbackCalled := false
	roots, subs, _, _, src, err := QueryDetailedLiveTurnsStepsAndTitlesFromDirWithSummaryDB(
		daemonDir,
		"",
		func(pid uint32) bool { return pid == 101 || pid == 202 },
		now,
		now.Add(-90*time.Second),
		func(time.Time) (int, error) {
			fallbackCalled = true
			return 1, nil
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !fallbackCalled || roots+subs < 1 {
		t.Fatalf("expected timed-out second hub to consult sqliteFallback and preserve active turn count >= 1, got fallbackCalled=%v roots=%d subs=%d src=%s", fallbackCalled, roots, subs, src)
	}
}

func TestDetectorProbe_PromotesSQLiteFallbackToTranscriptMidTurnWhenConfirmed(t *testing.T) {
	now := time.Now().UTC()
	det := NewDetector(
		WithProcessScanner(func() ([]ProcessInfo, error) { return nil, nil }),
		WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			return 1, 0, TurnSourceSQLiteFallback, nil
		}),
		WithMidTurnChecker(func(time.Time) (int, error) {
			return 1, nil
		}),
		WithClock(func() time.Time { return now }),
	)
	st := det.Probe()
	if !st.Busy || st.ActiveTurnCount != 1 || st.TurnSource != TurnSourceTranscriptMidTurn {
		t.Fatalf("expected SQLite fallback confirmed by live transcript mid-turn to promote TurnSource=%q, got %+v", TurnSourceTranscriptMidTurn, st)
	}
}

func jsonNumber(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
