//go:build !windows

package systray

import "context"

// AllowForegroundActivation is a no-op on non-Windows platforms.
func AllowForegroundActivation() {}

// ShowExistingOrLaunch falls back directly to launchFn on non-Windows platforms.
func ShowExistingOrLaunch(uiURL string, launchFn func(string) error) error {
	if launchFn != nil {
		return launchFn(uiURL)
	}
	return nil
}

// Manager is a no-op stub on non-Windows platforms.
type Manager struct {
	cfg Config
}

// New constructs a non-Windows stub Manager.
func New(cfg Config) *Manager {
	return &Manager{cfg: cfg}
}

// Start is a no-op on non-Windows platforms.
func (m *Manager) Start(_ context.Context) error {
	return nil
}

// UpdateTooltip is a no-op on non-Windows platforms.
func (m *Manager) UpdateTooltip(_ string) {}

// RefreshTooltip is a no-op on non-Windows platforms.
func (m *Manager) RefreshTooltip() {}

// Status reports Supported=false on non-Windows platforms.
func (m *Manager) Status() Status {
	return Status{Supported: false}
}

// ShowWindow delegates to OpenAppWindow if configured.
func (m *Manager) ShowWindow() (bool, error) {
	if m.cfg.OpenAppWindow != nil {
		if err := m.cfg.OpenAppWindow(m.cfg.UIURL); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}

// HideWindow is unsupported on non-Windows platforms.
func (m *Manager) HideWindow() (bool, error) {
	return false, nil
}

// ToggleWindow delegates to ShowWindow on non-Windows platforms.
func (m *Manager) ToggleWindow() (bool, error) {
	return m.ShowWindow()
}

// CloseAppWindow is a no-op on non-Windows platforms.
func (m *Manager) CloseAppWindow() {}

// Close is a no-op on non-Windows platforms.
func (m *Manager) Close() error {
	return nil
}
