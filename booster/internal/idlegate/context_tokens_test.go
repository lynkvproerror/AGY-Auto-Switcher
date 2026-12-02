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
