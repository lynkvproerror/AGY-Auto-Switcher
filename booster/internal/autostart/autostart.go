package autostart

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf16"
)

// DefaultLauncherName is the filename created in the user's Windows Startup directory.
const DefaultLauncherName = "AGY-Auto-Switcher.vbs"

// ErrTaskRunnerTimeout indicates a scheduled task CLI invocation exceeded its deadline.
var ErrTaskRunnerTimeout = errors.New("task runner timed out")

// Config defines target paths and launch flags for the Windows Startup manager.
type Config struct {
	StartupDir   string
	LauncherName string
	ExePath      string
	WorkDir      string
	Args         []string
	// OptOutPath (optional) records an explicit user disable so EnsureEnabled never re-registers against the user's wish.
	OptOutPath string
	// SyncScheduledTasks additionally registers/removes Windows Task Scheduler logon + 1-minute watchdog tasks.
	SyncScheduledTasks bool
	TaskStampPath      string
	Port               int
	TaskRunner         func(args []string) error
}

// Status reports the current state of the Windows Startup launcher.
type Status struct {
	Enabled       bool   `json:"enabled"`
	Supported     bool   `json:"supported"`
	Exists        bool   `json:"exists"`
	TargetMatches bool   `json:"target_matches"`
	LauncherName  string `json:"launcher_name"`
	LauncherPath  string `json:"-"`
}

// Manager manages the windowless Startup launcher for AGY Auto Switcher.
type Manager struct {
	mu            sync.Mutex // protects config fields & fast VBS file I/O ONLY; never held across taskRunner
	taskMu        sync.Mutex // serializes slow schtasks.exe invocations without blocking Status()
	startupDir    string
	launcherName  string
	exePath       string
	workDir       string
	args          []string
	optOutPath    string
	syncTasks     bool
	taskStampPath string
	port          int
	taskRunner    func(args []string) error
}

type taskSnapshot struct {
	exePath       string
	workDir       string
	args          []string
	port          int
	syncTasks     bool
	taskStampPath string
	taskRunner    func(args []string) error
}

func (m *Manager) snapshotTaskConfigLocked() taskSnapshot {
	argsCopy := make([]string, len(m.args))
	copy(argsCopy, m.args)
	return taskSnapshot{
		exePath:       m.exePath,
		workDir:       m.workDir,
		args:          argsCopy,
		port:          m.port,
		syncTasks:     m.syncTasks,
		taskStampPath: m.taskStampPath,
		taskRunner:    m.taskRunner,
	}
}

// DefaultWindowsStartupDir resolves %APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup.
func DefaultWindowsStartupDir() string {
	appData := strings.TrimSpace(os.Getenv("APPDATA"))
	if appData == "" {
		if cfgDir, err := os.UserConfigDir(); err == nil {
			appData = cfgDir
		}
	}
	if appData == "" {
		return ""
	}
	return filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Startup")
}

// NewManager constructs an autostart Manager with sensible production defaults.
func NewManager(cfg Config) *Manager {
	startupDir := strings.TrimSpace(cfg.StartupDir)
	if startupDir == "" {
		startupDir = DefaultWindowsStartupDir()
	}
	name := strings.TrimSpace(cfg.LauncherName)
	if name == "" {
		name = DefaultLauncherName
	}
	exePath := strings.TrimSpace(cfg.ExePath)
	if exePath == "" {
		if self, err := os.Executable(); err == nil {
			exePath = self
		}
	}
	workDir := strings.TrimSpace(cfg.WorkDir)
	if workDir == "" && exePath != "" {
		workDir = filepath.Dir(exePath)
	}
	args := cfg.Args
	if len(args) == 0 {
		args = []string{"--production", "--no-browser"}
	}
	runner := cfg.TaskRunner
	if runner == nil && cfg.SyncScheduledTasks {
		runner = defaultSystemTaskRunner
	}
	port := cfg.Port
	if port <= 0 {
		port = 18990
	}
	return &Manager{
		startupDir:    startupDir,
		launcherName:  name,
		exePath:       exePath,
		workDir:       workDir,
		args:          append([]string(nil), args...),
		optOutPath:    strings.TrimSpace(cfg.OptOutPath),
		syncTasks:     cfg.SyncScheduledTasks,
		taskStampPath: strings.TrimSpace(cfg.TaskStampPath),
		port:          port,
		taskRunner:    runner,
	}
}

func escapeVBSString(s string) string {
	return strings.ReplaceAll(s, `"`, `""`)
}

func (m *Manager) expectedVBSContent() string {
	argTail := ""
	if len(m.args) > 0 {
		escapedArgs := make([]string, 0, len(m.args))
		for _, a := range m.args {
			if strings.ContainsAny(a, " \t") {
				escapedArgs = append(escapedArgs, `""`+escapeVBSString(a)+`""`)
			} else {
				escapedArgs = append(escapedArgs, escapeVBSString(a))
			}
		}
		argTail = " " + strings.Join(escapedArgs, " ")
	}
	lines := []string{
		`Set WshShell = CreateObject("WScript.Shell")`,
		fmt.Sprintf(`WshShell.CurrentDirectory = "%s"`, escapeVBSString(m.workDir)),
		fmt.Sprintf(`WshShell.Run """%s""%s", 0, False`, escapeVBSString(m.exePath), argTail),
	}
	return strings.Join(lines, "\r\n") + "\r\n"
}

