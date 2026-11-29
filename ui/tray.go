// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/tray.go).
package ui

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/internal/platform/window"
	"as-auto-switcher/ui/shared"
	fyne "fyne.io/fyne/v2"
	"sync"
)

// Symbol: as-auto-switcher/ui.(*App).SetTrayController
// Source: ui/tray.go:14 (VA: 0x140a87b60, Size: 192 bytes)
func (r *App) SetTrayController(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 14
	// line 15
	if r == nil {
		goto L_007c
	}
	// line 18
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 19
	goto L_006a
L_006a:
	// line 20
	v2 := r.Unlock(arg3, arg4, arg5)
	_ = v2
	// line 21
	return
L_007c:
	// line 16
	return
	// line 14
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).getTray
// Source: ui/tray.go:23 (VA: 0x140a87c20, Size: 192 bytes)
func (r *App) getTray(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 23
	// line 24
	if r == nil {
		goto L_0082
	}
	// line 27
	// line 94
	// line 72
	if 1 >= nil {
		goto L_003f
	}
	// line 24
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 28
L_003f:
	// line 29
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0079
	}
	// line 28
	// line 122
	v2 := r.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 30
L_0079:
	return
L_0082:
	// line 25
	return
	// line 23
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ensureTray
// Source: ui/tray.go:42 (VA: 0x140a87ce0, Size: 1184 bytes)
func (r *App) ensureTray(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 42
	// line 43
	if r == nil {
		goto L_0467
	}
	// line 46
	// line 94
	// line 72
	if 1 >= nil {
		goto L_005c
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 47
L_005c:
	// line 48
	// line 49
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00c5
	}
	// line 47
	// line 48
	// line 122
	v2 := r.rUnlockSlow(-1, arg3, arg5)
	_ = v2
	// line 64
	// line 50
	// line 54
	// line 51
L_00c5:
	// line 50
	// line 54
	// line 57
	// line 34
	v3 := i18n.Current(r, arg3, -1, arg5)
	_ = v3
	// line 57
	// line 36
	// line 37
	// line 38
	// line 57
	// line 63
	// line 45
	// line 65
	// line 59
	// line 60
	// line 61
	// line 62
	// line 63
	// line 64
	goto L_02b9
L_02b9:
	// line 65
	goto L_0308
L_0308:
	// line 58
	// line 68
	v4 := r.Lock(arg5)
	_ = v4
	// line 69
	// line 77
	goto L_03e7
L_03e7:
	// line 78
	v5 := r.Unlock(arg5)
	_ = v5
	// line 79
	return
	// line 69
	// line 71
	v6 := arg5.Unlock()
	_ = v6
	// line 72
	// line 73
	// line 75
	return
	// line 51
	return
L_0467:
	// line 44
	return
	// line 42
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).syncTrayLabels
// Source: ui/tray.go:82 (VA: 0x140a88180, Size: 288 bytes)
func (r *App) syncTrayLabels(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 82
	// line 83
	v1 := r.getTray(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_00fa
	}
	// line 34
	v2 := i18n.Current(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 84
	// line 36
	// line 37
	// line 38
	// line 84
L_00fa:
	// line 86
	return
	// line 82
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RequestClose
// Source: ui/tray.go:91 (VA: 0x140a882a0, Size: 1344 bytes)
func (r *App) RequestClose(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 91
	// line 92
	if r == nil {
		goto L_00c5
	}
	// line 19
	// line 92
	// line 95
	// line 92
	// line 95
	// line 1090
	// line 19
	// line 102
	goto L_0085
	// line 149
	v1 := window.isMinimizedPlatform(r, arg1, 1, arg3, arg4, arg5)
	_ = v1
	// line 102
	// line 22
L_0085:
	// line 102
	if v1 == nil {
		goto L_00ce
	}
	// line 103
	// line 22
	// line 104
	// line 105
	// line 359
	goto L_04de
	// line 96
	v2 := r.QuitApp(arg3, arg4, arg5)
	_ = v2
	// line 97
	return
L_00c5:
	// line 93
	return
L_00ce:
	// line 111
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00f4
	}
	// line 74
	v3 := sync.runtime_SemacquireRWMutexR(v2, arg3, arg4, arg5)
	_ = v3
	// line 113
L_00f4:
	// line 114
	// line 112
	// line 94
	// line 120
	if -1 < nil {
		goto L_0132
	}
	// line 112
	// line 120
	goto L_0162
L_0132:
	// line 112
	// line 122
	v4 := r.rUnlockSlow(-1, arg5)
	_ = v4
	// line 112
	// line 1107
	// line 128
L_0162:
	// line 115
	// line 1107
	// line 120
	// line 1107
	// line 1108
	v5 := arg5.HideFor()
	_ = v5
	// line 121
	// line 128
	// line 121
	// line 122
	// line 359
	goto L_0471
	// line 117
	return
L_01b4:
	// line 125
	// line 127
	// line 128
	// line 129
	v6 := i18n.Current(1, arg5)
	_ = v6
	// line 130
	goto L_02a0
L_02a0:
	// line 133
	goto L_02f2
L_02f2:
	// line 136
	goto L_0355
L_0355:
	// line 126
	v7 := newCloseActionOverlay(16, 24, 8)
	_ = v7
	goto L_03f5
L_03f5:
	// line 148
	v8 := r.Lock(8, 16, 24)
	_ = v8
	// line 149
	// line 153
	// line 154
	v9 := r.Unlock(8, 16, 24)
	_ = v9
	// line 156
	var recv10 any
	v10 := recv10.Show(8, 16, 24)
	_ = v10
	// line 157
	return
	// line 150
	v11 := v10.Unlock(8, 16, 24)
	_ = v11
	// line 151
	return
L_0471:
	// line 360
	// line 147
	// line 363
	// line 367
	goto L_04a3
	// line 92
	// line 157
	// line 127
L_04a3:
	// line 367
	if 1 == nil {
		goto L_0471
	}
	goto L_01b4
L_04ad:
	// line 107
	// line 68
	// line 139
	v12 := window.isMaximizedPlatform(v11, 16, 24, 1)
	_ = v12
	// line 107
	// line 79
	// line 154
	v13 := window.restoreAndFocusPlatform(v12, v11, 16, 24, 1)
	_ = v13
	// line 108
	// line 94
	// line 108
	goto L_00ce
L_04de:
	// line 360
	// line 147
	// line 365
	// line 367
	goto L_0508
	// line 92
	// line 157
	// line 108
L_0508:
	// line 367
	if 1 == nil {
		goto L_04de
	}
	goto L_04ad
	// line 91
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RequestClose.func1
// Source: ui/tray.go:130 (VA: 0x140a9e620, Size: 64 bytes)
func _App_RequestClose_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 130
	// line 131
	v1 := arg1.HideToTray(arg2, arg3, arg4, arg5)
	_ = v1
	// line 132
	return
	// line 130
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RequestClose.func2
// Source: ui/tray.go:133 (VA: 0x140a9e5e0, Size: 64 bytes)
func _App_RequestClose_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 133
	// line 134
	v1 := arg1.QuitApp(arg2, arg3, arg4, arg5)
	_ = v1
	// line 135
	return
	// line 133
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RequestClose.func3
// Source: ui/tray.go:136 (VA: 0x140a9e520, Size: 192 bytes)
func _App_RequestClose_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 136
	// line 137
	v1 := arg1.Lock(arg3, arg4, arg5)
	_ = v1
	// line 138
	// line 139
	// line 141
	v2 := arg3.Unlock(arg4, arg5)
	_ = v2
	// line 142
	// line 143
	// line 359
	goto L_0088
L_0082:
	// line 145
	return
L_0088:
	// line 360
	// line 147
	// line 365
	// line 367
	goto L_00aa
	// line 157
L_00aa:
	// line 367
	if 1 == nil {
		goto L_0088
	}
	goto L_0082
	// line 136
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).dismissClosePopup
// Source: ui/tray.go:159 (VA: 0x140a887e0, Size: 160 bytes)
func (r *App) dismissClosePopup(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 159
	// line 160
	if r == nil {
		goto L_0075
	}
	// line 163
	// line 94
	// line 72
	if 1 >= nil {
		goto L_003b
	}
	// line 160
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 164
L_003b:
	// line 165
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0062
	}
	// line 164
	// line 122
	v2 := r.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 166
L_0062:
	// line 167
	v3 := arg3.Dismiss(arg4, arg5)
	_ = v3
	// line 169
	return
L_0075:
	// line 161
	return
	// line 159
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).IsClosePopupOpen
// Source: ui/tray.go:172 (VA: 0x140a88880, Size: 160 bytes)
func (r *App) IsClosePopupOpen(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 172
	// line 173
	if r == nil {
		goto L_0076
	}
	// line 176
	// line 94
	// line 72
	if 1 >= nil {
		goto L_003b
	}
	// line 173
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 177
L_003b:
	// line 178
	// line 177
	// line 94
	// line 120
	if -1 < nil {
		goto L_005b
	}
	// line 177
	// line 120
	goto L_006d
L_005b:
	// line 177
	// line 122
	v2 := r.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 177
L_006d:
	// line 179
	return
L_0076:
	// line 174
	return
	// line 172
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).IsHiddenInTray
// Source: ui/tray.go:184 (VA: 0x140a88920, Size: 32 bytes)
func (r *App) IsHiddenInTray(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 184
	if r == nil {
		goto L_0011
	}
	// line 19
	// line 187
	return
L_0011:
	// line 185
	return
}

