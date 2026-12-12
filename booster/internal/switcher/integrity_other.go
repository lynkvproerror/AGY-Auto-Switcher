//go:build !windows

package switcher

import (
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
)

// IntegrityRIDMedium is Windows SECURITY_MANDATORY_MEDIUM_RID (0x2000).
const IntegrityRIDMedium = uint32(0x2000)

// IntegrityRIDHigh is Windows SECURITY_MANDATORY_HIGH_RID (0x3000).
const IntegrityRIDHigh = uint32(0x3000)

// IsTargetIDEProcessName reports whether exeName belongs to Antigravity IDE or its Language Server.
func IsTargetIDEProcessName(exeName string) bool {
	base := exeBaseName(exeName)
	return strings.EqualFold(base, "Antigravity.exe") ||
		strings.EqualFold(base, "language_server.exe") ||
		strings.EqualFold(base, "language_server_windows_x64.exe")
}

// ShouldRelaunchForUIPI decides whether the daemon should re-launch itself elevated.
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

func needsExplorerBrokerForRunAs(tokenIsElevated bool, selfRID uint32) bool {
	return tokenIsElevated && selfRID > 0 && selfRID < IntegrityRIDHigh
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
	paramStr := strings.Join(args, " ")
	if needsExplorerBrokerForRunAs(tokenIsElevated, selfRID) {
		if brokerFn == nil {
			return errors.New("explorer ShellWindows elevation broker unavailable for hybrid token")
		}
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

// CurrentProcessIntegrityRID returns 0 on non-Windows platforms.
func CurrentProcessIntegrityRID() uint32 { return 0 }

// ProcessIntegrityRID returns 0 on non-Windows platforms.
func ProcessIntegrityRID(_ uint32) (uint32, error) { return 0, nil }

// MaxRunningTargetIntegrityRID returns 0 on non-Windows platforms.
func MaxRunningTargetIntegrityRID() uint32 { return 0 }

// IsAdminSplitTokenWithSilentElevation returns false on non-Windows platforms.
func IsAdminSplitTokenWithSilentElevation() bool { return false }

// RelaunchSelfElevated is a no-op on non-Windows platforms.
func RelaunchSelfElevated(_ string, _ []string, _ string) error { return nil }

func isCurrentTokenMarkedElevatedForTest() bool { return false }

// ValidateMediumIntegrityURL validates that rawURL is a safe, well-formed http/https URL.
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

func isDesktopShellHostName(exeName string) bool {
	base := exeBaseName(exeName)
	return strings.EqualFold(base, "sihost.exe") ||
		strings.EqualFold(base, "taskhostw.exe")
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
		if pid, err := tokenStartFn(exe, args, workDir); err == nil {
			return pid, nil
		} else {
			tokenErr = err
		}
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

func startMediumIntegrityProcessPID(exePath string, args []string, workDir string) (uint32, error) {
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

// StartMediumIntegrityProcess launches exePath directly on non-Windows platforms.
func StartMediumIntegrityProcess(exePath string, args []string, workDir string) error {
	_, err := startMediumIntegrityProcessPID(exePath, args, workDir)
	return err
}

// OpenMediumIntegrityURL validates targetURL on non-Windows platforms.
func OpenMediumIntegrityURL(targetURL string) error {
	_, err := ValidateMediumIntegrityURL(targetURL)
	return err
}
