// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/codex/card.go).
package codex

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/internal/engines/codex/telemetry"
	"as-auto-switcher/ui/shared"
	"fmt"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"strings"
	"time"
)

// matrixStackedModelCellLayout size=0 bytes
type matrixStackedModelCellLayout struct {
}

// codexMatrixColumnLayout size=0 bytes
type codexMatrixColumnLayout struct {
}

// codexMatrixTableLayout size=0 bytes
type codexMatrixTableLayout struct {
}

// matrixStackedCellLayout size=4 bytes
type matrixStackedCellLayout struct {
	barWidth float32 // +0x0
}

// emailLabelWithTooltip size=256 bytes
type emailLabelWithTooltip struct {
	widget.Label        // +0x0
	fullText     string // +0xe8
	isMasked     bool   // +0xf8
}

// miniProgressBarLayout size=24 bytes
type miniProgressBarLayout struct {
	fraction  float64 // +0x0
	barWidth  float32 // +0x8
	barHeight float32 // +0xc
	fillWidth float32 // +0x10
}

// statusTextButton size=168 bytes
type statusTextButton struct {
	widget.BaseWidget                     // +0x0
	Status            string              // +0x38
	OnTapped          func()              // +0x48
	hovered           bool                // +0x50
	palette           shared.ThemePalette // +0x58
	bg                *canvas.Rectangle   // +0x98
	text              *canvas.Text        // +0xa0
}

// switchTextButton size=176 bytes
type switchTextButton struct {
	widget.BaseWidget                     // +0x0
	Text              string              // +0x38
	OnTapped          func()              // +0x48
	hovered           bool                // +0x50
	palette           shared.ThemePalette // +0x58
	disabled          bool                // +0x98
	bg                *canvas.Rectangle   // +0xa0
	text              *canvas.Text        // +0xa8
}

// matrixQuotaCell size=184 bytes
type matrixQuotaCell struct {
	container        *v2.Container          // +0x0
	barContainer     *v2.Container          // +0x8
	layout           *miniProgressBarLayout // +0x10
	bgTrack          *canvas.Rectangle      // +0x18
	fillBar          *canvas.Rectangle      // +0x20
	pctText          *canvas.Text           // +0x28
	timeText         *canvas.Text           // +0x30
	isWeekly         bool                   // +0x38
	onResetExpired   func()                 // +0x40
	refreshTriggered bool                   // +0x48
	lastResetTime    time.Time              // +0x50
	initialized      bool                   // +0x68
	lastPct          string                 // +0x70
	lastPctColor     color.Color            // +0x80
	lastTime         string                 // +0x90
	lastFillW        float32                // +0xa0
	lastFillColor    color.Color            // +0xa8
}

// CodexCardWidget size=440 bytes
type CodexCardWidget struct {
	ResetsBtn       *resetsTextButton         // +0x0
	resetBusy       bool                      // +0x8
	QuotaData       *telemetry.CodexQuotaData // +0x10
	quotaInfo       *quotaInfoRegion          // +0x18
	Email           string                    // +0x20
	Status          string                    // +0x30
	IsActive        bool                      // +0x40
	HasToken        bool                      // +0x41
	Root            v2.CanvasObject           // +0x48
	Cell5h          *matrixQuotaCell          // +0x58
	CellWeek        *matrixQuotaCell          // +0x60
	TierText        *canvas.Text              // +0x68
	ModelText       *canvas.Text              // +0x70
	Col5hHeader     *canvas.Text              // +0x78
	ColWeekHeader   *canvas.Text              // +0x80
	CardBg          *canvas.Rectangle         // +0x88
	RefreshBtn      *widget.Button            // +0x90
	StatusBtn       *statusTextButton         // +0x98
	DeleteBtn       *widget.Button            // +0xa0
	DeleteContainer *v2.Container             // +0xa8
	ActionSlot      *v2.Container             // +0xb0
	ActionCluster   *v2.Container             // +0xb8
	TopRow          *v2.Container             // +0xc0
	EmailLabel      *emailLabelWithTooltip    // +0xc8
	OnSwitch        func(string)              // +0xd0
	OnRefreshSingle func(string)              // +0xd8
	OnToggle        func(string)              // +0xe0
	OnDelete        func(string)              // +0xe8
	OnConsumeReset  func(string)              // +0xf0
	switchBtn       *switchTextButton         // +0xf8
	statusBadge     *canvas.Text              // +0x100
	statusBadgeWrap *v2.Container             // +0x108
	actionMode      uint8                     // +0x110
	actionLang      string                    // +0x118
	actionPalette   shared.ThemePalette       // +0x128
	lastPalette     shared.ThemePalette       // +0x168
	lastLocale      string                    // +0x1a8
}

// Symbol: as-auto-switcher/ui/codex.formatFraction
// Source: ui/codex/card.go:51 (VA: 0x140a39860, Size: 320 bytes)
func formatFraction(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 51
	// line 52
	// line 55
	// line 52
	// line 58
	// line 61
	// line 62
	// line 63
	v1 := fmt.Sprintf("%.0f%%", 6, 1, arg5)
	_ = v1
	return
	// line 65
	v2 := fmt.Sprintf("%.1f%%", 6, 1, arg5)
	_ = v2
	return
	// line 59
	return
	// line 56
	return
	// line 53
	return
	// line 51
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.formatCountdown
// Source: ui/codex/card.go:68 (VA: 0x140a399a0, Size: 960 bytes)
func formatCountdown(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 68
	// line 267
	if arg0 != nil {
		goto L_004c
	}
	// line 69
	if arg1 != nil {
		goto L_004c
	}
	// line 70
	return
L_004c:
	// line 72
	v1 := time.Until("--", 2, arg2, arg3, arg4, arg5)
	_ = v1
	// line 73
	if v1 <= nil {
		goto L_034f
	}
	// line 267
	// line 80
	// line 72
	// line 1106
	// line 1107
	// line 85
	// line 86
	// line 1099
	// line 86
	// line 1099
	// line 1100
	// line 87
	// line 88
	v2 := fmt.Sprintf("(%dd %02dh %02dm)", 17, 3, arg5)
	_ = v2
	return
	// line 72
	// line 1105
	// line 1106
	// line 1107
	// line 81
	// line 1098
	// line 1099
	// line 1100
	// line 82
	// line 83
	v3 := fmt.Sprintf("(%02dh %02dm)", 13, 2, arg5)
	_ = v3
	return
L_034f:
	// line 74
	v4 := i18n.Current(v3, 2, arg5)
	_ = v4
	// line 75
	// line 76
	return
	// line 74
	// line 78
	return
	// line 68
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.lightenColor
// Source: ui/codex/card.go:102 (VA: 0x140a39d60, Size: 96 bytes)
func lightenColor(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 102
	// line 93
	if arg0 <= 255 {
		goto L_0016
	}
	// line 102
	goto L_001d
L_0016:
	// line 96
	if -1 >= nil {
		goto L_001d
	}
L_001d:
	// line 103
	// line 93
	if arg1 <= 255 {
		goto L_0034
	}
	// line 103
	goto L_003b
L_0034:
	// line 96
	if -1 >= nil {
		goto L_003b
	}
L_003b:
	// line 104
	// line 93
	if arg2 <= 255 {
		goto L_0052
	}
	// line 104
	goto L_0059
L_0052:
	// line 96
	if -1 >= nil {
		goto L_0059
	}
L_0059:
	// line 101
	return
}

// Symbol: as-auto-switcher/ui/codex.newSwitchTextButton
// Source: ui/codex/card.go:132 (VA: 0x140a39dc0, Size: 736 bytes)
func newSwitchTextButton(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 132
	// line 26
	// line 133
	v1 := i18n.Current(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 134
	v2 := new(struct{})
	_ = v2
	// line 135
	// line 137
	// line 135
	// line 137
	// line 135
	// line 136
	// line 137
	// line 135
	// line 137
	// line 135
	// line 136
	// line 137
	// line 139
	// line 94
	v3 := new(struct{})
	_ = v3
	// line 95
	// line 139
	// line 95
	goto L_0178
	// line 139
	// line 95
	// line 139
L_0178:
	// line 95
	// line 139
	// line 140
	// line 141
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
	// line 141
	goto L_023e
L_023e:
	// line 142
	// line 143
	// line 144
	// line 145
	// line 153
	// line 26
	// line 30
	// line 146
	return
	// line 132
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*switchTextButton).SetText
// Source: ui/codex/card.go:149 (VA: 0x140a3a0a0, Size: 384 bytes)
// Recovered signature: func(string)
func (r *switchTextButton) SetText(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 149
	// line 150
	if r == nil {
		goto L_0135
	}
	// line 153
	if arg2 != nil {
		goto L_00c3
	}
	// line 150
	// line 153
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
	// line 156
	// line 153
	// line 156
	// line 153
	goto L_00a0
L_0094:
	// line 156
L_00a0:
	// line 153
	if 1 != nil {
		goto L_00ae
	}
	// line 156
	// line 153
	goto L_00c3
L_00ae:
	// line 154
	return
L_00b4:
	// line 156
L_00c3:
	r.Text = arg1
	// line 157
	if r.text == nil {
		goto L_012a
	}
	// line 158
	// line 159
	// line 75
	v1 := canvas.Refresh(r, r.text, arg3, arg2, arg5)
	_ = v1
	// line 161
L_012a:
	v2 := r.Refresh(arg3, arg2, arg5)
	_ = v2
	// line 162
	return
L_0135:
	// line 151
	return
	// line 149
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*switchTextButton).SetDisabled
// Source: ui/codex/card.go:164 (VA: 0x140a3a220, Size: 96 bytes)
// Recovered signature: func(bool)
func (r *switchTextButton) SetDisabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 164
	// line 165
	if r == nil {
		goto L_0034
	}
	if r.disabled == arg1 {
		goto L_0034
	}
	// line 168
	r.disabled = arg1
	// line 165
	// line 169
	if arg1 == nil {
		goto L_0029
	}
	// line 170
	r.hovered = 0
L_0029:
	// line 172
	v1 := r.Refresh(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 173
	return
L_0034:
	// line 166
	return
	// line 164
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*switchTextButton).SetPalette
// Source: ui/codex/card.go:175 (VA: 0x140a3a280, Size: 192 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *switchTextButton) SetPalette(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 175
	// line 176
	if r == nil {
		goto L_0033
	}
	// line 1
	if r == nil {
		goto L_0039
	}
L_0033:
	// line 177
	return
L_0039:
	// line 179
	// line 180
	v1 := r.Refresh(arg3, arg4, arg5)
	_ = v1
	// line 181
	return
	// line 175
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*switchTextButton).CreateRenderer
// Source: ui/codex/card.go:183 (VA: 0x140a3a340, Size: 576 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *switchTextButton) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 183
	// line 185
	// line 184
	// line 103
	// line 12
	goto L_00b7
L_00b7:
	// line 184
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
	// line 185
	return
	// line 183
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*switchTextButton).Refresh
// Source: ui/codex/card.go:188 (VA: 0x140a3a580, Size: 864 bytes)
// Recovered signature: func()
func (r *switchTextButton) Refresh(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 188
	// line 189
	if r.disabled == 0 {
		goto L_013c
	}
	// line 190
	if r.text == nil {
		goto L_00ca
	}
	// line 191
	// line 192
	// line 194
	// line 195
	// line 75
	v1 := canvas.Refresh(r.text, r, arg3, arg5)
	_ = v1
	// line 197
L_00ca:
	if r.bg == 0 {
		goto L_0131
	}
	// line 198
	// line 199
	// line 76
	v2 := canvas.Refresh(r.bg, r, arg3, arg5)
	_ = v2
	// line 201
L_0131:
	v3 := r.Refresh(arg3, arg5)
	_ = v3
	// line 202
	return
L_013c:
	// line 205
	// line 206
	// line 207
	// line 209
	// line 210
	v4 := lightenColor(35)
	_ = v4
	goto L_0253
	// line 212
	// line 214
L_0253:
	// line 75
	v5 := canvas.Refresh(r.text, r)
	_ = v5
	// line 216
	if r.bg == 0 {
		goto L_033a
	}
	// line 217
	if r.hovered == 0 {
		goto L_02e2
	}
	// line 219
	// line 220
	// line 218
	goto L_0322
L_02e2:
	// line 225
L_0322:
	// line 227
	// line 76
	v6 := canvas.Refresh(r.bg, r, r.text)
	_ = v6
	// line 229
L_033a:
	v7 := r.Refresh(r.text)
	_ = v7
	// line 230
	return
	// line 188
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*switchTextButton).Tapped
// Source: ui/codex/card.go:232 (VA: 0x140a3a8e0, Size: 96 bytes)
// Recovered signature: func(*v2.PointEvent)
func (r *switchTextButton) Tapped(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 232
	// line 233
	if r.disabled != 0 {
		goto L_0024
	}
	// line 236
	if r.OnTapped == nil {
		goto L_0022
	}
	// line 237
L_0022:
	// line 239
	return
L_0024:
	// line 234
	return
	// line 232
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*switchTextButton).MouseIn
// Source: ui/codex/card.go:241 (VA: 0x140a3a940, Size: 96 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *switchTextButton) MouseIn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 241
	// line 242
	if r.disabled == 0 {
		goto L_001d
	}
	// line 243
	return
L_001d:
	// line 245
	r.hovered = 1
	// line 246
	v1 := r.Refresh(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 247
	return
	// line 241
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*switchTextButton).MouseOut
// Source: ui/codex/card.go:249 (VA: 0x140a3a9a0, Size: 64 bytes)
// Recovered signature: func()
func (r *switchTextButton) MouseOut(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 249
	// line 250
	if r.disabled == 0 {
		goto L_001d
	}
	// line 251
	return
L_001d:
	// line 253
	r.hovered = 0
	// line 254
	v1 := r.Refresh(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 255
	return
	// line 249
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*switchTextButton).MouseMoved
// Source: ui/codex/card.go:257 (VA: 0x140a3a9e0, Size: 32 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *switchTextButton) MouseMoved(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 257
	return
}

// Symbol: as-auto-switcher/ui/codex.(*switchTextButton).Cursor
// Source: ui/codex/card.go:260 (VA: 0x140a3aa00, Size: 64 bytes)
// Recovered signature: func() desktop.Cursor
func (r *switchTextButton) Cursor(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 260
	if r.disabled == 0 {
		goto L_0018
	}
	// line 261
	return
L_0018:
	// line 263
	return
}

// Symbol: as-auto-switcher/ui/codex.(*switchTextButton).IsDisabled
// Source: ui/codex/card.go:267 (VA: 0x140a3aa40, Size: 32 bytes)
// Recovered signature: func() bool
func (r *switchTextButton) IsDisabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 267
	return
}

