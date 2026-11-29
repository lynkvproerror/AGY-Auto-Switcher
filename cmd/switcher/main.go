// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/cmd/switcher/main.go).
package main

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/internal/core/version"
	"as-auto-switcher/internal/engines/antigravity/connector"
	"as-auto-switcher/internal/engines/antigravity/manager"
	"as-auto-switcher/internal/engines/antigravity/store"
	connector_codex "as-auto-switcher/internal/engines/codex/connector"
	"as-auto-switcher/internal/engines/codex/reloader"
	"as-auto-switcher/internal/platform/paths"
	"as-auto-switcher/internal/platform/window"
	"as-auto-switcher/ui"
	"as-auto-switcher/updater"
	"encoding/json"
	"fmt"
	"golang.org/x/sys/windows"
	"log"
	"os"
	"strings"
)

// PlatformDiagnostics size=136 bytes
type PlatformDiagnostics struct {
	OS                          string `json:"os"`                          // +0x0
	Arch                        string `json:"arch"`                        // +0x10
	Version                     string `json:"version"`                     // +0x20
	InstallMode                 string `json:"installMode"`                 // +0x30
	InstallRoot                 string `json:"installRoot"`                 // +0x40
	StoreRoot                   string `json:"storeRoot"`                   // +0x50
	AntigravityAppStorageExists bool   `json:"antigravityAppStorageExists"` // +0x60
	AntigravityServerDetected   bool   `json:"antigravityServerDetected"`   // +0x61
	CodexBinaryPath             string `json:"codexBinaryPath"`             // +0x68
	CodexAuthPath               string `json:"codexAuthPath"`               // +0x78
}

