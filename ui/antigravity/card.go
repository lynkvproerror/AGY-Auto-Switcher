// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/antigravity/card.go).
package antigravity

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/internal/engines/antigravity/telemetry"
	"as-auto-switcher/ui/shared"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"strings"
)

// emailLabelWithTooltip size=248 bytes
type emailLabelWithTooltip struct {
	widget.Label        // +0x0
	fullText     string // +0xe8
}

// StatusTextButton size=184 bytes
type StatusTextButton struct {
	widget.BaseWidget                     // +0x0
	Status            string              // +0x38
	OnTapped          func()              // +0x48
	hovered           bool                // +0x50
	palette           shared.ThemePalette // +0x58
	bg                *canvas.Rectangle   // +0x98
	text              *canvas.Text        // +0xa0
	BgCanvas          *canvas.Rectangle   // +0xa8
	TextCanvas        *canvas.Text        // +0xb0
}

// SwitchTextButton size=192 bytes
type SwitchTextButton struct {
	widget.BaseWidget                     // +0x0
	Text              string              // +0x38
	OnTapped          func()              // +0x48
	hovered           bool                // +0x50
	palette           shared.ThemePalette // +0x58
	disabled          bool                // +0x98
	bg                *canvas.Rectangle   // +0xa0
	text              *canvas.Text        // +0xa8
	BgCanvas          *canvas.Rectangle   // +0xb0
	TextCanvas        *canvas.Text        // +0xb8
}

// AccountCardWidget size=600 bytes
type AccountCardWidget struct {
	Email                   string                      // +0x0
	Status                  string                      // +0x10
	IsActive                bool                        // +0x20
	HasToken                bool                        // +0x21
	Root                    *v2.Container               // +0x28
	ActionSlotContainer     *v2.Container               // +0x30
	ActionClusterContainer  *v2.Container               // +0x38
	RefreshButtonWidget     *widget.Button              // +0x40
	StatusButtonComponent   *StatusTextButton           // +0x48
	DeleteContainerWidget   *v2.Container               // +0x50
	Gemini5hCellComponent   *matrixQuotaCell            // +0x58
	GeminiWeekCellComponent *matrixQuotaCell            // +0x60
	Claude5hCellComponent   *matrixQuotaCell            // +0x68
	ClaudeWeekCellComponent *matrixQuotaCell            // +0x70
	Gemini5hPctText         *canvas.Text                // +0x78
	GeminiWeekPctText       *canvas.Text                // +0x80
	Claude5hPctText         *canvas.Text                // +0x88
	ClaudeWeekPctText       *canvas.Text                // +0x90
	TierTextObj             *canvas.Text                // +0x98
	DeleteButtonWidget      *widget.Button              // +0xa0
	MetaBannerContainer     *v2.Container               // +0xa8
	cardBg                  *canvas.Rectangle           // +0xb0
	emailLabel              *emailLabelWithTooltip      // +0xb8
	topRow                  *v2.Container               // +0xc0
	actionCluster           *v2.Container               // +0xc8
	actionSlot              *v2.Container               // +0xd0
	switchBtn               *SwitchTextButton           // +0xd8
	statusBadge             *canvas.Text                // +0xe0
	statusBadgeWrap         *v2.Container               // +0xe8
	actionMode              uint8                       // +0xf0
	actionLang              string                      // +0xf8
	actionPalette           shared.ThemePalette         // +0x108
	refreshButton           *widget.Button              // +0x148
	statusButton            *StatusTextButton           // +0x150
	deleteButton            *widget.Button              // +0x158
	deleteContainer         *v2.Container               // +0x160
	metaBannerRow           *v2.Container               // +0x168
	matrixTableObj          v2.CanvasObject             // +0x170
	needsOAuth              bool                        // +0x180
	lastQuota               *telemetry.AccountQuotaData // +0x188
	hasTosWarning           bool                        // +0x190
	onSwitch                func(string)                // +0x198
	onRefreshSingle         func(string)                // +0x1a0
	onToggleStatus          func(string)                // +0x1a8
	onDelete                func(string)                // +0x1b0
	tierText                *canvas.Text                // +0x1b8
	gemini5hPct             *canvas.Text                // +0x1c0
	gemini5hBar             *canvas.Rectangle           // +0x1c8
	gemini5hTime            *canvas.Text                // +0x1d0
	geminiWeekPct           *canvas.Text                // +0x1d8
	geminiWeekBar           *canvas.Rectangle           // +0x1e0
	geminiWeekTime          *canvas.Text                // +0x1e8
	claude5hPct             *canvas.Text                // +0x1f0
	claude5hBar             *canvas.Rectangle           // +0x1f8
	claude5hTime            *canvas.Text                // +0x200
	claudeWeekPct           *canvas.Text                // +0x208
	claudeWeekBar           *canvas.Rectangle           // +0x210
	claudeWeekTime          *canvas.Text                // +0x218
	gemini5hCell            *matrixQuotaCell            // +0x220
	geminiWeekCell          *matrixQuotaCell            // +0x228
	claude5hCell            *matrixQuotaCell            // +0x230
	claudeWeekCell          *matrixQuotaCell            // +0x238
	extensionRows           []dynamicModelRowWidget     // +0x240
}

// Symbol: as-auto-switcher/ui/antigravity.newSwitchTextButton
// Source: ui/antigravity/card.go:85 (VA: 0x140a22580, Size: 800 bytes)
func newSwitchTextButton(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 85
	// line 26
	// line 86
	v1 := i18n.Current(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 87
	v2 := new(struct{})
	_ = v2
	// line 88
	// line 90
	// line 88
	// line 90
	// line 88
	// line 89
	// line 90
	// line 88
	// line 90
	// line 88
	// line 89
	// line 90
	// line 92
	// line 94
	v3 := new(struct{})
	_ = v3
	// line 95
	// line 92
	// line 95
	goto L_0178
	// line 92
	// line 95
	// line 92
L_0178:
	// line 95
	// line 92
	// line 93
	// line 94
	// line 83
	v4 := theme.TextSize(v2, arg3, arg5)
	_ = v4
	// line 80
	v5 := new(struct{})
	_ = v5
	// line 81
	// line 82
	// line 81
	goto L_01fc
	// line 82
L_01fc:
	// line 81
	// line 82
	// line 94
	goto L_023e
L_023e:
	// line 95
	// line 96
	// line 97
	// line 98
	// line 99
	// line 98
	// line 99
	// line 98
	// line 99
	// line 100
	// line 153
	// line 26
	// line 30
	// line 101
	return
	// line 85
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*SwitchTextButton).SetText
// Source: ui/antigravity/card.go:131 (VA: 0x140a228a0, Size: 384 bytes)
// Recovered signature: func(string)
func (r *SwitchTextButton) SetText(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 131
	// line 132
	if r == nil {
		goto L_0135
	}
	// line 135
	if arg2 != nil {
		goto L_00c3
	}
	// line 132
	// line 135
	if r.Text == nil {
		goto L_00b4
	}
	if r.text == nil {
		goto L_0094
	}
	if arg2 == nil {
		goto L_0078
	}
	goto L_00a0
L_0078:
	// line 138
	// line 135
	// line 138
	// line 135
	goto L_00a0
L_0094:
	// line 138
L_00a0:
	// line 135
	if 1 != nil {
		goto L_00ae
	}
	// line 138
	// line 135
	goto L_00c3
L_00ae:
	// line 136
	return
L_00b4:
	// line 138
L_00c3:
	r.Text = arg1
	// line 139
	if r.text == nil {
		goto L_012a
	}
	// line 140
	// line 141
	// line 75
	v1 := canvas.Refresh(r, r.text, arg3, arg2, arg5)
	_ = v1
	// line 143
L_012a:
	v2 := r.Refresh(arg3, arg2, arg5)
	_ = v2
	// line 144
	return
L_0135:
	// line 133
	return
	// line 131
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*SwitchTextButton).SetDisabled
// Source: ui/antigravity/card.go:146 (VA: 0x140a22a20, Size: 96 bytes)
// Recovered signature: func(bool)
func (r *SwitchTextButton) SetDisabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 146
	// line 147
	if r == nil {
		goto L_0034
	}
	if r.disabled == arg1 {
		goto L_0034
	}
	// line 150
	r.disabled = arg1
	// line 147
	// line 151
	if arg1 == nil {
		goto L_0029
	}
	// line 152
	r.hovered = 0
L_0029:
	// line 154
	v1 := r.Refresh(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 155
	return
L_0034:
	// line 148
	return
	// line 146
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*SwitchTextButton).SetPalette
// Source: ui/antigravity/card.go:157 (VA: 0x140a22a80, Size: 192 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *SwitchTextButton) SetPalette(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 157
	// line 158
	if r == nil {
		goto L_0033
	}
	// line 1
	if r == nil {
		goto L_0039
	}
L_0033:
	// line 159
	return
L_0039:
	// line 161
	// line 162
	v1 := r.Refresh(arg3, arg4, arg5)
	_ = v1
	// line 163
	return
	// line 157
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*SwitchTextButton).CreateRenderer
// Source: ui/antigravity/card.go:165 (VA: 0x140a22b40, Size: 576 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *SwitchTextButton) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 165
	// line 167
	// line 166
	// line 103
	// line 12
	goto L_00b7
