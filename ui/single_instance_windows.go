// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/single_instance_windows.go).
package ui

import (
	"golang.org/x/sys/windows"
)

// SingleInstanceLock size=8 bytes
type SingleInstanceLock struct {
	handle uintptr // +0x0
}

// Symbol: as-auto-switcher/ui.TryAcquireSingleInstance
// Source: ui/single_instance_windows.go:42 (VA: 0x140a87680, Size: 1120 bytes)
func TryAcquireSingleInstance(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 42
	// line 101
	// line 43
	// line 101
	v1 := windows.StringToUTF16("Global\\AS_Auto_Switcher_SingleInstance_Mutex", 44, arg2, arg3, arg4, arg5)
	_ = v1
	// line 44
	var recv2 any
	v2 := recv2.Call(24, 3, arg4, arg5)
	_ = v2
	// line 46
	if 3 == nil {
		goto L_0089
	}
	goto L_00a2
L_0089:
L_00a2:
	if v2 != nil {
		goto L_03fc
	}
	// line 47
	// line 101
	v3 := windows.StringToUTF16(arg0, arg1, 3, arg4, arg5)
	_ = v3
	// line 48
	var recv4 any
	v4 := recv4.Call(16, 2, arg4, arg5)
	_ = v4
	// line 49
	if v4 == nil {
		goto L_03b1
	}
	// line 48
	// line 50
	v5 := new(uint32)
	_ = v5
	// line 51
	var recv6 any
	v6 := recv6.Call(16, 2, arg4, arg5)
	_ = v6
	// line 52
	v7 := v5.Find(2, arg4, arg5)
	_ = v7
	if v7 != nil {
		goto L_01c8
	}
	// line 53
	var recv8 any
	v8 := recv8.Call(8, 1, arg4, arg5)
	_ = v8
L_01c8:
	// line 56
	var recv9 any
	v9 := recv9.Call(8, 1, arg4, arg5)
	_ = v9
	// line 57
	if v9 != nil {
		goto L_02be
	}
	// line 58
	v10 := windows.UTF16PtrFromString("AS_Auto_Switcher_RestoreFromTray", 32, 1, arg4, arg5)
	_ = v10
	// line 59
	var recv11 any
	v11 := recv11.Call(8, 1, arg4, arg5)
	_ = v11
	if v11 == nil {
		goto L_03b1
	}
	// line 60
	var recv12 any
	v12 := recv12.Call(32, 4, arg4, arg5)
	_ = v12
	goto L_03b1
L_02be:
	// line 64
	var recv13 any
	v13 := recv13.Call(8, 1, arg4, arg5)
	_ = v13
	if v13 == nil {
		goto L_033b
	}
	// line 65
	var recv14 any
	v14 := recv14.Call(16, 2, arg4, arg5)
	_ = v14
	goto L_037a
L_033b:
	// line 67
	var recv15 any
	v15 := recv15.Call(16, 2, arg4, arg5)
	_ = v15
L_037a:
	// line 69
	var recv16 any
	v16 := recv16.Call(8, 1, arg4, arg5)
	_ = v16
L_03b1:
	// line 72
	if v2 == nil {
		goto L_03f2
	}
	// line 73
	var recv17 any
	v17 := recv17.Call(8, 1, arg4, arg5)
	_ = v17
L_03f2:
	// line 75
	return
L_03fc:
	// line 78
	return
	// line 101
	// line 42
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*SingleInstanceLock).Release
// Source: ui/single_instance_windows.go:81 (VA: 0x140a87ae0, Size: 128 bytes)
// Recovered signature: func()
func (r *SingleInstanceLock) Release(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 81
	// line 82
	if r == nil {
		goto L_0064
	}
	if r.handle == 0 {
		goto L_0064
	}
	// line 83
	var recv1 any
	v1 := recv1.Call(8, 1, arg4, arg5)
	_ = v1
	// line 84
	r.handle = 0
L_0064:
	// line 86
	return
	// line 81
	goto L_0000
	return
}
