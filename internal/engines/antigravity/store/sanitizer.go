// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/store/sanitizer.go).
package store

import (
	"as-auto-switcher/internal/core/storage"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Symbol: as-auto-switcher/internal/engines/antigravity/store.map.init.0
// Source: internal/engines/antigravity/store/sanitizer.go:22 (VA: 0x1405ebea0, Size: 832 bytes)
func init() {
L_0000:
	// line 22
	// line 23
	// line 24
	// line 25
	// line 26
	// line 27
	// line 22
	goto L_0311
L_0311:
	// line 27
	return
	// line 22
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.SanitizeFilename
// Source: internal/engines/antigravity/store/sanitizer.go:39 (VA: 0x1405f7360, Size: 512 bytes)
func SanitizeFilename(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 39
	// line 40
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 41
	// line 45
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 48
	// line 45
	// line 48
	// line 45
	// line 48
	v3 := v2.ReplaceAllString("_", 1)
	_ = v3
	// line 51
	// line 48
	// line 51
	// line 48
	// line 51
	v4 := v3.ReplaceAllString(".", 1)
	_ = v4
	// line 54
	v5 := strings.Trim(v4, ". ", 2, 1)
	_ = v5
	// line 58
	// line 1179
	v6 := strings.Replace(v5, "/", 1)
	_ = v6
	// line 59
	// line 1179
	v7 := strings.Replace(v6, "\\", 1)
	_ = v7
	// line 60
	// line 457
	v8 := filepath.Base(v7, "\\", 1)
	_ = v8
	// line 62
	// line 67
	// line 1127
	// line 21
	if 15 < 5 {
		goto L_0134
	}
	// line 109
	if 474316237358 != nil {
		goto L_0134
	}
	// line 21
	// line 67
L_0134:
	// line 68
	// line 72
	// line 68
	goto L_0185
	// line 69
	s9 := "_" + 1 + v8 + 15 + 1 + -1 + arg7
	_ = s9
L_0185:
	// line 507
	// line 21
	if "_" < 5 {
		goto L_01ac
	}
	// line 72
	if 474316237358 == nil {
		goto L_01c5
	}
L_01ac:
	// line 73
	s10 := s9 + "_" + ".json" + 5 + 474316237358 + -1 + arg7
	_ = s10
L_01c5:
	// line 76
	return
	// line 42
	return
	// line 39
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.SafeAccountPath
// Source: internal/engines/antigravity/store/sanitizer.go:81 (VA: 0x1405f7560, Size: 672 bytes)
func SafeAccountPath(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 81
	// line 82
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 86
	// line 162
	v2 := filepath.abs(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 87
	if arg2 == nil {
		goto L_00f4
	}
	// line 88
	if arg2 == nil {
		goto L_007a
	}
L_007a:
	// line 26
	v3 := fmt.errorf("failed to resolve store directory: %w", 37, 1, arg5)
	_ = v3
	if v3 != nil {
		goto L_00e1
	}
	// line 31
	// line 65
	// line 88
L_00e1:
	return
L_00f4:
	// line 162
	// line 91
	v4 := SanitizeFilename(arg2, arg3, 16, 1, arg5)
	_ = v4
	// line 92
	// line 131
	v5 := filepath.join(v4, 2, 16, 1, arg5)
	_ = v5
	// line 93
	// line 162
	v6 := filepath.abs(v5, 2, 16, 1, arg5)
	_ = v6
	// line 94
	if 2 == nil {
		goto L_01d4
	}
	// line 95
	if 2 == nil {
		goto L_0160
	}
L_0160:
	// line 26
	v7 := fmt.errorf("failed to resolve target path: %w", 33, 1, arg5)
	_ = v7
	if v7 != nil {
		goto L_01c1
	}
	// line 31
	// line 65
	// line 95
L_01c1:
	return
L_01d4:
	// line 162
	// line 99
	v8 := filepath.Rel(1, arg5)
	_ = v8
	// line 100
	if 0 != nil {
		goto L_0217
	}
	// line 17
	goto L_020a
L_020a:
	// line 502
	// line 100
	if 0 != nil {
		goto L_0217
	}
	// line 153
	v9 := filepath.IsAbs(v8, 1, arg5)
	_ = v9
	// line 100
	if v9 == nil {
		goto L_0232
	}
L_0217:
	// line 101
	return
L_0232:
	// line 104
	return
	// line 83
	return
	// line 81
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.GetDefaultStoreDir
// Source: internal/engines/antigravity/store/sanitizer.go:109 (VA: 0x1405f7800, Size: 128 bytes)
func GetDefaultStoreDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 109
	// line 110
	v1 := os.Getwd(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 111
	v2 := os.Executable(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 112
	v3 := os.Getenv("ANTIGRAVITY_STORE_DIR", 21, arg2, arg3, arg4, arg5)
	_ = v3
	// line 131
	// line 102
	v4 := storage.ResolveEngineStoreDir(v3, "antigravity", 11, v1)
	_ = v4
	// line 112
	return
	// line 109
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.GetDefaultRootStoreDir
// Source: internal/engines/antigravity/store/sanitizer.go:117 (VA: 0x1405f7880, Size: 128 bytes)
func GetDefaultRootStoreDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 117
	// line 118
	v1 := os.Getenv("ANTIGRAVITY_STORE_DIR", 21, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 119
	return
	// line 121
	v3 := os.Getwd(arg2, arg3, arg4, arg5)
	_ = v3
	// line 122
	v4 := os.Executable(v3, arg2, arg3, arg4, arg5)
	_ = v4
	// line 127
	v5 := storage.ResolveRootStoreDir(v3, v4, arg4, arg5)
	_ = v5
	// line 123
	return
	// line 117
	goto L_0000
	return
}
