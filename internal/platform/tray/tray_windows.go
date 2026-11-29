// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/tray/tray_windows.go).
package tray

import (
	"fmt"
	"golang.org/x/sys/windows"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
)

// winTrayController size=256 bytes
type winTrayController struct {
	opMu             sync.Mutex      // +0x0
	labelMu          sync.RWMutex    // +0x8
	labels           Labels          // +0x20
	cfg              Config          // +0x50
	started          bool            // +0xc0
	closed           atomic.Bool     // +0xc4
	visible          atomic.Bool     // +0xc8
	menuOpen         atomic.Bool     // +0xcc
	hwnd             windows.Handle  // +0xd0
	hwndAtomic       atomic.Uintptr  // +0xd8
	hIcon            windows.Handle  // +0xe0
	ownsIcon         bool            // +0xe8
	wmTaskbarCreated uint32          // +0xec
	cmdCh            chan trayWinCmd // +0xf0
	doneCh           chan struct{}   // +0xf8
}

// Symbol: as-auto-switcher/internal/platform/tray.init.0
// Source: internal/platform/tray/tray_windows.go:99 (VA: 0x140a19d40, Size: 64 bytes)
func init() {
L_0000:
	// line 99
	// line 100
	// line 101
	return
	// line 99
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.newPlatformController
// Source: internal/platform/tray/tray_windows.go:184 (VA: 0x140a19d80, Size: 640 bytes)
func newPlatformController(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 184
	// line 187
	// line 94
	// line 95
	// line 96
	// line 97
	// line 94
	v1 := normalizeLabels()
	_ = v1
	// line 187
	// line 188
	// line 185
	v2 := new(struct{})
	_ = v2
	// line 186
	// line 187
	// line 186
	// line 185
	// line 186
	// line 187
	// line 188
	// line 186
	// line 188
	// line 186
	// line 187
	// line 188
	// line 187
	// line 186
	// line 187
	// line 188
	// line 185
	return
	// line 184
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).ensureStarted
// Source: internal/platform/tray/tray_windows.go:192 (VA: 0x140a1a000, Size: 608 bytes)
// Recovered signature: func() error
func (r *winTrayController) ensureStarted(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 192
	// line 193
	if r.started != 0 {
		goto L_023d
	}
	// line 19
	// line 196
	if r.closed != nil {
		goto L_0229
	}
	// line 193
	// line 200
	// line 19
	// line 67
	// line 69
	v1 := r.doSlow(arg1, arg3, arg4, arg5)
	_ = v1
	// line 204
	// line 205
	goto L_00ac
L_00ac:
	// line 207
	goto L_0104
L_0104:
	// line 210
	// line 170
	v2 := time.NewTimer(-1294967296, r, arg3, r.doneCh, arg5)
	_ = v2
	// line 209
	// line 210
	// line 216
	// line 209
	// line 216
	if v2 != nil {
		goto L_01f8
	}
	// line 217
	// line 26
	v3 := fmt.errorf("%w: tray message loop startup timed out", 39, 1)
	_ = v3
	if v3 != nil {
		goto L_01f2
	}
	// line 31
	// line 65
	// line 217
L_01f2:
	return
L_01f8:
	// line 210
	// line 211
	// line 210
	// line 212
	return
	// line 214
	r.started = 1
	// line 215
	return
L_0229:
	// line 197
	return
L_023d:
	// line 194
	return
	// line 192
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).ensureStarted.func1
// Source: internal/platform/tray/tray_windows.go:200 (VA: 0x140a1d100, Size: 64 bytes)
func _winTrayController_ensureStarted_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 200
	// line 235
	v1 := syscall.compileCallback("@", 1, arg3, arg4, arg5)
	_ = v1
	// line 201
	// line 202
	return
	// line 200
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).ensureStarted.gowrap1
// Source: internal/platform/tray/tray_windows.go:207 (VA: 0x140a1ce60, Size: 64 bytes)
func _winTrayController_ensureStarted_gowrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 207
	v1 := arg2.runMessageLoop(arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).runMessageLoop
