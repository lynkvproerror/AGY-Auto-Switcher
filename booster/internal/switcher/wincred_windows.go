//go:build windows

package switcher

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/vault"
)

const (
	credTypeGeneric         = 1
	credPersistLocalMachine = 2
	processTerminate        = 0x0001
	processSynchronize      = 0x00100000
)

type winCredentialW struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        syscall.Filetime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

var (
	advapi32                = system32LazyDLL("advapi32.dll")
	procCredWriteW          = advapi32.NewProc("CredWriteW")
	procCredReadW           = advapi32.NewProc("CredReadW")
	procCredFree            = advapi32.NewProc("CredFree")
	kernel32Sw              = system32LazyDLL("kernel32.dll")
	procOpenProcess         = kernel32Sw.NewProc("OpenProcess")
	procTerminate           = kernel32Sw.NewProc("TerminateProcess")
	procWaitForSingleObject = kernel32Sw.NewProc("WaitForSingleObject")
	procCloseHandle         = kernel32Sw.NewProc("CloseHandle")
	wincredTargetIDs        = []string{
		"gemini:antigravity",
		"LegacyGeneric:target=gemini:antigravity",
	}
	optionalUnifiedTargetIDs = []string{
		"gemini:antigravity-unified",
		"LegacyGeneric:target=gemini:antigravity-unified",
		"antigravity-unified",
		"LegacyGeneric:target=antigravity-unified",
	}
)

func system32LazyDLL(name string) *syscall.LazyDLL {
	root := strings.TrimSpace(os.Getenv("SystemRoot"))
	if root == "" {
		root = `C:\Windows`
	}
	return syscall.NewLazyDLL(filepath.Join(root, "System32", name))
}

type wincredNestedToken struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	RefreshToken string `json:"refresh_token"`
	Expiry       string `json:"expiry"`
	ExpiresIn    int64  `json:"expires_in"`
}

type wincredPayload struct {
	Token                         wincredNestedToken `json:"token"`
	AccessToken                   string             `json:"access_token,omitempty"`
	RefreshToken                  string             `json:"refresh_token,omitempty"`
	TokenType                     string             `json:"token_type,omitempty"`
	Expiry                        string             `json:"expiry,omitempty"`
	AuthMethod                    string             `json:"auth_method"`
	IDTokenEmail                  string             `json:"id_token_email"`
	Email                         string             `json:"email,omitempty"`
	ProjectID                     string             `json:"project_id,omitempty"`
	WriterID                      string             `json:"writer_id"`
	AICodeScopeSignOutAttemptedAt int64              `json:"aicode_scope_sign_out_attempted_at,omitempty"`
}

func buildConsumerWinCredPayload(cred vault.StoredCredential) (wincredPayload, []byte, error) {
	email := strings.ToLower(strings.TrimSpace(cred.Email))
	if email == "" || strings.TrimSpace(cred.RefreshToken) == "" || strings.TrimSpace(cred.AccessToken) == "" {
		return wincredPayload{}, nil, fmt.Errorf("thông tin xác thực của %s chưa đầy đủ", email)
	}

	exp := cred.Expiry
	if exp.IsZero() {
		exp = time.Now().Add(55 * time.Minute)
	}
	secs := int64(time.Until(exp).Seconds())
	if secs < 60 {
		secs = 3599
	}
	expStr := exp.Format(time.RFC3339Nano)
	accessTok := strings.TrimSpace(cred.AccessToken)
	refreshTok := strings.TrimSpace(cred.RefreshToken)
	nowUnix := time.Now().Unix()

	p := wincredPayload{
		Token: wincredNestedToken{
			AccessToken:  accessTok,
			TokenType:    "Bearer",
			RefreshToken: refreshTok,
			Expiry:       expStr,
			ExpiresIn:    secs,
		},
		AccessToken:                   accessTok,
		RefreshToken:                  refreshTok,
		TokenType:                     "Bearer",
		Expiry:                        expStr,
		AuthMethod:                    "consumer",
		IDTokenEmail:                  email,
		Email:                         email,
		WriterID:                      fmt.Sprintf("agy-purego-%d", time.Now().UnixNano()),
		AICodeScopeSignOutAttemptedAt: nowUnix,
	}

	blob, err := json.Marshal(p)
	if err != nil {
		return wincredPayload{}, nil, err
	}
	if len(blob) > 2400 {
		// Compact fallback so unusually long tokens stay safely below Win32 CredWriteW's 2560-byte limit.
		p.AccessToken = ""
		p.RefreshToken = ""
		p.TokenType = ""
		p.Expiry = ""
		blob, err = json.Marshal(p)
		if err != nil {
			return wincredPayload{}, nil, err
		}
	}
	if len(blob) > 2560 {
		return wincredPayload{}, nil, fmt.Errorf("credential blob vượt giới hạn WinCred (%d > 2560 bytes)", len(blob))
	}
	return p, blob, nil
}

