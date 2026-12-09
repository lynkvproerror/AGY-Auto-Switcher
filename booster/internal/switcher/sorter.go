package switcher

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"as-oauth-booster/internal/vault"
)

// AccountQuota holds normalized remaining quota fractions, Google One AI credits, and metadata for an account.
type AccountQuota struct {
	Email                  string    `json:"email"`
	Tier                   string    `json:"tier,omitempty"`
	TierVerified           bool      `json:"-"`
	WeeklyFraction         float64   `json:"weekly_fraction"`
	FiveHourFraction       float64   `json:"five_hour_fraction"`
	ClaudeWeeklyFraction   float64   `json:"claude_weekly_fraction"`
	ClaudeFiveHourFraction float64   `json:"claude_five_hour_fraction"`
	HasClaudeQuota         bool      `json:"has_claude_quota,omitempty"`
	MinModelFraction       float64   `json:"min_model_fraction"`
	AICreditsAmount        int       `json:"ai_credits_amount"`
	AICreditsMinUse        int       `json:"ai_credits_min_use,omitempty"`
	Status                 string    `json:"status,omitempty"`
	ProjectID              string    `json:"project_id,omitempty"`
	WeeklyReset            string    `json:"weekly_reset,omitempty"`
	FiveHourReset          string    `json:"five_hour_reset,omitempty"`
	ClaudeWeeklyReset      string    `json:"claude_weekly_reset,omitempty"`
	ClaudeFiveHourReset    string    `json:"claude_five_hour_reset,omitempty"`
	IsForbidden            bool      `json:"is_forbidden,omitempty"`
	TosBlocked             bool      `json:"tos_blocked,omitempty"`
	ErrorMessage           string    `json:"error_message,omitempty"`
	ValidationURL          string    `json:"validation_url,omitempty"`
	SupportedModels        []string  `json:"supported_models,omitempty"`
	UnsupportedModels      []string  `json:"unsupported_models,omitempty"`
	LastUpdated            time.Time `json:"last_updated,omitempty"`
}

func isBlockedOnProTrial(modelID string) bool {
	m := strings.ToLower(strings.TrimSpace(modelID))
	if m == "" {
		return false
	}
	if strings.Contains(m, "carbon") || strings.Contains(m, "neon") ||
		strings.Contains(m, "claude") || strings.Contains(m, "opus") || strings.Contains(m, "sonnet") {
		return true
	}
	up := strings.ToUpper(strings.TrimSpace(modelID))
	switch up {
	case "MODEL_PLACEHOLDER_M532", "MODEL_PLACEHOLDER_M533", "MODEL_PLACEHOLDER_M534", "MODEL_PLACEHOLDER_M535", // Neon
		"MODEL_PLACEHOLDER_M427", "MODEL_PLACEHOLDER_M437", "MODEL_PLACEHOLDER_M438", // Carbon
		"MODEL_PLACEHOLDER_M400", "MODEL_PLACEHOLDER_M401", "MODEL_PLACEHOLDER_M402",
		"MODEL_PLACEHOLDER_M403", "MODEL_PLACEHOLDER_M404", "MODEL_PLACEHOLDER_M405": // Claude 5.5
		return true
	}
	return false
}

// SupportsRequiredModels evaluates whether this account is compatible with all active conversation models.
// Any model recorded in UnsupportedModels (e.g. from a prior HTTP 404 entity cohort rejection) immediately marks
// the account incompatible; PRO_TRIAL accounts additionally reject Carbon, Neon, and Claude models; and if
// SupportedModels has been populated and lacks a required model, it also marks the account incompatible.
func (q AccountQuota) SupportsRequiredModels(required []string) bool {
	if len(required) == 0 {
		return true
	}
	isTrial := strings.EqualFold(strings.TrimSpace(q.Tier), "PRO_TRIAL")
	unsup := make(map[string]bool, len(q.UnsupportedModels))
	for _, m := range q.UnsupportedModels {
		if t := strings.TrimSpace(m); t != "" {
			unsup[t] = true
		}
	}
	sup := make(map[string]bool, len(q.SupportedModels))
	for _, m := range q.SupportedModels {
		if t := strings.TrimSpace(m); t != "" {
			sup[t] = true
		}
	}
	for _, req := range required {
		r := strings.TrimSpace(req)
		if r == "" {
			continue
		}
		if isTrial && isBlockedOnProTrial(r) {
			return false
		}
		if unsup[r] {
			return false
		}
		if len(sup) > 0 && !sup[r] {
			return false
		}
	}
	return true
}

