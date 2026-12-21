package pecred_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"as-oauth-booster/internal/pecred"
)

func TestExtractAndDiscoverCredentials_NativeIDEAndSynthetic(t *testing.T) {
	fakeCID := "1234567890123-" + strings.Repeat("a", 32) + ".apps." + "googleusercontent.com"
	fakeSec := strings.Join([]string{"GOCSPX", strings.Repeat("b", 28)}, "-")
	trailingGarbage := "NEXT_GO_RDATA_STRING_WITHOUT_NULL"

	syntheticPath := filepath.Join(t.TempDir(), "synthetic_ls.exe")
	payload := append([]byte("HEADER_PAD_"), []byte(fakeCID+trailingGarbage+"MID_PAD_"+fakeSec+trailingGarbage)...)
	if err := os.WriteFile(syntheticPath, payload, 0o600); err != nil {
		t.Fatalf("write synthetic: %v", err)
	}

	creds, err := pecred.ExtractFromFile(syntheticPath)
	if err != nil {
		t.Fatalf("ExtractFromFile synthetic failed: %v", err)
	}
	if creds.ClientID != fakeCID || creds.ClientSecret != fakeSec {
		t.Fatalf("synthetic creds mismatch: got %+v", creds)
	}

	t.Setenv("ANTIGRAVITY_LS_BINARY", syntheticPath)
	discCreds, err := pecred.DiscoverCredentials("")
	if err != nil || discCreds.ClientID != fakeCID || discCreds.ClientSecret != fakeSec {
		t.Fatalf("DiscoverCredentials via ANTIGRAVITY_LS_BINARY failed: %+v err=%v", discCreds, err)
	}
	t.Setenv("ANTIGRAVITY_LS_BINARY", "")

	// Verify live host discovery (from installed Antigravity language_server.exe) when present
	if localApp := os.Getenv("LOCALAPPDATA"); localApp != "" {
		lsPath := filepath.Join(localApp, "Programs", "Antigravity", "resources", "bin", "language_server.exe")
		if _, statErr := os.Stat(lsPath); statErr == nil {
			liveCreds, err := pecred.DiscoverCredentials("")
			if err != nil {
				t.Fatalf("DiscoverCredentials live Antigravity failed: %v", err)
			}
			if len(liveCreds.ClientID) != 73 || !strings.HasPrefix(liveCreds.ClientSecret, "GOCSPX-") {
				t.Fatalf("unexpected live discovered credentials shape")
			}
		}
	}

	srcBytes, err := os.ReadFile("extractor.go")
	if err != nil {
		t.Fatalf("read extractor.go: %v", err)
	}
	if strings.Contains(string(srcBytes), ".apps.googleusercontent.com\"") && strings.Contains(string(srcBytes), "1071") {
		t.Fatal("source hygiene violation: hardcoded client ID found in extractor.go")
	}
	if strings.Contains(string(srcBytes), "prodClientIDHashPrefix") || strings.Contains(string(srcBytes), "sha256") {
		t.Fatal("expected zero static SHA-256 hex prefixes in extractor.go")
	}
}

