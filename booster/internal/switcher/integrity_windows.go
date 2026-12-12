//go:build windows

package switcher

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	// IntegrityRIDMedium is Windows SECURITY_MANDATORY_MEDIUM_RID (0x2000).
	IntegrityRIDMedium = uint32(0x2000)
	// IntegrityRIDHigh is Windows SECURITY_MANDATORY_HIGH_RID (0x3000).
	IntegrityRIDHigh = uint32(0x3000)

	tokenAssignPrimaryAccessSw  = 0x0001
	tokenDuplicateAccessSw      = 0x0002
	tokenQueryAccessSw          = 0x0008
	tokenAdjustPrivilegesSw     = 0x0020
	tokenAdjustDefaultAccessSw  = 0x0080
	tokenAdjustSessionIDSw      = 0x0100
	tokenInfoClassUser           = 1
	tokenInfoClassElevationType  = 18
	tokenInfoClassElevation      = 20
	tokenInfoClassIntegrityLvl   = 25
	tokenInfoClassIsAppContainer = 29
	tokenElevationTypeFullSw     = 2
	tokenElevationTypeLimitedSw  = 3
	appmodelErrorNoPackageSw     = uint32(15700)

	securityImpersonationLvlSw = 2
	tokenTypePrimarySw         = 1
	sePrivilegeEnabledSw       = 0x00000002
	logonWithProfileSw         = 0x00000001
	createUnicodeEnvironmentSw = 0x00000400

	hkeyLocalMachineSw = uintptr(0x80000002)
	keyQueryValueSw    = 0x0001
	seeMaskNoCloseProc = 0x00000040
)

var (
	shell32Sw                      = system32LazyDLL("shell32.dll")
	procShellExecuteExWSw          = shell32Sw.NewProc("ShellExecuteExW")
	user32IntegritySw              = system32LazyDLL("user32.dll")
	procGetShellWindowSw           = user32IntegritySw.NewProc("GetShellWindow")
	procGetWindowThreadProcessIdSw = user32IntegritySw.NewProc("GetWindowThreadProcessId")
	userenvSw                      = system32LazyDLL("userenv.dll")
	procCreateEnvironmentBlockSw   = userenvSw.NewProc("CreateEnvironmentBlock")
	procDestroyEnvironmentBlockSw  = userenvSw.NewProc("DestroyEnvironmentBlock")

	procGetCurrentProcessSw        = kernel32Sw.NewProc("GetCurrentProcess")
	procGetCurrentProcessIdSw      = kernel32Sw.NewProc("GetCurrentProcessId")
	procProcessIdToSessionIdSw     = kernel32Sw.NewProc("ProcessIdToSessionId")
	procWTSGetActiveConsoleSessSw  = kernel32Sw.NewProc("WTSGetActiveConsoleSessionId")
	procGetPackageFullNameSw       = kernel32Sw.NewProc("GetPackageFullName")
	procOpenProcessTokenSw         = advapi32.NewProc("OpenProcessToken")
	procGetTokenInfoSw             = advapi32.NewProc("GetTokenInformation")
	procDuplicateTokenExSw         = advapi32.NewProc("DuplicateTokenEx")
	procCreateProcessWithTokenWSw  = advapi32.NewProc("CreateProcessWithTokenW")
	procEqualSidSw                 = advapi32.NewProc("EqualSid")
	procLookupPrivilegeValueWSw    = advapi32.NewProc("LookupPrivilegeValueW")
	procAdjustTokenPrivilegesSw    = advapi32.NewProc("AdjustTokenPrivileges")
	procRegOpenKeyExWSw            = advapi32.NewProc("RegOpenKeyExW")
	procRegQueryValueExWSw         = advapi32.NewProc("RegQueryValueExW")
	procRegCloseKeySw              = advapi32.NewProc("RegCloseKey")
)

type winSIDHeaderSw struct {
	Revision            byte
	SubAuthorityCount   byte
	IdentifierAuthority [6]byte
	SubAuthority        [16]uint32
}

type tokenMandatoryLabelWin32Sw struct {
	Sid        *winSIDHeaderSw
	Attributes uint32
}

type shellExecuteInfoWSw struct {
	CbSize       uint32
	FMask        uint32
	Hwnd         uintptr
	LpVerb       *uint16
	LpFile       *uint16
	LpParameters *uint16
	LpDirectory  *uint16
	NShow        int32
	HInstApp     uintptr
	LpIDList     uintptr
	LpClass      *uint16
	HkeyClass    uintptr
	DwHotKey     uint32
	HIconOrMon   uintptr
	HProcess     syscall.Handle
}

// IsTargetIDEProcessName reports whether exeName belongs to Antigravity IDE or its Language Server.
func IsTargetIDEProcessName(exeName string) bool {
	base := exeBaseName(exeName)
	return strings.EqualFold(base, "Antigravity.exe") ||
		strings.EqualFold(base, "language_server.exe") ||
		strings.EqualFold(base, "language_server_windows_x64.exe")
}

