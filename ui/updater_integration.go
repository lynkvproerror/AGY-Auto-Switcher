// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/updater_integration.go).
package ui

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/internal/engines/antigravity/automation"
	automation_codex "as-auto-switcher/internal/engines/codex/automation"
	"as-auto-switcher/internal/engines/codex/telemetry"
	"as-auto-switcher/updater"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"strings"
	"sync"
)

// Symbol: as-auto-switcher/ui.(*App).ensureUpdater
// Source: ui/updater_integration.go:48 (VA: 0x140a89000, Size: 192 bytes)
func (r *App) ensureUpdater(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 48
	// line 49
	if r == nil {
		goto L_0093
	}
	// line 52
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 53
	// line 54
	v2 := new(struct{})
	_ = v2
	goto L_006d
L_006d:
	// line 56
	// line 57
	v3 := r.Unlock(arg3, arg4, arg5)
	_ = v3
	// line 58
	return
L_0093:
	// line 50
	return
	// line 48
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).getUpdater
// Source: ui/updater_integration.go:61 (VA: 0x140a890c0, Size: 160 bytes)
func (r *App) getUpdater(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 61
	// line 62
	if r == nil {
		goto L_006b
	}
	// line 65
	// line 94
	// line 72
	if 1 >= nil {
		goto L_003b
	}
	// line 62
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 66
L_003b:
	// line 67
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0062
	}
	// line 66
	// line 122
	v2 := r.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 68
L_0062:
	return
