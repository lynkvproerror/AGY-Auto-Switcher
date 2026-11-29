// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/codex/view.go).
package codex

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/ui/shared"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	widget_internal "fyne.io/fyne/v2/internal/widget"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"strings"
)

// codexEmptyLayout size=0 bytes
type codexEmptyLayout struct {
}

// Symbol: as-auto-switcher/ui/codex.NewCodexView
// Source: ui/codex/view.go:60 (VA: 0x140a43f60, Size: 5952 bytes)
func NewCodexView(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 60
	// line 26
	// line 66
	v1 := new(struct{})
	_ = v1
	// line 67
	// line 68
	// line 69
	// line 70
	// line 71
	// line 67
	// line 68
	// line 69
	// line 70
	// line 71
	// line 72
	// line 73
	// line 67
	// line 72
	// line 73
	// line 67
	// line 68
	// line 67
	// line 68
	// line 69
	// line 70
	// line 71
	// line 72
	// line 73
	// line 938
	v2 := theme.safeIconLookup("contentAdd", 10, arg6, arg5)
	_ = v2
	// line 77
	goto L_0238
L_0238:
	// line 85
	v3 := new(struct{})
	_ = v3
	// line 87
	// line 88
	// line 87
	goto L_0293
	// line 88
L_0293:
	// line 87
	// line 88
	// line 91
	// line 153
	// line 26
	// line 30
	// line 77
	goto L_02ee
L_02ee:
	// line 1251
	v4 := theme.safeIconLookup("viewRefresh", 11, v1, arg5)
	_ = v4
	// line 82
	goto L_0358
L_0358:
	// line 85
	v5 := new(struct{})
	_ = v5
	// line 87
	// line 88
	// line 87
	goto L_03b3
	// line 88
L_03b3:
	// line 87
	// line 88
	// line 91
	// line 153
	// line 26
	// line 30
	// line 82
	goto L_040e
L_040e:
	// line 1251
	v6 := theme.safeIconLookup("viewRefresh", 11, v1, arg5)
	_ = v6
	// line 89
	goto L_0478
L_0478:
	// line 85
	v7 := new(struct{})
	_ = v7
	// line 87
	// line 88
	// line 87
	goto L_04d3
	// line 88
L_04d3:
	// line 87
	// line 88
	// line 91
	// line 153
	// line 26
	// line 30
	// line 89
	goto L_0536
	// line 96
	// line 89
	// line 96
L_0536:
	// line 89
	// line 96
	// line 97
	v8 := v1.Disable(arg5)
	_ = v8
	// line 98
	v9 := v1.Disable(arg5)
	_ = v9
	// line 99
	v10 := v1.Disable(arg5)
	_ = v10
	// line 74
	v11 := new(struct{})
	_ = v11
	// line 76
	goto L_059e
L_059e:
	// line 79
	// line 153
	// line 26
	// line 30
	// line 101
	goto L_05f7
L_05f7:
	// line 103
	// line 12
	goto L_064a
L_064a:
	goto L_06b5
L_06b5:
	// line 104
	// line 12
	goto L_0718
L_0718:
	goto L_0783
L_0783:
	// line 105
	// line 12
	goto L_07e6
L_07e6:
	goto L_0852
L_0852:
	// line 106
	// line 12
	goto L_08b5
L_08b5:
	goto L_0920
L_0920:
	// line 102
	// line 103
	// line 104
	// line 105
	// line 106
	// line 103
	goto L_09ae
	// line 104
	// line 105
	// line 106
L_09ae:
	// line 102
	// line 103
	// line 104
	// line 105
	// line 106
	// line 87
	// line 12
	// line 102
	// line 12
	goto L_0a4e
	// line 102
	// line 12
	// line 102
L_0a4e:
	// line 12
	// line 102
	// line 113
	// line 12
	// line 108
	goto L_0abe
L_0abe:
	// line 109
	v12 := container.NewBorder()
	_ = v12
	goto L_0b1a
L_0b1a:
	// line 112
	// line 282
	v13 := new(struct{})
	_ = v13
	goto L_0b67
L_0b67:
	// line 113
	// line 114
	// line 53
	// line 116
	// line 64
	v14 := new(struct{})
	_ = v14
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 116
	goto L_0c30
L_0c30:
	// line 49
	// line 64
	v15 := new(struct{})
	_ = v15
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 117
	goto L_0ccc
L_0ccc:
	// line 118
	// line 119
	// line 121
	// line 94
	v16 := new(struct{})
	_ = v16
	// line 95
	// line 121
	// line 95
	goto L_0d52
	// line 121
	// line 95
	// line 121
L_0d52:
	// line 95
	// line 121
	// line 122
	// line 123
	// line 124
	// line 126
	goto L_0df3
L_0df3:
	// line 52
	// line 12
	goto L_0e60
L_0e60:
	// line 126
	goto L_0eb2
L_0eb2:
	// line 123
	// line 12
	goto L_0f67
L_0f67:
	// line 129
	goto L_0fb6
L_0fb6:
	// line 12
	goto L_1021
L_1021:
	// line 129
	goto L_1072
L_1072:
	// line 103
	// line 12
	goto L_10de
L_10de:
	// line 127
	// line 128
	// line 129
	// line 128
	goto L_1142
	// line 129
L_1142:
	// line 127
	// line 128
	// line 129
	// line 113
	// line 12
	goto L_11bd
L_11bd:
	// line 127
	goto L_1210
L_1210:
	// line 103
	// line 12
	// line 127
	// line 12
	goto L_1298
	// line 127
	// line 12
	// line 127
L_1298:
	// line 12
	// line 127
	// line 22
	// line 12
	goto L_131f
L_131f:
	// line 133
	goto L_135b
L_135b:
	// line 134
	// line 103
	// line 12
	goto L_1408
L_1408:
	// line 54
	// line 700
	// line 704
	v17 := new(struct{})
	_ = v17
	// line 705
	// line 706
	goto L_145c
L_145c:
	// line 708
	// line 19
	// line 126
	// line 20
	// line 24
	// line 134
	goto L_14b7
L_14b7:
	// line 135
	v18 := v17.Hide(v1, 16)
	_ = v18
	// line 138
	// line 113
	// line 12
	// line 138
	// line 12
	goto L_15b0
	// line 138
	// line 12
	// line 138
L_15b0:
	// line 12
	// line 138
	// line 139
	v19 := container.NewBorder(32)
	_ = v19
	goto L_1654
L_1654:
	// line 141
	if arg1 == nil {
		goto L_1678
	}
	// line 142
	v20 := v1.Enable()
	_ = v20
	// line 145
L_1678:
	// line 144
	if arg2 == nil {
		goto L_16a5
	}
	// line 145
	v21 := v1.Enable()
	_ = v21
	// line 146
	v22 := v1.Enable()
	_ = v22
L_16a5:
	// line 149
	v23 := i18n.Current(v22, v1)
	_ = v23
	v24 := v1.SetLanguage(306)
	_ = v24
	// line 150
	return
	// line 60
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.NewCodexView.func1
// Source: ui/codex/view.go:77 (VA: 0x140a495c0, Size: 64 bytes)
func _NewCodexView_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	// line 78
	// line 79
	// line 81
	return
	// line 77
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.NewCodexView.func2
// Source: ui/codex/view.go:82 (VA: 0x140a49580, Size: 64 bytes)
func _NewCodexView_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 82
	// line 83
	// line 85
	// line 86
	goto L_0032
	// line 84
L_0032:
	// line 88
	return
	// line 82
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.NewCodexView.func3
// Source: ui/codex/view.go:89 (VA: 0x140a49540, Size: 64 bytes)
func _NewCodexView_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 89
	// line 90
	// line 92
	// line 93
	goto L_0032
	// line 91
L_0032:
	// line 95
	return
	// line 89
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).Content
// Source: ui/codex/view.go:155 (VA: 0x140a456a0, Size: 32 bytes)
// Recovered signature: func() *v2.Container
func (r *CodexView) Content(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 155
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).SetRightToolbar
// Source: ui/codex/view.go:159 (VA: 0x140a456c0, Size: 352 bytes)
// Recovered signature: func(v2.CanvasObject)
func (r *CodexView) SetRightToolbar(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 159
	// line 160
	if r == nil {
		goto L_0115
	}
	if r.RightToolbar == nil {
		goto L_0115
	}
	// line 163
	if arg1 != nil {
		goto L_006c
	}
	// line 164
	goto L_00f3
L_006c:
	// line 160
	// line 166
	goto L_00b1
L_00b1:
	// line 168
L_00f3:
	v1 := r.RightToolbar.Refresh(r, arg3, arg4, arg5)
	_ = v1
	// line 169
	if r.Toolbar == nil {
		goto L_010f
	}
	// line 170
	v2 := r.Toolbar.Refresh(r, arg3, arg4, arg5)
	_ = v2
L_010f:
	// line 172
	return
L_0115:
	// line 161
	return
	// line 159
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).RefreshToolbarLayout
// Source: ui/codex/view.go:175 (VA: 0x140a45820, Size: 128 bytes)
// Recovered signature: func()
func (r *CodexView) RefreshToolbarLayout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 175
	// line 176
	if r == nil {
		goto L_005e
	}
	// line 179
	if r.LeftToolbar == nil {
		goto L_0032
	}
	// line 180
	v1 := r.LeftToolbar.Refresh(arg1, arg3, arg4, arg5)
	_ = v1
	// line 182
