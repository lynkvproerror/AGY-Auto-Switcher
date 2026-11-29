// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/updater/semver.go).
package updater

import (
	"fmt"
	"strconv"
	"strings"
)

// Symbol: as-auto-switcher/updater.NormalizeVersionString
// Source: updater/semver.go:51 (VA: 0x140a5caa0, Size: 160 bytes)
func NormalizeVersionString(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 51
	// line 52
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 17
	goto L_0027
L_0027:
	// line 502
	// line 53
	if 0 == nil {
		goto L_0032
	}
	goto L_0044
L_0032:
	// line 502
	// line 17
	goto L_0044
L_0044:
	// line 53
	if 0 == nil {
		goto L_0061
	}
	// line 54
L_0061:
	// line 56
	return
	// line 54
	// line 51
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.ParseSemVer
// Source: updater/semver.go:60 (VA: 0x140a5cb40, Size: 2144 bytes)
func ParseSemVer(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 60
	// line 62
	// line 60
	// line 61
	v1 := NormalizeVersionString(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 62
	// line 63
	// line 26
	v2 := fmt.errorf("%w: empty version string", 24, arg2, 1)
	_ = v2
	if v2 != nil {
		goto L_00e1
	}
	// line 31
	// line 65
	// line 63
L_00e1:
	return
	// line 66
	// line 342
	v3 := strings.genSplit(".", 1, -1)
	_ = v3
	// line 67
	// line 71
	// line 72
	goto L_024d
	// line 68
	// line 26
	v4 := fmt.errorf("%w: %q must have 3 dot-separated parts", 38, 2, -1)
	_ = v4
	if v4 != nil {
		goto L_0204
	}
	// line 31
	// line 65
	// line 68
L_0204:
	return
L_0234:
	// line 88
	// line 72
L_024d:
	// line 73
	// line 72
	// line 76
	goto L_0280
	// line 79
L_0280:
	if 0 >= nil {
		goto L_029e
	}
	// line 80
	goto L_0645
L_029e:
	// line 72
	// line 84
	v5 := strconv.Atoi(16)
	_ = v5
	// line 85
	if v5 >= nil {
		goto L_0234
	}
	goto L_0734
	// line 77
	// line 26
	v6 := fmt.errorf("%w: leading zero in segment %q of %q", 36, 3, 16)
	_ = v6
	if v6 != nil {
		goto L_03ae
	}
	// line 31
	// line 65
	// line 77
L_03ae:
	return
	// line 74
	// line 26
	v7 := fmt.errorf("%w: empty segment in %q", 23, 2, 16)
	_ = v7
	if v7 != nil {
		goto L_04a1
	}
	// line 31
	// line 65
	// line 74
L_04a1:
	return
	// line 91
	// line 92
	// line 93
	// line 94
	// line 96
	// line 19
	v8 := fmt.Sprintf("%d.%d.%d", 8, 3, 16)
	_ = v8
	// line 96
	// line 97
	return
L_0645:
	// line 81
	// line 26
	v9 := fmt.errorf("%w: non-digit character in %q", 29, 2)
	_ = v9
	if v9 != nil {
		goto L_0704
	}
	// line 31
	// line 65
	// line 81
L_0704:
	return
L_0734:
	// line 86
	// line 26
	v10 := fmt.errorf("%w: invalid integer in %q", 25, 2, 16)
	_ = v10
	if v10 != nil {
		goto L_07f8
	}
	// line 31
	// line 65
	// line 86
L_07f8:
	return
	// line 60
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.IsRemoteNewer
// Source: updater/semver.go:101 (VA: 0x140a5d3a0, Size: 1152 bytes)
func IsRemoteNewer(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 101
	// line 103
	// line 101
	// line 102
	v1 := ParseSemVer(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 103
	if arg5 == nil {
		goto L_0197
	}
	// line 104
	if arg5 == nil {
		goto L_00d8
	}
L_00d8:
	// line 26
	v2 := fmt.errorf("local version: %w", 17, arg2, 1)
	_ = v2
	if v2 != nil {
		goto L_0141
	}
	// line 31
	// line 65
	// line 104
L_0141:
	return
L_0197:
	// line 106
	v3 := ParseSemVer(arg2, arg3)
	_ = v3
	// line 107
	// line 108
	// line 26
	v4 := fmt.errorf("remote version: %w", 18, 1)
	_ = v4
	if v4 != nil {
		goto L_0281
	}
	// line 31
	// line 65
	// line 108
L_0281:
	return
	// line 110
	// line 47
	// line 24
	// line 25
	// line 24
	if v1 == nil {
		goto L_036c
	}
	// line 25
	if v1 <= nil {
		goto L_0365
	}
	// line 47
	goto L_03b9
L_0365:
	goto L_03b9
L_036c:
	// line 30
	// line 31
	// line 30
	// line 31
	// line 47
	goto L_03b9
	goto L_03b9
	// line 36
	// line 37
	// line 36
	if arg2 == nil {
		goto L_03b7
	}
	// line 37
	if arg2 <= nil {
		goto L_03b0
	}
	// line 47
	goto L_03b9
L_03b0:
	goto L_03b9
L_03b7:
L_03b9:
	// line 110
	// line 47
	// line 110
	return
	// line 101
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.MSIAssetNameForVersion
// Source: updater/semver.go:115 (VA: 0x140a5d820, Size: 416 bytes)
func MSIAssetNameForVersion(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 115
	// line 116
	v1 := ParseSemVer(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 117
	if arg5 == nil {
		goto L_0061
	}
	// line 118
	return
L_0061:
	// line 120
	// line 19
	v2 := fmt.Sprintf("%d.%d.%d", 8, 3, arg5)
	_ = v2
	// line 120
	s3 := 17 + v2 + "-windows-amd64" + 14 + ".msi"
	_ = s3
	return
	// line 115
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.ArchiveAssetNameForTarget
// Source: updater/semver.go:125 (VA: 0x140a5d9c0, Size: 1344 bytes)
func ArchiveAssetNameForTarget(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 125
	// line 127
	// line 126
	v1 := ParseSemVer(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 127
	if arg5 != nil {
		goto L_04cb
	}
	// line 130
	v2 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 131
	v4 := strings.TrimSpace(arg4, arg5, arg2, arg3)
	_ = v4
	v5 := strings.ToLower(v4, arg2, arg3, arg4, arg5)
	_ = v5
	// line 133
	goto L_03f4
	// line 138
	// line 131
	// line 138
	// line 142
	// line 19
	v6 := fmt.Sprintf("%d.%d.%d", 8, 3, arg5)
	_ = v6
	// line 142
	v7 := fmt.Sprintf("%s%s-%s-%s%s", 12, ".tar.gz", 5, arg5)
	_ = v7
	return
	// line 140
	// line 26
	v8 := fmt.errorf("%w: unsupported archive arch %q", 31, 2, arg5)
	_ = v8
	if v8 != nil {
		goto L_03e1
	}
	// line 31
	// line 65
	// line 140
L_03e1:
	return
L_03f4:
	// line 135
	// line 26
	v9 := fmt.errorf("%w: unsupported archive OS %q", 29, 2, arg5)
	_ = v9
	if v9 != nil {
		goto L_04b8
	}
	// line 31
	// line 65
	// line 135
L_04b8:
	return
L_04cb:
	// line 128
	return
	// line 125
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.AssetNameForTarget
// Source: updater/semver.go:147 (VA: 0x140a5df00, Size: 896 bytes)
func AssetNameForTarget(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 147
	// line 156
	// line 148
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 149
	v3 := strings.TrimSpace(arg4, arg5, arg2, arg3)
	_ = v3
	v4 := strings.ToLower(v3, arg2, arg3, arg4, arg5)
	_ = v4
	// line 156
	goto L_0232
	// line 157
	v5 := ArchiveAssetNameForTarget(arg0, arg1, v2, v4)
	_ = v5
	return
	// line 151
	// line 152
	// line 153
	// line 26
	v6 := fmt.errorf("%w: unsupported windows arch %q", 31, 2)
	_ = v6
	if v6 != nil {
		goto L_0201
	}
	// line 31
	// line 65
	// line 153
L_0201:
	return
	// line 155
	v7 := MSIAssetNameForVersion(arg0, arg1, 16, 2)
	_ = v7
	return
L_0232:
	// line 159
	// line 26
	v8 := fmt.errorf("%w: unsupported target %s/%s", 28, 3)
	_ = v8
	if v8 != nil {
		goto L_030b
	}
	// line 31
	// line 65
	// line 159
L_030b:
	return
	// line 147
	goto L_0000
	return
}
