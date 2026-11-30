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