// Candidate represents a ranked account entry for candidate selection and UI presentation.
type Candidate struct {
	Email                  string    `json:"email"`
	Tier                   string    `json:"tier"`
	Status                 string    `json:"status"`
	FamilyRole             string    `json:"family_role,omitempty"`
	FamilyOwner            string    `json:"family_owner,omitempty"`
	FamilyNote             string    `json:"family_note,omitempty"`
	WeeklyFraction         float64   `json:"weekly_fraction"`
	FiveHourFraction       float64   `json:"five_hour_fraction"`
	ClaudeWeeklyFraction   float64   `json:"claude_weekly_fraction"`
	ClaudeFiveHourFraction float64   `json:"claude_five_hour_fraction"`
	HasClaudeQuota         bool      `json:"has_claude_quota,omitempty"`
	MinModelFraction       float64   `json:"min_model_fraction"`
	AICreditsAmount        int       `json:"ai_credits_amount"`
	AICreditsMinUse        int       `json:"ai_credits_min_use,omitempty"`
	QuotaStatus            string    `json:"quota_status,omitempty"`
	WeeklyReset            string    `json:"weekly_reset,omitempty"`
	FiveHourReset          string    `json:"five_hour_reset,omitempty"`
	ClaudeWeeklyReset      string    `json:"claude_weekly_reset,omitempty"`
	ClaudeFiveHourReset    string    `json:"claude_five_hour_reset,omitempty"`
	BurnRatePctPerDay      float64   `json:"burn_rate_pct_per_day,omitempty"`
	SmartScore             float64   `json:"smart_score,omitempty"`
	PriorityHint           string    `json:"priority_hint,omitempty"`
	LastUpdated            time.Time `json:"last_updated,omitempty"`
	IsActive               bool      `json:"is_active"`
	Eligible               bool      `json:"eligible"`
	IsForbidden            bool      `json:"is_forbidden,omitempty"`
	SkipReason             string    `json:"skip_reason,omitempty"`
	ValidationURL          string    `json:"validation_url,omitempty"`
	runwayTier             int
}

// ResolveEffectivePool maps Config.QuotaPoolMode + the IDE's active model pool ("gemini"|"claude") to "gemini", "claude", or "both".
func ResolveEffectivePool(mode string, activeModelPool string) string {
	switch normalizePoolMode(mode) {
	case PoolModeClaude:
		return PoolModeClaude
	case PoolModeGemini:
		return PoolModeGemini
	case PoolModeBoth:
		return PoolModeBoth
	default:
		if strings.EqualFold(strings.TrimSpace(activeModelPool), PoolModeClaude) {
			return PoolModeClaude
		}
		return PoolModeGemini
	}
}

func isUltraTier(tier string) bool {
	switch strings.ToUpper(strings.TrimSpace(tier)) {
	case "ULTRA", "ENTERPRISE":
		return true
	default:
		return false
	}
}

func tierRank(tier string) int {
	return effectiveTierRank(tier, true)
}

func effectiveTierRank(tier string, preferUltra bool) int {
	switch strings.ToUpper(strings.TrimSpace(tier)) {
	case "ULTRA", "ENTERPRISE":
		if preferUltra {
			return 4
		}
		return 3
	case "PRO", "PLUS", "STANDARD":
		return 3
	case "PRO_TRIAL":
		return 2
	default:
		return 1
	}
}

func poolMetricsForCandidate(c Candidate, pool string) (pWk, pFh, sWk, sFh float64) {
	switch pool {
	case PoolModeClaude:
		return c.ClaudeWeeklyFraction, c.ClaudeFiveHourFraction, c.WeeklyFraction, c.FiveHourFraction
	case PoolModeBoth:
		return math.Min(c.WeeklyFraction, c.ClaudeWeeklyFraction),
			math.Min(c.FiveHourFraction, c.ClaudeFiveHourFraction),
			c.WeeklyFraction + c.ClaudeWeeklyFraction,
			c.FiveHourFraction + c.ClaudeFiveHourFraction
	default:
		return c.WeeklyFraction, c.FiveHourFraction, c.ClaudeWeeklyFraction, c.ClaudeFiveHourFraction
	}
}

