package vault_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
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

func TestHealthMonitor_SchedulesTransientRetryWhenAllAccountsHitNetworkError(t *testing.T) {
	storeDir := filepath.Join(t.TempDir(), "store_wakeup")
	ms := vault.NewMultiStore([]string{storeDir})
	if err := ms.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "wakeup@example.com",
		AccessToken:  "ya29.old",
		RefreshToken: "1//valid_rt",
		Expiry:       time.Now().Add(-5 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}

	attempt := 0
	mon := vault.NewHealthMonitor(ms, func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
		attempt++
		if attempt == 1 {
			return oauthflow.AuthorizedAccount{}, &oauthflow.TokenRefreshError{
				Revoked: false,
				Err:     errors.New("dial tcp: lookup oauth2.googleapis.com: no such host"),
			}
		}
		return oauthflow.AuthorizedAccount{
			Email:        "wakeup@example.com",
			AccessToken:  "ya29.recovered",
			RefreshToken: rt,
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(1 * time.Hour),
		}, nil
	})
	mon.SetTimings(5*time.Millisecond, []time.Duration{15 * time.Millisecond, 30 * time.Millisecond})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	go mon.Run(ctx, 10*time.Second)

	deadline := time.Now().Add(800 * time.Millisecond)
	for time.Now().Before(deadline) {
		snap := mon.Snapshot()
		if snap["wakeup@example.com"].Status == vault.HealthRefreshed {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected wake-up transient retry to recover wakeup@example.com cleanly before 10s interval; snapshot=%+v attempts=%d", mon.Snapshot(), attempt)
}

func TestHealthMonitor_CheckAllPreservesOffStatusAndStoreSyncsOffAcrossMirrors(t *testing.T) {
	tmp := t.TempDir()
	storeA := filepath.Join(tmp, "store_a")
	storeB := filepath.Join(tmp, "store_b")

	// Seed storeB with an older SavedAt ("on") but a slightly later Expiry (+55m)
	onlyB := vault.NewMultiStore([]string{storeB})
	if err := onlyB.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "disabled@example.com",
		AccessToken:  "ya29.old_b",
		RefreshToken: "1//rt_disabled",
		Expiry:       time.Now().Add(55 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(15 * time.Millisecond)

	// Seed storeA with an expired token (+0m) and turn it OFF ONLY in storeA first
	onlyA := vault.NewMultiStore([]string{storeA})
	if err := onlyA.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "disabled@example.com",
		AccessToken:  "ya29.expired_a",
		RefreshToken: "1//rt_disabled",
		Expiry:       time.Now().Add(-2 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	if err := onlyA.SetAccountStatus("disabled@example.com", "off"); err != nil {
		t.Fatal(err)
	}

	ms := vault.NewMultiStore([]string{storeA, storeB})
	// 1. Newer SavedAt ("off" in storeA) MUST win over older SavedAt ("on" in storeB) despite storeB's later Expiry!
	credBeforeSync, err := ms.GetAccountCredential("disabled@example.com")
	if err != nil || credBeforeSync.Status != "off" {
		t.Fatalf("expected newer SavedAt status=off to win over older storeB on-record, got %+v err=%v", credBeforeSync, err)
	}

	// 2. SyncExistingAccountsAcrossStores MUST propagate newer status=off into storeB!
	_, _ = ms.SyncExistingAccountsAcrossStores()
	credInB, err := onlyB.GetAccountCredential("disabled@example.com")
	if err != nil || credInB.Status != "off" {
		t.Fatalf("expected SyncExistingAccountsAcrossStores to propagate status=off to storeB, got %+v err=%v", credInB, err)
	}

	// 3. HealthMonitor.CheckAll refreshing an expired token MUST NOT flip status="off" back to "on"!
	mon := vault.NewHealthMonitor(ms, func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
		return oauthflow.AuthorizedAccount{
			Email:        "disabled@example.com",
			AccessToken:  "ya29.refreshed_still_off",
			RefreshToken: rt,
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
		}, nil
	})
	_ = mon.CheckAll(context.Background(), true)

	credAfterCheckAll, err := ms.GetAccountCredential("disabled@example.com")
	if err != nil || credAfterCheckAll.Status != "off" {
		t.Fatalf("expected status=off to survive HealthMonitor.CheckAll token refresh, got %+v err=%v", credAfterCheckAll, err)
	}

	mon.Remove("disabled@example.com")
	if _, exists := mon.Snapshot()["disabled@example.com"]; exists {
		t.Fatal("expected HealthMonitor.Remove to purge deleted account from Snapshot")
	}
}

func TestHealthMonitor_CheckAllPreservesConcurrentOutcomes_AndDetectsWrappedInvalidGrant(t *testing.T) {
	tmp := t.TempDir()
	ms := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"revoked.plain@example.com", "concurrent@example.com", "removed.midflight@example.com"} {
		if err := ms.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29.exp",
			RefreshToken: "rt-" + em,
			Expiry:       time.Now().Add(-time.Minute),
			Tier:         "PRO",
		}); err != nil {
			t.Fatal(err)
		}
	}

	var mon *vault.HealthMonitor
	var hookOnce sync.Once
	mon = vault.NewHealthMonitor(ms, func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
		hookOnce.Do(func() {
			// Simulate concurrent account deletion + concurrent quota-check revocation while CheckAll is mid-flight
			_, _ = ms.DeleteAccountEverywhere("removed.midflight@example.com")
			mon.Remove("removed.midflight@example.com")
			mon.RecordOutcome("concurrent@example.com", time.Now(), false, errors.New("HTTP 401 unauthorized invalid_grant"))
		})
		if rt == "rt-revoked.plain@example.com" {
			return oauthflow.AuthorizedAccount{}, errors.New("oauth2: token refresh failed: invalid_grant")
		}
		return oauthflow.AuthorizedAccount{
			AccessToken:  "ya29.fresh",
			RefreshToken: rt,
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
		}, nil
	})

	snap := mon.CheckAll(context.Background(), false)
	if snap["revoked.plain@example.com"].Status != vault.HealthRevoked {
		t.Fatalf("expected plain invalid_grant error in CheckAll to mark HealthRevoked, got %+v", snap["revoked.plain@example.com"])
	}
	if _, exists := mon.Snapshot()["removed.midflight@example.com"]; exists {
		t.Fatalf("expected account deleted & removed mid-CheckAll NOT to be resurrected in Snapshot, got %+v", mon.Snapshot()["removed.midflight@example.com"])
	}
}

