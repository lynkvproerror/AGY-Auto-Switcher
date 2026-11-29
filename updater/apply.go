// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/updater/apply.go).
package updater

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Symbol: as-auto-switcher/updater.BuildMSIHelperScript
// Source: updater/apply.go:31 (VA: 0x140a50500, Size: 1568 bytes)
func BuildMSIHelperScript(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 31
	// line 32
	v1 := cleanAbsPath(arg2, arg3, arg4, arg5)
	_ = v1
	// line 33
	v2 := cleanAbsPath(arg2, arg3, arg4, arg5)
	_ = v2
	// line 34
	// line 35
	// line 26
	v3 := fmt.errorf("%w: staged MSI path is empty", 28, 1)
	_ = v3
	if v3 != nil {
		goto L_00f1
	}
	// line 31
	// line 65
	// line 35
L_00f1:
	return
	// line 37
	if 0 == nil {
		goto L_05f6
	}
	// line 33
	// line 41
	v4 := cleanAbsPath(16, 1)
	_ = v4
	// line 42
	// line 43
	v5 := strings.TrimSpace(16, 1)
	_ = v5
	// line 471
	v6 := filepath.Dir(v1, 16, 1)
	_ = v6
	// line 47
	// line 44
	// line 47
	v7 := fmt.Sprintf("msi_update_%s.log", 17, 1)
	_ = v7
	// line 131
	v8 := filepath.join(v7, 2, 1)
	_ = v8
	// line 50
	v9 := cleanAbsPath(2, 1)
	_ = v9
	// line 51
	// line 52
	// line 131
	v10 := filepath.join(v9, 3, 1)
	_ = v10
	// line 55
	v11 := strings.TrimSpace(3, 1)
	_ = v11
	// line 60
	// line 56
	// line 60
	// line 61
	// line 56
	// line 62
	// line 240
	// line 1245
	v12 := syscall.getCurrentProcessId(v11, 1)
	_ = v12
	// line 65
	// line 25
	// line 1179
	v13 := strings.Replace(v1, "'", 1, "''", 2)
	_ = v13
	// line 25
	// line 1179
	v14 := strings.Replace(v8, "'", 1, "''", 2)
	_ = v14
	// line 25
	// line 1179
	v15 := strings.Replace("'", 1, "''", 2)
	_ = v15
	// line 25
	// line 1179
	v16 := strings.Replace(v10, "'", 1, "''", 2)
	_ = v16
	// line 25
	// line 1179
	v17 := strings.Replace(v11, "'", 1, "''", 2)
	_ = v17
	// line 70
	// line 124
	// line 125
	// line 126
	// line 127
	// line 128
	// line 129
	// line 66
	// line 70
	// line 130
	// line 70
	v18 := fmt.Sprintf("param()", 1866, "'", 7, 2)
	_ = v18
	// line 132
	// line 66
	return
L_05f6:
	// line 38
	return
	// line 31
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.WriteMSIHelperScript
// Source: updater/apply.go:137 (VA: 0x140a50b20, Size: 768 bytes)
func WriteMSIHelperScript(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 137
	// line 138
	v1 := BuildMSIHelperScript(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 139
	if arg2 != nil {
		goto L_02da
	}
	// line 138
	// line 142
	v2 := cleanAbsPath(arg2, arg3, arg4, arg5)
	_ = v2
	// line 143
	// line 471
	v3 := filepath.Dir(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 144
	v4 := os.MkdirAll(v3, 493, arg3, arg4, arg5)
	_ = v4
	if v4 != nil {
		goto L_02c7
	}
	// line 148
	v5 := strings.TrimSpace(493, arg3, arg4, arg5)
	_ = v5
	// line 152
	// line 154
	// line 149
	// line 152
	v6 := fmt.Sprintf("msi_update_helper_%s.ps1", 24, 1, arg5)
	_ = v6
	// line 131
	v7 := filepath.join(v6, 2, 1, arg5)
	_ = v7
	// line 154
	// line 149
	// line 154
	goto L_0236
L_0236:
	// line 155
	v8 := os.WriteFile(v7, 3, 384)
	_ = v8
	if v8 == nil {
		goto L_02aa
	}
	// line 156
	return
L_02aa:
	// line 158
	return
L_02c7:
	// line 145
	return
L_02da:
	// line 140
	return
	// line 137
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.ApplyMSIUpdate
// Source: updater/apply.go:163 (VA: 0x140a50e20, Size: 864 bytes)
func ApplyMSIUpdate(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 163
	// line 164
	v1 := cleanAbsPath(arg2, arg3, arg4, arg5)
	_ = v1
	// line 165
	v2 := os.Stat(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 166
	if arg2 == nil {
		goto L_0053
	}
	goto L_0093
L_0053:
	// line 165
	// line 166
	goto L_0093
L_0093:
	// line 167
	// line 26
	v3 := fmt.errorf("%w: staged MSI unavailable at %s", 32, 2, arg5)
	_ = v3
	if v3 != nil {
		goto L_0158
	}
	// line 31
	// line 65
	// line 167
L_0158:
	return
	// line 170
	v4 := WriteMSIHelperScript(16, 2, arg5)
	_ = v4
	// line 171
	if 16 != nil {
		goto L_0331
	}
	// line 170
	// line 175
	// line 176
	// line 183
	// line 179
	// line 180
	// line 183
	if v4 == nil {
		goto L_0314
	}
	// line 184
	// line 183
	// line 184
	if v4 == nil {
		goto L_028b
	}
	goto L_028e
L_028b:
L_028e:
	// line 26
	v5 := fmt.errorf("launch MSI update helper %s: %w", 31, v4, 2, arg5)
	_ = v5
	if v5 != nil {
		goto L_0301
	}
	// line 31
	// line 65
	// line 184
L_0301:
	return
L_0314:
	// line 186
	return
L_0331:
	// line 172
	return
	// line 163
	goto L_0000
	return
}
