// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/updater/env.go).
package updater

import (
	"as-auto-switcher/internal/platform/paths"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Symbol: as-auto-switcher/updater.cleanAbsPath
// Source: updater/env.go:14 (VA: 0x140a5a940, Size: 160 bytes)
func cleanAbsPath(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 14
	// line 15
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 16
	v2 := strings.Trim(v1, "\"", 1, arg4, arg5)
	_ = v2
	// line 17
	v3 := strings.TrimSpace(v2, "\"", 1, arg4, arg5)
	_ = v3
	// line 18
	// line 21
	// line 56
	v4 := filepath.Clean(v3, "\"", 1, arg4, arg5)
	_ = v4
	// line 162
	v5 := filepath.abs(v4, "\"", 1, arg4, arg5)
	_ = v5
	// line 22
	if "\"" == nil {
		goto L_005d
	}
	// line 25
	return
L_005d:
	// line 23
	return
	// line 19
	return
	// line 14
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.IsDevRepoExecutable
// Source: updater/env.go:40 (VA: 0x140a5a9e0, Size: 448 bytes)
func IsDevRepoExecutable(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 40
	// line 42
	// line 41
	v1 := cleanAbsPath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 42
	// line 471
	v2 := filepath.Dir(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 45
	// line 49
	// line 50
	goto L_006e
	// line 43
	return
L_0061:
	// line 50
L_006e:
	// line 51
	// line 131
	v3 := filepath.join(2, arg3, arg4, arg5)
	_ = v3
	// line 51
	v4 := os.Stat(v3, 2, arg3, arg4, arg5)
	_ = v4
	if 2 != nil {
		goto L_00d6
	}
L_00d6:
	// line 54
	// line 131
	v5 := filepath.join(2, arg3, arg4, arg5)
	_ = v5
	// line 54
	v6 := os.Stat(v5, 2, arg3, arg4, arg5)
	_ = v6
	if 2 == nil {
		goto L_0165
	}
	// line 57
	// line 471
	v7 := filepath.Dir(2, arg3, arg4, arg5)
	_ = v7
	// line 58
	// line 471
	// line 58
	if v7 != nil {
		goto L_0181
	}
	// line 50
	// line 58
	goto L_0061
L_0165:
	// line 55
	return
	// line 52
	return
L_0181:
	// line 63
	return
	// line 40
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.normalizeWindowsInstallPath
// Source: updater/env.go:66 (VA: 0x140a5aba0, Size: 128 bytes)
func normalizeWindowsInstallPath(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 66
	// line 67
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 68
	v2 := strings.Trim(v1, "\"", 1, arg4, arg5)
	_ = v2
	// line 69
	v3 := strings.TrimSpace(v2, "\"", 1, arg4, arg5)
	_ = v3
	// line 70
	// line 71
	return
	// line 76
	v4 := cleanAbsPath("\"", 1, arg4, arg5)
	_ = v4
	return
	// line 66
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.MatchInstallExecutable
// Source: updater/env.go:81 (VA: 0x140a5ac20, Size: 256 bytes)
func MatchInstallExecutable(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 81
	// line 84
	// line 82
	v1 := normalizeWindowsInstallPath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 83
	v2 := normalizeWindowsInstallPath(arg2, arg3, arg4, arg5)
	_ = v2
	// line 84
	// line 85
	return
	// line 87
	// line 131
	v3 := filepath.join(3, arg3, arg4, arg5)
	_ = v3
	// line 87
	v4 := cleanAbsPath(v3, 3, arg3, arg4, arg5)
	_ = v4
	// line 88
	v5 := strings.EqualFold(v1, v4, arg4, arg5)
	_ = v5
	return
	// line 81
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.isPathTranslocated
// Source: updater/env.go:91 (VA: 0x140a5ad20, Size: 128 bytes)
func isPathTranslocated(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 91
	// line 92
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 93
	// line 180
	v2 := filepath.replaceStringByte(v1, 92, 47, arg4, arg5)
	_ = v2
	// line 92
	v3 := strings.ToLower(v2, 92, 47, arg4, arg5)
	_ = v3
	// line 1264
	v4 := strings.Index(v3, "/apptranslocation/", 18, arg4, arg5)
	_ = v4
	// line 63
	// line 93
	return
	// line 91
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.isDirWritable
// Source: updater/env.go:96 (VA: 0x140a5ada0, Size: 224 bytes)
func isDirWritable(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 96
	// line 97
	v1 := cleanAbsPath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 98
	// line 97
	// line 101
	v2 := os.Stat(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 102
	if arg2 != nil {
		goto L_004a
	}
L_004a:
	// line 103
	return
	// line 105
	v3 := os.CreateTemp(v1, ".as-write-probe-*", 17, arg4, arg5)
	_ = v3
	// line 106
	// line 107
	return
	// line 63
	// line 109
	// line 110
	// line 24
	var recv4 any
	v4 := recv4.close(17, arg4, arg5)
	_ = v4
	// line 111
	v5 := os.Remove(17, arg4, arg5)
	_ = v5
	// line 112
	return
	// line 99
	return
	// line 96
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.detectWindowsInstallMode
// Source: updater/env.go:115 (VA: 0x140a5ae80, Size: 448 bytes)
func detectWindowsInstallMode(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 115
	// line 116
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 119
	// line 116
	if arg4 != nil {
		goto L_0074
	}
L_0074:
	// line 123
	// line 119
	// line 123
	// line 124
	if "ProductCode" != nil {
		goto L_00a5
	}
	v2 := strings.TrimSpace(arg2, arg3, "ProductCode", 11, arg5)
	_ = v2
L_00a5:
	// line 125
	return
	// line 127
	// line 128
	if "InstallLocation" != nil {
		goto L_00f9
	}
	// line 127
	// line 128
	v3 := strings.TrimSpace(arg2, arg3, "InstallLocation", 15, arg5)
	_ = v3
L_00f9:
	// line 129
	return
	// line 132
	v4 := normalizeWindowsInstallPath(arg2, arg3, arg5)
	_ = v4
	// line 133
	v5 := MatchInstallExecutable(arg0, arg1, v4, arg5)
	_ = v5
	if v5 == nil {
		goto L_0161
	}
	// line 134
	return
L_0161:
	// line 136
	return
	// line 115
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.DetectInstallMode
// Source: updater/env.go:212 (VA: 0x140a5b040, Size: 192 bytes)
func DetectInstallMode(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 212
	// line 213
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 218
	// line 213
	goto L_005a
	// line 214
	v2 := os.Executable(v1, arg1, arg3, arg4, arg5)
	_ = v2
L_005a:
	// line 13
	v3 := detectWindowsInstallMode(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v3
	// line 218
	return
	// line 212
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.ResolveMSIStagingDir
// Source: updater/env.go:224 (VA: 0x140a5b100, Size: 224 bytes)
func ResolveMSIStagingDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 224
	// line 225
	v1 := cleanAbsPath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 226
	// line 227
	v2 := paths.UpdaterStagingBaseDir(v1, arg2, arg3, arg4, arg5)
	_ = v2
	v3 := cleanAbsPath(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 229
	// line 488
	v4 := os.tempDir(v3, arg2, arg3, arg4, arg5)
	_ = v4
	// line 230
	v5 := cleanAbsPath(v4, arg2, arg3, arg4, arg5)
	_ = v5
	// line 131
	v6 := filepath.join("AS", 2, arg3, arg4, arg5)
	_ = v6
	// line 230
	return
	// line 233
	// line 131
	v7 := filepath.join(v6, 3, arg3, arg4, arg5)
	_ = v7
	// line 233
	return
	// line 224
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.ResolveStagingPaths
// Source: updater/env.go:239 (VA: 0x140a5b1e0, Size: 608 bytes)
func ResolveStagingPaths(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 239
	// line 243
	if arg1 != 3 {
		goto L_0083
	}
	// line 245
	goto L_00f4
L_0083:
	// line 246
	if arg1 != 11 {
		goto L_00b6
	}
	// line 247
	goto L_00f4
L_00b6:
	// line 248
	if arg1 != 13 {
		goto L_00e8
	}
	// line 249
	goto L_00f4
L_00e8:
L_00f4:
	// line 251
	v1 := ResolveStagingPathsForTarget(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	// line 239
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.ResolveStagingPathsForTarget
// Source: updater/env.go:255 (VA: 0x140a5b440, Size: 2720 bytes)
func ResolveStagingPathsForTarget(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 255
	// line 25
	// line 255
	// line 25
	if arg1 != 3 {
		goto L_0080
	}
L_0080:
	if arg1 != 11 {
		goto L_00a3
	}
L_00a3:
	if arg1 != 13 {
		goto L_0923
	}
	// line 256
	// line 259
	v1 := ParseSemVer(arg2, arg3, arg4, arg5)
	_ = v1
	// line 260
	if arg5 != nil {
		goto L_08ef
	}
	// line 263
	// line 19
	v2 := fmt.Sprintf("%d.%d.%d", 8, 3, arg5)
	_ = v2
	// line 25
	// line 268
	if arg1 != 3 {
		goto L_02ce
	}
	// line 269
	v3 := MSIAssetNameForVersion(v2, arg1, 3, arg5)
	_ = v3
	// line 270
	v4 := fmt.Sprintf("msi_update_%s.log", 17, 1, arg5)
	_ = v4
	// line 292
	// line 270
	goto L_05aa
L_02ce:
	// line 271
	if arg1 != 11 {
		goto L_0440
	}
	// line 272
	v5 := strings.TrimSpace(arg1, 3, arg0, arg5)
	_ = v5
	// line 275
	v6 := strings.TrimSpace(arg1, 3, arg0, arg5)
	_ = v6
	// line 272
	// line 275
	// line 278
	v7 := ArchiveAssetNameForTarget(v2)
	_ = v7
	// line 279
	v8 := fmt.Sprintf("archive_update_%s.log", 21, 1)
	_ = v8
	// line 292
	// line 272
	goto L_05aa
	// line 290
	// line 271
	goto L_080c
L_0440:
	// line 280
	// line 281
	v9 := strings.TrimSpace(arg0)
	_ = v9
	// line 284
	v10 := strings.TrimSpace(arg0)
	_ = v10
	// line 281
	// line 284
	// line 287
	v11 := ArchiveAssetNameForTarget(v2)
	_ = v11
	// line 288
	v12 := fmt.Sprintf("archive_update_%s.log", 21, 1)
	_ = v12
	// line 292
L_05aa:
	// line 293
	return
	// line 292
	// line 296
	v13 := ResolveMSIStagingDir(arg6, arg7, v11)
	_ = v13
	// line 299
	s14 := v11 + ".download" + 9 + arg6 + arg7
	_ = s14
	// line 131
	v15 := filepath.join(s14, 2, ".download", 9)
	_ = v15
	// line 300
	// line 131
	v16 := filepath.join(v15, 2, ".download", 9)
	_ = v16
	// line 301
	// line 131
	v17 := filepath.join(v16, 2, ".download", 9)
	_ = v17
	// line 302
	// line 298
	// line 299
	// line 300
	// line 301
	// line 302
	// line 297
	// line 303
	return
	// line 290
	// line 280
	goto L_080c
	// line 290
L_080c:
	// line 26
	v18 := fmt.errorf("%w: unsupported install mode %q", 31, 2)
	_ = v18
	if v18 != nil {
		goto L_08c1
	}
	// line 31
	// line 65
	// line 290
L_08c1:
	return
L_08ef:
	// line 261
	return
L_0923:
	// line 257
	// line 26
	v19 := fmt.errorf("%w: staging is only supported for auto-updatable installs (got %q)", 66, 2)
	_ = v19
	if v19 != nil {
		goto L_09d8
	}
	// line 31
	// line 65
	// line 257
L_09d8:
	return
	// line 255
	goto L_0000
	return
}
