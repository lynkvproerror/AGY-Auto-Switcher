// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/updater/service.go).
package updater

import (
	"context"
	"errors"
	"fmt"
	rand "math/rand/v2"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Service size=616 bytes
type Service struct {
	cfg          Config                                                         // +0x0
	client       *Client                                                        // +0x108
	logger       *updaterLogger                                                 // +0x110
	applyMSI     func(ApplyMSIRequest) (string, error)                          // +0x118
	applyArchive func(ApplyArchiveRequest) (string, error)                      // +0x120
	detectMode   func(string, string, RegistryLookupFunc) (InstallMode, string) // +0x128
	targetOS     string                                                         // +0x130
	targetArch   string                                                         // +0x140
	isDevRepo    bool                                                           // +0x150
	mu           sync.RWMutex                                                   // +0x154
	state        State                                                          // +0x170
	checkMu      sync.Mutex                                                     // +0x240
	started      bool                                                           // +0x248
	cancelRun    context.CancelFunc                                             // +0x250
	wg           sync.WaitGroup                                                 // +0x258
}

// Symbol: as-auto-switcher/updater.NewService
// Source: updater/service.go:39 (VA: 0x140a5e280, Size: 2240 bytes)
func NewService(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 39
	// line 41
	// line 40
	// line 41
	v1 := strings.TrimSpace(arg2, arg3, 4, arg5)
	_ = v1
	// line 42
	// line 44
	v2 := strings.TrimSpace("1.5.10", arg3, 4, arg5)
	_ = v2
	// line 45
	// line 47
	v3 := strings.TrimSpace("https://api.github.com/repos/tamnguyendinh/CheapApp-Auto-switcher-releases/releases/latest", arg3, 4, arg5)
	_ = v3
	// line 48
	v4 := os.Executable(v3, "https://api.github.com/repos/tamnguyendinh/CheapApp-Auto-switcher-releases/releases/latest", arg3, 4, arg5)
	_ = v4
	if "https://api.github.com/repos/tamnguyendinh/CheapApp-Auto-switcher-releases/releases/latest" != nil {
		goto L_0115
	}
	// line 49
L_0115:
	// line 52
	v5 := strings.TrimSpace("https://api.github.com/repos/tamnguyendinh/CheapApp-Auto-switcher-releases/releases/latest", arg3, 4, arg5)
	_ = v5
	// line 53
	// line 55
	// line 56
	// line 58
	// line 59
	// line 61
	// line 62
	// line 64
	// line 65
	// line 67
	// line 68
	// line 70
	// line 71
	goto L_01fc
L_01fc:
	// line 73
	// line 74
	goto L_0225
L_0225:
	// line 76
	// line 77
	// line 79
	// line 80
	// line 84
	goto L_0291
L_028b:
L_0291:
	if 0 >= nil {
		goto L_0325
	}
	// line 85
	// line 86
	if 0 >= nil {
		goto L_030f
	}
	// line 84
	// line 86
	// line 84
	// line 86
L_030f:
	goto L_028b
	// line 85
	goto L_028b
L_0325:
	// line 89
	if 0 != nil {
		goto L_0379
	}
	// line 90
	// line 104
	// line 91
	// line 92
	goto L_0868
L_0379:
	// line 100
	// line 103
	// line 104
	// line 105
	// line 102
	v6 := DetectInstallMode(v4, "Software\\AS_Auto_Switcher\\Install", 33, 600000000000)
	_ = v6
	// line 109
	goto L_042b
	// line 110
	v7 := IsDevRepoExecutable(v4, 6, 33, 600000000000)
	_ = v7
	// line 127
	// line 25
	// line 127
	// line 113
	// line 25
L_042b:
	// line 113
	// line 114
	if v7 == nil {
		goto L_0447
	}
	goto L_04d7
L_0447:
	// line 25
	goto L_04d7
	goto L_04d7
	// line 116
	goto L_04d7
L_04d7:
	// line 120
	// line 125
	// line 121
	// line 122
	// line 123
	// line 124
	// line 125
	// line 120
	v8 := NewClientWithConfig("1.5.10", 30000000000, 600000000000, 45000000000)
	_ = v8
	// line 127
	v9 := newUpdaterLogger(v6, "Software\\AS_Auto_Switcher\\Install", 33, v7, 45000000000)
	_ = v9
	// line 129
	v10 := new(struct{})
	_ = v10
	// line 130
	// line 129
	// line 131
	// line 132
	// line 133
	// line 134
	// line 135
	// line 136
	// line 130
	// line 131
	// line 132
	// line 133
	// line 134
	// line 135
	// line 136
	// line 137
	// line 140
	// line 141
	// line 130
	// line 137
	// line 140
	// line 141
	// line 130
	// line 131
	// line 132
	// line 133
	// line 134
	// line 135
	// line 136
	// line 137
	// line 138
	// line 140
	// line 141
	// line 142
	// line 143
	// line 142
	goto L_083c
	// line 143
	// line 142
	// line 143
L_083c:
	// line 142
	// line 143
	// line 129
	return
L_0865:
	// line 92
L_0868:
	if v10 >= 4 {
		goto L_0891
	}
	// line 93
	if 3600000000000 >= 30000000000 {
		goto L_088b
	}
	// line 94
	goto L_0865
L_088b:
	// line 96
	goto L_0865
L_0891:
	// line 100
	// line 92
	goto L_0379
	// line 39
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).detectInstallMode
// Source: updater/service.go:148 (VA: 0x140a5eb40, Size: 96 bytes)
func (r *Service) detectInstallMode(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 148
	// line 149
	// line 150
	if r.detectMode != nil {
		goto L_0021
	}
L_0021:
	// line 153
	return
	// line 148
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).resolveTargetPlatform
// Source: updater/service.go:156 (VA: 0x140a5eba0, Size: 480 bytes)
func (r *Service) resolveTargetPlatform(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 156
	// line 158
	// line 157
	v1 := strings.TrimSpace(r.targetOS, arg3, arg4, arg5)
	_ = v1
	// line 158
	// line 161
	v2 := strings.TrimSpace(r.targetArch, r, arg3, arg4, arg5)
	_ = v2
	// line 162
	// line 165
	// line 166
	// line 162
	if arg2 != 3 {
		goto L_00b8
	}
	// line 166
	// line 167
	return
L_00b8:
	// line 168
	if arg1 != 11 {
		goto L_012e
	}
	// line 169
	if 7 != 6 {
		goto L_0110
	}
L_0110:
	// line 172
	return
L_012e:
	// line 173
	if 6 != 13 {
		goto L_0197
	}
	// line 174
	if 7 != 5 {
		goto L_0179
	}
L_0179:
	// line 177
	return
L_0197:
	// line 179
	return
	// line 156
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).State
// Source: updater/service.go:184 (VA: 0x140a5ed80, Size: 320 bytes)
// Recovered signature: func() State
func (r *Service) State(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 184
	// line 185
	// line 94
	// line 72
	if 1 >= nil {
		goto L_007a
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, 3, 1, arg5)
	_ = v1
	// line 186
L_007a:
	// line 187
L_00b1:
	if 1 != nil {
		goto L_00b1
	}
	return
	return
	// line 184
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).State.deferwrap1
// Source: updater/service.go:186 (VA: 0x140a6c0a0, Size: 64 bytes)
func _Service_State_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 186
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 186
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).setState
// Source: updater/service.go:190 (VA: 0x140a5eec0, Size: 512 bytes)
func (r *Service) setState(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 190
	// line 196
	// line 190
	// line 191
	// line 194
	// line 191
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 192
	// line 193
	// line 192
	// line 193
	// line 194
	v2 := r.Unlock(arg3, 3, arg5)
	_ = v2
	// line 196
	// line 197
	// line 199
	return
	// line 190
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).Start
// Source: updater/service.go:204 (VA: 0x140a5f0c0, Size: 1152 bytes)
// Recovered signature: func(context.Context)
func (r *Service) Start(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 204
	// line 205
	// line 209
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 205
	// line 209
	// line 210
	// line 205
	if r.started != 0 {
		goto L_0441
	}
	// line 214
	if r.isDevRepo != nil {
		goto L_0306
	}
	// line 25
	// line 214
	// line 229
	v2 := context.WithCancel(arg1, arg2, r, 8241973764035602796, 7521981565176602989)
	_ = v2
	// line 230
	goto L_0157
L_0157:
	r.cancelRun = r
	// line 231
	r.started = 1
	// line 232
	v3 := v2.Add(1, r, r.cancelRun, 7521981565176602989)
	_ = v3
	// line 233
	// line 234
	v4 := r.Unlock(r.cancelRun, 7521981565176602989)
	_ = v4
	// line 236
	v5 := r.logger.Logf("INFO", 4, "updater service started mode=%s current=%s interval=%s", 54, 7521981565176602989)
	_ = v5
	// line 237
	goto L_02d2
L_02d2:
	// line 238
	return
	// line 214
	goto L_0304
	// line 25
	goto L_0304
	// line 214
	// line 25
	goto L_0304
	// line 214
L_0304:
	// line 215
L_0306:
	// line 216
	goto L_036a
	// line 218
L_036a:
	// line 220
	// line 221
	// line 222
	// line 223
	v6 := r.Unlock("updater service started mode=%s current=%s interval=%s", 3, 7521981565176602989)
	_ = v6
	// line 224
	// line 225
	// line 227
	return
L_0441:
	// line 211
	v7 := r.Unlock("updater service started mode=%s current=%s interval=%s", 3, 7521981565176602989)
	_ = v7
	// line 212
	return
	// line 204
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).Start.gowrap1
// Source: updater/service.go:237 (VA: 0x140a6c0e0, Size: 64 bytes)
func _Service_Start_gowrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 237
	v1 := arg3.runLoop(arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).runLoop