L_00b7:
	// line 166
	goto L_0111
L_0111:
	// line 113
	// line 12
	goto L_018d
L_018d:
	// line 204
	// line 20
	goto L_0204
L_0204:
	// line 167
	return
	// line 165
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*SwitchTextButton).Refresh
// Source: ui/antigravity/card.go:170 (VA: 0x140a22d80, Size: 864 bytes)
// Recovered signature: func()
func (r *SwitchTextButton) Refresh(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 170
	// line 171
	if r.disabled == 0 {
		goto L_013c
	}
	// line 172
	if r.text == nil {
		goto L_00ca
	}
	// line 173
	// line 174
	// line 176
	// line 177
	// line 75
	v1 := canvas.Refresh(r.text, r, arg3, arg5)
	_ = v1
	// line 179
L_00ca:
	if r.bg == 0 {
		goto L_0131
	}
	// line 180
	// line 181
	// line 76
	v2 := canvas.Refresh(r.bg, r, arg3, arg5)
	_ = v2
	// line 183
L_0131:
	v3 := r.Refresh(arg3, arg5)
	_ = v3
	// line 184
	return
L_013c:
	// line 187
	// line 188
	// line 189
	// line 191
	// line 192
	v4 := lightenColor(35)
	_ = v4
	goto L_0253
	// line 194
	// line 196
L_0253:
	// line 75
	v5 := canvas.Refresh(r.text, r)
	_ = v5
	// line 198
	if r.bg == 0 {
		goto L_033a
	}
	// line 199
	if r.hovered == 0 {
		goto L_02e2
	}
	// line 201
	// line 202
	// line 200
	goto L_0322
L_02e2:
	// line 207
L_0322:
	// line 209
	// line 76
	v6 := canvas.Refresh(r.bg, r, r.text)
	_ = v6
	// line 211
L_033a:
	v7 := r.Refresh(r.text)
	_ = v7
	// line 212
	return
	// line 170
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*SwitchTextButton).Tapped
// Source: ui/antigravity/card.go:214 (VA: 0x140a230e0, Size: 96 bytes)
// Recovered signature: func(*v2.PointEvent)
func (r *SwitchTextButton) Tapped(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 214
	// line 215
	if r.disabled != 0 {
		goto L_0024
	}
	// line 218
	if r.OnTapped == nil {
		goto L_0022
	}
	// line 219
L_0022:
	// line 221
	return
L_0024:
	// line 216
	return
	// line 214
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*SwitchTextButton).MouseIn
// Source: ui/antigravity/card.go:223 (VA: 0x140a23140, Size: 96 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *SwitchTextButton) MouseIn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 223
	// line 224
	if r.disabled == 0 {
		goto L_001d
	}
	// line 225
	return
L_001d:
	// line 227
	r.hovered = 1
	// line 228
	v1 := r.Refresh(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 229
	return
	// line 223
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*SwitchTextButton).MouseOut
// Source: ui/antigravity/card.go:231 (VA: 0x140a231a0, Size: 64 bytes)
// Recovered signature: func()
func (r *SwitchTextButton) MouseOut(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 231
	// line 232
	if r.disabled == 0 {
		goto L_001d
	}
	// line 233
	return
L_001d:
	// line 235
	r.hovered = 0
	// line 236
	v1 := r.Refresh(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 237
	return
	// line 231
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*SwitchTextButton).MouseMoved
// Source: ui/antigravity/card.go:239 (VA: 0x140a231e0, Size: 32 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *SwitchTextButton) MouseMoved(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 239
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*SwitchTextButton).Cursor
// Source: ui/antigravity/card.go:242 (VA: 0x140a23200, Size: 64 bytes)
// Recovered signature: func() desktop.Cursor
func (r *SwitchTextButton) Cursor(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 242
	if r.disabled == 0 {
		goto L_0018
	}
	// line 243
	return
L_0018:
	// line 245
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*SwitchTextButton).IsDisabled
// Source: ui/antigravity/card.go:249 (VA: 0x140a23240, Size: 32 bytes)
// Recovered signature: func() bool
func (r *SwitchTextButton) IsDisabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 249
	return
}

// Symbol: as-auto-switcher/ui/antigravity.newStatusTextButton
// Source: ui/antigravity/card.go:276 (VA: 0x140a23260, Size: 928 bytes)
func newStatusTextButton(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 276
	// line 278
	// line 277
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 278
	// line 281
	v3 := new(struct{})
	_ = v3
	// line 282
	// line 284
	// line 282
	// line 284
	// line 282
	// line 283
	// line 284
	// line 282
	// line 284
	// line 282
	// line 283
	// line 284
	// line 286
	// line 94
	v4 := new(struct{})
	_ = v4
	// line 95
	// line 286
	// line 95
	goto L_0159
	// line 286
	// line 95
	// line 286
L_0159:
	// line 95
	// line 286
	// line 287
	// line 290
	// line 291
	if 2 != 3 {
		goto L_01f6
	}
	// line 293
	goto L_0202
	// line 291
	goto L_0202
	goto L_0202
L_01f6:
L_0202:
	// line 296
	// line 83
	v5 := theme.TextSize(4, v3)
	_ = v5
	// line 80
	v6 := new(struct{})
	_ = v6
	// line 81
	// line 82
	// line 81
	goto L_027c
	// line 82
L_027c:
	// line 81
	// line 82
	// line 296
	goto L_02b5
L_02b5:
	// line 297
	// line 298
	// line 299
	// line 300
	// line 301
	// line 300
	// line 301
	// line 300
	// line 301
	// line 302
	// line 153
	// line 26
	// line 30
	// line 303
	return
	// line 276
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*StatusTextButton).CreateRenderer
// Source: ui/antigravity/card.go:310 (VA: 0x140a23600, Size: 576 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *StatusTextButton) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 310
	// line 312
	// line 311
	// line 103
	// line 12
	goto L_00b7
