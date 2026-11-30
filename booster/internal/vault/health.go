package vault

import (
	"context"
	"errors"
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

	now := time.Now()
	nextStates := make(map[string]TokenHealth, len(creds))

	h.mu.RLock()
	prevStates := make(map[string]TokenHealth, len(h.states))
	for k, v := range h.states {
		prevStates[k] = v
	}
	h.mu.RUnlock()

	for _, c := range creds {
		prev := prevStates[c.Email]
		needsRefresh := force ||
			c.AccessToken == "" ||
			c.Expiry.IsZero() ||
			now.Add(h.refreshMargin).After(c.Expiry) ||
			prev.Status == HealthRevoked ||
			prev.Status == HealthNetworkError

		if !needsRefresh || h.refreshFn == nil {
			status := HealthHealthy
			if h.refreshFn == nil && (c.AccessToken == "" || c.Expiry.IsZero()) {
				status = HealthUnchecked
			}
			nextStates[c.Email] = TokenHealth{
				Email:     c.Email,
				Status:    status,
				ExpiresAt: c.Expiry,
				CheckedAt: now,
			}
			continue
		}

		refreshed, refErr := h.refreshFn(ctx, c.RefreshToken)
		if refErr == nil {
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
			})
			nextStates[c.Email] = TokenHealth{
				Email:     c.Email,
				Status:    HealthRefreshed,
				Message:   "Đã kiểm tra & làm mới token thành công",
				ExpiresAt: refreshed.Expiry,
				CheckedAt: now,
			}
			continue
		}

		var tokErr *oauthflow.TokenRefreshError
		if errors.As(refErr, &tokErr) && tokErr.Revoked {
			nextStates[c.Email] = TokenHealth{
				Email:     c.Email,
				Status:    HealthRevoked,
				Message:   refErr.Error(),
				ExpiresAt: c.Expiry,
				CheckedAt: now,
			}
		} else {
			nextStates[c.Email] = TokenHealth{
				Email:     c.Email,
				Status:    HealthNetworkError,
				Message:   refErr.Error(),
				ExpiresAt: c.Expiry,
				CheckedAt: now,
			}
		}
	}

	h.mu.Lock()
	h.states = nextStates
	h.mu.Unlock()
	return nextStates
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
