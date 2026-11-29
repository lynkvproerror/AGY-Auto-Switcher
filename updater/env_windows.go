// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/updater/env_windows.go).
package updater

import (
	"golang.org/x/sys/windows/registry"
	"strings"
	"syscall"
)

// Symbol: as-auto-switcher/updater.defaultRegistryLookup
// Source: updater/env_windows.go:16 (VA: 0x140a5bee0, Size: 416 bytes)
func defaultRegistryLookup(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 16
	// line 18
	// line 16
	// line 17
	v1 := registry.OpenKey(-2147483647, arg0, arg1, 1, arg4, arg5)
	_ = v1
	// line 18
	// line 21
	// line 23
	v2 := v1.GetStringValue(arg2, arg3, 1, arg4, arg5)
	_ = v2
	// line 24
	if 1 == nil {
		goto L_00d0
	}
	// line 25
	return
L_00d0:
	// line 27
	v3 := strings.TrimSpace(1, arg4, arg5)
	_ = v3
	return
	// line 19
	return
	return
	// line 16
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.defaultRegistryLookup.deferwrap1
// Source: updater/env_windows.go:21 (VA: 0x140a6c020, Size: 64 bytes)
func _defaultRegistryLookup_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 21
	// line 70
	v1 := syscall.RegCloseKey(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 21
	return
	goto L_0000
	return
}
