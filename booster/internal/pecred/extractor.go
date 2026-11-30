package pecred

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ClientCredentials holds dynamically extracted OAuth2 Installed-App client parameters.
type ClientCredentials struct {
	ClientID     string
	ClientSecret string
}

const (
	// Non-reversible SHA-256 prefixes disambiguating the production Antigravity Desktop client
	// from staging/dev client IDs bundled in language_server.exe.
	prodClientIDHashPrefix     = "bf00c418024ba6bf"
	prodClientSecretHashPrefix = "1d2f041093fd95aa"
)

var (
	reClientID     = regexp.MustCompile(`\d{10,}-[a-z0-9]{20,45}\.apps\.googleusercontent\.com`)
	reClientSecret = regexp.MustCompile(`GOCSPX-[A-Za-z0-9_-]{28}`)
)

// DiscoverCredentials locates OAuth client parameters natively from environment variables or
// the installed Antigravity IDE language_server binary (with optional repo fallback for headless tests).
func DiscoverCredentials(repoRoot string) (ClientCredentials, error) {
	if envID, envSec := strings.TrimSpace(os.Getenv("AS_OAUTH_CLIENT_ID")), strings.TrimSpace(os.Getenv("AS_OAUTH_CLIENT_SECRET")); envID != "" && envSec != "" {
		return ClientCredentials{ClientID: envID, ClientSecret: envSec}, nil
	}

	var candidates []string
	if envBin := strings.TrimSpace(os.Getenv("ANTIGRAVITY_LS_BINARY")); envBin != "" {
		candidates = append(candidates, envBin)
	}
	if localApp := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); localApp != "" {
		candidates = append(candidates,
			filepath.Join(localApp, "Programs", "Antigravity", "resources", "bin", "language_server.exe"),
			filepath.Join(localApp, "Programs", "Antigravity", "resources", "bin", "language_server_windows_x64.exe"),
		)
	}
	if progFiles := strings.TrimSpace(os.Getenv("ProgramFiles")); progFiles != "" {
		candidates = append(candidates,
			filepath.Join(progFiles, "Antigravity", "resources", "bin", "language_server.exe"),
		)
	}
	if strings.TrimSpace(repoRoot) != "" {
		candidates = append(candidates, filepath.Join(repoRoot, "release_pkg", "bin", "AS_Auto_Switcher.exe"))
	}

	var lastErr error
	for _, path := range candidates {
		if st, err := os.Stat(path); err == nil && !st.IsDir() {
			creds, exErr := ExtractFromFile(path)
			if exErr == nil {
				return creds, nil
			}
			lastErr = exErr
		}
	}
	if lastErr != nil {
		return ClientCredentials{}, lastErr
	}
	return ClientCredentials{}, errors.New("không tìm thấy cài đặt Antigravity (language_server.exe) hoặc biến môi trường AS_OAUTH_CLIENT_ID")
}

// ExtractFromFile extracts OAuth client credentials from a compiled binary or environment overrides
// without embedding static secrets in source code.
func ExtractFromFile(binaryPath string) (ClientCredentials, error) {
	if envID, envSec := strings.TrimSpace(os.Getenv("AS_OAUTH_CLIENT_ID")), strings.TrimSpace(os.Getenv("AS_OAUTH_CLIENT_SECRET")); envID != "" && envSec != "" {
		return ClientCredentials{ClientID: envID, ClientSecret: envSec}, nil
	}

	raw, err := os.ReadFile(binaryPath)
	if err != nil {
		return ClientCredentials{}, fmt.Errorf("không thể đọc tệp nhị phân %s: %w", binaryPath, err)
	}
	return ExtractFromBytes(raw)
}

func selectByHashPrefix(matches [][]byte, prefix string) string {
	for _, m := range matches {
		sum := fmt.Sprintf("%x", sha256.Sum256(m))
		if strings.HasPrefix(sum, prefix) {
			return string(m)
		}
	}
	return string(matches[0])
}

// ExtractFromBytes extracts exact-length OAuth client parameters from raw binary bytes.
func ExtractFromBytes(raw []byte) (ClientCredentials, error) {
	cids := reClientID.FindAll(raw, -1)
	if len(cids) == 0 {
		return ClientCredentials{}, errors.New("không tìm thấy OAuth client_id trong tệp nhị phân")
	}

	secs := reClientSecret.FindAll(raw, -1)
	if len(secs) == 0 {
		return ClientCredentials{}, errors.New("không tìm thấy OAuth client_secret (35 byte) trong tệp nhị phân")
	}

	return ClientCredentials{
		ClientID:     selectByHashPrefix(cids, prodClientIDHashPrefix),
		ClientSecret: selectByHashPrefix(secs, prodClientSecretHashPrefix),
	}, nil
}