// Symbol: as-auto-switcher/ui.(*App).HideToTray
// Source: ui/tray.go:192 (VA: 0x140a88940, Size: 768 bytes)
func (r *App) HideToTray(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 192
	// line 193
	if r == nil {
		goto L_026e
	}
	// line 19
	// line 193
	// line 196
	v1 := r.dismissClosePopup(arg1, arg3, arg4, arg5)
	_ = v1
	// line 1107
	// line 197
	// line 1107
	// line 1108
	v2 := arg3.HideFor(arg4, arg5)
	_ = v2
	// line 19
	// line 199
	// line 203
	v3 := r.ensureTray(arg3, arg4, arg5)
	_ = v3
	// line 204
	if v3 == nil {
		goto L_0216
	}
	// line 203
	// line 34
	v4 := i18n.Current(v3, arg3, arg4, arg5)
	_ = v4
	// line 209
	// line 36
	// line 37
	// line 38
	// line 209
	// line 210
	// line 217
	// line 68
	// line 139
	v5 := window.isMaximizedPlatform()
	_ = v5
	// line 22
	// line 217
	// line 22
	// line 218
	// line 22
	// line 219
	// line 220
	// line 359
	goto L_029c
	// line 210
	// line 212
	v6 := i18n.Current(r)
	_ = v6
	v7 := r.showStatusBar()
	_ = v7
	// line 213
	v8 := r.autoHideStatusBar(-294967296)
	_ = v8
	// line 214
	return
L_0216:
	// line 205
	v9 := i18n.Current()
	_ = v9
	v10 := r.showStatusBar()
	_ = v10
	// line 206
	v11 := r.autoHideStatusBar(-294967296)
	_ = v11
	// line 207
	return
	// line 200
	return
L_026e:
	// line 194
	return
L_027b:
	// line 222
	// line 223
	// line 225
	return
L_029c:
	// line 360
	// line 147
	// line 363
	// line 367
	goto L_02c6
	// line 219
	// line 157
	// line 147
L_02c6:
	// line 367
	if 1 == nil {
		goto L_029c
	}
	goto L_027b
	// line 192
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RestoreFromTray
// Source: ui/tray.go:231 (VA: 0x140a88c40, Size: 416 bytes)
func (r *App) RestoreFromTray(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 231
	// line 232
	if r == nil {
		goto L_006e
	}
	// line 19
	// line 232
	// line 236
	v1 := r.getTray(arg1, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_003c
	}
	// line 237
L_003c:
	// line 240
	// line 25
	// line 241
	// line 22
	// line 242
	// line 25
	// line 244
	// line 245
	// line 359
	goto L_0124
L_006e:
	// line 233
	return
L_0074:
	// line 25
	// line 249
	if 0 == nil {
		goto L_00ad
	}
	// line 250
	// line 25
	// line 250
	// line 251
	// line 25
	// line 253
	// line 25
	// line 154
	v2 := window.restoreAndFocusPlatform(arg3, arg5)
	_ = v2
	// line 25
	// line 79
	goto L_00c2
L_00ad:
	// line 257
	// line 68
	// line 139
	v3 := window.isMaximizedPlatform(v2, arg3, arg5)
	_ = v3
	// line 257
	// line 79
	// line 154
	v4 := window.restoreAndFocusPlatform(v3, arg3, arg5)
	_ = v4
	// line 25
L_00c2:
	// line 260
	if 0 != nil {
		goto L_00d2
	}
	v5 := r.IsAlwaysOnTop(arg3, arg5)
	_ = v5
	if v5 == nil {
		goto L_00f0
	}
L_00d2:
	// line 261
	v6 := r.IsAlwaysOnTop(arg3, arg5)
	_ = v6
	// line 22
	// line 114
	v7 := window.setAlwaysOnTopPlatform(v6, 20, arg3, arg5)
	_ = v7
L_00f0:
	// line 263
	// line 264
	// line 266
	// line 267
	v8 := r.Refresh(arg3, arg5)
	_ = v8
	// line 269
	return
L_0124:
	// line 360
	// line 147
	// line 365
	// line 367
	goto L_0147
	// line 157
L_0147:
	// line 367
	// line 246
	// line 355
	// line 360
	// line 147
	// line 365
	// line 367
	goto L_0180
	// line 157
L_0180:
	// line 367
	goto L_0074
	// line 231
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).TriggerRestoreFromTray
// Source: ui/tray.go:273 (VA: 0x140a88de0, Size: 160 bytes)
func (r *App) TriggerRestoreFromTray(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 273
	// line 274
	if r == nil {
		goto L_006e
	}
	// line 19
	// line 274
	// line 277
	goto L_005f
L_005f:
	v1 := fyne.Do(16, r, arg3, arg4, arg5)
	_ = v1
	// line 280
	return
L_006e:
	// line 275
	return
	// line 273
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).TriggerRestoreFromTray.func1
// Source: ui/tray.go:277 (VA: 0x140a9e660, Size: 64 bytes)
func _App_TriggerRestoreFromTray_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 277
	// line 278
	v1 := arg1.RestoreFromTray(arg2, arg3, arg4, arg5)
	_ = v1
	// line 279
	return
	// line 277
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).TriggerQuitFromTray
// Source: ui/tray.go:283 (VA: 0x140a88e80, Size: 160 bytes)
func (r *App) TriggerQuitFromTray(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 283
	// line 284
	if r == nil {
		goto L_006e
	}
	// line 19
	// line 284
	// line 287
	goto L_005f
L_005f:
	v1 := fyne.Do(16, r, arg3, arg4, arg5)
	_ = v1
	// line 290
	return
L_006e:
	// line 285
	return
	// line 283
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).TriggerQuitFromTray.func1
// Source: ui/tray.go:287 (VA: 0x140a9e6a0, Size: 64 bytes)
func _App_TriggerQuitFromTray_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 287
	// line 288
	v1 := arg1.QuitApp(arg2, arg3, arg4, arg5)
	_ = v1
	// line 289
	return
	// line 287
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).closeTray
// Source: ui/tray.go:292 (VA: 0x140a88f20, Size: 224 bytes)
func (r *App) closeTray(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 292
	// line 293
	if r == nil {
		goto L_00b6
	}
	// line 296
	v1 := r.dismissClosePopup(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 297
	// line 22
	// line 298
	// line 22
	// line 299
	v2 := r.Lock(arg3, arg4, arg5)
	_ = v2
	// line 300
	// line 301
	// line 302
	v3 := r.Unlock(arg3, arg4, arg5)
	_ = v3
	// line 303
	// line 304
	// line 306
	return
L_00b6:
	// line 294
	return
	// line 292
	goto L_0000
	return
}
