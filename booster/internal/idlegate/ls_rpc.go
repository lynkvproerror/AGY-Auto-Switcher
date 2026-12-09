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
	"strconv"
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
	Timeout: 10 * time.Second,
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
	StepCount        int    `json:"stepCount"`
	LastModifiedTime string `json:"lastModifiedTime"`
	Annotations      struct {
		LastUserViewTime string `json:"lastUserViewTime"`
	} `json:"annotations"`
	TrajectoryMetadata struct {
		RootConversationID string `json:"rootConversationId"`
		ProjectID          string `json:"projectId"`
	} `json:"trajectoryMetadata"`
}

type getAllTrajectoriesResponse struct {
	TrajectorySummaries map[string]cascadeTrajectorySummary `json:"trajectorySummaries"`
}

// TrajectoryInfo exposes per-conversation runtime status, step count, focus recency, and root/subagent lineage from GetAllCascadeTrajectories.
type TrajectoryInfo struct {
	Status             string `json:"status"`
	StepCount          int    `json:"stepCount"`
	LastModifiedTime   string `json:"lastModifiedTime"`
	LastUserViewTime   string `json:"lastUserViewTime,omitempty"`
	RootConversationID string `json:"rootConversationId,omitempty"`
	ProjectID          string `json:"projectId,omitempty"`
}

// IsSubagentTrajectory returns true when traj belongs to a child subagent spawned by another root conversation.
func IsSubagentTrajectory(id string, traj TrajectoryInfo) bool {
	root := strings.TrimSpace(traj.RootConversationID)
	cur := strings.TrimSpace(id)
	return root != "" && cur != "" && !strings.EqualFold(root, cur)
}

// ParseTrajectoryTimestamp parses RFC3339Nano / SQLite timestamps from trajectory metadata.
func ParseTrajectoryTimestamp(raw string) (time.Time, bool) {
	return parseSQLiteTime(raw)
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
			Status:             traj.Status,
			StepCount:          traj.StepCount,
			LastModifiedTime:   traj.LastModifiedTime,
			LastUserViewTime:   traj.Annotations.LastUserViewTime,
			RootConversationID: traj.TrajectoryMetadata.RootConversationID,
			ProjectID:          traj.TrajectoryMetadata.ProjectID,
		}
	}
	return out, nil
}

// QueryActiveAgentCountsRPC queries live in-memory trajectory statuses from language_server.exe
// and returns separate sorted slices of active RUNNING root conversation IDs and child subagent IDs modified >= freshSince.
func QueryActiveAgentCountsRPC(ctx context.Context, baseURL string, csrfToken string, freshSince time.Time) ([]string, []string, error) {
	trajs, err := QueryCascadeTrajectoriesDetailedRPC(ctx, baseURL, csrfToken)
	if err != nil {
		return nil, nil, err
	}

	var roots, subs []string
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
		if IsSubagentTrajectory(id, traj) {
			subs = append(subs, id)
		} else {
			roots = append(roots, id)
		}
	}
	sort.Strings(roots)
	sort.Strings(subs)
	return roots, subs, nil
}

// QueryCascadeTrajectoriesRPC queries live in-memory trajectory statuses from language_server.exe
// and returns the active RUNNING root conversation IDs modified at or after freshSince (excluding subagents).
func QueryCascadeTrajectoriesRPC(ctx context.Context, baseURL string, csrfToken string, freshSince time.Time) ([]string, error) {
	roots, _, err := QueryActiveAgentCountsRPC(ctx, baseURL, csrfToken, freshSince)
	return roots, err
}

// UserQuotaCreditsSummary captures live Google One AI credits, subscription tier, active IDE model, and pool-separated remaining quotas from GetUserStatus.
type UserQuotaCreditsSummary struct {
	Email                  string   `json:"email"`
	UserTierID             string   `json:"user_tier_id,omitempty"`
	UserTierName           string   `json:"user_tier_name,omitempty"`
	AvailablePromptCredits int      `json:"available_prompt_credits"`
	AvailableFlowCredits   int      `json:"available_flow_credits"`
	AICreditsAmount        int      `json:"ai_credits_amount"`
	AICreditsMinUse        int      `json:"ai_credits_min_use"`
	HasAICreditsInfo       bool     `json:"has_ai_credits_info"`
	ActiveModelID          string   `json:"active_model_id,omitempty"`
	ActiveModelLabel       string   `json:"active_model_label,omitempty"`
	ActiveModelPool        string   `json:"active_model_pool,omitempty"`
	ActiveModelFraction    float64  `json:"active_model_fraction"`
	HasActiveModelQuota    bool     `json:"has_active_model_quota"`
	GeminiMinFraction      float64  `json:"gemini_min_fraction"`
	HasGeminiQuota         bool     `json:"has_gemini_quota"`
	ClaudeMinFraction      float64  `json:"claude_min_fraction"`
	HasClaudeQuota         bool     `json:"has_claude_quota"`
	MinModelFraction       float64  `json:"min_model_fraction"`
	HasModelQuota          bool     `json:"has_model_quota"`
	LowCreditsWarning      bool     `json:"low_credits_warning"`
	SupportedModels        []string `json:"supported_models,omitempty"`
}

