package switcher

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/vault"
)

const defaultCloudCodeBaseURL = "https://daily-cloudcode-pa.googleapis.com"

// ErrQuotaForbidden indicates that Cloud Code rejected retrieveUserQuotaSummary with HTTP 403 (VerifyRequired or Forbidden/ToS)
// while the OAuth access_token itself was accepted by Google.
var ErrQuotaForbidden = errors.New("quota forbidden (403)")

// TokenRefresher exchanges a refresh_token for a fresh access_token when an account's cached token is expired.
type TokenRefresher func(ctx context.Context, refreshToken string) (oauthflow.AuthorizedAccount, error)

// QuotaStore maintains live and disk-cached per-account quota fractions and Google One AI credit balances.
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
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.ForceAttemptHTTP2 = true
	tr.MaxIdleConns = 32
	tr.MaxIdleConnsPerHost = 16
	tr.IdleConnTimeout = 90 * time.Second
	return &QuotaStore{
		logDir:  logDir,
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		httpClient: &http.Client{
			Transport: tr,
			Timeout:   12 * time.Second,
		},
		byEmail: make(map[string]AccountQuota),
	}
}

// Set inserts or updates an AccountQuota entry in memory, preserving previously learned model cohort lists when omitted.
func (qs *QuotaStore) Set(q AccountQuota) {
	email := strings.ToLower(strings.TrimSpace(q.Email))
	if email == "" {
		return
	}
	q.Email = email
	qs.mu.Lock()
	if prev, ok := qs.byEmail[email]; ok {
		if len(q.SupportedModels) == 0 && len(prev.SupportedModels) > 0 {
			q.SupportedModels = append([]string(nil), prev.SupportedModels...)
		}
		if len(q.UnsupportedModels) == 0 && len(prev.UnsupportedModels) > 0 {
			q.UnsupportedModels = append([]string(nil), prev.UnsupportedModels...)
			if len(q.UnsupportedModelAt) == 0 && len(prev.UnsupportedModelAt) > 0 {
				q.UnsupportedModelAt = cloneUnsupportedModelAt(prev.UnsupportedModelAt)
			}
		} else if len(q.UnsupportedModels) > 0 && len(q.UnsupportedModelAt) == 0 && len(prev.UnsupportedModelAt) > 0 {
			q.UnsupportedModelAt = cloneUnsupportedModelAt(prev.UnsupportedModelAt)
		}
	}
	q.UnsupportedModels, q.UnsupportedModelAt = PruneStaleOrContradictedUnsupportedModels(
		q.Tier, q.SupportedModels, q.UnsupportedModels, q.UnsupportedModelAt, time.Now().UTC(),
	)
	qs.byEmail[email] = q
	qs.mu.Unlock()
}

// RecordUnsupportedModel records that email's backend cohort rejected modelID (e.g. HTTP 404 entity not found)
// with a bounded TTL timestamp and persists the updated quota matrix to disk so future switches avoid this account while modelID is active.
func (qs *QuotaStore) RecordUnsupportedModel(email string, modelID string) {
	em := strings.ToLower(strings.TrimSpace(email))
	mid := strings.TrimSpace(modelID)
	if em == "" || mid == "" {
		return
	}
	now := time.Now().UTC()
	qs.mu.Lock()
	cur, exists := qs.byEmail[em]
	if !exists {
		cur = AccountQuota{
			Email:                  em,
			Tier:                   "PRO",
			WeeklyFraction:         0.50,
			FiveHourFraction:       0.50,
			ClaudeWeeklyFraction:   1.0,
			ClaudeFiveHourFraction: 1.0,
			MinModelFraction:       0.50,
			LastUpdated:            now,
		}
	}
	cur.UnsupportedModelAt = cloneUnsupportedModelAt(cur.UnsupportedModelAt)
	if cur.UnsupportedModelAt == nil {
		cur.UnsupportedModelAt = make(map[string]time.Time, 2)
	}
	for _, existing := range cur.UnsupportedModels {
		if ModelsEquivalent(existing, mid) {
			cur.UnsupportedModelAt[existing] = now
			qs.byEmail[em] = cur
			qs.mu.Unlock()
			return
		}
	}
	cur.UnsupportedModels = append(cur.UnsupportedModels, mid)
	cur.UnsupportedModelAt[mid] = now
	sort.Strings(cur.UnsupportedModels)
	qs.byEmail[em] = cur
	qs.mu.Unlock()
	_ = qs.SaveToDisk()
}

// ClearUnsupportedModel removes any equivalent entry for modelID from email's UnsupportedModels (e.g. after upstream
// succeeds on modelID) and persists the healed matrix when an entry was removed.
func (qs *QuotaStore) ClearUnsupportedModel(email string, modelID string) bool {
	em := strings.ToLower(strings.TrimSpace(email))
	mid := strings.TrimSpace(modelID)
	if qs == nil || em == "" || mid == "" {
		return false
	}
	qs.mu.Lock()
	cur, exists := qs.byEmail[em]
	if !exists || len(cur.UnsupportedModels) == 0 {
		qs.mu.Unlock()
		return false
	}
	var kept []string
	removed := false
	for _, existing := range cur.UnsupportedModels {
		if ModelsEquivalent(existing, mid) {
			removed = true
			continue
		}
		kept = append(kept, existing)
	}
	if !removed {
		qs.mu.Unlock()
		return false
	}
	cur.UnsupportedModels = kept
	if len(cur.UnsupportedModelAt) > 0 {
		cleanedAt := cloneUnsupportedModelAt(cur.UnsupportedModelAt)
		for k := range cleanedAt {
			if ModelsEquivalent(k, mid) {
				delete(cleanedAt, k)
			}
		}
		if len(cleanedAt) == 0 {
			cur.UnsupportedModelAt = nil
		} else {
			cur.UnsupportedModelAt = cleanedAt
		}
	}
	qs.byEmail[em] = cur
	qs.mu.Unlock()
	_ = qs.SaveToDisk()
	return true
}

// Get retrieves an AccountQuota entry by email.
func (qs *QuotaStore) Get(email string) (AccountQuota, bool) {
	qs.mu.RLock()
	defer qs.mu.RUnlock()
	q, ok := qs.byEmail[strings.ToLower(strings.TrimSpace(email))]
	return q, ok
}

// Delete removes a single account entry from QuotaStore in memory.
func (qs *QuotaStore) Delete(email string) bool {
	em := strings.ToLower(strings.TrimSpace(email))
	if em == "" {
		return false
	}
	qs.mu.Lock()
	_, existed := qs.byEmail[em]
	delete(qs.byEmail, em)
	qs.mu.Unlock()
	return existed
}

