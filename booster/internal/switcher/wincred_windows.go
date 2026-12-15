//go:build windows

package switcher

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
	Token        wincredNestedToken `json:"token"`
	AccessToken  string             `json:"access_token,omitempty"`
	RefreshToken string             `json:"refresh_token,omitempty"`
	TokenType    string             `json:"token_type,omitempty"`
	Expiry       string             `json:"expiry,omitempty"`
	AuthMethod   string             `json:"auth_method"`
	IDTokenEmail string             `json:"id_token_email"`
	Email        string             `json:"email,omitempty"`
	ProjectID    string             `json:"project_id,omitempty"`
	WriterID     string             `json:"writer_id"`
}

// DefaultWriteCompositeCredentials writes the target account's OAuth credentials into both Windows Credential Manager
// targets ("gemini:antigravity" and "LegacyGeneric:target=gemini:antigravity") using Antigravity's native consumer
// schema, verifies read-back integrity across both targets, and syncs CLI/jetski fallback token files if present.
func DefaultWriteCompositeCredentials(cred vault.StoredCredential) error {
	email := strings.ToLower(strings.TrimSpace(cred.Email))
	if email == "" || strings.TrimSpace(cred.RefreshToken) == "" || strings.TrimSpace(cred.AccessToken) == "" {
		return fmt.Errorf("thông tin xác thực của %s chưa đầy đủ", email)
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

	p := wincredPayload{
		Token: wincredNestedToken{
			AccessToken:  accessTok,
			TokenType:    "Bearer",
			RefreshToken: refreshTok,
			Expiry:       expStr,
			ExpiresIn:    secs,
		},
		AccessToken:  accessTok,
		RefreshToken: refreshTok,
		TokenType:    "Bearer",
		Expiry:       expStr,
		AuthMethod:   "consumer",
		IDTokenEmail: email,
		Email:        email,
		WriterID:     fmt.Sprintf("agy-purego-%d", time.Now().UnixNano()),
	}

	blob, err := json.Marshal(p)
	if err != nil {
		return err
	}
	if len(blob) > 2400 {
		// Compact fallback so unusually long tokens stay safely below Win32 CredWriteW's 2560-byte limit.
		p.AccessToken = ""
		p.RefreshToken = ""
		p.TokenType = ""
		p.Expiry = ""
		blob, err = json.Marshal(p)
		if err != nil {
			return err
		}
	}
	if len(blob) > 2560 {
		return fmt.Errorf("credential blob vượt giới hạn WinCred (%d > 2560 bytes)", len(blob))
	}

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
			"access_token":   accessTok,
			"refresh_token":  refreshTok,
			"token_type":     "Bearer",
			"expiry":         expStr,
			"auth_method":    "consumer",
			"id_token_email": email,
			"email":          email,
			"writer_id":      p.WriterID,
			"token":          p.Token,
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
