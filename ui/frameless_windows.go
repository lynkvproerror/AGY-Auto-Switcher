// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/frameless_windows.go).
package ui

import (
	"as-auto-switcher/internal/platform/window"
)

// Symbol: as-auto-switcher/ui.bindMainWindowHandle
// Source: ui/frameless_windows.go:21 (VA: 0x140a812a0, Size: 224 bytes)
func bindMainWindowHandle(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 21
	// line 22
	if arg0 == nil {
		goto L_002b
	}
	goto L_002e
L_002b:
L_002e:
	v1 := window.BindMainWindow(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	// line 17
	v2 := window.GetMainHandle(v1, arg0, arg3, arg4, arg5)
	_ = v2
	// line 23
	if v2 != nil {
		goto L_0067
	}
	// line 22
	// line 24
	if arg0 == nil {
		goto L_006d
	}
	goto L_0086
L_0067:
	// line 32
	return
L_006d:
	// line 24
	// line 25
	goto L_0067
L_0086:
	// line 24
	goto L_006d
	goto L_006d
	// line 21
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.bindMainWindowHandle.func1
// Source: ui/frameless_windows.go:25 (VA: 0x140a9ef20, Size: 96 bytes)
func _bindMainWindowHandle_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 25
	// line 26
	if arg0 != nil {
		goto L_002e
	}
	// line 27
	// line 13
	v1 := window.SetMainHandle(arg1, arg3, arg4, arg5)
	_ = v1
L_002e:
	// line 29
	return
	// line 25
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.installFramelessWindowHooks
// Source: ui/frameless_windows.go:34 (VA: 0x140a81380, Size: 864 bytes)
func installFramelessWindowHooks(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 34
	// line 35
	if arg0 == nil {
		goto L_0325
	}
	// line 50
	// line 43
	goto L_00b2
L_00b2:
	// line 44
	goto L_00fe
L_00fe:
	// line 45
	goto L_014a
L_014a:
	// line 46
	goto L_0196
L_0196:
	// line 47
	goto L_01e2
L_01e2:
	// line 48
	goto L_0232
L_0232:
	// line 49
	goto L_0281
L_0281:
	// line 50
	goto L_02d2
L_02d2:
	// line 38
	// line 119
	v1 := window.installFramelessSubclassPlatform(arg0, arg3, arg4, arg5)
	_ = v1
	// line 52
	return
L_0325:
	// line 36
	return
	// line 34
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.installFramelessWindowHooks.func1
// Source: ui/frameless_windows.go:44 (VA: 0x140a9dbc0, Size: 64 bytes)
func _installFramelessWindowHooks_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 44
	var recv1 any
	v1 := recv1.handleWindowSizingChange(1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.installFramelessWindowHooks.func2
// Source: ui/frameless_windows.go:45 (VA: 0x140a9db80, Size: 64 bytes)
func _installFramelessWindowHooks_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 45
	v1 := arg2.handleWindowSizingChange(arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.ToggleMaximizeNativeWindow
// Source: ui/frameless_windows.go:73 (VA: 0x140a816e0, Size: 32 bytes)
func ToggleMaximizeNativeWindow(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 73
	// line 74
	// line 144
	v1 := window.toggleMaximizePlatform(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 75
	return
	// line 73
	goto L_0000
	return
}
