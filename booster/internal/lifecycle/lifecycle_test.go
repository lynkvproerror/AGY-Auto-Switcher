package lifecycle

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

func TestLogfAppendsUTF8Lines(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	l := New(dir, "daemon")
	l.now = func() time.Time { return time.Date(2026, 12, 14, 9, 2, 0, 0, time.UTC) }
	l.Logf("khởi động %s", "Thoát")
	l.Logf("line\ntwo")
	raw, err := os.ReadFile(l.Path())
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if !strings.Contains(s, "khởi động Thoát") || !strings.Contains(s, "[daemon pid=") {
		t.Fatalf("unexpected log: %q", s)
	}
	if strings.Count(s, "\r\n") != 2 || !strings.Contains(s, "line | two") {
		t.Fatalf("expected 2 single-line entries: %q", s)
	}
}

func TestLogfRotates(t *testing.T) {
	dir := t.TempDir()
	l := New(dir, "watchdog")
	l.maxBytes = 50
	for i := 0; i < 5; i++ {
		l.Logf("0123456789012345678901234567890123456789")
	}
	if _, err := os.Stat(l.Path() + ".1"); err != nil {
		t.Fatalf("rotation file missing: %v", err)
	}
}

func TestNilAndEmptyLoggerSafe(t *testing.T) {
	var l *Logger
	l.Logf("x")
	New("", "d").Logf("x")
}

func TestQuitMarkerRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	if UserQuitRequested(dir) {
		t.Fatal("marker should not exist")
	}
	if err := ClearUserQuit(dir); err != nil {
		t.Fatalf("clear on missing: %v", err)
	}
	if err := MarkUserQuit(dir, "tray"); err != nil {
		t.Fatal(err)
	}
	if !UserQuitRequested(dir) {
		t.Fatal("marker should exist")
	}
	if err := ClearUserQuit(dir); err != nil || UserQuitRequested(dir) {
		t.Fatalf("clear failed: %v", err)
	}
}

func TestInstallCrashOutput(t *testing.T) {
	dir := t.TempDir()
	l := New(dir, "daemon")
	f, err := l.InstallCrashOutput()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = debug.SetCrashOutput(nil, debug.CrashOptions{})
		_ = f.Close()
	}()
	if _, err := os.Stat(filepath.Join(dir, CrashFileName)); err != nil {
		t.Fatal(err)
	}
}
