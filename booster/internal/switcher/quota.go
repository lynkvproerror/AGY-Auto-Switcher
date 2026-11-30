package switcher

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/vault"
)

const defaultCloudCodeBaseURL = "https://daily-cloudcode-pa.googleapis.com"

// TokenRefresher exchanges a refresh_token for a fresh access_token when an account's cached token is expired.
type TokenRefresher func(ctx context.Context, refreshToken string) (oauthflow.AuthorizedAccount, error)

// QuotaStore maintains live and disk-cached per-account quota fractions.
type QuotaStore struct {
	mu         sync.RWMutex
	logDir     string
	baseURL    string
	httpClient *http.Client
	byEmail    map[string]AccountQuota
}

// NewQuotaStore constructs a QuotaStore persisting snapshots into logDir and querying baseURL.
func NewQuotaStore(logDir string, baseURL string) *QuotaStore {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = defaultCloudCodeBaseURL
	}
	return &QuotaStore{
		logDir:  logDir,
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		httpClient: &http.Client{
			Timeout: 12 * time.Second,
		},
		byEmail: make(map[string]AccountQuota),
	}
}

// Set inserts or updates an AccountQuota entry in memory.
func (qs *QuotaStore) Set(q AccountQuota) {
	email := strings.ToLower(strings.TrimSpace(q.Email))
	if email == "" {
		return
	}
	q.Email = email
	qs.mu.Lock()
	qs.byEmail[email] = q
	qs.mu.Unlock()
}

// Get retrieves an AccountQuota entry by email.
func (qs *QuotaStore) Get(email string) (AccountQuota, bool) {
	qs.mu.RLock()
	defer qs.mu.RUnlock()
	q, ok := qs.byEmail[strings.ToLower(strings.TrimSpace(email))]
	return q, ok
}

// Snapshot returns a copy of all cached AccountQuota entries.
func (qs *QuotaStore) Snapshot() map[string]AccountQuota {
	qs.mu.RLock()
	defer qs.mu.RUnlock()
	out := make(map[string]AccountQuota, len(qs.byEmail))
	for k, v := range qs.byEmail {
		out[k] = v
	}
	return out
}

// UpdateFromLiveSummary updates the active account's live MinModelFraction from localhost Connect-RPC GetUserStatus
// without overwriting canonical Weekly/5h bucket fractions fetched from Cloud Code.
func (qs *QuotaStore) UpdateFromLiveSummary(sum *idlegate.UserQuotaCreditsSummary) {
	if sum == nil || strings.TrimSpace(sum.Email) == "" {
		return
	}
	email := strings.ToLower(strings.TrimSpace(sum.Email))
	qs.mu.Lock()
	cur, exists := qs.byEmail[email]
	if !exists {
		cur = AccountQuota{
			Email:                  email,
			Tier:                   "PRO",
			WeeklyFraction:         sum.MinModelFraction,
			FiveHourFraction:       sum.MinModelFraction,
			ClaudeWeeklyFraction:   1.0,
			ClaudeFiveHourFraction: 1.0,
			MinModelFraction:       sum.MinModelFraction,
			Status:                 classifyQuotaStatus(sum.MinModelFraction),
			LastUpdated:            time.Now().UTC(),
		}
	} else {
		cur.MinModelFraction = sum.MinModelFraction
	}
	qs.byEmail[email] = cur
	qs.mu.Unlock()
}

func classifyQuotaStatus(minFrac float64) string {
	switch {
	case minFrac >= 0.999:
		return "Pristine"
	case minFrac > 0.50:
		return "Plentiful"
	case minFrac > 0.20:
		return "Moderate"
	default:
		return "Low Gemini"
	}
}

