package vault_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"as-oauth-booster/internal/vault"
)

func TestMultiStore_DeleteAccountEverywhere_RemovesMainAndDiscoveredAcrossAllStores(t *testing.T) {
	dirA := filepath.Join(t.TempDir(), "store_a")
	dirB := filepath.Join(t.TempDir(), "store_b")
	ms := vault.NewMultiStore([]string{dirA, dirB})

	if err := ms.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "Alice.Delete@gmail.com",
		AccessToken:  "ya29.test_access",
		RefreshToken: "1//test_refresh_alice",
		Expiry:       time.Now().Add(time.Hour),
	}); err != nil {
		t.Fatalf("SaveAuthenticatedAccount failed: %v", err)
	}

	// Create standalone [Cần OAuth] draft only in discovered_accounts of dirB
	discB := filepath.Join(dirB, "discovered_accounts", "draft.only@gmail.com.json")
	_ = os.MkdirAll(filepath.Dir(discB), 0o700)
	_ = os.WriteFile(discB, []byte(`{"email":"draft.only@gmail.com","scanned_at":1}`), 0o600)

	if _, err := ms.DeleteAccountEverywhere("invalid-no-at"); err == nil {
		t.Fatalf("expected error for invalid email")
	}

	res1, err := ms.DeleteAccountEverywhere("alice.delete@gmail.com")
	if err != nil {
		t.Fatalf("DeleteAccountEverywhere(alice): %v", err)
	}
	if res1.RemovedAccountFiles != 2 || res1.RemovedDiscoveredFiles != 2 {
		t.Fatalf("expected 2 account files + 2 discovered files removed, got %+v", res1)
	}

	for _, dir := range []string{dirA, dirB} {
		if _, err := os.Stat(filepath.Join(dir, "alice.delete@gmail.com.json")); !os.IsNotExist(err) {
			t.Fatalf("expected main json removed in %s", dir)
		}
		if _, err := os.Stat(filepath.Join(dir, "discovered_accounts", "alice.delete@gmail.com.json")); !os.IsNotExist(err) {
			t.Fatalf("expected discovered json removed in %s", dir)
		}
	}

	res2, err := ms.DeleteAccountEverywhere("draft.only@gmail.com")
	if err != nil {
		t.Fatalf("DeleteAccountEverywhere(draft): %v", err)
	}
	if res2.RemovedDiscoveredFiles != 1 {
		t.Fatalf("expected 1 discovered file removed, got %+v", res2)
	}
}

