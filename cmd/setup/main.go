// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/cmd/setup/main.go).
package main

import (
	"as-auto-switcher/internal/core/version"
	"flag"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
)

// Symbol: main.main
// Source: cmd/setup/main.go:17 (VA: 0x1400e8c80, Size: 1824 bytes)
func main() {
L_0000:
	// line 17
	// line 19
	// line 20
	// line 21
	// line 22
	// line 31
	// line 243
	// line 885
	var recv1 any
	v1 := recv1.Var(16, "target-dir", 10, "Custom installation/uninstallation directory")
	_ = v1
	// line 32
	// line 243
	// line 885
	var recv2 any
	v2 := recv2.Var(16, "desktop-dir", 11, "Custom Desktop directory for shortcut")
	_ = v2
	// line 33
	// line 243
	// line 23
	// line 24
	// line 25
	// line 26
	// line 27
	// line 28
	// line 885
	var recv3 any
	v3 := recv3.Var(16, "product-code", 12, "MSI ProductCode GUID")
	_ = v3
	// line 34
	// line 129
	// line 755
	var recv4 any
	v4 := recv4.Var(7, "silent", 6, "Run silently without dialog prompts")
	_ = v4
	// line 35
	// line 129
	// line 755
	var recv5 any
	v5 := recv5.Var(7, "S", 1, "Run silently (shorthand)")
	_ = v5
	// line 36
	// line 129
	// line 755
	v6 := arg7.Var("uninstall", 9, "Uninstall AS Auto Switcher and remove all data")
	_ = v6
	// line 37
	// line 129
	// line 755
	v7 := arg7.Var("msi-stop-app", 12, "Internal MSI helper: stop running AS_Auto_Switcher.exe")
	_ = v7
	// line 38
	// line 129
	// line 755
	v8 := arg7.Var("msi-post-install", 16, "Internal MSI helper: provision runtime directories and save state")
	_ = v8
	// line 39
	// line 129
	// line 755
	v9 := arg7.Var("msi-uninstall-purge", 19, "Internal MSI helper: purge all runtime data on true uninstall")
	_ = v9
	// line 40
	// line 129
	// line 755
	v10 := arg7.Var("msi-launch", 10, "Internal MSI helper: launch installed AS_Auto_Switcher.exe")
	_ = v10
	// line 41
	// line 129
	// line 755
	var recv11 any
	v11 := recv11.Var(7, "version", "Print version")
	_ = v11
	// line 1188
	// line 42
	// line 1188
	var recv12 any
	v12 := recv12.Parse("Print version")
	_ = v12
	// line 44
	// line 50
	// line 56
	// line 69
	// line 86
	// line 87
	v13 := LaunchInstalledApplication(16, "Print version")
	_ = v13
	// line 88
	return
	// line 93
	v14 := runUninstallFlow(16)
	_ = v14
	// line 94
	return
	// line 70
	// line 71
	// line 72
	// line 73
	// line 70
	v15 := RunMsiUninstallPurge(v14, 16)
	_ = v15
	// line 75
	// line 70
	// line 76
	v16 := fmt.Fprintln(v15, 1, 16)
	_ = v16
	// line 77
	v17 := os.Exit(1, 16)
	_ = v17
	// line 79
	if v15 == nil {
		goto L_059d
	}
	// line 80
	v18 := ScheduleDeferredDirRemoval(1, 16)
	_ = v18
L_059d:
	// line 82
	return
	// line 57
	// line 58
	// line 59
	// line 60
	// line 57
	v19 := RunMsiPostInstall(v18, 1, 16)
	_ = v19
	// line 61
	// line 62
	v20 := fmt.Fprintln(v19, 1, 16)
	_ = v20
	// line 63
	v21 := os.Exit(1, 16)
	_ = v21
	// line 65
	return
	// line 51
	v22 := StopRunningApplication(v21, 1, 16)
	_ = v22
	// line 52
	return
	// line 45
	v23 := version.GetBuildInfo(v22, 1, 16)
	_ = v23
	// line 307
	v24 := fmt.Fprintln(v23, 1, 16)
	_ = v24
	// line 46
	return
	// line 1188
	// line 17
	goto L_0000
	return
}