// ShouldRelaunchForUIPI decides whether the daemon should re-launch itself elevated via ShellExecuteExW("runas")
// so Windows UIPI never blocks UIAutomation dismissal or Language Server management against High-IL Antigravity.
func ShouldRelaunchForUIPI(selfRID uint32, targetRID uint32, silentAdminAvailable bool, alreadyRelaunched bool) bool {
	if alreadyRelaunched || selfRID == 0 || selfRID >= IntegrityRIDHigh {
		return false
	}
	if targetRID > selfRID {
		return true
	}
	return silentAdminAvailable
}

// BuildElevatedRelaunchArgs appends the one-shot --elevated-relaunch loop guard idempotently.
func BuildElevatedRelaunchArgs(rawArgs []string) []string {
	out := make([]string, 0, len(rawArgs)+1)
	hasFlag := false
	for _, a := range rawArgs {
		out = append(out, a)
		trim := strings.TrimSpace(a)
		if trim == "--elevated-relaunch" || trim == "-elevated-relaunch" || strings.HasPrefix(trim, "--elevated-relaunch=") || strings.HasPrefix(trim, "-elevated-relaunch=") {
			hasFlag = true
		}
	}
	if !hasFlag {
		out = append(out, "--elevated-relaunch")
	}
	return out
}

func queryTokenIntegrityRID(hToken uintptr) (uint32, error) {
	var needed uint32
	_, _, _ = procGetTokenInfoSw.Call(
		hToken,
		tokenInfoClassIntegrityLvl,
		0,
		0,
		uintptr(unsafe.Pointer(&needed)),
	)
	if needed == 0 || needed > 4096 {
		needed = 256
	}
	buf := make([]byte, needed)
	ok, _, callErr := procGetTokenInfoSw.Call(
		hToken,
		tokenInfoClassIntegrityLvl,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		uintptr(unsafe.Pointer(&needed)),
	)
	if ok == 0 {
		return 0, fmt.Errorf("GetTokenInformation(TokenIntegrityLevel): %w", callErr)
	}
	tml := (*tokenMandatoryLabelWin32Sw)(unsafe.Pointer(&buf[0]))
	if tml.Sid == nil || tml.Sid.SubAuthorityCount == 0 || tml.Sid.SubAuthorityCount > 16 {
		runtime.KeepAlive(buf)
		return 0, errors.New("invalid SID sub-authority count")
	}
	rid := tml.Sid.SubAuthority[tml.Sid.SubAuthorityCount-1]
	runtime.KeepAlive(buf)
	return rid, nil
}

// CurrentProcessIntegrityRID returns the Windows Mandatory Integrity RID (e.g. 0x2000 Medium, 0x3000 High) of this process.
func CurrentProcessIntegrityRID() uint32 {
	hProc, _, _ := procGetCurrentProcessSw.Call()
	if hProc == 0 {
		return 0
	}
	var hTok uintptr
	ok, _, _ := procOpenProcessTokenSw.Call(hProc, tokenQueryAccessSw, uintptr(unsafe.Pointer(&hTok)))
	if ok == 0 || hTok == 0 {
		return 0
	}
	defer procCloseHandle.Call(hTok)
	rid, err := queryTokenIntegrityRID(hTok)
	if err != nil {
		return 0
	}
	return rid
}

// ProcessIntegrityRID returns the Windows Mandatory Integrity RID of pid using PROCESS_QUERY_LIMITED_INFORMATION.
func ProcessIntegrityRID(pid uint32) (uint32, error) {
	if pid == 0 {
		return 0, errors.New("invalid pid 0")
	}
	hProc, _, openErr := procOpenProcess.Call(processQueryLimitedInfoSw, 0, uintptr(pid))
	if hProc == 0 {
		return 0, fmt.Errorf("OpenProcess(%d): %w", pid, openErr)
	}
	defer procCloseHandle.Call(hProc)

	var hTok uintptr
	ok, _, tokErr := procOpenProcessTokenSw.Call(hProc, tokenQueryAccessSw, uintptr(unsafe.Pointer(&hTok)))
	if ok == 0 || hTok == 0 {
		return 0, fmt.Errorf("OpenProcessToken(%d): %w", pid, tokErr)
	}
	defer procCloseHandle.Call(hTok)

	return queryTokenIntegrityRID(hTok)
}

// MaxRunningTargetIntegrityRID returns the highest Mandatory Integrity RID across any currently running
// Antigravity.exe or language_server*.exe process (or 0 if none are running).
func MaxRunningTargetIntegrityRID() uint32 {
	snap, _, _ := procCreateToolhelp32SnapshotSw.Call(uintptr(th32csSnapProcessSw), 0)
	if snap == ^uintptr(0) || snap == 0 {
		return 0
	}
	defer procCloseHandle.Call(snap)

	var entry onboardingProcessEntry32W
	entry.Size = uint32(unsafe.Sizeof(entry))
	ret, _, _ := procProcess32FirstWSw.Call(snap, uintptr(unsafe.Pointer(&entry)))
	if ret == 0 {
		return 0
	}

	var maxRID uint32
	for {
		exe := syscall.UTF16ToString(entry.ExeFile[:])
		if entry.ProcessID != 0 && IsTargetIDEProcessName(exe) {
			if rid, err := ProcessIntegrityRID(entry.ProcessID); err == nil && rid > maxRID {
				maxRID = rid
			}
		}
		entry.Size = uint32(unsafe.Sizeof(entry))
		more, _, _ := procProcess32NextWSw.Call(snap, uintptr(unsafe.Pointer(&entry)))
		if more == 0 {
			break
		}
	}
	return maxRID
}