// MarshalConsumerWinCredPayload serializes a consumer credential into Antigravity's native WinCred JSON format,
// including the v2.42+ aicode_scope_sign_out_attempted_at shield so legacy tokens without auth/aicode never auto-signout.
func MarshalConsumerWinCredPayload(cred vault.StoredCredential) ([]byte, error) {
	_, blob, err := buildConsumerWinCredPayload(cred)
	return blob, err
}

// DefaultWriteCompositeCredentials writes the target account's OAuth credentials into both Windows Credential Manager
// targets ("gemini:antigravity" and "LegacyGeneric:target=gemini:antigravity") using Antigravity's native consumer
// schema, verifies read-back integrity across both targets, and syncs CLI/jetski fallback token files if present.
func DefaultWriteCompositeCredentials(cred vault.StoredCredential) error {
	p, blob, err := buildConsumerWinCredPayload(cred)
	if err != nil {
		return err
	}
	email := p.IDTokenEmail
	accessTok := p.Token.AccessToken
	refreshTok := p.Token.RefreshToken
	expStr := p.Token.Expiry

	userUTF16, err := syscall.UTF16PtrFromString(email)
	if err != nil {
		return err
	}

	for _, target := range wincredTargetIDs {
		targetUTF16, err := syscall.UTF16PtrFromString(target)
		if err != nil {
			return err
		}
		wc := winCredentialW{
			Type:               credTypeGeneric,
			TargetName:         targetUTF16,
			CredentialBlobSize: uint32(len(blob)),
			CredentialBlob:     &blob[0],
			Persist:            credPersistLocalMachine,
			UserName:           userUTF16,
		}
		ok, _, callErr := procCredWriteW.Call(uintptr(unsafe.Pointer(&wc)), 0)
		if ok == 0 {
			return fmt.Errorf("CredWriteW(%s) thất bại: %w", target, callErr)
		}
	}

	// Read-back verification across BOTH primary and legacy generic targets
	for _, target := range wincredTargetIDs {
		readBack, err := readWinCredBlob(target)
		if err != nil {
			return fmt.Errorf("kiểm tra đọc lại WinCred(%s) thất bại: %w", target, err)
		}
		var verify wincredPayload
		if err := json.Unmarshal(readBack, &verify); err != nil {
			return fmt.Errorf("dữ liệu đọc lại WinCred(%s) lỗi JSON: %w", target, err)
		}
		if !strings.EqualFold(verify.IDTokenEmail, email) || verify.Token.AccessToken != accessTok {
			return fmt.Errorf("đối chiếu WinCred(%s) không khớp cho %s", target, email)
		}
	}

	// Future-proof slottedTokenStorage mirror: if Antigravity has already created the "antigravity-unified" WinCred slot
	// on this host, keep it synchronized with the active consumer credential without creating premature unified slots on legacy setups.
	for _, optTarget := range optionalUnifiedTargetIDs {
		if existing, rErr := readWinCredBlob(optTarget); rErr == nil && len(existing) > 0 {
			if targetUTF16, uErr := syscall.UTF16PtrFromString(optTarget); uErr == nil {
				wc := winCredentialW{
					Type:               credTypeGeneric,
					TargetName:         targetUTF16,
					CredentialBlobSize: uint32(len(blob)),
					CredentialBlob:     &blob[0],
					Persist:            credPersistLocalMachine,
					UserName:           userUTF16,
				}
				_, _, _ = procCredWriteW.Call(uintptr(unsafe.Pointer(&wc)), 0)
			}
		}
	}

	// Best-effort sync to standalone / CLI token files so compositeTokenStorage fallback matches WinCred
	if home, hErr := os.UserHomeDir(); hErr == nil && home != "" {
		fallbackPayload := map[string]any{
			"access_token":                       accessTok,
			"refresh_token":                      refreshTok,
			"token_type":                         "Bearer",
			"expiry":                             expStr,
			"auth_method":                        "consumer",
			"id_token_email":                     email,
			"email":                              email,
			"writer_id":                          p.WriterID,
			"aicode_scope_sign_out_attempted_at": p.AICodeScopeSignOutAttemptedAt,
			"token":                              p.Token,
		}
		syncStandaloneTokenFiles(home, fallbackPayload)
	}

	return nil
}

