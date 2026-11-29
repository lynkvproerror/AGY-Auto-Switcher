// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/close_popup.go).
package ui

import (
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// escAwareButton size=160 bytes
type escAwareButton struct {
	widget.Button        // +0x0
	onEscape      func() // +0x98
}

// closeOverlayLayout size=32 bytes
type closeOverlayLayout struct {
	scrim v2.CanvasObject // +0x0
	card  v2.CanvasObject // +0x10
}

// cardInsetLayout size=8 bytes
type cardInsetLayout struct {
	padX float32 // +0x0
	padY float32 // +0x4
}

// tappableScrim size=72 bytes
type tappableScrim struct {
	widget.BaseWidget                   // +0x0
	bg                *canvas.Rectangle // +0x38
	onTap             func()            // +0x40
}

// tappableCard size=80 bytes
type tappableCard struct {
	widget.BaseWidget                   // +0x0
	bg                *canvas.Rectangle // +0x38
	content           v2.CanvasObject   // +0x40
}

// closeActionOverlay size=232 bytes
type closeActionOverlay struct {
	widget.BaseWidget                     // +0x0
	canvas            v2.Canvas           // +0x38
	palette           shared.ThemePalette // +0x48
	scrim             *tappableScrim      // +0x88
	card              *tappableCard       // +0x90
	titleText         *canvas.Text        // +0x98
	divider           *canvas.Rectangle   // +0xa0
	dismissXBtn       *escAwareButton     // +0xa8
	minimizeTrayBtn   *escAwareButton     // +0xb0
	exitBtn           *escAwareButton     // +0xb8
	onMinimizeTray    func()              // +0xc0
	onExit            func()              // +0xc8
	onDismiss         func()              // +0xd0
	prevOnTypedKey    func(*v2.KeyEvent)  // +0xd8
	dismissed         atomic.Bool         // +0xe0
}

// Symbol: as-auto-switcher/ui.(*escAwareButton).TypedKey
// Source: ui/close_popup.go:38 (VA: 0x140a7f080, Size: 160 bytes)
// Recovered signature: func(*v2.KeyEvent)
func (r *escAwareButton) TypedKey(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 38
	// line 39
	if arg1 == nil {
		goto L_0044
	}
	if r.onEscape == nil {
		goto L_0044
	}
	// line 40
	// line 41
	return
L_0044:
	// line 43
	// line 224
	// line 225
	v1 := arg3.Tapped(arg4, arg5)
	_ = v1
	// line 44
	return
	// line 38
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*tappableScrim).CreateRenderer
// Source: ui/close_popup.go:68 (VA: 0x140a7f120, Size: 224 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *tappableScrim) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 68
	// line 69
	// line 204
	// line 20
	goto L_008b
L_008b:
	// line 69
	return
	// line 68
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*tappableScrim).Tapped
// Source: ui/close_popup.go:72 (VA: 0x140a7f200, Size: 64 bytes)
// Recovered signature: func(*v2.PointEvent)
func (r *tappableScrim) Tapped(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 72
	// line 73
	if r.onTap == nil {
		goto L_0018
	}
	// line 74
L_0018:
	// line 76
	return
	// line 72
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*tappableScrim).TappedSecondary
// Source: ui/close_popup.go:78 (VA: 0x140a7f240, Size: 64 bytes)
// Recovered signature: func(*v2.PointEvent)
func (r *tappableScrim) TappedSecondary(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 78
	// line 79
	if r.onTap == nil {
		goto L_0018
	}
	// line 80
L_0018:
	// line 82
	return
	// line 78
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*tappableCard).CreateRenderer
// Source: ui/close_popup.go:111 (VA: 0x140a7f280, Size: 608 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *tappableCard) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 111
	// line 113
	// line 112
	// line 12
	goto L_00cb
L_00cb:
	// line 113
	goto L_0133
L_0133:
	// line 12
	goto L_01ad
L_01ad:
	// line 204
	// line 20
	goto L_0224
L_0224:
	// line 113
	return
	// line 111
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*tappableCard).SetPalette
// Source: ui/close_popup.go:116 (VA: 0x140a7f4e0, Size: 224 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *tappableCard) SetPalette(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 116
	// line 120
	// line 117
	// line 118
	// line 119
	// line 76
	v1 := canvas.Refresh(r.bg, r, arg3, arg5)
	_ = v1
	// line 120
	return
	// line 116
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*tappableCard).Tapped
// Source: ui/close_popup.go:122 (VA: 0x140a7f5c0, Size: 32 bytes)
// Recovered signature: func(*v2.PointEvent)
func (r *tappableCard) Tapped(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 122
	return
}

