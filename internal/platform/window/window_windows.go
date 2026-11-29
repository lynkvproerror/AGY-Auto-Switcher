// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/window/window_windows.go).
package window

import (
	"golang.org/x/sys/windows"
	"math"
	"strings"
	"sync"
	"syscall"
)

// Symbol: as-auto-switcher/internal/platform/window.getRestoreWindowMessage
// Source: internal/platform/window/window_windows.go:137 (VA: 0x1405e0ce0, Size: 64 bytes)
func getRestoreWindowMessage(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 137
	// line 138
	// line 19
	// line 67
	// line 69
	v1 := arg0.doSlow(arg1, arg3, arg4, arg5)
	_ = v1
	// line 150
	return
	// line 137
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.getRestoreWindowMessage.func1
// Source: internal/platform/window/window_windows.go:138 (VA: 0x1405e30e0, Size: 160 bytes)
func _getRestoreWindowMessage_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 138
	// line 139
	v1 := arg1.Find(arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_008e
	}
	// line 142
	v2 := windows.UTF16PtrFromString("AS_Auto_Switcher_RestoreFromTray", 32, arg2, arg3, arg4, arg5)
	_ = v2
	// line 143
	// line 146
	var recv3 any
	v3 := recv3.Call(8, 1, arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_0082
	}
	// line 147
L_0082:
	// line 149
	return
	// line 144
	return
L_008e:
	// line 140
	return
	// line 138
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.getWindowLongPtr
// Source: internal/platform/window/window_windows.go:153 (VA: 0x1405e0d20, Size: 256 bytes)
func getWindowLongPtr(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 153
	// line 154
	v1 := arg1.Find(arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_008c
	}
	// line 158
	v2 := arg2.Find(arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0046
	}
	// line 162
	return
L_0046:
	// line 159
	var recv3 any
	v3 := recv3.Call(16, 2, arg4, arg5)
	_ = v3
	// line 160
	return
L_008c:
	// line 155
	var recv4 any
	v4 := recv4.Call(16, 2, arg4, arg5)
	_ = v4
	// line 156
	return
	// line 153
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.setWindowLongPtr
// Source: internal/platform/window/window_windows.go:165 (VA: 0x1405e0e20, Size: 288 bytes)
func setWindowLongPtr(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 165
	// line 166
	v1 := arg1.Find(arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_009e
	}
	// line 170
	v2 := arg2.Find(arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_004d
	}
	// line 174
	return
L_004d:
	// line 171
	var recv3 any
	v3 := recv3.Call(24, 3, arg4, arg5)
	_ = v3
	// line 172
	return
L_009e:
	// line 167
	var recv4 any
	v4 := recv4.Call(24, 3, arg4, arg5)
	_ = v4
	// line 168
	return
	// line 165
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.getWindowDPI
// Source: internal/platform/window/window_windows.go:177 (VA: 0x1405e0f40, Size: 160 bytes)
func getWindowDPI(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 177
	// line 178
	if arg0 == nil {
		goto L_006b
	}
	v1 := arg1.Find(arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_006b
	}
	// line 179
	var recv2 any
	v2 := recv2.Call(8, 1, arg4, arg5)
	_ = v2
	if v2 > nil {
		goto L_0076
	}
L_006b:
	// line 183
	return
L_0076:
	// line 180
	return
	// line 177
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.getMonitorWorkArea
// Source: internal/platform/window/window_windows.go:186 (VA: 0x1405e0fe0, Size: 448 bytes)
func getMonitorWorkArea(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 186
	// line 187
	if arg0 != nil {
		goto L_0023
	}
	goto L_003a
L_0023:
	v1 := arg1.Find(1, arg3, arg4, arg5)
	_ = v1
	// line 190
L_003a:
	// line 187
	if 1 != nil {
		goto L_004f
	}
	var recv2 any
	v2 := recv2.Find(1, arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_006b
	}
L_004f:
	// line 188
	return
L_006b:
	// line 190
	var recv3 any
	v3 := recv3.Call(16, 2)
	_ = v3
	// line 191
	if v3 == nil {
		goto L_0172
	}
	// line 190
	// line 194
	// line 195
	// line 196
	var recv4 any
	v4 := recv4.Call(16, 2)
	_ = v4
	// line 197
	if v4 != nil {
		goto L_0146
	}
	// line 198
	return
L_0146:
	// line 200
	return
L_0172:
	// line 192
	return
	// line 186
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.installFramelessSubclassPlatform
// Source: internal/platform/window/window_windows.go:207 (VA: 0x1405e11a0, Size: 1280 bytes)
func installFramelessSubclassPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 207
	// line 208
	v1 := GetMainHandle(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 209
	if v1 == nil {
		goto L_04e3
	}
	// line 212
	if v1 < nil {
		goto L_003f
	}
	// line 213
L_003f:
	// line 215
	if v1 < nil {
		goto L_0052
	}
	// line 216
L_0052:
	// line 218
	// line 219
	// line 221
	// line 222
	// line 208
	// line 225
	// line 19
	// line 67
	// line 69
	v2 := v1.doSlow(arg2, arg3, arg4, arg5)
	_ = v2
	// line 230
	// line 229
	// line 46
	// line 208
	// line 63
	// line 70
	// line 230
	// line 63
	// line 230
	// line 231
	// line 63
	// line 231
	// line 232
	// line 65
	// line 194
	// line 195
	// line 198
	// line 233
	return
	// line 230
	// line 236
	if -1 == nil {
		goto L_01b3
	}
	// line 230
	// line 236
	// line 238
	goto L_01b9
	// line 236
	goto L_01b9
L_01b3:
	goto L_01b9
L_01b9:
	// line 240
	v3 := setWindowLongPtr(v1, -4, arg3, arg5)
	_ = v3
	// line 241
	if v3 != nil {
		goto L_024e
	}
	// line 242
	// line 65
	// line 194
	// line 195
	if v3 == nil {
		goto L_01fe
	}
	// line 198
L_01fe:
	// line 243
	if 0 == nil {
		goto L_0246
	}
	// line 244
	v4 := getWindowLongPtr(-4, arg3, arg5)
	_ = v4
	// line 245
	v5 := setWindowLongPtr(-4, arg3, arg5)
	_ = v5
L_0246:
	// line 248
	return
L_024e:
	// line 240
	// line 250
	v6 := new(struct{})
	_ = v6
	// line 251
	// line 252
	// line 253
	// line 250
	// line 253
	// line 250
	// line 253
	// line 250
	// line 253
	// line 250
	// line 265
	// line 253
	// line 250
	// line 255
	// line 65
	// line 194
	// line 195
	// line 198
	// line 265
	// line 257
	if 0 == nil {
		goto L_036b
	}
	// line 258
	v7 := getWindowLongPtr(-4, v1, arg3, arg5)
	_ = v7
	// line 259
	v8 := setWindowLongPtr(-4, arg3, arg5)
	_ = v8
	// line 265
L_036b:
	v9 := getWindowLongPtr(v1, -16, arg3, arg5)
	_ = v9
	// line 266
	// line 267
	v10 := setWindowLongPtr(v1, -16, v9, arg3, arg5)
	_ = v10
	// line 268
	var recv11 any
	v11 := recv11.Call(56, 7, arg5)
	_ = v11
	// line 272
	var recv12 any
	v12 := recv12.Find(7, arg5)
	_ = v12
	if v12 != nil {
		goto L_0465
	}
	// line 273
	v13 := new(uint32)
	_ = v13
	// line 274
	var recv14 any
	v14 := recv14.Call(32, 4, arg5)
	_ = v14
L_0465:
	// line 276
	var recv15 any
	v15 := recv15.Find(4, arg5)
	_ = v15
	if v15 != nil {
		goto L_04d8
	}
	// line 277
	// line 278
	var recv16 any
	v16 := recv16.Call(16, 2, arg5)
	_ = v16
L_04d8:
	// line 281
	return
L_04e3:
	// line 210
	return
	// line 207
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.installFramelessSubclassPlatform.func1
// Source: internal/platform/window/window_windows.go:225 (VA: 0x1405e30a0, Size: 64 bytes)
func _installFramelessSubclassPlatform_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 225
	// line 235
	v1 := syscall.compileCallback(arg1, 1, arg3, arg4, arg5)
	_ = v1
	// line 226
	// line 227
	return
	// line 225
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.uninstallFramelessSubclassPlatform
// Source: internal/platform/window/window_windows.go:284 (VA: 0x1405e16a0, Size: 256 bytes)
func uninstallFramelessSubclassPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 284
	// line 285
	// line 46
	// line 63
	if 1 != nil {
		goto L_0040
	}
	// line 70
	// line 63
L_0040:
	// line 286
	// line 287
	// line 286
	// line 287
	// line 288
	// line 65
	// line 194
	// line 195
	// line 198
	// line 290
	// line 291
	v1 := getWindowLongPtr(-4, arg2, arg3, arg5)
	_ = v1
	// line 292
	v2 := setWindowLongPtr(-4, arg3, arg5)
	_ = v2
	// line 295
	return
	// line 284
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.updateFramelessDarkModePlatform
// Source: internal/platform/window/window_windows.go:297 (VA: 0x1405e17a0, Size: 224 bytes)
func updateFramelessDarkModePlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 297
	// line 299
	// line 298
	v1 := GetMainHandle(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 299
	if v1 == nil {
		goto L_003b
	}
	// line 298
	// line 299
	v2 := arg2.Find(arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0041
	}
L_003b:
	// line 300
	return
L_0041:
	// line 302
	v3 := new(uint32)
	_ = v3
	// line 299
	// line 303
	if arg0 == nil {
		goto L_005c
	}
	// line 304
L_005c:
	// line 306
	var recv4 any
	v4 := recv4.Call(32, 4, arg4, arg5)
	_ = v4
	// line 307
	return
	// line 297
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.framelessWndProc
// Source: internal/platform/window/window_windows.go:309 (VA: 0x1405e1880, Size: 2816 bytes)
func framelessWndProc(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 309
	// line 63
	// line 310
	// line 46
	// line 63
	if 1 != nil {
		goto L_0092
	}
	// line 70
	// line 322
	// line 314
	// line 322
	// line 63
	// line 322
L_0092:
	// line 311
	// line 313
	// line 314
	goto L_00ca
L_00ca:
	// line 315
	if 0 == nil {
		goto L_0109
	}
	// line 317
	// line 316
	// line 317
	goto L_010c
L_0109:
L_010c:
	// line 319
	// line 65
	// line 194
	// line 195
	if 0 != nil {
		goto L_012a
	}
	// line 314
	// line 195
	goto L_016d
L_012a:
	// line 314
	// line 198
	// line 314
	// line 322
	// line 321
L_016d:
	if 0 == nil {
		goto L_0a45
	}
	if 0 == nil {
		goto L_0a45
	}
	// line 326
	v1 := getRestoreWindowMessage(arg1, arg2, arg3, arg4)
	_ = v1
	if v1 == nil {
		goto L_01b5
	}
	if v1 != arg1 {
		goto L_01c0
	}
	// line 327
	// line 328
	// line 330
	return
L_01b5:
	// line 333
L_01c0:
	// line 436
	if arg1 > 130 {
		goto L_0604
	}
	// line 333
	// line 423
	if arg1 > 6 {
		goto L_034a
	}
	// line 399
	if arg1 == 5 {
		goto L_021e
	}
	// line 333
	// line 423
	if arg1 != 6 {
		goto L_09d2
	}
	// line 425
	// line 424
	// line 426
	// line 424
	// line 426
	// line 449
	// line 426
	goto L_09d2
L_021e:
	// line 400
	var recv2 any
	v2 := recv2.Call(40, 5, arg1)
	_ = v2
	// line 413
	if arg2 != nil {
		goto L_02d6
	}
	// line 414
	// line 415
	// line 421
	// line 417
	// line 418
	// line 421
	// line 418
	goto L_0341
L_02d6:
	// line 402
	// line 403
	// line 404
	// line 421
	// line 404
	goto L_0341
	// line 406
	// line 407
	// line 408
	// line 421
	// line 410
	// line 411
	// line 421
L_0341:
	return
L_034a:
	// line 429
	if arg1 == 31 {
		goto L_08f2
	}
	// line 345
	if arg1 != 36 {
		goto L_04c0
	}
	// line 346
	if arg3 == nil {
		goto L_09d2
	}
	// line 347
	// line 348
	v3 := getWindowDPI(arg0, 5, arg1)
	_ = v3
	// line 349
	// line 245
	if arg3 < nil {
		goto L_03b0
	}
	// line 248
	// line 349
	goto L_0418
L_03b0:
	// line 251
	// line 248
	// line 251
	// line 248
	// line 251
	goto L_0414
	// line 348
	// line 251
	v4 := math.Ceil(v3, 96, 5)
	_ = v4
	// line 248
	// line 349
L_0414:
	// line 251
L_0418:
	// line 349
	// line 350
	// line 245
	// line 350
	goto L_0471
	// line 251
	// line 248
	// line 251
	// line 248
	// line 251
	goto L_046d
	v5 := math.Ceil(v4, v3, arg3)
	_ = v5
	// line 350
L_046d:
	// line 251
L_0471:
	// line 350
	// line 351
	v6 := getMonitorWorkArea(arg0, v3, arg3)
	_ = v6
	if arg8 == nil {
		goto L_04ad
	}
	// line 352
	// line 353
	// line 354
	// line 355
L_04ad:
	// line 357
	return
L_04c0:
	// line 333
	// line 436
	if arg3 != 130 {
		goto L_09d2
	}
	// line 437
	// line 46
	// line 63
	if 1 != nil {
		goto L_04fb
	}
	// line 70
	// line 63
L_04fb:
	// line 438
	// line 439
	goto L_0541
	// line 442
L_0541:
	// line 441
	// line 65
	// line 194
	// line 195
	// line 198
	// line 442
	v7 := getWindowLongPtr(arg0, -4, v3, arg3)
	_ = v7
	// line 443
	v8 := setWindowLongPtr(arg0, -4, arg3)
	_ = v8
	// line 445
	var recv9 any
	v9 := recv9.Call(40, 5, arg3)
	_ = v9
	// line 446
	return
L_0604:
	// line 333
	// line 360
	if arg3 > 132 {
		goto L_08e5
	}
	// line 334
	if arg3 != 131 {
		goto L_06a8
	}
	// line 335
	if arg2 == nil {
		goto L_069d
	}
	if arg3 == nil {
		goto L_069d
	}
	// line 336
	var recv10 any
	v10 := recv10.Call(8, 1, arg3)
	_ = v10
	if v10 == nil {
		goto L_069d
	}
	// line 337
	v11 := getMonitorWorkArea(arg0, 1, arg3)
	_ = v11
	if arg8 == nil {
		goto L_069d
	}
	// line 338
	// line 339
L_069d:
	// line 343
	return
L_06a8:
	// line 363
	// line 364
	var recv12 any
	v12 := recv12.Call(16, 2, arg3)
	_ = v12
	// line 366
	v13 := new(struct{})
	_ = v13
	// line 367
	var recv14 any
	v14 := recv14.Call(16, 2, arg3)
	_ = v14
	if v14 != nil {
		goto L_079b
	}
	// line 368
L_079b:
	// line 371
	v15 := getWindowDPI(arg0, v13, 16, 2, arg3)
	_ = v15
	// line 372
	var recv16 any
	v16 := recv16.Call(8, 1, arg3)
	_ = v16
	// line 373
	// line 374
	// line 372
	// line 375
	// line 382
	// line 373
	// line 361
	// line 362
	// line 377
	// line 380
	// line 383
	// line 382
	// line 377
	v17 := ResolveFramelessHitTest(arg3)
	_ = v17
	// line 387
	return
L_08e5:
	// line 429
L_08f2:
	// line 430
	var recv18 any
	v18 := recv18.Call(40, 5)
	_ = v18
	// line 431
	// line 430
	// line 432
	// line 434
	return
	// line 389
	// line 390
	// line 391
	// line 449
	// line 391
	goto L_09d2
	// line 394
	if arg1 != 562 {
		goto L_09d2
	}
	// line 395
	// line 396
	// line 449
L_09d2:
	var recv19 any
	v19 := recv19.Call(40, 5, arg1)
	_ = v19
	// line 450
	return
L_0a45:
	// line 322
	var recv20 any
	v20 := recv20.Call(32, 4, arg1)
	_ = v20
	// line 323
	return
	// line 309
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.setAlwaysOnTopPlatform
// Source: internal/platform/window/window_windows.go:453 (VA: 0x1405e2380, Size: 416 bytes)
func setAlwaysOnTopPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 453
	// line 454
	v1 := arg1.Find(arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0153
	}
	// line 457
	v2 := GetMainHandle(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 458
	if v2 == nil {
		goto L_0049
	}
	goto L_0063
L_0049:
	v3 := strings.TrimSpace(arg0, arg1, arg3, arg4, arg5)
	_ = v3
	// line 464
L_0063:
	// line 458
	if 0 == nil {
		goto L_00d7
	}
	v4 := arg3.Find(arg4, arg5)
	_ = v4
	if v4 == nil {
		goto L_007f
	}
	// line 464
	// line 458
	goto L_00d7
L_007f:
	// line 459
	v5 := windows.UTF16PtrFromString(arg0, arg1, arg3, arg4, arg5)
	_ = v5
	// line 460
	goto L_00d7
	// line 461
	var recv6 any
	v6 := recv6.Call(16, 2, arg4, arg5)
	_ = v6
L_00d7:
	// line 464
	if v6 != nil {
		goto L_00e2
	}
	// line 465
	return
L_00e2:
	// line 464
	// line 472
	// line 471
	// line 472
	var recv7 any
	v7 := recv7.Call(56, 7, -1, arg5)
	_ = v7
	// line 468
	return
L_0153:
	// line 455
	return
	// line 453
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.minimizePlatform
// Source: internal/platform/window/window_windows.go:475 (VA: 0x1405e2520, Size: 128 bytes)
func minimizePlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 475
	// line 476
	v1 := GetMainHandle(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 477
	if v1 == nil {
		goto L_005c
	}
	// line 476
	// line 478
	var recv2 any
	v2 := recv2.Call(16, 2, arg4, arg5)
	_ = v2
L_005c:
	// line 480
	return
	// line 475
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.isMaximizedPlatform
// Source: internal/platform/window/window_windows.go:482 (VA: 0x1405e25a0, Size: 128 bytes)
func isMaximizedPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 482
	// line 483
	v1 := GetMainHandle(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_0061
	}
	// line 484
	var recv2 any
	v2 := recv2.Call(8, 1, arg4, arg5)
	_ = v2
	// line 485
	return
L_0061:
	// line 487
	return
	// line 482
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.toggleMaximizePlatform
// Source: internal/platform/window/window_windows.go:490 (VA: 0x1405e2620, Size: 160 bytes)
func toggleMaximizePlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 490
	// line 491
	v1 := GetMainHandle(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_0079
	}
	// line 493
	v2 := isMaximizedPlatform(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 496
	var recv3 any
	v3 := recv3.Call(16, 2, arg4, arg5)
	_ = v3
L_0079:
	// line 498
	return
	// line 490
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.isMinimizedPlatform
// Source: internal/platform/window/window_windows.go:500 (VA: 0x1405e26c0, Size: 160 bytes)
func isMinimizedPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 500
	// line 501
	v1 := GetMainHandle(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_002e
	}
	v2 := arg2.Find(arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0036
	}
L_002e:
	// line 505
	return
L_0036:
	// line 502
	var recv3 any
	v3 := recv3.Call(8, 1, arg4, arg5)
	_ = v3
	// line 503
	return
	// line 500
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.restoreAndFocusPlatform
// Source: internal/platform/window/window_windows.go:508 (VA: 0x1405e2760, Size: 896 bytes)
func restoreAndFocusPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 508
	// line 510
	// line 509
	v1 := GetMainHandle(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 510
	if v1 == nil {
		goto L_0362
	}
	// line 509
	// line 510
	// line 513
	if arg0 == nil {
		goto L_0085
	}
	// line 514
	var recv2 any
	v2 := recv2.Call(16, 2, arg4, arg5)
	_ = v2
	// line 510
	// line 514
	goto L_01b5
L_0085:
	// line 515
	var recv3 any
	v3 := recv3.Find(2, arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_00e5
	}
	// line 522
	var recv4 any
	v4 := recv4.Call(16, 2, arg4, arg5)
	_ = v4
	// line 510
	// line 522
	goto L_01b5
L_00e5:
	// line 516
	var recv5 any
	v5 := recv5.Call(8, 1, arg4, arg5)
	_ = v5
	if v5 == nil {
		goto L_016e
	}
	// line 517
	var recv6 any
	v6 := recv6.Call(16, 2, arg4, arg5)
	_ = v6
	// line 510
	// line 517
	goto L_01b5
L_016e:
	// line 519
	var recv7 any
	v7 := recv7.Call(16, 2, arg4, arg5)
	_ = v7
	// line 510
L_01b5:
	// line 526
	if arg0 != nil {
		goto L_0325
	}
	// line 527
	// line 528
	var recv8 any
	v8 := recv8.Call(16, 2, arg4, arg5)
	_ = v8
	if v8 == nil {
		goto L_0325
	}
	// line 529
	// line 530
	v9 := getMonitorWorkArea(v1, 2, arg4, arg5)
	_ = v9
	if arg8 == nil {
		goto L_0325
	}
	// line 531
	// line 532
	// line 541
	// line 543
	// line 533
	// line 534
	// line 535
	// line 538
	// line 544
	// line 538
	// line 541
	// line 545
	// line 546
	// line 548
	// line 541
	var recv10 any
	v10 := recv10.Call(56, 7, v9)
	_ = v10
L_0325:
	// line 555
	var recv11 any
	v11 := recv11.Call(8, 1, v9)
	_ = v11
	// line 556
	return
L_0362:
	// line 511
	return
	// line 508
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.findWindowsByPIDOrTitlePlatform
// Source: internal/platform/window/window_windows.go:558 (VA: 0x1405e2ae0, Size: 512 bytes)
func findWindowsByPIDOrTitlePlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 558
	// line 560
	// line 559
	// line 560
	goto L_004d
L_004a:
L_004d:
	if arg1 <= 0 {
		goto L_0088
	}
	// line 561
	// line 560
	// line 562
	// line 560
	// line 562
	goto L_004a
L_0088:
	// line 565
	v1 := strings.TrimSpace(arg3, arg4, arg0, arg1, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg0, arg1, arg5)
	_ = v2
	// line 566
	// line 568
	goto L_011f
L_011f:
	// line 235
	v3 := syscall.compileCallback(40, 1, v2, 24, arg5)
	_ = v3
	// line 594
	var recv4 any
	v4 := recv4.Call(16, 2, 24, arg5)
	_ = v4
	// line 595
	return
	// line 558
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.findWindowsByPIDOrTitlePlatform.func1
// Source: internal/platform/window/window_windows.go:568 (VA: 0x1405e2de0, Size: 704 bytes)
func _findWindowsByPIDOrTitlePlatform_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 568
	// line 570
	// line 568
	// line 569
	var recv1 any
	v1 := recv1.Call(8, 1, arg5)
	_ = v1
	// line 570
	if v1 == nil {
		goto L_0296
	}
	// line 574
	v2 := new(uint32)
	_ = v2
	// line 575
	var recv3 any
	v3 := recv3.Call(16, 2, arg5)
	_ = v3
	// line 576
	goto L_00f6
L_00f6:
	if 0 > nil {
		goto L_00ff
	}
	goto L_0115
L_00ff:
L_0115:
	// line 577
	// line 578
	return
	// line 581
	// line 582
	v4 := new(struct{})
	_ = v4
	// line 583
	var recv5 any
	v5 := recv5.Call(24, 3, arg5)
	_ = v5
	// line 584
	if v5 <= nil {
		goto L_028b
	}
	// line 585
	v6 := syscall.UTF16ToString(v4, 512, 3, arg5)
	_ = v6
	v7 := strings.ToLower(v6, 512, 3, arg5)
	_ = v7
	// line 1264
	v8 := strings.Index(v7, arg5)
	_ = v8
	// line 63
	// line 586
	if v8 < nil {
		goto L_028b
	}
	// line 587
L_028b:
	// line 591
	return
L_0296:
	// line 571
	return
	// line 568
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.showStartupErrorPlatform
// Source: internal/platform/window/window_windows.go:606 (VA: 0x1405e2ce0, Size: 256 bytes)
func showStartupErrorPlatform(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 606
	// line 771
	// line 607
	// line 608
	return
	// line 771
	// line 610
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 613
	v2 := windows.UTF16PtrFromString(arg2, arg3, arg4, arg5)
	_ = v2
	// line 610
	// line 613
	// line 614
	v3 := windows.UTF16PtrFromString(arg0, arg1, 16, arg3, arg4, arg5)
	_ = v3
	// line 615
	v4 := windows.MessageBox(v2, v3, 16, arg4, arg5)
	_ = v4
	// line 610
	return
	// line 606
	goto L_0000
	return
}
