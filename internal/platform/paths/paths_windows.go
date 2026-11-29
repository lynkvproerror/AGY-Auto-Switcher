// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/paths/paths_windows.go).
package paths

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Symbol: as-auto-switcher/internal/platform/paths.DefaultInstallRootDir
// Source: internal/platform/paths/paths_windows.go:15 (VA: 0x1405d43a0, Size: 448 bytes)
func DefaultInstallRootDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 15
	// line 16
	v1 := os.Getenv("LOCALAPPDATA", 12, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 19
	v3 := os.UserCacheDir(v2, arg2, arg3, arg4, arg5)
	_ = v3
	if arg2 == nil {
		goto L_0049
	}
	goto L_0068
L_0049:
	v4 := strings.TrimSpace(v3, arg3, arg4, arg5)
	_ = v4
	// line 20
L_0068:
	// line 19
	if 0 != nil {
		goto L_00df
	}
	// line 22
	v5 := os.UserConfigDir(v3, arg3, arg4, arg5)
	_ = v5
	if 0 != nil {
		goto L_008a
	}
	v6 := strings.TrimSpace(v5, arg3, arg4, arg5)
	_ = v6
L_008a:
	// line 25
	return
	// line 23
	// line 131
	v7 := filepath.join(2, arg3, arg4, arg5)
	_ = v7
	// line 23
	v8 := CleanAbs(v7, 2, arg3, arg4, arg5)
	_ = v8
	return
L_00df:
	// line 20
	// line 131
	v9 := filepath.join(v8, 3, arg3, arg4, arg5)
	_ = v9
	// line 20
	v10 := CleanAbs(v9, 3, arg3, arg4, arg5)
	_ = v10
	return
	// line 17
	// line 131
	v11 := filepath.join(v10, 3, arg3, arg4, arg5)
	_ = v11
	// line 17
	v12 := CleanAbs(v11, 3, arg3, arg4, arg5)
	_ = v12
	return
	// line 15
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/paths.ChromeUserDataDirs
// Source: internal/platform/paths/paths_windows.go:29 (VA: 0x1405d4560, Size: 256 bytes)
func ChromeUserDataDirs(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 29
	// line 30
	v1 := os.Getenv("LOCALAPPDATA", 12, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 31
	// line 35
	// line 131
	v3 := filepath.join(v2, 4, arg3, arg4, arg5)
	_ = v3
	// line 34
	goto L_00d3
L_00d3:
	return
	// line 32
	return
	// line 29
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/paths.AntigravityAppStoragePath
// Source: internal/platform/paths/paths_windows.go:40 (VA: 0x1405d4660, Size: 192 bytes)
func AntigravityAppStoragePath(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 40
	// line 41
	v1 := os.Getenv("ANTIGRAVITY_APP_STORAGE_PATH", 28, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 44
	v3 := os.Getenv("APPDATA", 7, arg2, arg3, arg4, arg5)
	_ = v3
	v4 := strings.TrimSpace(v3, arg2, arg3, arg4, arg5)
	_ = v4
	// line 45
	// line 46
	return
	// line 48
	// line 131
	v5 := filepath.join(3, arg3, arg4, arg5)
	_ = v5
	// line 48
	return
	// line 42
	v6 := CleanAbs(v5, 3, arg3, arg4, arg5)
	_ = v6
	return
	// line 40
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/paths.AntigravityAppBinaryCandidates
// Source: internal/platform/paths/paths_windows.go:52 (VA: 0x1405d4720, Size: 800 bytes)
func AntigravityAppBinaryCandidates(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 52
	// line 54
	v1 := os.Getenv("ANTIGRAVITY_APP_PATH", 20, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	goto L_0072
	// line 55
	v3 := CleanAbs(arg3, arg4, arg5)
	_ = v3
L_0072:
	// line 57
	v4 := os.Getenv("LOCALAPPDATA", 12, arg3, arg4, arg5)
	_ = v4
	v5 := strings.TrimSpace(v4, arg3, arg4, arg5)
	_ = v5
	// line 60
	// line 57
	goto L_01a9
	// line 58
	// line 131
	v6 := filepath.join(v5, 4, arg3, arg5)
	_ = v6
	// line 58
	if 2 < 1 {
		goto L_014c
	}
	goto L_017f
L_014c:
	// line 131
	// line 58
L_017f:
L_01a9:
	// line 60
	v7 := os.Getenv("ProgramFiles", 12, 2, 1)
	_ = v7
	v8 := strings.TrimSpace(v7, 2, 1)
	_ = v8
	// line 63
	// line 60
	goto L_02c1
	// line 61
	// line 131
	v9 := filepath.join(v8, 3, 1)
	_ = v9
	// line 61
	if 2 < 1 {
		goto L_0264
	}
	goto L_0297
L_0264:
	// line 131
	// line 61
L_0297:
L_02c1:
	// line 63
	if 0 >= 1 {
		goto L_02ec
	}
L_02ec:
	return
	// line 52
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/paths.AntigravityCLIBinaryCandidates
// Source: internal/platform/paths/paths_windows.go:67 (VA: 0x1405d4a40, Size: 1344 bytes)
func AntigravityCLIBinaryCandidates(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 67
	// line 69
	// line 82
	v1 := os.Getenv("ANTIGRAVITY_CLI_BIN", 19, 3, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, 3, arg3, arg4, arg5)
	_ = v2
	goto L_0175
	// line 71
	v3 := CleanAbs(arg3, arg4, arg5)
	_ = v3
	// line 72
	// line 83
	goto L_0175
	// line 71
	// line 75
	v4 := strings.ToLower(arg3, arg4, arg5)
	_ = v4
	// line 76
	goto L_0175
	// line 77
	// line 78
L_0175:
	// line 85
	v5 := os.Getenv("LOCALAPPDATA", 12, 1, arg5)
	_ = v5
	v6 := strings.TrimSpace(v5, 1, arg5)
	_ = v6
	// line 88
	// line 85
	goto L_0358
	// line 86
	// line 131
	v7 := filepath.join(4, arg5)
	_ = v7
	// line 71
	v8 := CleanAbs(v7, 4, arg5)
	_ = v8
	// line 72
	// line 86
	goto L_0358
	// line 71
	// line 75
	v9 := strings.ToLower(1, 2, arg5)
	_ = v9
	// line 76
	// line 86
	// line 76
	goto L_0358
	// line 77
	// line 78
	if 2 < 1 {
		goto L_02fa
	}
	goto L_0313
L_02fa:
L_0313:
	goto L_0354
L_0354:
L_0358:
	// line 88
	// line 29
	v10 := exec.lookPath("agy.exe", 7, 2, arg5)
	_ = v10
	// line 88
	if 2 == nil {
		goto L_0389
	}
	goto L_03ae
L_0389:
	// line 29
	// line 88
	v11 := strings.TrimSpace(v10, arg5)
	_ = v11
	// line 71
L_03ae:
	// line 88
	if 0 != nil {
		goto L_03cc
	}
	// line 91
	// line 88
	goto L_04e9
L_03cc:
	// line 71
	v12 := CleanAbs(1, 2, arg5)
	_ = v12
	// line 72
	// line 89
	goto L_04e9
	// line 71
	// line 75
	v13 := strings.ToLower(1, 2, arg5)
	_ = v13
	// line 76
	// line 89
	// line 76
	goto L_04e9
	// line 77
	// line 78
	if 2 < 1 {
		goto L_048f
	}
	goto L_04a8
L_048f:
L_04a8:
	goto L_04e5
L_04e5:
L_04e9:
	// line 91
	if 0 >= "agy." {
		goto L_0511
	}
L_0511:
	return
	// line 67
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/paths.CodexBinaryCandidates
// Source: internal/platform/paths/paths_windows.go:96 (VA: 0x1405d4f80, Size: 736 bytes)
func CodexBinaryCandidates(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 96
	// line 98
	v1 := os.Getenv("CODEX_CLI_PATH", 14, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	goto L_006e
	// line 99
	v3 := CleanAbs(arg3, arg4, arg5)
	_ = v3
L_006e:
	// line 101
	v4 := os.Getenv("LOCALAPPDATA", 12, 2, arg3, arg4, arg5)
	_ = v4
	v5 := strings.TrimSpace(v4, 2, arg3, arg4, arg5)
	_ = v5
	// line 115
	// line 101
	goto L_027f
	// line 102
	// line 131
	v6 := filepath.join(2, 6, arg3, arg4, arg5)
	_ = v6
	// line 232
	v7 := filepath.globWithLimit(v6, arg3, arg4, arg5)
	_ = v7
	// line 103
	if arg3 == nil {
		goto L_0179
	}
	goto L_027f
L_0179:
	goto L_027f
	// line 232
	// line 104
	v8 := sort.Slice(2, 1, arg3, arg4, arg5)
	_ = v8
	// line 112
	if 2 < nil {
		goto L_0212
	}
	goto L_022f
L_0212:
L_022f:
L_027f:
	// line 115
	if 0 >= nil {
		goto L_02b1
	}
L_02b1:
	return
	// line 96
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/paths.CodexBinaryCandidates.func1
// Source: internal/platform/paths/paths_windows.go:104 (VA: 0x1405d5300, Size: 384 bytes)
func _CodexBinaryCandidates_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 104
	// line 105
	if arg0 >= nil {
		goto L_0153
	}
	// line 104
	// line 105
	// line 104
	// line 105
	v1 := os.Stat(arg3, arg4, arg5)
	_ = v1
	// line 106
	if arg1 >= nil {
		goto L_014e
	}
	// line 105
	// line 106
	v2 := os.Stat(arg3, arg5)
	_ = v2
	// line 107
	// line 110
	return
	// line 106
	// line 108
	var recv3 any
	v3 := recv3.After()
	_ = v3
	return
L_014e:
	// line 106
L_0153:
	// line 105
	// line 104
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/paths.UpdaterStagingBaseDir
// Source: internal/platform/paths/paths_windows.go:120 (VA: 0x1405d5260, Size: 160 bytes)
func UpdaterStagingBaseDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 120
	// line 121
	v1 := os.Getenv("LOCALAPPDATA", 12, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 124
	v3 := os.UserCacheDir(v2, arg2, arg3, arg4, arg5)
	_ = v3
	if arg2 != nil {
		goto L_004a
	}
	v4 := strings.TrimSpace(v3, arg2, arg3, arg4, arg5)
	_ = v4
L_004a:
	// line 488
	v5 := os.tempDir(v4, arg2, arg3, arg4, arg5)
	_ = v5
	// line 127
	v6 := CleanAbs(v5, arg2, arg3, arg4, arg5)
	_ = v6
	return
	// line 125
	v7 := CleanAbs(v3, arg2, arg3, arg4, arg5)
	_ = v7
	return
	// line 122
	v8 := CleanAbs(v7, arg2, arg3, arg4, arg5)
	_ = v8
	return
	// line 120
	goto L_0000
	return
}