// Symbol: as-auto-switcher/ui/codex.newStatusTextButton
// Source: ui/codex/card.go:292 (VA: 0x140a3aa60, Size: 864 bytes)
func newStatusTextButton(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 292
	// line 294
	// line 293
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 294
	// line 297
	v3 := new(struct{})
	_ = v3
	// line 298
	// line 300
	// line 298
	// line 300
	// line 298
	// line 299
	// line 300
	// line 298
	// line 300
	// line 298
	// line 299
	// line 300
	// line 302
	// line 94
	v4 := new(struct{})
	_ = v4
	// line 95
	// line 302
	// line 95
	goto L_0159
	// line 302
	// line 95
	// line 302
L_0159:
	// line 95
	// line 302
	// line 303
	// line 306
	// line 307
	if 2 != 3 {
		goto L_01f6
	}
	// line 309
	goto L_0202
	// line 307
	goto L_0202
	goto L_0202
L_01f6:
L_0202:
	// line 312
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
	// line 312
	goto L_02b5
L_02b5:
	// line 313
	// line 314
	// line 315
	// line 316
	// line 153
	// line 26
	// line 30
	// line 317
	return
	// line 292
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*statusTextButton).CreateRenderer
// Source: ui/codex/card.go:320 (VA: 0x140a3adc0, Size: 576 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *statusTextButton) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 320
	// line 322
	// line 321
	// line 103
	// line 12
	goto L_00b7
L_00b7:
	// line 321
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
	// line 322
	return
	// line 320
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*statusTextButton).Refresh
// Source: ui/codex/card.go:325 (VA: 0x140a3b000, Size: 800 bytes)
// Recovered signature: func()
func (r *statusTextButton) Refresh(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 325
	// line 327
	// line 326
	v1 := strings.TrimSpace(r.Status, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, r.Status, arg3, arg4, arg5)
	_ = v2
	// line 327
	// line 330
	r.Status = v2
	// line 332
	// line 334
	if 2 != 3 {
		goto L_00ea
	}
	// line 335
	// line 336
	goto L_00f6
	// line 334
	goto L_00f6
	goto L_00f6
L_00ea:
L_00f6:
	// line 339
	if r.text == nil {
		goto L_0230
	}
	// line 340
	// line 339
	// line 340
	// line 341
	if r.hovered == 0 {
		goto L_01ac
	}
	// line 342
	v3 := lightenColor(35)
	_ = v3
	goto L_0207
L_01ac:
	// line 344
	// line 346
L_0207:
	// line 75
	v4 := canvas.Refresh(r.text, r)
	_ = v4
	// line 350
	// line 348
	// line 350
L_0230:
	// line 348
	if r.bg == 0 {
		goto L_02f6
	}
	// line 349
	if r.hovered == 0 {
		goto L_029e
	}
	// line 350
	goto L_02de
L_029e:
	// line 357
L_02de:
	// line 359
	// line 76
	v5 := canvas.Refresh(r.bg, r)
	_ = v5
	// line 361
L_02f6:
	v6 := r.Refresh()
	_ = v6
	// line 362
	return
	// line 325
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*statusTextButton).SetStatus
// Source: ui/codex/card.go:364 (VA: 0x140a3b320, Size: 448 bytes)
// Recovered signature: func(string)
func (r *statusTextButton) SetStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 364
	// line 365
	if r == nil {
		goto L_017f
	}
	// line 368
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 369
	// line 373
	if 2 != 3 {
		goto L_009e
	}
	goto L_00aa
	goto L_00aa
	goto L_00aa
L_009e:
L_00aa:
	// line 376
	if 2 != nil {
		goto L_0150
	}
	// line 372
	// line 376
	if r.Status == nil {
		goto L_0141
	}
	if r.text == nil {
		goto L_0122
	}
	goto L_0127
	// line 379
	// line 376
	goto L_0127
L_0122:
L_0127:
	if 1 != nil {
		goto L_013a
	}
	// line 379
	// line 376
	goto L_0150
L_013a:
	// line 377
	return
L_0141:
	// line 379
L_0150:
	r.Status = v2
	// line 380
	v3 := r.Refresh(2, r.Status, arg5)
	_ = v3
	// line 381
	return
L_017f:
	// line 366
	return
	// line 364
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*statusTextButton).SetPalette
// Source: ui/codex/card.go:383 (VA: 0x140a3b4e0, Size: 192 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *statusTextButton) SetPalette(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 383
	// line 384
	if r == nil {
		goto L_0033
	}
	if r == nil {
		goto L_0039
	}
L_0033:
	// line 385
	return
L_0039:
	// line 387
	// line 388
	v1 := r.Refresh(arg3, arg4, arg5)
	_ = v1
	// line 389
	return
	// line 383
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*statusTextButton).Tapped
// Source: ui/codex/card.go:391 (VA: 0x140a3b5a0, Size: 64 bytes)
// Recovered signature: func(*v2.PointEvent)
func (r *statusTextButton) Tapped(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 391
	// line 392
	if r.OnTapped == nil {
		goto L_0018
	}
	// line 393
L_0018:
	// line 395
	return
	// line 391
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*statusTextButton).MouseIn
// Source: ui/codex/card.go:397 (VA: 0x140a3b5e0, Size: 64 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *statusTextButton) MouseIn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 397
	// line 398
	r.hovered = 1
	// line 399
	v1 := r.Refresh(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 400
	return
	// line 397
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*statusTextButton).MouseOut
// Source: ui/codex/card.go:402 (VA: 0x140a3b620, Size: 64 bytes)
// Recovered signature: func()
func (r *statusTextButton) MouseOut(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 402
	// line 403
	r.hovered = 0
	// line 404
	v1 := r.Refresh(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 405
	return
	// line 402
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*statusTextButton).MouseMoved
// Source: ui/codex/card.go:407 (VA: 0x140a3b660, Size: 32 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *statusTextButton) MouseMoved(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 407
	return
}

