// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/wincred/file_fallback.go).
package wincred

import (
	"as-auto-switcher/internal/engines/antigravity/model"
	"as-auto-switcher/internal/platform/paths"
	"bytes"
	json "encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.hasExplicitCLITokenPathOverride
// Source: internal/engines/antigravity/wincred/file_fallback.go:39 (VA: 0x1405fa3c0, Size: 192 bytes)
func hasExplicitCLITokenPathOverride(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 39
	// line 40
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0040
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg0, arg3, arg4, arg5)
	_ = v1
	// line 94
L_0040:
	// line 42
	// line 41
	// line 94
	// line 120
	if -1 < nil {
		goto L_005f
	}
	// line 41
	// line 120
	goto L_0078
L_005f:
	// line 41
	// line 122
	v2 := v1.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 41
L_0078:
	// line 43
	goto L_009e
	v3 := os.Getenv("ANTIGRAVITY_CLI_TOKEN_FILE", 26, arg3, arg4, arg5)
	_ = v3
	v4 := strings.TrimSpace(v3, arg3, arg4, arg5)
	_ = v4
L_009e:
	return
	// line 39
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.DefaultCLIFileTokenPath
// Source: internal/engines/antigravity/wincred/file_fallback.go:49 (VA: 0x1405fa480, Size: 288 bytes)
func DefaultCLIFileTokenPath(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 49
	// line 50
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0040
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg0, arg3, arg4, arg5)
	_ = v1
	// line 94
L_0040:
	// line 51
	// line 52
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0080
	}
	// line 51
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 54
	// line 53
L_0080:
	// line 56
	v3 := os.Getenv("ANTIGRAVITY_CLI_TOKEN_FILE", 26, -1, arg3, arg4, arg5)
	_ = v3
	v4 := strings.TrimSpace(v3, -1, arg3, arg4, arg5)
	_ = v4
	// line 59
	v5 := paths.AntigravityCLIDataDir(v4, -1, arg3, arg4, arg5)
	_ = v5
	// line 60
	// line 61
	return
	// line 63
	// line 131
	v6 := filepath.join(2, arg3, arg4, arg5)
	_ = v6
	// line 63
	return
	// line 57
	return
	// line 54
	return
	// line 49
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.DefaultFileTokenPath
// Source: internal/engines/antigravity/wincred/file_fallback.go:69 (VA: 0x1405fa5a0, Size: 480 bytes)
func DefaultFileTokenPath(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 69
	// line 70
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004c
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg0, arg3, arg4, arg5)
	_ = v1
	// line 94
L_004c:
	// line 71
	// line 72
	// line 94
	// line 120
	if -1 >= nil {
		goto L_008f
	}
	// line 71
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 74
	// line 73
L_008f:
	// line 76
	v3 := os.Getenv("ANTIGRAVITY_STANDALONE_TOKEN_FILE", 33, -1, arg3, arg4, arg5)
	_ = v3
	v4 := strings.TrimSpace(v3, -1, arg3, arg4, arg5)
	_ = v4
	// line 771
	// line 79
	// line 488
	v5 := os.tempDir("0", -1, arg3, arg4, arg5)
	_ = v5
	// line 80
	// line 131
	v6 := filepath.join("jet", 3, arg3, arg4, arg5)
	_ = v6
	// line 80
	return
	// line 82
	v7 := os.UserHomeDir(v6, 3, arg3, arg4, arg5)
	_ = v7
	// line 83
	if 3 != nil {
		goto L_014c
	}
	// line 82
	// line 83
	v8 := strings.TrimSpace(v7, 3, arg3, arg4, arg5)
	_ = v8
