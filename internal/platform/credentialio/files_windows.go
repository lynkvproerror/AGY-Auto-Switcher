// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/credentialio/files_windows.go).
package credentialio

import (
	"errors"
	"golang.org/x/sys/windows"
	"io/fs"
	"os"
	"path/filepath"
)

// Symbol: as-auto-switcher/internal/platform/credentialio.CheckPath
// Source: internal/platform/credentialio/files_windows.go:17 (VA: 0x1405eaa20, Size: 384 bytes)
func CheckPath(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 17
	// line 18
	// line 162
	v1 := filepath.abs(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 19
	if arg2 != nil {
		goto L_0027
	}
	goto L_0033
L_0027:
	// line 20
	return
L_0033:
	// line 23
	v2 := windows.UTF16PtrFromString(arg2, arg3, arg4, arg5)
	_ = v2
	// line 24
	// line 27
	v3 := windows.GetFileAttributes(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 28
	// line 31
	// line 27
	// line 31
	v4 := errors.Is(arg2, arg3, arg4, arg5)
	_ = v4
	if v4 != nil {
		goto L_00b3
	}
	v5 := errors.Is(arg2, arg3, arg4, arg5)
	_ = v5
	if v5 == nil {
		goto L_00fd
	}
L_00b3:
	// line 34
	// line 471
	v6 := filepath.Dir(arg2, arg3, arg4, arg5)
	_ = v6
	// line 35
	// line 471
	// line 35
	if v6 != nil {
		goto L_010d
	}
	goto L_0033
L_00fd:
	// line 32
	return
L_010d:
	// line 36
	return
	// line 65
	// line 29
	return
	// line 25
	return
	// line 17
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/credentialio.Protect
// Source: internal/platform/credentialio/files_windows.go:42 (VA: 0x1405eaba0, Size: 480 bytes)
func Protect(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 42
	// line 43
	v1 := CheckPath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_019d
	}
	// line 710
	var recv2 any
	v2 := recv2.getInfo(-4, 1, 50, arg3, arg4, arg5)
	_ = v2
	// line 711
	// line 46
	goto L_0062
L_0062:
	// line 47
	if 0 != nil {
		goto L_018e
	}
	// line 54
	v3 := arg3.String(arg4, arg5)
	_ = v3
	s4 := 6 + arg5 + 6 + v3
	_ = s4
	v5 := windows.SecurityDescriptorFromString(s4, 6, arg5)
	_ = v5
	// line 55
	// line 51
	// line 58
	// line 1246
	// line 1247
	v6 := windows.getSecurityDescriptorDacl(v5, 6, arg5)
	_ = v6
	// line 1248
	// line 58
	// line 59
	// line 1248
	if 0 == nil {
		goto L_0147
	}
	// line 60
	return
L_0147:
	// line 58
	// line 62
	v7 := windows.SetNamedSecurityInfo(arg0, arg1, 1, -2147483644)
	_ = v7
	return
	// line 56
	return
L_018e:
	// line 48
	return
L_019d:
	// line 44
	return
	// line 42
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/credentialio.PrivateDir
// Source: internal/platform/credentialio/files_windows.go:66 (VA: 0x1405ead80, Size: 128 bytes)
func PrivateDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 66
	// line 67
	v1 := CheckPath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_005e
	}
	// line 70
	v2 := os.MkdirAll(arg0, arg1, 448, arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0044
	}
	// line 71
	return
L_0044:
	// line 73
	v3 := Protect(arg0, arg1, 1, arg3, arg4, arg5)
	_ = v3
	return
L_005e:
	// line 68
	return
	// line 66
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/credentialio.Read
// Source: internal/platform/credentialio/files_windows.go:76 (VA: 0x1405eae00, Size: 256 bytes)
func Read(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 76
	// line 77
	v1 := CheckPath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_00bf
	}
	// line 80
	v2 := os.Lstat(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 81
	if arg2 != nil {
		goto L_00ad
	}
	// line 84
	v3 := arg3.IsRegular(arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_006c
	}
	// line 87
	v4 := os.ReadFile(arg0, arg1, arg3, arg4, arg5)
	_ = v4
	return
L_006c:
	// line 65
	// line 85
	return
L_00ad:
	// line 82
	return
L_00bf:
	// line 78
	return
	// line 76
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/credentialio.Write
// Source: internal/platform/credentialio/files_windows.go:92 (VA: 0x1405eaf00, Size: 1504 bytes)
func Write(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 92
	// line 93
	// line 92
	// line 93
	v1 := CheckPath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_055e
	}
	// line 96
	// line 471
	v2 := filepath.Dir(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 97
	v3 := os.MkdirAll(v2, 448, arg3, arg4, arg5)
	_ = v3
	if v3 != nil {
		goto L_052c
	}
	// line 100
	v4 := os.CreateTemp(v2, "credential_*.tmp", 16, arg4, arg5)
	_ = v4
	// line 101
	// line 100
	// line 63
	// line 104
	// line 105
	// line 63
	// line 106
	v5 := Protect(16, arg4, arg5)
	_ = v5
	if v5 != nil {
		goto L_04ac
	}
	// line 109
	v6 := v4.Write(arg2, arg3, arg4, arg5)
	_ = v6
	// line 111
	if v6 != arg3 {
		goto L_043e
	}
	// line 114
	v7 := v4.Sync(arg3, arg4, arg5)
	_ = v7
	if v7 != nil {
		goto L_040c
	}
	// line 24
	v8 := v4.close(arg4, arg5)
	_ = v8
	// line 117
	if v8 != nil {
		goto L_03de
	}
	// line 120
	v9 := CheckPath(arg0, arg1, v4, arg4, arg5)
	_ = v9
	if v9 != nil {
		goto L_03ac
	}
	// line 63
	// line 123
	v10 := windows.UTF16PtrFromString(arg4, arg5)
	_ = v10
	// line 124
	// line 123
	// line 127
	v11 := windows.UTF16PtrFromString(arg0, arg1, arg4, arg5)
	_ = v11
	// line 128
	// line 131
	v12 := windows.MoveFileEx(v10, v11, 9, arg4, arg5)
	_ = v12
	if v12 == nil {
		goto L_0327
	}
	// line 132
	goto L_02e1
L_02e1:
	// line 135
	// line 132
	// line 135
	return
L_0327:
	// line 134
	// line 135
	// line 134
	// line 135
	return
	// line 129
	// line 135
	// line 129
	// line 135
	return
	// line 125
	// line 135
	// line 125
	// line 135
	return
L_03ac:
	// line 121
	// line 135
	// line 121
	// line 135
	return
L_03de:
	// line 118
	// line 135
	// line 118
	// line 135
	return
L_040c:
	// line 115
	// line 135
	// line 115
	// line 135
	return
L_043e:
	// line 112
	// line 135
	// line 112
	// line 135
	return
	// line 110
	// line 135
	// line 110
	// line 135
	return
L_04ac:
	// line 107
	// line 135
	// line 107
	// line 135
	return
	// line 104
	// line 135
	return
	// line 102
	// line 135
	// line 102
	// line 135
	return
L_052c:
	// line 98
	// line 135
	// line 98
	// line 135
	return
L_055e:
	// line 94
	// line 135
	// line 94
	// line 135
	return
	// line 92
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/credentialio.Write.deferwrap1
// Source: internal/platform/credentialio/files_windows.go:104 (VA: 0x1405eb520, Size: 64 bytes)
func _Write_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 104
	v1 := os.Remove(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/credentialio.Write.deferwrap2
// Source: internal/platform/credentialio/files_windows.go:105 (VA: 0x1405eb4e0, Size: 64 bytes)
func _Write_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 105
	// line 21
	// line 24
	v1 := arg1.close(arg3, arg4, arg5)
	_ = v1
	// line 105
	return
	goto L_0000
	return
}
