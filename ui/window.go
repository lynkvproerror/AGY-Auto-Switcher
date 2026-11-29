// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/window.go).
package ui

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/internal/platform/window"
	"as-auto-switcher/ui/antigravity"
	"as-auto-switcher/ui/codex"
	"as-auto-switcher/ui/shared"
	"fmt"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	widget_internal "fyne.io/fyne/v2/internal/widget"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"sync/atomic"
)

// compactFooterLayout size=0 bytes
type compactFooterLayout struct {
}

// maskAccountsToggleRenderer size=8 bytes
type maskAccountsToggleRenderer struct {
	toggle *MaskAccountsToggle // +0x0
}

// autoSwitchToggleRenderer size=8 bytes
type autoSwitchToggleRenderer struct {
	toggle *AutoSwitchToggle // +0x0
}

// headerRightClusterLayout size=0 bytes
type headerRightClusterLayout struct {
}

// row2RightClusterLayout size=0 bytes
type row2RightClusterLayout struct {
}

// customCloseBtn size=80 bytes
type customCloseBtn struct {
	widget.BaseWidget                   // +0x0
	bg                *canvas.Rectangle // +0x38
	text              *canvas.Text      // +0x40
	onTapped          func()            // +0x48
}

// headerCaptionLayout size=56 bytes
type headerCaptionLayout struct {
	app    *any            // +0x0
	left   v2.CanvasObject // +0x8
	right  v2.CanvasObject // +0x18
	center v2.CanvasObject // +0x28
}

// customTitleBtn size=88 bytes
type customTitleBtn struct {
	widget.BaseWidget                   // +0x0
	bg                *canvas.Rectangle // +0x38
	text              *canvas.Text      // +0x40
	onTapped          func()            // +0x48
	stateLabel        func() string     // +0x50
}

// MaskAccountsToggle size=152 bytes
type MaskAccountsToggle struct {
	widget.BaseWidget                     // +0x0
	isOn              bool                // +0x38
	onChange          func(bool)          // +0x40
	palette           shared.ThemePalette // +0x48
	track             *canvas.Rectangle   // +0x88
	thumb             *canvas.Circle      // +0x90
}

// AutoSwitchToggle size=152 bytes
type AutoSwitchToggle struct {
	widget.BaseWidget                     // +0x0
	isOn              bool                // +0x38
	onChange          func(bool)          // +0x40
	palette           shared.ThemePalette // +0x48
	track             *canvas.Rectangle   // +0x88
	thumb             *canvas.Circle      // +0x90
}

// Symbol: as-auto-switcher/ui.newMainWindow
// Source: ui/window.go:34 (VA: 0x140a8a860, Size: 320 bytes)
func newMainWindow(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 34
	// line 36
	if arg1 == nil {
		goto L_0040
	}
	goto L_00bd
L_0040:
	if arg1 == nil {
		goto L_009b
	}
	// line 37
	// line 38
	// line 39
	// line 40
	return
L_009b:
	// line 44
	return
L_00bd:
	// line 36
	// line 37
	// line 36
	goto L_0040
	goto L_0040
	// line 34
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).setupLayout
// Source: ui/window.go:48 (VA: 0x140a8a9a0, Size: 15712 bytes)
func (r *App) setupLayout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 48
	// line 26
	// line 49
	// line 54
	goto L_00a8
L_00a8:
	// line 55
	// line 282
	v1 := new(struct{})
	_ = v1
	goto L_00fc
L_00fc:
	// line 56
	// line 57
	// line 53
	// line 58
	goto L_0162
L_0162:
	// line 52
	// line 12
	goto L_01d0
L_01d0:
	// line 58
	goto L_021f
L_021f:
	// line 77
	// line 21
	// line 77
	// line 12
	goto L_02c7
L_02c7:
	// line 61
	v2 := i18n.Current(64, 24, arg3, arg5)
	_ = v2
	// line 60
	v3 := new(struct{})
	_ = v3
	// line 61
	// line 60
	// line 61
	// line 63
	// line 64
	// line 60
	goto L_0396
L_0396:
	// line 64
	v4 := new(struct{})
	_ = v4
	// line 60
	// line 64
	goto L_0400
	// line 60
	// line 64
	// line 60
L_0400:
	// line 64
	// line 65
	// line 60
	// line 67
	goto L_0456
L_0456:
	// line 87
	// line 12
	goto L_04f4
L_04f4:
	// line 70
	v5 := i18n.Current(64, 32, 16, arg5)
	_ = v5
	// line 71
	// line 70
	// line 71
	// line 64
	v6 := new(struct{})
	_ = v6
	// line 65
	goto L_0590
L_0590:
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 72
	// line 64
	// line 72
	// line 74
	goto L_0672
L_0672:
	// line 931
	v7 := newMaskAccountsToggle(16, arg5)
	_ = v7
	// line 74
	goto L_06ec
L_06ec:
	// line 79
	// line 94
	v8 := new(struct{})
	_ = v8
	// line 95
	// line 79
	// line 95
	goto L_0769
	// line 79
	// line 95
	// line 79
L_0769:
	// line 95
	// line 79
	// line 80
	// line 77
	// line 21
	// line 77
	// line 12
	goto L_0855
L_0855:
	// line 83
	// line 84
	goto L_0912
L_0912:
	v9 := widget.NewSelect(48, 3, 16, arg5)
	_ = v9
	goto L_095d
L_095d:
	// line 94
	// line 97
	// line 204
	// line 98
	// line 204
	goto L_3ccc
	// line 95
	// line 204
	// line 96
	// line 204
	goto L_3c2e
	// line 100
	// line 204
	goto L_09d7
L_09d0:
L_09d7:
	// line 205
	// line 204
	// line 205
	// line 204
	// line 206
	v10 := v9.updateSelected("🌙", 4)
	_ = v10
	// line 102
	// line 204
	// line 206
	goto L_09d0
L_0a32:
	// line 102
	// line 77
	// line 21
	// line 77
	// line 12
	goto L_0b13
L_0b13:
	// line 105
	// line 94
	v11 := new(struct{})
	_ = v11
	// line 95
	// line 105
	// line 95
	goto L_0ba9
	// line 105
	// line 95
	// line 105
L_0ba9:
	// line 95
	// line 105
	// line 106
	// line 77
	// line 21
	// line 77
	// line 12
	goto L_0c95
L_0c95:
	// line 109
	goto L_0d3c
L_0d3c:
	v12 := widget.NewSelect(32, 2, 16)
	_ = v12
	goto L_0d8c
L_0d8c:
	// line 116
	// line 204
	// line 117
	// line 204
	goto L_3bc6
	// line 119
	// line 204
	goto L_0dcd
L_0dc6:
L_0dcd:
	// line 205
	// line 204
	// line 205
	// line 204
	// line 206
	v13 := v12.updateSelected("VN", 2)
	_ = v13
	// line 121
	// line 204
	// line 206
	goto L_0dc6
L_0e27:
	// line 121
	// line 77
	// line 21
	// line 77
	// line 12
	goto L_0f09
L_0f09:
	// line 124
	// line 94
	v14 := new(struct{})
	_ = v14
	// line 95
	// line 124
	// line 95
	goto L_0f9e
	// line 124
	// line 95
	// line 124
L_0f9e:
	// line 95
	// line 124
	// line 125
	// line 77
	// line 21
	// line 77
	// line 12
	goto L_108b
