//go:build windows

package autostart

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	createNoWindowTaskFlag   = 0x08000000
	defaultTaskRunnerTimeout = 6 * time.Second
)

// RunSystemTaskExeWithTimeout runs a Windows system task command under a hard context deadline
// so a stalled Task Scheduler RPC never blocks daemon startup or /api/status indefinitely.
func RunSystemTaskExeWithTimeout(exe string, args []string, timeout time.Duration) error {
	if timeout <= 0 {
		timeout = defaultTaskRunnerTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, exe, args...)
	// Prevent orphaned grandchild processes holding inherited stdout/stderr pipes from blocking CombinedOutput after timeout.
	cmd.WaitDelay = 250 * time.Millisecond
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindowTaskFlag,
	}
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("schtasks %v: %w (after %v)", args, ErrTaskRunnerTimeout, timeout)
	}
	if err != nil {
		return fmt.Errorf("schtasks %v: %w (%s)", args, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func defaultSystemTaskRunner(args []string) error {
	sysRoot := strings.TrimSpace(os.Getenv("SystemRoot"))
	if sysRoot == "" {
		sysRoot = `C:\Windows`
	}
	exe := filepath.Join(sysRoot, "System32", "schtasks.exe")
	if _, err := os.Stat(exe); err != nil {
		exe = "schtasks.exe"
	}
	return RunSystemTaskExeWithTimeout(exe, args, defaultTaskRunnerTimeout)
}
