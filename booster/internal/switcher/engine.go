package switcher

import (
	"context"
	"errors"
	"fmt"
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
	FromEmail  string        `json:"from_email"`
	ToEmail    string        `json:"to_email"`
	Mode       string        `json:"mode"`
	Reason     string        `json:"reason,omitempty"`
	DurationMs int64         `json:"duration_ms"`
	SwitchedAt time.Time     `json:"switched_at"`
	Duration   time.Duration `json:"-"`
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

// EngineStatus exposes live configuration, state, active account, ranked candidates, and recent events.
type EngineStatus struct {
	State          string        `json:"state"`
	StatusMessage  string        `json:"status_message"`
	ActiveEmail    string        `json:"active_email"`
	LastError      string        `json:"last_error,omitempty"`
	LastSwitchedAt time.Time     `json:"last_switched_at,omitempty"`
	Config         Config        `json:"config"`
	Accounts       []Candidate   `json:"accounts"`
	Events         []SwitchEvent `json:"events"`
}

// EngineDeps wires external dependencies into the Pure-Go Switcher Engine (allowing full unit-test injection).
type EngineDeps struct {
	Store              *vault.MultiStore
	Config             *ConfigStore
	Quotas             *QuotaStore
	IdleGate           *idlegate.Gate
	Health             *vault.HealthMonitor
	TimelineDirs       []string
	Refresher          TokenRefresher
	WriteCredentials   func(cred vault.StoredCredential) error
	RecycleLS          func(ctx context.Context, targetEmail string) (string, error)
	QueryActiveSummary func() *idlegate.UserQuotaCreditsSummary
	OnSwitched         func(targetEmail string)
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
	if deps.RecycleLS == nil {
		deps.RecycleLS = DefaultRecycleLanguageServer
	}
	if deps.QueryActiveSummary == nil {
		deps.QueryActiveSummary = idlegate.QueryDefaultUserStatusSummary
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
	var activeEmail string
	if sum := e.deps.QueryActiveSummary(); sum != nil {
		activeEmail = strings.ToLower(strings.TrimSpace(sum.Email))
		e.deps.Quotas.UpdateFromLiveSummary(sum)
	}

	var creds []vault.StoredCredential
	if e.deps.Store != nil {
		creds, _ = e.deps.Store.ListAccountCredentials()
	}
	var healthSnap map[string]vault.TokenHealth
	if e.deps.Health != nil {
		healthSnap = e.deps.Health.Snapshot()
	}
	views := BuildAccountViews(creds, e.deps.Quotas.Snapshot(), healthSnap, activeEmail, cfg)

	e.stateMu.RLock()
	st := EngineStatus{
		State:          e.state,
		StatusMessage:  e.statusMsg,
		ActiveEmail:    activeEmail,
		LastError:      e.lastErr,
		LastSwitchedAt: e.lastSwitchedAt,
		Config:         cfg,
		Accounts:       views,
		Events:         append([]SwitchEvent(nil), e.events...),
	}
	e.stateMu.RUnlock()
	return st
}

// SwitchManual immediately switches to targetEmail (or smart-picks the #1 Weekly+5h candidate if targetEmail == ""),
// bypassing IDLE_GATE so explicit operator commands never fail with a busy-gate error.
func (e *Engine) SwitchManual(ctx context.Context, targetEmail string) (SwitchResult, error) {
	e.switchMu.Lock()
	defer e.switchMu.Unlock()

	activeEmail := e.currentActiveEmail()
	target := strings.ToLower(strings.TrimSpace(targetEmail))
	reason := "manual_click"
	if target == "" {
		cand, err := e.pickTopCandidate(activeEmail)
		if err != nil {
			e.setState(StateIdle, "Không tìm thấy tài khoản dự phòng phù hợp", err.Error())
			return SwitchResult{}, err
		}
		target = cand.Email
		reason = "manual_smart_pick"
	}

	return e.executeSwitchLocked(ctx, activeEmail, target, "manual", reason)
}

// TriggerAutoSwitch waits calmly if IDLE_GATE is protecting a running agent session (never emitting a false failure error),
// then re-checks candidate ranking and executes the hot switch once Antigravity is safe to switch.
func (e *Engine) TriggerAutoSwitch(ctx context.Context, reason string) (SwitchResult, error) {
	if !e.autoMu.TryLock() {
		return SwitchResult{}, nil
	}
	defer e.autoMu.Unlock()

	if e.deps.IdleGate != nil {
		gst := e.deps.IdleGate.Status()
		if gst.Enabled && (gst.Busy || gst.GateLocked) {
			e.setState(StateWaitingIdle, fmt.Sprintf("⏳ Đang chờ phiên Antigravity hoàn tất tác vụ để tự động chuyển (%s)...", reason), "")
			_, ok := e.deps.IdleGate.WaitUntilIdle(ctx)
			if !ok {
				e.setState(StateIdle, "Đã hủy chờ tự động chuyển", "")
				return SwitchResult{}, ctx.Err()
			}
		}
	}

	e.switchMu.Lock()
	defer e.switchMu.Unlock()

	activeEmail := e.currentActiveEmail()
	cand, err := e.pickTopCandidate(activeEmail)
	if err != nil {
		e.setState(StateIdle, "Không còn tài khoản dự phòng đủ điều kiện để tự động chuyển", "")
		return SwitchResult{}, err
	}

	return e.executeSwitchLocked(ctx, activeEmail, cand.Email, "auto", reason)
}

func (e *Engine) currentActiveEmail() string {
	if sum := e.deps.QueryActiveSummary(); sum != nil {
		e.deps.Quotas.UpdateFromLiveSummary(sum)
		return strings.ToLower(strings.TrimSpace(sum.Email))
	}
	return ""
}

func (e *Engine) pickTopCandidate(activeEmail string) (Candidate, error) {
	if e.deps.Store == nil {
		return Candidate{}, errors.New("chưa cấu hình kho tài khoản")
	}
	creds, err := e.deps.Store.ListAccountCredentials()
	if err != nil {
		return Candidate{}, err
	}
	var healthSnap map[string]vault.TokenHealth
	if e.deps.Health != nil {
		healthSnap = e.deps.Health.Snapshot()
	}
	ranked := RankCandidates(creds, e.deps.Quotas.Snapshot(), healthSnap, activeEmail, e.deps.Config.Get())
	if len(ranked) == 0 {
		return Candidate{}, errors.New("không có tài khoản dự phòng nào đang BẬT và hợp lệ")
	}
	return ranked[0], nil
}

func (e *Engine) executeSwitchLocked(ctx context.Context, fromEmail, targetEmail, mode, reason string) (SwitchResult, error) {
	start := time.Now()
	e.setState(StateSwitching, fmt.Sprintf("⚡ Đang chuyển sang %s...", targetEmail), "")
	e.logTimeline(start, 0, "SWITCH_START", fmt.Sprintf("Bắt đầu chuyển tài khoản (%s) từ %s sang %s", mode, nonEmptyEmail(fromEmail), targetEmail))

	cred, err := e.deps.Store.GetAccountCredential(targetEmail)
	if err != nil {
		e.failSwitch(start, fromEmail, targetEmail, mode, err)
		return SwitchResult{}, err
	}

	// Refresh expiring or empty access_token before writing to WinCred
	if (strings.TrimSpace(cred.AccessToken) == "" || (!cred.Expiry.IsZero() && time.Until(cred.Expiry) < 5*time.Minute)) && e.deps.Refresher != nil {
		refAcc, refErr := e.deps.Refresher(ctx, cred.RefreshToken)
		if refErr != nil {
			wrapErr := fmt.Errorf("làm mới token của %s thất bại: %w", targetEmail, refErr)
			e.failSwitch(start, fromEmail, targetEmail, mode, wrapErr)
			return SwitchResult{}, wrapErr
		}
		cred.AccessToken = refAcc.AccessToken
		if strings.TrimSpace(refAcc.RefreshToken) != "" {
			cred.RefreshToken = refAcc.RefreshToken
		}
		cred.Expiry = refAcc.Expiry
		_ = e.deps.Store.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        cred.Email,
			AccessToken:  cred.AccessToken,
			RefreshToken: cred.RefreshToken,
			ExpiresIn:    refAcc.ExpiresIn,
			Expiry:       cred.Expiry,
			Tier:         cred.Tier,
			ProjectID:    cred.ProjectID,
		})
	}

	if err := e.deps.WriteCredentials(cred); err != nil {
		e.failSwitch(start, fromEmail, targetEmail, mode, err)
		return SwitchResult{}, err
	}
	e.logTimeline(start, time.Since(start), "WINCRED_WRITE", fmt.Sprintf("Đã ghi token mới của %s vào WinCred", targetEmail))

	verifiedEmail, err := e.deps.RecycleLS(ctx, targetEmail)
	if err != nil {
		e.failSwitch(start, fromEmail, targetEmail, mode, err)
		return SwitchResult{}, err
	}
	e.logTimeline(start, time.Since(start), "KILL_LS", "Language Server đã được yêu cầu khởi động lại")
	e.logTimeline(start, time.Since(start), "RAM_CHECK_DONE", fmt.Sprintf("Xác thực RAM thành công: %s", verifiedEmail))

	dur := time.Since(start)
	e.logTimeline(start, dur, "SWITCH_SUCCESS", fmt.Sprintf("Chuyển sang %s thành công hoàn tất", targetEmail))

	msg := fmt.Sprintf("✅ Đã chuyển sang %s (%dms)", targetEmail, dur.Milliseconds())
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
		FromEmail:  fromEmail,
		ToEmail:    targetEmail,
		Mode:       mode,
		Reason:     reason,
		DurationMs: dur.Milliseconds(),
		SwitchedAt: time.Now(),
		Duration:   dur,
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

// RefreshQuotas polls Cloud Code quota for a specific email (or all enabled accounts staggered when email == "").
func (e *Engine) RefreshQuotas(ctx context.Context, email string) (int, error) {
	if e.deps.Store == nil {
		return 0, errors.New("chưa cấu hình kho tài khoản")
	}
	wrapRefresher := func(cred vault.StoredCredential) TokenRefresher {
		if e.deps.Refresher == nil {
			return nil
		}
		return func(rCtx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			acc, err := e.deps.Refresher(rCtx, rt)
			if err == nil && strings.TrimSpace(acc.AccessToken) != "" {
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
		_, err = e.deps.Quotas.FetchAccountQuota(ctx, cred, wrapRefresher(cred))
		if err != nil {
			return 0, err
		}
		return 1, nil
	}

	creds, err := e.deps.Store.ListAccountCredentials()
	if err != nil {
		return 0, err
	}
	prevMsg := e.Status().StatusMessage
	e.setState(StateRefreshingQuota, "🔄 Đang cập nhật quota các tài khoản...", "")
	updated := 0
	for i, c := range creds {
		if ctx.Err() != nil {
			break
		}
		if strings.EqualFold(c.Status, "off") {
			continue
		}
		if _, fErr := e.deps.Quotas.FetchAccountQuota(ctx, c, wrapRefresher(c)); fErr == nil {
			updated++
		}
		if i < len(creds)-1 {
			select {
			case <-ctx.Done():
			case <-time.After(350 * time.Millisecond):
			}
		}
	}
	e.setState(StateIdle, prevMsg, "")
	return updated, nil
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

			quotaStalled := false
			if e.deps.IdleGate != nil {
				quotaStalled = e.deps.IdleGate.Status().QuotaStalled
			}

			var reason string
			switch {
			case quotaStalled:
				reason = "hết AI credits / quota trên phiên đang chạy"
			case sum.MinModelFraction > 0 && sum.MinModelFraction <= cfg.QuotaThreshold:
				reason = fmt.Sprintf("quota %.1f%% <= %.0f%%", sum.MinModelFraction*100, cfg.QuotaThreshold*100)
			case sum.AvailablePromptCredits > 0 && sum.AvailablePromptCredits <= cfg.LowCreditsThreshold:
				reason = fmt.Sprintf("prompt credits %d <= %d", sum.AvailablePromptCredits, cfg.LowCreditsThreshold)
			}
			if reason != "" {
				go func(r string) {
					_, _ = e.TriggerAutoSwitch(ctx, r)
				}(reason)
			}
		}
	}
}