L_108b:
	// line 128
	goto L_10f2
L_10f2:
	v15 := newCustomTitleBtn(16, 3)
	_ = v15
	goto L_1138
L_1138:
	// line 131
	// line 77
	// line 21
	// line 77
	// line 12
	goto L_1227
L_1227:
	// line 132
	v16 := newCustomTitleBtn("□", 3, 1, 16)
	_ = v16
	// line 133
	// line 139
	// line 133
	goto L_1297
	// line 139
	// line 133
	// line 139
L_1297:
	// line 132
	// line 133
	// line 139
	// line 140
	goto L_12f4
L_12f4:
	// line 77
	// line 21
	// line 77
	// line 12
	goto L_1395
L_1395:
	// line 141
	goto L_13f8
L_13f8:
	v17 := newCustomCloseBtn(16, r)
	_ = v17
	goto L_1433
L_1433:
	// line 144
	// line 77
	// line 21
	// line 77
	// line 12
	goto L_151c
L_151c:
	// line 155
	v18 := r.buildUpdaterHeaderCluster()
	_ = v18
	// line 158
	v19 := new(struct{})
	_ = v19
	// line 159
	// line 160
	// line 161
	// line 159
	goto L_15eb
	// line 160
	// line 161
L_15eb:
	// line 159
	// line 160
	// line 161
	// line 162
	// line 170
	// line 163
	// line 164
	// line 165
	// line 166
	// line 167
	// line 168
	// line 169
	// line 162
	goto L_16d7
	// line 163
	// line 164
	// line 165
	// line 166
	// line 167
	// line 168
	// line 169
	// line 162
	// line 170
L_16d7:
	// line 158
	// line 162
	// line 163
	// line 164
	// line 165
	// line 166
	// line 167
	// line 168
	// line 169
	// line 170
	// line 12
	// line 172
	// line 12
	goto L_17bb
	// line 172
	// line 12
	// line 172
L_17bb:
	// line 12
	// line 172
	// line 174
	// line 94
	v20 := new(struct{})
	_ = v20
	// line 95
	goto L_181c
L_181c:
	// line 175
	// line 53
	// line 176
	goto L_185d
L_185d:
	// line 94
	// line 176
	// line 179
	// line 180
	// line 181
	// line 182
	// line 183
	// line 180
	goto L_18e4
	// line 181
	// line 182
	// line 183
L_18e4:
	// line 179
	// line 180
	// line 181
	// line 182
	// line 183
	// line 178
	// line 185
	// line 186
	// line 187
	// line 185
	goto L_1980
	// line 186
	// line 187
L_1980:
	// line 178
	// line 185
	// line 186
	// line 187
	// line 12
	// line 189
	// line 12
	goto L_1a1a
	// line 189
	// line 12
	// line 189
L_1a1a:
	// line 12
	// line 189
	// line 190
	v21 := r.attachUpdaterHeaderRefs(64, 56, 48)
	_ = v21
	// line 195
	// line 64
	v22 := new(struct{})
	_ = v22
	// line 65
	goto L_1ac8
L_1ac8:
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 195
	goto L_1b50
L_1b50:
	// line 938
	v23 := theme.safeIconLookup("contentAdd", 10, r, 56, 48)
	_ = v23
	// line 197
	goto L_1bdc
L_1bdc:
	// line 85
	v24 := new(struct{})
	_ = v24
	// line 86
	// line 87
	// line 88
	// line 86
	goto L_1c4b
	// line 87
	// line 88
L_1c4b:
	// line 86
	// line 87
	// line 88
	// line 91
	// line 153
	// line 26
	// line 30
	// line 197
	goto L_1cba
L_1cba:
	// line 201
	goto L_1d24
L_1d24:
	// line 74
	v25 := new(struct{})
	_ = v25
	// line 75
	// line 76
	// line 75
	goto L_1d7f
	// line 76
L_1d7f:
	// line 75
	// line 76
	// line 79
	// line 153
	// line 26
	// line 30
	// line 201
	goto L_1ddd
L_1ddd:
	// line 205
	goto L_1e47
L_1e47:
	// line 74
	v26 := new(struct{})
	_ = v26
	// line 75
	// line 76
	// line 75
	goto L_1ea2
	// line 76
L_1ea2:
	// line 75
	// line 76
	// line 79
	// line 153
	// line 26
	// line 30
	// line 205
	goto L_1f00
L_1f00:
	// line 208
	// line 211
	// line 214
	goto L_1f5e
L_1f5e:
	// line 74
	v27 := new(struct{})
	_ = v27
	// line 75
	// line 76
	goto L_1fb0
L_1fb0:
	// line 79
	// line 153
	// line 26
	// line 30
	// line 214
	goto L_200c
L_200c:
	// line 217
	// line 220
	// line 221
	// line 222
	// line 223
	// line 219
	// line 220
	// line 221
	// line 222
	// line 223
	// line 220
	goto L_2122
	// line 221
	// line 222
	// line 223
L_2122:
	// line 219
	// line 220
	// line 221
	// line 222
	// line 223
	// line 87
	// line 12
	// line 225
	// line 12
	goto L_21c5
	// line 225
	// line 12
	// line 225
L_21c5:
	// line 12
	// line 225
	// line 230
	// line 64
	v28 := new(struct{})
	_ = v28
	// line 65
	goto L_2250
L_2250:
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 231
	// line 64
	// line 231
	// line 233
	goto L_2318
L_2318:
	v29 := newAutoSwitchToggle(16)
	_ = v29
	goto L_238c
L_238c:
	// line 238
	// line 239
	goto L_23d6
L_23d6:
	// line 240
	// line 238
	// line 240
	// line 12
	// line 242
	// line 12
	goto L_2498
	// line 242
	// line 12
	// line 242
L_2498:
	// line 12
	// line 242
	// line 243
	v30 := container.NewBorder(64)
	_ = v30
	// line 244
	goto L_2501
L_2501:
	// line 243
	// line 244
	// line 247
	// line 26
	// line 27
	// line 153
	// line 26
	// line 30
	// line 248
	goto L_25b0
L_25b0:
	// line 123
	// line 12
	// line 249
	// line 12
	goto L_264d
	// line 249
	// line 12
	// line 249
L_264d:
	// line 12
	// line 249
	// line 254
	goto L_26a3
L_26a3:
	v31 := newSidebarContainer(16, 32, 64)
	_ = v31
	goto L_270c
L_270c:
	// line 261
	goto L_2763
L_2763:
	// line 262
	// line 103
	// line 12
	goto L_281c
L_281c:
	// line 54
	// line 700
	// line 704
	v32 := new(struct{})
	_ = v32
	// line 705
	// line 706
	goto L_2870
L_2870:
	// line 708
	// line 19
	// line 126
	// line 20
	// line 24
	// line 263
	goto L_28cc
L_28cc:
	// line 704
	// line 263
	// line 266
	// line 271
	goto L_291e
L_291e:
	// line 266
	v33 := container.NewBorder(16, v30)
	_ = v33
	goto L_298c
L_298c:
	// line 273
	goto L_29d6
L_29d6:
	v34 := newCodexView(16)
	_ = v34
	goto L_2a3e
L_2a3e:
	// line 274
	// line 64
	v35 := new(struct{})
	_ = v35
	// line 65
	goto L_2ab9
