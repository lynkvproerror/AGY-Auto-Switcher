// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/lock/lock.go).
package lock

import (
	"strings"
	"sync"
)

// acquireResult size=32 bytes
type acquireResult struct {
	guard        *Guard // +0x0
	wasAbandoned bool   // +0x8
	err          error  // +0x10
}

// Guard size=56 bytes
type Guard struct {
	name         string       // +0x0
	wasAbandoned bool         // +0x10
	releaseOnce  sync.Once    // +0x14
	releaseFn    func() error // +0x20
	releaseErr   error        // +0x28
}

// Symbol: as-auto-switcher/internal/platform/lock.(*Guard).Release
// Source: internal/platform/lock/lock.go:45 (VA: 0x1409c8f80, Size: 128 bytes)
// Recovered signature: func() error
func (r *Guard) Release(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 45
	// line 46
	if r == nil {
		goto L_0054
	}
	// line 49
	// line 19
	// line 67
	if r.releaseOnce != nil {
		goto L_0043
	}
	// line 46
	// line 49
	// line 69
	v1 := r.doSlow(arg1, r.releaseOnce, arg3, arg4, arg5)
	_ = v1
	// line 54
L_0043:
	return
L_0054:
	// line 47
	return
	// line 45
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/lock.(*Guard).Release.func1
// Source: internal/platform/lock/lock.go:49 (VA: 0x1409c9bc0, Size: 96 bytes)
func _Guard_Release_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 49
	// line 50
	// line 49
	// line 51
	// line 53
	return
	// line 49
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/lock.TryAcquire
// Source: internal/platform/lock/lock.go:85 (VA: 0x1409c9000, Size: 96 bytes)
func TryAcquire(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 85
	// line 86
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 87
	// line 88
	return
	// line 90
	v2 := tryAcquirePlatform(arg4, arg5)
	_ = v2
	return
	// line 85
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/lock.Acquire
// Source: internal/platform/lock/lock.go:94 (VA: 0x1409c9060, Size: 320 bytes)
func Acquire(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 94
	// line 96
	// line 95
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 96
	// line 95
	// line 99
	if arg0 == nil {
		goto L_0058
	}
	// line 102
	// line 99
	goto L_0066
L_0058:
L_0066:
	// line 102
	if arg1 == nil {
		goto L_008e
	}
	// line 103
	return
L_008e:
	// line 105
	// line 108
	// line 62
	v2 := acquireWithOptionalWait(arg0, arg1, v1, arg4, 1)
	_ = v2
	// line 105
	return
	// line 97
	return
	// line 94
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/lock.IsLocked
// Source: internal/platform/lock/lock.go:112 (VA: 0x1409c91a0, Size: 96 bytes)
func IsLocked(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 112
	// line 113
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 114
	// line 115
	return
	// line 117
	v2 := isLockedPlatform(arg2, arg3, arg4, arg5)
	_ = v2
	return
	// line 112
	goto L_0000
	return
}
