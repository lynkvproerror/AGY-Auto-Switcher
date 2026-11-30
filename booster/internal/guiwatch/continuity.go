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

// ContinuityConfig configures pre-switch thread snapshotting, RAM identity polling, and conditional continuation dispatch.
type ContinuityConfig struct {
	DaemonDir      string
	BrainDir       string
	IsProcessAlive func(uint32) bool
	HistoryDirs    []string
	VerifyTimeout  time.Duration
	PollInterval   time.Duration
	SettleDelay    time.Duration
	SnapshotMaxAge time.Duration
	ResumePrompt   string
}

// ActiveThreadRecord represents an active, mid-turn, or error-interrupted agent thread captured before switching.
type ActiveThreadRecord struct {
	ThreadID string `json:"thread_id"`
	Model    string `json:"model"`
	Reason   string `json:"reason"`
}

type activeThreadsSnapshot struct {
	Timestamp     string               `json:"timestamp"`
	ActiveThreads []ActiveThreadRecord `json:"active_threads"`
}

// ContinuityCoordinator snapshots active/interrupted threads prior to LS recycle, verifies newly loaded
// account identity in Language Server RAM, and wakes interrupted conversations on the new account.
type ContinuityCoordinator struct {
	cfg ContinuityConfig

	mu                sync.RWMutex
	pendingThreads    []ActiveThreadRecord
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
	if strings.TrimSpace(cfg.BrainDir) == "" {
		cfg.BrainDir = idlegate.DefaultBrainDir()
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
		cfg.SettleDelay = 1800 * time.Millisecond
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

// CapturePreSwitchSnapshot inspects live Language Server trajectories and recent conversation transcripts
// BEFORE recycling language_server.exe, saving active/interrupted threads both in memory and to HistoryDirs.
func (c *ContinuityCoordinator) CapturePreSwitchSnapshot(ctx context.Context) []ActiveThreadRecord {
	if c == nil {
		return nil
	}
	now := time.Now()
	byID := map[string]ActiveThreadRecord{}
	var activeModelID string

	hubs := idlegate.ParseLiveDaemonHubs(c.cfg.DaemonDir, c.cfg.IsProcessAlive)
	for _, hub := range hubs {
		baseURL := fmt.Sprintf("http://127.0.0.1:%d", hub.HTTPPort)
		if activeModelID == "" {
			mCtx, cancelM := context.WithTimeout(ctx, 1200*time.Millisecond)
			if mID, _, err := idlegate.QuerySupportedModelIDsRPC(mCtx, baseURL, hub.CSRFToken); err == nil && mID != "" {
				activeModelID = mID
			}
			cancelM()
		}
		tCtx, cancelT := context.WithTimeout(ctx, 1200*time.Millisecond)
		ids, err := idlegate.QueryCascadeTrajectoriesRPC(tCtx, baseURL, hub.CSRFToken, now.Add(-30*time.Minute))
		cancelT()
		if err == nil {
			for _, id := range ids {
				byID[id] = ActiveThreadRecord{
					ThreadID: id,
					Model:    activeModelID,
					Reason:   "running",
				}
			}
		}
	}

	for id, reason := range idlegate.ScanInterruptedBrainConversations(c.cfg.BrainDir, now, 15*time.Minute) {
		if _, exists := byID[id]; !exists {
			byID[id] = ActiveThreadRecord{
				ThreadID: id,
				Model:    activeModelID,
				Reason:   reason,
			}
		}
	}

	var out []ActiveThreadRecord
	for _, rec := range byID {
		out = append(out, rec)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ThreadID < out[j].ThreadID })

	c.mu.Lock()
	c.pendingThreads = append([]ActiveThreadRecord(nil), out...)
	c.appendEventLocked("PRE_SWITCH_SNAPSHOT", "", fmt.Sprintf("Đã chụp %d phiên hoạt động/gián đoạn trước khi chuyển tài khoản", len(out)))
	c.mu.Unlock()

	if len(out) > 0 && len(c.cfg.HistoryDirs) > 0 {
		snap := activeThreadsSnapshot{
			Timestamp:     now.Format("2006-01-02 15:04:05"),
			ActiveThreads: out,
		}
		if raw, err := json.MarshalIndent(snap, "", "  "); err == nil {
			fname := fmt.Sprintf("%s_%03d_active_threads.json", now.Format("2006-01-02-15-04-05"), now.Nanosecond()/1e6)
			for _, dir := range c.cfg.HistoryDirs {
				if strings.TrimSpace(dir) == "" || os.MkdirAll(dir, 0o700) != nil {
					continue
				}
				dst := filepath.Join(dir, fname)
				tmp := dst + ".tmp"
				if os.WriteFile(tmp, raw, 0o600) == nil {
					_ = os.Rename(tmp, dst)
				}
				pruneSnapshotDir(dir, 12)
			}
		}
	}

	return out
}

func pruneSnapshotDir(dir string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), "_active_threads.json") {
			names = append(names, e.Name())
		}
	}
	if len(names) <= keep {
		return
	}
	sort.Strings(names)
	for _, old := range names[:len(names)-keep] {
		_ = os.Remove(filepath.Join(dir, old))
	}
}

