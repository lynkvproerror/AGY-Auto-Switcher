// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/core/storage/paths.go).
package storage

import (
	"as-auto-switcher/internal/platform/paths"
	"os"
	"path/filepath"
	"strings"
)

// Symbol: as-auto-switcher/internal/core/storage.findRepoAccountsStore
// Source: internal/core/storage/paths.go:26 (VA: 0x1405eb560, Size: 352 bytes)
func findRepoAccountsStore(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 26
	// line 27
	goto L_002b
L_0023:
L_002b:
	if arg1 == nil {
		goto L_012b
	}
	// line 28
	// line 131
	v1 := filepath.join(arg0, 2, arg3, arg4, arg5)
	_ = v1
	// line 28
	v2 := os.Stat(v1, 2, arg3, arg4, arg5)
	_ = v2
	if 2 == nil {
		goto L_008e
	}
	goto L_009a
L_008e:
L_009a:
	// line 31
	// line 471
	v3 := filepath.Dir(arg0, arg1, arg3, arg4, arg5)
	_ = v3
	// line 32
	// line 471
	// line 32
	if v3 != nil {
		goto L_012b
	}
	// line 27
	// line 32
	goto L_0023
	// line 29
	// line 131
	v4 := filepath.join(v3, 2, arg3, arg4, arg5)
	_ = v4
	// line 29
	return
L_012b:
	// line 37
	return
	// line 26
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/core/storage.ResolveRootStoreDir
// Source: internal/core/storage/paths.go:50 (VA: 0x1405eb6c0, Size: 960 bytes)
func ResolveRootStoreDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 50
	// line 51
	v1 := os.Getenv("AS_DATA_DIR", 11, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 56
	v3 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v3
	goto L_0258
	// line 57
	// line 471
	v4 := filepath.Dir(arg2, arg3, arg4, arg5)
	_ = v4
	// line 58
	v5 := findRepoAccountsStore(v4, arg3, arg4, arg5)
	_ = v5
	// line 471
	v6 := filepath.Dir(v4, arg3, arg4, arg5)
	_ = v6
	// line 62
	// line 131
	v7 := filepath.join(v6, 2, arg3, arg4, arg5)
	_ = v7
	// line 63
	// line 131
	v8 := filepath.join(v7, 2, arg3, arg4, arg5)
	_ = v8
	// line 61
	// line 63
	goto L_01f5
	// line 17
	v9 := paths.CleanAbs(v7, arg3, arg4, arg5)
	_ = v9
	// line 59
	return
	// line 52
	// line 131
	v10 := filepath.join(v9, 2, arg3, arg4, arg5)
	_ = v10
	// line 17
	v11 := paths.CleanAbs(v10, 2, arg3, arg4, arg5)
	_ = v11
	// line 52
	return
	// line 61
L_01f5:
	// line 65
	v12 := os.Stat(arg3, arg4, arg5)
	_ = v12
	// line 17
	v13 := paths.CleanAbs(arg3, arg4, arg5)
	_ = v13
	// line 66
	return
	// line 71
L_0258:
	v14 := strings.TrimSpace(arg0, arg1, v4, arg3, arg4, arg5)
	_ = v14
	// line 72
	v15 := findRepoAccountsStore(arg0, arg1, v4, arg3, arg4, arg5)
	_ = v15
	// line 77
	// line 457
	v16 := filepath.Base(v4, arg3, arg4, arg5)
	_ = v16
	// line 78
	v17 := strings.EqualFold(v16, "bin", 3, arg4, arg5)
	_ = v17
	if v17 == nil {
		goto L_031f
	}
	// line 471
	v18 := filepath.Dir(v4, "bin", 3, arg4, arg5)
	_ = v18
	// line 79
	// line 131
	v19 := filepath.join(v18, 2, 3, arg4, arg5)
	_ = v19
	// line 17
	v20 := paths.CleanAbs(v19, 2, 3, arg4, arg5)
	_ = v20
	// line 79
	return
L_031f:
	// line 81
	// line 131
	v21 := filepath.join(v20, 2, 3, arg4, arg5)
	_ = v21
	// line 17
	v22 := paths.CleanAbs(v21, 2, 3, arg4, arg5)
	_ = v22
	// line 81
	return
	// line 84
	return
	// line 17
	v23 := paths.CleanAbs(2, 3, arg4, arg5)
	_ = v23
	// line 73
	return
	// line 50
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/core/storage.ResolveEngineStoreDir
// Source: internal/core/storage/paths.go:89 (VA: 0x1405eba80, Size: 288 bytes)
func ResolveEngineStoreDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 89
	// line 90
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 93
	v2 := ResolveRootStoreDir(arg4, arg5, arg6, arg7)
	_ = v2
	// line 94
	// line 95
	return
	// line 97
	// line 131
	v3 := filepath.join(2, arg7, arg4, arg5)
	_ = v3
	// line 97
	return
	// line 17
	v4 := paths.CleanAbs(v3, 2, arg7, arg4, arg5)
	_ = v4
	// line 91
	return
	// line 89
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/core/storage.ResolveCodexStoreDir
// Source: internal/core/storage/paths.go:107 (VA: 0x1405ebba0, Size: 256 bytes)
func ResolveCodexStoreDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 107
	// line 108
	v1 := ResolveEngineStoreDir(arg0, arg1, "codex", 5, arg2, arg3)
	_ = v1
	// line 22
	v2 := paths.DefaultInstallRootDir(v1, "codex", 5, arg2, arg3)
	_ = v2
	// line 111
	// line 112
	// line 131
	v3 := filepath.join(v2, 3, 5, arg2, arg3)
	_ = v3
	// line 112
	return
	// line 114
	return
	// line 109
	return
	// line 107
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/core/storage.ResolveDataRootDir
// Source: internal/core/storage/paths.go:119 (VA: 0x1405ebca0, Size: 352 bytes)
func ResolveDataRootDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 119
	// line 120
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 123
	// line 56
	v2 := filepath.Clean(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 124
	// line 457
	v3 := filepath.Base(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 125
	v4 := strings.EqualFold(v3, "antigravity", 11, arg4, arg5)
	_ = v4
	if v4 == nil {
		goto L_0074
	}
	goto L_008f
L_0074:
	v5 := strings.EqualFold(v3, "codex", 5, arg4, arg5)
	_ = v5
L_008f:
	if v5 == nil {
		goto L_00c9
	}
	// line 126
	// line 471
	v6 := filepath.Dir(v2, "codex", 5, arg4, arg5)
	_ = v6
	// line 457
	v7 := filepath.Base(v6, "codex", 5, arg4, arg5)
	_ = v7
	// line 127
	v8 := strings.EqualFold(v7, "accounts_store", 14, arg4, arg5)
	_ = v8
	if v8 != nil {
		goto L_0113
	}
L_00c9:
	// line 131
	v9 := strings.EqualFold(v3, "accounts_store", 14, arg4, arg5)
	_ = v9
	if v9 == nil {
		goto L_00fe
	}
	// line 471
	v10 := filepath.Dir(v2, "accounts_store", 14, arg4, arg5)
	_ = v10
	// line 132
	return
L_00fe:
	// line 471
	v11 := filepath.Dir(v2, "accounts_store", 14, arg4, arg5)
	_ = v11
	// line 134
	return
L_0113:
	// line 471
	v12 := filepath.Dir(v6, "accounts_store", 14, arg4, arg5)
	_ = v12
	// line 128
	return
	// line 121
	return
	// line 119
	goto L_0000
	return
}
