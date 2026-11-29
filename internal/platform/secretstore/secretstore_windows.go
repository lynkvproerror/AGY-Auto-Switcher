// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/secretstore/secretstore_windows.go).
package secretstore

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"strings"
)

// Symbol: as-auto-switcher/internal/platform/secretstore.alternateWindowsTarget
// Source: internal/platform/secretstore/secretstore_windows.go:46 (VA: 0x1405f8940, Size: 160 bytes)
func alternateWindowsTarget(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 46
	// line 47
	v1 := IsDefaultAntigravityTarget(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_006d
	}
	// line 50
	v2 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.EqualFold(v2, "LegacyGeneric:target=gemini:antigravity", 39, arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_005b
	}
	// line 51
	return
L_005b:
	// line 53
	return
L_006d:
	// line 48
	return
	// line 46
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/secretstore.readRawSingle
// Source: internal/platform/secretstore/secretstore_windows.go:56 (VA: 0x1405f89e0, Size: 896 bytes)
func readRawSingle(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 56
	// line 57
	v1 := windows.UTF16PtrFromString(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 58
	// line 57
	// line 62
	// line 64
	// line 67
	// line 63
	// line 64
	// line 65
	// line 66
	// line 67
	// line 63
	var recv2 any
	v2 := recv2.Call(32, 4, arg4, arg5)
	_ = v2
	// line 70
	if v2 == nil {
		goto L_023c
	}
	// line 77
	// line 79
	// line 83
	// line 84
	// line 83
	// line 84
	// line 83
	// line 84
	// line 85
	return
	// line 80
	return
L_023c:
	// line 63
	// line 71
	v3 := errors.Is()
	_ = v3
	if v3 == nil {
		goto L_02a3
	}
	// line 72
	return
L_02a3:
	// line 74
	return
	// line 59
	return
	// line 84
	return
	// line 56
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/secretstore.readRawSingle.deferwrap1
// Source: internal/platform/secretstore/secretstore_windows.go:77 (VA: 0x1405f9340, Size: 96 bytes)
func _readRawSingle_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	var recv1 any
	v1 := recv1.Call(8, 1, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/secretstore.readRawPlatform
// Source: internal/platform/secretstore/secretstore_windows.go:88 (VA: 0x1405f8d60, Size: 192 bytes)
func readRawPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 88
	// line 90
	// line 89
	v1 := readRawSingle(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 90
	v2 := errors.Is(arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0072
	}
	// line 91
	v3 := alternateWindowsTarget(arg0, arg1, arg4, arg5)
	_ = v3
L_0072:
	// line 95
	return
	// line 92
	v4 := readRawSingle(v1, arg2, arg3, arg4, arg5)
	_ = v4
	return
	// line 88
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/secretstore.writeRawPlatform
// Source: internal/platform/secretstore/secretstore_windows.go:98 (VA: 0x1405f8e20, Size: 896 bytes)
func writeRawPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 98
	// line 99
	if arg5 <= 2560 {
		goto L_0117
	}
	// line 100
	// line 26
	v1 := fmt.errorf("%w: %d bytes > %d", 17, 3, arg5)
	_ = v1
	if v1 != nil {
		goto L_010e
	}
	// line 31
	// line 65
	// line 100
L_010e:
	return
L_0117:
	// line 99
	// line 103
	v2 := windows.UTF16PtrFromString(16, 1, 3, arg5)
	_ = v2
	// line 104
	// line 103
	// line 108
	v3 := windows.UTF16PtrFromString(1, 3, arg5)
	_ = v3
	// line 109
	// line 108
	// line 113
	// line 124
	// line 116
	// line 117
	// line 118
	// line 119
	if arg5 <= nil {
		goto L_0323
	}
	// line 123
	// line 124
	// line 113
	// line 124
	// line 113
	// line 128
	// line 127
	// line 128
	// line 129
	// line 127
	var recv4 any
	v4 := recv4.Call(16, 2, 3, arg5)
	_ = v4
	// line 132
	if v4 != nil {
		goto L_02f8
	}
	// line 127
	// line 133
	v5 := errors.Is(2, 3, arg5)
	_ = v5
	// line 136
	return
L_02f8:
	// line 139
	return
	// line 110
	return
	// line 105
	return
L_0323:
	// line 119
	// line 98
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/secretstore.deleteRawSingle
// Source: internal/platform/secretstore/secretstore_windows.go:142 (VA: 0x1405f91a0, Size: 256 bytes)
func deleteRawSingle(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 142
	// line 143
	v1 := windows.UTF16PtrFromString(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 144
	// line 149
	// line 148
	// line 149
	// line 150
	// line 151
	// line 148
	var recv2 any
	v2 := recv2.Call(24, 3, arg4, arg5)
	_ = v2
	// line 154
	if v2 != nil {
		goto L_00be
	}
	// line 148
	// line 155
	v3 := errors.Is(3, arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_00ae
	}
	// line 156
	return
L_00ae:
	// line 158
	return
L_00be:
	// line 161
	return
	// line 145
	return
	// line 142
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/secretstore.deleteRawPlatform
// Source: internal/platform/secretstore/secretstore_windows.go:164 (VA: 0x1405f92a0, Size: 160 bytes)
func deleteRawPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 164
	// line 166
	// line 165
	v1 := deleteRawSingle(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 166
	v2 := alternateWindowsTarget(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 171
	// line 166
	goto L_006f
	// line 167
	v3 := deleteRawSingle(v1, arg2, arg3, arg4, arg5)
	_ = v3
	if v1 == nil {
		goto L_0062
	}
	goto L_006f
L_0062:
	if v1 != nil {
		goto L_006f
	}
L_006f:
	// line 171
	return
	// line 164
	goto L_0000
	return
}