L_2ab9:
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 274
	goto L_2b41
L_2b41:
	// line 275
	goto L_2b90
L_2b90:
	v36 := newAutoSwitchToggle(16)
	_ = v36
	goto L_2c04
L_2c04:
	// line 278
	// line 279
	// line 280
	// line 278
	// line 280
	// line 12
	// line 282
	// line 12
	goto L_2d00
	// line 282
	// line 12
	// line 282
L_2d00:
	// line 12
	// line 282
	// line 283
	// line 101
	// line 102
	var recv37 any
	v37 := recv37.SetRightToolbar(64, 32)
	_ = v37
	// line 284
	// line 91
	// line 95
	// line 96
	v38 := fyne.repaint(32)
	_ = v38
	// line 285
	v39 := r.syncAlwaysOnTopBtn(32)
	_ = v39
	// line 286
	// line 113
	// line 12
	goto L_2e38
L_2e38:
	// line 289
	// line 294
	goto L_2e87
L_2e87:
	// line 292
	// line 289
	v40 := container.NewBorder()
	_ = v40
	// line 298
	// line 64
	v41 := new(struct{})
	_ = v41
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 298
	goto L_2f7e
L_2f7e:
	// line 300
	// line 301
	v42 := v41.Hide(r)
	_ = v42
	// line 60
	v43 := fmt.Sprintf("Version: %s", 11, 1)
	_ = v43
	// line 304
	// line 64
	v44 := new(struct{})
	_ = v44
	// line 65
	goto L_3041
L_3041:
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 304
	goto L_30cc
L_30cc:
	// line 305
	// line 64
	v45 := new(struct{})
	_ = v45
	// line 65
	goto L_3147
L_3147:
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 305
	goto L_31cf
L_31cf:
	// line 60
	v46 := fmt.Sprintf("Version: %s", 11, 1)
	_ = v46
	// line 306
	// line 64
	v47 := new(struct{})
	_ = v47
	// line 65
	goto L_3285
L_3285:
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 306
	goto L_330d
L_330d:
	// line 307
	// line 113
	// line 12
	// line 307
	// line 12
	goto L_33ff
	// line 307
	// line 12
	// line 307
L_33ff:
	// line 12
	// line 307
	// line 308
	// line 113
	// line 12
	// line 308
	// line 12
	goto L_34fb
	// line 308
	// line 12
	// line 308
L_34fb:
	// line 12
	// line 308
	// line 309
	v48 := r.renderFooter(32)
	_ = v48
	// line 312
	// line 316
	// line 314
	// line 315
	// line 312
	v49 := container.NewBorder()
	_ = v49
	// line 318
	goto L_35bd
L_35bd:
	// line 312
	// line 318
	// line 321
	// line 94
	v50 := new(struct{})
	_ = v50
	// line 95
	goto L_361c
L_361c:
	// line 94
	// line 95
	// line 322
	// line 53
	// line 323
	// line 94
	v51 := new(struct{})
	_ = v51
	// line 95
	goto L_3687
L_3687:
	// line 94
	// line 95
	// line 324
	// line 53
	// line 326
	goto L_36e5
L_36e5:
	v52 := container.NewBorder(v50)
	_ = v52
	// line 26
	// line 27
	// line 153
	// line 26
	// line 30
	// line 328
	// line 330
	// line 331
	// line 330
	goto L_37cc
	// line 331
L_37cc:
	// line 328
	// line 330
	// line 331
	// line 12
	goto L_3846
L_3846:
	// line 334
	v53 := NewQuoteMarqueeStrip(v52, v50)
	_ = v53
	goto L_38a3
L_38a3:
	// line 335
	// line 337
	// line 338
	// line 337
	goto L_3905
	// line 338
L_3905:
	// line 335
	// line 337
	// line 338
	// line 12
	goto L_397f
L_397f:
	// line 342
	// line 347
	goto L_39d2
L_39d2:
	// line 342
	v54 := container.NewBorder(1, 64)
	_ = v54
	// line 350
	v55 := shared.NewTooltipLayer(v54, 1, 64)
	_ = v55
	goto L_3a7d
L_3a7d:
	// line 351
	goto L_3ac7
L_3ac7:
	// line 113
	// line 12
	goto L_3b62
L_3b62:
	// line 352
	// line 353
	v56 := shared.BindTooltipLayer(64)
	_ = v56
	// line 354
	return
L_3bbf:
	// line 204
L_3bc6:
	if 64 <= nil {
		goto L_0e27
	}
	// line 205
	// line 204
	// line 205
	// line 204
	// line 206
	v57 := v56.updateSelected("EN", 2, 64)
	_ = v57
	// line 121
	// line 204
	// line 206
	goto L_3bbf
L_3c27:
	// line 204
L_3c2e:
	if 64 <= nil {
		goto L_0a32
	}
	// line 205
	// line 204
	// line 205
	if 158024454936802 != nil {
		goto L_3c27
	}
	// line 204
	// line 206
	v58 := v12.updateSelected("☀️", 6, 64, 158024454936802)
	_ = v58
	// line 102
	// line 204
	// line 205
	// line 206
	goto L_3c27
	// line 205
	goto L_3c27
L_3cc5:
	// line 204
L_3ccc:
	if 64 <= nil {
		goto L_0a32
	}
	// line 205
	// line 204
	// line 205
	// line 204
	// line 206
	v59 := v12.updateSelected("☕", 3, 64)
	_ = v59
	// line 102
	// line 204
	// line 206
	goto L_3cc5
	// line 48
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).setupLayout.func1
// Source: ui/window.go:74 (VA: 0x140a9eee0, Size: 64 bytes)
func _App_setupLayout_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 74
	// line 75
	v1 := arg0.SetMaskAccounts(arg3, arg4, arg5)
	_ = v1
	// line 76
	return
	// line 74
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).setupLayout.func2
// Source: ui/window.go:84 (VA: 0x140a9ee20, Size: 192 bytes)
func _App_setupLayout_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 84
	// line 90
	if arg1 != 3 {
		goto L_0049
	}
	// line 91
	var recv1 any
	v1 := recv1.SetTheme("warm", 4, arg3, arg4, arg5)
	_ = v1
	goto L_0097
L_0049:
	// line 86
	// line 87
	var recv2 any
	v2 := recv2.SetTheme("dark", 4, arg3, arg4, arg5)
	_ = v2
	goto L_0097
	// line 88
	// line 89
	var recv3 any
	v3 := recv3.SetTheme("light", 5, arg3, arg4, arg5)
	_ = v3
L_0097:
	// line 93
	return
	// line 84
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).setupLayout.func3
// Source: ui/window.go:109 (VA: 0x140a9eda0, Size: 128 bytes)
func _App_setupLayout_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 109
	// line 111
	if arg1 != 2 {
		goto L_002b
	}
	goto L_0032