func compareWindowPair(wkA, fhA, wkB, fhB float64, preferHighWeekly bool) (decided bool, less bool) {
	const eps = 1e-6
	if preferHighWeekly {
		if math.Abs(wkA-wkB) > eps {
			return true, wkA > wkB
		}
		if math.Abs(fhA-fhB) > eps {
			return true, fhA > fhB
		}
	} else {
		if math.Abs(fhA-fhB) > eps {
			return true, fhA > fhB
		}
		if math.Abs(wkA-wkB) > eps {
			return true, wkA > wkB
		}
	}
	return false, false
}

type singlePoolSmartMetrics struct {
	burnPerDay float64
	score      float64
	runwayTier int
	bottleneck float64
	hint       string
}

func computeSinglePoolSmartMetrics(wk, fh float64, wkReset, fhReset string, cfg Config, now time.Time) singlePoolSmartMetrics {
	hrsWk := 168.0
	hasOpenWk := false
	if tWk, ok := ParseResetTimestamp(wkReset); ok {
		hasOpenWk = true
		hrsWk = tWk.Sub(now).Hours()
		if hrsWk < 0.5 {
			hrsWk = 0.5
		}
	}

	hrsFh := math.Inf(1)
	if tFh, ok := ParseResetTimestamp(fhReset); ok {
		hrsFh = tFh.Sub(now).Hours()
	}

	baseThr := cfg.QuotaThreshold
	if baseThr <= 0 {
		baseThr = 0.20
	}
	ultFloor := baseThr
	if cfg.LastMileDrain {
		ultFloor = math.Min(baseThr, 0.06)
	}

	rawBurnPerDay := (wk * 100.0) / (hrsWk / 24.0)
	roundedBurn := math.Round(rawBurnPerDay*10) / 10

	usableWk := math.Max(0, wk-ultFloor)
	usableBurnPerDay := (usableWk * 100.0) / (hrsWk / 24.0)

	bottleneck := math.Min(wk, fh)
	isLastMileWk := cfg.LastMileDrain && hasOpenWk && hrsWk > 0 && hrsWk <= 6.0 && bottleneck >= 0.12
	isLastMile5h := cfg.LastMileDrain && hrsFh > 0 && hrsFh <= 0.75 && wk >= math.Max(baseThr+0.15, 0.35) && fh >= 0.12

	exitNow := baseThr
	if isLastMileWk || isLastMile5h {
		exitNow = 0.06
	}
	sessionRunway := bottleneck - exitNow
	minRequiredRunway := 0.12
	if isLastMileWk || isLastMile5h {
		minRequiredRunway = 0.06
	}
	runwayTier := 0
	if sessionRunway >= minRequiredRunway-1e-6 {
		runwayTier = 1
	}

	entryFloor := math.Min(0.50, math.Max(baseThr+0.12, 0.32))
	score := usableBurnPerDay * (0.85 + 0.15*fh)
	if !hasOpenWk && wk >= 0.999 {
		// Gently conserve pristine 100% accounts whose 7-day timer hasn't started yet
		score *= 0.92
	}
	has5hHarvest := hrsFh > 0 && hrsFh <= 1.0 && runwayTier == 1 && wk >= entryFloor
	if has5hHarvest {
		score += 10.0 * (1.0 - hrsFh/1.0)
	}
	if isLastMileWk {
		score += 35.0 + 40.0*math.Max(0, bottleneck-0.06)
	}
	if runwayTier == 0 {
		effCap := math.Max(0.005, bottleneck-0.02)
		score *= effCap / math.Max(entryFloor, 0.32)
	}

	var hint string
	switch {
	case isLastMileWk:
		hint = "🔥 Vét tuần <6h"
	case has5hHarvest:
		hint = fmt.Sprintf("⚡ Vét 5h · %.0f%%/ngày", roundedBurn)
	case runwayTier == 0 && fh < wk && fh > 0:
		hint = fmt.Sprintf("⏳ Hồi 5h · %.0f%%/ngày", roundedBurn)
	case runwayTier == 0 && wk <= fh && wk > 0:
		hint = fmt.Sprintf("⏳ Sát ngưỡng · %.0f%%/ngày", roundedBurn)
	case !hasOpenWk && wk >= 0.999:
		hint = "🛡️ Chưa khui tuần"
	case roundedBurn >= 15.5:
		hint = fmt.Sprintf("🔥 %.1f%%/ngày", roundedBurn)
	default:
		hint = fmt.Sprintf("%.1f%%/ngày", roundedBurn)
	}

	return singlePoolSmartMetrics{
		burnPerDay: roundedBurn,
		score:      math.Round(score*100) / 100,
		runwayTier: runwayTier,
		bottleneck: bottleneck,
		hint:       hint,
	}
}

