package guiwatch

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"as-oauth-booster/internal/idlegate"
)

// ContinuityEvent records one verification or conditional auto-resume step after an account switch.
type ContinuityEvent struct {
	Timestamp   time.Time `json:"timestamp"`
	Action      string    `json:"action"`
	TargetEmail string    `json:"target_email,omitempty"`
	Detail      string    `json:"detail"`
}

// ContinuityStatus summarizes the post-switch verification and continuation state for /api/status.
type ContinuityStatus struct {
	Enabled           bool              `json:"enabled"`
	LastTargetEmail   string            `json:"last_target_email,omitempty"`
	LastVerifiedEmail string            `json:"last_verified_email,omitempty"`
	LastSwitchAt      time.Time         `json:"last_switch_at,omitempty"`
	LastOutcome       string            `json:"last_outcome,omitempty"`
	Events            []ContinuityEvent `json:"events"`
}

// ContinuityConfig configures RAM identity polling and conditional continuation dispatch.
type ContinuityConfig struct {
	DaemonDir      string
	IsProcessAlive func(uint32) bool
	HistoryDirs    []string
	VerifyTimeout  time.Duration
	PollInterval   time.Duration
	SettleDelay    time.Duration
	SnapshotMaxAge time.Duration
	ResumePrompt   string
}

type activeThreadRecord struct {
	ThreadID string `json:"thread_id"`
	Model    string `json:"model"`
	Reason   string `json:"reason"`
}

type activeThreadsSnapshot struct {
	Timestamp     string               `json:"timestamp"`
	ActiveThreads []activeThreadRecord `json:"active_threads"`
}

// ContinuityCoordinator verifies newly loaded account identity in Language Server RAM and
// selectively wakes stalled or quota-interrupted conversations without duplicating active ones.
type ContinuityCoordinator struct {
	cfg ContinuityConfig

	mu                sync.RWMutex
	lastTargetEmail   string
	lastVerifiedEmail string
	lastSwitchAt      time.Time
	lastOutcome       string
	events            []ContinuityEvent
}

// NewContinuityCoordinator constructs a ContinuityCoordinator with safe production defaults.
func NewContinuityCoordinator(cfg ContinuityConfig) *ContinuityCoordinator {
	if strings.TrimSpace(cfg.DaemonDir) == "" {
		cfg.DaemonDir = idlegate.DefaultDaemonDir()
	}
	if cfg.IsProcessAlive == nil {
		cfg.IsProcessAlive = idlegate.IsProcessAlive
	}
	if cfg.VerifyTimeout <= 0 {
		cfg.VerifyTimeout = 20 * time.Second
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 400 * time.Millisecond
	}
	if cfg.SettleDelay <= 0 {
		cfg.SettleDelay = 2500 * time.Millisecond
	}
	if cfg.SnapshotMaxAge <= 0 {
		cfg.SnapshotMaxAge = 3 * time.Minute
	}
	if strings.TrimSpace(cfg.ResumePrompt) == "" {
		cfg.ResumePrompt = "Tài khoản đã được chuyển tự động thành công. Vui lòng tiếp tục công việc đang thực hiện."
	}
	return &ContinuityCoordinator{cfg: cfg}
}

// DiscoverActiveThreadHistoryDirs returns all active_threads_history directories across repo and stores.
func DiscoverActiveThreadHistoryDirs(repoRoot string, storeDirs ...string) []string {
	return discoverSubLogDirs(repoRoot, "active_threads_history", storeDirs...)
}