L_00b7:
	// line 311
	goto L_0111
L_0111:
	// line 113
	// line 12
	goto L_018d
L_018d:
	// line 204
	// line 20
	goto L_0204
L_0204:
	// line 312
	return
	// line 310
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*StatusTextButton).Refresh
// Source: ui/antigravity/card.go:315 (VA: 0x140a23840, Size: 832 bytes)
// Recovered signature: func()
func (r *StatusTextButton) Refresh(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 315
	// line 317
	// line 316
	v1 := strings.TrimSpace(r.Status, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, r.Status, arg3, arg4, arg5)
	_ = v2
	// line 317
	// line 320
	r.Status = v2
	// line 322
	// line 324
	if 2 != 3 {
		goto L_00d0
	}
	// line 325
	// line 324
	// line 327
	goto L_00d0
	// line 324
	goto L_00d0
L_00d0:
	// line 329
	if 2 != 3 {
		goto L_0109
	}
	goto L_0115
	goto L_0115
	goto L_0115
L_0109:
L_0115:
	// line 333
	if r.text == nil {
		goto L_0250
	}
	// line 334
	// line 329
	// line 334
	// line 335
	if r.hovered == 0 {
		goto L_01cc
	}
	// line 336
	v3 := lightenColor(35)
	_ = v3
	goto L_0227
L_01cc:
	// line 338
	// line 340
L_0227:
	// line 75
	v4 := canvas.Refresh(r.text, r)
	_ = v4
	// line 344
	// line 342
	// line 344
L_0250:
	// line 342
	if r.bg == 0 {
		goto L_0316
	}
	// line 343
	if r.hovered == 0 {
		goto L_02be
	}
	// line 344
	goto L_02fe
L_02be:
	// line 351
L_02fe:
	// line 353
	// line 76
	v5 := canvas.Refresh(r.bg, r)
	_ = v5
	// line 355
L_0316:
	v6 := r.Refresh()
	_ = v6
	// line 356
	return
	// line 315
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*StatusTextButton).SetStatus
// Source: ui/antigravity/card.go:358 (VA: 0x140a23b80, Size: 416 bytes)
// Recovered signature: func(string)
func (r *StatusTextButton) SetStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 358
	// line 360
	// line 359
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 360
	// line 364
	if 2 != 3 {
		goto L_0088
	}
	goto L_0094
	goto L_0094
	goto L_0094
L_0088:
L_0094:
	// line 367
	if 2 != nil {
		goto L_013b
	}
	// line 363
	// line 367
	if r.Status == nil {
		goto L_012c
	}
	if r.text == nil {
		goto L_010e
	}
	goto L_0113
	// line 370
	// line 367
	goto L_0113
L_010e:
L_0113:
	if 1 != nil {
		goto L_0126
	}
	// line 370
	// line 367
	goto L_013b
L_0126:
	// line 368
	return
L_012c:
	// line 370
L_013b:
	r.Status = v2
	// line 371
	v3 := r.Refresh(2, r.Status, arg5)
	_ = v3
	// line 372
	return
	// line 358
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*StatusTextButton).SetPalette
// Source: ui/antigravity/card.go:374 (VA: 0x140a23d20, Size: 192 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *StatusTextButton) SetPalette(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 374
	// line 375
	if r != nil {
		goto L_008f
	}
	// line 378
	// line 379
	v1 := r.Refresh(arg3, arg4, arg5)
	_ = v1
	// line 380
	return
L_008f:
	// line 376
	return
	// line 374
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*StatusTextButton).Tapped
// Source: ui/antigravity/card.go:382 (VA: 0x140a23de0, Size: 64 bytes)
// Recovered signature: func(*v2.PointEvent)
func (r *StatusTextButton) Tapped(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 382
	// line 383
	if r.OnTapped == nil {
		goto L_0018
	}
	// line 384
L_0018:
	// line 386
	return
	// line 382
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*StatusTextButton).MouseIn
// Source: ui/antigravity/card.go:388 (VA: 0x140a23e20, Size: 64 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *StatusTextButton) MouseIn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 388
	// line 389
	r.hovered = 1
	// line 390
	v1 := r.Refresh(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 391
	return
	// line 388
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*StatusTextButton).MouseOut
// Source: ui/antigravity/card.go:393 (VA: 0x140a23e60, Size: 64 bytes)
// Recovered signature: func()
func (r *StatusTextButton) MouseOut(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 393
	// line 394
	r.hovered = 0
	// line 395
	v1 := r.Refresh(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 396
	return
	// line 393
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*StatusTextButton).MouseMoved
// Source: ui/antigravity/card.go:398 (VA: 0x140a23ea0, Size: 32 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *StatusTextButton) MouseMoved(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 398
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*StatusTextButton).Cursor
// Source: ui/antigravity/card.go:401 (VA: 0x140a23ec0, Size: 32 bytes)
// Recovered signature: func() desktop.Cursor
func (r *StatusTextButton) Cursor(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 401
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*StatusTextButton).LabelText
// Source: ui/antigravity/card.go:405 (VA: 0x140a23ee0, Size: 32 bytes)
// Recovered signature: func() string
func (r *StatusTextButton) LabelText(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 405
	if r == nil {
		goto L_001a
	}
	if r.text == nil {
		goto L_001a
	}
	// line 408
	return
L_001a:
	// line 406
	return
}

