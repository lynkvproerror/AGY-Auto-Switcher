// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/window/window.go).
package window

import (
	"fmt"
	"reflect"
	"sync"
)

type Handle uintptr

// winPoint size=8 bytes
type winPoint struct {
	X int32 // +0x0
	Y int32 // +0x4
}

// win32SubclassState size=96 bytes
type win32SubclassState struct {
	hwnd        uintptr         // +0x0
	origWndProc uintptr         // +0x8
	cfg         FramelessConfig // +0x10
}

// Rect size=16 bytes
type Rect struct {
	Left   int32 // +0x0
	Top    int32 // +0x4
	Right  int32 // +0x8
	Bottom int32 // +0xc
}

// dwmMargins size=16 bytes
type dwmMargins struct {
	CxLeftWidth    int32 // +0x0
	CxRightWidth   int32 // +0x4
	CyTopHeight    int32 // +0x8
	CyBottomHeight int32 // +0xc
}

// winMonitorInfo size=40 bytes
type winMonitorInfo struct {
	CbSize    uint32 // +0x0
	RcMonitor Rect   // +0x4
	RcWork    Rect   // +0x14
	DwFlags   uint32 // +0x24
}

// CaptionZone size=24 bytes
type CaptionZone struct {
	Scale         float32 // +0x0
	LeftDip       float32 // +0x4
	TopDip        float32 // +0x8
	RightDip      float32 // +0xc
	BottomDip     float32 // +0x10
	OverlayActive bool    // +0x14
}

// FramelessConfig size=80 bytes
type FramelessConfig struct {
	MinLogicalWidth   float32            // +0x0
	MinLogicalHeight  float32            // +0x4
	ResizeBorderDip   int32              // +0x8
	CornerGripDip     int32              // +0xc
	QueryCaptionZone  func() CaptionZone // +0x10
	OnEnterSizeMove   func()             // +0x18
	OnExitSizeMove    func()             // +0x20
	OnMinimizedChange func(bool)         // +0x28
	OnFocusChange     func(bool)         // +0x30
	OnMaximizeChange  func(bool)         // +0x38
	OnCaptureCancel   func()             // +0x40
	OnRestoreRequest  func()             // +0x48
}

