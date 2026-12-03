package switcher

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/vault"
)

// EngineState describes the live operational phase of the Pure-Go switcher.
const (
	StateIdle            = "IDLE"
	StateWaitingIdle     = "WAITING_IDLE"
	StateSwitching       = "SWITCHING"
	StateRefreshingQuota = "REFRESHING_QUOTA"
)

// SwitchResult summarizes a completed manual or automatic switch operation.
type SwitchResult struct {
	FromEmail          string        `json:"from_email"`
	ToEmail            string        `json:"to_email"`
	Mode               string        `json:"mode"`
	Reason             string        `json:"reason,omitempty"`
	DurationMs         int64         `json:"duration_ms"`
	SnapshottedThreads int           `json:"snapshotted_threads"`
	HotSwapped         bool          `json:"hot_swapped,omitempty"`
	SwitchedAt         time.Time     `json:"switched_at"`
	Duration           time.Duration `json:"-"`
}

// SwitchEvent records recent switch transitions for telemetry and UI history.
type SwitchEvent struct {
	Timestamp  time.Time `json:"timestamp"`
	Mode       string    `json:"mode"`
	FromEmail  string    `json:"from_email"`
	ToEmail    string    `json:"to_email"`
	Success    bool      `json:"success"`
	Message    string    `json:"message"`
	DurationMs int64     `json:"duration_ms"`
}

// EngineStatus exposes live configuration, state, active account, active model pool, ranked candidates, and recent events.
type EngineStatus struct {
	State            string        `json:"state"`
	StatusMessage    string        `json:"status_message"`
	ActiveEmail      string        `json:"active_email"`
	ActiveModelLabel string        `json:"active_model_label,omitempty"`
	ActiveModelPool  string        `json:"active_model_pool,omitempty"`
	EffectivePool    string        `json:"effective_pool,omitempty"`
	RefreshDone      int           `json:"refresh_done,omitempty"`
	RefreshTotal     int           `json:"refresh_total,omitempty"`
	LastError        string        `json:"last_error,omitempty"`
	LastSwitchedAt   time.Time     `json:"last_switched_at,omitempty"`
	Config           Config        `json:"config"`
	Accounts         []Candidate   `json:"accounts"`
	Events           []SwitchEvent `json:"events"`
}

// EngineDeps wires external dependencies into the Pure-Go Switcher Engine (allowing full unit-test injection).
type EngineDeps struct {
	Store                 *vault.MultiStore
	Config                *ConfigStore
	Quotas                *QuotaStore
	IdleGate              *idlegate.Gate
	Health                *vault.HealthMonitor
	TimelineDirs          []string
	MaxAutoWaitIdle       time.Duration
	Refresher             TokenRefresher
	PreSwapLogoutLS       func(ctx context.Context)
	WriteCredentials      func(cred vault.StoredCredential) error
	HotSwapLS             func(ctx context.Context, targetEmail string) (verifiedEmail string, swapped bool, err error)
	RecycleLS             func(ctx context.Context, targetEmail string) (string, error)
	RecycleLSWithReassert func(ctx context.Context, targetEmail string, reassert func() error) (string, error)
	ReadStoredAccessToken func() string
	ReadStoredEmail       func() string
	ReadStoredWriterID    func() string
	QueryActiveSummary    func() *idlegate.UserQuotaCreditsSummary
	QueryActiveModels     func() []string
	QueryMaxContextTokens func() int
	CapturePreSwitch      func(ctx context.Context) int
	OnSwitched            func(targetEmail string)
	OnHotSwitched         func(targetEmail string)
	OnUISync              func(targetEmail string)
	AppStoragePath        string
	DismissOnboarding     func(ctx context.Context) (int, error)
	PrimeStepDelay        time.Duration
}

type refreshBatchFlight struct {
	done    chan struct{}
	updated int
	err     error
}

// Engine coordinates manual switches, threshold-driven auto-switches, and parallel background quota refreshes.
type Engine struct {
	deps EngineDeps

	switchMu         sync.Mutex
	autoMu           sync.Mutex
	batchRefreshMu   sync.Mutex
	batchFlight      *refreshBatchFlight
	resetRefreshMu   sync.Mutex
	lastResetRefresh map[string]time.Time
	primeMu          sync.Mutex
	primeWorkerMu    sync.Mutex
	primeRunning     bool
	primeRerun       bool
	primeCooldownMu  sync.Mutex
	lastPrimeAttempt map[string]time.Time

	stateMu             sync.RWMutex
	state               string
	statusMsg           string
	lastErr             string
	lastSwitchedAt      time.Time
	pinnedEmail         string
	pinnedBySwitcher    bool
	lastOnboardingEmail string
	refreshDone         int
	refreshTotal        int
	events              []SwitchEvent
}

// NewEngine constructs a Pure-Go Switcher Engine with production defaults for any omitted OS callbacks.
func NewEngine(deps EngineDeps) *Engine {
	hasMockedOS := deps.WriteCredentials != nil || deps.RecycleLS != nil || deps.RecycleLSWithReassert != nil || deps.HotSwapLS != nil
	if deps.Config == nil {
		deps.Config = NewConfigStore("")
	}
	if deps.Quotas == nil {
		deps.Quotas = NewQuotaStore("", "")
	}
	if deps.WriteCredentials == nil {
		deps.WriteCredentials = DefaultWriteCompositeCredentials
	}
	if !hasMockedOS && deps.ReadStoredAccessToken == nil {
		deps.ReadStoredAccessToken = DefaultReadWinCredAccessToken
	}
	if !hasMockedOS && deps.ReadStoredEmail == nil {
		deps.ReadStoredEmail = DefaultReadWinCredEmail
	}
	if !hasMockedOS && deps.ReadStoredWriterID == nil {
		deps.ReadStoredWriterID = DefaultReadWinCredWriterID
	}
	if !hasMockedOS && deps.PreSwapLogoutLS == nil {
		deps.PreSwapLogoutLS = DefaultPreSwapLogoutLanguageServer
	}
	if deps.RecycleLSWithReassert == nil {
		if deps.RecycleLS != nil {
			legacyRecycle := deps.RecycleLS
			deps.RecycleLSWithReassert = func(ctx context.Context, targetEmail string, _ func() error) (string, error) {
				return legacyRecycle(ctx, targetEmail)
			}
		} else {
			if deps.HotSwapLS == nil {
				deps.HotSwapLS = DefaultTryHotSwapLanguageServer
			}
			deps.RecycleLSWithReassert = DefaultRecycleLanguageServerWithReassert
			deps.RecycleLS = DefaultRecycleLanguageServer
		}
	}
	if deps.QueryActiveSummary == nil {
		deps.QueryActiveSummary = idlegate.QueryDefaultUserStatusSummary
	}
	if !hasMockedOS && deps.QueryActiveModels == nil {
		deps.QueryActiveModels = idlegate.QueryDefaultActiveConversationModels
	}
	if !hasMockedOS && deps.QueryMaxContextTokens == nil {
		deps.QueryMaxContextTokens = idlegate.QueryDefaultMaxActiveContextTokens
	}
	if !hasMockedOS && strings.TrimSpace(deps.AppStoragePath) == "" {
		deps.AppStoragePath = DefaultAppStoragePath()
	}
	if !hasMockedOS && deps.DismissOnboarding == nil {
		deps.DismissOnboarding = DismissOnboardingModal
	}
	return &Engine{
		deps:             deps,
		state:            StateIdle,
		statusMsg:        "Sẵn sàng chuyển đổi tài khoản Pure-Go",
		lastResetRefresh: make(map[string]time.Time),
	}
}

func (e *Engine) setState(state string, msg string, lastErr string) {
	e.stateMu.Lock()
	e.state = state
	e.statusMsg = msg
	e.lastErr = lastErr
	e.stateMu.Unlock()
}

func (e *Engine) appendEvent(ev SwitchEvent) {
	e.stateMu.Lock()
	if ev.Success {
		e.lastSwitchedAt = ev.Timestamp
	}
	e.events = append(e.events, ev)
	if len(e.events) > 25 {
		e.events = e.events[len(e.events)-25:]
	}
	e.stateMu.Unlock()
}

// Status returns a complete live snapshot of the switcher engine and ranked account list.
func (e *Engine) Status() EngineStatus {
	cfg := e.deps.Config.Get()
	var activeEmail, activeModelLabel, activeModelPool string
	if sum := e.deps.QueryActiveSummary(); sum != nil {
		activeEmail = strings.ToLower(strings.TrimSpace(sum.Email))
		activeModelLabel = sum.ActiveModelLabel
		activeModelPool = sum.ActiveModelPool
		e.deps.Quotas.UpdateFromLiveSummary(sum)
	}
	effectivePool := ResolveEffectivePool(cfg.QuotaPoolMode, activeModelPool)

	var creds []vault.StoredCredential
	if e.deps.Store != nil {
		creds, _ = e.deps.Store.ListAccountCredentials()
	}
	var healthSnap map[string]vault.TokenHealth
	if e.deps.Health != nil {
		healthSnap = e.deps.Health.Snapshot()
	}
	views := BuildAccountViewsForPool(creds, e.deps.Quotas.Snapshot(), healthSnap, activeEmail, cfg, activeModelPool)

	e.stateMu.RLock()
	st := EngineStatus{
		State:            e.state,
		StatusMessage:    e.statusMsg,
		ActiveEmail:      activeEmail,
		ActiveModelLabel: activeModelLabel,
		ActiveModelPool:  activeModelPool,
		EffectivePool:    effectivePool,
		RefreshDone:      e.refreshDone,
		RefreshTotal:     e.refreshTotal,
		LastError:        e.lastErr,
		LastSwitchedAt:   e.lastSwitchedAt,
		Config:           cfg,
		Accounts:         views,
		Events:           append([]SwitchEvent(nil), e.events...),
	}
	e.stateMu.RUnlock()
	return st
}

