// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/quote_strip.go).
package ui

import (
	"as-auto-switcher/the_life"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"math/rand"
	"strings"
	"sync"
	"time"
)

// bottomStackLayout size=0 bytes
type bottomStackLayout struct {
}

// marqueeStageLayout size=8 bytes
type marqueeStageLayout struct {
	strip *QuoteMarqueeStrip // +0x0
}

// QuoteMarqueeStrip size=248 bytes
type QuoteMarqueeStrip struct {
	widget.BaseWidget                 // +0x0
	mu                sync.Mutex      // +0x38
	locale            string          // +0x40
	themeName         string          // +0x50
	quotes            []string        // +0x60
	active            *marqueeSegment // +0x78
	lastQuoteIdx      int             // +0x80
	lastColorIdx      int             // +0x88
	rng               *rand.Rand      // +0x90
	speedPxPerSec     float32         // +0x98
	tickInterval      time.Duration   // +0xa0
	viewportWidth     float32         // +0xa8
	cachedTextHeight  float32         // +0xac
	cachedHeightValid bool            // +0xb0
	measureHeightFn   func() float32  // +0xb8
	pauseMask         atomic.Uint32   // +0xc0
	started           atomic.Bool     // +0xc4
	stopped           atomic.Bool     // +0xc8
	tickInFlight      atomic.Bool     // +0xcc
	stopCh            chan struct{}   // +0xd0
	stopOnce          sync.Once       // +0xd8
	stage             *v2.Container   // +0xe8
	clip              *container.Clip // +0xf0
}