func computeSmartMetricsAt(c *Candidate, pool string, cfg Config, now time.Time) {
	switch pool {
	case PoolModeClaude:
		m := computeSinglePoolSmartMetrics(c.ClaudeWeeklyFraction, c.ClaudeFiveHourFraction, c.ClaudeWeeklyReset, c.ClaudeFiveHourReset, cfg, now)
		c.BurnRatePctPerDay = m.burnPerDay
		c.SmartScore = m.score
		c.runwayTier = m.runwayTier
		c.PriorityHint = m.hint
	case PoolModeBoth:
		mGem := computeSinglePoolSmartMetrics(c.WeeklyFraction, c.FiveHourFraction, c.WeeklyReset, c.FiveHourReset, cfg, now)
		mCld := computeSinglePoolSmartMetrics(c.ClaudeWeeklyFraction, c.ClaudeFiveHourFraction, c.ClaudeWeeklyReset, c.ClaudeFiveHourReset, cfg, now)
		tier := mGem.runwayTier
		if mCld.runwayTier < tier {
			tier = mCld.runwayTier
		}
		c.runwayTier = tier
		chosen := mGem
		if tier == 1 {
			if mCld.score > mGem.score {
				chosen = mCld
			}
		} else {
			// When constrained in runwayTier 0, bottleneck across both pools governs survival
			minBot := math.Min(mGem.bottleneck, mCld.bottleneck)
			baseThr := cfg.QuotaThreshold
			if baseThr <= 0 {
				baseThr = 0.20
			}
			entryFloor := math.Min(0.50, math.Max(baseThr+0.12, 0.32))
			maxBurn := math.Max(mGem.burnPerDay, mCld.burnPerDay)
			chosen.burnPerDay = maxBurn
			chosen.score = math.Round((maxBurn*(math.Max(0.005, minBot-0.02)/math.Max(entryFloor, 0.32)))*100) / 100
			if mCld.bottleneck < mGem.bottleneck {
				chosen.hint = mCld.hint
			}
		}
		c.BurnRatePctPerDay = chosen.burnPerDay
		c.SmartScore = chosen.score
		c.PriorityHint = chosen.hint
	default:
		m := computeSinglePoolSmartMetrics(c.WeeklyFraction, c.FiveHourFraction, c.WeeklyReset, c.FiveHourReset, cfg, now)
		c.BurnRatePctPerDay = m.burnPerDay
		c.SmartScore = m.score
		c.runwayTier = m.runwayTier
		c.PriorityHint = m.hint
	}
}

func isCandidateLastMileEligible(c Candidate, pool string, now time.Time) bool {
	check := func(wk, fh float64, wkReset string) bool {
		if math.Min(wk, fh) < 0.12 {
			return false
		}
		tWk, ok := ParseResetTimestamp(wkReset)
		if !ok {
			return false
		}
		rem := tWk.Sub(now)
		return rem > 0 && rem <= 6*time.Hour
	}
	switch pool {
	case PoolModeClaude:
		return check(c.ClaudeWeeklyFraction, c.ClaudeFiveHourFraction, c.ClaudeWeeklyReset)
	case PoolModeBoth:
		return (check(c.WeeklyFraction, c.FiveHourFraction, c.WeeklyReset) ||
			check(c.ClaudeWeeklyFraction, c.ClaudeFiveHourFraction, c.ClaudeWeeklyReset)) &&
			math.Min(c.WeeklyFraction, c.FiveHourFraction) >= 0.12 &&
			math.Min(c.ClaudeWeeklyFraction, c.ClaudeFiveHourFraction) >= 0.12
	default:
		return check(c.WeeklyFraction, c.FiveHourFraction, c.WeeklyReset)
	}
}

