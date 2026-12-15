// Package lifecycle records daemon/watchdog lifecycle events and crash output to
// persistent UTF-8 files under logs/ so silent exits become diagnosable (SDD 050).
package lifecycle

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

const (
	// LogFileName is the append-only lifecycle journal.
	LogFileName = "daemon_lifecycle.log"
	// CrashFileName receives Go runtime fatal errors / unrecovered panics (debug.SetCrashOutput).
	CrashFileName = "daemon_crash.log"
	// QuitMarkerName marks an intentional user quit so the watchdog does not resurrect the daemon.
	QuitMarkerName = "user_quit.flag"
	// DefaultMaxBytes triggers a single-generation rotation (.1) of the lifecycle log.
	DefaultMaxBytes = 1 << 20
)

// Logger appends timestamped lines to logs/daemon_lifecycle.log.
type Logger struct {
	mu       sync.Mutex
	dir      string
	role     string
	pid      int
	maxBytes int64
	now      func() time.Time
}

// New creates a logger writing into dir (created on demand). role tags each line (daemon/watchdog).
func New(dir, role string) *Logger {
	return &Logger{dir: dir, role: role, pid: os.Getpid(), maxBytes: DefaultMaxBytes, now: time.Now}
}

// Dir returns the log directory.
func (l *Logger) Dir() string {
	if l == nil {
		return ""
	}
	return l.dir
}

// Path returns the lifecycle log file path.
func (l *Logger) Path() string { return filepath.Join(l.dir, LogFileName) }

// Logf appends one line; errors are swallowed (logging must never take the daemon down).
func (l *Logger) Logf(format string, a ...any) {
	if l == nil || strings.TrimSpace(l.dir) == "" {
		return
	}
	msg := strings.ReplaceAll(fmt.Sprintf(format, a...), "\n", " | ")
	line := fmt.Sprintf("%s [%s pid=%d] %s\r\n", l.now().Format("2006-01-02 15:04:05.000 -07:00"), l.role, l.pid, msg)
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := os.MkdirAll(l.dir, 0o755); err != nil {
		return
	}
	p := l.Path()
	if st, err := os.Stat(p); err == nil && l.maxBytes > 0 && st.Size() >= l.maxBytes {
		_ = os.Remove(p + ".1")
		_ = os.Rename(p, p+".1")
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	_, _ = f.WriteString(line)
	_ = f.Close()
}

// InstallCrashOutput routes Go runtime fatal crash reports (any goroutine) to logs/daemon_crash.log.
// The returned file must stay open for the process lifetime.
func (l *Logger) InstallCrashOutput() (*os.File, error) {
	if l == nil || strings.TrimSpace(l.dir) == "" {
		return nil, fmt.Errorf("lifecycle: empty log dir")
	}
	if err := os.MkdirAll(l.dir, 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(l.dir, CrashFileName), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	_, _ = fmt.Fprintf(f, "==== %s %s pid=%d crash-output armed ====\r\n", l.now().Format(time.RFC3339), l.role, l.pid)
	if err := debug.SetCrashOutput(f, debug.CrashOptions{}); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

// QuitMarkerPath returns the intentional-quit marker path inside dir.
func QuitMarkerPath(dir string) string { return filepath.Join(dir, QuitMarkerName) }

// MarkUserQuit records that the user intentionally quit the daemon.
func MarkUserQuit(dir, reason string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	body := fmt.Sprintf("%s pid=%d reason=%s\r\n", time.Now().Format(time.RFC3339), os.Getpid(), reason)
	return os.WriteFile(QuitMarkerPath(dir), []byte(body), 0o644)
}

// ClearUserQuit removes the quit marker (a new daemon start means supervision resumes).
func ClearUserQuit(dir string) error {
	err := os.Remove(QuitMarkerPath(dir))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// UserQuitRequested reports whether the quit marker exists.
func UserQuitRequested(dir string) bool {
	_, err := os.Stat(QuitMarkerPath(dir))
	return err == nil
}
