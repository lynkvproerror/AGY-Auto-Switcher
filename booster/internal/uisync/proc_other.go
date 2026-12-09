//go:build !windows

package uisync

import "os/exec"

func hideConsoleWindow(_ *exec.Cmd) {}