// Source: internal/platform/tray/tray_windows.go:221 (VA: 0x140a1a260, Size: 2176 bytes)
func (r *winTrayController) runMessageLoop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 221
	// line 230
	// line 221
	// line 222
	// line 223
	// line 224
	// line 226
	var recv1 any
	v1 := recv1.Call(8, 1, arg4, arg5)
	_ = v1
	// line 229
	v2 := windows.UTF16PtrFromString("ASAutoSwitcherTrayWndClass", 26, 1, arg4, arg5)
	_ = v2
	// line 230
	// line 231
	// line 230
	// line 231
	goto L_0131
	// line 230
L_0131:
	// line 231
	// line 26
	v3 := fmt.errorf("%w: %v", 6, 2)
	_ = v3
	if v3 != nil {
		goto L_01ab
	}
	// line 31
	// line 65
	// line 231
L_01ab:
	// line 232
	return
	// line 229
	// line 235
	// line 237
	// line 235
	goto L_0267
L_0267:
	// line 241
	var recv4 any
	v4 := recv4.Call(8, 1)
	_ = v4
	if v4 != nil {
		goto L_03d5
	}
	// line 242
	if 1 != nil {
		goto L_02e2
	}
	goto L_02e7
L_02e2:
L_02e7:
	if 1 != nil {
		goto L_02f6
	}
	if 0 == 1410 {
		goto L_03d5
	}
L_02f6:
	// line 243
	if 1 == nil {
		goto L_032e
	}
L_032e:
	// line 26
	v5 := fmt.errorf("%w: RegisterClassExW failed: %v", 31, 2)
	_ = v5
	if v5 != nil {
		goto L_038b
	}
	// line 31
	// line 65
	// line 243
L_038b:
	// line 244
	return
L_03d5:
	// line 252
	// line 250
	v6 := new(struct{})
	_ = v6
	// line 252
	// line 253
	// line 255
	// line 256
	// line 257
	// line 258
	// line 250
	v7 := v6.Call(12, 2)
	_ = v7
	// line 260
	if v7 != nil {
		goto L_054e
	}
	// line 261
	if 12 == nil {
		goto L_049f
	}
L_049f:
	// line 26
	v8 := fmt.errorf("%w: CreateWindowExW failed: %v", 30, r.doneCh, 2)
	_ = v8
	if v8 != nil {
		goto L_0502
	}
	// line 31
	// line 65
	// line 261
L_0502:
	// line 262
	return
L_054e:
	// line 250
	// line 265
	r.hwnd = arg1
	// line 266
	// line 217
	// line 267
	// line 200
	// line 53
	// line 200
	// line 268
	// line 278
	v9 := windows.UTF16PtrFromString("TaskbarCreated", 14, r, arg1)
	_ = v9
	// line 284
	// line 278
	goto L_0696
	// line 279
	var recv10 any
	v10 := recv10.Call(8, 1, r)
	_ = v10
	if v10 == nil {
		goto L_068e
	}
	// line 280
	r.wmTaskbarCreated = v10
	goto L_0696
L_068e:
	// line 284
L_0696:
	v11 := loadTrayIconHandle(v1, r)
	_ = v11
	r.hIcon = v11
	// line 285
	// line 287
	// line 288
	goto L_07a1
L_0705:
	// line 293
	var recv12 any
	v12 := recv12.Call(8, 1, r)
	_ = v12
	// line 294
	var recv13 any
	v13 := recv13.Call(8, 1, r)
	_ = v13
	// line 289
