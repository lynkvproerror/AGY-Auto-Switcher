package switcher

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/vault"
)

const (
	defaultPrimeStepDelay = 900 * time.Millisecond
	autoPrimeFailCooldown = 15 * time.Minute
)

var (
	defaultGeminiPrimeModels = []string{
		"gemini-4-hydrogen-low",
		"gemini-helium-low",
		"gemini-4-neon-low",
		"gemini-4-carbon-low",
	}
	defaultClaudePrimeModels = []string{
		"claude-sonnet-5-5-low",
		"claude-sonnet-5-5-medium",
		"claude-opus-5-5-low",
	}
)

// PrimeReport summarizes a manual or automatic quota reset timer priming pass across accounts.
type PrimeReport struct {
	CheckedAccounts int      `json:"checked_accounts"`
	PrimedGemini    int      `json:"primed_gemini"`
	PrimedClaude    int      `json:"primed_claude"`
	PreWarmed5h     int      `json:"pre_warmed_5h"`
	SkippedAccounts int      `json:"skipped_accounts"`
	Errors          []string `json:"errors,omitempty"`
	DurationMs      int64    `json:"duration_ms"`
}

// PrimeAccountPool sends a 1-token micro-request to the lightest model in the specified quota pool ("gemini" | "claude")
// to anchor the server-side rolling reset checkpoint without touching Google One AI overage credits.
func (qs *QuotaStore) PrimeAccountPool(
	ctx context.Context,
	cred vault.StoredCredential,
	projectID string,
	pool string,
	refresher TokenRefresher,
) (string, error) {
	email := strings.ToLower(strings.TrimSpace(cred.Email))
	accessToken := strings.TrimSpace(cred.AccessToken)
	didRefresh := false

	tryRefresh := func() (string, error) {
		if didRefresh && accessToken != "" {
			return accessToken, nil
		}
		if refresher == nil || strings.TrimSpace(cred.RefreshToken) == "" {
			return "", fmt.Errorf("thiếu refresh_token cho %s", email)
		}
		ref, err := refresher(ctx, cred.RefreshToken)
		if err != nil {
			return "", err
		}
		didRefresh = true
		accessToken = strings.TrimSpace(ref.AccessToken)
		return accessToken, nil
	}

	if (accessToken == "" || cred.Expiry.IsZero() || time.Until(cred.Expiry) < 5*time.Minute) && refresher != nil && cred.RefreshToken != "" {
		if _, err := tryRefresh(); err != nil {
			return "", err
		}
	}
	if accessToken == "" {
		return "", fmt.Errorf("thiếu access_token cho %s", email)
	}

	proj := strings.TrimSpace(projectID)
	if proj == "" {
		proj = strings.TrimSpace(cred.ProjectID)
	}
	if proj == "" {
		proj = "aicode-consumers"
	}

	unsup := make(map[string]bool)
	if existing, ok := qs.Get(email); ok {
		for _, m := range existing.UnsupportedModels {
			for _, al := range CanonicalModelAliases(m) {
				unsup[al] = true
			}
		}
	}
	isUnsup := func(modelID string) bool {
		for _, al := range CanonicalModelAliases(modelID) {
			if unsup[al] {
				return true
			}
		}
		return false
	}

	normPool := strings.ToLower(strings.TrimSpace(pool))
	var candidates []string
	if normPool == PoolModeClaude {
		candidates = append(candidates, defaultClaudePrimeModels...)
	} else {
		candidates = append(candidates, defaultGeminiPrimeModels...)
	}

	tryModel := func(modelID string) (int, []byte, error) {
		// Omitting "enabledCreditTypes" guarantees at protocol level that CloudCode will NEVER consume paid AI overage credits.
		payload := map[string]any{
			"project":   proj,
			"model":     modelID,
			"userAgent": "antigravity",
			"request": map[string]any{
				"contents": []map[string]any{
					{
						"role":  "user",
						"parts": []map[string]any{{"text": "1"}},
					},
				},
				"generationConfig": map[string]any{
					"maxOutputTokens": 1,
				},
			},
		}
		code, body, err := qs.postCloudCode(ctx, "/v1internal:generateContent", accessToken, payload)
		if err == nil && code == http.StatusUnauthorized && !didRefresh {
			newTok, rErr := tryRefresh()
			if rErr != nil {
				return code, body, rErr
			}
			code, body, err = qs.postCloudCode(ctx, "/v1internal:generateContent", newTok, payload)
		}
		return code, body, err
	}

	maybeRecordAccountLevelForbidden := func(modelID string, errBody []byte) (error, bool) {
		stLabel, isTos, actionURL, errMsg := classifyCloudCodeForbiddenError(errBody, "")
		if !isTos && stLabel != "VerifyRequired" {
			return nil, false
		}
		tier := strings.ToUpper(strings.TrimSpace(cred.Tier))
		if existing, ok := qs.Get(email); ok {
			if strings.TrimSpace(existing.Tier) != "" {
				tier = existing.Tier
			}
			existing.Tier = firstNonEmpty(tier, "PRO")
			existing.ProjectID = firstNonEmpty(existing.ProjectID, proj)
			existing.IsForbidden = true
			existing.TosBlocked = isTos
			existing.Status = stLabel
			existing.ErrorMessage = errMsg
			if actionURL != "" {
				existing.ValidationURL = actionURL
			}
			existing.LastUpdated = time.Now().UTC()
			qs.Set(existing)
		} else {
			qs.Set(AccountQuota{
				Email:         email,
				Tier:          firstNonEmpty(tier, "PRO"),
				ProjectID:     proj,
				IsForbidden:   true,
				TosBlocked:    isTos,
				Status:        stLabel,
				ErrorMessage:  errMsg,
				ValidationURL: actionURL,
				LastUpdated:   time.Now().UTC(),
			})
		}
		return fmt.Errorf("%w: prime %s (%s) HTTP 403: %s", ErrQuotaForbidden, normPool, modelID, truncatePrimeErr(errBody)), true
	}

	var lastErr error
	tried := make(map[string]bool)
	for _, m := range candidates {
		if isUnsup(m) {
			continue
		}
		tried[m] = true
		code, body, err := tryModel(m)
		if err != nil {
			lastErr = err
			continue
		}
		if code == http.StatusOK {
			return m, nil
		}
		if code == http.StatusForbidden {
			if fErr, blocked := maybeRecordAccountLevelForbidden(m, body); blocked {
				return "", fErr
			}
		}
		if code == http.StatusUnauthorized {
			return "", fmt.Errorf("prime %s (%s) HTTP %d: %s", normPool, m, code, truncatePrimeErr(body))
		}
		lastErr = fmt.Errorf("prime %s (%s) HTTP %d: %s", normPool, m, code, truncatePrimeErr(body))
	}

	// Dynamic fallback via fetchAvailableModels when static model IDs change or are restricted in an account cohort
	dynModels := qs.discoverLightestPoolModels(ctx, accessToken, proj, normPool)
	for _, m := range dynModels {
		if tried[m] || isUnsup(m) {
			continue
		}
		tried[m] = true
		code, body, err := tryModel(m)
		if err != nil {
			lastErr = err
			continue
		}
		if code == http.StatusOK {
			return m, nil
		}
		if code == http.StatusForbidden {
			if fErr, blocked := maybeRecordAccountLevelForbidden(m, body); blocked {
				return "", fErr
			}
		}
		if code == http.StatusUnauthorized {
			return "", fmt.Errorf("prime %s (%s) HTTP %d: %s", normPool, m, code, truncatePrimeErr(body))
		}
		lastErr = fmt.Errorf("prime %s (%s) HTTP %d: %s", normPool, m, code, truncatePrimeErr(body))
	}

	if lastErr != nil {
		return "", lastErr
	}
	return "", fmt.Errorf("không tìm thấy model hợp lệ để mồi nhánh %s cho %s", normPool, email)
}