// PruneCredentials removes any orphaned AccountQuota entries whose email is not present in creds.
func (qs *QuotaStore) PruneCredentials(creds []vault.StoredCredential) int {
	if qs == nil {
		return 0
	}
	valid := make(map[string]bool, len(creds))
	for _, c := range creds {
		if em := strings.ToLower(strings.TrimSpace(c.Email)); em != "" {
			valid[em] = true
		}
	}
	removed := 0
	qs.mu.Lock()
	for em := range qs.byEmail {
		if !valid[em] {
			delete(qs.byEmail, em)
			removed++
		}
	}
	qs.mu.Unlock()
	return removed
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

// ClassifyLivePaidTier returns "ULTRA", "PRO_TRIAL", or "PRO" when name/id explicitly denotes a paid or trial tier,
// and "" when empty or representing Free / Starter / Plus base tiers.
func ClassifyLivePaidTier(name string, id string) string {
	return classifyExplicitPaidIneligibleTier(name, id, "")
}

// UpdateFromLiveSummary updates the active account's live MinModelFraction and Google One AI credits from localhost Connect-RPC GetUserStatus
// without overwriting canonical Weekly/5h bucket fractions fetched from Cloud Code.
func (qs *QuotaStore) UpdateFromLiveSummary(sum *idlegate.UserQuotaCreditsSummary) {
	qs.UpdateFromLiveSummaryWithFallbackTier(sum, "")
}

func resetTimestampsMatch(a, b string) bool {
	ta, okA := ParseResetTimestamp(a)
	tb, okB := ParseResetTimestamp(b)
	if !okA || !okB {
		return false
	}
	diff := ta.Sub(tb)
	if diff < 0 {
		diff = -diff
	}
	return diff <= 15*time.Minute
}

func resolveHydratedLivePoolClamps(
	obs []idlegate.LivePoolQuotaObservation,
	pool string,
	hydratedWkReset string,
	hydratedFhReset string,
	nowUTC time.Time,
) (wkMin float64, hasWk bool, fhMin float64, hasFh bool) {
	for _, o := range obs {
		if !strings.EqualFold(strings.TrimSpace(o.Pool), pool) {
			continue
		}
		f := clampFraction(o.Fraction)
		target := ""
		switch {
		case hydratedWkReset != "" && resetTimestampsMatch(o.ResetTime, hydratedWkReset):
			target = "weekly"
		case hydratedFhReset != "" && resetTimestampsMatch(o.ResetTime, hydratedFhReset):
			target = "5h"
		default:
			win := idlegate.ClassifyQuotaResetWindow(o.ResetTime, nowUTC)
			if win == "expired" {
				continue
			}
			// Guard against <5h15m remaining on WeeklyReset when FiveHourReset is untouched ("") or distinct:
			if win == "5h" && hydratedFhReset == "" && hydratedWkReset != "" {
				if tw, ok := ParseResetTimestamp(hydratedWkReset); ok && tw.Sub(nowUTC) <= 5*time.Hour+15*time.Minute {
					target = "weekly"
				}
			}
			if target == "" {
				target = win
			}
		}
		switch target {
		case "weekly":
			if !hasWk || f < wkMin {
				wkMin, hasWk = f, true
			}
		case "5h":
			if !hasFh || f < fhMin {
				fhMin, hasFh = f, true
			}
		}
	}
	return wkMin, hasWk, fhMin, hasFh
}

// UpdateFromLiveSummaryWithFallbackTier updates the active account's live summary from localhost Connect-RPC GetUserStatus,
// seeding any newly created or unverified entry with fallbackTier (e.g. from vault.StoredCredential) when GetUserStatus omits userTier.
func (qs *QuotaStore) UpdateFromLiveSummaryWithFallbackTier(sum *idlegate.UserQuotaCreditsSummary, fallbackTier string) {
	if sum == nil || strings.TrimSpace(sum.Email) == "" {
		return
	}
	for slug, enumID := range sum.ModelAliases {
		poolHint := ""
		if sum.ModelPools != nil {
			poolHint = sum.ModelPools[slug]
		}
		RegisterDynamicModelMetadata(slug, enumID, poolHint)
	}
	for tok, pool := range sum.ModelPools {
		RegisterDynamicModelMetadata(tok, "", pool)
	}
	email := strings.ToLower(strings.TrimSpace(sum.Email))
	livePaidTier := ClassifyLivePaidTier(sum.UserTierName, sum.UserTierID)
	fbTier := strings.ToUpper(strings.TrimSpace(fallbackTier))
	qs.mu.Lock()
	cur, exists := qs.byEmail[email]
	if !exists {
		gemMin := sum.MinModelFraction
		if sum.HasGeminiQuota {
			gemMin = sum.GeminiMinFraction
		}
		claudeMin := 1.0
		if sum.HasClaudeQuota {
			claudeMin = sum.ClaudeMinFraction
		}
		initTier := fbTier
		if livePaidTier != "" {
			initTier = livePaidTier
		}
		if initTier == "" {
			initTier = "PRO"
		}
		cur = AccountQuota{
			Email:                  email,
			Tier:                   initTier,
			FromLiveSummaryOnly:    true,
			WeeklyFraction:         gemMin,
			FiveHourFraction:       gemMin,
			ClaudeWeeklyFraction:   claudeMin,
			ClaudeFiveHourFraction: claudeMin,
			HasClaudeQuota:         sum.HasClaudeQuota,
			MinModelFraction:       sum.MinModelFraction,
			AICreditsAmount:        sum.AICreditsAmount,
			AICreditsMinUse:        sum.AICreditsMinUse,
			Status:                 classifyQuotaStatus(gemMin, claudeMin),
			LastUpdated:            time.Now().UTC(),
		}
	} else {
		if livePaidTier != "" && !cur.IsForbidden && !cur.TosBlocked && (!cur.TierVerified || strings.TrimSpace(cur.Tier) == "" || strings.EqualFold(cur.Tier, "FREE")) {
			cur.Tier = livePaidTier
			cur.TierVerified = false
		} else if !cur.TierVerified && fbTier != "" && !cur.IsForbidden && !cur.TosBlocked && (strings.TrimSpace(cur.Tier) == "" || (livePaidTier == "" && strings.EqualFold(cur.Tier, "PRO"))) {
			cur.Tier = fbTier
		}
		if sum.HasClaudeQuota && !cur.HasClaudeQuota {
			cur.HasClaudeQuota = true
		}
		// Keep synthetic RAM-only entries (where Cloud Code buckets have not yet been fetched) aligned with live summary
		if cur.FromLiveSummaryOnly || (cur.ProjectID == "" && cur.WeeklyReset == "" && cur.FiveHourReset == "" && cur.ClaudeWeeklyReset == "" && cur.ClaudeFiveHourReset == "") {
			cur.MinModelFraction = sum.MinModelFraction
			gemMin := sum.MinModelFraction
			if sum.HasGeminiQuota {
				gemMin = sum.GeminiMinFraction
			}
			cur.WeeklyFraction = gemMin
			cur.FiveHourFraction = gemMin
			if sum.HasClaudeQuota {
				cur.ClaudeWeeklyFraction = sum.ClaudeMinFraction
				cur.ClaudeFiveHourFraction = sum.ClaudeMinFraction
			}
		} else {
			// Clamp hydrated Cloud Code buckets downward in real time whenever live GetUserStatus reports an active
			// non-expired 5-hour or 7-day resetTime window with lower remaining fraction than the last Cloud Code poll,
			// while NEVER allowing language_server.exe's 5-minute cached GetUserStatus to inflate hydrated fractions upward!
			clamped := false
			freeWeeklyOnly := IsFreeWeeklyOnlyGemini(cur.Tier, cur.WeeklyFraction, cur.FiveHourFraction, cur.FiveHourReset)
			if freeWeeklyOnly {
				// FREE (and weekly-only PLUS) accounts have NO separate 5-hour Gemini bucket! When <5h15m remains before their
				// 7-day reset, ClassifyQuotaResetWindow classifies resetTime as "5h". Always clamp WeeklyFraction and
				// FiveHourFraction together in lockstep so they never diverge and never sprout a fake 5h quota bar!
				minGemLive := cur.WeeklyFraction
				if sum.HasGeminiWeeklyQuota && clampFraction(sum.GeminiWeeklyMinFraction) < minGemLive {
					minGemLive = clampFraction(sum.GeminiWeeklyMinFraction)
				}
				if sum.HasGeminiFiveHourQuota && clampFraction(sum.GeminiFiveHourMinFraction) < minGemLive {
					minGemLive = clampFraction(sum.GeminiFiveHourMinFraction)
				}
				if minGemLive < cur.WeeklyFraction {
					cur.WeeklyFraction = minGemLive
					clamped = true
				}
				cur.FiveHourFraction = cur.WeeklyFraction
				cur.FiveHourReset = ""
			} else if len(sum.LiveObservations) > 0 {
				nowObs := time.Now().UTC()
				gWkLive, hasGWkLive, gFhLive, hasGFhLive := resolveHydratedLivePoolClamps(sum.LiveObservations, "gemini", cur.WeeklyReset, cur.FiveHourReset, nowObs)
				if hasGFhLive && gFhLive < cur.FiveHourFraction {
					cur.FiveHourFraction = gFhLive
					clamped = true
				}
				if hasGWkLive && gWkLive < cur.WeeklyFraction {
					cur.WeeklyFraction = gWkLive
					clamped = true
				}
			} else {
				if sum.HasGeminiFiveHourQuota && clampFraction(sum.GeminiFiveHourMinFraction) < cur.FiveHourFraction {
					cur.FiveHourFraction = clampFraction(sum.GeminiFiveHourMinFraction)
					clamped = true
				}
				if sum.HasGeminiWeeklyQuota && clampFraction(sum.GeminiWeeklyMinFraction) < cur.WeeklyFraction {
					cur.WeeklyFraction = clampFraction(sum.GeminiWeeklyMinFraction)
					clamped = true
				}
			}
			if len(sum.LiveObservations) > 0 {
				nowObs := time.Now().UTC()
				cWkLive, hasCWkLive, cFhLive, hasCFhLive := resolveHydratedLivePoolClamps(sum.LiveObservations, "claude", cur.ClaudeWeeklyReset, cur.ClaudeFiveHourReset, nowObs)
				if hasCFhLive && cFhLive < cur.ClaudeFiveHourFraction {
					cur.ClaudeFiveHourFraction = cFhLive
					clamped = true
				}
				if hasCWkLive && cWkLive < cur.ClaudeWeeklyFraction {
					cur.ClaudeWeeklyFraction = cWkLive
					clamped = true
				}
			} else {
				if sum.HasClaudeFiveHourQuota && clampFraction(sum.ClaudeFiveHourMinFraction) < cur.ClaudeFiveHourFraction {
					cur.ClaudeFiveHourFraction = clampFraction(sum.ClaudeFiveHourMinFraction)
					clamped = true
				}
				if sum.HasClaudeWeeklyQuota && clampFraction(sum.ClaudeWeeklyMinFraction) < cur.ClaudeWeeklyFraction {
					cur.ClaudeWeeklyFraction = clampFraction(sum.ClaudeWeeklyMinFraction)
					clamped = true
				}
			}
			if !cur.IsForbidden && !cur.TosBlocked {
				gemMin := math.Min(cur.WeeklyFraction, cur.FiveHourFraction)
				if IsFreeWeeklyOnlyGemini(cur.Tier, cur.WeeklyFraction, cur.FiveHourFraction, cur.FiveHourReset) {
					gemMin = cur.WeeklyFraction
				}
				claudeMin := 1.0
				if cur.HasClaudeQuota {
					claudeMin = math.Min(cur.ClaudeWeeklyFraction, cur.ClaudeFiveHourFraction)
				}
				hydratedMin := math.Min(gemMin, claudeMin)
				if sum.HasModelQuota && clampFraction(sum.MinModelFraction) < hydratedMin {
					cur.MinModelFraction = clampFraction(sum.MinModelFraction)
				} else {
					cur.MinModelFraction = hydratedMin
				}
				if clamped {
					cur.Status = classifyQuotaStatus(gemMin, claudeMin)
				}
			}
		}
		if sum.HasAICreditsInfo {
			cur.AICreditsAmount = sum.AICreditsAmount
			cur.AICreditsMinUse = sum.AICreditsMinUse
		}
	}
	if len(sum.SupportedModels) > 0 {
		cur.SupportedModels = append([]string(nil), sum.SupportedModels...)
	}
	cur.UnsupportedModels, cur.UnsupportedModelAt = PruneStaleOrContradictedUnsupportedModels(
		cur.Tier, cur.SupportedModels, cur.UnsupportedModels, cur.UnsupportedModelAt, time.Now().UTC(),
	)
	qs.byEmail[email] = cur
	qs.mu.Unlock()
}

func classifyQuotaStatus(gemMin, claudeMin float64) string {
	gemLow := gemMin <= 0.20
	claudeLow := claudeMin <= 0.20
	switch {
	case gemLow && claudeLow:
		return "Low Gemini & Claude"
	case gemLow:
		return "Low Gemini"
	case claudeLow:
		return "Low Claude"
	}
	minFrac := math.Min(gemMin, claudeMin)
	switch {
	case minFrac >= 0.999:
		return "Pristine"
	case minFrac > 0.50:
		return "Plentiful"
	default:
		return "Moderate"
	}
}

// HydrateFromDisk loads the newest *_quota_log.json file from logDir so startup has instant Weekly, 5h, Claude, and AI Credits data.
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
		ModelID          string  `json:"model_id"`
		WeeklyFraction   float64 `json:"weekly_fraction"`
		FiveHourFraction float64 `json:"five_hour_fraction"`
		WeeklyReset      string  `json:"weekly_reset"`
		FiveHourReset    string  `json:"five_hour_reset"`
		WeeklyAnchored   bool    `json:"weekly_anchored"`
		FiveHourAnchored bool    `json:"five_hour_anchored"`
	}
	var doc struct {
		Matrix map[string]struct {
			Email               string     `json:"email"`
			Tier                string     `json:"tier"`
			FromLiveSummaryOnly bool       `json:"from_live_summary_only"`
			Gemini              diskBucket `json:"gemini"`
			Claude              diskBucket `json:"claude"`
			AICreditsAmount     int        `json:"ai_credits_amount"`
			AICreditsMinUse     int        `json:"ai_credits_min_use"`
			ProjectID           string     `json:"project_id"`
			Status              string     `json:"status"`
			IsForbidden         bool       `json:"is_forbidden"`
			TosBlocked          bool       `json:"tos_blocked"`
			ErrorMessage        string     `json:"error_message"`
			ValidationURL       string     `json:"validation_url"`
			SupportedModels     []string             `json:"supported_models"`
			UnsupportedModels   []string             `json:"unsupported_models"`
			UnsupportedModelAt  map[string]time.Time `json:"unsupported_model_at"`
			LastUpdated         time.Time            `json:"last_updated"`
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
		tierNorm := strings.ToUpper(strings.TrimSpace(item.Tier))
		// Only default to 1.0 when reading older PRO/ULTRA quota logs that had no Claude bucket entry at all;
		// preserve genuine 0.0 exhausted Claude buckets and keep FREE accounts at 0.0 Claude!
		hasClaude := item.Claude.ModelID != "" || item.Claude.WeeklyReset != "" || item.Claude.FiveHourReset != "" ||
			item.Claude.WeeklyFraction > 0 || item.Claude.FiveHourFraction > 0
		if !hasClaude {
			if tierNorm == "FREE" || tierNorm == "PLUS" || tierNorm == "PRO_TRIAL" {
				cwk = 0.0
				cfh = 0.0
			} else {
				cwk = 1.0
				cfh = 1.0
			}
		}
		nowUTC := time.Now().UTC()
		refGem := item.LastUpdated
		if refGem.IsZero() || nowUTC.After(refGem) {
			refGem = nowUTC
		}
		clearExpired := func(rst string, frac *float64) string {
			if t, ok := ParseResetTimestamp(rst); ok && !t.After(nowUTC) {
				if frac != nil && !item.LastUpdated.IsZero() && t.After(item.LastUpdated) {
					*frac = 1.0
				}
				return ""
			}
			return rst
		}
		gemWkRst := clearExpired(item.Gemini.WeeklyReset, &wk)
		gem5hRst := clearExpired(item.Gemini.FiveHourReset, &fh)
		if IsFreeWeeklyOnlyGemini(tierNorm, wk, fh, gem5hRst) {
			fh = wk
			gem5hRst = ""
		}
		var clWkRst, cl5hRst string
		if hasClaude {
			clWkRst = clearExpired(item.Claude.WeeklyReset, &cwk)
			cl5hRst = clearExpired(item.Claude.FiveHourReset, &cfh)
		} else {
			clWkRst = clearExpired(item.Claude.WeeklyReset, nil)
			cl5hRst = clearExpired(item.Claude.FiveHourReset, nil)
		}
		gemWkUsed := (gemWkRst != "" && item.Gemini.WeeklyAnchored) || (wk < 1.0 && wk > 0)
		gem5hUsed := (gem5hRst != "" && item.Gemini.FiveHourAnchored) || (fh < 1.0 && fh > 0)
		clWkUsed := (clWkRst != "" && item.Claude.WeeklyAnchored) || (cwk < 1.0 && cwk > 0)
		cl5hUsed := (cl5hRst != "" && item.Claude.FiveHourAnchored) || (cfh < 1.0 && cfh > 0)
		healedUnsup, healedUnsupAt := PruneStaleOrContradictedUnsupportedModels(
			item.Tier, item.SupportedModels, item.UnsupportedModels, item.UnsupportedModelAt, nowUTC,
		)
		qs.byEmail[email] = AccountQuota{
			Email:                  email,
			Tier:                   strings.ToUpper(strings.TrimSpace(item.Tier)),
			FromLiveSummaryOnly:    item.FromLiveSummaryOnly,
			WeeklyFraction:         wk,
			FiveHourFraction:       fh,
			ClaudeWeeklyFraction:   cwk,
			ClaudeFiveHourFraction: cfh,
			HasClaudeQuota:         hasClaude,
			MinModelFraction:       math.Min(math.Min(wk, fh), math.Min(cwk, cfh)),
			AICreditsAmount:        item.AICreditsAmount,
			AICreditsMinUse:        item.AICreditsMinUse,
			Status:                 item.Status,
			ProjectID:              item.ProjectID,
			WeeklyReset:            NormalizeActiveResetTime(gemWkRst, wk, "weekly", refGem, gemWkUsed),
			FiveHourReset:          NormalizeActiveResetTime(gem5hRst, fh, "5h", refGem, gem5hUsed),
			ClaudeWeeklyReset:      NormalizeActiveResetTime(clWkRst, cwk, "weekly", refGem, clWkUsed),
			ClaudeFiveHourReset:    NormalizeActiveResetTime(cl5hRst, cfh, "5h", refGem, cl5hUsed),
			IsForbidden:            item.IsForbidden,
			TosBlocked:             item.TosBlocked,
			ErrorMessage:           item.ErrorMessage,
			ValidationURL:          sanitizeGoogleValidationURL(item.ValidationURL),
			SupportedModels:        append([]string(nil), item.SupportedModels...),
			UnsupportedModels:      healedUnsup,
			UnsupportedModelAt:     healedUnsupAt,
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

// SaveToDisk writes the current quota matrix (including Gemini, Claude·GPT, and Google One AI credits) to logs/quota_log/YYYY-MM-DD_quota_log.json.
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
		FiveHourAnchored  bool    `json:"five_hour_anchored,omitempty"`
		WeeklyAnchored    bool    `json:"weekly_anchored,omitempty"`
	}
	type logEntry struct {
		Email               string    `json:"email"`
		Tier                string    `json:"tier,omitempty"`
		FromLiveSummaryOnly bool      `json:"from_live_summary_only,omitempty"`
		Gemini              logBucket `json:"gemini"`
		Claude              logBucket `json:"claude"`
		AICreditsAmount     int       `json:"ai_credits_amount"`
		AICreditsMinUse     int       `json:"ai_credits_min_use,omitempty"`
		ProjectID           string    `json:"project_id,omitempty"`
		Status              string    `json:"status"`
		IsForbidden         bool      `json:"is_forbidden,omitempty"`
		TosBlocked          bool      `json:"tos_blocked,omitempty"`
		ErrorMessage        string    `json:"error_message,omitempty"`
		ValidationURL       string    `json:"validation_url,omitempty"`
		SupportedModels     []string             `json:"supported_models,omitempty"`
		UnsupportedModels   []string             `json:"unsupported_models,omitempty"`
		UnsupportedModelAt  map[string]time.Time `json:"unsupported_model_at,omitempty"`
		LastUpdated         time.Time            `json:"last_updated"`
	}
	matrix := make(map[string]logEntry, len(snap))
	for email, q := range snap {
		matrix[email] = logEntry{
			Email:               email,
			Tier:                q.Tier,
			FromLiveSummaryOnly: q.FromLiveSummaryOnly,
			Gemini: logBucket{
				ModelID:           "gemini-weekly",
				RemainingFraction: q.WeeklyFraction,
				FiveHourFraction:  q.FiveHourFraction,
				WeeklyFraction:    q.WeeklyFraction,
				FiveHourReset:     q.FiveHourReset,
				WeeklyReset:       q.WeeklyReset,
				FiveHourAnchored:  strings.TrimSpace(q.FiveHourReset) != "",
				WeeklyAnchored:    strings.TrimSpace(q.WeeklyReset) != "",
			},
			Claude: logBucket{
				ModelID: func() string {
					if !q.HasClaudeQuota && (strings.EqualFold(q.Tier, "FREE") || strings.EqualFold(q.Tier, "PLUS") || strings.EqualFold(q.Tier, "PRO_TRIAL")) {
						return ""
					}
					return "3p-weekly"
				}(),
				RemainingFraction: q.ClaudeWeeklyFraction,
				FiveHourFraction:  q.ClaudeFiveHourFraction,
				WeeklyFraction:    q.ClaudeWeeklyFraction,
				FiveHourReset:     q.ClaudeFiveHourReset,
				WeeklyReset:       q.ClaudeWeeklyReset,
				FiveHourAnchored:  strings.TrimSpace(q.ClaudeFiveHourReset) != "",
				WeeklyAnchored:    strings.TrimSpace(q.ClaudeWeeklyReset) != "",
			},
			AICreditsAmount:   q.AICreditsAmount,
			AICreditsMinUse:   q.AICreditsMinUse,
			ProjectID:         q.ProjectID,
			Status:            q.Status,
			IsForbidden:       q.IsForbidden,
			TosBlocked:        q.TosBlocked,
			ErrorMessage:      q.ErrorMessage,
			ValidationURL:     q.ValidationURL,
			SupportedModels:    q.SupportedModels,
			UnsupportedModels:  q.UnsupportedModels,
			UnsupportedModelAt: cloneUnsupportedModelAt(q.UnsupportedModelAt),
			LastUpdated:        q.LastUpdated,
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

func parseCreditInt(v any) (int, bool) {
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

// FetchAccountQuota queries Cloud Code loadCodeAssist + retrieveUserQuotaSummary for a single account
// and immediately persists the updated quota matrix to disk.
func (qs *QuotaStore) FetchAccountQuota(ctx context.Context, cred vault.StoredCredential, refresher TokenRefresher) (AccountQuota, error) {
	out, err := qs.FetchAccountQuotaNoSave(ctx, cred, refresher)
	if err != nil {
		if out.IsForbidden {
			_ = qs.SaveToDisk()
		}
		return out, err
	}
	_ = qs.SaveToDisk()
	return out, nil
}

// FetchAccountQuotaNoSave queries Cloud Code loadCodeAssist + retrieveUserQuotaSummary (concurrently whenever
// projectID is already known) and updates the in-memory QuotaStore without flushing to disk on every account.
func (qs *QuotaStore) FetchAccountQuotaNoSave(ctx context.Context, cred vault.StoredCredential, refresher TokenRefresher) (AccountQuota, error) {
	email := strings.ToLower(strings.TrimSpace(cred.Email))
	accessToken := strings.TrimSpace(cred.AccessToken)
	didRefresh := false
	var refreshMu sync.Mutex
	tryRefresh := func() (string, error) {
		refreshMu.Lock()
		defer refreshMu.Unlock()
		if didRefresh && accessToken != "" {
			return accessToken, nil
		}
		if refresher == nil || strings.TrimSpace(cred.RefreshToken) == "" {
			return "", fmt.Errorf("missing refresh_token for %s", email)
		}
		refreshed, err := refresher(ctx, cred.RefreshToken)
		if err != nil {
			return "", err
		}
		didRefresh = true
		accessToken = strings.TrimSpace(refreshed.AccessToken)
		return accessToken, nil
	}

	if (accessToken == "" || cred.Expiry.IsZero() || time.Until(cred.Expiry) < 12*time.Minute) && refresher != nil && cred.RefreshToken != "" {
		if _, err := tryRefresh(); err != nil {
			return AccountQuota{}, err
		}
	}
	if accessToken == "" {
		return AccountQuota{}, fmt.Errorf("missing access_token for %s", email)
	}

	projectID := strings.TrimSpace(cred.ProjectID)
	liveTier := ""
	aiCreditsAmt := 0
	aiCreditsMinUse := 0

	// 1. Resolve Cloud Code project, paid subscription tier, and real GOOGLE_ONE_AI credits via loadCodeAssist
	type rawCreditEntry struct {
		CreditType                  string `json:"creditType"`
		CreditAmount                any    `json:"creditAmount"`
		MinimumCreditAmountForUsage any    `json:"minimumCreditAmountForUsage"`
	}
	type rawTier struct {
		ID                      string           `json:"id"`
		Name                    string           `json:"name"`
		UpgradeSubscriptionText string           `json:"upgradeSubscriptionText"`
		AvailableCredits        []rawCreditEntry `json:"availableCredits"`
	}
	var caResp struct {
		CloudProject    any       `json:"cloudaicompanionProject"`
		CurrentTier     *rawTier  `json:"currentTier"`
		PaidTier        *rawTier  `json:"paidTier"`
		IneligibleTiers []struct {
			ReasonCode    string   `json:"reasonCode"`
			TierID        string   `json:"tierId"`
			TierName      string   `json:"tierName"`
			Tier          *rawTier `json:"tier"`
			ValidationURL string   `json:"validationUrl"`
		} `json:"ineligibleTiers"`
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

	buildOnboardProbeReq := func(proj string) map[string]any {
		p := strings.TrimSpace(proj)
		if p == "" {
			p = "aicode-consumers"
		}
		return map[string]any{
			"cloudaicompanionProject": p,
			"metadata": map[string]any{
				"ideType":    "ANTIGRAVITY",
				"platform":   "WINDOWS_AMD64",
				"pluginType": "GEMINI",
			},
		}
	}

	var (
		caStatus   int
		caBody     []byte
		caErr      error
		statusCode int
		body       []byte
		err        error
		obStatus   int
		obBody     []byte
		obErr      error
	)

	initialProject := projectID
	if initialProject != "" {
		// Fast path: fire loadCodeAssist, retrieveUserQuotaSummary, and zero-token onboardUser ToS probe concurrently over warm HTTP/2!
		tokSnap := accessToken
		obReq := buildOnboardProbeReq(initialProject)
		var wg sync.WaitGroup
		wg.Add(3)
		go func() {
			defer wg.Done()
			caStatus, caBody, caErr = qs.postCloudCode(ctx, "/v1internal:loadCodeAssist", tokSnap, caReq)
		}()
		go func() {
			defer wg.Done()
			statusCode, body, err = qs.postCloudCode(ctx, "/v1internal:retrieveUserQuotaSummary", tokSnap, map[string]any{"project": initialProject})
		}()
		go func() {
			defer wg.Done()
			obStatus, obBody, obErr = qs.postCloudCode(ctx, "/v1internal:onboardUser", tokSnap, obReq)
		}()
		wg.Wait()

		if (caErr == nil && caStatus == http.StatusUnauthorized) ||
			(err == nil && statusCode == http.StatusUnauthorized) ||
			(obErr == nil && obStatus == http.StatusUnauthorized) {
			newTok, rErr := tryRefresh()
			if rErr != nil {
				return AccountQuota{}, rErr
			}
			var wgRetry sync.WaitGroup
			if caErr == nil && caStatus == http.StatusUnauthorized {
				wgRetry.Add(1)
				go func() {
					defer wgRetry.Done()
					caStatus, caBody, caErr = qs.postCloudCode(ctx, "/v1internal:loadCodeAssist", newTok, caReq)
				}()
			}
			if err == nil && statusCode == http.StatusUnauthorized {
				wgRetry.Add(1)
				go func() {
					defer wgRetry.Done()
					statusCode, body, err = qs.postCloudCode(ctx, "/v1internal:retrieveUserQuotaSummary", newTok, map[string]any{"project": initialProject})
				}()
			}
			if obErr == nil && obStatus == http.StatusUnauthorized {
				wgRetry.Add(1)
				go func() {
					defer wgRetry.Done()
					obStatus, obBody, obErr = qs.postCloudCode(ctx, "/v1internal:onboardUser", newTok, obReq)
				}()
			}
			wgRetry.Wait()
		}
	} else {
		caStatus, caBody, caErr = qs.postCloudCode(ctx, "/v1internal:loadCodeAssist", accessToken, caReq)
		if caErr == nil && caStatus == http.StatusUnauthorized && !didRefresh {
			newTok, rErr := tryRefresh()
			if rErr != nil {
				return AccountQuota{}, rErr
			}
			caStatus, caBody, caErr = qs.postCloudCode(ctx, "/v1internal:loadCodeAssist", newTok, caReq)
		}
	}

	applyLoadCodeAssistBody := func(rawCA []byte) bool {
		var parsedCA struct {
			CloudProject    any      `json:"cloudaicompanionProject"`
			CurrentTier     *rawTier `json:"currentTier"`
			PaidTier        *rawTier `json:"paidTier"`
			IneligibleTiers []struct {
				ReasonCode    string   `json:"reasonCode"`
				TierID        string   `json:"tierId"`
				TierName      string   `json:"tierName"`
				Tier          *rawTier `json:"tier"`
				ValidationURL string   `json:"validationUrl"`
			} `json:"ineligibleTiers"`
		}
		if json.Unmarshal(rawCA, &parsedCA) != nil {
			return false
		}
		caResp = parsedCA
		switch v := parsedCA.CloudProject.(type) {
		case string:
			if strings.TrimSpace(v) != "" {
				projectID = strings.TrimSpace(v)
			}
		case map[string]any:
			if id, ok := v["id"].(string); ok && strings.TrimSpace(id) != "" {
				projectID = strings.TrimSpace(id)
			}
		}
		resolvedTier := ""
		if parsedCA.PaidTier != nil && (parsedCA.PaidTier.Name != "" || parsedCA.PaidTier.ID != "") {
			resolvedTier = normalizeTierName(parsedCA.PaidTier.Name, parsedCA.PaidTier.ID)
			if resolvedTier == "PRO" && strings.Contains(strings.ToUpper(parsedCA.PaidTier.UpgradeSubscriptionText), "TRIAL") {
				resolvedTier = "PRO_TRIAL"
			}
		} else {
			// When VALIDATION_REQUIRED blocks paidTier, check ONLY VALIDATION_REQUIRED entries in ineligibleTiers
			// for an explicit pending paid tier (ULTRA / PRO / PRO_TRIAL) before falling back to currentTier / FREE.
			// Never promote non-VALIDATION_REQUIRED ineligible entries (e.g. INELIGIBLE_ACCOUNT for g1-pro-tier)!
			for _, inel := range parsedCA.IneligibleTiers {
				if !strings.EqualFold(strings.TrimSpace(inel.ReasonCode), "VALIDATION_REQUIRED") {
					continue
				}
				tName, tID := inel.TierName, inel.TierID
				upgText := ""
				if inel.Tier != nil {
					if tName == "" {
						tName = inel.Tier.Name
					}
					if tID == "" {
						tID = inel.Tier.ID
					}
					upgText = inel.Tier.UpgradeSubscriptionText
				}
				if candTier := classifyExplicitPaidIneligibleTier(tName, tID, upgText); candTier != "" {
					resolvedTier = candTier
					break
				}
			}
			if resolvedTier == "" {
				if parsedCA.CurrentTier != nil && (parsedCA.CurrentTier.Name != "" || parsedCA.CurrentTier.ID != "") {
					resolvedTier = normalizeTierName(parsedCA.CurrentTier.Name, parsedCA.CurrentTier.ID)
				} else {
					resolvedTier = "FREE"
				}
			}
		}
		liveTier = resolvedTier
		for _, t := range []*rawTier{parsedCA.PaidTier, parsedCA.CurrentTier} {
			if t == nil || len(t.AvailableCredits) == 0 {
				continue
			}
			matched := false
			for _, cr := range t.AvailableCredits {
				ct := strings.ToUpper(strings.TrimSpace(cr.CreditType))
				if ct != "" && ct != "GOOGLE_ONE_AI" && matched {
					continue
				}
				matched = true
				if amt, ok := parseCreditInt(cr.CreditAmount); ok {
					aiCreditsAmt = amt
				} else {
					aiCreditsAmt = 0
				}
				if minUse, ok := parseCreditInt(cr.MinimumCreditAmountForUsage); ok {
					aiCreditsMinUse = minUse
				} else if aiCreditsMinUse == 0 {
					aiCreditsMinUse = 50
				}
				if ct == "GOOGLE_ONE_AI" {
					break
				}
			}
			if matched {
				break
			}
		}
		return true
	}

	if caErr == nil && caStatus == http.StatusOK {
		_ = applyLoadCodeAssistBody(caBody)
	}
	if projectID == "" {
		projectID = "aicode-consumers"
	}
	tier := liveTier
	tierVerified := liveTier != ""
	if tier == "" {
		tier = strings.ToUpper(strings.TrimSpace(cred.Tier))
	}
	if tier == "" {
		tier = "PRO"
	}

	// 2. Fetch canonical quota groups & buckets via retrieveUserQuotaSummary (and zero-token onboardUser ToS probe) if not already fetched on initialProject
	if initialProject == "" || !strings.EqualFold(initialProject, projectID) {
		qReq := map[string]any{"project": projectID}
		obReq := buildOnboardProbeReq(projectID)
		refreshMu.Lock()
		tokNow := accessToken
		alreadyRefreshed := didRefresh
		refreshMu.Unlock()
		var wg2 sync.WaitGroup
		wg2.Add(2)
		go func() {
			defer wg2.Done()
			statusCode, body, err = qs.postCloudCode(ctx, "/v1internal:retrieveUserQuotaSummary", tokNow, qReq)
		}()
		go func() {
			defer wg2.Done()
			obStatus, obBody, obErr = qs.postCloudCode(ctx, "/v1internal:onboardUser", tokNow, obReq)
		}()
		wg2.Wait()
		if ((err == nil && statusCode == http.StatusUnauthorized) || (obErr == nil && obStatus == http.StatusUnauthorized)) && !alreadyRefreshed {
			newTok, rErr := tryRefresh()
			if rErr != nil {
				return AccountQuota{}, rErr
			}
			var wg2Retry sync.WaitGroup
			if err == nil && statusCode == http.StatusUnauthorized {
				wg2Retry.Add(1)
				go func() {
					defer wg2Retry.Done()
					statusCode, body, err = qs.postCloudCode(ctx, "/v1internal:retrieveUserQuotaSummary", newTok, qReq)
				}()
			}
			if obErr == nil && obStatus == http.StatusUnauthorized {
				wg2Retry.Add(1)
				go func() {
					defer wg2Retry.Done()
					obStatus, obBody, obErr = qs.postCloudCode(ctx, "/v1internal:onboardUser", newTok, obReq)
				}()
			}
			wg2Retry.Wait()
		}
	}
	if err != nil {
		return AccountQuota{}, err
	}

	var caFallbackURL string
	for _, inel := range caResp.IneligibleTiers {
		if strings.TrimSpace(inel.ValidationURL) != "" {
			caFallbackURL = inel.ValidationURL
			break
		}
	}
	forbiddenTriggered := false
	stLabel := "Forbidden"
	isTos := false
	valURL := ""
	errMsg := ""
	if statusCode == http.StatusForbidden {
		forbiddenTriggered = true
		stLabel, isTos, valURL, errMsg = classifyCloudCodeForbiddenError(body, caFallbackURL)
	}
	if !isTos && caErr == nil && caStatus == http.StatusForbidden {
		caLabel, caTos, caURL, caMsg := classifyCloudCodeForbiddenError(caBody, caFallbackURL)
		if caTos || caLabel == "VerifyRequired" || statusCode == http.StatusForbidden {
			forbiddenTriggered = true
			stLabel, isTos, valURL, errMsg = caLabel, caTos, firstNonEmpty(caURL, valURL), firstNonEmpty(caMsg, errMsg)
		}
	}
	if !isTos && obErr == nil && obStatus == http.StatusForbidden {
		obLabel, obTos, obURL, obMsg := classifyCloudCodeForbiddenError(obBody, caFallbackURL)
		if obTos || (obLabel == "VerifyRequired" && !forbiddenTriggered) {
			forbiddenTriggered = true
			stLabel, isTos, valURL, errMsg = obLabel, obTos, firstNonEmpty(obURL, valURL), firstNonEmpty(obMsg, errMsg)
		}
	}
	if forbiddenTriggered {
		if tier == "PRO" {
			refreshMu.Lock()
			tokModels := accessToken
			refreshMu.Unlock()
			if refined := qs.classifyProVsTrialFromModels(ctx, tokModels, projectID); refined != "" {
				tier = refined
				tierVerified = true
			} else if strings.EqualFold(strings.TrimSpace(cred.Tier), "PRO_TRIAL") {
				// Preserve known PRO_TRIAL disambiguation if fetchAvailableModels also returned 403/error on a generic g1-pro-tier response
				tier = "PRO_TRIAL"
			}
		}
		q := AccountQuota{
			Email:           email,
			Tier:            tier,
			TierVerified:    tierVerified,
			AICreditsAmount: aiCreditsAmt,
			AICreditsMinUse: aiCreditsMinUse,
			ProjectID:       projectID,
			IsForbidden:     true,
			TosBlocked:      isTos,
			Status:          stLabel,
			ErrorMessage:    errMsg,
			ValidationURL:   valURL,
			LastUpdated:     time.Now().UTC(),
		}
		qs.Set(q)
		return q, fmt.Errorf("%w for %s", ErrQuotaForbidden, email)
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
		Disabled               bool     `json:"disabled"`
		TokenType              string   `json:"tokenType"`
		TokenTypeSnake         string   `json:"token_type"`
		RemainingFraction      *float64 `json:"remainingFraction"`
		RemainingFractionSnake *float64 `json:"remaining_fraction"`
		ResetTime              string   `json:"resetTime"`
		ResetTimeSnake         string   `json:"reset_time"`
	}
	parseBuckets := func(rawBody []byte, nowUTC time.Time) (
		wk, fh, cwk, cfh float64,
		wkReset, fhReset, cwkReset, cfhReset string,
		hasWk, hasFh, hasCwk, hasCfh bool,
		gemGroupDesc string,
		pErr error,
	) {
		var qResp struct {
			Groups []struct {
				DisplayName string      `json:"displayName"`
				Description string      `json:"description"`
				Buckets     []rawBucket `json:"buckets"`
			} `json:"groups"`
			Buckets      []rawBucket `json:"buckets"`
			QuotaBuckets []rawBucket `json:"quota_buckets"`
			QuotaCamel   []rawBucket `json:"quotaBuckets"`
		}
		if uErr := json.Unmarshal(rawBody, &qResp); uErr != nil {
			return 0, 0, 0, 0, "", "", "", "", false, false, false, false, "", fmt.Errorf("parse retrieveUserQuotaSummary: %w", uErr)
		}

		var allBuckets []rawBucket
		for _, g := range qResp.Groups {
			if strings.Contains(strings.ToLower(g.DisplayName), "gemini") && strings.TrimSpace(g.Description) != "" {
				gemGroupDesc = g.Description
			}
			allBuckets = append(allBuckets, g.Buckets...)
		}
		allBuckets = append(append(append(allBuckets, qResp.Buckets...), qResp.QuotaBuckets...), qResp.QuotaCamel...)

		wk, fh, cwk, cfh = 1.0, 1.0, 1.0, 1.0
		for _, b := range allBuckets {
			id := strings.ToLower(firstNonEmpty(b.BucketID, b.BucketIDSnake, b.ModelID, b.ModelIDSnake, b.BucketName, b.BucketNameSnake))
			if id == "" {
				continue
			}
			rst := firstNonEmpty(b.ResetTime, b.ResetTimeSnake)
			hasUsedSignal := b.IsExhausted || b.Disabled || strings.TrimSpace(b.Description) != ""

			var frac float64
			switch {
			case b.Disabled || b.IsExhausted:
				frac = 0.0
			case b.RemainingFraction != nil:
				frac = clampFraction(*b.RemainingFraction)
			case b.RemainingFractionSnake != nil:
				frac = clampFraction(*b.RemainingFractionSnake)
			case strings.Contains(strings.ToLower(b.Description), "exhausted") || rst != "":
				// Proto3 JSON omits remainingFraction when its float64 value is 0.0!
				frac = 0.0
			default:
				continue
			}

			switch {
			case id == "gemini-weekly" || (strings.Contains(id, "weekly") && !strings.Contains(id, "3p") && !strings.Contains(id, "claude")):
				wk = frac
				wkReset = NormalizeActiveResetTime(rst, frac, "weekly", nowUTC, hasUsedSignal)
				hasWk = true
			case id == "gemini-5h" || (strings.Contains(id, "5h") && !strings.Contains(id, "3p") && !strings.Contains(id, "claude")):
				fh = frac
				fhReset = NormalizeActiveResetTime(rst, frac, "5h", nowUTC, hasUsedSignal)
				hasFh = true
			case id == "3p-weekly" || (strings.Contains(id, "weekly") && (strings.Contains(id, "3p") || strings.Contains(id, "claude"))):
				cwk = frac
				cwkReset = NormalizeActiveResetTime(rst, frac, "weekly", nowUTC, hasUsedSignal)
				hasCwk = true
			case id == "3p-5h" || (strings.Contains(id, "5h") && (strings.Contains(id, "3p") || strings.Contains(id, "claude"))):
				cfh = frac
				cfhReset = NormalizeActiveResetTime(rst, frac, "5h", nowUTC, hasUsedSignal)
				hasCfh = true
			}
		}
		return wk, fh, cwk, cfh, wkReset, fhReset, cwkReset, cfhReset, hasWk, hasFh, hasCwk, hasCfh, gemGroupDesc, nil
	}

	fetchedNow := time.Now().UTC()
	wk, fh, cwk, cfh, wkReset, fhReset, cwkReset, cfhReset, hasWk, hasFh, hasCwk, hasCfh, gemDesc, pErr := parseBuckets(body, fetchedNow)
	if pErr != nil {
		return AccountQuota{}, pErr
	}

	// Under concurrent burst load, Google's retrieveUserQuotaSummary occasionally returns HTTP 200 with ONLY
	// the "Claude and GPT models" group, omitting "Gemini Models" (!hasWk && !hasFh). Retry up to 2 times so
	// partially-degraded responses never masquerade as 100% Gemini quota!
	for attempt := 0; attempt < 3 && !hasWk && !hasFh; attempt++ {
		backoff := time.Duration(150*(attempt+1)) * time.Millisecond
		select {
		case <-ctx.Done():
			return AccountQuota{}, ctx.Err()
		case <-time.After(backoff):
		}
		refreshMu.Lock()
		tokRetry := accessToken
		refreshMu.Unlock()
		rCAStatus, rCABody, rCAErr := qs.postCloudCode(ctx, "/v1internal:loadCodeAssist", tokRetry, caReq)
		if rCAErr == nil && rCAStatus == http.StatusOK && (liveTier == "" || strings.EqualFold(liveTier, "FREE")) {
			if applyLoadCodeAssistBody(rCABody) && liveTier != "" {
				tier = liveTier
				tierVerified = true
			}
		}
		rCode, rBody, rErr := qs.postCloudCode(ctx, "/v1internal:retrieveUserQuotaSummary", tokRetry, map[string]any{"project": projectID})
		if rErr == nil && rCode == http.StatusOK {
			fetchedNow = time.Now().UTC()
			if rWk, rFh, rCwk, rCfh, rWkRst, rFhRst, rCwkRst, rCfhRst, rHasWk, rHasFh, rHasCwk, rHasCfh, rDesc, err2 := parseBuckets(rBody, fetchedNow); err2 == nil && (rHasWk || rHasFh) {
				wk, fh, wkReset, fhReset, hasWk, hasFh = rWk, rFh, rWkRst, rFhRst, rHasWk, rHasFh
				if rDesc != "" {
					gemDesc = rDesc
				}
				if rHasCwk || rHasCfh {
					cwk, cfh, cwkReset, cfhReset, hasCwk, hasCfh = rCwk, rCfh, rCwkRst, rCfhRst, rHasCwk, rHasCfh
				}
				break
			}
		}
	}

	hasClaude := hasCwk || hasCfh
	lowGemDesc := strings.ToLower(gemDesc)
	hasPaidGeminiModels := strings.Contains(lowGemDesc, "carbon") || strings.Contains(lowGemDesc, "neon")

	// Cross-check both degraded loadCodeAssist shapes (Shape A paidTier=free-tier and Shape B paidTier=null, currentTier=free-tier)
	// against live paid quota buckets from retrieveUserQuotaSummary: genuine FREE accounts only receive gemini-weekly (never gemini-5h,
	// never Claude·GPT, never Carbon/Neon). Reject transient false FREE downgrades (and self-heal previously mislabeled accounts
	// whenever Claude·GPT or Carbon/Neon buckets are returned) so ULTRA/PRO accounts are never falsely downgraded or evacuated!
	knownPaidTier := ClassifyLivePaidTier("", cred.Tier)
	if knownPaidTier == "" {
		if prev, ok := qs.Get(email); ok {
			knownPaidTier = ClassifyLivePaidTier("", prev.Tier)
		}
	}
	explicitlyStoredFree := knownPaidTier == "" && strings.EqualFold(strings.TrimSpace(cred.Tier), "FREE")
	shouldCrossCheckPaid := hasPaidGeminiModels || (!explicitlyStoredFree && (hasClaude || (hasFh && knownPaidTier != "")))
	if strings.EqualFold(tier, "FREE") && shouldCrossCheckPaid {
		refreshMu.Lock()
		tokProbe := accessToken
		refreshMu.Unlock()
		if ctx.Err() == nil {
			rCAStatus, rCABody, rCAErr := qs.postCloudCode(ctx, "/v1internal:loadCodeAssist", tokProbe, caReq)
			if rCAErr == nil && rCAStatus == http.StatusOK && applyLoadCodeAssistBody(rCABody) && liveTier != "" && !strings.EqualFold(liveTier, "FREE") {
				tier = liveTier
				tierVerified = true
			}
		}
		if strings.EqualFold(tier, "FREE") && (knownPaidTier != "" || hasPaidGeminiModels || (!explicitlyStoredFree && hasClaude)) {
			fallbackPaid := knownPaidTier
			if fallbackPaid == "" {
				fallbackPaid = "PRO"
			}
			tier = fallbackPaid
			tierVerified = false
		}
	}

	// Deterministic Jio / Trial Pro detection: even if loadCodeAssist returned generic "Google AI Pro",
	// a Pro account that has 5h+weekly Gemini buckets restricted ONLY to Hydrogen (no Carbon, no Neon, no Claude group) is PRO_TRIAL!
	if tier == "PRO" && hasWk && hasFh && !hasClaude && gemDesc != "" {
		if strings.Contains(lowGemDesc, "hydrogen") && !hasPaidGeminiModels {
			tier = "PRO_TRIAL"
			tierVerified = true
		}
	}

	prevSnap, hasPrevSnap := qs.Get(email)
	hasPrevHydrated := hasPrevSnap && !prevSnap.FromLiveSummaryOnly &&
		(prevSnap.ProjectID != "" || prevSnap.WeeklyReset != "" || prevSnap.FiveHourReset != "" || prevSnap.ClaudeWeeklyReset != "" || prevSnap.ClaudeFiveHourReset != "")

	if !hasWk && !hasFh {
		// Fail-safe: preserve previously known real Gemini quota instead of overwriting with fake 100%
		if hasPrevSnap && (prevSnap.WeeklyReset != "" || prevSnap.FiveHourReset != "" || prevSnap.WeeklyFraction < 0.9999 || prevSnap.FiveHourFraction < 0.9999) {
			wk = prevSnap.WeeklyFraction
			fh = prevSnap.FiveHourFraction
			wkReset = prevSnap.WeeklyReset
			fhReset = prevSnap.FiveHourReset
			hasWk = true
			hasFh = true
		}
	} else if !hasWk && hasFh {
		if hasPrevHydrated && (prevSnap.WeeklyReset != "" || prevSnap.WeeklyFraction < 0.9999) {
			wk = prevSnap.WeeklyFraction
			wkReset = prevSnap.WeeklyReset
		} else {
			wk = fh
		}
	} else if !hasFh && hasWk {
		if !strings.EqualFold(tier, "FREE") && !strings.EqualFold(tier, "PLUS") && hasPrevHydrated &&
			(prevSnap.FiveHourReset != "" || prevSnap.FiveHourFraction < 0.9999) {
			if tPrev, ok := ParseResetTimestamp(prevSnap.FiveHourReset); ok && !tPrev.After(fetchedNow) {
				fh = 1.0
				fhReset = ""
			} else {
				fh = prevSnap.FiveHourFraction
				fhReset = prevSnap.FiveHourReset
			}
		} else {
			fh = wk
		}
	}
	// Genuine FREE accounts NEVER own a separate 5h Gemini bucket — even if an aberrant response populates fhReset/hasFh,
	// lock FREE strictly to weekly-only so it never renders or triggers on a phantom 5h bar.
	if strings.EqualFold(tier, "FREE") && hasWk {
		fh = wk
		fhReset = ""
		hasFh = false
	}
	if !hasClaude && (strings.EqualFold(tier, "FREE") || strings.EqualFold(tier, "PLUS") || strings.EqualFold(tier, "PRO_TRIAL")) {
		cwk = 0.0
		cfh = 0.0
	} else if !hasCwk && hasCfh {
		if hasPrevHydrated && prevSnap.HasClaudeQuota && (prevSnap.ClaudeWeeklyReset != "" || prevSnap.ClaudeWeeklyFraction < 0.9999) {
			cwk = prevSnap.ClaudeWeeklyFraction
			cwkReset = prevSnap.ClaudeWeeklyReset
		} else {
			cwk = cfh
		}
	} else if !hasCfh && hasCwk {
		if hasPrevHydrated && prevSnap.HasClaudeQuota && (prevSnap.ClaudeFiveHourReset != "" || prevSnap.ClaudeFiveHourFraction < 0.9999) {
			if tPrev, ok := ParseResetTimestamp(prevSnap.ClaudeFiveHourReset); ok && !tPrev.After(fetchedNow) {
				cfh = 1.0
				cfhReset = ""
			} else {
				cfh = prevSnap.ClaudeFiveHourFraction
				cfhReset = prevSnap.ClaudeFiveHourReset
			}
		} else {
			cfh = cwk
		}
	}

	minGem := math.Min(wk, fh)
	minClaude := math.Min(cwk, cfh)
	overallMin := minGem
	if hasClaude {
		overallMin = math.Min(minGem, minClaude)
	}
	statusClaude := minClaude
	if !hasClaude && (strings.EqualFold(tier, "FREE") || strings.EqualFold(tier, "PLUS") || strings.EqualFold(tier, "PRO_TRIAL")) {
		statusClaude = 1.0 // Avoid false "Low Claude" status label on FREE / PLUS / PRO_TRIAL accounts without a Claude pool
	}
	out := AccountQuota{
		Email:                  email,
		Tier:                   tier,
		TierVerified:           tierVerified,
		WeeklyFraction:         wk,
		FiveHourFraction:       fh,
		ClaudeWeeklyFraction:   cwk,
		ClaudeFiveHourFraction: cfh,
		HasClaudeQuota:         hasClaude,
		MinModelFraction:       overallMin,
		AICreditsAmount:        aiCreditsAmt,
		AICreditsMinUse:        aiCreditsMinUse,
		Status:                 classifyQuotaStatus(minGem, statusClaude),
		ProjectID:              projectID,
		WeeklyReset:            wkReset,
		FiveHourReset:          fhReset,
		ClaudeWeeklyReset:      cwkReset,
		ClaudeFiveHourReset:    cfhReset,
		LastUpdated:            fetchedNow,
	}
	qs.Set(out)
	return out, nil
}

// ParseResetTimestamp parses Google RFC3339 / RFC3339Nano quota reset timestamps into UTC.
func ParseResetTimestamp(rst string) (time.Time, bool) {
	s := strings.TrimSpace(rst)
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t.UTC(), true
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC(), true
	}
	return time.Time{}, false
}

// NormalizeActiveResetTime preserves genuine active countdown timestamps while stripping synthetic rolling
// placeholders (now+5h / now+7d) attached by CloudCode to untouched 100% quota windows.
func NormalizeActiveResetTime(rst string, frac float64, window string, refTime time.Time, hasUsedSignal bool) string {
	t, ok := ParseResetTimestamp(rst)
	if !ok {
		return ""
	}
	if frac < 0.9995 || hasUsedSignal {
		return t.Format(time.RFC3339)
	}
	if !refTime.IsZero() {
		if !t.After(refTime) {
			return ""
		}
		rem := t.Sub(refTime)
		switch strings.ToLower(strings.TrimSpace(window)) {
		case "5h":
			// Any untouched 100% 5h bucket (with no usage description from Google) has no active countdown
			return ""
		case "weekly":
			if rem >= 7*24*time.Hour-5*time.Minute {
				return ""
			}
		}
	}
	return t.Format(time.RFC3339)
}

func sanitizeGoogleValidationURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil || !strings.EqualFold(u.Scheme, "https") {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if host == "google.com" || strings.HasSuffix(host, ".google.com") || host == "antigravity.google" || strings.HasSuffix(host, ".antigravity.google") {
		return s
	}
	return ""
}

const defaultAntigravityAppealURL = "https://antigravity.google.com/appeal"

func classifyCloudCodeForbiddenError(errBody []byte, caFallbackURL string) (statusLabel string, isTos bool, actionURL string, errSummary string) {
	rawErr := strings.TrimSpace(string(errBody))
	upErr := strings.ToUpper(rawErr)
	var parsed struct {
		Error struct {
			Message string `json:"message"`
			Details []struct {
				Reason   string         `json:"reason"`
				Metadata map[string]any `json:"metadata"`
				Links    []struct {
					URL string `json:"url"`
				} `json:"links"`
			} `json:"details"`
		} `json:"error"`
	}
	hasParsed := json.Unmarshal(errBody, &parsed) == nil
	cleanMsg := strings.TrimSpace(parsed.Error.Message)
	var appealURL string
	reasonTos := false
	reasonVerify := false
	if hasParsed {
		for _, d := range parsed.Error.Details {
			rUp := strings.ToUpper(strings.TrimSpace(d.Reason))
			if rUp == "TOS_VIOLATION" {
				reasonTos = true
			} else if rUp == "VALIDATION_REQUIRED" {
				reasonVerify = true
			}
			if d.Metadata != nil {
				for _, k := range []string{"appeal_url", "appealUrl"} {
					if v, ok := d.Metadata[k].(string); ok {
						if clean := sanitizeGoogleValidationURL(v); clean != "" {
							appealURL = clean
							reasonTos = true
							break
						}
					}
				}
			}
			if appealURL == "" {
				for _, lnk := range d.Links {
					if clean := sanitizeGoogleValidationURL(lnk.URL); clean != "" && strings.Contains(strings.ToLower(clean), "appeal") {
						appealURL = clean
						reasonTos = true
						break
					}
				}
			}
		}
	}
	if reasonTos ||
		strings.Contains(upErr, "TOS_VIOLATION") ||
		strings.Contains(upErr, "VIOLATION OF TERMS OF SERVICE") ||
		strings.Contains(upErr, "ACCESS TO GOOGLE ANTIGRAVITY HAS BEEN RESTRICTED") ||
		strings.Contains(upErr, "SUBMIT AN APPEAL") {
		if appealURL == "" {
			appealURL = defaultAntigravityAppealURL
		}
		summary := cleanMsg
		if summary == "" {
			summary = rawErr
		}
		return "TosRestricted", true, appealURL, summary
	}
	if reasonVerify || strings.Contains(upErr, "VALIDATION_REQUIRED") || strings.Contains(upErr, "VERIFY YOUR ACCOUNT") {
		valURL := extractGoogleValidationURL(errBody, caFallbackURL)
		return "VerifyRequired", false, valURL, rawErr
	}
	return "Forbidden", false, "", rawErr
}

func extractGoogleValidationURL(errBody []byte, fallbackURL string) string {
	var parsed struct {
		Error struct {
			Details []struct {
				Metadata map[string]any `json:"metadata"`
				Links    []struct {
					URL string `json:"url"`
				} `json:"links"`
			} `json:"details"`
		} `json:"error"`
	}
	if json.Unmarshal(errBody, &parsed) == nil {
		for _, d := range parsed.Error.Details {
			if d.Metadata != nil {
				for _, k := range []string{"validation_url", "validationUrl"} {
					if v, ok := d.Metadata[k].(string); ok {
						if clean := sanitizeGoogleValidationURL(v); clean != "" {
							return clean
						}
					}
				}
			}
			for _, lnk := range d.Links {
				if clean := sanitizeGoogleValidationURL(lnk.URL); clean != "" && strings.Contains(clean, "accounts.google.com") {
					return clean
				}
			}
		}
	}
	return sanitizeGoogleValidationURL(fallbackURL)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func (qs *QuotaStore) classifyProVsTrialFromModels(ctx context.Context, accessToken string, projectID string) string {
	if strings.TrimSpace(accessToken) == "" {
		return ""
	}
	proj := strings.TrimSpace(projectID)
	if proj == "" {
		proj = "aicode-consumers"
	}
	code, body, err := qs.postCloudCode(ctx, "/v1internal:fetchAvailableModels", accessToken, map[string]any{"project": proj})
	if err != nil || code != http.StatusOK {
		return ""
	}
	var resp struct {
		Models map[string]struct {
			Disabled bool `json:"disabled"`
		} `json:"models"`
	}
	if json.Unmarshal(body, &resp) != nil || len(resp.Models) == 0 {
		return ""
	}
	hasHydrogen := false
	hasEnabledPaid := false
	hasDisabledPaid := false
	hasOtherEnabledAdvanced := false
	for key, meta := range resp.Models {
		trimmed := strings.TrimSpace(key)
		low := strings.ToLower(trimmed)
		if low == "" {
			continue
		}
		isDisabled := meta.Disabled || strings.HasSuffix(low, "-disabled")
		baseKey := trimmed
		if len(trimmed) > len("-disabled") && strings.HasSuffix(low, "-disabled") {
			baseKey = trimmed[:len(trimmed)-len("-disabled")]
		}
		if strings.Contains(low, "hydrogen") && !isDisabled {
			hasHydrogen = true
		}
		if isBlockedOnProTrial(baseKey) {
			if isDisabled {
				hasDisabledPaid = true
			} else {
				hasEnabledPaid = true
			}
			continue
		}
		if !isDisabled && !strings.Contains(low, "hydrogen") && !strings.Contains(low, "flash") &&
			!strings.Contains(low, "lite") && !strings.Contains(low, "embedding") && !strings.Contains(low, "tab") &&
			!strings.Contains(low, "2.5") && !strings.Contains(low, "2.0") && !strings.Contains(low, "1.5") {
			hasOtherEnabledAdvanced = true
		}
	}
	if hasEnabledPaid {
		return "PRO"
	}
	if hasDisabledPaid || (hasHydrogen && !hasOtherEnabledAdvanced) {
		return "PRO_TRIAL"
	}
	return ""
}

func classifyExplicitPaidIneligibleTier(name string, id string, upgradeText string) string {
	comb := strings.ToUpper(strings.TrimSpace(name + " " + id))
	if comb == "" {
		return ""
	}
	if strings.Contains(comb, "FREE") || strings.Contains(comb, "STARTER") {
		return ""
	}
	switch {
	case strings.Contains(comb, "ULTRA"):
		return "ULTRA"
	case strings.Contains(comb, "PLUS"):
		return "PLUS"
	case strings.Contains(comb, "TRIAL"):
		return "PRO_TRIAL"
	case strings.Contains(comb, "PRO") || strings.Contains(comb, "STANDARD") || strings.Contains(comb, "ENTERPRISE"):
		if strings.Contains(strings.ToUpper(upgradeText), "TRIAL") {
			return "PRO_TRIAL"
		}
		return "PRO"
	default:
		return ""
	}
}

func normalizeTierName(name string, id string) string {
	comb := strings.ToUpper(name + " " + id)
	switch {
	case strings.Contains(comb, "ULTRA"):
		return "ULTRA"
	case strings.Contains(comb, "PLUS"):
		return "PLUS"
	case strings.Contains(comb, "FREE") || strings.Contains(comb, "STARTER"):
		return "FREE"
	case strings.Contains(comb, "TRIAL"):
		return "PRO_TRIAL"
	case strings.Contains(comb, "PRO") || strings.Contains(comb, "STANDARD") || strings.Contains(comb, "ENTERPRISE"):
		return "PRO"
	default:
		return "PRO"
	}
}

func (qs *QuotaStore) postCloudCode(ctx context.Context, path string, accessToken string, payload any) (int, []byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return 0, nil, err
	}
	ua := "antigravity/2.35.1 (aidev_client; os_type=windows; arch=amd64; cl=1003475615)"
	if strings.Contains(path, "loadCodeAssist") {
		ua = "antigravity/2.35.1 windows/amd64 google-api-nodejs-client/10.3.0"
	}

	var lastCode int
	var lastBody []byte
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(250*attempt) * time.Millisecond
			select {
			case <-ctx.Done():
				return 0, nil, ctx.Err()
			case <-time.After(backoff):
			}
		}
		req, rErr := http.NewRequestWithContext(ctx, http.MethodPost, qs.baseURL+path, bytes.NewReader(raw))
		if rErr != nil {
			return 0, nil, rErr
		}
		req.Header.Set("Authorization", "Bearer "+accessToken)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", ua)

		resp, doErr := qs.httpClient.Do(req)
		if doErr != nil {
			if attempt < 2 && ctx.Err() == nil {
				continue
			}
			return 0, nil, doErr
		}
		body, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			return resp.StatusCode, nil, readErr
		}
		lastCode, lastBody = resp.StatusCode, body
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusBadGateway ||
			resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode == http.StatusGatewayTimeout {
			continue
		}
		return resp.StatusCode, body, nil
	}
	return lastCode, lastBody, nil
}