L_0032:
	if r.RightToolbar == nil {
		goto L_004a
	}
	// line 183
	v2 := r.RightToolbar.Refresh(arg3, arg4, arg5)
	_ = v2
	// line 185
L_004a:
	if r.Toolbar == nil {
		goto L_0058
	}
	// line 186
	v3 := r.Toolbar.Refresh(r.RightToolbar, arg3, arg4, arg5)
	_ = v3
L_0058:
	// line 188
	return
L_005e:
	// line 177
	return
	// line 175
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).SetToolbarEnabled
// Source: ui/codex/view.go:191 (VA: 0x140a458a0, Size: 256 bytes)
// Recovered signature: func(bool)
func (r *CodexView) SetToolbarEnabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 191
	// line 192
	if arg1 == nil {
		goto L_007a
	}
	// line 193
	if r.Add == nil {
		goto L_0032
	}
	// line 194
	v1 := r.Add.Enable(arg1, arg3, arg4, arg5)
	_ = v1
	// line 196
L_0032:
	if r.RefreshList == nil {
		goto L_004a
	}
	// line 197
	v2 := r.RefreshList.Enable(arg3, arg4, arg5)
	_ = v2
	// line 199
L_004a:
	if r.refreshBusy != 0 {
		goto L_00ce
	}
	// line 200
	if r.RefreshAllQuota == nil {
		goto L_006a
	}
	// line 201
	v3 := r.RefreshAllQuota.Enable(arg3, arg4, arg5)
	_ = v3
	// line 203