// SwitchManual immediately switches to targetEmail (or smart-picks the #1 Weekly+5h candidate with automatic failover
// across backup candidates if a candidate's token is revoked), snapshotting and resuming active agent conversations.
func (e *Engine) SwitchManual(ctx context.Context, targetEmail string) (SwitchResult, error) {
	e.switchMu.Lock()
	defer e.switchMu.Unlock()

	activeEmail, activePool := e.currentActiveContext()
	target := strings.ToLower(strings.TrimSpace(targetEmail))

	// Guard against manually switching onto a disabled ("off") account!
	if target != "" && e.deps.Store != nil {
		if existingCred, gErr := e.deps.Store.GetAccountCredential(target); gErr == nil && strings.EqualFold(existingCred.Status, "off") {
			err := fmt.Errorf("tài khoản %s đang ở trạng thái TẮT (hãy bấm Bật trước khi chuyển)", target)
			e.setState(StateIdle, err.Error(), err.Error())
			return SwitchResult{}, err
		}
	}

	// Safe fast no-op if clicking "Chuyển" on the account already running in RAM
	if target != "" && activeEmail != "" && strings.EqualFold(target, activeEmail) {
		msg := fmt.Sprintf("✅ Tài khoản %s hiện đang hoạt động", target)
		e.setState(StateIdle, msg, "")
		return SwitchResult{
			FromEmail:  activeEmail,
			ToEmail:    target,
			Mode:       "manual",
			Reason:     "already_active",
			SwitchedAt: time.Now(),
		}, nil
	}

	if target == "" {
		cred, err := e.selectAndPrepareCandidate(ctx, activeEmail, activePool)
		if err != nil {
			e.setState(StateIdle, "Không tìm thấy tài khoản dự phòng hợp lệ", err.Error())
			return SwitchResult{}, err
		}
		return e.executePreparedSwitchLocked(ctx, activeEmail, cred, "manual", "manual_smart_pick")
	}

	cred, err := e.prepareCredential(ctx, target)
	if err != nil {
		e.failSwitch(time.Now(), activeEmail, target, "manual", err)
		return SwitchResult{}, err
	}
	return e.executePreparedSwitchLocked(ctx, activeEmail, cred, "manual", "manual_click")
}

// IsActiveEmail reports whether email matches the currently running Antigravity IDE account.
func (e *Engine) IsActiveEmail(email string) bool {
	target := strings.ToLower(strings.TrimSpace(email))
	if target == "" {
		return false
	}
	activeEmail, _ := e.currentActiveContext()
	return activeEmail != "" && strings.EqualFold(activeEmail, target)
}

// GetAccountQuota retrieves the latest cached AccountQuota entry for email from QuotaStore.
func (e *Engine) GetAccountQuota(email string) (AccountQuota, bool) {
	if e == nil || e.deps.Quotas == nil {
		return AccountQuota{}, false
	}
	return e.deps.Quotas.Get(email)
}

// EvacuateIfActiveDisabled clears any pinned reference to disabledEmail and, if disabledEmail is currently
// active in Antigravity, safely evacuates the session onto the #1 ranked enabled ("on") account.
func (e *Engine) EvacuateIfActiveDisabled(ctx context.Context, disabledEmail string) (bool, string, error) {
	target := strings.ToLower(strings.TrimSpace(disabledEmail))
	if target == "" {
		return false, "", nil
	}
	e.stateMu.Lock()
	if strings.EqualFold(e.pinnedEmail, target) {
		e.pinnedEmail = ""
		e.pinnedBySwitcher = false
	}
	e.stateMu.Unlock()

	activeEmail, _ := e.currentActiveContext()
	if activeEmail == "" || !strings.EqualFold(activeEmail, target) {
		return false, "", nil
	}

	if e.deps.IdleGate != nil {
		gst := e.deps.IdleGate.Status()
		if gst.Enabled && gst.GateLocked {
			e.setState(StateWaitingIdle, fmt.Sprintf("⏸️ Đã tắt %s — đang chờ nhịp an toàn để sơ tán sang tài khoản dự phòng...", target), "")
			waitCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
			_, _ = e.deps.IdleGate.WaitUntilIdle(waitCtx)
			cancel()
		}
	}

	e.switchMu.Lock()
	defer e.switchMu.Unlock()

	curActive, curPool := e.currentActiveContext()
	if curActive != "" && !strings.EqualFold(curActive, target) {
		return false, curActive, nil
	}
	cred, err := e.selectAndPrepareCandidate(ctx, target, curPool)
	if err != nil {
		e.setState(StateIdle, fmt.Sprintf("Đã tắt %s nhưng không tìm thấy tài khoản BẬT thay thế", target), err.Error())
		return false, "", err
	}
	res, err := e.executePreparedSwitchLocked(ctx, target, cred, "auto", "disabled_evacuation")
	if err != nil {
		return false, "", err
	}
	return true, res.ToEmail, nil
}

// EvacuateIfActiveDowngraded evacuates the currently running Antigravity IDE session onto a paid PRO/ULTRA
// backup account whenever the active account's subscription has downgraded to FREE while paid accounts exist.
func (e *Engine) EvacuateIfActiveDowngraded(ctx context.Context, downgradedEmail string) (bool, string, error) {
	target := strings.ToLower(strings.TrimSpace(downgradedEmail))
	if target == "" || e.deps.Store == nil {
		return false, "", nil
	}
	activeEmail, curPool := e.currentActiveContext()
	if activeEmail == "" || !strings.EqualFold(activeEmail, target) {
		return false, "", nil
	}
	ranked, err := e.rankCandidates(target, curPool)
	if err != nil || len(ranked) == 0 {
		return false, "", nil
	}
	hasPaidCand := false
	for _, r := range ranked {
		if tierRank(r.Tier) >= 2 {
			hasPaidCand = true
			break
		}
	}
	if !hasPaidCand {
		return false, "", nil
	}

	e.stateMu.Lock()
	if strings.EqualFold(e.pinnedEmail, target) {
		e.pinnedEmail = ""
		e.pinnedBySwitcher = false
	}
	e.stateMu.Unlock()

	if e.deps.HotSwapLS == nil {
		_ = e.waitAutoIdleIfBusy(ctx, "downgraded_free_evacuation")
	}

	e.switchMu.Lock()
	defer e.switchMu.Unlock()

	nowActive, nowPool := e.currentActiveContext()
	if nowActive != "" && !strings.EqualFold(nowActive, target) {
		return false, nowActive, nil
	}
	cred, prepErr := e.selectAndPrepareCandidate(ctx, target, nowPool)
	if prepErr != nil {
		return false, "", prepErr
	}
	res, swErr := e.executePreparedSwitchLocked(ctx, target, cred, "auto", "downgraded_free_evacuation")
	if swErr != nil {
		return false, "", swErr
	}
	return true, res.ToEmail, nil
}

// AdaptiveSwitchPlan captures concurrency-aware proactive threshold headroom and safe switch timing budgets.
type AdaptiveSwitchPlan struct {
	EffectiveThreshold   float64
	MaxIdleWait          time.Duration
	SubagentSettleBudget time.Duration
}

// ComputeAdaptiveSwitchPlan dynamically adapts the proactive quota threshold and safe boundary wait window
// according to how many root agents and child subagents are concurrently active.
func ComputeAdaptiveSwitchPlan(cfg Config, activeAgents int, activeSubagents int, currentFrac float64) AdaptiveSwitchPlan {
	base := cfg.QuotaThreshold
	if base <= 0 {
		base = 0.20
	}
	extraAgents := 0
	if activeAgents > 1 {
		extraAgents = activeAgents - 1
	}
	headroom := float64(extraAgents)*0.015 + float64(activeSubagents)*0.020
	if headroom > 0.08 {
		headroom = 0.08
	}
	eff := base + headroom
	if eff > 0.95 {
		eff = 0.95
	}

	var maxWait time.Duration
	switch {
	case currentFrac > 0 && currentFrac <= 0.06:
		maxWait = 8 * time.Second
	case activeAgents <= 1 && activeSubagents == 0:
		maxWait = 30 * time.Second
	default:
		maxWait = 18 * time.Second
	}

	subBudget := 25 * time.Second
	if currentFrac > 0 && currentFrac <= 0.07 {
		subBudget = 4 * time.Second
	}
	return AdaptiveSwitchPlan{
		EffectiveThreshold:   eff,
		MaxIdleWait:          maxWait,
		SubagentSettleBudget: subBudget,
	}
}

func (e *Engine) realActivePoolFraction() float64 {
	curFrac := 0.20
	has := false
	sum := e.deps.QueryActiveSummary()
	if sum != nil {
		if sum.HasActiveModelQuota {
			curFrac = sum.ActiveModelFraction
			has = true
		} else if sum.HasModelQuota {
			curFrac = sum.MinModelFraction
			has = true
		}
		if e.deps.Quotas != nil && strings.TrimSpace(sum.Email) != "" {
			if q, ok := e.deps.Quotas.Get(sum.Email); ok && (q.ProjectID != "" || q.WeeklyReset != "" || q.FiveHourReset != "" || q.ClaudeWeeklyReset != "" || q.ClaudeFiveHourReset != "") {
				effPool := ResolveEffectivePool(e.deps.Config.Get().QuotaPoolMode, sum.ActiveModelPool)
				var qFrac float64
				switch effPool {
				case PoolModeClaude:
					qFrac = math.Min(q.ClaudeWeeklyFraction, q.ClaudeFiveHourFraction)
				case PoolModeBoth:
					qFrac = math.Min(math.Min(q.WeeklyFraction, q.FiveHourFraction), math.Min(q.ClaudeWeeklyFraction, q.ClaudeFiveHourFraction))
				default:
					qFrac = math.Min(q.WeeklyFraction, q.FiveHourFraction)
				}
				if !has || qFrac < curFrac {
					curFrac = qFrac
				}
			}
		}
	}
	return curFrac
}