// Symbol: as-auto-switcher/ui.ResolveQuoteColor
// Source: ui/quote_strip.go:64 (VA: 0x140a81ac0, Size: 384 bytes)
func ResolveQuoteColor(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 64
	// line 67
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.EqualFold(v1, "light", 5, arg4, arg5)
	_ = v2
	// line 66
	// line 67
	// line 66
	// line 67
	// line 66
	// line 67
	if v2 == nil {
		goto L_00f6
	}
	// line 68
	if 0 >= 20 {
		goto L_014d
	}
	return
L_00f6:
	// line 70
	return
L_014d:
	// line 68
	// line 64
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.NewQuoteMarqueeStrip
// Source: ui/quote_strip.go:127 (VA: 0x140a81c40, Size: 1152 bytes)
func NewQuoteMarqueeStrip(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 127
	// line 182
	// line 133
	v1 := time.Now(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 189
	// line 182
	// line 183
	// line 1461
	// line 177
	// line 1461
	// line 52
	// line 56
	v2 := new(struct{})
	_ = v2
	// line 57
	v3 := v2.Seed(arg2, arg3, arg4, arg5)
	_ = v3
	// line 79
	goto L_00a9
L_00a9:
	goto L_00e3
L_00e3:
	// line 80
	goto L_0125
L_0125:
	// line 137
	// line 128
	v4 := new(struct{})
	_ = v4
	// line 129
	// line 130
	// line 133
	// line 129
	goto L_01a5
	// line 130
	// line 133
L_01a5:
	// line 129
	// line 130
	// line 131
	// line 132
	// line 133
	// line 134
	// line 135
	// line 136
	// line 137
	goto L_0212
L_0212:
	// line 128
	// line 137
	// line 139
	v5 := the_life.QuotesForLocale(arg0, arg1, arg3, 48)
	_ = v5
	// line 140
	goto L_0283
L_0283:
	// line 12
	goto L_02cf
L_02cf:
	// line 140
	goto L_030c
L_030c:
	// line 12
	// line 140
	// line 24
	// line 141
	// line 24
	goto L_036f
	// line 141
	// line 24
	// line 141
L_036f:
	// line 24
	// line 141
	// line 144
	// line 153
	// line 26
	// line 30
	// line 146
	// line 46
	// line 63
	if 1 != nil {
		goto L_03d4
	}
	// line 70
	// line 147
L_03d4:
	v6 := v4.spawnNextQuoteLocked(1, arg3)
	_ = v6
	// line 148
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_040a
	}
	// line 198
	// line 153
L_040a:
	// line 150
	// line 153
	// line 26
	// line 30
	// line 151
	return
	// line 127
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).CreateRenderer
// Source: ui/quote_strip.go:155 (VA: 0x140a820c0, Size: 256 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *QuoteMarqueeStrip) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 155
	// line 156
	// line 26
	// line 30
	// line 157
	// line 204
	// line 20
	goto L_00c1
L_00c1:
	// line 157
	return
	// line 155
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).MinSize
// Source: ui/quote_strip.go:161 (VA: 0x140a821c0, Size: 96 bytes)
// Recovered signature: func() v2.Size
func (r *QuoteMarqueeStrip) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 161
	// line 162
	// line 26
	// line 30
	// line 163
	return
	// line 161
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.measureQuoteTextWidth
// Source: ui/quote_strip.go:166 (VA: 0x140a82220, Size: 224 bytes)
func measureQuoteTextWidth(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 166
	// line 167
	if arg1 == nil {
		goto L_00ab
	}
	// line 170
	v1 := fyne.CurrentApp(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_007c
	}
	// line 171
	v2 := fyne.MeasureText(arg0, arg1)
	_ = v2
L_007c:
	// line 175
	return
	// line 172
	return
L_00ab:
	// line 168
	return
	// line 166
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.measureQuoteTextHeight
// Source: ui/quote_strip.go:178 (VA: 0x140a82300, Size: 128 bytes)
func measureQuoteTextHeight(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 178
	// line 179
	v1 := fyne.CurrentApp(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_005a
	}
	// line 180
	v2 := fyne.MeasureText("Ag", 2)
	_ = v2
L_005a:
	// line 184
	return
	// line 181
	return
	// line 178
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).ensureCachedTextHeightLocked
// Source: ui/quote_strip.go:187 (VA: 0x140a82380, Size: 128 bytes)
// Recovered signature: func() float32
func (r *QuoteMarqueeStrip) ensureCachedTextHeightLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 187
	// line 188
	if r.cachedHeightValid == 0 {
		goto L_0025
	}
	if r.cachedHeightValid <= 0 {
		goto L_0025
	}
	// line 189
	return
L_0025:
	// line 188
	// line 191
	// line 192
	if r.measureHeightFn != nil {
		goto L_003d
	}
L_003d:
	// line 195
	// line 196
	if r.measureHeightFn < nil {
		goto L_0052
	}
L_0052:
	// line 199
	// line 200
	r.cachedHeightValid = 1
	// line 201
	return
	// line 187
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).pickNextQuoteIndexLocked
// Source: ui/quote_strip.go:204 (VA: 0x140a82400, Size: 224 bytes)
// Recovered signature: func() int
func (r *QuoteMarqueeStrip) pickNextQuoteIndexLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 204
	// line 205
	// line 206
	// line 209
	// line 206
	// line 205
	// line 213
	v1 := r.rng.Intn(arg2, arg3, arg4, arg5)
	_ = v1
	// line 214
	if r.lastQuoteIdx != v1 {
		goto L_0084
	}
	// line 213
	// line 215
	v2 := r.rng.Intn(r, arg3, arg4, arg5)
	_ = v2
	// line 217
L_0084:
	// line 218
	return
	// line 210
	// line 211
	return
	// line 207
	return
	// line 204
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).pickNextColorIndexLocked
// Source: ui/quote_strip.go:221 (VA: 0x140a824e0, Size: 192 bytes)
// Recovered signature: func() int
func (r *QuoteMarqueeStrip) pickNextColorIndexLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 221
	// line 224
	// line 223
	v1 := r.rng.Intn(20, arg2, arg3, arg4, arg5)
	_ = v1
	// line 224
	if r.lastColorIdx != v1 {
		goto L_0097
	}
	// line 223
	// line 225
	v2 := r.rng.Intn(19, r, arg3, arg4, arg5)
	_ = v2
	// line 227
L_0097:
	r.lastColorIdx = -3689348814741910323
	// line 228
	return
	// line 221
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).clearActiveQuoteLocked
// Source: ui/quote_strip.go:238 (VA: 0x140a825a0, Size: 192 bytes)
// Recovered signature: func()
func (r *QuoteMarqueeStrip) clearActiveQuoteLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 238
	// line 239
	if r.active == nil {
		goto L_0041
	}
	// line 240
	// line 35
	// line 24
	// line 37
	v1 := canvas.repaint(r, r.active, arg3, arg4, arg5)
	_ = v1
	// line 242