// Symbol: as-auto-switcher/ui.(*tappableCard).TappedSecondary
// Source: ui/close_popup.go:123 (VA: 0x140a7f5e0, Size: 32 bytes)
// Recovered signature: func(*v2.PointEvent)
func (r *tappableCard) TappedSecondary(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 123
	return
}

// Symbol: as-auto-switcher/ui.(*cardInsetLayout).MinSize
// Source: ui/close_popup.go:132 (VA: 0x140a7f600, Size: 288 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *cardInsetLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 132
	// line 134
	goto L_002b
L_0024:
L_002b:
	if arg2 <= nil {
		goto L_00ca
	}
	// line 135
	// line 134
	// line 135
	// line 145
	// line 134
	// line 135
	goto L_0024
	// line 136
	// line 137
	// line 140
	// line 145
	// line 134
	goto L_0024
L_00ca:
	// line 145
	return
	// line 132
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*cardInsetLayout).Layout
// Source: ui/close_popup.go:148 (VA: 0x140a7f720, Size: 320 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *cardInsetLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 148
	// line 149
	// line 150
	// line 153
	// line 154
	// line 149
	// line 153
	// line 157
	// line 153
	// line 159
	goto L_006a
L_0063:
L_006a:
	if arg2 <= nil {
		goto L_00db
	}
	// line 160
	// line 159
	// line 161
	// line 162
	// line 159
	// line 162
	// line 161
	// line 162
	goto L_0063
L_00db:
	// line 165
	return
	// line 148
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.newCloseActionOverlay
// Source: ui/close_popup.go:194 (VA: 0x140a7f860, Size: 3296 bytes)
func newCloseActionOverlay(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 194
	// line 26
	// line 200
	v1 := new(struct{})
	_ = v1
	// line 201
	// line 202
	// line 201
	// line 202
	// line 203
	// line 204
	// line 205
	// line 201
	// line 203
	// line 204
	// line 205
	// line 202
	// line 201
	// line 202
	// line 201
	// line 202
	// line 203
	// line 204
	// line 205
	// line 208
	goto L_01a1
L_01a1:
	// line 94
	v2 := new(struct{})
	_ = v2
	// line 95
	// line 60
	// line 61
	// line 62
	// line 61
	goto L_0224
	// line 62
L_0224:
	// line 61
	// line 62
	// line 64
	// line 153
	// line 26
	// line 30
	// line 210
	goto L_0282
L_0282:
	// line 212
	// line 83
	v3 := theme.TextSize(arg2)
	_ = v3
	// line 80
	v4 := new(struct{})
	_ = v4
	// line 81
	// line 212
	// line 81
	// line 82
	// line 81
	goto L_033a
	// line 212
	// line 81
	// line 82
	// line 212
L_033a:
	// line 81
	// line 82
	// line 83
	// line 212
	// line 213
	// line 214
	// line 30
	v5 := new(struct{})
	_ = v5
	goto L_03b7
L_03b7:
	// line 31
	// line 32
	// line 33
	// line 34
	// line 153
	// line 26
	// line 30
	// line 216
	goto L_0444
L_0444:
	// line 217
	// line 77
	// line 21
	// line 77
	// line 12
	goto L_0530
L_0530:
	// line 219
	v6 := container.NewBorder()
	_ = v6
	// line 221
	// line 94
	v7 := new(struct{})
	_ = v7
	// line 95
	// line 221
	// line 95
	goto L_0649
	// line 221
	// line 95
	// line 221
L_0649:
	// line 95
	// line 221
	// line 222
	// line 53
	// line 225
	// line 227
	goto L_06c3
L_06c3:
	// line 30
	v8 := new(struct{})
	_ = v8
	// line 31
	// line 33
	// line 30
	goto L_0728
	// line 31
	// line 33
L_0728:
	// line 30
	// line 31
	// line 32
	// line 33
	// line 34
	// line 153
	// line 26
	// line 30
	// line 224
	goto L_079e
L_079e:
	// line 237
	// line 239
	goto L_0805
L_0805:
	// line 30
	v9 := new(struct{})
	_ = v9
	// line 31
	// line 33
	// line 30
	goto L_086a
	// line 31
	// line 33
L_086a:
	// line 30
	// line 31
	// line 32
	// line 33
	// line 34
	// line 153
	// line 26
	// line 30
	// line 236
	goto L_08e0
L_08e0:
	// line 248
	// line 94
	v10 := new(struct{})
	_ = v10
	// line 95
	goto L_0935
L_0935:
	// line 94
	// line 95
	// line 249
	// line 53
	// line 251
	// line 252
	goto L_0993
L_0993:
	// line 253
	// line 254
	// line 253
	goto L_09d8
	// line 254
L_09d8:
	// line 253
	// line 254
	// line 255
	// line 256
	// line 251
	// line 256
	// line 123
	// line 12
	goto L_0a96
L_0a96:
	// line 258
	// line 98
	// line 94
	v11 := new(struct{})
	_ = v11
	// line 95
	goto L_0b33
L_0b33:
	// line 94
	// line 95
	// line 99
	// line 100
	// line 101
	// line 103
	// line 104
	// line 105
	// line 104
	goto L_0bd9
	// line 105
L_0bd9:
	// line 104
	// line 105
	// line 107
	// line 153
	// line 26
	// line 30
	// line 258
	goto L_0c42
L_0c42:
	// line 260
	// line 153
	// line 26
	// line 30
	// line 261
	return
	// line 194
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.newCloseActionOverlay.func1
// Source: ui/close_popup.go:208 (VA: 0x140a9dac0, Size: 64 bytes)
func _newCloseActionOverlay_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 208
	v1 := arg1.Dismiss(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.newCloseActionOverlay.func2
// Source: ui/close_popup.go:227 (VA: 0x140a9da80, Size: 64 bytes)
func _newCloseActionOverlay_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 227
	// line 228
	v1 := arg1.Dismiss(arg2, arg3, arg4, arg5)
	_ = v1
	// line 229
	// line 230
	// line 232
	return
	// line 227
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.newCloseActionOverlay.func3
// Source: ui/close_popup.go:239 (VA: 0x140a9da40, Size: 64 bytes)
func _newCloseActionOverlay_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 239
	// line 240
	v1 := arg1.Dismiss(arg2, arg3, arg4, arg5)
	_ = v1
	// line 241
	// line 242
	// line 244
	return
	// line 239
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*closeActionOverlay).CreateRenderer
// Source: ui/close_popup.go:264 (VA: 0x140a80540, Size: 544 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *closeActionOverlay) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 264
	// line 266
	// line 265
	// line 12
	goto L_013f
L_013f:
	// line 204
	// line 20
	goto L_01cb
L_01cb:
	// line 266
	return
	// line 264
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*closeActionOverlay).Show
// Source: ui/close_popup.go:269 (VA: 0x140a80760, Size: 320 bytes)
// Recovered signature: func()
func (r *closeActionOverlay) Show(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 269
	// line 270
	if r == nil {
		goto L_011a
	}
	if r.canvas == 0 {
		goto L_011a
	}
	// line 19
	// line 270
	if r.dismissed != nil {
		goto L_011a
	}
	// line 273
	goto L_006f
L_006f:
	// line 274
	goto L_00b3
L_00b3:
	// line 283
	// line 284
	// line 285
	return
L_011a:
	// line 271
	return
	// line 269
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*closeActionOverlay).Show.func1
// Source: ui/close_popup.go:274 (VA: 0x140a9db00, Size: 128 bytes)
func _closeActionOverlay_Show_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 274
	// line 275
	if arg0 == nil {
		goto L_003f
	}
	// line 276
	v1 := arg3.Dismiss(arg4, arg5)
	_ = v1
	// line 277
	return