// Symbol: main.runUninstallFlow
// Source: cmd/setup/main.go:96 (VA: 0x1400e93a0, Size: 960 bytes)
func runUninstallFlow(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 96
	// line 97
	// line 98
	v1 := showMessageBox("Bạn có chắc chắn muốn gỡ cài đặt hoàn toàn AS Auto Switcher và xóa toàn bộ dữ liệu liên quan khỏi máy tính không?", 145, "Gỡ cài đặt AS Auto Switcher", 33, 36, arg5)
	_ = v1
	// line 103
	if v1 != 6 {
		goto L_0373
	}
	// line 110
	v2 := NormalizeMsiTargetDir(arg0, arg1, "Gỡ cài đặt AS Auto Switcher", 33, 36, arg5)
	_ = v2
	// line 111
	v3 := ReadRegisteredMsiProductCode("Software\\AS_Auto_Switcher\\Install", 33, "Gỡ cài đặt AS Auto Switcher", 36, arg5)
	_ = v3
	// line 112
	v4 := ResolveUninstallRoot("Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\AS_Auto_Switcher", 68, 36, arg5)
	_ = v4
	// line 113
	v5 := TriggerMsiUninstall(v3, 68, 36, arg5)
	_ = v5
	if v5 == nil {
		goto L_030e
	}
	// line 134
	// line 135
	// line 136
	// line 137
	// line 134
	v6 := RunMsiUninstallPurge(v5, 68, 36, arg5)
	_ = v6
	// line 139
	// line 97
	// line 140
	// line 139
	// line 140
	goto L_0255
	// line 134
	// line 142
	// line 139
	// line 142
	goto L_01e5
L_01e5:
	// line 134
	// line 142
	v7 := fmt.Sprintf("Gỡ cài đặt AS Auto Switcher thất bại:\n\n%v", 51, 1)
	_ = v7
	// line 141
	v8 := showMessageBox(v7, "Gỡ cài đặt AS Auto Switcher - Lỗi", 41, 16)
	_ = v8
	// line 139
	// line 159
	// line 147
	// line 97
	// line 147
L_0255:
	v9 := fmt.Fprintln(v6, 1)
	_ = v9
	// line 148
	v10 := os.Exit(1)
	_ = v10
	// line 97
	// line 159
	// line 148
	goto L_02c2
	// line 97
L_02c2:
	// line 151
	// line 152
	v11 := showMessageBox("Đã gỡ cài đặt hoàn toàn AS Auto Switcher khỏi máy tính.", 69, "Gỡ cài đặt AS Auto Switcher", 33, 64)
	_ = v11
	// line 159
	if v6 == nil {
		goto L_0305
	}
	// line 160
	v12 := ScheduleDeferredDirRemoval(33, 64)
	_ = v12
L_0305:
	// line 162
	return
L_030e:
	// line 97
	// line 114
	// line 115
	v13 := showMessageBox("Đã gỡ cài đặt hoàn toàn AS Auto Switcher khỏi máy tính.", 69, "Gỡ cài đặt AS Auto Switcher", 33, 64)
	_ = v13
	// line 124
	// line 125
	v14 := os.Stat(v4, "Gỡ cài đặt AS Auto Switcher", 33, 64)
	_ = v14
	if "Gỡ cài đặt AS Auto Switcher" != nil {
		goto L_036a
	}
	// line 126
	v15 := ScheduleDeferredDirRemoval(v4, "Gỡ cài đặt AS Auto Switcher", 33, 64)
	_ = v15
L_036a:
	// line 129
	return
L_0373:
	// line 104
	return
	// line 96
	goto L_0000
	return
}

// Symbol: main.showMessageBox
// Source: cmd/setup/main.go:164 (VA: 0x1400e9760, Size: 160 bytes)
func showMessageBox(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 164
	// line 168
	// line 165
	v1 := windows.UTF16PtrFromString(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 166
	v2 := windows.UTF16PtrFromString(arg2, arg3, arg4, arg5)
	_ = v2
	// line 167
	v3 := windows.MessageBox(v1, v2, arg4, arg5)
	_ = v3
	// line 168
	return
	// line 164
	goto L_0000
	return
}