L_002b:
L_0032:
	// line 109
	// line 114
	var recv1 any
	v1 := recv1.SetLanguage("vi", 2, arg3, arg4, arg5)
	_ = v1
	// line 115
	return
	// line 109
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).setupLayout.func4
// Source: ui/window.go:128 (VA: 0x140a9ed60, Size: 64 bytes)
func _App_setupLayout_func4(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 128
	// line 129
	v1 := arg1.MinimizeWindow(arg2, arg3, arg4, arg5)
	_ = v1
	// line 130
	return
	// line 128
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).setupLayout.func5
// Source: ui/window.go:133 (VA: 0x140a9ef80, Size: 64 bytes)
func _App_setupLayout_func5(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 133
	// line 68
	// line 139
	v1 := window.isMaximizedPlatform(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 134
	if v1 == nil {
		goto L_0022
	}
	// line 135
	return
L_0022:
	// line 137
	return
	// line 133
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).setupLayout.func6
// Source: ui/window.go:141 (VA: 0x140a9ed20, Size: 64 bytes)
func _App_setupLayout_func6(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 141
	// line 142
	v1 := arg1.RequestClose(arg2, arg3, arg4, arg5)
	_ = v1
	// line 143
	return
	// line 141
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).setupLayout.func7
// Source: ui/window.go:197 (VA: 0x140a9ece0, Size: 64 bytes)
func _App_setupLayout_func7(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 197
	// line 198
	v1 := arg1.ShowAddAccountModal(arg2, arg3, arg4, arg5)
	_ = v1
	// line 199
	return
	// line 197
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).setupLayout.func8
// Source: ui/window.go:201 (VA: 0x140a9eca0, Size: 64 bytes)
func _App_setupLayout_func8(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 201
	// line 202
	// line 1993
	// line 21
	var recv1 any
	v1 := recv1.requestSessionSyncWithCapture(1, arg4, arg5)
	_ = v1
	// line 203
	return
	// line 201
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).setupLayout.func9
// Source: ui/window.go:205 (VA: 0x140a9ec60, Size: 64 bytes)
func _App_setupLayout_func9(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 205
	// line 206
	v1 := arg1.RefreshAllQuota(arg2, arg3, arg4, arg5)
	_ = v1
	// line 207
	return
	// line 205
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).setupLayout.func10
// Source: ui/window.go:214 (VA: 0x140a9ec20, Size: 64 bytes)
func _App_setupLayout_func10(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 214
	// line 215
	v1 := arg1.ToggleAlwaysOnTop(arg2, arg3, arg4, arg5)
	_ = v1
	// line 216
	return
	// line 214
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).setupLayout.func11
// Source: ui/window.go:233 (VA: 0x140a9ebe0, Size: 64 bytes)
func _App_setupLayout_func11(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 233
	// line 234
	v1 := arg0.SetAutoSwitchEnabled(arg3, arg4, arg5)
	_ = v1
	// line 235
	return
	// line 233
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).setupLayout.func12
// Source: ui/window.go:254 (VA: 0x140a9eba0, Size: 64 bytes)
func _App_setupLayout_func12(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 254
	// line 255
	v1 := arg0.SwitchTab(arg3, arg4, arg5)
	_ = v1
	// line 256
	return
	// line 254
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).setupLayout.func13
// Source: ui/window.go:275 (VA: 0x140a9eb60, Size: 64 bytes)
func _App_setupLayout_func13(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 275
	// line 276
	v1 := arg0.SetCodexAutoSwitchEnabled(arg3, arg4, arg5)
	_ = v1
	// line 277
	return
	// line 275
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.newCustomTitleBtn
// Source: ui/window.go:365 (VA: 0x140a8e700, Size: 448 bytes)
func newCustomTitleBtn(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 365
	// line 26
	// line 366
	v1 := new(struct{})
	_ = v1
	goto L_004d
L_004d:
	// line 367
	// line 94
	v2 := new(struct{})
	_ = v2
	// line 95
	// line 367
	// line 95
	goto L_00b5
	// line 367
	// line 95
	// line 367
L_00b5:
	// line 95
	// line 367
	// line 368
	// line 83
	v3 := theme.TextSize(v2, v1, arg3, arg4, arg5)
	_ = v3
	// line 80
	v4 := new(struct{})
	_ = v4
	// line 81
	// line 82
	goto L_0111
L_0111:
	// line 369
	goto L_013a
L_013a:
	// line 370
	// line 371
	// line 372
	// line 153
	// line 26
	// line 30
	// line 373
	return
	// line 365
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*customTitleBtn).CreateRenderer
// Source: ui/window.go:376 (VA: 0x140a8e8c0, Size: 576 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *customTitleBtn) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 376
	// line 378
	// line 377
	// line 52
	// line 12
	goto L_00b6
L_00b6:
	// line 377
	goto L_0109
L_0109:
	// line 113
	// line 12
	goto L_017b
L_017b:
	// line 204
	// line 20
	goto L_01f5
L_01f5:
	// line 378
	return
	// line 376
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*customTitleBtn).Refresh
// Source: ui/window.go:381 (VA: 0x140a8eb00, Size: 128 bytes)
// Recovered signature: func()
func (r *customTitleBtn) Refresh(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 381
	// line 382
	if r.stateLabel == nil {
		goto L_0053
	}
	// line 383
	// line 385
L_0053:
	v1 := r.Refresh(arg1, arg3, r.text, arg5)
	_ = v1
	// line 386
	return
	// line 381
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*customTitleBtn).MouseIn
// Source: ui/window.go:388 (VA: 0x140a8eb80, Size: 128 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *customTitleBtn) MouseIn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 388
	// line 389
	// line 390
	v1 := r.Refresh(arg1, r.bg, arg3, arg4, arg5)
	_ = v1
	// line 391
	return
	// line 388
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*customTitleBtn).MouseOut
// Source: ui/window.go:393 (VA: 0x140a8ec00, Size: 128 bytes)
// Recovered signature: func()
func (r *customTitleBtn) MouseOut(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 393
	// line 396
	// line 394
	// line 395
	v1 := r.Refresh(arg3, arg4, arg5)
	_ = v1
	// line 396
	return
	// line 393
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*customTitleBtn).MouseMoved
// Source: ui/window.go:398 (VA: 0x140a8ec80, Size: 32 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *customTitleBtn) MouseMoved(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 398
	return
}

// Symbol: as-auto-switcher/ui.(*customTitleBtn).Tapped
// Source: ui/window.go:400 (VA: 0x140a8eca0, Size: 96 bytes)
// Recovered signature: func(*v2.PointEvent)
func (r *customTitleBtn) Tapped(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 400
	// line 401
	if r.onTapped == nil {
		goto L_0027
	}
	// line 402
	// line 404
L_0027:
	v1 := r.Refresh(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 405
	return
	// line 400
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.newCustomCloseBtn
// Source: ui/window.go:415 (VA: 0x140a8ed00, Size: 416 bytes)
func newCustomCloseBtn(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 415
	// line 26
	// line 416
	goto L_004d
L_004d:
	// line 417
	// line 94
	v1 := new(struct{})
	_ = v1
	// line 95
	// line 417
	// line 95
	goto L_00b5
	// line 417
	// line 95
	// line 417
L_00b5:
	// line 95
	// line 417
	// line 418
	// line 83
	v2 := theme.TextSize(v1, 80, arg3, arg4, arg5)
	_ = v2
	// line 80
	v3 := new(struct{})
	_ = v3
	// line 81
	// line 82
	// line 419
	goto L_0123
L_0123:
	// line 420
	// line 421
	// line 422
	// line 153
	// line 26
	// line 30
	// line 423
	return
	// line 415
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*customCloseBtn).CreateRenderer
// Source: ui/window.go:426 (VA: 0x140a8eea0, Size: 576 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *customCloseBtn) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 426
	// line 428
	// line 427
	// line 52
	// line 12
	goto L_00b6
L_00b6:
	// line 427
	goto L_0109
L_0109:
	// line 113
	// line 12
	goto L_017b
L_017b:
	// line 204
	// line 20
	goto L_01f5
L_01f5:
	// line 428
	return
	// line 426
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*customCloseBtn).MouseIn
// Source: ui/window.go:431 (VA: 0x140a8f0e0, Size: 192 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *customCloseBtn) MouseIn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 431
	// line 435
	// line 432
	// line 433
	// line 434
	v1 := r.Refresh(arg3, arg4, arg5)
	_ = v1
	// line 435
	return
	// line 431
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*customCloseBtn).MouseOut
// Source: ui/window.go:437 (VA: 0x140a8f1a0, Size: 192 bytes)
// Recovered signature: func()
func (r *customCloseBtn) MouseOut(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 437
	// line 441
	// line 438
	// line 439
	// line 440
	v1 := r.Refresh(arg3, arg4, arg5)
	_ = v1
	// line 441
	return
	// line 437
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*customCloseBtn).MouseMoved
// Source: ui/window.go:443 (VA: 0x140a8f260, Size: 32 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *customCloseBtn) MouseMoved(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 443
	return
}