// HydrateFromDisk loads the newest *_quota_log.json file from logDir so startup has instant Weekly & 5h data.
func (qs *QuotaStore) HydrateFromDisk() int {
	if strings.TrimSpace(qs.logDir) == "" {
		return 0
	}
	entries, err := os.ReadDir(qs.logDir)
	if err != nil {
		return 0
	}
	var files []string
	for _, ent := range entries {
		if !ent.IsDir() && strings.HasSuffix(strings.ToLower(ent.Name()), "_quota_log.json") {
			files = append(files, filepath.Join(qs.logDir, ent.Name()))
		}
	}
	if len(files) == 0 {
		return 0
	}
	sort.Strings(files)
	latest := files[len(files)-1]
	raw, err := os.ReadFile(latest)
	if err != nil {
		return 0
	}

	type diskBucket struct {
		WeeklyFraction   float64 `json:"weekly_fraction"`
		FiveHourFraction float64 `json:"five_hour_fraction"`
		WeeklyReset      string  `json:"weekly_reset"`
		FiveHourReset    string  `json:"five_hour_reset"`
	}
	var doc struct {
		Matrix map[string]struct {
			Email        string     `json:"email"`
			Tier         string     `json:"tier"`
			Gemini       diskBucket `json:"gemini"`
			Claude       diskBucket `json:"claude"`
			ProjectID    string     `json:"project_id"`
			Status       string     `json:"status"`
			IsForbidden  bool       `json:"is_forbidden"`
			TosBlocked   bool       `json:"tos_blocked"`
			ErrorMessage string     `json:"error_message"`
			LastUpdated  time.Time  `json:"last_updated"`
		} `json:"matrix"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return 0
	}

	loaded := 0
	qs.mu.Lock()
	for k, item := range doc.Matrix {
		email := strings.ToLower(strings.TrimSpace(item.Email))
		if email == "" {
			email = strings.ToLower(strings.TrimSpace(k))
		}
		if email == "" || !strings.Contains(email, "@") {
			continue
		}
		wk := clampFraction(item.Gemini.WeeklyFraction)
		fh := clampFraction(item.Gemini.FiveHourFraction)
		cwk := clampFraction(item.Claude.WeeklyFraction)
		cfh := clampFraction(item.Claude.FiveHourFraction)
		if item.Claude.WeeklyFraction == 0 && item.Claude.FiveHourFraction == 0 {
			cwk = 1.0
			cfh = 1.0
		}
		qs.byEmail[email] = AccountQuota{
			Email:                  email,
			Tier:                   strings.ToUpper(strings.TrimSpace(item.Tier)),
			WeeklyFraction:         wk,
			FiveHourFraction:       fh,
			ClaudeWeeklyFraction:   cwk,
			ClaudeFiveHourFraction: cfh,
			MinModelFraction:       math.Min(wk, fh),
			Status:                 item.Status,
			ProjectID:              item.ProjectID,
			WeeklyReset:            item.Gemini.WeeklyReset,
			FiveHourReset:          item.Gemini.FiveHourReset,
			IsForbidden:            item.IsForbidden,
			TosBlocked:             item.TosBlocked,
			ErrorMessage:           item.ErrorMessage,
			LastUpdated:            item.LastUpdated,
		}
		loaded++
	}
	qs.mu.Unlock()
	return loaded
}

func clampFraction(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// SaveToDisk writes the current quota matrix to logs/quota_log/YYYY-MM-DD_quota_log.json.
func (qs *QuotaStore) SaveToDisk() error {
	if strings.TrimSpace(qs.logDir) == "" {
		return nil
	}
	snap := qs.Snapshot()
	type logBucket struct {
		ModelID           string  `json:"model_id"`
		RemainingFraction float64 `json:"remaining_fraction"`
		FiveHourFraction  float64 `json:"five_hour_fraction"`
		WeeklyFraction    float64 `json:"weekly_fraction"`
		FiveHourReset     string  `json:"five_hour_reset,omitempty"`
		WeeklyReset       string  `json:"weekly_reset,omitempty"`
	}
	type logEntry struct {
		Email        string    `json:"email"`
		Tier         string    `json:"tier,omitempty"`
		Gemini       logBucket `json:"gemini"`
		Claude       logBucket `json:"claude"`
		ProjectID    string    `json:"project_id,omitempty"`
		Status       string    `json:"status"`
		IsForbidden  bool      `json:"is_forbidden,omitempty"`
		TosBlocked   bool      `json:"tos_blocked,omitempty"`
		ErrorMessage string    `json:"error_message,omitempty"`
		LastUpdated  time.Time `json:"last_updated"`
	}
	matrix := make(map[string]logEntry, len(snap))
	for email, q := range snap {
		matrix[email] = logEntry{
			Email: email,
			Tier:  q.Tier,
			Gemini: logBucket{
				ModelID:           "gemini-weekly",
				RemainingFraction: q.WeeklyFraction,
				FiveHourFraction:  q.FiveHourFraction,
				WeeklyFraction:    q.WeeklyFraction,
				FiveHourReset:     q.FiveHourReset,
				WeeklyReset:       q.WeeklyReset,
			},
			Claude: logBucket{
				ModelID:           "3p-weekly",
				RemainingFraction: q.ClaudeWeeklyFraction,
				FiveHourFraction:  q.ClaudeFiveHourFraction,
				WeeklyFraction:    q.ClaudeWeeklyFraction,
			},
			ProjectID:    q.ProjectID,
			Status:       q.Status,
			IsForbidden:  q.IsForbidden,
			TosBlocked:   q.TosBlocked,
			ErrorMessage: q.ErrorMessage,
			LastUpdated:  q.LastUpdated,
		}
	}
	doc := map[string]any{
		"saved_at":      time.Now().UTC(),
		"account_count": len(matrix),
		"matrix":        matrix,
	}
	fname := time.Now().Format("2006-01-02") + "_quota_log.json"
	return writeJSONAtomicFile(filepath.Join(qs.logDir, fname), doc)
}

// FetchAccountQuota queries Cloud Code loadCodeAssist + retrieveUserQuotaSummary for a single account,
// decoding nested groups[].buckets[].bucketId as well as proto3 omitted zero fractions.
func (qs *QuotaStore) FetchAccountQuota(ctx context.Context, cred vault.StoredCredential, refresher TokenRefresher) (AccountQuota, error) {
	email := strings.ToLower(strings.TrimSpace(cred.Email))
	accessToken := strings.TrimSpace(cred.AccessToken)
	if (accessToken == "" || (!cred.Expiry.IsZero() && time.Until(cred.Expiry) < 3*time.Minute)) && refresher != nil && cred.RefreshToken != "" {
		refreshed, err := refresher(ctx, cred.RefreshToken)
		if err != nil {
			return AccountQuota{}, err
		}
		accessToken = strings.TrimSpace(refreshed.AccessToken)
	}
	if accessToken == "" {
		return AccountQuota{}, fmt.Errorf("missing access_token for %s", email)
	}

	projectID := strings.TrimSpace(cred.ProjectID)
	tier := strings.ToUpper(strings.TrimSpace(cred.Tier))

	// 1. Resolve Cloud Code project & paid subscription tier via loadCodeAssist
	var caResp struct {
		CloudProject any `json:"cloudaicompanionProject"`
		CurrentTier  *struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"currentTier"`
		PaidTier *struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"paidTier"`
	}
	caReq := map[string]any{
		"mode": "FULL_ELIGIBILITY_CHECK",
		"metadata": map[string]any{
			"ideName":       "antigravity",
			"ideType":       "ANTIGRAVITY",
			"ideVersion":    "2.35.1",
			"pluginVersion": "1.0.3.5",
			"platform":      "WINDOWS_AMD64",
			"updateChannel": "stable",
			"pluginType":    "GEMINI",
		},
	}
	if projectID != "" {
		caReq["cloudaicompanionProject"] = projectID
	}
	if statusCode, body, err := qs.postCloudCode(ctx, "/v1internal:loadCodeAssist", accessToken, caReq); err == nil && statusCode == http.StatusOK {
		_ = json.Unmarshal(body, &caResp)
		switch v := caResp.CloudProject.(type) {
		case string:
			if strings.TrimSpace(v) != "" {
				projectID = strings.TrimSpace(v)
			}
		case map[string]any:
			if id, ok := v["id"].(string); ok && strings.TrimSpace(id) != "" {
				projectID = strings.TrimSpace(id)
			}
		}
		if caResp.PaidTier != nil && (caResp.PaidTier.Name != "" || caResp.PaidTier.ID != "") {
			tier = normalizeTierName(caResp.PaidTier.Name, caResp.PaidTier.ID)
		} else if caResp.CurrentTier != nil && (caResp.CurrentTier.Name != "" || caResp.CurrentTier.ID != "") {
			tier = normalizeTierName(caResp.CurrentTier.Name, caResp.CurrentTier.ID)
		}
	}
	if projectID == "" {
		projectID = "aicode-consumers"
	}
	if tier == "" {
		tier = "PRO"
	}

	// 2. Fetch canonical quota groups & buckets via retrieveUserQuotaSummary
	qReq := map[string]any{"project": projectID}
	statusCode, body, err := qs.postCloudCode(ctx, "/v1internal:retrieveUserQuotaSummary", accessToken, qReq)
	if err != nil {
		return AccountQuota{}, err
	}
	if statusCode == http.StatusForbidden {
		q := AccountQuota{
			Email:        email,
			Tier:         tier,
			ProjectID:    projectID,
			IsForbidden:  true,
			Status:       "Forbidden",
			ErrorMessage: strings.TrimSpace(string(body)),
			LastUpdated:  time.Now().UTC(),
		}
		qs.Set(q)
		return q, fmt.Errorf("quota forbidden (403) for %s", email)
	}
	if statusCode != http.StatusOK {
		return AccountQuota{}, fmt.Errorf("retrieveUserQuotaSummary HTTP %d: %s", statusCode, strings.TrimSpace(string(body)))
	}

	type rawBucket struct {
		BucketID               string   `json:"bucketId"`
		BucketIDSnake          string   `json:"bucket_id"`
		ModelID                string   `json:"modelId"`
		ModelIDSnake           string   `json:"model_id"`
		BucketName             string   `json:"bucketName"`
		BucketNameSnake        string   `json:"bucket_name"`
		Window                 string   `json:"window"`
		Description            string   `json:"description"`
		IsExhausted            bool     `json:"isExhausted"`
		TokenType              string   `json:"tokenType"`
		TokenTypeSnake         string   `json:"token_type"`
		RemainingFraction      *float64 `json:"remainingFraction"`
		RemainingFractionSnake *float64 `json:"remaining_fraction"`
		ResetTime              string   `json:"resetTime"`
		ResetTimeSnake         string   `json:"reset_time"`
	}
	var qResp struct {
		Groups []struct {
			DisplayName string      `json:"displayName"`
			Buckets     []rawBucket `json:"buckets"`
		} `json:"groups"`
		Buckets      []rawBucket `json:"buckets"`
		QuotaBuckets []rawBucket `json:"quota_buckets"`
		QuotaCamel   []rawBucket `json:"quotaBuckets"`
	}
	if err := json.Unmarshal(body, &qResp); err != nil {
		return AccountQuota{}, fmt.Errorf("parse retrieveUserQuotaSummary: %w", err)
	}

	var allBuckets []rawBucket
	for _, g := range qResp.Groups {
		allBuckets = append(allBuckets, g.Buckets...)
	}
	allBuckets = append(append(append(allBuckets, qResp.Buckets...), qResp.QuotaBuckets...), qResp.QuotaCamel...)

	wk := 1.0
	fh := 1.0
	cwk := 1.0
	cfh := 1.0
	var wkReset, fhReset string
	hasWk, hasFh := false, false

	for _, b := range allBuckets {
		id := strings.ToLower(firstNonEmpty(b.BucketID, b.BucketIDSnake, b.ModelID, b.ModelIDSnake, b.BucketName, b.BucketNameSnake))
		if id == "" {
			continue
		}
		rst := firstNonEmpty(b.ResetTime, b.ResetTimeSnake)

		var frac float64
		switch {
		case b.RemainingFraction != nil:
			frac = clampFraction(*b.RemainingFraction)
		case b.RemainingFractionSnake != nil:
			frac = clampFraction(*b.RemainingFractionSnake)
		case b.IsExhausted || strings.Contains(strings.ToLower(b.Description), "exhausted") || rst != "":
			// Proto3 JSON omits remainingFraction when its float64 value is 0.0!
			frac = 0.0
		default:
			continue
		}

		switch {
		case id == "gemini-weekly" || (strings.Contains(id, "weekly") && !strings.Contains(id, "3p") && !strings.Contains(id, "claude")):
			wk = frac
			wkReset = rst
			hasWk = true
		case id == "gemini-5h" || (strings.Contains(id, "5h") && !strings.Contains(id, "3p") && !strings.Contains(id, "claude")):
			fh = frac
			fhReset = rst
			hasFh = true
		case id == "3p-weekly" || (strings.Contains(id, "weekly") && (strings.Contains(id, "3p") || strings.Contains(id, "claude"))):
			cwk = frac
		case id == "3p-5h" || (strings.Contains(id, "5h") && (strings.Contains(id, "3p") || strings.Contains(id, "claude"))):
			cfh = frac
		}
	}
	if !hasWk && hasFh {
		wk = fh
	} else if !hasFh && hasWk {
		fh = wk
	}

	minGem := math.Min(wk, fh)
	out := AccountQuota{
		Email:                  email,
		Tier:                   tier,
		WeeklyFraction:         wk,
		FiveHourFraction:       fh,
		ClaudeWeeklyFraction:   cwk,
		ClaudeFiveHourFraction: cfh,
		MinModelFraction:       minGem,
		Status:                 classifyQuotaStatus(minGem),
		ProjectID:              projectID,
		WeeklyReset:            wkReset,
		FiveHourReset:          fhReset,
		LastUpdated:            time.Now().UTC(),
	}
	qs.Set(out)
	_ = qs.SaveToDisk()
	return out, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func normalizeTierName(name string, id string) string {
	comb := strings.ToUpper(name + " " + id)
	switch {
	case strings.Contains(comb, "ULTRA"):
		return "ULTRA"
	case strings.Contains(comb, "PRO") || strings.Contains(comb, "PLUS") || strings.Contains(comb, "STANDARD"):
		return "PRO"
	case strings.Contains(comb, "FREE"):
		return "FREE"
	default:
		return "PRO"
	}
}

func (qs *QuotaStore) postCloudCode(ctx context.Context, path string, accessToken string, payload any) (int, []byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, qs.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "antigravity/2.35.1 windows/amd64 google-api-nodejs-client/10.3.0")
	resp, err := qs.httpClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return resp.StatusCode, body, err
}