func compareCandidatesForPoolWithConfig(a, b Candidate, cfg Config, pool string) bool {
	ta, tb := effectiveTierRank(a.Tier, cfg.PreferUltra), effectiveTierRank(b.Tier, cfg.PreferUltra)
	if ta != tb {
		return ta > tb
	}
	if cfg.SmartBurnRate {
		if a.runwayTier != b.runwayTier {
			return a.runwayTier > b.runwayTier
		}
		if math.Abs(a.SmartScore-b.SmartScore) > 1e-4 {
			return a.SmartScore > b.SmartScore
		}
	}
	pWkA, pFhA, sWkA, sFhA := poolMetricsForCandidate(a, pool)
	pWkB, pFhB, sWkB, sFhB := poolMetricsForCandidate(b, pool)
	if ok, res := compareWindowPair(pWkA, pFhA, pWkB, pFhB, cfg.PreferHighWeekly); ok {
		return res
	}
	if ok, res := compareWindowPair(sWkA, sFhA, sWkB, sFhB, cfg.PreferHighWeekly); ok {
		return res
	}
	if a.AICreditsAmount != b.AICreditsAmount {
		return a.AICreditsAmount > b.AICreditsAmount
	}
	return a.Email < b.Email
}

func isBelowPoolThreshold(wk, fh, cwk, cfh, threshold float64, pool string) bool {
	switch pool {
	case PoolModeClaude:
		return cwk <= threshold || cfh <= threshold
	case PoolModeBoth:
		return wk <= threshold || fh <= threshold || cwk <= threshold || cfh <= threshold
	default:
		return wk <= threshold || fh <= threshold
	}
}

func isAboveFallbackFloor(c Candidate, pool string) bool {
	switch pool {
	case PoolModeClaude:
		return c.ClaudeWeeklyFraction > 0.02 && c.ClaudeFiveHourFraction > 0.02
	case PoolModeBoth:
		return c.WeeklyFraction > 0.02 && c.FiveHourFraction > 0.02 && c.ClaudeWeeklyFraction > 0.02 && c.ClaudeFiveHourFraction > 0.02
	default:
		return c.WeeklyFraction > 0.02 && c.FiveHourFraction > 0.02
	}
}

// BuildAccountViews builds a sorted slice of all accounts using Config.QuotaPoolMode (defaulting auto -> gemini).
func BuildAccountViews(
	creds []vault.StoredCredential,
	quotas map[string]AccountQuota,
	health map[string]vault.TokenHealth,
	activeEmail string,
	cfg Config,
) []Candidate {
	return BuildAccountViewsForPool(creds, quotas, health, activeEmail, cfg, "")
}