L_003f:
	// line 279
	// line 280
	// line 282
	return
	// line 274
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*closeActionOverlay).Dismiss
// Source: ui/close_popup.go:287 (VA: 0x140a808a0, Size: 352 bytes)
// Recovered signature: func()
func (r *closeActionOverlay) Dismiss(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 287
	// line 288
	if r == nil {
		goto L_0128
	}
	// line 29
	// line 288
	if 1 == nil {
		goto L_0128
	}
	// line 291
	if r.canvas == nil {
		goto L_010f
	}
	// line 288
	// line 291
	// line 292
	// line 293
	// line 294
	// line 295
	if r.prevOnTypedKey == r {
		goto L_00f9
	}
	goto L_00bf
L_00bf:
	if r.prevOnTypedKey == r.dismissXBtn {
		goto L_00f9
	}
	if r.prevOnTypedKey == r.minimizeTrayBtn {
		goto L_00f9
	}
	if r.prevOnTypedKey != r.exitBtn {
		goto L_010f
	}
L_00f9:
	// line 296
	// line 299
L_010f:
	if r.onDismiss == nil {
		goto L_0122
	}
	// line 300
L_0122:
	// line 302
	return
L_0128:
	// line 289
	return
	// line 287
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*closeActionOverlay).ApplyTheme
// Source: ui/close_popup.go:304 (VA: 0x140a80a00, Size: 640 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *closeActionOverlay) ApplyTheme(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 304
	// line 305
	if r == nil {
		goto L_024b
	}
	// line 308
	// line 309
	// line 308
	// line 309
	if r.card == nil {
		goto L_015a
	}
	// line 310
	// line 117
	// line 118
	// line 119
	// line 76
	v1 := canvas.Refresh(r.card, arg3, arg5)
	_ = v1
	// line 312
L_015a:
	if r.titleText == 0 {
		goto L_01cd
	}
	// line 313
	// line 314
	// line 75
	v2 := canvas.Refresh(r.titleText, r, arg3, arg5)
	_ = v2
	// line 316
