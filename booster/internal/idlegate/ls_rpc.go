package idlegate

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	TurnSourceLanguageServerRPC = "language_server_rpc"
	TurnSourceSQLiteFallback    = "sqlite_fallback"
)

var sharedRPCHTTPClient = &http.Client{
	Timeout: 600 * time.Millisecond,
}

// LanguageServerHub describes a live Antigravity language_server Connect-RPC endpoint discovered on disk.
type LanguageServerHub struct {
	PID       uint32
	HTTPPort  int
	CSRFToken string
	modTime   time.Time
}

type daemonHubJSON struct {
	PID       uint32 `json:"pid"`
	HTTPPort  int    `json:"httpPort"`
	CSRFToken string `json:"csrfToken"`
}

// ParseLiveDaemonHubs reads hub_*.json files from daemonDir, filters by isAlive(pid), and sorts newest first.
func ParseLiveDaemonHubs(daemonDir string, isAlive func(uint32) bool) []LanguageServerHub {
	if strings.TrimSpace(daemonDir) == "" {
		return nil
	}
	entries, err := os.ReadDir(daemonDir)
	if err != nil {
		return nil
	}

	var hubs []LanguageServerHub
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		name := strings.ToLower(ent.Name())
		if !strings.HasPrefix(name, "hub_") || !strings.HasSuffix(name, ".json") {
			continue
		}
		full := filepath.Join(daemonDir, ent.Name())
		raw, readErr := os.ReadFile(full)
		if readErr != nil {
			continue
		}
		var parsed daemonHubJSON
		if json.Unmarshal(raw, &parsed) != nil {
			continue
		}
		if parsed.PID == 0 || parsed.HTTPPort <= 0 || strings.TrimSpace(parsed.CSRFToken) == "" {
			continue
		}
		if isAlive != nil && !isAlive(parsed.PID) {
			continue
		}
		var mtime time.Time
		if info, statErr := ent.Info(); statErr == nil {
			mtime = info.ModTime()
		}
		hubs = append(hubs, LanguageServerHub{
			PID:       parsed.PID,
			HTTPPort:  parsed.HTTPPort,
			CSRFToken: strings.TrimSpace(parsed.CSRFToken),
			modTime:   mtime,
		})
	}

	sort.Slice(hubs, func(i, j int) bool {
		return hubs[i].modTime.After(hubs[j].modTime)
	})
	return hubs
}

type cascadeTrajectorySummary struct {
	Status           string `json:"status"`
	LastModifiedTime string `json:"lastModifiedTime"`
}

type getAllTrajectoriesResponse struct {
	TrajectorySummaries map[string]cascadeTrajectorySummary `json:"trajectorySummaries"`
}

func isActiveRunningCascadeStatus(status string) bool {
	up := strings.ToUpper(strings.TrimSpace(status))
	if up == "" {
		return false
	}
	if strings.Contains(up, "IDLE") || strings.Contains(up, "WAITING") ||
		strings.Contains(up, "PAUSED") || strings.Contains(up, "COMPLETED") ||
		strings.Contains(up, "CANCELLED") {
		return false
	}
	return up == "CASCADE_RUN_STATUS_RUNNING" || strings.HasSuffix(up, "_RUNNING")
}

// QueryCascadeTrajectoriesRPC queries live in-memory trajectory statuses from language_server.exe
// and returns the active RUNNING conversation IDs modified at or after freshSince.
func QueryCascadeTrajectoriesRPC(ctx context.Context, baseURL string, csrfToken string, freshSince time.Time) ([]string, error) {
	endpoint := strings.TrimRight(strings.TrimSpace(baseURL), "/") +
		"/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader([]byte("{}")))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("X-Csrf-Token", csrfToken)
	req.Header.Set("x-codeium-csrf-token", csrfToken)

	resp, err := sharedRPCHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GetAllCascadeTrajectories HTTP %d", resp.StatusCode)
	}

	var parsed getAllTrajectoriesResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}

	var candidates []string
	for id, traj := range parsed.TrajectorySummaries {
		if !isActiveRunningCascadeStatus(traj.Status) {
			continue
		}
		if !freshSince.IsZero() && strings.TrimSpace(traj.LastModifiedTime) != "" {
			ts, ok := parseSQLiteTime(traj.LastModifiedTime)
			if ok && ts.Before(freshSince) {
				continue
			}
		}
		candidates = append(candidates, id)
	}
	sort.Strings(candidates)

	active := make([]string, 0, len(candidates))
	for _, id := range candidates {
		if checkAgentLoopActiveRPC(ctx, baseURL, csrfToken, id) {
			active = append(active, id)
		}
	}
	return active, nil
}

type streamAgentStateResponse struct {
	Update *struct {
		Status             string `json:"status"`
		ExecutorLoopStatus string `json:"executorLoopStatus"`
	} `json:"update"`
}

// checkAgentLoopActiveRPC queries the first Connect-RPC frame of StreamAgentStateUpdates
// with a short 350ms deadline so dormant/unhydrated historical threads (that report RUNNING
// in summary tables without an active executor loop) do not hold Safe Idle-Gate locked.
func checkAgentLoopActiveRPC(ctx context.Context, baseURL, csrfToken, conversationID string) bool {
	payload, err := json.Marshal(map[string]any{
		"conversationId": conversationID,
		"subscriberId":   "idlegate-probe",
	})
	if err != nil {
		return true
	}

	var frame bytes.Buffer
	var hdr [5]byte
	hdr[0] = 0
	binary.BigEndian.PutUint32(hdr[1:5], uint32(len(payload)))
	frame.Write(hdr[:])
	frame.Write(payload)

	subCtx, cancel := context.WithTimeout(ctx, 350*time.Millisecond)
	defer cancel()

	endpoint := strings.TrimRight(strings.TrimSpace(baseURL), "/") +
		"/exa.language_server_pb.LanguageServerService/StreamAgentStateUpdates"
	req, err := http.NewRequestWithContext(subCtx, http.MethodPost, endpoint, &frame)
	if err != nil {
		return true
	}
	req.Header.Set("Content-Type", "application/connect+json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("X-Csrf-Token", csrfToken)
	req.Header.Set("x-codeium-csrf-token", csrfToken)

	resp, err := sharedRPCHTTPClient.Do(req)
	if err != nil {
		// Timeout waiting for initial frame -> dormant/unmounted thread (not actively executing).
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound ||
		resp.StatusCode == http.StatusMethodNotAllowed ||
		resp.StatusCode == http.StatusNotImplemented {
		// Streaming endpoint absent (e.g. older mocks) -> keep GetAllCascadeTrajectories decision.
		return true
	}
	if resp.StatusCode != http.StatusOK {
		return false
	}

	var respHdr [5]byte
	if _, err := io.ReadFull(resp.Body, respHdr[:]); err != nil {
		return false
	}
	frameLen := binary.BigEndian.Uint32(respHdr[1:5])
	if frameLen == 0 || frameLen > 4*1024*1024 {
		return false
	}
	frameBody := make([]byte, frameLen)
	if _, err := io.ReadFull(resp.Body, frameBody); err != nil {
		return false
	}

	var parsed streamAgentStateResponse
	if json.Unmarshal(frameBody, &parsed) != nil || parsed.Update == nil {
		return true
	}
	if strings.TrimSpace(parsed.Update.ExecutorLoopStatus) != "" {
		return isActiveRunningCascadeStatus(parsed.Update.ExecutorLoopStatus)
	}
	if strings.TrimSpace(parsed.Update.Status) != "" {
		return isActiveRunningCascadeStatus(parsed.Update.Status)
	}
	return true
}