L_006a:
	if r.Refresh == nil {
		goto L_00ce
	}
	// line 204
	v4 := r.Refresh.Enable(r.RefreshAllQuota, arg3, arg4, arg5)
	_ = v4
	goto L_00ce
L_007a:
	// line 208
	// line 209
	v5 := arg3.Disable(arg4, arg5)
	_ = v5
	// line 211
	if r.RefreshList == nil {
		goto L_00aa
	}
	// line 212
	v6 := r.RefreshList.Disable(arg3, arg4, arg5)
	_ = v6
	// line 214
L_00aa:
	if r.RefreshAllQuota == nil {
		goto L_00c0
	}
	// line 215
	v7 := r.RefreshAllQuota.Disable(arg3, arg4, arg5)
	_ = v7
	// line 217
L_00c0:
	if r.Refresh == nil {
		goto L_00ce
	}
	// line 218
	v8 := r.Refresh.Disable(r.RefreshAllQuota, arg3, arg4, arg5)
	_ = v8
L_00ce:
	// line 221
	return
	// line 191
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).SetCallbacks
// Source: ui/codex/view.go:239 (VA: 0x140a459a0, Size: 672 bytes)
// Recovered signature: func(CodexCallbacks)
func (r *CodexView) SetCallbacks(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 239
	// line 240
	// line 241
	// line 242
	// line 243
	// line 244
	// line 245
	// line 246
	// line 247
	// line 248
	// line 249
	// line 250
	// line 252
	// line 250
	// line 252
	if r.Add == nil {
		goto L_01f1
	}
	if r.OnAdd == 0 {
		goto L_01f1
	}
	// line 253
	v1 := r.Add.Enable(arg1, arg3, arg4, arg5)
	_ = v1
	// line 255
L_01f1:
	if r.RefreshList == nil {
		goto L_021b
	}
	if r.OnRefreshList != 0 {
		goto L_020e
	}
	if r.OnRefresh == 0 {
		goto L_021b
	}
L_020e:
	// line 256
	v2 := r.RefreshList.Enable(arg3, arg4, arg5)
	_ = v2
	// line 258
L_021b:
	if r.RefreshAllQuota == nil {
		goto L_024f
	}
	if r.OnRefreshAllQuota != 0 {
		goto L_0239
	}
	if r.OnRefresh == 0 {
		goto L_024f
	}
L_0239:
	if r.refreshBusy != 0 {
		goto L_024f
	}
	// line 259
	v3 := r.RefreshAllQuota.Enable(arg3, arg4, arg5)
	_ = v3
	// line 261
L_024f:
	if r.Refresh == nil {
		goto L_027d
	}
	if r.OnRefreshAllQuota != 0 {
		goto L_026c
	}
	if r.OnRefresh == 0 {
		goto L_027d
	}
L_026c:
	if r.refreshBusy != 0 {
		goto L_027d
	}
	// line 262
	v4 := r.Refresh.Enable(arg3, arg4, arg5)
	_ = v4
L_027d:
	// line 264
	return
	// line 239
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).SetCallbacksLegacy
// Source: ui/codex/view.go:267 (VA: 0x140a45c40, Size: 288 bytes)
// Recovered signature: func(func(), func(), func(string), func(string), func(string), func(string), func(string))
func (r *CodexView) SetCallbacksLegacy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 267
	// line 279
	// line 273
	// line 274
	// line 275
	// line 276
	// line 277
	// line 278
	// line 279
	// line 272
	v1 := r.SetCallbacks(arg1, arg3, arg4, arg5)
	_ = v1
	// line 281
	return
	// line 267
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).RenderCards
// Source: ui/codex/view.go:285 (VA: 0x140a45d60, Size: 3776 bytes)
// Recovered signature: func([]*manager.CodexCardView, shared.ThemePalette)
func (r *CodexView) RenderCards(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 285
	// line 289
	// line 286
	// line 289
	// line 287
	// line 286
	// line 287
	// line 286
	// line 287
	// line 286
	// line 287
	// line 286
	// line 287
	r.CurrentCards = arg1
	// line 289
	if arg2 != nil {
		goto L_011e
	}
	// line 290
	goto L_0d20
L_011e:
	// line 312
	// line 313
	// line 312
	// line 313
	// line 314
	goto L_01e0
L_01d7:
L_01e0:
	if 0 >= nil {
		goto L_0285
	}
	// line 315
	// line 314
	// line 316
	v1 := strings.TrimSpace(arg3, r.CardWidgets, -9187201950435737472)
	_ = v1
	v2 := strings.ToLower(v1, arg3, r.CardWidgets, -9187201950435737472)
	_ = v2
	// line 317
	// line 318
	goto L_025d
L_025d:
	// line 314
	goto L_01d7
L_0285:
	// line 323
	v3 := i18n.Current(r.CardWidgets, -9187201950435737472)
	_ = v3
	// line 324
	// line 325
	// line 326
	if arg2 > 8 {
		goto L_034b
	}
L_034b:
	// line 328
	// line 289
	// line 328
	goto L_0392
L_038f:
L_0392:
	if arg2 <= 0 {
		goto L_09a6
	}
	// line 329
	// line 328
	// line 332
	v4 := strings.TrimSpace(arg2)
	_ = v4
	v5 := strings.ToLower(v4, arg2)
	_ = v5
	// line 334
	goto L_0469
	// line 335
	// line 334
	goto L_0469
L_0469:
	if 0 == nil {
		goto L_05d3
	}
	// line 335
	// line 336
	// line 337
	// line 338
	// line 339
	// line 340
	// line 341
	var recv6 any
	v6 := recv6.UpdateCardState(306, r.OnSwitch, r.OnConsumeReset)
	_ = v6
	// line 347
	// line 342
	goto L_0685
L_05d3:
	// line 344
	v7 := BuildCodexCardWidget(r.OnSwitch, r.OnRefreshCard, r.OnToggle, r.OnDelete, r.OnConsumeReset)
	_ = v7
L_0685:
	// line 347
	if r.QuotaDataProvider != nil {
		goto L_0744
	}
	// line 349
	if r.QuotaProvider == nil {
		goto L_0799
	}
	// line 350
	if r.OnRefreshCard == nil {
		goto L_0732
	}
	// line 351
	v8 := v7.UpdateQuota(r.OnToggle)
	_ = v8
L_0732:
	// line 355
	goto L_0799
L_0744:
	// line 348
	v9 := v7.UpdateQuotaData()
	_ = v9
L_0799:
	// line 355
	v10 := normalizeResetEmail()
	_ = v10
	v11 := v7.SetResetBusy(v10)
	_ = v11
	// line 356
	if r.refreshBusy != 0 {
		goto L_081e
	}
L_081e:
	// line 357
	v12 := r.cardRefreshBusy.Disable(v7)
	_ = v12
	// line 360
	if arg2 < 0 {
		goto L_0856
	}
	// line 361
	// line 360
	goto L_086f
L_0856:
L_086f:
	goto L_089b
L_089b:
	// line 361
	if arg2 < 0 {
		goto L_08cf
	}
	goto L_0947
L_08cf:
	// line 328
L_0947:
	// line 361
	// line 328
	// line 365
	// line 328
	// line 361
	goto L_038f
L_09a6:
	// line 364
	goto L_09c0
L_09bb:
L_09c0:
	if 0 >= nil {
		goto L_0ae6
	}
	// line 365
	// line 364
	// line 365
	// line 378
	// line 385
	// line 378
	// line 375
	// line 364
	// line 389
	// line 364
	// line 365
	goto L_09bb
	// line 366
	// line 367
	v13 := shared.HideTooltip()
	_ = v13
	// line 369
	// line 370
	v14 := shared.HideTooltip()
	_ = v14
	// line 365
	// line 378
	// line 385
	// line 378
	// line 375
	// line 364
	// line 389
	// line 364
	goto L_09bb
L_0ae6:
	// line 375
	if 0 == nil {
		goto L_0afb
	}
	// line 378
	// line 375
	goto L_0b0f
L_0afb:
L_0b0f:
	// line 376
	if r.CardContainer != nil {
		goto L_0b1c
	}
	// line 377
	goto L_0c15
L_0b1c:
L_0b21:
	// line 385
	// line 328
	// line 385
	// line 389
	// line 385
	// line 386
	// line 201
	// line 386
	goto L_0b70
L_0b70:
	// line 385
	// line 388
	if 1 == nil {
		goto L_0bce
	}
	// line 386
	// line 389
	// line 390
	v15 := r.CardContainer.Refresh(1)
	_ = v15
	// line 391
	v16 := r.ScrollContainer.Refresh(r)
	_ = v16
	// line 386
	// line 394
L_0bce:
	// line 386
	// line 393
	if 1 == nil {
		goto L_0c09
	}
	// line 394
	// line 91
	// line 95
	// line 96
	v17 := fyne.repaint(r.EmptyContainer, 1)
	_ = v17
	// line 395
	v18 := r.ScrollContainer.Show(1)
	_ = v18
	// line 396
	v19 := r.BodyStack.Refresh(r)
	_ = v19
L_0c09:
	// line 398
	return
L_0c12:
	// line 377
L_0c15:
	if 0 >= 0 {
		goto L_0d07
	}
	// line 378
	if 0 >= nil {
		goto L_0d18
	}
	goto L_0cf5
	if 0 >= 0 {
		goto L_0d13
	}
	if 0 >= nil {
		goto L_0d0e
	}
	goto L_0ce2
	// line 377
	// line 378
	// line 377
	// line 378
	// line 377
	// line 378
L_0ce2:
	// line 385
	// line 389
	// line 377
L_0cf5:
	// line 378
	if 1 == nil {
		goto L_0c12
	}
	// line 380
	goto L_0b21
L_0d07:
	// line 377
	goto L_0b21
L_0d0e:
	// line 378
L_0d13:
L_0d18:
L_0d1d:
	// line 290
L_0d20:
	// line 291
	// line 290
	// line 292
	// line 290
	// line 293
	v20 := shared.HideTooltip()
	_ = v20
	// line 300
	// line 290
	// line 295
	// line 296
	v21 := shared.HideTooltip()
	_ = v21
	// line 300
	// line 290
	// line 296
	goto L_0d1d
	// line 300
	goto L_0dd9
L_0dd9:
	// line 301
	r.CardWidgets = 0
	// line 302
	// line 300
	// line 303
	if r.CardContainer != nil {
		goto L_0e42
	}
	// line 201
	// line 303
L_0e42:
	// line 304
	// line 187
	// line 191
	// line 305
	v22 := r.ScrollContainer.Hide(r.EmptyContainer)
	_ = v22
	// line 306
	v23 := r.CardContainer.Refresh(r)
	_ = v23
	// line 307
	v24 := r.BodyStack.Refresh(r)
	_ = v24
	// line 309
	return
	// line 285
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).SetRefreshBusy
// Source: ui/codex/view.go:400 (VA: 0x140a46c20, Size: 608 bytes)
// Recovered signature: func(bool)
func (r *CodexView) SetRefreshBusy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 400
	// line 402
	// line 401
	r.refreshBusy = arg1
	// line 402
	if arg1 == nil {
		goto L_0082
	}
	// line 403
	if r.RefreshAllQuota == nil {
		goto L_005f
	}
	// line 404
	v1 := r.RefreshAllQuota.Disable(arg1, arg3, arg4, arg5)
	_ = v1
	// line 406
	// line 402