func TestDeleteSyncTracker_ZeroDeletePolicyHealsMissingMirrorAndNeverDeletesAccounts(t *testing.T) {
	dirA := filepath.Join(t.TempDir(), "store_a")
	dirB := filepath.Join(t.TempDir(), "store_b")
	ms := vault.NewMultiStore([]string{dirA, dirB})

	_ = ms.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "keep@gmail.com",
		AccessToken:  "ya29.keep",
		RefreshToken: "1//keep",
	})
	_ = ms.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "fresh.imported@gmail.com",
		AccessToken:  "ya29.fresh",
		RefreshToken: "1//fresh_imported_rt",
	})

	tracker := vault.NewDeleteSyncTracker(ms)

	// Even if one mirror directory loses fresh.imported@gmail.com.json (e.g. sandbox wiped or external missing copy),
	// SyncStep MUST NEVER delete the surviving authenticated account in dirA — it must heal dirB additively!
	_ = os.Remove(filepath.Join(dirB, "fresh.imported@gmail.com.json"))

	propagated := tracker.SyncStep()
	if len(propagated) != 0 {
		t.Fatalf("expected ZERO propagated deletions under zero-delete vault policy, got %v", propagated)
	}

	for _, dir := range []string{dirA, dirB} {
		if _, err := os.Stat(filepath.Join(dir, "fresh.imported@gmail.com.json")); err != nil {
			t.Fatalf("expected fresh.imported@gmail.com.json preserved/healed in %s, got %v", dir, err)
		}
		if _, err := os.Stat(filepath.Join(dir, "keep@gmail.com.json")); err != nil {
			t.Fatalf("expected keep@gmail.com.json preserved in %s, got %v", dir, err)
		}
	}

	// Root <email>.json in store directory MUST NEVER be deleted by CleanupUnauthDrafts even if temporarily malformed
	customRootFile := filepath.Join(dirA, "never.delete.root@gmail.com.json")
	if err := os.WriteFile(customRootFile, []byte(`{"email":"never.delete.root@gmail.com"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, cErr := ms.CleanupUnauthDrafts(); cErr != nil {
		t.Fatalf("CleanupUnauthDrafts: %v", cErr)
	}
	if _, statErr := os.Stat(customRootFile); statErr != nil {
		t.Fatalf("expected CleanupUnauthDrafts to never delete root <email>.json file, got %v", statErr)
	}
}

func TestDeleteSyncTracker_DoesNotDeleteWhenFileExistsWithSharingViolationOrConcurrentWrite(t *testing.T) {
	dirA := filepath.Join(t.TempDir(), "store_a")
	dirB := filepath.Join(t.TempDir(), "store_b")
	ms := vault.NewMultiStore([]string{dirA, dirB})

	const targetEmail = "nguyensuccess2@gmail.com"
	if err := ms.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        targetEmail,
		AccessToken:  "ya29.init",
		RefreshToken: "1//rt_nguyensuccess2",
		Tier:         "PRO",
	}); err != nil {
		t.Fatalf("SaveAuthenticatedAccount: %v", err)
	}

	tracker := vault.NewDeleteSyncTracker(ms)

	// 1) Simulate a transient read failure / sharing violation / partial write in dirB where the file STILL EXISTS on disk
	// (os.ReadDir & os.Stat see the file, so it was NOT deleted by the user, even if os.ReadFile fails or reads transient bytes).
	fileB := filepath.Join(dirB, targetEmail+".json")
	origB, err := os.ReadFile(fileB)
	if err != nil {
		t.Fatalf("ReadFile(fileB): %v", err)
	}
	if err := os.WriteFile(fileB, []byte("{transient-incomplete-write"), 0o600); err != nil {
		t.Fatalf("WriteFile transient: %v", err)
	}

	if got := tracker.SyncStep(); len(got) != 0 {
		t.Fatalf("must NEVER delete %s when %s still exists on disk during transient read failure, got deleted=%v", targetEmail, fileB, got)
	}
	if err := os.WriteFile(fileB, origB, 0o600); err != nil {
		t.Fatalf("restore fileB: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dirA, targetEmail+".json")); err != nil {
		t.Fatalf("expected %s preserved in dirA: %v", targetEmail, err)
	}

	// 2) Hammer concurrent SaveAuthenticatedAccount + UpdateAccountTierAndProject + SyncStep across 2 stores
	stop := make(chan struct{})
	done := make(chan error, 2)
	go func() {
		defer func() { done <- nil }()
		for i := 0; i < 200; i++ {
			if err := ms.SaveAuthenticatedAccount(vault.AccountInput{
				Email:        targetEmail,
				AccessToken:  "ya29.loop",
				RefreshToken: "1//rt_nguyensuccess2",
				Tier:         "PRO",
			}); err != nil {
				return
			}
			_ = ms.UpdateAccountTierAndProject(targetEmail, "PRO", "aicode-consumers")
		}
		close(stop)
	}()
	go func() {
		for {
			select {
			case <-stop:
				done <- nil
				return
			default:
				if del := tracker.SyncStep(); len(del) > 0 {
					done <- os.ErrNotExist
					return
				}
			}
		}
	}()
	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Fatalf("concurrent SyncStep falsely deleted %s during atomic token refresh!", targetEmail)
		}
	}
	for _, dir := range []string{dirA, dirB} {
		if _, err := os.Stat(filepath.Join(dir, targetEmail+".json")); err != nil {
			t.Fatalf("expected %s intact in %s after concurrent refresh, got %v", targetEmail, dir, err)
		}
	}
}