func readHKLMSystemPolicyDWORD(valueName string) (uint32, bool) {
	subKeyPtr, err := syscall.UTF16PtrFromString(`SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System`)
	if err != nil {
		return 0, false
	}
	valPtr, err := syscall.UTF16PtrFromString(valueName)
	if err != nil {
		return 0, false
	}
	var hKey uintptr
	rc, _, _ := procRegOpenKeyExWSw.Call(
		hkeyLocalMachineSw,
		uintptr(unsafe.Pointer(subKeyPtr)),
		0,
		keyQueryValueSw,
		uintptr(unsafe.Pointer(&hKey)),
	)
	runtime.KeepAlive(subKeyPtr)
	if rc != 0 || hKey == 0 {
		return 0, false
	}
	defer procRegCloseKeySw.Call(hKey)

	var dataType uint32
	var val uint32
	dataLen := uint32(4)
	rc2, _, _ := procRegQueryValueExWSw.Call(
		hKey,
		uintptr(unsafe.Pointer(valPtr)),
		0,
		uintptr(unsafe.Pointer(&dataType)),
		uintptr(unsafe.Pointer(&val)),
		uintptr(unsafe.Pointer(&dataLen)),
	)
	runtime.KeepAlive(valPtr)
	if rc2 != 0 || dataType != 4 {
		return 0, false
	}
	return val, true
}

func needsExplorerBrokerForRunAs(tokenIsElevated bool, selfRID uint32) bool {
	return tokenIsElevated && selfRID > 0 && selfRID < IntegrityRIDHigh
}

func isCurrentTokenMarkedElevated() bool {
	hProc, _, _ := procGetCurrentProcessSw.Call()
	if hProc == 0 {
		return false
	}
	var hTok uintptr
	ok, _, _ := procOpenProcessTokenSw.Call(hProc, tokenQueryAccessSw, uintptr(unsafe.Pointer(&hTok)))
	if ok == 0 || hTok == 0 {
		return false
	}
	defer procCloseHandle.Call(hTok)

	var isElev uint32
	var retLen uint32
	ok2, _, _ := procGetTokenInfoSw.Call(
		hTok,
		tokenInfoClassElevation,
		uintptr(unsafe.Pointer(&isElev)),
		4,
		uintptr(unsafe.Pointer(&retLen)),
	)
	return ok2 != 0 && isElev != 0
}

// IsAdminSplitTokenWithSilentElevation reports true strictly when the current user owns a UAC linked
// administrative token (TokenElevationTypeLimited, or a launcher-lowered TokenElevationTypeFull at <High IL)
// AND Windows policy is configured to elevate without prompting (ConsentPromptBehaviorAdmin == 0),
// allowing 100% silent zero-dialog elevation at daemon startup.
func IsAdminSplitTokenWithSilentElevation() bool {
	hProc, _, _ := procGetCurrentProcessSw.Call()
	if hProc == 0 {
		return false
	}
	var hTok uintptr
	ok, _, _ := procOpenProcessTokenSw.Call(hProc, tokenQueryAccessSw, uintptr(unsafe.Pointer(&hTok)))
	if ok == 0 || hTok == 0 {
		return false
	}
	defer procCloseHandle.Call(hTok)

	var elevType uint32
	var retLen uint32
	ok2, _, _ := procGetTokenInfoSw.Call(
		hTok,
		tokenInfoClassElevationType,
		uintptr(unsafe.Pointer(&elevType)),
		4,
		uintptr(unsafe.Pointer(&retLen)),
	)
	if ok2 == 0 {
		return false
	}
	selfRID := CurrentProcessIntegrityRID()
	isAdminCandidate := elevType == tokenElevationTypeLimitedSw ||
		(elevType == tokenElevationTypeFullSw && selfRID > 0 && selfRID < IntegrityRIDHigh)
	if !isAdminCandidate {
		return false
	}
	consent, hasConsent := readHKLMSystemPolicyDWORD("ConsentPromptBehaviorAdmin")
	if !hasConsent || consent != 0 {
		return false
	}
	return true
}

