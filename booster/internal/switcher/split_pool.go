package switcher

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"as-oauth-booster/internal/ccpaproxy"
	"as-oauth-booster/internal/vault"
)

const (
	splitReasonNoClaude        = "split_no_claude"
	splitReasonClaudeThreshold = "split_claude_threshold"
	splitReasonTierDisabled    = "split_tier_disabled"

	// poolActivityWindow is how recently a model family must have served a generation step to count as "in use".
	poolActivityWindow = 10 * time.Minute
)

// SplitPrimaryTriggerAllowed reports whether the primary (IDE-bound) slot may be auto-switched for its pool quota.
// In split mode the primary slot only serves Gemini traffic, so Gemini-quota triggers are suppressed unless Gemini
// steps ran recently (or the live session is quota-stalled). Every other pool mode is unaffected.
func SplitPrimaryTriggerAllowed(poolMode string, geminiRecent bool, quotaStalled bool) bool {
	if normalizePoolMode(poolMode) != PoolModeSplit {
		return true
	}
	return geminiRecent || quotaStalled
}

// SplitPrimaryZeroLockoutTriggerAllowed extends SplitPrimaryTriggerAllowed for the idle 0%-Gemini IDE lockout case:
// when the session is IDLE (!gateBusy), the IDE's active model pool is Gemini, the primary account's hydrated Gemini
// bucket is strictly 0% (which causes Antigravity's native UI to block sending messages before any request reaches
// ccpaproxy), AND at least one positive-quota Gemini backup account exists, WatchLoop is permitted to switch the
// primary account onto that healthy Gemini backup while anchoring the old primary's Claude quota into PoolClaude.
func SplitPrimaryZeroLockoutTriggerAllowed(
	poolMode string,
	geminiRecent bool,
	quotaStalled bool,
	gateBusy bool,
	activeModelPool string,
	activeQuota AccountQuota,
	hasQuota bool,
	hasPositiveGeminiBackup bool,
) bool {
	if SplitPrimaryTriggerAllowed(poolMode, geminiRecent, quotaStalled) {
		return true
	}
	if gateBusy || !hasQuota || !hasPositiveGeminiBackup {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(activeModelPool), PoolModeClaude) {
		return false
	}
	if activeQuota.FromLiveSummaryOnly {
		return false
	}
	hydrated := activeQuota.ProjectID != "" || activeQuota.WeeklyReset != "" || activeQuota.FiveHourReset != ""
	if !hydrated {
		return false
	}
	if IsFreeWeeklyOnlyGemini(activeQuota.Tier, activeQuota.WeeklyFraction, activeQuota.FiveHourFraction, activeQuota.FiveHourReset) {
		return activeQuota.WeeklyFraction <= 0
	}
	return activeQuota.WeeklyFraction <= 0 || activeQuota.FiveHourFraction <= 0
}

func (e *Engine) recordPoolActivity(modelID string) {
	if e == nil || strings.TrimSpace(modelID) == "" {
		return
	}
	now := time.Now().UnixNano()
	switch inferPoolFromRequestModel(modelID, "") {
	case PoolModeClaude:
		e.claudeStepNano.Store(now)
		if !ccpaproxy.IsAnthropicClaudeModel(modelID) {
			e.nonRelay3PStepNano.Store(now)
		}
	case PoolModeGemini:
		e.geminiStepNano.Store(now)
	}
}

func (e *Engine) isClaudePoolImmortalViaRelay() bool {
	if e == nil || !e.IsClaudeRelayActive() {
		return false
	}
	cutoff := time.Now().Add(-poolActivityWindow).UnixNano()
	if n := e.nonRelay3PStepNano.Load(); n > 0 && n >= cutoff {
		return false
	}
	return true
}

// RecentPoolActivity reports whether Gemini / Claude·GPT generation steps passed through the proxy within window.
func (e *Engine) RecentPoolActivity(window time.Duration) (gemini bool, claude bool) {
	if e == nil {
		return false, false
	}
	cutoff := time.Now().Add(-window).UnixNano()
	if g := e.geminiStepNano.Load(); g > 0 && g >= cutoff {
		gemini = true
	}
	if c := e.claudeStepNano.Load(); c > 0 && c >= cutoff {
		claude = true
	}
	return gemini, claude
}

// splitActivityPool resolves which pool(s) are actually in use in split mode: recent step activity first,
// falling back to the IDE's active model pool when nothing ran recently.
func (e *Engine) splitActivityPool(activeModelPool string) string {
	gem, cl := e.RecentPoolActivity(poolActivityWindow)
	switch {
	case gem && cl:
		return PoolModeBoth
	case cl:
		return PoolModeClaude
	case gem:
		return PoolModeGemini
	}
	if strings.EqualFold(strings.TrimSpace(activeModelPool), PoolModeClaude) {
		return PoolModeClaude
	}
	return PoolModeGemini
}

// manualPickConfig returns the config + pool used for "Đổi ngay" smart picks: in split mode an explicit requestedPool
// ("gemini" / "claude" / "both") wins, otherwise it ranks by the pool(s) actually in use.
func (e *Engine) manualPickConfig(activePool string, requestedPool string) (Config, string) {
	cfg := DefaultConfig()
	if e != nil && e.deps.Config != nil {
		cfg = e.deps.Config.Get()
	}
	req := strings.ToLower(strings.TrimSpace(requestedPool))
	if req == PoolModeGemini || req == PoolModeClaude || req == PoolModeBoth {
		c := cfg
		c.QuotaPoolMode = req
		return c, req
	}
	if cfg.QuotaPoolMode != PoolModeSplit {
		return cfg, activePool
	}
	pool := e.splitActivityPool(activePool)
	c := cfg
	c.QuotaPoolMode = pool
	return c, pool
}

func (e *Engine) manualPickRanking(activeEmail string, activePool string, requestedPool string) ([]Candidate, error) {
	cfg, pool := e.manualPickConfig(activePool, requestedPool)
	return e.rankCandidatesWithConfig(cfg, activeEmail, pool)
}

