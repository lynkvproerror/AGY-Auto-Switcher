package switcher

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"as-oauth-booster/internal/ccpaproxy"
	"as-oauth-booster/internal/vault"
)

// AccountQuota holds normalized remaining quota fractions, Google One AI credits, and metadata for an account.
type AccountQuota struct {
	Email                  string    `json:"email"`
	Tier                   string    `json:"tier,omitempty"`
	TierVerified           bool      `json:"-"`
	FromLiveSummaryOnly    bool      `json:"-"`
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
	SupportedModels        []string             `json:"supported_models,omitempty"`
	UnsupportedModels      []string             `json:"unsupported_models,omitempty"`
	UnsupportedModelAt     map[string]time.Time `json:"unsupported_model_at,omitempty"`
	LastUpdated            time.Time            `json:"last_updated,omitempty"`
}

// UnsupportedModelTTL bounds how long a transient backend 404 model rejection stays sticky before automatic re-trial.
const UnsupportedModelTTL = 6 * time.Hour

func cloneUnsupportedModelAt(in map[string]time.Time) map[string]time.Time {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]time.Time, len(in))
	for k, v := range in {
		if m := strings.TrimSpace(k); m != "" && !v.IsZero() {
			out[m] = v.UTC()
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func lookupUnsupportedRecordedAt(at map[string]time.Time, modelID string) (time.Time, bool) {
	if len(at) == 0 {
		return time.Time{}, false
	}
	if ts, ok := at[strings.TrimSpace(modelID)]; ok && !ts.IsZero() {
		return ts, true
	}
	for k, ts := range at {
		if !ts.IsZero() && ModelsEquivalent(k, modelID) {
			return ts, true
		}
	}
	return time.Time{}, false
}

// PruneStaleOrContradictedUnsupportedModels cleans UnsupportedModels against TTL expiry and authoritative SupportedModels:
//   - Any entry whose UnsupportedModelAt timestamp is older than UnsupportedModelTTL (6h) is pruned.
//   - Any legacy entry WITHOUT an UnsupportedModelAt timestamp that is explicitly present in SupportedModels on a
//     non-PRO_TRIAL account (e.g. historical pre-switch 404 misattribution) is immediately self-healed.
func PruneStaleOrContradictedUnsupportedModels(
	tier string,
	supported []string,
	unsupported []string,
	recordedAt map[string]time.Time,
	now time.Time,
) ([]string, map[string]time.Time) {
	if len(unsupported) == 0 {
		return nil, nil
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	isTrial := CanonicalTierGroup(tier) == TierGroupTrial
	sup := make(map[string]bool, len(supported)*2)
	for _, sm := range supported {
		for _, al := range CanonicalModelAliases(sm) {
			sup[al] = true
		}
	}
	var kept []string
	var keptAt map[string]time.Time
	for _, um := range unsupported {
		m := strings.TrimSpace(um)
		if m == "" {
			continue
		}
		ts, hasTS := lookupUnsupportedRecordedAt(recordedAt, m)
		if hasTS {
			if now.Sub(ts) >= UnsupportedModelTTL {
				continue
			}
		} else if len(sup) > 0 && !(isTrial && isBlockedOnProTrial(m)) {
			inSup := false
			for _, al := range CanonicalModelAliases(m) {
				if sup[al] {
					inSup = true
					break
				}
			}
			if inSup {
				continue
			}
		}
		dup := false
		for _, ex := range kept {
			if ModelsEquivalent(ex, m) {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		kept = append(kept, m)
		if hasTS {
			if keptAt == nil {
				keptAt = make(map[string]time.Time, len(unsupported))
			}
			keptAt[m] = ts.UTC()
		}
	}
	if len(kept) > 1 {
		sort.Strings(kept)
	}
	return kept, keptAt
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

// IsFreeWeeklyOnlyGemini reports whether an account has no separate 5-hour Gemini quota bucket (genuine FREE accounts
// never have a 5h Gemini bucket; PLUS accounts without a 5h reset whose 5h mirrors weekly are also weekly-only).
func IsFreeWeeklyOnlyGemini(tier string, wkFrac, fhFrac float64, fhReset string) bool {
	if strings.TrimSpace(fhReset) != "" {
		return false
	}
	grp := CanonicalTierGroup(tier)
	if grp == TierGroupFree {
		return true
	}
	if grp == TierGroupPlus {
		return math.Abs(fhFrac-wkFrac) <= 1e-6
	}
	return false
}

var wireSlugToPlaceholder = map[string]string{
	"gemini-4-neon-high":           "MODEL_PLACEHOLDER_M532",
	"gemini-4-neon-medium":         "MODEL_PLACEHOLDER_M533",
	"gemini-4-neon-low":            "MODEL_PLACEHOLDER_M534",
	"gemini-4-neon-xhigh":          "MODEL_PLACEHOLDER_M535",
	"gemini-4-carbon-high":         "MODEL_PLACEHOLDER_M427",
	"gemini-4-carbon-medium":       "MODEL_PLACEHOLDER_M437",
	"gemini-4-carbon-low":          "MODEL_PLACEHOLDER_M438",
	"gemini-helium-high":           "MODEL_PLACEHOLDER_M556",
	"gemini-helium-medium":         "MODEL_PLACEHOLDER_M557",
	"gemini-helium-low":            "MODEL_PLACEHOLDER_M558",
	"gemini-helium-xhigh":          "MODEL_PLACEHOLDER_M559",
	"gemini-4-hydrogen-high":       "MODEL_PLACEHOLDER_M525",
	"gemini-4-hydrogen-medium":     "MODEL_PLACEHOLDER_M526",
	"gemini-4-hydrogen-low":        "MODEL_PLACEHOLDER_M527",
	"gemini-4-hydrogen-xhigh":      "MODEL_PLACEHOLDER_M528",
	"gemini-pro-orchestrator-neon": "MODEL_PLACEHOLDER_M537",
	"gemini-pro-orchestrator":      "MODEL_PLACEHOLDER_M667",
	"claude-opus-5-5-low":          "MODEL_PLACEHOLDER_M400",
	"claude-opus-5-5-medium":       "MODEL_PLACEHOLDER_M401",
	"claude-opus-5-5-high":         "MODEL_PLACEHOLDER_M402",
	"claude-sonnet-5-5-low":        "MODEL_PLACEHOLDER_M403",
	"claude-sonnet-5-5-medium":     "MODEL_PLACEHOLDER_M404",
	"claude-sonnet-5-5-high":       "MODEL_PLACEHOLDER_M405",
}

var (
	dynamicModelMu          sync.RWMutex
	dynamicSlugToEnum       = map[string]string{}
	dynamicEnumToSlug       = map[string]string{}
	dynamicModelPoolByToken = map[string]string{}
)

// RegisterDynamicModelMetadata records live wireSlug <-> internal placeholder and model-pool metadata discovered from
// language_server.exe GetUserStatus so newly shipped Claude/GPT/Gemini placeholders are classified accurately at runtime.
func RegisterDynamicModelMetadata(wireSlug string, placeholderEnum string, labelOrPoolHint string) {
	slug := strings.ToLower(strings.TrimSpace(wireSlug))
	slug = strings.TrimSuffix(slug, "-disabled")
	ph := strings.TrimSpace(placeholderEnum)
	phLow := strings.ToLower(ph)
	hint := strings.ToLower(strings.TrimSpace(labelOrPoolHint))

	pool := ""
	switch {
	case hint == PoolModeClaude || hint == PoolModeGemini:
		pool = hint
	case strings.Contains(hint+" "+slug+" "+phLow, "claude") ||
		strings.Contains(hint+" "+slug+" "+phLow, "sonnet") ||
		strings.Contains(hint+" "+slug+" "+phLow, "opus") ||
		strings.Contains(hint+" "+slug+" "+phLow, "haiku") ||
		strings.Contains(hint+" "+slug+" "+phLow, "gpt") ||
		strings.Contains(hint+" "+slug+" "+phLow, "o1-") ||
		strings.Contains(hint+" "+slug+" "+phLow, "o3-") ||
		strings.Contains(hint+" "+slug+" "+phLow, "o4-") ||
		strings.Contains(hint+" "+slug+" "+phLow, "3p") ||
		strings.Contains(hint+" "+slug+" "+phLow, "anthropic") ||
		strings.Contains(hint+" "+slug+" "+phLow, "openai"):
		pool = PoolModeClaude
	case strings.Contains(hint+" "+slug+" "+phLow, "gemini") ||
		strings.Contains(hint+" "+slug+" "+phLow, "orchestrator"):
		pool = PoolModeGemini
	}

	dynamicModelMu.Lock()
	if slug != "" && ph != "" {
		dynamicSlugToEnum[slug] = ph
		dynamicEnumToSlug[phLow] = slug
	}
	if pool != "" {
		if slug != "" {
			dynamicModelPoolByToken[slug] = pool
		}
		if phLow != "" {
			dynamicModelPoolByToken[phLow] = pool
		}
	}
	dynamicModelMu.Unlock()
	ccpaproxy.RegisterDynamicModelAlias(wireSlug, placeholderEnum, labelOrPoolHint)
}

// LookupDynamicModelPool returns any dynamically learned model pool ("gemini" | "claude") for modelID or "".
func LookupDynamicModelPool(modelID string) string {
	raw := strings.ToLower(strings.TrimSpace(modelID))
	if raw == "" {
		return ""
	}
	dynamicModelMu.RLock()
	p := dynamicModelPoolByToken[raw]
	if p == "" {
		if ph, ok := dynamicSlugToEnum[raw]; ok {
			p = dynamicModelPoolByToken[strings.ToLower(ph)]
		} else if sl, ok := dynamicEnumToSlug[raw]; ok {
			p = dynamicModelPoolByToken[sl]
		}
	}
	dynamicModelMu.RUnlock()
	return p
}

// CanonicalModelAliases returns normalized lowercase lookup tokens for a model identifier, expanding known
// Antigravity wire slugs ("gemini-4-carbon-high") and internal enum placeholders ("MODEL_PLACEHOLDER_M427")
// bidirectionally so SupportedModels, UnsupportedModels, and pre-generation validation match across formats.
func CanonicalModelAliases(modelID string) []string {
	raw := strings.TrimSpace(modelID)
	if raw == "" {
		return nil
	}
	low := strings.ToLower(raw)
	out := []string{low}
	appendUnique := func(tok string) {
		t := strings.ToLower(strings.TrimSpace(tok))
		if t == "" {
			return
		}
		for _, ex := range out {
			if ex == t {
				return
			}
		}
		out = append(out, t)
	}
	if ph, ok := wireSlugToPlaceholder[low]; ok {
		appendUnique(ph)
	} else {
		for slug, ph := range wireSlugToPlaceholder {
			if strings.EqualFold(ph, raw) {
				appendUnique(slug)
				break
			}
		}
	}
	dynamicModelMu.RLock()
	if ph, ok := dynamicSlugToEnum[low]; ok {
		appendUnique(ph)
	}
	if sl, ok := dynamicEnumToSlug[low]; ok {
		appendUnique(sl)
	}
	dynamicModelMu.RUnlock()
	return out
}

// ModelsEquivalent reports whether two model identifiers refer to the same model (matching case-insensitively
// or via bidirectional wire-slug <-> MODEL_PLACEHOLDER_M* equivalence).
func ModelsEquivalent(a string, b string) bool {
	aliasesA := CanonicalModelAliases(a)
	if len(aliasesA) == 0 {
		return false
	}
	aliasesB := CanonicalModelAliases(b)
	for _, xa := range aliasesA {
		for _, xb := range aliasesB {
			if xa == xb {
				return true
			}
		}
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
	tierGrp := CanonicalTierGroup(q.Tier)
	isTrial := tierGrp == TierGroupTrial
	isFreeStarter := (tierGrp == TierGroupFree || tierGrp == TierGroupPlus) && !q.HasClaudeQuota
	activeUnsup, _ := PruneStaleOrContradictedUnsupportedModels(q.Tier, q.SupportedModels, q.UnsupportedModels, q.UnsupportedModelAt, time.Now().UTC())
	unsup := make(map[string]bool, len(activeUnsup)*2)
	for _, m := range activeUnsup {
		for _, al := range CanonicalModelAliases(m) {
			unsup[al] = true
		}
	}
	sup := make(map[string]bool, len(q.SupportedModels)*2)
	for _, m := range q.SupportedModels {
		for _, al := range CanonicalModelAliases(m) {
			sup[al] = true
		}
	}
	for _, req := range required {
		r := strings.TrimSpace(req)
		if r == "" {
			continue
		}
		if (isTrial || (isFreeStarter && len(sup) == 0)) && isBlockedOnProTrial(r) {
			return false
		}
		reqAliases := CanonicalModelAliases(r)
		for _, al := range reqAliases {
			if unsup[al] {
				return false
			}
		}
		if len(sup) > 0 {
			matchedSup := false
			for _, al := range reqAliases {
				if sup[al] {
					matchedSup = true
					break
				}
			}
			if !matchedSup {
				return false
			}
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
	TosBlocked             bool      `json:"tos_blocked,omitempty"`
	UnhydratedPlaceholder  bool      `json:"unhydrated_placeholder,omitempty"`
	SkipReason             string    `json:"skip_reason,omitempty"`
	ErrorMessage           string    `json:"error_message,omitempty"`
	ValidationURL          string    `json:"validation_url,omitempty"`
	runwayTier             int
}

// IsTosRestrictedCandidate reports whether cand represents an account restricted by Google Antigravity ToS.
func IsTosRestrictedCandidate(c Candidate) bool {
	return c.TosBlocked || strings.EqualFold(strings.TrimSpace(c.QuotaStatus), "TosRestricted") || c.SkipReason == "tos_restricted"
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
	case PoolModeSplit:
		// Primary (IDE-bound) slot is ranked by Gemini quota; Claude·GPT steps rotate on their own proxy slot.
		return PoolModeGemini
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
	switch CanonicalTierGroup(tier) {
	case TierGroupUltra:
		if preferUltra {
			return 5
		}
		return 4
	case TierGroupPro:
		return 4
	case TierGroupPlus:
		return 3
	case TierGroupTrial:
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
	burnPerDay     float64
	score          float64
	runwayTier     int
	survivalMargin float64
	hint           string
}

func computeSinglePoolSmartMetrics(wk, fh float64, wkReset, fhReset string, weeklyOnly bool, cfg Config, now time.Time) singlePoolSmartMetrics {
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
	if !weeklyOnly {
		if tFh, ok := ParseResetTimestamp(fhReset); ok {
			hrsFh = tFh.Sub(now).Hours()
		}
	}

	wkBase := cfg.EffectiveWeeklyThreshold()
	fhBase := cfg.EffectiveFiveHourThreshold()
	if weeklyOnly {
		fhBase = wkBase
	}
	ultWkFloor := wkBase
	ultFhFloor := fhBase
	if cfg.LastMileDrain {
		if wkBase < 0.10 {
			ultWkFloor = math.Min(wkBase, math.Max(0.01, wkBase*0.4))
		} else {
			ultWkFloor = math.Min(wkBase, 0.06)
		}
		if weeklyOnly {
			ultFhFloor = ultWkFloor
		} else {
			ultFhFloor = math.Min(fhBase, 0.06)
		}
	}

	rawBurnPerDay := (wk * 100.0) / (hrsWk / 24.0)
	roundedBurn := math.Round(rawBurnPerDay*10) / 10

	usableWk := math.Max(0, wk-ultWkFloor)
	usableBurnPerDay := (usableWk * 100.0) / (hrsWk / 24.0)

	bottleneck := math.Min(wk, fh)
	lastMileWkMin := 0.12
	if wkBase < 0.10 {
		lastMileWkMin = math.Max(0.02, ultWkFloor+0.01)
	}
	lastMileFhMin := math.Min(fhBase, 0.12)
	if weeklyOnly {
		lastMileFhMin = lastMileWkMin
	}
	isLastMileWk := cfg.LastMileDrain && hasOpenWk && hrsWk > 0 && hrsWk <= 6.0 && wk >= lastMileWkMin && fh >= lastMileFhMin
	isLastMile5h := !weeklyOnly && cfg.LastMileDrain && hrsFh > 0 && hrsFh <= 0.75 && wk >= math.Max(wkBase+0.15, 0.35) && fh >= math.Max(0.03, ultFhFloor+0.01)

	wkExit := wkBase
	if isLastMileWk {
		wkExit = ultWkFloor
	}
	fhExit := fhBase
	if weeklyOnly {
		fhExit = wkExit
	} else if isLastMileWk || isLastMile5h {
		fhExit = ultFhFloor
	}

	wkRunway := wk - wkExit
	fhRunway := fh - fhExit
	minReqWkRunway := math.Min(0.12, math.Max(0.03, wkExit*0.6))
	if isLastMileWk && minReqWkRunway > 0.06 {
		minReqWkRunway = 0.06
	}
	minReqFhRunway := 0.12
	if isLastMileWk || isLastMile5h {
		minReqFhRunway = 0.06
	}
	wkConstrained := wkRunway < minReqWkRunway-1e-6
	fhConstrained := !weeklyOnly && fhRunway < minReqFhRunway-1e-6
	runwayTier := 1
	if wkConstrained || fhConstrained {
		runwayTier = 0
	}

	entryWkFloor := math.Min(0.50, math.Max(wkBase+minReqWkRunway, wkBase*1.6))
	entryScale := math.Max(entryWkFloor, 0.32)
	score := usableBurnPerDay * (0.85 + 0.15*fh)
	if !hasOpenWk && wk >= 0.999 {
		// Gently conserve pristine 100% accounts whose 7-day timer hasn't started yet
		score *= 0.92
	}
	has5hHarvest := hrsFh > 0 && hrsFh <= 1.0 && runwayTier == 1 && wk >= entryWkFloor
	if has5hHarvest {
		score += 10.0 * (1.0 - hrsFh/1.0)
	}
	if isLastMileWk {
		score += 35.0 + 40.0*math.Max(0, bottleneck-ultWkFloor)
	}
	var survivalMargin float64
	if wkRunway > 0 && fhRunway > 0 {
		survivalMargin = math.Min(wkRunway, fhRunway)
	} else {
		survivalMargin = math.Min(wk-0.01, fh-0.02)
	}
	if runwayTier == 0 {
		effCap := math.Max(0.005, survivalMargin)
		score *= effCap / entryScale
	}

	var hint string
	switch {
	case isLastMileWk:
		hint = "🔥 Vét tuần <6h"
	case has5hHarvest:
		hint = fmt.Sprintf("⚡ Vét 5h · %.0f%%/ngày", roundedBurn)
	case runwayTier == 0 && fhConstrained && (!wkConstrained || fhRunway < wkRunway) && fh > 0:
		hint = fmt.Sprintf("⏳ Hồi 5h · %.0f%%/ngày", roundedBurn)
	case runwayTier == 0 && wk > 0:
		hint = fmt.Sprintf("⏳ Sát ngưỡng Tuần · %.0f%%/ngày", roundedBurn)
	case !hasOpenWk && wk >= 0.999:
		hint = "🛡️ Chưa khui tuần"
	case roundedBurn >= 15.5:
		hint = fmt.Sprintf("🔥 %.1f%%/ngày", roundedBurn)
	default:
		hint = fmt.Sprintf("%.1f%%/ngày", roundedBurn)
	}

	return singlePoolSmartMetrics{
		burnPerDay:     roundedBurn,
		score:          math.Round(score*100) / 100,
		runwayTier:     runwayTier,
		survivalMargin: survivalMargin,
		hint:           hint,
	}
}

func computeSmartMetricsAt(c *Candidate, pool string, cfg Config, now time.Time) {
	gemWeeklyOnly := IsFreeWeeklyOnlyGemini(c.Tier, c.WeeklyFraction, c.FiveHourFraction, c.FiveHourReset)
	switch pool {
	case PoolModeClaude:
		m := computeSinglePoolSmartMetrics(c.ClaudeWeeklyFraction, c.ClaudeFiveHourFraction, c.ClaudeWeeklyReset, c.ClaudeFiveHourReset, false, cfg, now)
		c.BurnRatePctPerDay = m.burnPerDay
		c.SmartScore = m.score
		c.runwayTier = m.runwayTier
		c.PriorityHint = m.hint
	case PoolModeBoth:
		mGem := computeSinglePoolSmartMetrics(c.WeeklyFraction, c.FiveHourFraction, c.WeeklyReset, c.FiveHourReset, gemWeeklyOnly, cfg, now)
		mCld := computeSinglePoolSmartMetrics(c.ClaudeWeeklyFraction, c.ClaudeFiveHourFraction, c.ClaudeWeeklyReset, c.ClaudeFiveHourReset, false, cfg, now)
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
			// When constrained in runwayTier 0, window survival margin across both pools governs survival
			minSurvival := math.Min(mGem.survivalMargin, mCld.survivalMargin)
			wkBase := cfg.EffectiveWeeklyThreshold()
			minReqWk := math.Min(0.12, math.Max(0.03, wkBase*0.6))
			entryScale := math.Max(math.Min(0.50, math.Max(wkBase+minReqWk, wkBase*1.6)), 0.32)
			maxBurn := math.Max(mGem.burnPerDay, mCld.burnPerDay)
			chosen.burnPerDay = maxBurn
			chosen.score = math.Round((maxBurn*(math.Max(0.005, minSurvival)/entryScale))*100) / 100
			if mCld.survivalMargin < mGem.survivalMargin {
				chosen.hint = mCld.hint
			}
		}
		c.BurnRatePctPerDay = chosen.burnPerDay
		c.SmartScore = chosen.score
		c.PriorityHint = chosen.hint
	default:
		m := computeSinglePoolSmartMetrics(c.WeeklyFraction, c.FiveHourFraction, c.WeeklyReset, c.FiveHourReset, gemWeeklyOnly, cfg, now)
		c.BurnRatePctPerDay = m.burnPerDay
		c.SmartScore = m.score
		c.runwayTier = m.runwayTier
		c.PriorityHint = m.hint
	}
}

func isCandidateLastMileEligible(c Candidate, pool string, cfg Config, now time.Time) bool {
	wkBase := cfg.EffectiveWeeklyThreshold()
	fhBase := cfg.EffectiveFiveHourThreshold()
	ultWkFloor := math.Min(wkBase, 0.06)
	if wkBase < 0.10 {
		ultWkFloor = math.Min(wkBase, math.Max(0.01, wkBase*0.4))
	}
	lastMileWkMin := 0.12
	if wkBase < 0.10 {
		lastMileWkMin = math.Max(0.02, ultWkFloor+0.01)
	}
	lastMileFhMin := math.Min(fhBase, 0.12)
	gemFhMin := lastMileFhMin
	if IsFreeWeeklyOnlyGemini(c.Tier, c.WeeklyFraction, c.FiveHourFraction, c.FiveHourReset) {
		gemFhMin = lastMileWkMin
	}
	check := func(wk, fh, fhMin float64, wkReset string) bool {
		if wk < lastMileWkMin || fh < fhMin {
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
		return check(c.ClaudeWeeklyFraction, c.ClaudeFiveHourFraction, lastMileFhMin, c.ClaudeWeeklyReset)
	case PoolModeBoth:
		return (check(c.WeeklyFraction, c.FiveHourFraction, gemFhMin, c.WeeklyReset) ||
			check(c.ClaudeWeeklyFraction, c.ClaudeFiveHourFraction, lastMileFhMin, c.ClaudeWeeklyReset)) &&
			c.WeeklyFraction >= lastMileWkMin && c.FiveHourFraction >= gemFhMin &&
			c.ClaudeWeeklyFraction >= lastMileWkMin && c.ClaudeFiveHourFraction >= lastMileFhMin
	default:
		return check(c.WeeklyFraction, c.FiveHourFraction, gemFhMin, c.WeeklyReset)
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

func isBelowPoolWindowThresholds(wk, fh, cwk, cfh, wkThr, gemFhThr, cldFhThr float64, pool string) bool {
	switch pool {
	case PoolModeClaude:
		return cwk <= wkThr || cfh <= cldFhThr
	case PoolModeBoth:
		return wk <= wkThr || fh <= gemFhThr || cwk <= wkThr || cfh <= cldFhThr
	default:
		return wk <= wkThr || fh <= gemFhThr
	}
}

func isAboveFallbackFloor(c Candidate, pool string) bool {
	const (
		wkFloor = 0.01
		fhFloor = 0.02
	)
	gemFhFloor := fhFloor
	if IsFreeWeeklyOnlyGemini(c.Tier, c.WeeklyFraction, c.FiveHourFraction, c.FiveHourReset) {
		gemFhFloor = wkFloor
	}
	switch pool {
	case PoolModeClaude:
		return c.ClaudeWeeklyFraction > wkFloor && c.ClaudeFiveHourFraction > fhFloor
	case PoolModeBoth:
		return c.WeeklyFraction > wkFloor && c.FiveHourFraction > gemFhFloor &&
			c.ClaudeWeeklyFraction > wkFloor && c.ClaudeFiveHourFraction > fhFloor
	default:
		return c.WeeklyFraction > wkFloor && c.FiveHourFraction > gemFhFloor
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
		// Always prioritize live Cloud Code tier (q.Tier) over stale stored tier so PRO->FREE downgrades take effect instantaneously!
		if hasQ && strings.TrimSpace(q.Tier) != "" {
			tier = strings.ToUpper(strings.TrimSpace(q.Tier))
		}
		if tier == "" {
			tier = "PRO"
		}

		tierGrp := CanonicalTierGroup(tier)
		wk := 0.50
		fh := 0.50
		cwk := 1.0
		cfh := 1.0
		minMod := 0.50
		if tierGrp == TierGroupFree || tierGrp == TierGroupPlus || tierGrp == TierGroupTrial {
			cwk = 0.0
			cfh = 0.0
		}
		if hasQ {
			wk = q.WeeklyFraction
			fh = q.FiveHourFraction
			if IsFreeWeeklyOnlyGemini(tier, wk, fh, q.FiveHourReset) {
				fh = wk
			}
			if q.HasClaudeQuota || q.ClaudeWeeklyFraction > 0 || q.ClaudeFiveHourFraction > 0 || q.ClaudeWeeklyReset != "" || q.ClaudeFiveHourReset != "" {
				cwk = q.ClaudeWeeklyFraction
				cfh = q.ClaudeFiveHourFraction
			} else if tierGrp == TierGroupFree || tierGrp == TierGroupPlus || tierGrp == TierGroupTrial {
				cwk = 0.0
				cfh = 0.0
			}
			minMod = q.MinModelFraction
			if minMod <= 0 && (wk > 0 || fh > 0) {
				minMod = math.Min(wk, fh)
			}
		}

		isTos := q.TosBlocked || strings.EqualFold(strings.TrimSpace(q.Status), "TosRestricted")
		qStatus := q.Status
		if isTos {
			qStatus = "TosRestricted"
		} else if q.IsForbidden && strings.TrimSpace(qStatus) == "" {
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
			IsForbidden:            q.IsForbidden || isTos,
			TosBlocked:             isTos,
			UnhydratedPlaceholder:  !hasQ,
			ErrorMessage:           q.ErrorMessage,
			ValidationURL:          q.ValidationURL,
		}

		computeSmartMetricsAt(&cand, pool, cfg, now)
		if hasQ && q.FromLiveSummaryOnly && strings.HasPrefix(cand.PriorityHint, "⏳ Hồi 5h") {
			cand.PriorityHint = strings.Replace(cand.PriorityHint, "⏳ Hồi 5h", "⏳ Chờ tách bình", 1)
		}

		evalWkThr := cfg.EffectiveWeeklyThreshold()
		evalFhThr := cfg.EffectiveFiveHourThreshold()
		if hasQ && q.FromLiveSummaryOnly && cfg.WeeklyQuotaThreshold > 0 {
			minThr := math.Min(evalWkThr, evalFhThr)
			evalWkThr, evalFhThr = minThr, minThr
		}
		evalGemFhThr := evalFhThr
		if hasQ && IsFreeWeeklyOnlyGemini(tier, wk, fh, q.FiveHourReset) {
			evalGemFhThr = evalWkThr
		}
		belowWindowThr := hasQ && isBelowPoolWindowThresholds(wk, fh, cwk, cfh, evalWkThr, evalGemFhThr, evalFhThr, pool)

		switch {
		case cand.IsActive:
			cand.Eligible = false
			cand.SkipReason = "active"
		case isTos:
			cand.Eligible = false
			cand.SkipReason = "tos_restricted"
		case st != "on":
			cand.Eligible = false
			cand.SkipReason = "disabled"
		case q.IsForbidden:
			cand.Eligible = false
			if q.Status == "VerifyRequired" {
				cand.SkipReason = "verify_required"
			} else {
				cand.SkipReason = "forbidden_or_tos"
			}
		case health != nil && health[email].Status == vault.HealthRevoked:
			cand.Eligible = false
			cand.SkipReason = "token_revoked"
		case !cfg.IsTierEnabled(tier):
			cand.Eligible = false
			cand.SkipReason = "tier_disabled"
		case (tierGrp == TierGroupTrial || tierGrp == TierGroupPlus || tierGrp == TierGroupFree) && !cand.HasClaudeQuota && (pool == PoolModeClaude || pool == PoolModeBoth):
			cand.Eligible = false
			if tierGrp == TierGroupFree || tierGrp == TierGroupPlus {
				cand.SkipReason = "no_claude_on_free"
			} else {
				cand.SkipReason = "no_claude_on_trial"
			}
		case belowWindowThr && !(cfg.LastMileDrain && !q.FromLiveSummaryOnly && isCandidateLastMileEligible(cand, pool, cfg, now)):
			cand.Eligible = false
			cand.SkipReason = "below_threshold"
		}

		out = append(out, cand)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].IsActive != out[j].IsActive {
			return out[i].IsActive
		}
		tosI, tosJ := IsTosRestrictedCandidate(out[i]), IsTosRestrictedCandidate(out[j])
		if tosI != tosJ {
			// Always push ToS-restricted accounts to the absolute bottom of the entire table (even below status="off" disabled accounts).
			return !tosI
		}
		if out[i].Eligible != out[j].Eligible {
			return out[i].Eligible
		}
		if tosI && tosJ {
			return out[i].Email < out[j].Email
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
	// When PreferUltra ("Ưu tiên gói Ultra: Dùng hết gói Ultra trước khi chuyển sang gói Pro") is active with
	// AllowUltra=true and AllowPro=false, automatically unlock PRO backup accounts once zero ULTRA accounts remain
	// above threshold so the session seamlessly steps down from exhausted ULTRA to healthy PRO instead of stalling!
	if len(eligible) == 0 && cfg.PreferUltra && cfg.IsTierEnabled(TierGroupUltra) && !cfg.IsTierEnabled(TierGroupPro) {
		proFallbackCfg := cfg
		proFallbackCfg.AllowPro = true
		proViews := BuildAccountViewsForPool(creds, quotas, health, activeEmail, proFallbackCfg, activeModelPool)
		for _, c := range proViews {
			if CanonicalTierGroup(c.Tier) != TierGroupPro {
				continue
			}
			if c.Eligible {
				eligible = append(eligible, c)
			} else if c.SkipReason == "below_threshold" && isAboveFallbackFloor(c, pool) {
				c.Eligible = true
				fallback = append(fallback, c)
			}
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