func escapePowerShellSingleQuoted(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func isCurrentTokenMarkedElevatedForTest() bool {
	return isCurrentTokenMarkedElevated()
}

func invokeExplorerShellWindowsExecute(filePath string, paramStr string, workDir string, verb string, showCmd int) error {
	ps := fmt.Sprintf(
		"$ErrorActionPreference = 'Stop'\n"+
			"$t = [Type]::GetTypeFromCLSID([Guid]'9BA05972-F6A8-11CF-A442-00A0C90A8F39')\n"+
			"$sw = [Activator]::CreateInstance($t)\n"+
			"$app = $null\n"+
			"try {\n"+
			"    $hwnd = 0\n"+
			"    $desk = $sw.FindWindowSW(0, 0, 8, [ref]$hwnd, 1)\n"+
			"    if ($null -ne $desk -and $null -ne $desk.Document) { $app = $desk.Document.Application }\n"+
			"} catch {}\n"+
			"if ($null -eq $app) {\n"+
			"    foreach ($w in $sw) {\n"+
			"        try {\n"+
			"            if ($null -ne $w -and $null -ne $w.Document -and $null -ne $w.Document.Application) {\n"+
			"                $app = $w.Document.Application\n"+
			"                break\n"+
			"            }\n"+
			"        } catch {}\n"+
			"    }\n"+
			"}\n"+
			"if ($null -eq $app) { throw 'Desktop ShellWindow unavailable' }\n"+
			"$app.ShellExecute('%s', '%s', '%s', '%s', %d)\n"+
			"Write-Output 'BROKER_OK'\n",
		escapePowerShellSingleQuoted(filePath),
		escapePowerShellSingleQuoted(paramStr),
		escapePowerShellSingleQuoted(workDir),
		escapePowerShellSingleQuoted(verb),
		showCmd,
	)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, err := runHiddenDesktopPowerShellOutput(ctx, ps)
	if err != nil {
		return err
	}
	if !strings.Contains(out, "BROKER_OK") {
		return errors.New("explorer ShellWindows broker did not confirm launch")
	}
	return nil
}

func relaunchViaExplorerShellWindowsBroker(exePath string, paramStr string, workDir string) error {
	return invokeExplorerShellWindowsExecute(exePath, paramStr, workDir, "runas", 0)
}

func relaunchSelfElevatedWith(
	exePath string,
	args []string,
	workDir string,
	tokenIsElevated bool,
	selfRID uint32,
	brokerFn func(exePath, paramStr, workDir string) error,
	directRunAsFn func(exePath, paramStr, workDir string) error,
) error {
	if strings.TrimSpace(exePath) == "" {
		return errors.New("empty executable path")
	}
	var paramBuilder strings.Builder
	for i, a := range args {
		if i > 0 {
			paramBuilder.WriteByte(' ')
		}
		paramBuilder.WriteString(syscall.EscapeArg(a))
	}
	paramStr := paramBuilder.String()

	if needsExplorerBrokerForRunAs(tokenIsElevated, selfRID) {
		if brokerFn == nil {
			return errors.New("explorer ShellWindows elevation broker unavailable for hybrid token")
		}
		// Never fall through to direct ShellExecuteExW("runas") on a launcher-lowered hybrid token
		// (TokenIsElevated==1, RID<0x3000): direct "runas" skips AppInfo, spawns another 0x2000 child
		// with --elevated-relaunch, and falsely returns nil (killing the parent and poisoning retries).
		if bErr := brokerFn(exePath, paramStr, workDir); bErr != nil {
			return fmt.Errorf("explorer ShellWindows elevation broker: %w", bErr)
		}
		return nil
	}
	if directRunAsFn == nil {
		return errors.New("direct runas launcher unavailable")
	}
	return directRunAsFn(exePath, paramStr, workDir)
}

func directShellExecuteRunAs(exePath string, paramStr string, workDir string) error {
	verbPtr, err := syscall.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}
	filePtr, err := syscall.UTF16PtrFromString(exePath)
	if err != nil {
		return err
	}
	paramPtr, err := syscall.UTF16PtrFromString(paramStr)
	if err != nil {
		return err
	}
	var dirPtr *uint16
	if strings.TrimSpace(workDir) != "" {
		dirPtr, _ = syscall.UTF16PtrFromString(workDir)
	}

	var sei shellExecuteInfoWSw
	sei.CbSize = uint32(unsafe.Sizeof(sei))
	sei.FMask = seeMaskNoCloseProc
	sei.LpVerb = verbPtr
	sei.LpFile = filePtr
	sei.LpParameters = paramPtr
	sei.LpDirectory = dirPtr
	sei.NShow = syscall.SW_HIDE

	ok, _, callErr := procShellExecuteExWSw.Call(uintptr(unsafe.Pointer(&sei)))
	runtime.KeepAlive(verbPtr)
	runtime.KeepAlive(filePtr)
	runtime.KeepAlive(paramPtr)
	runtime.KeepAlive(dirPtr)
	if ok == 0 {
		return fmt.Errorf("ShellExecuteExW(runas): %w", callErr)
	}
	if sei.HProcess != 0 {
		_ = syscall.CloseHandle(sei.HProcess)
	}
	return nil
}