L_0041:
	r.active = 0
	// line 243
	// line 244
	return
	// line 238
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).spawnNextQuoteLocked
// Source: ui/quote_strip.go:246 (VA: 0x140a82660, Size: 896 bytes)
// Recovered signature: func(float32)
func (r *QuoteMarqueeStrip) spawnNextQuoteLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 246
	// line 247
	// line 251
	v1 := r.pickNextQuoteIndexLocked(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 252
	v2 := r.pickNextColorIndexLocked(arg2, arg3, arg4, arg5)
	_ = v2
	// line 253
	if v1 >= nil {
		goto L_034b
	}
	// line 252
	// line 253
	// line 254
	v3 := ResolveQuoteColor(v2, r.themeName, arg3, arg5)
	_ = v3
	// line 255
	v4 := measureQuoteTextWidth(arg3, arg5)
	_ = v4
	// line 257
	if r.active == nil {
		goto L_01a1
	}
	// line 258
	// line 259
	// line 260
	// line 261
	// line 262
	goto L_0119
L_0119:
	// line 263
	// line 264
	// line 265
	// line 58
	// line 266
	return
L_01a1:
	// line 269
	// line 83
	v5 := theme.TextSize(arg5)
	_ = v5
	// line 80
	v6 := new(struct{})
	_ = v6
	// line 81
	// line 82
	// line 81
	goto L_0227
	// line 82
L_0227:
	// line 80
	// line 81
	// line 82
	// line 270
	// line 271
	// line 272
	// line 273
	// line 274
	// line 275
	// line 276
	// line 271
	// line 276
	goto L_02b5
	// line 271
	// line 276
	// line 271
L_02b5:
	// line 276
	// line 271
	r.active = 32
	// line 278
	goto L_02fa
L_02fa:
	// line 279
	return
	// line 248
	var recv7 any
	v7 := recv7.clearActiveQuoteLocked(16, r.stage, v6, r.active, arg5)
	_ = v7
	// line 249
	return
L_034b:
	// line 253
	// line 246
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).recycleIfExitedLocked
// Source: ui/quote_strip.go:281 (VA: 0x140a829e0, Size: 96 bytes)
// Recovered signature: func()
func (r *QuoteMarqueeStrip) recycleIfExitedLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 281
	// line 282
	if r.active == nil {
		goto L_0045
	}
	if r.active < nil {
		goto L_0045
	}
	// line 232
	if r.active > nil {
		goto L_003e
	}
L_003e:
	// line 283
	v1 := r.spawnNextQuoteLocked(arg1, r.active, arg3, arg4, arg5)
	_ = v1
L_0045:
	// line 285
	return
	// line 281
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).Step
// Source: ui/quote_strip.go:288 (VA: 0x140a82a40, Size: 416 bytes)
// Recovered signature: func(time.Duration)
func (r *QuoteMarqueeStrip) Step(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 288
	// line 289
	if r == nil {
		goto L_0030
	}
	if arg1 > nil {
		goto L_0023
	}
	goto L_0035
L_0023:
	// line 19
	// line 289
	goto L_0035
L_0030:
L_0035:
	if 1 != nil {
		goto L_0044
	}
	if r.pauseMask == nil {
		goto L_004a
	}
L_0044:
	// line 290
	return
L_004a:
	// line 289
	// line 293
	// line 46
	// line 289
	// line 63
	// line 289
	// line 70
	// line 198
	// line 294
	// line 1091
	// line 294
	// line 295
	// line 65
	// line 194
	// line 195
	// line 198
	// line 296
	return
	// line 298
	if r.active == nil {
		goto L_0127
	}
	// line 301
	// line 1091
	// line 289
	// line 1091
	// line 1092
	// line 1093
	// line 301
	// line 302
	v1 := r.recycleIfExitedLocked(-1, r.active, arg5)
	_ = v1
	goto L_0137
L_0127:
	// line 299
	v2 := r.spawnNextQuoteLocked(-1, r.active, arg5)
	_ = v2
L_0137:
	// line 304
	// line 65
	// line 194
	// line 195
	if r.active == nil {
		goto L_0156
	}
	// line 198
L_0156:
	// line 306
	v3 := fyne.CurrentApp(r.pauseMask, -1, r, r.active, arg5)
	_ = v3
	if v3 == nil {
		goto L_0176
	}
	// line 307
	v4 := r.stage.Refresh(r, r.active, arg5)
	_ = v4
L_0176:
	// line 309
	return
	// line 288
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).Start
// Source: ui/quote_strip.go:312 (VA: 0x140a82be0, Size: 192 bytes)
// Recovered signature: func()
func (r *QuoteMarqueeStrip) Start(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 312
	// line 313
	if r == nil {
		goto L_0094
	}
	// line 19
	// line 313
	if r.stopped != nil {
		goto L_0094
	}
	// line 29
	// line 316
	if 1 == nil {
		goto L_008e
	}
	// line 313
	// line 319
	goto L_007f
L_007f:
	// line 351
	return
L_008e:
	// line 317
	return
L_0094:
	// line 314
	return
	// line 312
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).Start.func1
// Source: ui/quote_strip.go:319 (VA: 0x140a9dc00, Size: 608 bytes)
func _QuoteMarqueeStrip_Start_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 319
	// line 320
	v1 := time.NewTicker(arg1, arg3, arg4, arg5)
	_ = v1
	// line 321
	// line 322
	v2 := time.Now(v1, _QuoteMarqueeStrip_Start_func1_deferwrap1, arg3, arg4, arg5)
	_ = v2
