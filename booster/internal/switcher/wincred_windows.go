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
	advapi32         = system32LazyDLL("advapi32.dll")
	procCredWriteW   = advapi32.NewProc("CredWriteW")
	procCredReadW    = advapi32.NewProc("CredReadW")
	procCredFree     = advapi32.NewProc("CredFree")
	kernel32Sw       = system32LazyDLL("kernel32.dll")
	procOpenProcess  = kernel32Sw.NewProc("OpenProcess")
	procTerminate    = kernel32Sw.NewProc("TerminateProcess")
	procCloseHandle  = kernel32Sw.NewProc("CloseHandle")
	wincredTargetIDs = []string{
		"gemini:antigravity",
		"LegacyGeneric:target=gemini:antigravity",
	}
)

func system32LazyDLL(name string) *syscall.LazyDLL {
	root := strings.TrimSpace(os.Getenv("SystemRoot"))
	if root == "" {
		root = `C:\Windows`
	}
	return syscall.NewLazyDLL(filepath.Join(root, "System32", name))
}

type wincredPayload struct {
	Token struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		RefreshToken string `json:"refresh_token"`
		Expiry       string `json:"expiry"`
		ExpiresIn    int64  `json:"expires_in"`
	} `json:"token"`
	AuthMethod   string `json:"auth_method"`
	IDTokenEmail string `json:"id_token_email"`
	WriterID     string `json:"writer_id"`
}

// DefaultWriteCompositeCredentials writes the target account's OAuth credentials into both Windows Credential Manager
// targets ("gemini:antigravity" and "LegacyGeneric:target=gemini:antigravity"), verifies read-back integrity,
// and updates the Antigravity CLI fallback token file if present.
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

	var p wincredPayload
	p.Token.AccessToken = strings.TrimSpace(cred.AccessToken)
	p.Token.TokenType = "Bearer"
	p.Token.RefreshToken = strings.TrimSpace(cred.RefreshToken)
	p.Token.Expiry = exp.Format(time.RFC3339Nano)
	p.Token.ExpiresIn = secs
	p.AuthMethod = "oauth"
	p.IDTokenEmail = email
	p.WriterID = "agy-pure-go"

	blob, err := json.Marshal(p)
	if err != nil {
		return err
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

	// Read-back verification on primary target
	readBack, err := readWinCredBlob(wincredTargetIDs[0])
	if err != nil {
		return fmt.Errorf("kiểm tra đọc lại WinCred thất bại: %w", err)
	}
	var verify wincredPayload
	if err := json.Unmarshal(readBack, &verify); err != nil {
		return fmt.Errorf("dữ liệu đọc lại WinCred lỗi JSON: %w", err)
	}
	if !strings.EqualFold(verify.IDTokenEmail, email) || verify.Token.AccessToken != p.Token.AccessToken {
		return fmt.Errorf("đối chiếu WinCred không khớp cho %s", email)
	}

	// Best-effort sync to ~/.gemini/antigravity-cli/antigravity-oauth-token if directory exists
	if home, hErr := os.UserHomeDir(); hErr == nil && home != "" {
		cliDir := filepath.Join(home, ".gemini", "antigravity-cli")
		if st, sErr := os.Stat(cliDir); sErr == nil && st.IsDir() {
			cliPayload := map[string]any{
				"access_token":   p.Token.AccessToken,
				"refresh_token":  p.Token.RefreshToken,
				"token_type":     "Bearer",
				"expiry":         p.Token.Expiry,
				"auth_method":    "oauth",
				"id_token_email": email,
				"project_id":     cred.ProjectID,
				"token":          p.Token,
			}
			_ = writeJSONAtomicFile(filepath.Join(cliDir, "antigravity-oauth-token"), cliPayload)
		}
	}

	return nil
}

func readWinCredBlob(target string) ([]byte, error) {
	targetUTF16, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return nil, err
	}
	var credPtr uintptr
	ok, _, callErr := procCredReadW.Call(
		uintptr(unsafe.Pointer(targetUTF16)),
		uintptr(credTypeGeneric),
		0,
		uintptr(unsafe.Pointer(&credPtr)),
	)
	if ok == 0 || credPtr == 0 {
		return nil, fmt.Errorf("CredReadW(%s): %w", target, callErr)
	}
	defer procCredFree.Call(credPtr)

	wc := (*winCredentialW)(unsafe.Pointer(credPtr))
	if wc.CredentialBlob == nil || wc.CredentialBlobSize == 0 {
		return nil, fmt.Errorf("CredReadW(%s): empty blob", target)
	}
	raw := unsafe.Slice(wc.CredentialBlob, wc.CredentialBlobSize)
	out := make([]byte, len(raw))
	copy(out, raw)
	return out, nil
}

// DefaultRecycleLanguageServer logs out old auth state best-effort, terminates running language_server.exe
// instances without touching Antigravity.exe, cleans stale daemon hub descriptors, and waits until the
// respawned language_server reports targetEmail in RAM.
func DefaultRecycleLanguageServer(ctx context.Context, targetEmail string) (string, error) {
	desktopAlive, _ := idlegate.HasProcessRunning("Antigravity.exe")
	daemonDir := idlegate.DefaultDaemonDir()

	// 1. Best-effort Connect-RPC AuthLogout on live hubs before terminating language_server
	hubs := idlegate.ParseLiveDaemonHubs(daemonDir, idlegate.IsProcessAlive)
	for _, h := range hubs {
		logoutCtx, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
		_ = idlegate.AuthLogoutRPC(logoutCtx, fmt.Sprintf("http://127.0.0.1:%d", h.HTTPPort), h.CSRFToken)
		cancel()
	}

	// 2. Terminate only language_server*.exe processes
	lsPIDs, _ := idlegate.FindLanguageServerPIDs()
	killedPIDs := map[uint32]bool{}
	for _, pid := range lsPIDs {
		if terminateProcessWin32(pid) == nil {
			killedPIDs[pid] = true
		}
	}

	// Remove daemon hub descriptors belonging to terminated language_server PIDs
	if daemonDir != "" && len(killedPIDs) > 0 {
		if entries, err := os.ReadDir(daemonDir); err == nil {
			for _, ent := range entries {
				name := strings.ToLower(ent.Name())
				if !strings.HasPrefix(name, "hub_") || !strings.HasSuffix(name, ".json") {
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
				if json.Unmarshal(raw, &hdr) == nil && killedPIDs[hdr.PID] {
					_ = os.Remove(full)
				}
			}
		}
	}

	if !desktopAlive && len(lsPIDs) == 0 {
		// Cold switch while Antigravity IDE is closed
		return targetEmail, nil
	}

	// 3. Poll Connect-RPC GetUserStatus across newly spawned hub(s) until RAM matches targetEmail
	waitCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	_, verifiedEmail, err := idlegate.WaitForAccountEmailAcrossHubs(waitCtx, daemonDir, idlegate.IsProcessAlive, targetEmail, 400*time.Millisecond)
	if err != nil {
		return "", fmt.Errorf("xác thực tài khoản mới trên RAM thất bại: %w", err)
	}
	return verifiedEmail, nil
}

func terminateProcessWin32(pid uint32) error {
	if pid == 0 {
		return nil
	}
	h, _, callErr := procOpenProcess.Call(uintptr(processTerminate), 0, uintptr(pid))
	if h == 0 {
		return callErr
	}
	defer procCloseHandle.Call(h)
	ok, _, termErr := procTerminate.Call(h, 1)
	if ok == 0 {
		return termErr
	}
	return nil
}
