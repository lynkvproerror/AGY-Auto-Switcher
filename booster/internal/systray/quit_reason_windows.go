//go:build windows

package systray

// fireQuit dispatches the quit callback with its reason; async=true for calls made from the window procedure.
func (m *Manager) fireQuit(reason string, async bool) {
	cfg := m.cfg
	if cfg.OnQuitReason == nil && cfg.OnQuit == nil {
		return
	}
	if async {
		go dispatchQuit(cfg, reason)
		return
	}
	dispatchQuit(cfg, reason)
}
