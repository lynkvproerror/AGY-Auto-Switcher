// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/telemetry/cache_disk_windows.go).
package telemetry

import (
	"golang.org/x/sys/windows"
)

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.replaceQuotaFile
// Source: internal/engines/codex/telemetry/cache_disk_windows.go:7 (VA: 0x1409ef720, Size: 192 bytes)
func replaceQuotaFile(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 7
	// line 9
	// line 8
	v1 := windows.UTF16PtrFromString(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 9
	// line 8
	// line 12
	v2 := windows.UTF16PtrFromString(arg2, arg3, arg4, arg5)
	_ = v2
	// line 13
	// line 14
	return
	// line 16
	v3 := windows.MoveFileEx(v1, 9, arg3, arg4, arg5)
	_ = v3
	return
	// line 10
	return
	// line 7
	goto L_0000
	return
}
