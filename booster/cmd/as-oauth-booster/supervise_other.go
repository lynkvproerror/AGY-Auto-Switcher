//go:build !windows

package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"as-oauth-booster/internal/lifecycle"
)

func lifecycleLogsDir(repoRoot string) string {
	root := strings.TrimSpace(repoRoot)
	if root == "" {
		if exe, err := os.Executable(); err == nil {
			root = filepath.Dir(exe)
		}
	}
	return filepath.Join(root, "logs")
}

func listenDaemonTCP(port int, maxWait time.Duration) (net.Listener, error) {
	if port <= 0 {
		return net.Listen("tcp", "127.0.0.1:0")
	}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	deadline := time.Now().Add(maxWait)
	for {
		ln, err := net.Listen("tcp", addr)
		if err == nil {
			return ln, nil
		}
		if time.Now().After(deadline) {
			return nil, err
		}
		time.Sleep(80 * time.Millisecond)
	}
}

func ensureWatchdogRunning(_, _ string, _ int, _ *lifecycle.Logger) {}

func superviseWatchdog(_ context.Context, _, _ string, _ int, _ *lifecycle.Logger, _ time.Duration) {}

func runWatchdogEnsureOnce(_, _ string, _ int) {}

func runWatchdogMode(_, _ string, _ int) {}

func runRestartDaemonCommand(_, _ string, _ int, _ bool) error { return nil }