// Symbol: as-auto-switcher/ui.(*customCloseBtn).Tapped
// Source: ui/window.go:445 (VA: 0x140a8f280, Size: 64 bytes)
// Recovered signature: func(*v2.PointEvent)
func (r *customCloseBtn) Tapped(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 445
	// line 446
	if r.onTapped == nil {
		goto L_0018
	}
	// line 447
L_0018:
	// line 449
	return
	// line 445
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*headerCaptionLayout).MinSize
// Source: ui/window.go:463 (VA: 0x140a8f2c0, Size: 448 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *headerCaptionLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 463
	// line 465
	if r.left != nil {
		goto L_002d
	}
	goto L_0060
L_002d:
	// line 468
	// line 465
	goto L_0060
	// line 466
	// line 468
L_0060:
	if r.right != nil {
		goto L_007d
	}
	goto L_00ce
L_007d:
	// line 471
	// line 481
	// line 475
	// line 468
	goto L_00ce
	// line 469
	// line 471
	// line 481
	// line 475
L_00ce:
	// line 471
	if r.center != nil {
		goto L_00e2
	}
	goto L_0141
L_00e2:
	// line 481
	// line 475
	// line 481
	// line 471
	goto L_0141
	// line 472
	// line 481
	// line 475
	// line 481
	// line 474
	// line 475
L_0141:
	// line 478
	// line 481
	v1 := theme.Padding(arg1, arg3, arg4, arg5)
	_ = v1
	return
	// line 463
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*headerCaptionLayout).Layout
// Source: ui/window.go:484 (VA: 0x140a8f480, Size: 1120 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *headerCaptionLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 484
	// line 487
	// line 485
	v1 := theme.Padding(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 487
	if r.left != nil {
		goto L_0045
	}
	goto L_00c5
L_0045:
	// line 495
	// line 508
	// line 487
	goto L_00c5
	// line 488
	// line 489
	// line 490
	// line 495
	// line 508
	// line 493
L_00c5:
	// line 495
	if r.right != nil {
		goto L_00e5
	}
	// line 505
	// line 495
	goto L_019b
L_00e5:
	// line 505
	// line 508
	// line 507
	// line 505
	// line 495
	goto L_019b
	// line 496
	// line 497
	// line 498
	// line 501
	// line 502
	// line 505
	// line 508
	// line 507
	// line 505
L_019b:
	if r.center != nil {
		goto L_01ae
	}
	goto L_01e0
L_01ae:
	// line 508
	// line 507
	// line 512
	// line 511
	// line 505
	// line 522
L_01e0:
	// line 505
	// line 507
	// line 508
	goto L_01f5
L_01f5:
	// line 511
	// line 512
	goto L_0206
	// line 514
L_0206:
	// line 515
	// line 518
	// line 519
	// line 522
	// line 529
	// line 537
	// line 522
	if r.app == 0 {
		goto L_03f1
	}
	// line 524
	v2 := fyne.CurrentApp(r, arg3, arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_0274
	}
	goto L_0297
L_0274:
	// line 525
L_0297:
	// line 524
	// line 529
	// line 524
	goto L_0312
	// line 525
	// line 530
	goto L_0312
	// line 529
L_0312:
	// line 530
	goto L_0372
	// line 533
	// line 530
	goto L_0372
	// line 531
	// line 533
L_0372:
	// line 534
	// line 535
	// line 536
	// line 537
	// line 538
	// line 61
	v3 := atomic.StorePointer(r.app, 24, 1, arg5)
	_ = v3
L_03f1:
	// line 541
	return
	// line 484
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).UpdateCardHeight
// Source: ui/window.go:552 (VA: 0x140a8f8e0, Size: 64 bytes)
func (r *App) UpdateCardHeight(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 552
	// line 553
	v1 := r.UpdateCardHeightWithWarning(arg1, arg3, arg4, arg5)
	_ = v1
	// line 554
	return
	// line 552
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).UpdateCardHeightWithWarning
// Source: ui/window.go:558 (VA: 0x140a8f920, Size: 288 bytes)
func (r *App) UpdateCardHeightWithWarning(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 558
	// line 559
	if r == nil {
		goto L_00eb
	}
	// line 562
	// line 559
	// line 563
	v1 := arg1.UpdateCardHeightWithWarning(arg2, arg3, arg4, arg5)
	_ = v1
	// line 565
	// line 559
	// line 568
	// line 565
	// line 568
	// line 571
	// line 559
	// line 572
	if arg2 == nil {
		goto L_0090
	}
	// line 573
L_0090:
	// line 575
	goto L_00a8
L_00a8:
	// line 576
	// line 577
	// line 578
	v2 := arg1.Refresh(arg3, arg5)
	_ = v2
	// line 579
	// line 580
	v3 := r.Refresh(arg3, arg5)
	_ = v3
	// line 584
	return
	// line 566
	return
L_00eb:
	// line 560
	return
	// line 558
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*compactFooterLayout).MinSize
// Source: ui/window.go:592 (VA: 0x140a8fa40, Size: 224 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *compactFooterLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 592
	// line 594
	goto L_002d
L_001c:
L_002d:
	// line 595
	goto L_001c
	// line 596
	goto L_001c
	// line 602
	return
	// line 592
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*compactFooterLayout).Layout
// Source: ui/window.go:605 (VA: 0x140a8fb20, Size: 320 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *compactFooterLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 605
	// line 606
	if arg2 < 2 {
		goto L_00e1
	}
	// line 609
	// line 613
	// line 616
	// line 610
	// line 613
	// line 614
	// line 617
	if arg2 <= 2 {
		goto L_00a0
	}
L_00a0:
	// line 620
	// line 621
	// line 622
	return