func (qs *QuotaStore) discoverLightestPoolModels(ctx context.Context, accessToken string, projectID string, pool string) []string {
	code, body, err := qs.postCloudCode(ctx, "/v1internal:fetchAvailableModels", accessToken, map[string]any{"project": projectID})
	if err != nil || code != http.StatusOK {
		return nil
	}
	type rawModelMeta struct {
		DisplayName string `json:"displayName"`
		Model       string `json:"model"`
		Disabled    bool   `json:"disabled"`
	}
	var resp struct {
		DefaultAgentModelID string                  `json:"defaultAgentModelId"`
		Models              map[string]rawModelMeta `json:"models"`
	}
	if json.Unmarshal(body, &resp) != nil || len(resp.Models) == 0 {
		return nil
	}

	classifyMeta := func(id string, meta rawModelMeta) (enabled bool, isClaude bool, isMeteredGemini bool, isLow bool, isSonnetLow bool) {
		lowID := strings.ToLower(strings.TrimSpace(id))
		if lowID == "" || meta.Disabled || strings.HasSuffix(lowID, "-disabled") {
			return false, false, false, false, false
		}
		var tokens []string
		tokens = append(tokens, lowID, strings.ToLower(strings.TrimSpace(meta.DisplayName)), strings.ToLower(strings.TrimSpace(meta.Model)))
		tokens = append(tokens, CanonicalModelAliases(id)...)
		if strings.TrimSpace(meta.Model) != "" {
			tokens = append(tokens, CanonicalModelAliases(meta.Model)...)
		}
		joined := strings.Join(tokens, " ")
		if strings.Contains(joined, "tab_") || strings.Contains(joined, "image") || strings.Contains(joined, "sonar") || strings.Contains(joined, "banana") || strings.Contains(joined, "embedding") {
			return false, false, false, false, false
		}
		hasLow := strings.HasSuffix(lowID, "-low") || strings.Contains(joined, "-low") || strings.Contains(joined, "(low)")
		if strings.Contains(joined, "claude") || strings.Contains(joined, "sonnet") || strings.Contains(joined, "opus") {
			return true, true, false, hasLow, hasLow && strings.Contains(joined, "sonnet")
		}
		if strings.Contains(joined, "flash") {
			return false, false, false, false, false
		}
		if strings.Contains(joined, "gemini") || strings.Contains(joined, "hydrogen") || strings.Contains(joined, "helium") || strings.Contains(joined, "neon") || strings.Contains(joined, "carbon") {
			return true, false, true, hasLow, false
		}
		return false, false, false, false, false
	}

	var prefTier, lowTier, otherTier []string
	for k, meta := range resp.Models {
		id := strings.TrimSpace(k)
		enabled, isClaude, isMeteredGemini, isLow, isSonnetLow := classifyMeta(id, meta)
		if !enabled {
			continue
		}
		if pool == PoolModeClaude {
			if !isClaude {
				continue
			}
			if isSonnetLow {
				prefTier = append(prefTier, id)
			} else if isLow {
				lowTier = append(lowTier, id)
			} else {
				otherTier = append(otherTier, id)
			}
		} else {
			if !isMeteredGemini {
				continue
			}
			lowJoined := strings.ToLower(id + " " + meta.DisplayName + " " + strings.Join(CanonicalModelAliases(id), " "))
			if isLow && (strings.Contains(lowJoined, "hydrogen") || strings.Contains(lowJoined, "helium")) {
				prefTier = append(prefTier, id)
			} else if isLow {
				lowTier = append(lowTier, id)
			} else {
				otherTier = append(otherTier, id)
			}
		}
	}
	sort.Strings(prefTier)
	sort.Strings(lowTier)
	sort.Strings(otherTier)
	out := append(append(prefTier, lowTier...), otherTier...)
	if pool != PoolModeClaude && strings.TrimSpace(resp.DefaultAgentModelID) != "" {
		defID := strings.TrimSpace(resp.DefaultAgentModelID)
		defMeta := resp.Models[defID]
		if en, _, isGem, _, _ := classifyMeta(defID, defMeta); en && isGem {
			out = append(out, defID)
		}
	}
	return out
}