// Source: updater/service.go:240 (VA: 0x140a5f540, Size: 1184 bytes)
// Recovered signature: func(context.Context)
func (r *Service) runLoop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 240
	// line 243
	// line 240
	// line 241
	// line 243
	// line 244
	v1 := time.NewTimer(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 246
	// line 249
	// line 245
	// line 246
	// line 249
	// line 245
	// line 249
	if arg2 != nil {
		goto L_012d
	}
	// line 259
	// line 255
	// line 253
	// line 255
	goto L_018e
L_012d:
	// line 247
	// line 86
	// line 89
	v2 := time.stopTimer(v1, arg1, arg2, 2, 1)
	_ = v2
	// line 248
	return
	// line 87
L_0176:
	// line 255
L_018e:
	if arg2 != nil {
		goto L_0423
	}
	// line 259
	v3 := r.CheckNow(arg1, arg2, 2, 1)
	_ = v3
	// line 261
	if v3 != nil {
		goto L_01de
	}
	// line 263
	goto L_02b5
L_01de:
	// line 265
	// line 266
	v4 := r.computeNextRetryDelay(2, 1)
	_ = v4
	// line 267
	v5 := r.logger.Logf("WARN", 4, "check backoff scheduled failures=%d next_delay=%s", 49, 1)
	_ = v5
	// line 269
L_02b5:
	v6 := time.Now(v5, v4, "check backoff scheduled failures=%d next_delay=%s", 49, 1)
	_ = v6
	// line 1369
	// line 221
	// line 227
	if v3 >= nil {
		goto L_0317
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_0317:
	// line 222
	// line 269
	v7 := v6.Add(v4, 59453308800, 1)
	_ = v7
	v8 := r.recordNextSchedule(v7, 1)
	_ = v8
	// line 271
	v9 := time.NewTimer(v4, v7, 1)
	_ = v9
	// line 273
	// line 276
	// line 272
	// line 273
	// line 276
	// line 272
	// line 276
	if arg2 == nil {
		goto L_0176
	}
	// line 274
	// line 86
	// line 89
	v10 := time.stopTimer(v9, 2, 1)
	_ = v10
	// line 275
	return
L_0423:
	// line 256
	return
	// line 87
	return
	// line 240
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).runLoop.deferwrap1
// Source: updater/service.go:241 (VA: 0x140a6c120, Size: 64 bytes)
func _Service_runLoop_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 241
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 241
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).computeNextRetryDelay
// Source: updater/service.go:281 (VA: 0x140a5f9e0, Size: 608 bytes)
func (r *Service) computeNextRetryDelay(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 281
	// line 282
	// line 283
	// line 104
	// line 284
	// line 286
	// line 287
	if arg3 >= nil {
		goto L_0087
	}
L_0087:
	// line 290
	if 0 < 4 {
		goto L_0090
	}
	// line 291
L_0090:
	// line 294
	if 0 >= 4 {
		goto L_021d
	}
	// line 283
	// line 294
	// line 296
	// line 283
	// line 297
	// line 294
	// line 297
	// line 294
	// line 297
	goto L_011b
	// line 298
	// line 316
	// line 71
	v1 := arg1.uint64n(arg2, r, 1800000000000)
	_ = v1
	// line 298
	// line 319
	// line 303
	// line 322
L_011b:
	// line 302
	// line 303
	v2 := errors.As(arg1, arg2, 8, r, 1800000000000)
	_ = v2
	if v2 == nil {
		goto L_01d9
	}
	// line 305
	// line 308
	// line 309
	// line 305
	goto L_01b7
	// line 308
	// line 316
	// line 310
	// line 71
	var recv3 any
	v3 := recv3.uint64n(2000000001, 8, r, 1800000000000)
	_ = v3
	// line 312
	// line 322
L_01b7:
	// line 312
	// line 313
	goto L_01e8
	// line 322
	// line 318
	// line 303
	goto L_01e8
L_01d9:
	// line 322
	// line 318
L_01e8:
	// line 322
	// line 319
	// line 322
	// line 319
	// line 322
	// line 325
	// line 328
	// line 325
	return
L_021d:
	// line 294
	// line 281
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).recordNextSchedule
// Source: updater/service.go:331 (VA: 0x140a5fc40, Size: 256 bytes)
func (r *Service) recordNextSchedule(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 331
	// line 336
	// line 332
	// line 335
	// line 332
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 333
	// line 334
	goto L_0096
L_0096:
	// line 335
	v2 := r.Unlock(arg4, arg3, arg5)
	_ = v2
	// line 336
	return
	// line 331
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).Stop
// Source: updater/service.go:339 (VA: 0x140a5fd40, Size: 224 bytes)
// Recovered signature: func()
func (r *Service) Stop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 339
	// line 346
	// line 340
	// line 344
	// line 340
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 341
	// line 342
	r.cancelRun = 0
	// line 343
	r.started = 0
	// line 344
	v2 := r.Unlock(r.cancelRun, arg3, arg4, arg5)
	_ = v2
	// line 346
	if r.cancelRun == nil {
		goto L_007d
	}
	// line 347
