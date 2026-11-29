// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/updater_mutex_windows.go).
package ui

import (
	"as-auto-switcher/internal/platform/lock"
	"strings"
)

// Symbol: as-auto-switcher/ui.probeNamedMutexesBusy
// Source: ui/updater_mutex_windows.go:14 (VA: 0x140a8a7c0, Size: 160 bytes)
func probeNamedMutexesBusy(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 14
	// line 15
	goto L_0026
L_0015:
L_0026:
	// line 16
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	// line 17
	// line 28
	v2 := lock.IsLocked(v1, arg3, arg4, arg5)
	_ = v2
	// line 20
	if v2 == nil {
		goto L_0015
	}
	// line 21
	return
	// line 24
	return
	// line 14
	goto L_0000
	return
}