L_0074:
	// line 325
	// line 327
	// line 324
	// line 325
	// line 327
	// line 324
	// line 327
	if v2 != nil {
		goto L_0211
	}
	// line 19
	// line 328
	// line 147
	// line 331
	// line 332
	v3 := time.Now(2, 1)
	_ = v3
	// line 333
	goto L_0074
	// line 335
	v4 := time.Now(v3, 2, 1)
	_ = v4
	// line 336
	v5 := v4.Sub(v2, _QuoteMarqueeStrip_Start_func1_deferwrap1)
	_ = v5
	// line 29
	// line 338
	// line 341
	// line 29
	// line 338
	if 0 != nil {
		goto L_0185
	}
	// line 324
	// line 342
	goto L_0074
L_0185:
	// line 341
	// line 344
	goto L_01cd
L_01cd:
	v6 := fyne.Do(24, v2, _QuoteMarqueeStrip_Start_func1_deferwrap1)
	_ = v6
	// line 324
	// line 327
	goto L_0074
	// line 329
	return
L_0211:
	// line 326
	return
	return
	// line 319
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).Start.func1.deferwrap1
// Source: ui/quote_strip.go:321 (VA: 0x140a9df00, Size: 64 bytes)
func _QuoteMarqueeStrip_Start_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 321
	// line 54
	// line 60
	v1 := time.stopTimer(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 321
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).Start.func1.1
// Source: ui/quote_strip.go:344 (VA: 0x140a9de60, Size: 128 bytes)
func _QuoteMarqueeStrip_Start_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 344
	// line 345
	// line 344
	// line 345
	// line 346
	v1 := _QuoteMarqueeStrip_Start_func1_1_deferwrap1.Step(arg3, arg4, arg5)
	_ = v1
	// line 347
	return
	return
	// line 344
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).Start.func1.1.deferwrap1
// Source: ui/quote_strip.go:345 (VA: 0x140a9dee0, Size: 32 bytes)
func _QuoteMarqueeStrip_Start_func1_1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 345
	// line 22
	// line 345
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).SetPauseReason
// Source: ui/quote_strip.go:355 (VA: 0x140a82ca0, Size: 96 bytes)
// Recovered signature: func(QuotePauseReason, bool)
func (r *QuoteMarqueeStrip) SetPauseReason(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 355
	if r == nil {
		goto L_000f
	}
	if arg1 == nil {
		goto L_000f
	}
	// line 365
	// line 359
	goto L_0013
L_000f:
	// line 356
	return
	// line 147
L_0013:
	// line 360
	// line 147
	// line 355
	// line 362
	if arg2 == nil {
		goto L_0024
	}
	// line 363
	goto L_0030
L_0024:
	// line 365
	// line 367
L_0030:
	// line 355
	// line 157
	// line 367
	// line 368
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).PauseMask
// Source: ui/quote_strip.go:375 (VA: 0x140a82d00, Size: 32 bytes)
// Recovered signature: func() uint32
func (r *QuoteMarqueeStrip) PauseMask(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 375
	if r == nil {
		goto L_000c
	}
	// line 147
	// line 378
	return
L_000c:
	// line 376
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).Pause
// Source: ui/quote_strip.go:383 (VA: 0x140a82d20, Size: 64 bytes)
// Recovered signature: func()
func (r *QuoteMarqueeStrip) Pause(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 383
	// line 355
	if r != nil {
		goto L_0007
	}
L_0006:
	// line 384
	return
L_0007:
	// line 360
	// line 147
	// line 363
	// line 367
	if r.pauseMask != r.pauseMask {
		goto L_001e
	}
	goto L_0031
L_001e:
	// line 355
	// line 157
	// line 147
L_0031:
	// line 367
	if 1 == nil {
		goto L_0007
	}
	goto L_0006
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).Resume
// Source: ui/quote_strip.go:388 (VA: 0x140a82d60, Size: 96 bytes)
// Recovered signature: func()
func (r *QuoteMarqueeStrip) Resume(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 388
	if r == nil {
		goto L_0012
	}
	// line 19
	// line 388
	if r.stopped != nil {
		goto L_0012
	}
	// line 391
	// line 359
	goto L_0013
L_0012:
	// line 389
	return
L_0013:
	// line 360
	// line 147
	// line 365
	// line 367
	if r.pauseMask != r.pauseMask {
		goto L_002b
	}
	goto L_0040
L_002b:
	// line 388
	// line 157
	// line 147
L_0040:
	// line 367
	if 1 == nil {
		goto L_0013
	}
	// line 392
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).Stop
// Source: ui/quote_strip.go:395 (VA: 0x140a82dc0, Size: 96 bytes)
// Recovered signature: func()
func (r *QuoteMarqueeStrip) Stop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 395
	// line 396
	if r == nil {
		goto L_0044
	}
	// line 399
	// line 19
	// line 67
	if r.stopOnce != nil {
		goto L_003e
	}
	// line 399
	// line 69
	v1 := r.doSlow(arg1, r.stopOnce, arg3, arg4, arg5)
	_ = v1
