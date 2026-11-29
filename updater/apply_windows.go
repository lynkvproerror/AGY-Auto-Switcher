// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/updater/apply_windows.go).
package updater

import (
	"os/exec"
)

// Symbol: as-auto-switcher/updater.startDetachedPowerShellFile
// Source: updater/apply_windows.go:12 (VA: 0x140a56980, Size: 384 bytes)
func startDetachedPowerShellFile(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 12
	// line 15
	// line 16
	// line 17
	// line 18
	// line 19
	// line 13
	v1 := exec.Command("powershell.exe", 14, arg2, 8, arg5)
	_ = v1
	// line 21
	v2 := new(struct{})
	_ = v2
	// line 22
	// line 23
	// line 21
	// line 25
	v3 := v1.Start(8, arg5)
	_ = v3
	return
	// line 12
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.relaunchUpgradedApp
// Source: updater/apply_windows.go:29 (VA: 0x140a56b00, Size: 32 bytes)
func relaunchUpgradedApp(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 29
	return
}