L_07a1:
	var recv14 any
	v14 := recv14.Call(32, 4, r)
	_ = v14
	// line 290
	if v14 > nil {
		goto L_0705
	}
	// line 296
	return
	return
	// line 221
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).runMessageLoop.deferwrap1
// Source: internal/platform/tray/tray_windows.go:224 (VA: 0x140a1cf80, Size: 64 bytes)
func _winTrayController_runMessageLoop_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 224
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).runMessageLoop.func1
// Source: internal/platform/tray/tray_windows.go:268 (VA: 0x140a1cea0, Size: 224 bytes)
func _winTrayController_runMessageLoop_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 268
	// line 269
	// line 360
	// line 77
	// line 360
	// line 270
	// line 271
	// line 272
	var recv1 any
	v1 := recv1.Call(8, 1, arg5)
	_ = v1
	// line 273
	// line 274
	// line 276
	return
	// line 268
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.loadTrayIconHandle
// Source: internal/platform/tray/tray_windows.go:298 (VA: 0x140a1aae0, Size: 480 bytes)
func loadTrayIconHandle(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 298
	// line 301
	var recv1 any
	v1 := recv1.Call(8, 1, arg4, arg5)
	_ = v1
	// line 304
	var recv2 any
	v2 := recv2.Call(8, 1, arg4, arg5)
	_ = v2
	// line 301
	// line 304
	// line 309
	// line 301
	if arg0 == nil {
		goto L_0134
	}
	// line 309
	// line 304
	// line 310
	// line 311
	// line 312
	// line 313
	// line 314
	// line 315
	// line 316
	// line 310
	var recv3 any
	v3 := recv3.Call(48, 6, 16, arg5)
	_ = v3
	// line 317
	if v3 != nil {
		goto L_0197
	}
	// line 323
L_0134:
	v4 := createIconFromICOBytes(arg1, arg2, arg3, 16, arg5)
	_ = v4
	if v4 == nil {
		goto L_0158
	}
	// line 324
	return
L_0158:
	// line 328
	var recv5 any
	v5 := recv5.Call(16, 2, arg5)
	_ = v5
	// line 329
	return
L_0197:
	// line 318
	return
	// line 298
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.createIconFromICOBytes
// Source: internal/platform/tray/tray_windows.go:332 (VA: 0x140a1acc0, Size: 864 bytes)
func createIconFromICOBytes(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 332
	// line 334
	// line 333
	v1 := parseICODirectory(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 334
	if arg3 != nil {
		goto L_004a
	}
L_004a:
	// line 335
	return
	// line 333
	// line 338
	// line 341
	v2 := buildGroupIconDir(arg2, arg3, arg4, arg5)
	_ = v2
	goto L_00af
	v3 := arg3.Find(arg4, arg5)
	_ = v3
	// line 343
	// line 341
L_00af:
	if 0 == nil {
		goto L_0199
	}
	// line 343
	// line 342
	// line 343
	// line 344
	// line 345
	// line 346
	// line 347
	// line 342
	var recv4 any
	v4 := recv4.Call(40, 5, arg4, arg5)
	_ = v4
	// line 349
	if v4 < nil {
		goto L_0188
	}
	// line 350
	// line 351
	goto L_01a8
	// line 355
	// line 349
	goto L_01a8
L_0188:
	// line 355
	// line 349
	goto L_01a8
L_0199:
	// line 355
L_01a8:
	// line 354
	if 0 != nil {
		goto L_021d
	}
	// line 355
	v5 := selectBestICOEntry(arg2, arg3, arg4, arg5)
	_ = v5
	// line 356
	if arg8 == nil {
		goto L_0307
	}
L_021d:
	// line 361
	v6 := arg2.Find(arg3, arg4, arg5)
	_ = v6
	if v6 != nil {
		goto L_02fc
	}
	// line 364
	// line 365
	// line 366
	if arg1 < arg3 {
		goto L_0250
	}
L_0250:
	// line 367
	return
	// line 369
	// line 371
	// line 365
	// line 371
	// line 370
	// line 371
	// line 372
	// line 373
	// line 374
	// line 375
	// line 376
	// line 377
	// line 370
	var recv7 any
	v7 := recv7.Call(56, 7, arg1)
	_ = v7
	// line 379
	return
L_02fc:
	// line 362
	return
L_0307:
	// line 357
	return
	// line 371
	// line 343
	// line 332
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).Show
// Source: internal/platform/tray/tray_windows.go:382 (VA: 0x140a1b020, Size: 352 bytes)
// Recovered signature: func() error
func (r *winTrayController) Show(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 382
	// line 63
	// line 382
	// line 46
	// line 63
	// line 383
	// line 63
	if 1 != nil {
		goto L_004c
	}
	// line 70
	// line 384
L_004c:
	// line 19
	// line 386
	if r.closed != nil {
		goto L_00ee
	}
	// line 389
	v1 := r.ensureStarted(r.closed, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_00ae
	}
	// line 390
	return
L_00ae:
	// line 392
	v2 := r.sendCmdLocked(1, -1294967296, arg3, arg4, arg5)
	_ = v2
	return
L_00ee:
	// line 387
	return
	return
	// line 382
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).Show.deferwrap1
// Source: internal/platform/tray/tray_windows.go:384 (VA: 0x140a1cfc0, Size: 64 bytes)
func _winTrayController_Show_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 384
	// line 65
	// line 194
	// line 195
	// line 198
	// line 384
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).Hide
// Source: internal/platform/tray/tray_windows.go:395 (VA: 0x140a1b180, Size: 384 bytes)
// Recovered signature: func()
func (r *winTrayController) Hide(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 395
	// line 63
	// line 395
	// line 46
	// line 63
	// line 396
	// line 63
	// line 70
	// line 397
	// line 399
	if r.started == 0 {
		goto L_0082
	}
	// line 19
	// line 399
	goto L_0087
L_0082:
L_0087:
	// line 19
	// line 403
	if r.menuOpen == nil {
		goto L_00f8
	}
	// line 214
	// line 404
	if r.hwndAtomic == nil {
		goto L_00f8
	}
	// line 214
	// line 405
	var recv1 any
	v1 := recv1.Call(32, 4, 1, arg5)
	_ = v1
	// line 408
L_00f8:
	v2 := r.sendCmdLocked(2, 2000000000, 4, 1, arg5)
	_ = v2
	// line 409
	// line 22
	// line 410
	return
	// line 400
	// line 22
	// line 401
	return
	return
	// line 395
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).Hide.deferwrap1
// Source: internal/platform/tray/tray_windows.go:397 (VA: 0x140a1d000, Size: 64 bytes)
func _winTrayController_Hide_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 397
	// line 65
	// line 194
	// line 195
	// line 198
	// line 397
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).SetLabels
// Source: internal/platform/tray/tray_windows.go:412 (VA: 0x140a1b300, Size: 512 bytes)
// Recovered signature: func(Labels)
func (r *winTrayController) SetLabels(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 412
	// line 418
	// line 412
	// line 413
	v1 := normalizeLabels(arg1, arg2, arg3, arg4, arg5, arg6)
	_ = v1
	// line 414
	// line 416
	// line 414
	v2 := r.Lock(arg3, arg4, arg5, arg6)
	_ = v2
	// line 415
	// line 416
	v3 := r.Unlock(arg3, arg4, arg5, arg6)
	_ = v3
	// line 19
	// line 418
	if r.visible == nil {
		goto L_01a5
	}
	// line 214
	// line 419
	if r.hwndAtomic == nil {
		goto L_01a5
	}
	// line 214
	// line 420
	var recv4 any
	v4 := recv4.Call(32, 4, arg5, arg6)
	_ = v4
L_01a5:
	// line 423
	return
	// line 412
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).Visible
// Source: internal/platform/tray/tray_windows.go:426 (VA: 0x140a1b500, Size: 32 bytes)
// Recovered signature: func() bool
func (r *winTrayController) Visible(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 426
	// line 19
	// line 426
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).Close
// Source: internal/platform/tray/tray_windows.go:429 (VA: 0x140a1b520, Size: 640 bytes)
// Recovered signature: func()
func (r *winTrayController) Close(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 429
	// line 430
	// line 29
	// line 430
	// line 433
	// line 46
	// line 63
	// line 70
	// line 434
	// line 436
	if r.started == 0 {
		goto L_0216
	}
	// line 440
	// line 214
	// line 19
	// line 441
	if r.menuOpen == nil {
		goto L_0109
	}
	if r.hwndAtomic == nil {
		goto L_0109
	}
	// line 442
	var recv1 any
	v1 := recv1.Call(32, 4, r.menuOpen, arg5)
	_ = v1
L_0109:
	// line 444
	// line 446
	// line 449
	if r.hwndAtomic == nil {
		goto L_0194
	}
	// line 450
	var recv2 any
	v2 := recv2.Call(32, 4, r.menuOpen, arg5)
	_ = v2
L_0194:
	// line 453
	// line 170
	v3 := time.NewTimer(2000000000, r.doneCh, 4, r.menuOpen, arg5)
	_ = v3
	// line 452
	// line 453
	// line 454
	// line 452
	// line 456
	// line 22
	// line 457
	return
L_0216:
	// line 437
	// line 22
	// line 438
	return
	// line 431
	return
	return
	// line 429
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).Close.deferwrap1
// Source: internal/platform/tray/tray_windows.go:434 (VA: 0x140a1d040, Size: 64 bytes)
func _winTrayController_Close_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 434
	// line 65
	// line 194
	// line 195
	// line 198
	// line 434
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).sendCmdLocked
// Source: internal/platform/tray/tray_windows.go:459 (VA: 0x140a1b7a0, Size: 960 bytes)
func (r *winTrayController) sendCmdLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 459
	// line 460
	// line 461
	if r.hwndAtomic == nil {
		goto L_036e
	}
	// line 214
	// line 464
	// line 467
	// line 468
	// line 170
	v1 := time.NewTimer(arg2, 1, r.doneCh, arg3, arg4, arg5)
	_ = v1
	// line 466
	// line 467
	// line 468
	// line 470
	// line 466
	// line 467
	if v1 == nil {
		goto L_01d2
	}
	// line 470
	if v1 != 1 {
		goto L_01bb
	}
	// line 471
	// line 26
	v2 := fmt.errorf("%w: command queue full", 22, 1)
	_ = v2
	if v2 != nil {
		goto L_01b2
	}
	// line 31
	// line 65
	// line 471