// Status returns a thread-safe snapshot of post-switch verification and continuation history.
func (c *ContinuityCoordinator) Status() ContinuityStatus {
	if c == nil {
		return ContinuityStatus{}
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	ev := make([]ContinuityEvent, len(c.events))
	copy(ev, c.events)
	return ContinuityStatus{
		Enabled:           true,
		LastTargetEmail:   c.lastTargetEmail,
		LastVerifiedEmail: c.lastVerifiedEmail,
		LastSwitchAt:      c.lastSwitchAt,
		LastOutcome:       c.lastOutcome,
		Events:            ev,
	}
}

// HandleSwitchTransition verifies targetEmail in the restarted Language Server and resumes any
// stalled snapshotted conversations once Antigravity Hub finishes native recovery.
func (c *ContinuityCoordinator) HandleSwitchTransition(ctx context.Context, targetEmail string) {
	if c == nil || strings.TrimSpace(targetEmail) == "" {
		return
	}
	now := time.Now()
	c.mu.Lock()
	if strings.EqualFold(c.lastTargetEmail, targetEmail) && !c.lastSwitchAt.IsZero() && now.Sub(c.lastSwitchAt) < 4*time.Second {
		c.mu.Unlock()
		return
	}
	c.lastTargetEmail = targetEmail
	c.lastSwitchAt = now
	c.lastOutcome = "VERIFYING_RAM"
	c.appendEventLocked("VERIFY_START", targetEmail, fmt.Sprintf("Bắt đầu xác thực RAM cho %s qua Connect-RPC", targetEmail))
	c.mu.Unlock()

	verifyCtx, cancelVerify := context.WithTimeout(ctx, c.cfg.VerifyTimeout)
	hub, verifiedEmail, verifyErr := idlegate.WaitForAccountEmailAcrossHubs(
		verifyCtx,
		c.cfg.DaemonDir,
		c.cfg.IsProcessAlive,
		targetEmail,
		c.cfg.PollInterval,
	)
	cancelVerify()

	if verifyErr != nil {
		c.recordOutcome("RAM_VERIFY_FAILED", targetEmail, "", verifyErr.Error())
		return
	}
	c.mu.Lock()
	c.lastVerifiedEmail = verifiedEmail
	c.appendEventLocked("RAM_VERIFIED", targetEmail, fmt.Sprintf("Đã xác thực %s đang chạy trên Language Server PID %d (port %d)", verifiedEmail, hub.PID, hub.HTTPPort))
	c.mu.Unlock()

	// Allow Antigravity Hub's native restart recovery notice to wake active turns before checking statuses.
	timer := time.NewTimer(c.cfg.SettleDelay)
	select {
	case <-ctx.Done():
		timer.Stop()
		return
	case <-timer.C:
	}

	threads := loadLatestActiveThreads(c.cfg.HistoryDirs, time.Now().Add(-c.cfg.SnapshotMaxAge))
	if len(threads) == 0 {
		c.recordOutcome("NO_ACTIVE_THREADS", targetEmail, verifiedEmail, "Không có phiên cần đánh thức sau khi chuyển")
		return
	}

	baseURL := fmt.Sprintf("http://127.0.0.1:%d", hub.HTTPPort)
	rpcCtx, cancelRPC := context.WithTimeout(ctx, 5*time.Second)
	trajs, trajErr := idlegate.QueryCascadeTrajectoriesDetailedRPC(rpcCtx, baseURL, hub.CSRFToken)
	cancelRPC()
	if trajErr != nil {
		c.recordOutcome("TRAJECTORY_QUERY_FAILED", targetEmail, verifiedEmail, trajErr.Error())
		return
	}

	resumedCount := 0
	skippedCount := 0
	for _, th := range threads {
		if !isResumableThreadReason(th.Reason) {
			continue
		}
		if info, ok := trajs[th.ThreadID]; ok && idlegate.IsActiveRunningCascadeStatus(info.Status) {
			skippedCount++
			c.recordEvent("AUTO_RESUME_SKIPPED_ALREADY_RUNNING", targetEmail, fmt.Sprintf("Thread %s đang tự chạy (%s) — giữ nguyên", th.ThreadID, info.Status))
			continue
		}
		if err := resumeSingleThread(ctx, baseURL, hub.CSRFToken, th, c.cfg.ResumePrompt); err != nil {
			c.recordEvent("AUTO_RESUME_FAILED", targetEmail, fmt.Sprintf("Thread %s lỗi gửi tiếp tục: %v", th.ThreadID, err))
			continue
		}
		resumedCount++
		c.recordEvent("AUTO_RESUME_SENT", targetEmail, fmt.Sprintf("Đã gửi lệnh tiếp tục cho thread %s (model=%s)", th.ThreadID, th.Model))
	}

	c.recordOutcome(
		fmt.Sprintf("DONE (resumed=%d, skipped_running=%d)", resumedCount, skippedCount),
		targetEmail,
		verifiedEmail,
		fmt.Sprintf("Hoàn tất hậu kiểm chuyển sang %s: resumed=%d, already_running=%d", verifiedEmail, resumedCount, skippedCount),
	)
}

func resumeSingleThread(ctx context.Context, baseURL string, csrfToken string, th activeThreadRecord, prompt string) error {
	callCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	_ = idlegate.LoadTrajectoryRPC(callCtx, baseURL, csrfToken, th.ThreadID)
	return idlegate.SendUserCascadeMessageRPC(callCtx, baseURL, csrfToken, th.ThreadID, prompt, th.Model)
}

func isResumableThreadReason(reason string) bool {
	switch strings.ToLower(strings.TrimSpace(reason)) {
	case "", "quota_error", "running", "interrupted", "api_error":
		return true
	default:
		return false
	}
}

func loadLatestActiveThreads(dirs []string, cutoff time.Time) []activeThreadRecord {
	type fileCand struct {
		path  string
		mtime time.Time
	}
	var cands []fileCand
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), "_active_threads.json") {
				continue
			}
			info, statErr := ent.Info()
			if statErr != nil || info.ModTime().Before(cutoff) {
				continue
			}
			cands = append(cands, fileCand{path: filepath.Join(dir, ent.Name()), mtime: info.ModTime()})
		}
	}
	if len(cands) == 0 {
		return nil
	}
	sort.Slice(cands, func(i, j int) bool {
		return cands[i].mtime.After(cands[j].mtime)
	})
	raw, err := os.ReadFile(cands[0].path)
	if err != nil {
		return nil
	}
	var snap activeThreadsSnapshot
	if json.Unmarshal(raw, &snap) != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []activeThreadRecord
	for _, th := range snap.ActiveThreads {
		id := strings.TrimSpace(th.ThreadID)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		th.ThreadID = id
		out = append(out, th)
	}
	return out
}

func (c *ContinuityCoordinator) recordEvent(action, targetEmail, detail string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.appendEventLocked(action, targetEmail, detail)
}

func (c *ContinuityCoordinator) recordOutcome(outcome, targetEmail, verifiedEmail, detail string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastOutcome = outcome
	if verifiedEmail != "" {
		c.lastVerifiedEmail = verifiedEmail
	}
	c.appendEventLocked(outcome, targetEmail, detail)
}

func (c *ContinuityCoordinator) appendEventLocked(action, targetEmail, detail string) {
	c.events = append(c.events, ContinuityEvent{
		Timestamp:   time.Now(),
		Action:      action,
		TargetEmail: targetEmail,
		Detail:      detail,
	})
	if len(c.events) > 20 {
		c.events = append([]ContinuityEvent(nil), c.events[len(c.events)-20:]...)
	}
}