func (e *Engine) selectAndPrepareManualCandidate(ctx context.Context, activeEmail string, activePool string, requestedPool string) (vault.StoredCredential, error) {
	req := strings.ToLower(strings.TrimSpace(requestedPool))
	ranked, err := e.manualPickRanking(activeEmail, activePool, requestedPool)
	// When user clicks "⚡ Đổi cả 2" (Pool="both") in split mode and NO single account has BOTH Gemini + Claude above
	// floor simultaneously ("đều hết / lệch nhánh trên toàn kho"), fall back primary to #1 Gemini candidate while
	// reconcileSplitClaudeSlotAfterPrimarySwitch pairs the Claude slot with the #1 Claude candidate!
	if err != nil && req == PoolModeBoth && e != nil && e.deps.Config != nil && e.deps.Config.Get().QuotaPoolMode == PoolModeSplit {
		ranked, err = e.manualPickRanking(activeEmail, activePool, PoolModeGemini)
	}
	if err != nil {
		return vault.StoredCredential{}, err
	}
	limit := len(ranked)
	if limit > 8 {
		limit = 8
	}
	var lastErr error
	for i := 0; i < limit; i++ {
		cred, pErr := e.prepareCredential(ctx, ranked[i].Email)
		if pErr == nil {
			return cred, nil
		}
		lastErr = pErr
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("không có tài khoản dự phòng hợp lệ")
	}
	return vault.StoredCredential{}, lastErr
}

