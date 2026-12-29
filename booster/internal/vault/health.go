package vault

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"as-oauth-booster/internal/oauthflow"
)

const (
	HealthHealthy      = "healthy"
	HealthRefreshed    = "refreshed"
	HealthRevoked      = "revoked"
	HealthNetworkError = "network_error"
	HealthUnchecked    = "unchecked"
)

// TokenHealth describes the latest preflight OAuth status of an account in MultiStore.
type TokenHealth struct {
	Email     string    `json:"email"`
	Status    string    `json:"status"`
	Message   string    `json:"message,omitempty"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
	CheckedAt time.Time `json:"checked_at,omitempty"`
}

// TokenRefreshFn exchanges a refresh_token for an updated access_token.
type TokenRefreshFn func(ctx context.Context, refreshToken string) (oauthflow.AuthorizedAccount, error)

// HealthMonitor periodically verifies and proactively refreshes expiring OAuth tokens across stores.
type HealthMonitor struct {
	store             *MultiStore
	refreshFn         TokenRefreshFn
	refreshMargin     time.Duration
	startupDelay      time.Duration
	transientBackoffs []time.Duration

	mu     sync.RWMutex
	states map[string]TokenHealth
}

// NewHealthMonitor constructs a TokenHealthMonitor wired to store and refreshFn.
func NewHealthMonitor(store *MultiStore, refreshFn TokenRefreshFn) *HealthMonitor {
	return &HealthMonitor{
		store:             store,
		refreshFn:         refreshFn,
		refreshMargin:     10 * time.Minute,
		startupDelay:      4 * time.Second,
		transientBackoffs: []time.Duration{10 * time.Second, 30 * time.Second, 60 * time.Second},
		states:            map[string]TokenHealth{},
	}
}

// SetTimings overrides startup delay and transient network backoff schedule (used by unit tests).
func (h *HealthMonitor) SetTimings(startup time.Duration, backoffs []time.Duration) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if startup > 0 {
		h.startupDelay = startup
	}
	if len(backoffs) > 0 {
		h.transientBackoffs = append([]time.Duration(nil), backoffs...)
	}
}

// Snapshot returns a thread-safe copy of the latest per-email token health status map.
func (h *HealthMonitor) Snapshot() map[string]TokenHealth {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make(map[string]TokenHealth, len(h.states))
	for k, v := range h.states {
		out[k] = v
	}
	return out
}

// Remove deletes an account's cached TokenHealth entry when the account is removed from the store.
func (h *HealthMonitor) Remove(email string) {
	if h == nil {
		return
	}
	key := strings.ToLower(strings.TrimSpace(email))
	if key == "" {
		return
	}
	h.mu.Lock()
	delete(h.states, key)
	h.mu.Unlock()
}

// PruneCredentials removes any orphaned TokenHealth entries whose email is no longer present in creds.
func (h *HealthMonitor) PruneCredentials(creds []StoredCredential) int {
	if h == nil {
		return 0
	}
	valid := make(map[string]bool, len(creds))
	for _, c := range creds {
		if key := strings.ToLower(strings.TrimSpace(c.Email)); key != "" {
			valid[key] = true
		}
	}
	removed := 0
	h.mu.Lock()
	for k := range h.states {
		if !valid[k] {
			delete(h.states, k)
			removed++
		}
	}
	h.mu.Unlock()
	return removed
}

func isRevokedTokenError(err error) bool {
	if err == nil {
		return false
	}
	var tokErr *oauthflow.TokenRefreshError
	if errors.As(err, &tokErr) && tokErr.Revoked {
		return true
	}
	low := strings.ToLower(err.Error())
	return strings.Contains(low, "invalid_grant") || strings.Contains(low, "http 401")
}

// RecordOutcome updates the live TokenHealth state for a single account after a refresh or quota check.
func (h *HealthMonitor) RecordOutcome(email string, expiry time.Time, refreshed bool, err error) {
	if h == nil {
		return
	}
	key := strings.ToLower(strings.TrimSpace(email))
	if key == "" {
		return
	}
	now := time.Now()
	var next TokenHealth
	if err == nil {
		status := HealthHealthy
		msg := ""
		if refreshed {
			status = HealthRefreshed
			msg = "Đã kiểm tra & làm mới token thành công"
		}
		next = TokenHealth{
			Email:     key,
			Status:    status,
			Message:   msg,
			ExpiresAt: expiry,
			CheckedAt: now,
		}
	} else {
		status := HealthNetworkError
		if isRevokedTokenError(err) {
			status = HealthRevoked
		}
		next = TokenHealth{
			Email:     key,
			Status:    status,
			Message:   err.Error(),
			ExpiresAt: expiry,
			CheckedAt: now,
		}
	}
	h.mu.Lock()
	h.states[key] = next
	h.mu.Unlock()
}

// CheckAccount validates or refreshes a single credential (e.g. a disabled account skipped by quota polling) and records its TokenHealth.
func (h *HealthMonitor) CheckAccount(ctx context.Context, c StoredCredential, force bool) TokenHealth {
	if h == nil {
		return TokenHealth{}
	}
	key := strings.ToLower(strings.TrimSpace(c.Email))
	now := time.Now()
	h.mu.RLock()
	prev := h.states[key]
	h.mu.RUnlock()

	needsRefresh := force ||
		c.AccessToken == "" ||
		c.Expiry.IsZero() ||
		now.Add(h.refreshMargin).After(c.Expiry) ||
		prev.Status == HealthRevoked ||
		prev.Status == HealthNetworkError

	if !needsRefresh || h.refreshFn == nil {
		st := HealthHealthy
		if h.refreshFn == nil && (c.AccessToken == "" || c.Expiry.IsZero()) {
			st = HealthUnchecked
		}
		res := TokenHealth{
			Email:     key,
			Status:    st,
			ExpiresAt: c.Expiry,
			CheckedAt: now,
		}
		h.mu.Lock()
		h.states[key] = res
		h.mu.Unlock()
		return res
	}

	refreshed, refErr := h.refreshFn(ctx, c.RefreshToken)
	if refErr == nil && h.store != nil {
		finalRT := refreshed.RefreshToken
		if finalRT == "" {
			finalRT = c.RefreshToken
		}
		wasOff := strings.EqualFold(c.Status, "off")
		_ = h.store.SaveAuthenticatedAccount(AccountInput{
			Email:        c.Email,
			AccessToken:  refreshed.AccessToken,
			RefreshToken: finalRT,
			IDToken:      refreshed.IDToken,
			ExpiresIn:    refreshed.ExpiresIn,
			Expiry:       refreshed.Expiry,
			Tier:         c.Tier,
			ProjectID:    c.ProjectID,
		})
		if wasOff {
			_ = h.store.SetAccountStatus(c.Email, "off")
		}
		h.RecordOutcome(key, refreshed.Expiry, true, nil)
	} else {
		h.RecordOutcome(key, c.Expiry, false, refErr)
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.states[key]
}

// CheckAll inspects all authenticated store accounts. When force is false, accounts whose access_token
// remains valid well beyond refreshMargin (unless previously flagged) are marked healthy without extra traffic.
func (h *HealthMonitor) CheckAll(ctx context.Context, force bool) map[string]TokenHealth {
	if h == nil || h.store == nil {
		return nil
	}
	creds, err := h.store.ListAccountCredentials()
	if err != nil {
		return h.Snapshot()
	}

	startedAt := time.Now()
	nextStates := make(map[string]TokenHealth, len(creds))

	h.mu.RLock()
	prevStates := make(map[string]TokenHealth, len(h.states))
	for k, v := range h.states {
		prevStates[k] = v
	}
	h.mu.RUnlock()

	const (
		maxHealthCheckWorkers    = 12
		perAccountRefreshTimeout = 10 * time.Second
	)

	type refreshJob struct {
		key  string
		cred StoredCredential
	}
	var pending []refreshJob

	for _, c := range creds {
		key := strings.ToLower(strings.TrimSpace(c.Email))
		if key == "" {
			continue
		}
		prev := prevStates[key]
		needsRefresh := force ||
			c.AccessToken == "" ||
			c.Expiry.IsZero() ||
			startedAt.Add(h.refreshMargin).After(c.Expiry) ||
			prev.Status == HealthRevoked ||
			prev.Status == HealthNetworkError

		if !needsRefresh || h.refreshFn == nil {
			if h.refreshFn == nil && prev.Status == HealthRevoked {
				nextStates[key] = prev
				continue
			}
			status := HealthHealthy
			if h.refreshFn == nil && (c.AccessToken == "" || c.Expiry.IsZero()) {
				status = HealthUnchecked
			}
			nextStates[key] = TokenHealth{
				Email:     key,
				Status:    status,
				ExpiresAt: c.Expiry,
				CheckedAt: time.Now(),
			}
			continue
		}
		pending = append(pending, refreshJob{key: key, cred: c})
	}

	if len(pending) > 0 {
		workers := maxHealthCheckWorkers
		if len(pending) < workers {
			workers = len(pending)
		}
		jobs := make(chan refreshJob, len(pending))
		for _, j := range pending {
			jobs <- j
		}
		close(jobs)

		var (
			wg     sync.WaitGroup
			nextMu sync.Mutex
		)
		wg.Add(workers)
		for w := 0; w < workers; w++ {
			go func() {
				defer wg.Done()
				for job := range jobs {
					if ctx.Err() != nil {
						return
					}
					c := job.cred
					key := job.key
					accCtx, cancelAcc := context.WithTimeout(ctx, perAccountRefreshTimeout)
					refreshed, refErr := h.refreshFn(accCtx, c.RefreshToken)
					cancelAcc()
					if refErr == nil {
						if !h.store.HasAuthenticatedAccount(key) {
							continue
						}
						finalRT := refreshed.RefreshToken
						if finalRT == "" {
							finalRT = c.RefreshToken
						}
						_ = h.store.SaveAuthenticatedAccount(AccountInput{
							Email:        c.Email,
							AccessToken:  refreshed.AccessToken,
							RefreshToken: finalRT,
							IDToken:      refreshed.IDToken,
							ExpiresIn:    refreshed.ExpiresIn,
							Expiry:       refreshed.Expiry,
							Tier:         c.Tier,
							ProjectID:    c.ProjectID,
							Status:       c.Status,
						})
						th := TokenHealth{
							Email:     key,
							Status:    HealthRefreshed,
							Message:   "Đã kiểm tra & làm mới token thành công",
							ExpiresAt: refreshed.Expiry,
							CheckedAt: time.Now(),
						}
						nextMu.Lock()
						nextStates[key] = th
						nextMu.Unlock()
						continue
					}

					status := HealthNetworkError
					if isRevokedTokenError(refErr) {
						status = HealthRevoked
					}
					th := TokenHealth{
						Email:     key,
						Status:    status,
						Message:   refErr.Error(),
						ExpiresAt: c.Expiry,
						CheckedAt: time.Now(),
					}
					nextMu.Lock()
					nextStates[key] = th
					nextMu.Unlock()
				}
			}()
		}
		wg.Wait()
	}

	validNow := make(map[string]bool, len(creds))
	if liveCreds, liveErr := h.store.ListAccountCredentials(); liveErr == nil {
		for _, c := range liveCreds {
			if key := strings.ToLower(strings.TrimSpace(c.Email)); key != "" {
				validNow[key] = true
			}
		}
	} else {
		for k := range nextStates {
			validNow[k] = true
		}
	}

	h.mu.Lock()
	for k := range h.states {
		if !validNow[k] {
			delete(h.states, k)
		}
	}
	for k, v := range nextStates {
		if !validNow[k] {
			continue
		}
		if cur, ok := h.states[k]; ok && cur.CheckedAt.After(startedAt) {
			continue
		}
		h.states[k] = v
	}
	out := make(map[string]TokenHealth, len(h.states))
	for k, v := range h.states {
		out[k] = v
	}
	h.mu.Unlock()
	return out
}

func shouldRetryTransientBatch(snap map[string]TokenHealth) bool {
	if len(snap) == 0 {
		return false
	}
	netCount := 0
	for _, st := range snap {
		switch st.Status {
		case HealthHealthy, HealthRefreshed, HealthRevoked:
			return false
		case HealthNetworkError:
			netCount++
		}
	}
	return netCount == len(snap)
}

// Run performs an initial check shortly after startup and repeats on interval until ctx is cancelled.
// When all accounts hit transient network errors (e.g. OS wake-up DNS outage), bounded quick retries run automatically.
func (h *HealthMonitor) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 15 * time.Minute
	}
	h.mu.RLock()
	startup := h.startupDelay
	backoffs := append([]time.Duration(nil), h.transientBackoffs...)
	h.mu.RUnlock()
	if startup <= 0 {
		startup = 4 * time.Second
	}

	nextWait := startup
	retryIdx := 0
	for {
		timer := time.NewTimer(nextWait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		snap := h.CheckAll(ctx, false)
		if shouldRetryTransientBatch(snap) && retryIdx < len(backoffs) {
			nextWait = backoffs[retryIdx]
			retryIdx++
		} else {
			retryIdx = 0
			nextWait = interval
		}
	}
}