// EncodeUTF16LEWithBOM encodes text as UTF-16LE prefixed by BOM (0xFF 0xFE) for native Windows Script Host Unicode support.
func EncodeUTF16LEWithBOM(s string) []byte {
	u16 := utf16.Encode([]rune(s))
	buf := make([]byte, 2+len(u16)*2)
	buf[0] = 0xFF
	buf[1] = 0xFE
	for i, code := range u16 {
		binary.LittleEndian.PutUint16(buf[2+i*2:], code)
	}
	return buf
}

// DecodeVBSContent decodes UTF-16LE BOM (or UTF-8 fallback) VBS file bytes into a Go string.
func DecodeVBSContent(raw []byte) string {
	if len(raw) >= 2 && raw[0] == 0xFF && raw[1] == 0xFE {
		payload := raw[2:]
		n := len(payload) / 2
		u16 := make([]uint16, n)
		for i := 0; i < n; i++ {
			u16[i] = binary.LittleEndian.Uint16(payload[i*2:])
		}
		return string(utf16.Decode(u16))
	}
	return string(raw)
}

func (m *Manager) launcherPathLocked() string {
	if m.startupDir == "" || m.launcherName == "" {
		return ""
	}
	return filepath.Join(m.startupDir, m.launcherName)
}

func (m *Manager) statusLocked() Status {
	lPath := m.launcherPathLocked()
	supported := lPath != "" && m.exePath != ""
	st := Status{
		Supported:    supported,
		LauncherName: m.launcherName,
		LauncherPath: lPath,
	}
	if !supported {
		return st
	}
	raw, err := os.ReadFile(lPath)
	if err != nil {
		return st
	}
	st.Exists = true
	decoded := strings.ReplaceAll(DecodeVBSContent(raw), "\r\n", "\n")
	expected := strings.ReplaceAll(m.expectedVBSContent(), "\r\n", "\n")
	st.TargetMatches = strings.TrimSpace(decoded) == strings.TrimSpace(expected)
	st.Enabled = st.Exists && st.TargetMatches
	return st
}

// Status returns the current startup registration state.
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.statusLocked()
}

// SetEnabled atomically writes or removes the windowless Startup VBS launcher.
func (m *Manager) SetEnabled(enabled bool) (Status, error) {
	m.mu.Lock()
	lPath := m.launcherPathLocked()
	if lPath == "" || m.exePath == "" {
		st := m.statusLocked()
		m.mu.Unlock()
		return st, errors.New("không xác định được thư mục Windows Startup hoặc đường dẫn thực thi")
	}

	if !enabled {
		if err := os.Remove(lPath); err != nil && !os.IsNotExist(err) {
			st := m.statusLocked()
			m.mu.Unlock()
			return st, err
		}
		if m.optOutPath != "" {
			_ = os.MkdirAll(filepath.Dir(m.optOutPath), 0o755)
			_ = os.WriteFile(m.optOutPath, []byte("user disabled autostart\r\n"), 0o644)
		}
		snap := m.snapshotTaskConfigLocked()
		st := m.statusLocked()
		m.mu.Unlock()

		// Run external schtasks.exe strictly outside m.mu so Status() never stalls.
		m.taskMu.Lock()
		removeScheduledTasksWithSnapshot(snap)
		m.taskMu.Unlock()
		return st, nil
	}
	if m.optOutPath != "" {
		_ = os.Remove(m.optOutPath)
	}

	if err := os.MkdirAll(m.startupDir, 0o755); err != nil {
		st := m.statusLocked()
		m.mu.Unlock()
		return st, err
	}
	encoded := EncodeUTF16LEWithBOM(m.expectedVBSContent())
	tmpPath := lPath + ".tmp"
	if err := os.WriteFile(tmpPath, encoded, 0o644); err != nil {
		st := m.statusLocked()
		m.mu.Unlock()
		return st, err
	}
	if err := os.Rename(tmpPath, lPath); err != nil {
		_ = os.Remove(tmpPath)
		st := m.statusLocked()
		m.mu.Unlock()
		return st, err
	}
	snap := m.snapshotTaskConfigLocked()
	st := m.statusLocked()
	m.mu.Unlock()

	m.taskMu.Lock()
	_ = registerScheduledTasksWithSnapshot(snap)
	m.taskMu.Unlock()
	return st, nil
}

// EnsureEnabled registers (or repairs) the Startup launcher and Windows Scheduled Tasks unless the user explicitly disabled autostart.
// It reports whether the launcher file or scheduled tasks were (re)written.
func (m *Manager) EnsureEnabled() (bool, error) {
	m.mu.Lock()
	st := m.statusLocked()
	optOut := m.optOutPath
	snap := m.snapshotTaskConfigLocked()
	m.mu.Unlock()
	if !st.Supported {
		return false, nil
	}
	if optOut != "" {
		if _, err := os.Stat(optOut); err == nil {
			return false, nil
		}
	}
	if !st.Enabled {
		if _, err := m.SetEnabled(true); err != nil {
			return false, err
		}
		return true, nil
	}
	m.taskMu.Lock()
	defer m.taskMu.Unlock()
	if scheduledTasksHealthyWithSnapshot(snap) {
		return false, nil
	}
	if err := registerScheduledTasksWithSnapshot(snap); err != nil {
		return false, err
	}
	return true, nil
}

// RepairIfOutdated refreshes an existing Startup VBS file if the application directory moved.
func (m *Manager) RepairIfOutdated() (bool, error) {
	m.mu.Lock()
	st := m.statusLocked()
	m.mu.Unlock()
	if !st.Exists || st.TargetMatches {
		return false, nil
	}
	_, err := m.SetEnabled(true)
	if err != nil {
		return false, err
	}
	return true, nil
}
