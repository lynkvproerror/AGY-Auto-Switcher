//go:build !windows

package switcher

import (
	"context"
	"strings"
)

const uiaPersistentWatchScript = `function Test-IsTermsModalContainer($container) {} function Invoke-OnceOnboardingDismiss() {} Add-Type -AssemblyName UIAutomationClient`

type onboardingProcCandidate struct {
	PID         uint32
	ExeName     string
	CommandLine string
}

func exeBaseName(exeName string) string {
	s := strings.TrimSpace(exeName)
	if idx := strings.LastIndexAny(s, `/\`); idx >= 0 {
		s = s[idx+1:]
	}
	return s
}

// IsOnboardingWatcherProcess reports whether a process entry is an orphaned AGY onboarding PowerShell watcher.
func IsOnboardingWatcherProcess(exeName string, commandLine string, pid uint32, selfPID uint32, activeChildPIDs map[uint32]struct{}) bool {
	if pid == 0 || pid == selfPID {
		return false
	}
	if !strings.EqualFold(exeBaseName(exeName), "powershell.exe") {
		return false
	}
	if activeChildPIDs != nil {
		if _, owned := activeChildPIDs[pid]; owned {
			return false
		}
	}
	return strings.Contains(commandLine, "UIAutomationClient") &&
		strings.Contains(commandLine, "function Invoke-OnceOnboardingDismiss") &&
		strings.Contains(commandLine, "function Test-IsTermsModalContainer")
}

func cleanupOrphanOnboardingWatchersWith(
	procs []onboardingProcCandidate,
	selfPID uint32,
	activePIDs map[uint32]struct{},
	killFn func(uint32) error,
) int {
	killed := 0
	for _, p := range procs {
		if !IsOnboardingWatcherProcess(p.ExeName, p.CommandLine, p.PID, selfPID, activePIDs) {
			continue
		}
		if killFn != nil && killFn(p.PID) == nil {
			killed++
		}
	}
	return killed
}

// CleanupOrphanOnboardingWatchers is a no-op on non-Windows platforms.
func CleanupOrphanOnboardingWatchers() (int, error) {
	return 0, nil
}

// DismissOnboardingModal is a no-op on non-Windows platforms.
func DismissOnboardingModal(_ context.Context) (int, error) {
	return 0, nil
}

// RunOnboardingPopupWatcher is a no-op on non-Windows platforms.
func RunOnboardingPopupWatcher(_ context.Context) {}

// SignalOnboardingBurst is a no-op on non-Windows platforms.
func SignalOnboardingBurst() {}