func syncStandaloneTokenFiles(home string, fallbackPayload map[string]any) {
	home = strings.TrimSpace(home)
	if home == "" || fallbackPayload == nil {
		return
	}
	geminiRoot := filepath.Join(home, ".gemini")
	if st, sErr := os.Stat(geminiRoot); sErr == nil && st.IsDir() {
		_ = writeJSONAtomicFile(filepath.Join(geminiRoot, "jetski-standalone-oauth-token"), fallbackPayload)
		unifiedTokPath := filepath.Join(geminiRoot, "jetski-standalone-oauth-token-unified")
		if stUnified, uErr := os.Stat(unifiedTokPath); uErr == nil && !stUnified.IsDir() {
			_ = writeJSONAtomicFile(unifiedTokPath, fallbackPayload)
		}
	}
	for _, dir := range []string{
		filepath.Join(geminiRoot, "antigravity-cli"),
		filepath.Join(geminiRoot, "jetski"),
	} {
		if st, sErr := os.Stat(dir); sErr == nil && st.IsDir() {
			_ = writeJSONAtomicFile(filepath.Join(dir, "antigravity-oauth-token"), fallbackPayload)
		}
	}
}

func readWinCredBlob(target string) ([]byte, error) {
	targetUTF16, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return nil, err
	}
	var credPtr *winCredentialW
	ok, _, callErr := procCredReadW.Call(
		uintptr(unsafe.Pointer(targetUTF16)),
		uintptr(credTypeGeneric),
		0,
		uintptr(unsafe.Pointer(&credPtr)),
	)
	if ok == 0 || credPtr == nil {
		return nil, fmt.Errorf("CredReadW(%s): %w", target, callErr)
	}
	defer procCredFree.Call(uintptr(unsafe.Pointer(credPtr)))

	if credPtr.CredentialBlob == nil || credPtr.CredentialBlobSize == 0 {
		return nil, fmt.Errorf("CredReadW(%s): empty blob", target)
	}
	raw := unsafe.Slice(credPtr.CredentialBlob, credPtr.CredentialBlobSize)
	out := make([]byte, len(raw))
	copy(out, raw)
	return out, nil
}

// DefaultReadWinCredAccessToken reads the currently stored OAuth access_token from WinCred gemini:antigravity (or gemini:antigravity-unified fallback).
func DefaultReadWinCredAccessToken() string {
	for _, target := range append(append([]string(nil), wincredTargetIDs...), optionalUnifiedTargetIDs...) {
		raw, err := readWinCredBlob(target)
		if err != nil {
			continue
		}
		var parsed wincredPayload
		if json.Unmarshal(raw, &parsed) == nil && strings.TrimSpace(parsed.Token.AccessToken) != "" {
			return strings.TrimSpace(parsed.Token.AccessToken)
		}
	}
	return ""
}

// DefaultReadWinCredEmail reads the currently stored account email (id_token_email / email) from WinCred gemini:antigravity
// (or gemini:antigravity-unified fallback), remaining invariant even when background RefreshQuotas rotates access_token in accounts_store.
func DefaultReadWinCredEmail() string {
	for _, target := range append(append([]string(nil), wincredTargetIDs...), optionalUnifiedTargetIDs...) {
		raw, err := readWinCredBlob(target)
		if err != nil {
			continue
		}
		var parsed wincredPayload
		if json.Unmarshal(raw, &parsed) == nil {
			if em := strings.ToLower(strings.TrimSpace(parsed.IDTokenEmail)); em != "" {
				return em
			}
			if em := strings.ToLower(strings.TrimSpace(parsed.Email)); em != "" {
				return em
			}
		}
	}
	return ""
}

// WinCredLeaseState captures the currently stored WinCred account identity and OAuth token expiry without altering metadata.
type WinCredLeaseState struct {
	Email        string
	AccessToken  string
	RefreshToken string
	Expiry       time.Time
	WriterID     string
}

// DefaultReadWinCredState reads the active OAuth token state from WinCred gemini:antigravity (or unified fallback).
func DefaultReadWinCredState() (WinCredLeaseState, bool) {
	for _, target := range append(append([]string(nil), wincredTargetIDs...), optionalUnifiedTargetIDs...) {
		raw, err := readWinCredBlob(target)
		if err != nil || len(raw) == 0 {
			continue
		}
		var parsed wincredPayload
		if json.Unmarshal(raw, &parsed) != nil {
			continue
		}
		em := strings.ToLower(strings.TrimSpace(parsed.IDTokenEmail))
		if em == "" {
			em = strings.ToLower(strings.TrimSpace(parsed.Email))
		}
		accTok := strings.TrimSpace(parsed.Token.AccessToken)
		if accTok == "" {
			accTok = strings.TrimSpace(parsed.AccessToken)
		}
		refTok := strings.TrimSpace(parsed.Token.RefreshToken)
		if refTok == "" {
			refTok = strings.TrimSpace(parsed.RefreshToken)
		}
		expRaw := strings.TrimSpace(parsed.Token.Expiry)
		if expRaw == "" {
			expRaw = strings.TrimSpace(parsed.Expiry)
		}
		var exp time.Time
		if expRaw != "" {
			if t, pErr := time.Parse(time.RFC3339Nano, expRaw); pErr == nil {
				exp = t
			} else if t2, pErr2 := time.Parse(time.RFC3339, expRaw); pErr2 == nil {
				exp = t2
			}
		}
		if em != "" || accTok != "" {
			return WinCredLeaseState{
				Email:        em,
				AccessToken:  accTok,
				RefreshToken: refTok,
				Expiry:       exp,
				WriterID:     strings.TrimSpace(parsed.WriterID),
			}, true
		}
	}
	return WinCredLeaseState{}, false
}

