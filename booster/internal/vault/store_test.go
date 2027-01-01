package vault_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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

func TestMultiStore_IgnoresAccTmpFilesAndCleansStaleTemps(t *testing.T) {
	storeDir := filepath.Join(t.TempDir(), "accounts_store", "antigravity")
	storeMirror := filepath.Join(t.TempDir(), "release_pkg", "accounts_store", "antigravity")
	mgr := vault.NewMultiStore([]string{storeDir, storeMirror})

	if err := mgr.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "real.account@example.com",
		AccessToken:  "ya29.real",
		RefreshToken: "1//rt_real",
		ExpiresIn:    3600,
	}); err != nil {
		t.Fatal(err)
	}

	// Seed leftover acc_tmp_*.json (with bogus/stale email or duplicate email) and *.tmp.* files
	staleDup := filepath.Join(storeDir, "acc_tmp_1234_999.json")
	staleOrphan := filepath.Join(storeDir, "acc_tmp_5678_111.json")
	atomicTmp := filepath.Join(storeDir, "real.account@example.com.json.tmp.999")
	_ = os.WriteFile(staleDup, []byte(`{"email":"real.account@example.com","saved_at":9999999999,"token_data":{"token":{"refresh_token":"1//stale_revoked"}}}`), 0o600)
	_ = os.WriteFile(staleOrphan, []byte(`{"email":"ghost.tmp@example.com","saved_at":9999999999,"token_data":{"token":{"refresh_token":"1//ghost"}}}`), 0o600)
	_ = os.WriteFile(atomicTmp, []byte(`{"email":"atomic.tmp@example.com","token_data":{"token":{"refresh_token":"1//atomic"}}}`), 0o600)

	// 1. ListAccountCredentials & Inspect MUST ignore acc_tmp_* and *.tmp.* completely!
	creds, err := mgr.ListAccountCredentials()
	if err != nil {
		t.Fatal(err)
	}
	if len(creds) != 1 || creds[0].Email != "real.account@example.com" || creds[0].RefreshToken != "1//rt_real" {
		t.Fatalf("expected only canonical real.account@example.com with 1//rt_real, got %+v", creds)
	}

	ov, err := mgr.Inspect()
	if err != nil {
		t.Fatal(err)
	}
	if len(ov.Accounts) != 1 || ov.Accounts[0].Email != "real.account@example.com" {
		t.Fatalf("Inspect leaked temp files: %+v", ov.Accounts)
	}

	// 2. CleanupUnauthDrafts removes stale acc_tmp_*.json files while keeping real.account@example.com.json intact!
	cleanRes, err := mgr.CleanupUnauthDrafts()
	if err != nil {
		t.Fatal(err)
	}
	if cleanRes.RemovedCount < 2 {
		t.Fatalf("expected stale acc_tmp_*.json files removed, got %+v", cleanRes)
	}
	if _, statErr := os.Stat(staleDup); !os.IsNotExist(statErr) {
		t.Fatalf("expected %s removed", staleDup)
	}
	if _, statErr := os.Stat(filepath.Join(storeDir, "real.account@example.com.json")); err != nil || statErr != nil {
		t.Fatalf("canonical account file must remain intact: %v / %v", err, statErr)
	}
}

func TestDiscoverProductionStores_SingleCanonicalRepoStore(t *testing.T) {
	t.Setenv("AS_DATA_DIR", "")
	repoRoot := t.TempDir()
	_ = os.MkdirAll(filepath.Join(repoRoot, "accounts_store", "antigravity"), 0o755)
	_ = os.MkdirAll(filepath.Join(repoRoot, "release_pkg", "accounts_store", "antigravity"), 0o755)
	_ = os.WriteFile(filepath.Join(repoRoot, "go.mod"), []byte("module demo\n"), 0o644)

	stores := vault.DiscoverProductionStores(repoRoot)
	if len(stores) != 1 {
		t.Fatalf("expected exactly 1 canonical repo store without legacy duplicates, got %d: %v", len(stores), stores)
	}
	want, _ := filepath.Abs(filepath.Join(repoRoot, "accounts_store", "antigravity"))
	if stores[0] != want {
		t.Fatalf("expected %s, got %s", want, stores[0])
	}
}

