package switcher

import (
	"math"
	"strings"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/vault"
)

// ConcurrencyRefreshCadence defines dynamic quota polling, post-step refresh throttling, trailing settlement
// max-wait, and per-step proxy switch cooldown scaled inversely with live agent/subagent/in-flight concurrency.
type ConcurrencyRefreshCadence struct {
	Load                    int
	ActivePollInterval      time.Duration
	StartStepMinInterval    time.Duration
	DoneStepMinInterval     time.Duration
	TrailingSettlementDelay time.Duration
	SettlementMaxWait       time.Duration
	ProxySwitchCooldown     time.Duration
}

// ComputeConcurrencyRefreshCadence scales active-account quota polling and switch cooldown inversely with
// load = max(activeAgents + activeSubagents, int(inFlightSteps)), clamped to >= 1.
func ComputeConcurrencyRefreshCadence(activeAgents int, activeSubagents int, inFlightSteps int64) ConcurrencyRefreshCadence {
	load := activeAgents + activeSubagents
	if int(inFlightSteps) > load {
		load = int(inFlightSteps)
	}
	if load < 1 {
		load = 1
	}

	switch {
	case load == 1:
		return ConcurrencyRefreshCadence{
			Load:                    1,
			ActivePollInterval:      2400 * time.Millisecond,
			StartStepMinInterval:    2200 * time.Millisecond,
			DoneStepMinInterval:     750 * time.Millisecond,
			TrailingSettlementDelay: 1500 * time.Millisecond,
			SettlementMaxWait:       2500 * time.Millisecond,
			ProxySwitchCooldown:     2500 * time.Millisecond,
		}
	case load == 2:
		return ConcurrencyRefreshCadence{
			Load:                    2,
			ActivePollInterval:      1500 * time.Millisecond,
			StartStepMinInterval:    1300 * time.Millisecond,
			DoneStepMinInterval:     450 * time.Millisecond,
			TrailingSettlementDelay: 1000 * time.Millisecond,
			SettlementMaxWait:       1600 * time.Millisecond,
			ProxySwitchCooldown:     1400 * time.Millisecond,
		}
	case load <= 4:
		return ConcurrencyRefreshCadence{
			Load:                    load,
			ActivePollInterval:      950 * time.Millisecond,
			StartStepMinInterval:    850 * time.Millisecond,
			DoneStepMinInterval:     300 * time.Millisecond,
			TrailingSettlementDelay: 650 * time.Millisecond,
			SettlementMaxWait:       1050 * time.Millisecond,
			ProxySwitchCooldown:     850 * time.Millisecond,
		}
	default:
		return ConcurrencyRefreshCadence{
			Load:                    load,
			ActivePollInterval:      600 * time.Millisecond,
			StartStepMinInterval:    520 * time.Millisecond,
			DoneStepMinInterval:     180 * time.Millisecond,
			TrailingSettlementDelay: 420 * time.Millisecond,
			SettlementMaxWait:       700 * time.Millisecond,
			ProxySwitchCooldown:     550 * time.Millisecond,
		}
	}
}