func truncatePrimeErr(body []byte) string {
	s := strings.TrimSpace(string(body))
	if len(s) > 160 {
		return s[:160] + "..."
	}
	return s
}

func isEligibleForWeeklyPrime(q AccountQuota) bool {
	return !q.IsForbidden && !q.TosBlocked
}

func isEligibleFor5hPreWarm(q AccountQuota) bool {
	if q.IsForbidden || q.TosBlocked {
		return false
	}
	if IsFreeWeeklyOnlyGemini(q.Tier, q.WeeklyFraction, q.FiveHourFraction, q.FiveHourReset) {
		return false
	}
	tier := strings.ToUpper(strings.TrimSpace(q.Tier))
	return tier == "PRO" || tier == "PLUS" || tier == "PRO_TRIAL" || tier == "TRIAL" || tier == "ULTRA" || tier == "ENTERPRISE"
}

// RecommendedPrimeTimeout computes a dynamic upper bound for a full-pool timer priming or quota refresh pass,
// scaling linearly with stored account count (floor 3m, ceiling 12m) so 49+ account pools never time out mid-pass.
func (e *Engine) RecommendedPrimeTimeout() time.Duration {
	const (
		minTimeout = 3 * time.Minute
		maxTimeout = 12 * time.Minute
	)
	if e == nil || e.deps.Store == nil {
		return minTimeout
	}
	creds, err := e.deps.Store.ListAccountCredentials()
	if err != nil || len(creds) == 0 {
		return minTimeout
	}
	scaled := 45*time.Second + time.Duration(len(creds))*6*time.Second
	if scaled < minTimeout {
		return minTimeout
	}
	if scaled > maxTimeout {
		return maxTimeout
	}
	return scaled
}

