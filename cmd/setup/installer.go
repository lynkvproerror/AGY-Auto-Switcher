// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/cmd/setup/installer.go).
package main

import (
	"as-auto-switcher/internal/platform/paths"
	"errors"
	"fmt"
	"golang.org/x/sys/windows/registry"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// UninstallResult size=56 bytes
type UninstallResult struct {
	UninstallRoot   string // +0x0
	RemovedShortcut string // +0x10
	RegistryKeyPath string // +0x20
	DeferredCleanup bool   // +0x30
}

// Symbol: main.RequiredRelativeDirs
// Source: cmd/setup/installer.go:100 (VA: 0x1400e66a0, Size: 960 bytes)
func RequiredRelativeDirs(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 100
	// line 103
	// line 131
	v1 := filepath.join(arg0, 3, arg3, arg4, arg5)
	_ = v1
	// line 104
	// line 131
	v2 := filepath.join(v1, 3, arg3, arg4, arg5)
	_ = v2
	// line 105
	// line 131
	v3 := filepath.join(v2, 2, arg3, arg4, arg5)
	_ = v3
	// line 106
	// line 131
	v4 := filepath.join(v3, 2, arg3, arg4, arg5)
	_ = v4
	// line 107
	// line 131
	v5 := filepath.join(v4, 2, arg3, arg4, arg5)
	_ = v5
	// line 108
	// line 131
	v6 := filepath.join(v5, 2, arg3, arg4, arg5)
	_ = v6
	// line 109
	// line 131
	v7 := filepath.join(v6, 2, arg3, arg4, arg5)
	_ = v7
	// line 101
	v8 := new(struct{})
	_ = v8
	// line 102
	goto L_0346
L_0346:
	// line 101
	return
	// line 100
	goto L_0000
	return
}

// Symbol: main.NormalizeMsiTargetDir
// Source: cmd/setup/installer.go:114 (VA: 0x1400e6a60, Size: 160 bytes)
func NormalizeMsiTargetDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 114
	// line 115
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 116
	v2 := strings.Trim(v1, "\"", 1, arg4, arg5)
	_ = v2
	// line 117
	v3 := strings.TrimSpace(v2, "\"", 1, arg4, arg5)
	_ = v3
	// line 118
	// line 119
	return
	// line 121
	// line 56
	v4 := filepath.Clean("\"", 1, arg4, arg5)
	_ = v4
	// line 162
	v5 := filepath.abs(v4, "\"", 1, arg4, arg5)
	_ = v5
	// line 122
	if "\"" == nil {
		goto L_0075
	}
	// line 125
	return
L_0075:
	// line 123
	return
	// line 114
	goto L_0000
	return
}

// Symbol: main.ResolveDesktopDir
// Source: cmd/setup/installer.go:134 (VA: 0x1400e6b00, Size: 448 bytes)
func ResolveDesktopDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 134
	// line 135
	v1 := exec.Command("powershell.exe", 14, arg2, 6, arg5)
	_ = v1
	// line 136
	v2 := new(struct{})
	_ = v2
	// line 137
	v3 := v1.Output(6, arg5)
	_ = v3
	if 6 != nil {
		goto L_012a
	}
	// line 138
	v4 := strings.TrimSpace(v3, 6, arg5)
	_ = v4
L_012a:
	// line 142
	v5 := os.Getenv("USERPROFILE", 11, 6, arg5)
	_ = v5
	v6 := strings.TrimSpace(v5, 6, arg5)
	_ = v6
	// line 143
	// line 131
	v7 := filepath.join(v6, 2, 6, arg5)
	_ = v7
	// line 143
	return
	// line 145
	return
	// line 139
	return
	// line 134
	goto L_0000
	return
}

