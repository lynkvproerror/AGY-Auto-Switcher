// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/clireloader/reloader.go).
package clireloader

import (
	"as-auto-switcher/internal/platform/paths"
	"as-auto-switcher/internal/platform/proc"
	"bufio"
	"bytes"
	"database/sql"
	json "encoding/json/v2"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
)

// Reloader size=72 bytes
type Reloader struct {
	CLIDataDir       string                                          // +0x0
	ProcessLister    func() ([]proc.ProcessInfo, error)              // +0x10
	ProcessKiller    func(context.Context, int, time.Duration) error // +0x18
	WorkingDirReader func(int) string                                // +0x20
	FileLockChecker  func(string) bool                               // +0x28
	TerminalLauncher func(context.Context, LaunchSpec) error         // +0x30
	BinaryResolver   func() string                                   // +0x38
	Sleeper          func(context.Context, time.Duration) error      // +0x40
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.map.init.0
// Source: internal/engines/antigravity/clireloader/reloader.go:31 (VA: 0x1405d5680, Size: 704 bytes)
func init() {
L_0000:
	// line 31
	// line 32
	// line 33
	// line 34
	// line 35
	// line 36
	// line 37
	// line 38
	// line 39
	// line 40
	// line 41
	// line 42
	// line 43
	// line 44
	// line 45
	// line 46
	// line 47
	// line 48
	// line 49
	// line 31
	goto L_0291
L_0291:
	// line 49
	return
	// line 31
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.map.init.1
// Source: internal/engines/antigravity/clireloader/reloader.go:52 (VA: 0x1405d5940, Size: 320 bytes)
func init() {
L_0000:
	// line 52
	// line 53
	// line 54
	// line 55
	// line 56
	// line 57
	// line 58
	// line 59
	// line 52
	goto L_0122
L_0122:
	// line 59
	return
	// line 52
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.map.init.2
// Source: internal/engines/antigravity/clireloader/reloader.go:62 (VA: 0x1405d5a80, Size: 320 bytes)
func init() {
L_0000:
	// line 62
	// line 63
	// line 64
	// line 65
	// line 66
	// line 67
	// line 68
	// line 69
	// line 62
	goto L_0122
L_0122:
	// line 69
	return
	// line 62
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.map.init.3
// Source: internal/engines/antigravity/clireloader/reloader.go:79 (VA: 0x1405d5bc0, Size: 416 bytes)
func init() {
L_0000:
	// line 79
	// line 80
	// line 81
	// line 82
	// line 83
	// line 84
	// line 85
	// line 86
	// line 87
	// line 88
	// line 79
	goto L_0171
L_0171:
	// line 88
	return
	// line 79
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.map.init.4
// Source: internal/engines/antigravity/clireloader/reloader.go:91 (VA: 0x1405d5d60, Size: 416 bytes)
func init() {
L_0000:
	// line 91
	// line 92
	// line 93
	// line 94
	// line 95
	// line 96
	// line 97
	// line 98
	// line 99
	// line 100
	// line 91
	goto L_0171
L_0171:
	// line 100
	return
	// line 91
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.map.init.5
// Source: internal/engines/antigravity/clireloader/reloader.go:103 (VA: 0x1405d5f00, Size: 480 bytes)
func init() {
L_0000:
	// line 103
	// line 104
	// line 105
	// line 106
	// line 107
	// line 108
	// line 109
	// line 110
	// line 111
	// line 112
	// line 113
	// line 114
	// line 103
	goto L_01b1
L_01b1:
	// line 114
	return
	// line 103
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.defaultSleep
// Source: internal/engines/antigravity/clireloader/reloader.go:126 (VA: 0x1405d6ec0, Size: 288 bytes)
func defaultSleep(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 126
	// line 127
	if arg2 <= nil {
		goto L_00d7
	}
	// line 130
	if arg0 == nil {
		goto L_00c5
	}
	// line 127
	// line 135
	// line 170
	v1 := time.NewTimer(arg2, arg1, arg3, arg4, arg5)
	_ = v1
	// line 134
	// line 135
	// line 137
	// line 134
	// line 137
	if v1 != nil {
		goto L_00af
	}
	// line 138
	return
L_00af:
	// line 136
	return
L_00c5:
	// line 131
	v2 := time.Sleep(2, 1)
	_ = v2
	// line 132
	return
L_00d7:
	// line 128
	return
	// line 126
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).Sleep
// Source: internal/engines/antigravity/clireloader/reloader.go:143 (VA: 0x1405d6fe0, Size: 128 bytes)
// Recovered signature: func(context.Context, time.Duration) error
func (r *Reloader) Sleep(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 143
	// line 144
	if r == nil {
		goto L_003a
	}
	if r.Sleeper == nil {
		goto L_003a
	}
	// line 145
	return
L_003a:
	// line 147
	v1 := defaultSleep(arg2, arg3, arg5)
	_ = v1
	return
	// line 143
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).cliDataDir
// Source: internal/engines/antigravity/clireloader/reloader.go:150 (VA: 0x1405d7060, Size: 96 bytes)
// Recovered signature: func() string
func (r *Reloader) cliDataDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 150
	// line 151
	if r == nil {
		goto L_002c
	}
	v1 := strings.TrimSpace(r.CLIDataDir, arg3, arg4, arg5)
	_ = v1
L_002c:
	// line 154
	v2 := paths.AntigravityCLIDataDir(v1, r.CLIDataDir, arg3, arg4, arg5)
	_ = v2
	return
	// line 152
	v3 := strings.TrimSpace(r.CLIDataDir, r, arg3, arg4, arg5)
	_ = v3
	return
	// line 150
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.isLiveCLITestAllowed
// Source: internal/engines/antigravity/clireloader/reloader.go:157 (VA: 0x1405d70c0, Size: 128 bytes)
func isLiveCLITestAllowed(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 157
	// line 771
	// line 158
	goto L_005c
	v1 := os.Getenv("ANTIGRAVITY_CLI_LIVE_QA", 23, "0", arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, "0", arg3, arg4, arg5)
	_ = v2
	goto L_005c
	goto L_005c
L_005c:
	return
	// line 157
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).listProcesses
// Source: internal/engines/antigravity/clireloader/reloader.go:161 (VA: 0x1405d7140, Size: 128 bytes)
// Recovered signature: func() ([]proc.ProcessInfo, error)
func (r *Reloader) listProcesses(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 161
	// line 162
	if r == nil {
		goto L_0028
	}
	if r.ProcessLister == nil {
		goto L_0028
	}
	// line 163
	return
L_0028:
	// line 165
	v1 := isLiveCLITestAllowed(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_0041
	}
	// line 168
	v2 := proc.FindProcesses(arg2, arg3, arg4, arg5)
	_ = v2
	return
L_0041:
	// line 166
	return
	// line 161
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).killProcess
// Source: internal/engines/antigravity/clireloader/reloader.go:171 (VA: 0x1405d71c0, Size: 256 bytes)
// Recovered signature: func(context.Context, int, time.Duration) error
func (r *Reloader) killProcess(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 171
	// line 172
	if arg3 <= nil {
		goto L_0051
	}
	// line 240
	// line 1245
	v1 := syscall.getCurrentProcessId(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 172
	if arg3 != v1 {
		goto L_005b
	}
L_0051:
	// line 173
	return
L_005b:
	// line 175
	if r == nil {
		goto L_0088
	}
	if r.ProcessKiller == nil {
		goto L_0088
	}
	// line 176
	return
L_0088:
	// line 178
	v2 := isLiveCLITestAllowed(arg1, arg2, arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_00b0
	}
	// line 181
	v3 := terminateGracefulPlatform(arg1, arg2, arg3, arg4, arg5)
	_ = v3
	return
L_00b0:
	// line 179
	return
	// line 171
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).readWorkingDir
// Source: internal/engines/antigravity/clireloader/reloader.go:184 (VA: 0x1405d72c0, Size: 160 bytes)
// Recovered signature: func(int) string
func (r *Reloader) readWorkingDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 184
	// line 185
	if arg1 <= nil {
		goto L_0063
	}
	// line 188
	if r == nil {
		goto L_0039
	}
	if r.WorkingDirReader == nil {
		goto L_0039
	}
	// line 189
	v1 := strings.TrimSpace(arg1, arg3, arg4, arg5)
	_ = v1
	return
L_0039:
	// line 191
	v2 := isLiveCLITestAllowed(v1, arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0059
	}
	// line 194
	v3 := readWorkingDirPlatform(arg1, arg3, arg4, arg5)
	_ = v3
	v4 := strings.TrimSpace(v3, arg3, arg4, arg5)
	_ = v4
	return
L_0059:
	// line 192
	return
L_0063:
	// line 186
	return
	// line 184
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).checkFileLock
// Source: internal/engines/antigravity/clireloader/reloader.go:197 (VA: 0x1405d7360, Size: 160 bytes)
// Recovered signature: func(string) bool
func (r *Reloader) checkFileLock(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 197
	// line 198
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 201
	if r == nil {
		goto L_005a
	}
	if r.FileLockChecker == nil {
		goto L_005a
	}
	// line 202
	return
L_005a:
	// line 204
	v2 := checkFileLockedPlatform(arg1, arg2, arg3, arg4, arg5)
	_ = v2
	return
	// line 199
	return
	// line 197
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).launchTerminal
// Source: internal/engines/antigravity/clireloader/reloader.go:207 (VA: 0x1405d7400, Size: 288 bytes)
// Recovered signature: func(context.Context, LaunchSpec) error
func (r *Reloader) launchTerminal(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 207
	// line 208
	if r == nil {
		goto L_0079
	}
	if r.TerminalLauncher == nil {
		goto L_0079
	}
	// line 209
	return
L_0079:
	// line 211
	v1 := isLiveCLITestAllowed(arg1, arg2, arg5)
	_ = v1
	if v1 == nil {
		goto L_00d7
	}
	// line 214
	v2 := launchTerminalPlatform(arg1, arg2, arg5)
	_ = v2
	return
L_00d7:
	// line 212
	return
	// line 207
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).resolveBinaryPath
// Source: internal/engines/antigravity/clireloader/reloader.go:217 (VA: 0x1405d7520, Size: 256 bytes)
// Recovered signature: func() string
func (r *Reloader) resolveBinaryPath(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 217
	// line 218
	if r == nil {
		goto L_003a
	}
	if r.BinaryResolver == nil {
		goto L_003a
	}
	// line 219
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 220
	return
L_003a:
	// line 223
	v2 := paths.AntigravityCLIBinaryCandidates(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 224
	// line 223
	// line 224
	goto L_0058
L_0051:
L_0058:
	// line 225
	// line 224
	// line 228
	v3 := os.Stat(v2, arg3, arg5)
	_ = v3
	if v2 != nil {
		goto L_0097
	}
L_0097:
	// line 224
	// line 233
	// line 232
	// line 224
	// line 228
	goto L_0051
	// line 229
	return
	// line 232
	// line 233
	return
	// line 236
	return
	// line 217
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).HasCustomProcessLister
// Source: internal/engines/antigravity/clireloader/reloader.go:243 (VA: 0x1405d7620, Size: 32 bytes)
// Recovered signature: func() bool
func (r *Reloader) HasCustomProcessLister(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 243
	if r == nil {
		goto L_000f
	}
	goto L_0011
L_000f:
L_0011:
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).HasRunningCLI
// Source: internal/engines/antigravity/clireloader/reloader.go:247 (VA: 0x1405d7640, Size: 320 bytes)
// Recovered signature: func() bool
func (r *Reloader) HasRunningCLI(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 247
	// line 248
	v1 := r.listProcesses(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 249
	if arg3 != nil {
		goto L_002a
	}
L_002a:
	// line 250
	return
	// line 252
	goto L_004b
L_0037:
L_004b:
	// line 253
	// line 252
	// line 253
	v2 := isAgyProcess()
	_ = v2
	if v2 == nil {
		goto L_0037
	}
	// line 256
	// line 257
	// line 256
	// line 261
	v3 := ParseCLICommandLine()
	_ = v3
	// line 262
	if v3 == nil {
		goto L_0037
	}
	// line 263
	return
	// line 259
	return
	// line 266
	return
	// line 247
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).ActiveModelHint
// Source: internal/engines/antigravity/clireloader/reloader.go:270 (VA: 0x1405d7780, Size: 608 bytes)
// Recovered signature: func() string
func (r *Reloader) ActiveModelHint(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 270
	// line 271
	v1 := r.listProcesses(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 272
	if arg3 != nil {
		goto L_002c
	}
	// line 275
	goto L_004d
L_002c:
	// line 273
	return
L_0039:
	// line 275
L_004d:
	// line 276
	// line 275
	// line 276
	v2 := isAgyProcess()
	_ = v2
	if v2 == nil {
		goto L_0039
	}
	// line 279
	v3 := ParseCLICommandLine()
	_ = v3
	// line 280
	if v3 == nil {
		goto L_0039
	}
	// line 279
	// line 280
	goto L_0120
	// line 296
	return
L_0118:
	// line 283
L_0120:
	// line 284
	// line 285
	v4 := strings.TrimSpace()
	_ = v4
	// line 289
	// line 283
	// line 289
	// line 17
	goto L_01d1
L_01d1:
	// line 502
	// line 289
	if 0 == nil {
		goto L_0118
	}
	// line 1121
	// line 17
	// line 102
	// line 103
	// line 290
	v5 := strings.TrimSpace()
	_ = v5
	// line 17
	// line 284
	// line 283
	// line 290
	goto L_0118
	// line 286
	return
	// line 291
	return
	// line 270
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.baseExeLower
// Source: internal/engines/antigravity/clireloader/reloader.go:299 (VA: 0x1405d79e0, Size: 224 bytes)
func baseExeLower(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 299
	// line 300
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 301
	// line 304
	v2 := strings.Trim(v1, "\"'", 2, arg4, arg5)
	_ = v2
	// line 305
	v3 := strings.LastIndexAny(v2, "/\\", 2, arg4, arg5)
	_ = v3
	// line 306
	if v3 < nil {
		goto L_0083
	}
	// line 307
	goto L_008d
L_0083:
	// line 309
L_008d:
	v4 := strings.TrimSpace(v2, "/\\", 2, arg4, arg5)
	_ = v4
	v5 := strings.ToLower(v4, "/\\", 2, arg4, arg5)
	_ = v5
	return
	// line 302
	return
	// line 307
	// line 299
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.isAgyProcess
// Source: internal/engines/antigravity/clireloader/reloader.go:312 (VA: 0x1405d7ac0, Size: 384 bytes)
func isAgyProcess(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 312
	// line 313
	if arg0 <= 0 {
		goto L_0099
	}
	// line 240
	// line 1245
	v1 := syscall.getCurrentProcessId(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 313
	if arg0 == v1 {
		goto L_0099
	}
	// line 316
	goto L_00b2
L_0099:
	// line 314
	return
	// line 316
L_00b2:
	// line 317
	v2 := baseExeLower(arg3, arg5)
	_ = v2
	// line 318
	// line 319
	return
	// line 322
	return
	// line 312
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.stripExecutablePrefix
// Source: internal/engines/antigravity/clireloader/reloader.go:330 (VA: 0x1405d7c40, Size: 1216 bytes)
func stripExecutablePrefix(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 330
	// line 332
	// line 331
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 332
	// line 331
	// line 335
	v2 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.Trim(v2, "\"'", 2, arg4, arg5)
	_ = v3
	// line 336
	// line 335
	// line 337
	goto L_03a9
	// line 333
	return
	// line 349
	// line 351
	// line 103
	// line 25
	v4 := bytes.IndexByteString(v1, 2, arg4, arg5)
	_ = v4
	// line 351
	// line 355
	v5 := strings.ToLower(v1, 2, arg4, arg5)
	_ = v5
	// line 356
	goto L_0251
	// line 352
	v6 := strings.TrimSpace(v5, v1, 2, arg4, arg5)
	_ = v6
	return
L_022d:
	// line 356
	// line 1264
L_0251:
	// line 356
	// line 357
	// line 1264
	v7 := strings.Index(v5, arg4, arg5)
	_ = v7
	// line 358
	if v7 < nil {
		goto L_02bb
	}
	// line 359
	// line 360
	goto L_02cd
L_02bb:
	// line 365
	// line 358
	goto L_022d
L_02cd:
	// line 360
	goto L_02d5
L_02d5:
	// line 361
	goto L_0377
	v8 := strings.TrimSpace(v1, arg5)
	_ = v8
	return
	// line 365
	v9 := strings.IndexAny(v1, " \t", 2, arg5)
	_ = v9
	if v9 < nil {
		goto L_0365
	}
	// line 366
	v10 := strings.TrimSpace(v9, v1, 2, arg5)
	_ = v10
	return
L_0365:
	// line 368
	return
	// line 366
L_0377:
	// line 361
	// line 360
L_0385:
	// line 337
	// line 338
L_03a9:
	// line 337
	// line 338
	s11 := v3 + arg7
	_ = s11
	// line 339
	goto L_0415
	// line 338
	// line 339
	v12 := strings.EqualFold(v1)
	_ = v12
L_0415:
	if v12 == nil {
		goto L_045c
	}
	// line 340
	// line 341
	goto L_046c
L_045c:
	// line 349
	// line 339
	goto L_0385
L_046c:
	// line 342
	v13 := strings.TrimSpace()
	_ = v13
	return
	// line 340
	// line 330
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.tokenizeCLIArgs
// Source: internal/engines/antigravity/clireloader/reloader.go:371 (VA: 0x1405d8100, Size: 1824 bytes)
func tokenizeCLIArgs(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 371
	// line 375
	goto L_0040
L_0038:
	// line 416
	// line 375
L_0040:
	if arg1 > 0 {
		goto L_004d
	}
	goto L_02ec
	// line 377
L_004d:
	// line 376
	if arg1 <= 0 {
		goto L_02ec
	}
	if arg1 <= 0 {
		goto L_06ea
	}
	// line 379
	if arg1 <= 0 {
		goto L_02ec
	}
	// line 375
	// line 382
	// line 384
L_00b2:
	if arg1 <= 0 {
		goto L_01fc
	}
	if arg1 <= 0 {
		goto L_06e5
	}
	// line 386
	// line 388
	// line 389
	goto L_0486
	// line 401
	// line 403
	// line 404
	goto L_0360
	// line 33
	// line 96
	// line 33
	// line 40
	goto L_0335
	// line 39
	// line 382
	// line 97
	// line 384
	// line 97
	// line 416
	// line 413
	// line 416
	// line 97
	// line 382
	// line 412
	// line 384
	// line 97
	// line 413
	goto L_00b2
L_01fc:
	// line 47
	// line 416
	if 0 >= nil {
		goto L_02ae
	}
	// line 47
	// line 416
	// line 375
	// line 416
	if 0 != nil {
		goto L_0263
	}
	goto L_02ae
L_0263:
	// line 375
	// line 416
	// line 376
	// line 375
L_02ae:
	// line 416
	// line 375
	// line 416
	goto L_0038
L_02ec:
	// line 418
	if 0 >= 0 {
		goto L_031a
	}
L_031a:
	return
	// line 47
L_0335:
	// line 41
L_0348:
	// line 97
	// line 406
L_0360:
	// line 404
	if "strings: illegal use of non-zero Builder copied by value" <= 0 {
		goto L_045b
	}
	// line 33
	// line 96
	// line 33
	// line 40
	goto L_0473
	// line 39
	// line 382
	// line 97
	// line 404
	// line 97
	// line 416
	// line 406
	// line 416
	// line 97
	// line 382
	// line 405
	// line 404
	// line 97
	goto L_0348
	// line 404
	// line 408
	if arg1 <= 0 {
		goto L_045b
	}
	if arg1 <= 0 {
		goto L_046e
	}
	// line 404
	// line 408
	// line 409
L_045b:
	// line 382
	// line 384
	goto L_00b2
L_046e:
	// line 408
L_0473:
	// line 41
L_0486:
	// line 389
	if "strings: illegal use of non-zero Builder copied by value" <= 0 {
		goto L_06a0
	}
	if "strings: illegal use of non-zero Builder copied by value" <= 0 {
		goto L_06de
	}
	// line 390
	if "strings: illegal use of non-zero Builder copied by value" <= nil {
		goto L_05aa
	}
	// line 33
	// line 96
	// line 33
	// line 40
	goto L_06cb
	// line 39
	// line 382
	// line 97
	// line 416
	// line 392
	// line 416
	// line 382
	// line 391
	// line 389
	// line 97
	// line 392
	// line 393
	goto L_0486
L_05aa:
	// line 33
	// line 96
	// line 33
	// line 40
	goto L_06b8
	// line 39
	// line 382
	// line 97
	// line 389
	// line 97
	// line 416
	// line 396
	// line 416
	// line 97
	// line 382
	// line 395
	// line 389
	// line 97
	// line 396
	// line 382
	// line 396
	goto L_0486
	// line 389
	// line 398
	if arg1 <= 0 {
		goto L_06a0
	}
	if arg1 <= 0 {
		goto L_06b3
	}
	// line 389
	// line 398
	// line 399
L_06a0:
	// line 382
	// line 384
	goto L_00b2
L_06b3:
	// line 398
L_06b8:
	// line 41
L_06cb:
L_06de:
	// line 389
L_06e5:
	// line 384
L_06ea:
	// line 376
	// line 371
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.isKnownAgyFlag
// Source: internal/engines/antigravity/clireloader/reloader.go:421 (VA: 0x1405d8820, Size: 544 bytes)
func isKnownAgyFlag(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 421
	// line 502
	// line 17
	if arg1 == nil {
		goto L_01eb
	}
	// line 422
	// line 17
	// line 103
	// line 25
	v1 := bytes.IndexByteString(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 426
	// line 427
	if arg1 >= nil {
		goto L_0080
	}
	goto L_01f3
	// line 429
L_0080:
	goto L_00c9
L_00c9:
	// line 430
	return
	// line 432
	// line 433
	if arg1 > 10 {
		goto L_0160
	}
	if arg1 != 2 {
		goto L_012c
	}
	goto L_01e3
L_012c:
	// line 432
	// line 433
	if arg1 != 10 {
		goto L_01e3
	}
	goto L_01e3
L_0160:
	if arg0 != 13 {
		goto L_018b
	}
	goto L_01e3
L_018b:
	if arg0 != 14 {
		goto L_01b8
	}
	goto L_01e3
L_01b8:
	if arg0 != 20 {
		goto L_01e3
	}
	if arg0 == nil {
		goto L_01e3
	}
	// line 434
	return
L_01e3:
	// line 436
	return
L_01eb:
	// line 423
	return
L_01f3:
	// line 427
	// line 421
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.ParseCLICommandLine
// Source: internal/engines/antigravity/clireloader/reloader.go:442 (VA: 0x1405d8a40, Size: 128 bytes)
func ParseCLICommandLine(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 442
	// line 443
	v1 := stripExecutablePrefix(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 444
	// line 445
	return
	// line 447
	v2 := tokenizeCLIArgs(1)
	_ = v2
	// line 448
	v3 := parseCLITokens(v2)
	_ = v3
	return
	// line 442
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.parseCLITokens
// Source: internal/engines/antigravity/clireloader/reloader.go:451 (VA: 0x1405d8ac0, Size: 2784 bytes)
func parseCLITokens(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 451
	// line 452
	if arg1 == nil {
		goto L_00bb
	}
	// line 457
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 458
	// line 502
	// line 17
	// line 458
	// line 459
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 460
	return
	// line 464
	goto L_00da
L_00bb:
	// line 453
	return
L_00d7:
	// line 464
L_00da:
	if 0 <= 0 {
		goto L_092b
	}
	// line 465
	if 0 <= 0 {
		goto L_0aaa
	}
	// line 466
	// line 464
	// line 465
	// line 464
	// line 465
	// line 464
	// line 502
	// line 17
	// line 472
	// line 464
	// line 480
	// line 472
	goto L_0224
	// line 103
	// line 25
	v3 := bytes.IndexByteString()
	_ = v3
	// line 473
	// line 474
	// line 475
	// line 473
	// line 476
	goto L_020b
	// line 480
	// line 519
L_020b:
	// line 473
	// line 480
L_0224:
	// line 484
	// line 485
	// line 498
	goto L_056b
	// line 484
	// line 485
	// line 464
	// line 465
	// line 464
	// line 487
	goto L_00d7
	// line 488
	// line 464
	// line 465
	// line 464
	// line 489
	goto L_00d7
	// line 490
	// line 480
	// line 491
	// line 493
	if arg1 > 8243124909658811693 {
		goto L_0403
	}
	goto L_045b
L_0403:
	// line 494
	v4 := strings.TrimSpace(arg1)
	_ = v4
	// line 464
	// line 495
	goto L_045b
	// line 492
	v5 := strings.TrimSpace(8243124909658811693, arg1)
	_ = v5
	// line 464
	// line 497
L_045b:
	// line 465
	// line 464
	// line 497
	goto L_00d7
	// line 498
	// line 517
	// line 484
	goto L_056b
	// line 498
	// line 480
	// line 499
	// line 500
	// line 464
	// line 500
	goto L_0a8c
	goto L_0a3f
	// line 505
	if arg1 <= arg0 {
		goto L_0990
	}
	// line 506
	// line 508
	goto L_09d9
	// line 517
L_056b:
	// line 480
	// line 518
	// line 519
	if 0 < nil {
		goto L_05c0
	}
	goto L_0617
L_05c0:
	// line 464
	// line 519
	if 0 != nil {
		goto L_05f3
	}
	if 0 != nil {
		goto L_05f3
	}
	goto L_0617
L_05f3:
L_0617:
	goto L_0654
L_0654:
	// line 464
	// line 465
	// line 524
	// line 519
	goto L_07b5
	// line 520
	if arg1 <= 0 {
		goto L_078d
	}
	// line 521
	if 0 < 0 {
		goto L_06d1
	}
	// line 522
	// line 521
	goto L_072d
L_06d1:
	// line 520
	// line 521
	// line 464
	// line 465
	// line 521
L_072d:
	goto L_077d
L_077d:
	// line 522
	goto L_07b0
L_078d:
	// line 465
L_07b0:
	// line 524
L_07b5:
	// line 465
	// line 464
	// line 524
	goto L_00d7
	// line 527
	// line 528
	if 0 < 0 {
		goto L_082f
	}
	// line 529
	// line 528
	goto L_0848
L_082f:
L_0848:
	goto L_0885
L_0885:
	// line 465
	// line 464
	// line 529
	goto L_00d7
	// line 464
	// line 465
	// line 464
	// line 527
	goto L_00d7
	// line 481
	return
L_092b:
	// line 533
	if 0 >= 0 {
		goto L_0976
	}
L_0976:
	return
L_0990:
	// line 464
	// line 465
	// line 464
	// line 514
	goto L_00d7
L_09d6:
	// line 509
L_09d9:
	if arg0 > 8243124909658811693 {
		goto L_09e9
	}
	goto L_0a2b
L_09e9:
	if arg0 <= 8243124909658811693 {
		goto L_0a37
	}
	v6 := isKnownAgyFlag(8243124909658811693, arg0)
	_ = v6
L_0a2b:
	if v6 != nil {
		goto L_09d6
	}
	// line 514
	goto L_0990
L_0a37:
	// line 509
L_0a3c:
	// line 501
L_0a3f:
	if 8243124909658811693 > arg1 {
		goto L_0a4c
	}
	goto L_0a88
L_0a4c:
	if 8243124909658811693 <= arg1 {
		goto L_0a97
	}
	v7 := isKnownAgyFlag(8243124909658811693, arg0, arg1)
	_ = v7
L_0a88:
	if v7 != nil {
		goto L_0a3c
	}
L_0a8c:
	// line 464
	// line 514
	goto L_0990
L_0a97:
	// line 501
	// line 475
	// line 474
L_0aaa:
	// line 465
	// line 451
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.normalizeShellBase
// Source: internal/engines/antigravity/clireloader/reloader.go:536 (VA: 0x1405d95a0, Size: 256 bytes)
func normalizeShellBase(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 536
	// line 537
	v1 := baseExeLower(arg2, arg3, arg4, arg5)
	_ = v1
	// line 538
	// line 539
	v2 := baseExeLower(arg4, arg5, arg2, arg3)
	_ = v2
	// line 1121
	// line 17
	// line 102
	// line 103
	// line 541
	return
	// line 536
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.detectAncestorTerminalKind
// Source: internal/engines/antigravity/clireloader/reloader.go:544 (VA: 0x1405d96a0, Size: 1152 bytes)
func detectAncestorTerminalKind(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 544
	// line 547
	// line 545
	// line 547
	goto L_00b4
	// line 565
	// line 547
L_00b4:
	goto L_0100
	// line 548
	// line 547
	goto L_0100
L_0100:
	if 0 == nil {
		goto L_043e
	}
	// line 548
	// line 549
	// line 553
	// line 549
	// line 550
	if arg1 == nil {
		goto L_043e
	}
	// line 553
	v1 := normalizeShellBase()
	_ = v1
	// line 555
	goto L_026a
L_026a:
	if v1 != nil {
		goto L_0429
	}
	// line 1264
	v2 := strings.Index(v1, "iterm", 5)
	_ = v2
	// line 63
	// line 557
	if v2 >= nil {
		goto L_0414
	}
	// line 559
	goto L_03ea
	// line 1264
	v3 := strings.Index(v1, "gnome-terminal", 14)
	_ = v3
	// line 63
	// line 561
	if v3 < nil {
		goto L_0317
	}
	goto L_036b
L_0317:
	// line 1264
	v4 := strings.Index(v1, "konsole", 7)
	_ = v4
	// line 63
	// line 561
	if v4 < nil {
		goto L_0342
	}
	goto L_036b
L_0342:
	// line 1264
	v5 := strings.Index(v1, "xfce4-terminal", 14)
	_ = v5
	// line 63
L_036b:
	// line 562
	if 1 != nil {
		goto L_03ff
	}
	goto L_03ff
	goto L_03cc
	goto L_03cc
L_03cc:
	goto L_03ff
L_03ea:
	// line 560
	return
L_03ff:
	// line 563
	return
L_0414:
	// line 558
	return
L_0429:
	// line 556
	return
L_043e:
	// line 567
	return
	// line 544
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.defaultTerminalKindForShell
// Source: internal/engines/antigravity/clireloader/reloader.go:570 (VA: 0x1405d9b20, Size: 160 bytes)
func defaultTerminalKindForShell(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 570
	// line 507
	// line 21
	if arg1 < 4 {
		goto L_0036
	}
	// line 571
	// line 572
	return
L_0036:
	// line 41
	v1 := resolveWindowsTerminalBinary("windows_console", 15, arg3, arg4, arg5)
	_ = v1
	// line 574
	goto L_005f
L_005f:
	return
	// line 570
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.ClassifyParentTerminal
// Source: internal/engines/antigravity/clireloader/reloader.go:580 (VA: 0x1405d9bc0, Size: 1248 bytes)
func ClassifyParentTerminal(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 580
	// line 581
	// line 586
	// line 581
	// line 582
	// line 586
	v1 := normalizeShellBase()
	_ = v1
	// line 587
	goto L_01a7
L_01a7:
	if v1 != nil {
		goto L_01c2
	}
L_01c2:
	// line 588
	return
	// line 591
	goto L_0221
L_0221:
	// line 592
	// line 593
	v2 := normalizeShellBase()
	_ = v2
	// line 592
	// line 594
	goto L_0320
L_0320:
	// line 595
	goto L_034b
	// line 240
	// line 1245
	v3 := syscall.getCurrentProcessId()
	_ = v3
	// line 595
	// line 1245
	// line 595
	goto L_034b
L_034b:
	// line 599
	v4 := detectAncestorTerminalKind()
	_ = v4
	// line 600
	return
	// line 602
	v5 := defaultTerminalKindForShell(v1)
	_ = v5
	return
	// line 605
	v6 := detectAncestorTerminalKind()
	_ = v6
	// line 606
	return
	// line 41
	v7 := resolveWindowsTerminalBinary(v6)
	_ = v7
	// line 608
	goto L_041f
L_041f:
	return
	// line 41
	v8 := resolveWindowsTerminalBinary("windows_termina", 15)
	_ = v8
	// line 583
	goto L_0453
L_0453:
	return
	// line 580
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.EscapeWTSemicolons
// Source: internal/engines/antigravity/clireloader/reloader.go:613 (VA: 0x1405da0a0, Size: 288 bytes)
func EscapeWTSemicolons(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 613
	// line 614
	if arg1 == nil {
		goto L_0043
	}
	// line 617
	// line 618
	goto L_0067
L_0043:
	// line 615
	return
L_004f:
	// line 619
	// line 618
	// line 621
L_0067:
	// line 618
	if arg1 <= nil {
		goto L_00e5
	}
	// line 619
	// line 1179
	v1 := strings.Replace(";", 1, "\\;", 2)
	_ = v1
	// line 619
	goto L_004f
L_00e5:
	// line 621
	return
	// line 613
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.BuildWindowsTerminalArgs
// Source: internal/engines/antigravity/clireloader/reloader.go:626 (VA: 0x1405da1c0, Size: 800 bytes)
func BuildWindowsTerminalArgs(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 626
	// line 628
	// line 627
	// line 628
	// line 627
	// line 628
	// line 629
	v1 := strings.TrimSpace(arg0, arg1, "-", arg3, arg5)
	_ = v1
	// line 630
	if arg2 < 5 {
		goto L_00fb
	}
	goto L_0116
L_00fb:
L_0116:
	goto L_0151
L_0151:
	goto L_0182
	// line 632
L_0182:
	if arg2 >= 5 {
		goto L_019c
	}
L_019c:
	// line 633
	// line 632
	goto L_01e6
L_01e6:
	// line 633
	// line 632
	// line 633
	v2 := EscapeWTSemicolons(arg4, arg5, arg6, arg2, arg1)
	_ = v2
	if arg2 < arg6 {
		goto L_0226
	}
	goto L_0262
L_0226:
L_0262:
	// line 634
	return
	// line 626
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.loadCLISummaryRecords
// Source: internal/engines/antigravity/clireloader/reloader.go:645 (VA: 0x1405da4e0, Size: 2240 bytes)
func loadCLISummaryRecords(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 645
	// line 647
	// line 645
	// line 646
	// line 647
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 650
	v2 := os.Stat(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 651
	if arg2 != nil {
		goto L_0092
	}
L_0092:
	// line 652
	// line 700
	// line 652
	// line 700
	return
	// line 93
	// line 180
	v3 := filepath.replaceStringByte(arg0, arg1, 92, 47, arg4, arg5)
	_ = v3
	// line 654
	v4 := fmt.Sprintf("file:%s?mode=ro&_busy_timeout=500", 33, 92, 1, arg5)
	_ = v4
	// line 655
	v5 := sql.Open("sqlite", 6, v4, 1, arg5)
	_ = v5
	// line 656
	if v5 != nil {
		goto L_0164
	}
	// line 657
	// line 700
	// line 657
	// line 700
	return
L_0164:
	// line 655
	// line 659
	// line 661
	// line 1760
	v6 := arg0.QueryContext(_loadCLISummaryRecords_deferwrap1, "SELECT conversation_id, workspace_uris, killed, last_modified_time FROM conversation_summaries", 94)
	_ = v6
	// line 662
	// line 1760
	// line 682
	goto L_0590
	// line 663
	// line 1760
	v7 := arg0.QueryContext(_loadCLISummaryRecords_deferwrap3, "SELECT conversation_id, workspace_uris, killed FROM conversation_summaries", 74)
	_ = v7
	// line 664
	// line 1760
	// line 667
	goto L_02e9
	// line 665
	// line 700
	// line 665
	// line 700
	return
	// line 659
	// line 700
	return
	// line 648
	// line 700
	// line 648
	// line 700
	return
L_02e9:
	// line 668
	v8 := v7.Next(_loadCLISummaryRecords_deferwrap2, "SELECT conversation_id, workspace_uris, killed FROM conversation_summaries", 74)
	_ = v8
	if v8 == nil {
		goto L_056a
	}
	// line 669
	// line 670
	// line 671
	v9 := v7.Scan(3, 16)
	_ = v9
	if v9 != nil {
		goto L_02e9
	}
	v10 := strings.TrimSpace(16, 3)
	_ = v10
	// line 672
	v11 := strings.TrimSpace(16, 3)
	_ = v11
	v12 := strings.ToLower(v11, 16, 3)
	_ = v12
	// line 674
	v13 := strings.TrimSpace(16, 3)
	_ = v13
	// line 675
	v14 := parseWorkspaceURI(16, 3)
	_ = v14
	// line 676
	v15 := toBool(16, 3)
	_ = v15
	// line 673
	// line 674
	// line 675
	// line 676
	// line 673
	goto L_02e9
L_056a:
	// line 680
	// line 700
	// line 680
	// line 700
	return
L_0590:
	// line 683
	v16 := v7.Next(v12, 16)
	_ = v16
	if v16 == nil {
		goto L_0874
	}
	// line 684
	// line 685
	// line 686
	v17 := v7.Scan(4, 16)
	_ = v17
	if v17 != nil {
		goto L_0590
	}
	v18 := strings.TrimSpace(16, 4)
	_ = v18
	// line 688
	v19 := strings.TrimSpace(16, 4)
	_ = v19
	// line 689
	v20 := parseWorkspaceURI(16, 4)
	_ = v20
	// line 690
	v21 := toBool(16, 4)
	_ = v21
	// line 687
	// line 688
	// line 689
	// line 690
	// line 692
	v22 := parseTimestampAny(16, 4)
	_ = v22
	// line 693
	// line 694
	// line 696
	v23 := strings.TrimSpace(16, 4)
	_ = v23
	v24 := strings.ToLower(v23, 16, 4)
	_ = v24
	goto L_0590
L_0874:
	// line 699
	// line 700
	// line 699
	// line 700
	return
	// line 645
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.loadCLISummaryRecords.deferwrap1
// Source: internal/engines/antigravity/clireloader/reloader.go:659 (VA: 0x1405e0000, Size: 64 bytes)
func _loadCLISummaryRecords_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 659
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.loadCLISummaryRecords.deferwrap2
// Source: internal/engines/antigravity/clireloader/reloader.go:667 (VA: 0x1405dffc0, Size: 64 bytes)
func _loadCLISummaryRecords_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 667
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.loadCLISummaryRecords.deferwrap3
// Source: internal/engines/antigravity/clireloader/reloader.go:682 (VA: 0x1405dff80, Size: 64 bytes)
func _loadCLISummaryRecords_deferwrap3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 682
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.parseWorkspaceURI
// Source: internal/engines/antigravity/clireloader/reloader.go:702 (VA: 0x1405dada0, Size: 352 bytes)
func parseWorkspaceURI(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 702
	// line 703
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 704
	// line 703
	// line 707
	// line 708
	// line 111
	v2 := json.Unmarshal(v1, 24, arg5)
	_ = v2
	// line 708
	if v2 == nil {
		goto L_00a7
	}
	// line 711
	// line 708
	goto L_00c9
L_00a7:
	// line 709
	goto L_00c9
	// line 711
L_00c9:
	// line 502
	// line 17
	// line 711
	// line 712
	// line 101
	v3 := url.unescape(v1, 2, 24, arg5)
	_ = v3
	// line 713
	if 2 != nil {
		goto L_0111
	}
L_0111:
	// line 716
	return
	// line 714
	return
	// line 718
	return
	// line 705
	return
	// line 702
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.toBool
// Source: internal/engines/antigravity/clireloader/reloader.go:721 (VA: 0x1405daf00, Size: 352 bytes)
func toBool(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 721
	// line 722
	if arg0 == nil {
		goto L_011d
	}
	// line 723
	if arg0 != nil {
		goto L_011d
	}
	// line 724
	return
	// line 732
	if arg0 != nil {
		goto L_011d
	}
	// line 733
	v1 := strings.TrimSpace(arg0, arg3, arg4, arg5)
	_ = v1
	// line 734
	goto L_00a8
	v2 := strings.EqualFold(1, "true", 4, arg4, arg5)
	_ = v2
L_00a8:
	return
	// line 727
	if v2 != nil {
		goto L_011d
	}
	// line 728
	return
	// line 725
	// line 726
	return
	// line 729
	// line 730
	v3 := strings.TrimSpace(4, arg4, arg5)
	_ = v3
	// line 731
	goto L_0117
	v4 := strings.EqualFold(1, "true", 4, arg4, arg5)
	_ = v4
L_0117:
	return
L_011d:
	// line 736
	return
	// line 721
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.parseTimestampAny
// Source: internal/engines/antigravity/clireloader/reloader.go:740 (VA: 0x1405db060, Size: 1184 bytes)
func parseTimestampAny(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 740
	// line 742
	if arg0 == nil {
		goto L_01cf
	}
	// line 749
	if arg0 != nil {
		goto L_01c9
	}
	// line 750
	// line 1364
	// line 1665
	// line 751
	// line 1369
	// line 222
	// line 751
	return
	// line 753
	return
	// line 742
	// line 743
	if 0 != nil {
		goto L_01c9
	}
	// line 744
	// line 1369
	// line 221
	// line 227
	if 0 >= nil {
		goto L_0147
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_0147:
	// line 222
	// line 744
	return
	// line 742
	// line 747
	// line 748
	v1 := strings.TrimSpace(1, 59453308800)
	_ = v1
	// line 742
	goto L_01d3
	// line 745
	if v1 != nil {
		goto L_01c9
	}
	// line 746
	v2 := strings.TrimSpace(1, 59453308800)
	_ = v2
	// line 742
	goto L_01d3
L_01c9:
	goto L_01d3
L_01cf:
L_01d3:
	// line 755
	if 0 == nil {
		goto L_02c2
	}
	// line 758
	v3 := strings.Replace(" ", 1)
	_ = v3
	// line 760
	// line 761
	// line 762
	// line 763
	// line 764
	// line 765
	// line 759
	goto L_02f4
L_02c2:
	// line 756
	return
L_02d3:
	// line 759
	// line 767
L_02f4:
	// line 759
	// line 767
	v4 := time.Parse(v3, 1)
	_ = v4
	// line 770
	v5 := time.Parse(1)
	_ = v5
	if 0 != nil {
		goto L_02d3
	}
	// line 771
	// line 1369
	// line 221
	// line 227
	if 0 >= nil {
		goto L_03b0
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_03b0:
	// line 222
	// line 771
	return
	// line 768
	// line 1369
	// line 221
	// line 227
	if 0 >= nil {
		goto L_0426
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_0426:
	// line 222
	// line 768
	return
	// line 774
	return
	// line 740
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.normalizeDirKey
// Source: internal/engines/antigravity/clireloader/reloader.go:777 (VA: 0x1405db500, Size: 160 bytes)
func normalizeDirKey(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 777
	// line 778
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 779
	// line 782
	// line 1179
	v2 := strings.Replace(v1, "\\", 1, arg4)
	_ = v2
	// line 783
	// line 784
	v3 := strings.TrimRight(v2, "/", 1, arg4)
	_ = v3
	// line 787
	v4 := strings.ToLower(v3, "/", 1, arg4)
	_ = v4
	// line 789
	return
	// line 780
	return
	// line 777
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.sameWorkspaceDir
// Source: internal/engines/antigravity/clireloader/reloader.go:792 (VA: 0x1405db5a0, Size: 192 bytes)
func sameWorkspaceDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 792
	// line 795
	// line 793
	v1 := normalizeDirKey(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 794
	v2 := normalizeDirKey(arg2, arg3, arg4, arg5)
	_ = v2
	// line 795
	goto L_006d
	goto L_006d
	goto L_006d
L_006d:
	return
	// line 792
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.inspectPIDLogFile
// Source: internal/engines/antigravity/clireloader/reloader.go:798 (VA: 0x1405db660, Size: 3360 bytes)
func inspectPIDLogFile(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 798
	// line 799
	if arg2 <= nil {
		goto L_00c8
	}
	// line 802
	v1 := fmt.Sprintf("Starting language server process with pid %d", 44, 1, arg5)
	_ = v1
	// line 805
	goto L_00dd
L_00c8:
	// line 800
	return
L_00d9:
	// line 805
L_00dd:
	if arg4 <= 0 {
		goto L_049d
	}
	// line 806
	if arg4 <= 0 {
		goto L_024e
	}
	// line 807
	if 0 >= nil {
		goto L_020d
	}
	// line 805
	// line 807
	if 0 != nil {
		goto L_01ae
	}
	if 0 != nil {
		goto L_01ae
	}
	goto L_020d
L_01ae:
	// line 805
	// line 806
	// line 805
	// line 807
	// line 1264
L_020d:
	// line 807
	// line 805
	// line 807
	// line 805
	// line 807
	// line 1264
	// line 807
	goto L_00d9
L_024e:
	// line 1264
	// line 806
	goto L_0262
L_0262:
	// line 17
	goto L_02e0
	// line 806
	// line 17
	// line 1264
	// line 809
	// line 805
	// line 809
	// line 805
	// line 502
	// line 1264
L_02e0:
	// line 502
	// line 808
	// line 809
	// line 17
	// line 809
	// line 17
	// line 102
	// line 103
	// line 1264
	// line 809
	// line 1264
	// line 809
	// line 805
	// line 806
	// line 805
	// line 1121
	goto L_03ed
	// line 1264
	// line 809
	// line 1264
	// line 809
	// line 805
	// line 806
	// line 805
	// line 809
L_03ed:
	if 0 >= 0 {
		goto L_0466
	}
	// line 805
	// line 806
	// line 805
	// line 809
	// line 1264
L_0466:
	// line 809
	// line 805
	// line 809
	goto L_00d9
L_049d:
	// line 813
	// line 131
	v2 := filepath.join(v1, 2, 1)
	_ = v2
	// line 814
	v3 := os.ReadDir(v2, 2, 1)
	_ = v3
	if 1 == nil {
		goto L_051a
	}
	// line 842
	// line 814
	goto L_08eb
L_051a:
	// line 819
	// line 820
	goto L_0548
L_0531:
L_0548:
	if 0 <= nil {
		goto L_0796
	}
	// line 821
	goto L_05b9
	// line 502
	// line 17
	if 0 < 4 {
		goto L_05b4
	}
	goto L_05b6
L_05b4:
L_05b6:
	// line 821
L_05b9:
	if 0 == nil {
		goto L_05c4
	}
	goto L_0600
L_05c4:
	// line 507
	// line 21
	if 0 < 4 {
		goto L_05f5
	}
	goto L_05f7
L_05f5:
L_05f7:
	// line 821
L_0600:
	if 0 != nil {
		goto L_0531
	}
	// line 824
	// line 826
	// line 131
	v4 := filepath.join(2, 1)
	_ = v4
	// line 827
	// line 825
	goto L_0531
L_0796:
	// line 831
	v5 := sort.Slice(1)
	_ = v5
	// line 834
	// line 835
	// line 837
	goto L_0840
L_082a:
	// line 838
	// line 837
L_0840:
	if 32 <= nil {
		goto L_08eb
	}
	// line 838
	if 0 >= nil {
		goto L_08b6
	}
	// line 837
	// line 838
	// line 837
	// line 838
L_08b6:
	goto L_082a
L_08eb:
	// line 842
	if 0 >= 0 {
		goto L_0933
	}
	goto L_0933
L_091c:
L_0933:
	if 32 <= nil {
		goto L_0c6a
	}
	// line 843
	// line 390
	v6 := os.OpenFile(32)
	_ = v6
	// line 844
	// line 390
	// line 847
	// line 90
	// line 91
	// line 92
	// line 93
	// line 848
	// line 276
	// line 279
	// line 280
	// line 848
	goto L_0a4d
L_0a2d:
	// line 852
L_0a4d:
	var recv7 any
	v7 := recv7.Scan()
	_ = v7
	if v7 == nil {
		goto L_0c45
	}
	// line 115
	// line 853
	// line 115
	// line 854
	// line 852
	// line 855
	goto L_0b1f
	// line 1264
	v8 := strings.Index(v1)
	_ = v8
	// line 63
	// line 856
	if v8 >= nil {
		goto L_0b03
	}
	// line 858
	goto L_0b10
L_0b03:
	// line 852
L_0b10:
	// line 868
	// line 862
	// line 868
L_0b1f:
	// line 862
	// line 868
	// line 862
	goto L_0bc7
	// line 863
	var recv9 any
	v9 := recv9.FindStringSubmatch()
	_ = v9
	goto L_0bb4
	// line 864
	// line 342
	v10 := strings.genSplit(",", 1, -1)
	_ = v10
	// line 864
	v11 := strings.TrimSpace(1, -1)
	_ = v11
	// line 865
	v12 := strings.Trim(v11, "\"'", 2, -1)
	_ = v12
	v13 := parseWorkspaceURI(v12, "\"'", 2, -1)
	_ = v13
L_0bb4:
	// line 868
L_0bc7:
	v14 := v13.FindStringSubmatch(-1)
	_ = v14
	// line 869
	goto L_0a2d
	// line 870
	v15 := v13.FindStringSubmatch(-1)
	_ = v15
	// line 871
	goto L_0c35
L_0c35:
	// line 852
	goto L_0a2d
L_0c45:
	// line 874
	// line 21
	if v6 == nil {
		goto L_0c5b
	}
	// line 24
	var recv16 any
	v16 := recv16.close(-1)
	_ = v16
L_0c5b:
	// line 852
	// line 875
	if 1 == nil {
		goto L_091c
	}
	goto L_0c7b
L_0c6a:
	// line 879
	return
L_0c7b:
	// line 876
	return
	// line 864
	// line 277
	// line 798
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.inspectPIDLogFile.func1
// Source: internal/engines/antigravity/clireloader/reloader.go:831 (VA: 0x1405e0040, Size: 160 bytes)
func _inspectPIDLogFile_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 831
	// line 832
	if arg0 >= nil {
		goto L_005c
	}
	if arg1 >= nil {
		goto L_0057
	}
	var recv1 any
	v1 := recv1.After()
	_ = v1
	return
L_0057:
L_005c:
	// line 831
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.extractProjectFlagValue
// Source: internal/engines/antigravity/clireloader/reloader.go:882 (VA: 0x1405dc380, Size: 384 bytes)
func extractProjectFlagValue(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 882
	// line 883
	goto L_0026
L_0026:
	if arg1 <= 0 {
		goto L_014b
	}
	// line 884
	if arg1 <= arg7 {
		goto L_0071
	}
	goto L_00ca
L_0071:
	// line 17
	goto L_00c0
	// line 883
	// line 884
	// line 17
	// line 888
	// line 883
	// line 502
	// line 884
L_00c0:
	// line 502
	// line 887
	goto L_00e5
L_00ca:
	// line 885
	v1 := strings.TrimSpace()
	_ = v1
	return
L_00e5:
	// line 888
	// line 17
	// line 888
	// line 17
	// line 102
	// line 103
	// line 1121
	goto L_013e
	// line 888
L_013e:
	v2 := strings.TrimSpace()
	_ = v2
	return
L_014b:
	// line 891
	return
	// line 882
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).CaptureInstances
// Source: internal/engines/antigravity/clireloader/reloader.go:897 (VA: 0x1405dc500, Size: 7200 bytes)
// Recovered signature: func() ([]CLIInstance, error)
func (r *Reloader) CaptureInstances(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 897
	// line 899
	// line 898
	v1 := r.listProcesses(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 899
	if arg3 != nil {
		goto L_00fc
	}
	// line 902
	// line 898
	// line 906
	// line 898
	// line 906
	// line 908
	goto L_0133
	// line 903
	return
L_00fc:
	// line 900
	return
L_010b:
	// line 908
	// line 910
	// line 908
L_0133:
	// line 910
	// line 908
	// line 909
	// line 910
	// line 912
	v2 := isAgyProcess()
	_ = v2
	if v2 == nil {
		goto L_0367
	}
	// line 913
	if 0 < 0 {
		goto L_029c
	}
	goto L_02b5
L_029c:
L_02b5:
	goto L_010b
L_0367:
	// line 912
	goto L_010b
	// line 916
	if 0 == nil {
		goto L_0403
	}
	// line 920
	v3 := sort.Slice(1)
	_ = v3
	// line 931
	goto L_043c
L_0403:
	// line 917
	return
L_0416:
	// line 931
L_043c:
	// line 944
	// line 931
	// line 936
	if r == nil {
		goto L_04dc
	}
	if r.ProcessLister == 0 {
		goto L_04dc
	}
	// line 947
	v4 := ParseCLICommandLine()
	_ = v4
	goto L_04ea
L_04dc:
	// line 944
	v5 := ParseCLICommandLine()
	_ = v5
L_04ea:
	// line 949
	if v5 == nil {
		goto L_06a5
	}
	// line 952
	// line 953
	// line 954
	// line 955
	// line 956
	// line 952
	if 0 < 0 {
		goto L_05bb
	}
	goto L_05d7
L_05bb:
L_05d7:
	// line 931
	// line 952
	// line 931
	// line 952
	goto L_0416
L_06a5:
	// line 931
	// line 950
	goto L_0416
	// line 959
	if 0 == nil {
		goto L_07b0
	}
	// line 963
	v6 := r.cliDataDir(1)
	_ = v6
	// line 964
	// line 131
	v7 := filepath.join(v6, 2, 1)
	_ = v7
	// line 964
	v8 := loadCLISummaryRecords(v7, 2, 1)
	_ = v8
	// line 974
	// line 131
	v9 := filepath.join(v8, 2, 1)
	_ = v9
	// line 975
	v10 := os.ReadDir(v9, 2, 1)
	_ = v10
	if 1 == nil {
		goto L_07a6
	}
	goto L_0b5f
L_07a6:
	// line 976
	goto L_07e2
L_07b0:
	// line 960
	return
L_07c3:
	// line 976
L_07e2:
	// line 977
	goto L_0883
	// line 507
	// line 21
	goto L_0880
L_0880:
	// line 977
L_0883:
	if 0 == nil {
		goto L_08a9
	}
	// line 976
	// line 978
	goto L_07c3
L_08a9:
	// line 980
	// line 1127
	// line 21
	// line 109
	if 461229747246 != nil {
		goto L_08e9
	}
	// line 21
L_08e9:
	// line 980
	v11 := strings.TrimSpace(461229747246)
	_ = v11
	// line 981
	// line 506
	// line 514
	var recv12 any
	v12 := recv12.find()
	_ = v12
	// line 981
	if v12 != nil {
		goto L_093c
	}
	goto L_09d2
L_093c:
	// line 966
	v13 := strings.TrimSpace(v11, 1)
	_ = v13
	v14 := strings.ToLower(v13, 1)
	_ = v14
	// line 967
	// line 981
L_09d2:
	// line 976
	// line 982
	goto L_07c3
	// line 984
	// line 131
	v15 := filepath.join(2)
	_ = v15
	// line 984
	v16 := r.checkFileLock(v15)
	_ = v16
	if v16 == nil {
		goto L_0b3d
	}
	// line 985
	if 0 < 0 {
		goto L_0a95
	}
	goto L_0af0
L_0a95:
	if 0 > 2 {
		goto L_0ac8
	}
	// line 976
	// line 985
	if 0 != nil {
		goto L_0ac8
	}
	if 0 != nil {
		goto L_0ac8
	}
	goto L_0af0
L_0ac8:
L_0af0:
	goto L_0b34
L_0b34:
	goto L_07c3
L_0b3d:
	// line 984
	goto L_07c3
L_0b5f:
	// line 990
	v17 := os.UserHomeDir(v11)
	_ = v17
	// line 991
	v18 := time.Now(v17, v11)
	_ = v18
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 991
	// line 992
	// line 993
	// line 995
	goto L_0d11
L_0ca5:
	// line 1075
	// line 995
L_0d11:
	// line 998
	// line 996
	// line 998
	v19 := inspectPIDLogFile(v6)
	_ = v19
	// line 1001
	v20 := r.readWorkingDir()
	_ = v20
	// line 1002
	// line 1005
	// line 1002
	// line 1005
	// line 1006
	v21 := strings.ToLower()
	_ = v21
	if v8 == nil {
		goto L_0f33
	}
	// line 1007
	// line 1006
	// line 1007
	goto L_0f40
	// line 1006
	goto L_0f40
L_0f33:
L_0f40:
	// line 1010
	// line 1011
	v22 := extractProjectFlagValue()
	_ = v22
	// line 1019
	// line 1013
	// line 1018
	// line 1019
	// line 1013
	goto L_10cf
	// line 1019
	// line 966
	v23 := strings.TrimSpace(v17)
	_ = v23
	v24 := strings.ToLower(v23, v17)
	_ = v24
	if v8 == nil {
		goto L_1099
	}
	// line 967
	// line 1019
	// line 1081
	// line 1018
	// line 1019
	goto L_10cf
L_1099:
	// line 1020
	// line 1018
	// line 1022
	// line 1081
L_10cf:
	// line 1022
	goto L_11e0
	// line 966
	v25 := strings.TrimSpace(v17)
	_ = v25
	v26 := strings.ToLower(v25, v17)
	_ = v26
	// line 967
	// line 1022
	// line 1081
	// line 1025
	// line 1081
	// line 1018
	// line 1022
	// line 1025
	// line 1022
	goto L_11e0
L_11e0:
	if 0 == nil {
		goto L_127a
	}
	v27 := strings.ToLower(v17)
	_ = v27
	// line 1081
	// line 1018
	// line 1025
	// line 1022
	goto L_127a
	// line 1081
	// line 1018
	// line 1025
L_127a:
	if 0 == nil {
		goto L_12b7
	}
	// line 1026
	// line 990
	// line 1026
	goto L_1960
	// line 1025
L_12b7:
	// line 1044
	// line 1047
	goto L_165a
L_130e:
	// line 1065
	if 0 == nil {
		goto L_134d
	}
	// line 1066
	v28 := strings.ToLower(v17)
	_ = v28
L_134d:
	// line 1069
	v29 := strings.TrimSpace(v28)
	_ = v29
	// line 1070
	// line 1069
	// line 68
	v30 := strings.IndexAny(v29, "/\\", 2)
	_ = v30
	// line 1070
	if v30 < nil {
		goto L_1394
	}
	goto L_13ac
L_1394:
	v31 := isFileExists(v29, "/\\", 2)
	_ = v31
L_13ac:
	if v31 == nil {
		goto L_13bf
	}
	// line 1071
	v32 := r.resolveBinaryPath("/\\", 2)
	_ = v32
	goto L_13cf
L_13bf:
	// line 1074
L_13cf:
	v33 := ClassifyParentTerminal()
	_ = v33
	// line 1075
	// line 1083
	// line 1076
	// line 1077
	// line 1078
	// line 1079
	// line 1080
	// line 1081
	// line 1082
	// line 1083
	// line 1075
	if 0 < 0 {
		goto L_1556
	}
	goto L_1572
L_1556:
L_1572:
	// line 995
	// line 1075
	// line 995
	// line 1075
	goto L_0ca5
	// line 1087
	return
L_15fd:
	// line 1047
L_165a:
	// line 1048
	// line 1047
	// line 1048
	goto L_1752
	goto L_1752
	v34 := strings.ToLower(1)
	_ = v34
	// line 1047
	// line 1048
	// line 1047
L_1752:
	// line 1048
	// line 1051
	v35 := v18.Sub()
	_ = v35
	// line 1052
	if 310000000000 >= 10000000000 {
		goto L_17d3
	}
	// line 1047
	// line 1053
	goto L_15fd
L_17d3:
	// line 1055
	v36 := sameWorkspaceDir(v22)
	_ = v36
	if v36 == nil {
		goto L_18a8
	}
	// line 1056
	var recv37 any
	v37 := recv37.After()
	_ = v37
	if v37 == nil {
		goto L_187b
	}
	// line 1057
	// line 1058
	goto L_15fd
L_187b:
	// line 1056
	goto L_15fd
L_18a8:
	// line 1055
	goto L_15fd
	// line 1018
	// line 1025
	// line 1065
	// line 1081
	// line 1062
	goto L_130e
L_1908:
	// line 1026
	// line 1081
	// line 1035
	// line 1081
	// line 1018
	// line 1036
L_1960:
	// line 1026
	if 0 <= nil {
		goto L_1ab5
	}
	// line 1027
	v38 := strings.ToLower(v17)
	_ = v38
	// line 1030
	v39 := strings.ToLower(v38)
	_ = v39
	if v8 != nil {
		goto L_1a48
	}
	goto L_1a6d
L_1a48:
	v40 := sameWorkspaceDir(v22)
	_ = v40
L_1a6d:
	if v40 == nil {
		goto L_1908
	}
	// line 1081
	// line 1018
	// line 1036
	// line 1035
L_1ab5:
	if 0 != 1 {
		goto L_1aea
	}
	// line 1036
	// line 990
	// line 1036
	goto L_1b51
	// line 1035
L_1aea:
	// line 1025
	goto L_12b7
	// line 1036
	// line 1081
	// line 1018
	// line 1035
	// line 1026
	// line 1025
L_1b51:
	// line 1036
	if 0 <= nil {
		goto L_1bf6
	}
	// line 1037
	v41 := strings.ToLower(v17)
	_ = v41
	// line 1081
	// line 1018
	// line 1035
	// line 1026
	// line 1025
L_1bf6:
	// line 1026
	// line 1025
	goto L_1aea
	// line 897
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).CaptureInstances.func1
// Source: internal/engines/antigravity/clireloader/reloader.go:920 (VA: 0x1405e00e0, Size: 64 bytes)
func _Reloader_CaptureInstances_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 920
	// line 921
	if arg0 >= nil {
		goto L_0033
	}
	// line 920
	// line 921
	if arg1 >= nil {
		goto L_002e
	}
	return
L_002e:
L_0033:
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.isFileExists
// Source: internal/engines/antigravity/clireloader/reloader.go:1090 (VA: 0x1405de120, Size: 128 bytes)
func isFileExists(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1090
	// line 1091
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1094
	v2 := os.Stat(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1095
	if arg2 == nil {
		goto L_003d
	}
	goto L_0049
L_003d:
L_0049:
	return
	// line 1092
	return
	// line 1090
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).anyInstanceStillLingering
// Source: internal/engines/antigravity/clireloader/reloader.go:1098 (VA: 0x1405de1a0, Size: 992 bytes)
func (r *Reloader) anyInstanceStillLingering(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1098
	// line 1099
	if arg2 == nil {
		goto L_00dc
	}
	// line 1102
	if arg2 > 8 {
		goto L_00a2
	}
L_00a2:
	// line 1099
	// line 1102
	// line 1103
	// line 1099
	// line 1103
	goto L_00ee
L_00dc:
	// line 1100
	return
L_00e7:
	// line 1103
L_00ee:
	if arg2 <= nil {
		goto L_0144
	}
	// line 1105
	// line 1104
	// line 1103
	// line 1105
	// line 1126
	// line 1103
	// line 1126
	// line 1105
	goto L_00e7
L_0144:
	// line 1109
	if r == nil {
		goto L_016e
	}
	if r.ProcessLister == nil {
		goto L_016e
	}
	// line 1110
	// line 1111
	goto L_0360
L_016e:
	// line 1117
	v1 := isLiveCLITestAllowed(r, arg2, arg1, arg5)
	_ = v1
	if v1 == nil {
		goto L_01eb
	}
	// line 1118
	goto L_01bf
L_01b2:
L_01bf:
	// line 53
	// line 56
	v2 := proc.isAlivePlatform(arg1, arg5)
	_ = v2
	// line 1119
	if v2 == nil {
		goto L_01b2
	}
	// line 1120
	return
L_01eb:
	// line 1125
	v3 := r.cliDataDir(arg1, arg5)
	_ = v3
	// line 131
	v4 := filepath.join(v3, 2, arg1, arg5)
	_ = v4
	// line 1126
	goto L_0280
L_0256:
	// line 1131
L_0280:
	// line 1126
	if arg2 <= nil {
		goto L_0341
	}
	// line 1127
	v5 := strings.TrimSpace(arg1, arg5)
	_ = v5
	// line 1128
	// line 1131
	s6 := v5 + ".lock" + 5 + arg5 + arg6 + arg7
	_ = s6
	// line 131
	v7 := filepath.join(s6, 2, ".lock", 5, arg5)
	_ = v7
	// line 1132
	v8 := r.checkFileLock(v7, ".lock", 5, arg5)
	_ = v8
	if v8 == nil {
		goto L_0256
	}
	// line 1133
	return
L_0341:
	// line 1136
	return
	// line 1111
L_0360:
	if arg2 <= nil {
		goto L_01eb
	}
	// line 1112
	// line 1113
	return
	// line 1098
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).StopInstances
// Source: internal/engines/antigravity/clireloader/reloader.go:1142 (VA: 0x1405de580, Size: 896 bytes)
// Recovered signature: func(context.Context, []CLIInstance) error
func (r *Reloader) StopInstances(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1142
	// line 1143
	if arg4 == nil {
		goto L_00ee
	}
	// line 1147
	// line 1148
	goto L_0120
L_00ee:
	// line 1144
	return
L_00fb:
	// line 1148
	// line 1167
L_0120:
	// line 1148
	// line 1149
	if arg2 != nil {
		goto L_0265
	}
	// line 1152
	// line 1153
	v1 := r.killProcess(arg1, arg2, 1500000000, arg5)
	_ = v1
	// line 1155
	// line 1156
	// line 1157
	v2 := r.killProcess(arg1, arg2, 1500000000, arg5)
	_ = v2
	goto L_00fb
L_0265:
	// line 1150
	return
	// line 1162
	v3 := r.Sleep(arg1, arg2, 2000000000, 1500000000, arg5)
	_ = v3
	if v3 != nil {
		goto L_0299
	}
	goto L_02aa
L_0299:
	// line 1163
	return
L_02a2:
	// line 1166
L_02aa:
	// line 1167
	v4 := r.anyInstanceStillLingering(arg3, arg4, arg5, 1500000000)
	_ = v4
	if v4 == nil {
		goto L_0313
	}
	// line 1170
	v5 := r.Sleep(arg1, arg2, 1000000000, 1500000000, arg5)
	_ = v5
	if v5 == nil {
		goto L_02a2
	}
	// line 1171
	return
L_0313:
	// line 1174
	return
	// line 1142
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/clireloader.(*Reloader).RelaunchAndContinue
// Source: internal/engines/antigravity/clireloader/reloader.go:1180 (VA: 0x1405de900, Size: 5568 bytes)
// Recovered signature: func(context.Context, []CLIInstance, []continuation.ActiveThread, string) (*continuation.ContinuationSummary, error)
func (r *Reloader) RelaunchAndContinue(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1180
	// line 1187
	// line 1186
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 1256
	// line 1193
	// line 1191
	// line 1192
	// line 1193
	// line 1187
	// line 1191
	// line 1193
	goto L_0126
L_0126:
	// line 1191
	// line 1193
	// line 1194
	// line 1197
	// line 1187
	if arg4 > 8 {
		goto L_01cc
	}
	// line 1197
L_0184:
	if arg4 != 8 {
		goto L_0184
	}
L_01cc:
	// line 1198
	goto L_0220
L_01f8:
	// line 1200
	// line 1273
L_0220:
	// line 1198
	// line 1199
	// line 1198
	// line 1199
	v2 := strings.TrimSpace(arg3, -9187201950435737472)
	_ = v2
	v3 := strings.ToLower(v2, arg3, -9187201950435737472)
	_ = v3
	// line 1200
	// line 1201
	goto L_01f8
	// line 1206
	// line 1197
	// line 1206
	if arg4 > 8 {
		goto L_046a
	}
L_046a:
	// line 1207
	v4 := os.UserHomeDir(arg4, v3, -9187201950435737472, arg3)
	_ = v4
	// line 1211
	goto L_04d0
L_04a9:
	// line 1294
L_04d0:
	// line 1211
	// line 1212
	// line 1211
	// line 1212
	v5 := strings.TrimSpace(-9187201950435737472)
	_ = v5
	// line 1213
	// line 1326
	// line 1211
	// line 1214
	goto L_04a9
	// line 1212
	// line 1216
	if arg2 != nil {
		goto L_0fbd
	}
	// line 1219
	if 0 <= nil {
		goto L_05ce
	}
	// line 1220
	v6 := r.Sleep(arg1, arg2, -1294967296, -9187201950435737472)
	_ = v6
	if v6 != nil {
		goto L_0fa6
	}
L_05ce:
	// line 1225
	// line 1226
	v7 := strings.ToLower(72, arg2, -1294967296, -9187201950435737472)
	_ = v7
	goto L_070e
L_070e:
	// line 1227
	// line 1228
	// line 1229
	v8 := strings.TrimSpace(-9187201950435737472)
	_ = v8
	// line 1230
	// line 1231
	v9 := r.resolveBinaryPath(-9187201950435737472)
	_ = v9
	// line 1233
	v10 := strings.TrimSpace(-9187201950435737472)
	_ = v10
	// line 1234
	// line 1235
	v11 := strings.TrimSpace(-9187201950435737472)
	_ = v11
	// line 1237
	// line 1238
	// line 1240
	// line 1241
	goto L_0872
L_0872:
	// line 1242
	// line 1243
	goto L_0965
L_0965:
	goto L_09aa
L_09aa:
	// line 1244
	goto L_0d1d
	// line 41
	v12 := resolveWindowsTerminalBinary(v1)
	_ = v12
	// line 1246
	goto L_0a09
L_0a09:
	// line 1247
	v13 := r.resolveBinaryPath("windows_termina", v1)
	_ = v13
	// line 1248
	v14 := strings.TrimSpace("windows_termina", v1)
	_ = v14
	// line 1249
	// line 1250
	// line 1252
	goto L_0ad9
L_0ad9:
	// line 1253
	v15 := strings.TrimSpace(72)
	_ = v15
	goto L_0b45
	// line 1254
	v16 := strings.ToUpper(v15)
	_ = v16
	// line 502
	// line 17
	goto L_0b33
L_0b33:
	// line 1254
	// line 1255
	// line 1254
	// line 1255
L_0b45:
	// line 1254
	if 0 == nil {
		goto L_0c2c
	}
	// line 1255
	goto L_0b80
	// line 1256
	// line 1255
	// line 1256
L_0b80:
	// line 1255
	if v15 != nil {
		goto L_0b9b
	}
	// line 1258
	// line 1255
	goto L_0c3e
L_0b9b:
	// line 1256
	goto L_0c10
L_0c10:
	goto L_0c3e
L_0c2c:
	// line 1258
L_0c3e:
	if 2 >= 2 {
		goto L_0c65
	}
L_0c65:
	goto L_0caa
L_0caa:
	// line 1259
	if 32 >= nil {
		goto L_0d05
	}
	// line 1243
	// line 1259
L_0d05:
L_0d1d:
	// line 1262
	v17 := r.launchTerminal(arg1, arg2, 2, v1)
	_ = v17
	if v17 != nil {
		goto L_0e3b
	}
	// line 1268
	// line 1269
	goto L_0e27
L_0e27:
	// line 1267
	// line 1269
	goto L_04a9
L_0e3b:
	// line 1262
	// line 1263
	// line 1264
	// line 1262
	// line 1264
	if 72 == nil {
		goto L_0ea4
	}
	goto L_0ea7
L_0ea4:
L_0ea7:
	v18 := fmt.Sprintf("Thread %s: %v", 13, 72, 2)
	_ = v18
	// line 1265
	// line 1264
	// line 1326
	// line 1211
	// line 1265
	goto L_04a9
L_0fa6:
	// line 1221
	return
L_0fbd:
	// line 1217
	return
	// line 1273
	goto L_100d
L_0fe6:
	// line 1294
L_100d:
	// line 1273
	// line 1274
	// line 1273
	// line 1274
	// line 1273
	// line 1275
	goto L_0fe6
	// line 1277
	if arg2 != nil {
		goto L_14dc
	}
	// line 1280
	if 0 <= nil {
		goto L_1109
	}
	// line 1281
	v19 := r.Sleep(arg1, arg2, -1294967296)
	_ = v19
	if v19 != nil {
		goto L_14c5
	}
L_1109:
	// line 1286
	v20 := strings.TrimSpace(arg2, -1294967296)
	_ = v20
	// line 1287
	// line 1288
	v21 := r.resolveBinaryPath(arg2, -1294967296)
	_ = v21
	// line 1290
	v22 := strings.TrimSpace(arg2, -1294967296)
	_ = v22
	// line 1294
	// line 1291
	// line 1294
	// line 1295
	// line 1291
	// line 1294
	// line 1295
	// line 41
	v23 := resolveWindowsTerminalBinary(v22, v4)
	_ = v23
	// line 1296
	goto L_11d4
L_11d4:
	// line 1299
	// line 1300
	v24 := strings.TrimSpace(15, "windows_termina", v4)
	_ = v24
	// line 1305
	goto L_1259
L_1259:
	// line 1308
	// line 1305
	goto L_13df
	// line 1300
	// line 1301
	// line 1302
	goto L_1312
L_1312:
	// line 1303
	// line 1308
L_13df:
	// line 1312
	// line 1314
	v25 := r.launchTerminal(arg1, arg2)
	_ = v25
	goto L_0fe6
L_14c5:
	// line 1282
	return
L_14dc:
	// line 1278
	return
	// line 1320
	if 0 <= nil {
		goto L_1525
	}
	// line 1321
	v26 := r.Sleep(arg1, arg2, 5000000000)
	_ = v26
	if v26 != nil {
		goto L_153a
	}
L_1525:
	// line 1326
	return
L_153a:
	// line 1322
	return
	// line 1180
	goto L_0000
	return
}