type accountPrimePlan struct {
	cred          vault.StoredCredential
	projectID     string
	needGemini    bool
	needClaude    bool
	gemIs5hWarm   bool
	clIs5hWarm    bool
}

// TriggerAutoPrimeAsync schedules a coalesced, non-blocking background pass of PrimeUntouchedTimers
// whenever AutoPrimeTimers is enabled. Concurrent lifecycle triggers coalesce safely so any newly
// added, re-enabled, unlocked, refreshed, or promoted standby account gets primed automatically.
func (e *Engine) TriggerAutoPrimeAsync() {
	if e == nil || e.deps.Config == nil || !e.deps.Config.Get().AutoPrimeTimers {
		return
	}
	e.primeWorkerMu.Lock()
	if e.primeRunning {
		e.primeRerun = true
		e.primeWorkerMu.Unlock()
		return
	}
	e.primeRunning = true
	e.primeRerun = false
	e.primeWorkerMu.Unlock()

	go func() {
		for {
			pCtx, cancel := context.WithTimeout(context.Background(), e.RecommendedPrimeTimeout())
			_, _ = e.PrimeUntouchedTimers(pCtx, false)
			cancel()

			e.primeWorkerMu.Lock()
			if !e.primeRerun || !e.deps.Config.Get().AutoPrimeTimers {
				e.primeRunning = false
				e.primeRerun = false
				e.primeWorkerMu.Unlock()
				return
			}
			e.primeRerun = false
			e.primeWorkerMu.Unlock()
		}
	}()
}

// PrimeOptions customizes a manual or automatic quota timer priming pass.
type PrimeOptions struct {
	Manual        bool
	Pool          string // "" = follow runtime/config mode; "gemini" | "claude" | "both" = explicit pool override
	CountOverride int    // >0 overrides Config.PreWarm5hCount for Pass 2
	IncludeActive bool   // also warm the currently active Gemini / split-Claude account if its 5h clock is untouched
}