// MutateSameAccountWinCredJSON updates ONLY token.access_token, token.expiry, token.expires_in (and top-level
// access_token/expiry mirrors if present) inside an existing WinCred JSON blob while preserving 100% of refresh_token
// and all metadata fields so language_server.exe's syncWithStoredTokenLocked takes the zero-interrupt UpdateSession path.
func MutateSameAccountWinCredJSON(raw []byte, expectedEmail string, newAccessToken string, newExpiry time.Time) ([]byte, error) {
	wantEmail := strings.ToLower(strings.TrimSpace(expectedEmail))
	accTok := strings.TrimSpace(newAccessToken)
	if wantEmail == "" || accTok == "" || newExpiry.IsZero() {
		return nil, fmt.Errorf("invalid same-account WinCred lease mutation args for %q", wantEmail)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil || doc == nil {
		return nil, fmt.Errorf("parse existing WinCred JSON: %w", err)
	}
	gotEmail, _ := doc["id_token_email"].(string)
	if strings.TrimSpace(gotEmail) == "" {
		gotEmail, _ = doc["email"].(string)
	}
	if !strings.EqualFold(strings.TrimSpace(gotEmail), wantEmail) {
		return nil, fmt.Errorf("existing WinCred email %q does not match expected %q", gotEmail, wantEmail)
	}

	tokMap, ok := doc["token"].(map[string]any)
	if !ok || tokMap == nil {
		return nil, fmt.Errorf("existing WinCred JSON for %q missing nested token object", wantEmail)
	}
	rt, _ := tokMap["refresh_token"].(string)
	if strings.TrimSpace(rt) == "" {
		rt, _ = doc["refresh_token"].(string)
	}
	if strings.TrimSpace(rt) == "" {
		return nil, fmt.Errorf("existing WinCred JSON for %q missing refresh_token", wantEmail)
	}

	expStr := newExpiry.Format(time.RFC3339Nano)
	secs := int64(time.Until(newExpiry).Seconds())
	if secs < 60 {
		secs = 3599
	}
	tokMap["access_token"] = accTok
	tokMap["expiry"] = expStr
	tokMap["expires_in"] = secs
	doc["token"] = tokMap

	if _, hasTopAcc := doc["access_token"]; hasTopAcc {
		doc["access_token"] = accTok
	}
	if _, hasTopExp := doc["expiry"]; hasTopExp {
		doc["expiry"] = expStr
	}
	if existingTS, ok := doc["aicode_scope_sign_out_attempted_at"].(float64); !ok || int64(existingTS) <= 0 {
		doc["aicode_scope_sign_out_attempted_at"] = time.Now().Unix()
	}

	blob, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	if len(blob) > 2400 {
		delete(doc, "access_token")
		delete(doc, "expiry")
		blob, err = json.Marshal(doc)
		if err != nil {
			return nil, err
		}
	}
	if len(blob) > 2560 {
		return nil, fmt.Errorf("mutated WinCred lease blob exceeds 2560 bytes (%d)", len(blob))
	}
	return blob, nil
}

// DefaultExtendSameAccountWinCredLease updates ONLY access_token & expiry in-place on the currently stored WinCred account
// without changing refresh_token or metadata so HasAuthTokenRPC triggers (*AntigravityHubAuthProvider).UpdateSession (0 CancelAllActive).
func DefaultExtendSameAccountWinCredLease(email string, newAccessToken string, newExpiry time.Time) error {
	em := strings.ToLower(strings.TrimSpace(email))
	rawPrimary, err := readWinCredBlob(wincredTargetIDs[0])
	if err != nil {
		return err
	}
	blob, err := MutateSameAccountWinCredJSON(rawPrimary, em, newAccessToken, newExpiry)
	if err != nil {
		return err
	}
	userUTF16, err := syscall.UTF16PtrFromString(em)
	if err != nil {
		return err
	}
	for _, target := range wincredTargetIDs {
		targetUTF16, tErr := syscall.UTF16PtrFromString(target)
		if tErr != nil {
			return tErr
		}
		wc := winCredentialW{
			Type:               credTypeGeneric,
			TargetName:         targetUTF16,
			CredentialBlobSize: uint32(len(blob)),
			CredentialBlob:     &blob[0],
			Persist:            credPersistLocalMachine,
			UserName:           userUTF16,
		}
		if ok, _, callErr := procCredWriteW.Call(uintptr(unsafe.Pointer(&wc)), 0); ok == 0 {
			return fmt.Errorf("CredWriteW(%s) lease update failed: %w", target, callErr)
		}
	}
	for _, optTarget := range optionalUnifiedTargetIDs {
		if existing, rErr := readWinCredBlob(optTarget); rErr == nil && len(existing) > 0 {
			optBlob := blob
			if mutatedOpt, mErr := MutateSameAccountWinCredJSON(existing, em, newAccessToken, newExpiry); mErr == nil {
				optBlob = mutatedOpt
			}
			if targetUTF16, uErr := syscall.UTF16PtrFromString(optTarget); uErr == nil {
				wc := winCredentialW{
					Type:               credTypeGeneric,
					TargetName:         targetUTF16,
					CredentialBlobSize: uint32(len(optBlob)),
					CredentialBlob:     &optBlob[0],
					Persist:            credPersistLocalMachine,
					UserName:           userUTF16,
				}
				_, _, _ = procCredWriteW.Call(uintptr(unsafe.Pointer(&wc)), 0)
			}
		}
	}
	if home, hErr := os.UserHomeDir(); hErr == nil && home != "" {
		var doc map[string]any
		if json.Unmarshal(blob, &doc) == nil && doc != nil {
			syncStandaloneTokenFiles(home, doc)
		}
	}
	return nil
}

// DefaultSyncSameAccountSessionLanguageServer invokes ONLY HasAuthTokenRPC across live language_server hubs so
// syncWithStoredTokenLocked executes (*AntigravityHubAuthProvider).UpdateSession in-place without notifySessionReplaced.
func DefaultSyncSameAccountSessionLanguageServer(ctx context.Context) int {
	hubs := idlegate.ParseLiveDaemonHubs(idlegate.DefaultDaemonDir(), idlegate.IsLanguageServerProcessAlive)
	synced := 0
	for _, hub := range hubs {
		hCtx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
		_, err := idlegate.HasAuthTokenRPC(hCtx, hub.BaseURL(), hub.CSRFToken)
		cancel()
		if err == nil {
			synced++
		}
	}
	if synced > 0 {
		// AuthClient.updateSessionLocked calls UpdateEndpointURL() inside language_server.exe, resetting endpointURL!
		InvalidateBoundCloudCodeURLCache()
	}
	return synced
}

// DefaultReadWinCredWriterID reads the writer_id stamp from WinCred gemini:antigravity (or gemini:antigravity-unified fallback) so ReconcilePinnedAccount
// can distinguish AGY Auto Switcher writes ("agy-purego-*") from stale language_server onTokenRefreshed overwrites.
func DefaultReadWinCredWriterID() string {
	for _, target := range append(append([]string(nil), wincredTargetIDs...), optionalUnifiedTargetIDs...) {
		raw, err := readWinCredBlob(target)
		if err != nil {
			continue
		}
		var parsed wincredPayload
		if json.Unmarshal(raw, &parsed) == nil && strings.TrimSpace(parsed.WriterID) != "" {
			return strings.TrimSpace(parsed.WriterID)
		}
	}
	return ""
}

// DefaultPreSwapLogoutLanguageServer invokes AuthLogoutRPC on live language_server hubs immediately BEFORE writing
// new WinCred credentials so Server.cancelAndDrainPostAuthInit + stopRemoteControlConnectionAfterLogout + ClearCaches
// terminate the previous account's MendelStateCache/RefreshingTokenSource goroutines (preventing 55-minute onTokenRefreshed RAM hijacks)
// without stopping active Cascade agent trajectories.
func DefaultPreSwapLogoutLanguageServer(ctx context.Context) {
	hubs := idlegate.ParseLiveDaemonHubs(idlegate.DefaultDaemonDir(), idlegate.IsLanguageServerProcessAlive)
	for _, hub := range hubs {
		baseURL := hub.BaseURL()
		lCtx, cancel := context.WithTimeout(ctx, 900*time.Millisecond)
		_ = idlegate.AuthLogoutRPC(lCtx, baseURL, hub.CSRFToken)
		cancel()
	}
	InvalidateBoundCloudCodeURLCache()
	idlegate.InvalidateDefaultUserStatusSummaryCache()
}

// DefaultTryHotSwapLanguageServer attempts in-memory OAuth token synchronization via HasAuthToken + GetAuthStatus
// + GetCascadeModelConfigData on running language_server hubs after credentials are written to WinCred, preserving
// all active agents, subagents, background commands, and schedules without killing language_server. Returns swapped=false
// when the running process keeps its previous session email in RAM so the engine can cleanly fall back to recycle.
func DefaultTryHotSwapLanguageServer(ctx context.Context, targetEmail string) (string, bool, error) {
	daemonDir := idlegate.DefaultDaemonDir()
	hubs := idlegate.ParseLiveDaemonHubs(daemonDir, idlegate.IsLanguageServerProcessAlive)
	if len(hubs) == 0 {
		return "", false, nil
	}

	// Phase 1: Trigger external token hydration + auth status + model catalog reload ONCE per live hub
	// with dedicated per-RPC timeouts (previously all 4 RPCs shared a single 1200ms context, which expired
	// before QueryUserStatusRPC whenever cold CloudCode HTTPS round-trips took >1.2s after AuthLogout cache flush).
	syncHubOnce := func(hub idlegate.LanguageServerHub) {
		baseURL := hub.BaseURL()

		tCtx, cancelT := context.WithTimeout(ctx, 2000*time.Millisecond)
		_, _ = idlegate.HasAuthTokenRPC(tCtx, baseURL, hub.CSRFToken)
		cancelT()

		aCtx, cancelA := context.WithTimeout(ctx, 4000*time.Millisecond)
		_ = idlegate.GetAuthStatusRPC(aCtx, baseURL, hub.CSRFToken)
		cancelA()

		mCtx, cancelM := context.WithTimeout(ctx, 3500*time.Millisecond)
		_ = idlegate.RefreshModelConfigDataRPC(mCtx, baseURL, hub.CSRFToken)
		cancelM()
	}

	for _, hub := range hubs {
		syncHubOnce(hub)
	}
	// AuthClient.hydrateStoredToken calls UpdateEndpointURL() inside language_server.exe, resetting endpointURL!
	InvalidateBoundCloudCodeURLCache()
	idlegate.InvalidateDefaultUserStatusSummaryCache()

	// Phase 2: Poll QueryUserStatusRPC with its own clean timeout up to 8.5s total before ever falling back to KILL_LS.
	deadline := time.Now().Add(8500 * time.Millisecond)
	reSynced := false
	for time.Now().Before(deadline) {
		allMatched := true
		matchedEmail := ""
		matchedCount := 0
		aliveChecked := 0
		for _, hub := range hubs {
			if !idlegate.IsLanguageServerProcessAlive(hub.PID) {
				continue
			}
			aliveChecked++
			baseURL := hub.BaseURL()
			qCtx, cancelQ := context.WithTimeout(ctx, 2500*time.Millisecond)
			em, err := idlegate.QueryUserStatusRPC(qCtx, baseURL, hub.CSRFToken)
			cancelQ()
			if err != nil || !strings.EqualFold(strings.TrimSpace(em), strings.TrimSpace(targetEmail)) {
				allMatched = false
				if !reSynced {
					reSynced = true
					syncHubOnce(hub)
					InvalidateBoundCloudCodeURLCache()
				}
				continue
			}
			matchedEmail = strings.TrimSpace(em)
			matchedCount++
		}
		if aliveChecked > 0 && allMatched && matchedCount > 0 && matchedEmail != "" {
			return matchedEmail, true, nil
		}
		select {
		case <-ctx.Done():
			return "", false, ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
	return "", false, nil
}

// DefaultBindCloudCodeURLAcrossHubs dynamically binds SetCloudCodeURLRPC across all live language_server hubs
// using a long 10m TTL per PID+URL (continuously refreshed by real ccpaproxy loopback traffic and explicitly
// invalidated on any AuthClient / GetAuthStatus / UpdateSession endpoint reset) so SetCloudCodeURLRPC never
// triggers redundant CodeAssistClient.resetCaches -> Cache.Clear() / clearModelCatalog wipes mid-session.
const hubBoundURLCacheTTL = 10 * time.Minute

type hubBoundEntry struct {
	url     string
	boundAt time.Time
}

var (
	liveHubBoundMu   sync.Mutex
	liveHubBoundURLs = map[uint32]hubBoundEntry{}
)

// InvalidateBoundCloudCodeURLCache clears the per-PID SetCloudCodeURL cache whenever language_server.exe executes
// an internal AuthClient hydration or session update that resets AntigravityHubAuthProvider.endpointURL to Google default.
func InvalidateBoundCloudCodeURLCache() {
	liveHubBoundMu.Lock()
	clear(liveHubBoundURLs)
	liveHubBoundMu.Unlock()
}

// TouchBoundCloudCodeURLCache refreshes boundAt for all live hub PIDs already bound to cloudCodeURL whenever
// real loopback traffic arrives on ccpaproxy (proving language_server.exe's endpointURL still points to the proxy).
func TouchBoundCloudCodeURLCache(cloudCodeURL string) {
	target := strings.TrimRight(strings.TrimSpace(cloudCodeURL), "/")
	if target == "" {
		return
	}
	now := time.Now()
	liveHubBoundMu.Lock()
	for pid, entry := range liveHubBoundURLs {
		if entry.url == target {
			entry.boundAt = now
			liveHubBoundURLs[pid] = entry
		}
	}
	liveHubBoundMu.Unlock()
}

// DefaultForceBindCloudCodeURLAcrossHubs clears any cached per-PID binding state and unconditionally pushes
// SetCloudCodeURLRPC across all live language_server hubs.
func DefaultForceBindCloudCodeURLAcrossHubs(ctx context.Context, cloudCodeURL string) ([]uint32, error) {
	InvalidateBoundCloudCodeURLCache()
	return DefaultBindCloudCodeURLAcrossHubs(ctx, cloudCodeURL)
}

func DefaultBindCloudCodeURLAcrossHubs(ctx context.Context, cloudCodeURL string) ([]uint32, error) {
	daemonDir := idlegate.DefaultDaemonDir()
	hubs := idlegate.ParseLiveDaemonHubs(daemonDir, idlegate.IsLanguageServerProcessAlive)
	if len(hubs) == 0 {
		return nil, nil
	}
	target := strings.TrimRight(strings.TrimSpace(cloudCodeURL), "/")
	livePIDs := make(map[uint32]bool, len(hubs))
	for _, h := range hubs {
		livePIDs[h.PID] = true
	}

	liveHubBoundMu.Lock()
	for pid := range liveHubBoundURLs {
		if !livePIDs[pid] {
			delete(liveHubBoundURLs, pid)
		}
	}
	liveHubBoundMu.Unlock()

	now := time.Now()
	var bound []uint32
	var lastErr error
	for _, hub := range hubs {
		liveHubBoundMu.Lock()
		prev, hasPrev := liveHubBoundURLs[hub.PID]
		already := hasPrev && prev.url == target && now.Sub(prev.boundAt) < hubBoundURLCacheTTL
		liveHubBoundMu.Unlock()
		if already {
			bound = append(bound, hub.PID)
			continue
		}
		baseURL := hub.BaseURL()
		bCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
		err := idlegate.SetCloudCodeURLRPC(bCtx, baseURL, hub.CSRFToken, target)
		cancel()
		if err != nil {
			lastErr = err
			continue
		}
		liveHubBoundMu.Lock()
		liveHubBoundURLs[hub.PID] = hubBoundEntry{url: target, boundAt: time.Now()}
		liveHubBoundMu.Unlock()
		bound = append(bound, hub.PID)
	}
	return bound, lastErr
}

// DefaultRefreshModelCatalogAcrossHubs triggers GetCascadeModelConfigData across live language_server hubs
// so CodeAssistClient reloads served model quota fractions through the per-step proxy without touching AuthClient.
func DefaultRefreshModelCatalogAcrossHubs(ctx context.Context) {
	hubs := idlegate.ParseLiveDaemonHubs(idlegate.DefaultDaemonDir(), idlegate.IsLanguageServerProcessAlive)
	for _, hub := range hubs {
		mCtx, cancel := context.WithTimeout(ctx, 3000*time.Millisecond)
		_ = idlegate.RefreshModelConfigDataRPC(mCtx, hub.BaseURL(), hub.CSRFToken)
		cancel()
	}
}

// DefaultCheckHubsAuthValid reports whether all live language_server hubs currently hold valid AuthClient state.
// Because GetAuthStatus triggers AuthClient.evaluateCurrentAuthWithCause -> AntigravityHubAuthProvider.UpdateEndpointURL()
// inside language_server.exe (resetting endpointURL to Google default), we always invalidate the bound-URL cache immediately afterward.
func DefaultCheckHubsAuthValid(ctx context.Context) (bool, int) {
	hubs := idlegate.ParseLiveDaemonHubs(idlegate.DefaultDaemonDir(), idlegate.IsLanguageServerProcessAlive)
	if len(hubs) == 0 {
		return true, 0
	}
	defer InvalidateBoundCloudCodeURLCache()
	checked := 0
	for _, hub := range hubs {
		qCtx, cancel := context.WithTimeout(ctx, 1800*time.Millisecond)
		valid, err := idlegate.QueryAuthValidStatusRPC(qCtx, hub.BaseURL(), hub.CSRFToken)
		cancel()
		if err != nil {
			continue
		}
		checked++
		if !valid {
			return false, checked
		}
	}
	return true, checked
}

// DefaultRecycleLanguageServer terminates running language_server.exe instances cleanly and verifies targetEmail in RAM.
func DefaultRecycleLanguageServer(ctx context.Context, targetEmail string) (string, error) {
	return DefaultRecycleLanguageServerWithReassert(ctx, targetEmail, nil)
}

// DefaultRecycleLanguageServerWithReassert terminates running language_server.exe instances WITHOUT calling AuthLogoutRPC
// (which would erase the newly written WinCred entry), waits synchronously via WaitForSingleObject until old PIDs exit,
// sweeps dead hub/ls descriptors, re-asserts WinCred to defeat any shutdown token flush, and verifies targetEmail in RAM
// with automatic self-healing retry if Antigravity spawned a hub in a race window.
func DefaultRecycleLanguageServerWithReassert(ctx context.Context, targetEmail string, reassert func() error) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	InvalidateBoundCloudCodeURLCache()
	idlegate.InvalidateDefaultUserStatusSummaryCache()
	desktopAlive, _ := idlegate.HasAntigravityDesktopRunning()
	daemonDir := idlegate.DefaultDaemonDir()

	lsPIDs, _ := idlegate.FindLanguageServerPIDs()
	excludedPIDs := map[uint32]bool{}
	for _, pid := range lsPIDs {
		excludedPIDs[pid] = true
		_ = terminateAndWaitProcessWin32(pid, 3000)
	}

	sweepDeadDaemonDescriptors(daemonDir, excludedPIDs)

	// Re-assert target credentials right after all old language_server processes exit so any dying flush is overwritten.
	if reassert != nil {
		if err := reassert(); err != nil {
			return "", err
		}
	}

	if !desktopAlive && len(lsPIDs) == 0 {
		return targetEmail, nil
	}

	waitCtx, cancel := context.WithTimeout(ctx, 28*time.Second)
	defer cancel()

	_, verifiedEmail, err := idlegate.WaitForAccountEmailAcrossHubsExcluding(
		waitCtx,
		daemonDir,
		idlegate.IsLanguageServerProcessAlive,
		excludedPIDs,
		targetEmail,
		350*time.Millisecond,
		func(staleHub idlegate.LanguageServerHub, _ string) {
			if reassert != nil {
				_ = reassert()
			}
			excludedPIDs[staleHub.PID] = true
			_ = terminateAndWaitProcessWin32(staleHub.PID, 2500)
			sweepDeadDaemonDescriptors(daemonDir, excludedPIDs)
			if reassert != nil {
				_ = reassert()
			}
		},
	)
	if err != nil {
		return "", fmt.Errorf("xác thực tài khoản mới trên RAM thất bại: %w", err)
	}
	return verifiedEmail, nil
}

func sweepDeadDaemonDescriptors(daemonDir string, deadPIDs map[uint32]bool) {
	if strings.TrimSpace(daemonDir) == "" {
		return
	}
	entries, err := os.ReadDir(daemonDir)
	if err != nil {
		return
	}
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		name := strings.ToLower(ent.Name())
		if (!strings.HasPrefix(name, "hub_") && !strings.HasPrefix(name, "ls_")) || !strings.HasSuffix(name, ".json") {
			continue
		}
		full := filepath.Join(daemonDir, ent.Name())
		raw, rErr := os.ReadFile(full)
		if rErr != nil {
			continue
		}
		var hdr struct {
			PID uint32 `json:"pid"`
		}
		if json.Unmarshal(raw, &hdr) != nil {
			continue
		}
		if hdr.PID == 0 || deadPIDs[hdr.PID] || !idlegate.IsLanguageServerProcessAlive(hdr.PID) {
			_ = os.Remove(full)
		}
	}
}

func terminateAndWaitProcessWin32(pid uint32, waitMs uint32) error {
	if pid == 0 {
		return nil
	}
	h, _, callErr := procOpenProcess.Call(uintptr(processTerminate|processSynchronize), 0, uintptr(pid))
	hasSync := true
	if h == 0 {
		hasSync = false
		h, _, callErr = procOpenProcess.Call(uintptr(processTerminate), 0, uintptr(pid))
		if h == 0 {
			return callErr
		}
	}
	defer procCloseHandle.Call(h)

	ok, _, termErr := procTerminate.Call(h, 1)
	if ok == 0 {
		return termErr
	}
	if hasSync && waitMs > 0 {
		_, _, _ = procWaitForSingleObject.Call(h, uintptr(waitMs))
	}
	return nil
}