// HandleSwitchTransition verifies targetEmail in the restarted Language Server and resumes any
// snapshotted conversations once Antigravity Hub finishes native recovery.
func (c *ContinuityCoordinator) HandleSwitchTransition(ctx context.Context, targetEmail string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	pending := append([]ActiveThreadRecord(nil), c.pendingThreads...)
	c.pendingThreads = nil
	c.mu.Unlock()
	c.HandleSwitchTransitionWithThreads(ctx, targetEmail, pending)
}

// HandleSwitchTransitionWithThreads verifies targetEmail in Language Server RAM and resumes explicitThreads
// (merged with any recent disk snapshot) using model IDs validated against the newly loaded account.
func (c *ContinuityCoordinator) HandleSwitchTransitionWithThreads(ctx context.Context, targetEmail string, explicitThreads []ActiveThreadRecord) {
	if c == nil || strings.TrimSpace(targetEmail) == "" {
		return
	}
	now := time.Now()
	c.mu.Lock()
	if strings.EqualFold(c.lastTargetEmail, targetEmail) && !c.lastSwitchAt.IsZero() && now.Sub(c.lastSwitchAt) < 2*time.Second && len(explicitThreads) == 0 {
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

	// Allow Antigravity Hub's native restart recovery to settle before checking trajectory statuses.
	timer := time.NewTimer(c.cfg.SettleDelay)
	select {
	case <-ctx.Done():
		timer.Stop()
		return
	case <-timer.C:
	}

	threads := mergeThreadLists(explicitThreads, loadLatestActiveThreads(c.cfg.HistoryDirs, time.Now().Add(-c.cfg.SnapshotMaxAge)))
	if len(threads) == 0 {
		c.recordOutcome("NO_ACTIVE_THREADS", targetEmail, verifiedEmail, "Không có phiên cần đánh thức sau khi chuyển")
		return
	}

	baseURL := fmt.Sprintf("http://127.0.0.1:%d", hub.HTTPPort)
	rpcCtx, cancelRPC := context.WithTimeout(ctx, 5*time.Second)
	trajs, trajErr := idlegate.QueryCascadeTrajectoriesDetailedRPC(rpcCtx, baseURL, hub.CSRFToken)
	newActiveModel, supportedModels, _ := idlegate.QuerySupportedModelIDsRPC(rpcCtx, baseURL, hub.CSRFToken)
	cancelRPC()
	if trajErr != nil {
		trajs = map[string]idlegate.TrajectoryInfo{}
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
		resolvedModel := resolveCompatibleModel(th.Model, newActiveModel, supportedModels)
		th.Model = resolvedModel
		if err := resumeSingleThreadWithRetry(ctx, baseURL, hub.CSRFToken, th, c.cfg.ResumePrompt); err != nil {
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

func resolveCompatibleModel(requested string, newActive string, supported map[string]bool) string {
	req := strings.TrimSpace(requested)
	if req != "" && (len(supported) == 0 || supported[req]) {
		return req
	}
	if act := strings.TrimSpace(newActive); act != "" {
		return act
	}
	return req
}

func mergeThreadLists(primary []ActiveThreadRecord, secondary []ActiveThreadRecord) []ActiveThreadRecord {
	seen := map[string]bool{}
	var out []ActiveThreadRecord
	for _, list := range [][]ActiveThreadRecord{primary, secondary} {
		for _, th := range list {
			id := strings.TrimSpace(th.ThreadID)
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			th.ThreadID = id
			out = append(out, th)
		}
	}
	return out
}

func resumeSingleThreadWithRetry(ctx context.Context, baseURL string, csrfToken string, th ActiveThreadRecord, prompt string) error {
	for attempt := 0; attempt < 2; attempt++ {
		callCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		_ = idlegate.SmartFocusConversationRPC(callCtx, baseURL, csrfToken, th.ThreadID)
		_ = idlegate.LoadTrajectoryRPC(callCtx, baseURL, csrfToken, th.ThreadID)
		err := idlegate.SendUserCascadeMessageRPC(callCtx, baseURL, csrfToken, th.ThreadID, prompt, th.Model)
		cancel()
		if err == nil {
			return nil
		}
		if attempt == 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(300 * time.Millisecond):
			}
			continue
		}
		return err
	}
	return nil
}

func isResumableThreadReason(reason string) bool {
	switch strings.ToLower(strings.TrimSpace(reason)) {
	case "", "quota_error", "running", "interrupted", "api_error":
		return true
	default:
		return false
	}
}

func loadLatestActiveThreads(dirs []string, cutoff time.Time) []ActiveThreadRecord {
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
	return mergeThreadLists(snap.ActiveThreads, nil)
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
		Action      : action,
		TargetEmail: targetEmail,
		Detail:      detail,
	})
	if len(c.events) > 20 {
		c.events = append([]ContinuityEvent(nil), c.events[len(c.events)-20:]...)
	}
}