// ClassifyModelPool classifies a model label/identifier into "claude" (3P Claude & GPT pool) or "gemini".
func ClassifyModelPool(label string, modelID string) string {
	comb := strings.ToLower(strings.TrimSpace(label + " " + modelID))
	if strings.Contains(comb, "claude") ||
		strings.Contains(comb, "gpt") ||
		strings.Contains(comb, "sonnet") ||
		strings.Contains(comb, "opus") ||
		strings.Contains(comb, "haiku") ||
		strings.Contains(comb, "3p") ||
		strings.Contains(comb, "anthropic") ||
		strings.Contains(comb, "openai") {
		return "claude"
	}
	return "gemini"
}

func parseProtoIntValue(v any) (int, bool) {
	switch x := v.(type) {
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return 0, false
		}
		n, err := strconv.Atoi(s)
		return n, err == nil
	case float64:
		return int(x), true
	case json.Number:
		n, err := x.Int64()
		return int(n), err == nil
	default:
		return 0, false
	}
}

// QueryUserStatusSummaryRPC fetches live email, Google One AI credits balance, active IDE model, and Gemini/Claude pool quota fractions via Connect-RPC.
func QueryUserStatusSummaryRPC(ctx context.Context, baseURL string, csrfToken string) (UserQuotaCreditsSummary, error) {
	type rawCreditEntry struct {
		CreditType                  string `json:"creditType"`
		CreditAmount                any    `json:"creditAmount"`
		MinimumCreditAmountForUsage any    `json:"minimumCreditAmountForUsage"`
	}
	type rawTierInfo struct {
		ID               string           `json:"id"`
		Name             string           `json:"name"`
		AvailableCredits []rawCreditEntry `json:"availableCredits"`
	}
	var parsed struct {
		UserStatus struct {
			Email      string `json:"email"`
			PlanStatus struct {
				AvailablePromptCredits int `json:"availablePromptCredits"`
				AvailableFlowCredits   int `json:"availableFlowCredits"`
			} `json:"planStatus"`
			UserTier               *rawTierInfo `json:"userTier"`
			PaidTier               *rawTierInfo `json:"paidTier"`
			CurrentTier            *rawTierInfo `json:"currentTier"`
			CascadeModelConfigData struct {
				DefaultOverrideModelConfig struct {
					ModelOrAlias struct {
						Model string `json:"model"`
					} `json:"modelOrAlias"`
				} `json:"defaultOverrideModelConfig"`
				ClientModelConfigs []struct {
					Label        string `json:"label"`
					ModelID      string `json:"modelId"`
					Disabled     bool   `json:"disabled"`
					ModelOrAlias struct {
						Model string `json:"model"`
					} `json:"modelOrAlias"`
					QuotaInfo *struct {
						RemainingFraction *float64 `json:"remainingFraction"`
						ResetTime         string   `json:"resetTime"`
						IsExhausted       bool     `json:"isExhausted"`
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
		ActiveModelID:          strings.TrimSpace(parsed.UserStatus.CascadeModelConfigData.DefaultOverrideModelConfig.ModelOrAlias.Model),
	}

	isFreeOrStarter := func(id, name string) bool {
		comb := strings.ToUpper(strings.TrimSpace(id + " " + name))
		if comb == "" {
			return true
		}
		return strings.Contains(comb, "FREE") || strings.Contains(comb, "STARTER") || strings.Contains(comb, "PLUS")
	}
	for _, tier := range []*rawTierInfo{parsed.UserStatus.PaidTier, parsed.UserStatus.UserTier, parsed.UserStatus.CurrentTier} {
		if tier == nil {
			continue
		}
		tid, tname := strings.TrimSpace(tier.ID), strings.TrimSpace(tier.Name)
		if tid == "" && tname == "" {
			continue
		}
		if sum.UserTierID == "" && sum.UserTierName == "" {
			sum.UserTierID = tid
			sum.UserTierName = tname
		}
		if !isFreeOrStarter(tid, tname) {
			sum.UserTierID = tid
			sum.UserTierName = tname
			break
		}
	}

	for _, tier := range []*rawTierInfo{parsed.UserStatus.UserTier, parsed.UserStatus.PaidTier, parsed.UserStatus.CurrentTier} {
		if tier == nil || len(tier.AvailableCredits) == 0 {
			continue
		}
		for _, cr := range tier.AvailableCredits {
			ct := strings.ToUpper(strings.TrimSpace(cr.CreditType))
			if ct != "" && ct != "GOOGLE_ONE_AI" && sum.HasAICreditsInfo {
				continue
			}
			sum.HasAICreditsInfo = true
			if amt, ok := parseProtoIntValue(cr.CreditAmount); ok {
				sum.AICreditsAmount = amt
			} else {
				// Proto3 JSON omits creditAmount when its integer value is 0!
				sum.AICreditsAmount = 0
			}
			if minUse, ok := parseProtoIntValue(cr.MinimumCreditAmountForUsage); ok {
				sum.AICreditsMinUse = minUse
			} else if sum.AICreditsMinUse == 0 {
				sum.AICreditsMinUse = 50
			}
			if ct == "GOOGLE_ONE_AI" {
				break
			}
		}
		if sum.HasAICreditsInfo {
			break
		}
	}

	seenSupported := make(map[string]bool)
	for _, cfg := range parsed.UserStatus.CascadeModelConfigData.ClientModelConfigs {
		cfgID := strings.TrimSpace(cfg.ModelOrAlias.Model)
		slug := strings.ToLower(strings.TrimSpace(cfg.ModelID))
		isDisabledCfg := cfg.Disabled || strings.HasSuffix(slug, "-disabled")
		if cfgID != "" && !isDisabledCfg && !seenSupported[cfgID] {
			seenSupported[cfgID] = true
			sum.SupportedModels = append(sum.SupportedModels, cfgID)
		}
		pool := ClassifyModelPool(cfg.Label, cfgID)

		if isDisabledCfg {
			if sum.ActiveModelID != "" && cfgID == sum.ActiveModelID && sum.ActiveModelLabel == "" {
				sum.ActiveModelLabel = strings.TrimSpace(cfg.Label)
				sum.ActiveModelPool = pool
			}
			continue
		}

		var frac float64
		hasFrac := false
		if cfg.QuotaInfo != nil {
			switch {
			case cfg.QuotaInfo.RemainingFraction != nil:
				frac = *cfg.QuotaInfo.RemainingFraction
				if frac < 0 {
					frac = 0
				} else if frac > 1 {
					frac = 1
				}
				hasFrac = true
			case cfg.QuotaInfo.IsExhausted || strings.TrimSpace(cfg.QuotaInfo.ResetTime) != "":
				// Proto3 JSON omits remainingFraction when exhausted (0.0) while resetTime is populated!
				frac = 0.0
				hasFrac = true
			}
		}

		if sum.ActiveModelID != "" && cfgID == sum.ActiveModelID {
			sum.ActiveModelLabel = strings.TrimSpace(cfg.Label)
			sum.ActiveModelPool = pool
			if hasFrac {
				sum.ActiveModelFraction = frac
				sum.HasActiveModelQuota = true
			}
		}

		if !hasFrac {
			continue
		}
		if !sum.HasModelQuota || frac < sum.MinModelFraction {
			sum.MinModelFraction = frac
			sum.HasModelQuota = true
		}
		if pool == "claude" {
			if !sum.HasClaudeQuota || frac < sum.ClaudeMinFraction {
				sum.ClaudeMinFraction = frac
				sum.HasClaudeQuota = true
			}
		} else {
			if !sum.HasGeminiQuota || frac < sum.GeminiMinFraction {
				sum.GeminiMinFraction = frac
				sum.HasGeminiQuota = true
			}
		}
	}

	if sum.ActiveModelPool == "" {
		sum.ActiveModelPool = "gemini"
	}
	if !sum.HasActiveModelQuota {
		switch {
		case sum.ActiveModelPool == "claude" && sum.HasClaudeQuota:
			sum.ActiveModelFraction = sum.ClaudeMinFraction
			sum.HasActiveModelQuota = true
		case sum.ActiveModelPool == "gemini" && sum.HasGeminiQuota:
			sum.ActiveModelFraction = sum.GeminiMinFraction
			sum.HasActiveModelQuota = true
		case sum.HasModelQuota:
			sum.ActiveModelFraction = sum.MinModelFraction
			sum.HasActiveModelQuota = true
		}
	}

	// Never raise LowCreditsWarning solely because Google One AI overage credits == 0 while active model pool > 20%.
	sum.LowCreditsWarning = (sum.HasActiveModelQuota && sum.ActiveModelFraction <= 0.20) ||
		(!sum.HasAICreditsInfo && sum.AvailablePromptCredits > 0 && sum.AvailablePromptCredits <= 50)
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

// HasAuthTokenRPC triggers AuthClient.syncWithStoredToken inside a running language_server without restarting it.
func HasAuthTokenRPC(ctx context.Context, baseURL string, csrfToken string) (bool, error) {
	var parsed struct {
		HasToken bool `json:"hasToken"`
	}
	if err := postConnectRPC(ctx, baseURL, "/exa.language_server_pb.LanguageServerService/HasAuthToken", csrfToken, struct{}{}, &parsed); err != nil {
		return false, err
	}
	return parsed.HasToken, nil
}

// GetAuthStatusRPC validates/refreshes auth status cache inside a running language_server.
func GetAuthStatusRPC(ctx context.Context, baseURL string, csrfToken string) error {
	return postConnectRPC(ctx, baseURL, "/exa.language_server_pb.LanguageServerService/GetAuthStatus", csrfToken, struct{}{}, nil)
}

// RefreshModelConfigDataRPC triggers GetCascadeModelConfigData on a live language_server so CodeAssistClient
// immediately reloads the newly hot-swapped account's served model catalog in memory.
func RefreshModelConfigDataRPC(ctx context.Context, baseURL string, csrfToken string) error {
	return postConnectRPC(ctx, baseURL, "/exa.language_server_pb.LanguageServerService/GetCascadeModelConfigData", csrfToken, struct{}{}, nil)
}

// TrajectoryErrorDetail describes a trailing termination error step on a live Cascade trajectory.
type TrajectoryErrorDetail struct {
	Reason         string
	FailedModel    string
	ErrorStepIndex int
	CreatedAt      time.Time
	IsError        bool
}

// DetectRecentTrajectoryErrorRPC inspects the tail steps of cascadeID on a live language_server for post-switch
// termination errors such as "unknown model key ...: model not found", 404 entity not found, or quota exhaustion.
func DetectRecentTrajectoryErrorRPC(ctx context.Context, baseURL string, csrfToken string, cascadeID string) (string, bool, error) {
	detail, err := DetectRecentTrajectoryErrorDetailRPC(ctx, baseURL, csrfToken, cascadeID, 0)
	if err != nil {
		return "", false, err
	}
	return detail.Reason, detail.IsError, nil
}

// DetectRecentTrajectoryErrorDetailRPC inspects only the tail steps of cascadeID (via stepOffset = max(0, stepCount - 6),
// avoiding >100MB full-history serialization timeouts on 180k+ step trajectories), classifies 404 entity cohort errors
// alongside unknown model keys, and extracts the preceding step's generatorModel and error timestamp.
func DetectRecentTrajectoryErrorDetailRPC(ctx context.Context, baseURL string, csrfToken string, cascadeID string, stepCount int) (TrajectoryErrorDetail, error) {
	var parsed struct {
		Steps []struct {
			Type     string `json:"type"`
			Status   string `json:"status"`
			Metadata *struct {
				CreatedAt      string `json:"createdAt"`
				GeneratorModel string `json:"generatorModel"`
			} `json:"metadata"`
			ErrorMessage *struct {
				Error *struct {
					UserErrorMessage  string `json:"userErrorMessage"`
					ModelErrorMessage string `json:"modelErrorMessage"`
					ShortError        string `json:"shortError"`
				} `json:"error"`
			} `json:"errorMessage"`
		} `json:"steps"`
	}
	offset := 0
	if stepCount > 6 {
		offset = stepCount - 6
	}
	payload := struct {
		CascadeID  string `json:"cascadeId"`
		StepOffset int    `json:"stepOffset,omitempty"`
	}{
		CascadeID:  strings.TrimSpace(cascadeID),
		StepOffset: offset,
	}
	if err := postConnectRPCWithClient(ctx, sharedLongRPCHTTPClient, baseURL, "/exa.language_server_pb.LanguageServerService/GetCascadeTrajectorySteps", csrfToken, payload, &parsed); err != nil {
		return TrajectoryErrorDetail{}, err
	}
	if len(parsed.Steps) == 0 {
		return TrajectoryErrorDetail{}, nil
	}

	// Only inspect trailing error step if execution has NOT subsequently recovered with a newer non-error step.
	lastIdx := len(parsed.Steps) - 1
	last := parsed.Steps[lastIdx]
	lastIsErr := strings.Contains(strings.ToUpper(last.Type), "ERROR") ||
		strings.Contains(strings.ToUpper(last.Status), "ERROR") ||
		last.ErrorMessage != nil
	if !lastIsErr {
		return TrajectoryErrorDetail{}, nil
	}

	var failedModel string
	for i := lastIdx; i >= 0; i-- {
		if parsed.Steps[i].Metadata != nil {
			if gm := strings.TrimSpace(parsed.Steps[i].Metadata.GeneratorModel); gm != "" {
				failedModel = gm
				break
			}
		}
	}

	var createdAt time.Time
	if last.Metadata != nil {
		if ts, ok := ParseTrajectoryTimestamp(last.Metadata.CreatedAt); ok {
			createdAt = ts
		}
	}
	errStepIdx := offset + lastIdx
	if stepCount > 0 && offset == 0 && stepCount >= len(parsed.Steps) {
		errStepIdx = stepCount - 1
	}

	start := len(parsed.Steps) - 3
	if start < 0 {
		start = 0
	}
	reason := "api_error"
	for i := lastIdx; i >= start; i-- {
		st := parsed.Steps[i]
		if st.ErrorMessage != nil && st.ErrorMessage.Error != nil {
			combined := strings.ToLower(strings.Join([]string{
				st.ErrorMessage.Error.UserErrorMessage,
				st.ErrorMessage.Error.ModelErrorMessage,
				st.ErrorMessage.Error.ShortError,
			}, " "))
			switch {
			case strings.Contains(combined, "unknown model key") ||
				strings.Contains(combined, "model not found") ||
				strings.Contains(combined, "requested entity was not found") ||
				strings.Contains(combined, "not_found (code 404)") ||
				strings.Contains(combined, "http 404 not found"):
				reason = "model_mismatch"
			case strings.Contains(combined, "quota") || strings.Contains(combined, "exhausted") || strings.Contains(combined, "429"):
				reason = "quota_error"
			case strings.TrimSpace(combined) != "":
				reason = "api_error"
			}
			break
		}
	}
	return TrajectoryErrorDetail{
		Reason:         reason,
		FailedModel:    failedModel,
		ErrorStepIndex: errStepIdx,
		CreatedAt:      createdAt,
		IsError:        true,
	}, nil
}

// QueryActiveConversationModelsRPC returns the deduplicated sorted list of generatorModel enums used by active
// or recently updated root conversations on a live language_server (bounded via stepOffset for <10ms latency).
func QueryActiveConversationModelsRPC(ctx context.Context, baseURL string, csrfToken string, freshSince time.Time) ([]string, error) {
	trajs, err := QueryCascadeTrajectoriesDetailedRPC(ctx, baseURL, csrfToken)
	if err != nil {
		return nil, err
	}
	type cand struct {
		id    string
		steps int
		mod   time.Time
	}
	var cands []cand
	for id, info := range trajs {
		if IsSubagentTrajectory(id, info) {
			continue
		}
		var mod time.Time
		if ts, ok := ParseTrajectoryTimestamp(info.LastModifiedTime); ok {
			mod = ts
		}
		if !IsActiveRunningCascadeStatus(info.Status) {
			if mod.IsZero() || mod.Before(freshSince) {
				continue
			}
		} else if !mod.IsZero() && mod.Before(freshSince.Add(-20*time.Minute)) {
			continue
		}
		cands = append(cands, cand{id: id, steps: info.StepCount, mod: mod})
	}
	sort.Slice(cands, func(i, j int) bool {
		return cands[i].mod.After(cands[j].mod)
	})
	if len(cands) > 8 {
		cands = cands[:8]
	}

	seen := make(map[string]bool)
	for _, c := range cands {
		offset := 0
		if c.steps > 6 {
			offset = c.steps - 6
		}
		var parsed struct {
			Steps []struct {
				Metadata *struct {
					GeneratorModel string `json:"generatorModel"`
				} `json:"metadata"`
			} `json:"steps"`
		}
		payload := struct {
			CascadeID  string `json:"cascadeId"`
			StepOffset int    `json:"stepOffset,omitempty"`
		}{
			CascadeID:  c.id,
			StepOffset: offset,
		}
		sCtx, cancel := context.WithTimeout(ctx, 900*time.Millisecond)
		sErr := postConnectRPC(sCtx, baseURL, "/exa.language_server_pb.LanguageServerService/GetCascadeTrajectorySteps", csrfToken, payload, &parsed)
		cancel()
		if sErr != nil {
			continue
		}
		for i := len(parsed.Steps) - 1; i >= 0; i-- {
			if parsed.Steps[i].Metadata != nil {
				if gm := strings.TrimSpace(parsed.Steps[i].Metadata.GeneratorModel); gm != "" {
					seen[gm] = true
					break
				}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for m := range seen {
		out = append(out, m)
	}
	sort.Strings(out)
	return out, nil
}

// QueryDefaultActiveConversationModels queries live daemon hubs for the generatorModel enums used by active root conversations.
func QueryDefaultActiveConversationModels() []string {
	hubs := ParseLiveDaemonHubs(DefaultDaemonDir(), IsProcessAlive)
	seen := make(map[string]bool)
	freshSince := time.Now().Add(-5 * time.Minute)
	for _, hub := range hubs {
		ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
		models, err := QueryActiveConversationModelsRPC(ctx, fmt.Sprintf("http://127.0.0.1:%d", hub.HTTPPort), hub.CSRFToken, freshSince)
		cancel()
		if err != nil {
			continue
		}
		for _, m := range models {
			seen[m] = true
		}
	}
	out := make([]string, 0, len(seen))
	for m := range seen {
		out = append(out, m)
	}
	sort.Strings(out)
	return out
}

// ResolveAlternateModelExcluding resolves a tier-matched sibling model from cat while strictly excluding failedModel
// (critical when an account cohort rejects failedModel with HTTP 404 even if GetUserStatus still lists failedModel).
func ResolveAlternateModelExcluding(failedModel string, modelSlug string, cat ModelCatalog) string {
	failed := strings.TrimSpace(failedModel)
	hint := strings.ToLower(strings.TrimSpace(modelSlug + " " + cat.ModelToLabel[failed]))
	tier := "high"
	switch {
	case strings.Contains(hint, "xhigh"):
		tier = "xhigh"
	case strings.Contains(hint, "medium"):
		tier = "medium"
	case strings.Contains(hint, "low"):
		tier = "low"
	case strings.Contains(hint, "thinking"):
		tier = "thinking"
	case strings.Contains(hint, "high"):
		tier = "high"
	}

	isAllowed := func(m string) bool {
		m = strings.TrimSpace(m)
		if m == "" || m == failed {
			return false
		}
		return len(cat.SupportedModels) == 0 || cat.SupportedModels[m]
	}

	pool := ClassifyModelPool(cat.ModelToLabel[failed]+" "+modelSlug, failed)
	if pool == "gemini" {
		for _, fam := range []string{"gemini-4-hydrogen-", "gemini-4-carbon-", "gemini-4-neon-", "gemini-4-argon-"} {
			if cand := strings.TrimSpace(cat.SlugToModel[fam+tier]); isAllowed(cand) {
				return cand
			}
		}
		var keys []string
		for m := range cat.ModelToLabel {
			keys = append(keys, m)
		}
		sort.Strings(keys)
		for _, m := range keys {
			if !isAllowed(m) || ClassifyModelPool(cat.ModelToLabel[m], m) != "gemini" {
				continue
			}
			lbl := strings.ToLower(cat.ModelToLabel[m])
			if strings.Contains(lbl, "("+tier+")") || strings.HasSuffix(lbl, " "+tier) {
				return m
			}
		}
	} else {
		var keys []string
		for m := range cat.ModelToLabel {
			keys = append(keys, m)
		}
		sort.Strings(keys)
		for _, m := range keys {
			if !isAllowed(m) || ClassifyModelPool(cat.ModelToLabel[m], m) != "claude" {
				continue
			}
			lbl := strings.ToLower(cat.ModelToLabel[m])
			if strings.Contains(lbl, "("+tier+")") || strings.HasSuffix(lbl, " "+tier) {
				return m
			}
		}
	}

	if isAllowed(cat.DefaultModel) {
		return strings.TrimSpace(cat.DefaultModel)
	}
	var fallbackKeys []string
	for m := range cat.SupportedModels {
		fallbackKeys = append(fallbackKeys, m)
	}
	sort.Strings(fallbackKeys)
	for _, m := range fallbackKeys {
		if isAllowed(m) {
			return m
		}
	}
	return ""
}

// SmartFocusConversationRPC focuses a conversation in Antigravity IDE prior to loading and resuming it.
func SmartFocusConversationRPC(ctx context.Context, baseURL string, csrfToken string, cascadeID string) error {
	payload := struct {
		CascadeID string `json:"cascadeId"`
	}{CascadeID: strings.TrimSpace(cascadeID)}
	return postConnectRPC(ctx, baseURL, "/exa.language_server_pb.LanguageServerService/SmartFocusConversation", csrfToken, payload, nil)
}

// ModelCatalog maps model slugs ("gemini-4-carbon-high") to language_server enum tokens ("MODEL_PLACEHOLDER_M427") and labels.
type ModelCatalog struct {
	DefaultModel    string
	SupportedModels map[string]bool
	SlugToModel     map[string]string
	ModelToLabel    map[string]string
}

// QueryModelCatalogRPC fetches the active default model enum, supported model enums, and slug<->enum mappings from GetUserStatus.
func QueryModelCatalogRPC(ctx context.Context, baseURL string, csrfToken string) (ModelCatalog, error) {
	var parsed struct {
		UserStatus struct {
			CascadeModelConfigData struct {
				DefaultOverrideModelConfig struct {
					ModelOrAlias struct {
						Model string `json:"model"`
					} `json:"modelOrAlias"`
				} `json:"defaultOverrideModelConfig"`
				ClientModelConfigs []struct {
					Label        string `json:"label"`
					ModelID      string `json:"modelId"`
					Disabled     bool   `json:"disabled"`
					ModelOrAlias struct {
						Model string `json:"model"`
					} `json:"modelOrAlias"`
				} `json:"clientModelConfigs"`
			} `json:"cascadeModelConfigData"`
		} `json:"userStatus"`
	}
	if err := postConnectRPC(ctx, baseURL, "/exa.language_server_pb.LanguageServerService/GetUserStatus", csrfToken, struct{}{}, &parsed); err != nil {
		return ModelCatalog{}, err
	}
	cat := ModelCatalog{
		DefaultModel:    strings.TrimSpace(parsed.UserStatus.CascadeModelConfigData.DefaultOverrideModelConfig.ModelOrAlias.Model),
		SupportedModels: make(map[string]bool),
		SlugToModel:     make(map[string]string),
		ModelToLabel:    make(map[string]string),
	}
	for _, cfg := range parsed.UserStatus.CascadeModelConfigData.ClientModelConfigs {
		m := strings.TrimSpace(cfg.ModelOrAlias.Model)
		slug := strings.ToLower(strings.TrimSpace(cfg.ModelID))
		if m == "" || cfg.Disabled || strings.HasSuffix(slug, "-disabled") {
			continue
		}
		cat.SupportedModels[m] = true
		if lbl := strings.TrimSpace(cfg.Label); lbl != "" {
			cat.ModelToLabel[m] = lbl
		}
		if slug != "" {
			cat.SlugToModel[slug] = m
		}
	}
	// Register tier-matched Gemini 4 codename aliases (carbon <-> hydrogen <-> neon <-> argon) without overriding exact entries.
	geminiFamilies := []string{"gemini-4-hydrogen-", "gemini-4-carbon-", "gemini-4-neon-", "gemini-4-argon-"}
	geminiTiers := []string{"low", "medium", "high", "xhigh", "thinking"}
	for _, tier := range geminiTiers {
		resolved := ""
		for _, fam := range geminiFamilies {
			if m := cat.SlugToModel[fam+tier]; m != "" {
				resolved = m
				break
			}
		}
		if resolved == "" {
			continue
		}
		for _, fam := range geminiFamilies {
			alias := fam + tier
			if cat.SlugToModel[alias] == "" {
				cat.SlugToModel[alias] = resolved
			}
		}
	}
	return cat, nil
}

// QuerySupportedModelIDsRPC fetches the active override model ID and the set of supported model IDs on a live language_server.
func QuerySupportedModelIDsRPC(ctx context.Context, baseURL string, csrfToken string) (string, map[string]bool, error) {
	cat, err := QueryModelCatalogRPC(ctx, baseURL, csrfToken)
	if err != nil {
		return "", nil, err
	}
	return cat.DefaultModel, cat.SupportedModels, nil
}

// ExtractRecentTranscriptModelSlug reads the tail of a conversation's transcript.jsonl and returns its latest PLANNER_RESPONSE model slug.
func ExtractRecentTranscriptModelSlug(brainDir string, convID string) string {
	if strings.TrimSpace(brainDir) == "" || strings.TrimSpace(convID) == "" {
		return ""
	}
	tp := filepath.Join(brainDir, strings.TrimSpace(convID), ".system_generated", "logs", "transcript.jsonl")
	f, err := os.Open(tp)
	if err != nil {
		return ""
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.Size() == 0 {
		return ""
	}
	const tailWindow int64 = 48 * 1024
	start := info.Size() - tailWindow
	if start < 0 {
		start = 0
	}
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return ""
	}
	buf, err := io.ReadAll(f)
	if err != nil {
		return ""
	}
	lines := bytes.Split(bytes.TrimSpace(buf), []byte{'\n'})
	for i := len(lines) - 1; i >= 0; i-- {
		line := bytes.TrimSpace(lines[i])
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		var step struct {
			Model string `json:"model"`
		}
		if json.Unmarshal(line, &step) == nil && strings.TrimSpace(step.Model) != "" {
			return strings.ToLower(strings.TrimSpace(step.Model))
		}
	}
	return ""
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
	return WaitForAccountEmailAcrossHubsExcluding(ctx, daemonDir, isAlive, nil, expectedEmail, pollInterval, nil)
}

// WaitForAccountEmailAcrossHubsExcluding polls live non-excluded hub_*.json instances until one reports expectedEmail via GetUserStatus.
// If a newly spawned hub repeatedly reports a non-empty stale email (>= 3 polls), onStaleHub is invoked once to allow self-healing recycle.
func WaitForAccountEmailAcrossHubsExcluding(
	ctx context.Context,
	daemonDir string,
	isAlive func(uint32) bool,
	excludedPIDs map[uint32]bool,
	expectedEmail string,
	pollInterval time.Duration,
	onStaleHub func(hub LanguageServerHub, gotEmail string),
) (LanguageServerHub, string, error) {
	want := strings.ToLower(strings.TrimSpace(expectedEmail))
	if want == "" {
		return LanguageServerHub{}, "", fmt.Errorf("expectedEmail is empty")
	}
	if pollInterval <= 0 {
		pollInterval = 400 * time.Millisecond
	}

	ignored := make(map[uint32]bool, len(excludedPIDs))
	for pid, v := range excludedPIDs {
		if v {
			ignored[pid] = true
		}
	}

	var lastSeen string
	var lastErr error
	staleHits := map[uint32]int{}
	healedOnce := false
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	probeOnce := func() (LanguageServerHub, string, bool) {
		hubs := ParseLiveDaemonHubs(daemonDir, isAlive)
		for _, hub := range hubs {
			if ignored[hub.PID] {
				continue
			}
			callCtx, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
			got, err := QueryUserStatusRPC(callCtx, fmt.Sprintf("http://127.0.0.1:%d", hub.HTTPPort), hub.CSRFToken)
			cancel()
			if err != nil {
				lastErr = err
				continue
			}
			gotTrim := strings.TrimSpace(got)
			lastSeen = gotTrim
			if strings.EqualFold(gotTrim, want) {
				return hub, gotTrim, true
			}
			if gotTrim != "" {
				staleHits[hub.PID]++
				if staleHits[hub.PID] >= 3 && onStaleHub != nil && !healedOnce {
					healedOnce = true
					ignored[hub.PID] = true
					onStaleHub(hub, gotTrim)
				}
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

// ScanInterruptedBrainConversations scans recent conversation transcripts (modified within maxAge)
// and returns conversationID -> resume reason ("quota_error" for any terminal ERROR_MESSAGE,
// "interrupted" for mid-turn tool pause), ignoring completed idle conversations.
func ScanInterruptedBrainConversations(brainDir string, now time.Time, maxAge time.Duration) map[string]string {
	out := map[string]string{}
	if strings.TrimSpace(brainDir) == "" {
		return out
	}
	if maxAge <= 0 {
		maxAge = 15 * time.Minute
	}
	entries, err := os.ReadDir(brainDir)
	if err != nil {
		return out
	}
	cutoff := now.Add(-maxAge)
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		id := strings.TrimSpace(ent.Name())
		if id == "" {
			continue
		}
		tp := filepath.Join(brainDir, id, ".system_generated", "logs", "transcript.jsonl")
		info, statErr := os.Stat(tp)
		if statErr != nil || info.ModTime().Before(cutoff) {
			continue
		}
		if reason := inspectTranscriptResumeReason(tp); reason != "" {
			out[id] = reason
		}
	}
	return out
}

func inspectTranscriptResumeReason(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.Size() == 0 {
		return ""
	}
	const tailWindow int64 = 32 * 1024
	start := info.Size() - tailWindow
	if start < 0 {
		start = 0
	}
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return ""
	}
	buf, err := io.ReadAll(f)
	if err != nil {
		return ""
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
		if step.Type == "ERROR_MESSAGE" || strings.TrimSpace(step.Error) != "" {
			return "quota_error"
		}
		if step.Type == "USER_INPUT" {
			return ""
		}
		if step.Source == "MODEL" && step.Type == "GENERIC" && step.Status == "DONE" {
			return "interrupted"
		}
		if step.Type == "PLANNER_RESPONSE" && len(step.ToolCalls) > 0 {
			return "interrupted"
		}
		return ""
	}
	return ""
}
