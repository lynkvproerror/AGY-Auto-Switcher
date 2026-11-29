// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/paths/paths.go).
package paths

import (
	"os"
	"path/filepath"
	"strings"
)

// Symbol: as-auto-switcher/internal/platform/paths.CleanAbs
// Source: internal/platform/paths/paths.go:22 (VA: 0x1405d40c0, Size: 128 bytes)
func CleanAbs(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 22
	// line 23
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 24
	// line 23
	// line 162
	v2 := filepath.abs(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 27
	if arg2 == nil {
		goto L_004b
	}
	// line 56
	v3 := filepath.Clean(v1, arg2, arg3, arg4, arg5)
	_ = v3
	// line 30
	return
L_004b:
	// line 28
	return
	// line 25
	return
	// line 22
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/paths.AntigravityCLIDataDir
// Source: internal/platform/paths/paths.go:64 (VA: 0x1405d4140, Size: 608 bytes)
func AntigravityCLIDataDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 64
	// line 65
	v1 := os.Getenv("ANTIGRAVITY_CLI_DATA_DIR", 24, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 771
	// line 68
	// line 488
	v3 := os.tempDir("0", arg2, arg3, arg4, arg5)
	_ = v3
	// line 69
	// line 131
	v4 := filepath.join("as", 2, arg3, arg4, arg5)
	_ = v4
	// line 69
	v5 := CleanAbs(v4, 2, arg3, arg4, arg5)
	_ = v5
	return
	// line 71
	v6 := os.UserHomeDir(v5, 2, arg3, arg4, arg5)
	_ = v6
	if 2 == nil {
		goto L_00af
	}
	goto L_00ce
L_00af:
	v7 := strings.TrimSpace(v6, arg3, arg4, arg5)
	_ = v7
	// line 72
L_00ce:
	// line 71
	if 0 != nil {
		goto L_01c5
	}
	// line 74
	v8 := os.Getenv("HOME", 4, arg3, arg4, arg5)
	_ = v8
	v9 := strings.TrimSpace(v8, arg3, arg4, arg5)
	_ = v9
	// line 77
	v10 := os.Getenv("USERPROFILE", 11, arg3, arg4, arg5)
	_ = v10
	v11 := strings.TrimSpace(v10, arg3, arg4, arg5)
	_ = v11
	// line 78
	// line 131
	v12 := filepath.join(v11, 3, arg3, arg4, arg5)
	_ = v12
	// line 78
	v13 := CleanAbs(v12, 3, arg3, arg4, arg5)
	_ = v13
	return
	// line 80
	return
	// line 75
	// line 131
	v14 := filepath.join(3, arg3, arg4, arg5)
	_ = v14
	// line 75
	v15 := CleanAbs(v14, 3, arg3, arg4, arg5)
	_ = v15
	return
L_01c5:
	// line 72
	v16 := strings.TrimSpace(v15, 3, arg3, arg4, arg5)
	_ = v16
	// line 131
	v17 := filepath.join(v16, 3, arg3, arg4, arg5)
	_ = v17
	// line 72
	v18 := CleanAbs(v17, 3, arg3, arg4, arg5)
	_ = v18
	return
	// line 66
	v19 := CleanAbs(v18, 3, arg3, arg4, arg5)
	_ = v19
	return
	// line 64
	goto L_0000
	return
}
