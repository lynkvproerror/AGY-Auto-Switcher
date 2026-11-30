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
	SupportedModels        []string  `json:"supported_models,omitempty"`
	UnsupportedModels      []string  `json:"unsupported_models,omitempty"`
	LastUpdated            time.Time `json:"last_updated,omitempty"`
}

// SupportsRequiredModels evaluates whether this account is compatible with all active conversation models.
// Any model recorded in UnsupportedModels (e.g. from a prior HTTP 404 entity cohort rejection) immediately marks
// the account incompatible; if SupportedModels has been populated and lacks a required model (while not already
// covered by a tier alias), it also marks the account incompatible.
func (q AccountQuota) SupportsRequiredModels(required []string) bool {
	if len(required) == 0 {
		return true
	}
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
	SkipReason             string    `json:"skip_reason,omitempty"`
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

func tierRank(tier string) int {
	switch strings.ToUpper(strings.TrimSpace(tier)) {
	case "ULTRA", "ENTERPRISE":
		return 3
	case "PRO", "PLUS", "STANDARD":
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

func poolWindowDetailsForCandidate(c Candidate, pool string) (pWk, pFh float64, pWkReset, pFhReset string) {
	switch pool {
	case PoolModeClaude:
		return c.ClaudeWeeklyFraction, c.ClaudeFiveHourFraction, c.ClaudeWeeklyReset, c.ClaudeFiveHourReset
	case PoolModeBoth:
		if math.Min(c.ClaudeWeeklyFraction, c.ClaudeFiveHourFraction) < math.Min(c.WeeklyFraction, c.FiveHourFraction) {
			return c.ClaudeWeeklyFraction, c.ClaudeFiveHourFraction, c.ClaudeWeeklyReset, c.ClaudeFiveHourReset
		}
		return c.WeeklyFraction, c.FiveHourFraction, c.WeeklyReset, c.FiveHourReset
	default:
		return c.WeeklyFraction, c.FiveHourFraction, c.WeeklyReset, c.FiveHourReset
	}
}

func computeSmartMetricsAt(c *Candidate, pool string, cfg Config, now time.Time) {
	pWk, pFh, pWkReset, pFhReset := poolWindowDetailsForCandidate(*c, pool)

	hrsWk := 168.0
	hasOpenWk := false
	if tWk, ok := ParseResetTimestamp(pWkReset); ok {
		hasOpenWk = true
		hrsWk = tWk.Sub(now).Hours()
		if hrsWk < 0.5 {
			hrsWk = 0.5
		}
	}
	burnPerDay := (pWk * 100.0) / (hrsWk / 24.0)
	c.BurnRatePctPerDay = math.Round(burnPerDay*10) / 10

	hrsFh := math.Inf(1)
	if tFh, ok := ParseResetTimestamp(pFhReset); ok {
		hrsFh = tFh.Sub(now).Hours()
	}

	entryFloor := math.Min(0.50, math.Max(cfg.QuotaThreshold+0.12, 0.32))
	isLastMileWk := hasOpenWk && hrsWk <= 6.0 && pWk > 0.06 && pFh > 0.06
	if pFh >= entryFloor || isLastMileWk {
		c.runwayTier = 1
	} else {
		c.runwayTier = 0
	}

	score := burnPerDay * (0.85 + 0.15*pFh)
	if !hasOpenWk && pWk >= 0.999 {
		// Gently conserve pristine 100% accounts whose 7-day timer hasn't started yet
		score *= 0.92
	}
	has5hHarvest := hrsFh > 0 && hrsFh <= 1.0 && pFh >= entryFloor && pWk >= entryFloor
	if has5hHarvest {
		score += 10.0 * (1.0 - hrsFh/1.0)
	}
	if isLastMileWk {
		score += 50.0
	}
	c.SmartScore = math.Round(score*100) / 100

	switch {
	case isLastMileWk:
		c.PriorityHint = "🔥 Vét tuần <6h"
	case has5hHarvest:
		c.PriorityHint = fmt.Sprintf("⚡ Vét 5h · %.0f%%/ngày", c.BurnRatePctPerDay)
	case c.runwayTier == 0 && pFh > 0:
		c.PriorityHint = fmt.Sprintf("⏳ Hồi 5h · %.0f%%/ngày", c.BurnRatePctPerDay)
	case !hasOpenWk && pWk >= 0.999:
		c.PriorityHint = "🛡️ Chưa khui tuần"
	case c.BurnRatePctPerDay >= 16.0:
		c.PriorityHint = fmt.Sprintf("🔥 %.1f%%/ngày", c.BurnRatePctPerDay)
	default:
		c.PriorityHint = fmt.Sprintf("%.1f%%/ngày", c.BurnRatePctPerDay)
	}
}

func isCandidateLastMileEligible(c Candidate, pool string, now time.Time) bool {
	pWk, pFh, pWkReset, _ := poolWindowDetailsForCandidate(c, pool)
	if pWk <= 0.08 || pFh <= 0.08 {
		return false
	}
	tWk, ok := ParseResetTimestamp(pWkReset)
	if !ok {
		return false
	}
	rem := tWk.Sub(now)
	return rem > 0 && rem <= 6*time.Hour
}

func compareCandidatesForPoolWithConfig(a, b Candidate, cfg Config, pool string) bool {
	ta, tb := tierRank(a.Tier), tierRank(b.Tier)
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
		if tier == "" && q.Tier != "" {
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
		if hasQ {
			wk = q.WeeklyFraction
			fh = q.FiveHourFraction
			if q.HasClaudeQuota || q.ClaudeWeeklyFraction > 0 || q.ClaudeFiveHourFraction > 0 || q.ClaudeWeeklyReset != "" || q.ClaudeFiveHourReset != "" {
				cwk = q.ClaudeWeeklyFraction
				cfh = q.ClaudeFiveHourFraction
			}
			minMod = q.MinModelFraction
			if minMod <= 0 && (wk > 0 || fh > 0) {
				minMod = math.Min(wk, fh)
			}
		}

		cand := Candidate{
			Email:                  email,
			Tier:                   tier,
			Status:                 st,
			WeeklyFraction:         wk,
			FiveHourFraction:       fh,
			ClaudeWeeklyFraction:   cwk,
			ClaudeFiveHourFraction: cfh,
			MinModelFraction:       minMod,
			AICreditsAmount:        q.AICreditsAmount,
			AICreditsMinUse:        q.AICreditsMinUse,
			QuotaStatus:            q.Status,
			WeeklyReset:            q.WeeklyReset,
			FiveHourReset:          q.FiveHourReset,
			ClaudeWeeklyReset:      q.ClaudeWeeklyReset,
			ClaudeFiveHourReset:    q.ClaudeFiveHourReset,
			LastUpdated:            q.LastUpdated,
			IsActive:               email == activeNorm,
			Eligible:               true,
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
			cand.SkipReason = "forbidden_or_tos"
		case health != nil && health[email].Status == vault.HealthRevoked:
			cand.Eligible = false
			cand.SkipReason = "token_revoked"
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