L_00e1:
	// line 607
	return
	// line 605
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.newAutoSwitchToggle
// Source: ui/window.go:646 (VA: 0x140a8fc60, Size: 864 bytes)
func newAutoSwitchToggle(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 646
	// line 83
	// line 647
	v1 := new(struct{})
	_ = v1
	// line 648
	// line 650
	// line 649
	// line 650
	// line 649
	// line 650
	// line 649
	// line 650
	// line 649
	// line 650
	// line 653
	// line 94
	v2 := new(struct{})
	_ = v2
	// line 95
	// line 653
	// line 95
	goto L_0117
	// line 653
	// line 95
	// line 653
L_0117:
	// line 95
	// line 653
	// line 654
	// line 63
	// line 655
	// line 83
	// line 63
	// line 83
	// line 87
	// line 48
	// line 89
	v3 := canvas.Refresh(v2, v1, arg3, arg5)
	_ = v3
	// line 656
	// line 65
	// line 43
	// line 65
	// line 69
	// line 38
	// line 71
	v4 := canvas.repaint(v3, v1, arg3, arg5)
	_ = v4
	// line 658
	// line 31
	v5 := new(struct{})
	_ = v5
	// line 658
	// line 31
	goto L_020f
	// line 658
	// line 31
	// line 658
L_020f:
	// line 31
	// line 658
	// line 659
	v6 := v5.Resize(v1, arg3, arg5)
	_ = v6
	// line 83
	// line 661
	if arg0 == nil {
		goto L_0299
	}
	// line 662
	// line 663
	v7 := v1.Move(arg3, arg5)
	_ = v7
	goto L_02f5
L_0299:
	// line 665
	// line 666
	v8 := v1.Move(arg3, arg5)
	_ = v8
L_02f5:
	// line 669
	// line 153
	// line 26
	// line 30
	// line 670
	return
	// line 646
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*AutoSwitchToggle).CreateRenderer
// Source: ui/window.go:673 (VA: 0x140a8ffc0, Size: 192 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *AutoSwitchToggle) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 673
	// line 26
	// line 674
	// line 26
	// line 30
	// line 675
	goto L_0079
L_0079:
	return
	// line 673
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*AutoSwitchToggle).MinSize
// Source: ui/window.go:678 (VA: 0x140a90080, Size: 96 bytes)
// Recovered signature: func() v2.Size
func (r *AutoSwitchToggle) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 678
	// line 679
	// line 26
	// line 30
	// line 680
	return
	// line 678
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*AutoSwitchToggle).Tapped
// Source: ui/window.go:683 (VA: 0x140a900e0, Size: 96 bytes)
// Recovered signature: func(*v2.PointEvent)
func (r *AutoSwitchToggle) Tapped(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 683
	// line 686
	// line 684
	r.isOn = r.isOn
	// line 685
	v1 := r.updateVisuals(arg1, r.isOn, arg3, arg4, arg5)
	_ = v1
	// line 686
	if r.onChange == nil {
		goto L_003c
	}
	// line 687
L_003c:
	// line 689
	return
	// line 683
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*AutoSwitchToggle).Cursor
// Source: ui/window.go:692 (VA: 0x140a90140, Size: 32 bytes)
// Recovered signature: func() desktop.Cursor
func (r *AutoSwitchToggle) Cursor(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 692
	return
}

// Symbol: as-auto-switcher/ui.(*AutoSwitchToggle).MouseIn
// Source: ui/window.go:695 (VA: 0x140a90160, Size: 32 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *AutoSwitchToggle) MouseIn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 695
	return
}

// Symbol: as-auto-switcher/ui.(*AutoSwitchToggle).MouseOut
// Source: ui/window.go:696 (VA: 0x140a90180, Size: 32 bytes)
// Recovered signature: func()
func (r *AutoSwitchToggle) MouseOut(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 696
	return
}

// Symbol: as-auto-switcher/ui.(*AutoSwitchToggle).MouseMoved
// Source: ui/window.go:697 (VA: 0x140a901a0, Size: 32 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *AutoSwitchToggle) MouseMoved(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 697
	return
}

// Symbol: as-auto-switcher/ui.(*AutoSwitchToggle).IsOn
// Source: ui/window.go:700 (VA: 0x140a901c0, Size: 32 bytes)
// Recovered signature: func() bool
func (r *AutoSwitchToggle) IsOn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 700
	return
}

// Symbol: as-auto-switcher/ui.(*AutoSwitchToggle).SetOn
// Source: ui/window.go:703 (VA: 0x140a901e0, Size: 128 bytes)
// Recovered signature: func(bool)
func (r *AutoSwitchToggle) SetOn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 703
	// line 704
	if r.isOn == arg1 {
		goto L_0042
	}
	// line 707
	r.isOn = arg1
	// line 708
	v1 := r.updateVisuals(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 709
	if r.onChange == nil {
		goto L_003c
	}
	// line 710
L_003c:
	// line 712
	return
L_0042:
	// line 705
	return
	// line 703
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*AutoSwitchToggle).SetPalette
// Source: ui/window.go:714 (VA: 0x140a90260, Size: 160 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *AutoSwitchToggle) SetPalette(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 714
	// line 715
	// line 717
	// line 715
	// line 716
	// line 715
	// line 716
	v1 := r.updateVisuals(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 717
	return
	// line 714
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*AutoSwitchToggle).updateVisuals
// Source: ui/window.go:719 (VA: 0x140a90300, Size: 352 bytes)
// Recovered signature: func()
func (r *AutoSwitchToggle) updateVisuals(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 719
	// line 720
	if r.isOn == 0 {
		goto L_0063
	}
	// line 721
	goto L_00a7
L_0063:
	// line 723
L_00a7:
	// line 35
	// line 725
	// line 726
	// line 729
	// line 730
	if r.isOn == 0 {
		goto L_00f8
	}
	// line 731
	v1 := r.thumb.Move(r, arg3, arg4, arg5)
	_ = v1
	goto L_0105
L_00f8:
	// line 733
	v2 := r.thumb.Move(r, arg3, arg4, arg5)
	_ = v2
L_0105:
	// line 735
	// line 76
	v3 := canvas.Refresh(v2, r.track, r, arg3, arg4, arg5)
	_ = v3
	// line 736
	// line 67
	v4 := canvas.Refresh(v3, r.thumb, r, arg3, arg4, arg5)
	_ = v4
	// line 737
	v5 := r.Refresh(arg3, arg4, arg5)
	_ = v5
	// line 738
	return
	// line 719
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*autoSwitchToggleRenderer).MinSize
// Source: ui/window.go:745 (VA: 0x140a90460, Size: 32 bytes)
// Recovered signature: func() v2.Size
func (r *autoSwitchToggleRenderer) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 745
	return
}

// Symbol: as-auto-switcher/ui.(*autoSwitchToggleRenderer).Layout
// Source: ui/window.go:748 (VA: 0x140a90480, Size: 384 bytes)
// Recovered signature: func(v2.Size)
func (r *autoSwitchToggleRenderer) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 748
	// line 753
	// line 754
	// line 758
	// line 65
	// line 43
	// line 65
	// line 69
	// line 38
	// line 71
	v1 := canvas.repaint(r, r.toggle, arg3, arg4, arg5)
	_ = v1
	// line 759
	// line 761
	// line 759
	// line 83
	// line 63
	// line 83
	// line 87
	// line 48
	// line 89
	v2 := canvas.Refresh(r, r.toggle, arg3, arg4, arg5)
	_ = v2
	// line 762
	// line 761
	// line 762
	// line 761
	// line 762
	// line 763
	v3 := r.toggle.Move(arg3, arg4, arg5)
	_ = v3
	goto L_0115
	// line 765
	v4 := r.toggle.Move(arg3, arg4, arg5)
	_ = v4
