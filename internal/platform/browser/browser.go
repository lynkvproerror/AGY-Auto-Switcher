// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/browser/browser.go).
package browser

import (
	"os"
	"path/filepath"
	"strings"
)

type Launcher interface {
	GetDefaultBrowser()     // sig: () (*BrowserInfo, error)
	Launch()                // sig: (string, string) error
	ListInstalledBrowsers() // sig: () ([]BrowserInfo, error)
}

// BrowserInfo size=80 bytes
type BrowserInfo struct {
	ID        string   `json:"id"`         // +0x0
	Name      string   `json:"name"`       // +0x10
	ExePath   string   `json:"exe_path"`   // +0x20
	IsDefault bool     `json:"is_default"` // +0x30
	Args      []string `json:"-"`          // +0x38
}

// Symbol: as-auto-switcher/internal/platform/browser.ParseBrowserCommand
// Source: internal/platform/browser/browser.go:41 (VA: 0x1406336e0, Size: 1248 bytes)
func ParseBrowserCommand(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 41
	// line 42
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 43
	// line 42
	// line 502
	// line 17
	// line 50
	// line 51
	// line 1264
	v2 := strings.Index(v1, "\"", 1, arg4, arg5)
	_ = v2
	// line 52
	if v2 != -1 {
		goto L_0094
	}
	// line 54
	goto L_0218
L_0094:
	// line 56
	// line 57
	// line 56
	// line 57
	// line 1264
	// line 56
	// line 57
	v3 := strings.TrimSpace(1, v1, arg5)
	_ = v3
	goto L_0218
	// line 60
	v4 := isRegularExecutable(v3, 1, v1, arg5)
	_ = v4
	if v4 == nil {
		goto L_0130
	}
	// line 62
	goto L_0212
L_0130:
	// line 64
	v5 := strings.ToLower(v1, 1)
	_ = v5
	// line 65
	// line 1264
	v6 := strings.Index(v5, ".exe", 4, v1)
	_ = v6
	// line 66
	if v6 == -1 {
		goto L_01a8
	}
	// line 67
	// line 68
	v7 := strings.TrimSpace(v6, v1, 4)
	_ = v7
	goto L_0212
L_01a8:
	// line 70
	v8 := strings.Fields(v1, 4)
	_ = v8
	// line 71
	// line 72
	// line 73
	goto L_0212
	// line 72
	// line 74
	v9 := strings.Join(v1, " ", 1)
	_ = v9
	goto L_0212
L_0212:
	// line 81
L_0218:
	v10 := strings.TrimSpace(" ", 1)
	_ = v10
	v11 := strings.Trim(v10, "\"", 1)
	_ = v11
	// line 82
	// line 81
	// line 86
	v12 := splitCommandArgs("\"", 1)
	_ = v12
	// line 88
	goto L_0308
	// line 65
	// line 83
	return
	// line 65
	// line 44
	return
L_0301:
	// line 88
L_0308:
	if 0 <= nil {
		goto L_042f
	}
	// line 90
	// line 89
	// line 90
	goto L_0357
L_0357:
	// line 93
	if 0 >= arg7 {
		goto L_03fd
	}
	// line 88
	// line 93
	if arg7 > 2 {
		goto L_03b8
	}
	// line 88
	// line 93
	if 0 != nil {
		goto L_03b8
	}
	goto L_03fd
L_03b8:
	// line 88
	// line 93
	// line 88
L_03fd:
	// line 93
	// line 88
	// line 93
	goto L_0301
L_042f:
	// line 97
	if 0 >= nil {
		goto L_045d
	}
L_045d:
	// line 56
	v13 := filepath.Clean(v11, arg7)
	_ = v13
	// line 97
	return
	// line 67
	// line 57
	// line 56
	// line 41
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/browser.splitCommandArgs
// Source: internal/platform/browser/browser.go:100 (VA: 0x140633bc0, Size: 1056 bytes)
func splitCommandArgs(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 100
	// line 101
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 102
	// line 101
	// line 106
	// line 111
	goto L_006e
	// line 103
	return
L_006e:
	// line 111
	if 0 <= 0 {
		goto L_02ef
	}
	goto L_00ec
	// line 114
	// line 111
L_00ec:
	// line 112
	// line 114
	if 0 != 0 {
		goto L_0105
	}
	goto L_006e
L_0105:
	// line 117
	v2 := v1.WriteRune(arg3)
	_ = v2
	// line 111
	// line 117
	goto L_006e
	// line 119
	if 0 == 34 {
		goto L_015b
	}
	if 0 != 39 {
		goto L_016d
	}
L_015b:
	// line 122
	goto L_006e
L_016d:
	// line 123
	if 0 == 32 {
		goto L_0180
	}
	if 0 != 9 {
		goto L_02a5
	}
L_0180:
	// line 111
	// line 124
	if 1 == nil {
		goto L_0293
	}
	// line 47
	// line 125
	if 0 >= nil {
		goto L_0241
	}
	// line 47
	// line 125
	// line 111
	// line 125
	if 0 != nil {
		goto L_01f0
	}
	if 0 != nil {
		goto L_01f0
	}
	goto L_0241
L_01f0:
	// line 111
	// line 125
	// line 126
	// line 111
	// line 125
	// line 111
L_0241:
	// line 125
	// line 126
	// line 125
	// line 60
	// line 61
	// line 124
	goto L_0296
L_0293:
L_0296:
	goto L_006e
L_02a5:
	// line 130
	v3 := v1.WriteRune()
	_ = v3
	// line 111
	// line 131
	goto L_006e
L_02ef:
	// line 111
	// line 134
	if 1 == nil {
		goto L_038a
	}
	// line 47
	// line 135
	if 0 >= nil {
		goto L_0358
	}
	// line 47
	// line 135
L_0358:
	goto L_038d
L_038a:
	// line 137
L_038d:
	if 0 >= 0 {
		goto L_03ba
	}
L_03ba:
	return
	// line 47
	if 0 == nil {
		goto L_03d0
	}
L_03d0:
	// line 100
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/browser.isRegularExecutable
// Source: internal/platform/browser/browser.go:140 (VA: 0x140633fe0, Size: 128 bytes)
func isRegularExecutable(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 140
	// line 141
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 144
	v2 := os.Stat(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 145
	if arg2 == nil {
		goto L_0041
	}
	// line 146
	return
L_0041:
	// line 148
	return
	// line 142
	return
	// line 140
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/browser.friendlyBrowserNameFromExe
// Source: internal/platform/browser/browser.go:151 (VA: 0x140634060, Size: 1056 bytes)
func friendlyBrowserNameFromExe(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 151
	// line 154
	// line 457
	v1 := filepath.Base(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 152
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1264
	v3 := strings.Index(v2, "chrome", 6, arg4, arg5)
	_ = v3
	// line 63
	// line 154
	if v3 >= nil {
		goto L_0337
	}
	// line 1264
	v4 := strings.Index(v2, "chromium", 8, arg4, arg5)
	_ = v4
	// line 63
	// line 156
	if v4 >= nil {
		goto L_0325
	}
	// line 1264
	v5 := strings.Index(v2, "msedge", 6, arg4, arg5)
	_ = v5
	// line 63
	// line 158
	if v5 >= nil {
		goto L_00b8
	}
	// line 1264
	v6 := strings.Index(v2, "edge", 4, arg4, arg5)
	_ = v6
	// line 63
	// line 158
	if v6 < nil {
		goto L_00ca
	}
L_00b8:
	// line 159
	return
L_00ca:
	// line 1264
	v7 := strings.Index(v2, "brave", 5, arg4, arg5)
	_ = v7
	// line 63
	// line 160
	if v7 >= nil {
		goto L_0313
	}
	// line 1264
	v8 := strings.Index(v2, "firefox", 7, arg4, arg5)
	_ = v8
	// line 63
	// line 162
	if v8 >= nil {
		goto L_0301
	}
	// line 1264
	v9 := strings.Index(v2, "safari", 6, arg4, arg5)
	_ = v9
	// line 63
	// line 164
	if v9 >= nil {
		goto L_02ee
	}
	// line 1264
	v10 := strings.Index(v2, "arc", 3, arg4, arg5)
	_ = v10
	// line 63
	// line 166
	if v10 >= nil {
		goto L_02dc
	}
	// line 1264
	v11 := strings.Index(v2, "opera", 5, arg4, arg5)
	_ = v11
	// line 63
	// line 168
	if v11 >= nil {
		goto L_02ca
	}
	// line 1264
	v12 := strings.Index(v2, "vivaldi", 7, arg4, arg5)
	_ = v12
	// line 63
	// line 170
	if v12 >= nil {
		goto L_02b8
	}
	// line 1264
	v13 := strings.Index(v2, "coccoc", 6, arg4, arg5)
	_ = v13
	// line 63
	// line 172
	if v13 >= nil {
		goto L_02a6
	}
	// line 1264
	v14 := strings.Index(v2, "waterfox", 8, arg4, arg5)
	_ = v14
	// line 63
	// line 174
	if v14 >= nil {
		goto L_0294
	}
	// line 1264
	v15 := strings.Index(v2, "librewolf", 9, arg4, arg5)
	_ = v15
	// line 63
	// line 176
	if v15 >= nil {
		goto L_0282
	}
	// line 1264
	v16 := strings.Index(v2, "floorp", 6, arg4, arg5)
	_ = v16
	// line 63
	// line 178
	if v16 >= nil {
		goto L_0270
	}
	// line 181
	if arg3 != nil {
		goto L_0265
	}
	// line 457
	v17 := filepath.Base(arg0, arg1, "floorp", 6, arg4, arg5)
	_ = v17
	// line 216
	// line 457
	// line 216
	goto L_034c
L_0265:
	// line 182
	return
L_0270:
	// line 179
	return
L_0282:
	// line 177
	return
L_0294:
	// line 175
	return
L_02a6:
	// line 173
	return
L_02b8:
	// line 171
	return
L_02ca:
	// line 169
	return
L_02dc:
	// line 167
	return
L_02ee:
	// line 165
	return
L_0301:
	// line 163
	return
L_0313:
	// line 161
	return
L_0325:
	// line 157
	return
L_0337:
	// line 155
	return
	// line 216
L_034c:
	// line 20
	// line 216
	// line 217
	// line 218
	// line 139
	goto L_0379
L_0379:
	// line 1127
	// line 21
	if 13 < 0 {
		goto L_03db
	}
	if 0 == 13 {
		goto L_03a9
	}
	goto L_03d4
L_03a9:
	// line 457
	// line 21
	// line 184
L_03d4:
	// line 21
	// line 109
	if 0 == nil {
		goto L_03db
	}
	// line 184
L_03db:
	return
	// line 151
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/browser.cleanBrowserID
// Source: internal/platform/browser/browser.go:188 (VA: 0x140634480, Size: 160 bytes)
func cleanBrowserID(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 188
	// line 191
	// line 189
	v1 := strings.ToLower(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 190
	// line 1179
	v2 := strings.Replace(v1, " ", 1, arg4)
	_ = v2
	// line 191
	// line 457
	v3 := filepath.Base(arg2, arg3, " ", 1, arg4)
	_ = v3
	// line 192
	v4 := strings.ToLower(v3, " ", 1, arg4)
	_ = v4
	// line 194
	return
	// line 188
	goto L_0000
	return
}
