// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/clireloader/platform_windows.go).
package clireloader

import (
	"as-auto-switcher/internal/platform/proc"
	"errors"
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type TerminalKind string

// logEntry size=40 bytes
type logEntry struct {
	path  string    // +0x0
	mtime time.Time // +0x10
}

// parsedArg size=24 bytes
type parsedArg struct {
	val    string // +0x0
	quoted bool   // +0x10
}

// parsedSession size=120 bytes
type parsedSession struct {
	proc            proc.ProcessInfo // +0x0
	explicitConvID  string           // +0x48
	hasContinueFlag bool             // +0x58
	preservedFlags  []string         // +0x60
}

// LaunchSpec size=72 bytes
type LaunchSpec struct {
	TerminalKind TerminalKind // +0x0
	BinaryPath   string       // +0x10
	WorkingDir   string       // +0x20
	Args         []string     // +0x30
}

// cliSummaryRecord size=72 bytes
type cliSummaryRecord struct {
	conversationID   string    // +0x0
	workspaceProject string    // +0x10
	killed           bool      // +0x20
	lastModifiedTime time.Time // +0x28
	hasModTime       bool      // +0x40
}

// processBasicInformation size=48 bytes
type processBasicInformation struct {
	Reserved1       uintptr    // +0x0
	PebBaseAddress  uintptr    // +0x8
	Reserved2       [2]uintptr // +0x10
	UniqueProcessId uintptr    // +0x20
	Reserved3       uintptr    // +0x28
}

// CLIInstance size=112 bytes
type CLIInstance struct {
	PID            int          `json:"pid"`                        // +0x0
	StartNano      int64        `json:"start_nano,omitempty"`       // +0x8
	ParentShellPID int          `json:"parent_shell_pid,omitempty"` // +0x10
	TerminalKind   TerminalKind `json:"terminal_kind"`              // +0x18
	BinaryPath     string       `json:"binary_path"`                // +0x28
	WorkingDir     string       `json:"working_dir"`                // +0x38
	PreservedFlags []string     `json:"preserved_flags,omitempty"`  // +0x48
	ConversationID string       `json:"conversation_id,omitempty"`  // +0x60
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.checkFileLockedPlatform
// Source: internal/engines/antigravity/clireloader/platform_windows.go:53 (VA: 0x1405d60e0, Size: 416 bytes)
func checkFileLockedPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 53
	// line 54
	v1 := windows.UTF16PtrFromString(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 55
	// line 58
	v2 := windows.CreateFile(v1, -1073741824, 7, 3, 128)
	_ = v2
	// line 67
	// line 58
	// line 68
	v3 := errors.Is(7, 3, 128)
	_ = v3
	if v3 != nil {
		goto L_0095
	}
	v4 := errors.Is(7, "!", 3, 128)
	_ = v4
	if v4 == nil {
		goto L_00a1
	}
L_0095:
	// line 69
	return
L_00a1:
	// line 71
	return
	// line 58
	// line 74
	// line 75
	v5 := windows.LockFileEx(3, 1, 128)
	_ = v5
	// line 83
	if v5 == nil {
		goto L_0141
	}
	// line 75
	// line 84
	v6 := windows.CloseHandle(1, 128)
	_ = v6
	// line 85
	v7 := errors.Is(v5, 1, 128)
	_ = v7
	if v7 != nil {
		goto L_012a
	}
	v8 := errors.Is(" ", 128)
	_ = v8
	if v8 == nil {
		goto L_0135
	}
L_012a:
	// line 86
	return
L_0135:
	// line 88
	return
L_0141:
	// line 91
	v9 := windows.UnlockFileEx(1, 128)
	_ = v9
	// line 92
	v10 := windows.CloseHandle(1, 128)
	_ = v10
	// line 93
	return
	// line 56
	return
	// line 53
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.readWorkingDirPlatform
// Source: internal/engines/antigravity/clireloader/platform_windows.go:97 (VA: 0x1405d6280, Size: 1024 bytes)
func readWorkingDirPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 97
	// line 98
	if arg0 <= nil {
		goto L_03a1
	}
	// line 101
	v1 := windows.OpenProcess(1040, arg0, arg3, arg4, arg5)
	_ = v1
	// line 102
	// line 101
	// line 105
	// line 107
	// line 108
	v2 := new(uint32)
	_ = v2
	// line 112
	// line 114
	// line 109
	// line 110
	// line 111
	// line 112
	// line 113
	// line 114
	// line 109
	var recv3 any
	v3 := recv3.Call(40, 5, arg4, arg5)
	_ = v3
	// line 116
	if v3 < nil {
		goto L_0138
	}
L_0138:
	// line 117
	return
	// line 121
	// line 122
	// line 125
	// line 123
	v4 := windows.ReadProcessMemory(v1, 5, 8, arg4, 48)
	_ = v4
	// line 129
	if v4 != nil {
		goto L_01af
	}
	if 0 != nil {
		goto L_01e3
	}
L_01af:
	// line 130
	return
L_01e3:
	// line 134
	// line 137
	// line 135
	v5 := windows.ReadProcessMemory(v1, 5, 16, arg4, 48)
	_ = v5
	// line 141
	if v5 != nil {
		goto L_0236
	}
	if 0 == nil {
		goto L_0236
	}
	if 0 > 4096 {
		goto L_0236
	}
	if 0 != 0 {
		goto L_026a
	}
L_0236:
	// line 142
	return
L_026a:
	// line 145
	if 0 > 16 {
		goto L_0291
	}
	goto L_02ae
L_0291:
	// line 146
L_02ae:
	// line 149
	if 0 <= nil {
		goto L_03b7
	}
	// line 146
	// line 148
	// line 150
	// line 146
	v6 := windows.ReadProcessMemory(v1, arg4)
	_ = v6
	// line 152
	if v6 != nil {
		goto L_0357
	}
	// line 95
	v7 := syscall.UTF16ToString(arg4)
	_ = v7
	// line 156
	v8 := strings.TrimSpace(v7, arg4)
	_ = v8
	// line 157
	// line 158
	v9 := strings.TrimRight(v8, "\\", 1, arg4)
	_ = v9
	// line 160
	return
L_0357:
	// line 153
	return
	// line 103
	return
L_03a1:
	// line 99
	return
L_03b7:
	// line 149
	return
	// line 97
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.readWorkingDirPlatform.deferwrap1
// Source: internal/engines/antigravity/clireloader/platform_windows.go:105 (VA: 0x1405dfec0, Size: 64 bytes)
func _readWorkingDirPlatform_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 105
	v1 := windows.CloseHandle(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.terminateGracefulPlatform
// Source: internal/engines/antigravity/clireloader/platform_windows.go:163 (VA: 0x1405d6680, Size: 1024 bytes)
func terminateGracefulPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 163
	// line 164
	if arg2 > nil {
		goto L_0046
	}
	goto L_0076
L_0046:
	// line 240
	// line 1245
	v1 := syscall.getCurrentProcessId(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 164
	// line 172
	// line 167
	// line 164
	// line 172
L_0076:
	// line 164
	if v1 != nil {
		goto L_01c2
	}
	// line 53
	if arg2 > nil {
		goto L_0089
	}
	// line 164
	goto L_00b3
L_0089:
	// line 56
	v2 := proc.isAlivePlatform(arg2, arg1, arg3, arg4, arg5)
	_ = v2
	// line 53
	// line 172
	// line 167
	// line 164
	// line 172
L_00b3:
	// line 164
	if v2 == nil {
		goto L_01c2
	}
	// line 215
	// line 53
	v3 := strconv.FormatInt(arg2, 10, arg3, arg4, arg5)
	_ = v3
	// line 172
	v4 := exec.CommandContext(arg0, arg1, "taskkill", 8, arg4, 2)
	_ = v4
	// line 173
	// line 167
	// line 172
	// line 126
	// line 167
	if v4 == nil {
		goto L_0196
	}
	// line 172
	// line 129
	// line 347
	v5 := new(struct{})
	_ = v5
	// line 348
	// line 349
	// line 347
	goto L_018c
L_018c:
	// line 174
L_0196:
	v6 := v4.Run(8, arg4, 2)
	_ = v6
	// line 176
	v7 := time.Now(v6, v4, 8, arg4, 2)
	_ = v7
	v8 := v7.Add(v4, arg3, arg4, 2)
	_ = v8
	// line 177
	goto L_01cf
L_01c2:
	// line 165
	return
L_01cf:
	// line 177
	v9 := time.Now(v4, arg3, arg4, 2)
	_ = v9
	v10 := v9.Before(v4, v8)
	_ = v10
	if v10 == nil {
		goto L_02b5
	}
	// line 164
	// line 53
	if arg2 <= nil {
		goto L_02a8
	}
	// line 56
	v11 := proc.isAlivePlatform(arg2, v4, v8)
	_ = v11
	// line 178
	if v11 == nil {
		goto L_02a8
	}
	// line 182
	// line 170
	v12 := time.NewTimer(150000000, v8, v4)
	_ = v12
	// line 181
	// line 182
	// line 184
	// line 181
	// line 184
	if v12 == nil {
		goto L_01cf
	}
	// line 183
	return
L_02a8:
	// line 179
	return
L_02b5:
	// line 164
	// line 53
	if arg2 <= nil {
		goto L_03be
	}
	// line 56
	v13 := proc.isAlivePlatform(arg2, 2, 1)
	_ = v13
	// line 188
	if v13 == nil {
		goto L_03be
	}
	// line 215
	// line 53
	v14 := strconv.FormatInt(arg2, 10, 2, 1)
	_ = v14
	// line 189
	v15 := exec.CommandContext(arg0, arg1, "taskkill", 8, 2, 3)
	_ = v15
	// line 190
	// line 126
	if v15 == nil {
		goto L_03b9
	}
	// line 189
	// line 129
	// line 347
	v16 := new(struct{})
	_ = v16
	// line 348
	// line 349
	// line 347
	goto L_03af
L_03af:
	// line 191
L_03b9:
	v17 := v15.Run(8, 2, 3)
	_ = v17
L_03be:
	// line 193
	return
	// line 163
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.resolveWindowsTerminalBinary
// Source: internal/engines/antigravity/clireloader/platform_windows.go:196 (VA: 0x1405d6a80, Size: 288 bytes)
func resolveWindowsTerminalBinary(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 196
	// line 29
	v1 := exec.lookPath("wt.exe", 6, arg2, arg3, arg4, arg5)
	_ = v1
	// line 197
	if arg2 != nil {
		goto L_0049
	}
	// line 29
	// line 197
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
L_0049:
	// line 200
	v3 := os.Getenv("LOCALAPPDATA", 12, arg2, arg3, arg4, arg5)
	_ = v3
	v4 := strings.TrimSpace(v3, arg2, arg3, arg4, arg5)
	_ = v4
	// line 201
	// line 131
	v5 := filepath.join(v4, 4, arg3, arg4, arg5)
	_ = v5
	// line 202
	v6 := os.Stat(v5, 4, arg3, arg4, arg5)
	_ = v6
	if 4 != nil {
		goto L_00e4
	}
L_00e4:
	// line 206
	return
	// line 203
	return
	// line 198
	return
	// line 196
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.launchTerminalPlatform
// Source: internal/engines/antigravity/clireloader/platform_windows.go:209 (VA: 0x1405d6ba0, Size: 800 bytes)
func launchTerminalPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 209
	// line 210
	if arg1 != nil {
		goto L_02fb
	}
	// line 213
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	// line 217
	v2 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v2
	// line 214
	// line 217
	// line 219
	// line 214
	// line 219
	// line 217
	// line 220
	v3 := resolveWindowsTerminalBinary(v2, arg3, arg4)
	_ = v3
	// line 221
	v4 := BuildWindowsTerminalArgs(v2, v1)
	_ = v4
	// line 222
	v5 := exec.Command(v3, v4, v1)
	_ = v5
	// line 223
	// line 224
	goto L_017b
L_017b:
	// line 222
	// line 226
	v6 := v5.Start(v2, v1)
	_ = v6
	if v6 == nil {
		goto L_019a
	}
	// line 235
	goto L_01ef
L_019a:
	// line 227
	goto L_01d7
L_01d7:
	// line 228
	return
L_01ef:
	// line 235
	v7 := exec.Command(_launchTerminalPlatform_func1, v5)
	_ = v7
	// line 236
	// line 237
	goto L_0251
L_0251:
	// line 239
	v8 := new(struct{})
	_ = v8
	// line 240
	// line 239
	// line 242
	v9 := v7.Start()
	_ = v9
	if v9 != nil {
		goto L_02f5
	}
	// line 245
	goto L_02e2
L_02e2:
	// line 246
	return
L_02f5:
	// line 243
	return
L_02fb:
	// line 211
	return
	// line 209
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.launchTerminalPlatform.func1
// Source: internal/engines/antigravity/clireloader/platform_windows.go:227 (VA: 0x1405dff40, Size: 64 bytes)
func _launchTerminalPlatform_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 227
	v1 := arg1.Wait(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.launchTerminalPlatform.func2
// Source: internal/engines/antigravity/clireloader/platform_windows.go:245 (VA: 0x1405dff00, Size: 64 bytes)
func _launchTerminalPlatform_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 245
	v1 := arg1.Wait(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}
