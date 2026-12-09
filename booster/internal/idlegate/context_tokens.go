package idlegate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	transcriptTailReadBytes    = 32 * 1024
	defaultActiveContextTTL    = 2 * time.Second
	defaultActiveContextMaxAge = 15 * time.Minute
	fallbackNoHubContextMaxAge = 90 * time.Second
)

var (
	ctxTokensMu        sync.Mutex
	ctxTokensCachedVal int
	ctxTokensCachedAt  time.Time
)

// QueryDefaultMaxActiveContextTokens returns the largest prompt token footprint (input_tokens + cache_read_tokens)
// across currently running Antigravity conversations (excluding idle/completed chat tabs via live language_server
// trajectory statuses), cached briefly for 2s so 1.5s engine ticks incur near-zero I/O.
func QueryDefaultMaxActiveContextTokens() int {
	ctxTokensMu.Lock()
	if !ctxTokensCachedAt.IsZero() && time.Since(ctxTokensCachedAt) < defaultActiveContextTTL {
		val := ctxTokensCachedVal
		ctxTokensMu.Unlock()
		return val
	}
	ctxTokensMu.Unlock()

	hubs := ParseLiveDaemonHubs(DefaultDaemonDir(), IsProcessAlive)
	var mergedTrajs map[string]TrajectoryInfo
	respondedHubs := 0
	for _, hub := range hubs {
		ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
		trajs, err := QueryCascadeTrajectoriesDetailedRPC(ctx, fmt.Sprintf("http://127.0.0.1:%d", hub.HTTPPort), hub.CSRFToken)
		cancel()
		if err != nil {
			continue
		}
		respondedHubs++
		if mergedTrajs == nil {
			mergedTrajs = make(map[string]TrajectoryInfo, len(trajs))
		}
		for id, info := range trajs {
			if prev, exists := mergedTrajs[id]; exists && IsActiveRunningCascadeStatus(prev.Status) && !IsActiveRunningCascadeStatus(info.Status) {
				continue
			}
			mergedTrajs[id] = info
		}
	}

	val := QueryMaxActiveContextTokensForTrajectories(DefaultBrainDir(), defaultActiveContextMaxAge, mergedTrajs, respondedHubs > 0)

	ctxTokensMu.Lock()
	ctxTokensCachedVal = val
	ctxTokensCachedAt = time.Now()
	ctxTokensMu.Unlock()
	return val
}

// QueryMaxActiveContextTokensForTrajectories inspects recent transcript.jsonl files for actively running conversations
// (including parent RootConversationIDs of running child subagents), strictly excluding stopped/idle chat tabs from
// inflating 5-hour single-turn context headroom when a small new conversation starts.
func QueryMaxActiveContextTokensForTrajectories(
	brainDir string,
	maxAge time.Duration,
	trajs map[string]TrajectoryInfo,
	hasLiveHubs bool,
) int {
	if !hasLiveHubs {
		fallbackWindow := fallbackNoHubContextMaxAge
		if maxAge > 0 && maxAge < fallbackWindow {
			fallbackWindow = maxAge
		}
		return QueryMaxActiveContextTokens(brainDir, fallbackWindow)
	}

	dir := strings.TrimSpace(brainDir)
	if dir == "" {
		return 0
	}
	if maxAge <= 0 {
		maxAge = defaultActiveContextMaxAge
	}
	now := time.Now()
	cutoff := now.Add(-maxAge)

	runningIDs := make(map[string]bool)
	for id, info := range trajs {
		if !IsActiveRunningCascadeStatus(info.Status) {
			continue
		}
		if strings.TrimSpace(info.LastModifiedTime) != "" {
			if ts, ok := ParseTrajectoryTimestamp(info.LastModifiedTime); ok && ts.Before(cutoff) {
				continue
			}
		}
		normID := strings.ToLower(strings.TrimSpace(id))
		if normID != "" {
			runningIDs[normID] = true
		}
		if rootID := strings.ToLower(strings.TrimSpace(info.RootConversationID)); rootID != "" {
			runningIDs[rootID] = true
		}
	}

	knownIdleIDs := make(map[string]bool)
	for id := range trajs {
		normID := strings.ToLower(strings.TrimSpace(id))
		if normID != "" && !runningIDs[normID] {
			knownIdleIDs[normID] = true
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}

	recentMidTurnCutoff := now.Add(-20 * time.Second)
	maxTokens := 0
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		convID := strings.ToLower(strings.TrimSpace(ent.Name()))
		if convID == "" {
			continue
		}
		trPath := filepath.Join(dir, ent.Name(), ".system_generated", "logs", "transcript.jsonl")
		st, statErr := os.Stat(trPath)
		if statErr != nil || st.IsDir() || st.ModTime().Before(cutoff) {
			continue
		}

		if len(runningIDs) > 0 {
			if !runningIDs[convID] {
				if knownIdleIDs[convID] || st.ModTime().Before(recentMidTurnCutoff) {
					continue
				}
				if mid, _ := inspectTranscriptTail(trPath); !mid {
					continue
				}
			}
		} else {
			if st.ModTime().Before(recentMidTurnCutoff) {
				continue
			}
			if mid, _ := inspectTranscriptTail(trPath); !mid {
				continue
			}
		}

		if tok := readLatestPlannerPromptTokens(trPath, st.Size()); tok > maxTokens {
			maxTokens = tok
		}
	}
	return maxTokens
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