// Symbol: as-auto-switcher/internal/platform/window.SetMainHandle
// Source: internal/platform/window/window.go:38 (VA: 0x1405e0400, Size: 96 bytes)
func SetMainHandle(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 38
	// line 42
	// line 39
	v1 := arg0.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 40
	// line 41
	v2 := v1.Unlock(arg0, arg3, arg4, arg5)
	_ = v2
	// line 42
	return
	// line 38
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.GetMainHandle
// Source: internal/platform/window/window.go:45 (VA: 0x1405e0460, Size: 128 bytes)
func GetMainHandle(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 45
	// line 46
	// line 94
	// line 72
	if 1 >= nil {
		goto L_003c
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg0, arg3, arg4, arg5)
	_ = v1
	// line 94
L_003c:
	// line 47
	// line 48
	// line 94
	// line 120
	if -1 >= nil {
		goto L_006a
	}
	// line 47
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 49
L_006a:
	return
	// line 45
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.BindMainWindow
// Source: internal/platform/window/window.go:55 (VA: 0x1405e04e0, Size: 320 bytes)
func BindMainWindow(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 55
	// line 60
	// line 56
	v1 := arg0.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 57
	// line 58
	v2 := v1.Unlock(arg2, arg3, arg4, arg5)
	_ = v2
	// line 60
	if arg0 == nil {
		goto L_00b7
	}
	// line 63
	// line 64
	if arg0 != nil {
		goto L_00ab
	}
	// line 65
	v3 := SetMainHandle(arg0, arg1, arg3, arg4, arg5)
	_ = v3
	// line 66
	return
	// line 63
	if arg1 != -1383266468 {
		goto L_00ab
	}
	// line 67
	// line 68
	v4 := SetMainHandle(arg1, arg3, arg4, arg5)
	_ = v4
	// line 69
	return
L_00ab:
	// line 63
	goto L_00bd
L_00b7:
	// line 61
	return
L_00bd:
	// line 63
	goto L_00f2
L_00f2:
	// line 71
	// line 77
	return
	// line 55
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.BindMainWindow.func1
// Source: internal/platform/window/window.go:71 (VA: 0x1405e3180, Size: 96 bytes)
func _BindMainWindow_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 71
	// line 72
	v1 := extractHWNDFromContext(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_002a
	}
	// line 73
	v2 := SetMainHandle(v1, arg2, arg3, arg4, arg5)
	_ = v2
L_002a:
	// line 75
	return
	// line 71
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.extractHWNDFromContext
// Source: internal/platform/window/window.go:79 (VA: 0x1405e0620, Size: 480 bytes)
func extractHWNDFromContext(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 79
	// line 80
	if arg0 == nil {
		goto L_0169
	}
	// line 83
	// line 3164
	// line 160
	// line 161
	if arg0 == nil {
		goto L_005b
	}
	// line 197
	// line 166
	// line 208
	// line 164
	// line 208
	// line 3164
	// line 165
	goto L_0061
L_005b:
L_0061:
	// line 87
	// line 1856
	// line 84
	if 0 != 22 {
		goto L_0094
	}
	// line 1651
	if 0 >= 22 {
		goto L_0079
	}
	// line 1652
	goto L_0080
L_0079:
	// line 85
L_0080:
	// line 1654
	// line 85
	if 0 == nil {
		goto L_008c
	}
	// line 88
	v1 := arg3.Elem(arg4)
	_ = v1
	goto L_0094
L_008c:
	// line 86
	return
L_0094:
	// line 87
	// line 1856
	// line 90
	if 0 != 25 {
		goto L_0161
	}
	// line 93
	var recv2 any
	v2 := recv2.FieldByName("HWND", 4)
	_ = v2
	// line 1669
	// line 94
	if 0 == nil {
		goto L_0159
	}
	// line 87
	// line 97
	// line 1856
	// line 98
	if 0 == 7 {
		goto L_00e6
	}
	if 4 > 1 {
		goto L_0140
	}
L_00e6:
	// line 87
	// line 2558
	// line 2563
	if 0 > 9 {
		goto L_0116
	}
	// line 98
	// line 2559
	if 0 != 7 {
		goto L_0100
	}
	// line 2560
	// line 99
	goto L_0136
L_0100:
	// line 2561
	if 0 != 8 {
		goto L_010b
	}
	// line 2562
	// line 99
	goto L_0136
L_010b:
	// line 2558
	// line 2563
	if 0 != 9 {
		goto L_0171
	}
	// line 2564
	// line 99
	goto L_0136
L_0116:
	// line 2565
	if 0 != 10 {
		goto L_0122
	}
	// line 2566
	// line 99
	goto L_0136
L_0122:
	// line 2567
	if 0 != 11 {
		goto L_012d
	}
	// line 2568
	// line 99
	goto L_0136
L_012d:
	// line 2569
	if 0 != 12 {
		goto L_0171
	}
	// line 2570
L_0136:
	// line 99
	return
L_0140:
	// line 100
	if 0 != 26 {
		goto L_0151
	}
	// line 101
	var recv3 any
	v3 := recv3.Pointer("HWND", 4)
	_ = v3
	return
L_0151:
	// line 103
	return
L_0159:
	// line 95
	return
L_0161:
	// line 91
	return
L_0169:
	// line 81
	return
L_0171:
	// line 2572
	// line 79
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.ShowStartupError
// Source: internal/platform/window/window.go:171 (VA: 0x1405e0800, Size: 224 bytes)
func ShowStartupError(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 171
	// line 172
	if arg3 == nil {
		goto L_008e
	}
	// line 173
	v1 := fmt.Fprintln(arg2, 1, arg5)
	_ = v1
	// line 175
L_008e:
	v2 := showStartupErrorPlatform(arg0, arg1, arg2, arg3, 1, arg5)
	_ = v2
	// line 176
	return
	// line 171
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/window.scaleDipToPx
// Source: internal/platform/window/window.go:231 (VA: 0x1405e08e0, Size: 224 bytes)
func scaleDipToPx(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 231
	if arg0 <= nil {
		goto L_00d3
	}
	// line 237
	// line 100
	// line 234
	// line 237
	// line 35
	// line 101
	// line 102
	// line 234
	if arg2 >= 1023 {
		goto L_0080
	}
	// line 104
	// line 106
	// line 105
	// line 237
	// line 105
	goto L_00be
L_0080:
	// line 108
	if arg2 >= 1075 {
		goto L_00bb
	}
	// line 114
	// line 35
	// line 115
	// line 116
	goto L_00be
L_00bb:
L_00be:
	// line 41
	// line 237
	// line 118
	// line 238
	if 4607182418800017408 > nil {
		goto L_00d2
	}
	// line 239
	return
L_00d2:
	// line 241
	return
L_00d3:
	// line 232
	return
}

// Symbol: as-auto-switcher/internal/platform/window.ResolveFramelessHitTest
// Source: internal/platform/window/window.go:259 (VA: 0x1405e09c0, Size: 800 bytes)
func ResolveFramelessHitTest(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 259
	// line 268
	// line 271
	// line 274
	// line 278
	// line 259
	// line 268
	// line 279
	if arg2 >= arg4 {
		goto L_020f
	}
	// line 280
	if arg3 >= arg5 {
		goto L_020f
	}
	// line 281
	if arg2 > arg0 {
		goto L_020f
	}
	if arg4 <= arg0 {
		goto L_020f
	}
	// line 282
	if arg3 > arg1 {
		goto L_020f
	}
	if arg5 <= arg1 {
		goto L_020f
	}
	// line 268
	// line 271
	// line 278
	// line 283
	v1 := scaleDipToPx(arg8, arg2, arg3, arg4, arg5)
	_ = v1
	// line 284
	v2 := scaleDipToPx(arg8, arg2, arg3, arg4, arg5)
	_ = v2
	// line 291
	// line 289
	// line 290
	// line 292
	// line 285
	// line 289
	// line 294
	// line 295
	// line 296
	// line 297
	// line 291
	// line 300
	if arg1 >= arg4 {
		goto L_0126
	}
	// line 294
	// line 300
	if arg0 < v1 {
		goto L_0133
	}
	goto L_012a
L_0126:
	// line 289
L_012a:
	// line 300
	if arg0 >= arg5 {
		goto L_0142
	}
	// line 296
	// line 300
	if arg1 >= arg3 {
		goto L_013e
	}
L_0133:
	// line 301
	return
L_013e:
	// line 291
	// line 300
	goto L_0144
L_0142:
	// line 291
L_0144:
	// line 302
	if arg1 >= arg4 {
		goto L_014d
	}
	// line 295
	// line 302
	if arg0 >= arg4 {
		goto L_0156
	}
L_014d:
	// line 290
	// line 302
	if arg0 < arg4 {
		goto L_0161
	}
	// line 296
	// line 302
	if arg1 >= arg3 {
		goto L_0161
	}
L_0156:
	// line 303
	return
L_0161:
	// line 292
	// line 304
	if arg1 < arg5 {
		goto L_016f
	}
	// line 294
	// line 304
	if arg0 < v1 {
		goto L_017c
	}
	// line 289
	// line 304
	goto L_0172
L_016f:
	// line 289
L_0172:
	// line 304
	if arg0 >= arg5 {
		goto L_018c
	}
	// line 297
	// line 304
	if arg1 < arg5 {
		goto L_0187
	}
L_017c:
	// line 305
	return
L_0187:
	// line 292
	// line 304
	goto L_018f
L_018c:
	// line 292
L_018f:
	// line 306
	if arg1 < arg5 {
		goto L_01a0
	}
	// line 295
	// line 306
	if arg0 >= arg4 {
		goto L_01aa
	}
	// line 290
	// line 306
	goto L_01a3
L_01a0:
	// line 290
L_01a3:
	// line 306
	if arg0 < arg4 {
		goto L_01ba
	}
	// line 297
	// line 306
	if arg1 < arg5 {
		goto L_01b5
	}
L_01aa:
	// line 307
	return
L_01b5:
	// line 289
	// line 306
	goto L_01bd
L_01ba:
	// line 289
L_01bd:
	// line 306
	if arg0 < arg5 {
		goto L_0204
	}
	// line 290
	// line 306
	if arg0 >= arg4 {
		goto L_01f9
	}
	// line 291
	// line 306
	if arg1 < arg4 {
		goto L_01ee
	}
	// line 292
	// line 306
	if arg1 >= arg5 {
		goto L_01e3
	}
	// line 324
	// line 325
	// line 324
	// line 325
	// line 322
	// line 319
	goto L_020f
L_01e3:
	// line 315
	return
L_01ee:
	// line 313
	return
L_01f9:
	// line 311
	return
L_0204:
	// line 309
	return
L_020f:
	// line 319
	// line 320
	// line 321
	// line 322
	// line 324
	// line 325
	// line 326
	// line 327
	// line 328
	return
	// line 332
	return
	// line 259
	goto L_0000
	return
}
