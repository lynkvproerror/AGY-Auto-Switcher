// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/proc/proc_windows.go).
package proc

import (
	"fmt"
	"golang.org/x/sys/windows"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

// Symbol: as-auto-switcher/internal/platform/proc.getProcessCommandLine
// Source: internal/platform/proc/proc_windows.go:65 (VA: 0x140397920, Size: 608 bytes)
func getProcessCommandLine(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 65
	// line 74
	// line 66
	v1 := new(uint32)
	_ = v1
	// line 72
	// line 67
	// line 68
	// line 69
	// line 70
	// line 72
	// line 67
	var recv2 any
	v2 := recv2.Call(40, 5, arg4, arg5)
	_ = v2
	// line 74
	// line 78
	// line 82
	// line 78
	// line 82
	// line 84
	// line 79
	// line 80
	// line 81
	// line 82
	// line 83
	// line 84
	// line 79
	var recv3 any
	v3 := recv3.Call(40, 5, arg5)
	_ = v3
	// line 86
	if v3 < nil {
		goto L_017e
	}
	// line 91
	// line 95
	// line 96
	if 2 > nil {
		goto L_0240
	}
	// line 95
	v4 := syscall.UTF16ToString(5, arg5)
	_ = v4
	// line 97
	return
	// line 92
	return
L_017e:
	// line 87
	// line 26
	v5 := fmt.errorf("NtQueryInformationProcess failed: 0x%X", 38, 1, arg5)
	_ = v5
	if v5 != nil {
		goto L_01ef
	}
	// line 31
	// line 65
	// line 87
L_01ef:
	return
	// line 65
	// line 75
	return
L_0240:
	// line 96
	// line 82
	// line 65
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/proc.findProcessesPlatform
// Source: internal/platform/proc/proc_windows.go:100 (VA: 0x140397b80, Size: 1888 bytes)
func findProcessesPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 100
	// line 102
	// line 100
	// line 101
	v1 := windows.CreateToolhelp32Snapshot(2, arg2, arg3, arg4, arg5)
	_ = v1
	// line 102
	// line 103
	// line 26
	v2 := fmt.errorf("CreateToolhelp32Snapshot failed: %w", 35, arg2, 1, arg5)
	_ = v2
	if v2 != nil {
		goto L_00e6
	}
	// line 31
	// line 65
	// line 103
L_00e6:
	return
	// line 101
	// line 105
	// line 107
L_0179:
	if v2 != nil {
		goto L_0179
	}
	// line 108
	// line 110
	v3 := windows.Process32First(8, 16)
	_ = v3
	if v3 == nil {
		goto L_02a9
	}
	// line 111
	if v3 == nil {
		goto L_01d8
	}
L_01d8:
	// line 26
	v4 := fmt.errorf("Process32First failed: %w", 25, 8, 1)
	_ = v4
	if v4 != nil {
		goto L_0241
	}
	// line 31
	// line 65
	// line 111
L_0241:
	return
L_02a9:
	// line 114
	v5 := strings.ToLower(arg0, arg1, 16)
	_ = v5
	// line 116
	goto L_02ee
L_02d6:
L_02ee:
	// line 117
	// line 95
	v6 := syscall.UTF16ToString(v5, 260, 16)
	_ = v6
	// line 118
	goto L_0378
	// line 95
	// line 118
	v7 := strings.ToLower(v6, 1, 16)
	_ = v7
	// line 1264
	v8 := strings.Index(v7, v5)
	_ = v8
	// line 63
	// line 124
	// line 118
	// line 124
L_0378:
	// line 118
	if v5 != nil {
		goto L_0399
	}
	// line 149
	// line 118
	goto L_062c
L_0399:
	// line 119
	// line 120
	// line 121
	// line 122
	// line 123
	// line 124
	// line 127
	v9 := windows.OpenProcess(4096)
	_ = v9
	// line 128
	// line 129
	v10 := windows.OpenProcess(1024)
	_ = v10
	// line 131
	// line 132
	v11 := getProcessCommandLine(v10)
	_ = v11
	// line 133
	// line 135
	// line 136
	// line 137
	v12 := windows.QueryFullProcessImageName(v10, 256)
	_ = v12
	if v12 != nil {
		goto L_04ac
	}
	// line 138
	if 1024 > 1024 {
		goto L_06e5
	}
	// line 95
	v13 := syscall.UTF16ToString(v12, 1024)
	_ = v13
	// line 138
L_04ac:
	// line 140
	// line 141
	v14 := windows.GetProcessTimes(v10, 1024)
	_ = v14
	if v14 != nil {
		goto L_053c
	}
	// line 813
	// line 817
	// line 142
L_053c:
	// line 144
	v15 := windows.CloseHandle(v10)
	_ = v15
	// line 146
	goto L_0588
L_0588:
	// line 149
	// line 146
	// line 149
	// line 146
L_062c:
	// line 149
	v16 := windows.Process32Next(1)
	_ = v16
	if v16 == nil {
		goto L_02d6
	}
	// line 153
	return
L_06e5:
	// line 138
	return
	// line 100
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/proc.findProcessesPlatform.deferwrap1
// Source: internal/platform/proc/proc_windows.go:105 (VA: 0x140399520, Size: 64 bytes)
func _findProcessesPlatform_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 105
	v1 := windows.CloseHandle(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/proc.getProcessStampPlatform
// Source: internal/platform/proc/proc_windows.go:156 (VA: 0x1403982e0, Size: 576 bytes)
func getProcessStampPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 156
	// line 158
	// line 156
	// line 157
	v1 := windows.OpenProcess(4096, arg0, arg3, arg4, arg5)
	_ = v1
	// line 158
	// line 157
	// line 161
	// line 163
	// line 164
	// line 165
	v2 := windows.GetProcessTimes(v1, arg0, arg3, arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_01bb
	}
	// line 168
	v3 := windows.GetExitCodeProcess(v1, arg0, arg3, arg4, arg5)
	_ = v3
	if v3 != nil {
		goto L_018c
	}
	// line 171
	if 0 != 259 {
		goto L_0102
	}
	if 0 != 0 {
		goto L_0102
	}
L_0102:
	// line 172
	return
	// line 813
	// line 817
	// line 175
	// line 176
	// line 174
	return
L_018c:
	// line 169
	return
L_01bb:
	// line 166
	return
	// line 159
	return
	return
	// line 156
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/proc.getProcessStampPlatform.deferwrap1
// Source: internal/platform/proc/proc_windows.go:161 (VA: 0x140399560, Size: 64 bytes)
func _getProcessStampPlatform_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 161
	v1 := windows.CloseHandle(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/proc.isAlivePlatform
// Source: internal/platform/proc/proc_windows.go:180 (VA: 0x140398520, Size: 256 bytes)
func isAlivePlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 180
	// line 181
	v1 := windows.OpenProcess(4096, arg0, arg3, arg4, arg5)
	_ = v1
	// line 182
	// line 185
	// line 187
	// line 188
	v2 := windows.GetExitCodeProcess(v1, _isAlivePlatform_deferwrap1, arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_008d
	}
	// line 189
	return
L_008d:
	// line 191
	return
	// line 183
	return
	return
	// line 180
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/proc.isAlivePlatform.deferwrap1
// Source: internal/platform/proc/proc_windows.go:185 (VA: 0x1403995a0, Size: 64 bytes)
func _isAlivePlatform_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 185
	v1 := windows.CloseHandle(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/proc.discoverLoopbackPortsPlatform
// Source: internal/platform/proc/proc_windows.go:194 (VA: 0x140398620, Size: 2048 bytes)
func discoverLoopbackPortsPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 194
	// line 204
	// line 195
	v1 := new(uint32)
	_ = v1
	// line 198
	// line 196
	// line 198
	// line 199
	// line 200
	// line 201
	// line 202
	// line 196
	var recv2 any
	v2 := recv2.Call(48, 6, arg4, arg5)
	_ = v2
	// line 204
	if v2 == 122 {
		goto L_013c
	}
	// line 205
	// line 26
	v3 := fmt.errorf("GetExtendedTcpTable size query returned: %v", 43, 1, arg5)
	_ = v3
	if v3 != nil {
		goto L_0127
	}
	// line 31
	// line 65
	// line 205
L_0127:
	return
L_013c:
	// line 208
	// line 210
	// line 208
	// line 210
	// line 211
	// line 209
	// line 210
	// line 211
	// line 212
	// line 213
	// line 214
	// line 215
	// line 209
	var recv4 any
	v4 := recv4.Call(48, 6, arg5)
	_ = v4
	// line 217
	if v4 != nil {
		goto L_02f1
	}
	// line 221
	// line 225
	// line 92
	// line 227
	// line 229
	goto L_0385
	// line 65
	// line 222
	return
L_02f1:
	// line 218
	// line 26
	v5 := fmt.errorf("GetExtendedTcpTable failed: %v", 30, 1, arg5)
	_ = v5
	if v5 != nil {
		goto L_036e
	}
	// line 31
	// line 65
	// line 218
L_036e:
	return
L_0383:
	// line 229
L_0385:
	if 0 >= 0 {
		goto L_05cb
	}
	// line 230
	// line 231
	// line 235
	if arg6 < arg5 {
		goto L_07d4
	}
	// line 91
	if arg6 <= 3 {
		goto L_07cf
	}
	// line 236
	// line 92
	// line 236
	if arg6 < arg6 {
		goto L_07c5
	}
	// line 91
	if arg6 <= 3 {
		goto L_07bf
	}
	// line 237
	// line 92
	// line 237
	if arg6 > arg6 {
		goto L_07b5
	}
	// line 91
	if arg6 <= 3 {
		goto L_07b0
	}
	// line 92
	// line 239
	if 16 != nil {
		goto L_0383
	}
	// line 92
	// line 239
	// line 229
	// line 236
	// line 230
	// line 243
	// line 54
	// line 55
	// line 92
	// line 55
	// line 54
	// line 56
	// line 244
	var recv6 any
	v6 := recv6.IsLoopback(16)
	_ = v6
	if v6 == nil {
		goto L_04de
	}
	goto L_04f2
L_04de:
	var recv7 any
	v7 := recv7.IsUnspecified(16)
	_ = v7
L_04f2:
	if v7 == nil {
		goto L_051b
	}
	// line 229
	// line 231
	// line 92
	// line 239
	// line 245
	goto L_0383
L_051b:
	// line 248
	if 16 < arg6 {
		goto L_07a6
	}
	// line 156
	if 16 <= 1 {
		goto L_07a1
	}
	// line 157
	// line 248
	// line 249
	// line 250
	// line 92
	// line 231
	// line 229
	// line 231
	// line 92
	// line 239
	goto L_0383
L_05cb:
	// line 254
	// line 255
	goto L_0677
L_063e:
	// line 256
	// line 255
L_0677:
	// line 256
	// line 255
	// line 256
	// line 255
	// line 256
	goto L_063e
	// line 255
	// line 258
	v8 := sort.Ints(1)
	_ = v8
	// line 259
	// line 260
	// line 26
	v9 := fmt.errorf("no listening ports found for PID %d", 35, 1)
	_ = v9
	if v9 != nil {
		goto L_076e
	}
	// line 31
	// line 65
	// line 260
L_076e:
	return
	// line 262
	return
L_07a1:
	// line 156
L_07a6:
	// line 248
L_07b0:
	// line 91
L_07b5:
	// line 237
L_07bf:
	// line 91
L_07c5:
	// line 236
L_07cf:
	// line 91
L_07d4:
	// line 235
	// line 210
	// line 194
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/proc.terminateByNamePlatform
// Source: internal/platform/proc/proc_windows.go:276 (VA: 0x140398e20, Size: 448 bytes)
func terminateByNamePlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 276
	// line 21
	// line 278
	v1 := strings.ToLower(arg2, arg3, arg4, arg5)
	_ = v1
	// line 507
	// line 21
	// line 278
	// line 281
	// line 278
	goto L_0087
	// line 279
	s2 := arg2 + arg3 + ".exe" + 4 + arg5 + arg6 + arg7
	_ = s2
L_0087:
	// line 281
	v3 := exec.CommandContext(arg0, arg1, "taskkill", 8, 4, 3)
	_ = v3
	// line 282
	// line 347
	v4 := new(struct{})
	_ = v4
	// line 348
	// line 349
	// line 347
	// line 283
	v5 := v3.Run(8, 4, 3)
	_ = v5
	if v5 == nil {
		goto L_0165
	}
	// line 284
	if arg1 != nil {
		goto L_016f
	}
L_0165:
	// line 288
	return
L_016f:
	// line 285
	return
	// line 276
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/proc.readAppVersionPlatform
// Source: internal/platform/proc/proc_windows.go:291 (VA: 0x140398fe0, Size: 1344 bytes)
func readAppVersionPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 291
	// line 292
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 56
	v2 := filepath.Clean(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 293
	// line 56
	// line 296
	v3 := os.Stat(v2, arg2, arg3, arg4, arg5)
	_ = v3
	if arg2 != nil {
		goto L_04b6
	}
	// line 300
	v4 := windows.UTF16PtrFromString(v2, arg2, arg3, arg4, arg5)
	_ = v4
	// line 301
	// line 300
	// line 305
	v5 := new(uint32)
	_ = v5
	// line 306
	var recv6 any
	v6 := recv6.Call(16, 2, arg4, arg5)
	_ = v6
	// line 307
	if v6 == nil {
		goto L_0464
	}
	// line 306
	// line 311
	// line 312
	var recv7 any
	v7 := recv7.Call(32, 4, arg4, arg5)
	_ = v7
	// line 313
	if v7 == nil {
		goto L_0425
	}
	// line 317
	v8 := windows.UTF16PtrFromString("\\", 1, 4, arg4, arg5)
	_ = v8
	// line 318
	// line 317
	// line 322
	// line 323
	// line 325
	// line 326
	// line 327
	// line 328
	// line 324
	// line 325
	// line 326
	// line 327
	// line 328
	// line 324
	var recv9 any
	v9 := recv9.Call(32, 4, v8, arg5)
	_ = v9
	// line 330
	if v9 == nil {
		goto L_0253
	}
L_0253:
	// line 65
	// line 331
	return
	// line 334
	// line 335
	// line 337
	// line 338
	// line 335
	// line 336
	// line 337
	// line 340
	// line 341
	v10 := fmt.Sprintf("%d.%d.%d", 8, 3, arg5)
	_ = v10
	return
	// line 338
	// line 343
	v11 := fmt.Sprintf("%d.%d.%d.%d", 11, 4, arg5)
	_ = v11
	return
	// line 319
	return
L_0425:
	// line 65
	// line 314
	return
L_0464:
	// line 65
	// line 308
	return
	// line 302
	return
L_04b6:
	// line 297
	return
	// line 65
	// line 294
	return
	// line 291
	goto L_0000
	return
}