func (e *Engine) waitAutoIdleIfBusy(ctx context.Context, reason string) error {
	if e.deps.IdleGate == nil {
		return nil
	}
	gst := e.deps.IdleGate.Status()
	if !gst.Enabled || (!gst.Busy && !gst.GateLocked) || gst.QuotaStalled {
		return nil
	}
	curFrac := e.realActivePoolFraction()
	plan := ComputeAdaptiveSwitchPlan(e.deps.Config.Get(), gst.ActiveAgentCount, gst.ActiveSubagentCount, curFrac)
	waitBudget := plan.MaxIdleWait
	if e.deps.MaxAutoWaitIdle > 0 {
		waitBudget = e.deps.MaxAutoWaitIdle
	}
	e.setState(
		StateWaitingIdle,
		fmt.Sprintf("⏳ Đang canh điểm chuyển an toàn (%d Agent, %d Subagent · %s)...", gst.ActiveAgentCount, gst.ActiveSubagentCount, reason),
		"",
	)
	waitCtx, cancelWait := context.WithTimeout(ctx, waitBudget)
	_, ok := e.deps.IdleGate.WaitUntilIdle(waitCtx)
	cancelWait()
	if !ok && ctx.Err() != nil {
		e.setState(StateIdle, "Đã hủy chờ tự động chuyển", "")
		return ctx.Err()
	}
	return nil
}

// TriggerAutoSwitch executes zero-interruption RAM Hot-Swap immediately when HotSwapLS is configured (avoiding
// unnecessary 18s-30s delays behind background workers like FL64.exe), falling back to bounded Idle-Gate waiting
// only when language_server must be recycled.
func (e *Engine) TriggerAutoSwitch(ctx context.Context, reason string) (SwitchResult, error) {
	if !e.autoMu.TryLock() {
		return SwitchResult{}, nil
	}
	defer e.autoMu.Unlock()

	// Only block up-front on IdleGate when HotSwapLS is unavailable (legacy RecycleLS-only mode);
	// when HotSwapLS is available, executePreparedSwitchLocked attempts RAM Hot-Swap immediately and
	// waits on IdleGate ONLY if HotSwapLS fails and must recycle language_server.exe.
	if e.deps.HotSwapLS == nil {
		if err := e.waitAutoIdleIfBusy(ctx, reason); err != nil {
			return SwitchResult{}, err
		}
	}

	e.switchMu.Lock()
	defer e.switchMu.Unlock()

	activeEmail, activePool := e.currentActiveContext()
	cred, err := e.selectAndPrepareCandidate(ctx, activeEmail, activePool)
	if err != nil {
		e.setState(StateIdle, "Không còn tài khoản dự phòng đủ điều kiện để tự động chuyển", "")
		return SwitchResult{}, err
	}

	return e.executePreparedSwitchLocked(ctx, activeEmail, cred, "auto", reason)
}

func (e *Engine) currentActiveContext() (string, string) {
	if sum := e.deps.QueryActiveSummary(); sum != nil {
		e.deps.Quotas.UpdateFromLiveSummary(sum)
		return strings.ToLower(strings.TrimSpace(sum.Email)), sum.ActiveModelPool
	}
	return "", ""
}

func (e *Engine) rankCandidates(activeEmail string, activePool string) ([]Candidate, error) {
	if e.deps.Store == nil {
		return nil, errors.New("chưa cấu hình kho tài khoản")
	}
	creds, err := e.deps.Store.ListAccountCredentials()
	if err != nil {
		return nil, err
	}
	var healthSnap map[string]vault.TokenHealth
	if e.deps.Health != nil {
		healthSnap = e.deps.Health.Snapshot()
	}
	var reqModels []string
	if e.deps.QueryActiveModels != nil {
		reqModels = e.deps.QueryActiveModels()
	}
	ranked := RankCandidatesForPoolAndModels(creds, e.deps.Quotas.Snapshot(), healthSnap, activeEmail, e.deps.Config.Get(), activePool, reqModels)
	if len(ranked) == 0 {
		return nil, errors.New("không có tài khoản dự phòng nào đang BẬT và hợp lệ")
	}
	return ranked, nil
}

// selectAndPrepareCandidate iterates ranked candidates and automatically fails over to the next candidate
// if the top candidate's refresh_token fails validation/refresh.
func (e *Engine) selectAndPrepareCandidate(ctx context.Context, activeEmail string, activePool string) (vault.StoredCredential, error) {
	ranked, err := e.rankCandidates(activeEmail, activePool)
	if err != nil {
		return vault.StoredCredential{}, err
	}
	limit := len(ranked)
	if limit > 5 {
		limit = 5
	}
	var lastErr error
	for i := 0; i < limit; i++ {
		cred, pErr := e.prepareCredential(ctx, ranked[i].Email)
		if pErr == nil {
			return cred, nil
		}
		lastErr = pErr
	}
	return vault.StoredCredential{}, lastErr
}

func (e *Engine) prepareCredential(ctx context.Context, targetEmail string) (vault.StoredCredential, error) {
	if e.deps.Store == nil {
		return vault.StoredCredential{}, errors.New("chưa cấu hình kho tài khoản")
	}
	cred, err := e.deps.Store.GetAccountCredential(targetEmail)
	if err != nil {
		return vault.StoredCredential{}, err
	}

	needsRefresh := strings.TrimSpace(cred.AccessToken) == "" || cred.Expiry.IsZero() || time.Until(cred.Expiry) < 25*time.Minute
	if needsRefresh && e.deps.Refresher != nil {
		refCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		refAcc, refErr := e.deps.Refresher(refCtx, cred.RefreshToken)
		cancel()
		if refErr == nil && strings.TrimSpace(refAcc.AccessToken) != "" {
			cred.AccessToken = strings.TrimSpace(refAcc.AccessToken)
			if strings.TrimSpace(refAcc.RefreshToken) != "" {
				cred.RefreshToken = strings.TrimSpace(refAcc.RefreshToken)
			}
			cred.Expiry = refAcc.Expiry
			wasOff := strings.EqualFold(cred.Status, "off")
			_ = e.deps.Store.SaveAuthenticatedAccount(vault.AccountInput{
				Email:        cred.Email,
				AccessToken:  cred.AccessToken,
				RefreshToken: cred.RefreshToken,
				ExpiresIn:    refAcc.ExpiresIn,
				Expiry:       cred.Expiry,
				Tier:         cred.Tier,
				ProjectID:    cred.ProjectID,
			})
			if wasOff {
				_ = e.deps.Store.SetAccountStatus(cred.Email, "off")
			}
			if e.deps.Health != nil {
				e.deps.Health.RecordOutcome(cred.Email, cred.Expiry, true, nil)
			}
		} else if refErr != nil {
			if e.deps.Health != nil {
				e.deps.Health.RecordOutcome(cred.Email, cred.Expiry, false, refErr)
			}
			lowErr := strings.ToLower(refErr.Error())
			if strings.Contains(lowErr, "invalid_grant") {
				return vault.StoredCredential{}, fmt.Errorf("token của %s đã hết hạn/bị thu hồi (cần Re-OAuth): %w", targetEmail, refErr)
			}
			// Fallback to cached AccessToken if still valid (> 2m) during transient network hiccups
			if strings.TrimSpace(cred.AccessToken) == "" || cred.Expiry.IsZero() || time.Until(cred.Expiry) <= 2*time.Minute {
				return vault.StoredCredential{}, fmt.Errorf("làm mới token của %s thất bại: %w", targetEmail, refErr)
			}
		}
	}
	return cred, nil
}

// waitOptimalSwitchBoundary waits for active subagents (highest protection priority) and fast child commands
// (git/go/pwsh) to finish cleanly before recycling language_server.
func (e *Engine) waitOptimalSwitchBoundary(ctx context.Context, mode string) {
	if e.deps.IdleGate == nil {
		return
	}
	gst := e.deps.IdleGate.Status()
	if gst.QuotaStalled || (gst.ActiveRanCount <= 0 && gst.ActiveSubagentCount <= 0) {
		return
	}

	subBudget := 25 * time.Second
	if mode == "manual" {
		subBudget = 6 * time.Second
	}
	if e.deps.MaxAutoWaitIdle > 0 && e.deps.MaxAutoWaitIdle < time.Second {
		subBudget = 600 * time.Millisecond
	}
	if e.realActivePoolFraction() <= 0.06 && subBudget > 4*time.Second {
		subBudget = 4 * time.Second
	}

	ranDeadline := time.Now().Add(3000 * time.Millisecond)
	subDeadline := time.Now().Add(subBudget)
	pollStep := 150 * time.Millisecond
	if e.deps.MaxAutoWaitIdle > 0 && e.deps.MaxAutoWaitIdle < time.Second {
		pollStep = 20 * time.Millisecond
	}

	for {
		cur := e.deps.IdleGate.Status()
		if cur.QuotaStalled {
			return
		}
		now := time.Now()
		needSub := cur.ActiveSubagentCount > 0 && now.Before(subDeadline)
		needRan := cur.ActiveRanCount > 0 && now.Before(ranDeadline)
		if !needSub && !needRan {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(pollStep):
		}
	}
}