// resetSplitClaudeSlot clears the dedicated Claude·GPT proxy slot so the next Claude step lazily seeds from the
// primary (just manually chosen) account, re-splitting only if that account cannot serve Claude.
func (e *Engine) resetSplitClaudeSlot() {
	if e == nil {
		return
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p != nil {
		p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
	}
}

// claudeSlotCandidateInvalidReason reports why email cannot hold the dedicated split-mode Claude·GPT slot right now
// (missing/deleted from Store, status=off, revoked health, tier disabled in Config, 403/ToS, or Claude pool ineligible).
func (e *Engine) claudeSlotCandidateInvalidReason(email string, cfg Config) string {
	em := strings.ToLower(strings.TrimSpace(email))
	if e == nil || em == "" {
		return "empty"
	}
	if e.deps.Store != nil {
		cred, err := e.deps.Store.GetAccountCredential(em)
		if err != nil {
			return "pre_gen_account_deleted"
		}
		if strings.EqualFold(strings.TrimSpace(cred.Status), "off") {
			return "pre_gen_account_off"
		}
	}
	if !cfg.IsTierEnabled(e.resolveAccountTier(em)) {
		return splitReasonTierDisabled
	}
	if e.deps.Health != nil {
		if th, ok := e.deps.Health.Snapshot()[em]; ok && strings.EqualFold(strings.TrimSpace(th.Status), "revoked") {
			return "token_revoked"
		}
	}
	if e.deps.Quotas != nil {
		if q, ok := e.deps.Quotas.Get(em); ok {
			if q.IsForbidden || q.TosBlocked || strings.EqualFold(strings.TrimSpace(q.Status), "forbidden") || strings.EqualFold(strings.TrimSpace(q.Status), "VerifyRequired") {
				return "pre_gen_forbidden"
			}
			if r := claudeSlotRejectReason(q, cfg); r != "" {
				return r
			}
			// Also reject unhydrated FREE / PLUS / TRIAL accounts that explicitly carry no Claude pool
			grp := CanonicalTierGroup(e.resolveAccountTier(em))
			if (grp == TierGroupFree || grp == TierGroupPlus || grp == TierGroupTrial) && !q.HasClaudeQuota {
				return splitReasonNoClaude
			}
		} else {
			grp := CanonicalTierGroup(e.resolveAccountTier(em))
			if grp == TierGroupFree || grp == TierGroupPlus || grp == TierGroupTrial {
				return splitReasonNoClaude
			}
		}
	}
	return ""
}

// claudeSlotFallbackInvalidReason checks whether email can serve the split-mode Claude·GPT slot as a last-resort
// below-threshold fallback (strictly > 0% on both Claude Weekly & 5h windows, enabled status/tier, healthy token, non-403).
func (e *Engine) claudeSlotFallbackInvalidReason(email string, cfg Config) string {
	em := strings.ToLower(strings.TrimSpace(email))
	if e == nil || em == "" {
		return "empty"
	}
	if e.deps.Store != nil {
		cred, err := e.deps.Store.GetAccountCredential(em)
		if err != nil {
			return "pre_gen_account_deleted"
		}
		if strings.EqualFold(strings.TrimSpace(cred.Status), "off") {
			return "pre_gen_account_off"
		}
	}
	if !cfg.IsTierEnabled(e.resolveAccountTier(em)) {
		return splitReasonTierDisabled
	}
	if e.deps.Health != nil {
		if th, ok := e.deps.Health.Snapshot()[em]; ok && strings.EqualFold(strings.TrimSpace(th.Status), "revoked") {
			return "token_revoked"
		}
	}
	if e.deps.Quotas != nil {
		if q, ok := e.deps.Quotas.Get(em); ok {
			if q.IsForbidden || q.TosBlocked || strings.EqualFold(strings.TrimSpace(q.Status), "forbidden") || strings.EqualFold(strings.TrimSpace(q.Status), "VerifyRequired") {
				return "pre_gen_forbidden"
			}
			hydrated := !q.FromLiveSummaryOnly && (q.ProjectID != "" || q.ClaudeWeeklyReset != "" || q.ClaudeFiveHourReset != "")
			if hydrated {
				if !q.HasClaudeQuota {
					return splitReasonNoClaude
				}
				if q.ClaudeWeeklyFraction <= 0 || q.ClaudeFiveHourFraction <= 0 {
					return "pre_gen_claude_zero"
				}
			}
			grp := CanonicalTierGroup(e.resolveAccountTier(em))
			if (grp == TierGroupFree || grp == TierGroupPlus || grp == TierGroupTrial) && !q.HasClaudeQuota {
				return splitReasonNoClaude
			}
		} else {
			grp := CanonicalTierGroup(e.resolveAccountTier(em))
			if grp == TierGroupFree || grp == TierGroupPlus || grp == TierGroupTrial {
				return splitReasonNoClaude
			}
		}
	}
	return ""
}

func (e *Engine) hasClaudeCandidateAboveThreshold(excludeEmail string, cfg Config) bool {
	if e == nil || e.deps.Store == nil {
		return false
	}
	creds, err := e.deps.Store.ListAccountCredentials()
	if err != nil {
		return false
	}
	exNorm := strings.ToLower(strings.TrimSpace(excludeEmail))
	for _, c := range creds {
		em := strings.ToLower(strings.TrimSpace(c.Email))
		if em == "" || em == exNorm {
			continue
		}
		if e.claudeSlotCandidateInvalidReason(em, cfg) == "" {
			return true
		}
	}
	return false
}

func (e *Engine) notifyUISyncForCurrentPrimary() {
	if e == nil {
		return
	}
	primaryEmail, _ := e.currentActiveContext()
	if strings.TrimSpace(primaryEmail) == "" {
		return
	}
	e.notifyUISync(primaryEmail, e.IsDeferredWinCredPending())
}

// pickBestValidSplitClaudeTarget selects and prepares the highest-ranked valid Claude·GPT candidate excluding excludeEmail,
// preferring candidates above the configured threshold and gracefully falling back to positive-quota (> 0%) drain-zone candidates.
func (e *Engine) pickBestValidSplitClaudeTarget(ctx context.Context, cfg Config, excludeEmail string, reqModelID ...string) (ccpaproxy.TargetAccount, bool) {
	if e == nil || e.deps.Store == nil || e.deps.Quotas == nil {
		return ccpaproxy.TargetAccount{}, false
	}
	exNorm := strings.ToLower(strings.TrimSpace(excludeEmail))
	claudeCfg := splitClaudeConfig(cfg)
	ranked, err := e.rankCandidatesWithConfig(claudeCfg, exNorm, PoolModeClaude, reqModelID...)
	if err != nil {
		return ccpaproxy.TargetAccount{}, false
	}
	for pass := 0; pass < 2; pass++ {
		for i := 0; i < len(ranked) && i < 12; i++ {
			em := strings.ToLower(strings.TrimSpace(ranked[i].Email))
			if em == "" || em == exNorm {
				continue
			}
			if pass == 0 && e.claudeSlotCandidateInvalidReason(em, cfg) != "" {
				continue
			}
			if pass == 1 && e.claudeSlotFallbackInvalidReason(em, cfg) != "" {
				continue
			}
			cred, pErr := e.prepareCredential(ctx, em)
			if pErr != nil {
				continue
			}
			return e.buildProxyTarget(ctx, cred), true
		}
	}
	return ccpaproxy.TargetAccount{}, false
}

// reconcileSplitClaudeSlotAfterPrimarySwitch reconciles the dedicated Claude·GPT proxy slot right after a manual primary
// (IDE) switch fromEmail -> toEmail in split mode:
//   - Pool == "gemini": user explicitly switched ONLY the Gemini/IDE stream -> preserve an existing valid Claude slot,
//     or anchor fromEmail into the Claude slot if both streams were sharing a Claude-capable fromEmail!
//   - Pool == "both": user requested switching BOTH streams ("⚡ Đổi cả 2" / "⚡ Cả 2") -> if toEmail can serve Claude,
//     converge both streams onto toEmail; if no single account had both and toEmail only serves Gemini, simultaneously
//     assign the Claude slot onto the #1 valid Claude candidate!
//   - Pool == "" (full manual switch): if toEmail can serve Claude, reset the Claude slot so both streams converge onto
//     toEmail; if toEmail CANNOT serve Claude (e.g. FREE / TRIAL / Claude-exhausted) keep the existing valid Claude slot
//     (or anchor fromEmail if valid, else assign #1 Claude backup) so the parallel Claude stream never breaks!
func (e *Engine) reconcileSplitClaudeSlotAfterPrimarySwitch(ctx context.Context, fromEmail string, toEmail string, requestedPool string) {
	if e == nil || e.deps.Config == nil {
		return
	}
	cfg := e.deps.Config.Get()
	if cfg.QuotaPoolMode != PoolModeSplit {
		return
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p == nil {
		return
	}
	fromNorm := strings.ToLower(strings.TrimSpace(fromEmail))
	toNorm := strings.ToLower(strings.TrimSpace(toEmail))
	reqNorm := strings.ToLower(strings.TrimSpace(requestedPool))
	curSlot, hasSlot := p.CurrentPoolTarget(ccpaproxy.PoolClaude)
	slotValid := hasSlot && curSlot.Email != "" && e.claudeSlotCandidateInvalidReason(curSlot.Email, cfg) == ""

	anchorEmailIfValid := func(em string) bool {
		if em == "" || strings.EqualFold(em, toNorm) || e.claudeSlotCandidateInvalidReason(em, cfg) != "" {
			return false
		}
		if cred, err := e.prepareCredential(ctx, em); err == nil {
			p.SetPoolTarget(ccpaproxy.PoolClaude, e.buildProxyTarget(ctx, cred))
			return true
		}
		return false
	}

	if reqNorm == PoolModeGemini {
		if slotValid {
			if strings.EqualFold(curSlot.Email, toNorm) {
				p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
			}
			return
		}
		if !anchorEmailIfValid(fromNorm) {
			if bestCl, ok := e.pickBestValidSplitClaudeTarget(ctx, cfg, toNorm); ok && !strings.EqualFold(bestCl.Email, toNorm) {
				p.SetPoolTarget(ccpaproxy.PoolClaude, bestCl)
			} else {
				p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
			}
		}
		return
	}

	if reqNorm == PoolModeBoth {
		if e.claudeSlotCandidateInvalidReason(toNorm, cfg) == "" {
			p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
			return
		}
		if bestCl, ok := e.pickBestValidSplitClaudeTarget(ctx, cfg, fromNorm); ok && !strings.EqualFold(bestCl.Email, toNorm) {
			p.SetPoolTarget(ccpaproxy.PoolClaude, bestCl)
			return
		}
		if slotValid {
			return
		}
		p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
		return
	}

	// Default manual switch (""): converge onto toNorm when toNorm is Claude-eligible; otherwise protect/assign a valid Claude stream!
	if e.claudeSlotCandidateInvalidReason(toNorm, cfg) == "" {
		p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
		return
	}
	if slotValid {
		return
	}
	if anchorEmailIfValid(fromNorm) {
		return
	}
	if bestCl, ok := e.pickBestValidSplitClaudeTarget(ctx, cfg, toNorm); ok && !strings.EqualFold(bestCl.Email, toNorm) {
		p.SetPoolTarget(ccpaproxy.PoolClaude, bestCl)
		return
	}
	p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
}

// reconcileSplitClaudeSlotAfterAutoPrimarySwitch protects or splits the Claude·GPT stream whenever the primary (Gemini/IDE)
// account auto-switches fromEmail -> toEmail in split mode:
//   - Asymmetric (Gemini exhausted first on fromEmail, Claude on fromEmail still healthy): if toEmail cannot serve Claude
//     (e.g. FREE / Claude-exhausted) OR Claude steps ran recently, anchor fromEmail into PoolClaude so Claude stays uninterrupted!
//   - Simultaneous (BOTH Gemini and Claude exhausted on fromEmail, and toEmail cannot serve Claude): proactively assign
//     PoolClaude onto the #1 valid Claude account!
func (e *Engine) reconcileSplitClaudeSlotAfterAutoPrimarySwitch(ctx context.Context, fromEmail string, toEmail string) {
	if e == nil || e.deps.Config == nil {
		return
	}
	cfg := e.deps.Config.Get()
	if cfg.QuotaPoolMode != PoolModeSplit {
		return
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p == nil {
		return
	}
	fromNorm := strings.ToLower(strings.TrimSpace(fromEmail))
	toNorm := strings.ToLower(strings.TrimSpace(toEmail))
	curSlot, hasSlot := p.CurrentPoolTarget(ccpaproxy.PoolClaude)
	if hasSlot && strings.TrimSpace(curSlot.Email) != "" {
		if e.claudeSlotCandidateInvalidReason(curSlot.Email, cfg) == "" {
			if strings.EqualFold(curSlot.Email, toNorm) {
				p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
			}
			return
		}
	}
	toValidForClaude := toNorm != "" && e.claudeSlotCandidateInvalidReason(toNorm, cfg) == ""
	fromValidForClaude := fromNorm != "" && !strings.EqualFold(fromNorm, toNorm) && e.claudeSlotCandidateInvalidReason(fromNorm, cfg) == ""
	_, clRecent := e.RecentPoolActivity(poolActivityWindow)
	if fromValidForClaude && (!toValidForClaude || clRecent) {
		if cred, err := e.prepareCredential(ctx, fromNorm); err == nil {
			p.SetPoolTarget(ccpaproxy.PoolClaude, e.buildProxyTarget(ctx, cred))
			e.logTimeline(time.Now(), 0, "PROXY_POOL_ANCHOR", fmt.Sprintf("🔀 Luồng Gemini chuyển sang %s · giữ nguyên luồng Claude·GPT trên %s (còn hạn mức Claude)", toNorm, fromNorm))
			return
		}
	}
	if !toValidForClaude {
		if bestCl, ok := e.pickBestValidSplitClaudeTarget(ctx, cfg, fromNorm); ok && !strings.EqualFold(bestCl.Email, toNorm) {
			p.SetPoolTarget(ccpaproxy.PoolClaude, bestCl)
			e.logTimeline(time.Now(), 0, "PROXY_POOL_SPLIT", fmt.Sprintf("🔀 Tự tách 2 luồng: ✦ Gemini → %s · ◆ Claude·GPT → %s", toNorm, bestCl.Email))
			return
		}
		p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
	}
}

// ProactiveRotateSplitClaudeSlotIfNeeded rotates ONLY the split-mode Claude·GPT proxy slot when the account currently
// serving Claude (either an explicit PoolClaude slot, or the primary account while Claude traffic is active) has crossed
// the Claude threshold or become invalid — keeping the primary Gemini/IDE account 100% untouched.
func (e *Engine) ProactiveRotateSplitClaudeSlotIfNeeded(ctx context.Context) (rotated bool, nextEmail string) {
	if e == nil || e.deps.Config == nil {
		return false, ""
	}
	cfg := e.deps.Config.Get()
	if cfg.QuotaPoolMode != PoolModeSplit {
		return false, ""
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p == nil {
		return false, ""
	}
	primaryEmail, _ := e.currentActiveContext()
	primaryNorm := strings.ToLower(strings.TrimSpace(primaryEmail))
	curSlot, hasSlot := p.CurrentPoolTarget(ccpaproxy.PoolClaude)
	if hasSlot && strings.TrimSpace(curSlot.Email) != "" {
		return e.EvacuateSplitClaudeSlotIfInvalid(ctx, "claude_below_threshold")
	}
	// No dedicated slot yet (sharing primary): only proactively split out if Claude steps ran recently AND primary can't serve Claude
	_, clRecent := e.RecentPoolActivity(poolActivityWindow)
	if !clRecent || primaryNorm == "" {
		return false, primaryNorm
	}
	primInv := e.claudeSlotCandidateInvalidReason(primaryNorm, cfg)
	if primInv == "" || (primInv == splitReasonClaudeThreshold && e.isClaudePoolImmortalViaRelay() && e.claudeSlotFallbackInvalidReason(primaryNorm, cfg) == "") {
		return false, primaryNorm
	}
	bestCl, ok := e.pickBestValidSplitClaudeTarget(ctx, cfg, primaryNorm)
	if !ok || strings.EqualFold(bestCl.Email, primaryNorm) {
		return false, ""
	}
	p.SetPoolTarget(ccpaproxy.PoolClaude, bestCl)
	now := time.Now()
	msg := fmt.Sprintf("🔀 Tự tách sớm nhánh Claude·GPT: %s → %s (chạm ngưỡng Claude) · giữ nguyên luồng Gemini trên %s", primaryNorm, bestCl.Email, primaryNorm)
	e.logTimeline(now, 0, "PROXY_POOL_SWITCH", msg)
	e.appendEvent(SwitchEvent{
		Timestamp: now,
		Mode:      "auto",
		FromEmail: primaryNorm,
		ToEmail:   bestCl.Email,
		Success:   true,
		Message:   msg,
	})
	return true, bestCl.Email
}

// SwitchClaudePoolManual switches ONLY the dedicated split-mode Claude·GPT proxy slot onto targetEmail (or smart-picks
// the #1 ranked Claude candidate when targetEmail is empty) in 0ms without touching WinCred, AppStorage, or HotSwapLS.
func (e *Engine) SwitchClaudePoolManual(ctx context.Context, targetEmail string) (SwitchResult, error) {
	if e == nil || e.deps.Store == nil || e.deps.Config == nil {
		return SwitchResult{}, fmt.Errorf("Switcher Engine chưa sẵn sàng")
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p == nil {
		return SwitchResult{}, fmt.Errorf("Loopback Cloud Code proxy chưa gắn — không thể tách riêng luồng Claude")
	}
	cfg := e.deps.Config.Get()
	if cfg.QuotaPoolMode != PoolModeSplit {
		return SwitchResult{}, fmt.Errorf("chỉ có thể đổi riêng luồng Claude khi bật chế độ 'Tách riêng song song'")
	}
	start := time.Now()
	primaryEmail, _ := e.currentActiveContext()
	fromClaude := strings.ToLower(strings.TrimSpace(primaryEmail))
	if cur, ok := p.CurrentPoolTarget(ccpaproxy.PoolClaude); ok && strings.TrimSpace(cur.Email) != "" {
		fromClaude = strings.ToLower(strings.TrimSpace(cur.Email))
	}

	target := strings.ToLower(strings.TrimSpace(targetEmail))
	if target != "" {
		if err := e.validateManualTargetAccount(target); err != nil {
			return SwitchResult{}, err
		}
		if _, gErr := e.deps.Store.GetAccountCredential(target); gErr != nil {
			return SwitchResult{}, gErr
		}
		if e.deps.Quotas != nil {
			if q, ok := e.deps.Quotas.Get(target); ok {
				if q.IsForbidden || q.TosBlocked {
					return SwitchResult{}, fmt.Errorf("tài khoản %s bị chặn 403/ToS", target)
				}
				if !q.FromLiveSummaryOnly && !q.HasClaudeQuota && (CanonicalTierGroup(q.Tier) == TierGroupFree || CanonicalTierGroup(q.Tier) == TierGroupPlus || CanonicalTierGroup(q.Tier) == TierGroupTrial) {
					return SwitchResult{}, fmt.Errorf("tài khoản %s (%s) không có hạn mức Claude·GPT", target, CanonicalTierGroup(q.Tier))
				}
				hydrated := !q.FromLiveSummaryOnly && (q.ProjectID != "" || q.ClaudeWeeklyReset != "" || q.ClaudeFiveHourReset != "")
				if hydrated && q.HasClaudeQuota && (q.ClaudeWeeklyFraction <= 0 || q.ClaudeFiveHourFraction <= 0) {
					return SwitchResult{}, fmt.Errorf("tài khoản %s đã cạn 0%% hạn mức Claude·GPT", target)
				}
			} else if grp := CanonicalTierGroup(e.resolveAccountTier(target)); grp == TierGroupFree || grp == TierGroupPlus || grp == TierGroupTrial {
				return SwitchResult{}, fmt.Errorf("tài khoản %s (%s) không có hạn mức Claude·GPT", target, grp)
			}
		}
		if fromClaude != "" && strings.EqualFold(target, fromClaude) {
			return SwitchResult{
				FromEmail:  fromClaude,
				ToEmail:    target,
				Mode:       "manual",
				Reason:     "already_active_claude_pool",
				SwitchedAt: time.Now(),
			}, nil
		}
		cred, err := e.prepareCredential(ctx, target)
		if err != nil {
			return SwitchResult{}, err
		}
		if strings.EqualFold(target, primaryEmail) {
			p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
		} else {
			p.SetPoolTarget(ccpaproxy.PoolClaude, e.buildProxyTarget(ctx, cred))
		}
		dur := time.Since(start)
		msg := fmt.Sprintf("◆ Đã chuyển riêng luồng Claude·GPT: %s → %s (%dms) · luồng Gemini (%s) giữ nguyên", nonEmptyEmail(fromClaude), target, dur.Milliseconds(), nonEmptyEmail(primaryEmail))
		e.logTimeline(start, dur, "PROXY_POOL_MANUAL", msg)
		e.appendEvent(SwitchEvent{
			Timestamp:  time.Now(),
			Mode:       "manual",
			FromEmail:  fromClaude,
			ToEmail:    target,
			Success:    true,
			Message:    msg,
			DurationMs: dur.Milliseconds(),
		})
		return SwitchResult{
			FromEmail:  fromClaude,
			ToEmail:    target,
			Mode:       "manual",
			Reason:     "claude_pool_manual_switch",
			DurationMs: dur.Milliseconds(),
			HotSwapped: true,
			SwitchedAt: time.Now(),
			Duration:   dur,
		}, nil
	}

	// Smart-pick #1 Claude candidate excluding current Claude-stream account (with drain-zone fallback if all <= threshold)
	claudeCfg := splitClaudeConfig(cfg)
	ranked, err := e.rankCandidatesWithConfig(claudeCfg, fromClaude, PoolModeClaude)
	if err != nil {
		return SwitchResult{}, err
	}
	for pass := 0; pass < 2; pass++ {
		for i := 0; i < len(ranked) && i < 12; i++ {
			em := strings.ToLower(strings.TrimSpace(ranked[i].Email))
			if em == "" || em == fromClaude {
				continue
			}
			if pass == 0 && e.claudeSlotCandidateInvalidReason(em, cfg) != "" {
				continue
			}
			if pass == 1 && e.claudeSlotFallbackInvalidReason(em, cfg) != "" {
				continue
			}
			cred, pErr := e.prepareCredential(ctx, em)
			if pErr != nil {
				continue
			}
			if strings.EqualFold(em, primaryEmail) {
				p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
			} else {
				p.SetPoolTarget(ccpaproxy.PoolClaude, e.buildProxyTarget(ctx, cred))
			}
			e.notifyUISyncForCurrentPrimary()
			dur := time.Since(start)
			msg := fmt.Sprintf("◆ Đã chọn tối ưu luồng Claude·GPT: %s → %s (%dms) · luồng Gemini (%s) giữ nguyên", nonEmptyEmail(fromClaude), em, dur.Milliseconds(), nonEmptyEmail(primaryEmail))
			e.logTimeline(start, dur, "PROXY_POOL_MANUAL", msg)
			e.appendEvent(SwitchEvent{
				Timestamp:  time.Now(),
				Mode:       "manual",
				FromEmail:  fromClaude,
				ToEmail:    em,
				Success:    true,
				Message:    msg,
				DurationMs: dur.Milliseconds(),
			})
			return SwitchResult{
				FromEmail:  fromClaude,
				ToEmail:    em,
				Mode:       "manual",
				Reason:     "claude_pool_smart_pick",
				DurationMs: dur.Milliseconds(),
				HotSwapped: true,
				SwitchedAt: time.Now(),
				Duration:   dur,
			}, nil
		}
	}
	return SwitchResult{}, fmt.Errorf("không tìm thấy tài khoản Claude·GPT khả dụng nào khác")
}

// EvacuateSplitClaudeSlotIfInvalid inspects the current split-mode Claude·GPT proxy slot after UI state mutations
// (toggle account off, delete account, disable tier group) and immediately rotates it onto the best valid Claude backup
// (or clears the slot when primary can serve or no valid backup exists), never touching the primary IDE session.
func (e *Engine) EvacuateSplitClaudeSlotIfInvalid(ctx context.Context, triggerReason string) (evacuated bool, nextEmail string) {
	if e == nil || e.deps.Config == nil {
		return false, ""
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p == nil {
		return false, ""
	}
	cur, ok := p.CurrentPoolTarget(ccpaproxy.PoolClaude)
	if !ok || strings.TrimSpace(cur.Email) == "" {
		return false, ""
	}
	cfg := e.deps.Config.Get()
	if cfg.QuotaPoolMode != PoolModeSplit {
		p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
		return true, ""
	}
	inv := e.claudeSlotCandidateInvalidReason(cur.Email, cfg)
	if inv == "" {
		return false, cur.Email
	}
	// If the only reason is below-threshold (still > 0% Claude) and BypassQuota Relay is protecting Claude at 0.00% drop
	// (or NO other account clears the threshold), keep the current positive-Claude slot steady without needless churn!
	if inv == splitReasonClaudeThreshold && e.claudeSlotFallbackInvalidReason(cur.Email, cfg) == "" &&
		(e.isClaudePoolImmortalViaRelay() || !e.hasClaudeCandidateAboveThreshold(cur.Email, cfg)) {
		return false, cur.Email
	}
	oldEmail := strings.ToLower(strings.TrimSpace(cur.Email))
	primaryEmail, _ := e.currentActiveContext()
	// If primary IDE account itself is healthy for Claude, simply clear the split override so Claude shares primary cleanly
	if primaryEmail != "" && !strings.EqualFold(primaryEmail, oldEmail) && e.claudeSlotCandidateInvalidReason(primaryEmail, cfg) == "" {
		p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
		e.notifyUISyncForCurrentPrimary()
		msg := fmt.Sprintf("🔀 Đã thu hồi nhánh Claude·GPT khỏi %s (%s) về tài khoản IDE %s", oldEmail, nonEmptyReason(triggerReason, inv), primaryEmail)
		e.logTimeline(time.Now(), 0, "PROXY_POOL_EVACUATE", msg)
		return true, primaryEmail
	}
	claudeCfg := splitClaudeConfig(cfg)
	if ranked, err := e.rankCandidatesWithConfig(claudeCfg, oldEmail, PoolModeClaude); err == nil {
		for pass := 0; pass < 2; pass++ {
			for i := 0; i < len(ranked) && i < 12; i++ {
				em := strings.ToLower(strings.TrimSpace(ranked[i].Email))
				if em == "" || em == oldEmail {
					continue
				}
				if pass == 0 && e.claudeSlotCandidateInvalidReason(em, cfg) != "" {
					continue
				}
				if pass == 1 && e.claudeSlotFallbackInvalidReason(em, cfg) != "" {
					continue
				}
				cred, pErr := e.prepareCredential(ctx, em)
				if pErr != nil {
					continue
				}
				p.SetPoolTarget(ccpaproxy.PoolClaude, e.buildProxyTarget(ctx, cred))
				e.notifyUISyncForCurrentPrimary()
				now := time.Now()
				msg := fmt.Sprintf("🔀 Đã sơ tán nhánh Claude·GPT khỏi %s (%s) → %s · tài khoản IDE giữ nguyên", oldEmail, nonEmptyReason(triggerReason, inv), em)
				e.logTimeline(now, 0, "PROXY_POOL_EVACUATE", msg)
				e.appendEvent(SwitchEvent{
					Timestamp: now,
					Mode:      "auto",
					FromEmail: oldEmail,
					ToEmail:   em,
					Success:   true,
					Message:   msg,
				})
				return true, em
			}
		}
	}
	p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{})
	e.notifyUISyncForCurrentPrimary()
	e.logTimeline(time.Now(), 0, "PROXY_POOL_EVACUATE", fmt.Sprintf("🔀 Đã giải phóng nhánh Claude·GPT khỏi %s (%s)", oldEmail, nonEmptyReason(triggerReason, inv)))
	return true, ""
}

func nonEmptyReason(a, b string) string {
	if s := strings.TrimSpace(a); s != "" {
		return s
	}
	return strings.TrimSpace(b)
}

// splitAccountViews builds the account table for split mode: ordering follows the pool(s) in use, and an account is
// eligible when it can serve at least one slot (Gemini primary OR Claude·GPT).
func (e *Engine) splitAccountViews(
	creds []vault.StoredCredential,
	quotas map[string]AccountQuota,
	health map[string]vault.TokenHealth,
	activeEmail string,
	cfg Config,
	activeModelPool string,
) []Candidate {
	gemCfg := cfg
	gemCfg.QuotaPoolMode = PoolModeGemini
	clCfg := splitClaudeConfig(cfg)
	orderCfg := cfg
	orderCfg.QuotaPoolMode = e.splitActivityPool(activeModelPool)

	base := BuildAccountViewsForPool(creds, quotas, health, activeEmail, orderCfg, activeModelPool)
	eligibleAny := make(map[string]bool, len(base))
	for _, v := range BuildAccountViewsForPool(creds, quotas, health, activeEmail, gemCfg, activeModelPool) {
		if v.Eligible {
			eligibleAny[strings.ToLower(v.Email)] = true
		}
	}
	for _, v := range BuildAccountViewsForPool(creds, quotas, health, activeEmail, clCfg, activeModelPool) {
		if v.Eligible {
			eligibleAny[strings.ToLower(v.Email)] = true
		}
	}
	for i := range base {
		if !base[i].Eligible && !base[i].IsActive && !IsTosRestrictedCandidate(base[i]) && eligibleAny[strings.ToLower(base[i].Email)] {
			base[i].Eligible = true
			base[i].SkipReason = ""
		}
	}
	sort.SliceStable(base, func(i, j int) bool {
		if base[i].IsActive != base[j].IsActive {
			return base[i].IsActive
		}
		tosI, tosJ := IsTosRestrictedCandidate(base[i]), IsTosRestrictedCandidate(base[j])
		if tosI != tosJ {
			return !tosI
		}
		if base[i].Eligible != base[j].Eligible {
			return base[i].Eligible
		}
		return false
	})
	return base
}

func splitClaudeConfig(cfg Config) Config {
	c := cfg
	c.QuotaPoolMode = PoolModeClaude
	return c
}

// claudeSlotRejectReason reports why q cannot serve the split-mode Claude·GPT slot (no Claude pool, or a Claude
// window at/below the configured Tuần / Giờ (5h) thresholds). Unhydrated live-summary-only entries are never rejected.
func claudeSlotRejectReason(q AccountQuota, cfg Config) string {
	hydrated := !q.FromLiveSummaryOnly && (q.ProjectID != "" || q.ClaudeWeeklyReset != "" || q.ClaudeFiveHourReset != "")
	if !hydrated {
		return ""
	}
	if !q.HasClaudeQuota {
		return splitReasonNoClaude
	}
	wkThr := cfg.EffectiveWeeklyThreshold()
	fhThr := cfg.EffectiveFiveHourThreshold()
	if q.ClaudeWeeklyFraction <= wkThr+1e-9 || q.ClaudeFiveHourFraction <= fhThr+1e-9 {
		return splitReasonClaudeThreshold
	}
	return ""
}

// validateProxyPoolTarget validates a target for a split-pool slot right before a generation step: the regular
// pre-generation checks first, then (Claude slot) tier allowlist, Claude·GPT pool availability, and configured thresholds.
func (e *Engine) validateProxyPoolTarget(_ context.Context, pool string, target ccpaproxy.TargetAccount, modelID string) (string, bool) {
	if reason, ok := e.validateProxyTargetBeforeGeneration(target, modelID); !ok {
		return reason, false
	}
	if e == nil || !strings.EqualFold(pool, ccpaproxy.PoolClaude) {
		return "", true
	}
	em := strings.ToLower(strings.TrimSpace(target.Email))
	cfg := DefaultConfig()
	if e.deps.Config != nil {
		cfg = e.deps.Config.Get()
	}
	if em != "" && !cfg.IsTierEnabled(e.resolveAccountTier(em)) {
		if m := strings.TrimSpace(modelID); m != "" {
			return splitReasonTierDisabled + ":" + m, false
		}
		return splitReasonTierDisabled, false
	}
	if e.deps.Quotas == nil {
		return "", true
	}
	q, ok := e.deps.Quotas.Get(em)
	if !ok {
		return "", true
	}
	if reason := claudeSlotRejectReason(q, cfg); reason != "" {
		// When the ONLY issue is below-threshold (still > 0% Claude) and either BypassQuota Relay is active for Anthropic Claude
		// (0.00% quota burn per step) or NO other account clears the threshold, allow this positive-Claude slot without churn!
		relayProtectsClaude := e.IsClaudeRelayActive() && (strings.TrimSpace(modelID) == "" || ccpaproxy.IsAnthropicClaudeModel(modelID))
		if reason == splitReasonClaudeThreshold && q.ClaudeWeeklyFraction > 0 && q.ClaudeFiveHourFraction > 0 &&
			(relayProtectsClaude || !e.hasClaudeCandidateAboveThreshold(em, cfg)) {
			return "", true
		}
		if m := strings.TrimSpace(modelID); m != "" {
			return reason + ":" + m, false
		}
		return reason, false
	}
	return "", true
}

// handleProxyPoolFailover rotates ONLY the split-mode Claude·GPT proxy slot onto the best Claude-ranked candidate,
// preferring above-threshold accounts and seamlessly falling back to positive-quota (> 0%) drain-zone backups.
// It never touches the IDE identity (proxyActiveEmail, pinnedEmail, deferred WinCred commit, rebind).
func (e *Engine) handleProxyPoolFailover(ctx context.Context, pool string, failedEmail string, statusCode int, reason string) (ccpaproxy.TargetAccount, bool) {
	if e == nil || e.deps.Store == nil || e.deps.Quotas == nil || e.deps.Config == nil {
		return ccpaproxy.TargetAccount{}, false
	}
	cfg := e.deps.Config.Get()
	if statusCode == http.StatusTooManyRequests && !cfg.AutoSwitchEnabled {
		return ccpaproxy.TargetAccount{}, false
	}
	failedNorm := strings.ToLower(strings.TrimSpace(failedEmail))
	baseReason, reqModelID := splitFailoverReasonAndModel(reason)
	if !strings.HasPrefix(baseReason, "split_") && !strings.HasPrefix(baseReason, "pre_gen_") && !strings.HasSuffix(baseReason, "_threshold") {
		// Only real upstream failures update quota bookkeeping; local pre-gen / split / threshold rejections never zero quotas.
		e.recordProxyStepFailureWithReason(failedNorm, statusCode, baseReason, PoolModeClaude, reqModelID)
	}

	claudeCfg := splitClaudeConfig(cfg)
	ranked, err := e.rankCandidatesWithConfig(claudeCfg, failedNorm, PoolModeClaude, reqModelID)
	if err != nil {
		return ccpaproxy.TargetAccount{}, false
	}
	limit := len(ranked)
	if limit > 12 {
		limit = 12
	}
	for pass := 0; pass < 2; pass++ {
		for i := 0; i < limit; i++ {
			em := strings.ToLower(strings.TrimSpace(ranked[i].Email))
			if em == "" || em == failedNorm {
				continue
			}
			if pass == 0 && e.claudeSlotCandidateInvalidReason(em, cfg) != "" {
				continue
			}
			if pass == 1 && e.claudeSlotFallbackInvalidReason(em, cfg) != "" {
				continue
			}
			cred, pErr := e.prepareCredential(ctx, em)
			if pErr != nil {
				continue
			}
			target := e.buildProxyTarget(ctx, cred)
			e.notifyUISyncForCurrentPrimary()
			label := baseReason
			if reqModelID != "" {
				label = fmt.Sprintf("%s (%s)", baseReason, reqModelID)
			}
			now := time.Now()
			msg := fmt.Sprintf("🔀 Nhánh Claude·GPT chạy song song: %s → %s (%d %s) · tài khoản chính IDE giữ nguyên", nonEmptyEmail(failedNorm), target.Email, statusCode, label)
			e.logTimeline(now, 0, "PROXY_POOL_SWITCH", msg)
			e.appendEvent(SwitchEvent{
				Timestamp: now,
				Mode:      "auto",
				FromEmail: failedNorm,
				ToEmail:   target.Email,
				Success:   true,
				Message:   msg,
			})
			return target, true
		}
	}
	return ccpaproxy.TargetAccount{}, false
}

// UISyncQuotaSnapshot describes the effective live Gemini and Claude·GPT quota fractions exposed to the IDE's
// main-world UI Sync observer via /api/ui-sync/status and /api/ui-sync/wait.
type UISyncQuotaSnapshot struct {
	QuotaFresh        bool
	GeminiMinFraction float64
	GeminiResetTime   string
	HasClaudeQuota    bool
	ClaudeMinFraction float64
	ClaudeResetTime   string
}

func isHydratedUISyncQuota(q AccountQuota) bool {
	if q.FromLiveSummaryOnly || q.IsForbidden || q.TosBlocked {
		return false
	}
	return q.ProjectID != "" || q.WeeklyReset != "" || q.FiveHourReset != "" || q.ClaudeWeeklyReset != "" || q.ClaudeFiveHourReset != ""
}

func geminiMinAndResetForQuota(q AccountQuota) (float64, string) {
	if IsFreeWeeklyOnlyGemini(q.Tier, q.WeeklyFraction, q.FiveHourFraction, q.FiveHourReset) {
		return q.WeeklyFraction, q.WeeklyReset
	}
	gemMin := math.Min(q.WeeklyFraction, q.FiveHourFraction)
	gemReset := q.FiveHourReset
	if q.WeeklyFraction < q.FiveHourFraction || strings.TrimSpace(gemReset) == "" {
		gemReset = q.WeeklyReset
	}
	return gemMin, gemReset
}

func claudeMinAndResetForQuota(q AccountQuota) (float64, string) {
	cldMin := math.Min(q.ClaudeWeeklyFraction, q.ClaudeFiveHourFraction)
	cldReset := q.ClaudeFiveHourReset
	if q.ClaudeWeeklyFraction < q.ClaudeFiveHourFraction || strings.TrimSpace(cldReset) == "" {
		cldReset = q.ClaudeWeeklyReset
	}
	return cldMin, cldReset
}

// EffectiveUISyncQuotaSnapshot resolves the effective per-pool quota snapshot for the IDE frontend:
//   - Always starts from primaryEmail's hydrated Gemini + Claude·GPT quota.
//   - In Split mode, Claude·GPT quota reflects the dedicated parallel Claude slot (or #1 valid Claude backup when primary
//     is at 0% Claude and auto-switch is enabled), and Gemini quota reflects the #1 healthy Gemini backup whenever the
//     primary account's Gemini bucket is 0% (e.g. while only Claude was running) so Antigravity's native frontend gate
//     NEVER locks the chat input box with "Insufficient AI Credits" while ccpaproxy has healthy backup quota ready!
func (e *Engine) EffectiveUISyncQuotaSnapshot(primaryEmail string) UISyncQuotaSnapshot {
	var out UISyncQuotaSnapshot
	if e == nil || e.deps.Quotas == nil {
		return out
	}
	em := strings.ToLower(strings.TrimSpace(primaryEmail))
	if em == "" {
		return out
	}
	q, ok := e.GetAccountQuota(em)
	if !ok || !isHydratedUISyncQuota(q) {
		return out
	}
	gemMin, gemReset := geminiMinAndResetForQuota(q)
	out.QuotaFresh = true
	out.GeminiMinFraction = gemMin
	out.GeminiResetTime = gemReset
	out.HasClaudeQuota = q.HasClaudeQuota
	if q.HasClaudeQuota {
		out.ClaudeMinFraction, out.ClaudeResetTime = claudeMinAndResetForQuota(q)
	}

	if e.deps.Config == nil {
		return out
	}
	cfg := e.deps.Config.Get()
	mode := normalizePoolMode(cfg.QuotaPoolMode)
	isSplit := mode == PoolModeSplit
	if !isSplit && !cfg.AutoSwitchEnabled {
		return out
	}

	// 1. Claude·GPT stream: in Split mode use dedicated PoolClaude slot when active; whenever Claude on primary is 0%
	// and AutoSwitchEnabled is on (in Split, Auto, or Claude/Both modes), advertise the #1 positive-quota Claude backup
	// (including drain-zone > 0%) so Antigravity's input gate stays unlocked for immediate pre-gen failover!
	var claudeSlotEmail string
	if isSplit {
		e.proxyMu.Lock()
		p := e.cloudCodeProxy
		e.proxyMu.Unlock()
		if p != nil {
			if ct, hasCT := p.CurrentPoolTarget(ccpaproxy.PoolClaude); hasCT && strings.TrimSpace(ct.Email) != "" {
				claudeSlotEmail = strings.ToLower(strings.TrimSpace(ct.Email))
			}
		}
	}
	if claudeSlotEmail != "" && !strings.EqualFold(claudeSlotEmail, em) {
		if cq, okC := e.GetAccountQuota(claudeSlotEmail); okC && isHydratedUISyncQuota(cq) && cq.HasClaudeQuota {
			cMin, cRst := claudeMinAndResetForQuota(cq)
			if cMin > 0 || !out.HasClaudeQuota || out.ClaudeMinFraction <= 0 {
				out.HasClaudeQuota = true
				out.ClaudeMinFraction = cMin
				out.ClaudeResetTime = cRst
			}
		}
	} else if cfg.AutoSwitchEnabled && mode != PoolModeGemini && (!out.HasClaudeQuota || out.ClaudeMinFraction <= 0) {
		claudeCfg := splitClaudeConfig(cfg)
		if ranked, err := e.rankCandidatesWithConfig(claudeCfg, em, PoolModeClaude); err == nil {
			for i := 0; i < len(ranked) && i < 12; i++ {
				candEm := strings.ToLower(strings.TrimSpace(ranked[i].Email))
				if candEm == "" || e.claudeSlotFallbackInvalidReason(candEm, cfg) != "" {
					continue
				}
				if cq, okC := e.GetAccountQuota(candEm); okC && isHydratedUISyncQuota(cq) && cq.HasClaudeQuota {
					cMin, cRst := claudeMinAndResetForQuota(cq)
					if cMin > 0 {
						out.HasClaudeQuota = true
						out.ClaudeMinFraction = cMin
						out.ClaudeResetTime = cRst
						break
					}
				}
			}
		}
	}

	// 2. Gemini stream: if primary Gemini is 0% while auto-switch has a positive-quota Gemini backup ready,
	// advertise that backup's Gemini fraction so Antigravity's input box stays unlocked for immediate pre-gen failover!
	if cfg.AutoSwitchEnabled && mode != PoolModeClaude && out.GeminiMinFraction <= 0 {
		gemCfg := cfg
		gemCfg.QuotaPoolMode = PoolModeGemini
		if ranked, err := e.rankCandidatesWithConfig(gemCfg, em, PoolModeGemini); err == nil {
			for i := 0; i < len(ranked) && i < 12; i++ {
				candEm := strings.ToLower(strings.TrimSpace(ranked[i].Email))
				if candEm == "" || e.isCandidateVerifiedPoolZero(candEm, PoolModeGemini) {
					continue
				}
				if gq, okG := e.GetAccountQuota(candEm); okG && isHydratedUISyncQuota(gq) {
					gMin, gRst := geminiMinAndResetForQuota(gq)
					if gMin > 0 {
						out.GeminiMinFraction = gMin
						out.GeminiResetTime = gRst
						break
					}
				}
			}
		}
	}

	return out
}