L_005f:
	// line 406
	if r.Refresh == nil {
		goto L_00c4
	}
	// line 407
	v2 := r.Refresh.Disable(arg1, arg3, arg4, arg5)
	_ = v2
	// line 417
	// line 402
	// line 407
	goto L_00c4
L_0082:
	// line 410
	if r.RefreshAllQuota == nil {
		goto L_00a3
	}
	// line 411
	v3 := r.RefreshAllQuota.Enable(arg1, arg3, arg4, arg5)
	_ = v3
	// line 413
	// line 402
L_00a3:
	// line 413
	if r.Refresh == nil {
		goto L_00c4
	}
	// line 414
	v4 := r.Refresh.Enable(arg1, arg3, arg4, arg5)
	_ = v4
	// line 417
	// line 402
L_00c4:
	// line 417
	goto L_0111
L_00e6:
	// line 424
	// line 417
	// line 402
L_0111:
	// line 417
	// line 402
	// line 418
	if arg1 == nil {
		goto L_0132
	}
	goto L_01a6
L_0132:
	// line 417
	// line 418
	v5 := strings.TrimSpace(r.CardWidgets, 1)
	_ = v5
	v6 := strings.ToLower(v5, r.CardWidgets, 1)
	_ = v6
	// line 424
	// line 417
	// line 402
	// line 417
	// line 418
	// line 417
