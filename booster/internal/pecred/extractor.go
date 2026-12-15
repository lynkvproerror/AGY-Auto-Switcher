package pecred

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"encoding/json"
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

var (
	reClientID         = regexp.MustCompile(`\d{10,}-[a-z0-9]{20,45}\.apps\.googleusercontent\.com`)
	reClientSecret     = regexp.MustCompile(`GOCSPX-[A-Za-z0-9_-]{28}`)
	rePersonalAsarConf = regexp.MustCompile(`clientId:\s*['"](\d{10,}-[a-z0-9]{20,45}\.apps\.googleusercontent\.com)['"][^}]{0,640}https://www\.googleapis\.com/auth/aicode`)
)

type cachedClientCreds struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

// DiscoverCredentialsWithCache discovers OAuth client parameters dynamically via DiscoverCredentials and atomically
// caches valid results at cachePath, falling back to cached credentials if a future Antigravity update shifts PE code
// layout or adopts secretless PKCE so the daemon never hard-exits on startup.
func DiscoverCredentialsWithCache(repoRoot string, cachePath string) (ClientCredentials, error) {
	creds, err := DiscoverCredentials(repoRoot)
	if err == nil && strings.TrimSpace(creds.ClientID) != "" && strings.TrimSpace(creds.ClientSecret) != "" {
		if cp := strings.TrimSpace(cachePath); cp != "" {
			if mkErr := os.MkdirAll(filepath.Dir(cp), 0o700); mkErr == nil {
				if raw, jErr := json.Marshal(cachedClientCreds{
					ClientID:     creds.ClientID,
					ClientSecret: creds.ClientSecret,
				}); jErr == nil {
					tmp := cp + ".tmp"
					if wErr := os.WriteFile(tmp, raw, 0o600); wErr == nil {
						_ = os.Rename(tmp, cp)
					}
				}
			}
		}
		return creds, nil
	}
	if cp := strings.TrimSpace(cachePath); cp != "" {
		if raw, rErr := os.ReadFile(cp); rErr == nil {
			var cached cachedClientCreds
			if json.Unmarshal(raw, &cached) == nil {
				cid := strings.TrimSpace(cached.ClientID)
				sec := strings.TrimSpace(cached.ClientSecret)
				if reClientID.MatchString(cid) && sec != "" {
					return ClientCredentials{ClientID: cid, ClientSecret: sec}, nil
				}
			}
		}
	}
	return ClientCredentials{}, err
}

// DiscoverCredentials locates OAuth client parameters dynamically from environment variables or
// the installed Antigravity IDE (pairing app.asar's personal auth/aicode clientId with language_server.exe's PE .text references).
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

// ExtractFromFile extracts OAuth client credentials dynamically from a binary (plus sibling app.asar scope metadata if present).
func ExtractFromFile(binaryPath string) (ClientCredentials, error) {
	if envID, envSec := strings.TrimSpace(os.Getenv("AS_OAUTH_CLIENT_ID")), strings.TrimSpace(os.Getenv("AS_OAUTH_CLIENT_SECRET")); envID != "" && envSec != "" {
		return ClientCredentials{ClientID: envID, ClientSecret: envSec}, nil
	}

	raw, err := os.ReadFile(binaryPath)
	if err != nil {
		return ClientCredentials{}, fmt.Errorf("không thể đọc tệp nhị phân %s: %w", binaryPath, err)
	}

	preferredCID := discoverPersonalClientIDNearBinary(binaryPath)
	return extractWithPreferredClientID(raw, preferredCID)
}

// ExtractFromBytes extracts exact-length OAuth client parameters dynamically from raw binary bytes using PE code co-locality.
func ExtractFromBytes(raw []byte) (ClientCredentials, error) {
	return extractWithPreferredClientID(raw, "")
}

func discoverPersonalClientIDNearBinary(binaryPath string) string {
	if strings.TrimSpace(binaryPath) == "" {
		return ""
	}
	// Check ../app.asar relative to resources/bin/language_server.exe using SIMD bytes.Index
	resDir := filepath.Dir(filepath.Dir(binaryPath))
	asarPath := filepath.Join(resDir, "app.asar")
	raw, err := os.ReadFile(asarPath)
	if err != nil {
		return ""
	}
	needle := []byte("https://www.googleapis.com/auth/aicode")
	offset := 0
	for offset < len(raw) {
		idx := bytes.Index(raw[offset:], needle)
		if idx < 0 {
			break
		}
		absPos := offset + idx
		winStart := absPos - 700
		if winStart < 0 {
			winStart = 0
		}
		winEnd := absPos + len(needle) + 64
		if winEnd > len(raw) {
			winEnd = len(raw)
		}
		if m := rePersonalAsarConf.FindSubmatch(raw[winStart:winEnd]); len(m) >= 2 {
			return string(m[1])
		}
		offset = absPos + len(needle)
	}
	return ""
}

type peCodePair struct {
	ClientID     string
	ClientSecret string
	Delta        int64
}

