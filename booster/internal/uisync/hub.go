package uisync

import (
	"context"
	"strings"
	"sync"
	"time"
)

// AccountProfile caches resolved Google UserInfo display metadata for an account email.
type AccountProfile struct {
	DisplayName string
	AvatarURL   string
}

// SyncEvent represents the latest account switch notification sequence for live UI refresh.
type SyncEvent struct {
	Seq             uint64    `json:"seq"`
	Email           string    `json:"email"`
	DisplayName     string    `json:"display_name,omitempty"`
	AvatarURL       string    `json:"avatar_url,omitempty"`
	ProxyOverride   bool      `json:"proxy_override,omitempty"`
	ObserverVersion int       `json:"observer_ver,omitempty"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Hub coordinates zero-CPU long-poll wakeups whenever the active IDE account changes.
type Hub struct {
	mu            sync.Mutex
	seq           uint64
	lastEmail     string
	proxyOverride bool
	profiles      map[string]AccountProfile
	updatedAt     time.Time
	notifyCh      chan struct{}
	activeWaiters int
	lastSeenAt    time.Time
}

// NewHub constructs a ready-to-use UI synchronization Hub seeded with a monotonic UnixMilli sequence
// so daemon restarts never reset seq below a long-running Antigravity renderer's cached seq.
func NewHub() *Hub {
	now := time.Now().UTC()
	nowMs := uint64(now.UnixMilli())
	if nowMs == 0 {
		nowMs = 1
	}
	return &Hub{
		seq:       nowMs,
		profiles:  make(map[string]AccountProfile),
		updatedAt: now,
		notifyCh:  make(chan struct{}),
	}
}

func (h *Hub) advanceSeqLocked(now time.Time) {
	nowMs := uint64(now.UnixMilli())
	if nowMs > h.seq {
		h.seq = nowMs
	} else {
		h.seq++
	}
	h.updatedAt = now
}

func (h *Hub) currentEventLocked() SyncEvent {
	var prof AccountProfile
	if h.profiles != nil && h.lastEmail != "" {
		prof = h.profiles[h.lastEmail]
	}
	return SyncEvent{
		Seq:             h.seq,
		Email:           h.lastEmail,
		DisplayName:     prof.DisplayName,
		AvatarURL:       prof.AvatarURL,
		ProxyOverride:   h.proxyOverride,
		ObserverVersion: ObserverVersion,
		UpdatedAt:       h.updatedAt,
	}
}

// SeedEmail populates the initial active/pinned email on daemon boot and wakes any already-parked
// UI listeners if lastEmail changed after they connected.
func (h *Hub) SeedEmail(email string) {
	h.SeedEmailWithOverride(email, false)
}

// SeedEmailWithOverride populates the initial active/pinned email together with any restored deferred proxy
// override flag on daemon boot so reconnecting IDE observers immediately apply proxy label override at boot.
func (h *Hub) SeedEmailWithOverride(email string, proxyOverride bool) {
	if h == nil {
		return
	}
	norm := strings.ToLower(strings.TrimSpace(email))
	if norm == "" {
		return
	}
	now := time.Now().UTC()
	h.mu.Lock()
	if h.lastEmail == norm && h.proxyOverride == proxyOverride {
		h.mu.Unlock()
		return
	}
	wasEmpty := h.lastEmail == ""
	waiters := h.activeWaiters
	h.lastEmail = norm
	h.proxyOverride = proxyOverride
	h.updatedAt = now
	if !wasEmpty || waiters > 0 {
		h.advanceSeqLocked(now)
		oldCh := h.notifyCh
		h.notifyCh = make(chan struct{})
		h.mu.Unlock()
		close(oldCh)
		return
	}
	h.mu.Unlock()
}

// SetProfile caches the resolved display name and avatar URL for email, waking connected UI observers
// immediately when the profile of the currently active email changes.
func (h *Hub) SetProfile(email, displayName, avatarURL string) {
	if h == nil {
		return
	}
	norm := strings.ToLower(strings.TrimSpace(email))
	if norm == "" {
		return
	}
	name := strings.TrimSpace(displayName)
	avatar := strings.TrimSpace(avatarURL)
	now := time.Now().UTC()

	h.mu.Lock()
	if h.profiles == nil {
		h.profiles = make(map[string]AccountProfile)
	}
	prev := h.profiles[norm]
	if prev.DisplayName == name && prev.AvatarURL == avatar {
		h.mu.Unlock()
		return
	}
	h.profiles[norm] = AccountProfile{DisplayName: name, AvatarURL: avatar}
	if h.lastEmail == norm {
		h.advanceSeqLocked(now)
		oldCh := h.notifyCh
		h.notifyCh = make(chan struct{})
		h.mu.Unlock()
		close(oldCh)
		return
	}
	h.mu.Unlock()
}

// Profile returns any cached display name and avatar URL for email.
func (h *Hub) Profile(email string) (displayName, avatarURL string) {
	if h == nil {
		return "", ""
	}
	norm := strings.ToLower(strings.TrimSpace(email))
	if norm == "" {
		return "", ""
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.profiles == nil {
		return "", ""
	}
	p := h.profiles[norm]
	return p.DisplayName, p.AvatarURL
}

// Notify advances the monotonic sequence counter and immediately wakes all waiting UI listeners.
func (h *Hub) Notify(email string) {
	h.NotifyWithOverride(email, false)
}

// NotifyWithOverride wakes all waiting UI listeners and communicates whether email is currently active via
// per-step CloudCode proxy override (before deferred WinCred commit completes).
func (h *Hub) NotifyWithOverride(email string, proxyOverride bool) {
	if h == nil {
		return
	}
	now := time.Now().UTC()
	norm := strings.ToLower(strings.TrimSpace(email))
	h.mu.Lock()
	h.advanceSeqLocked(now)
	if norm != "" || h.lastEmail == "" {
		h.lastEmail = norm
	}
	h.proxyOverride = proxyOverride
	oldCh := h.notifyCh
	h.notifyCh = make(chan struct{})
	h.mu.Unlock()
	close(oldCh)
}

// Current returns the current SyncEvent without blocking.
func (h *Hub) Current() SyncEvent {
	if h == nil {
		return SyncEvent{}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.currentEventLocked()
}

// ConnectedClients returns the count of currently parked long-poll requests.
func (h *Hub) ConnectedClients() int {
	if h == nil {
		return 0
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.activeWaiters
}

// IsClientConnected reports whether an Antigravity UI listener is currently connected or polled recently.
func (h *Hub) IsClientConnected() bool {
	if h == nil {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.activeWaiters > 0 {
		return true
	}
	return !h.lastSeenAt.IsZero() && time.Since(h.lastSeenAt) < 35*time.Second
}

// Wait blocks until Seq changes from sinceSeq, timeout elapses, or ctx is canceled.
// Returns immediately whenever h.seq > 0 && h.seq != sinceSeq so out-of-sync clients
// resynchronize to h.seq in one poll and park cleanly on the subsequent poll.
func (h *Hub) Wait(ctx context.Context, sinceSeq uint64, timeout time.Duration) SyncEvent {
	if h == nil {
		return SyncEvent{}
	}
	if timeout <= 0 || timeout > 30*time.Second {
		timeout = 25 * time.Second
	}

	h.mu.Lock()
	h.lastSeenAt = time.Now().UTC()
	if h.seq > 0 && h.seq != sinceSeq && (sinceSeq > 0 || h.lastEmail != "") {
		ev := h.currentEventLocked()
		h.mu.Unlock()
		return ev
	}
	ch := h.notifyCh
	h.activeWaiters++
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		h.activeWaiters--
		h.lastSeenAt = time.Now().UTC()
		h.mu.Unlock()
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case <-ch:
	case <-timer.C:
	case <-ctx.Done():
	}
	return h.Current()
}