L_01a6:
	// line 418
	// line 421
	v7 := arg1.Enable(r.CardWidgets)
	_ = v7
	goto L_00e6
	// line 419
	v8 := r.CardWidgets.Disable()
	_ = v8
	goto L_00e6
	// line 424
	v9 := i18n.Current(v8, r.CardWidgets)
	_ = v9
	v10 := r.SetRefreshLabel(306)
	_ = v10
	// line 425
	return
	// line 400
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).SetCardRefreshBusy
// Source: ui/codex/view.go:428 (VA: 0x140a46e80, Size: 544 bytes)
// Recovered signature: func(string, bool)
func (r *CodexView) SetCardRefreshBusy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 428
	// line 430
	// line 429
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 430
	// line 429
	// line 430
	// line 433
	// line 434
	if r.cardRefreshBusy != 0 {
		goto L_00a1
	}
	// line 435
	goto L_008d
L_008d:
	r.cardRefreshBusy = v2
	// line 437
L_00a1:
	goto L_00e5
	// line 439
L_00e5:
	// line 441
	goto L_0123
	// line 431
	return
L_010c:
	// line 441
	// line 445
	// line 441
L_0123:
	// line 442
	v3 := strings.TrimSpace(r.cardRefreshBusy, arg5)
	_ = v3
	v4 := strings.EqualFold(v3, v2, arg5)
	_ = v4
	if v4 == nil {
		goto L_010c
	}
	// line 430
	// line 445
	// line 446
	// line 445
	goto L_01be
	if r.refreshBusy == 0 {
		goto L_0182
	}
	// line 446
	// line 445
	goto L_01be