// BuildAccountViewsForPool builds a sorted slice of all accounts (active first, then eligible ranked for the target pool, then disabled/ineligible).
func BuildAccountViewsForPool(
	creds []vault.StoredCredential,
	quotas map[string]AccountQuota,
	health map[string]vault.TokenHealth,
	activeEmail string,
	cfg Config,
	activeModelPool string,
) []Candidate {
	pool := ResolveEffectivePool(cfg.QuotaPoolMode, activeModelPool)
	activeNorm := strings.ToLower(strings.TrimSpace(activeEmail))
	now := time.Now().UTC()
	out := make([]Candidate, 0, len(creds))

	hasPaidAccount := false
	for _, c := range creds {
		em := strings.ToLower(strings.TrimSpace(c.Email))
		if em == "" {
			continue
		}
		st := strings.ToLower(strings.TrimSpace(c.Status))
		if st != "" && st != "on" {
			continue
		}
		t := strings.ToUpper(strings.TrimSpace(c.Tier))
		if q, ok := quotas[em]; ok {
			if q.IsForbidden || q.TosBlocked {
				continue
			}
			if strings.TrimSpace(q.Tier) != "" {
				t = strings.ToUpper(strings.TrimSpace(q.Tier))
			}
		}
		if t == "" || tierRank(t) >= 2 {
			hasPaidAccount = true
			break
		}
	}

	for _, c := range creds {
		email := strings.ToLower(strings.TrimSpace(c.Email))
		if email == "" {
			continue
		}
		st := strings.ToLower(strings.TrimSpace(c.Status))
		if st == "" {
			st = "on"
		}
		tier := strings.ToUpper(strings.TrimSpace(c.Tier))
		q, hasQ := quotas[email]
		// Always prioritize live Cloud Code tier (q.Tier) over stale stored tier so PRO->FREE downgrades take effect instantaneously!
		if hasQ && strings.TrimSpace(q.Tier) != "" {
			tier = strings.ToUpper(strings.TrimSpace(q.Tier))
		}
		if tier == "" {
			tier = "PRO"
		}

		wk := 0.50
		fh := 0.50
		cwk := 1.0
		cfh := 1.0
		minMod := 0.50
		if tier == "FREE" || tier == "PRO_TRIAL" {
			cwk = 0.0
			cfh = 0.0
		}
		if hasQ {
			wk = q.WeeklyFraction
			fh = q.FiveHourFraction
			if q.HasClaudeQuota || q.ClaudeWeeklyFraction > 0 || q.ClaudeFiveHourFraction > 0 || q.ClaudeWeeklyReset != "" || q.ClaudeFiveHourReset != "" {
				cwk = q.ClaudeWeeklyFraction
				cfh = q.ClaudeFiveHourFraction
			} else if tier == "FREE" || tier == "PRO_TRIAL" {
				cwk = 0.0
				cfh = 0.0
			}
			minMod = q.MinModelFraction
			if minMod <= 0 && (wk > 0 || fh > 0) {
				minMod = math.Min(wk, fh)
			}
		}

		qStatus := q.Status
		if (q.IsForbidden || q.TosBlocked) && strings.TrimSpace(qStatus) == "" {
			qStatus = "Forbidden"
		}
		cand := Candidate{
			Email:                  email,
			Tier:                   tier,
			Status:                 st,
			FamilyRole:             c.FamilyRole,
			FamilyOwner:            c.FamilyOwner,
			FamilyNote:             c.FamilyNote,
			WeeklyFraction:         wk,
			FiveHourFraction:       fh,
			ClaudeWeeklyFraction:   cwk,
			ClaudeFiveHourFraction: cfh,
			HasClaudeQuota:         q.HasClaudeQuota,
			MinModelFraction:       minMod,
			AICreditsAmount:        q.AICreditsAmount,
			AICreditsMinUse:        q.AICreditsMinUse,
			QuotaStatus:            qStatus,
			WeeklyReset:            q.WeeklyReset,
			FiveHourReset:          q.FiveHourReset,
			ClaudeWeeklyReset:      q.ClaudeWeeklyReset,
			ClaudeFiveHourReset:    q.ClaudeFiveHourReset,
			LastUpdated:            q.LastUpdated,
			IsActive:               email == activeNorm,
			Eligible:               true,
			IsForbidden:            q.IsForbidden || q.TosBlocked,
			ValidationURL:          q.ValidationURL,
		}

		computeSmartMetricsAt(&cand, pool, cfg, now)

		switch {
		case cand.IsActive:
			cand.Eligible = false
			cand.SkipReason = "active"
		case st != "on":
			cand.Eligible = false
			cand.SkipReason = "disabled"
		case q.IsForbidden || q.TosBlocked:
			cand.Eligible = false
			if q.Status == "VerifyRequired" {
				cand.SkipReason = "verify_required"
			} else {
				cand.SkipReason = "forbidden_or_tos"
			}
		case health != nil && health[email].Status == vault.HealthRevoked:
			cand.Eligible = false
			cand.SkipReason = "token_revoked"
		case tier == "FREE" && hasPaidAccount:
			cand.Eligible = false
			cand.SkipReason = "free_tier"
		case tier == "PRO_TRIAL" && (pool == PoolModeClaude || pool == PoolModeBoth):
			cand.Eligible = false
			cand.SkipReason = "no_claude_on_trial"
		case hasQ && isBelowPoolThreshold(wk, fh, cwk, cfh, cfg.QuotaThreshold, pool) && !(cfg.LastMileDrain && isCandidateLastMileEligible(cand, pool, now)):
			cand.Eligible = false
			cand.SkipReason = "below_threshold"
		}

		out = append(out, cand)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].IsActive != out[j].IsActive {
			return out[i].IsActive
		}
		if out[i].Eligible != out[j].Eligible {
			return out[i].Eligible
		}
		return compareCandidatesForPoolWithConfig(out[i], out[j], cfg, pool)
	})
	return out
}

