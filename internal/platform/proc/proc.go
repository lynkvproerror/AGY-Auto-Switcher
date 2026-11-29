// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/proc/proc.go).
package proc

import (
	"strings"
)

// ProcessInfo size=72 bytes
type ProcessInfo struct {
	PID         int    // +0x0
	ParentPID   int    // +0x8
	ExeName     string // +0x10
	ExePath     string // +0x20
	CommandLine string // +0x30
	StartNano   int64  // +0x40
}

// Symbol: as-auto-switcher/internal/platform/proc.FindProcesses
// Source: internal/platform/proc/proc.go:39 (VA: 0x140397680, Size: 64 bytes)
func FindProcesses(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 39
	// line 40
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := findProcessesPlatform(v1, arg2, arg3, arg4, arg5)
	_ = v2
	return
	// line 39
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/proc.MatchesStamp
// Source: internal/platform/proc/proc.go:61 (VA: 0x1403976c0, Size: 128 bytes)
func MatchesStamp(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 61
	// line 62
	if arg0 <= nil {
		goto L_0054
	}
	// line 65
	// line 48
	v1 := getProcessStampPlatform(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 66
	if arg2 == nil {
		goto L_004c
	}
	// line 69
	if arg1 <= nil {
		goto L_0041
	}
	// line 70
	return
L_0041:
	// line 72
	return
L_004c:
	// line 67
	return
L_0054:
	// line 63
	return
	// line 61
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/proc.DiscoverLoopbackPorts
// Source: internal/platform/proc/proc.go:77 (VA: 0x140397740, Size: 128 bytes)
func DiscoverLoopbackPorts(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	// line 78
	if arg0 > nil {
		goto L_0051
	}
	// line 65
	// line 79
	return
L_0051:
	// line 81
	v1 := discoverLoopbackPortsPlatform(arg3, 16, arg5)
	_ = v1
	return
	// line 77
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/proc.TerminateByName
// Source: internal/platform/proc/proc.go:100 (VA: 0x1403977c0, Size: 224 bytes)
func TerminateByName(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 100
	// line 101
	if arg0 != nil {
		goto L_0039
	}
L_0039:
	// line 104
	if arg1 != nil {
		goto L_008f
	}
	// line 107
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 108
	// line 109
	return
	// line 111
	v2 := terminateByNamePlatform(arg0, arg1, arg4, arg5)
	_ = v2
	return
L_008f:
	// line 105
	return
	// line 100
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/proc.ReadAppVersion
// Source: internal/platform/proc/proc.go:115 (VA: 0x1403978a0, Size: 128 bytes)
func ReadAppVersion(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 115
	// line 116
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 117
	// line 65
	// line 118
	return
	// line 120
	v2 := readAppVersionPlatform(1, 16, arg4, arg5)
	_ = v2
	return
	// line 115
	goto L_0000
	return
}