// PrimeUntouchedTimers inspects enabled PRO/ULTRA accounts and safely anchors:
//  1) All untouched 100% Weekly timers across both Gemini and Claude·GPT pools (locking the 7-day rolling window so 30-day plans yield 5 weekly cycles),
//  2) Up to Config.PreWarm5hCount top-ranked standby 5h timers per active stream (including parallel Claude·GPT in split/both/dual-auto modes).
func (e *Engine) PrimeUntouchedTimers(ctx context.Context, manual bool) (PrimeReport, error) {
	return e.PrimeTimersWithOptions(ctx, PrimeOptions{
		Manual:        manual,
		IncludeActive: true,
	})
}

// PrimeTimersWithOptions executes Weekly anchoring (Pass 1) and per-stream 5h pre-warming (Pass 2) with explicit options.
func (e *Engine) PrimeTimersWithOptions(ctx context.Context, opts PrimeOptions) (PrimeReport, error) {
	manual := opts.Manual
	start := time.Now()
	var rep PrimeReport
	if e == nil || e.deps.Store == nil || e.deps.Quotas == nil {
		return rep, nil
	}

	if manual {
		e.primeMu.Lock()
		defer e.primeMu.Unlock()
	} else {
		if !e.primeMu.TryLock() {
			return rep, nil
		}
		defer e.primeMu.Unlock()
	}

	cfg := e.deps.Config.Get()
	if !manual && !cfg.AutoPrimeTimers {
		return rep, nil
	}

	creds, err := e.deps.Store.ListAccountCredentials()
	if err != nil {
		return rep, err
	}

	makeRefresher := func(cred vault.StoredCredential) TokenRefresher {
		if e.deps.Refresher == nil {
			return nil
		}
		return func(rCtx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			acc, rErr := e.deps.Refresher(rCtx, rt)
			if rErr == nil && strings.TrimSpace(acc.AccessToken) != "" {
				_ = e.deps.Store.SaveAuthenticatedAccount(vault.AccountInput{
					Email:        cred.Email,
					AccessToken:  acc.AccessToken,
					RefreshToken: firstNonEmpty(acc.RefreshToken, cred.RefreshToken),
					ExpiresIn:    acc.ExpiresIn,
					Expiry:       acc.Expiry,
					Tier:         cred.Tier,
					ProjectID:    cred.ProjectID,
				})
				if strings.EqualFold(cred.Status, "off") {
					_ = e.deps.Store.SetAccountStatus(cred.Email, "off")
				}
			}
			return acc, rErr
		}
	}

	credByEmail := make(map[string]vault.StoredCredential, len(creds))
	plans := make(map[string]*accountPrimePlan)
	var orderedEmails []string

	ensurePlan := func(c vault.StoredCredential, proj string) *accountPrimePlan {
		em := strings.ToLower(strings.TrimSpace(c.Email))
		if p, ok := plans[em]; ok {
			if p.projectID == "" && proj != "" {
				p.projectID = proj
			}
			return p
		}
		p := &accountPrimePlan{cred: c, projectID: proj}
		plans[em] = p
		orderedEmails = append(orderedEmails, em)
		return p
	}

	// Pass 1: Weekly Anchor for ALL stored non-forbidden accounts (including status="off", FREE & unticked auto-switch tiers)
	// with 100% untouched weekly buckets so every account in the vault keeps its 7-day rolling reset checkpoint ticking
	// (while preserving status="off" so disabled accounts never rotate into chat).
	for _, c := range creds {
		if ctx.Err() != nil {
			break
		}
		em := strings.ToLower(strings.TrimSpace(c.Email))
		if em == "" {
			rep.SkippedAccounts++
			continue
		}
		credByEmail[em] = c

		q, hasQ := e.deps.Quotas.Get(em)
		if !hasQ || strings.TrimSpace(q.Tier) == "" || q.ProjectID == "" {
			qCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
			fetchedQ, fErr := e.deps.Quotas.FetchAccountQuotaNoSave(qCtx, c, makeRefresher(c))
			cancel()
			if fErr != nil {
				rep.SkippedAccounts++
				continue
			}
			q = fetchedQ
		}

		if !isEligibleForWeeklyPrime(q) {
			rep.SkippedAccounts++
			continue
		}
		rep.CheckedAccounts++

		freeWkOnly := IsFreeWeeklyOnlyGemini(q.Tier, q.WeeklyFraction, q.FiveHourFraction, q.FiveHourReset)
		suppressAutoClaudePrime := !manual && e.IsClaudeRelayActive()
		suppressAutoGeminiPrime := !manual && e.IsGeminiZeroQuotaActive()
		needGemWk := !suppressAutoGeminiPrime && q.WeeklyReset == "" && q.WeeklyFraction >= 0.999 && (freeWkOnly || q.FiveHourFraction >= 0.999)
		needClWk := !suppressAutoClaudePrime && q.HasClaudeQuota && q.ClaudeWeeklyReset == "" && q.ClaudeWeeklyFraction >= 0.999 && q.ClaudeFiveHourFraction >= 0.999

		if needGemWk || needClWk {
			p := ensurePlan(c, q.ProjectID)
			if needGemWk {
				p.needGemini = true
			}
			if needClWk {
				p.needClaude = true
			}
		}
	}

	// Pass 2: Pre-warm 5h buckets independently for Gemini and Claude·GPT streams up to targetCount slots
	activeEmail, _ := e.currentActiveContext()
	claudeActiveEmail := activeEmail
	if normalizePoolMode(cfg.QuotaPoolMode) == PoolModeSplit {
		_, pStats := e.proxyTelemetrySnapshot()
		if clSlot := strings.ToLower(strings.TrimSpace(pStats.ClaudeTargetEmail)); clSlot != "" {
			claudeActiveEmail = clSlot
		}
	}

	targetCount := cfg.PreWarm5hCount
	if opts.CountOverride > 0 {
		targetCount = opts.CountOverride
	} else if targetCount == 0 && strings.TrimSpace(opts.Pool) != "" && manual {
		targetCount = PreWarm5hAll
	}
	if targetCount > MaxPreWarm5hCount {
		targetCount = MaxPreWarm5hCount
	}

	warmGemini, warmClaude := false, false
	switch strings.ToLower(strings.TrimSpace(opts.Pool)) {
	case PoolModeBoth:
		warmGemini, warmClaude = true, true
	case PoolModeGemini:
		warmGemini = true
	case PoolModeClaude:
		warmClaude = true
	default:
		switch normalizePoolMode(cfg.QuotaPoolMode) {
		case PoolModeGemini:
			warmGemini = true
		case PoolModeClaude:
			warmClaude = true
		default:
			// In PoolModeAuto, PoolModeBoth, and PoolModeSplit, automatically keep BOTH Gemini & Claude·GPT 5h clocks
			// ticking across eligible paid accounts without requiring any manual button or IDE default model flip.
			warmGemini, warmClaude = true, true
		}
	}
	if !manual && e.IsClaudeRelayActive() {
		// When BypassQuota Co-op Relay / built-in Zero-Quota Engine is active, Anthropic Claude streams burn 0.00% quota via early SSE cut;
		// never send direct un-cut background Claude priming requests that would dent an untouched 100.0% bucket.
		warmClaude = false
	}
	if !manual && e.IsGeminiZeroQuotaActive() {
		// When Gemini Zero-Quota Engine is active, never send direct un-cut background Gemini priming requests that chip untouched 100.0% Gemini buckets.
		warmGemini = false
	}

	minPreWarmWk := math.Min(0.95, cfg.EffectiveWeeklyThreshold()+0.05)
	maybeWarmAccount5h := func(em string, pool string) {
		em = strings.ToLower(strings.TrimSpace(em))
		if em == "" {
			return
		}
		c, okCred := credByEmail[em]
		q, okQ := e.deps.Quotas.Get(em)
		if !okCred || !okQ || !isEligibleFor5hPreWarm(q) {
			return
		}
		if pool == PoolModeClaude {
			if q.HasClaudeQuota && q.ClaudeFiveHourReset == "" && q.ClaudeFiveHourFraction >= 0.999 && q.ClaudeWeeklyFraction >= minPreWarmWk {
				p := ensurePlan(c, q.ProjectID)
				if !p.needClaude {
					p.needClaude = true
					p.clIs5hWarm = true
				}
			}
			return
		}
		if q.FiveHourReset == "" && q.FiveHourFraction >= 0.999 && q.WeeklyFraction >= minPreWarmWk {
			p := ensurePlan(c, q.ProjectID)
			if !p.needGemini {
				p.needGemini = true
				p.gemIs5hWarm = true
			}
		}
	}

	if opts.IncludeActive && (targetCount > 0 || strings.TrimSpace(opts.Pool) != "") {
		if warmGemini && activeEmail != "" {
			maybeWarmAccount5h(activeEmail, PoolModeGemini)
		}
		if warmClaude && claudeActiveEmail != "" {
			maybeWarmAccount5h(claudeActiveEmail, PoolModeClaude)
		}
	}

	planPoolStandby5h := func(pool string, streamActiveEmail string) {
		if targetCount <= 0 {
			return
		}
		seen := make(map[string]bool, len(credByEmail))
		if sNorm := strings.ToLower(strings.TrimSpace(streamActiveEmail)); sNorm != "" {
			seen[sNorm] = true
		}
		inspected := 0

		// 1) Prioritize active-queue ("on" + enabled-tier) standby candidates first when targetCount is bounded
		rankCfg := cfg
		rankCfg.QuotaPoolMode = pool
		if ranked, rErr := e.rankCandidatesWithConfig(rankCfg, streamActiveEmail, pool); rErr == nil {
			for _, cand := range ranked {
				if cand.IsActive || !cand.Eligible {
					continue
				}
				em := strings.ToLower(strings.TrimSpace(cand.Email))
				if em == "" || seen[em] {
					continue
				}
				_, okCred := credByEmail[em]
				q, okQ := e.deps.Quotas.Get(em)
				if !okCred || !okQ || !isEligibleFor5hPreWarm(q) {
					continue
				}
				if pool == PoolModeClaude && !q.HasClaudeQuota {
					continue
				}
				seen[em] = true
				if inspected >= targetCount {
					break
				}
				inspected++
				maybeWarmAccount5h(em, pool)
			}
		}

		// 2) Fill remaining targetCount budget (all accounts under default PreWarm5hAll=999) across status="off"
		//    and unticked-tier paid accounts so every stored account keeps its 5h clock ticking while staying locked out of rotation.
		if inspected >= targetCount {
			return
		}
		tailEmails := make([]string, 0, len(credByEmail))
		for em := range credByEmail {
			if !seen[em] {
				tailEmails = append(tailEmails, em)
			}
		}
		sort.Strings(tailEmails)
		for _, em := range tailEmails {
			if inspected >= targetCount {
				break
			}
			q, okQ := e.deps.Quotas.Get(em)
			if !okQ || !isEligibleFor5hPreWarm(q) {
				continue
			}
			if pool == PoolModeClaude {
				if !q.HasClaudeQuota || q.ClaudeWeeklyFraction < minPreWarmWk {
					continue
				}
			} else if q.WeeklyFraction < minPreWarmWk {
				continue
			}
			seen[em] = true
			inspected++
			maybeWarmAccount5h(em, pool)
		}
	}

	if warmGemini {
		planPoolStandby5h(PoolModeGemini, activeEmail)
	}
	if warmClaude {
		planPoolStandby5h(PoolModeClaude, claudeActiveEmail)
	}

	stepDelay := e.deps.PrimeStepDelay
	if stepDelay <= 0 {
		stepDelay = defaultPrimeStepDelay
	}

	canAttemptAuto := func(email, pool string) bool {
		if manual {
			return true
		}
		key := email + "|" + pool
		e.primeCooldownMu.Lock()
		defer e.primeCooldownMu.Unlock()
		if e.lastPrimeAttempt == nil {
			e.lastPrimeAttempt = make(map[string]time.Time)
		}
		if last, ok := e.lastPrimeAttempt[key]; ok && time.Since(last) < autoPrimeFailCooldown {
			return false
		}
		e.lastPrimeAttempt[key] = time.Now()
		return true
	}

	clearCooldown := func(email, pool string) {
		e.primeCooldownMu.Lock()
		if e.lastPrimeAttempt != nil {
			delete(e.lastPrimeAttempt, email+"|"+pool)
		}
		e.primeCooldownMu.Unlock()
	}

	didAnyCall := false
	for _, em := range orderedEmails {
		if ctx.Err() != nil {
			break
		}
		p := plans[em]
		if p == nil || (!p.needGemini && !p.needClaude) {
			continue
		}

		accountPrimed := false
		if p.needGemini && canAttemptAuto(em, PoolModeGemini) {
			if didAnyCall {
				select {
				case <-ctx.Done():
					break
				case <-time.After(stepDelay):
				}
			}
			didAnyCall = true
			pCtx, cancel := context.WithTimeout(ctx, 14*time.Second)
			_, pErr := e.deps.Quotas.PrimeAccountPool(pCtx, p.cred, p.projectID, PoolModeGemini, makeRefresher(p.cred))
			cancel()
			if pErr == nil {
				rep.PrimedGemini++
				if p.gemIs5hWarm {
					rep.PreWarmed5h++
				}
				accountPrimed = true
				clearCooldown(em, PoolModeGemini)
			} else {
				rep.Errors = append(rep.Errors, fmt.Sprintf("%s (gemini): %v", em, pErr))
			}
		}

		if p.needClaude && canAttemptAuto(em, PoolModeClaude) {
			if didAnyCall {
				select {
				case <-ctx.Done():
					break
				case <-time.After(stepDelay):
				}
			}
			didAnyCall = true
			pCtx, cancel := context.WithTimeout(ctx, 14*time.Second)
			_, pErr := e.deps.Quotas.PrimeAccountPool(pCtx, p.cred, p.projectID, PoolModeClaude, makeRefresher(p.cred))
			cancel()
			if pErr == nil {
				rep.PrimedClaude++
				if p.clIs5hWarm {
					rep.PreWarmed5h++
				}
				accountPrimed = true
				clearCooldown(em, PoolModeClaude)
			} else {
				rep.Errors = append(rep.Errors, fmt.Sprintf("%s (claude): %v", em, pErr))
			}
		}

		if accountPrimed {
			// Give CloudCode quota ledger ~350ms (in production) to materialize the new resetTime before re-reading
			settle := 350 * time.Millisecond
			if e.deps.PrimeStepDelay > 0 && e.deps.PrimeStepDelay < settle {
				settle = e.deps.PrimeStepDelay
			}
			select {
			case <-ctx.Done():
			case <-time.After(settle):
			}
			latestCred := p.cred
			if freshCred, gErr := e.deps.Store.GetAccountCredential(em); gErr == nil {
				latestCred = freshCred
			}
			qCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
			_, _ = e.deps.Quotas.FetchAccountQuotaNoSave(qCtx, latestCred, makeRefresher(latestCred))
			cancel()
		}
	}

	if rep.PrimedGemini > 0 || rep.PrimedClaude > 0 {
		_ = e.deps.Quotas.SaveToDisk()
		now := time.Now()
		summary := fmt.Sprintf("⏱️ Đã mồi đồng hồ Reset: %d Gemini · %d Claude (trong đó %d bình 5h dự phòng)", rep.PrimedGemini, rep.PrimedClaude, rep.PreWarmed5h)
		e.logTimeline(now, time.Since(start), "TIMER_PRIMED", summary)
	}
	rep.DurationMs = time.Since(start).Milliseconds()
	return rep, nil
}