func (e *Engine) executePreparedSwitchLocked(ctx context.Context, fromEmail string, cred vault.StoredCredential, mode string, reason string) (SwitchResult, error) {
	targetEmail := strings.ToLower(strings.TrimSpace(cred.Email))
	start := time.Now()
	e.setState(StateSwitching, fmt.Sprintf("⚡ Đang chuyển sang %s...", targetEmail), "")
	e.logTimeline(start, 0, "SWITCH_START", fmt.Sprintf("Bắt đầu chuyển tài khoản (%s) từ %s sang %s", mode, nonEmptyEmail(fromEmail), targetEmail))

	// 0. If attempting RAM Hot-Swap, invoke AuthLogoutRPC BEFORE writing WinCred so language_server cancels
	// previous postAuthInit / RefreshingTokenSource goroutines (eliminating 55-minute onTokenRefreshed RAM hijacks).
	if e.deps.HotSwapLS != nil && e.deps.PreSwapLogoutLS != nil {
		e.deps.PreSwapLogoutLS(ctx)
	}

	// 1. Pre-sync Antigravity's app_storage.json onboarding email BEFORE swapping credentials / recycling LS
	// so window reloads never trigger the "One last thing before getting started…" modal.
	e.syncOnboardingState(targetEmail, false)

	// 1b. Write target credential to WinCred + standalone/CLI fallbacks BEFORE attempting in-RAM hot-swap
	if err := e.deps.WriteCredentials(cred); err != nil {
		e.failSwitch(start, fromEmail, targetEmail, mode, err)
		return SwitchResult{}, err
	}
	e.stateMu.Lock()
	e.pinnedEmail = targetEmail
	e.pinnedBySwitcher = true
	e.stateMu.Unlock()
	e.logTimeline(start, time.Since(start), "WINCRED_WRITE", fmt.Sprintf("Đã ghi token mới của %s vào WinCred", targetEmail))

	// 2. Try zero-restart RAM Hot-Swap immediately (no need to wait on child commands since LS is NOT killed!)
	hotSwapped := false
	snapCount := 0
	var verifiedEmail string
	if e.deps.HotSwapLS != nil {
		if em, ok, _ := e.deps.HotSwapLS(ctx, targetEmail); ok && strings.TrimSpace(em) != "" {
			hotSwapped = true
			verifiedEmail = em
			e.logTimeline(start, time.Since(start), "HOT_SWAP_RAM", fmt.Sprintf("Đổi nóng trực tiếp trên RAM không tắt Language Server: %s", verifiedEmail))
			if sum := e.deps.QueryActiveSummary(); sum != nil {
				e.deps.Quotas.UpdateFromLiveSummary(sum)
			}
		}
	}

	// 3. Fallback to clean Language Server recycle ONLY if RAM session refused live external sync
	if !hotSwapped {
		if mode == "auto" && e.deps.HotSwapLS != nil {
			if wErr := e.waitAutoIdleIfBusy(ctx, reason); wErr != nil {
				return SwitchResult{}, wErr
			}
		}
		e.waitOptimalSwitchBoundary(ctx, mode)
		if e.deps.CapturePreSwitch != nil {
			snapCount = e.deps.CapturePreSwitch(ctx)
		}
		e.logTimeline(start, time.Since(start), "SNAPSHOT_DONE", fmt.Sprintf("Đã snapshot desktop=%d thread(s)", snapCount))

		var err error
		verifiedEmail, err = e.deps.RecycleLSWithReassert(ctx, targetEmail, func() error {
			return e.deps.WriteCredentials(cred)
		})
		if err != nil {
			e.failSwitch(start, fromEmail, targetEmail, mode, err)
			return SwitchResult{}, err
		}
		e.logTimeline(start, time.Since(start), "KILL_LS", "Language Server đã được khởi động lại sạch")
	}
	e.logTimeline(start, time.Since(start), "RAM_CHECK_DONE", fmt.Sprintf("Xác thực RAM thành công: %s", verifiedEmail))

	// Auto-dismiss post-onboarding terms modal in background if in-memory UI cache triggered it during Hot-Swap
	e.syncOnboardingState(targetEmail, true)

	dur := time.Since(start)
	e.logTimeline(start, dur, "SWITCH_SUCCESS", fmt.Sprintf("Chuyển sang %s thành công hoàn tất", targetEmail))

	var msg string
	switch {
	case hotSwapped:
		msg = fmt.Sprintf("✅ Đã đổi nóng trên RAM sang %s (%dms) · 0 ngắt quãng", targetEmail, dur.Milliseconds())
	case snapCount > 0 && e.deps.Config.Get().AutoResumeStalled:
		msg = fmt.Sprintf("✅ Đã chuyển sang %s (%dms) · tiếp tục %d phiên agent", targetEmail, dur.Milliseconds(), snapCount)
	default:
		msg = fmt.Sprintf("✅ Đã chuyển sang %s (%dms)", targetEmail, dur.Milliseconds())
	}
	e.setState(StateIdle, msg, "")
	e.appendEvent(SwitchEvent{
		Timestamp:  time.Now(),
		Mode:       mode,
		FromEmail:  fromEmail,
		ToEmail:    targetEmail,
		Success:    true,
		Message:    msg,
		DurationMs: dur.Milliseconds(),
	})

	if e.deps.Config.Get().AutoResumeStalled {
		if hotSwapped {
			if e.deps.OnHotSwitched != nil {
				e.deps.OnHotSwitched(targetEmail)
			}
		} else if e.deps.OnSwitched != nil {
			e.deps.OnSwitched(targetEmail)
		}
	}

	if e.deps.OnUISync != nil {
		e.deps.OnUISync(targetEmail)
	}

	// Automatically pre-warm any newly promoted Top-N standby 5h candidate in the background
	e.TriggerAutoPrimeAsync()

	return SwitchResult{
		FromEmail:          fromEmail,
		ToEmail:            targetEmail,
		Mode:               mode,
		Reason:             reason,
		DurationMs:         dur.Milliseconds(),
		SnapshottedThreads: snapCount,
		HotSwapped:         hotSwapped,
		SwitchedAt:         time.Now(),
		Duration:           dur,
	}, nil
}

func (e *Engine) failSwitch(start time.Time, fromEmail, targetEmail, mode string, err error) {
	dur := time.Since(start)
	e.logTimeline(start, dur, "SWITCH_FAILED", fmt.Sprintf("Thất bại: %v", err))
	e.setState(StateIdle, fmt.Sprintf("Chuyển sang %s chưa thành công", targetEmail), err.Error())
	e.appendEvent(SwitchEvent{
		Timestamp:  time.Now(),
		Mode:       mode,
		FromEmail:  fromEmail,
		ToEmail:    targetEmail,
		Success:    false,
		Message:    err.Error(),
		DurationMs: dur.Milliseconds(),
	})
}

func nonEmptyEmail(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(unknown)"
	}
	return s
}

func (e *Engine) logTimeline(now time.Time, elapsed time.Duration, tag string, msg string) {
	if len(e.deps.TimelineDirs) == 0 {
		return
	}
	ts := time.Now().Format("15:04:05.000")
	var line string
	if tag == "SWITCH_START" {
		line = fmt.Sprintf("[%s] [%-16s] %s\n", ts, tag, msg)
	} else {
		line = fmt.Sprintf("[%s] [+%7dms] [%-16s] %s\n", ts, elapsed.Milliseconds(), tag, msg)
	}
	fname := now.Format("2006-01-02") + "_switch_timeline.log"
	for _, dir := range e.deps.TimelineDirs {
		if strings.TrimSpace(dir) == "" {
			continue
		}
		if os.MkdirAll(dir, 0o700) != nil {
			continue
		}
		f, err := os.OpenFile(filepath.Join(dir, fname), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			continue
		}
		_, _ = f.WriteString(line)
		_ = f.Close()
	}
}

func (e *Engine) syncAccountTierToStore(cred vault.StoredCredential, q AccountQuota) {
	if e.deps.Store == nil {
		return
	}
	liveTier := strings.ToUpper(strings.TrimSpace(q.Tier))
	liveProj := strings.TrimSpace(q.ProjectID)
	if liveTier == "" && liveProj == "" {
		return
	}
	if !strings.EqualFold(strings.TrimSpace(cred.Tier), liveTier) || (liveProj != "" && strings.TrimSpace(cred.ProjectID) != liveProj) {
		_ = e.deps.Store.UpdateAccountTierAndProject(cred.Email, liveTier, liveProj)
	}
}