// RankCandidates returns eligible backup candidates sorted using Config.QuotaPoolMode (defaulting auto -> gemini).
func RankCandidates(
	creds []vault.StoredCredential,
	quotas map[string]AccountQuota,
	health map[string]vault.TokenHealth,
	activeEmail string,
	cfg Config,
) []Candidate {
	return RankCandidatesForPool(creds, quotas, health, activeEmail, cfg, "")
}

// RankCandidatesForPool returns eligible backup candidates sorted by Tier -> Pool Weekly DESC -> Pool 5h DESC (when PreferHighWeekly=true).
// If every enabled candidate is below QuotaThreshold, falls back to enabled non-active accounts above 2% in the evaluated pool.
func RankCandidatesForPool(
	creds []vault.StoredCredential,
	quotas map[string]AccountQuota,
	health map[string]vault.TokenHealth,
	activeEmail string,
	cfg Config,
	activeModelPool string,
) []Candidate {
	return RankCandidatesForPoolAndModels(creds, quotas, health, activeEmail, cfg, activeModelPool, nil)
}

// RankCandidatesForPoolAndModels prioritizes candidates compatible with requiredModels ahead of accounts known
// to lack or reject any active conversation model (e.g. HTTP 404 cohort mismatch), keeping incompatible accounts
// at the tail only as a last-resort fallback so active agents never crash when a compatible account exists.
func RankCandidatesForPoolAndModels(
	creds []vault.StoredCredential,
	quotas map[string]AccountQuota,
	health map[string]vault.TokenHealth,
	activeEmail string,
	cfg Config,
	activeModelPool string,
	requiredModels []string,
) []Candidate {
	pool := ResolveEffectivePool(cfg.QuotaPoolMode, activeModelPool)
	all := BuildAccountViewsForPool(creds, quotas, health, activeEmail, cfg, activeModelPool)
	var eligible []Candidate
	var fallback []Candidate
	for _, c := range all {
		if c.Eligible {
			eligible = append(eligible, c)
		} else if c.SkipReason == "below_threshold" && isAboveFallbackFloor(c, pool) {
			c.Eligible = true
			fallback = append(fallback, c)
		}
	}
	isCompat := func(email string) bool {
		if len(requiredModels) == 0 || quotas == nil {
			return true
		}
		q, ok := quotas[strings.ToLower(strings.TrimSpace(email))]
		if !ok {
			return true
		}
		return q.SupportsRequiredModels(requiredModels)
	}
	lessFn := func(a, b Candidate) bool {
		ca, cb := isCompat(a.Email), isCompat(b.Email)
		if ca != cb {
			return ca
		}
		return compareCandidatesForPoolWithConfig(a, b, cfg, pool)
	}
	sort.SliceStable(eligible, func(i, j int) bool {
		return lessFn(eligible[i], eligible[j])
	})
	if len(eligible) > 0 {
		return eligible
	}
	sort.SliceStable(fallback, func(i, j int) bool {
		return lessFn(fallback[i], fallback[j])
	})
	return fallback
}

// FilterCandidatesAboveRuntimeExit filters an ordered candidate slice against the live workload's window-separated
// (Weekly, 5h) exit thresholds so auto-switches never select a candidate whose 5h pool would immediately re-trigger
// EvaluateAutoSwitchTriggerWithContext on the next tick (Ping-Pong), falling back to highest-margin ordering if none clear it.
func FilterCandidatesAboveRuntimeExit(
	ranked []Candidate,
	quotas map[string]AccountQuota,
	cfg Config,
	activeModelPool string,
	activeAgents int,
	activeSubagents int,
	maxPromptTokens int,
	now time.Time,
) []Candidate {
	return FilterCandidatesAboveRuntimeExitForModels(ranked, quotas, cfg, activeModelPool, nil, activeAgents, activeSubagents, maxPromptTokens, now)
}

