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
			unsup[strings.TrimSpace(m)] = true
		}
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

	var lastErr error
	tried := make(map[string]bool)
	for _, m := range candidates {
		if unsup[m] {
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
		if code == http.StatusNotFound || code == http.StatusBadRequest {
			lastErr = fmt.Errorf("model %s HTTP %d", m, code)
			continue
		}
		return "", fmt.Errorf("prime %s (%s) HTTP %d: %s", normPool, m, code, truncatePrimeErr(body))
	}

	// Dynamic fallback via fetchAvailableModels when static model IDs change in future Antigravity releases
	dynModels := qs.discoverLightestPoolModels(ctx, accessToken, proj, normPool)
	for _, m := range dynModels {
		if tried[m] || unsup[m] {
			continue
		}
		code, body, err := tryModel(m)
		if err != nil {
			lastErr = err
			continue
		}
		if code == http.StatusOK {
			return m, nil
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
	var resp struct {
		DefaultAgentModelID string         `json:"defaultAgentModelId"`
		Models              map[string]any `json:"models"`
	}
	if json.Unmarshal(body, &resp) != nil || len(resp.Models) == 0 {
		return nil
	}

	var lowTier, otherTier []string
	for k := range resp.Models {
		id := strings.TrimSpace(k)
		low := strings.ToLower(id)
		if low == "" || strings.Contains(low, "tab_") || strings.Contains(low, "image") || strings.Contains(low, "sonar") {
			continue
		}
		if pool == PoolModeClaude {
			if !strings.Contains(low, "claude") {
				continue
			}
			if strings.Contains(low, "sonnet") && strings.Contains(low, "low") {
				lowTier = append([]string{id}, lowTier...)
			} else if strings.Contains(low, "low") {
				lowTier = append(lowTier, id)
			} else {
				otherTier = append(otherTier, id)
			}
		} else {
			// Metered Gemini agent pool excludes Flash / Flash Lite models
			if !strings.Contains(low, "gemini") || strings.Contains(low, "flash") {
				continue
			}
			if strings.HasSuffix(low, "-low") {
				lowTier = append(lowTier, id)
			} else {
				otherTier = append(otherTier, id)
			}
		}
	}
	sort.Strings(lowTier)
	sort.Strings(otherTier)
	out := append(lowTier, otherTier...)
	if pool != PoolModeClaude && resp.DefaultAgentModelID != "" && strings.Contains(strings.ToLower(resp.DefaultAgentModelID), "gemini") {
		out = append(out, resp.DefaultAgentModelID)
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

func isPaidEligibleForPrime(q AccountQuota) bool {
	if q.IsForbidden || q.TosBlocked {
		return false
	}
	tier := strings.ToUpper(strings.TrimSpace(q.Tier))
	return tier == "PRO" || tier == "PRO_TRIAL" || tier == "ULTRA"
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
			pCtx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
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

// PrimeUntouchedTimers inspects enabled PRO/ULTRA accounts and safely anchors:
//  1) All untouched 100% Weekly timers across both Gemini and Claude·GPT pools (locking the 7-day rolling window so 30-day plans yield 5 weekly cycles),
//  2) Up to Config.PreWarm5hCount top-ranked standby 5h timers when Antigravity is running (enabling Double-Tap 5h throughput without touching idle tail accounts).
func (e *Engine) PrimeUntouchedTimers(ctx context.Context, manual bool) (PrimeReport, error) {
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

	// Pass 1: Weekly Anchor for ALL enabled ("on") PRO / ULTRA accounts with 100% untouched weekly buckets
	for _, c := range creds {
		if ctx.Err() != nil {
			break
		}
		em := strings.ToLower(strings.TrimSpace(c.Email))
		if em == "" || !strings.EqualFold(c.Status, "on") {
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

		if !isPaidEligibleForPrime(q) || !cfg.IsTierEnabled(q.Tier) {
			rep.SkippedAccounts++
			continue
		}
		rep.CheckedAccounts++

		needGemWk := q.WeeklyReset == "" && q.WeeklyFraction >= 0.999 && q.FiveHourFraction >= 0.999
		needClWk := q.HasClaudeQuota && q.ClaudeWeeklyReset == "" && q.ClaudeWeeklyFraction >= 0.999 && q.ClaudeFiveHourFraction >= 0.999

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

	// Pass 2: Pre-warm 5h bucket ONLY for the top PreWarm5hCount ranked standby PRO/ULTRA candidates while IDE session is active
	activeEmail, activePool := e.currentActiveContext()
	if cfg.PreWarm5hCount > 0 && activeEmail != "" {
		effPool := ResolveEffectivePool(cfg.QuotaPoolMode, activePool)
		ranked, rErr := e.rankCandidates(activeEmail, activePool)
		if rErr == nil && len(ranked) > 0 {
			inspected := 0
			for _, cand := range ranked {
				if cand.IsActive || !cand.Eligible {
					continue
				}
				em := strings.ToLower(strings.TrimSpace(cand.Email))
				c, okCred := credByEmail[em]
				q, okQ := e.deps.Quotas.Get(em)
				if !okCred || !okQ || !isPaidEligibleForPrime(q) || !cfg.IsTierEnabled(q.Tier) {
					continue
				}
				// Only inspect the literal top PreWarm5hCount standby slots at the head of the queue!
				if inspected >= cfg.PreWarm5hCount {
					break
				}
				inspected++

				minPreWarmWk := math.Min(0.95, cfg.EffectiveWeeklyThreshold()+0.05)
				if effPool == PoolModeGemini || effPool == PoolModeBoth {
					if q.FiveHourReset == "" && q.FiveHourFraction >= 0.999 && q.WeeklyFraction >= minPreWarmWk {
						p := ensurePlan(c, q.ProjectID)
						if !p.needGemini {
							p.needGemini = true
							p.gemIs5hWarm = true
						}
					}
				}
				if effPool == PoolModeClaude || effPool == PoolModeBoth {
					if q.HasClaudeQuota && q.ClaudeFiveHourReset == "" && q.ClaudeFiveHourFraction >= 0.999 && q.ClaudeWeeklyFraction >= minPreWarmWk {
						p := ensurePlan(c, q.ProjectID)
						if !p.needClaude {
							p.needClaude = true
							p.clIs5hWarm = true
						}
					}
				}
			}
		}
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
