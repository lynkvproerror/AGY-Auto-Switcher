// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/reloader/desktop_windows.go).
package reloader

import (
	"as-auto-switcher/internal/engines/codex/ipc"
	"as-auto-switcher/internal/engines/codex/model"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// WindowsChatGPTLifecycle size=96 bytes
type WindowsChatGPTLifecycle struct {
	authPath         string                              // +0x0
	quiescentDelay   time.Duration                       // +0x10
	pollInterval     time.Duration                       // +0x18
	procSnapshotFn   func() ([]processEntry, error)      // +0x20
	treeKillFn       func(context.Context, int) error    // +0x28
	quiescentFn      func(context.Context, string) error // +0x30
	startCmdFn       func(context.Context) error         // +0x38
	startThreadCmdFn func(context.Context, string) error // +0x40
	nowFunc          func() time.Time                    // +0x48
	pipeDialerFn     func() (io.ReadWriteCloser, error)  // +0x50
	openThreadFn     func(context.Context, string) error // +0x58
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.init.func1
// Source: internal/engines/codex/reloader/desktop_windows.go:41 (VA: 0x14065a580, Size: 320 bytes)
func init() {
L_0000:
	// line 41
	// line 45
	// line 43
	v1 := new(uint32)
	_ = v1
	// line 44
	var recv2 any
	v2 := recv2.Call(16, 2, arg4, arg5)
	_ = v2
	// line 45
	if arg1 != nil {
		goto L_0113
	}
	// line 46
	var recv3 any
	v3 := recv3.Call(8, 1, arg4, arg5)
	_ = v3
	// line 47
	if v3 == nil {
		goto L_0113
	}
	// line 48
	var recv4 any
	v4 := recv4.Call(32, 4, arg4, arg5)
	_ = v4
L_0113:
	// line 51
	return
	// line 41
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.NewWindowsChatGPTLifecycle
// Source: internal/engines/codex/reloader/desktop_windows.go:87 (VA: 0x140653080, Size: 384 bytes)
func NewWindowsChatGPTLifecycle(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 87
	// line 88
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 89
	// line 90
	v2 := os.UserHomeDir(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 91
	if arg2 != nil {
		goto L_003f
	}
L_003f:
	// line 94
	v3 := os.Getenv("USERPROFILE", 11, arg2, arg3, arg4, arg5)
	_ = v3
	// line 131
	v4 := filepath.join(v3, 3, arg3, arg4, arg5)
	_ = v4
	// line 94
	goto L_00df
	// line 92
	// line 131
	v5 := filepath.join(v4, 3, arg3, arg4, arg5)
	_ = v5
L_00df:
	// line 56
	v6 := filepath.Clean(v5, 3, arg3, arg4, arg5)
	_ = v6
	// line 97
	v7 := new(struct{})
	_ = v7
	// line 98
	goto L_0121
L_0121:
	// line 99
	// line 100
	// line 97
	return
	// line 87
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).defaultSnapshot
// Source: internal/engines/codex/reloader/desktop_windows.go:112 (VA: 0x140653200, Size: 1696 bytes)
// Recovered signature: func() ([]processEntry, error)
func (r *WindowsChatGPTLifecycle) defaultSnapshot(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 112
	// line 113
	v1 := windows.CreateToolhelp32Snapshot(2, arg2, arg3, arg4, arg5)
	_ = v1
	// line 114
	// line 113
	// line 117
	// line 119
	// line 120
	// line 121
	v2 := windows.Process32First(v1, 8, arg3, arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_00f6
	}
	// line 127
	goto L_01c8
L_00f6:
	// line 122
	return
	// line 115
	return
L_01b0:
L_01c8:
	// line 95
	v3 := syscall.UTF16ToString(260)
	_ = v3
	// line 128
	v4 := strings.EqualFold(v3, "chatgpt.exe", 11)
	_ = v4
	if v4 != nil {
		goto L_0236
	}
	// line 158
	// line 128
	goto L_0587
L_0236:
	// line 129
	// line 130
	// line 135
	v5 := windows.OpenProcess(4096, 11)
	_ = v5
	// line 136
	goto L_0445
	// line 135
	// line 137
	// line 135
	// line 137
	// line 138
	// line 139
	v6 := windows.QueryFullProcessImageName(256, 11)
	_ = v6
	if v6 == nil {
		goto L_02bb
	}
	goto L_02de
L_02bb:
	// line 140
	if 1024 > 1024 {
		goto L_0639
	}
	// line 95
	v7 := syscall.UTF16ToString(1024, 11)
	_ = v7
L_02de:
	// line 142
	// line 143
	v8 := windows.GetProcessTimes(1024, 11)
	_ = v8
	if v8 == nil {
		goto L_035b
	}
	goto L_03f8
L_035b:
	// line 813
	// line 817
	// line 144
	// line 1656
	if 0 < 1000000000 {
		goto L_03de
	}
	// line 1657
	// line 1659
	// line 1661
	// line 1660
	goto L_03e0
L_03de:
L_03e0:
	// line 1665
	// line 1364
L_03f8:
	// line 146
	v9 := windows.CloseHandle(11, 6802270474709551616)
	_ = v9
	// line 149
L_0445:
	// line 150
	// line 151
	// line 152
	// line 153
	// line 154
	// line 149
	goto L_04ee
L_04ee:
	// line 158
	// line 149
	// line 158
	// line 149
L_0587:
	// line 158
	v10 := windows.Process32Next(v1, 1)
	_ = v10
	if v10 == nil {
		goto L_01b0
	}
	// line 162
	return
L_0639:
	// line 140
	return
	// line 112
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).defaultSnapshot.deferwrap1
// Source: internal/engines/codex/reloader/desktop_windows.go:117 (VA: 0x14065a960, Size: 64 bytes)
func _WindowsChatGPTLifecycle_defaultSnapshot_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 117
	v1 := windows.CloseHandle(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).findRootProcess
// Source: internal/engines/codex/reloader/desktop_windows.go:165 (VA: 0x1406538a0, Size: 960 bytes)
func (r *WindowsChatGPTLifecycle) findRootProcess(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 165
	// line 168
	if r.procSnapshotFn == nil {
		goto L_002d
	}
	// line 169
	goto L_0032
L_002d:
	// line 171
	v1 := arg1.defaultSnapshot(arg2, arg3, arg4, arg5)
	_ = v1
L_0032:
	// line 173
	if arg3 != nil {
		goto L_00b0
	}
	// line 177
	// line 179
	goto L_00e7
L_00b0:
	// line 174
	return
L_00c7:
	// line 179
L_00e7:
	// line 180
	// line 179
	// line 180
	v2 := strings.EqualFold("chatgpt.exe", 11)
	_ = v2
	if v2 == nil {
		goto L_029a
	}
	// line 183
	goto L_0199
	// line 63
	// line 1264
	v3 := strings.Index("OpenAI.Codex_", 13)
	_ = v3
	// line 183
L_0199:
	if 0 == nil {
		goto L_01b4
	}
	// line 179
	// line 184
	goto L_00c7
L_01b4:
	// line 186
	// line 187
	if 0 < 0 {
		goto L_01ef
	}
	goto L_0208
L_01ef:
L_0208:
	// line 179
	// line 187
	// line 179
	// line 187
	goto L_00c7
L_029a:
	// line 179
	// line 181
	goto L_00c7
	// line 190
	if 0 == nil {
		goto L_02bb
	}
	// line 194
	goto L_02ed
L_02bb:
	// line 191
	return
	// line 194
	// line 200
L_02ed:
	// line 194
	// line 195
	// line 194
	// line 195
	// line 196
	return
	// line 200
	return
	// line 165
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).isPIDAlive
// Source: internal/engines/codex/reloader/desktop_windows.go:203 (VA: 0x140653c60, Size: 384 bytes)
// Recovered signature: func(int) bool
func (r *WindowsChatGPTLifecycle) isPIDAlive(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 203
	// line 204
	if arg1 <= nil {
		goto L_00fe
	}
	// line 207
	if r.procSnapshotFn == nil {
		goto L_005c
	}
	// line 204
	// line 208
	// line 209
	if arg3 != nil {
		goto L_004f
	}
	// line 212
	goto L_0112
L_004f:
	// line 210
	return
L_005c:
	// line 219
	v1 := windows.OpenProcess(4096, arg1, arg3, arg4, arg5)
	_ = v1
	// line 220
	// line 223
	// line 224
	// line 225
	v2 := windows.GetExitCodeProcess(v1, _WindowsChatGPTLifecycle_isPIDAlive_deferwrap1, arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_00ca
	}
	// line 226
	return
L_00ca:
	// line 228
	return
	// line 221
	return
L_00fe:
	// line 205
	return
L_010b:
	// line 212
L_0112:
	// line 213
	if _WindowsChatGPTLifecycle_isPIDAlive_deferwrap1 != nil {
		goto L_010b
	}
	// line 214
	return
	// line 217
	return
	return
	// line 203
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).isPIDAlive.deferwrap1
// Source: internal/engines/codex/reloader/desktop_windows.go:223 (VA: 0x14065a9a0, Size: 64 bytes)
func _WindowsChatGPTLifecycle_isPIDAlive_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 223
	v1 := windows.CloseHandle(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).IsRunning
// Source: internal/engines/codex/reloader/desktop_windows.go:232 (VA: 0x140653de0, Size: 128 bytes)
// Recovered signature: func(context.Context) (bool, int, error)
func (r *WindowsChatGPTLifecycle) IsRunning(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 232
	// line 233
	v1 := r.findRootProcess(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 234
	if arg4 != nil {
		goto L_003d
	}
	// line 237
	if v1 <= nil {
		goto L_002f
	}
	// line 238
	return
L_002f:
	// line 240
	return
L_003d:
	// line 235
	return
	// line 232
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).Stop
// Source: internal/engines/codex/reloader/desktop_windows.go:244 (VA: 0x140653e60, Size: 928 bytes)
// Recovered signature: func(context.Context, int) error
func (r *WindowsChatGPTLifecycle) Stop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 244
	// line 245
	if arg3 <= nil {
		goto L_022f
	}
	// line 249
	if r.treeKillFn != nil {
		goto L_0218
	}
	// line 245
	// line 254
	var recv1 any
	v1 := recv1.Call(16, 2, arg4, arg5)
	_ = v1
	// line 256
	v2 := windows.OpenProcess(1048576, arg3, 2, arg4, arg5)
	_ = v2
	// line 257
	// line 256
	// line 258
	v3 := windows.WaitForSingleObject(v2, 3000, arg3, 2, arg4, arg5)
	_ = v3
	// line 259
	v4 := windows.CloseHandle(v2, arg3, 2, arg4, arg5)
	_ = v4
	// line 215
	// line 53
	v5 := strconv.FormatInt(arg3, 10, 2, arg4, arg5)
	_ = v5
	// line 263
	v6 := exec.CommandContext(arg1, arg2, "taskkill", 8, arg4, 4)
	_ = v6
	// line 264
	v7 := new(struct{})
	_ = v7
	// line 265
	v8 := v6.Run(8, arg4, 4)
	_ = v8
	// line 268
	// line 272
	v9 := time.Now(v8, r.pollInterval, 8, arg4, 4)
	_ = v9
	v10 := v9.Add(r.pollInterval, 2000000000, arg4, 4)
	_ = v10
	// line 269
	// line 272
	// line 273
	goto L_023c
L_0218:
	// line 250
	return
L_022f:
	// line 246
	return
L_023c:
	// line 273
	v11 := time.Now(2000000000, 4)
	_ = v11
	v12 := v11.Before(2000000000, v10, r.pollInterval)
	_ = v12
	if v12 == nil {
		goto L_0323
	}
	// line 274
	v13 := r.isPIDAlive(arg3, 2000000000, v10, r.pollInterval)
	_ = v13
	if v13 == nil {
		goto L_0316
	}
	// line 278
	// line 170
	v14 := time.NewTimer(r.pollInterval, v10)
	_ = v14
	// line 277
	// line 278
	// line 280
	// line 277
	// line 280
	if v14 == nil {
		goto L_023c
	}
	// line 279
	return
L_0316:
	// line 275
	return
L_0323:
	// line 284
	v15 := r.isPIDAlive(arg3, 2, 1)
	_ = v15
	if v15 == nil {
		goto L_0353
	}
	// line 285
	return
L_0353:
	// line 287
	return
	// line 244
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).Quiescent
// Source: internal/engines/codex/reloader/desktop_windows.go:291 (VA: 0x140654200, Size: 704 bytes)
// Recovered signature: func(context.Context, string) error
func (r *WindowsChatGPTLifecycle) Quiescent(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 291
	// line 292
	if r.quiescentFn != nil {
		goto L_024f
	}
	// line 296
	// line 302
	// line 297
	// line 302
	// line 170
	v1 := time.NewTimer(r.quiescentDelay, arg1, 1000000000, arg3, arg4, arg5)
	_ = v1
	// line 301
	// line 302
	// line 304
	// line 301
	// line 304
	// line 297
	if v1 != nil {
		goto L_0233
	}
	// line 307
	v2 := os.Stat(arg3, arg4, 2, 1)
	_ = v2
	// line 91
	v3 := os.underlyingErrorIs(1)
	_ = v3
	// line 307
	if v3 != nil {
		goto L_0229
	}
	// line 311
	v4 := windows.UTF16PtrFromString(arg3, arg4, 1)
	_ = v4
	// line 312
	// line 316
	v5 := windows.CreateFile(v4, -2147483648, 3, 128)
	_ = v5
	// line 325
	// line 316
	// line 326
	v6 := errors.Is(3, 128)
	_ = v6
	if v6 != nil {
		goto L_019b
	}
	v7 := errors.Is(3, 128)
	_ = v7
	if v7 == nil {
		goto L_01a5
	}
L_019b:
	// line 327
	return
L_01a5:
	// line 329
	v8 := errors.Is(3, 128)
	_ = v8
	if v8 != nil {
		goto L_01ea
	}
	v9 := errors.Is(3, 128)
	_ = v9
	if v9 == nil {
		goto L_01fe
	}
L_01ea:
	// line 330
	return
L_01fe:
	// line 332
	return
	// line 334
	v10 := windows.CloseHandle(3, 128)
	_ = v10
	// line 335
	return
	// line 313
	return
L_0229:
	// line 308
	return
L_0233:
	// line 303
	return
L_024f:
	// line 293
	return
	// line 291
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).StartWithThread
// Source: internal/engines/codex/reloader/desktop_windows.go:339 (VA: 0x1406544c0, Size: 1984 bytes)
// Recovered signature: func(context.Context, string) (model.RestartInfo, error)
func (r *WindowsChatGPTLifecycle) StartWithThread(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 339
	// line 341
	// line 340
	v1 := time.Now(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 341
	if r.nowFunc == nil {
		goto L_006b
	}
	// line 342
	// line 345
L_006b:
	if r.startThreadCmdFn != nil {
		goto L_0424
	}
	// line 349
	if r.startCmdFn != nil {
		goto L_0332
	}
	// line 355
	if arg4 == nil {
		goto L_0185
	}
	// line 356
	v2 := fmt.Sprintf("codex://threads/%s", 18, 1, arg5)
	_ = v2
	v3 := exec.CommandContext(arg1, arg2, "cmd.exe", 7, 1, 4)
	_ = v3
	goto L_0211
L_0185:
	// line 358
	v4 := exec.CommandContext(arg1, arg2, "cmd.exe", 7, 1, 4)
	_ = v4
L_0211:
	// line 360
	v5 := new(struct{})
	_ = v5
	// line 361
	v6 := v4.Run(7, 1, 4)
	_ = v6
	if v6 == nil {
		goto L_0524
	}
	// line 362
	// line 361
	// line 362
	goto L_0292
	// line 361
L_0292:
	// line 362
	if v6 == nil {
		goto L_02af
	}
L_02af:
	// line 26
	v7 := fmt.errorf("%w: failed to start via shell/protocol: %v", 42, v4, 2)
	_ = v7
	if v7 != nil {
		goto L_030f
	}
	// line 31
	// line 65
	// line 362
L_030f:
	return
L_0332:
	// line 350
	if arg1 == nil {
		goto L_0524
	}
	// line 351
	// line 350
	// line 351
	goto L_037c
	// line 350
L_037c:
	// line 351
	if arg1 == nil {
		goto L_0399
	}
L_0399:
	// line 26
	v8 := fmt.errorf("%w: %v", 6, 2)
	_ = v8
	if v8 != nil {
		goto L_0401
	}
	// line 31
	// line 65
	// line 351
L_0401:
	return
L_0424:
	// line 346
	if arg1 == nil {
		goto L_0524
	}
	// line 347
	// line 346
	// line 347
	goto L_047e
	// line 346
L_047e:
	// line 347
	if arg1 == nil {
		goto L_049b
	}
L_049b:
	// line 26
	v9 := fmt.errorf("%w: %v", 6, arg3, 2)
	_ = v9
	if v9 != nil {
		goto L_0501
	}
	// line 31
	// line 65
	// line 347
L_0501:
	return
L_0524:
	// line 366
	// line 371
	v10 := time.Now(r.pollInterval, arg2, 16)
	_ = v10
	v11 := v10.Add(15000000000, 16)
	_ = v11
	// line 367
	// line 371
L_0571:
	// line 372
	v12 := time.Now(v11, 15000000000, 300000000, 16)
	_ = v12
	v13 := v12.Before(v11)
	_ = v13
	if v13 == nil {
		goto L_0754
	}
	// line 374
	if 0 != nil {
		goto L_071b
	}
	// line 379
	v14 := r.findRootProcess(arg2, v11)
	_ = v14
	// line 380
	if v14 <= nil {
		goto L_063f
	}
	// line 379
	// line 267
	// line 381
	v15 := arg2.Add(-2000000000)
	_ = v15
	v16 := v11.After(v15, arg2)
	_ = v16
	if v16 != nil {
		goto L_06f6
	}
L_063f:
	// line 387
	// line 170
	v17 := time.NewTimer(r.pollInterval, v15, arg2)
	_ = v17
	// line 386
	// line 387
	// line 389
	// line 386
	// line 389
	if v17 == nil {
		goto L_0571
	}
	// line 388
	return
L_06f6:
	// line 382
	return
L_071b:
	// line 375
	return
L_0754:
	// line 393
	return
	// line 339
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).Start
// Source: internal/engines/codex/reloader/desktop_windows.go:397 (VA: 0x140654c80, Size: 96 bytes)
// Recovered signature: func(context.Context) (model.RestartInfo, error)
func (r *WindowsChatGPTLifecycle) Start(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 397
	// line 398
	v1 := r.StartWithThread(arg1, arg2, arg5)
	_ = v1
	return
	// line 397
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).Probe
// Source: internal/engines/codex/reloader/desktop_windows.go:402 (VA: 0x140654ce0, Size: 1152 bytes)
// Recovered signature: func(context.Context) (DesktopState, error)
func (r *WindowsChatGPTLifecycle) Probe(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 402
	// line 404
	// line 402
	// line 403
	v1 := r.findRootProcess(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 404
	if arg4 != nil {
		goto L_040e
	}
	// line 408
	if v1 == nil {
		goto L_038f
	}
	// line 403
	// line 421
	v2 := os.ReadFile(r.authPath, r, arg3, arg4, arg5)
	_ = v2
	// line 422
	if arg3 == nil {
		goto L_0136
	}
	// line 423
	if arg3 == nil {
		goto L_00a1
	}
L_00a1:
	// line 26
	v3 := fmt.errorf("failed to read auth file: %w", 28, r, 1, arg5)
	_ = v3
	if v3 != nil {
		goto L_0103
	}
	// line 31
	// line 65
	// line 423
L_0103:
	return
L_0136:
	// line 426
	v4 := model.ValidateAuth(16, 1, arg5)
	_ = v4
	// line 427
	if 1 == nil {
		goto L_01eb
	}
	// line 428
	if 1 == nil {
		goto L_0155
	}
L_0155:
	// line 26
	v5 := fmt.errorf("failed to validate auth data: %w", 32, 1, arg5)
	_ = v5
	if v5 != nil {
		goto L_01b8
	}
	// line 31
	// line 65
	// line 428
L_01b8:
	return
L_01eb:
	// line 426
	// line 182
	if v5 >= nil {
		goto L_0222
	}
	// line 183
	// line 189
	goto L_0227
L_0222:
	// line 1461
L_0227:
	// line 177
	// line 1461
	// line 434
	v6 := fmt.Sprintf("%d:%d", 5, 2, 59453308800)
	_ = v6
	// line 443
	// line 433
	// line 434
	// line 435
	// line 436
	// line 443
	// line 431
	// line 444
	return
L_038f:
	// line 417
	// line 412
	// line 409
	// line 418
	return
L_040e:
	// line 405
	return
	// line 402
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).WaitPipeReady
// Source: internal/engines/codex/reloader/desktop_windows.go:448 (VA: 0x140655160, Size: 1760 bytes)
// Recovered signature: func(context.Context, int, time.Duration) error
func (r *WindowsChatGPTLifecycle) WaitPipeReady(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 448
	// line 449
	// line 448
	// line 452
	v1 := time.Now(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 449
	// line 452
	v2 := v1.Add(arg2, arg4, arg5)
	_ = v2
	// line 453
	// line 454
	// line 458
	v3 := time.NewTicker(r.pollInterval, 300000000, arg4, arg5)
	_ = v3
	// line 459
L_00eb:
	// line 470
	if 0 != nil {
		goto L_03c7
	}
	// line 475
	v4 := time.Now(arg2, arg4, arg5)
	_ = v4
	v5 := v4.After(v2, arg2)
	_ = v5
	if v5 != nil {
		goto L_035d
	}
	// line 479
	v6 := r.isPIDAlive(arg3, v2, arg2)
	_ = v6
	if v6 == nil {
		goto L_02f3
	}
	// line 462
	if r.pipeDialerFn == nil {
		goto L_0170
	}
	// line 463
	// line 484
	goto L_0182
L_0170:
	// line 465
	v7 := ipc.DialPipe(v2, arg2)
	_ = v7
	// line 484
L_0182:
	// line 485
	// line 484
	// line 486
	v8 := uuid.NewString(v7, v2, arg2)
	_ = v8
	// line 487
	v9 := fmt.Sprintf("{\"type\":\"request\",\"requestId\":\"%s\",\"sourceClientId\":\"initializing-client\",\"method\":\"initialize\",\"params\":{\"clientType\":\"cli\"},\"timeoutMs\":2000}", 143, 1, arg2)
	_ = v9
	// line 488
	if v7 == nil {
		goto L_0213
	}
	goto L_0606
L_0213:
	v10 := ipc.WriteFrameContext(arg1, arg2, v7, v9)
	_ = v10
	if v10 != nil {
		goto L_026a
	}
	// line 489
	if v7 == nil {
		goto L_0469
	}
	goto L_05c3
L_026a:
	// line 498
	// line 502
	// line 504
	// line 501
	// line 502
	// line 504
	// line 501
	// line 504
	if arg2 == nil {
		goto L_00eb
	}
	goto L_0418
L_02f3:
	// line 65
	// line 480
	return
L_035d:
	// line 65
	// line 476
	return
L_03c7:
	// line 471
	return
L_0418:
	// line 503
	return
L_0469:
	// line 489
	v11 := ipc.ReadFrameContext(arg1, arg2, v7, 1)
	_ = v11
	// line 490
	if v7 != nil {
		goto L_026a
	}
	// line 489
	// line 491
	v12 := new(struct{})
	_ = v12
	// line 111
	v13 := json.Unmarshal(v11, v12, 1)
	_ = v13
	// line 492
	if v13 != nil {
		goto L_026a
	}
	// line 493
	// line 494
	return
L_05c3:
	// line 489
	goto L_0469
	goto L_0469
L_0606:
	// line 488
	goto L_0213
	goto L_0213
	return
	// line 448
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).WaitPipeReady.deferwrap1
// Source: internal/engines/codex/reloader/desktop_windows.go:459 (VA: 0x14065a9e0, Size: 64 bytes)
func _WindowsChatGPTLifecycle_WaitPipeReady_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 459
	// line 54
	// line 60
	v1 := time.stopTimer(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 459
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).OpenThread
// Source: internal/engines/codex/reloader/desktop_windows.go:511 (VA: 0x140655840, Size: 864 bytes)
// Recovered signature: func(context.Context, string) error
func (r *WindowsChatGPTLifecycle) OpenThread(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 511
	// line 512
	v1 := uuid.Parse(arg3, arg4, arg2, arg5)
	_ = v1
	if v1 != nil {
		goto L_0226
	}
	// line 516
	if r.openThreadFn != nil {
		goto L_01f8
	}
	// line 520
	v2 := fmt.Sprintf("codex://threads/%s", 18, 1, arg5)
	_ = v2
	// line 521
	// line 101
	v3 := windows.StringToUTF16("open", 4, 1, arg5)
	_ = v3
	// line 522
	// line 101
	v4 := windows.StringToUTF16(v2, 1, arg5)
	_ = v4
	// line 525
	v5 := windows.ShellExecute(v3, v4, 1)
	_ = v5
	// line 526
	if v5 == nil {
		goto L_01eb
	}
	// line 525
	// line 527
	// line 526
	// line 527
	if v5 == nil {
		goto L_0178
	}
	goto L_017b
L_0178:
L_017b:
	// line 26
	v6 := fmt.errorf("ShellExecute failed for %s: %w", 30, v5, 2, 1)
	_ = v6
	if v6 != nil {
		goto L_01e2
	}
	// line 31
	// line 65
	// line 527
L_01e2:
	return
L_01eb:
	// line 529
	return
L_01f8:
	// line 517
	return
L_0226:
	// line 512
	// line 513
	// line 512
	// line 513
	if arg1 == nil {
		goto L_027d
	}
	goto L_0280
L_027d:
L_0280:
	// line 26
	v7 := fmt.errorf("invalid canonical UUID for thread %s: %w", 40, arg1, 2, 1)
	_ = v7
	if v7 != nil {
		goto L_02ed
	}
	// line 31
	// line 65
	// line 513
L_02ed:
	return
	// line 101
	// line 511
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*WindowsChatGPTLifecycle).VerifyIdentity
// Source: internal/engines/codex/reloader/desktop_windows.go:533 (VA: 0x140655ba0, Size: 128 bytes)
// Recovered signature: func(context.Context, int, string) (bool, error)
func (r *WindowsChatGPTLifecycle) VerifyIdentity(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 533
	// line 534
	v1 := r.WaitPipeReady(arg1, arg2, arg3, 8000000000, arg5)
	_ = v1
	// line 535
	return
	// line 533
	goto L_0000
	return
}