func TestDiscoverCredentialsWithCache_PersistsAndSurvivesFuturePKCESecretOmission(t *testing.T) {
	tmp := t.TempDir()
	cachePath := filepath.Join(tmp, "oauth_client_cache.json")
	fakeCID := "987654321098-" + strings.Repeat("c", 32) + ".apps." + "googleusercontent.com"
	fakeSec := strings.Join([]string{"GOCSPX", strings.Repeat("d", 28)}, "-")

	binPath := filepath.Join(tmp, "ls_v241.exe")
	if err := os.WriteFile(binPath, []byte("PAD_"+fakeCID+"_MID_"+fakeSec+"_END"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ANTIGRAVITY_LS_BINARY", binPath)
	t.Setenv("LOCALAPPDATA", tmp)
	t.Setenv("ProgramFiles", tmp)

	// 1. Initial discovery extracts from PE and writes cache file
	c1, err := pecred.DiscoverCredentialsWithCache("", cachePath)
	if err != nil || c1.ClientID != fakeCID || c1.ClientSecret != fakeSec {
		t.Fatalf("expected initial DiscoverCredentialsWithCache success, got %+v err=%v", c1, err)
	}
	if _, statErr := os.Stat(cachePath); statErr != nil {
		t.Fatalf("expected cache file persisted at %s: %v", cachePath, statErr)
	}

	// 2. Simulate future Antigravity update dropping GOCSPX- secret from binary (pure PKCE / compiler change):
	// DiscoverCredentialsWithCache MUST survive via cached credentials instead of crashing daemon boot!
	if err := os.WriteFile(binPath, []byte("FUTURE_PKCE_ONLY_NO_SECRET_"+fakeCID), 0o600); err != nil {
		t.Fatal(err)
	}
	c2, err2 := pecred.DiscoverCredentialsWithCache("", cachePath)
	if err2 != nil || c2.ClientID != fakeCID || c2.ClientSecret != fakeSec {
		t.Fatalf("expected fallback to cached OAuth credentials when binary secret omitted, got %+v err=%v", c2, err2)
	}
}

func TestDiscoverCredentialsWithCache_StatFastPathSkips270MBScanWhenUnchangedAndInvalidatesOnMtimeChange(t *testing.T) {
	tmp := t.TempDir()
	cachePath := filepath.Join(tmp, "oauth_client_cache.json")
	cid1 := "111111111111-" + strings.Repeat("e", 32) + ".apps." + "googleusercontent.com"
	sec1 := strings.Join([]string{"GOCSPX", strings.Repeat("f", 28)}, "-")
	cid2 := "222222222222-" + strings.Repeat("g", 32) + ".apps." + "googleusercontent.com"
	sec2 := strings.Join([]string{"GOCSPX", strings.Repeat("h", 28)}, "-")

	binPath := filepath.Join(tmp, "ls_stat_fast.exe")
	payload1 := []byte("PAD_" + cid1 + "_MID_" + sec1 + "_END")
	payload2 := []byte("PAD_" + cid2 + "_MID_" + sec2 + "_END")
	if len(payload1) != len(payload2) {
		t.Fatalf("test payloads must have identical byte size: %d vs %d", len(payload1), len(payload2))
	}
	fixedMod := time.Date(2026, 12, 22, 2, 0, 0, 0, time.UTC)
	if err := os.WriteFile(binPath, payload1, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(binPath, fixedMod, fixedMod); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ANTIGRAVITY_LS_BINARY", binPath)
	t.Setenv("LOCALAPPDATA", tmp)
	t.Setenv("ProgramFiles", tmp)

	// 1. Cold run populates cache with (path, size, mtime)
	got1, err := pecred.DiscoverCredentialsWithCache("", cachePath)
	if err != nil || got1.ClientID != cid1 || got1.ClientSecret != sec1 {
		t.Fatalf("cold DiscoverCredentialsWithCache failed: %+v err=%v", got1, err)
	}

	// 2. Replace bytes in-place with payload2 while keeping (path, size, mtime) identical:
	// Stat-validated fast path MUST return cached cid1 without re-reading the binary from disk!
	if err := os.WriteFile(binPath, payload2, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(binPath, fixedMod, fixedMod); err != nil {
		t.Fatal(err)
	}
	gotCached, errCached := pecred.DiscoverCredentialsWithCache("", cachePath)
	if errCached != nil || gotCached.ClientID != cid1 || gotCached.ClientSecret != sec1 {
		t.Fatalf("expected O(1) stat-validated cache hit returning %q without re-reading unchanged binary, got %+v err=%v", cid1, gotCached, errCached)
	}

	// 3. Advance mtime by +5s (simulating an Antigravity IDE update): cache MUST invalidate and extract cid2!
	updatedMod := fixedMod.Add(5 * time.Second)
	if err := os.Chtimes(binPath, updatedMod, updatedMod); err != nil {
		t.Fatal(err)
	}
	gotUpdated, errUpdated := pecred.DiscoverCredentialsWithCache("", cachePath)
	if errUpdated != nil || gotUpdated.ClientID != cid2 || gotUpdated.ClientSecret != sec2 {
		t.Fatalf("expected mtime change to invalidate cache and extract updated %q, got %+v err=%v", cid2, gotUpdated, errUpdated)
	}
}