// Symbol: as-auto-switcher/ui/antigravity.lightenColor
// Source: ui/antigravity/card.go:422 (VA: 0x140a23f00, Size: 96 bytes)
func lightenColor(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 422
	// line 413
	if arg0 <= 255 {
		goto L_0016
	}
	// line 422
	goto L_001d
L_0016:
	// line 416
	if -1 >= nil {
		goto L_001d
	}
L_001d:
	// line 423
	// line 413
	if arg1 <= 255 {
		goto L_0034
	}
	// line 423
	goto L_003b
L_0034:
	// line 416
	if -1 >= nil {
		goto L_003b
	}
L_003b:
	// line 424
	// line 413
	if arg2 <= 255 {
		goto L_0052
	}
	// line 424
	goto L_0059
L_0052:
	// line 416
	if -1 >= nil {
		goto L_0059
	}
L_0059:
	// line 421
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*emailLabelWithTooltip).MouseIn
// Source: ui/antigravity/card.go:455 (VA: 0x140a23f60, Size: 96 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *emailLabelWithTooltip) MouseIn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 455
	// line 456
	v1 := shared.ShowTooltip(r, r.fullText, arg4, arg5)
	_ = v1
	// line 457
	return
	// line 455
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*emailLabelWithTooltip).MouseMoved
// Source: ui/antigravity/card.go:459 (VA: 0x140a23fc0, Size: 96 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *emailLabelWithTooltip) MouseMoved(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 459
	// line 460
	v1 := shared.MoveTooltip(r, arg2, arg3, arg4, arg5)
	_ = v1
	// line 461
	return
	// line 459
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*emailLabelWithTooltip).MouseOut
// Source: ui/antigravity/card.go:463 (VA: 0x140a24020, Size: 64 bytes)
// Recovered signature: func()
func (r *emailLabelWithTooltip) MouseOut(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 463
	// line 464
	v1 := shared.HideTooltip(r, arg2, arg3, arg4, arg5)
	_ = v1
	// line 465
	return
	// line 463
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).ExtensionRows
// Source: ui/antigravity/card.go:541 (VA: 0x140a24060, Size: 64 bytes)
// Recovered signature: func() []dynamicModelRowWidget
func (r *AccountCardWidget) ExtensionRows(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 541
	if r == nil {
		goto L_001e
	}
	// line 544
	return
L_001e:
	// line 542
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).MetaBanner
// Source: ui/antigravity/card.go:549 (VA: 0x140a240a0, Size: 32 bytes)
// Recovered signature: func() *v2.Container
func (r *AccountCardWidget) MetaBanner(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 549
	if r == nil {
		goto L_000d
	}
	// line 552
	return
L_000d:
	// line 550
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).HasVisibleTosWarning
// Source: ui/antigravity/card.go:557 (VA: 0x140a240c0, Size: 32 bytes)
// Recovered signature: func() bool
func (r *AccountCardWidget) HasVisibleTosWarning(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 557
	if r == nil {
		goto L_000d
	}
	// line 560
	return
L_000d:
	// line 558
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).StatusButton
// Source: ui/antigravity/card.go:565 (VA: 0x140a240e0, Size: 32 bytes)
// Recovered signature: func() v2.CanvasObject
func (r *AccountCardWidget) StatusButton(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 565
	if r == nil {
		goto L_0014
	}
	// line 568
	return
L_0014:
	// line 566
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).ActionButton
// Source: ui/antigravity/card.go:573 (VA: 0x140a24100, Size: 64 bytes)
// Recovered signature: func() v2.CanvasObject
func (r *AccountCardWidget) ActionButton(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 573
	if r == nil {
		goto L_0024
	}
	if r.actionSlot == nil {
		goto L_0024
	}
	// line 576
	return
L_0024:
	// line 574
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).RefreshButton
// Source: ui/antigravity/card.go:581 (VA: 0x140a24140, Size: 32 bytes)
// Recovered signature: func() *widget.Button
func (r *AccountCardWidget) RefreshButton(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 581
	if r == nil {
		goto L_000d
	}
	// line 584
	return
L_000d:
	// line 582
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).DeleteButton
// Source: ui/antigravity/card.go:589 (VA: 0x140a24160, Size: 32 bytes)
// Recovered signature: func() *widget.Button
func (r *AccountCardWidget) DeleteButton(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 589
	if r == nil {
		goto L_000d
	}
	// line 592
	return
L_000d:
	// line 590
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).ActionCluster
// Source: ui/antigravity/card.go:597 (VA: 0x140a24180, Size: 32 bytes)
// Recovered signature: func() *v2.Container
func (r *AccountCardWidget) ActionCluster(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 597
	if r == nil {
		goto L_000d
	}
	// line 600
	return
L_000d:
	// line 598
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).TierText
// Source: ui/antigravity/card.go:605 (VA: 0x140a241a0, Size: 32 bytes)
// Recovered signature: func() *canvas.Text
func (r *AccountCardWidget) TierText(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 605
	if r == nil {
		goto L_000d
	}
	// line 608
	return
L_000d:
	// line 606
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).UpdateTier
// Source: ui/antigravity/card.go:612 (VA: 0x140a241c0, Size: 480 bytes)
// Recovered signature: func(string, shared.ThemePalette)
func (r *AccountCardWidget) UpdateTier(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 612
	// line 613
	if r == nil {
		goto L_01af
	}
	if r.tierText == 0 {
		goto L_01af
	}
	// line 616
	v1 := telemetry.NormalizeTier(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 617
	v2 := TierColor(v1, arg3, arg4, arg5)
	_ = v2
	// line 618
	// line 617
	// line 618
	if v2 == nil {
		goto L_00eb
	}
	goto L_0106
L_00eb:
	// line 621
	// line 622
L_0106:
	// line 618
	if 0 != nil {
		goto L_011c
	}
	// line 622
	// line 621
	// line 622
	// line 621
	// line 618
	goto L_0139
L_011c:
	// line 619
	return
	// line 622
	// line 621
	// line 622
	// line 621
L_0139:
	goto L_0169
L_0169:
	// line 622
	// line 623
	// line 75
	v3 := canvas.Refresh(v2, r.tierText, r, v1, arg5)
	_ = v3
	// line 624
	return
L_01af:
	// line 614
	return
	// line 612
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.needsOAuthFromQuota
// Source: ui/antigravity/card.go:626 (VA: 0x140a243a0, Size: 448 bytes)
func needsOAuthFromQuota(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 626
	// line 627
	if arg0 == nil {
		goto L_01a2
	}
	// line 630
	v1 := strings.ToLower(arg3, arg4, arg5)
	_ = v1
	// line 1264
	v2 := strings.Index(v1, "invalid_grant", 13, arg4, arg5)
	_ = v2
	// line 63
	// line 631
	if v2 < nil {
		goto L_005d
	}
	goto L_00a5
L_005d:
	// line 1264
	v3 := strings.Index(v1, "unauthenticated", 15, arg4, arg5)
	_ = v3
	// line 63
	// line 632
	if v3 < nil {
		goto L_0084
	}
	goto L_00a5
L_0084:
	// line 1264
	v4 := strings.Index(v1, "status 401", 10, arg4, arg5)
	_ = v4
	// line 63
L_00a5:
	// line 633
	if 1 != nil {
		goto L_00ca
	}
	// line 634
	// line 1264
	v5 := strings.Index(v1, "http 401", 8, arg4, arg5)
	_ = v5
	// line 63
	// line 633
	if v5 < nil {
		goto L_00d5
	}
L_00ca:
	// line 635
	return
L_00d5:
	// line 637
	// line 638
	goto L_010b
	// line 639
L_010b:
	// line 638
	// line 639
	// line 640
	// line 641
	return
	// line 644
	v6 := strings.TrimSpace(5639993635396210261, arg5)
	_ = v6
	// line 645
	v7 := strings.ToLower(v6, 5639993635396210261, arg5)
	_ = v7
	// line 1264
	v8 := strings.Index(v7, "request-license", 15, arg5)
	_ = v8
	// line 63
	// line 645
	if v8 < nil {
		goto L_0197
	}
	// line 648
	return
L_0197:
	// line 646
	return
L_01a2:
	// line 628
	return
	// line 626
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).applyActionAndStatusState
// Source: ui/antigravity/card.go:651 (VA: 0x140a24560, Size: 3584 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *AccountCardWidget) applyActionAndStatusState(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 651
	// line 652
	if r == nil {
		goto L_0dc7
	}
	if r.actionSlot == 0 {
		goto L_0dc7
	}
	// line 655
	if r.IsActive == 0 {
		goto L_0042
	}
	goto L_0056
L_0042:
	if r.HasToken == 0 {
		goto L_0051
	}
	goto L_0056
L_0051:
L_0056:
	// line 652
	// line 655
	// line 658
	if r.statusButton == nil {
		goto L_01d1
	}
	// line 655
	// line 659
	if 1 == nil {
		goto L_00b3
	}
	// line 85
	// line 661
	// line 85
	// line 662
	v1 := r.statusButton.Hide(1, arg3, arg4, arg5)
	_ = v1
	// line 679
	// line 655
	// line 675
	goto L_01d3
L_00b3:
	// line 658
	// line 666
	// line 375
	if r != nil {
		goto L_0171
	}
	// line 378
	// line 379
	v2 := r.statusButton.Refresh(r, arg3, arg4, arg5)
	_ = v2
L_0171:
	// line 667
	v3 := r.statusButton.SetStatus(r.Status, arg3, arg4, arg5)
	_ = v3
	// line 668
	// line 85
	// line 668
	// line 669
	v4 := r.statusButton.Show(arg3, arg5)
	_ = v4
	// line 679
	// line 655
	// line 675
	goto L_01d3
L_01d1:
L_01d3:
	v5 := i18n.Current(r, 1, arg3, arg5)
	_ = v5
	// line 679
	if r.IsActive == 0 {
		goto L_0204
	}
	// line 681
	goto L_025b
L_0204:
	// line 655
	// line 679
	if 1 == nil {
		goto L_0227
	}
	// line 684
	goto L_025b
L_0227:
	// line 690
	// line 685
	// line 687
	goto L_025b
L_025b:
	// line 693
	// line 675
	// line 693
	goto L_02d5
	if r.actionMode != 3 {
		goto L_02d3
	}
	goto L_02d5
	// line 709
	// line 727
	// line 719
	// line 675
	// line 693
	// line 698
	// line 693
	goto L_02d5
L_02d3:
L_02d5:
	if 3 == nil {
		goto L_0311
	}
	// line 694
	return
L_0311:
	// line 719
	// line 698
	// line 709
	// line 727
	// line 675
	// line 698
	if 3 == 1 {
		goto L_034a
	}
	if 3 != 2 {
		goto L_08dd
	}
L_034a:
	// line 699
	// line 700
	if 3 != 1 {
		goto L_0392
	}
	// line 701
L_0392:
	// line 703
	if r.statusBadge == nil {
		goto L_05e5
	}
	// line 709
	goto L_0436
	// line 710
	// line 709
	// line 675
	// line 709
	// line 737
L_0436:
	// line 709
	goto L_0500
	// line 710
	// line 675
	// line 711
	// line 709
	// line 737
L_0500:
	// line 709
	// line 710
	// line 711
	// line 712
	// line 75
	v6 := canvas.Refresh(r.statusBadge, r)
	_ = v6
	// line 737
	// line 738
	// line 714
	// line 675
	// line 712
	goto L_07e7
L_05e5:
	// line 704
	// line 83
	v7 := theme.TextSize(r)
	_ = v7
	// line 80
	v8 := new(struct{})
	_ = v8
	// line 81
	// line 82
	// line 81
	goto L_0674
	// line 82
L_0674:
	// line 81
	// line 82
	// line 704
	goto L_06b6
L_06b6:
	r.statusBadge = v8
	// line 705
	// line 706
	// line 707
	// line 708
	// line 52
	// line 12
	// line 708
	// line 12
	goto L_07bc
	// line 708
	// line 12
	// line 708
L_07bc:
	// line 12
	// line 708
	r.statusBadgeWrap = 64
	// line 737
	// line 738
	// line 675
L_07e7:
	// line 714
	goto L_0825
	goto L_0825
L_0825:
	// line 715
	// line 737
	// line 738
	// line 675
	// line 735
	// line 716
	goto L_0c42
L_08dd:
	// line 719
	if r.switchBtn != 0 {
		goto L_09c9
	}
	// line 720
	goto L_0932
L_0932:
	v9 := newSwitchTextButton(16, r.statusBadgeWrap)
	_ = v9
	goto L_099a
L_099a:
	r.switchBtn = v9
	// line 728
	// line 727
	// line 726
	// line 675
L_09c9:
	// line 726
	// line 158
	if r.switchBtn == nil {
		goto L_0ae0
	}
	// line 726
	// line 158
	if 3 == nil {
		goto L_0a5c
	}
	// line 728
	// line 727
	// line 675
	// line 158
	goto L_0ae0
L_0a5c:
	// line 161
	// line 162
	v10 := r.switchBtn.Refresh(3, r.statusBadgeWrap)
	_ = v10
	// line 727
L_0ae0:
	v11 := r.switchBtn.SetText(r.statusBadgeWrap)
	_ = v11
	// line 728
	// line 147
	if r.switchBtn == nil {
		goto L_0b44
	}
	// line 728
	// line 147
	// line 150
	// line 728
	// line 151
	if 3 != 4 {
		goto L_0b2d
	}
	// line 152
L_0b2d:
	// line 154
	v12 := r.switchBtn.Refresh(r, r.statusBadgeWrap)
	_ = v12
	// line 737
	// line 729
	// line 728
	goto L_0b4c
L_0b44:
	// line 737
L_0b4c:
	// line 729
	goto L_0b8b
	goto L_0b8b
L_0b8b:
	// line 730
	// line 737
	// line 735
	// line 737
	// line 738
	// line 735
	// line 675
L_0c42:
	// line 735
	// line 736
	// line 737
	r.actionMode = 3
	// line 738
	// line 739
	// line 738
	// line 735
	// line 736
	// line 739
	// line 735
	// line 738
	// line 739
	// line 738
	// line 739
	// line 741
	// line 738
	// line 675
	// line 735
	// line 741
	// line 739
	// line 738
	// line 739
	// line 735
	// line 741
	goto L_0d9a
	if 1 == r.actionMode {
		goto L_0d70
	}
	goto L_0d9a
L_0d70:
	goto L_0d9a
	// line 742
	// line 675
L_0d9a:
	// line 741
	if r.actionLang != nil {
		goto L_0da5
	}
	// line 675
	// line 741
L_0da5:
	// line 742
	v13 := r.actionSlot.Refresh(r, r.actionMode)
	_ = v13
	// line 743
	v14 := r.refreshTopRowLayout(r.actionMode)
	_ = v14
	// line 745
	return
L_0dc7:
	// line 653
	return
	// line 651
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).applyActionAndStatusState.func1
// Source: ui/antigravity/card.go:720 (VA: 0x140a353a0, Size: 128 bytes)
func _AccountCardWidget_applyActionAndStatusState_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 720
	// line 721
	// line 722
	// line 724
	return
	// line 720
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).refreshTopRowLayout
// Source: ui/antigravity/card.go:747 (VA: 0x140a25360, Size: 128 bytes)
// Recovered signature: func()
func (r *AccountCardWidget) refreshTopRowLayout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 747
	// line 748
	if r == nil {
		goto L_004b
	}
	// line 751
	if r.actionCluster == nil {
		goto L_0031
	}
	// line 748
	// line 752
	v1 := r.actionCluster.Refresh(arg1, arg3, arg4, arg5)
	_ = v1
	// line 754