func (e *Engine) inFlightProxyStepCount() int64 {
	if e == nil {
		return 0
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p == nil {
		return 0
	}
	return p.InFlightSteps()
}

func (e *Engine) currentConcurrencyLoad() (activeAgents int, activeSubagents int, inFlightSteps int64, totalLoad int) {
	activeAgents = 0
	activeSubagents = 0
	if e != nil && e.deps.IdleGate != nil {
		gst := e.deps.IdleGate.Status()
		activeAgents = gst.ActiveAgentCount
		activeSubagents = gst.ActiveSubagentCount
		if activeAgents == 0 && activeSubagents == 0 && gst.ActiveTurnCount > 0 {
			activeAgents = gst.ActiveTurnCount
		}
	}
	inFlightSteps = e.inFlightProxyStepCount()
	totalLoad = activeAgents + activeSubagents
	if int(inFlightSteps) > totalLoad {
		totalLoad = int(inFlightSteps)
	}
	return activeAgents, activeSubagents, inFlightSteps, totalLoad
}

func (e *Engine) currentRefreshCadence() ConcurrencyRefreshCadence {
	ag, sub, inFlight, _ := e.currentConcurrencyLoad()
	return ComputeConcurrencyRefreshCadence(ag, sub, inFlight)
}

// ResolveRuntimeEffectivePool resolves the effective quota pool for auto-switch evaluation and candidate ranking.
// When Config.QuotaPoolMode == "auto", it dynamically tracks actual generation steps passing through ccpaproxy:
//   - If BOTH Gemini and Claude·GPT steps ran within poolActivityWindow (concurrent multi-agent/subagent mix),
//     it escalates to PoolModeBoth so WatchLoop never ping-pongs onto an account exhausted on either pool.
//   - If only Claude·GPT or only Gemini steps ran recently, it follows that active stream.
func (e *Engine) ResolveRuntimeEffectivePool(cfg Config, activeModelPool string) string {
	base := ResolveEffectivePool(cfg.QuotaPoolMode, activeModelPool)
	if normalizePoolMode(cfg.QuotaPoolMode) != PoolModeAuto || e == nil {
		return base
	}
	gemRecent, claudeRecent := e.RecentPoolActivity(poolActivityWindow)
	switch {
	case gemRecent && claudeRecent:
		return PoolModeBoth
	case claudeRecent:
		return PoolModeClaude
	case gemRecent:
		return PoolModeGemini
	default:
		return base
	}
}

func activeAccountHasPositiveClaude(sum *idlegate.UserQuotaCreditsSummary, quota AccountQuota, hasQuota bool) bool {
	if sum != nil {
		if sum.HasClaudeQuota && sum.ClaudeMinFraction <= 0 {
			return false
		}
		if strings.EqualFold(strings.TrimSpace(sum.ActiveModelPool), PoolModeClaude) && sum.HasActiveModelQuota && sum.ActiveModelFraction <= 0 {
			return false
		}
	}
	if hasQuota && !quota.FromLiveSummaryOnly {
		hydrated := quota.ProjectID != "" || quota.ClaudeWeeklyReset != "" || quota.ClaudeFiveHourReset != ""
		if hydrated {
			return quota.HasClaudeQuota && quota.ClaudeWeeklyFraction > 0 && quota.ClaudeFiveHourFraction > 0
		}
	}
	if sum != nil && sum.HasClaudeQuota {
		return sum.ClaudeMinFraction > 0
	}
	return true
}

// EvaluateAutoSwitchTriggerLive evaluates WatchLoop's automatic switch trigger with live Engine context,
// including BypassQuota Co-op Relay awareness in Unified Auto mode ("auto"):
//   - When BypassQuota Relay is active (and no non-relay GPT/o1/o3/o4 3P model ran recently), Anthropic Claude
//     quota burns at 0.00% per step. Thus a positive (> 0%) below-threshold Claude account stays completely
//     steady without needless IDE HotSwaps, while a strictly 0% (or missing-Claude) account triggers immediate rotation.
//   - When both Gemini and Claude steps ran concurrently in Unified Auto mode while Relay is active and Claude > 0%,
//     auto-switch evaluation checks Gemini's threshold only so healthy Gemini sessions never switch prematurely.
func (e *Engine) EvaluateAutoSwitchTriggerLive(
	sum *idlegate.UserQuotaCreditsSummary,
	quota AccountQuota,
	hasQuota bool,
	cfg Config,
	quotaStalled bool,
	activeAgents int,
	activeSubagents int,
	maxPromptTokens int,
) (effectivePool string, reason string) {
	var activePool string
	if sum != nil {
		activePool = sum.ActiveModelPool
	}
	evalCfg := cfg
	if normalizePoolMode(cfg.QuotaPoolMode) == PoolModeAuto {
		evalCfg.QuotaPoolMode = e.ResolveRuntimeEffectivePool(cfg, activePool)
		if e != nil && e.isClaudePoolImmortalViaRelay() && !quotaStalled {
			gemRecent, claudeRecent := e.RecentPoolActivity(poolActivityWindow)
			claudeInUse := claudeRecent || (!gemRecent && strings.EqualFold(strings.TrimSpace(activePool), PoolModeClaude))
			if claudeInUse {
				if !activeAccountHasPositiveClaude(sum, quota, hasQuota) {
					return evalCfg.QuotaPoolMode, "hạn mức Claude chạm 0% trên phiên Gộp chung"
				}
				if !gemRecent {
					return PoolModeClaude, ""
				}
				gemCfg := cfg
				gemCfg.QuotaPoolMode = PoolModeGemini
				_, gemReason := EvaluateAutoSwitchTriggerWithContext(sum, quota, hasQuota, gemCfg, quotaStalled, activeAgents, activeSubagents, maxPromptTokens)
				return PoolModeBoth, gemReason
			}
		}
	}
	return EvaluateAutoSwitchTriggerWithContext(sum, quota, hasQuota, evalCfg, quotaStalled, activeAgents, activeSubagents, maxPromptTokens)
}

func (e *Engine) hasHealthyBackupAbovePoolThreshold(excludeEmail string, cfg Config, pool string, modelID string) bool {
	if e == nil || e.deps.Store == nil || e.deps.Quotas == nil {
		return false
	}
	creds, err := e.deps.Store.ListAccountCredentials()
	if err != nil || len(creds) == 0 {
		return false
	}
	var healthSnap map[string]vault.TokenHealth
	if e.deps.Health != nil {
		healthSnap = e.deps.Health.Snapshot()
	}
	evalCfg := cfg
	evalCfg.QuotaPoolMode = pool
	var reqModels []string
	if m := strings.TrimSpace(modelID); m != "" {
		reqModels = []string{m}
	}
	qSnap := e.deps.Quotas.Snapshot()
	views := BuildAccountViewsForPool(creds, qSnap, healthSnap, excludeEmail, evalCfg, pool)
	exNorm := strings.ToLower(strings.TrimSpace(excludeEmail))
	for _, c := range views {
		if !c.Eligible || strings.EqualFold(strings.TrimSpace(c.Email), exNorm) {
			continue
		}
		if len(reqModels) > 0 {
			if q, ok := qSnap[strings.ToLower(strings.TrimSpace(c.Email))]; ok && !q.SupportsRequiredModels(reqModels) {
				continue
			}
		}
		return true
	}
	return false
}

func isPoolAtOrBelowBurstThreshold(q AccountQuota, cfg Config, pool string, now time.Time) bool {
	wkThr, fhThr := ComputePoolWindowThresholds(q.Tier, q, true, pool, cfg, 1, 0, 0, now)
	if strings.EqualFold(pool, PoolModeClaude) {
		if !q.HasClaudeQuota {
			return false
		}
		return math.Min(q.ClaudeWeeklyFraction-wkThr, q.ClaudeFiveHourFraction-fhThr) <= 1e-6
	}
	return math.Min(q.WeeklyFraction-wkThr, q.FiveHourFraction-fhThr) <= 1e-6
}
