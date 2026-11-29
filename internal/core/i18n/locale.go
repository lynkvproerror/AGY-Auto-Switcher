// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/core/i18n/locale.go).
package i18n

import (
	"sync"
)

// Symbol: as-auto-switcher/internal/core/i18n.SetCurrentLocale
// Source: internal/core/i18n/locale.go:19 (VA: 0x1401b3340, Size: 256 bytes)
func SetCurrentLocale(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 19
	// line 22
	// line 19
	// line 20
	v1 := arg0.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 21
	// line 22
	if arg1 != 2 {
		goto L_007f
	}
	if arg1 != 2 {
		goto L_007f
	}
L_007f:
	// line 25
	// line 26
	return
	return
	// line 19
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/core/i18n.SetCurrentLocale.deferwrap1
// Source: internal/core/i18n/locale.go:21 (VA: 0x1401b3520, Size: 64 bytes)
func _SetCurrentLocale_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 21
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/core/i18n.GetCurrentLocale
// Source: internal/core/i18n/locale.go:29 (VA: 0x1401b3440, Size: 224 bytes)
func GetCurrentLocale(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 29
	// line 30
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004b
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg0, arg3, 1, arg5)
	_ = v1
L_004b:
	// line 31
	// line 32
	return
	return
	// line 29
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/core/i18n.GetCurrentLocale.deferwrap1
// Source: internal/core/i18n/locale.go:31 (VA: 0x1401b3560, Size: 64 bytes)
func _GetCurrentLocale_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 31
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 31
	return
	goto L_0000
	return
}
