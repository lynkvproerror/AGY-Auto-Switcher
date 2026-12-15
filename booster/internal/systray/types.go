package systray

import (
	"fmt"
	"strings"
)

// WindowMatcherFunc reports whether a top-level window with title and className belongs to the Control Center app window.
type WindowMatcherFunc func(title, className string) bool

// MenuState describes live application state rendered in the taskbar tray tooltip and right-click context menu.
type MenuState struct {
	ActiveEmail        string
	AutoSwitchEnabled  bool
	AutostartSupported bool
	AutostartEnabled   bool
	WindowVisible      bool
}

// Status reports the runtime state of the taskbar system tray controller and Control Center window.
type Status struct {
	Supported      bool `json:"supported"`
	Running        bool `json:"running"`
	IconRegistered bool `json:"icon_registered"`
	IconPromoted   bool `json:"icon_promoted"`
	WindowExists   bool `json:"window_exists"`
	WindowVisible  bool `json:"window_visible"`
}

// Controller exposes window show/hide/toggle and status queries for the HTTP Control Center server.
type Controller interface {
	Status() Status
	ShowWindow() (bool, error)
	HideWindow() (bool, error)
	ToggleWindow() (bool, error)
}

// Config configures the Pure-Go Windows System Tray & App Window Toggle manager.
type Config struct {
	Tooltip                  string
	IconICO                  []byte
	UIURL                    string
	AttachInteractiveDesktop bool
	PromoteOnTaskbar         bool
	WindowMatcher            WindowMatcherFunc
	OpenAppWindow      func(url string) error
	OpenBrowserTab     func(url string) error
	StateProvider      func() MenuState
	OnToggleAutoSwitch func() (bool, error)
	OnToggleAutostart  func() (bool, error)
	OnRefreshQuotas    func()
	OnQuit             func()
	// OnQuitReason, when set, is preferred over OnQuit and receives one of the QuitReason* constants so the
	// daemon can tell an intentional tray "Thoát" from an external WM_CLOSE / session end (SDD 050).
	OnQuitReason func(reason string)
}

// Quit reasons reported via Config.OnQuitReason.
const (
	QuitReasonTrayMenu   = "tray-menu"
	QuitReasonEndSession = "end-session"
	QuitReasonWMClose    = "wm-close"
)

// dispatchQuit invokes OnQuitReason (preferred) or the legacy OnQuit callback.
func dispatchQuit(cfg Config, reason string) {
	if cfg.OnQuitReason != nil {
		cfg.OnQuitReason(reason)
		return
	}
	if cfg.OnQuit != nil {
		cfg.OnQuit()
	}
}

// FormatTrayTooltip builds a concise Vietnamese multi-line tooltip fitting comfortably within Win32's 127-UTF16-unit limit.
func FormatTrayTooltip(st MenuState, uiURL string) string {
	autoLabel := "TẮT"
	if st.AutoSwitchEnabled {
		autoLabel = "BẬT"
	}
	email := strings.TrimSpace(st.ActiveEmail)
	if email != "" {
		if len(email) > 48 {
			email = email[:45] + "..."
		}
		return fmt.Sprintf("AGY Auto Switcher • Auto: %s\nĐang dùng: %s", autoLabel, email)
	}
	addr := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(uiURL), "http://"), "https://")
	if addr == "" {
		addr = "127.0.0.1:18990"
	}
	return fmt.Sprintf("AGY Auto Switcher • Auto: %s\nBảng điều khiển: %s", autoLabel, addr)
}