L_0031:
	if r.topRow == nil {
		goto L_0045
	}
	// line 755
	v2 := r.topRow.Refresh(r.actionCluster, arg3, arg4, arg5)
	_ = v2
L_0045:
	// line 757
	return
L_004b:
	// line 749
	return
	// line 747
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).UpdateLanguage
// Source: ui/antigravity/card.go:760 (VA: 0x140a253e0, Size: 160 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *AccountCardWidget) UpdateLanguage(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 760
	// line 761
	if r == nil {
		goto L_007e
	}
	if r.actionSlot == 0 {
		goto L_007e
	}
	// line 764
	v1 := r.applyActionAndStatusState(arg1, arg3, arg4, arg5)
	_ = v1
	// line 765
	if r.matrixTableObj == nil {
		goto L_0078
	}
	// line 766
	v2 := UpdateMatrixQuotaTableLanguage(r.matrixTableObj, r, arg3, arg4, arg5)
	_ = v2
L_0078:
	// line 768
	return
L_007e:
	// line 762
	return
	// line 760
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).TriggerDelete
// Source: ui/antigravity/card.go:771 (VA: 0x140a25480, Size: 96 bytes)
// Recovered signature: func()
func (r *AccountCardWidget) TriggerDelete(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 771
	// line 772
	if r == nil {
		goto L_0034
	}
	if r.IsActive != 0 {
		goto L_0034
	}
	if r.onDelete == nil {
		goto L_0034
	}
	// line 773
L_0034:
	// line 775
	return
	// line 771
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).SetOnDelete
// Source: ui/antigravity/card.go:778 (VA: 0x140a254e0, Size: 96 bytes)
// Recovered signature: func(func(string))
func (r *AccountCardWidget) SetOnDelete(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 778
	// line 779
	if r == nil {
		goto L_0033
	}
	// line 780
	r.onDelete = arg1
L_0033:
	// line 782
	return
	// line 778
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).CanvasObject
// Source: ui/antigravity/card.go:786 (VA: 0x140a25540, Size: 32 bytes)
// Recovered signature: func() v2.CanvasObject
func (r *AccountCardWidget) CanvasObject(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 786
	if r == nil {
		goto L_0011
	}
	// line 789
	return
L_0011:
	// line 787
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).SetMasked
// Source: ui/antigravity/card.go:793 (VA: 0x140a25560, Size: 160 bytes)
// Recovered signature: func(bool)
func (r *AccountCardWidget) SetMasked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 793
	// line 794
	if r == nil {
		goto L_007c
	}
	if r.emailLabel == nil {
		goto L_007c
	}
	// line 797
	if arg1 == nil {
		goto L_0067
	}
	// line 794
	// line 798
	v1 := r.emailLabel.SetText(r.Email, arg3, arg5)
	_ = v1
	goto L_0076