// Symbol: as-auto-switcher/ui/codex.(*statusTextButton).Cursor
// Source: ui/codex/card.go:410 (VA: 0x140a3b680, Size: 32 bytes)
// Recovered signature: func() desktop.Cursor
func (r *statusTextButton) Cursor(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 410
	return
}

// Symbol: as-auto-switcher/ui/codex.(*statusTextButton).LabelText
// Source: ui/codex/card.go:414 (VA: 0x140a3b6a0, Size: 32 bytes)
// Recovered signature: func() string
func (r *statusTextButton) LabelText(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 414
	if r == nil {
		goto L_001a
	}
	if r.text == nil {
		goto L_001a
	}
	// line 417
	return
L_001a:
	// line 415
	return
}

// Symbol: as-auto-switcher/ui/codex.(*emailLabelWithTooltip).MouseIn
// Source: ui/codex/card.go:451 (VA: 0x140a3b6c0, Size: 160 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *emailLabelWithTooltip) MouseIn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 451
	// line 445
	if r.isMasked != 0 {
		goto L_0027
	}
	// line 448
	// line 452
	goto L_0057
L_0027:
	// line 445
	// line 446
	v1 := shared.MaskEmail(r.fullText, arg4, arg5)
	_ = v1
	// line 452
L_0057:
	v2 := shared.ShowTooltip(r, v1, arg4, arg5)
	_ = v2
	// line 453
	return
	// line 451
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*emailLabelWithTooltip).MouseMoved
// Source: ui/codex/card.go:455 (VA: 0x140a3b760, Size: 96 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *emailLabelWithTooltip) MouseMoved(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 455
	// line 456
	v1 := shared.MoveTooltip(r, arg2, arg3, arg4, arg5)
	_ = v1
	// line 457
	return
	// line 455
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*emailLabelWithTooltip).MouseOut
// Source: ui/codex/card.go:459 (VA: 0x140a3b7c0, Size: 64 bytes)
// Recovered signature: func()
func (r *emailLabelWithTooltip) MouseOut(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 459
	// line 460
	v1 := shared.HideTooltip(r, arg2, arg3, arg4, arg5)
	_ = v1
	// line 461
	return
	// line 459
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*miniProgressBarLayout).Layout
// Source: ui/codex/card.go:474 (VA: 0x140a3b800, Size: 416 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *miniProgressBarLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 474
	// line 475
	if arg2 == nil {
		goto L_0130
	}
	// line 478
	// line 480
	if arg2 <= nil {
		goto L_004a
	}
	// line 481
	goto L_004d
L_004a:
L_004d:
	// line 475
	// line 483
	// line 475
	// line 478
	// line 483
	// line 484
	// line 486
	if arg2 <= 1 {
		goto L_012a
	}
	// line 488
	if arg2 < 1 {
		goto L_00e2
	}
	// line 490
	if arg2 <= 1 {
		goto L_00d2
	}
L_00d2:
	// line 493
	goto L_00e5
L_00e2:
L_00e5:
	// line 495
	// line 496
L_012a:
	// line 498
	return
L_0130:
	// line 476
	return
	// line 474
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*miniProgressBarLayout).MinSize
// Source: ui/codex/card.go:501 (VA: 0x140a3b9a0, Size: 32 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *miniProgressBarLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 501
	return
}

// Symbol: as-auto-switcher/ui/codex.(*matrixStackedCellLayout).MinSize
// Source: ui/codex/card.go:508 (VA: 0x140a3b9c0, Size: 384 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *matrixStackedCellLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 508
	// line 509
	// line 510
	// line 513
	// line 515
	goto L_0045
L_003e:
L_0045:
	if arg2 <= nil {
		goto L_0114
	}
	// line 516
	// line 515
	// line 516
	goto L_0072
	// line 518
L_0072:
	// line 516
	// line 201
	// line 517
	goto L_003e
	// line 518
	// line 515
	// line 519
	// line 515
	// line 520
	v1 := arg1.MinSize(arg2, arg3)
	_ = v1
	goto L_00e6
	// line 515
	// line 522
	v2 := arg2.MinSize(arg3)
	_ = v2
L_00e6:
	// line 515
	// line 528
	goto L_003e
L_0114:
	// line 515
	// line 527
	// line 528
	// line 531
	// line 534
	return
	// line 508
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*matrixStackedCellLayout).Layout
// Source: ui/codex/card.go:537 (VA: 0x140a3bb40, Size: 1184 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *matrixStackedCellLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 537
	// line 538
	if arg2 == nil {
		goto L_003f
	}
	// line 541
	// line 542
	if arg2 < nil {
		goto L_0030
	}
L_0030:
	// line 550
	// line 538
	// line 550
	goto L_0052
L_003f:
	// line 539
	return
L_0045:
	// line 550
L_0052:
	if arg2 <= nil {
		goto L_00d3
	}
	// line 551
	// line 550
	// line 551
	goto L_007a
	// line 553
L_007a:
	// line 551
	// line 552
	goto L_0045
	// line 553
	// line 554
	// line 557
	goto L_0045
	// line 553
	goto L_0045
L_00d3:
	// line 562
	// line 567
	// line 562
	goto L_00f8
	// line 563
	// line 564
	goto L_00f8
L_00f8:
	// line 567
	if 0 != nil {
		goto L_0120
	}
	if arg2 < 2 {
		goto L_0120
	}
	// line 568
	// line 569
	goto L_0120
L_0120:
	// line 572
	if 0 != nil {
		goto L_013b
	}
	if arg2 < 3 {
		goto L_013b
	}
	// line 573
	// line 574
	goto L_013e
	// line 573
	goto L_013e
L_013b:
	// line 578
L_013e:
	// line 538
	// line 578
	// line 547
	// line 572
	// line 578
	if 0 == nil {
		goto L_022a
	}
	// line 567
	// line 579
	v1 := arg2.MinSize()
	_ = v1
	// line 580
	// line 581
	if 0 <= nil {
		goto L_018d
	}
L_018d:
	// line 43
	// line 584
	// line 49
	if 0 != nil {
		goto L_01ab
	}
	// line 43
	// line 49
	if 0 != nil {
		goto L_01ab
	}
L_01ab:
	// line 53
	// line 38
	// line 55
	v2 := canvas.repaint(v1, arg2)
	_ = v2
	// line 63
	// line 585
	// line 60
	if 0 != nil {
		goto L_01f3
	}
	// line 63
	// line 60
	if 0 != nil {
		goto L_01f3
	}
L_01f3:
	// line 64
	// line 48
	// line 65
	v3 := canvas.Refresh(v2, arg2)
	_ = v3
	// line 60
	// line 604
	// line 591
	// line 60
	// line 595
L_022a:
	// line 591
	if 0 == nil {
		goto L_0385
	}
	// line 201
	// line 591
	// line 118
	// line 594
	// line 118
	// line 122
	// line 123
	v4 := fyne.repaint(arg2)
	_ = v4
	// line 595
	v5 := arg2.Resize()
	_ = v5
	// line 597
	if 0 == nil {
		goto L_0438
	}
	// line 598
	v6 := arg2.MinSize()
	_ = v6
	// line 599
	v7 := arg2.MinSize()
	_ = v7
	// line 600
	// line 601
	// line 43
	// line 600
	// line 49
	if 0 != nil {
		goto L_031d
	}
	// line 43
	// line 49
	if 0 != nil {
		goto L_031d
	}
L_031d:
	// line 53
	// line 38
	// line 55
	v8 := canvas.repaint(v7, arg2)
	_ = v8
	// line 63
	// line 60
	// line 63
	// line 60
	if 0 != nil {
		goto L_0366
	}
	// line 63
	// line 60
	if 0 != nil {
		goto L_0366
	}
L_0366:
	// line 64
	// line 48
	// line 65
	v9 := canvas.Refresh(v8, arg2)
	_ = v9
	// line 602
	goto L_0438
L_0385:
	// line 604
	if v9 == nil {
		goto L_0438
	}
	// line 605
	v10 := v9.MinSize(arg2)
	_ = v10
	// line 606
	// line 43
	// line 606
	// line 607
	// line 49
	if v9 != nil {
		goto L_03de
	}
	// line 43
	// line 49
	if v9 != nil {
		goto L_03de
	}
L_03de:
	// line 53
	// line 38
	// line 55
	v11 := canvas.repaint(v10, arg2)
	_ = v11
	// line 63
	// line 60
	// line 63
	// line 608
	// line 60
	if v9 != nil {
		goto L_0422
	}
	// line 63
	// line 60
	if v9 != nil {
		goto L_0422
	}
L_0422:
	// line 64
	// line 48
	// line 65
	v12 := canvas.Refresh(v11, arg2)
	_ = v12
L_0438:
	// line 610
	return
	// line 537
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*matrixStackedModelCellLayout).MinSize
// Source: ui/codex/card.go:615 (VA: 0x140a3bfe0, Size: 32 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *matrixStackedModelCellLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 615
	return
}

// Symbol: as-auto-switcher/ui/codex.(*matrixStackedModelCellLayout).Layout
// Source: ui/codex/card.go:618 (VA: 0x140a3c000, Size: 288 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *matrixStackedModelCellLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 618
	// line 619
	if arg2 == nil {
		goto L_00b5
	}
	// line 622
	// line 623
	// line 624
	// line 625
	if arg2 <= nil {
		goto L_007d
	}
L_007d:
	// line 628
	// line 629
	// line 630
	return
