package idlegate

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	transcriptTailReadBytes   = 32 * 1024
	defaultActiveContextTTL   = 10 * time.Second
	defaultActiveContextMaxAge = 15 * time.Minute
)

var (
	ctxTokensMu        sync.Mutex
	ctxTokensCachedVal int
	ctxTokensCachedAt  time.Time
)

// QueryDefaultMaxActiveContextTokens returns the largest prompt token footprint (input_tokens + cache_read_tokens)
// observed across recently active Antigravity conversations, cached for 10s so 1.5s engine ticks incur near-zero I/O.
func QueryDefaultMaxActiveContextTokens() int {
	ctxTokensMu.Lock()
	if !ctxTokensCachedAt.IsZero() && time.Since(ctxTokensCachedAt) < defaultActiveContextTTL {
		val := ctxTokensCachedVal
		ctxTokensMu.Unlock()
		return val
	}
	ctxTokensMu.Unlock()

	val := QueryMaxActiveContextTokens(DefaultBrainDir(), defaultActiveContextMaxAge)

	ctxTokensMu.Lock()
	ctxTokensCachedVal = val
	ctxTokensCachedAt = time.Now()
	ctxTokensMu.Unlock()
	return val
}

// QueryMaxActiveContextTokens inspects the tail (last 32 KB) of transcript.jsonl files modified within maxAge
// under brainDir and returns the maximum (input_tokens + cache_read_tokens) from the latest PLANNER_RESPONSE entry.
func QueryMaxActiveContextTokens(brainDir string, maxAge time.Duration) int {
	dir := strings.TrimSpace(brainDir)
	if dir == "" {
		return 0
	}
	if maxAge <= 0 {
		maxAge = defaultActiveContextMaxAge
	}
	cutoff := time.Now().Add(-maxAge)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}

	maxTokens := 0
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		trPath := filepath.Join(dir, ent.Name(), ".system_generated", "logs", "transcript.jsonl")
		st, statErr := os.Stat(trPath)
		if statErr != nil || st.IsDir() || st.ModTime().Before(cutoff) {
			continue
		}
		if tok := readLatestPlannerPromptTokens(trPath, st.Size()); tok > maxTokens {
			maxTokens = tok
		}
	}
	return maxTokens
}

func readLatestPlannerPromptTokens(path string, fileSize int64) int {
	if fileSize <= 0 {
		return 0
	}
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()

	offset := int64(0)
	if fileSize > transcriptTailReadBytes {
		offset = fileSize - transcriptTailReadBytes
	}
	if offset > 0 {
		if _, sErr := f.Seek(offset, io.SeekStart); sErr != nil {
			return 0
		}
	}
	buf, err := io.ReadAll(io.LimitReader(f, transcriptTailReadBytes+1024))
	if err != nil || len(buf) == 0 {
		return 0
	}

	lines := strings.Split(string(buf), "\n")
	// If we sought into the middle of the file, discard the potentially partial first line
	startIdx := 0
	if offset > 0 && len(lines) > 1 {
		startIdx = 1
	}

	type plannerLine struct {
		Type            string `json:"type"`
		InputTokens     int    `json:"input_tokens"`
		CacheReadTokens int    `json:"cache_read_tokens"`
	}

	for i := len(lines) - 1; i >= startIdx; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" || !strings.Contains(line, "PLANNER_RESPONSE") {
			continue
		}
		var pl plannerLine
		if json.Unmarshal([]byte(line), &pl) == nil && pl.Type == "PLANNER_RESPONSE" {
			tot := pl.InputTokens + pl.CacheReadTokens
			if tot > 0 {
				return tot
			}
		}
	}
	return 0
}