L_006b:
	// line 63
	return
	// line 61
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).buildUpdaterHeaderCluster
// Source: ui/updater_integration.go:73 (VA: 0x140a89160, Size: 864 bytes)
func (r *App) buildUpdaterHeaderCluster(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 73
	// line 26
	// line 74
	v1 := r.ensureUpdater(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 76
	goto L_0067
L_0067:
	// line 74
	v2 := new(struct{})
	_ = v2
	// line 75
	// line 76
	goto L_00ad
L_00ad:
	// line 79
	// line 153
	// line 26
	// line 30
	// line 74
	// line 79
	// line 80
	// line 82
	// line 94
	v3 := new(struct{})
	_ = v3
	// line 95
	goto L_0144
L_0144:
	// line 94
	// line 95
	// line 83
	goto L_018d
L_018d:
	// line 77
	// line 21
	// line 77
	// line 12
	goto L_021c
L_021c:
	// line 85
	// line 91
	// line 95
	// line 96
	v4 := fyne.repaint(v2, arg3, arg4, arg5)
	_ = v4
	// line 91
	// line 90
	// line 86
	// line 91
	// line 95
	// line 96
	v5 := fyne.repaint(64, v2, arg3, arg4, arg5)
	_ = v5
	// line 92
	// line 90
	// line 46
	// line 12
	// line 88
	// line 63
	// line 70
	// line 90
	// line 92
	// line 89
	// line 91
	// line 89
	goto L_02fc
	// line 90
	// line 91
	// line 92
	// line 89
	// line 90
	// line 91
	// line 92
L_02fc:
	// line 89
	// line 90
	// line 91
	// line 92
	// line 93
	// line 65
	// line 194
	// line 195
	// line 198
	// line 95
	return
	// line 73
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).buildUpdaterHeaderCluster.func1
// Source: ui/updater_integration.go:76 (VA: 0x140a9e6e0, Size: 64 bytes)
func _App_buildUpdaterHeaderCluster_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 76
	// line 77
	v1 := arg1.onUpdateButtonTapped(arg2, arg3, arg4, arg5)
	_ = v1
	// line 78
	return
	// line 76
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).attachUpdaterHeaderRefs
// Source: ui/updater_integration.go:98 (VA: 0x140a894c0, Size: 256 bytes)
func (r *App) attachUpdaterHeaderRefs(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 98
	// line 100
	// line 99
	v1 := r.ensureUpdater(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 100
	if v1 == nil {
		goto L_00b9
	}
	// line 103
	// line 46
	// line 99
	// line 63
	if 1 != nil {
		goto L_0057
	}
	// line 99
	// line 70
	// line 104
L_0057:
	// line 105
	// line 104
	goto L_0094
	// line 105
	// line 104
	// line 105
L_0094:
	// line 104
	// line 105
	// line 106
	// line 65
	// line 194
	// line 195
	// line 198
	// line 107
	return
L_00b9:
	// line 101
	return
	// line 98
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).syncUpdaterDividerColor
// Source: ui/updater_integration.go:109 (VA: 0x140a895c0, Size: 256 bytes)
func (r *App) syncUpdaterDividerColor(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 109
	// line 110
	v1 := r.getUpdater(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 111
	if v1 == nil {
		goto L_00d6
	}
	// line 114
	// line 46
	// line 110
	// line 63
	if 1 != nil {
		goto L_0056
	}
	// line 110
	// line 70
	// line 115
L_0056:
	// line 116
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_0080
	}
	// line 198
	// line 117
L_0080:
	// line 118
	// line 119
	// line 76
	v2 := canvas.Refresh(arg3, arg4, arg5)
	_ = v2
	// line 121
	return
L_00d6:
	// line 112
	return
	// line 109
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).refreshUpdaterHeaderLayout
// Source: ui/updater_integration.go:123 (VA: 0x140a896c0, Size: 224 bytes)
func (r *App) refreshUpdaterHeaderLayout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 123
	// line 124
	v1 := r.getUpdater(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 125
	if v1 == nil {
		goto L_00ab
	}
	// line 128
	// line 46
	// line 124
	// line 63
	if 1 != nil {
		goto L_0056
	}
	// line 124
	// line 70
	// line 129
L_0056:
	// line 130
	// line 131
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_0089
	}
	// line 129
	// line 198
	// line 132
	// line 135
L_0089:
	// line 132
	// line 133
	var recv2 any
	v2 := recv2.Refresh(-1, v1, arg3, arg4, arg5)
	_ = v2
	// line 135
	// line 136
	v3 := v1.Refresh(arg3, arg4, arg5)
	_ = v3
	// line 138
	return
L_00ab:
	// line 126
	return
	// line 123
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).startUpdater
// Source: ui/updater_integration.go:142 (VA: 0x140a897a0, Size: 704 bytes)
func (r *App) startUpdater(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 142
	// line 143
	if r == nil {
		goto L_029a
	}
	// line 19
	// line 143
	// line 146
	v1 := r.ensureUpdater(arg1, arg3, arg4, arg5)
	_ = v1
	// line 46
	// line 146
	// line 148
	// line 63
	if 1 != nil {
		goto L_0074
	}
	// line 70
	// line 149
L_0074:
	// line 150
	// line 65
	// line 194
	// line 195
	// line 198
	// line 151
	return
	// line 154
	// line 155
	// line 165
	// line 155
	goto L_0226
	// line 153
	// line 156
	// line 153
	// line 157
	goto L_0109
L_0109:
	goto L_01fd
	// line 159
	// line 160
	goto L_0192
L_0192:
	// line 159
	v2 := updater.NewService(r, arg3, 4, arg5)
	_ = v2
	// line 163
L_01fd:
L_0226:
	// line 165
	// line 166
	// line 65
	// line 194
	// line 195
	// line 165
	// line 198
	// line 169
	// line 170
	// line 169
	if v2 == nil {
		goto L_0291
	}
	// line 19
	// line 169
	// line 170
L_0291:
	// line 172
	return
L_029a:
	// line 144
	return
	// line 142
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).stopUpdater
// Source: ui/updater_integration.go:174 (VA: 0x140a89a60, Size: 192 bytes)
func (r *App) stopUpdater(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 174
	// line 175
	v1 := r.getUpdater(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 176
	if v1 == nil {
		goto L_0092
	}
	// line 179
	// line 46
	// line 175
	// line 63
	if 1 != nil {
		goto L_004a
	}
	// line 175
	// line 70
	// line 180
L_004a:
	// line 181
	// line 182
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_0081
	}
	// line 180
	// line 198
	// line 185
	// line 184
L_0081:
	// line 185
	// line 187
	return
L_0092:
	// line 177
	return
	// line 174
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleUpdaterStateChange
// Source: ui/updater_integration.go:189 (VA: 0x140a89b20, Size: 288 bytes)
func (r *App) handleUpdaterStateChange(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 189
	// line 190
	if r == nil {
		goto L_00f4
	}
	// line 19
	// line 190
	// line 193
	v1 := r.getUpdater(arg1, arg3, arg4, arg5)
	_ = v1
	// line 194
	if v1 == nil {
		goto L_00ee
	}
	// line 19
	// line 194
	// line 193
	// line 198
	goto L_007e
	goto L_007e
L_007e:
	// line 199
	goto L_00d3
L_00d3:
	v2 := fyne.Do(32, arg3, arg4, arg5)
	_ = v2
	// line 231
	return
L_00ee:
	// line 195
	return
L_00f4:
	// line 191
	return
	// line 189
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleUpdaterStateChange.func1
// Source: ui/updater_integration.go:199 (VA: 0x140a9e720, Size: 416 bytes)
func _App_handleUpdaterStateChange_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 199
	// line 200
	// line 19
	// line 200
	// line 19
	// line 200
	// line 201
	return
	// line 199
	// line 203
	// line 46
	// line 63
	if 1 != nil {
		goto L_0064
	}
	// line 199
	// line 70
	// line 199
	// line 204
L_0064:
	// line 205
	// line 206
	// line 207
	// line 208
	// line 209
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_00c6
	}
	// line 204
	// line 198
	// line 215
	// line 211
	// line 199
	// line 211
	// line 224
	// line 227
L_00c6:
	// line 211
	// line 199
	// line 214
	// line 215
	// line 196
	// line 215
	// line 216
	var recv1 any
	v1 := recv1.Enable(-1)
	_ = v1
	// line 187
	// line 224
	// line 227
	// line 218
	// line 187
	// line 191
	// line 187
	// line 191
	// line 219
	goto L_015a
	// line 221
	// line 91
	// line 95
	// line 96
	v2 := fyne.repaint()
	_ = v2
	// line 91
	// line 224
	// line 227
	// line 222
	// line 91
	// line 95
	// line 96
	v3 := fyne.repaint()
	_ = v3
	// line 224
	// line 227
L_015a:
	// line 224
	// line 225
	var recv4 any
	v4 := recv4.Refresh()
	_ = v4
	// line 227
	// line 228
	var recv5 any
	v5 := recv5.Refresh()
	_ = v5
	// line 230
	return
	// line 212
	return
	// line 199
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.syncMapHasAny
// Source: ui/updater_integration.go:233 (VA: 0x140a89c40, Size: 128 bytes)
func syncMapHasAny(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 233
	// line 234
	if arg0 == nil {
		goto L_004a
	}
	// line 237
	// line 238
	// line 114
	// line 242
	return
L_004a:
	// line 235
	return
	// line 233
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.syncMapHasAny.func1
// Source: ui/updater_integration.go:238 (VA: 0x140a9e8c0, Size: 32 bytes)
func _syncMapHasAny_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 238
	// line 239
	// line 240
	return
}

// Symbol: as-auto-switcher/ui.collectUpdateMutexNames
// Source: ui/updater_integration.go:245 (VA: 0x140a89cc0, Size: 864 bytes)
func collectUpdateMutexNames(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 245
	// line 250
	// line 246
	// line 247
	// line 248
	// line 259
	// line 270
	v1 := automation.GetDefaultSwitchGateName(_collectUpdateMutexNames_func2, 6, arg3, arg4, arg5)
	_ = v1
	// line 249
	v2 := strings.TrimSpace(v1, 6, arg3, arg4, arg5)
	_ = v2
	// line 250
	// line 249
	// line 253
	// line 256
	// line 257
	if 6 >= 0 {
		goto L_01a7
	}
L_01a7:
	goto L_01e3
L_01e3:
	// line 271
	if arg0 == nil {
		goto L_02e7
	}
	// line 638
	// line 641
	// line 46
	// line 272
	goto L_0213
L_0213:
	// line 249
	v3 := strings.TrimSpace(1, v2, arg5)
	_ = v3
	// line 250
	// line 249
	// line 253
	// line 256
	// line 257
	if 6 >= 0 {
		goto L_02a7
	}
L_02a7:
	goto L_02e3
L_02e3:
L_02e7:
	// line 274
	v4 := automation_codex.GetDefaultSwitchGateName(v3, 6, 1, arg5)
	_ = v4
	// line 275
	if arg1 == nil {
		goto L_0328
	}
	// line 278
	// line 281
	// line 43
	// line 276
	goto L_031c
L_031c:
L_0328:
	// line 278
	return
	// line 245
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.collectUpdateMutexNames.func1
// Source: ui/updater_integration.go:248 (VA: 0x140a9ea00, Size: 352 bytes)
func _collectUpdateMutexNames_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 248
	// line 249
	v1 := strings.TrimSpace(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	// line 250
	// line 249
	// line 253
	// line 256
	// line 257
	goto L_0111
L_0111:
	// line 258
	return
	// line 254
	return
	// line 251
	return
	// line 248
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.collectUpdateMutexNames.func2
// Source: ui/updater_integration.go:259 (VA: 0x140a9e8e0, Size: 288 bytes)
func _collectUpdateMutexNames_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 259
	// line 260
	v1 := strings.TrimSpace(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	// line 261
	// line 260
	// line 264
	// line 17
	goto L_0084
L_0084:
	// line 502
	// line 265
	if 0 == nil {
		goto L_00db
	}
	// line 1121
	// line 17
	// line 102
	if 6659805024160279623 != nil {
		goto L_00bd
	}
	// line 103
	// line 266
L_00bd:
	s2 := "Local\\" + 6 + v1 + arg7
	_ = s2
L_00db:
	// line 268
	return
	// line 262
	return
	// line 259
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).isUpdateBlockedByBusy
// Source: ui/updater_integration.go:281 (VA: 0x140a8a020, Size: 768 bytes)
func (r *App) isUpdateBlockedByBusy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 281
	// line 282
	if r == nil {
		goto L_02d7
	}
	// line 285
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0043
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 286
L_0043:
	goto L_007e
	goto L_007e
	// line 415
	// line 19
	// line 286
	goto L_007e
L_007e:
	// line 287
	// line 288
	// line 289
	// line 290
	// line 291
	// line 292
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00f1
	}
	// line 286
	// line 122
	v2 := r.rUnlockSlow(-1)
	_ = v2
	// line 19
	// line 286
	// line 304
	// line 310
	// line 313
	// line 307
	// line 318
L_00f1:
	// line 286
	// line 293
	if 0 != nil {
		goto L_02cc
	}
	// line 19
	// line 297
	goto L_016f
	// line 298
	v3 := syncMapHasAny(r, 1)
	_ = v3
	if v3 == nil {
		goto L_013f
	}
	// line 300
	// line 304
	// line 310
	// line 313
	// line 307
	// line 318
	// line 298
	goto L_016f
L_013f:
	// line 299
	v4 := syncMapHasAny(r, 1)
	_ = v4
	// line 304
	// line 310
	// line 313
	// line 307
	// line 318
	// line 299
	// line 300
L_016f:
	// line 299
	if v4 != nil {
		goto L_0184
	}
	// line 300
	v5 := syncMapHasAny(r, v4)
	_ = v5
	// line 299
	if v5 == nil {
		goto L_018f
	}
L_0184:
	// line 301
	return
L_018f:
	// line 304
	// line 80
	// line 1298
	// line 304
	// line 305
	return
	// line 307
	var recv6 any
	v6 := recv6.IsBusy()
	_ = v6
	if v6 != nil {
		goto L_02c1
	}
	// line 310
	var recv7 any
	v7 := recv7.IsBusy()
	_ = v7
	if v7 != nil {
		goto L_02b6
	}
	// line 325
	// line 313
	var recv8 any
	v8 := recv8.IsBusy()
	_ = v8
	if v8 != nil {
		goto L_02ab
	}
	// line 325
	// line 318
	// line 319
	// line 46
	// line 288
	// line 63
	// line 70
	// line 320
	// line 325
	// line 320
	// line 65
	// line 194
	// line 320
	// line 323
	// line 194
	// line 320
	// line 323
	// line 198
	// line 325
	// line 198
	goto L_028e
	// line 325
L_028e:
	v9 := collectUpdateMutexNames(-1)
	_ = v9
	return
L_02ab:
	// line 314
	return
L_02b6:
	// line 311
	return
L_02c1:
	// line 308
	return
L_02cc:
	// line 294
	return
L_02d7:
	// line 283
	return
	// line 281
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).onUpdateButtonTapped
// Source: ui/updater_integration.go:328 (VA: 0x140a8a320, Size: 640 bytes)
func (r *App) onUpdateButtonTapped(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 328
	// line 329
	if r == nil {
		goto L_0261
	}
	// line 19
	// line 329
	// line 332
	v1 := r.getUpdater(arg1, arg3, arg4, arg5)
	_ = v1
	// line 333
	if v1 == nil {
		goto L_0257
	}
	// line 332
	// line 337
	// line 46
	// line 332
	// line 63
	if 1 != nil {
		goto L_007d
	}
	// line 70
	// line 338
L_007d:
	// line 339
	// line 340
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_00e0
	}
	// line 338
	// line 198
	// line 344
	// line 29
	// line 341
	// line 366
L_00e0:
	// line 341
	// line 344
	// line 345
	// line 349
	v2 := r.isUpdateBlockedByBusy(-1, arg3, arg5)
	_ = v2
	if v2 != nil {
		goto L_01fd
	}
	// line 29
	// line 355
	if 1 == nil {
		goto L_01f4
	}
	// line 359
	v3 := r.isUpdateBlockedByBusy(v1, arg3, arg5)
	_ = v3
	if v3 != nil {
		goto L_01a4
	}
	// line 366
	// line 367
	v4 := v1.Disable(arg3, arg5)
	_ = v4
	// line 369
	// line 22
	// line 370
	v5 := r.QuitApp(1, arg3, arg5)
	_ = v5
	// line 371
	return
L_01a4:
	// line 360
	// line 22
	// line 361
	v6 := i18n.Current(v1, arg3, arg5)
	_ = v6
	v7 := r.showStatusBar(arg3, arg5)
	_ = v7
	// line 362
	v8 := r.autoHideStatusBar(5000000000, arg3, arg5)
	_ = v8
	// line 363
	return
L_01f4:
	// line 356
	return
L_01fd:
	// line 350
	v9 := i18n.Current(v8, arg3, arg5)
	_ = v9
	v10 := r.showStatusBar(arg3, arg5)
	_ = v10
	// line 351
	v11 := r.autoHideStatusBar(5000000000, arg3, arg5)
	_ = v11
	// line 352
	return
	// line 346
	return
	// line 342
	return
L_0257:
	// line 334
	return
L_0261:
	// line 330
	return
	// line 328
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).HasPendingUpdate
// Source: ui/updater_integration.go:375 (VA: 0x140a8a5a0, Size: 288 bytes)
func (r *App) HasPendingUpdate(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 375
	// line 376
	v1 := r.getUpdater(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 377
	if v1 == nil {
		goto L_00e4
	}
	// line 19
	// line 377
	// line 380
	// line 46
	// line 376
	// line 63
	if 1 != nil {
		goto L_0063
	}
	// line 376
	// line 70
	// line 381
L_0063:
	// line 382
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_00a2
	}
	// line 381
	// line 198
	// line 386
	// line 383
L_00a2:
	// line 386
	// line 387
	goto L_00d0
	v2 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v2
L_00d0:
	return
	// line 384
	return
L_00e4:
	// line 378
	return
	// line 375
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ApplyPendingUpdate
// Source: ui/updater_integration.go:392 (VA: 0x140a8a6c0, Size: 256 bytes)
func (r *App) ApplyPendingUpdate(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 392
	// line 394
	// line 393
	v1 := r.getUpdater(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 394
	if v1 == nil {
		goto L_00bc
	}
	// line 25
	// line 394
	if 0 == nil {
		goto L_00bc
	}
	// line 397
	// line 46
	// line 393
	// line 63
	if 1 != nil {
		goto L_005f
	}
	// line 393
	// line 70
	// line 398
L_005f:
	// line 399
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_0092
	}
	// line 398
	// line 198
	// line 403
	// line 400
L_0092:
	// line 403
	return
	// line 401
	return
L_00bc:
	// line 395
	return
	// line 392
	goto L_0000
	return
}
