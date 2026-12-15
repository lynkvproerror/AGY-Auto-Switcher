package pecred_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