L_007d:
	// line 349
	v3 := r.Wait(arg3, arg4, arg5)
	_ = v3
	// line 350
	v4 := r.logger.Logf("INFO", 4, "updater service stopped", 23)
	_ = v4
	// line 351
	return
	// line 339
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).CleanupStartup
// Source: updater/service.go:354 (VA: 0x140a5fe20, Size: 96 bytes)
// Recovered signature: func() error
func (r *Service) CleanupStartup(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 354
	// line 355
	v1 := CleanupStartupArtifacts(r.cfg)
	_ = v1
	return
	// line 354
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).CheckNow
// Source: updater/service.go:359 (VA: 0x140a5fe80, Size: 11808 bytes)
// Recovered signature: func(context.Context) (State, error)
func (r *Service) CheckNow(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 359
	// line 360
	// line 359
	// line 360
	// line 364
	// line 360
	// line 364
	// line 63
	// line 360
	// line 46
	// line 70
	// line 365
	// line 367
	v1 := new(struct{})
	_ = v1
	v2 := r.State(arg1, _Service_CheckNow_deferwrap1, arg3, 1, arg5)
	_ = v2
	// line 368
	if r.isDevRepo != 0 {
		goto L_2c14
	}
	// line 375
	v3 := r.detectInstallMode(3, arg3, 1, arg5)
	_ = v3
	// line 25
	// line 376
	// line 375
	// line 391
	// line 392
	// line 393
	// line 394
	// line 395
	// line 396
	// line 397
	v4 := r.setState(3, arg3, 1, arg5)
	_ = v4
	// line 400
	// line 423
	v5 := r.client.FetchLatestRelease(arg1, arg2, r)
	_ = v5
	// line 424
	if v5 == nil {
		goto L_087b
	}
	// line 423
	// line 401
	v6 := time.Now(v5, arg2)
	_ = v6
	// line 1369
	// line 221
	// line 227
	if v5 >= nil {
		goto L_04eb
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_04eb:
	// line 222
	// line 401
	// line 402
	// line 424
	// line 402
	if v5 == nil {
		goto L_05a2
	}
	goto L_05a5
L_05a2:
L_05a5:
	v7 := r.logger.Logf("WARN", 4, "check error mode=%s keep_ready=%v err=%v", 40)
	_ = v7
	// line 403
L_0610:
	if v5 != nil {
		goto L_0610
	}
	// line 404
	// line 405
	// line 406
	// line 407
	// line 408
	// line 409
	// line 410
	goto L_0738
	// line 412
	// line 413
L_0738:
	// line 415
	v8 := r.setState(3, "check error mode=%s keep_ready=%v err=%v", 40)
	_ = v8
	// line 425
	return
L_087b:
	// line 428
	v9 := IsRemoteNewer(r.cfg, 40)
	_ = v9
	// line 429
	if 3 != nil {
		goto L_28db
	}
	// line 428
	// line 433
	v10 := time.Now(v9)
	_ = v10
	// line 1369
	// line 221
	// line 227
	if 3 >= nil {
		goto L_0962
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_0962:
	// line 222
	// line 433
	// line 428
	// line 434
	// line 450
	v11 := r.resolveTargetPlatform(v3, v9, v10)
	_ = v11
	// line 451
	// line 19
	v12 := fmt.Sprintf("%d.%d.%d", 8, 3)
	_ = v12
	// line 451
	v13 := AssetNameForTarget(v12, v11, v9)
	_ = v13
	// line 452
	if v11 != nil {
		goto L_22db
	}
	// line 451
	// line 456
	v14 := FindAsset("checksums.txt", 13, v9)
	_ = v14
	// line 457
	if v9 != nil {
		goto L_0d81
	}
	// line 458
	// line 26
	v15 := fmt.errorf("%w: %s", 6, 2)
	_ = v15
	if v15 != nil {
		goto L_0c38
	}
	// line 31
	// line 65
	// line 458
L_0c38:
	// line 419
	v16 := r.client.InvalidateReleaseCache(16, r, 2)
	_ = v16
	// line 420
L_0c69:
	if v15 != nil {
		goto L_0c69
	}
L_0cba:
	if v15 != nil {
		goto L_0cba
	}
	// line 458
L_0d09:
	if v15 != nil {
		goto L_0d09
	}
	return
L_0d81:
	// line 460
	v17 := FindAsset(v13, 2, 3)
	_ = v17
	// line 461
	// line 462
	// line 26
	v18 := fmt.errorf("%w: %s", 6, 2)
	_ = v18
	if v18 != nil {
		goto L_0eea
	}
	// line 31
	// line 65
	// line 462
L_0eea:
	// line 419
	v19 := r.client.InvalidateReleaseCache(16, r, 2)
	_ = v19
	// line 420
L_0f1b:
	if v18 != nil {
		goto L_0f1b
	}
L_0f6c:
	if v18 != nil {
		goto L_0f6c
	}
	// line 462
L_0fbb:
	if v18 != nil {
		goto L_0fbb
	}
	return
	// line 465
	v20 := r.client.FetchText(arg1, arg2)
	_ = v20
	// line 466
	if arg2 != nil {
		goto L_218d
	}
	// line 469
	v21 := ParseChecksums(v20, arg2)
	_ = v21
	// line 470
	// line 473
	v22 := LookupChecksum(v21, v13)
	_ = v22
	// line 474
	// line 473
	// line 478
	// line 479
	// line 480
	// line 481
	// line 482
	// line 483
	// line 19
	v23 := fmt.Sprintf("%d.%d.%d", 8, 3)
	_ = v23
	// line 483
	// line 484
	// line 485
	// line 486
	v24 := r.setState(3)
	_ = v24
	// line 491
	// line 19
	v25 := fmt.Sprintf("%d.%d.%d", 8, 3)
	_ = v25
	// line 489
	// line 501
	// line 490
	// line 491
	// line 492
	// line 493
	// line 494
	// line 495
	// line 496
	// line 497
	// line 498
	// line 499
	// line 500
	// line 501
	v26 := new(struct{})
	_ = v26
	goto L_157c
L_157c:
	// line 518
	// line 501
	// line 518
	// line 525
	// line 501
	// line 489
	v27 := StageAndVerifyAsset(arg1, arg2, r.client, v13, r)
	_ = v27
	// line 514
	if v27 == nil {
		goto L_1992
	}
	// line 489
	// line 419
	v28 := r.client.InvalidateReleaseCache(r, v13)
	_ = v28
	// line 420
L_187a:
	if v27 != nil {
		goto L_187a
	}
L_18cb:
	if v27 != nil {
		goto L_18cb
	}
	// line 515
L_191a:
	if v27 != nil {
		goto L_191a
	}
	return
L_1992:
	// line 518
	// line 19
	v29 := fmt.Sprintf("%d.%d.%d", 8, 3, r)
	_ = v29
	// line 518
	v30 := r.logger.Logf("INFO", 4, "check ready mode=%s current=%s target=%s asset=%s reused_cache=%v", 65, r)
	_ = v30
	// line 523
	// line 19
	v31 := fmt.Sprintf("%d.%d.%d", 8, 3, r)
	_ = v31
	// line 530
L_1c99:
	if v27 != nil {
		goto L_1c99
	}
	// line 521
	// line 522
	// line 523
	// line 524
	// line 525
	// line 526
	// line 527
	// line 528
	// line 532
L_1dde:
	if v27 != nil {
		goto L_1dde
	}
	v32 := r.setState(3)
	_ = v32
L_1e3a:
	if v27 != nil {
		goto L_1e3a
	}
L_1e89:
	if v27 != nil {
		goto L_1e89
	}
	return
	// line 473
	// line 419
	v33 := r.client.InvalidateReleaseCache(r, 3)
	_ = v33
	// line 420
L_1f2c:
	if v27 != nil {
		goto L_1f2c
	}
L_1f7d:
	if v27 != nil {
		goto L_1f7d
	}
	// line 475
L_1fcc:
	if v27 != nil {
		goto L_1fcc
	}
	return
	// line 469
	// line 419
	v34 := r.client.InvalidateReleaseCache(3, r)
	_ = v34
	// line 420
L_2075:
	if v27 != nil {
		goto L_2075
	}
L_20c6:
	if v27 != nil {
		goto L_20c6
	}
	// line 471
L_2115:
	if v27 != nil {
		goto L_2115
	}
	return
L_218d:
	// line 465
	// line 419
	v35 := r.client.InvalidateReleaseCache(r, 3)
	_ = v35
	// line 420
L_21be:
	if v27 != nil {
		goto L_21be
	}
L_220f:
	if v27 != nil {
		goto L_220f
	}
	// line 467
L_2261:
	if v27 != nil {
		goto L_2261
	}
	return
L_22db:
	// line 451
	// line 419
	v36 := r.client.InvalidateReleaseCache(3, r)
	_ = v36
	// line 420
L_230c:
	if v27 != nil {
		goto L_230c
	}
L_235d:
	if v27 != nil {
		goto L_235d
	}
	// line 453
L_23ac:
	if v27 != nil {
		goto L_23ac
	}
	return
	// line 435
	// line 19
	v37 := fmt.Sprintf("%d.%d.%d", 8, 3, r)
	_ = v37
	// line 435
	v38 := r.logger.Logf("INFO", 4, "check up_to_date mode=%s current=%s remote=%s", 45, r)
	_ = v38
	// line 440
	// line 19
	v39 := fmt.Sprintf("%d.%d.%d", 8, 3, r)
	_ = v39
	// line 445
L_26bb:
	if v27 != nil {
		goto L_26bb
	}
	// line 438
	// line 439
	// line 440
	// line 441
	// line 442
	// line 443
	// line 447
L_27c0:
	if v27 != nil {
		goto L_27c0
	}
	v40 := r.setState(3)
	_ = v40
L_281a:
	if v27 != nil {
		goto L_281a
	}
L_2869:
	if v27 != nil {
		goto L_2869
	}
	return
L_28db:
	// line 428
	// line 419
	v41 := r.client.InvalidateReleaseCache(3, r)
	_ = v41
	// line 420
L_290c:
	if v27 != nil {
		goto L_290c
	}
L_295d:
	if v27 != nil {
		goto L_295d
	}
	// line 430
L_29ac:
	if v27 != nil {
		goto L_29ac
	}
	return
	// line 377
L_2a39:
	if v27 != nil {
		goto L_2a39
	}
	// line 378
	// line 379
	// line 380
	// line 381
	// line 382
	// line 383
	// line 384
	// line 385
	// line 386
	// line 387
	// line 388
L_2af8:
	if v27 != nil {
		goto L_2af8
	}
	v42 := r.setState(3)
	_ = v42
L_2b54:
	if v27 != nil {
		goto L_2b54
	}
L_2ba3:
	if v27 != nil {
		goto L_2ba3
	}
	return
L_2c14:
	// line 369
L_2c21:
	if v27 != nil {
		goto L_2c21
	}
	// line 370
	// line 371
	// line 372
L_2c8e:
	if v27 != nil {
		goto L_2c8e
	}
	var recv43 any
	v43 := recv43.setState(3, r)
	_ = v43
L_2ce9:
	if v27 != nil {
		goto L_2ce9
	}
L_2d38:
	if v27 != nil {
		goto L_2d38
	}
	return
	return
	// line 359
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).CheckNow.deferwrap1
// Source: updater/service.go:365 (VA: 0x140a6c880, Size: 64 bytes)
func _Service_CheckNow_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 365
	// line 65
	// line 194
	// line 195
	// line 198
	// line 365
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).CheckNow.func1
// Source: updater/service.go:400 (VA: 0x140a6c400, Size: 1152 bytes)
func _Service_CheckNow_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 400
	// line 227
	// line 400
	// line 401
	v1 := time.Now(arg1, 3, arg3, arg4, arg5)
	_ = v1
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 401
	// line 402
	if arg0 == nil {
		goto L_01a5
	}
	goto L_01a8
L_01a5:
L_01a8:
	var recv2 any
	v2 := recv2.Logf("WARN", 4, "check error mode=%s keep_ready=%v err=%v", 40, arg5)
	_ = v2
	// line 403
L_0213:
	if arg0 != nil {
		goto L_0213
	}
	// line 404
	// line 405
	// line 406
	// line 407
	// line 408
	// line 409
	// line 410
	goto L_0339
	// line 412
	// line 413
L_0339:
	// line 415
	var recv3 any
	v3 := recv3.setState(3, "check error mode=%s keep_ready=%v err=%v", 40, arg5)
	_ = v3
	return
	// line 400
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).CheckNow.func3
// Source: updater/service.go:501 (VA: 0x140a6c160, Size: 672 bytes)
func _Service_CheckNow_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 501
	// line 502
	// line 501
	// line 503
	// line 504
	// line 505
	// line 506
	// line 507
	// line 19
	v1 := fmt.Sprintf("%d.%d.%d", 8, 3)
	_ = v1
	// line 507
	// line 508
	// line 509
	// line 510
	var recv2 any
	v2 := recv2.setState(3)
	_ = v2
	// line 512
	return
	// line 501
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Service).Apply
// Source: updater/service.go:537 (VA: 0x140a62ca0, Size: 4000 bytes)
// Recovered signature: func(func()) error
func (r *Service) Apply(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 537
	// line 539
	// line 538
	v1 := r.State(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 539
	// line 538
	// line 539
	v2 := strings.TrimSpace(3, arg5)
	_ = v2
	// line 540
	return
	// line 542
	// line 543
	// line 544
	goto L_0195
L_0195:
	v3 := r.logger.Logf("ERROR", 5, "apply rejected mode=%s target=%s err=%v", 39, arg5)
	_ = v3
	// line 545
	// line 546
	// line 547
	// line 548
	// line 549
	v4 := r.setState(5, "apply rejected mode=%s target=%s err=%v", 39, arg5)
	_ = v4
	// line 550
	return
	// line 25
	if 5 != 3 {
		goto L_0309
	}
L_0309:
	if 5 != 11 {
		goto L_032c
	}
L_032c:
	if 5 != 13 {
		goto L_0cbe
	}
	// line 552
	// line 562
	v5 := r.logger.Logf("INFO", 4, "apply started mode=%s target=%s", 31, arg5)
	_ = v5
	// line 563
	// line 564
	// line 565
	// line 566
	v6 := r.setState("apply started mode=%s target=%s", 3, arg5)
	_ = v6
	// line 569
	v7 := r.resolveTargetPlatform("apply started mode=%s target=%s", 3, arg5)
	_ = v7
	// line 570
	v8 := ResolveStagingPathsForTarget()
	_ = v8
	// line 571
	if v8 == nil {
		goto L_061e
	}
	// line 609
	// line 572
	goto L_09c0
L_061e:
	// line 574
	// line 575
	// line 577
	// line 579
	// line 582
	// line 240
	// line 1245
	v9 := syscall.getCurrentProcessId(r)
	_ = v9
	// line 588
	// line 583
	// line 584
	// line 585
	// line 586
	// line 1245
	// line 587
	// line 588
	// line 582
	goto L_09c0
	// line 590
	goto L_09b6
	if 7521981565176602989 != 13 {
		goto L_09b6
	}
	// line 592
	// line 594
	// line 604
	// line 598
	// line 599
	// line 600
	// line 601
	// line 602
	// line 603
	// line 604
	// line 597
	goto L_09c0
L_09b6:
L_09c0:
	// line 609
	if 0 == nil {
		goto L_0c0b
	}
	// line 610
	// line 609
	// line 610
	if 0 == nil {
		goto L_0a5b
	}
	goto L_0a5e
L_0a5b:
L_0a5e:
	v10 := r.logger.Logf("ERROR", 5, "apply failed mode=%s target=%s err=%v", 37)
	_ = v10
	// line 611
L_0ac9:
	if 0 != nil {
		goto L_0ac9
	}
	// line 612
	// line 613
	// line 614
	v11 := errors.Is(37)
	_ = v11
	if v11 != nil {
		goto L_0b93
	}
	v12 := errors.Is(37)
	_ = v12
	if v12 == nil {
		goto L_0b9b
	}
L_0b93:
	// line 615
L_0b9b:
	// line 617
L_0bab:
	if v12 != nil {
		goto L_0bab
	}
	v13 := r.setState(3, 37)
	_ = v13
	// line 618
	return
L_0c0b:
	// line 620
	v14 := r.logger.Logf("INFO", 4, "apply dispatched mode=%s target=%s", 34)
	_ = v14
	// line 621
	return
L_0cbe:
	// line 553
	// line 26
	v15 := fmt.errorf("%w: update apply is only supported for MSI and archive installs (got %q)", 72, 2)
	_ = v15
	if v15 != nil {
		goto L_0d81
	}
	// line 31
	// line 65
	// line 553
L_0d81:
	// line 554
	if 16 == nil {
		goto L_0e12
	}
	goto L_0e15
L_0e12:
L_0e15:
	v16 := r.logger.Logf("ERROR", 5, "apply rejected mode=%s target=%s err=%v", 39)
	_ = v16
	// line 555
L_0e80:
	if 16 != nil {
		goto L_0e80
	}
	// line 556
	// line 557
	// line 558
L_0f0d:
	if 16 != nil {
		goto L_0f0d
	}
	v17 := r.setState(5, "apply rejected mode=%s target=%s err=%v", 39)
	_ = v17
	// line 559
	return
	// line 537
	goto L_0000
	return
}
