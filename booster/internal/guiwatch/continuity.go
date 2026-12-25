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
	DaemonDir            string
	BrainDir             string
	IsProcessAlive       func(uint32) bool
	HistoryDirs          []string
	VerifyTimeout        time.Duration
	PollInterval         time.Duration
	SettleDelay          time.Duration
	SnapshotMaxAge       time.Duration
	WakeupVerifyWindow   time.Duration
	HotSwapWatchWindow        time.Duration
	HotSwapWatchInterval      time.Duration
	HotSwapCancelRescueWindow time.Duration
	OnModelIncompatible       func(email string, modelID string)
	ResumePrompt         string
}

// ActiveThreadRecord represents an active, mid-turn, or error-interrupted root agent thread captured before switching.
type ActiveThreadRecord struct {
	ThreadID     string    `json:"thread_id"`
	Project      string    `json:"project,omitempty"`
	IsMainPane   bool      `json:"is_main_pane,omitempty"`
	Model        string    `json:"model,omitempty"`
	ModelSlug    string    `json:"model_slug,omitempty"`
	ModelLabel   string    `json:"model_label,omitempty"`
	Reason       string    `json:"reason,omitempty"`
	PreStepCount int       `json:"pre_step_count,omitempty"`
	SubagentIDs  []string  `json:"subagent_ids,omitempty"`
	CapturedAt   time.Time `json:"captured_at,omitempty"`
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
	hotSwapGen        uint64
	rescuedSteps      map[string]time.Time
	pendingThreads    []ActiveThreadRecord
	pendingHotThreads []ActiveThreadRecord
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
		cfg.IsProcessAlive = idlegate.IsLanguageServerProcessAlive
	}
	if cfg.VerifyTimeout <= 0 {
		cfg.VerifyTimeout = 20 * time.Second
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 400 * time.Millisecond
	}
	if cfg.SettleDelay <= 0 {
		cfg.SettleDelay = 2600 * time.Millisecond
	}
	if cfg.SnapshotMaxAge <= 0 {
		cfg.SnapshotMaxAge = 3 * time.Minute
	}
	if cfg.WakeupVerifyWindow <= 0 {
		cfg.WakeupVerifyWindow = 4500 * time.Millisecond
	}
	if cfg.HotSwapWatchWindow <= 0 {
		cfg.HotSwapWatchWindow = 90 * time.Second
	}
	if cfg.HotSwapWatchInterval <= 0 {
		cfg.HotSwapWatchInterval = 3 * time.Second
	}
	if cfg.HotSwapCancelRescueWindow <= 0 {
		cfg.HotSwapCancelRescueWindow = 15 * time.Second
	}
	if strings.TrimSpace(cfg.ResumePrompt) == "" {
		cfg.ResumePrompt = "Tài khoản đã được chuyển tự động thành công. Vui lòng tiếp tục công việc đang thực hiện."
	}
	return &ContinuityCoordinator{
		cfg:          cfg,
		rescuedSteps: make(map[string]time.Time),
	}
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
// BEFORE recycling language_server.exe, filtering out child subagent trajectories, preserving each conversation's
// own model slug/enum and main-pane focus state, and saving threads both in memory and to HistoryDirs.
func (c *ContinuityCoordinator) CapturePreSwitchSnapshot(ctx context.Context) []ActiveThreadRecord {
	if c == nil {
		return nil
	}
	now := time.Now()
	byID := map[string]ActiveThreadRecord{}
	subagentIDs := map[string]bool{}
	viewTimeByID := map[string]time.Time{}
	var catalog idlegate.ModelCatalog

	hubs := idlegate.ParseLiveDaemonHubs(c.cfg.DaemonDir, c.cfg.IsProcessAlive)
	for _, hub := range hubs {
		baseURL := hub.BaseURL()
		if catalog.DefaultModel == "" && len(catalog.SupportedModels) == 0 {
			mCtx, cancelM := context.WithTimeout(ctx, 1200*time.Millisecond)
			if cat, err := idlegate.QueryModelCatalogRPC(mCtx, baseURL, hub.CSRFToken); err == nil {
				catalog = cat
			}
			cancelM()
		}
		tCtx, cancelT := context.WithTimeout(ctx, 1500*time.Millisecond)
		trajs, err := idlegate.QueryCascadeTrajectoriesDetailedRPC(tCtx, baseURL, hub.CSRFToken)
		cancelT()
		if err != nil {
			continue
		}
		cutoff := now.Add(-30 * time.Minute)
		for id, traj := range trajs {
			if idlegate.IsSubagentTrajectory(id, traj) {
				subagentIDs[id] = true
				continue
			}
			if vt, ok := idlegate.ParseTrajectoryTimestamp(traj.LastUserViewTime); ok {
				viewTimeByID[id] = vt
			}
			if !idlegate.IsActiveRunningCascadeStatus(traj.Status) {
				continue
			}
			if strings.TrimSpace(traj.LastModifiedTime) != "" {
				if ts, ok := idlegate.ParseTrajectoryTimestamp(traj.LastModifiedTime); ok && ts.Before(cutoff) {
					continue
				}
			}
			slug := idlegate.ExtractRecentTranscriptModelSlug(c.cfg.BrainDir, id)
			modelEnum := resolveSnapshotModel(slug, catalog)
			byID[id] = ActiveThreadRecord{
				ThreadID:     id,
				Project:      traj.ProjectID,
				Model:        modelEnum,
				ModelSlug:    slug,
				ModelLabel:   catalog.ModelToLabel[modelEnum],
				Reason:       "running",
				PreStepCount: traj.StepCount,
				CapturedAt:   now.UTC(),
			}
		}
	}

	for id, reason := range idlegate.ScanInterruptedBrainConversations(c.cfg.BrainDir, now, 15*time.Minute) {
		if subagentIDs[id] {
			continue
		}
		if _, exists := byID[id]; !exists {
			slug := idlegate.ExtractRecentTranscriptModelSlug(c.cfg.BrainDir, id)
			modelEnum := resolveSnapshotModel(slug, catalog)
			byID[id] = ActiveThreadRecord{
				ThreadID:   id,
				Model:      modelEnum,
				ModelSlug:  slug,
				ModelLabel: catalog.ModelToLabel[modelEnum],
				Reason:     reason,
				CapturedAt: now.UTC(),
			}
		}
	}

	// Mark the single most recently viewed root conversation as IsMainPane so background panes never steal UI focus
	var mainID string
	var newestView time.Time
	for id := range byID {
		if vt, ok := viewTimeByID[id]; ok && (mainID == "" || vt.After(newestView)) {
			mainID = id
			newestView = vt
		}
	}

	var out []ActiveThreadRecord
	for id, rec := range byID {
		if mainID != "" && id == mainID {
			rec.IsMainPane = true
		}
		out = append(out, rec)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IsMainPane != out[j].IsMainPane {
			return out[i].IsMainPane
		}
		return out[i].ThreadID < out[j].ThreadID
	})
	if len(out) == 1 && mainID == "" {
		out[0].IsMainPane = true
	}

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