L_0115:
	// line 767
	v5 := r.toggle.Resize(arg3, arg4, arg5)
	_ = v5
	// line 768
	return
	// line 748
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*autoSwitchToggleRenderer).Refresh
// Source: ui/window.go:770 (VA: 0x140a90600, Size: 288 bytes)
// Recovered signature: func()
func (r *autoSwitchToggleRenderer) Refresh(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 770
	// line 771
	// line 772
	goto L_00b2
	// line 774
L_00b2:
	// line 776
	// line 76
	v1 := canvas.Refresh(r.toggle, arg3, arg5)
	_ = v1
	// line 777
	// line 67
	v2 := canvas.Refresh(v1, r.toggle, arg3, arg5)
	_ = v2
	// line 778
	// line 35
	// line 778
	v3 := r.Layout(r.toggle, arg3, arg5)
	_ = v3
	// line 779
	return
	// line 770
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*autoSwitchToggleRenderer).Objects
// Source: ui/window.go:781 (VA: 0x140a90720, Size: 192 bytes)
// Recovered signature: func() []v2.CanvasObject
func (r *autoSwitchToggleRenderer) Objects(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 781
	// line 782
	return
	// line 781
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*autoSwitchToggleRenderer).Destroy
// Source: ui/window.go:785 (VA: 0x140a907e0, Size: 32 bytes)
// Recovered signature: func()
func (r *autoSwitchToggleRenderer) Destroy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 785
	return
}

// Symbol: as-auto-switcher/ui.(*App).AutoSwitchLabelWidget
// Source: ui/window.go:795 (VA: 0x140a90800, Size: 32 bytes)
func (r *App) AutoSwitchLabelWidget(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 795
	return
}

// Symbol: as-auto-switcher/ui.headerRightClusterLayout.MinSize
// Source: ui/window.go:800 (VA: 0x140a90820, Size: 320 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r headerRightClusterLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 800
	// line 804
	// line 802
	v1 := theme.Padding(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 804
	goto L_0061
L_003f:
	// line 810
	// line 804
L_0061:
	// line 805
	// line 810
	// line 804
	// line 806
	goto L_003f
	// line 808
	// line 804
	// line 809
	if r == nil {
		goto L_00e3
	}
	// line 810
	goto L_00ef
L_00e3:
	// line 812
L_00ef:
	// line 813
	if r > nil {
		goto L_0101
	}
	// line 816
L_0101:
	// line 804
	goto L_003f
	// line 818
	return
	// line 800
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.headerRightClusterLayout.Layout
// Source: ui/window.go:821 (VA: 0x140a90960, Size: 384 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r headerRightClusterLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 821
	// line 824
	// line 823
	v1 := theme.Padding(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 824
	goto L_0050
L_003c:
	// line 835
L_0050:
	// line 824
	// line 825
	// line 835
	// line 824
	// line 826
	goto L_003c
	// line 828
	// line 829
	// line 830
	// line 833
	// line 834
	// line 835
	goto L_003c
	// line 837
	return
	// line 821
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.row2RightClusterLayout.MinSize
// Source: ui/window.go:841 (VA: 0x140a90ae0, Size: 288 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r row2RightClusterLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 841
	// line 844
	// line 843
	v1 := theme.Padding(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 844
	goto L_0046
L_003a:
L_0046:
	if arg1 <= 0 {
		goto L_00ee
	}
	// line 845
	// line 844
	// line 851
	// line 844
	// line 846
	goto L_003a
	// line 848
	// line 849
	// line 850
	if 0 <= nil {
		goto L_00d1
	}
	// line 851
	goto L_00d7
L_00d1:
L_00d7:
	// line 853
	if 0 > nil {
		goto L_003a
	}
	goto L_003a
L_00ee:
	// line 857
	return
	// line 841
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.row2RightClusterLayout.Layout
// Source: ui/window.go:860 (VA: 0x140a90c00, Size: 384 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r row2RightClusterLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 860
	// line 863
	// line 862
	v1 := theme.Padding(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 863
	goto L_0050
L_003c:
	// line 874
L_0050:
	// line 863
	// line 864
	// line 874
	// line 863
	// line 865
	goto L_003c
	// line 867
	// line 868
	// line 869
	// line 872
	// line 873
	// line 874
	goto L_003c
	// line 876
	return
	// line 860
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.newMaskAccountsToggle
// Source: ui/window.go:903 (VA: 0x140a90d80, Size: 864 bytes)
func newMaskAccountsToggle(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 903
	// line 83
	// line 904
	v1 := new(struct{})
	_ = v1
	// line 905
	// line 907
	// line 906
	// line 907
	// line 906
	// line 907
	// line 906
	// line 907
	// line 906
	// line 907
	// line 910
	// line 94
	v2 := new(struct{})
	_ = v2
	// line 95
	// line 910
	// line 95
	goto L_0117
	// line 910
	// line 95
	// line 910
L_0117:
	// line 95
	// line 910
	// line 911
	// line 63
	// line 912
	// line 83
	// line 63
	// line 83
	// line 87
	// line 48
	// line 89
	v3 := canvas.Refresh(v2, v1, arg3, arg5)
	_ = v3
	// line 913
	// line 65
	// line 43
	// line 65
	// line 69
	// line 38
	// line 71
	v4 := canvas.repaint(v3, v1, arg3, arg5)
	_ = v4
	// line 915
	// line 31
	v5 := new(struct{})
	_ = v5
	// line 915
	// line 31
	goto L_020f
	// line 915
	// line 31
	// line 915
L_020f:
	// line 31
	// line 915
	// line 916
	v6 := v5.Resize(v1, arg3, arg5)
	_ = v6
	// line 83
	// line 918
	if arg0 == nil {
		goto L_0299
	}
	// line 919
	// line 920
	v7 := v1.Move(arg3, arg5)
	_ = v7
	goto L_02f5
L_0299:
	// line 922
	// line 923
	v8 := v1.Move(arg3, arg5)
	_ = v8
L_02f5:
	// line 926
	// line 153
	// line 26
	// line 30
	// line 927
	return
	// line 903
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*MaskAccountsToggle).CreateRenderer
// Source: ui/window.go:934 (VA: 0x140a910e0, Size: 192 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *MaskAccountsToggle) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 934
	// line 26
	// line 935
	// line 26
	// line 30
	// line 936
	goto L_0079
L_0079:
	return
	// line 934
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*MaskAccountsToggle).MinSize
// Source: ui/window.go:939 (VA: 0x140a911a0, Size: 96 bytes)
// Recovered signature: func() v2.Size
func (r *MaskAccountsToggle) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 939
	// line 940
	// line 26
	// line 30
	// line 941
	return
	// line 939
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*MaskAccountsToggle).Tapped
// Source: ui/window.go:944 (VA: 0x140a91200, Size: 96 bytes)
// Recovered signature: func(*v2.PointEvent)
func (r *MaskAccountsToggle) Tapped(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 944
	// line 947
	// line 945
	r.isOn = r.isOn
	// line 946
	v1 := r.updateVisuals(arg1, r.isOn, arg3, arg4, arg5)
	_ = v1
	// line 947
	if r.onChange == nil {
		goto L_003c
	}
	// line 948
L_003c:
	// line 950
	return
	// line 944
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*MaskAccountsToggle).Cursor
// Source: ui/window.go:953 (VA: 0x140a91260, Size: 32 bytes)
// Recovered signature: func() desktop.Cursor
func (r *MaskAccountsToggle) Cursor(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 953
	return
}

// Symbol: as-auto-switcher/ui.(*MaskAccountsToggle).MouseIn
// Source: ui/window.go:956 (VA: 0x140a91280, Size: 32 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *MaskAccountsToggle) MouseIn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 956
	return
}

// Symbol: as-auto-switcher/ui.(*MaskAccountsToggle).MouseOut
// Source: ui/window.go:957 (VA: 0x140a912a0, Size: 32 bytes)
// Recovered signature: func()
func (r *MaskAccountsToggle) MouseOut(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 957
	return
}

// Symbol: as-auto-switcher/ui.(*MaskAccountsToggle).MouseMoved
// Source: ui/window.go:958 (VA: 0x140a912c0, Size: 32 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *MaskAccountsToggle) MouseMoved(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 958
	return
}