func TestHealthMonitor_CheckAll_ParallelWorkerPoolAcceleratesMultiAccountAudit(t *testing.T) {
	tmp := t.TempDir()
	ms := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	const totalAccounts = 24
	for i := 0; i < totalAccounts; i++ {
		em := fmt.Sprintf("acc%02d@example.com", i)
		st := "on"
		if i%5 == 0 {
			st = "off"
		}
		if err := ms.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29.old",
			RefreshToken: "rt-" + em,
			Expiry:       time.Now().Add(-5 * time.Minute),
			Tier:         "PRO",
			Status:       st,
		}); err != nil {
			t.Fatal(err)
		}
	}

	mon := vault.NewHealthMonitor(ms, func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
		select {
		case <-ctx.Done():
			return oauthflow.AuthorizedAccount{}, ctx.Err()
		case <-time.After(75 * time.Millisecond):
		}
		if rt == "rt-acc03@example.com" {
			return oauthflow.AuthorizedAccount{}, errors.New("invalid_grant")
		}
		return oauthflow.AuthorizedAccount{
			AccessToken:  "ya29.parallel_fresh",
			RefreshToken: rt,
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
		}, nil
	})

	started := time.Now()
	snap := mon.CheckAll(context.Background(), true)
	elapsed := time.Since(started)
	// Sequential 24 * 75ms = 1800ms+; 12-worker pool finishes 2 waves in ~160ms-350ms!
	if elapsed >= 650*time.Millisecond {
		t.Fatalf("expected parallel 12-worker HealthMonitor.CheckAll across %d accounts to finish in <650ms, took %v", totalAccounts, elapsed)
	}
	if len(snap) != totalAccounts {
		t.Fatalf("expected %d health states, got %d", totalAccounts, len(snap))
	}
	if snap["acc03@example.com"].Status != vault.HealthRevoked {
		t.Fatalf("expected acc03 marked HealthRevoked, got %+v", snap["acc03@example.com"])
	}
	if snap["acc00@example.com"].Status != vault.HealthRefreshed {
		t.Fatalf("expected acc00 marked HealthRefreshed, got %+v", snap["acc00@example.com"])
	}
	disabledCred, err := ms.GetAccountCredential("acc00@example.com")
	if err != nil || disabledCred.Status != "off" {
		t.Fatalf("expected disabled account status=off preserved under parallel CheckAll, got %+v err=%v", disabledCred, err)
	}
}