L_00b5:
	// line 620
	return
	// line 618
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.newMatrixQuotaCell
// Source: ui/codex/card.go:653 (VA: 0x140a3c120, Size: 1632 bytes)
func newMatrixQuotaCell(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 653
	// line 83
	// line 658
	// line 94
	v1 := new(struct{})
	_ = v1
	// line 95
	goto L_006f
L_006f:
	// line 94
	// line 95
	// line 659
	// line 63
	// line 660
	// line 83
	// line 63
	// line 83
	// line 87
	// line 48
	// line 89
	v2 := canvas.Refresh(v1, arg3, arg4, arg5)
	_ = v2
	// line 662
	// line 94
	v3 := new(struct{})
	_ = v3
	// line 95
	goto L_0111
L_0111:
	// line 94
	// line 95
	// line 663
	// line 63
	// line 664
	// line 83
	// line 63
	// line 83
	// line 87
	// line 48
	// line 89
	v4 := canvas.Refresh(v3, arg3, arg4, arg5)
	_ = v4
	// line 666
	// line 667
	// line 668
	// line 669
	// line 670
	// line 673
	goto L_01ed
L_01ed:
	// line 12
	goto L_024a
L_024a:
	// line 675
	// line 83
	v5 := theme.TextSize(24, v3, v1, arg5)
	_ = v5
	// line 80
	v6 := new(struct{})
	_ = v6
	// line 81
	goto L_02b9
L_02b9:
	// line 80
	// line 81
	// line 82
	// line 677
	// line 82
	// line 676
	// line 677
	// line 679
	// line 83
	v7 := theme.TextSize(v3, v1, arg5)
	_ = v7
	// line 80
	v8 := new(struct{})
	_ = v8
	// line 81
	goto L_034f
L_034f:
	// line 80
	// line 81
	// line 82
	// line 680
	// line 682
	goto L_03ec
L_03ec:
	// line 12
	goto L_045b
L_045b:
	// line 684
	v9 := new(struct{})
	_ = v9
	// line 685
	// line 686
	// line 687
	// line 688
	// line 689
	// line 690
	// line 691
	// line 685
	goto L_04f6
	// line 686
	// line 687
	// line 688
	// line 689
	// line 690
	// line 691
L_04f6:
	// line 684
	// line 685
	// line 686
	// line 687
	// line 688
	// line 689
	// line 690
	// line 691
	// line 692
	// line 693
	// line 694
	// line 695
	// line 696
	// line 695
	// line 696
	// line 695
	// line 696
	// line 697
	// line 698
	// line 684
	return
	// line 653
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*matrixQuotaCell).update
// Source: ui/codex/card.go:703 (VA: 0x140a3c780, Size: 2400 bytes)
// Recovered signature: func(float64, time.Time, bool)
func (r *matrixQuotaCell) update(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 703
	// line 704
	if r == nil {
		goto L_08f6
	}
	// line 716
	// line 725
	// line 730
	// line 704
	// line 42
	// line 45
	// line 46
	// line 731
	goto L_00d0
	// line 48
	// line 731
	goto L_00d0
	// line 43
L_00d0:
	// line 731
	// line 732
	v1 := formatFraction(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 734
	// line 267
	if arg1 != nil {
		goto L_012b
	}
	// line 737
	if arg2 == nil {
		goto L_0226
	}
	goto L_0130
L_012b:
	// line 738
L_0130:
	v2 := arg1.Equal(arg2, arg3, r.lastResetTime)
	_ = v2
	if v2 != nil {
		goto L_01c4
	}
	// line 739
	r.lastResetTime = arg1
	goto L_01a0
L_01a0:
	// line 741
	v3 := time.Until(arg1, arg2, arg3, r.lastResetTime)
	_ = v3
	if v3 <= nil {
		goto L_01bc
	}
	// line 742
	r.refreshTriggered = 0
	goto L_01c4
L_01bc:
	// line 746
L_01c4:
	// line 745
	v4 := time.Until(arg1, arg2, arg3, r.lastResetTime)
	_ = v4
	// line 746
	if v4 > nil {
		goto L_0214
	}
	if r.refreshTriggered != 0 {
		goto L_021c
	}
	// line 747
	r.refreshTriggered = 1
	// line 748
	if r.onResetExpired == nil {
		goto L_021c
	}
	// line 749
	// line 753
	// line 749
	goto L_021c
L_0214:
	// line 753
L_021c:
L_0226:
	v5 := formatCountdown(arg1, arg2, arg3, r.isWeekly, r)
	_ = v5
	// line 756
	// line 753
	goto L_02c1
	// line 719
	// line 721
	// line 756
L_02c1:
	if r.initialized == 0 {
		goto L_034e
	}
	// line 757
	goto L_0351
	// line 773
	// line 759
	// line 758
	// line 774
	// line 758
	// line 760
	// line 765
	// line 757
	// line 768
	// line 757
	goto L_0351
L_034e:
L_0351:
	if 0 == nil {
		goto L_0429
	}
	// line 758
	if r.lastPctColor == arg7 {
		goto L_0372
	}
	goto L_03c1
L_0372:
	// line 773
	// line 759
	// line 775
	// line 774
	// line 759
	// line 760
	// line 765
	// line 758
	// line 768
L_03c1:
	// line 758
	if 0 == nil {
		goto L_0424
	}
	// line 759
	goto L_0433
	// line 773
	// line 787
	// line 779
	// line 775
	// line 774
	// line 760
	// line 765
	// line 759
	// line 768
	// line 759
	goto L_0433
L_0424:
	// line 758
	goto L_0433
L_0429:
L_0433:
	// line 759
	if 0 == nil {
		goto L_04b5
	}
	// line 760
	if 0 != nil {
		goto L_04b5
	}
	// line 761
	if r.lastFillColor == arg7 {
		goto L_0459
	}
	goto L_04a7
L_0459:
	// line 773
	// line 787
	// line 779
	// line 775
	// line 774
	// line 765
	// line 767
	// line 765
	// line 761
	// line 768
L_04a7:
	// line 761
	if 0 == nil {
		goto L_04b5
	}
	// line 762
	return
L_04b5:
	// line 765
	// line 767
	if r.initialized == 0 {
		goto L_0542
	}
	if r.initialized != 0 {
		goto L_04d5
	}
L_04d5:
	goto L_0548
	if r.lastFillColor == arg7 {
		goto L_04f1
	}
	goto L_0548
L_04f1:
	// line 773
	// line 787
	// line 779
	// line 775
	// line 774
	// line 768
	// line 83
	// line 767
	// line 768
	// line 767
	goto L_0548
L_0542:
L_0548:
	if 1 == nil {
		goto L_060a
	}
	// line 768
	// line 83
	// line 768
	// line 769
	// line 83
	// line 769
	// line 83
	// line 63
	// line 83
	// line 87
	// line 48
	// line 89
	v6 := canvas.Refresh(r.fillBar, 3, v1, r)
	_ = v6
	// line 770
	// line 76
	v7 := canvas.Refresh(v6, r.fillBar, 3, v1, r)
	_ = v7
	// line 789
	// line 773
	// line 787
	// line 779
	// line 775
	// line 774
	// line 773
	// line 788
L_060a:
	// line 773
	if r.initialized == 0 {
		goto L_0666
	}
	goto L_066c
	// line 774
	// line 787
	// line 779
	// line 775
	// line 774
	// line 773
	// line 788
	// line 773
	// line 789
	// line 773
	goto L_066c
L_0666:
L_066c:
	if 1 != nil {
		goto L_06d9
	}
	if r.lastPctColor == r.layout {
		goto L_0685
	}
	goto L_06d0
L_0685:
	// line 774
	// line 787
	// line 779
	// line 775
	// line 774
	// line 788
	// line 773
	// line 789
L_06d0:
	// line 773
	if 1 == nil {
		goto L_0778
	}
L_06d9:
	// line 774
	// line 788
	// line 774
	// line 775
	// line 776
	// line 75
	v8 := canvas.Refresh(r.pctText, 3, v1, r)
	_ = v8
	// line 789
	// line 785
	// line 787
	// line 779
	// line 786
	// line 785
	// line 779
	// line 788
L_0778:
	// line 779
	if r.timeText == 0 {
		goto L_085e
	}
	if r.initialized == 0 {
		goto L_07eb
	}
	goto L_07f1
	// line 785
	// line 780
	// line 786
	// line 785
	// line 780
	// line 788
	// line 779
	// line 789
	// line 779
	goto L_07f1
L_07eb:
L_07f1:
	if 1 == nil {
		goto L_085e
	}
	// line 780
	// line 781
	// line 75
	v9 := canvas.Refresh(r.timeText, 3, v1, r)
	_ = v9
	// line 789
	// line 785
	// line 787
	// line 786
	// line 785
	// line 784
	// line 788
L_085e:
	// line 784
	r.initialized = 1
	// line 785
	// line 786
	// line 787
	// line 789
	// line 787
	// line 785
	// line 786
	// line 787
	// line 789
	// line 788
	// line 785
	r.lastPct = v1
	// line 786
	// line 787
	r.lastTime = v5
	// line 788
	// line 789
	// line 790
	return
L_08f6:
	// line 705
	return
	// line 703
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*codexMatrixColumnLayout).MinSize
// Source: ui/codex/card.go:795 (VA: 0x140a3d0e0, Size: 192 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *codexMatrixColumnLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 795
	// line 797
	goto L_0030
L_001c:
L_0030:
	// line 798
	// line 799
	goto L_001c
	// line 802
	return
	// line 795
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*codexMatrixColumnLayout).Layout
// Source: ui/codex/card.go:805 (VA: 0x140a3d1a0, Size: 256 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *codexMatrixColumnLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 805
	// line 806
	if arg2 >= 2 {
		goto L_0023
	}
	// line 807
	return
L_0023:
	// line 806
	// line 809
	// line 810
	// line 811
	// line 812
	// line 813
	return
	// line 805
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*codexMatrixTableLayout).MinSize
// Source: ui/codex/card.go:820 (VA: 0x140a3d2a0, Size: 32 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *codexMatrixTableLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 820
	return
}

// Symbol: as-auto-switcher/ui/codex.(*codexMatrixTableLayout).Layout
// Source: ui/codex/card.go:823 (VA: 0x140a3d2c0, Size: 352 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *codexMatrixTableLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 823
	// line 824
	if arg2 < 3 {
		goto L_0101
	}
	// line 828
	if arg2 <= 3 {
		goto L_003f
	}
L_003f:
	// line 824
	// line 836
	// line 837
	// line 838
	// line 841
	// line 842
	// line 845
	// line 846
	// line 847
	return