// RefreshQuotas performs the unified account refresh pipeline:
// 1) Synchronizes accounts across mirrored stores (when email == ""),
// 2) Validates/refreshes OAuth tokens (updating HealthMonitor for both ON and OFF accounts, including 401 retry),
// 3) Fetches live Tier + Gemini/Claude·GPT quotas + AI Credits for ALL accounts (both ON and OFF) and syncs Tier changes to disk.
func (e *Engine) RefreshQuotas(ctx context.Context, email string) (int, error) {
	if e.deps.Store == nil {
		return 0, errors.New("chưa cấu hình kho tài khoản")
	}
	makeRefresher := func(cred vault.StoredCredential, didRefresh *bool, latestExpiry *time.Time) TokenRefresher {
		if e.deps.Refresher == nil {
			return nil
		}
		return func(rCtx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			acc, err := e.deps.Refresher(rCtx, rt)
			if err == nil && strings.TrimSpace(acc.AccessToken) != "" {
				*didRefresh = true
				*latestExpiry = acc.Expiry
				bestTier := cred.Tier
				if e.deps.Quotas != nil {
					if qExisting, ok := e.deps.Quotas.Get(cred.Email); ok && strings.TrimSpace(qExisting.Tier) != "" {
						bestTier = qExisting.Tier
					}
				}
				_ = e.deps.Store.SaveAuthenticatedAccount(vault.AccountInput{
					Email:        cred.Email,
					AccessToken:  acc.AccessToken,
					RefreshToken: firstNonEmpty(acc.RefreshToken, cred.RefreshToken),
					ExpiresIn:    acc.ExpiresIn,
					Expiry:       acc.Expiry,
					Tier:         bestTier,
					ProjectID:    cred.ProjectID,
				})
				if strings.EqualFold(cred.Status, "off") {
					_ = e.deps.Store.SetAccountStatus(cred.Email, "off")
				}
			}
			return acc, err
		}
	}

	target := strings.ToLower(strings.TrimSpace(email))
	if target != "" {
		cred, err := e.deps.Store.GetAccountCredential(target)
		if err != nil {
			return 0, err
		}
		didRefresh := false
		latestExpiry := cred.Expiry
		q, err := e.deps.Quotas.FetchAccountQuota(ctx, cred, makeRefresher(cred, &didRefresh, &latestExpiry))
		if e.deps.Health != nil {
			e.deps.Health.RecordOutcome(cred.Email, latestExpiry, didRefresh, err)
		}
		if err != nil {
			if q.Tier != "" {
				e.syncAccountTierToStore(cred, q)
			}
			return 0, err
		}
		e.syncAccountTierToStore(cred, q)
		return 1, nil
	}

	return e.runCoalescedBatchRefresh(ctx, makeRefresher)
}

func (e *Engine) runCoalescedBatchRefresh(
	ctx context.Context,
	makeRefresher func(cred vault.StoredCredential, didRefresh *bool, latestExpiry *time.Time) TokenRefresher,
) (int, error) {
	e.batchRefreshMu.Lock()
	if e.batchFlight != nil {
		flight := e.batchFlight
		e.batchRefreshMu.Unlock()
		select {
		case <-flight.done:
			return flight.updated, flight.err
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	flight := &refreshBatchFlight{done: make(chan struct{})}
	e.batchFlight = flight
	e.batchRefreshMu.Unlock()

	defer func() {
		close(flight.done)
		e.batchRefreshMu.Lock()
		if e.batchFlight == flight {
			e.batchFlight = nil
		}
		e.batchRefreshMu.Unlock()
	}()

	flight.updated, flight.err = e.executeParallelRefreshBatch(ctx, makeRefresher)
	return flight.updated, flight.err
}

func (e *Engine) executeParallelRefreshBatch(
	ctx context.Context,
	makeRefresher func(cred vault.StoredCredential, didRefresh *bool, latestExpiry *time.Time) TokenRefresher,
) (int, error) {
	e.stateMu.Lock()
	prevMsg := e.statusMsg
	if e.state == StateIdle {
		e.state = StateRefreshingQuota
		e.statusMsg = "🔄 Đang đồng bộ kho & cập nhật nhanh..."
	}
	e.refreshDone = 0
	e.refreshTotal = 0
	e.stateMu.Unlock()

	defer func() {
		e.stateMu.Lock()
		e.refreshDone = 0
		e.refreshTotal = 0
		if e.state == StateRefreshingQuota {
			e.state = StateIdle
			e.statusMsg = prevMsg
		}
		e.stateMu.Unlock()
	}()

	_, _ = e.deps.Store.SyncExistingAccountsAcrossStores()
	creds, err := e.deps.Store.ListAccountCredentials()
	if err != nil {
		return 0, err
	}

	activeEmail, _ := e.currentActiveContext()
	if activeEmail != "" && len(creds) > 1 {
		for idx, c := range creds {
			if idx > 0 && strings.EqualFold(c.Email, activeEmail) {
				reordered := make([]vault.StoredCredential, 0, len(creds))
				reordered = append(reordered, c)
				reordered = append(reordered, creds[:idx]...)
				reordered = append(reordered, creds[idx+1:]...)
				creds = reordered
				break
			}
		}
	}

	total := len(creds)
	e.stateMu.Lock()
	e.refreshTotal = total
	e.refreshDone = 0
	if e.state == StateRefreshingQuota {
		e.statusMsg = fmt.Sprintf("🔄 Đang cập nhật nhanh (0/%d tài khoản)...", total)
	}
	e.stateMu.Unlock()

	if total == 0 {
		return 0, nil
	}

	const maxRefreshWorkers = 4
	workers := maxRefreshWorkers
	if total < workers {
		workers = total
	}
	jobs := make(chan vault.StoredCredential, total)
	for _, c := range creds {
		jobs <- c
	}
	close(jobs)

	var (
		wg        sync.WaitGroup
		counterMu sync.Mutex
		updated   int
		doneCount int
	)

	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for c := range jobs {
				if ctx.Err() != nil {
					return
				}
				// Refresh live Tier + Quotas + Credits for BOTH enabled ("on") and disabled ("off") accounts,
				// preserving "off" status while keeping tier downgrades and quota recovery timers 100% up-to-date!
				didRefresh := false
				latestExpiry := c.Expiry
				q, fErr := e.deps.Quotas.FetchAccountQuotaNoSave(ctx, c, makeRefresher(c, &didRefresh, &latestExpiry))
				if e.deps.Health != nil {
					e.deps.Health.RecordOutcome(c.Email, latestExpiry, didRefresh, fErr)
				}
				if fErr == nil {
					e.syncAccountTierToStore(c, q)
					counterMu.Lock()
					updated++
					counterMu.Unlock()
				} else if q.Tier != "" {
					e.syncAccountTierToStore(c, q)
				}

				counterMu.Lock()
				doneCount++
				curDone := doneCount
				counterMu.Unlock()

				e.stateMu.Lock()
				e.refreshDone = curDone
				if e.state == StateRefreshingQuota {
					e.statusMsg = fmt.Sprintf("🔄 Đang cập nhật nhanh (%d/%d tài khoản)...", curDone, total)
				}
				e.stateMu.Unlock()
			}
		}()
	}

	wg.Wait()
	_ = e.deps.Quotas.SaveToDisk()
	return updated, nil
}

// RefreshExpiredResetBuckets detects enabled accounts whose active Weekly or 5h resetTime has passed (reached 00:00)
// and refreshes those specific accounts in the background (with a 45s per-account cooldown) so restored 100% quotas
// and candidate rankings take effect immediately.
func (e *Engine) RefreshExpiredResetBuckets(ctx context.Context) int {
	if e.deps.Store == nil || e.deps.Quotas == nil {
		return 0
	}
	snap := e.deps.Quotas.Snapshot()
	if len(snap) == 0 {
		return 0
	}
	now := time.Now().UTC()
	var dueEmails []string

	e.resetRefreshMu.Lock()
	if e.lastResetRefresh == nil {
		e.lastResetRefresh = make(map[string]time.Time)
	}
	for email, q := range snap {
		if q.IsForbidden || q.TosBlocked {
			continue
		}
		if last, ok := e.lastResetRefresh[email]; ok && now.Sub(last) < 45*time.Second {
			continue
		}
		expired := false
		for _, rst := range []string{q.WeeklyReset, q.FiveHourReset, q.ClaudeWeeklyReset, q.ClaudeFiveHourReset} {
			if t, ok := ParseResetTimestamp(rst); ok && !now.Before(t.Add(1500*time.Millisecond)) {
				expired = true
				break
			}
		}
		if expired {
			dueEmails = append(dueEmails, email)
		}
	}
	e.resetRefreshMu.Unlock()

	if len(dueEmails) == 0 {
		return 0
	}

	refreshed := 0
	for _, email := range dueEmails {
		if ctx.Err() != nil {
			break
		}
		cred, err := e.deps.Store.GetAccountCredential(email)
		if err != nil || strings.EqualFold(cred.Status, "off") {
			continue
		}
		e.resetRefreshMu.Lock()
		e.lastResetRefresh[email] = time.Now().UTC()
		e.resetRefreshMu.Unlock()

		qCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		n, rErr := e.RefreshQuotas(qCtx, email)
		cancel()
		if rErr == nil && n > 0 {
			refreshed += n
		}
	}
	if refreshed > 0 {
		e.TriggerAutoPrimeAsync()
	}
	return refreshed
}

// EvaluateAutoSwitchTrigger determines the effective model pool ("gemini" | "claude" | "both") and whether automatic switching should fire.
func EvaluateAutoSwitchTrigger(
	sum *idlegate.UserQuotaCreditsSummary,
	quota AccountQuota,
	hasQuota bool,
	cfg Config,
	quotaStalled bool,
) (effectivePool string, reason string) {
	return EvaluateAutoSwitchTriggerWithCounts(sum, quota, hasQuota, cfg, quotaStalled, 1, 0)
}

// ComputeContextTokenHeadroom computes additional proactive quota headroom and minimum Last-Mile Drain floor
// when an active conversation carries a massive prompt context (e.g. >300k tokens burning ~10%-13% per uncached turn).
func ComputeContextTokenHeadroom(maxPromptTokens int) (extraHeadroom float64, minThreshold float64, minDrainFloor float64) {
	switch {
	case maxPromptTokens >= 300000:
		return 0.10, 0.20, 0.15
	case maxPromptTokens >= 150000:
		return 0.05, 0.15, 0.12
	default:
		return 0.0, 0.0, 0.06
	}
}