L_0067:
	// line 800
	v2 := arg3.SetText(arg5)
	_ = v2
L_0076:
	// line 802
	return
L_007c:
	// line 795
	return
	// line 793
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).EmailLabelText
// Source: ui/antigravity/card.go:806 (VA: 0x140a25600, Size: 32 bytes)
// Recovered signature: func() string
func (r *AccountCardWidget) EmailLabelText(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 806
	if r == nil {
		goto L_001a
	}
	if r.emailLabel == nil {
		goto L_001a
	}
	// line 809
	return
L_001a:
	// line 807
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).EmailFullText
// Source: ui/antigravity/card.go:814 (VA: 0x140a25620, Size: 64 bytes)
// Recovered signature: func() string
func (r *AccountCardWidget) EmailFullText(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 814
	if r == nil {
		goto L_0021
	}
	if r.emailLabel == nil {
		goto L_0021
	}
	// line 817
	return
L_0021:
	// line 815
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).updateMetaBanner
// Source: ui/antigravity/card.go:822 (VA: 0x140a25660, Size: 640 bytes)
// Recovered signature: func(*telemetry.AccountQuotaData, shared.ThemePalette)
func (r *AccountCardWidget) updateMetaBanner(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 822
	// line 823
	if r == nil {
		goto L_0253
	}
	if r.metaBannerRow == nil {
		goto L_0253
	}
	// line 826
	if r.IsActive != 0 {
		goto L_0042
	}
	if r.HasToken == 0 {
		goto L_0068
	}
	// line 827
	if r.needsOAuth != 0 {
		goto L_0068
	}
L_0042:
	if arg1 == nil {
		goto L_0068
	}
	goto L_006a
L_0068:
L_006a:
	// line 828
	if r.hasTosWarning != 0 {
		goto L_00a8
	}
	// line 827
	// line 829
	if 0 == nil {
		goto L_0095
	}
	// line 201
	// line 829
	// line 827
	// line 829
	goto L_008b
	// line 827
L_008b:
	// line 832
	if 0 != nil {
		goto L_00a8
	}
	goto L_0095
	// line 830
	return
L_0095:
	// line 201
	// line 832
	// line 833
	return
L_00a8:
	// line 823
	// line 827
	// line 836
	if 0 != nil {
		goto L_0117
	}
	// line 846
	r.hasTosWarning = 0
	// line 847
	// line 848
	// line 91
	// line 95
	// line 96
	v1 := fyne.repaint(r.metaBannerRow, arg1, arg3, arg4, arg5)
	_ = v1
	// line 849
	v2 := r.metaBannerRow.Refresh(arg3, arg4, arg5)
	_ = v2
	// line 850
	return
L_0117:
	// line 837
	// line 838
	// line 83
	v3 := theme.TextSize(r.metaBannerRow, arg3, arg4, arg5)
	_ = v3
	// line 80
	v4 := new(struct{})
	_ = v4
	// line 81
	goto L_016f
L_016f:
	// line 80
	// line 81
	// line 82
	// line 840
	// line 82
	// line 839
	// line 840
	// line 841
	goto L_01ed
L_01ed:
	// line 842
	// line 187
	// line 191
	// line 843
	v5 := r.metaBannerRow.Refresh(r, arg3, arg4, arg5)
	_ = v5
	// line 844
	return
L_0253:
	// line 824
	return
	// line 822
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).UpdateQuota
// Source: ui/antigravity/card.go:854 (VA: 0x140a258e0, Size: 3072 bytes)
// Recovered signature: func(*telemetry.AccountQuotaData, shared.ThemePalette)
func (r *AccountCardWidget) UpdateQuota(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 854
	// line 855
	if r == nil {
		goto L_0486
	}
	// line 858
	if arg1 == nil {
		goto L_005b
	}
	// line 859
	r.lastQuota = arg1
	goto L_0096
L_005b:
	// line 860
	// line 861
	r.lastQuota = 0
L_0096:
	// line 855
	// line 864
	v1 := needsOAuthFromQuota(arg1, r.lastQuota, arg3, arg4, arg5)
	_ = v1
	// line 865
	if r.needsOAuth == v1 {
		goto L_00fd
	}
	// line 866
	r.needsOAuth = v1
	// line 867
	v2 := r.applyActionAndStatusState(arg3, arg4, arg5)
	_ = v2
	// line 869
L_00fd:
	v3 := r.updateMetaBanner(arg1, arg3, arg4, arg5)
	_ = v3
	// line 871
	if r.IsActive != 0 {
		goto L_01c7
	}
	if r.HasToken == 0 {
		goto L_0173
	}
	if r.needsOAuth == 0 {
		goto L_01c7
	}
L_0173:
	// line 872
	goto L_08f1
L_01c7:
	// line 890
	v4 := ExtractDualCycleQuota(arg1, r, arg3, arg4, arg5)
	_ = v4
	// line 920
	// line 892
	// line 890
	// line 892
	// line 893
	// line 858
	// line 892
	goto L_0435
	if r.needsOAuth == 0 {
		goto L_02c6
	}
	// line 858
	// line 892
	goto L_0435
L_02c6:
	// line 858
	// line 892
	if arg1 == nil {
		goto L_02e6
	}
L_02e6:
	// line 913
	if r.tierText == nil {
		goto L_02fe
	}
	// line 914
	goto L_0304
L_02fe:
L_0304:
	// line 917
	// line 918
	// line 917
	v5 := renderCanonicalFamilyRow(r.gemini5hCell, r.geminiWeekCell, arg1, "gemini")
	_ = v5
	// line 923
	// line 925
	// line 922
	v6 := renderCanonicalFamilyRow(r.claude5hCell, r.claudeWeekCell, arg1, "claude_gpt")
	_ = v6
	// line 927
	goto L_0887
	// line 893
	// line 858
L_0435:
	// line 893
	goto L_0492
L_0486:
	// line 856
	return
L_048f:
	// line 893
L_0492:
	if 0 >= 4 {
		goto L_0558
	}
	// line 894
	if r.gemini5hCell == nil {
		goto L_048f
	}
	// line 893
	// line 1388
	v7 := r.gemini5hCell.applyVisualState(3, "N/A")
	_ = v7
	// line 898
	// line 893
	// line 858
	// line 893
	// line 895
	goto L_048f
L_0558:
	// line 898
	goto L_056f
L_0568:
L_056f:
	// line 900
	// line 898
	// line 899
	// line 900
	// line 1388
	var recv8 any
	v8 := recv8.applyVisualState(3, "N/A")
	_ = v8
	// line 907
	// line 898
	// line 858
	// line 902
	// line 1388
	var recv9 any
	v9 := recv9.applyVisualState(3, "N/A")
	_ = v9
	// line 907
	// line 898
	// line 858
	// line 898
	// line 903
	goto L_0568
	// line 858
	// line 906
	if arg1 == nil {
		goto L_0785
	}
	// line 907
	v10 := r.UpdateTier(3)
	_ = v10
L_0785:
	// line 909
	return
L_078e:
	// line 927
	// line 928
	var recv11 any
	v11 := recv11.updateQuotaWithAccount()
	_ = v11
	// line 927
	// line 932
L_0887:
	// line 927
	if arg1 > nil {
		goto L_078e
	}
	// line 858
	// line 931
	if arg1 == nil {
		goto L_08e5
	}
	// line 932
	v12 := r.UpdateTier()
	_ = v12
L_08e5:
	// line 934
	return
L_08ee:
	// line 872
L_08f1:
	// line 873
	if r.gemini5hCell == nil {
		goto L_08ee
	}
	// line 872
	// line 1388
	v13 := r.gemini5hCell.applyVisualState(3, "N/A")
	_ = v13
	// line 877
	// line 872
	// line 874
	goto L_08ee
	// line 877
	goto L_09c3
L_09bc:
L_09c3:
	// line 878
	// line 877
	// line 878
	// line 879
	// line 1388
	var recv14 any
	v14 := recv14.applyVisualState(3, "N/A")
	_ = v14
	// line 886
	// line 877
	// line 881
	// line 1388
	var recv15 any
	v15 := recv15.applyVisualState(3, "N/A")
	_ = v15
	// line 886
	// line 877
	// line 882
	goto L_09bc
	// line 858
	// line 885
	if arg1 == nil {
		goto L_0bc8
	}
	// line 886
	v16 := r.UpdateTier(3)
	_ = v16
L_0bc8:
	// line 888
	return
	// line 854
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AccountCardWidget).UpdateState
// Source: ui/antigravity/card.go:938 (VA: 0x140a264e0, Size: 1344 bytes)
// Recovered signature: func(manager.AccountDisplayItem, shared.ThemePalette)
func (r *AccountCardWidget) UpdateState(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 938
	// line 939
	if r == nil {
		goto L_0518
	}
	if r.actionSlot == 0 {
		goto L_0518
	}
	// line 942
	// line 943
	v1 := r.UpdateTier(arg3, arg4, arg5)
	_ = v1
	// line 945
	v2 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg3, arg4, arg5)
	_ = v3
	// line 946
	// line 949
	if 2 == nil {
		goto L_00f7
	}
	goto L_0124