// RelaunchSelfElevated spawns an elevated ("runas") hidden instance of exePath in the current interactive session.
// When the caller holds a launcher-lowered hybrid token (TokenIsElevated==1 but Mandatory Integrity RID < 0x3000,
// such as processes spawned by cua-driver launch_app), direct ShellExecuteExW("runas") would skip UAC AppInfo and
// keep Medium IL 0x2000; in that case it brokers "runas" through Session 1 explorer.exe (CLSID_ShellWindows)
// so Windows AppInfo mints a true High-IL (0x3000) token, and returns an error if the broker is unreachable
// so the caller stays alive instead of poisoning --elevated-relaunch on a 0x2000 child.
func RelaunchSelfElevated(exePath string, args []string, workDir string) error {
	return relaunchSelfElevatedWith(
		exePath,
		args,
		workDir,
		isCurrentTokenMarkedElevated(),
		CurrentProcessIntegrityRID(),
		relaunchViaExplorerShellWindowsBroker,
		directShellExecuteRunAs,
	)
}

// ValidateMediumIntegrityURL validates that rawURL is a safe, well-formed http/https URL free of
// raw whitespace, quotes, or control characters before passing it to any desktop browser opener.
func ValidateMediumIntegrityURL(rawURL string) (string, error) {
	u := strings.TrimSpace(rawURL)
	if u == "" || strings.ContainsAny(u, " \t\r\n\"\x00") {
		return "", errors.New("invalid or unsafe target URL")
	}
	parsed, err := url.Parse(u)
	if err != nil {
		return "", err
	}
	scheme := strings.ToLower(parsed.Scheme)
	if (scheme != "http" && scheme != "https") || strings.TrimSpace(parsed.Host) == "" {
		return "", fmt.Errorf("unsupported URL scheme or empty host: %q", parsed.Scheme)
	}
	return u, nil
}

func needsMediumDeElevation(selfRID uint32, tokenIsElevated bool) bool {
	if tokenIsElevated {
		return true
	}
	return selfRID > IntegrityRIDMedium
}

func startMediumIntegrityProcessWith(
	exePath string,
	args []string,
	workDir string,
	selfRID uint32,
	tokenIsElevated bool,
	tokenStartFn func(exePath string, args []string, workDir string) (uint32, error),
	shellBrokerFn func(exePath string, args []string, workDir string) error,
	directStartFn func(exePath string, args []string, workDir string) (uint32, error),
) (uint32, error) {
	exe := strings.TrimSpace(exePath)
	if exe == "" {
		return 0, errors.New("empty executable path")
	}
	if !needsMediumDeElevation(selfRID, tokenIsElevated) {
		if directStartFn == nil {
			return 0, errors.New("direct process starter unavailable")
		}
		return directStartFn(exe, args, workDir)
	}

	var tokenErr, brokerErr error
	if tokenStartFn != nil {
		pid, err := tokenStartFn(exe, args, workDir)
		if err == nil {
			return pid, nil
		}
		tokenErr = err
	} else {
		tokenErr = errors.New("medium token starter unavailable")
	}

	if shellBrokerFn != nil {
		if err := shellBrokerFn(exe, args, workDir); err == nil {
			return 0, nil
		} else {
			brokerErr = err
		}
	} else {
		brokerErr = errors.New("explorer ShellWindows open broker unavailable")
	}

	return 0, fmt.Errorf("failed to launch Medium-IL user process (token=%v; shell_broker=%v)", tokenErr, brokerErr)
}

type winLUIDSw struct {
	LowPart  uint32
	HighPart int32
}

type tokenPrivilegesOneSw struct {
	PrivilegeCount uint32
	Luid           winLUIDSw
	Attributes     uint32
}

func enableCurrentProcessPrivileges(privNames ...string) {
	hProc, _, _ := procGetCurrentProcessSw.Call()
	if hProc == 0 {
		return
	}
	var hTok uintptr
	ok, _, _ := procOpenProcessTokenSw.Call(
		hProc,
		tokenAdjustPrivilegesSw|tokenQueryAccessSw,
		uintptr(unsafe.Pointer(&hTok)),
	)
	if ok == 0 || hTok == 0 {
		return
	}
	defer procCloseHandle.Call(hTok)

	for _, name := range privNames {
		namePtr, err := syscall.UTF16PtrFromString(name)
		if err != nil {
			continue
		}
		var luid winLUIDSw
		okLookup, _, _ := procLookupPrivilegeValueWSw.Call(0, uintptr(unsafe.Pointer(namePtr)), uintptr(unsafe.Pointer(&luid)))
		runtime.KeepAlive(namePtr)
		if okLookup == 0 {
			continue
		}
		tp := tokenPrivilegesOneSw{
			PrivilegeCount: 1,
			Luid:           luid,
			Attributes:     sePrivilegeEnabledSw,
		}
		_, _, _ = procAdjustTokenPrivilegesSw.Call(hTok, 0, uintptr(unsafe.Pointer(&tp)), 0, 0, 0)
		runtime.KeepAlive(tp)
	}
}

func queryTokenUserBuf(hTok uintptr) ([]byte, bool) {
	var needed uint32
	_, _, _ = procGetTokenInfoSw.Call(hTok, tokenInfoClassUser, 0, 0, uintptr(unsafe.Pointer(&needed)))
	if needed == 0 || needed > 4096 {
		needed = 256
	}
	buf := make([]byte, needed)
	ok, _, _ := procGetTokenInfoSw.Call(
		hTok,
		tokenInfoClassUser,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		uintptr(unsafe.Pointer(&needed)),
	)
	if ok == 0 || len(buf) < int(unsafe.Sizeof(uintptr(0))) {
		return nil, false
	}
	return buf, true
}