// EvaluateAutoSwitchTriggerWithCounts evaluates automatic switch triggers while scaling proactive threshold headroom
// dynamically based on the live number of running root agents and child subagents.
func EvaluateAutoSwitchTriggerWithCounts(
	sum *idlegate.UserQuotaCreditsSummary,
	quota AccountQuota,
	hasQuota bool,
	cfg Config,
	quotaStalled bool,
	activeAgents int,
	activeSubagents int,
) (effectivePool string, reason string) {
	return EvaluateAutoSwitchTriggerWithContext(sum, quota, hasQuota, cfg, quotaStalled, activeAgents, activeSubagents, 0)
}

// EvaluateAutoSwitchTriggerWithContext evaluates automatic switch triggers accounting for both multi-agent concurrency
// and large conversation prompt footprints (preventing single 400k+ token steps from piercing a 10% threshold to 0%).
func EvaluateAutoSwitchTriggerWithContext(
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
	effectivePool = ResolveEffectivePool(cfg.QuotaPoolMode, activePool)
	if quotaStalled {
		return effectivePool, "hết AI credits / quota trên phiên đang chạy"
	}

	addFrac := func(cur *float64, has *bool, v float64) {
		if !*has || v < *cur {
			*cur = v
			*has = true
		}
	}

	var frac float64
	hasFrac := false
	hasCloudBuckets := hasQuota && (quota.ProjectID != "" || quota.WeeklyReset != "" || quota.FiveHourReset != "" || quota.ClaudeWeeklyReset != "" || quota.ClaudeFiveHourReset != "")

	switch effectivePool {
	case PoolModeClaude:
		if sum != nil && strings.EqualFold(sum.ActiveModelPool, PoolModeClaude) && sum.HasActiveModelQuota {
			addFrac(&frac, &hasFrac, sum.ActiveModelFraction)
		}
		if sum != nil && sum.HasClaudeQuota {
			addFrac(&frac, &hasFrac, sum.ClaudeMinFraction)
		}
		if hasCloudBuckets && quota.HasClaudeQuota {
			addFrac(&frac, &hasFrac, math.Min(quota.ClaudeWeeklyFraction, quota.ClaudeFiveHourFraction))
		} else if !hasFrac && hasQuota {
			addFrac(&frac, &hasFrac, math.Min(quota.ClaudeWeeklyFraction, quota.ClaudeFiveHourFraction))
		}
	case PoolModeBoth:
		if sum != nil && sum.HasGeminiQuota {
			addFrac(&frac, &hasFrac, sum.GeminiMinFraction)
		}
		if hasCloudBuckets {
			addFrac(&frac, &hasFrac, math.Min(quota.WeeklyFraction, quota.FiveHourFraction))
		} else if sum == nil && hasQuota {
			addFrac(&frac, &hasFrac, math.Min(quota.WeeklyFraction, quota.FiveHourFraction))
		}
		if sum != nil && sum.HasClaudeQuota {
			addFrac(&frac, &hasFrac, sum.ClaudeMinFraction)
		}
		if hasCloudBuckets && quota.HasClaudeQuota {
			addFrac(&frac, &hasFrac, math.Min(quota.ClaudeWeeklyFraction, quota.ClaudeFiveHourFraction))
		} else if sum == nil && hasQuota {
			addFrac(&frac, &hasFrac, math.Min(quota.ClaudeWeeklyFraction, quota.ClaudeFiveHourFraction))
		}
	default: // PoolModeGemini
		if sum != nil && strings.EqualFold(sum.ActiveModelPool, PoolModeGemini) && sum.HasActiveModelQuota {
			addFrac(&frac, &hasFrac, sum.ActiveModelFraction)
		}
		if sum != nil && sum.HasGeminiQuota {
			addFrac(&frac, &hasFrac, sum.GeminiMinFraction)
		} else if sum != nil && sum.HasModelQuota {
			addFrac(&frac, &hasFrac, sum.MinModelFraction)
		}
		if hasCloudBuckets {
			addFrac(&frac, &hasFrac, math.Min(quota.WeeklyFraction, quota.FiveHourFraction))
		} else if !hasFrac && hasQuota {
			addFrac(&frac, &hasFrac, math.Min(quota.WeeklyFraction, quota.FiveHourFraction))
		}
	}

	plan := ComputeAdaptiveSwitchPlan(cfg, activeAgents, activeSubagents, frac)
	base := cfg.QuotaThreshold
	if base <= 0 {
		base = 0.20
	}
	concurrencyHeadroom := math.Max(0, plan.EffectiveThreshold-base)
	ctxExtra, ctxMinThr, ctxMinDrain := ComputeContextTokenHeadroom(maxPromptTokens)
	if ctxExtra > 0 {
		plan.EffectiveThreshold = math.Min(0.95, math.Max(plan.EffectiveThreshold+ctxExtra, ctxMinThr))
	}
	if hasQuota && IsLastMileDrainWindowAt(quota, effectivePool, cfg, time.Now().UTC()) {
		// Preserve 100% of multi-agent/subagent headroom AND mega-context single-turn safety floor
		drainFloor := math.Min(0.22, math.Max(ctxMinDrain, 0.06)+concurrencyHeadroom)
		if drainFloor < plan.EffectiveThreshold {
			plan.EffectiveThreshold = drainFloor
		}
	}
	if hasFrac && frac <= plan.EffectiveThreshold {
		switch effectivePool {
		case PoolModeClaude:
			return effectivePool, fmt.Sprintf("quota Claude·GPT %.1f%% <= %.1f%%", frac*100, plan.EffectiveThreshold*100)
		case PoolModeBoth:
			return effectivePool, fmt.Sprintf("quota Gemini/Claude %.1f%% <= %.1f%%", frac*100, plan.EffectiveThreshold*100)
		default:
			return effectivePool, fmt.Sprintf("quota Gemini %.1f%% <= %.1f%%", frac*100, plan.EffectiveThreshold*100)
		}
	}
	return effectivePool, ""
}

// IsLastMileDrainWindowAt reports whether the active account's evaluated pool is inside a safe "Last-Mile Drain"
// window (< 6h until Weekly Reset, or < 45m until 5h Reset while Weekly remains plentiful >= 35%), allowing quota
// to be consumed down to ~6% right before Google resets the bucket back to 100%.
func IsLastMileDrainWindowAt(quota AccountQuota, effectivePool string, cfg Config, now time.Time) bool {
	if !cfg.LastMileDrain {
		return false
	}
	checkOne := func(wk float64, wkReset, fhReset string) bool {
		if tWk, ok := ParseResetTimestamp(wkReset); ok {
			rem := tWk.Sub(now)
			if rem > 0 && rem <= 6*time.Hour {
				return true
			}
		}
		if tFh, ok := ParseResetTimestamp(fhReset); ok {
			remFh := tFh.Sub(now)
			if remFh > 0 && remFh <= 45*time.Minute && wk >= math.Max(cfg.QuotaThreshold+0.15, 0.35) {
				return true
			}
		}
		return false
	}
	switch effectivePool {
	case PoolModeClaude:
		return checkOne(quota.ClaudeWeeklyFraction, quota.ClaudeWeeklyReset, quota.ClaudeFiveHourReset)
	case PoolModeBoth:
		return checkOne(quota.WeeklyFraction, quota.WeeklyReset, quota.FiveHourReset) &&
			checkOne(quota.ClaudeWeeklyFraction, quota.ClaudeWeeklyReset, quota.ClaudeFiveHourReset)
	default:
		return checkOne(quota.WeeklyFraction, quota.WeeklyReset, quota.FiveHourReset)
	}
}

// FindProactiveLastMileRescueCandidate checks whether the active session is sitting on a long-horizon account
// (> 12h until Weekly Reset) while a model-compatible candidate of equal-or-higher tier has entered a < 6h
// Last-Mile Weekly Reset window with substantial deliverable quota (>= 18%, i.e. >= 12% net above the 6% floor).
func (e *Engine) FindProactiveLastMileRescueCandidate(
	activeEmail string,
	activePool string,
	activeQuota AccountQuota,
	now time.Time,
) (Candidate, bool) {
	cfg := e.deps.Config.Get()
	if !cfg.AutoSwitchEnabled || !cfg.SmartBurnRate || !cfg.LastMileDrain {
		return Candidate{}, false
	}
	effPool := ResolveEffectivePool(cfg.QuotaPoolMode, activePool)
	if IsLastMileDrainWindowAt(activeQuota, effPool, cfg, now) {
		return Candidate{}, false
	}
	activeWkReset := activeQuota.WeeklyReset
	if effPool == PoolModeClaude {
		activeWkReset = activeQuota.ClaudeWeeklyReset
	}
	if tAct, ok := ParseResetTimestamp(activeWkReset); ok && tAct.Sub(now) <= 12*time.Hour {
		return Candidate{}, false
	}

	ranked, err := e.rankCandidates(activeEmail, activePool)
	if err != nil || len(ranked) == 0 {
		return Candidate{}, false
	}
	var reqModels []string
	if e.deps.QueryActiveModels != nil {
		reqModels = e.deps.QueryActiveModels()
	}
	qSnap := e.deps.Quotas.Snapshot()
	activeTier := effectiveTierRank(activeQuota.Tier, cfg.PreferUltra)
	if activeTier <= 1 && strings.TrimSpace(activeQuota.Tier) == "" {
		activeTier = effectiveTierRank("PRO", cfg.PreferUltra)
	}

	for _, cand := range ranked {
		if effectiveTierRank(cand.Tier, cfg.PreferUltra) < activeTier {
			continue
		}
		if len(reqModels) > 0 {
			if cq, ok := qSnap[strings.ToLower(strings.TrimSpace(cand.Email))]; ok && !cq.SupportsRequiredModels(reqModels) {
				continue
			}
		}
		pWk, pFh, pWkReset := cand.WeeklyFraction, cand.FiveHourFraction, cand.WeeklyReset
		if effPool == PoolModeClaude {
			pWk, pFh, pWkReset = cand.ClaudeWeeklyFraction, cand.ClaudeFiveHourFraction, cand.ClaudeWeeklyReset
		}
		if math.Min(pWk, pFh) < 0.18 {
			continue
		}
		if tWk, ok := ParseResetTimestamp(pWkReset); ok {
			rem := tWk.Sub(now)
			if rem > 0 && rem <= 6*time.Hour {
				return cand, true
			}
		}
	}
	return Candidate{}, false
}