// FilterCandidatesAboveRuntimeExitForModels applies window-separated (Weekly, 5h) runtime exit filtering while strictly
// preserving model-compatible candidates ahead of incompatible tail fallbacks (e.g. PRO_TRIAL or 404 cohort accounts),
// honoring mega-context Last-Mile Drain floors from ComputePoolWindowThresholds, and sorting all-below-burst fallbacks
// by highest remaining window runway relative to (wkThr, fhThr).
func FilterCandidatesAboveRuntimeExitForModels(
	ranked []Candidate,
	quotas map[string]AccountQuota,
	cfg Config,
	activeModelPool string,
	requiredModels []string,
	activeAgents int,
	activeSubagents int,
	maxPromptTokens int,
	now time.Time,
) []Candidate {
	if len(ranked) <= 1 {
		return ranked
	}
	if activeAgents <= 1 && activeSubagents <= 0 && maxPromptTokens < 150000 {
		return ranked
	}
	pool := ResolveEffectivePool(cfg.QuotaPoolMode, activeModelPool)

	quotaForCandidate := func(c Candidate) AccountQuota {
		if quotas != nil {
			if cq, ok := quotas[strings.ToLower(strings.TrimSpace(c.Email))]; ok {
				return cq
			}
		}
		return AccountQuota{
			Email:                  c.Email,
			Tier:                   c.Tier,
			WeeklyFraction:         c.WeeklyFraction,
			FiveHourFraction:       c.FiveHourFraction,
			ClaudeWeeklyFraction:   c.ClaudeWeeklyFraction,
			ClaudeFiveHourFraction: c.ClaudeFiveHourFraction,
			HasClaudeQuota:         c.HasClaudeQuota,
			WeeklyReset:            c.WeeklyReset,
			FiveHourReset:          c.FiveHourReset,
			ClaudeWeeklyReset:      c.ClaudeWeeklyReset,
			ClaudeFiveHourReset:    c.ClaudeFiveHourReset,
		}
	}

	windowMargin := func(c Candidate) float64 {
		cq := quotaForCandidate(c)
		wkThr, fhThr := ComputePoolWindowThresholds(c.Tier, cq, true, pool, cfg, activeAgents, activeSubagents, maxPromptTokens, now)
		switch pool {
		case PoolModeClaude:
			return math.Min(c.ClaudeWeeklyFraction-wkThr, c.ClaudeFiveHourFraction-fhThr)
		case PoolModeBoth:
			gemMin := math.Min(c.WeeklyFraction-wkThr, c.FiveHourFraction-fhThr)
			cldMin := math.Min(c.ClaudeWeeklyFraction-wkThr, c.ClaudeFiveHourFraction-fhThr)
			return math.Min(gemMin, cldMin)
		default:
			return math.Min(c.WeeklyFraction-wkThr, c.FiveHourFraction-fhThr)
		}
	}

	filterGroup := func(group []Candidate) []Candidate {
		if len(group) <= 1 {
			return group
		}
		var withCushion []Candidate
		var strictAbove []Candidate
		for _, c := range group {
			m := windowMargin(c)
			if m > 0.02 {
				withCushion = append(withCushion, c)
			}
			if m > 0.0 {
				strictAbove = append(strictAbove, c)
			}
		}
		if len(withCushion) > 0 {
			return withCushion
		}
		if len(strictAbove) > 0 {
			return strictAbove
		}
		fallback := append([]Candidate(nil), group...)
		sort.SliceStable(fallback, func(i, j int) bool {
			ti := effectiveTierRank(fallback[i].Tier, cfg.PreferUltra)
			tj := effectiveTierRank(fallback[j].Tier, cfg.PreferUltra)
			if ti != tj {
				return ti > tj
			}
			mi, mj := windowMargin(fallback[i]), windowMargin(fallback[j])
			if math.Abs(mi-mj) > 1e-6 {
				return mi > mj
			}
			return false
		})
		return fallback
	}

	if len(requiredModels) > 0 && quotas != nil {
		var compat, incompat []Candidate
		for _, c := range ranked {
			q, ok := quotas[strings.ToLower(strings.TrimSpace(c.Email))]
			if !ok || q.SupportsRequiredModels(requiredModels) {
				compat = append(compat, c)
			} else {
				incompat = append(incompat, c)
			}
		}
		if len(compat) > 0 {
			filteredCompat := filterGroup(compat)
			if len(incompat) == 0 {
				return filteredCompat
			}
			out := make([]Candidate, 0, len(filteredCompat)+len(incompat))
			out = append(out, filteredCompat...)
			out = append(out, filterGroup(incompat)...)
			return out
		}
	}

	return filterGroup(ranked)
}
