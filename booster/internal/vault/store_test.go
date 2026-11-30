package vault_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"as-oauth-booster/internal/vault"
)

func TestMultiStoreSaveListAndCleanupDrafts(t *testing.T) {
	root := t.TempDir()
	storeA := filepath.Join(root, "sandbox_runtime", "antigravity_store")
	storeB := filepath.Join(root, "release_pkg", "accounts_store", "antigravity")

	mgr := vault.NewMultiStore([]string{storeA, storeB})

	// Seed junk & unauthenticated [Cần OAuth] drafts in storeA (matching real user screenshot scenario)
	discDirA := filepath.Join(storeA, "discovered_accounts")
	if err := os.MkdirAll(discDirA, 0o700); err != nil {
		t.Fatal(err)
	}
	seedDrafts := []string{
		"auto-@share.html.json",
		"demo.draft1@example.com.json",
		"demo.draft2@example.com.json",
	}
	for _, name := range seedDrafts {
		email := name[:len(name)-len(".json")]
		raw, _ := json.Marshal(map[string]any{
			"email":      email,
			"scanned_at": 1795941279.5,
			"added":      true,
		})
		if err := os.WriteFile(filepath.Join(discDirA, name), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// Save a valid OAuth-authenticated account across all stores (AC-1, AC-5)
	expiry := time.Now().Add(55 * time.Minute).Round(time.Second)
	err := mgr.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "Demo.User@example.com",
		AccessToken:  "ya29.mock_access_token",
		RefreshToken: "1//0g_mock_refresh_token_valid",
		IDToken:      "eyJ_mock_id_token",
		ExpiresIn:    3599,
		Expiry:       expiry,
	})
	if err != nil {
		t.Fatalf("SaveAuthenticatedAccount failed: %v", err)
	}

	// Verify exact JSON schema in both storeA and storeB (AC-5)
	for _, st := range []string{storeA, storeB} {
		accFile := filepath.Join(st, "demo.user@example.com.json")
		b, err := os.ReadFile(accFile)
		if err != nil {
			t.Fatalf("missing saved account in %s: %v", st, err)
		}
		var parsed map[string]any
		if err := json.Unmarshal(b, &parsed); err != nil {
			t.Fatalf("invalid json: %v", err)
		}
		if parsed["status"] != "on" || parsed["email"] != "demo.user@example.com" {
			t.Fatalf("unexpected envelope fields: %+v", parsed)
		}
		td := parsed["token_data"].(map[string]any)
		tk := td["token"].(map[string]any)
		if tk["refresh_token"] != "1//0g_mock_refresh_token_valid" || tk["token_type"] != "Bearer" {
			t.Fatalf("unexpected nested token fields: %+v", tk)
		}
		if td["auth_method"] != "consumer" {
			t.Fatalf("expected auth_method='consumer', got %v", td["auth_method"])
		}
	}

	// Verify overview lists 1 authenticated account and 3 unauth drafts before cleanup
	overview, err := mgr.Inspect()
	if err != nil {
		t.Fatalf("Inspect failed: %v", err)
	}
	if len(overview.Accounts) != 1 || overview.Accounts[0].Email != "demo.user@example.com" {
		t.Fatalf("expected 1 authenticated account, got %+v", overview.Accounts)
	}
	if len(overview.UnauthDrafts) != 3 {
		t.Fatalf("expected 3 unauth drafts before cleanup, got %d (%+v)", len(overview.UnauthDrafts), overview.UnauthDrafts)
	}

	// Execute CleanupUnauthDrafts (AC-4)
	res, err := mgr.CleanupUnauthDrafts()
	if err != nil {
		t.Fatalf("CleanupUnauthDrafts failed: %v", err)
	}
	if res.RemovedCount != 3 {
		t.Fatalf("expected 3 drafts removed, got %d", res.RemovedCount)
	}

	// Verify post-cleanup state: 0 unauth drafts, 1 authenticated account intact!
	after, err := mgr.Inspect()
	if err != nil {
		t.Fatalf("Inspect after cleanup failed: %v", err)
	}
	if len(after.UnauthDrafts) != 0 {
		t.Fatalf("expected 0 unauth drafts after cleanup, got %+v", after.UnauthDrafts)
	}
	if len(after.Accounts) != 1 || after.Accounts[0].Email != "demo.user@example.com" {
		t.Fatalf("authenticated account was lost during cleanup! %+v", after.Accounts)
	}

	// Verify GetAccountCredential and SetAccountStatus("off" -> "on")
	cred, err := mgr.GetAccountCredential("DEMO.USER@example.com")
	if err != nil || cred.RefreshToken != "1//0g_mock_refresh_token_valid" || cred.Status != "on" {
		t.Fatalf("GetAccountCredential mismatch: %+v err=%v", cred, err)
	}
	if err := mgr.SetAccountStatus("demo.user@example.com", "off"); err != nil {
		t.Fatalf("SetAccountStatus(off) failed: %v", err)
	}
	credOff, err := mgr.GetAccountCredential("demo.user@example.com")
	if err != nil || credOff.Status != "off" || credOff.RefreshToken != "1//0g_mock_refresh_token_valid" {
		t.Fatalf("expected status=off with preserved token, got %+v err=%v", credOff, err)
	}
	if err := mgr.SetAccountStatus("demo.user@example.com", "on"); err != nil {
		t.Fatalf("SetAccountStatus(on) failed: %v", err)
	}
}