// FindProactiveUltraCandidate checks whether PreferUltra is enabled while the currently running session sits on a
// lower tier (PRO / PRO_TRIAL / FREE) and an eligible, model-compatible ULTRA account is available with comfortable
// hysteresis headroom (+8% above effective threshold, accounting for multi-agent load and large prompt contexts).
func (e *Engine) FindProactiveUltraCandidate(
	activeEmail string,
	activePool string,
	activeQuota AccountQuota,
	activeAgents int,
	activeSubs int,
	maxCtxTokens int,
) (Candidate, bool) {
	cfg := e.deps.Config.Get()
	if !cfg.AutoSwitchEnabled || !cfg.PreferUltra {
		return Candidate{}, false
	}
	actNorm := strings.ToLower(strings.TrimSpace(activeEmail))
	if actNorm == "" {
		return Candidate{}, false
	}
	activeTier := strings.TrimSpace(activeQuota.Tier)
	if activeTier == "" && e.deps.Store != nil {
		if cred, err := e.deps.Store.GetAccountCredential(actNorm); err == nil {
			activeTier = cred.Tier
		}
	}
	if isUltraTier(activeTier) {
		return Candidate{}, false
	}

	plan := ComputeAdaptiveSwitchPlan(cfg, activeAgents, activeSubs, 1.0)
	extraHeadroom, minThr, _ := ComputeContextTokenHeadroom(maxCtxTokens)
	reqThr := math.Max(plan.EffectiveThreshold+extraHeadroom, minThr)
	minUltraRunway := math.Min(0.95, reqThr+0.08)

	effPool := ResolveEffectivePool(cfg.QuotaPoolMode, activePool)
	ranked, err := e.rankCandidates(actNorm, activePool)
	if err != nil || len(ranked) == 0 {
		return Candidate{}, false
	}

	for _, cand := range ranked {
		if !isUltraTier(cand.Tier) {
			continue
		}
		var okRunway bool
		switch effPool {
		case PoolModeClaude:
			okRunway = cand.ClaudeWeeklyFraction >= minUltraRunway && cand.ClaudeFiveHourFraction >= minUltraRunway
		case PoolModeBoth:
			okRunway = cand.WeeklyFraction >= minUltraRunway && cand.FiveHourFraction >= minUltraRunway &&
				cand.ClaudeWeeklyFraction >= minUltraRunway && cand.ClaudeFiveHourFraction >= minUltraRunway
		default:
			okRunway = cand.WeeklyFraction >= minUltraRunway && cand.FiveHourFraction >= minUltraRunway
		}
		if okRunway {
			return cand, true
		}
	}
	return Candidate{}, false
}

// PromoteToUltraIfPreferred proactively upgrades the active Antigravity session onto the #1 eligible ULTRA account
// whenever Config.AutoSwitchEnabled and Config.PreferUltra are enabled and an ULTRA account clears anti-ping-pong headroom.
func (e *Engine) PromoteToUltraIfPreferred(ctx context.Context) (bool, string, error) {
	if e == nil {
		return false, "", nil
	}
	cfg := e.deps.Config.Get()
	if !cfg.AutoSwitchEnabled || !cfg.PreferUltra {
		return false, "", nil
	}
	activeEmail, activePool := e.currentActiveContext()
	if activeEmail == "" {
		return false, "", nil
	}
	activeAgents, activeSubs := 1, 0
	if e.deps.IdleGate != nil {
		gst := e.deps.IdleGate.Status()
		activeAgents = gst.ActiveAgentCount
		activeSubs = gst.ActiveSubagentCount
	}
	maxCtxTokens := 0
	if e.deps.QueryMaxContextTokens != nil {
		maxCtxTokens = e.deps.QueryMaxContextTokens()
	}
	actQ, _ := e.deps.Quotas.Get(activeEmail)
	cand, ok := e.FindProactiveUltraCandidate(activeEmail, activePool, actQ, activeAgents, activeSubs, maxCtxTokens)
	if !ok {
		return false, "", nil
	}

	if e.deps.HotSwapLS == nil {
		_ = e.waitAutoIdleIfBusy(ctx, "prefer_ultra_upgrade")
	}

	e.switchMu.Lock()
	defer e.switchMu.Unlock()

	curActive, curPool := e.currentActiveContext()
	if curActive == "" {
		return false, "", nil
	}
	curQ, _ := e.deps.Quotas.Get(curActive)
	cand2, ok2 := e.FindProactiveUltraCandidate(curActive, curPool, curQ, activeAgents, activeSubs, maxCtxTokens)
	if !ok2 {
		return false, curActive, nil
	}
	_ = cand
	cred, prepErr := e.prepareCredential(ctx, cand2.Email)
	if prepErr != nil {
		return false, "", prepErr
	}
	res, swErr := e.executePreparedSwitchLocked(ctx, curActive, cred, "auto", "prefer_ultra_upgrade")
	if swErr != nil {
		return false, "", swErr
	}
	return true, res.ToEmail, nil
}

// ReconcilePinnedAccount detects when a stale in-memory token refresh callback (AuthClient.onTokenRefreshed)
// inside language_server.exe reverts GetUserStatus back to an earlier account while WinCred still holds pinnedEmail,
// healing the in-memory session back to pinnedEmail via HotSwapLS without triggering a redundant switch.
func (e *Engine) ReconcilePinnedAccount(ctx context.Context, liveRAMEmail string) bool {
	live := strings.ToLower(strings.TrimSpace(liveRAMEmail))
	if live == "" || e.deps.Store == nil || e.deps.HotSwapLS == nil {
		return false
	}
	if e.deps.ReadStoredEmail == nil && e.deps.ReadStoredAccessToken == nil {
		return false
	}
	e.stateMu.RLock()
	pinned := e.pinnedEmail
	pinnedBySw := e.pinnedBySwitcher
	curState := e.state
	e.stateMu.RUnlock()
	if curState == StateSwitching {
		return false
	}
	if pinned == "" {
		initPin := live
		if e.deps.ReadStoredEmail != nil {
			if se := strings.ToLower(strings.TrimSpace(e.deps.ReadStoredEmail())); se != "" {
				initPin = se
			}
		}
		e.stateMu.Lock()
		if e.pinnedEmail == "" {
			e.pinnedEmail = initPin
			pinned = initPin
		} else {
			pinned = e.pinnedEmail
		}
		e.stateMu.Unlock()
		if strings.EqualFold(pinned, live) {
			return false
		}
	}
	if strings.EqualFold(pinned, live) {
		return false
	}

	cred, err := e.deps.Store.GetAccountCredential(pinned)
	if err != nil || strings.TrimSpace(cred.AccessToken) == "" || strings.EqualFold(cred.Status, "off") {
		if err == nil && strings.EqualFold(cred.Status, "off") {
			e.stateMu.Lock()
			if strings.EqualFold(e.pinnedEmail, pinned) {
				e.pinnedEmail = ""
			}
			e.stateMu.Unlock()
		}
		return false
	}

	if e.deps.ReadStoredEmail != nil {
		storedEmail := strings.ToLower(strings.TrimSpace(e.deps.ReadStoredEmail()))
		if storedEmail == "" {
			return false
		}
		if !strings.EqualFold(storedEmail, pinned) {
			writerID := ""
			if e.deps.ReadStoredWriterID != nil {
				writerID = strings.TrimSpace(e.deps.ReadStoredWriterID())
			}
			// If pinnedEmail was explicitly set by AGY Auto Switcher ("agy-purego-*") and WinCred was overwritten by
			// a foreign writer_id (e.g. language_server.exe's stale onTokenRefreshed callback), DO NOT surrender pinnedEmail!
			isForeignHijack := pinnedBySw && writerID != "" && !strings.HasPrefix(writerID, "agy-purego-")
			if !isForeignHijack {
				e.stateMu.Lock()
				e.pinnedEmail = storedEmail
				e.pinnedBySwitcher = false
				e.stateMu.Unlock()
				return false
			}
		}
	} else if e.deps.ReadStoredAccessToken != nil {
		storedTok := strings.TrimSpace(e.deps.ReadStoredAccessToken())
		if storedTok == "" {
			return false
		}
		if storedTok != strings.TrimSpace(cred.AccessToken) {
			e.stateMu.Lock()
			e.pinnedEmail = live
			e.stateMu.Unlock()
			return false
		}
	}

	if e.deps.PreSwapLogoutLS != nil {
		e.deps.PreSwapLogoutLS(ctx)
	}
	if e.deps.WriteCredentials != nil {
		_ = e.deps.WriteCredentials(cred)
	}
	hCtx, cancel := context.WithTimeout(ctx, 3500*time.Millisecond)
	em, ok, _ := e.deps.HotSwapLS(hCtx, pinned)
	cancel()
	if ok && strings.EqualFold(strings.TrimSpace(em), pinned) {
		now := time.Now()
		e.logTimeline(now, 0, "RAM_DRIFT_HEAL", fmt.Sprintf("Đã khôi phục phiên RAM bị trôi từ %s về %s", live, pinned))
		if e.deps.Config.Get().AutoResumeStalled && e.deps.OnHotSwitched != nil {
			e.deps.OnHotSwitched(pinned)
		}
		if e.deps.OnUISync != nil {
			e.deps.OnUISync(pinned)
		}
		return true
	}
	return false
}