// Symbol: as-auto-switcher/ui.(*MaskAccountsToggle).IsOn
// Source: ui/window.go:961 (VA: 0x140a912e0, Size: 32 bytes)
// Recovered signature: func() bool
func (r *MaskAccountsToggle) IsOn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 961
	return
}

// Symbol: as-auto-switcher/ui.(*MaskAccountsToggle).SetOn
// Source: ui/window.go:964 (VA: 0x140a91300, Size: 128 bytes)
// Recovered signature: func(bool)
func (r *MaskAccountsToggle) SetOn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 964
	// line 965
	if r.isOn == arg1 {
		goto L_0042
	}
	// line 968
	r.isOn = arg1
	// line 969
	v1 := r.updateVisuals(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 970
	if r.onChange == nil {
		goto L_003c
	}
	// line 971
L_003c:
	// line 973
	return
L_0042:
	// line 966
	return
	// line 964
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*MaskAccountsToggle).SetPalette
// Source: ui/window.go:975 (VA: 0x140a91380, Size: 160 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *MaskAccountsToggle) SetPalette(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 975
	// line 976
	// line 978
	// line 976
	// line 977
	// line 976
	// line 977
	v1 := r.updateVisuals(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 978
	return
	// line 975
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*MaskAccountsToggle).updateVisuals
// Source: ui/window.go:980 (VA: 0x140a91420, Size: 352 bytes)
// Recovered signature: func()
func (r *MaskAccountsToggle) updateVisuals(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 980
	// line 981
	if r.isOn == 0 {
		goto L_0063
	}
	// line 982
	goto L_00a7
L_0063:
	// line 984
L_00a7:
	// line 35
	// line 986
	// line 987
	// line 990
	// line 991
	if r.isOn == 0 {
		goto L_00f8
	}
	// line 992
	v1 := r.thumb.Move(r, arg3, arg4, arg5)
	_ = v1
	goto L_0105
L_00f8:
	// line 994
	v2 := r.thumb.Move(r, arg3, arg4, arg5)
	_ = v2
L_0105:
	// line 996
	// line 76
	v3 := canvas.Refresh(v2, r.track, r, arg3, arg4, arg5)
	_ = v3
	// line 997
	// line 67
	v4 := canvas.Refresh(v3, r.thumb, r, arg3, arg4, arg5)
	_ = v4
	// line 998
	v5 := r.Refresh(arg3, arg4, arg5)
	_ = v5
	// line 999
	return
	// line 980
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*maskAccountsToggleRenderer).MinSize
// Source: ui/window.go:1006 (VA: 0x140a91580, Size: 32 bytes)
// Recovered signature: func() v2.Size
func (r *maskAccountsToggleRenderer) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1006
	return
}

// Symbol: as-auto-switcher/ui.(*maskAccountsToggleRenderer).Layout
// Source: ui/window.go:1009 (VA: 0x140a915a0, Size: 384 bytes)
// Recovered signature: func(v2.Size)
func (r *maskAccountsToggleRenderer) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1009
	// line 1013
	// line 1014
	// line 1018
	// line 65
	// line 43
	// line 65
	// line 69
	// line 38
	// line 71
	v1 := canvas.repaint(r, r.toggle, arg3, arg4, arg5)
	_ = v1
	// line 1019
	// line 1021
	// line 1019
	// line 83
	// line 63
	// line 83
	// line 87
	// line 48
	// line 89
	v2 := canvas.Refresh(r, r.toggle, arg3, arg4, arg5)
	_ = v2
	// line 1022
	// line 1021
	// line 1022
	// line 1021
	// line 1022
	// line 1023
	v3 := r.toggle.Move(arg3, arg4, arg5)
	_ = v3
	goto L_0115
	// line 1025
	v4 := r.toggle.Move(arg3, arg4, arg5)
	_ = v4
L_0115:
	// line 1027
	v5 := r.toggle.Resize(arg3, arg4, arg5)
	_ = v5
	// line 1028
	return
	// line 1009
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*maskAccountsToggleRenderer).Refresh
// Source: ui/window.go:1030 (VA: 0x140a91720, Size: 288 bytes)
// Recovered signature: func()
func (r *maskAccountsToggleRenderer) Refresh(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1030
	// line 1031
	// line 1032
	goto L_00b2
	// line 1034
L_00b2:
	// line 1036
	// line 76
	v1 := canvas.Refresh(r.toggle, arg3, arg5)
	_ = v1
	// line 1037
	// line 67
	v2 := canvas.Refresh(v1, r.toggle, arg3, arg5)
	_ = v2
	// line 1038
	// line 35
	// line 1038
	v3 := r.Layout(r.toggle, arg3, arg5)
	_ = v3
	// line 1039
	return
	// line 1030
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*maskAccountsToggleRenderer).Objects
// Source: ui/window.go:1041 (VA: 0x140a91840, Size: 192 bytes)
// Recovered signature: func() []v2.CanvasObject
func (r *maskAccountsToggleRenderer) Objects(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1041
	// line 1042
	return
	// line 1041
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*maskAccountsToggleRenderer).Destroy
// Source: ui/window.go:1045 (VA: 0x140a91900, Size: 32 bytes)
// Recovered signature: func()
func (r *maskAccountsToggleRenderer) Destroy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1045
	return
}

// Symbol: as-auto-switcher/ui.(*App).MaskAccountsLabelWidget
// Source: ui/window.go:1051 (VA: 0x140a91920, Size: 32 bytes)
func (r *App) MaskAccountsLabelWidget(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1051
	return
}

// Symbol: as-auto-switcher/ui.(*App).MaskAccountsToggleWidget
// Source: ui/window.go:1056 (VA: 0x140a91940, Size: 32 bytes)
func (r *App) MaskAccountsToggleWidget(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1056
	return
}

// Symbol: as-auto-switcher/ui.(*App).HeaderDividers
// Source: ui/window.go:1061 (VA: 0x140a91960, Size: 32 bytes)
func (r *App) HeaderDividers(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1061
	return
}

// Symbol: as-auto-switcher/ui.(*App).Row2Dividers
// Source: ui/window.go:1066 (VA: 0x140a91980, Size: 32 bytes)
func (r *App) Row2Dividers(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1066
	return
}
