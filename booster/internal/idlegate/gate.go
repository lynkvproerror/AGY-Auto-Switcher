package idlegate

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// TransitionEvent logs mutex hold/release transitions for observability.
type TransitionEvent struct {
	Timestamp time.Time `json:"timestamp"`
	Action    string    `json:"action"`
	Reason    string    `json:"reason"`
}

// GateConfig controls Safe Idle-Gate Switch timing and naming.
type GateConfig struct {
	MutexName       string
	PollInterval    time.Duration
	ReleaseDebounce time.Duration
	Enabled         bool
}

// GateStatus summarizes live Safe Idle-Gate Switch state for /api/status and dashboard UI.
type GateStatus struct {
	Enabled             bool              `json:"enabled"`
	Busy                bool              `json:"busy"`
	GateLocked          bool              `json:"gate_locked"`
	Reason              string            `json:"reason"`
	ActiveRanPIDs       []uint32          `json:"active_ran_pids"`
	ActiveRanCount      int               `json:"active_ran_count"`
	ActiveAgentCount    int               `json:"active_agent_count"`
	ActiveSubagentCount int               `json:"active_subagent_count"`
	ActiveTurnCount     int               `json:"active_turn_count"`
	ActiveStepCount     int               `json:"active_step_count,omitempty"`
	ActiveTitles        []string          `json:"active_titles,omitempty"`
	TurnSource          string            `json:"turn_source,omitempty"`
	QuotaStalled        bool              `json:"quota_stalled,omitempty"`
	QuotaStalledAt      time.Time         `json:"quota_stalled_at,omitempty"`
	MutexName           string            `json:"mutex_name"`
	MutexError          string            `json:"mutex_error,omitempty"`
	DeferredEvents      []TransitionEvent `json:"deferred_events"`
}

// Gate coordinates with AS_Auto_Switcher_Pro via Windows named mutex so active RAN/turns finish before switch.
type Gate struct {
	detector *Detector
	cfg      GateConfig
	holder   *MutexHolder

	mu                    sync.RWMutex
	enabled               bool
	lastState             State
	locked                bool
	mutexErr              string
	idleSince             time.Time
	ignoreStallAtOrBefore time.Time
	events                []TransitionEvent
	waiters               []chan struct{}
}

// NewGate constructs an Idle Gate bound to detector and initializes the named mutex handle.
func NewGate(detector *Detector, cfg GateConfig) (*Gate, error) {
	if detector == nil {
		detector = NewDetector()
	}
	if cfg.MutexName == "" {
		cfg.MutexName = DefaultSwitchMutexName()
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 500 * time.Millisecond
	}
	if cfg.ReleaseDebounce < 0 {
		cfg.ReleaseDebounce = 0
	}

	holder, err := NewMutexHolder(cfg.MutexName)
	var mutexErr string
	if err != nil {
		mutexErr = err.Error()
	}

	return &Gate{
		detector: detector,
		cfg:      cfg,
		holder:   holder,
		enabled:  cfg.Enabled,
		mutexErr: mutexErr,
		lastState: State{
			Reason: "Đang khởi tạo Idle Gate...",
		},
	}, nil
}

// SetEnabled enables or disables safe-gate protection and immediately evaluates state transition.
func (g *Gate) SetEnabled(enabled bool) {
	g.mu.Lock()
	g.enabled = enabled
	g.mu.Unlock()
	g.EvaluateOnce()
}

// Status returns a snapshot of the Safe Idle-Gate state.
func (g *Gate) Status() GateStatus {
	g.mu.RLock()
	defer g.mu.RUnlock()

	eventsCopy := make([]TransitionEvent, len(g.events))
	copy(eventsCopy, g.events)
	pidsCopy := make([]uint32, len(g.lastState.ActiveRanPIDs))
	copy(pidsCopy, g.lastState.ActiveRanPIDs)
	var titlesCopy []string
	if len(g.lastState.ActiveTitles) > 0 {
		titlesCopy = make([]string, len(g.lastState.ActiveTitles))
		copy(titlesCopy, g.lastState.ActiveTitles)
	}

	reason := g.lastState.Reason
	if !g.enabled {
		reason = "Đã tắt bảo vệ Idle Gate (switch tự do)"
	}

	return GateStatus{
		Enabled:             g.enabled,
		Busy:                g.lastState.Busy,
		GateLocked:          g.locked,
		Reason:              reason,
		ActiveRanPIDs:       pidsCopy,
		ActiveRanCount:      g.lastState.ActiveRanCount,
		ActiveAgentCount:    g.lastState.ActiveAgentCount,
		ActiveSubagentCount: g.lastState.ActiveSubagentCount,
		ActiveTurnCount:     g.lastState.ActiveTurnCount,
		ActiveStepCount:     g.lastState.ActiveStepCount,
		ActiveTitles:        titlesCopy,
		TurnSource:          g.lastState.TurnSource,
		QuotaStalled:        g.lastState.QuotaStalled,
		QuotaStalledAt:      g.lastState.QuotaStalledAt,
		MutexName:           g.cfg.MutexName,
		MutexError:          g.mutexErr,
		DeferredEvents:      eventsCopy,
	}
}

