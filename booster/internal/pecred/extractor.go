package pecred

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// ClientCredentials holds dynamically extracted OAuth2 Installed-App client parameters.
type ClientCredentials struct {
	ClientID     string
	ClientSecret string
}

var (
	reClientID     = regexp.MustCompile(`\d{10,}-[a-z0-9]{20,45}\.apps\.googleusercontent\.com`)
	reClientSecret = regexp.MustCompile(`GOCSPX-[A-Za-z0-9_-]{28}`)
)

// ExtractFromFile extracts OAuth client credentials from a compiled Go binary (e.g. AS_Auto_Switcher.exe)
// or environment overrides without embedding static secrets in source code.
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

// ExtractFromBytes extracts exact-length OAuth client parameters from raw binary bytes.
func ExtractFromBytes(raw []byte) (ClientCredentials, error) {
	cidMatch := reClientID.Find(raw)
	if len(cidMatch) == 0 {
		return ClientCredentials{}, errors.New("không tìm thấy OAuth client_id trong tệp nhị phân gốc")
	}

	secMatch := reClientSecret.Find(raw)
	if len(secMatch) == 0 {
		return ClientCredentials{}, errors.New("không tìm thấy OAuth client_secret (35 byte) trong tệp nhị phân gốc")
	}

	return ClientCredentials{
		ClientID:     string(cidMatch),
		ClientSecret: string(secMatch),
	}, nil
}