func resolveRootConversationID(startID string, trajs map[string]idlegate.TrajectoryInfo) string {
	cur := strings.TrimSpace(startID)
	for hop := 0; hop < 8 && cur != ""; hop++ {
		info, ok := trajs[cur]
		if !ok || !idlegate.IsSubagentTrajectory(cur, info) {
			return cur
		}
		next := strings.TrimSpace(info.RootConversationID)
		if next == "" || strings.EqualFold(next, cur) {
			return cur
		}
		cur = next
	}
	return cur
}

func appendUniqueSubagentID(ids []string, cand string) []string {
	cand = strings.TrimSpace(cand)
	if cand == "" {
		return ids
	}
	for _, existing := range ids {
		if strings.EqualFold(existing, cand) {
			return ids
		}
	}
	return append(ids, cand)
}

// CapturePreHotSwap records currently RUNNING root trajectories (plus IDLE root trajectories hosting RUNNING child
// subagents) purely in memory (zero disk snapshot files) immediately before HotSwapLS so HandleHotSwapTransition can
// wake any root stream or subagent-delegated root dropped by mid-turn emergency switches or UI reloads.
func (c *ContinuityCoordinator) CapturePreHotSwap(ctx context.Context) []ActiveThreadRecord {
	if c == nil {
		return nil
	}
	now := time.Now()
	byID := map[string]ActiveThreadRecord{}
	viewTimeByID := map[string]time.Time{}
	var catalog idlegate.ModelCatalog

	hubs := idlegate.ParseLiveDaemonHubs(c.cfg.DaemonDir, c.cfg.IsProcessAlive)
	for _, hub := range hubs {
		baseURL := hub.BaseURL()
		if catalog.DefaultModel == "" && len(catalog.SupportedModels) == 0 {
			mCtx, cancelM := context.WithTimeout(ctx, 1000*time.Millisecond)
			if cat, err := idlegate.QueryModelCatalogRPC(mCtx, baseURL, hub.CSRFToken); err == nil {
				catalog = cat
			}
			cancelM()
		}
		tCtx, cancelT := context.WithTimeout(ctx, 1200*time.Millisecond)
		trajs, err := idlegate.QueryCascadeTrajectoriesDetailedRPC(tCtx, baseURL, hub.CSRFToken)
		cancelT()
		if err != nil {
			continue
		}
		cutoff := now.Add(-30 * time.Minute)
		for id, traj := range trajs {
			if idlegate.IsSubagentTrajectory(id, traj) || !idlegate.IsActiveRunningCascadeStatus(traj.Status) {
				continue
			}
			if strings.TrimSpace(traj.LastModifiedTime) != "" {
				if ts, ok := idlegate.ParseTrajectoryTimestamp(traj.LastModifiedTime); ok && ts.Before(cutoff) {
					continue
				}
			}
			if vt, ok := idlegate.ParseTrajectoryTimestamp(traj.LastUserViewTime); ok {
				viewTimeByID[id] = vt
			}
			slug := idlegate.ExtractRecentTranscriptModelSlug(c.cfg.BrainDir, id)
			modelEnum := resolveSnapshotModel(slug, catalog)
			byID[id] = ActiveThreadRecord{
				ThreadID:     id,
				Project:      traj.ProjectID,
				Model:        modelEnum,
				ModelSlug:    slug,
				ModelLabel:   catalog.ModelToLabel[modelEnum],
				Reason:       "running",
				PreStepCount: traj.StepCount,
				CapturedAt:   now.UTC(),
			}
		}
		for id, traj := range trajs {
			if !idlegate.IsSubagentTrajectory(id, traj) || !idlegate.IsActiveRunningCascadeStatus(traj.Status) {
				continue
			}
			if strings.TrimSpace(traj.LastModifiedTime) != "" {
				if ts, ok := idlegate.ParseTrajectoryTimestamp(traj.LastModifiedTime); ok && ts.Before(cutoff) {
					continue
				}
			}
			rootID := resolveRootConversationID(id, trajs)
			if rootID == "" || strings.EqualFold(rootID, id) {
				continue
			}
			rec, exists := byID[rootID]
			if !exists {
				rootTraj, hasRoot := trajs[rootID]
				if hasRoot {
					if vt, ok := idlegate.ParseTrajectoryTimestamp(rootTraj.LastUserViewTime); ok {
						viewTimeByID[rootID] = vt
					}
				}
				slug := idlegate.ExtractRecentTranscriptModelSlug(c.cfg.BrainDir, rootID)
				if slug == "" {
					slug = idlegate.ExtractRecentTranscriptModelSlug(c.cfg.BrainDir, id)
				}
				modelEnum := resolveSnapshotModel(slug, catalog)
				rec = ActiveThreadRecord{
					ThreadID:     rootID,
					Project:      rootTraj.ProjectID,
					Model:        modelEnum,
					ModelSlug:    slug,
					ModelLabel:   catalog.ModelToLabel[modelEnum],
					Reason:       "running",
					PreStepCount: rootTraj.StepCount,
					CapturedAt:   now.UTC(),
				}
			}
			rec.SubagentIDs = appendUniqueSubagentID(rec.SubagentIDs, id)
			byID[rootID] = rec
		}
	}
	var mainID string
	var newestView time.Time
	for id := range byID {
		if vt, ok := viewTimeByID[id]; ok && (mainID == "" || vt.After(newestView)) {
			mainID = id
			newestView = vt
		}
	}
	out := make([]ActiveThreadRecord, 0, len(byID))
	for id, rec := range byID {
		if mainID != "" && id == mainID {
			rec.IsMainPane = true
		}
		out = append(out, rec)
	}
	if len(out) == 1 && mainID == "" {
		out[0].IsMainPane = true
	}
	c.mu.Lock()
	c.pendingHotThreads = append([]ActiveThreadRecord(nil), out...)
	c.mu.Unlock()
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

func (c *ContinuityCoordinator) nextHotSwapGen() uint64 {
	c.mu.Lock()
	c.hotSwapGen++
	gen := c.hotSwapGen
	c.mu.Unlock()
	return gen
}

func (c *ContinuityCoordinator) currentHotSwapGen() uint64 {
	c.mu.RLock()
	gen := c.hotSwapGen
	c.mu.RUnlock()
	return gen
}

// HandleHotSwapTransition verifies targetEmail in the live non-restarted Language Server and runs both an immediate
// check and a bounded post-switch watchdog window (default 90s) so active conversations executing local tools across
// the hot-swap that emit a delayed 404/model_mismatch on their next LLM call (+35s, +49s...) are rescued once with
// zero prompt injection into healthy conversations.
func (c *ContinuityCoordinator) HandleHotSwapTransition(ctx context.Context, targetEmail string) {
	if c == nil || strings.TrimSpace(targetEmail) == "" {
		return
	}
	myGen := c.nextHotSwapGen()
	now := time.Now()
	c.mu.Lock()
	var preRunning []ActiveThreadRecord
	sourceThreads := c.pendingHotThreads
	if len(sourceThreads) == 0 {
		sourceThreads = c.pendingThreads
	}
	for _, th := range sourceThreads {
		if strings.EqualFold(strings.TrimSpace(th.Reason), "running") {
			preRunning = append(preRunning, th)
		}
	}
	c.pendingHotThreads = nil
	c.pendingThreads = nil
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
		c.recordOutcome("HOT_SWAP_VERIFY_FAILED", targetEmail, "", verifyErr.Error())
		return
	}

	timer := time.NewTimer(c.cfg.SettleDelay)
	select {
	case <-ctx.Done():
		timer.Stop()
		return
	case <-timer.C:
	}

	baseURL := hub.BaseURL()
	handledDropped := make(map[string]bool, len(preRunning))
	scanPass := func(checkEmail bool) (int, bool) {
		if c.currentHotSwapGen() != myGen || ctx.Err() != nil {
			return 0, false
		}
		if checkEmail {
			eCtx, cancelE := context.WithTimeout(ctx, 1500*time.Millisecond)
			curEmail, eErr := idlegate.QueryUserStatusRPC(eCtx, baseURL, hub.CSRFToken)
			cancelE()
			if eErr == nil && strings.TrimSpace(curEmail) != "" && !strings.EqualFold(strings.TrimSpace(curEmail), strings.TrimSpace(targetEmail)) {
				return 0, false
			}
		}
		rpcCtx, cancelRPC := context.WithTimeout(ctx, 5*time.Second)
		trajs, trajErr := idlegate.QueryCascadeTrajectoriesDetailedRPC(rpcCtx, baseURL, hub.CSRFToken)
		catalog, _ := idlegate.QueryModelCatalogRPC(rpcCtx, baseURL, hub.CSRFToken)
		cancelRPC()
		if trajErr != nil {
			return 0, true
		}
		allowCanceled := !checkEmail || time.Since(now) <= c.cfg.HotSwapCancelRescueWindow
		n := c.rescueRecentPostSwitchErrors(ctx, baseURL, hub.CSRFToken, targetEmail, trajs, catalog, handledDropped, now)
		for _, th := range preRunning {
			if handledDropped[th.ThreadID] {
				continue
			}
			info, hasInfo := trajs[th.ThreadID]
			if hasInfo && idlegate.IsSubagentTrajectory(th.ThreadID, info) {
				handledDropped[th.ThreadID] = true
				continue
			}
			if hasInfo && idlegate.IsActiveRunningCascadeStatus(info.Status) {
				continue
			}
			hasRunningChild := false
			for subID, subInfo := range trajs {
				if !idlegate.IsSubagentTrajectory(subID, subInfo) || !idlegate.IsActiveRunningCascadeStatus(subInfo.Status) {
					continue
				}
				if strings.EqualFold(resolveRootConversationID(subID, trajs), th.ThreadID) {
					hasRunningChild = true
					break
				}
			}
			if hasRunningChild {
				continue
			}
			// Thread (or its delegated child subagent) was RUNNING right before hot-swap and is now non-running:
			// verify transcript shows a genuine mid-turn drop (including switch-induced CANCELED/ERROR aborts inside
			// HotSwapCancelRescueWindow) rather than normal completion or a late manual user cancel.
			intrReason := idlegate.InspectHotSwapDropReason(c.cfg.BrainDir, th.ThreadID, allowCanceled)
			if intrReason == "" && len(th.SubagentIDs) > 0 {
				for _, subID := range th.SubagentIDs {
					if subReason := idlegate.InspectHotSwapDropReason(c.cfg.BrainDir, subID, allowCanceled); subReason != "" {
						intrReason = "subagent_" + subReason
						break
					}
				}
			}
			if intrReason == "" {
				handledDropped[th.ThreadID] = true
				continue
			}
			if strings.TrimSpace(th.ModelSlug) == "" {
				th.ModelSlug = idlegate.ExtractRecentTranscriptModelSlug(c.cfg.BrainDir, th.ThreadID)
			}
			th.Model = resolveThreadModelOnNewAccount(th, catalog)
			preSteps := th.PreStepCount
			if hasInfo && info.StepCount > preSteps {
				preSteps = info.StepCount
			}
			if err := resumeAndVerifyThreadWakeup(ctx, baseURL, hub.CSRFToken, th, preSteps, c.cfg.ResumePrompt, c.cfg.WakeupVerifyWindow, c.cfg.PollInterval); err != nil {
				c.recordEvent("HOT_SWAP_DROP_RESUME_FAILED", targetEmail, fmt.Sprintf("Thread %s lỗi đánh thức sau hot-swap: %v", th.ThreadID, err))
				continue
			}
			handledDropped[th.ThreadID] = true
			n++
			c.recordEvent("HOT_SWAP_DROP_RESUMED", targetEmail, fmt.Sprintf("Đã tự động tiếp tục thread %s bị ngắt giữa lượt sau hot-swap (model=%s)", th.ThreadID, th.Model))
		}
		return n, true
	}

	totalRescued, keepWatching := scanPass(false)
	c.recordOutcome(
		fmt.Sprintf("HOT_SWAP_OK (rescued=%d)", totalRescued),
		targetEmail,
		verifiedEmail,
		fmt.Sprintf("Đổi nóng trên RAM sang %s hoàn tất không chèn prompt (rescued=%d)", verifiedEmail, totalRescued),
	)
	if !keepWatching || c.cfg.HotSwapWatchWindow <= c.cfg.SettleDelay {
		return
	}

	deadline := now.Add(c.cfg.HotSwapWatchWindow)
	watchTicker := time.NewTicker(c.cfg.HotSwapWatchInterval)
	defer watchTicker.Stop()
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return
		case <-watchTicker.C:
			if time.Now().After(deadline) {
				return
			}
			n, cont := scanPass(true)
			if !cont {
				return
			}
			if n > 0 {
				totalRescued += n
				c.recordOutcome(
					fmt.Sprintf("HOT_SWAP_OK (rescued=%d)", totalRescued),
					targetEmail,
					verifiedEmail,
					fmt.Sprintf("Watchdog hậu kiểm tự cứu %d phiên lỗi trễ trên %s (tổng rescued=%d)", n, verifiedEmail, totalRescued),
				)
			}
		}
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
	c.hotSwapGen++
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
	c.appendEventLocked("RAM_VERIFIED", targetEmail, fmt.Sprintf("Đã xác thực %s đang chạy trên Language Server PID %d (port %d)", verifiedEmail, hub.PID, hub.EffectivePort()))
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

	baseURL := hub.BaseURL()
	rpcCtx, cancelRPC := context.WithTimeout(ctx, 5*time.Second)
	trajs, trajErr := idlegate.QueryCascadeTrajectoriesDetailedRPC(rpcCtx, baseURL, hub.CSRFToken)
	catalog, _ := idlegate.QueryModelCatalogRPC(rpcCtx, baseURL, hub.CSRFToken)
	cancelRPC()
	if trajErr != nil {
		trajs = map[string]idlegate.TrajectoryInfo{}
	}

	handled := make(map[string]bool, len(threads))
	resumedCount := 0
	skippedCount := 0
	var mainPaneThreadID string
	for _, th := range threads {
		handled[th.ThreadID] = true
		if !isResumableThreadReason(th.Reason) {
			continue
		}
		info, hasInfo := trajs[th.ThreadID]
		if hasInfo && idlegate.IsSubagentTrajectory(th.ThreadID, info) {
			continue
		}
		if th.IsMainPane && mainPaneThreadID == "" {
			mainPaneThreadID = th.ThreadID
		}
		if hasInfo && isGenuinelyRunningPostSwitch(th, info, now) {
			skippedCount++
			c.recordEvent("AUTO_RESUME_SKIPPED_ALREADY_RUNNING", targetEmail, fmt.Sprintf("Thread %s đang tự chạy trên LS mới (%s, step=%d) — giữ nguyên", th.ThreadID, info.Status, info.StepCount))
			continue
		}
		if strings.TrimSpace(th.ModelSlug) == "" {
			th.ModelSlug = idlegate.ExtractRecentTranscriptModelSlug(c.cfg.BrainDir, th.ThreadID)
		}
		th.Model = resolveThreadModelOnNewAccount(th, catalog)
		preSteps := th.PreStepCount
		if hasInfo && info.StepCount > preSteps {
			preSteps = info.StepCount
		}
		if err := resumeAndVerifyThreadWakeup(ctx, baseURL, hub.CSRFToken, th, preSteps, c.cfg.ResumePrompt, c.cfg.WakeupVerifyWindow, c.cfg.PollInterval); err != nil {
			c.recordEvent("AUTO_RESUME_FAILED", targetEmail, fmt.Sprintf("Thread %s lỗi gửi tiếp tục: %v", th.ThreadID, err))
			continue
		}
		resumedCount++
		c.recordEvent("AUTO_RESUME_SENT", targetEmail, fmt.Sprintf("Đã đánh thức & xác thực thread %s (model=%s)", th.ThreadID, th.Model))
	}

	// Scan recently active non-running root trajectories for post-switch error steps (e.g. "unknown model key ...: model not found"
	// triggered when Antigravity's native restart recovery resumes background tasks/crons with an old cohort model ID).
	rescuedCount := c.rescueRecentPostSwitchErrors(ctx, baseURL, hub.CSRFToken, targetEmail, trajs, catalog, handled, now)
	resumedCount += rescuedCount

	if len(threads) == 0 && rescuedCount == 0 {
		c.recordOutcome("NO_ACTIVE_THREADS", targetEmail, verifiedEmail, "Không có phiên cần đánh thức sau khi chuyển")
		return
	}

	// Re-assert UI focus on the primary viewed root conversation when multiple panes were resumed
	if mainPaneThreadID != "" && resumedCount > 1 {
		fCtx, cancelF := context.WithTimeout(ctx, 2*time.Second)
		_ = idlegate.SmartFocusConversationRPC(fCtx, baseURL, hub.CSRFToken, mainPaneThreadID)
		cancelF()
	}

	c.recordOutcome(
		fmt.Sprintf("DONE (resumed=%d, skipped_running=%d)", resumedCount, skippedCount),
		targetEmail,
		verifiedEmail,
		fmt.Sprintf("Hoàn tất hậu kiểm chuyển sang %s: resumed=%d, already_running=%d", verifiedEmail, resumedCount, skippedCount),
	)
}