func sameTokenUserSID(hTokA, hTokB uintptr) bool {
	bufA, okA := queryTokenUserBuf(hTokA)
	if !okA {
		return false
	}
	bufB, okB := queryTokenUserBuf(hTokB)
	if !okB {
		return false
	}
	sidA := *(*uintptr)(unsafe.Pointer(&bufA[0]))
	sidB := *(*uintptr)(unsafe.Pointer(&bufB[0]))
	if sidA == 0 || sidB == 0 {
		runtime.KeepAlive(bufA)
		runtime.KeepAlive(bufB)
		return false
	}
	eq, _, _ := procEqualSidSw.Call(sidA, sidB)
	runtime.KeepAlive(bufA)
	runtime.KeepAlive(bufB)
	return eq != 0
}

func processHasPackageIdentity(hProc uintptr) bool {
	if hProc == 0 || procGetPackageFullNameSw.Find() != nil {
		return false
	}
	var cch uint32
	rc, _, _ := procGetPackageFullNameSw.Call(hProc, uintptr(unsafe.Pointer(&cch)), 0)
	return uint32(rc) != appmodelErrorNoPackageSw
}

func duplicateMediumUnelevatedPrimaryTokenFromPID(pid uint32, selfTok uintptr) (uintptr, bool) {
	if pid == 0 {
		return 0, false
	}
	hProc, _, _ := procOpenProcess.Call(processQueryLimitedInfoSw, 0, uintptr(pid))
	if hProc == 0 {
		return 0, false
	}
	defer procCloseHandle.Call(hProc)

	// Reject MSIX/AppX packaged desktop processes (e.g. StartMenuExperienceHost.exe) so spawned
	// Win32 browsers never inherit a package identity or AppModel VFS %LOCALAPPDATA% redirection.
	if processHasPackageIdentity(hProc) {
		return 0, false
	}

	var hTok uintptr
	ok, _, _ := procOpenProcessTokenSw.Call(
		hProc,
		tokenDuplicateAccessSw|tokenQueryAccessSw,
		uintptr(unsafe.Pointer(&hTok)),
	)
	if ok == 0 || hTok == 0 {
		return 0, false
	}
	defer procCloseHandle.Call(hTok)

	rid, err := queryTokenIntegrityRID(hTok)
	if err != nil || rid < IntegrityRIDMedium || rid >= IntegrityRIDHigh {
		return 0, false
	}

	var isElev uint32
	var retLen uint32
	okElev, _, _ := procGetTokenInfoSw.Call(
		hTok,
		tokenInfoClassElevation,
		uintptr(unsafe.Pointer(&isElev)),
		4,
		uintptr(unsafe.Pointer(&retLen)),
	)
	if okElev == 0 || isElev != 0 {
		return 0, false
	}

	var isAppContainer uint32
	if okAppC, _, _ := procGetTokenInfoSw.Call(
		hTok,
		tokenInfoClassIsAppContainer,
		uintptr(unsafe.Pointer(&isAppContainer)),
		4,
		uintptr(unsafe.Pointer(&retLen)),
	); okAppC != 0 && isAppContainer != 0 {
		return 0, false
	}

	if selfTok != 0 && !sameTokenUserSID(selfTok, hTok) {
		return 0, false
	}

	desired := uintptr(tokenAssignPrimaryAccessSw | tokenDuplicateAccessSw | tokenQueryAccessSw | tokenAdjustDefaultAccessSw | tokenAdjustSessionIDSw)
	var hDup uintptr
	okDup, _, _ := procDuplicateTokenExSw.Call(
		hTok,
		desired,
		0,
		securityImpersonationLvlSw,
		tokenTypePrimarySw,
		uintptr(unsafe.Pointer(&hDup)),
	)
	if okDup == 0 || hDup == 0 {
		return 0, false
	}
	if dupRID, dErr := queryTokenIntegrityRID(hDup); dErr != nil || dupRID < IntegrityRIDMedium || dupRID >= IntegrityRIDHigh {
		_, _, _ = procCloseHandle.Call(hDup)
		return 0, false
	}
	return hDup, true
}

func isDesktopShellHostName(exeName string) bool {
	base := exeBaseName(exeName)
	return strings.EqualFold(base, "sihost.exe") ||
		strings.EqualFold(base, "taskhostw.exe")
}

func openInteractiveMediumUserPrimaryToken() (uintptr, error) {
	return openInteractiveMediumUserPrimaryTokenWithOptions(true, true)
}