func TestFamilyRolePersistenceAndPreservationAcrossRefresh(t *testing.T) {
	tmp := t.TempDir()
	s1 := filepath.Join(tmp, "store1")
	s2 := filepath.Join(tmp, "store2")
	mgr := vault.NewMultiStore([]string{s1, s2})

	if err := mgr.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "member.pro@example.com",
		AccessToken:  "ya29.initial",
		RefreshToken: "1//rt_member",
		ExpiresIn:    3600,
		Expiry:       time.Now().Add(time.Hour),
		Tier:         "PRO",
	}); err != nil {
		t.Fatal(err)
	}

	// 1. Set verified family info via SetAccountFamilyInfo (overwrite=true)
	changed, err := mgr.SetAccountFamilyInfo("member.pro@example.com", "member", "owner.fam@example.com", "Hưởng share từ Chủ Fam", true)
	if err != nil || !changed {
		t.Fatalf("SetAccountFamilyInfo failed: changed=%v err=%v", changed, err)
	}

	// 2. Non-overwriting call (e.g. background browser history heuristic) MUST NOT clobber existing family_role!
	changed2, err := mgr.SetAccountFamilyInfo("member.pro@example.com", "owner", "", "Heuristic", false)
	if err != nil || changed2 {
		t.Fatalf("expected overwrite=false not to clobber existing family_role, got changed=%v err=%v", changed2, err)
	}

	// 3. Token refresh (SaveAuthenticatedAccount with empty FamilyRole/FamilyOwner) + SetAccountStatus + UpdateAccountTierAndProject MUST preserve family metadata!
	if err := mgr.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "member.pro@example.com",
		AccessToken:  "ya29.refreshed",
		RefreshToken: "1//rt_member",
		ExpiresIn:    3600,
		Expiry:       time.Now().Add(2 * time.Hour),
		Tier:         "PRO",
	}); err != nil {
		t.Fatal(err)
	}
	if err := mgr.SetAccountStatus("member.pro@example.com", "off"); err != nil {
		t.Fatal(err)
	}
	if err := mgr.UpdateAccountTierAndProject("member.pro@example.com", "PRO", "proj-fam"); err != nil {
		t.Fatal(err)
	}

	cred, err := mgr.GetAccountCredential("member.pro@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if cred.FamilyRole != "member" || cred.FamilyOwner != "owner.fam@example.com" || cred.FamilyNote != "Hưởng share từ Chủ Fam" {
		t.Fatalf("expected family metadata preserved across refresh/status/tier updates, got %+v", cred)
	}

	ov, err := mgr.Inspect()
	if err != nil || len(ov.Accounts) != 1 {
		t.Fatalf("Inspect failed: %v %+v", err, ov)
	}
	if ov.Accounts[0].FamilyRole != "member" || ov.Accounts[0].FamilyOwner != "owner.fam@example.com" {
		t.Fatalf("expected Inspect summary to expose family_role and family_owner, got %+v", ov.Accounts[0])
	}
}

func TestMultiStore_MetadataCache(t *testing.T) {
	storeDir := filepath.Join(t.TempDir(), "antigravity")
	mgr := vault.NewMultiStore([]string{storeDir})
	for _, em := range []string{"a@example.com", "b@example.com", "c@example.com"} {
		if err := mgr.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29." + em,
			RefreshToken: "1//rt_" + em,
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         "PRO",
			Status:       "on",
		}); err != nil {
			t.Fatal(err)
		}
	}

	// Prime cache via both read APIs
	creds1, err := mgr.ListAccountCredentials()
	if err != nil || len(creds1) != 3 {
		t.Fatalf("ListAccountCredentials: len=%d err=%v", len(creds1), err)
	}
	ov1, err := mgr.Inspect()
	if err != nil || len(ov1.Accounts) != 3 {
		t.Fatalf("Inspect: len=%d err=%v", len(ov1.Accounts), err)
	}
	readsAfterPrime := mgr.CacheDiskReadCount()
	if readsAfterPrime == 0 {
		t.Fatal("expected initial cache population to perform disk reads")
	}

	// Repeated calls with unchanged metadata must incur zero additional os.ReadFile calls
	for i := 0; i < 5; i++ {
		if credsN, err := mgr.ListAccountCredentials(); err != nil || len(credsN) != 3 {
			t.Fatalf("ListAccountCredentials iter %d: len=%d err=%v", i, len(credsN), err)
		}
		if ovN, err := mgr.Inspect(); err != nil || len(ovN.Accounts) != 3 {
			t.Fatalf("Inspect iter %d: len=%d err=%v", i, len(ovN.Accounts), err)
		}
	}
	if got := mgr.CacheDiskReadCount(); got != readsAfterPrime {
		t.Fatalf("expected 0 extra disk reads on cache hits, before=%d after=%d", readsAfterPrime, got)
	}

	// Store mutation must invalidate cache immediately even within the same filesystem timestamp tick
	if err := mgr.SetAccountStatus("a@example.com", "off"); err != nil {
		t.Fatal(err)
	}
	ovAfterOff, err := mgr.Inspect()
	if err != nil {
		t.Fatal(err)
	}
	if ovAfterOff.Accounts[0].Email != "a@example.com" || ovAfterOff.Accounts[0].Status != "off" {
		t.Fatalf("expected immediate status=off after mutation, got %+v", ovAfterOff.Accounts[0])
	}

	// External disk edit must be picked up immediately via size/mtime change
	bPath := filepath.Join(storeDir, "b@example.com.json")
	rawB, err := os.ReadFile(bPath)
	if err != nil {
		t.Fatal(err)
	}
	updatedB := strings.Replace(string(rawB), `"PRO"`, `"ULTRA"`, 1)
	if err := os.WriteFile(bPath, []byte(updatedB), 0o600); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(bPath, future, future)

	ovExt, err := mgr.Inspect()
	if err != nil {
		t.Fatal(err)
	}
	var foundB bool
	for _, a := range ovExt.Accounts {
		if a.Email == "b@example.com" {
			foundB = true
			if a.Tier != "ULTRA" {
				t.Fatalf("expected external edit tier=ULTRA, got %q", a.Tier)
			}
		}
	}
	if !foundB {
		t.Fatal("b@example.com missing after external edit")
	}

	// External deletion must evict stale cache entry immediately
	if err := os.Remove(filepath.Join(storeDir, "c@example.com.json")); err != nil {
		t.Fatal(err)
	}
	ovDel, err := mgr.Inspect()
	if err != nil || len(ovDel.Accounts) != 2 {
		t.Fatalf("expected 2 accounts after external delete, got len=%d err=%v", len(ovDel.Accounts), err)
	}
}
