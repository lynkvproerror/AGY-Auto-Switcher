package vault_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/vault"
)

func TestHealthMonitor_RefreshesExpiringClassifiesRevokedAndPreservesOnNetworkError(t *testing.T) {
	dirA := filepath.Join(t.TempDir(), "store_a")
	dirB := filepath.Join(t.TempDir(), "store_b")
	ms := vault.NewMultiStore([]string{dirA, dirB})

	// 1. Fresh account (not expiring soon)
	if err := ms.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "fresh@example.com",
		AccessToken:  "ya29.fresh",
		RefreshToken: "1//valid_fresh",
		Expiry:       time.Now().Add(45 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	// 2. Expiring account (must refresh and sync updated access_token to all stores)
	if err := ms.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "expiring@example.com",
		AccessToken:  "ya29.old_exp",
		RefreshToken: "1//valid_expiring",
		Expiry:       time.Now().Add(2 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	// 3. Revoked account (must be classified "revoked")
	if err := ms.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "revoked@example.com",
		AccessToken:  "ya29.old_rev",
		RefreshToken: "1//revoked_rt",
		Expiry:       time.Now().Add(-10 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	// 4. Network error account (must become "network_error", NOT "revoked")
	if err := ms.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "offline@example.com",
		AccessToken:  "ya29.old_net",
		RefreshToken: "1//offline_rt",
		Expiry:       time.Now().Add(-5 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}

	refreshCalls := 0
	mon := vault.NewHealthMonitor(ms, func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
		refreshCalls++
		switch rt {
		case "1//valid_expiring":
			return oauthflow.AuthorizedAccount{
				Email:        "expiring@example.com",
				AccessToken:  "ya29.new_exp_refreshed",
				RefreshToken: "1//rotated_expiring",
				ExpiresIn:    3600,
				Expiry:       time.Now().Add(1 * time.Hour),
			}, nil
		case "1//revoked_rt":
			return oauthflow.AuthorizedAccount{}, &oauthflow.TokenRefreshError{
				StatusCode: 400,
				Revoked:    true,
				Err:        errors.New("invalid_grant"),
			}
		case "1//offline_rt":
			return oauthflow.AuthorizedAccount{}, &oauthflow.TokenRefreshError{
				Revoked: false,
				Err:     errors.New("dial tcp: i/o timeout"),
			}
		default:
			return oauthflow.AuthorizedAccount{
				AccessToken:  "ya29.fresh_checked",
				RefreshToken: rt,
				ExpiresIn:    3600,
				Expiry:       time.Now().Add(1 * time.Hour),
			}, nil
		}
	})

	snap := mon.CheckAll(context.Background(), false)
	if refreshCalls != 3 {
		t.Fatalf("expected 3 refresh calls (skipping non-expiring fresh@ when force=false), got %d", refreshCalls)
	}
	if snap["fresh@example.com"].Status != vault.HealthHealthy {
		t.Fatalf("expected fresh@ healthy, got %+v", snap["fresh@example.com"])
	}
	if snap["expiring@example.com"].Status != vault.HealthRefreshed {
		t.Fatalf("expected expiring@ refreshed, got %+v", snap["expiring@example.com"])
	}
	if snap["revoked@example.com"].Status != vault.HealthRevoked {
		t.Fatalf("expected revoked@ revoked, got %+v", snap["revoked@example.com"])
	}
	if snap["offline@example.com"].Status != vault.HealthNetworkError {
		t.Fatalf("expected offline@ network_error, got %+v", snap["offline@example.com"])
	}

	// Verify refreshed credentials persisted to MultiStore
	creds, err := ms.ListAccountCredentials()
	if err != nil {
		t.Fatalf("ListAccountCredentials: %v", err)
	}
	var foundRefreshed bool
	for _, c := range creds {
		if c.Email == "expiring@example.com" {
			foundRefreshed = (c.AccessToken == "ya29.new_exp_refreshed" && c.RefreshToken == "1//rotated_expiring")
		}
	}
	if !foundRefreshed {
		t.Fatalf("expected updated expiring@example.com access/refresh tokens persisted, got %+v", creds)
	}
}
