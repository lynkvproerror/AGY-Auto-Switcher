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

func TestDeleteSyncTracker_PropagatesExternalDeletionAndPreservesNewAdds(t *testing.T) {
	dirA := filepath.Join(t.TempDir(), "store_a")
	dirB := filepath.Join(t.TempDir(), "store_b")
	ms := vault.NewMultiStore([]string{dirA, dirB})

	_ = ms.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "keep@gmail.com",
		AccessToken:  "ya29.keep",
		RefreshToken: "1//keep",
	})
	_ = ms.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "remove.from.pro@gmail.com",
		AccessToken:  "ya29.rem",
		RefreshToken: "1//rem",
	})

	tracker := vault.NewDeleteSyncTracker(ms)

	// Simulate external Pro UI deleting remove.from.pro@gmail.com from dirB
	_ = os.Remove(filepath.Join(dirB, "remove.from.pro@gmail.com.json"))

	propagated := tracker.SyncStep()
	if len(propagated) != 1 || propagated[0] != "remove.from.pro@gmail.com" {
		t.Fatalf("expected propagated deletion for remove.from.pro@gmail.com, got %v", propagated)
	}

	for _, dir := range []string{dirA, dirB} {
		if _, err := os.Stat(filepath.Join(dir, "remove.from.pro@gmail.com.json")); !os.IsNotExist(err) {
			t.Fatalf("expected propagated removal of main json in %s", dir)
		}
		if _, err := os.Stat(filepath.Join(dir, "discovered_accounts", "remove.from.pro@gmail.com.json")); !os.IsNotExist(err) {
			t.Fatalf("expected propagated removal of discovered json in %s", dir)
		}
	}

	// Ensure newly saved account is learned cleanly and NOT spuriously deleted
	_ = ms.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "brandnew@gmail.com",
		AccessToken:  "ya29.new",
		RefreshToken: "1//new",
	})
	if got := tracker.SyncStep(); len(got) != 0 {
		t.Fatalf("expected 0 spurious deletions on newly added account, got %v", got)
	}
	if _, err := os.Stat(filepath.Join(dirA, "keep@gmail.com.json")); err != nil {
		t.Fatalf("expected keep@gmail.com preserved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dirB, "brandnew@gmail.com.json")); err != nil {
		t.Fatalf("expected brandnew@gmail.com preserved: %v", err)
	}
}
