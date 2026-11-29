// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/shared/tooltip_layer.go).
package shared

import (
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"strings"
	"sync"
)

// tooltipLayerRenderer size=8 bytes
type tooltipLayerRenderer struct {
	layer *TooltipLayer // +0x0
}

// TooltipLayer size=208 bytes
type TooltipLayer struct {
	widget.BaseWidget                   // +0x0
	owner             any               // +0x38
	text              string            // +0x48
	anchorPos         v2.Position       // +0x58
	visible           bool              // +0x60
	palette           ThemePalette      // +0x68
	bg                *canvas.Rectangle // +0xa8
	lines             []*canvas.Text    // +0xb0
	box               *v2.Container     // +0xc8
}

// Symbol: as-auto-switcher/ui/shared.NewTooltipLayer
// Source: ui/shared/tooltip_layer.go:49 (VA: 0x140a1ef20, Size: 608 bytes)
func NewTooltipLayer(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 49
	// line 50
	// line 94
	v1 := new(struct{})
	_ = v1
	// line 95
	goto L_005e
L_005e:
	// line 94
	// line 95
	// line 51
	// line 52
	// line 53
	// line 55
	goto L_00f6
L_00f6:
	// line 19
	goto L_0142
L_0142:
	// line 56
	// line 91
	// line 95
	// line 96
	v2 := fyne.repaint(64, 16, arg3, arg5)
	_ = v2
	// line 58
	v3 := new(struct{})
	_ = v3
	// line 59
	// line 58
	// line 59
	// line 60
	// line 61
	// line 59
	// line 60
	// line 61
	// line 59
	// line 60
	// line 59
	// line 60
	// line 61
	// line 63
	// line 153
	// line 26
	// line 30
	// line 64
	return
	// line 49
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.BindTooltipLayer
// Source: ui/shared/tooltip_layer.go:68 (VA: 0x140a1f180, Size: 192 bytes)
func BindTooltipLayer(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 68
	// line 69
	if arg0 == nil {
		goto L_008c
	}
	if arg2 == nil {
		goto L_008c
	}
	// line 72
	v1 := arg0.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 73
	goto L_0077
L_0077:
	// line 74
	v2 := arg3.Unlock(arg4, arg5)
	_ = v2
	// line 75
	return
L_008c:
	// line 70
	return
	// line 68
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.UnbindTooltipLayer
// Source: ui/shared/tooltip_layer.go:78 (VA: 0x140a1f240, Size: 192 bytes)
func UnbindTooltipLayer(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 78
	// line 79
	if arg0 == nil {
		goto L_008e
	}
	// line 82
	v1 := arg0.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 83
	// line 84
	// line 85
	v2 := arg3.Unlock(arg4, arg5)
	_ = v2
	// line 86
	// line 87
	v3 := arg3.HideFor(arg4, arg5)
	_ = v3
	// line 89
	return
L_008e:
	// line 80
	return
	// line 78
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.lookupTooltipLayerForCanvas
// Source: ui/shared/tooltip_layer.go:91 (VA: 0x140a1f300, Size: 224 bytes)
func lookupTooltipLayerForCanvas(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 91
	// line 92
	if arg0 == nil {
		goto L_009b
	}
	// line 95
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004c
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg0, arg3, arg4, arg5)
	_ = v1
L_004c:
	// line 96
	// line 97
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0095
	}
	// line 96
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 98
L_0095:
	return
L_009b:
	// line 93
	return
	// line 91
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.lookupTooltipLayerForObject
// Source: ui/shared/tooltip_layer.go:101 (VA: 0x140a1f3e0, Size: 192 bytes)
func lookupTooltipLayerForObject(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 101
	// line 102
	if arg0 == nil {
		goto L_004f
	}
	v1 := fyne.CurrentApp(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_004f
	}
	v2 := fyne.CurrentApp(v1, arg2, arg3, arg4, arg5)
	_ = v2
L_004f:
	// line 103
	return
	// line 105
	v3 := fyne.CurrentApp(arg3, arg4, arg5)
	_ = v3
	// line 106
	// line 109
	v4 := lookupTooltipLayerForCanvas(arg0, arg1, arg3, arg4, arg5)
	_ = v4
	return
	// line 107
	return
	// line 101
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.ShowTooltip
// Source: ui/shared/tooltip_layer.go:113 (VA: 0x140a1f4a0, Size: 224 bytes)
func ShowTooltip(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 113
	// line 114
	if arg0 == nil {
		goto L_008a
	}
	// line 117
	v1 := lookupTooltipLayerForObject(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 118
	if v1 == nil {
		goto L_0084
	}
	// line 114
	// line 121
	if arg0 == nil {
		goto L_005e
	}
L_005e:
	v2 := v1.ShowAt(arg1, arg2, arg3, arg5)
	_ = v2
	// line 122
	return
L_0084:
	// line 119
	return
L_008a:
	// line 115
	return
	// line 113
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.MoveTooltip
// Source: ui/shared/tooltip_layer.go:125 (VA: 0x140a1f580, Size: 192 bytes)
func MoveTooltip(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 125
	// line 126
	if arg0 == nil {
		goto L_0071
	}
	// line 129
	v1 := lookupTooltipLayerForObject(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 130
	if v1 == nil {
		goto L_006b
	}
	// line 126
	// line 133
	if arg0 == nil {
		goto L_004b
	}
L_004b:
	v2 := v1.MoveTo(arg1, arg3, arg4, arg5)
	_ = v2
	// line 134
	return
L_006b:
	// line 131
	return
L_0071:
	// line 127
	return
	// line 125
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.HideTooltip
// Source: ui/shared/tooltip_layer.go:137 (VA: 0x140a1f640, Size: 864 bytes)
func HideTooltip(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 137
	// line 138
	if arg0 == nil {
		goto L_0051
	}
	// line 141
	goto L_005a
L_0051:
	// line 139
	return
L_005a:
	// line 141
	if arg0 == nil {
		goto L_009b
	}
	// line 142
	// line 141
	// line 143
	// line 141
	goto L_00a0
L_009b:
L_00a0:
	// line 142
	v1 := lookupTooltipLayerForObject(arg1, arg2)
	_ = v1
	if v1 != nil {
		goto L_0195
	}
	// line 156
	// line 147
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00fd
	}
	// line 74
	v2 := sync.runtime_SemacquireRWMutexR(arg0)
	_ = v2
	// line 156
L_00fd:
	// line 148
	goto L_0110
L_0110:
	if 0 > 4 {
		goto L_0136
	}
	goto L_0148
L_0136:
	// line 149
L_0148:
	goto L_01e7
L_0195:
	// line 143
	v3 := arg0.HideFor(arg1)
	_ = v3
	// line 144
	return
L_01b3:
	// line 149
L_01e7:
	// line 150
	// line 151
	if 0 >= nil {
		goto L_0279
	}
	// line 149
	// line 151
	// line 149
	// line 151
	if v3 != nil {
		goto L_024c
	}
	goto L_0279
L_024c:
L_0279:
	goto L_01b3
	// line 150
	goto L_01b3
	// line 149
	// line 94
	// line 120
	if -1 >= nil {
		goto L_02dd
	}
	// line 122
	v4 := v3.rUnlockSlow(-1, 1)
	_ = v4
	// line 155
L_02dd:
	// line 154
	// line 155
	goto L_0317
L_02e2:
	// line 156
	v5 := arg0.HideFor(arg1, 1)
	_ = v5
	// line 155
L_0317:
	if 0 < nil {
		goto L_02e2
	}
	// line 158
	return
	// line 137
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*TooltipLayer).CreateRenderer
// Source: ui/shared/tooltip_layer.go:168 (VA: 0x140a1f9a0, Size: 192 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *TooltipLayer) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 168
	// line 26
	// line 169
	// line 26
	// line 30
	// line 170
	goto L_0079
L_0079:
	return
	// line 168
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*TooltipLayer).MinSize
// Source: ui/shared/tooltip_layer.go:174 (VA: 0x140a1fa60, Size: 96 bytes)
// Recovered signature: func() v2.Size
func (r *TooltipLayer) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 174
	// line 175
	// line 26
	// line 30
	// line 176
	return
	// line 174
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*TooltipLayer).toLocalPosition
// Source: ui/shared/tooltip_layer.go:179 (VA: 0x140a1fac0, Size: 224 bytes)
func (r *TooltipLayer) toLocalPosition(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 179
	// line 181
	v1 := fyne.CurrentApp(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_003b
	}
	// line 185
	// line 181
	goto L_009f
L_003b:
	// line 185
	// line 181
	goto L_009f
	// line 182
	// line 183
	// line 82
L_009f:
	// line 185
	return
	// line 179
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*TooltipLayer).rebuildLinesLocked
// Source: ui/shared/tooltip_layer.go:188 (VA: 0x140a1fba0, Size: 960 bytes)
// Recovered signature: func(string)
func (r *TooltipLayer) rebuildLinesLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 188
	// line 193
	// line 189
	// line 1179
	v1 := strings.Replace(arg1, arg2, "\r\n", 2, "\n", 1)
	_ = v1
	// line 190
	// line 342
	v2 := strings.genSplit(v1, "\n", 1, -1)
	_ = v2
	// line 191
	// line 192
	// line 193
	// line 194
	goto L_0160
L_0135:
	// line 198
	// line 194
L_0160:
	// line 195
	// line 194
	// line 195
	// line 83
	v3 := theme.TextSize(r, v2)
	_ = v3
	// line 80
	v4 := new(struct{})
	_ = v4
	// line 81
	// line 82
	// line 81
	goto L_0201
	// line 82
L_0201:
	// line 80
	// line 81
	// line 82
	// line 196
	// line 197
	r.lines = r.lines
	// line 198
	// line 197
	// line 198
	goto L_031e
	// line 195
L_031e:
	// line 198
	goto L_0135
	// line 200
	// line 201
	return
	// line 188
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*TooltipLayer).ApplyTheme
// Source: ui/shared/tooltip_layer.go:204 (VA: 0x140a1ff60, Size: 544 bytes)
// Recovered signature: func(ThemePalette)
func (r *TooltipLayer) ApplyTheme(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 204
	// line 205
	if r == nil {
		goto L_0155
	}
	// line 208
	// line 209
	// line 208
	// line 209
	if r.bg == 0 {
		goto L_0139
	}
	// line 210
	// line 211
	// line 212
	// line 76
	v1 := canvas.Refresh(r.bg, r, arg3, arg5)
	_ = v1
	// line 214
L_0139:
	goto L_0160
L_0155:
	// line 206
	return
L_015b:
	// line 214
L_0160:
	if 0 >= nil {
		goto L_01e5
	}
	// line 215
	// line 214
	// line 216
	// line 75
	v2 := canvas.Refresh(arg5)
	_ = v2
	// line 220
	// line 214
	// line 217
	goto L_015b
L_01e5:
	// line 220
	if r.visible == 0 {
		goto L_01f0
	}
	// line 221
	v3 := r.Refresh(r.lines, arg5)
	_ = v3
L_01f0:
	// line 223
	return
	// line 204
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*TooltipLayer).ShowAt
// Source: ui/shared/tooltip_layer.go:226 (VA: 0x140a20180, Size: 480 bytes)
// Recovered signature: func(any, string, v2.Position)
func (r *TooltipLayer) ShowAt(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 226
	// line 227
	if r == nil {
		goto L_0176
	}
	// line 230
	v1 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v1
	// line 234
	if arg4 == nil {
		goto L_0083
	}
	goto L_00a0
L_0083:
	// line 235
	// line 234
L_00a0:
	if r.text != nil {
		goto L_00ae
	}
L_00ae:
	// line 235
	goto L_00d7
L_00d7:
	r.text = arg3
	// line 236
	v2 := r.rebuildLinesLocked(arg3, arg4, r.text, arg5)
	_ = v2
	// line 238
	r.owner = arg1
	goto L_0118
L_0118:
	// line 239
	v3 := r.toLocalPosition(arg3, r.text, arg5)
	_ = v3
	// line 240
	r.visible = 1
	// line 241
	// line 187
	// line 191
	// line 242
	v4 := r.Refresh(r.box, arg3, r.text, arg5)
	_ = v4
	// line 243
	return
	// line 231
	v5 := r.HideFor(arg1, arg2, arg3, r.text, arg5)
	_ = v5
	// line 232
	return
L_0176:
	// line 228
	return
	// line 226
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*TooltipLayer).MoveTo
// Source: ui/shared/tooltip_layer.go:246 (VA: 0x140a20360, Size: 288 bytes)
// Recovered signature: func(any, v2.Position)
func (r *TooltipLayer) MoveTo(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 246
	// line 247
	if r == nil {
		goto L_00c2
	}
	if r.visible == 0 {
		goto L_00c2
	}
	// line 250
	if arg1 == nil {
		goto L_0085
	}
	if arg1 == r.owner {
		goto L_004d
	}
	goto L_007b
L_004d:
	// line 247
	// line 250
	// line 253
	// line 250
	// line 253
L_007b:
	// line 250
	if r.owner == nil {
		goto L_0085
	}
	// line 251
	return
L_0085:
	// line 253
	v1 := r.toLocalPosition(r.owner, arg3, arg4, arg5)
	_ = v1
	// line 254
	if r.owner != nil {
		goto L_00ad
	}
	if r.owner != nil {
		goto L_00ad
	}
	// line 255
	return
L_00ad:
	// line 257
	// line 258
	v2 := r.Refresh(r.owner, arg3, arg4, arg5)
	_ = v2
	// line 259
	return
L_00c2:
	// line 248
	return
	// line 246
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*TooltipLayer).HideFor
// Source: ui/shared/tooltip_layer.go:262 (VA: 0x140a20480, Size: 256 bytes)
// Recovered signature: func(any)
func (r *TooltipLayer) HideFor(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 262
	// line 263
	if r == nil {
		goto L_00bf
	}
	if r.visible == 0 {
		goto L_00bf
	}
	// line 266
	if arg1 == nil {
		goto L_006d
	}
	if arg1 == r.owner {
		goto L_004d
	}
	goto L_0063
L_004d:
	// line 269
L_0063:
	// line 266
	if r.owner == nil {
		goto L_006d
	}
	// line 267
	return
L_006d:
	// line 269
	r.visible = 0
	// line 270
	r.owner = 0
	// line 271
	// line 91
	// line 95
	// line 96
	v1 := fyne.repaint(r.box, arg3, arg4, arg5)
	_ = v1
	// line 272
	v2 := r.Refresh(r.box, arg3, arg4, arg5)
	_ = v2
	// line 273
	return
L_00bf:
	// line 264
	return
	// line 262
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*TooltipLayer).IsShowing
// Source: ui/shared/tooltip_layer.go:277 (VA: 0x140a20580, Size: 32 bytes)
// Recovered signature: func() bool
func (r *TooltipLayer) IsShowing(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 277
	if r == nil {
		goto L_000a
	}
	// line 280
	return
L_000a:
	// line 278
	return
}

// Symbol: as-auto-switcher/ui/shared.(*TooltipLayer).CurrentText
// Source: ui/shared/tooltip_layer.go:285 (VA: 0x140a205a0, Size: 32 bytes)
// Recovered signature: func() string
func (r *TooltipLayer) CurrentText(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 285
	if r == nil {
		goto L_0017
	}
	if r.visible == 0 {
		goto L_0017
	}
	// line 288
	return
L_0017:
	// line 286
	return
}

// Symbol: as-auto-switcher/ui/shared.(*tooltipLayerRenderer).MinSize
// Source: ui/shared/tooltip_layer.go:296 (VA: 0x140a205c0, Size: 32 bytes)
// Recovered signature: func() v2.Size
func (r *tooltipLayerRenderer) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 296
	return
}

// Symbol: as-auto-switcher/ui/shared.(*tooltipLayerRenderer).Objects
// Source: ui/shared/tooltip_layer.go:299 (VA: 0x140a205e0, Size: 160 bytes)
// Recovered signature: func() []v2.CanvasObject
func (r *tooltipLayerRenderer) Objects(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 299
	// line 300
	if r.layer == nil {
		goto L_0079
	}
	// line 303
	return
L_0079:
	// line 301
	return
	// line 299
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*tooltipLayerRenderer).Layout
// Source: ui/shared/tooltip_layer.go:306 (VA: 0x140a20680, Size: 1408 bytes)
// Recovered signature: func(v2.Size)
func (r *tooltipLayerRenderer) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 306
	// line 307
	// line 308
	if r.layer == nil {
		goto L_00f4
	}
	// line 311
	// line 307
	// line 311
	// line 308
	// line 317
	goto L_00ac
	// line 320
	// line 318
	// line 344
	// line 336
L_00ac:
	// line 318
	goto L_012b
	// line 312
	// line 91
	// line 95
	// line 96
	v1 := fyne.repaint(arg5)
	_ = v1
	// line 313
	return
L_00f4:
	// line 309
	return
L_00fd:
	// line 318
	// line 320
	// line 333
	// line 318
	// line 344
	// line 336
L_012b:
	// line 318
	if 0 >= nil {
		goto L_01ab
	}
	// line 319
	v2 := r.layer.MinSize(arg5)
	_ = v2
	// line 320
	if 0 >= nil {
		goto L_052f
	}
	// line 321
	if 0 > nil {
		goto L_0187
	}
	// line 324
L_0187:
	// line 325
	if 0 <= nil {
		goto L_00fd
	}
	// line 326
	goto L_00fd
L_01ab:
	// line 333
	// line 334
	// line 330
	// line 331
	// line 333
	// line 334
	// line 336
	if 0 <= nil {
		goto L_0224
	}
	if 0 <= nil {
		goto L_0231
	}
	// line 337
	// line 338
	if 0 >= nil {
		goto L_0235
	}
	// line 341
	goto L_0235
L_0224:
	// line 344
L_0231:
L_0235:
	if 0 <= nil {
		goto L_025c
	}
	if 0 <= nil {
		goto L_025f
	}
	// line 345
	goto L_0263
L_025c:
	// line 347
L_025f:
L_0263:
	if 0 <= nil {
		goto L_0272
	}
L_0272:
	// line 350
	if 0 <= nil {
		goto L_0280
	}
L_0280:
	// line 330
	// line 331
	// line 354
	// line 118
	if 0 != nil {
		goto L_02ae
	}
	if 0 != nil {
		goto L_02ae
	}
L_02ae:
	// line 122
	// line 123
	v3 := fyne.repaint(arg5)
	_ = v3
	// line 355
	v4 := arg5.Resize()
	_ = v4
	// line 357
	// line 43
	// line 358
	// line 65
	// line 43
	// line 65
	// line 69
	// line 38
	// line 71
	v5 := canvas.repaint(v4, r.layer, arg5)
	_ = v5
	// line 359
	// line 83
	// line 63
	// line 83
	goto L_036c
	// line 48
L_036c:
	// line 87
	// line 48
	// line 89
	v6 := canvas.Refresh(v5, r.layer, arg5)
	_ = v6
	// line 363
	goto L_03e0
L_03c4:
	// line 367
	// line 363
L_03e0:
	if 0 >= nil {
		goto L_0510
	}
	// line 364
	if 0 >= nil {
		goto L_052a
	}
	// line 363
	// line 364
	// line 49
	// line 364
	// line 365
	// line 49
	if 0 != nil {
		goto L_0435
	}
	// line 43
	// line 49
	if 0 != nil {
		goto L_0435
	}
L_0435:
	// line 363
	// line 53
	// line 38
	// line 55
	v7 := canvas.repaint(v6, r.layer)
	_ = v7
	// line 370
	// line 363
	// line 63
	// line 363
	// line 364
	// line 367
	// line 60
	// line 63
	// line 60
	if 0 != nil {
		goto L_04b7
	}
	// line 63
	// line 60
	if 0 != nil {
		goto L_04b7
	}
L_04b7:
	// line 64
	// line 48
	// line 65
	v8 := canvas.Refresh(v7, r.layer)
	_ = v8
	// line 370
	// line 363
	// line 364
	// line 367
	// line 60
	// line 367
	// line 366
	goto L_03c4
L_0510:
	// line 370
	// line 187
	// line 191
	// line 371
	return
L_052a:
	// line 364
L_052f:
	// line 320
	// line 306
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*tooltipLayerRenderer).Refresh
// Source: ui/shared/tooltip_layer.go:373 (VA: 0x140a20c00, Size: 224 bytes)
// Recovered signature: func()
func (r *tooltipLayerRenderer) Refresh(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 373
	// line 374
	// line 375
	if r.layer == nil {
		goto L_006c
	}
	// line 374
	// line 35
	// line 378
	v1 := r.Layout(arg1, r.layer, arg3, arg4, arg5)
	_ = v1
	// line 379
	// line 380
	// line 76
	v2 := canvas.Refresh(v1, r.layer, arg3, arg4, arg5)
	_ = v2
	// line 382
	goto L_0075
L_006c:
	// line 376
	return
L_0072:
	// line 382
L_0075:
	if 0 >= nil {
		goto L_00ac
	}
	// line 383
	// line 382
	// line 75
	v3 := canvas.Refresh(v2, r.layer, arg5)
	_ = v3
	// line 387
	// line 382
	// line 384
	goto L_0072
L_00ac:
	// line 387
	// line 388
	v4 := r.layer.Refresh(arg5)
	_ = v4
	// line 390
	return
	// line 373
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*tooltipLayerRenderer).Destroy
// Source: ui/shared/tooltip_layer.go:392 (VA: 0x140a20ce0, Size: 32 bytes)
// Recovered signature: func()
func (r *tooltipLayerRenderer) Destroy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 392
	return
}