L_0182:
	// line 448
	v5 := arg5.Enable()
	_ = v5
	goto L_010c
L_01be:
	// line 446
	v6 := arg5.Disable()
	_ = v6
	goto L_010c
	// line 451
	return
	// line 428
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).SetRefreshLabel
// Source: ui/codex/view.go:453 (VA: 0x140a470a0, Size: 288 bytes)
// Recovered signature: func(any)
func (r *CodexView) SetRefreshLabel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 453
	// line 454
	// line 455
	// line 456
	// line 458
	if r.refreshBusy == 0 {
		goto L_0052
	}
	// line 459
L_0052:
	// line 455
	// line 461
	if r.RefreshAllQuota == nil {
		goto L_00af
	}
	// line 462
	// line 195
	// line 461
	// line 195
	// line 197
	v1 := r.RefreshAllQuota.Refresh(arg3, arg5)
	_ = v1
	// line 464
	// line 195
L_00af:
	// line 464
	if r.Refresh == nil {
		goto L_00f0
	}
	if r.RefreshAllQuota == r.Refresh {
		goto L_00f0
	}
	// line 465
	// line 195
	// line 197
	v2 := r.Refresh.Refresh(arg3, arg5)
	_ = v2
	// line 467
L_00f0:
	v3 := r.RefreshToolbarLayout(arg3, arg5)
	_ = v3
	// line 468
	return
	// line 453
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).RefreshQuotaAge
// Source: ui/codex/view.go:470 (VA: 0x140a471c0, Size: 192 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *CodexView) RefreshQuotaAge(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 470
	// line 471
	goto L_0031