func openInteractiveMediumUserPrimaryTokenWithOptions(allowShellWindowFastPath bool, allowExplorerSnapshot bool) (uintptr, error) {
	var selfTok uintptr
	if hSelf, _, _ := procGetCurrentProcessSw.Call(); hSelf != 0 {
		_, _, _ = procOpenProcessTokenSw.Call(hSelf, tokenQueryAccessSw, uintptr(unsafe.Pointer(&selfTok)))
	}
	if selfTok != 0 {
		defer procCloseHandle.Call(selfTok)
	}

	selfPIDPtr, _, _ := procGetCurrentProcessIdSw.Call()
	selfPID := uint32(selfPIDPtr)
	var selfSess uint32
	_, _, _ = procProcessIdToSessionIdSw.Call(uintptr(selfPID), uintptr(unsafe.Pointer(&selfSess)))
	targetSess := selfSess
	if targetSess == 0 {
		if activeSess, _, _ := procWTSGetActiveConsoleSessSw.Call(); uint32(activeSess) != 0xFFFFFFFF {
			targetSess = uint32(activeSess)
		}
	}

	// Fast path (<0.2ms): GetShellWindow() -> interactive desktop explorer.exe PID.
	if allowShellWindowFastPath {
		if shellHWND, _, _ := procGetShellWindowSw.Call(); shellHWND != 0 {
			var shellPID uint32
			_, _, _ = procGetWindowThreadProcessIdSw.Call(shellHWND, uintptr(unsafe.Pointer(&shellPID)))
			if shellPID != 0 && shellPID != selfPID {
				if hDup, ok := duplicateMediumUnelevatedPrimaryTokenFromPID(shellPID, selfTok); ok {
					return hDup, nil
				}
			}
		}
	}

	// Snapshot fallback: same-session explorer.exe first, then unpackaged Win32 desktop hosts owned by the same user SID.
	snap, _, _ := procCreateToolhelp32SnapshotSw.Call(uintptr(th32csSnapProcessSw), 0)
	if snap == ^uintptr(0) || snap == 0 {
		return 0, errors.New("CreateToolhelp32Snapshot failed while locating desktop Medium-IL user token")
	}
	defer procCloseHandle.Call(snap)

	var entry onboardingProcessEntry32W
	entry.Size = uint32(unsafe.Sizeof(entry))
	ret, _, _ := procProcess32FirstWSw.Call(snap, uintptr(unsafe.Pointer(&entry)))
	if ret == 0 {
		return 0, errors.New("Process32FirstW failed while locating desktop Medium-IL user token")
	}

	var explorerPIDs, hostPIDs []uint32
	for {
		pid := entry.ProcessID
		if pid != 0 && pid != selfPID {
			exe := syscall.UTF16ToString(entry.ExeFile[:])
			isExplorer := allowExplorerSnapshot && strings.EqualFold(exeBaseName(exe), "explorer.exe")
			isHost := !strings.EqualFold(exeBaseName(exe), "explorer.exe") && isDesktopShellHostName(exe)
			if isExplorer || isHost {
				var sess uint32
				if okSess, _, _ := procProcessIdToSessionIdSw.Call(uintptr(pid), uintptr(unsafe.Pointer(&sess))); okSess != 0 && sess == targetSess {
					if isExplorer {
						explorerPIDs = append(explorerPIDs, pid)
					} else {
						hostPIDs = append(hostPIDs, pid)
					}
				}
			}
		}
		entry.Size = uint32(unsafe.Sizeof(entry))
		more, _, _ := procProcess32NextWSw.Call(snap, uintptr(unsafe.Pointer(&entry)))
		if more == 0 {
			break
		}
	}

	for _, pid := range append(explorerPIDs, hostPIDs...) {
		if hDup, ok := duplicateMediumUnelevatedPrimaryTokenFromPID(pid, selfTok); ok {
			return hDup, nil
		}
	}
	return 0, fmt.Errorf("no interactive Medium-IL (0x2000) user token found in session %d", targetSess)
}

func resolveExecutableAndWorkDir(exePath string, workDir string) (string, string, error) {
	resolved := strings.TrimSpace(exePath)
	if resolved == "" {
		return "", "", errors.New("empty executable path")
	}
	if !filepath.IsAbs(resolved) {
		lp, err := exec.LookPath(resolved)
		if err != nil {
			return "", "", err
		}
		resolved = lp
	}
	effectiveDir := strings.TrimSpace(workDir)
	if effectiveDir == "" {
		candDir := filepath.Dir(resolved)
		if st, err := os.Stat(candDir); err == nil && st.IsDir() {
			effectiveDir = candDir
		}
	}
	return resolved, effectiveDir, nil
}