// Symbol: main.collectPlatformDiagnostics
// Source: cmd/switcher/main.go:44 (VA: 0x140aa3fc0, Size: 576 bytes)
func collectPlatformDiagnostics(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 44
	// line 45
	v1 := os.Executable(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 46
	v2 := updater.DetectInstallMode(v1, arg5)
	_ = v2
	// line 49
	v3 := paths.AntigravityAppStoragePath(v2, arg5)
	_ = v3
	v4 := strings.TrimSpace(v3, arg5)
	_ = v4
	goto L_00a7
	// line 50
	v5 := os.Stat(arg5)
	_ = v5
	if 0 == nil {
		goto L_0090
	}
	goto L_00a7
L_0090:
	goto L_00a7
L_00a7:
	// line 55
	// line 56
	v6 := connector.QueryLanguageServerProcesses(1, arg5)
	_ = v6
	if 0 != nil {
		goto L_00c2
	}
	// line 60
	goto L_00c4
L_00c2:
L_00c4:
	v7 := connector_codex.FindCodexBinary(arg5)
	_ = v7
	// line 61
	v8 := reloader.ResolveDefaultCodexAuthPath(arg5)
	_ = v8
	// line 66
	// line 69
	v9 := store.GetDefaultRootStoreDir(v8, arg5)
	_ = v9
	// line 73
	// line 66
	// line 67
	// line 68
	// line 69
	// line 70
	// line 71
	// line 72
	// line 73
	// line 63
	return
	// line 44
	goto L_0000
	return
}

// Symbol: main.printPlatformDiagnostics
// Source: cmd/switcher/main.go:77 (VA: 0x140aa4200, Size: 384 bytes)
func printPlatformDiagnostics(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	// line 78
	if arg0 != nil {
		goto L_0040
	}
	// line 79
L_0040:
	// line 81
	// line 125
	// line 126
	// line 127
	// line 82
	// line 170
	// line 171
	// line 83
	v1 := collectPlatformDiagnostics(arg0, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := arg3.Encode(arg4, arg5)
	_ = v2
	return
	// line 77
	goto L_0000
	return
}

// Symbol: main.main
// Source: cmd/switcher/main.go:86 (VA: 0x140aa4380, Size: 1664 bytes)
func main() {
L_0000:
	// line 86
	// line 88
	// line 89
	v1 := version.GetBuildInfo(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	// line 307
	v2 := fmt.Fprintln(v1, 1, arg5)
	_ = v2
	// line 90
	return
	// line 92
	// line 93
	v3 := printPlatformDiagnostics(v2, 1, arg5)
	_ = v3
	if v3 == nil {
		goto L_0170
	}
	// line 94
	if v3 == nil {
		goto L_0134
	}
L_0134:
	v4 := fmt.Fprintln(1, arg5)
	_ = v4
	// line 95
	v5 := os.Exit(1, arg5)
	_ = v5
L_0170:
	// line 97
	return
	// line 101
	v6 := ui.TryAcquireSingleInstance("⚡ AS Auto Switcher", 20, 1, arg5)
	_ = v6
	// line 102
	// line 104
	v7 := os.Exit(1, arg5)
	_ = v7
	// line 106
	// line 108
	v8 := os.Executable(v6, _main_deferwrap1, 1, arg5)
	_ = v8
	// line 109
	v9 := paths.UpdaterStagingBaseDir(v8, _main_deferwrap1, 1, arg5)
	_ = v9
	v10 := runStartupArtifactCleanup(v8, v9, "1.5.10")
	_ = v10
	// line 112
	v11 := store.GetDefaultRootStoreDir(v10, v9, "1.5.10")
	_ = v11
	// line 113
	// line 112
	// line 114
	v12 := store.MigrateLegacyRootStore(v11, v9, "1.5.10")
	_ = v12
	if v12 == nil {
		goto L_02bd
	}
	// line 115
	if v12 == nil {
		goto L_0246
	}
L_0246:
	// line 26
	v13 := fmt.errorf("Không di chuyển được kho tài khoản cũ: %w", 52, v9, 1)
	_ = v13
	if v13 != nil {
		goto L_02ae
	}
	// line 31
	// line 65
	// line 115
L_02ae:
	v14 := showStartupError(16, 1)
	_ = v14
	// line 116
	v15 := os.Exit(1)
	_ = v15
L_02bd:
	// line 119
	v16 := store.MigrateLegacyDiscoveredStore(v11, 1)
	_ = v16
	if v16 == nil {
		goto L_035d
	}
	// line 120
	if v16 == nil {
		goto L_02e6
	}
L_02e6:
	// line 26
	v17 := fmt.errorf("Không di chuyển được danh sách tài khoản quét Chrome cũ: %w", 72, 1)
	_ = v17
	if v17 != nil {
		goto L_034e
	}
	// line 31
	// line 65
	// line 120
L_034e:
	v18 := showStartupError(16, 1)
	_ = v18
	// line 121
	v19 := os.Exit(1)
	_ = v19
L_035d:
	// line 126
	v20 := store.NewAccountStore(1)
	_ = v20
	// line 127
	// line 128
	// line 26
	v21 := fmt.errorf("Không mở được kho tài khoản: %w", 41, 1)
	_ = v21
	if v21 != nil {
		goto L_03ee
	}
	// line 31
	// line 65
	// line 128
L_03ee:
	v22 := showStartupError(16, 1)
	_ = v22
	// line 129
	v23 := os.Exit(1)
	_ = v23
	// line 132
	// line 52
	// line 53
	// line 54
	// line 55
	// line 56
	// line 57
	// line 133
	v24 := manager.NewAccountManager(v20, 80, 1)
	_ = v24
	// line 134
	// line 133
	// line 135
	// line 26
	v25 := fmt.errorf("Không khởi tạo được danh sách tài khoản: %w", 56, 1)
	_ = v25
	if v25 != nil {
		goto L_04e5
	}
	// line 31
	// line 65
	// line 135
L_04e5:
	v26 := showStartupError(16, 1)
	_ = v26
	// line 136
	v27 := os.Exit(1)
	_ = v27
	// line 140
	v28 := ui.NewApp(v24, 1)
	_ = v28
	// line 141
	// line 142
	// line 26
	v29 := fmt.errorf("Không mở được giao diện: %w", 36, 1)
	_ = v29
	if v29 != nil {
		goto L_0583
	}
	// line 31
	// line 65
	// line 142
L_0583:
	v30 := showStartupError(16, 1)
	_ = v30
	// line 143
	v31 := os.Exit(1)
	_ = v31
	// line 147
	v32 := v28.ShowAndRun(1)
	_ = v32
	// line 149
	goto L_060d
L_060d:
	v33 := finishPendingUpdate(16, 1)
	_ = v33
	if v33 != nil {
		goto L_063e
	}
	// line 150
	v34 := os.Exit(1, 16)
	_ = v34
L_063e:
	// line 152
	return
	// line 88
	return
	// line 86
	goto L_0000
	return
}

// Symbol: main.main.deferwrap1
// Source: cmd/switcher/main.go:106 (VA: 0x140aa4fa0, Size: 128 bytes)
func _main_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 106
	// line 82
	// line 106
	// line 83
	var recv1 any
	v1 := recv1.Call(8, 1, arg4, arg5)
	_ = v1
	// line 84
	// line 106
	return
	goto L_0000
	return
}

// Symbol: main.runStartupArtifactCleanup
// Source: cmd/switcher/main.go:154 (VA: 0x140aa4a00, Size: 512 bytes)
func runStartupArtifactCleanup(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 154
	// line 161
	if arg7 != nil {
		goto L_0040
	}
L_0040:
	// line 164
	if arg6 != nil {
		goto L_004c
	}
L_004c:
	// line 161
	// line 167
	// line 164
	// line 167
	if arg0 == nil {
		goto L_0182
	}
	// line 168
	// line 169
	if arg0 == nil {
		goto L_0182
	}
	// line 170
	if arg0 == nil {
		goto L_0102
	}
	goto L_0105
L_0102:
L_0105:
	// line 169
	// line 170
	// line 408
	var recv1 any
	v1 := recv1.output(2, arg3, arg4, arg5)
	_ = v1
	// line 171
	return
L_0182:
	// line 174
	return
	// line 154
	goto L_0000
	return
}

// Symbol: main.finishPendingUpdate
// Source: cmd/switcher/main.go:177 (VA: 0x140aa4c00, Size: 800 bytes)
func finishPendingUpdate(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 177
	// line 183
	if arg0 == nil {
		goto L_02c7
	}
	if arg0 == nil {
		goto L_02c7
	}
	// line 186
	if arg1 != nil {
		goto L_0175
	}
	// line 187
	if arg2 == nil {
		goto L_007b
	}
	// line 188
L_007b:
	// line 190
	if arg3 == nil {
		goto L_016a
	}
	// line 191
	v1 := i18n.Current(arg1, arg3, arg4, arg5)
	_ = v1
	v2 := fmt.Sprintf(306, 1, arg5)
	_ = v2
	// line 65
	goto L_0150
L_0150:
	// line 191
L_016a:
	// line 193
	return
L_0175:
	// line 195
	if arg2 == nil {
		goto L_02b9
	}
	// line 196
	if arg2 == nil {
		goto L_01bd
	}
	// line 197
	// line 195
	// line 200
L_01bd:
	// line 199
	if arg3 == nil {
		goto L_02ae
	}
	// line 200
	v3 := i18n.Current(arg2, 16, arg3, 1, arg5)
	_ = v3
	// line 195
	// line 200
	if arg2 == nil {
		goto L_0200
	}
L_0200:
	v4 := fmt.Sprintf(306, 1, arg5)
	_ = v4
	// line 65
	goto L_0294
L_0294:
	// line 200
L_02ae:
	// line 202
	return
L_02b9:
	// line 204
	return
L_02c7:
	// line 184
	return
	// line 177
	goto L_0000
	return
}

// Symbol: main.showStartupError
// Source: cmd/switcher/main.go:207 (VA: 0x140aa4f20, Size: 128 bytes)
func showStartupError(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 207
	// line 208
	if arg0 == nil {
		goto L_0043
	}
	// line 211
	v1 := window.ShowStartupError("AS Auto Switcher", 16, arg1, arg4, arg5)
	_ = v1
	// line 212
	return
L_0043:
	// line 209
	return
	// line 207
	goto L_0000
	return
}
