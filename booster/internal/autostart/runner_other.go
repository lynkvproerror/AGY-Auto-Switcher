//go:build !windows

package autostart

import "errors"

func defaultSystemTaskRunner(_ []string) error {
	return errors.New("schtasks unsupported on non-windows")
}