// Run polls detector until ctx is cancelled, always releasing the mutex on shutdown.
func (g *Gate) Run(ctx context.Context) {
	defer g.Close()
	g.EvaluateOnce()

	ticker := time.NewTicker(g.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			g.EvaluateOnce()
		}
	}
}

// MarkQuotaStallHandled records that any transcript quota/credits stall modified at or before handledAt has already been
// resolved by a completed account switch, preventing stale pre-switch transcript errors from suppressing ReleaseDebounce
// or re-reporting QuotaStalled on the newly switched account.
func (g *Gate) MarkQuotaStallHandled(handledAt time.Time) {
	if g == nil || handledAt.IsZero() {
		return
	}
	g.mu.Lock()
	if handledAt.After(g.ignoreStallAtOrBefore) {
		g.ignoreStallAtOrBefore = handledAt
	}
	if g.lastState.QuotaStalled && !g.lastState.QuotaStalledAt.IsZero() && !g.lastState.QuotaStalledAt.After(g.ignoreStallAtOrBefore) {
		g.lastState.QuotaStalled = false
	}
	g.mu.Unlock()
}

// EvaluateOnce probes Antigravity activity once and acquires/releases the caller-boundary mutex.
func (g *Gate) EvaluateOnce() {
	st := g.detector.Probe()

	g.mu.Lock()
	if st.QuotaStalled && !g.ignoreStallAtOrBefore.IsZero() && !st.QuotaStalledAt.IsZero() && !st.QuotaStalledAt.After(g.ignoreStallAtOrBefore) {
		st.QuotaStalled = false
	}
	enabled := g.enabled
	currentlyLocked := g.locked
	idleSince := g.idleSince
	g.lastState = st
	g.mu.Unlock()

	if !enabled {
		if currentlyLocked {
			g.releaseLock("Đã tắt Safe Idle-Gate — mở khóa switch")
		} else {
			g.mu.Lock()
			g.notifyIdleWaitersLocked()
			g.mu.Unlock()
		}
		return
	}

	if st.Busy {
		g.mu.Lock()
		g.idleSince = time.Time{}
		g.mu.Unlock()

		if !currentlyLocked {
			g.acquireLock(st.Reason)
		}
		return
	}

	// Currently IDLE: reset/advance debounce timer before releasing mutex so brief between-step gaps stay safe.
	now := time.Now()
	g.mu.Lock()
	if idleSince.IsZero() {
		idleSince = now
		g.idleSince = now
	}
	elapsed := now.Sub(idleSince)
	g.mu.Unlock()

	if currentlyLocked && (st.QuotaStalled || elapsed >= g.cfg.ReleaseDebounce) {
		reason := "Antigravity đã IDLE — cho phép đổi tài khoản an toàn"
		if st.QuotaStalled {
			reason = "Phát hiện hết AI credits / quota — mở khóa IDLE_GATE ngay lập tức"
		}
		g.releaseLock(reason)
		return
	}
	if !currentlyLocked {
		g.mu.Lock()
		g.notifyIdleWaitersLocked()
		g.mu.Unlock()
	}
}

// WaitUntilIdle blocks until the Safe Idle-Gate reports IDLE and unlocked, or ctx expires.
func (g *Gate) WaitUntilIdle(ctx context.Context) (GateStatus, bool) {
	for {
		g.mu.Lock()
		if !g.enabled || (!g.lastState.Busy && !g.locked) {
			g.mu.Unlock()
			return g.Status(), true
		}
		ch := make(chan struct{})
		g.waiters = append(g.waiters, ch)
		g.mu.Unlock()

		select {
		case <-ctx.Done():
			return g.Status(), false
		case <-ch:
		}
	}
}

func (g *Gate) acquireLock(reason string) {
	if g.holder == nil {
		return
	}
	acquired, err := g.holder.LockNowait()
	g.mu.Lock()
	defer g.mu.Unlock()
	if err != nil {
		g.mutexErr = err.Error()
		return
	}
	g.mutexErr = ""
	if acquired {
		g.locked = true
		g.appendEventLocked("HOLD_MUTEX", fmt.Sprintf("Chặn switch vì: %s", reason))
	}
}

func (g *Gate) releaseLock(reason string) {
	if g.holder == nil {
		return
	}
	err := g.holder.Unlock()
	g.mu.Lock()
	defer g.mu.Unlock()
	if err != nil {
		g.mutexErr = err.Error()
		return
	}
	g.mutexErr = ""
	g.locked = false
	g.appendEventLocked("RELEASE_MUTEX", reason)
	g.notifyIdleWaitersLocked()
}

func (g *Gate) notifyIdleWaitersLocked() {
	for _, ch := range g.waiters {
		close(ch)
	}
	g.waiters = nil
}

func (g *Gate) appendEventLocked(action, reason string) {
	ev := TransitionEvent{
		Timestamp: time.Now(),
		Action:    action,
		Reason:    reason,
	}
	g.events = append(g.events, ev)
	if len(g.events) > 20 {
		g.events = append([]TransitionEvent(nil), g.events[len(g.events)-20:]...)
	}
}

// Close releases any held lock and shuts down the OS-thread mutex holder.
func (g *Gate) Close() {
	if g.holder == nil {
		return
	}
	_ = g.holder.Close()
	g.mu.Lock()
	g.locked = false
	g.mu.Unlock()
}
