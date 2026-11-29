// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/browser/browser_windows.go).
package browser

import (
	"fmt"
	"golang.org/x/sys/windows/registry"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// WindowsLauncher size=16 bytes
type WindowsLauncher struct {
	mu       sync.Mutex          // +0x0
	commands map[string][]string // +0x8
}

// Symbol: as-auto-switcher/internal/platform/browser.(*WindowsLauncher).GetDefaultBrowser
// Source: internal/platform/browser/browser_windows.go:32 (VA: 0x140634520, Size: 416 bytes)
// Recovered signature: func() (*BrowserInfo, error)
func (r *WindowsLauncher) GetDefaultBrowser(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 32
	// line 34
	// line 33
	v1 := r.resolveDefaultBrowserCommand(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 34
	if arg7 != nil {
		goto L_002a
	}
L_002a:
	// line 45
	v2 := r.ListInstalledBrowsers(arg2, arg3, arg4, arg5)
	_ = v2
	// line 46
	if arg3 != nil {
		goto L_0138
	}
	// line 47
	goto L_0151
	// line 33
	// line 35
	v3 := friendlyBrowserNameFromExe(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 37
	v4 := cleanBrowserID(v3, v2, arg4, arg5)
	_ = v4
	// line 36
	// line 37
	// line 38
	// line 39
	// line 40
	// line 37
	goto L_00f7
	// line 38
	// line 39
	// line 40
L_00f7:
	// line 37
	// line 38
	// line 39
	// line 40
	// line 41
	// line 36
	// line 42
	return
L_0138:
	// line 54
	return
	// line 47
L_0151:
	// line 48
	// line 49
	return
	// line 32
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/browser.(*WindowsLauncher).ListInstalledBrowsers
// Source: internal/platform/browser/browser_windows.go:58 (VA: 0x1406346c0, Size: 3648 bytes)
// Recovered signature: func() ([]BrowserInfo, error)
func (r *WindowsLauncher) ListInstalledBrowsers(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 58
	// line 63
	// line 58
	// line 46
	// line 63
	// line 59
	// line 63
	if 1 != nil {
		goto L_0078
	}
	// line 70
	// line 60
L_0078:
	// line 62
	v1 := r.resolveDefaultBrowserCommand(arg1, arg3, arg4, arg5)
	_ = v1
	// line 63
	if r.commands != 0 {
		goto L_0140
	}
	// line 64
	goto L_0113
L_0113:
	r.commands = v1
	// line 56
	// line 66
	// line 67
L_0140:
	// line 66
	// line 56
	v2 := filepath.Clean(v1, r, arg3, arg4, arg5)
	_ = v2
	// line 67
	v3 := strings.ToLower(v2, r, arg3, arg4, arg5)
	_ = v3
	goto L_01b4
L_01b4:
	// line 70
	// line 77
	// line 78
	// line 81
	goto L_02b5
L_028f:
L_02b5:
	// line 82
	v4 := registry.OpenKey(9)
	_ = v4
	// line 83
	// line 81
	// line 84
	goto L_028f
	// line 82
	// line 87
	v5 := v4.ReadSubKeyNames(-1, 9)
	_ = v5
	// line 88
	// line 70
	v6 := syscall.RegCloseKey(v4, 9)
	_ = v6
	// line 89
	if 9 == nil {
		goto L_039a
	}
	// line 81
	// line 90
	goto L_028f
L_039a:
	// line 93
	goto L_03e0
L_03c2:
L_03e0:
	// line 94
	s7 := "\\" + 1
	_ = s7
	// line 95
	v8 := registry.OpenKey(s7, 1)
	_ = v8
	// line 96
	// line 93
	// line 97
	goto L_03c2
	// line 95
	// line 100
	var recv9 any
	v9 := recv9.GetStringValue(1)
	_ = v9
	// line 101
	v10 := strings.TrimSpace(v9, 1)
	_ = v10
	// line 105
	v11 := registry.OpenKey("shell\\open\\command", 18, 1)
	_ = v11
	// line 106
	// line 70
	v12 := syscall.RegCloseKey(18, 1)
	_ = v12
	// line 101
	// line 105
	// line 107
	// line 101
	// line 93
	// line 108
	goto L_03c2
	// line 105
	// line 111
	v13 := v11.GetStringValue(v9)
	_ = v13
	// line 112
	// line 70
	v14 := syscall.RegCloseKey(v11, v9)
	_ = v14
	// line 113
	goto L_05c1
	v15 := strings.TrimSpace(v13, 1, v9)
	_ = v15
L_05c1:
	if 1 == nil {
		goto L_05e5
	}
	// line 93
	// line 114
	goto L_03c2
L_05e5:
	// line 117
	v16 := ParseBrowserCommand(v13, v9)
	_ = v16
	// line 118
	goto L_0660
	v17 := isRegularExecutable(v16, v9)
	_ = v17
	// line 125
	// line 56
	// line 142
	// line 125
	// line 118
	// line 56
L_0660:
	// line 118
	if v17 == nil {
		goto L_0685
	}
	// line 93
	// line 119
	goto L_03c2
L_0685:
	// line 122
	if r.commands != 0 {
		goto L_06d8
	}
	// line 123
	goto L_06c4
L_06c4:
	// line 56
L_06d8:
	v18 := filepath.Clean(v16, r, v9)
	_ = v18
	// line 125
	v19 := strings.ToLower(v18, r, v9)
	_ = v19
	goto L_0736
L_0736:
	goto L_07d5
L_07d5:
	// line 126
	// line 56
	v20 := filepath.Clean(v16)
	_ = v20
	// line 127
	v21 := strings.ToLower(v20)
	_ = v21
	// line 128
	// line 93
	// line 129
	goto L_03c2
	// line 131
	// line 66
	// line 134
	goto L_08b2
	v22 := strings.EqualFold(v20, v1)
	_ = v22
	if v22 == nil {
		goto L_08b0
	}
	goto L_08b2
L_08b0:
L_08b2:
	// line 139
	v23 := cleanBrowserID(v9, v20)
	_ = v23
	// line 138
	// line 143
	// line 139
	// line 140
	// line 141
	// line 142
	// line 143
	// line 138
	if 0 < 0 {
		goto L_09aa
	}
	goto L_09c9
L_09aa:
L_09c9:
	// line 93
	// line 138
	goto L_03c2
	// line 66
	// line 148
	goto L_0ac0
	v24 := isRegularExecutable(v1, 1)
	_ = v24
	// line 160
L_0ac0:
	// line 148
	if v24 == nil {
		goto L_0d00
	}
	v25 := strings.ToLower(v1, 1)
	_ = v25
	// line 160
	// line 148
	goto L_0d00
	// line 149
	v26 := friendlyBrowserNameFromExe(v1)
	_ = v26
	// line 151
	v27 := cleanBrowserID(v26, v1)
	_ = v27
	// line 150
	// line 151
	// line 152
	// line 153
	// line 154
	// line 151
	goto L_0be3
	// line 152
	// line 153
	// line 154
L_0be3:
	// line 151
	// line 152
	// line 153
	// line 154
	// line 155
	// line 150
	if arg6 > 1 {
		goto L_0c44
	}
	goto L_0c66
L_0c44:
L_0c66:
	// line 157
	v28 := strings.ToLower(v1, arg6)
	_ = v28
	// line 160
L_0d00:
	if arg6 != nil {
		goto L_0d7b
	}
	// line 161
	return
L_0d7b:
	// line 164
	return
	return
	// line 58
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/browser.(*WindowsLauncher).ListInstalledBrowsers.deferwrap1
// Source: internal/platform/browser/browser_windows.go:60 (VA: 0x140635e00, Size: 64 bytes)
func _WindowsLauncher_ListInstalledBrowsers_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 60
	// line 65
	// line 194
	// line 195
	// line 198
	// line 60
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/browser.(*WindowsLauncher).Launch
// Source: internal/platform/browser/browser_windows.go:169 (VA: 0x140635500, Size: 1312 bytes)
// Recovered signature: func(string, string) error
func (r *WindowsLauncher) Launch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 169
	// line 170
	if arg4 == nil {
		goto L_04a1
	}
	// line 173
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 175
	// line 173
	// line 176
	v2 := isRegularExecutable(v1, arg2, arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0317
	}
	// line 46
	// line 180
	// line 63
	if 1 != nil {
		goto L_00ac
	}
	// line 70
L_00ac:
	// line 56
	v3 := filepath.Clean(v1, r, arg3, arg4, arg5)
	_ = v3
	// line 181
	v4 := strings.ToLower(v3, r, arg3, arg4, arg5)
	_ = v4
	goto L_012a
L_012a:
	// line 182
	// line 65
	// line 194
	// line 195
	// line 198
	// line 184
	if 0 < -1 {
		goto L_018c
	}
	goto L_01c8
L_018c:
	if -1 > 2 {
		goto L_01ac
	}
	goto L_01c8
L_01ac:
L_01c8:
	goto L_0208
L_0208:
	// line 186
	v5 := exec.Command(v1, -1, 2)
	_ = v5
	// line 188
	v6 := v5.Start(-1, 2)
	_ = v6
	if v6 == nil {
		goto L_030a
	}
	// line 189
	// line 188
	// line 189
	if v6 == nil {
		goto L_028c
	}
	goto L_028f
L_028c:
L_028f:
	// line 26
	v7 := fmt.errorf("start browser (%s): %w", 22, v6, 2)
	_ = v7
	if v7 != nil {
		goto L_0301
	}
	// line 31
	// line 65
	// line 189
L_0301:
	return
L_030a:
	// line 191
	return
L_0317:
	// line 177
	// line 26
	v8 := fmt.errorf("browser executable not found or not a file: %s", 46, 1)
	_ = v8
	if v8 != nil {
		goto L_03a1
	}
	// line 31
	// line 65
	// line 177
L_03a1:
	return
	// line 195
	v9 := exec.Command("rundll32.exe", 12, 1, 2)
	_ = v9
	// line 196
	v10 := v9.Start(1, 2)
	_ = v10
	if v10 == nil {
		goto L_0493
	}
	// line 197
	if v10 == nil {
		goto L_0422
	}
L_0422:
	// line 26
	v11 := fmt.errorf("system browser fallback launch: %w", 34, 1)
	_ = v11
	if v11 != nil {
		goto L_048a
	}
	// line 31
	// line 65
	// line 197
L_048a:
	return
L_0493:
	// line 199
	return
L_04a1:
	// line 65
	// line 171
	return
	// line 169
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/browser.(*WindowsLauncher).resolveDefaultBrowserCommand
// Source: internal/platform/browser/browser_windows.go:205 (VA: 0x140635a20, Size: 992 bytes)
func (r *WindowsLauncher) resolveDefaultBrowserCommand(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 205
	// line 207
	v1 := registry.OpenKey(-2147483647, "Software\\Microsoft\\Windows\\Shell\\Associations\\UrlAssociations\\https\\UserChoice", 78, 1, arg4, arg5)
	_ = v1
	// line 208
	// line 207
	// line 211
	v2 := v1.GetStringValue("ProgId", 6, 1, arg4, arg5)
	_ = v2
	// line 212
	// line 70
	v3 := syscall.RegCloseKey(v1, 6, 1, arg4, arg5)
	_ = v3
	// line 213
	if 1 != nil {
		goto L_016e
	}
	v4 := strings.TrimSpace(v2, 6, 1, arg4, arg5)
	_ = v4
	// line 217
	v5 := strings.TrimSpace(v2, 6, 1, arg4, arg5)
	_ = v5
	// line 219
	// line 223
	s6 := 17 + v5 + "\\shell\\open\\command" + 19 + arg7
	_ = s6
	// line 224
	s7 := "SOFTWARE\\Classes\\" + 17 + v5 + "\\shell\\open\\command" + 19 + arg7
	_ = s7
	// line 227
	goto L_01f0
L_016e:
	// line 65
	// line 214
	return
	// line 209
	return
L_01d9:
	// line 227
L_01f0:
	// line 228
	v8 := registry.OpenKey(1)
	_ = v8
	// line 229
	// line 228
	// line 232
	v9 := v8.GetStringValue(1)
	_ = v9
	// line 233
	// line 70
	v10 := syscall.RegCloseKey(v8, 1)
	_ = v10
	// line 234
	if 1 == nil {
		goto L_0262
	}
	goto L_0280
L_0262:
	v11 := strings.TrimSpace(v9, 1)
	_ = v11
L_0280:
	if 1 != nil {
		goto L_01d9
	}
	// line 238
	v12 := ParseBrowserCommand(v9, 1)
	_ = v12
	// line 239
	if 0 != nil {
		goto L_01d9
	}
	// line 238
	// line 239
	v13 := isRegularExecutable(v12, 1)
	_ = v13
	if v13 == nil {
		goto L_01d9
	}
	// line 56
	v14 := filepath.Clean(v12, 1)
	_ = v14
	// line 240
	return
	// line 244
	// line 26
	v15 := fmt.errorf("command not found for ProgId %s", 31, 1)
	_ = v15
	if v15 != nil {
		goto L_03a1
	}
	// line 31
	// line 65
	// line 244
L_03a1:
	return
	// line 205
	goto L_0000
	return
}
