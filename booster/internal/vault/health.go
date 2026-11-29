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
	store         *MultiStore
	refreshFn     TokenRefreshFn
	refreshMargin time.Duration

	mu     sync.RWMutex
	states map[string]TokenHealth
}

// NewHealthMonitor constructs a TokenHealthMonitor wired to store and refreshFn.
func NewHealthMonitor(store *MultiStore, refreshFn TokenRefreshFn) *HealthMonitor {
	return &HealthMonitor{
		store:         store,
		refreshFn:     refreshFn,
		refreshMargin: 10 * time.Minute,
		states:        map[string]TokenHealth{},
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

// Run performs an initial check shortly after startup and repeats on interval until ctx is cancelled.
func (h *HealthMonitor) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 15 * time.Minute
	}
	initTimer := time.NewTimer(4 * time.Second)
	select {
	case <-ctx.Done():
		initTimer.Stop()
		return
	case <-initTimer.C:
		h.CheckAll(ctx, false)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			h.CheckAll(ctx, false)
		}
	}
}
