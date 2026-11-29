// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/lock/lock_windows.go).
package lock

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
)

// Symbol: as-auto-switcher/internal/platform/lock.createOrOpenMutex
// Source: internal/platform/lock/lock_windows.go:24 (VA: 0x1409c9200, Size: 1184 bytes)
func createOrOpenMutex(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 24
	// line 26
	// line 25
	v1 := windows.UTF16PtrFromString(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 26
	// line 25
	// line 27
	// line 26
	// line 27
	goto L_0092
L_0092:
	// line 26
	v2 := fmt.errorf("invalid mutex name %q: %w", 25, 2, arg5)
	_ = v2
	if v2 != nil {
		goto L_0101
	}
	// line 31
	// line 65
	// line 27
L_0101:
	return
	// line 30
	v3 := windows.CreateMutex(2, arg5)
	_ = v3
	// line 31
	// line 30
	// line 31
	v4 := errors.Is(2, arg5)
	_ = v4
	if v4 == nil {
		goto L_0163
	}
	// line 32
	return
L_0163:
	// line 35
	v5 := errors.Is(2, arg5)
	_ = v5
	if v5 == nil {
		goto L_01d9
	}
	// line 502
	// line 17
	if arg1 < 7 {
		goto L_01c2
	}
	goto L_01f6
L_01c2:
	goto L_01f6
L_01d9:
L_01f6:
	// line 35
	if 0 == nil {
		goto L_03bf
	}
	// line 1121
	// line 17
	if arg1 < 7 {
		goto L_0234
	}
	// line 102
	if 6659805024160279623 != nil {
		goto L_0234
	}
	// line 103
	// line 36
L_0234:
	s6 := 2 + 6 + 2 + 2 + arg7
	_ = s6
	// line 37
	v7 := windows.UTF16PtrFromString(s6, 2, 6)
	_ = v7
	// line 38
	// line 41
	v8 := windows.CreateMutex(v7, 2)
	_ = v8
	// line 42
	// line 41
	// line 42
	v9 := errors.Is(v7, 2)
	_ = v9
	if v9 == nil {
		goto L_02bb
	}
	// line 43
	return
L_02bb:
	// line 45
	// line 42
	// line 45
	goto L_0336
L_0336:
	// line 26
	v10 := fmt.errorf("failed creating named mutex %q and fallback %q: %w", 50, 3)
	_ = v10
	if v10 != nil {
		goto L_03a3
	}
	// line 31
	// line 65
	// line 45
L_03a3:
	return
	// line 39
	return
L_03bf:
	// line 48
	// line 31
	// line 48
	goto L_03f6
L_03f6:
	// line 26
	v11 := fmt.errorf("failed creating named mutex %q: %w", 34, 2)
	_ = v11
	if v11 != nil {
		goto L_0461
	}
	// line 31
	// line 65
	// line 48
L_0461:
	return
	// line 24
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/lock.tryAcquirePlatform
// Source: internal/platform/lock/lock_windows.go:57 (VA: 0x1409c96a0, Size: 96 bytes)
func tryAcquirePlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 57
	// line 58
	v1 := acquireWithOptionalWait(arg0, arg1)
	_ = v1
	return
	// line 57
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/lock.acquireWithOptionalWait
// Source: internal/platform/lock/lock_windows.go:65 (VA: 0x1409c9700, Size: 384 bytes)
func acquireWithOptionalWait(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 65
	// line 160
	// line 66
	// line 68
	goto L_00a4
L_00a4:
	goto L_00e6
L_00e6:
	// line 159
	// line 160
	return
	// line 65
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/lock.acquireWithOptionalWait.func1
// Source: internal/platform/lock/lock_windows.go:68 (VA: 0x1409c9c20, Size: 1952 bytes)
func _acquireWithOptionalWait_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 68
	// line 69
	// line 70
	// line 71
	// line 77
	v1 := createOrOpenMutex(arg2, arg3, arg4, arg5)
	_ = v1
	// line 78
	// line 68
	// line 84
	// line 1078
	// line 77
	// line 1078
	// line 85
	// line 86
	// line 89
	// line 68
	// line 86
	goto L_0123
	// line 103
L_0123:
	// line 77
	// line 92
	// line 93
	goto L_018a
	// line 79
	// line 80
	return
	// line 103
L_018a:
	// line 93
	// line 95
	if 0 != nil {
		goto L_06eb
	}
	// line 103
	v2 := windows.WaitForSingleObject(4835703278458516699, 50, arg5)
	_ = v2
	// line 104
	// line 103
	// line 112
	if v2 == nil {
		goto L_0395
	}
	// line 113
	if v2 == 128 {
		goto L_0395
	}
	// line 115
	if v2 != 258 {
		goto L_0288
	}
	// line 68
	// line 116
	// line 117
	v3 := windows.CloseHandle(4835703278458516699, 50, arg5)
	_ = v3
	// line 118
	// line 119
	return
L_0288:
	// line 123
	v4 := windows.CloseHandle(4835703278458516699, 50, arg5)
	_ = v4
	// line 124
	// line 26
	v5 := fmt.errorf("unexpected wait event %d on mutex %q", 36, 2, arg5)
	_ = v5
	if v5 != nil {
		goto L_0344
	}
	// line 31
	// line 65
	// line 124
L_0344:
	// line 125
	return
L_0395:
	// line 128
	// line 129
	// line 130
	// line 132
	// line 133
	// line 112
	// line 133
	goto L_0418
	// line 112
L_0418:
	// line 132
	// line 133
	// line 128
	// line 134
	// line 135
	goto L_04a1
L_04a1:
	// line 140
	// line 146
	// line 147
	v6 := windows.ReleaseMutex(4835703278458516699, arg5)
	_ = v6
	// line 148
	v7 := windows.CloseHandle(4835703278458516699, arg5)
	_ = v7
	// line 5729
	// line 149
	// line 5729
	// line 5732
	// line 5706
	// line 5733
	// line 5706
	// line 5709
	// line 5710
	// line 150
	if v6 == nil {
		goto L_0582
	}
	// line 151
	goto L_05a7
L_0582:
	// line 153
L_05a7:
	// line 155
	return
	// line 103
	// line 105
	v8 := windows.CloseHandle(4835703278458516699, arg5)
	_ = v8
	// line 106
	// line 104
	// line 106
	goto L_0626
L_0626:
	// line 26
	v9 := fmt.errorf("WaitForSingleObject failed on mutex %q: %w", 42, 2, arg5)
	_ = v9
	if v9 != nil {
		goto L_0698
	}
	// line 31
	// line 65
	// line 106
L_0698:
	// line 107
	return
L_06eb:
	// line 96
	v10 := windows.CloseHandle(4835703278458516699, 16, 2, arg5)
	_ = v10
	// line 97
	// line 98
	return
	return
	// line 68
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/lock.acquireWithOptionalWait.func1.1
// Source: internal/platform/lock/lock_windows.go:71 (VA: 0x1409ca420, Size: 96 bytes)
func _acquireWithOptionalWait_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 71
	// line 72
	// line 5729
	// line 73
	// line 5729
	// line 5732
	// line 5706
	// line 5733
	// line 5706
	// line 5709
	// line 5710
	// line 75
	return
}

// Symbol: as-auto-switcher/internal/platform/lock.acquireWithOptionalWait.func1.2
// Source: internal/platform/lock/lock_windows.go:135 (VA: 0x1409ca3c0, Size: 96 bytes)
func _acquireWithOptionalWait_func1_2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 135
	// line 136
	// line 137
	return
	// line 135
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/lock.isLockedPlatform
// Source: internal/platform/lock/lock_windows.go:163 (VA: 0x1409c9880, Size: 256 bytes)
func isLockedPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 163
	// line 164
	v1 := arg1.Find(arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_00d0
	}
	// line 168
	// line 169
	goto L_009a
L_009a:
	// line 175
	return
L_00d0:
	// line 165
	return
	// line 163
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/lock.isLockedPlatform.func1
// Source: internal/platform/lock/lock_windows.go:169 (VA: 0x1409ca480, Size: 160 bytes)
func _isLockedPlatform_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 169
	// line 170
	// line 171
	// line 173
	v1 := probeSingleMutexOnLockedThread(arg2, arg3, arg4, arg5)
	_ = v1
	// line 174
	return
	return
	// line 169
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/lock.probeSingleMutexOnLockedThread
// Source: internal/platform/lock/lock_windows.go:178 (VA: 0x1409c9980, Size: 576 bytes)
func probeSingleMutexOnLockedThread(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 178
	// line 180
	// line 178
	// line 179
	v1 := windows.UTF16PtrFromString(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 180
	// line 187
	// line 184
	// line 185
	// line 186
	// line 187
	// line 184
	var recv2 any
	v2 := recv2.Call(24, 3, arg4, arg5)
	_ = v2
	// line 189
	if v2 != nil {
		goto L_0155
	}
	// line 190
	v3 := errors.Is(3, arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_0145
	}
	// line 502
	// line 17
	if arg1 < 7 {
		goto L_0138
	}
	// line 191
	if 6659805024160279623 != nil {
		goto L_0138
	}
	// line 103
	// line 1121
	// line 192
	s4 := "Local\\" + 6 + 3 + arg1 + arg1 + arg7
	_ = s4
	// line 193
	v5 := probeSingleMutexOnLockedThread(s4, "Local\\", 6, 3, arg1)
	_ = v5
	return
L_0138:
	// line 195
	return
L_0145:
	// line 198
	return
L_0155:
	// line 184
	// line 202
	// line 206
	v6 := windows.WaitForSingleObject(1, _probeSingleMutexOnLockedThread_func1, 3, arg1)
	_ = v6
	// line 207
	// line 211
	if v6 == nil {
		goto L_0195
	}
	if v6 != 128 {
		goto L_01be
	}
L_0195:
	// line 212
	v7 := windows.ReleaseMutex(1, _probeSingleMutexOnLockedThread_func1, 3, arg1)
	_ = v7
	// line 213
	return
L_01be:
	// line 215
	return
	// line 208
	return
	// line 181
	return
	return
	// line 178
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/lock.probeSingleMutexOnLockedThread.func1
// Source: internal/platform/lock/lock_windows.go:202 (VA: 0x1409ca520, Size: 64 bytes)
func _probeSingleMutexOnLockedThread_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 202
	// line 203
	v1 := windows.CloseHandle(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 204
	return
	// line 202
	goto L_0000
	return
}