func (c *ContinuityCoordinator) rescueRecentPostSwitchErrors(
	ctx context.Context,
	baseURL string,
	csrfToken string,
	targetEmail string,
	trajs map[string]idlegate.TrajectoryInfo,
	catalog idlegate.ModelCatalog,
	alreadyHandled map[string]bool,
	switchStartedAt time.Time,
) int {
	if len(trajs) == 0 {
		return 0
	}
	cutoff := switchStartedAt.Add(-15 * time.Minute)
	var ids []string
	for id, info := range trajs {
		if alreadyHandled[id] || idlegate.IsSubagentTrajectory(id, info) {
			continue
		}
		if idlegate.IsActiveRunningCascadeStatus(info.Status) {
			continue
		}
		if mod, ok := idlegate.ParseTrajectoryTimestamp(info.LastModifiedTime); ok && mod.Before(cutoff) {
			continue
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if len(ids) > 12 {
		ids = ids[:12]
	}

	rescued := 0
	newestViewID := ""
	var newestViewTime time.Time
	for _, id := range ids {
		if vt, ok := idlegate.ParseTrajectoryTimestamp(trajs[id].LastUserViewTime); ok {
			if newestViewID == "" || vt.After(newestViewTime) {
				newestViewID = id
				newestViewTime = vt
			}
		}
	}
	for _, id := range ids {
		info := trajs[id]
		dCtx, cancelD := context.WithTimeout(ctx, 2*time.Second)
		detail, err := idlegate.DetectRecentTrajectoryErrorDetailRPC(dCtx, baseURL, csrfToken, id, info.StepCount)
		cancelD()
		if err != nil || !detail.IsError {
			continue
		}
		if !detail.CreatedAt.IsZero() && detail.CreatedAt.Before(switchStartedAt.Add(-3*time.Second)) {
			continue
		}
		stepKey := fmt.Sprintf("%s:%d", id, detail.ErrorStepIndex)
		c.mu.RLock()
		_, alreadyRescued := c.rescuedSteps[stepKey]
		c.mu.RUnlock()
		if alreadyRescued {
			continue
		}

		slug := idlegate.ExtractRecentTranscriptModelSlug(c.cfg.BrainDir, id)
		th := ActiveThreadRecord{
			ThreadID:     id,
			IsMainPane:   newestViewID != "" && id == newestViewID,
			Model:        detail.FailedModel,
			ModelSlug:    slug,
			Reason:       detail.Reason,
			PreStepCount: info.StepCount,
			CapturedAt:   switchStartedAt,
		}
		if detail.Reason == "model_mismatch" && strings.TrimSpace(detail.FailedModel) != "" {
			// Only attribute model_mismatch to targetEmail if the 404 error did NOT occur BEFORE switchStartedAt!
			// Errors recorded in the [-3s, switchStartedAt) window happened on the PREVIOUS account right before the switch
			// and must NEVER poison the newly switched-to paid account (nor downgrade its model when the new catalog supports it).
			errOccurredOnNewAccount := detail.CreatedAt.IsZero() || !detail.CreatedAt.Before(switchStartedAt)
			newAccountSupportsFailedModel := len(catalog.SupportedModels) > 0 && catalog.SupportedModels[strings.TrimSpace(detail.FailedModel)]
			if errOccurredOnNewAccount {
				if c.cfg.OnModelIncompatible != nil {
					c.cfg.OnModelIncompatible(targetEmail, detail.FailedModel)
				}
				th.Model = idlegate.ResolveAlternateModelExcluding(detail.FailedModel, slug, catalog)
			} else if !newAccountSupportsFailedModel {
				th.Model = idlegate.ResolveAlternateModelExcluding(detail.FailedModel, slug, catalog)
			}
		}
		if strings.TrimSpace(th.Model) == "" {
			th.Model = resolveThreadModelOnNewAccount(th, catalog)
		}
		if err := resumeAndVerifyThreadWakeup(ctx, baseURL, csrfToken, th, th.PreStepCount, c.cfg.ResumePrompt, c.cfg.WakeupVerifyWindow, c.cfg.PollInterval); err != nil {
			c.recordEvent("AUTO_RESCUE_FAILED", targetEmail, fmt.Sprintf("Thread %s (%s) lỗi tự cứu: %v", id, detail.Reason, err))
			continue
		}
		c.mu.Lock()
		if c.rescuedSteps == nil {
			c.rescuedSteps = make(map[string]time.Time)
		}
		c.rescuedSteps[stepKey] = time.Now()
		c.mu.Unlock()
		rescued++
		c.recordEvent("AUTO_RESCUE_SENT", targetEmail, fmt.Sprintf("Đã tự động khôi phục thread %s (%s -> model=%s)", id, detail.Reason, th.Model))
	}
	return rescued
}

func resolveSnapshotModel(slug string, cat idlegate.ModelCatalog) string {
	s := strings.ToLower(strings.TrimSpace(slug))
	if s != "" && cat.SlugToModel[s] != "" {
		return cat.SlugToModel[s]
	}
	return cat.DefaultModel
}

func resolveThreadModelOnNewAccount(th ActiveThreadRecord, cat idlegate.ModelCatalog) string {
	if s := strings.ToLower(strings.TrimSpace(th.ModelSlug)); s != "" {
		if mapped := strings.TrimSpace(cat.SlugToModel[s]); mapped != "" {
			return mapped
		}
	}
	req := strings.TrimSpace(th.Model)
	if req != "" && (len(cat.SupportedModels) == 0 || cat.SupportedModels[req]) {
		return req
	}
	if act := strings.TrimSpace(cat.DefaultModel); act != "" {
		return act
	}
	return req
}

// isGenuinelyRunningPostSwitch distinguishes a real live execution on the restarted Language Server from a stale
// zombie "CASCADE_RUN_STATUS_RUNNING" left behind in SQLite when the previous Language Server was terminated mid-turn.
func isGenuinelyRunningPostSwitch(th ActiveThreadRecord, info idlegate.TrajectoryInfo, switchStartedAt time.Time) bool {
	if !idlegate.IsActiveRunningCascadeStatus(info.Status) {
		return false
	}
	if th.PreStepCount > 0 && info.StepCount > th.PreStepCount {
		return true
	}
	ref := switchStartedAt
	if !th.CapturedAt.IsZero() && th.CapturedAt.Before(ref) {
		ref = th.CapturedAt
	}
	if modTime, ok := idlegate.ParseTrajectoryTimestamp(info.LastModifiedTime); ok {
		return modTime.After(ref)
	}
	return false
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

func resumeAndVerifyThreadWakeup(
	ctx context.Context,
	baseURL string,
	csrfToken string,
	th ActiveThreadRecord,
	preSendSteps int,
	prompt string,
	verifyWindow time.Duration,
	pollInterval time.Duration,
) error {
	if pollInterval <= 0 {
		pollInterval = 250 * time.Millisecond
	}
	for attempt := 0; attempt < 2; attempt++ {
		sendTime := time.Now().UTC()
		callCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		if th.IsMainPane {
			_ = idlegate.SmartFocusConversationRPC(callCtx, baseURL, csrfToken, th.ThreadID)
		}
		_ = idlegate.LoadTrajectoryRPC(callCtx, baseURL, csrfToken, th.ThreadID)
		err := idlegate.SendUserCascadeMessageRPC(callCtx, baseURL, csrfToken, th.ThreadID, prompt, th.Model)
		cancel()
		if err != nil {
			if attempt == 0 {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(300 * time.Millisecond):
				}
				if preSendSteps > 0 && hasThreadAdvancedSinceSend(ctx, baseURL, csrfToken, th.ThreadID, preSendSteps, sendTime) {
					return nil
				}
				continue
			}
			return err
		}

		// Once SendUserCascadeMessage returns HTTP 200, language_server has already persisted/queued the prompt.
		// Never resend a duplicate continuation message merely because a >180k-step SQLite trajectory hydrates slowly.
		return nil
	}
	return nil
}

func hasThreadAdvancedSinceSend(
	ctx context.Context,
	baseURL string,
	csrfToken string,
	threadID string,
	preSendSteps int,
	sendTime time.Time,
) bool {
	pCtx, cancelP := context.WithTimeout(ctx, 1200*time.Millisecond)
	curTrajs, tErr := idlegate.QueryCascadeTrajectoriesDetailedRPC(pCtx, baseURL, csrfToken)
	cancelP()
	if tErr != nil {
		return false
	}
	cur, ok := curTrajs[threadID]
	if !ok {
		return true
	}
	if cur.StepCount > preSendSteps {
		return true
	}
	if mod, mOK := idlegate.ParseTrajectoryTimestamp(cur.LastModifiedTime); mOK && mod.After(sendTime) {
		return true
	}
	return false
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