L_014c:
	// line 84
	return
	// line 86
	// line 131
	v9 := filepath.join(3, arg3, arg4, arg5)
	_ = v9
	// line 86
	return
	// line 77
	return
	// line 74
	return
	// line 69
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.ReadFileFallbackToken
// Source: internal/engines/antigravity/wincred/file_fallback.go:90 (VA: 0x1405fa780, Size: 64 bytes)
func ReadFileFallbackToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 90
	// line 91
	v1 := DefaultFileTokenPath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := readTokenFileAt(v1, arg2, arg3, arg4, arg5)
	_ = v2
	return
	// line 90
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.ReadCLIFileFallbackToken
// Source: internal/engines/antigravity/wincred/file_fallback.go:95 (VA: 0x1405fa7c0, Size: 64 bytes)
func ReadCLIFileFallbackToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 95
	// line 96
	v1 := DefaultCLIFileTokenPath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := readTokenFileAt(v1, arg2, arg3, arg4, arg5)
	_ = v2
	return
	// line 95
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.readTokenFileAt
// Source: internal/engines/antigravity/wincred/file_fallback.go:99 (VA: 0x1405fa800, Size: 416 bytes)
func readTokenFileAt(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 99
	// line 100
	if arg1 == nil {
		goto L_015c
	}
	// line 103
	v1 := os.ReadFile(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 104
	if arg3 == nil {
		goto L_0085
	}
	// line 103
	// line 91
	v2 := os.underlyingErrorIs(arg3, arg4, arg5)
	_ = v2
	// line 105
	if v2 == nil {
		goto L_0073
	}
	// line 106
	return
L_0073:
	// line 108
	return
L_0085:
	// line 103
	// line 110
	v3 := bytes.TrimSpace(arg3, arg4, arg5)
	_ = v3
	// line 113
	v4 := new(struct{})
	_ = v4
	// line 111
	v5 := json.Unmarshal(arg3, arg4, v4, arg5)
	_ = v5
	// line 114
	if v5 != nil {
		goto L_0138
	}
	// line 117
	v6 := v4.IsValid(arg4, arg5)
	_ = v6
	if v6 == nil {
		goto L_0122
	}
	// line 120
	return
L_0122:
	// line 118
	return
L_0138:
	// line 115
	return
	// line 111
	return
L_015c:
	// line 101
	return
	// line 99
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.WriteFileFallbackToken
// Source: internal/engines/antigravity/wincred/file_fallback.go:124 (VA: 0x1405fa9a0, Size: 96 bytes)
func WriteFileFallbackToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 124
	// line 125
	v1 := DefaultFileTokenPath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := writeTokenFileAt(v1, "jetski-oauth-tmp-*", 18, arg0, arg5)
	_ = v2
	return
	// line 124
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.WriteCLIFileFallbackToken
// Source: internal/engines/antigravity/wincred/file_fallback.go:129 (VA: 0x1405faa00, Size: 96 bytes)
func WriteCLIFileFallbackToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 129
	// line 130
	v1 := DefaultCLIFileTokenPath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := writeTokenFileAt(v1, "agy-oauth-tmp-*", 15, arg0, arg5)
	_ = v2
	return
	// line 129
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.writeTokenFileAt
// Source: internal/engines/antigravity/wincred/file_fallback.go:133 (VA: 0x1405faa60, Size: 2048 bytes)
func writeTokenFileAt(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 133
	// line 134
	if arg4 == nil {
		goto L_007b
	}
	v1 := arg4.IsValid(arg1, arg2, arg3, arg5)
	_ = v1
	if v1 != nil {
		goto L_009c
	}
L_007b:
	// line 135
	return
L_009c:
	// line 137
	v2 := arg4.MarshalJSON(arg2, arg3, arg5)
	_ = v2
	// line 138
	if arg3 != nil {
		goto L_0595
	}
	// line 141
	// line 145
	if arg1 == nil {
		goto L_0527
	}
	// line 137
	// line 148
	// line 471
	v3 := filepath.Dir(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v3
	// line 149
	v4 := os.MkdirAll(v3, 448, arg3, arg4, arg5)
	_ = v4
	if v4 == nil {
		goto L_0198
	}
	// line 150
	if v4 == nil {
		goto L_011d
	}
L_011d:
	// line 26
	v5 := fmt.errorf("failed creating fallback token directory: %w", 44, 448, 1, arg5)
	_ = v5
	if v5 != nil {
		goto L_0185
	}
	// line 31
	// line 65
	// line 150
L_0185:
	return
L_0198:
	// line 153
	v6 := os.CreateTemp(v3, arg2, arg3, 1, arg5)
	_ = v6
	// line 154
	// line 155
	// line 26
	v7 := fmt.errorf("failed creating temp fallback token file: %w", 44, arg2, 1, arg5)
	_ = v7
	if v7 != nil {
		goto L_0241
	}
	// line 31
	// line 65
	// line 155
L_0241:
	return
	// line 153
	// line 63
	// line 157
	// line 158
	// line 159
	// line 166
	// line 648
	var recv8 any
	v8 := recv8.chmod(16, 384, 1, _writeTokenFileAt_func1, arg5)
	_ = v8
	// line 167
	var recv9 any
	v9 := recv9.Write(16, v2, arg2, _writeTokenFileAt_func1, arg5)
	_ = v9
	// line 168
	// line 26
	v10 := fmt.errorf("failed writing temp fallback token file: %w", 43, 1, arg5)
	_ = v10
	if v10 != nil {
		goto L_0370
	}
	// line 31
	// line 65
	// line 168
L_0370:
	return
	// line 170
	var recv11 any
	v11 := recv11.Sync(16, 1, arg5)
	_ = v11
	if v11 == nil {
		goto L_045d
	}
	// line 171
	if v11 == nil {
		goto L_03c6
	}
L_03c6:
	// line 26
	v12 := fmt.errorf("failed syncing temp fallback token file: %w", 43, 1, arg5)
	_ = v12
	if v12 != nil {
		goto L_042e
	}
	// line 31
	// line 65
	// line 171
L_042e:
	return
L_045d:
	// line 24
	var recv13 any
	v13 := recv13.close(16, 1, arg5)
	_ = v13
	// line 173
	if v13 != nil {
		goto L_047d
	}
	goto L_05e0
L_047d:
	// line 174
	if v13 == nil {
		goto L_048c
	}
L_048c:
	// line 26
	v14 := fmt.errorf("failed closing temp fallback token file: %w", 43, 1, arg5)
	_ = v14
	if v14 != nil {
		goto L_04f8
	}
	// line 31
	// line 65
	// line 174
L_04f8:
	return
L_0527:
	// line 65
	// line 146
	return
	// line 142
	return
L_0595:
	// line 139
	return
L_05ae:
	// line 438
	// line 184
	v15 := time.Sleep(20000000, 1, arg5)
	_ = v15
	// line 178
L_05e0:
	// line 179
	// line 438
	v16 := os.rename(arg0, arg1, 1, arg5)
	_ = v16
	// line 180
	if v16 != nil {
		goto L_05ae
	}
	// line 181
	// line 182
	return
	// line 178
	// line 186
	v17 := os.Remove(arg0, arg1, 1, arg5)
	_ = v17
	// line 438
	v18 := os.rename(arg0, arg1, 1, arg5)
	_ = v18
	// line 187
	if v18 == nil {
		goto L_0778
	}
	// line 191
	if arg0 == nil {
		goto L_06d9
	}
L_06d9:
	// line 26
	v19 := fmt.errorf("failed moving temp fallback token file to %s: %w", 48, 2, arg5)
	_ = v19
	if v19 != nil {
		goto L_0749
	}
	// line 31
	// line 65
	// line 191
L_0749:
	return
L_0778:
	// line 188
	// line 189
	return
	return
	// line 133
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.writeTokenFileAt.func1
// Source: internal/engines/antigravity/wincred/file_fallback.go:159 (VA: 0x1405fb2a0, Size: 96 bytes)
func _writeTokenFileAt_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 159
	// line 160
	// line 159
	// line 161
	// line 21
	// line 159
	// line 24
	v1 := arg3.close(arg4, arg5)
	_ = v1
	// line 162
	v2 := os.Remove(arg3, arg4, arg5)
	_ = v2
	// line 164
	return
	// line 159
	goto L_0000
	return
}