L_00f7:
	// line 952
	// line 949
	// line 952
L_0124:
	// line 949
	if r.Status == nil {
		goto L_013c
	}
	// line 950
	return
L_013c:
	// line 952
	r.Status = "on"
	// line 953
	if 2 != 3 {
		goto L_0189
	}
L_0189:
	// line 952
	// line 953
	// line 952
	// line 953
	// line 954
	v4 := r.UpdateQuota(r.Status, arg5)
	_ = v4
	// line 958
	v5 := r.applyActionAndStatusState(r.Status, arg5)
	_ = v5
	// line 959
	v6 := r.updateMetaBanner(r.lastQuota, r.Status, arg5)
	_ = v6
	// line 962
	if r.deleteButton == nil {
		goto L_02e6
	}
	// line 963
	if r.IsActive == 0 {
		goto L_02a5
	}
	// line 964
	v7 := r.deleteButton.Hide(r.Status, arg5)
	_ = v7
	// line 965
	if r.deleteContainer == nil {
		goto L_02e6
	}
	// line 91
	// line 95
	// line 96
	v8 := fyne.repaint(r.deleteContainer, r.Status, arg5)
	_ = v8
	// line 978
	// line 966
	goto L_02e6
L_02a5:
	// line 969
	v9 := r.deleteContainer.Show(r.Status, arg5)
	_ = v9
	// line 970
	v10 := r.deleteButton.Enable(r, r.Status, arg5)
	_ = v10
	// line 971
	if r.deleteContainer == nil {
		goto L_02e6
	}
	// line 972
	// line 187
	// line 191
L_02e6:
	// line 978
	if r.refreshButton == nil {
		goto L_0332
	}
	// line 979
	if r.IsActive != 0 {
		goto L_02fe
	}
	if r.HasToken == 0 {
		goto L_0322
	}
L_02fe:
	// line 980
	v11 := r.refreshButton.Enable(r.Status, arg5)
	_ = v11
	goto L_032a
L_0322:
	// line 982
	v12 := r.refreshButton.Disable(r.Status, arg5)
	_ = v12
L_032a:
	// line 986
L_0332:
	if r.emailLabel == nil {
		goto L_0355
	}
	// line 987
	// line 988
	v13 := r.emailLabel.Refresh(r.Status, arg5)
	_ = v13
	// line 990
L_0355:
	if r.cardBg == nil {
		goto L_050d
	}
	// line 991
	goto L_0408
L_0408:
	// line 992
	if r.IsActive == 0 {
		goto L_04ee
	}
	// line 993
	goto L_04de
L_04de:
L_04ee:
	// line 995
	// line 76
	v14 := canvas.Refresh(r.cardBg, r)
	_ = v14
	// line 997
L_050d:
	v15 := r.refreshTopRowLayout(r.cardBg)
	_ = v15
	// line 998
	return