func startProcessWithMediumUserToken(exePath string, args []string, workDir string) (uint32, error) {
	resolvedExe, effectiveDir, err := resolveExecutableAndWorkDir(exePath, workDir)
	if err != nil {
		return 0, err
	}
	enableCurrentProcessPrivileges("SeImpersonatePrivilege", "SeIncreaseQuotaPrivilege")

	hDupTok, err := openInteractiveMediumUserPrimaryToken()
	if err != nil {
		return 0, err
	}
	defer procCloseHandle.Call(hDupTok)

	var cmdBuilder strings.Builder
	cmdBuilder.WriteString(syscall.EscapeArg(resolvedExe))
	for _, a := range args {
		cmdBuilder.WriteByte(' ')
		cmdBuilder.WriteString(syscall.EscapeArg(a))
	}
	cmdStr := cmdBuilder.String()

	exePtr, err := syscall.UTF16PtrFromString(resolvedExe)
	if err != nil {
		return 0, err
	}
	var dirPtr *uint16
	if effectiveDir != "" {
		dirPtr, _ = syscall.UTF16PtrFromString(effectiveDir)
	}
	desktopPtr, _ := syscall.UTF16PtrFromString(`winsta0\default`)

	var envBlock uintptr
	var creationFlags uintptr
	if procCreateEnvironmentBlockSw.Find() == nil {
		if okEnv, _, _ := procCreateEnvironmentBlockSw.Call(uintptr(unsafe.Pointer(&envBlock)), hDupTok, 0); okEnv != 0 && envBlock != 0 {
			creationFlags |= createUnicodeEnvironmentSw
			defer procDestroyEnvironmentBlockSw.Call(envBlock)
		}
	}

	tryCreate := func(logonFlags uintptr) (uint32, error) {
		cmdBuf, cErr := syscall.UTF16FromString(cmdStr)
		if cErr != nil {
			return 0, cErr
		}
		var si syscall.StartupInfo
		si.Cb = uint32(unsafe.Sizeof(si))
		si.Desktop = desktopPtr
		var pi syscall.ProcessInformation

		ok, _, callErr := procCreateProcessWithTokenWSw.Call(
			hDupTok,
			logonFlags,
			uintptr(unsafe.Pointer(exePtr)),
			uintptr(unsafe.Pointer(&cmdBuf[0])),
			creationFlags,
			envBlock,
			uintptr(unsafe.Pointer(dirPtr)),
			uintptr(unsafe.Pointer(&si)),
			uintptr(unsafe.Pointer(&pi)),
		)
		runtime.KeepAlive(exePtr)
		runtime.KeepAlive(cmdBuf)
		runtime.KeepAlive(dirPtr)
		runtime.KeepAlive(desktopPtr)
		runtime.KeepAlive(si)
		if ok == 0 {
			return 0, fmt.Errorf("CreateProcessWithTokenW(logonFlags=0x%x): %w", logonFlags, callErr)
		}
		if pi.Thread != 0 {
			_ = syscall.CloseHandle(pi.Thread)
		}
		if pi.Process != 0 {
			_ = syscall.CloseHandle(pi.Process)
		}
		return pi.ProcessId, nil
	}

	initialLogonFlags := uintptr(0)
	if envBlock == 0 {
		initialLogonFlags = logonWithProfileSw
	}
	pid, createErr := tryCreate(initialLogonFlags)
	if createErr != nil && initialLogonFlags == 0 {
		pid, createErr = tryCreate(logonWithProfileSw)
	}
	return pid, createErr
}

func launchViaExplorerShellWindowsOpen(exePath string, args []string, workDir string) error {
	resolvedExe, effectiveDir, err := resolveExecutableAndWorkDir(exePath, workDir)
	if err != nil {
		return err
	}
	var paramBuilder strings.Builder
	for i, a := range args {
		if i > 0 {
			paramBuilder.WriteByte(' ')
		}
		paramBuilder.WriteString(syscall.EscapeArg(a))
	}
	return invokeExplorerShellWindowsExecute(resolvedExe, paramBuilder.String(), effectiveDir, "open", 1)
}

func startProcessDirect(exePath string, args []string, workDir string) (uint32, error) {
	cmd := exec.Command(exePath, args...)
	if strings.TrimSpace(workDir) != "" {
		cmd.Dir = workDir
	}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	pid := uint32(cmd.Process.Pid)
	_ = cmd.Process.Release()
	return pid, nil
}

func startMediumIntegrityProcessPID(exePath string, args []string, workDir string) (uint32, error) {
	return startMediumIntegrityProcessWith(
		exePath,
		args,
		workDir,
		CurrentProcessIntegrityRID(),
		isCurrentTokenMarkedElevated(),
		startProcessWithMediumUserToken,
		launchViaExplorerShellWindowsOpen,
		startProcessDirect,
	)
}

// StartMediumIntegrityProcess launches exePath at Medium Mandatory Integrity (0x2000) inside the user's
// interactive desktop session even when the AGY-OAuth-Booster daemon itself runs at High IL (0x3000),
// preventing user browsers (Chrome/Edge/Brave) from running elevated as Administrator or breaking ProcessSingleton IPC.
func StartMediumIntegrityProcess(exePath string, args []string, workDir string) error {
	_, err := startMediumIntegrityProcessPID(exePath, args, workDir)
	return err
}

// OpenMediumIntegrityURL opens a validated http/https URL in the user's default desktop browser at Medium IL (0x2000).
func OpenMediumIntegrityURL(targetURL string) error {
	cleanURL, err := ValidateMediumIntegrityURL(targetURL)
	if err != nil {
		return err
	}
	sysRoot := strings.TrimSpace(os.Getenv("SystemRoot"))
	if sysRoot == "" {
		sysRoot = `C:\Windows`
	}
	rundll32Path := filepath.Join(sysRoot, "System32", "rundll32.exe")
	return StartMediumIntegrityProcess(rundll32Path, []string{"url.dll,FileProtocolHandler", cleanURL}, "")
}
