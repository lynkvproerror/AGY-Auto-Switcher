package idlegate_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
)

func TestQueryMaxActiveContextTokens(t *testing.T) {
	brainDir := t.TempDir()

	writeTranscript := func(convID string, content string, mtime time.Time) {
		logDir := filepath.Join(brainDir, convID, ".system_generated", "logs")
		if err := os.MkdirAll(logDir, 0o700); err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(logDir, "transcript.jsonl")
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(p, mtime, mtime)
	}

	now := time.Now()
	// Active large-context conversation (>32 KB file, tail holds 432,161 input tokens)
	padding := strings.Repeat(`{"step_index":1,"source":"MODEL","type":"GENERIC","content":"padding_line_data"}`+"\n", 600)
	largeTail := padding +
		`{"step_index":4431,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":432161,"cache_read_tokens":0,"output_tokens":630}` + "\n" +
		`{"step_index":4432,"source":"MODEL","type":"GENERIC","content":"OK"}` + "\n"
	writeTranscript("conv-heavy", largeTail, now.Add(-2*time.Minute))

	// Active cached conversation (15k input + 210k cache_read = 225,000)
	cachedTail := `{"step_index":12,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":15000,"cache_read_tokens":210000,"output_tokens":120}` + "\n"
	writeTranscript("conv-cached", cachedTail, now.Add(-1*time.Minute))

	// Stale huge conversation from yesterday (should be ignored)
	staleTail := `{"step_index":999,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":950000,"cache_read_tokens":0}` + "\n"
	writeTranscript("conv-stale", staleTail, now.Add(-3*time.Hour))

	got := idlegate.QueryMaxActiveContextTokens(brainDir, 15*time.Minute)
	if got != 432161 {
		t.Fatalf("expected max active context tokens = 432161, got %d", got)
	}
}

func TestQueryMaxActiveContextTokensForTrajectories_ExcludesIdleTabsAndIncludesRunningSubagentRoots(t *testing.T) {
	brainDir := t.TempDir()
	writeTranscript := func(convID string, tokens int, mtime time.Time) {
		logDir := filepath.Join(brainDir, convID, ".system_generated", "logs")
		if err := os.MkdirAll(logDir, 0o700); err != nil {
			t.Fatal(err)
		}
		line := `{"step_index":10,"source":"MODEL","type":"PLANNER_RESPONSE","input_tokens":` +
			itoaTest(tokens) + `,"cache_read_tokens":0,"output_tokens":100}` + "\n"
		p := filepath.Join(logDir, "transcript.jsonl")
		if err := os.WriteFile(p, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(p, mtime, mtime)
	}

	now := time.Now().UTC()
	writeTranscript("conv-stopped-450k", 450000, now.Add(-4*time.Minute))
	writeTranscript("conv-running-12k", 12000, now.Add(-5*time.Second))

	// 1. Stopped 450k tab (IDLE 4m ago) MUST NOT inflate context tokens when only tiny 12k tab is RUNNING!
	trajsOnlySmallRunning := map[string]idlegate.TrajectoryInfo{
		"conv-stopped-450k": {
			Status:           "CASCADE_RUN_STATUS_IDLE",
			LastModifiedTime: now.Add(-4 * time.Minute).Format(time.RFC3339Nano),
		},
		"conv-running-12k": {
			Status:           "CASCADE_RUN_STATUS_RUNNING",
			LastModifiedTime: now.Add(-5 * time.Second).Format(time.RFC3339Nano),
		},
	}
	if got := idlegate.QueryMaxActiveContextTokensForTrajectories(brainDir, 15*time.Minute, trajsOnlySmallRunning, true); got != 12000 {
		t.Fatalf("expected stopped 450k IDLE tab excluded (want 12000), got %d", got)
	}

	// 2. When a child subagent is RUNNING under conv-stopped-450k (RootConversationID), parent's 450k context MUST be included!
	trajsWithRunningSubagent := map[string]idlegate.TrajectoryInfo{
		"conv-stopped-450k": {
			Status:           "CASCADE_RUN_STATUS_WAITING",
			LastModifiedTime: now.Add(-2 * time.Minute).Format(time.RFC3339Nano),
		},
		"subagent-child-1": {
			Status:             "CASCADE_RUN_STATUS_RUNNING",
			LastModifiedTime:   now.Add(-3 * time.Second).Format(time.RFC3339Nano),
			RootConversationID: "conv-stopped-450k",
		},
	}
	if got := idlegate.QueryMaxActiveContextTokensForTrajectories(brainDir, 15*time.Minute, trajsWithRunningSubagent, true); got != 450000 {
		t.Fatalf("expected running subagent's parent root 450k context included (want 450000), got %d", got)
	}
}

func itoaTest(v int) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