L_0518:
	// line 940
	return
	// line 938
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.NewAccountCardWidgetWithDynamicModels
// Source: ui/antigravity/card.go:1015 (VA: 0x140a26a20, Size: 5216 bytes)
func NewAccountCardWidgetWithDynamicModels(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1015
	// line 1027
	if arg7 == nil {
		goto L_0037
	}
	// line 1028
	goto L_0039
L_0037:
L_0039:
	// line 1027
	// line 1030
	if arg7 <= 1 {
		goto L_007d
	}
	// line 1031
	goto L_0080
L_007d:
L_0080:
	// line 1034
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1035
	// line 1039
	v3 := new(struct{})
	_ = v3
	// line 1040
	// line 1041
	// line 1042
	// line 1043
	// line 1044
	// line 1045
	// line 1040
	goto L_0170
	// line 1041
	// line 1042
	// line 1043
	// line 1044
	// line 1045
L_0170:
	// line 1039
	// line 1040
	// line 1041
	// line 1042
	// line 1043
	// line 1044
	// line 1045
	// line 1047
	// line 444
	v4 := new(struct{})
	_ = v4
	// line 1047
	// line 444
	goto L_022c
	// line 1047
L_022c:
	// line 444
	// line 445
	// line 446
	// line 447
	// line 448
	// line 449
	// line 444
	// line 451
	// line 153
	// line 26
	// line 30
	// line 1251
	v5 := theme.safeIconLookup("viewRefresh", 11)
	_ = v5
	// line 1048
	goto L_031c
L_031c:
	// line 85
	v6 := new(struct{})
	_ = v6
	// line 87
	// line 88
	// line 87
	goto L_037c
	// line 88
L_037c:
	// line 87
	// line 88
	// line 91
	// line 153
	// line 26
	// line 30
	// line 85
	// line 1053
	// line 1055
	goto L_0401
L_0401:
	v7 := newStatusTextButton("on", 2, 16, 24)
	_ = v7
	// line 879
	v8 := theme.safeIconLookup("delete", 6, 16, 24)
	_ = v8
	// line 1062
	goto L_04bc
L_04bc:
	// line 85
	v9 := new(struct{})
	_ = v9
	// line 87
	// line 88
	// line 87
	goto L_051c
	// line 88
L_051c:
	// line 87
	// line 88
	// line 91
	// line 153
	// line 26
	// line 30
	// line 85
	// line 1067
	// line 1068
	// line 1070
	// line 113
	// line 12
	// line 1074
	// line 1072
	// line 1073
	// line 1074
	// line 1075
	// line 1076
	// line 1073
	goto L_0654
	// line 1074
	// line 1075
	// line 1076
L_0654:
	// line 1072
	// line 1073
	// line 1074
	// line 1075
	// line 1076
	// line 87
	// line 12
	goto L_06df
L_06df:
	// line 1078
	goto L_0732
L_0732:
	v10 := container.NewBorder()
	_ = v10
	// line 1080
	v11 := ExtractDualCycleQuota(arg0)
	_ = v11
	// line 1081
	// line 1082
	if arg0 == nil {
		goto L_0839
	}
	// line 1083
	goto L_0841
	// line 1085
	// line 1082
	goto L_0841
L_0839:
	// line 1085
	// line 1082
	goto L_0841
	// line 1085
L_0841:
	v12 := createDynamicMatrixQuotaTableWithCells(arg1, arg2, arg3, arg0)
	_ = v12
	// line 1088
	// line 87
	// line 12
	// line 1089
	// line 91
	// line 95
	// line 96
	v13 := fyne.repaint(64, 1, arg2, arg3, arg0)
	_ = v13
	// line 1091
	goto L_0a30
L_0a30:
	// line 123
	// line 12
	goto L_0ab4
L_0ab4:
	// line 1092
	// line 94
	v14 := new(struct{})
	_ = v14
	// line 95
	goto L_0b16
L_0b16:
	// line 94
	// line 95
	// line 1093
	// line 1094
	goto L_0b70
L_0b70:
	// line 103
	// line 12
	goto L_0bdc
L_0bdc:
	// line 1094
	goto L_0c3f
L_0c3f:
	// line 113
	// line 12
	// line 1096
	// line 1112
	// line 12
	// line 1113
	// line 12
	goto L_0ef8
	// line 1096
	// line 12
	// line 1096
	// line 1097
	// line 1098
	// line 1099
	// line 1100
	// line 1101
	// line 1100
	// line 12
	// line 1097
	// line 1098
	// line 1099
	// line 1100
	// line 1101
	// line 1102
	// line 12
	// line 1102
	// line 1103
	// line 1104
	// line 12
	// line 1103
	// line 1104
	// line 1105
	// line 1106
	// line 1107
	// line 1108
	// line 1109
	// line 1110
	// line 1111
	// line 12
	// line 1105
	// line 1106
	// line 1107
	// line 1108
	// line 1109
	// line 1110
	// line 1111
	// line 1112
	// line 1113
	// line 12
	// line 1112
	// line 1113
L_0ef8:
	// line 12
	// line 1096
	// line 1097
	// line 1098
	// line 1099
	// line 1100
	// line 1101
	// line 1102
	// line 1103
	// line 1104
	// line 1105
	// line 1106
	// line 1107
	// line 1108
	// line 1109
	// line 1110
	// line 1111
	// line 1112
	// line 1113
	// line 1114
	// line 85
	// line 1114
	// line 1119
	// line 1114
	// line 1115
	// line 85
	// line 1115
	// line 1119
	// line 1115
	// line 1116
	// line 85
	// line 1116
	// line 1119
	// line 1116
	// line 1117
	// line 1118
	// line 1119
	// line 1120
	// line 85
	// line 1117
	// line 1118
	// line 1119
	// line 1120
	// line 1117
	// line 1120
	// line 1119
	// line 1117
	// line 1118
	// line 1119
	// line 1120
	// line 1121
	// line 1122
	// line 1123
	// line 1124
	// line 1126
	// line 1124
	goto L_1284
	// line 1126
	// line 1124
	// line 1126
L_1284:
	// line 1124
	// line 1126
	// line 1128
	v15 := v3.UpdateState()
	_ = v15
	// line 1129
	v16 := v3.UpdateQuota(arg0)
	_ = v16
	// line 1130
	return
	// line 1015
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.NewAccountCardWidgetWithDynamicModels.func1
// Source: ui/antigravity/card.go:1048 (VA: 0x140a354a0, Size: 96 bytes)
func _NewAccountCardWidgetWithDynamicModels_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1048
	// line 1049
	// line 1048
	// line 1049
	// line 1050
	// line 1052
	return
	// line 1048
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.NewAccountCardWidgetWithDynamicModels.func2
// Source: ui/antigravity/card.go:1055 (VA: 0x140a35460, Size: 64 bytes)
func _NewAccountCardWidgetWithDynamicModels_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1055
	// line 1056
	// line 1057
	// line 1059
	return
	// line 1055
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.NewAccountCardWidgetWithDynamicModels.func3
// Source: ui/antigravity/card.go:1062 (VA: 0x140a35420, Size: 64 bytes)
func _NewAccountCardWidgetWithDynamicModels_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1062
	// line 1063
	// line 1064
	// line 1066
	return
	// line 1062
	goto L_0000
	return
}