L_01b2:
	return
L_01bb:
	// line 469
	return
L_01d2:
	// line 474
	var recv3 any
	v3 := recv3.Call(32, 4, 1)
	_ = v3
	// line 477
	// line 479
	// line 170
	v4 := time.NewTimer(arg2, 4, 1)
	_ = v4
	// line 476
	// line 477
	// line 479
	// line 481
	// line 476
	// line 481
	if v4 != nil {
		goto L_0338
	}
	// line 482
	// line 26
	v5 := fmt.errorf("%w: tray command timed out", 26, 1)
	_ = v5
	if v5 != nil {
		goto L_032f
	}
	// line 31
	// line 65
	// line 482
L_032f:
	return
L_0338:
	// line 479
	if 16 != 1 {
		goto L_0355
	}
	// line 480
	return
L_0355:
	// line 477
	// line 478
	return
L_036e:
	// line 462
	return
	// line 459
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).snapshotLabels
// Source: internal/platform/tray/tray_windows.go:486 (VA: 0x140a1bb60, Size: 256 bytes)
func (r *winTrayController) snapshotLabels(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 486
	// line 487
	// line 94
	// line 72
	if 1 >= nil {
		goto L_005b
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 488
L_005b:
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00a3
	}
	// line 489
	// line 122
	v2 := r.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 488
L_00a3:
	// line 490
	return
	// line 486
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).buildNotifyIconData
// Source: internal/platform/tray/tray_windows.go:493 (VA: 0x140a1bc60, Size: 384 bytes)
func (r *winTrayController) buildNotifyIconData(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 493
	// line 494
	// line 495
	// line 496
	// line 497
	// line 498
	// line 499
	// line 500
	// line 501
	// line 502
	v1 := r.snapshotLabels(arg1, r.hIcon, arg3, arg4, arg5)
	_ = v1
	v2 := copyUTF16Tip(v1, arg3, arg4, arg5)
	_ = v2
	// line 504
	return
	// line 493
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.copyUTF16Tip
// Source: internal/platform/tray/tray_windows.go:507 (VA: 0x140a1bde0, Size: 288 bytes)
func copyUTF16Tip(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 507
	// line 508
	if arg0 == nil {
		goto L_00cd
	}
	// line 511
	v1 := utf16.Encode(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 513
	// line 516
	// line 517
	goto L_0070
	// line 516
	goto L_0070
	// line 520
L_0070:
	if v1 == arg0 {
		goto L_00b5
	}
	// line 521
L_00b5:
	// line 522
	return
L_00cd:
	// line 509
	return
	// line 521
	// line 507
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).addOrUpdateIconOnThread
// Source: internal/platform/tray/tray_windows.go:524 (VA: 0x140a1bf00, Size: 608 bytes)
// Recovered signature: func() error
func (r *winTrayController) addOrUpdateIconOnThread(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 524
	// line 526
	// line 525
	v1 := new(struct{})
	_ = v1
	v2 := r.buildNotifyIconData(7, arg2, arg3, arg4, arg5)
	_ = v2
	// line 526
	// line 19
	// line 526
	if r.visible == nil {
		goto L_0105
	}
	// line 528
	var recv3 any
	v3 := recv3.Call(16, 2, arg4, arg5)
	_ = v3
	if v3 != nil {
		goto L_0236
	}
	// line 532
L_0105:
	var recv4 any
	v4 := recv4.Call(16, 2, arg4, arg5)
	_ = v4
	// line 533
	if v4 != nil {
		goto L_0215
	}
	// line 534
	// line 22
	// line 535
	if 2 == nil {
		goto L_01a9
	}
L_01a9:
	// line 26
	v5 := fmt.errorf("%w: Shell_NotifyIconW(NIM_ADD) failed: %v", 41, 2)
	_ = v5
	if v5 != nil {
		goto L_020c
	}
	// line 31
	// line 65
	// line 535
L_020c:
	return
L_0215:
	// line 537
	// line 22
	// line 538
	return
L_0236:
	// line 529
	return
	// line 524
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).updateTipOnThread
// Source: internal/platform/tray/tray_windows.go:541 (VA: 0x140a1c160, Size: 288 bytes)
// Recovered signature: func()
func (r *winTrayController) updateTipOnThread(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 541
	// line 542
	// line 19
	// line 542
	if r.visible == nil {
		goto L_00fa
	}
	// line 545
	v1 := new(struct{})
	_ = v1
	v2 := r.buildNotifyIconData(4, r.visible, arg3, arg4, arg5)
	_ = v2
L_006c:
	if r.visible != nil {
		goto L_006c
	}
	// line 546
	var recv3 any
	v3 := recv3.Call(16, 2, arg4, arg5)
	_ = v3
	// line 547
	return
L_00fa:
	// line 543
	return
	// line 541
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).deleteIconOnThread
// Source: internal/platform/tray/tray_windows.go:549 (VA: 0x140a1c280, Size: 288 bytes)
// Recovered signature: func()
func (r *winTrayController) deleteIconOnThread(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 549
	// line 553
	// line 550
	v1 := new(struct{})
	_ = v1
	v2 := r.buildNotifyIconData(arg2, arg3, arg4, arg5)
	_ = v2
	// line 551
	var recv3 any
	v3 := recv3.Call(16, 2, arg4, arg5)
	_ = v3
	// line 552
	// line 553
	return
	// line 549
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).drainCommandsOnThread
// Source: internal/platform/tray/tray_windows.go:555 (VA: 0x140a1c3a0, Size: 448 bytes)
// Recovered signature: func()
func (r *winTrayController) drainCommandsOnThread(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 555
	// line 556
L_0017:
	// line 558
	if r == nil {
		goto L_018b
	}
	// line 560
	if 0 == 1 {
		goto L_00c5
	}
	// line 565
	if 0 == 2 {
		goto L_0070
	}
	// line 573
	if 0 == 3 {
		goto L_00fa
	}
	// line 558
	// line 559
	goto L_0017
L_0070:
	// line 566
	v1 := arg5.Call()
	_ = v1
	// line 19
	// line 567
	if r.visible == nil {
		goto L_009e
	}
	// line 568
	v2 := r.deleteIconOnThread(arg5)
	_ = v2
	// line 558
L_009e:
	// line 570
	if 0 == nil {
		goto L_0017
	}
	// line 571
	// line 558
	// line 571
	goto L_0017
L_00c5:
	// line 561
	v3 := r.addOrUpdateIconOnThread(arg5)
	_ = v3
	// line 562
	if 0 == nil {
		goto L_00f0
	}
	// line 563
L_00f0:
	// line 558
	// line 562
	goto L_0017
L_00fa:
	// line 574
	v4 := arg5.Call()
	_ = v4
	// line 575
	v5 := r.deleteIconOnThread(arg5)
	_ = v5
	// line 576
	if 0 == nil {
		goto L_0131
	}
	// line 577
L_0131:
	// line 579
	if r.hwnd == 0 {
		goto L_0185
	}
	// line 580
	var recv6 any
	v6 := recv6.Call(8, 1, arg5)
	_ = v6
L_0185:
	// line 582
	return
L_018b:
	// line 585
	return
	// line 555
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).showContextMenu
// Source: internal/platform/tray/tray_windows.go:590 (VA: 0x140a1c560, Size: 1248 bytes)
// Recovered signature: func()
func (r *winTrayController) showContextMenu(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 590
	// line 591
	// line 29
	// line 591
	if 1 == nil {
		goto L_0499
	}
	// line 594
	// line 596
	v1 := r.snapshotLabels(arg1, arg3, arg4, arg5)
	_ = v1
	// line 597
	v2 := arg4.Call(arg5)
	_ = v2
	// line 598
	if v2 == nil {
		goto L_047e
	}
	// line 597
	// line 601
	// line 603
	v3 := windows.UTF16PtrFromString(arg4, arg5)
	_ = v3
	// line 604
	v4 := windows.UTF16PtrFromString(arg4, arg5)
	_ = v4
	// line 605
	// line 606
	return
	// line 604
	// line 608
	var recv5 any
	v5 := recv5.Call(32, 4, arg4, arg5)
	_ = v5
	// line 609
	var recv6 any
	v6 := recv6.Call(32, 4, arg4, arg5)
	_ = v6
	// line 611
	v7 := new(struct{})
	_ = v7
	// line 612
	var recv8 any
	v8 := recv8.Call(8, 1, arg4, arg5)
	_ = v8
	// line 613
	var recv9 any
	v9 := recv9.Call(8, 1, arg4, arg5)
	_ = v9
	// line 616
	// line 619
	// line 620
	// line 621
	// line 622
	// line 616
	var recv10 any
	v10 := recv10.Call(48, 6, arg5)
	_ = v10
	// line 624
	var recv11 any
	v11 := recv11.Call(32, 4, arg5)
	_ = v11
	// line 19
	// line 626
	if r.closed != nil {
		goto L_0451
	}
	// line 630
	if v10 != 1 {
		goto L_040d
	}
	// line 631
	// line 632
	goto L_0424
L_040d:
	// line 634
	// line 635
	// line 636
L_0424:
	// line 639
	return
L_0451:
	// line 627
	return
L_047e:
	// line 599
	return
L_0499:
	// line 592
	return
	return
	// line 590
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).showContextMenu.deferwrap1
// Source: internal/platform/tray/tray_windows.go:594 (VA: 0x140a1d0e0, Size: 32 bytes)
func _winTrayController_showContextMenu_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 594
	// line 22
	// line 594
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).showContextMenu.deferwrap2
// Source: internal/platform/tray/tray_windows.go:601 (VA: 0x140a1d080, Size: 96 bytes)
func _winTrayController_showContextMenu_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 601
	var recv1 any
	v1 := recv1.Call(8, 1, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.winTrayWndProc
// Source: internal/platform/tray/tray_windows.go:641 (VA: 0x140a1ca40, Size: 288 bytes)
func winTrayWndProc(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 641
	// line 642
	// line 48
	// line 642
	// line 643
	if arg0 == nil {
		goto L_0060
	}
L_0060:
	if arg0 != nil {
		goto L_008b
	}
	if 0 == nil {
		goto L_008b
	}
	// line 644
	v1 := arg0.wndProc(arg1, arg2, arg3, arg5)
	_ = v1
	return
L_008b:
	// line 647
	var recv2 any
	v2 := recv2.Call(32, 4, arg3, arg5)
	_ = v2
	// line 648
	return
	// line 641
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*winTrayController).wndProc
// Source: internal/platform/tray/tray_windows.go:651 (VA: 0x140a1cb60, Size: 768 bytes)
// Recovered signature: func(uintptr, uintptr, uintptr, uintptr) uintptr
func (r *winTrayController) wndProc(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 651
	// line 652
	if r.wmTaskbarCreated == nil {
		goto L_0121
	}
	if arg2 != r.wmTaskbarCreated {
		goto L_0121
	}
	// line 19
	// line 653
	if r.visible == nil {
		goto L_0115
	}
	// line 19
	// line 653
	if r.closed != nil {
		goto L_0115
	}
	// line 652
	// line 654
	v1 := new(struct{})
	_ = v1
	v2 := r.buildNotifyIconData(7, r.closed, arg3, arg4, r.wmTaskbarCreated)
	_ = v2
L_0098:
	if r.closed != nil {
		goto L_0098
	}
	// line 655
	var recv3 any
	v3 := recv3.Call(16, 2, arg4, r.wmTaskbarCreated)
	_ = v3
L_0115:
	// line 657
	return
L_0121:
	// line 652
	// line 660
	// line 682
	if 2 > 22 {
		goto L_01b0
	}
	// line 688
	if 2 == 2 {
		goto L_0170
	}
	// line 660
	// line 682
	if 2 != 22 {
		goto L_021f
	}
	// line 683
	if 2 == nil {
		goto L_0165
	}
	// line 684
	var recv4 any
	v4 := recv4.deleteIconOnThread(2, arg4, r.wmTaskbarCreated)
	_ = v4
L_0165:
	// line 686
	return
L_0170:
	// line 689
	var recv5 any
	v5 := recv5.deleteIconOnThread(2, arg4, r.wmTaskbarCreated)
	_ = v5
	// line 690
	var recv6 any
	v6 := recv6.Call(8, 1, arg4, r.wmTaskbarCreated)
	_ = v6
	// line 691
	return
L_01b0:
	// line 661
	if 1 != 1025 {
		goto L_0209
	}
	// line 663
	if arg4 != 514 {
		goto L_01e6
	}
	// line 19
	// line 664
	// line 665
	goto L_01fe
L_01e6:
	// line 667
	if arg4 != 517 {
		goto L_01fe
	}
	// line 19
	// line 668
	// line 669
	var recv7 any
	v7 := recv7.showContextMenu(1, arg4, r.wmTaskbarCreated)
	_ = v7
L_01fe:
	// line 672
	return
L_0209:
	// line 674
	// line 678
L_021f:
	// line 694
	var recv8 any
	v8 := recv8.Call(32, 4, arg4, r.wmTaskbarCreated)
	_ = v8
	// line 695
	return
	// line 679
	v9 := v8.updateTipOnThread(4, arg4, r.wmTaskbarCreated)
	_ = v9
	// line 680
	return
	// line 675
	var recv10 any
	v10 := recv10.drainCommandsOnThread(4, arg4, r.wmTaskbarCreated)
	_ = v10
	// line 676
	return
	// line 651
	goto L_0000
	return
}