L_002e:
L_0031:
	if 0 >= nil {
		goto L_008e
	}
	// line 472
	// line 471
	// line 473
	v1 := arg3.UpdateQuotaData(arg5)
	_ = v1
	// line 471
	// line 473
	goto L_002e
L_008e:
	// line 476
	return
	// line 470
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).UpdateCardQuotaData
// Source: ui/codex/view.go:479 (VA: 0x140a47280, Size: 352 bytes)
// Recovered signature: func(string, *telemetry.CodexQuotaData, shared.ThemePalette) bool
func (r *CodexView) UpdateCardQuotaData(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 479
	// line 480
	goto L_0075
L_004b:
	// line 481
	// line 480
	// line 481
	// line 480
	// line 482
L_0075:
	// line 480
	// line 481
	v1 := strings.TrimSpace(arg3, arg5)
	_ = v1
	v2 := strings.TrimSpace(arg1, arg2, arg3, arg5)
	_ = v2
	v3 := strings.EqualFold(v1, v2, arg5)
	_ = v3
	if v3 == nil {
		goto L_004b
	}
	// line 482
	v4 := arg3.UpdateQuotaData(arg5)
	_ = v4
	// line 483
	return
	// line 486
	return
	// line 479
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).BuildCardObject
// Source: ui/codex/view.go:490 (VA: 0x140a473e0, Size: 480 bytes)
// Recovered signature: func(*manager.CodexCardView, shared.ThemePalette, any) v2.CanvasObject
func (r *CodexView) BuildCardObject(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 490
	// line 492
	// line 491
	v1 := BuildCodexCardWidget(arg1, r.OnSwitch, r.OnRefreshCard, r.OnToggle, r.OnDelete, arg5)
	_ = v1
	// line 492
	if r.QuotaDataProvider == nil {
		goto L_0149
	}
	// line 493
	v2 := v1.UpdateQuotaData(r.OnToggle, arg1, arg5)
	_ = v2
L_0149:
	// line 495
	v3 := normalizeResetEmail(arg1, r.OnToggle, arg5)
	_ = v3
	v4 := v1.SetResetBusy(v3, arg1, arg5)
	_ = v4
	// line 496
	return
	// line 490
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.normalizeResetEmail
// Source: ui/codex/view.go:499 (VA: 0x140a475c0, Size: 64 bytes)
func normalizeResetEmail(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 499
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).UpdateCardQuota
// Source: ui/codex/view.go:502 (VA: 0x140a47600, Size: 704 bytes)
// Recovered signature: func(string, float64, time.Time, float64, time.Time, string, bool, shared.ThemePalette)
func (r *CodexView) UpdateCardQuota(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 502
	// line 504
	// line 503
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 504
	goto L_00f4
L_00c9:
	// line 505
	// line 504
	// line 505
L_00f4:
	// line 504
	// line 505
	v3 := strings.TrimSpace(arg3, arg5)
	_ = v3
	v4 := strings.ToLower(v3, arg3, arg5)
	_ = v4
	if v4 != nil {
		goto L_0156
	}
	goto L_00c9
L_0156:
	// line 506
	v5 := arg3.UpdateQuota(arg4, arg5, arg6, arg7)
	_ = v5
	// line 507
	return
	// line 510
	return
	// line 502
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).SetLanguage
// Source: ui/codex/view.go:513 (VA: 0x140a478c0, Size: 640 bytes)
// Recovered signature: func(any)
func (r *CodexView) SetLanguage(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 513
	// line 515
	// line 514
	// line 195
	// line 197
	v1 := r.Add.Refresh(arg3, arg4, arg5)
	_ = v1
	// line 515
	if r.RefreshList == nil {
		goto L_00ce
	}
	// line 516
	// line 517
	// line 520
	// line 195
	// line 520
	// line 195
	// line 197
	v2 := r.RefreshList.Refresh(arg3, 12, arg5)
	_ = v2
	// line 522
L_00ce:
	v3 := r.SetRefreshLabel(306, 12, arg5)
	_ = v3
	// line 523
	s4 := "📌 " + 5 + arg5 + arg6 + arg7
	_ = s4
	// line 195
	// line 197
	v5 := r.Pin.Refresh("📌 ", arg5)
	_ = v5
	// line 524
	v6 := r.Title.SetText(arg5)
	_ = v6
	// line 525
	v7 := r.Description.SetText(arg5)
	_ = v7
	// line 527
	// line 529
	if r.EmptyContainer == nil {
		goto L_023d
	}
	// line 530
	v8 := r.EmptyContainer.Refresh(arg5)
	_ = v8
	// line 532
	// line 530
	goto L_023d
	// line 527
	// line 528
	v9 := r.RenderCards(r.CurrentCards, r.EmptyContainer, arg5)
	_ = v9
	// line 532
L_023d:
	v10 := r.RefreshToolbarLayout(r.EmptyContainer, arg5)
	_ = v10
	// line 533
	return
	// line 513
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).ApplyTheme
// Source: ui/codex/view.go:536 (VA: 0x140a47b40, Size: 416 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *CodexView) ApplyTheme(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 536
	// line 542
	// line 537
	// line 538
	// line 539
	// line 540
	// line 76
	v1 := canvas.Refresh(r.Background, r, arg3, arg5)
	_ = v1
	// line 542
	// line 543
	v2 := r.RenderCards(r.CurrentCards, arg5)
	_ = v2
	// line 545
	return
	// line 536
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*codexEmptyLayout).MinSize
// Source: ui/codex/view.go:552 (VA: 0x140a47ce0, Size: 32 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *codexEmptyLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 552
	return
}

// Symbol: as-auto-switcher/ui/codex.(*codexEmptyLayout).Layout
// Source: ui/codex/view.go:555 (VA: 0x140a47d00, Size: 384 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *codexEmptyLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 555
	// line 556
	// line 557
	// line 561
	// line 556
	goto L_0120
L_0058:
	// line 558
	// line 559
	// line 560
	// line 561
	// line 556
	// line 558
	// line 561
L_0120:
	// line 556
	if arg2 > nil {
		goto L_0058
	}
	// line 563
	return
	// line 555
	goto L_0000
	return
}
