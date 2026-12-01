//go:build !windows

package switcher

import "context"

// DismissOnboardingModal is a no-op on non-Windows platforms.
func DismissOnboardingModal(_ context.Context) (int, error) {
	return 0, nil
}

// RunOnboardingPopupWatcher is a no-op on non-Windows platforms.
func RunOnboardingPopupWatcher(_ context.Context) {}
