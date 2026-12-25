package switcher

import (
	"math"
	"strings"
)

// PoolWindowTotals aggregates remaining Weekly / 5h quota across active accounts of one model family pool.
// WeeklyTotalPct / FiveHourTotalPct expose cumulative summed percentages across all active accounts (e.g. 4608.0% / 4800%),
// while WeeklyPct / FiveHourPct preserve per-account average percentages (e.g. 96.0%).
type PoolWindowTotals struct {
	Accounts         int     `json:"accounts"`
	WeeklyPct        float64 `json:"weekly_pct"`
	WeeklyTotalPct   float64 `json:"weekly_total_pct"`
	WeeklyMaxPct     float64 `json:"weekly_max_pct"`
	WeeklyEquiv      float64 `json:"weekly_equiv"`
	FiveHourAccounts int     `json:"five_hour_accounts"`
	FiveHourPct      float64 `json:"five_hour_pct"`
	FiveHourTotalPct float64 `json:"five_hour_total_pct"`
	FiveHourMaxPct   float64 `json:"five_hour_max_pct"`
	FiveHourEquiv    float64 `json:"five_hour_equiv"`
}

// PoolTotals exposes aggregate remaining quota for the Gemini and Claude·GPT pools across the whole account store.
type PoolTotals struct {
	Gemini PoolWindowTotals `json:"gemini"`
	Claude PoolWindowTotals `json:"claude"`
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// ComputePoolTotals sums remaining Weekly / 5h fractions over enabled (status "on"), non-forbidden accounts.
// Gemini Weekly counts every such account, Gemini 5h skips FREE weekly-only accounts (no separate 5h bucket),
// and Claude·GPT counts only accounts that actually own a Claude pool.
// *TotalPct values are true cumulative percentages (sum(fraction) * 100, e.g. 4608.0% across 48 accounts = 4800.0% max);
// *Pct values are averages (0.1 precision); *Equiv values are "full-account equivalents" (sum of remaining fractions).
func ComputePoolTotals(views []Candidate) PoolTotals {
	var gWk, gFh, cWk, cFh float64
	var out PoolTotals
	for _, c := range views {
		if !strings.EqualFold(strings.TrimSpace(c.Status), "on") || c.IsForbidden || c.UnhydratedPlaceholder {
			continue
		}
		out.Gemini.Accounts++
		gWk += clamp01(c.WeeklyFraction)
		if !IsFreeWeeklyOnlyGemini(c.Tier, c.WeeklyFraction, c.FiveHourFraction, c.FiveHourReset) {
			out.Gemini.FiveHourAccounts++
			gFh += clamp01(c.FiveHourFraction)
		}
		if c.HasClaudeQuota {
			out.Claude.Accounts++
			out.Claude.FiveHourAccounts++
			cWk += clamp01(c.ClaudeWeeklyFraction)
			cFh += clamp01(c.ClaudeFiveHourFraction)
		}
	}
	fill := func(t *PoolWindowTotals, wk, fh float64) {
		t.WeeklyEquiv = round1(wk)
		t.FiveHourEquiv = round1(fh)
		t.WeeklyTotalPct = round1(wk * 100)
		t.WeeklyMaxPct = float64(t.Accounts * 100)
		t.FiveHourTotalPct = round1(fh * 100)
		t.FiveHourMaxPct = float64(t.FiveHourAccounts * 100)
		if t.Accounts > 0 {
			t.WeeklyPct = round1(wk / float64(t.Accounts) * 100)
		}
		if t.FiveHourAccounts > 0 {
			t.FiveHourPct = round1(fh / float64(t.FiveHourAccounts) * 100)
		}
	}
	fill(&out.Gemini, gWk, gFh)
	fill(&out.Claude, cWk, cFh)
	return out
}