// Run starts the Pure-Go background auto-switch monitor and staggered quota poller until ctx is canceled.
func (e *Engine) Run(ctx context.Context) {
	e.deps.Quotas.HydrateFromDisk()

	// Staggered background quota refresh goroutine
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(500 * time.Millisecond):
		}
		for {
			_, _ = e.RefreshQuotas(ctx, "")
			if e.deps.Config.Get().AutoPrimeTimers {
				_, _ = e.PrimeUntouchedTimers(ctx, false)
			}
			interval := time.Duration(e.deps.Config.Get().PollIntervalSec) * time.Second
			if interval < 30*time.Second {
				interval = 180 * time.Second
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(interval):
			}
		}
	}()

	ticker := time.NewTicker(1500 * time.Millisecond)
	defer ticker.Stop()

	var lastActiveQuotaPoll time.Time
	var lastActivePollEmail string
	var lastExpiredBucketCheck time.Time
	var lastPreemptCheck time.Time
	var lastUltraCheck time.Time

	if initSum := e.deps.QueryActiveSummary(); initSum != nil && strings.TrimSpace(initSum.Email) != "" {
		e.syncOnboardingState(initSum.Email, true)
	}
	if e.deps.DismissOnboarding != nil {
		go RunOnboardingPopupWatcher(ctx)
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if time.Since(lastExpiredBucketCheck) >= 5*time.Second {
				lastExpiredBucketCheck = time.Now()
				go func() {
					_ = e.RefreshExpiredResetBuckets(ctx)
				}()
			}

			// Always guard against stale onTokenRefreshed RAM/WinCred hijacks and keep onboarding state synced 24/7,
			// even during post-switch cooldowns or when AutoSwitchEnabled is toggled off!
			sum := e.deps.QueryActiveSummary()
			if sum != nil && strings.TrimSpace(sum.Email) != "" {
				if e.ReconcilePinnedAccount(ctx, sum.Email) {
					continue
				}
				e.ensureOnboardingForActiveEmail(sum.Email)
				e.deps.Quotas.UpdateFromLiveSummary(sum)

				// If the currently running IDE account has been turned OFF ("status": "off"), evacuate immediately!
				if e.deps.Store != nil {
					if actCred, cErr := e.deps.Store.GetAccountCredential(sum.Email); cErr == nil && strings.EqualFold(actCred.Status, "off") {
						offCopy := sum.Email
						go func(em string) {
							evCtx, cancelEv := context.WithTimeout(ctx, 25*time.Second)
							defer cancelEv()
							_, _, _ = e.EvacuateIfActiveDisabled(evCtx, em)
						}(offCopy)
						continue
					}
				}
				// If the currently running IDE account downgraded to FREE while AutoSwitchEnabled is ON, evacuate to PRO/ULTRA!
				if e.deps.Config.Get().AutoSwitchEnabled {
					if actQ, qOK := e.deps.Quotas.Get(sum.Email); qOK && strings.EqualFold(actQ.Tier, "FREE") {
						freeCopy := sum.Email
						go func(em string) {
							evCtx, cancelEv := context.WithTimeout(ctx, 25*time.Second)
							defer cancelEv()
							_, _, _ = e.EvacuateIfActiveDowngraded(evCtx, em)
						}(freeCopy)
						continue
					}
				}
			}

			cfg := e.deps.Config.Get()
			if !cfg.AutoSwitchEnabled || sum == nil || strings.TrimSpace(sum.Email) == "" {
				continue
			}

			quotaStalled := false
			activeAgents := 1
			activeSubs := 0
			idleNow := true
			if e.deps.IdleGate != nil {
				gst := e.deps.IdleGate.Status()
				quotaStalled = gst.QuotaStalled
				activeAgents = gst.ActiveAgentCount
				activeSubs = gst.ActiveSubagentCount
				idleNow = !gst.GateLocked && gst.ActiveAgentCount == 0 && gst.ActiveSubagentCount == 0
			}

			e.stateMu.RLock()
			lastSw := e.lastSwitchedAt
			e.stateMu.RUnlock()
			switchCooldown := 30 * time.Second
			if !idleNow || quotaStalled {
				switchCooldown = 12 * time.Second
			}
			if !lastSw.IsZero() && time.Since(lastSw) < switchCooldown {
				continue
			}

			// Poll Cloud Code Weekly + 5h buckets for ONLY the active account every 8s when busy (25s when idle)
			activePollInterval := 25 * time.Second
			if !idleNow {
				activePollInterval = 8 * time.Second
			}
			if !strings.EqualFold(lastActivePollEmail, sum.Email) || time.Since(lastActiveQuotaPoll) >= activePollInterval {
				lastActivePollEmail = sum.Email
				lastActiveQuotaPoll = time.Now()
				activeEmailCopy := sum.Email
				go func() {
					qCtx, cancelQ := context.WithTimeout(ctx, 10*time.Second)
					defer cancelQ()
					_, _ = e.RefreshQuotas(qCtx, activeEmailCopy)
				}()
			}

			maxCtxTokens := 0
			if e.deps.QueryMaxContextTokens != nil {
				maxCtxTokens = e.deps.QueryMaxContextTokens()
			}
			accQuota, hasQuota := e.deps.Quotas.Get(sum.Email)
			_, reason := EvaluateAutoSwitchTriggerWithContext(sum, accQuota, hasQuota, cfg, quotaStalled, activeAgents, activeSubs, maxCtxTokens)
			if reason != "" {
				go func(r string) {
					_, _ = e.TriggerAutoSwitch(ctx, r)
				}(reason)
				continue
			}

			if cfg.PreferUltra && time.Since(lastUltraCheck) >= 12*time.Second {
				lastUltraCheck = time.Now()
				if _, okUltra := e.FindProactiveUltraCandidate(sum.Email, sum.ActiveModelPool, accQuota, activeAgents, activeSubs, maxCtxTokens); okUltra {
					go func() {
						uCtx, cancelU := context.WithTimeout(ctx, 25*time.Second)
						defer cancelU()
						_, _, _ = e.PromoteToUltraIfPreferred(uCtx)
					}()
					continue
				}
			}

			if idleNow && (lastSw.IsZero() || time.Since(lastSw) >= 5*time.Minute) && time.Since(lastPreemptCheck) >= 3*time.Minute {
				lastPreemptCheck = time.Now()
				if rescueCand, ok := e.FindProactiveLastMileRescueCandidate(sum.Email, sum.ActiveModelPool, accQuota, time.Now().UTC()); ok {
					rescueReason := fmt.Sprintf("cứu hộ quota sắp reset tuần (<6h) trên %s", rescueCand.Email)
					go func(r string) {
						_, _ = e.TriggerAutoSwitch(ctx, r)
					}(rescueReason)
				}
			}
		}
	}
}

// VerifyAndHydrateImportedAccount checks live subscription tier and quota during batch token import,
// filtering out FREE/403 accounts when proOnly is enabled and hydrating QuotaStore immediately for kept accounts.
func (e *Engine) VerifyAndHydrateImportedAccount(ctx context.Context, acc oauthflow.AuthorizedAccount, proOnly bool) (bool, string, error) {
	if e == nil || e.deps.Quotas == nil {
		return true, acc.Tier, nil
	}
	qCtx, cancel := context.WithTimeout(ctx, 14*time.Second)
	defer cancel()

	q, qErr := e.deps.Quotas.FetchAccountQuotaNoSave(qCtx, vault.StoredCredential{
		Email:        acc.Email,
		AccessToken:  acc.AccessToken,
		RefreshToken: acc.RefreshToken,
		Expiry:       acc.Expiry,
	}, e.deps.Refresher)

	if proOnly {
		if qErr != nil || q.IsForbidden {
			return false, "403 Không hỗ trợ AI Pro — đã bỏ qua", nil
		}
		if q.Tier != "PRO" && q.Tier != "ULTRA" {
			return false, "Gói " + q.Tier + " — đã tự động bỏ qua", nil
		}
	}

	if qErr == nil {
		e.deps.Quotas.Set(q)
		_ = e.deps.Quotas.SaveToDisk()
		if isPaidEligibleForPrime(q) {
			e.TriggerAutoPrimeAsync()
		}
		return true, q.Tier, nil
	}
	return true, acc.Tier, nil
}

func (e *Engine) syncOnboardingState(email string, triggerUIA bool) {
	em := strings.ToLower(strings.TrimSpace(email))
	if em == "" {
		return
	}
	if strings.TrimSpace(e.deps.AppStoragePath) != "" {
		_, _ = SyncAppStorageOnboardingEmail(e.deps.AppStoragePath, em)
	}
	e.stateMu.Lock()
	e.lastOnboardingEmail = em
	e.stateMu.Unlock()

	if triggerUIA && e.deps.DismissOnboarding != nil {
		dismissFn := e.deps.DismissOnboarding
		go func() {
			dCtx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
			defer cancel()
			_, _ = dismissFn(dCtx)
		}()
	}
}

func (e *Engine) ensureOnboardingForActiveEmail(email string) {
	em := strings.ToLower(strings.TrimSpace(email))
	if em == "" {
		return
	}
	e.stateMu.RLock()
	prev := e.lastOnboardingEmail
	e.stateMu.RUnlock()
	if prev == em {
		return
	}
	e.syncOnboardingState(em, true)
}