L_003e:
	// line 404
	return
L_0044:
	// line 397
	return
	// line 395
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).Stop.func1
// Source: ui/quote_strip.go:399 (VA: 0x140a9df40, Size: 96 bytes)
func _QuoteMarqueeStrip_Stop_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 399
	// line 400
	// line 401
L_001e:
	// line 360
	// line 147
	// line 363
	// line 367
	goto L_0040
	// line 157
L_0040:
	// line 367
	if 1 == nil {
		goto L_001e
	}
	// line 402
	// line 403
	return
	// line 399
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).IsPaused
// Source: ui/quote_strip.go:408 (VA: 0x140a82e20, Size: 32 bytes)
// Recovered signature: func() bool
func (r *QuoteMarqueeStrip) IsPaused(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 408
	if r == nil {
		goto L_0011
	}
	// line 147
	// line 411
	return
L_0011:
	// line 409
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).SetLanguage
// Source: ui/quote_strip.go:416 (VA: 0x140a82e40, Size: 576 bytes)
// Recovered signature: func(string)
func (r *QuoteMarqueeStrip) SetLanguage(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 416
	// line 417
	if r == nil {
		goto L_01ef
	}
	// line 420
	// line 46
	// line 417
	// line 63
	// line 417
	// line 70
	// line 421
	// line 198
	// line 421
	r.locale = arg1
	// line 422
	v1 := the_life.QuotesForLocale(arg1, arg2, r.locale, r, arg5)
	_ = v1
	r.quotes = v1
	// line 423
	// line 425
	if r.active == nil {
		goto L_0192
	}
	// line 428
	// line 429
	v2 := r.pickNextQuoteIndexLocked(r.locale, arg5)
	_ = v2
	goto L_011e
	// line 431
L_011e:
	// line 432
	v3 := measureQuoteTextWidth()
	_ = v3
	// line 433
	v4 := r.recycleIfExitedLocked(r.active)
	_ = v4
	goto L_01af
L_0192:
	// line 426
	v5 := r.active.spawnNextQuoteLocked()
	_ = v5
	goto L_01af
	// line 424
	v6 := r.active.clearActiveQuoteLocked()
	_ = v6
L_01af:
	// line 435
	// line 65
	// line 194
	// line 195
	// line 198
	// line 437
	v7 := fyne.CurrentApp(-1, r)
	_ = v7
	if v7 == nil {
		goto L_01e9
	}
	// line 438
	v8 := r.stage.Refresh(r)
	_ = v8
L_01e9:
	// line 440
	return
L_01ef:
	// line 418
	return
	// line 431
	// line 416
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*QuoteMarqueeStrip).SetTheme
// Source: ui/quote_strip.go:443 (VA: 0x140a83080, Size: 448 bytes)
// Recovered signature: func(string)
func (r *QuoteMarqueeStrip) SetTheme(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 443
	// line 444
	if r == nil {
		goto L_018b
	}
	// line 447
	// line 46
	// line 444
	// line 63
	// line 444
	// line 70
	// line 448
	// line 198
	// line 448
	r.themeName = arg1
	// line 449
	r.cachedHeightValid = 0
	// line 450
	if r.active == nil {
		goto L_014f
	}
	// line 451
	v1 := ResolveQuoteColor(arg1, arg2, r.active, r, arg5)
	_ = v1
	// line 452
	v2 := measureQuoteTextWidth(r.active, arg5)
	_ = v2
	// line 453
	v3 := r.recycleIfExitedLocked(r.active, arg5)
	_ = v3
	// line 198
	// line 194
L_014f:
	// line 455
	// line 65
	// line 194
	// line 195
	// line 198
	// line 457
	v4 := fyne.CurrentApp(-1, r.active, r, arg5)
	_ = v4
	if v4 == nil {
		goto L_0185
	}
	// line 458
	v5 := r.stage.Refresh(r, r.active, arg5)
	_ = v5
L_0185:
	// line 460
	return
L_018b:
	// line 445
	return
	// line 443
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*marqueeStageLayout).MinSize
// Source: ui/quote_strip.go:469 (VA: 0x140a83240, Size: 32 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *marqueeStageLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 469
	return
}