func extractWithPreferredClientID(raw []byte, preferredCID string) (ClientCredentials, error) {
	cidLocs := reClientID.FindAllIndex(raw, -1)
	if len(cidLocs) == 0 {
		return ClientCredentials{}, errors.New("không tìm thấy OAuth client_id trong tệp nhị phân")
	}
	secLocs := reClientSecret.FindAllIndex(raw, -1)
	if len(secLocs) == 0 {
		return ClientCredentials{}, errors.New("không tìm thấy OAuth client_secret (35 byte) trong tệp nhị phân")
	}

	// Fast path when binary contains a single (ClientID, ClientSecret) pair
	if len(cidLocs) == 1 && len(secLocs) == 1 {
		return ClientCredentials{
			ClientID:     string(raw[cidLocs[0][0]:cidLocs[0][1]]),
			ClientSecret: string(raw[secLocs[0][0]:secLocs[0][1]]),
		}, nil
	}

	// Dynamic PE .text RIP-relative LEA co-location analysis (zero static hashes/offsets)
	if pairs := extractColocatedPairsFromPE(raw, cidLocs, secLocs); len(pairs) > 0 {
		if preferredCID != "" {
			for i := len(pairs) - 1; i >= 0; i-- {
				if pairs[i].ClientID == preferredCID {
					return ClientCredentials{
						ClientID:     pairs[i].ClientID,
						ClientSecret: pairs[i].ClientSecret,
					}, nil
				}
			}
		}
		// Without app.asar, select the tightest oauth2.Config struct initialization pair (delta <= 32 bytes)
		var best *peCodePair
		for i := range pairs {
			if pairs[i].Delta > 0 && pairs[i].Delta <= 32 {
				best = &pairs[i]
			}
		}
		if best != nil {
			return ClientCredentials{
				ClientID:     best.ClientID,
				ClientSecret: best.ClientSecret,
			}, nil
		}
		last := pairs[len(pairs)-1]
		return ClientCredentials{
			ClientID:     last.ClientID,
			ClientSecret: last.ClientSecret,
		}, nil
	}

	if preferredCID != "" {
		for i, loc := range cidLocs {
			cid := string(raw[loc[0]:loc[1]])
			if cid == preferredCID && i < len(secLocs) {
				return ClientCredentials{
					ClientID:     cid,
					ClientSecret: string(raw[secLocs[i][0]:secLocs[i][1]]),
				}, nil
			}
		}
	}

	return ClientCredentials{
		ClientID:     string(raw[cidLocs[0][0]:cidLocs[0][1]]),
		ClientSecret: string(raw[secLocs[0][0]:secLocs[0][1]]),
	}, nil
}

// extractColocatedPairsFromPE parses x86-64 PE sections via Go's standard debug/pe package and matches
// RIP-relative LEA instructions loading ClientID and ClientSecret side-by-side in the same function/init block.
func extractColocatedPairsFromPE(raw []byte, cidLocs [][]int, secLocs [][]int) []peCodePair {
	peFile, err := pe.NewFile(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	defer peFile.Close()

	opt64, ok := peFile.OptionalHeader.(*pe.OptionalHeader64)
	if !ok {
		return nil
	}
	imageBase := opt64.ImageBase

	fileOffToVA := func(foff uint32) (uint64, bool) {
		for _, s := range peFile.Sections {
			if foff >= s.Offset && foff < s.Offset+s.Size {
				return imageBase + uint64(s.VirtualAddress) + uint64(foff-s.Offset), true
			}
		}
		return 0, false
	}

	cidByVA := make(map[uint64]string, len(cidLocs))
	for _, loc := range cidLocs {
		if va, ok := fileOffToVA(uint32(loc[0])); ok {
			cidByVA[va] = string(raw[loc[0]:loc[1]])
		}
	}
	secByVA := make(map[uint64]string, len(secLocs))
	for _, loc := range secLocs {
		if va, ok := fileOffToVA(uint32(loc[0])); ok {
			secByVA[va] = string(raw[loc[0]:loc[1]])
		}
	}
	if len(cidByVA) == 0 || len(secByVA) == 0 {
		return nil
	}

	type codeRef struct {
		instrVA uint64
		val     string
	}
	var cidRefs []codeRef
	var secRefs []codeRef

	for _, s := range peFile.Sections {
		if s.Name != ".text" || int(s.Offset+s.Size) > len(raw) {
			continue
		}
		text := raw[s.Offset : s.Offset+s.Size]
		secBaseVA := imageBase + uint64(s.VirtualAddress)
		limit := len(text) - 7
		for i := 0; i <= limit; i++ {
			rex := text[i]
			if (rex != 0x48 && rex != 0x4C) || text[i+1] != 0x8D {
				continue
			}
			modrm := text[i+2]
			if (modrm & 0xC7) != 0x05 {
				continue
			}
			disp := int64(int32(binary.LittleEndian.Uint32(text[i+3 : i+7])))
			instrVA := secBaseVA + uint64(i)
			targetVA := uint64(int64(instrVA) + 7 + disp)
			if cid, isCID := cidByVA[targetVA]; isCID {
				cidRefs = append(cidRefs, codeRef{instrVA: instrVA, val: cid})
			} else if sec, isSec := secByVA[targetVA]; isSec {
				secRefs = append(secRefs, codeRef{instrVA: instrVA, val: sec})
			}
		}
	}

	var pairs []peCodePair
	for _, cr := range cidRefs {
		var bestSec string
		bestDelta := int64(9999)
		for _, sr := range secRefs {
			delta := int64(sr.instrVA) - int64(cr.instrVA)
			if delta > 0 && delta <= 512 && delta < bestDelta {
				bestDelta = delta
				bestSec = sr.val
			}
		}
		if bestSec != "" {
			pairs = append(pairs, peCodePair{
				ClientID:     cr.val,
				ClientSecret: bestSec,
				Delta:        bestDelta,
			})
		}
	}
	return pairs
}
