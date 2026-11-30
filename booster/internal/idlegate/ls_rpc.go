package idlegate

import (
	"bytes"
	"context"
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
	TurnSourceTranscriptMidTurn = "transcript_mid_turn"
)

// IsActiveRunningCascadeStatus returns true when a Cascade trajectory status indicates an active run.
func IsActiveRunningCascadeStatus(status string) bool {
	return isActiveRunningCascadeStatus(status)
}

var sharedRPCHTTPClient = &http.Client{
	Timeout: 1500 * time.Millisecond,
}

var sharedLongRPCHTTPClient = &http.Client{
	Timeout: 15 * time.Second,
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

// TrajectoryInfo exposes per-conversation runtime status from GetAllCascadeTrajectories.
type TrajectoryInfo struct {
	Status           string `json:"status"`
	LastModifiedTime string `json:"lastModifiedTime"`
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

func postConnectRPC(ctx context.Context, baseURL string, path string, csrfToken string, reqBody any, respOut any) error {
	return postConnectRPCWithClient(ctx, sharedRPCHTTPClient, baseURL, path, csrfToken, reqBody, respOut)
}

func postConnectRPCWithClient(ctx context.Context, client *http.Client, baseURL string, path string, csrfToken string, reqBody any, respOut any) error {
	if client == nil {
		client = sharedRPCHTTPClient
	}
	var rawBody []byte
	if reqBody == nil {
		rawBody = []byte("{}")
	} else {
		var err error
		rawBody, err = json.Marshal(reqBody)
		if err != nil {
			return err
		}
	}

	endpoint := strings.TrimRight(strings.TrimSpace(baseURL), "/") + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(rawBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("X-Csrf-Token", csrfToken)
	req.Header.Set("x-codeium-csrf-token", csrfToken)

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s HTTP %d", filepath.Base(path), resp.StatusCode)
	}
	if respOut != nil && len(bytes.TrimSpace(body)) > 0 {
		if err := json.Unmarshal(body, respOut); err != nil {
			return err
		}
	}
	return nil
}

// QueryCascadeTrajectoriesDetailedRPC returns all in-memory trajectory summaries keyed by conversation ID.
func QueryCascadeTrajectoriesDetailedRPC(ctx context.Context, baseURL string, csrfToken string) (map[string]TrajectoryInfo, error) {
	var parsed getAllTrajectoriesResponse
	if err := postConnectRPC(ctx, baseURL, "/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories", csrfToken, struct{}{}, &parsed); err != nil {
		return nil, err
	}
	out := make(map[string]TrajectoryInfo, len(parsed.TrajectorySummaries))
	for id, traj := range parsed.TrajectorySummaries {
		out[id] = TrajectoryInfo{
			Status:           traj.Status,
			LastModifiedTime: traj.LastModifiedTime,
		}
	}
	return out, nil
}

// QueryCascadeTrajectoriesRPC queries live in-memory trajectory statuses from language_server.exe
// and returns the active RUNNING conversation IDs modified at or after freshSince.
func QueryCascadeTrajectoriesRPC(ctx context.Context, baseURL string, csrfToken string, freshSince time.Time) ([]string, error) {
	trajs, err := QueryCascadeTrajectoriesDetailedRPC(ctx, baseURL, csrfToken)
	if err != nil {
		return nil, err
	}

	var active []string
	for id, traj := range trajs {
		if !isActiveRunningCascadeStatus(traj.Status) {
			continue
		}
		if !freshSince.IsZero() && strings.TrimSpace(traj.LastModifiedTime) != "" {
			ts, ok := parseSQLiteTime(traj.LastModifiedTime)
			if ok && ts.Before(freshSince) {
				continue
			}
		}
		active = append(active, id)
	}
	sort.Strings(active)
	return active, nil
}

// UserQuotaCreditsSummary captures live AI credits and minimum model remaining quota from GetUserStatus.
type UserQuotaCreditsSummary struct {
	Email                  string  `json:"email"`
	AvailablePromptCredits int     `json:"available_prompt_credits"`
	AvailableFlowCredits   int     `json:"available_flow_credits"`
	MinModelFraction       float64 `json:"min_model_fraction"`
	LowCreditsWarning      bool    `json:"low_credits_warning"`
}

// QueryUserStatusSummaryRPC fetches live email, AI credits balance, and minimum model quota fraction via Connect-RPC.
func QueryUserStatusSummaryRPC(ctx context.Context, baseURL string, csrfToken string) (UserQuotaCreditsSummary, error) {
	var parsed struct {
		UserStatus struct {
			Email      string `json:"email"`
			PlanStatus struct {
				AvailablePromptCredits int `json:"availablePromptCredits"`
				AvailableFlowCredits   int `json:"availableFlowCredits"`
			} `json:"planStatus"`
			CascadeModelConfigData struct {
				ClientModelConfigs []struct {
					Label     string `json:"label"`
					QuotaInfo *struct {
						RemainingFraction *float64 `json:"remainingFraction"`
					} `json:"quotaInfo"`
				} `json:"clientModelConfigs"`
			} `json:"cascadeModelConfigData"`
		} `json:"userStatus"`
	}
	if err := postConnectRPC(ctx, baseURL, "/exa.language_server_pb.LanguageServerService/GetUserStatus", csrfToken, struct{}{}, &parsed); err != nil {
		return UserQuotaCreditsSummary{}, err
	}
	email := strings.TrimSpace(parsed.UserStatus.Email)
	if email == "" {
		return UserQuotaCreditsSummary{}, fmt.Errorf("GetUserStatus returned empty email")
	}
	sum := UserQuotaCreditsSummary{
		Email:                  email,
		AvailablePromptCredits: parsed.UserStatus.PlanStatus.AvailablePromptCredits,
		AvailableFlowCredits:   parsed.UserStatus.PlanStatus.AvailableFlowCredits,
	}
	hasFraction := false
	minFraction := 0.0
	for _, cfg := range parsed.UserStatus.CascadeModelConfigData.ClientModelConfigs {
		if cfg.QuotaInfo == nil || cfg.QuotaInfo.RemainingFraction == nil {
			continue
		}
		frac := *cfg.QuotaInfo.RemainingFraction
		if !hasFraction || frac < minFraction {
			minFraction = frac
			hasFraction = true
		}
	}
	if hasFraction {
		sum.MinModelFraction = minFraction
	}
	sum.LowCreditsWarning = sum.AvailablePromptCredits <= 50 || (hasFraction && sum.MinModelFraction <= 0.20)
	return sum, nil
}

// QueryUserStatusRPC fetches the authenticated email loaded inside a live language_server Connect-RPC instance.
func QueryUserStatusRPC(ctx context.Context, baseURL string, csrfToken string) (string, error) {
	sum, err := QueryUserStatusSummaryRPC(ctx, baseURL, csrfToken)
	if err != nil {
		return "", err
	}
	return sum.Email, nil
}

// AuthLogoutRPC notifies a live language_server Connect-RPC instance to flush cached auth state before recycling.
func AuthLogoutRPC(ctx context.Context, baseURL string, csrfToken string) error {
	return postConnectRPC(ctx, baseURL, "/exa.language_server_pb.LanguageServerService/AuthLogout", csrfToken, struct{}{}, nil)
}

// LoadTrajectoryRPC ensures a snapshotted cascade conversation is hydrated in the restarted language_server.
func LoadTrajectoryRPC(ctx context.Context, baseURL string, csrfToken string, cascadeID string) error {
	payload := struct {
		CascadeID string `json:"cascadeId"`
	}{CascadeID: strings.TrimSpace(cascadeID)}
	return postConnectRPCWithClient(ctx, sharedLongRPCHTTPClient, baseURL, "/exa.language_server_pb.LanguageServerService/LoadTrajectory", csrfToken, payload, nil)
}

// SendUserCascadeMessageRPC dispatches a continuation prompt to a conversation on a live language_server.
func SendUserCascadeMessageRPC(ctx context.Context, baseURL string, csrfToken string, cascadeID string, text string, modelID string) error {
	type textItem struct {
		Text string `json:"text"`
	}
	type plannerConfig struct {
		PlanModel      string            `json:"planModel"`
		RequestedModel map[string]string `json:"requestedModel"`
	}
	type cascadeConfig struct {
		PlannerConfig plannerConfig `json:"plannerConfig"`
	}
	payload := struct {
		CascadeID     string         `json:"cascadeId"`
		Items         []textItem     `json:"items"`
		CascadeConfig *cascadeConfig `json:"cascadeConfig,omitempty"`
	}{
		CascadeID: strings.TrimSpace(cascadeID),
		Items:     []textItem{{Text: text}},
	}
	if m := strings.TrimSpace(modelID); m != "" {
		payload.CascadeConfig = &cascadeConfig{
			PlannerConfig: plannerConfig{
				PlanModel:      m,
				RequestedModel: map[string]string{"model": m},
			},
		}
	}
	return postConnectRPCWithClient(ctx, sharedLongRPCHTTPClient, baseURL, "/exa.language_server_pb.LanguageServerService/SendUserCascadeMessage", csrfToken, payload, nil)
}

// WaitForAccountEmailAcrossHubs polls live hub_*.json instances until one reports expectedEmail via GetUserStatus.
func WaitForAccountEmailAcrossHubs(ctx context.Context, daemonDir string, isAlive func(uint32) bool, expectedEmail string, pollInterval time.Duration) (LanguageServerHub, string, error) {
	want := strings.ToLower(strings.TrimSpace(expectedEmail))
	if want == "" {
		return LanguageServerHub{}, "", fmt.Errorf("expectedEmail is empty")
	}
	if pollInterval <= 0 {
		pollInterval = 400 * time.Millisecond
	}

	var lastSeen string
	var lastErr error
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	probeOnce := func() (LanguageServerHub, string, bool) {
		hubs := ParseLiveDaemonHubs(daemonDir, isAlive)
		for _, hub := range hubs {
			callCtx, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
			got, err := QueryUserStatusRPC(callCtx, fmt.Sprintf("http://127.0.0.1:%d", hub.HTTPPort), hub.CSRFToken)
			cancel()
			if err != nil {
				lastErr = err
				continue
			}
			lastSeen = got
			if strings.EqualFold(strings.TrimSpace(got), want) {
				return hub, got, true
			}
		}
		return LanguageServerHub{}, "", false
	}

	if hub, got, ok := probeOnce(); ok {
		return hub, got, nil
	}
	for {
		select {
		case <-ctx.Done():
			if lastSeen != "" {
				return LanguageServerHub{}, lastSeen, fmt.Errorf("timeout verifying %s in RAM (last seen %s): %w", expectedEmail, lastSeen, ctx.Err())
			}
			if lastErr != nil {
				return LanguageServerHub{}, "", fmt.Errorf("timeout verifying %s in RAM (%v): %w", expectedEmail, lastErr, ctx.Err())
			}
			return LanguageServerHub{}, "", fmt.Errorf("timeout verifying %s in RAM: %w", expectedEmail, ctx.Err())
		case <-ticker.C:
			if hub, got, ok := probeOnce(); ok {
				return hub, got, nil
			}
		}
	}
}

// InspectBrainTurnActivity inspects recent conversation transcripts and reports:
// (1) midTurnCount: conversations paused cleanly between tool completion and the next planner step,
// (2) quotaStalled: whether any recent transcript ended with terminal AI credits or quota exhaustion.
func InspectBrainTurnActivity(brainDir string, now time.Time, maxAge time.Duration) (midTurnCount int, quotaStalled bool) {
	if strings.TrimSpace(brainDir) == "" {
		return 0, false
	}
	if maxAge <= 0 {
		maxAge = 20 * time.Second
	}
	entries, err := os.ReadDir(brainDir)
	if err != nil {
		return 0, false
	}
	cutoff := now.Add(-maxAge)
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		tp := filepath.Join(brainDir, ent.Name(), ".system_generated", "logs", "transcript.jsonl")
		info, statErr := os.Stat(tp)
		if statErr != nil || info.ModTime().Before(cutoff) {
			continue
		}
		mid, stalled := inspectTranscriptTail(tp)
		if mid {
			midTurnCount++
		}
		if stalled {
			quotaStalled = true
		}
	}
	return midTurnCount, quotaStalled
}

// InspectBrainMidTurnTurns checks recent conversation transcripts for an intermediate step gap
// (tool output finished cleanly and waiting for the next planner step), ignoring quota errors and completed turns.
func InspectBrainMidTurnTurns(brainDir string, now time.Time, maxAge time.Duration) int {
	mid, _ := InspectBrainTurnActivity(brainDir, now, maxAge)
	return mid
}

func isQuotaOrCreditsExhaustionLine(rawLower string) bool {
	return strings.Contains(rawLower, "ai credits balance is too low") ||
		strings.Contains(rawLower, "too low to continue") ||
		strings.Contains(rawLower, "resource_exhausted") ||
		strings.Contains(rawLower, "quota exhausted") ||
		strings.Contains(rawLower, "http 429") ||
		strings.Contains(rawLower, "status 429") ||
		strings.Contains(rawLower, "too many requests")
}

func inspectTranscriptTail(path string) (midTurn bool, quotaStalled bool) {
	f, err := os.Open(path)
	if err != nil {
		return false, false
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.Size() == 0 {
		return false, false
	}
	const tailWindow int64 = 32 * 1024
	start := info.Size() - tailWindow
	if start < 0 {
		start = 0
	}
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return false, false
	}
	buf, err := io.ReadAll(f)
	if err != nil {
		return false, false
	}
	lines := bytes.Split(bytes.TrimSpace(buf), []byte{'\n'})
	for i := len(lines) - 1; i >= 0; i-- {
		line := bytes.TrimSpace(lines[i])
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		var step struct {
			Source    string `json:"source"`
			Type      string `json:"type"`
			Status    string `json:"status"`
			Error     string `json:"error"`
			ToolCalls []any  `json:"tool_calls"`
		}
		if json.Unmarshal(line, &step) != nil {
			continue
		}
		if step.Type == "ERROR_MESSAGE" {
			return false, isQuotaOrCreditsExhaustionLine(strings.ToLower(string(line)))
		}
		if step.Type == "USER_INPUT" {
			return false, false
		}
		if step.Source == "MODEL" && step.Type == "GENERIC" && step.Status == "DONE" && strings.TrimSpace(step.Error) == "" {
			return true, false
		}
		if step.Type == "PLANNER_RESPONSE" && len(step.ToolCalls) > 0 {
			return true, false
		}
		return false, false
	}
	return false, false
}