// Symbol: as-auto-switcher/ui.(*marqueeStageLayout).Layout
// Source: ui/quote_strip.go:472 (VA: 0x140a83260, Size: 544 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *marqueeStageLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 472
	// line 473
	if r.strip == nil {
		goto L_01b3
	}
	// line 476
	// line 473
	// line 63
	if 1 != nil {
		goto L_0064
	}
	// line 473
	// line 46
	// line 70
	// line 477
	// line 489
L_0064:
	// line 477
	if 1 <= nil {
		goto L_00b6
	}
	if 1 != nil {
		goto L_007e
	}
L_007e:
	// line 479
	// line 480
	// line 481
	// line 482
	goto L_00b6
	// line 483
	// line 477
	// line 483
	// line 484
L_00b6:
	// line 488
	v1 := r.strip.ensureCachedTextHeightLocked(1, arg3, arg4, arg5)
	_ = v1
	// line 489
	// line 490
	// line 493
	// line 488
	// line 493
	// line 494
	// line 43
	// line 49
	// line 43
	// line 49
	// line 53
	// line 38
	// line 55
	v2 := canvas.repaint(v1, r, arg3, arg4, arg5)
	_ = v2
	// line 497
	// line 495
	// line 60
	// line 495
	// line 60
	// line 63
	// line 60
	// line 64
	// line 48
	// line 65
	v3 := canvas.Refresh(v2, r, arg3, arg4, arg5)
	_ = v3
	// line 497
	// line 194
	// line 195
	// line 65
	// line 198
	// line 498
	return
L_01b3:
	// line 474
	return
	// line 472
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*bottomStackLayout).MinSize
// Source: ui/quote_strip.go:504 (VA: 0x140a83480, Size: 256 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *bottomStackLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 504
	// line 506
	goto L_0026
L_001f:
L_0026:
	if arg2 <= nil {
		goto L_00bb
	}
	// line 507
	// line 506
	// line 507
	// line 506
	// line 507
	goto L_001f
	// line 508
	// line 509
	// line 512
	// line 506
	// line 512
	goto L_001f
L_00bb:
	// line 515
	return
	// line 504
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*bottomStackLayout).Layout
// Source: ui/quote_strip.go:518 (VA: 0x140a83580, Size: 320 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *bottomStackLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 518
	// line 520
	goto L_0029
L_0022:
L_0029:
	if arg2 <= nil {
		goto L_00ec
	}
	// line 521
	// line 520
	// line 521
	// line 520
	// line 526
	// line 520
	// line 521
	goto L_0022
	// line 524
	// line 525
	// line 526
	// line 527
	// line 520
	// line 526
	// line 527
	goto L_0022
L_00ec:
	// line 529
	return
	// line 518
	goto L_0000
	return
}
