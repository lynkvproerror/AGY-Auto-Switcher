package switcher

import (
	"math"
	"sort"
	"strings"
	"time"

	"as-oauth-booster/internal/vault"
)

// AccountQuota holds normalized remaining quota fractions and metadata for an account.
type AccountQuota struct {
	Email                  string    `json:"email"`
	Tier                   string    `json:"tier,omitempty"`
	WeeklyFraction         float64   `json:"weekly_fraction"`
	FiveHourFraction       float64   `json:"five_hour_fraction"`
	ClaudeWeeklyFraction   float64   `json:"claude_weekly_fraction"`
	ClaudeFiveHourFraction float64   `json:"claude_five_hour_fraction"`
	MinModelFraction       float64   `json:"min_model_fraction"`
	Status                 string    `json:"status,omitempty"`
	ProjectID              string    `json:"project_id,omitempty"`
	WeeklyReset            string    `json:"weekly_reset,omitempty"`
	FiveHourReset          string    `json:"five_hour_reset,omitempty"`
	IsForbidden            bool      `json:"is_forbidden,omitempty"`
	TosBlocked             bool      `json:"tos_blocked,omitempty"`
	ErrorMessage           string    `json:"error_message,omitempty"`
	LastUpdated            time.Time `json:"last_updated,omitempty"`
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
	MinModelFraction       float64   `json:"min_model_fraction"`
	QuotaStatus            string    `json:"quota_status,omitempty"`
	WeeklyReset            string    `json:"weekly_reset,omitempty"`
	FiveHourReset          string    `json:"five_hour_reset,omitempty"`
	LastUpdated            time.Time `json:"last_updated,omitempty"`
	IsActive               bool      `json:"is_active"`
	Eligible               bool      `json:"eligible"`
	SkipReason             string    `json:"skip_reason,omitempty"`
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

func compareCandidates(a, b Candidate, preferHighWeekly bool) bool {
	ta, tb := tierRank(a.Tier), tierRank(b.Tier)
	if ta != tb {
		return ta > tb
	}
	const eps = 1e-6
	if preferHighWeekly {
		if math.Abs(a.WeeklyFraction-b.WeeklyFraction) > eps {
			return a.WeeklyFraction > b.WeeklyFraction
		}
		if math.Abs(a.FiveHourFraction-b.FiveHourFraction) > eps {
			return a.FiveHourFraction > b.FiveHourFraction
		}
	} else {
		if math.Abs(a.FiveHourFraction-b.FiveHourFraction) > eps {
			return a.FiveHourFraction > b.FiveHourFraction
		}
		if math.Abs(a.WeeklyFraction-b.WeeklyFraction) > eps {
			return a.WeeklyFraction > b.WeeklyFraction
		}
	}
	return a.Email < b.Email
}

// BuildAccountViews builds a sorted slice of all accounts (active first, then eligible ranked, then disabled/ineligible)
// for Control Center display.
func BuildAccountViews(
	creds []vault.StoredCredential,
	quotas map[string]AccountQuota,
	health map[string]vault.TokenHealth,
	activeEmail string,
	cfg Config,
) []Candidate {
	activeNorm := strings.ToLower(strings.TrimSpace(activeEmail))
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
			cwk = q.ClaudeWeeklyFraction
			cfh = q.ClaudeFiveHourFraction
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
			QuotaStatus:            q.Status,
			WeeklyReset:            q.WeeklyReset,
			FiveHourReset:          q.FiveHourReset,
			LastUpdated:            q.LastUpdated,
			IsActive:               email == activeNorm,
			Eligible:               true,
		}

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
		case hasQ && (wk <= cfg.QuotaThreshold || fh <= cfg.QuotaThreshold):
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
		return compareCandidates(out[i], out[j], cfg.PreferHighWeekly)
	})
	return out
}

// RankCandidates returns eligible backup candidates sorted by Tier -> Weekly DESC -> 5h DESC (when PreferHighWeekly=true).
// If every enabled candidate is below QuotaThreshold, falls back to enabled non-active accounts above 2% so switches do not stall when all accounts are low.
func RankCandidates(
	creds []vault.StoredCredential,
	quotas map[string]AccountQuota,
	health map[string]vault.TokenHealth,
	activeEmail string,
	cfg Config,
) []Candidate {
	all := BuildAccountViews(creds, quotas, health, activeEmail, cfg)
	var eligible []Candidate
	var fallback []Candidate
	for _, c := range all {
		if c.Eligible {
			eligible = append(eligible, c)
		} else if c.SkipReason == "below_threshold" && c.WeeklyFraction > 0.02 && c.FiveHourFraction > 0.02 {
			c.Eligible = true
			fallback = append(fallback, c)
		}
	}
	sort.SliceStable(eligible, func(i, j int) bool {
		return compareCandidates(eligible[i], eligible[j], cfg.PreferHighWeekly)
	})
	if len(eligible) > 0 {
		return eligible
	}
	sort.SliceStable(fallback, func(i, j int) bool {
		return compareCandidates(fallback[i], fallback[j], cfg.PreferHighWeekly)
	})
	return fallback
}
