package pecred_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"as-oauth-booster/internal/pecred"
)

func TestExtractFromBinary_RealAndSynthetic(t *testing.T) {
	// 1. Synthetic buffer test (AC-5: dynamically assembled test fixture to avoid triggering static secret scanners)
	fakeCID := "1234567890123-" + strings.Repeat("a", 32) + ".apps." + "googleusercontent.com" // 73 bytes
	fakeSec := strings.Join([]string{"GOCSPX", strings.Repeat("b", 28)}, "-")                  // 35 bytes
	trailingGarbage := "NEXT_GO_RDATA_STRING_WITHOUT_NULL"

	syntheticPath := filepath.Join(t.TempDir(), "synthetic.bin")
	payload := append([]byte("HEADER_PAD_"), []byte(fakeCID+trailingGarbage+"MID_PAD_"+fakeSec+trailingGarbage)...)
	if err := os.WriteFile(syntheticPath, payload, 0o600); err != nil {
		t.Fatalf("write synthetic: %v", err)
	}

	creds, err := pecred.ExtractFromFile(syntheticPath)
	if err != nil {
		t.Fatalf("ExtractFromFile synthetic failed: %v", err)
	}
	if creds.ClientID != fakeCID {
		t.Errorf("ClientID mismatch: got len=%d, want len=%d", len(creds.ClientID), len(fakeCID))
	}
	if creds.ClientSecret != fakeSec {
		t.Errorf("ClientSecret mismatch: got len=%d (%q), want len=%d", len(creds.ClientSecret), creds.ClientSecret, len(fakeSec))
	}

	// 2. Real AS_Auto_Switcher.exe binary verification (AC-5: zero hardcoded secrets in source)
	realBin := filepath.Clean(`..\..\..\release_pkg\bin\AS_Auto_Switcher.exe`)
	if _, statErr := os.Stat(realBin); statErr == nil {
		realCreds, err := pecred.ExtractFromFile(realBin)
		if err != nil {
			t.Fatalf("ExtractFromFile real binary failed: %v", err)
		}
		if len(realCreds.ClientID) != 73 || !strings.HasSuffix(realCreds.ClientID, ".apps.googleusercontent.com") {
			t.Fatalf("unexpected real ClientID length: %d", len(realCreds.ClientID))
		}
		if len(realCreds.ClientSecret) != 35 || !strings.HasPrefix(realCreds.ClientSecret, "GOCSPX-") {
			t.Fatalf("unexpected real ClientSecret length: %d", len(realCreds.ClientSecret))
		}
	}

	// 3. Ensure extractor.go source file contains zero hardcoded real secrets
	srcBytes, err := os.ReadFile("extractor.go")
	if err != nil {
		t.Fatalf("read extractor.go: %v", err)
	}
	if strings.Contains(string(srcBytes), ".apps.googleusercontent.com\"") && strings.Contains(string(srcBytes), "1071") {
		t.Fatal("source hygiene violation: hardcoded client ID found in extractor.go")
	}
}