// Symbol: main.StopRunningApplication
// Source: cmd/setup/installer.go:150 (VA: 0x1400e6cc0, Size: 352 bytes)
func StopRunningApplication(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 150
	// line 240
	// line 1245
	v1 := syscall.getCurrentProcessId(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 151
	// line 1245
	// line 151
	v2 := fmt.Sprintf("PID ne %d", 9, 1, arg5)
	_ = v2
	// line 152
	v3 := exec.Command("taskkill.exe", 12, "/FI", 5, arg5)
	_ = v3
	// line 153
	v4 := new(struct{})
	_ = v4
	// line 154
	v5 := v3.Run(5, arg5)
	_ = v5
	// line 155
	v6 := time.Sleep(250000000, v3, 5, arg5)
	_ = v6
	// line 156
	return
	// line 150
	goto L_0000
	return
}

// Symbol: main.isRepositoryRoot
// Source: cmd/setup/installer.go:159 (VA: 0x1400e6e20, Size: 288 bytes)
func isRepositoryRoot(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 159
	// line 160
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 163
	// line 131
	v2 := filepath.join(v1, 2, arg3, arg4, arg5)
	_ = v2
	// line 163
	v3 := os.Stat(v2, 2, arg3, arg4, arg5)
	_ = v3
	if 2 != nil {
		goto L_007f
	}
L_007f:
	// line 166
	// line 131
	v4 := filepath.join(2, arg3, arg4, arg5)
	_ = v4
	// line 166
	v5 := os.Stat(v4, 2, arg3, arg4, arg5)
	_ = v5
	if 2 == nil {
		goto L_00cd
	}
	// line 169
	return
L_00cd:
	// line 167
	return
	// line 164
	return
	// line 161
	return
	// line 159
	goto L_0000
	return
}

// Symbol: main.ProvisionInstallDirectories
// Source: cmd/setup/installer.go:174 (VA: 0x1400e6f40, Size: 448 bytes)
func ProvisionInstallDirectories(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 174
	// line 175
	v1 := isRepositoryRoot(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_003a
	}
	// line 178
	v2 := RequiredRelativeDirs(v1, arg2, arg3, arg4, arg5)
	_ = v2
	goto L_0062
L_003a:
	// line 176
	return
L_0051:
	// line 178
L_0062:
	// line 179
	// line 131
	v3 := filepath.join(2, arg0, arg5)
	_ = v3
	// line 180
	v4 := os.MkdirAll(v3, 493, arg0, arg5)
	_ = v4
	if v4 == nil {
		goto L_0051
	}
	// line 181
	// line 180
	// line 181
	if v4 == nil {
		goto L_011f
	}
	goto L_0122
L_011f:
L_0122:
	// line 26
	v5 := fmt.errorf("không thể khởi tạo thư mục %s: %w", 43, v4, 2, arg5)
	_ = v5
	if v5 != nil {
		goto L_0186
	}
	// line 31
	// line 65
	// line 181
L_0186:
	return
	// line 184
	return
	// line 174
	goto L_0000
	return
}

// Symbol: main.RunMsiPostInstall
// Source: cmd/setup/installer.go:191 (VA: 0x1400e7100, Size: 1280 bytes)
func RunMsiPostInstall(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 191
	// line 192
	v1 := NormalizeMsiTargetDir(arg2, arg3, arg4, arg5)
	_ = v1
	// line 193
	// line 194
	// line 130
	// line 22
	v2 := paths.DefaultInstallRootDir(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 196
	// line 199
	v3 := ProvisionInstallDirectories(v2, arg2, arg3, arg4, arg5)
	_ = v3
	if v3 != nil {
		goto L_0455
	}
	// line 203
	v4 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v4
	// line 204
	// line 207
	v5 := UnregisterWindowsUninstaller(v4, 68, arg3, arg4, arg5)
	_ = v5
	// line 209
	v6 := strings.TrimSpace(68, arg3, arg4, arg5)
	_ = v6
	// line 213
	v7 := strings.TrimSpace(68, arg3, arg4, arg5)
	_ = v7
	// line 210
	// line 213
	// line 214
	// line 204
	// line 215
	// line 218
	// line 213
	// line 218
	v8 := registry.CreateKey(-2147483647, v6, 3, arg4, arg5)
	_ = v8
	// line 219
	// line 218
	// line 220
	// line 219
	// line 220
	// line 26
	v9 := fmt.errorf("không thể tạo khóa Registry MSI State %s: %w", 50, 2, arg5)
	_ = v9
	if v9 != nil {
		goto L_0222
	}
	// line 31
	// line 65
	// line 220
L_0222:
	return
	// line 218
	// line 222
	// line 308
	var recv10 any
	v10 := recv10.setStringValue("InstallLocation", 15, 1, v2)
	_ = v10
	// line 224
	if v10 != nil {
		goto L_040d
	}
	// line 227
	v11 := strings.TrimSpace(15, 1, v2)
	_ = v11
	// line 308
	var recv12 any
	v12 := recv12.setStringValue(11, 1, v11)
	_ = v12
	// line 228
	if v12 != nil {
		goto L_03c5
	}
	// line 308
	var recv13 any
	v13 := recv13.setStringValue("Version", 7, 1, "1.5.10")
	_ = v13
	// line 232
	if v13 == nil {
		goto L_036d
	}
	// line 233
	return
L_036d:
	// line 235
	return
L_03c5:
	// line 229
	return
L_040d:
	// line 225
	return
L_0455:
	// line 200
	return
	// line 197
	return
	return
	// line 191
	goto L_0000
	return
}

// Symbol: main.RunMsiPostInstall.deferwrap1
// Source: cmd/setup/installer.go:222 (VA: 0x1400e9800, Size: 64 bytes)
func _RunMsiPostInstall_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 222
	// line 70
	v1 := syscall.RegCloseKey(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 222
	return
	goto L_0000
	return
}

// Symbol: main.ReadRegisteredMsiProductCode
// Source: cmd/setup/installer.go:239 (VA: 0x1400e7600, Size: 320 bytes)
func ReadRegisteredMsiProductCode(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 239
	// line 240
	// line 239
	// line 240
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 243
	v2 := registry.OpenKey(-2147483647, arg0, arg1, 1, arg4, arg5)
	_ = v2
	// line 244
	// line 240
	// line 247
	// line 248
	v3 := v2.GetStringValue("ProductCode", 11, 1, arg4, arg5)
	_ = v3
	// line 249
	if 1 == nil {
		goto L_00ca
	}
	// line 250
	return
L_00ca:
	// line 252
	v4 := strings.TrimSpace(11, 1, arg4, arg5)
	_ = v4
	return
	// line 245
	return
	return
	// line 239
	goto L_0000
	return
}

// Symbol: main.ReadRegisteredMsiProductCode.deferwrap1
// Source: cmd/setup/installer.go:247 (VA: 0x1400e9840, Size: 64 bytes)
func _ReadRegisteredMsiProductCode_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 247
	// line 70
	v1 := syscall.RegCloseKey(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 247
	return
	goto L_0000
	return
}

// Symbol: main.ReadRegisteredMsiInstallLocation
// Source: cmd/setup/installer.go:256 (VA: 0x1400e7740, Size: 320 bytes)
func ReadRegisteredMsiInstallLocation(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 256
	// line 257
	// line 256
	// line 257
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 260
	v2 := registry.OpenKey(-2147483647, arg0, arg1, 1, arg4, arg5)
	_ = v2
	// line 261
	// line 257
	// line 264
	// line 265
	v3 := v2.GetStringValue("InstallLocation", 15, 1, arg4, arg5)
	_ = v3
	// line 266
	if 1 == nil {
		goto L_00ca
	}
	// line 267
	return
L_00ca:
	// line 269
	v4 := NormalizeMsiTargetDir(15, 1, arg4, arg5)
	_ = v4
	return
	// line 262
	return
	return
	// line 256
	goto L_0000
	return
}

// Symbol: main.ReadRegisteredMsiInstallLocation.deferwrap1
// Source: cmd/setup/installer.go:264 (VA: 0x1400e9880, Size: 64 bytes)
func _ReadRegisteredMsiInstallLocation_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 264
	// line 70
	v1 := syscall.RegCloseKey(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 264
	return
	goto L_0000
	return
}

// Symbol: main.RunMsiUninstallPurge
// Source: cmd/setup/installer.go:274 (VA: 0x1400e7880, Size: 736 bytes)
func RunMsiUninstallPurge(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 274
	// line 275
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 279
	v2 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v2
	// line 283
	v3 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v3
	// line 288
	v4 := NormalizeMsiTargetDir(arg2, arg3, arg4, arg5)
	_ = v4
	// line 276
	// line 279
	// line 280
	// line 283
	// line 284
	// line 288
	// line 289
	// line 276
	// line 290
	v5 := ReadRegisteredMsiInstallLocation(v1, v2, v3)
	_ = v5
	// line 309
	// line 310
	// line 300
	// line 292
	// line 293
	v6 := ResolveUninstallRoot(v3)
	_ = v6
	// line 300
	// line 302
	// line 297
	// line 298
	// line 300
	// line 301
	// line 296
	v7 := RunUninstaller(v6, v3)
	_ = v7
	// line 304
	// line 305
	return
	// line 296
	// line 309
	v8 := registry.DeleteKey(-2147483647, v1, v3)
	_ = v8
	// line 310
	s9 := v2 + "\\Components" + 11 + v3
	_ = s9
	v10 := registry.DeleteKey(-2147483647, s9, v2, "\\Components", 11, v3)
	_ = v10
	// line 311
	v11 := registry.DeleteKey(-2147483647, v2, "\\Components", 11, v3)
	_ = v11
	// line 313
	return
	// line 274
	goto L_0000
	return
}

// Symbol: main.LaunchInstalledApplication
// Source: cmd/setup/installer.go:318 (VA: 0x1400e7b60, Size: 352 bytes)
func LaunchInstalledApplication(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 318
	// line 319
	v1 := NormalizeMsiTargetDir(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 320
	// line 321
	v2 := ReadRegisteredMsiInstallLocation("Software\\AS_Auto_Switcher\\Install", 33, arg2, arg3, arg4, arg5)
	_ = v2
	// line 323
	// line 324
	// line 130
	// line 22
	v3 := paths.DefaultInstallRootDir(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 326
	// line 329
	// line 131
	v4 := filepath.join(v3, 3, arg3, arg4, arg5)
	_ = v4
	// line 330
	v5 := os.Stat(v4, 3, arg3, arg4, arg5)
	_ = v5
	if 3 != nil {
		goto L_0103
	}
	// line 333
	v6 := exec.Command(v4, arg5)
	_ = v6
	// line 334
	goto L_00f4
L_00f4:
	// line 335
	v7 := v6.Start(arg5)
	_ = v7
	return
L_0103:
	// line 331
	return
	// line 327
	return
	// line 318
	goto L_0000
	return
}

// Symbol: main.TriggerMsiUninstall
// Source: cmd/setup/installer.go:339 (VA: 0x1400e7cc0, Size: 288 bytes)
func TriggerMsiUninstall(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 339
	// line 341
	// line 340
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 341
	// line 65
	// line 342
	return
	// line 348
	v2 := exec.Command("msiexec.exe", 11, 1, 4, "/qnnilNUL:")
	_ = v2
	// line 349
	v3 := v2.Run(1, 4, "/qnnilNUL:")
	_ = v3
	// line 345
	return
	// line 339
	goto L_0000
	return
}

// Symbol: main.UnregisterWindowsUninstaller
// Source: cmd/setup/installer.go:480 (VA: 0x1400e7de0, Size: 384 bytes)
func UnregisterWindowsUninstaller(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 480
	// line 481
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 484
	v2 := registry.DeleteKey(-2147483647, arg0, arg1, arg3, arg4, arg5)
	_ = v2
	// line 485
	// line 481
	if v2 == nil {
		goto L_0098
	}
	// line 484
	// line 485
	v3 := errors.Is(v2, arg1, arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_00a2
	}
L_0098:
	// line 488
	return
L_00a2:
	// line 486
	// line 485
	// line 486
	if v2 == nil {
		goto L_00e2
	}
	goto L_00e5
L_00e2:
L_00e5:
	// line 26
	v4 := fmt.errorf("không thể xóa khóa Registry Uninstall %s: %w", 49, v2, 2, arg5)
	_ = v4
	if v4 != nil {
		goto L_0149
	}
	// line 31
	// line 65
	// line 486
L_0149:
	return
	// line 480
	goto L_0000
	return
}

// Symbol: main.ResolveUninstallRoot
// Source: cmd/setup/installer.go:582 (VA: 0x1400e7f60, Size: 960 bytes)
func ResolveUninstallRoot(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 582
	// line 583
	v1 := NormalizeMsiTargetDir(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 587
	v2 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v2
	// line 588
	goto L_00a0
	// line 587
	// line 588
	v3 := strings.EqualFold(v2, "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\AS_Auto_Switcher", 68, arg4, arg5)
	_ = v3
	// line 589
	// line 588
	// line 589
L_00a0:
	// line 588
	if v3 == nil {
		goto L_0172
	}
	// line 589
	v4 := registry.OpenKey(-2147483647, v2, 1, arg4, arg5)
	_ = v4
	// line 590
	v5 := v4.GetStringValue("InstallLocation", 15, 1, arg4, arg5)
	_ = v5
	// line 591
	// line 70
	v6 := syscall.RegCloseKey(v4, 15, 1, arg4, arg5)
	_ = v6
	// line 592
	if 1 != nil {
		goto L_014f
	}
	v7 := strings.TrimSpace(v5, 15, 1, arg4, arg5)
	_ = v7
	// line 593
	v8 := NormalizeMsiTargetDir(v5, 15, 1, arg4, arg5)
	_ = v8
	// line 162
	v9 := filepath.abs(v8, 15, 1, arg4, arg5)
	_ = v9
	// line 593
	if 15 != nil {
		goto L_014f
	}
	// line 162
	// line 593
	v10 := isRepositoryRoot(v9, 15, 1, arg4, arg5)
	_ = v10
	if v10 == nil {
		goto L_015c
	}
L_014f:
	// line 598
	return
L_015c:
	// line 594
	return
L_0172:
	// line 601
	v11 := os.Executable(v9, 15, 1, arg4, arg5)
	_ = v11
	if 15 != nil {
		goto L_023e
	}
	v12 := strings.TrimSpace(v11, 15, 1, arg4, arg5)
	_ = v12
	// line 602
	// line 471
	v13 := filepath.Dir(v11, 15, 1, arg4, arg5)
	_ = v13
	// line 457
	v14 := filepath.Base(v13, 15, 1, arg4, arg5)
	_ = v14
	// line 603
	v15 := strings.EqualFold(v14, "bin", 3, arg4, arg5)
	_ = v15
	if v15 == nil {
		goto L_023e
	}
	// line 604
	// line 471
	v16 := filepath.Dir(v13, "bin", 3, arg4, arg5)
	_ = v16
	// line 457
	v17 := filepath.Base(v16, "bin", 3, arg4, arg5)
	_ = v17
	// line 605
	v18 := strings.EqualFold(v17, "AS_Auto_Switcher", 16, arg4, arg5)
	_ = v18
	if v18 == nil {
		goto L_023e
	}
	v19 := isRepositoryRoot(v16, "AS_Auto_Switcher", 16, arg4, arg5)
	_ = v19
	if v19 == nil {
		goto L_035a
	}
L_023e:
	// line 611
	v20 := ReadRegisteredMsiInstallLocation("Software\\AS_Auto_Switcher\\Install", 33, "AS_Auto_Switcher", 16, arg4, arg5)
	_ = v20
	v21 := isRepositoryRoot(v20, "AS_Auto_Switcher", 16, arg4, arg5)
	_ = v21
	if v21 == nil {
		goto L_0344
	}
	// line 615
	v22 := registry.OpenKey(-2147483647, "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\AS_Auto_Switcher", 68, 1, arg4, arg5)
	_ = v22
	// line 616
	v23 := v22.GetStringValue("InstallLocation", 15, 1, arg4, arg5)
	_ = v23
	// line 617
	// line 70
	v24 := syscall.RegCloseKey(v22, 15, 1, arg4, arg5)
	_ = v24
	// line 618
	if 1 != nil {
		goto L_031b
	}
	v25 := strings.TrimSpace(v23, 15, 1, arg4, arg5)
	_ = v25
	// line 162
	v26 := filepath.abs(v23, 15, 1, arg4, arg5)
	_ = v26
	// line 619
	if 15 != nil {
		goto L_031b
	}
	// line 162
	// line 619
	v27 := isRepositoryRoot(v26, 15, 1, arg4, arg5)
	_ = v27
	if v27 == nil {
		goto L_032e
	}
L_031b:
	// line 130
	// line 22
	v28 := paths.DefaultInstallRootDir(v27, 15, 1, arg4, arg5)
	_ = v28
	// line 625
	return
L_032e:
	// line 620
	return
L_0344:
	// line 612
	return
L_035a:
	// line 606
	return
	// line 584
	return
	// line 582
	goto L_0000
	return
}

// Symbol: main.ValidateSafeUninstallRoot
// Source: cmd/setup/installer.go:629 (VA: 0x1400e8320, Size: 608 bytes)
func ValidateSafeUninstallRoot(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 629
	// line 630
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 56
	v2 := filepath.Clean(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 631
	// line 632
	return
	// line 56
	// line 634
	// line 471
	v3 := filepath.Dir(arg2, arg3, arg4, arg5)
	_ = v3
	// line 635
	goto L_009b
	// line 638
	// line 471
	// line 635
	// line 471
L_009b:
	// line 635
	if v3 != nil {
		goto L_00c9
	}
	// line 471
	v4 := filepath.Dir(v3, arg3, arg4, arg5)
	_ = v4
	// line 635
	goto L_00c5
L_00c5:
	if 0 == nil {
		goto L_00e1
	}
L_00c9:
	// line 636
	return
L_00e1:
	// line 638
	v5 := isRepositoryRoot(arg3, arg4, arg5)
	_ = v5
	if v5 != nil {
		goto L_0226
	}
	// line 457
	v6 := filepath.Base(arg3, arg4, arg5)
	_ = v6
	// line 642
	v7 := strings.EqualFold(v6, "AS_Auto_Switcher", 16, arg4, arg5)
	_ = v7
	if v7 != nil {
		goto L_0219
	}
	// line 646
	// line 131
	v8 := filepath.join(v7, 3, 16, arg4, arg5)
	_ = v8
	// line 646
	v9 := os.Stat(v8, 3, 16, arg4, arg5)
	_ = v9
	if 3 != nil {
		goto L_0197
	}
L_0197:
	// line 649
	// line 131
	v10 := filepath.join(2, 16, arg4, arg5)
	_ = v10
	// line 649
	v11 := os.Stat(v10, 2, 16, arg4, arg5)
	_ = v11
	if 2 != nil {
		goto L_01e8
	}
L_01e8:
	// line 653
	return
	// line 650
	return
	// line 647
	return
L_0219:
	// line 643
	return
L_0226:
	// line 639
	return
	// line 629
	goto L_0000
	return
}

// Symbol: main.ScheduleDeferredDirRemoval
// Source: cmd/setup/installer.go:658 (VA: 0x1400e8580, Size: 512 bytes)
func ScheduleDeferredDirRemoval(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 658
	// line 659
	v1 := ValidateSafeUninstallRoot(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_01ce
	}
	// line 662
	// line 1179
	v2 := strings.Replace(arg0, arg1, "'", 1, "''", 2)
	_ = v2
	// line 663
	v3 := fmt.Sprintf("Start-Sleep -Milliseconds 800; Remove-Item -LiteralPath '%s' -Recurse -Force -ErrorAction SilentlyContinue", 106, "'", 1, 2)
	_ = v3
	// line 664
	v4 := exec.Command("powershell.exe", 14, "'", 6, 2)
	_ = v4
	// line 488
	v5 := os.tempDir(v4, "'", 6, 2)
	_ = v5
	// line 665
	// line 666
	v6 := new(struct{})
	_ = v6
	goto L_01b6
L_01b6:
	// line 667
	v7 := v4.Start(6, 2)
	_ = v7
	return
L_01ce:
	// line 660
	return
	// line 658
	goto L_0000
	return
}

// Symbol: main.RunUninstaller
// Source: cmd/setup/installer.go:671 (VA: 0x1400e8780, Size: 1280 bytes)
func RunUninstaller(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 671
	// line 672
	v1 := strings.TrimSpace(arg5, arg6, arg2, arg3, arg4)
	_ = v1
	// line 677
	// line 673
	// line 677
	v2 := ResolveUninstallRoot(arg0, arg1, v1, 68, arg5)
	_ = v2
	// line 678
	v3 := strings.TrimSpace(v2, v1, 68, arg5)
	_ = v3
	// line 673
	// line 681
	// line 162
	v4 := filepath.abs(v2, v1, 68, arg5)
	_ = v4
	// line 682
	if v1 == nil {
		goto L_0172
	}
	// line 683
	if v1 == nil {
		goto L_00f8
	}
L_00f8:
	// line 26
	v5 := fmt.errorf("đường dẫn gỡ cài đặt không hợp lệ: %w", 54, 1, arg5)
	_ = v5
	if v5 != nil {
		goto L_0161
	}
	// line 31
	// line 65
	// line 683
L_0161:
	return
L_0172:
	// line 162
	// line 685
	v6 := ValidateSafeUninstallRoot(16, 1, arg5)
	_ = v6
	if v6 != nil {
		goto L_046a
	}
	// line 689
	if arg7 == 0 {
		goto L_019d
	}
	// line 690
	v7 := StopRunningApplication(v6, 16, 1, arg5)
	_ = v7
L_019d:
	// line 693
	// line 694
	// line 695
	// line 694
	goto L_01e7
	// line 695
L_01e7:
	// line 693
	// line 694
	// line 695
	// line 698
	v8 := strings.TrimSpace(arg2, arg3, 1, v1, arg5)
	_ = v8
	// line 699
	// line 700
	v9 := ResolveDesktopDir(v8, 1, v1, arg5)
	_ = v9
	// line 702
	// line 722
	// line 702
	goto L_02dc
	// line 703
	// line 131
	v10 := filepath.join(v9, 2, 1, 56, arg5)
	_ = v10
	// line 704
	v11 := os.Remove(v10, 2, 1, 56, arg5)
	_ = v11
	if v11 == nil {
		goto L_029c
	}
	// line 91
	v12 := os.underlyingErrorIs(v11, 56, arg5)
	_ = v12
	// line 704
	if v12 == nil {
		goto L_02d7
	}
L_029c:
	// line 705
	goto L_02d1
L_02d1:
	goto L_02dc
L_02d7:
	// line 722
L_02dc:
	// line 709
	// line 710
	v13 := UnregisterWindowsUninstaller(v1, v10, 56, arg5)
	_ = v13
	if v13 != nil {
		goto L_0459
	}
	// line 715
	// line 131
	v14 := filepath.join(v13, 2, v10, 56, arg5)
	_ = v14
	// line 74
	v15 := os.removeAll(v14, 2, v10, 56, arg5)
	_ = v15
	// line 716
	// line 131
	v16 := filepath.join(v15, 2, v10, 56, arg5)
	_ = v16
	// line 74
	v17 := os.removeAll(v16, 2, v10, 56, arg5)
	_ = v17
	// line 717
	// line 131
	v18 := filepath.join(v17, 3, v10, 56, arg5)
	_ = v18
	// line 717
	v19 := os.Remove(v18, 3, v10, 56, arg5)
	_ = v19
	// line 719
	// line 74
	v20 := os.removeAll(16, 3, v10, 56, arg5)
	_ = v20
	// line 721
	v21 := os.Stat(16, 3, v10, 56, arg5)
	_ = v21
	if 3 == nil {
		goto L_0425
	}
	// line 728
	// line 721
	goto L_044c
L_0425:
	// line 722
	// line 723
	if arg8 == 0 {
		goto L_044c
	}
	// line 724
	v22 := ScheduleDeferredDirRemoval(16, 3, v10, 56, arg5)
	_ = v22
	// line 728
L_044c:
	return
L_0459:
	// line 711
	return
L_046a:
	// line 686
	return
	// line 679
	return
	// line 671
	goto L_0000
	return
}
