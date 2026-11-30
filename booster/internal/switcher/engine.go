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
	WriteCredentials      func(cred vault.StoredCredential) error
	RecycleLS             func(ctx context.Context, targetEmail string) (string, error)
	RecycleLSWithReassert func(ctx context.Context, targetEmail string, reassert func() error) (string, error)
	QueryActiveSummary    func() *idlegate.UserQuotaCreditsSummary
	CapturePreSwitch      func(ctx context.Context) int
	OnSwitched            func(targetEmail string)
}

// Engine coordinates manual switches, threshold-driven auto-switches, and staggered background quota refreshes.
type Engine struct {
	deps EngineDeps

	switchMu sync.Mutex
	autoMu   sync.Mutex

	stateMu        sync.RWMutex
	state          string
	statusMsg      string
	lastErr        string
	lastSwitchedAt time.Time
	events         []SwitchEvent
}

// NewEngine constructs a Pure-Go Switcher Engine with production defaults for any omitted OS callbacks.
func NewEngine(deps EngineDeps) *Engine {
	if deps.Config == nil {
		deps.Config = NewConfigStore("")
	}
	if deps.Quotas == nil {
		deps.Quotas = NewQuotaStore("", "")
	}
	if deps.WriteCredentials == nil {
		deps.WriteCredentials = DefaultWriteCompositeCredentials
	}
	if deps.RecycleLSWithReassert == nil {
		if deps.RecycleLS != nil {
			legacyRecycle := deps.RecycleLS
			deps.RecycleLSWithReassert = func(ctx context.Context, targetEmail string, _ func() error) (string, error) {
				return legacyRecycle(ctx, targetEmail)
			}
		} else {
			deps.RecycleLSWithReassert = DefaultRecycleLanguageServerWithReassert
			deps.RecycleLS = DefaultRecycleLanguageServer
		}
	}
	if deps.QueryActiveSummary == nil {
		deps.QueryActiveSummary = idlegate.QueryDefaultUserStatusSummary
	}
	if deps.MaxAutoWaitIdle <= 0 {
		deps.MaxAutoWaitIdle = 20 * time.Second
	}
	return &Engine{
		deps:      deps,
		state:     StateIdle,
		statusMsg: "Sẵn sàng chuyển đổi tài khoản Pure-Go",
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

// TriggerAutoSwitch waits calmly up to MaxAutoWaitIdle if IDLE_GATE is protecting a running agent session,
// and if continuous multi-agent loops never become simultaneously idle within that budget, waits for a clean
// subprocess step-boundary, snapshots all active conversations, switches before hitting 0% quota, and wakes them up.
func (e *Engine) TriggerAutoSwitch(ctx context.Context, reason string) (SwitchResult, error) {
	if !e.autoMu.TryLock() {
		return SwitchResult{}, nil
	}
	defer e.autoMu.Unlock()

	if e.deps.IdleGate != nil {
		gst := e.deps.IdleGate.Status()
		if gst.Enabled && (gst.Busy || gst.GateLocked) {
			waitBudget := e.deps.MaxAutoWaitIdle
			if sum := e.deps.QueryActiveSummary(); sum != nil && sum.HasActiveModelQuota && sum.ActiveModelFraction <= 0.06 && waitBudget > 8*time.Second {
				waitBudget = 8 * time.Second
			}
			e.setState(StateWaitingIdle, fmt.Sprintf("⏳ Đang chờ điểm chuyển bước an toàn để tự động chuyển (%s)...", reason), "")
			waitCtx, cancelWait := context.WithTimeout(ctx, waitBudget)
			_, ok := e.deps.IdleGate.WaitUntilIdle(waitCtx)
			cancelWait()
			if !ok && ctx.Err() != nil {
				e.setState(StateIdle, "Đã hủy chờ tự động chuyển", "")
				return SwitchResult{}, ctx.Err()
			}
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
	ranked := RankCandidatesForPool(creds, e.deps.Quotas.Snapshot(), healthSnap, activeEmail, e.deps.Config.Get(), activePool)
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

func (e *Engine) waitBriefSubprocessSettle(ctx context.Context) {
	if e.deps.IdleGate == nil {
		return
	}
	gst := e.deps.IdleGate.Status()
	if gst.ActiveRanCount <= 0 || gst.QuotaStalled {
		return
	}
	// Give fast child commands (git/go/pwsh) up to 3.0s to exit cleanly before recycling language_server
	deadline := time.Now().Add(3000 * time.Millisecond)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return
		case <-time.After(150 * time.Millisecond):
		}
		if e.deps.IdleGate.Status().ActiveRanCount == 0 {
			return
		}
	}
}

func (e *Engine) executePreparedSwitchLocked(ctx context.Context, fromEmail string, cred vault.StoredCredential, mode string, reason string) (SwitchResult, error) {
	targetEmail := strings.ToLower(strings.TrimSpace(cred.Email))
	start := time.Now()
	e.setState(StateSwitching, fmt.Sprintf("⚡ Đang chuyển sang %s...", targetEmail), "")
	e.logTimeline(start, 0, "SWITCH_START", fmt.Sprintf("Bắt đầu chuyển tài khoản (%s) từ %s sang %s", mode, nonEmptyEmail(fromEmail), targetEmail))

	e.waitBriefSubprocessSettle(ctx)

	// 1. Snapshot active / mid-turn / error-stalled agent conversations BEFORE recycling language_server!
	snapCount := 0
	if e.deps.CapturePreSwitch != nil {
		snapCount = e.deps.CapturePreSwitch(ctx)
	}
	e.logTimeline(start, time.Since(start), "SNAPSHOT_DONE", fmt.Sprintf("Đã snapshot desktop=%d thread(s)", snapCount))

	// 2. Write target credential to WinCred + CLI fallbacks
	if err := e.deps.WriteCredentials(cred); err != nil {
		e.failSwitch(start, fromEmail, targetEmail, mode, err)
		return SwitchResult{}, err
	}
	e.logTimeline(start, time.Since(start), "WINCRED_WRITE", fmt.Sprintf("Đã ghi token mới của %s vào WinCred", targetEmail))

	// 3. Recycle language_server WITHOUT AuthLogoutRPC, re-asserting WinCred after old PIDs exit
	verifiedEmail, err := e.deps.RecycleLSWithReassert(ctx, targetEmail, func() error {
		return e.deps.WriteCredentials(cred)
	})
	if err != nil {
		e.failSwitch(start, fromEmail, targetEmail, mode, err)
		return SwitchResult{}, err
	}
	e.logTimeline(start, time.Since(start), "KILL_LS", "Language Server đã được khởi động lại sạch")
	e.logTimeline(start, time.Since(start), "RAM_CHECK_DONE", fmt.Sprintf("Xác thực RAM thành công: %s", verifiedEmail))

	dur := time.Since(start)
	e.logTimeline(start, dur, "SWITCH_SUCCESS", fmt.Sprintf("Chuyển sang %s thành công hoàn tất", targetEmail))

	var msg string
	if snapCount > 0 && e.deps.Config.Get().AutoResumeStalled {
		msg = fmt.Sprintf("✅ Đã chuyển sang %s (%dms) · tiếp tục %d phiên agent", targetEmail, dur.Milliseconds(), snapCount)
	} else {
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

	if e.deps.Config.Get().AutoResumeStalled && e.deps.OnSwitched != nil {
		e.deps.OnSwitched(targetEmail)
	}

	return SwitchResult{
		FromEmail:          fromEmail,
		ToEmail:            targetEmail,
		Mode:               mode,
		Reason:             reason,
		DurationMs:         dur.Milliseconds(),
		SnapshottedThreads: snapCount,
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

// RefreshQuotas performs the unified account refresh pipeline:
// 1) Synchronizes accounts across mirrored stores (when email == ""),
// 2) Validates/refreshes OAuth tokens (updating HealthMonitor for both ON and OFF accounts, including 401 retry),
// 3) Fetches live Gemini + Claude·GPT quotas and Google One AI Credits.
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
		_, err = e.deps.Quotas.FetchAccountQuota(ctx, cred, makeRefresher(cred, &didRefresh, &latestExpiry))
		if e.deps.Health != nil {
			e.deps.Health.RecordOutcome(cred.Email, latestExpiry, didRefresh, err)
		}
		if err != nil {
			return 0, err
		}
		return 1, nil
	}

	_, _ = e.deps.Store.SyncExistingAccountsAcrossStores()

	creds, err := e.deps.Store.ListAccountCredentials()
	if err != nil {
		return 0, err
	}
	e.stateMu.RLock()
	wasIdle := e.state == StateIdle
	prevMsg := e.statusMsg
	e.stateMu.RUnlock()
	if wasIdle {
		e.setState(StateRefreshingQuota, "🔄 Đang đồng bộ kho, kiểm tra Token & cập nhật Quota/Credits...", "")
	}
	updated := 0
	for i, c := range creds {
		if ctx.Err() != nil {
			break
		}
		if strings.EqualFold(c.Status, "off") {
			if e.deps.Health != nil {
				e.deps.Health.CheckAccount(ctx, c, false)
			}
			continue
		}
		didRefresh := false
		latestExpiry := c.Expiry
		_, fErr := e.deps.Quotas.FetchAccountQuota(ctx, c, makeRefresher(c, &didRefresh, &latestExpiry))
		if e.deps.Health != nil {
			e.deps.Health.RecordOutcome(c.Email, latestExpiry, didRefresh, fErr)
		}
		if fErr == nil {
			updated++
		}
		if i < len(creds)-1 {
			select {
			case <-ctx.Done():
			case <-time.After(350 * time.Millisecond):
			}
		}
	}
	e.stateMu.Lock()
	if e.state == StateRefreshingQuota {
		e.state = StateIdle
		e.statusMsg = prevMsg
	}
	e.stateMu.Unlock()
	return updated, nil
}

// EvaluateAutoSwitchTrigger determines the effective model pool ("gemini" | "claude" | "both") and whether automatic switching should fire.
// An overage Google One AI Credits balance of 0 does NOT trigger switching while regular subscription model quota remains above QuotaThreshold.
func EvaluateAutoSwitchTrigger(
	sum *idlegate.UserQuotaCreditsSummary,
	quota AccountQuota,
	hasQuota bool,
	cfg Config,
	quotaStalled bool,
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

	if hasFrac && frac <= cfg.QuotaThreshold {
		switch effectivePool {
		case PoolModeClaude:
			return effectivePool, fmt.Sprintf("quota Claude·GPT %.1f%% <= %.0f%%", frac*100, cfg.QuotaThreshold*100)
		case PoolModeBoth:
			return effectivePool, fmt.Sprintf("quota Gemini/Claude %.1f%% <= %.0f%%", frac*100, cfg.QuotaThreshold*100)
		default:
			return effectivePool, fmt.Sprintf("quota Gemini %.1f%% <= %.0f%%", frac*100, cfg.QuotaThreshold*100)
		}
	}
	return effectivePool, ""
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

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	var lastActiveQuotaPoll time.Time
	var lastActivePollEmail string

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cfg := e.deps.Config.Get()
			if !cfg.AutoSwitchEnabled {
				continue
			}

			e.stateMu.RLock()
			lastSw := e.lastSwitchedAt
			e.stateMu.RUnlock()
			if !lastSw.IsZero() && time.Since(lastSw) < 35*time.Second {
				continue
			}

			sum := e.deps.QueryActiveSummary()
			if sum == nil || strings.TrimSpace(sum.Email) == "" {
				continue
			}
			e.deps.Quotas.UpdateFromLiveSummary(sum)

			// Poll Cloud Code Weekly + 5h buckets for ONLY the active account every 25s so UI bars and trigger stay tightly synced
			if !strings.EqualFold(lastActivePollEmail, sum.Email) || time.Since(lastActiveQuotaPoll) >= 25*time.Second {
				lastActivePollEmail = sum.Email
				lastActiveQuotaPoll = time.Now()
				activeEmailCopy := sum.Email
				go func() {
					qCtx, cancelQ := context.WithTimeout(ctx, 10*time.Second)
					defer cancelQ()
					_, _ = e.RefreshQuotas(qCtx, activeEmailCopy)
				}()
			}

			quotaStalled := false
			if e.deps.IdleGate != nil {
				quotaStalled = e.deps.IdleGate.Status().QuotaStalled
			}

			accQuota, hasQuota := e.deps.Quotas.Get(sum.Email)
			_, reason := EvaluateAutoSwitchTrigger(sum, accQuota, hasQuota, cfg, quotaStalled)
			if reason != "" {
				go func(r string) {
					_, _ = e.TriggerAutoSwitch(ctx, r)
				}(reason)
			}
		}
	}
}
