//go:build windows

package autostart

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const createNoWindowTaskFlag = 0x08000000

func defaultSystemTaskRunner(args []string) error {
	sysRoot := strings.TrimSpace(os.Getenv("SystemRoot"))
	if sysRoot == "" {
		sysRoot = `C:\Windows`
	}
	exe := filepath.Join(sysRoot, "System32", "schtasks.exe")
	if _, err := os.Stat(exe); err != nil {
		exe = "schtasks.exe"
	}
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindowTaskFlag,
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks %v: %w (%s)", args, err, strings.TrimSpace(string(out)))
	}
	return nil
}