L_0101:
	// line 825
	return
	// line 823
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.codexPlanColor
// Source: ui/codex/card.go:849 (VA: 0x140a3d420, Size: 352 bytes)
func codexPlanColor(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 849
	// line 850
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToUpper(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 855
	// line 851
	goto L_0115
	// line 850
	// line 855
	// line 851
	// line 852
	return
	// line 853
	goto L_0115
	// line 856
	return
	// line 853
	goto L_0115
	// line 854
	return
L_0115:
	// line 858
	return
	// line 849
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.createCodexMatrixQuotaTableParts
// Source: ui/codex/card.go:862 (VA: 0x140a3d580, Size: 2272 bytes)
func createCodexMatrixQuotaTableParts(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 862
	// line 867
	v1 := strings.ToUpper(arg3, arg4, arg5)
	_ = v1
	// line 871
	// line 868
	// line 871
	v2 := codexPlanColor(v1, arg3, arg4, arg5)
	_ = v2
	// line 83
	v3 := theme.TextSize(v2, arg3, arg4, arg5)
	_ = v3
	// line 80
	v4 := new(struct{})
	_ = v4
	// line 81
	// line 82
	// line 81
	goto L_00e5
	// line 82
L_00e5:
	// line 80
	// line 81
	// line 82
	// line 872
	// line 873
	// line 875
	// line 83
	v5 := theme.TextSize(arg3, arg4, arg5)
	_ = v5
	// line 80
	v6 := new(struct{})
	_ = v6
	// line 81
	goto L_017f
L_017f:
	// line 80
	// line 81
	// line 82
	// line 877
	// line 82
	// line 876
	// line 877
	// line 878
	goto L_0205
L_0205:
	// line 12
	goto L_0272
L_0272:
	// line 879
	goto L_02d5
L_02d5:
	// line 12
	goto L_0350
L_0350:
	// line 881
	// line 885
	// line 83
	v7 := theme.TextSize(arg3, 64, arg5)
	_ = v7
	// line 80
	v8 := new(struct{})
	_ = v8
	// line 81
	// line 882
	// line 885
	// line 81
	goto L_0402
	// line 82
L_0402:
	// line 80
	// line 81
	// line 82
	// line 886
	// line 887
	// line 888
	v9 := newMatrixQuotaCell()
	_ = v9
	// line 889
	goto L_04d2
L_04d2:
	// line 12
	goto L_0568
L_0568:
	// line 891
	// line 895
	// line 83
	v10 := theme.TextSize(v9)
	_ = v10
	// line 80
	v11 := new(struct{})
	_ = v11
	// line 81
	// line 892
	// line 895
	// line 81
	goto L_0616
	// line 82
L_0616:
	// line 80
	// line 81
	// line 82
	// line 896
	// line 897
	// line 898
	v12 := newMatrixQuotaCell(1)
	_ = v12
	// line 899
	goto L_06e4
L_06e4:
	// line 12
	goto L_077c
L_077c:
	// line 901
	goto L_07f3
L_07f3:
	// line 12
	goto L_0870
L_0870:
	// line 902
	// line 868
	return
	// line 862
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexCardWidget).applyActionSlot
// Source: ui/codex/card.go:975 (VA: 0x140a3de60, Size: 2752 bytes)
func (r *CodexCardWidget) applyActionSlot(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 975
	// line 976
	if r == nil {
		goto L_0a81
	}
	if r.ActionSlot == 0 {
		goto L_0a81
	}
	// line 982
	if r.IsActive == 0 {
		goto L_0054
	}
	// line 984
	goto L_00b7
L_0054:
	// line 985
	if r.HasToken == 0 {
		goto L_00a2
	}
	// line 988
	// line 990
	goto L_00b7
	// line 993
	goto L_00b7
L_00a2:
	// line 987
L_00b7:
	// line 976
	// line 996
	if r.actionMode != 2 {
		goto L_0109
	}
	goto L_010b
	// line 1012
	// line 1001
	// line 1030
	// line 996
	// line 1022
	// line 996
	goto L_010b
L_0109:
L_010b:
	if r == nil {
		goto L_014a
	}
	// line 997
	return
L_014a:
	// line 1022
	// line 1012
	// line 1001
	// line 1030
	// line 1001
	if 2 == 1 {
		goto L_0175
	}
	if 2 != 2 {
		goto L_0645
	}
L_0175:
	// line 1002
	// line 1003
	if 2 != 1 {
		goto L_01bb
	}
	// line 1004
L_01bb:
	// line 1006
	if r.statusBadge == nil {
		goto L_0385
	}
	// line 1012
	goto L_022a
	// line 1013
	// line 1040
	// line 1013
	// line 1012
L_022a:
	goto L_02c0
	// line 1013
	// line 1040
	// line 1013
	// line 1014
	// line 1012
	// line 1013
L_02c0:
	// line 1012
	if arg8 == nil {
		goto L_0563
	}
	// line 1013
	// line 1014
	// line 1015
	// line 75
	v1 := canvas.Refresh(r.statusBadge, r)
	_ = v1
	// line 1017
	// line 1041
	// line 1040
	// line 1041
	// line 1015
	goto L_0563
L_0385:
	// line 1007
	// line 83
	v2 := theme.TextSize()
	_ = v2
	// line 80
	v3 := new(struct{})
	_ = v3
	// line 81
	// line 82
	// line 81
	goto L_0401
	// line 82
L_0401:
	// line 81
	// line 82
	// line 1007
	goto L_0440
L_0440:
	r.statusBadge = v3
	// line 1008
	// line 1009
	// line 1010
	// line 1011
	// line 52
	// line 12
	// line 1011
	// line 12
	goto L_0546
	// line 1011
	// line 12
	// line 1011
L_0546:
	// line 12
	// line 1011
	r.statusBadgeWrap = 64
	// line 1017
	// line 1041
	// line 1040
	// line 1041
L_0563:
	// line 1017
	goto L_05a1
	goto L_05a1
L_05a1:
	// line 1018
	// line 1038
	// line 1041
	// line 1040
	// line 1041
	// line 1038
	// line 1019
	goto L_0947
L_0645:
	// line 1022
	if r.switchBtn != 0 {
		goto L_0717
	}
	// line 1023
	goto L_0696
L_0696:
	v4 := newSwitchTextButton(16, r.statusBadgeWrap, r.statusBadge)
	_ = v4
	goto L_06fe
L_06fe:
	r.switchBtn = v4
	// line 1029
	// line 1030
	// line 1031
	// line 1030
L_0717:
	// line 1029
	// line 176
	if r.switchBtn == nil {
		goto L_0807
	}
	// line 1029
	// line 176
	if r == nil {
		goto L_0793
	}
	// line 1030
	// line 1031
	// line 1030
	// line 176
	goto L_0807
L_0793:
	// line 179
	// line 180
	v5 := r.switchBtn.Refresh(r, r.statusBadgeWrap, r.statusBadge)
	_ = v5
	// line 1030
L_0807:
	v6 := r.switchBtn.SetText(r.statusBadgeWrap, r.statusBadge)
	_ = v6
	// line 1031
	// line 165
	if r.switchBtn == nil {
		goto L_0862
	}
	// line 1031
	// line 165
	// line 168
	// line 1031
	// line 169
	if 2 != 4 {
		goto L_084c
	}
	// line 170
L_084c:
	// line 172
	v7 := r.switchBtn.Refresh(r, r.statusBadgeWrap, r.statusBadge)
	_ = v7
	// line 1040
	// line 1032
	// line 1031
	goto L_0867
L_0862:
	// line 1040
L_0867:
	// line 1032
	goto L_08a5
	goto L_08a5
L_08a5:
	// line 1033
	// line 1040
	// line 1038
	// line 1041
L_0947:
	// line 1038
	// line 1039
	// line 1040
	r.actionMode = 2
	// line 1041
	// line 1042
	// line 1041
	// line 1038
	// line 1039
	// line 1042
	// line 1038
	// line 1041
	// line 1042
	// line 1041
	// line 1044
	// line 1041
	// line 1038
	// line 1044
	// line 1042
	// line 1041
	// line 1042
	// line 1038
	// line 1044
	if 2 != nil {
		goto L_0a5c
	}
	goto L_0a58
	// line 1045
L_0a58:
	// line 1044
	if r.actionLang == nil {
		goto L_0a76
	}
L_0a5c:
	// line 1045
	v8 := r.ActionSlot.Refresh(r.actionLang)
	_ = v8
	// line 1046
	return
L_0a76:
	// line 1048
	return
L_0a81:
	// line 977
	return
	// line 975
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexCardWidget).applyActionSlot.func1
// Source: ui/codex/card.go:1023 (VA: 0x140a49360, Size: 96 bytes)
func _CodexCardWidget_applyActionSlot_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1023
	// line 1024
	// line 1025
	// line 1027
	return
	// line 1023
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexCardWidget).UpdateCardState
// Source: ui/codex/card.go:1053 (VA: 0x140a3e920, Size: 6048 bytes)
// Recovered signature: func(*manager.CodexCardView, shared.ThemePalette, any)
func (r *CodexCardWidget) UpdateCardState(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1053
	// line 1054
	if r == nil {
		goto L_175b
	}
	if arg1 == nil {
		goto L_175b
	}
	// line 1057
	goto L_0069
L_0069:
	// line 1054
	// line 1058
	goto L_00a5
L_00a5:
	// line 1054
	// line 1059
	v1 := strings.TrimSpace(1, arg3, arg5)
	_ = v1
	v2 := strings.ToLower(v1, 1, arg3, arg5)
	_ = v2
	// line 1060
	// line 1064
	// line 972
	s3 := 2 + 9 + 9 + arg7
	_ = s3
	// line 1065
	goto L_02af
	// line 1067
	// line 1070
	// line 1065
	// line 1067
L_02af:
	// line 1065
	if r.Email == nil {
		goto L_02bd
	}
	goto L_0353
L_02bd:
	if r.IsActive == nil {
		goto L_02d5
	}
	goto L_0353
L_02d5:
	if r.HasToken == nil {
		goto L_02ed
	}
	goto L_0353
L_02ed:
	if 2 == nil {
		goto L_0305
	}
	goto L_0353
L_0305:
	// line 1066
	// line 1067
	// line 1071
	// line 1072
	// line 1070
	// line 1073
	// line 1065
	// line 1067
L_0353:
	// line 1065
	// line 1066
	// line 1067
	if 2 == nil {
		goto L_03a2
	}
	goto L_03d6
L_03a2:
	// line 1070
	// line 1213
	// line 1068
	// line 1066
L_03d6:
	// line 1070
	// line 1071
	// line 1072
	r.HasToken = 1
	// line 1073
	// line 1194
	// line 1073
	goto L_045d
	// line 1064
	// line 1073
L_045d:
	// line 1068
	// line 1073
	r.Status = "on"
	// line 1075
	if r.CardBg == 0 {
		goto L_0652
	}
	// line 1065
	// line 1075
	if r.Status != nil {
		goto L_048d
	}
	// line 1066
	// line 1075
	if s3 != nil {
		goto L_065b
	}
L_048d:
	// line 1058
	// line 1076
	// line 1077
	// line 1078
	// line 1079
	goto L_05ea
	// line 1081
	// line 1082
	// line 1083
L_05ea:
	// line 1085
	// line 76
	v4 := canvas.Refresh(r.CardBg, r, 1, arg1)
	_ = v4
	// line 1066
	// line 1088
	// line 1068
	// line 1194
	// line 1213
	// line 1141
	// line 1058
	// line 1059
	// line 1065
	// line 1194
	// line 1085
	goto L_065b
L_0652:
	// line 1065
L_065b:
	// line 1088
	if r.ModelText == 0 {
		goto L_0714
	}
	// line 1066
	// line 1088
	if s3 != nil {
		goto L_0714
	}
	// line 1089
	// line 1090
	// line 75
	v5 := canvas.Refresh(r.ModelText, r, 1, arg1)
	_ = v5
	// line 1066
	// line 1097
	// line 1194
	// line 1213
	// line 1141
	// line 1058
	// line 1059
	// line 1065
	// line 1194
L_0714:
	// line 1093
	// line 1097
	// line 1066
	// line 1094
	// line 1097
	// line 1094
	if r.Col5hHeader == nil {
		goto L_0919
	}
	// line 1097
	goto L_0848
	// line 1107
	// line 1098
	// line 1194
	// line 1213
	// line 1141
	// line 1058
	// line 1059
	// line 1065
	// line 1098
	// line 1194
	// line 1098
	// line 1097
	goto L_0848
	// line 1107
	// line 1098
	// line 1194
	// line 1213
	// line 1141
	// line 1058
	// line 1059
	// line 1065
	// line 1098
	// line 1194
	// line 1098
L_0848:
	// line 1097
	if 1 == nil {
		goto L_0919
	}
	// line 1098
	// line 1099
	// line 1100
	// line 75
	v6 := canvas.Refresh(r.Col5hHeader, r, arg1)
	_ = v6
	// line 1107
	// line 1194
	// line 1213
	// line 1141
	// line 1058
	// line 1059
	// line 1065
	// line 1194
L_0919:
	// line 1103
	// line 1107
	// line 1104
	// line 1065
	// line 1107
	// line 1104
	if r.ColWeekHeader == nil {
		goto L_0b16
	}
	// line 1107
	goto L_0a40
	// line 1108
	// line 1194
	// line 1213
	// line 1065
	// line 1141
	// line 1058
	// line 1059
	// line 1108
	// line 1194
	// line 1107
	goto L_0a40
	// line 1108
	// line 1194
	// line 1213
	// line 1065
	// line 1141
	// line 1058
	// line 1059
	// line 1108
	// line 1194
L_0a40:
	// line 1107
	if 1 == nil {
		goto L_0b16
	}
	// line 1108
	// line 1109
	// line 1110
	// line 75
	v7 := canvas.Refresh(r.ColWeekHeader, r, r.Status, arg1)
	_ = v7
	// line 1114
	// line 1194
	// line 1213
	// line 1065
	// line 1141
	// line 1058
	// line 1059
	// line 1194
L_0b16:
	// line 1066
	// line 1113
	if s3 != nil {
		goto L_0cb4
	}
	// line 1114
	if r.Cell5h == nil {
		goto L_0bf0
	}
	// line 1115
	// line 1116
	// line 75
	v8 := canvas.Refresh(r.Cell5h, r.Status, arg1)
	_ = v8
	// line 1118
	// line 1066
	// line 1194
	// line 1213
	// line 1065
	// line 1141
	// line 1058
	// line 1059
	// line 1194
L_0bf0:
	// line 1118
	if r.CellWeek == nil {
		goto L_0cb4
	}
	// line 1119
	// line 1120
	// line 75
	v9 := canvas.Refresh(r.CellWeek, r.Status, arg1)
	_ = v9
	// line 1124
	// line 1066
	// line 1194
	// line 1213
	// line 1065
	// line 1141
	// line 1058
	// line 1059
	// line 1194
L_0cb4:
	// line 1124
	if r.TierText == 0 {
		goto L_0f2f
	}
	// line 1125
	v10 := strings.TrimSpace(r, r.Status, 2, arg1)
	_ = v10
	v11 := strings.ToUpper(v10, r, r.Status, 2, arg1)
	_ = v11
	// line 1126
	if r.QuotaData == nil {
		goto L_0d55
	}
	// line 1125
	// line 1126
	v12 := strings.TrimSpace(r, r.Status, 2, arg1)
	_ = v12
	// line 1129
	// line 1126
	goto L_0d55
	// line 1127
	v13 := strings.TrimSpace(r.QuotaData, r.Status, 2, arg1)
	_ = v13
	v14 := strings.ToUpper(v13, r.QuotaData, r.Status, 2, arg1)
	_ = v14
L_0d55:
	// line 1132
	// line 1129
	// line 1132
	v15 := codexPlanColor(v14, r.Status, 2, arg1)
	_ = v15
	// line 1133
	// line 1129
	goto L_0e20
	// line 1133
	// line 1135
	// line 1134
	// line 1133
L_0e20:
	if v15 == nil {
		goto L_0e38
	}
	goto L_0e6f
L_0e38:
	// line 1134
	// line 1135
	// line 1134
	// line 1133
	// line 1135
L_0e6f:
	// line 1133
	// line 1134
	goto L_0ea6
L_0ea6:
	// line 1135
	// line 1136
	// line 75
	v16 := canvas.Refresh(v15, r.TierText, r, v14)
	_ = v16
	// line 1140
	// line 1066
	// line 1194
	// line 1213
	// line 1065
	// line 1141
	// line 1058
	// line 1059
	// line 1194
L_0f2f:
	// line 1140
	if r.EmailLabel == nil {
		goto L_10d7
	}
	// line 1141
	// line 1140
	// line 1141
	// line 1143
	// line 1142
	// line 1143
	// line 1144
	v17 := shared.MaskEmail(r, r.Status, 2)
	_ = v17
	// line 1146
	// line 1066
	// line 1213
	// line 1065
	// line 1146
	// line 1059
	// line 1194
	// line 1146
	// line 1194
	// line 1146
	goto L_1077
	// line 1147
	// line 1066
	// line 1194
	// line 1213
	// line 1065
	// line 1148
	// line 1147
	// line 1059
	// line 1194
	// line 1146
	// line 1148
L_1077:
	// line 1146
	// line 1147
	// line 1148
	v18 := r.EmailLabel.SetText(v17, r.Status, 2)
	_ = v18
	// line 1152
	// line 1066
	// line 1194
	// line 1213
	// line 1065
	// line 1058
	// line 1059
	// line 1194
L_10d7:
	// line 1152
	if r.StatusBtn == nil {
		goto L_12b8
	}
	// line 1059
	// line 1153
	if 1 != nil {
		goto L_10f7
	}
	// line 1058
	// line 1153
L_10f7:
	// line 1152
	// line 1159
	// line 384
	if r.StatusBtn != nil {
		goto L_11b2
	}
	// line 387
	// line 388
	v19 := r.StatusBtn.Refresh(r.Status, 2)
	_ = v19
L_11b2:
	// line 1160
	v20 := r.StatusBtn.SetStatus("on", 2, r.Status)
	_ = v20
	// line 1161
	// line 85
	// line 1161
	// line 1162
	v21 := r.StatusBtn.Show(2, r.Status)
	_ = v21
	// line 1168
	// line 1066
	// line 1194
	// line 1065
	// line 1058
	// line 1059
	// line 1194
	// line 1213
	goto L_12bb
	// line 85
	// line 1154
	if r.QuotaData != nil {
		goto L_12b2
	}
	// line 85
	// line 1155
	v22 := r.Hide(2, r.Status, r.QuotaData)
	_ = v22
	// line 1168
	// line 1066
	// line 1194
	// line 1213
	// line 1065
	// line 1058
	// line 1059
	// line 1194
L_12b2:
	goto L_12bb
L_12b8:
L_12bb:
	// line 1168
	if r.DeleteBtn == nil {
		goto L_149b
	}
	// line 1058
	// line 1169
	// line 85
	// line 1170
	// line 1171
	v23 := r.DeleteBtn.Hide(2, r, r.Status)
	_ = v23
	// line 1174
	// line 1066
	// line 1194
	// line 1213
	// line 1065
	// line 1058
	// line 1059
	// line 1194
	// line 1174
	if r.DeleteContainer == nil {
		goto L_149b
	}
	// line 201
	// line 1174
	// line 95
	// line 96
	v24 := fyne.repaint(r.DeleteContainer, 2, r, r.Status, 1)
	_ = v24
	// line 1193
	// line 1066
	// line 1194
	// line 1213
	// line 1065
	// line 1058
	// line 1059
	// line 1194
	// line 1175
	goto L_149b
	// line 85
	// line 1179
	// line 85
	// line 1168
	// line 1180
	v25 := v24.Show(2, r, r.Status, 1)
	_ = v25
	// line 1183
	// line 1066
	// line 1194
	// line 1213
	// line 1065
	// line 1183
	// line 1058
	// line 1059
	// line 1183
	// line 1194
	// line 1183
	// line 1184
	v26 := r.DeleteBtn.Enable(2, r, r.Status, 1)
	_ = v26
	// line 1186
	// line 1066
	// line 1194
	// line 1213
	// line 1065
	// line 1058
	// line 1059
	// line 1194
	// line 1186
	if r.DeleteContainer == nil {
		goto L_1498
	}
	// line 201
	// line 1186
	// line 1187
	// line 191
L_1498:
L_149b:
	// line 1193
	if r.RefreshBtn == nil {
		goto L_1576
	}
	// line 1194
	if 2 != 3 {
		goto L_14c9
	}
L_14c9:
	// line 1058
	// line 1194
	// line 1059
	// line 1194
	if 1 == nil {
		goto L_1529
	}
	// line 196
	// line 1198
	// line 1199
	v27 := r.RefreshBtn.Enable(2, r, r.Status, 1)
	_ = v27
	// line 1203
	// line 1066
	// line 1208
	// line 1213
	// line 1065
	// line 1193
	// line 1208
	// line 1199
	goto L_1576
L_1529:
	// line 196
	// line 1195
	// line 1196
	v28 := v27.Disable(2, r, r.Status, 1)
	_ = v28
	// line 1203
	// line 1066
	// line 1208
	// line 1213
	// line 1065
	// line 1193
	// line 1208
L_1576:
	// line 1203
	if r.ResetsBtn == nil {
		goto L_160f
	}
	// line 1065
	// line 1203
	// line 1066
	// line 1203
	if s3 == nil {
		goto L_159e
	}
	// line 1068
	// line 1203
	if r.lastLocale == nil {
		goto L_160f
	}
L_159e:
	// line 1205
	if r.QuotaData == nil {
		goto L_15ac
	}
	// line 1206
	goto L_15ae
L_15ac:
L_15ae:
	// line 1208
	if 2 != 3 {
		goto L_15c7
	}
L_15c7:
	v29 := r.ResetsBtn.set(r.resetBusy, 1)
	_ = v29
	// line 1211
L_160f:
	// line 1054
	// line 1211
	v30 := r.applyActionSlot(306, r.resetBusy, 1)
	_ = v30
	// line 1212
	// line 1211
	// line 1213
	// line 1212
	// line 1213
	// line 1212
	// line 1211
	// line 1212
	// line 1213
	r.lastLocale = s3
	// line 1193
	// line 1215
	if 1 != nil {
		goto L_1728
	}
	// line 1211
	// line 1215
	if v30 == nil {
		goto L_1752
	}
L_1728:
	// line 1216
	if r.ActionCluster == nil {
		goto L_1741
	}
	// line 1217
	v31 := r.ActionCluster.Refresh(s3, 1, r.resetBusy)
	_ = v31
	// line 1219
L_1741:
	if r.TopRow == nil {
		goto L_1752
	}
	// line 1220
	v32 := r.TopRow.Refresh(1, r.resetBusy, s3)
	_ = v32
L_1752:
	// line 1223
	return
L_175b:
	// line 1055
	return
	// line 1053
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexCardWidget).UpdateQuotaData
// Source: ui/codex/card.go:1226 (VA: 0x140a400c0, Size: 3040 bytes)
// Recovered signature: func(*telemetry.CodexQuotaData, shared.ThemePalette)
func (r *CodexCardWidget) UpdateQuotaData(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1226
	// line 1227
	if r == nil {
		goto L_09ee
	}
	// line 58
	if arg1 != nil {
		goto L_004c
	}
	// line 1230
	goto L_0130
L_004c:
	// line 61
	v1 := new(struct{})
	_ = v1
	// line 62
	v2 := arg1.Clone(arg3, 4, arg5)
	_ = v2
	goto L_011d
L_011d:
	// line 1230
	// line 58
L_0130:
	// line 1230
	r.QuotaData = v1
	// line 1231
	if r.ResetsBtn == nil {
		goto L_01e6
	}
	// line 58
	// line 1233
	if arg1 == nil {
		goto L_016a
	}
	// line 1234
	goto L_016c
L_016a:
L_016c:
	// line 1236
	goto L_018e
L_018e:
	v3 := r.ResetsBtn.set(r.resetBusy)
	_ = v3
	// line 58
	// line 1250
	// line 1249
	// line 1236
	goto L_01e9
L_01e6:
	// line 58
L_01e9:
	// line 1238
	if arg1 == nil {
		goto L_08d0
	}
	// line 1249
	goto L_0206
L_0206:
	// line 1250
	v4 := r.UpdateQuota()
	_ = v4
	// line 1251
	v5 := i18n.Current(v4)
	_ = v5
	// line 1252
	// line 1251
	// line 1253
	// line 267
	// line 1253
	// line 1254
	// line 1375
	// line 218
	// line 221
	// line 227
	// line 218
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 1254
	var recv6 any
	v6 := recv6.Format("02/01 15:04:05", 14, 59453308800)
	_ = v6
	v7 := fmt.Sprintf(1, 59453308800)
	_ = v7
	// line 1256
	// line 1259
	// line 1256
	goto L_0473
	// line 1257
	s8 := v7 + "\n" + 1
	_ = s8
	// line 1259
L_0473:
	// line 267
	// line 1259
	// line 1260
	// line 1375
	// line 218
	// line 221
	// line 227
	// line 218
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 1260
	var recv9 any
	v9 := recv9.Format("02/01 15:04:05", 14)
	_ = v9
	v10 := fmt.Sprintf(1)
	_ = v10
	s11 := s8 + v7 + "\n" + 1 + v10
	_ = s11
	// line 1262
	// line 1263
	s12 := s11 + s8 + "\n" + 1
	_ = s12
	// line 1264
	// line 1265
	s13 := s12 + s11 + "\n" + 1
	_ = s13
	// line 1268
	// line 1249
	// line 1268
	// line 267
	// line 1268
	v14 := time.Since()
	_ = v14
	if v14 > 60000000000 {
		goto L_06ea
	}
	// line 1249
	// line 1282
	// line 1272
	// line 1268
	goto L_0733
L_06ea:
	// line 1269
	s15 := s13 + s12 + "\n" + 1
	_ = s15
	// line 1249
	// line 1282
	// line 1272
L_0733:
	if r.quotaInfo == nil {
		goto L_0802
	}
	if s13 == nil {
		goto L_0759
	}
	goto L_07a0
L_0759:
	// line 1273
	// line 1249
	// line 1282
L_07a0:
	// line 1272
	// line 1249
	// line 1272
	goto L_0805
	// line 1273
	// line 1274
	// line 45
	v16 := shared.HideTooltip(r.quotaInfo, r)
	_ = v16
	// line 1249
	// line 1282
	// line 1274
	goto L_0805
L_0802:
	// line 1249
L_0805:
	// line 1277
	// line 1278
	// line 1282
	// line 1278
	goto L_0a08
L_08d0:
	// line 1239
	v17 := v16.UpdateQuota()
	_ = v17
	// line 1240
	if r.quotaInfo == 0 {
		goto L_09e5
	}
	// line 1241
	v18 := i18n.Current(v17)
	_ = v18
	// line 1242
	// line 1241
	// line 1242
	// line 1241
	// line 1242
	// line 1243
	// line 1244
	// line 45
	v19 := shared.HideTooltip(r.quotaInfo, r)
	_ = v19
L_09e5:
	// line 1247
	return
L_09ee:
	// line 1228
	return
L_09f7:
	// line 1292
	return
L_0a01:
	// line 1278
L_0a08:
	if r >= 2 {
		goto L_09f7
	}
	// line 1283
	// line 1278
	// line 1283
	// line 1278
	// line 1283
	// line 267
	// line 1283
	v20 := time.Now(v19, r)
	_ = v20
	v21 := v20.After(r)
	_ = v21
	if v21 == nil {
		goto L_0ac5
	}
	// line 1278
	// line 1283
	goto L_0a01
L_0ac5:
	// line 1284
	// line 1285
	// line 1286
	// line 1287
	// line 75
	v22 := canvas.Refresh(v20, r)
	_ = v22
	// line 1278
	goto L_0a01
	// line 1283
	goto L_0a01
	// line 1226
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexCardWidget).UpdateQuota
// Source: ui/codex/card.go:1295 (VA: 0x140a40ca0, Size: 928 bytes)
// Recovered signature: func(float64, time.Time, float64, time.Time, string, bool, shared.ThemePalette)
func (r *CodexCardWidget) UpdateQuota(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1295
	// line 1296
	if r == nil {
		goto L_02e1
	}
	// line 1295
	// line 1299
	if arg8 == nil {
		goto L_0279
	}
	if r.TierText == 0 {
		goto L_0279
	}
	// line 1296
	// line 1300
	v1 := strings.ToUpper(arg7, arg8, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1301
	v2 := codexPlanColor(arg7, arg8, arg3, arg4, arg5)
	_ = v2
	// line 1302
	goto L_0170
	// line 1304
	// line 1303
	// line 1302
L_0170:
	if v2 == nil {
		goto L_018c
	}
	goto L_01c0
L_018c:
	// line 1303
	// line 1304
	// line 1303
	// line 1302
	// line 1304
L_01c0:
	// line 1302
	// line 1303
	goto L_01f7
L_01f7:
	// line 1304
	// line 1305
	// line 75
	v3 := canvas.Refresh(v2, r.TierText, r, v1)
	_ = v3
	// line 1309
	// line 1310
	// line 1313
	// line 1310
	// line 1313
	// line 1310
	// line 1313
L_0279:
	// line 1309
	if r.Cell5h == nil {
		goto L_02ba
	}
	// line 1310
	v4 := r.Cell5h.update(arg1, arg2, arg3, arg5)
	_ = v4
	// line 1312
	// line 1313
L_02ba:
	// line 1312
	if r.CellWeek == nil {
		goto L_02d8
	}
	// line 1313
	v5 := r.CellWeek.update(arg4, arg5, arg6)
	_ = v5
L_02d8:
	// line 1315
	return
L_02e1:
	// line 1297
	return
	// line 1295
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexCardWidget).SetMasked
// Source: ui/codex/card.go:1318 (VA: 0x140a41040, Size: 192 bytes)
// Recovered signature: func(bool)
func (r *CodexCardWidget) SetMasked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1318
	// line 1319
	if r == nil {
		goto L_007d
	}
	if r.EmailLabel == nil {
		goto L_007d
	}
	// line 1322
	// line 1319
	// line 1323
	if arg1 == nil {
		goto L_0067
	}
	// line 1319
	// line 1324
	v1 := shared.MaskEmail(r.Email, arg3, arg4, arg5)
	_ = v1
	v2 := r.EmailLabel.SetText(v1, arg3, arg5)
	_ = v2
	goto L_0077
L_0067:
	// line 1326
	v3 := v1.SetText(arg3, arg5)
	_ = v3
L_0077:
	// line 1328
	return
L_007d:
	// line 1320
	return
	// line 1318
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexCardWidget).EmailTooltipText
// Source: ui/codex/card.go:1331 (VA: 0x140a41100, Size: 128 bytes)
// Recovered signature: func() string
func (r *CodexCardWidget) EmailTooltipText(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1331
	// line 1332
	if r == nil {
		goto L_0051
	}
	if r.EmailLabel == nil {
		goto L_0051
	}
	// line 445
	// line 448
	// line 1335
	goto L_004b
	// line 446
	v1 := shared.MaskEmail(r.EmailLabel, arg3, arg4, arg5)
	_ = v1
L_004b:
	// line 1335
	return
L_0051:
	// line 1333
	return
	// line 1331
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexCardWidget).EmailLabelText
// Source: ui/codex/card.go:1340 (VA: 0x140a41180, Size: 32 bytes)
// Recovered signature: func() string
func (r *CodexCardWidget) EmailLabelText(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1340
	if r == nil {
		goto L_001a
	}
	if r.EmailLabel == nil {
		goto L_001a
	}
	// line 1343
	return
L_001a:
	// line 1341
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexCardWidget).EmailFullText
// Source: ui/codex/card.go:1348 (VA: 0x140a411a0, Size: 64 bytes)
// Recovered signature: func() string
func (r *CodexCardWidget) EmailFullText(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1348
	if r == nil {
		goto L_0021
	}
	if r.EmailLabel == nil {
		goto L_0021
	}
	// line 1351
	return
L_0021:
	// line 1349
	return
}

// Symbol: as-auto-switcher/ui/codex.BuildCodexCardWidget
// Source: ui/codex/card.go:1356 (VA: 0x140a411e0, Size: 5856 bytes)
func BuildCodexCardWidget(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1356
	// line 1366
	goto L_0061
L_0061:
	// line 1367
	// line 1366
	// line 1367
	goto L_00c7
L_00c7:
	// line 1366
	// line 1368
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg3, arg4, arg5)
	_ = v2
	// line 1369
	// line 1373
	// line 1374
	if arg6 == nil {
		goto L_0134
	}
	// line 1375
	goto L_0136
L_0134:
L_0136:
	// line 1378
	// line 1389
	// line 972
	s3 := 2 + 9 + 9 + arg4
	_ = s3
	// line 1378
	v4 := new(struct{})
	_ = v4
	// line 1379
	// line 1380
	// line 1379
	goto L_02e8
	// line 1380
L_02e8:
	// line 1378
	// line 1379
	// line 1380
	// line 1381
	// line 1382
	// line 1388
	// line 1383
	// line 1388
	// line 1389
	// line 1383
	// line 1384
	// line 1385
	// line 1386
	// line 1387
	// line 1389
	// line 1388
	// line 1383
	// line 1388
	// line 1383
	// line 1384
	// line 1385
	// line 1386
	// line 1387
	// line 1388
	// line 1389
	// line 1392
	// line 94
	v5 := new(struct{})
	_ = v5
	// line 95
	goto L_04a7
L_04a7:
	// line 94
	// line 95
	// line 1393
	// line 1367
	// line 1394
	if 0 == nil {
		goto L_0565
	}
	// line 1395
	// line 1396
	// line 1397
	goto L_05f7
L_0565:
	// line 1399
	// line 1400
	// line 1401
L_05f7:
	// line 1404
	// line 433
	v6 := new(struct{})
	_ = v6
	// line 1367
	// line 433
	// line 1367
	// line 433
	goto L_0674
	// line 1367
L_0674:
	// line 433
	// line 434
	// line 435
	// line 436
	// line 437
	// line 438
	// line 433
	// line 440
	// line 153
	// line 26
	// line 30
	// line 1251
	v7 := theme.safeIconLookup("viewRefresh", 11, 2)
	_ = v7
	// line 1406
	goto L_0752
L_0752:
	// line 85
	v8 := new(struct{})
	_ = v8
	// line 87
	// line 88
	// line 87
	goto L_07ad
	// line 88
L_07ad:
	// line 87
	// line 88
	// line 91
	// line 153
	// line 26
	// line 30
	// line 85
	// line 1411
	// line 1412
	if 2 != 3 {
		goto L_082a
	}
	// line 1367
	// line 1412
	goto L_0845
	// line 1367
	// line 1412
	goto L_0845
L_082a:
	// line 1367
	// line 1416
	// line 1367
L_0845:
	// line 1412
	// line 1368
	// line 1412
	goto L_086a
	// line 1368
	// line 1412
	if 1 != nil {
		goto L_086a
	}
	// line 1413
	v9 := v8.Disable(v7, "on", 1)
	_ = v9
L_086a:
	// line 1416
	goto L_08b2
L_08b2:
	v10 := newStatusTextButton("on", 2, 16, 1)
	_ = v10
	// line 1368
	// line 1421
	if 1 == nil {
		goto L_091d
	}
	// line 1367
	// line 1421
	goto L_0930
L_091d:
	// line 1367
	// line 1421
	if 0 != nil {
		goto L_0930
	}
	// line 1422
	v11 := v10.Hide("on", 1)
	_ = v11
L_0930:
	// line 879
	v12 := theme.safeIconLookup("delete", 6, "on", 1)
	_ = v12
	// line 1425
	goto L_0998
L_0998:
	// line 85
	v13 := new(struct{})
	_ = v13
	// line 87
	// line 88
	// line 87
	goto L_09f3
	// line 88
L_09f3:
	// line 87
	// line 88
	// line 91
	// line 153
	// line 26
	// line 30
	// line 85
	// line 1430
	// line 1431
	// line 12
	goto L_0a77
L_0a77:
	// line 1367
	// line 12
	goto L_0afb
	// line 1367
L_0afb:
	// line 12
	// line 1432
	// line 1433
	v14 := v13.Hide(1)
	_ = v14
	// line 1434
	// line 91
	// line 95
	// line 96
	v15 := fyne.repaint(64, 1)
	_ = v15
	// line 1450
	// line 1437
	// line 113
	// line 12
	// line 1438
	goto L_0bbc
L_0bbc:
	v16 := newResetsTextButton(16, 1)
	_ = v16
	// line 1412
	// line 1443
	if 2 != 3 {
		goto L_0c1b
	}
L_0c1b:
	goto L_0c27
L_0c27:
	// line 1438
	// line 1443
	v17 := v16.set(1)
	_ = v17
	// line 12
	goto L_0cb0
L_0cb0:
	goto L_0d1c
L_0d1c:
	// line 1445
	// line 1446
	// line 1447
	// line 1448
	// line 1449
	// line 1450
	// line 1446
	goto L_0dc0
	// line 1447
	// line 1448
	// line 1449
	// line 1450
L_0dc0:
	// line 1445
	// line 1446
	// line 1447
	// line 1448
	// line 1449
	// line 1450
	// line 87
	// line 12
	goto L_0e5c
L_0e5c:
	// line 1453
	goto L_0eb0
L_0eb0:
	v18 := container.NewBorder()
	_ = v18
	// line 1454
	v19 := createCodexMatrixQuotaTableParts(arg0, 306)
	_ = v19
	// line 1455
	goto L_0fc9
L_0fc9:
	// line 1460
	if v10 == nil {
		goto L_0ff7
	}
	// line 1461
L_0ff7:
	// line 1463
	if 64 == nil {
		goto L_1022
	}
	// line 1464
L_1022:
	// line 1466
	// line 20
	v20 := new(struct{})
	_ = v20
	goto L_105e
L_105e:
	// line 21
	// line 153
	// line 26
	// line 30
	// line 1467
	goto L_10e9
L_10e9:
	// line 123
	// line 12
	goto L_1164
L_1164:
	// line 1468
	goto L_11b3
L_11b3:
	// line 103
	// line 12
	goto L_121f
L_121f:
	// line 1468
	goto L_1286
L_1286:
	// line 113
	// line 12
	// line 1474
	// line 1470
	// line 1471
	// line 1478
	// line 1473
	// line 1482
	// line 12
	// line 1470
	// line 1487
	// line 1486
	// line 12
	goto L_151a
	// line 1470
	// line 1471
	// line 1472
	// line 12
	// line 1470
	// line 1471
	// line 1472
	// line 1473
	// line 1474
	// line 1475
	// line 1476
	// line 1474
	// line 12
	// line 1473
	// line 1474
	// line 1454
	// line 1475
	// line 1476
	// line 1477
	// line 1478
	// line 1479
	// line 1480
	// line 12
	// line 1477
	// line 1478
	// line 1454
	// line 1479
	// line 1480
	// line 1481
	// line 1482
	// line 1483
	// line 1484
	// line 12
	// line 1481
	// line 1482
	// line 1483
	// line 1484
	// line 1485
	// line 1486
	// line 1487
	// line 12
	// line 1485
	// line 1486
	// line 1487
L_151a:
	// line 12
	// line 1470
	// line 1471
	// line 1472
	// line 1473
	// line 1474
	// line 1475
	// line 1476
	// line 1477
	// line 1478
	// line 1479
	// line 1480
	// line 1481
	// line 1482
	// line 1483
	// line 1484
	// line 1485
	// line 1486
	// line 1487
	// line 1489
	v21 := v4.applyActionSlot(306, v10)
	_ = v21
	// line 1490
	return
	// line 1356
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.BuildCodexCardWidget.func1
// Source: ui/codex/card.go:1406 (VA: 0x140a494e0, Size: 96 bytes)
func _BuildCodexCardWidget_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1406
	// line 1407
	// line 1408
	// line 1410
	return
	// line 1406
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.BuildCodexCardWidget.func2
// Source: ui/codex/card.go:1416 (VA: 0x140a494a0, Size: 64 bytes)
func _BuildCodexCardWidget_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1416
	// line 1417
	// line 1418
	// line 1420
	return
	// line 1416
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.BuildCodexCardWidget.func3
// Source: ui/codex/card.go:1425 (VA: 0x140a49460, Size: 64 bytes)
func _BuildCodexCardWidget_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1425
	// line 1426
	// line 1427
	// line 1429
	return
	// line 1425
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.BuildCodexCardWidget.func4
// Source: ui/codex/card.go:1438 (VA: 0x140a49420, Size: 64 bytes)
func _BuildCodexCardWidget_func4(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1438
	// line 1439
	// line 1440
	// line 1442
	return
	// line 1438
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.BuildCodexCardWidget.func5
// Source: ui/codex/card.go:1455 (VA: 0x140a493c0, Size: 96 bytes)
func _BuildCodexCardWidget_func5(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1455
	// line 1456
	// line 1457
	// line 1459
	return
	// line 1455
	goto L_0000
	return
}