L_01cd:
	if r.divider == 0 {
		goto L_023d
	}
	// line 317
	// line 318
	// line 76
	v3 := canvas.Refresh(r.divider, r, arg3, arg5)
	_ = v3
	// line 320
L_023d:
	v4 := r.Refresh(arg3, arg5)
	_ = v4
	// line 321
	return
L_024b:
	// line 306
	return
	// line 304
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*closeActionOverlay).SetLanguage
// Source: ui/close_popup.go:323 (VA: 0x140a80c80, Size: 352 bytes)
// Recovered signature: func(any)
func (r *closeActionOverlay) SetLanguage(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 323
	// line 324
	if r == nil {
		goto L_0125
	}
	// line 327
	if r.titleText == nil {
		goto L_007b
	}
	// line 328
	// line 329
	// line 75
	v1 := canvas.Refresh(r, r.titleText, arg3, arg5)
	_ = v1
	// line 331
L_007b:
	if r.minimizeTrayBtn == nil {
		goto L_00cd
	}
	// line 332
	// line 195
	// line 197
	v2 := r.minimizeTrayBtn.Refresh(arg3, arg5)
	_ = v2
	// line 334
L_00cd:
	if r.exitBtn == nil {
		goto L_011a
	}
	// line 335
	// line 195
	// line 197
	v3 := r.exitBtn.Refresh(arg3, arg5)
	_ = v3
	// line 337
L_011a:
	v4 := r.Refresh(r.exitBtn, arg3, arg5)
	_ = v4
	// line 338
	return
L_0125:
	// line 325
	return
	// line 323
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*closeActionOverlay).FocusGained
// Source: ui/close_popup.go:340 (VA: 0x140a80de0, Size: 32 bytes)
// Recovered signature: func()
func (r *closeActionOverlay) FocusGained(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 340
	return
}

// Symbol: as-auto-switcher/ui.(*closeActionOverlay).FocusLost
// Source: ui/close_popup.go:341 (VA: 0x140a80e00, Size: 32 bytes)
// Recovered signature: func()
func (r *closeActionOverlay) FocusLost(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 341
	return
}

// Symbol: as-auto-switcher/ui.(*closeActionOverlay).TypedRune
// Source: ui/close_popup.go:342 (VA: 0x140a80e20, Size: 32 bytes)
// Recovered signature: func(int32)
func (r *closeActionOverlay) TypedRune(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 342
	return
}

// Symbol: as-auto-switcher/ui.(*closeActionOverlay).TypedKey
// Source: ui/close_popup.go:344 (VA: 0x140a80e40, Size: 96 bytes)
// Recovered signature: func(*v2.KeyEvent)
func (r *closeActionOverlay) TypedKey(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 344
	// line 345
	if arg1 == nil {
		goto L_0032
	}
	// line 346
	v1 := r.Dismiss(arg1, arg3, arg4, arg5)
	_ = v1
L_0032:
	// line 348
	return
	// line 344
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*closeOverlayLayout).MinSize
// Source: ui/close_popup.go:357 (VA: 0x140a80ea0, Size: 128 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *closeOverlayLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 357
	// line 358
	if r.card == nil {
		goto L_0028
	}
	// line 359
	return
L_0028:
	// line 361
	return
	// line 357
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*closeOverlayLayout).Layout
// Source: ui/close_popup.go:364 (VA: 0x140a80f20, Size: 480 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *closeOverlayLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 364
	// line 365
	if r.scrim == nil {
		goto L_006a
	}
	// line 366
	// line 367
	// line 369
	// line 371
	// line 380
L_006a:
	// line 369
	if r.card == nil {
		goto L_0177
	}
	// line 371
	// line 372
	if r.card <= nil {
		goto L_00a2
	}
	if r.card > nil {
		goto L_00aa
	}
L_00a2:
L_00aa:
	// line 375
	// line 369
	// line 375
	// line 376
	if r.card <= nil {
		goto L_00da
	}
	if r.card >= nil {
		goto L_00e0
	}
	if r.card >= nil {
		goto L_00e0
	}
	goto L_00dd
L_00da:
L_00dd:
	// line 379
L_00e0:
	// line 380
	if r.card <= nil {
		goto L_0102
	}
	if r.card > nil {
		goto L_0108
	}
	goto L_0105
L_0102:
	// line 384
L_0105:
	// line 383
L_0108:
	// line 384
	// line 385
	if r.card <= nil {
		goto L_012e
	}
L_012e:
	// line 383
	// line 379
	// line 388
	if r.card <= nil {
		goto L_0142
	}
L_0142:
	// line 391
	// line 392
L_0177:
	// line 394
	return
	// line 364
	goto L_0000
	return
}
