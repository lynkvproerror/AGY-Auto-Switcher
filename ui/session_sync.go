// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/session_sync.go).
package ui

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/internal/engines/antigravity/manager"
	"as-auto-switcher/internal/engines/antigravity/telemetry"
	"context"
	"errors"
	"fmt"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"strings"
	"sync"
	"time"
)

// Symbol: as-auto-switcher/ui.(*App).requestSessionSync
// Source: ui/session_sync.go:20 (VA: 0x140a836c0, Size: 64 bytes)
func (r *App) requestSessionSync(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 20
	// line 21
	v1 := r.requestSessionSyncWithCapture(arg1, arg2, arg4, arg5)
	_ = v1
	// line 22
	return
	// line 20
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).requestSessionSyncWithCapture
// Source: ui/session_sync.go:26 (VA: 0x140a83700, Size: 1120 bytes)
func (r *App) requestSessionSyncWithCapture(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 26
	// line 27
	// line 28
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 27
	// line 19
	// line 29
	// line 33
	// line 80
	// line 1298
	// line 34
	// line 27
	// line 35
	if arg2 != nil {
		goto L_00aa
	}
	// line 36
	// line 37
	// line 38
L_00aa:
	// line 40
	v2 := r.Unlock(arg3, arg4, arg5)
	_ = v2
	// line 41
	return
	// line 27
	// line 43
	// line 44
	// line 45
	// line 46
	// line 47
	v3 := v2.Unlock(arg3, arg4, arg5)
	_ = v3
	// line 27
	// line 48
	if arg1 == nil {
		goto L_0138
	}
	// line 49
	goto L_012f
L_012f:
	v4 := fyne.Do(16, r, arg3, arg4, arg5)
	_ = v4
L_0138:
	// line 56
	return
	// line 27
	// line 58
	if _App_requestSessionSyncWithCapture_func1 == nil {
		goto L_014f
	}
	// line 59
	// line 60
L_014f:
	// line 27
	// line 62
	if arg2 != nil {
		goto L_0163
	}
	// line 27
	// line 62
	if _App_requestSessionSyncWithCapture_func1 != nil {
		goto L_0163
	}
	// line 63
L_0163:
	// line 65
	v5 := v4.Unlock(arg2, arg3, arg4, arg5)
	_ = v5
	// line 27
	// line 66
	if arg1 == nil {
		goto L_01b8
	}
	// line 67
	goto L_01af
L_01af:
	v6 := fyne.Do(16, r, arg3, arg4, arg5)
	_ = v6
L_01b8:
	// line 74
	return
	// line 76
	goto L_01d3
	// line 80
	// line 1298
L_01d3:
	// line 76
	// line 27
	// line 77
	if arg2 != nil {
		goto L_0209
	}
	// line 78
	// line 79
	// line 80
L_0209:
	// line 82
	v7 := v6.Unlock(r, arg3, arg4, arg5)
	_ = v7
	// line 83
	return
	// line 27
	// line 85
	goto L_0226
L_0226:
	// line 27
	// line 86
	if r != nil {
		goto L_022e
	}
	// line 85
	// line 86
L_022e:
	goto L_023c
L_023c:
	// line 85
	// line 86
	// line 87
	// line 88
	// line 85
	// line 89
	// line 90
	// line 92
	v8 := time.Now(v7, arg3, arg4, arg5)
	_ = v8
	// line 93
	// line 181
	// line 94
	v9 := context.WithTimeout(v8, 8000000000, arg3, arg5)
	_ = v9
	// line 95
	goto L_030f
L_030f:
	// line 94
	// line 95
	// line 96
	// line 97
	v10 := r.Unlock(arg3, arg5)
	_ = v10
	// line 85
	// line 98
	// line 99
	goto L_0372
L_0372:
	v11 := fyne.Do(16, r, arg3, arg5)
	_ = v11
	// line 106
	goto L_03e2
L_03e2:
	// line 120
	return
	// line 30
	var recv12 any
	v12 := recv12.Unlock(64, 8000000000, arg3, r, arg5)
	_ = v12
	// line 31
	return
	// line 26
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).requestSessionSyncWithCapture.func1
// Source: ui/session_sync.go:49 (VA: 0x140a9e2a0, Size: 192 bytes)
func _App_requestSessionSyncWithCapture_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 49
	// line 50
	// line 19
	// line 50
	// line 49
	// line 51
	v1 := i18n.Current(arg1, arg3, arg4, arg5)
	_ = v1
	// line 195
	// line 197
	v2 := arg3.Refresh(arg4, arg5)
	_ = v2
	// line 52
	v3 := arg3.refreshAntigravityToolbarLayout(arg4, arg5)
	_ = v3
	// line 54
	return
	// line 49
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).requestSessionSyncWithCapture.func2
// Source: ui/session_sync.go:67 (VA: 0x140a9e1e0, Size: 192 bytes)
func _App_requestSessionSyncWithCapture_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 67
	// line 68
	// line 19
	// line 68
	// line 67
	// line 69
	v1 := i18n.Current(arg1, arg3, arg4, arg5)
	_ = v1
	// line 195
	// line 197
	v2 := arg3.Refresh(arg4, arg5)
	_ = v2
	// line 70
	v3 := arg3.refreshAntigravityToolbarLayout(arg4, arg5)
	_ = v3
	// line 72
	return
	// line 67
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).requestSessionSyncWithCapture.func3
// Source: ui/session_sync.go:99 (VA: 0x140a9e120, Size: 192 bytes)
func _App_requestSessionSyncWithCapture_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 99
	// line 100
	// line 19
	// line 100
	// line 99
	// line 101
	v1 := i18n.Current(arg1, arg3, arg4, arg5)
	_ = v1
	// line 195
	// line 197
	v2 := arg3.Refresh(arg4, arg5)
	_ = v2
	// line 102
	v3 := arg3.refreshAntigravityToolbarLayout(arg4, arg5)
	_ = v3
	// line 104
	return
	// line 99
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).requestSessionSyncWithCapture.func4
// Source: ui/session_sync.go:106 (VA: 0x140a9dfa0, Size: 320 bytes)
func _App_requestSessionSyncWithCapture_func4(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 106
	// line 107
	v1 := arg5.SyncAndGetAccountStates()
	_ = v1
	// line 108
	// line 109
	// line 19
	// line 109
	// line 110
	v2 := arg5.Lock()
	_ = v2
	// line 111
	// line 112
	// line 113
	// line 115
	v3 := arg5.Unlock()
	_ = v3
	// line 116
	return
	// line 118
	goto L_00f6
L_00f6:
	v4 := fyne.Do(48, arg5)
	_ = v4
	// line 119
	return
	// line 106
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).requestSessionSyncWithCapture.func4.1
// Source: ui/session_sync.go:118 (VA: 0x140a9e0e0, Size: 64 bytes)
func _App_requestSessionSyncWithCapture_func4_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 118
	v1 := arg5.finishSessionSync()
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).finishSessionSync
// Source: ui/session_sync.go:122 (VA: 0x140a83b60, Size: 2368 bytes)
func (r *App) finishSessionSync(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 122
	// line 126
	// line 122
	// line 123
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 124
	// line 125
	// line 19
	// line 126
	// line 137
	// line 126
	goto L_00a8
	// line 181
	// line 126
L_00a8:
	// line 124
	// line 126
	goto L_00d7
	// line 1298
	// line 80
	// line 126
	goto L_00d7
	goto L_00d7
L_00d7:
	// line 127
	if arg2 == nil {
		goto L_00fe
	}
	// line 1297
	// line 127
L_00fe:
	// line 124
	// line 130
	goto L_0177
	// line 125
	// line 130
	v2 := errors.Is(arg3, arg4, arg1)
	_ = v2
	// line 132
	// line 133
	// line 130
	// line 137
	// line 127
	// line 130
	// line 19
L_0177:
	// line 130
	if v2 == nil {
		goto L_01aa
	}
	// line 19
	// line 130
	// line 131
	// line 132
	// line 133
L_01aa:
	// line 135
	v3 := r.Unlock(arg1)
	_ = v3
	// line 137
	// line 19
	// line 150
	// line 124
	// line 153
	// line 130
	// line 153
	goto L_02cd
	// line 154
	v4 := i18n.Current(r, arg1)
	_ = v4
	// line 195
	// line 197
	v5 := r.Refresh(arg1)
	_ = v5
	// line 155
	v6 := r.refreshAntigravityToolbarLayout(arg1)
	_ = v6
	// line 130
	// line 94
	// line 169
	// line 155
	goto L_02cd
	// line 130
L_02cd:
	// line 157
	// line 160
	if arg3 != nil {
		goto L_02fb
	}
	// line 127
	// line 160
	if arg2 != nil {
		goto L_059f
	}
	// line 170
	if arg3 == nil {
		goto L_0338
	}
L_02fb:
	v7 := errors.Is(arg3, arg4, arg1)
	_ = v7
	// line 190
	// line 160
	// line 170
	// line 94
	// line 170
	goto L_0340
L_0338:
L_0340:
	if 0 == nil {
		goto L_0683
	}
	// line 171
	// line 94
	// line 72
	if 1 >= nil {
		goto L_037e
	}
	// line 74
	v8 := sync.runtime_SemacquireRWMutexR(r, arg3, arg1)
	_ = v8
	// line 172
	// line 190
	// line 160
L_037e:
	// line 172
	// line 173
	// line 94
	// line 120
	if -1 >= nil {
		goto L_03c5
	}
	// line 122
	v9 := r.rUnlockSlow(-1, arg3, arg1)
	_ = v9
	// line 177
	// line 190
	// line 174
	// line 160
L_03c5:
	// line 174
	// line 175
	v10 := new(struct{})
	_ = v10
	// line 176
	// line 175
	// line 176
	// line 175
	// line 176
	// line 177
	// line 1297
	// line 177
	// line 178
	goto L_050e
L_050e:
	goto L_0594
L_0594:
	// line 179
	goto L_07ef
L_059f:
	// line 161
	v11 := v10.updateUI()
	_ = v11
	// line 162
	// line 94
	// line 72
	if 1 >= nil {
		goto L_05d3
	}
	// line 74
	v12 := sync.runtime_SemacquireRWMutexR(r)
	_ = v12
	// line 163
L_05d3:
	// line 164
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0608
	}
	// line 163
	// line 122
	v13 := r.rUnlockSlow(-1)
	_ = v13
	// line 168
	// line 165
L_0608:
	// line 166
	// line 168
	v14 := r.syncImmediateQuotaForOverview(arg2)
	_ = v14
	// line 169
	v15 := r.showSessionWarnings(arg2)
	_ = v15
	goto L_0683
	// line 158
	return
	// line 151
	return
L_0683:
	// line 192
	return
L_06a1:
	// line 190
	v16 := i18n.Current()
	_ = v16
	// line 160
	// line 190
	if arg3 == nil {
		goto L_06d5
	}
	goto L_06d8
L_06d5:
L_06d8:
	v17 := fmt.Sprintf(306, 1)
	_ = v17
	v18 := r.showSessionWarnings(arg4, 1, "s")
	_ = v18
	goto L_0683
L_07eb:
	// line 179
L_07ef:
	// line 180
	// line 181
	// line 182
	// line 183
	goto L_07eb
	// line 185
	goto L_07eb
	// line 188
	v19 := r.updateUI("UNAUTHsqlite\\")
	_ = v19
	goto L_06a1
	// line 180
	return
	// line 122
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).finishSessionSync.func1
// Source: ui/session_sync.go:137 (VA: 0x140a9e360, Size: 256 bytes)
func _App_finishSessionSync_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 137
	// line 138
	// line 137
	// line 138
	v1 := arg1.Lock(arg3, arg4, arg5)
	_ = v1
	// line 139
	// line 140
	// line 137
	// line 140
	goto L_0078
	// line 137
L_0078:
	// line 140
	// line 141
	// line 181
	// line 141
	// line 142
	// line 144
	// line 145
	v2 := arg3.Unlock(arg4, arg5)
	_ = v2
	// line 19
	// line 146
	// line 144
	// line 146
	// line 147
	// line 21
	v3 := arg4.requestSessionSyncWithCapture(arg5)
	_ = v3
	// line 149
	return
	// line 137
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).showSessionWarnings
// Source: ui/session_sync.go:194 (VA: 0x140a844a0, Size: 1600 bytes)
func (r *App) showSessionWarnings(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 194
	// line 197
	// line 195
	// line 197
	goto L_0080
L_0055:
	// line 204
	// line 197
	// line 198
L_0080:
	// line 197
	// line 198
	// line 199
	goto L_0055
	goto L_0055
	// line 204
	if 1 == nil {
		goto L_012a
	}
	goto L_012c
L_012a:
L_012c:
	if 0 != nil {
		goto L_018c
	}
	// line 205
	// line 206
	// line 212
	// line 209
L_018c:
	// line 197
	// line 209
	if arg2 == nil {
		goto L_01ae
	}
	// line 212
	// line 209
	goto L_01e5
L_01ae:
	// line 210
	return
	// line 197
	// line 212
L_01e5:
	// line 213
	// line 197
	// line 213
	if arg2 != nil {
		goto L_024b
	}
	// line 209
	// line 213
	// line 197
	// line 215
	if arg2 != nil {
		goto L_024b
	}
	// line 216
	return
L_024b:
	// line 213
	// line 219
	// line 221
	// line 222
	goto L_0410
	// line 197
	// line 235
	if 0 == nil {
		goto L_0339
	}
	// line 213
	// line 235
	if 0 != nil {
		goto L_0339
	}
	// line 236
	v1 := i18n.Current(r)
	_ = v1
	v2 := r.showStatusBar()
	_ = v2
	// line 237
	v3 := r.autoHideStatusBar(-1294967296)
	_ = v3
L_0339:
	// line 239
	return
L_0342:
	// line 229
	v4 := strings.Join(v3, "; ", 2, r)
	_ = v4
	// line 230
	v5 := r.IsMaskAccounts("; ", 2)
	_ = v5
	if v5 != nil {
		goto L_0389
	}
	// line 233
	// line 230
	goto L_03a5
L_0389:
	// line 231
L_03a5:
	// line 233
	s6 := 7 + v4 + r + arg7
	_ = s6
	v7 := r.showStatusBar(s6, v4)
	_ = v7
	// line 234
	v8 := r.autoHideStatusBar(-1294967296, v4)
	_ = v8
	goto L_0339
L_03ea:
	// line 222
L_0410:
	// line 223
	goto L_03ea
	// line 224
	v9 := sessionWarningText(v8)
	_ = v9
	// line 225
	// line 224
	goto L_056e
	// line 222
	// line 224
	goto L_056e
	// line 225
	// line 224
L_056e:
	// line 225
	// line 224
	// line 225
	// line 224
	// line 225
	goto L_03ea
	// line 229
	// line 222
	goto L_0342
	// line 194
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).syncImmediateQuotaForOverview
// Source: ui/session_sync.go:241 (VA: 0x140a84ae0, Size: 2432 bytes)
func (r *App) syncImmediateQuotaForOverview(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 241
	// line 242
	if arg1 == nil {
		goto L_019e
	}
	// line 19
	// line 242
	// line 245
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0075
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 247
	// line 254
L_0075:
	// line 247
	// line 248
	// line 249
	// line 246
	// line 94
	// line 120
	if -1 < nil {
		goto L_00b7
	}
	// line 246
	// line 120
	goto L_00f2
L_00b7:
	// line 246
	// line 122
	v2 := r.rUnlockSlow(-1)
	_ = v2
	// line 246
	// line 296
	// line 280
	// line 254
	// line 284
L_00f2:
	// line 250
	// line 254
	// line 255
	goto L_01d1
	// line 251
	return
L_019e:
	// line 243
	return
L_01a7:
	// line 255
	// line 258
	// line 276
L_01d1:
	// line 255
	// line 256
	// line 255
	// line 256
	v3 := strings.TrimSpace(-9187201950435737472)
	_ = v3
	v4 := strings.ToLower(v3, -9187201950435737472)
	_ = v4
	// line 257
	// line 256
	// line 258
	v5 := strings.TrimSpace(-9187201950435737472)
	_ = v5
	v6 := strings.ToLower(v5, -9187201950435737472)
	_ = v6
	goto L_02f4
L_02f4:
	goto L_01a7
	// line 262
	// line 276
	goto L_03b6
L_0389:
	// line 281
	// line 276
L_03b6:
	// line 265
	v7 := strings.TrimSpace()
	_ = v7
	v8 := strings.ToLower(v7)
	_ = v8
	// line 266
	goto L_0439
	// line 269
L_0439:
	// line 266
	// line 277
	goto L_0389
	// line 269
	// line 277
	goto L_0389
	// line 272
	// line 273
	// line 277
	// line 273
	goto L_0550
	// line 276
	// line 273
	if arg1 != nil {
		goto L_0527
	}
	goto L_0550
L_0527:
	// line 277
L_0550:
	// line 273
	goto L_058d
L_058d:
	// line 277
	goto L_0389
	// line 280
	// line 68
	// line 19
	// line 280
	goto L_05b5
L_05b5:
	if 1 == nil {
		goto L_05ce
	}
	// line 281
	goto L_0660
L_05ce:
	// line 295
	if 0 >= nil {
		goto L_0640
	}
	goto L_0640
L_05fc:
	// line 296
	v9 := r.RefreshSingleAccountQuota(v8)
	_ = v9
	// line 295
L_0640:
	if 0 > nil {
		goto L_05fc
	}
	// line 298
	return
L_064e:
	// line 281
L_0660:
	// line 282
	// line 281
	// line 282
	goto L_076b
	v10 := strings.TrimSpace(v8)
	_ = v10
	v11 := strings.ToLower(v10, v8)
	_ = v11
	goto L_073b
L_073b:
	// line 284
	// line 281
	// line 282
	// line 281
	// line 282
	goto L_076b
L_076b:
	if 0 == nil {
		goto L_064e
	}
	// line 284
	goto L_07c1
	// line 285
	v12 := v8.Get()
	_ = v12
	// line 286
	// line 284
	// line 281
L_07c1:
	// line 288
	// line 289
	// line 265
	v13 := strings.TrimSpace(v8)
	_ = v13
	v14 := strings.ToLower(v13, v8)
	_ = v14
	// line 266
	goto L_0828
	// line 269
L_0828:
	// line 266
	// line 289
	goto L_092c
	// line 269
	// line 289
	goto L_092c
	// line 272
	// line 273
	if v8 < 0 {
		goto L_08d2
	}
	// line 289
	// line 273
	goto L_08eb
L_08d2:
L_08eb:
	goto L_0928
L_0928:
L_092c:
	// line 281
	// line 284
	// line 289
	goto L_064e
	// line 241
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).pollSessionIdentity
// Source: ui/session_sync.go:301 (VA: 0x140a85460, Size: 384 bytes)
func (r *App) pollSessionIdentity(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 301
	// line 72
	// line 302
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0039
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 304
L_0039:
	// line 303
	// line 304
	goto L_0066
	goto L_0066
L_0066:
	// line 305
	v2 := time.Since(arg3, arg5)
	_ = v2
	// line 306
	// line 1297
	// line 181
	// line 306
	goto L_00c4
	goto L_00c4
	goto L_00c4
L_00c4:
	// line 307
	// line 94
	// line 120
	if -1 < nil {
		goto L_00e2
	}
	// line 303
	// line 120
	goto L_010a
L_00e2:
	// line 305
	// line 306
	// line 122
	v3 := r.rUnlockSlow(-1, arg3)
	_ = v3
	// line 303
	// line 305
	// line 21
	// line 306
L_010a:
	// line 308
	// line 306
	// line 308
	// line 309
	// line 21
	v4 := r.requestSessionSyncWithCapture()
	_ = v4
	// line 313
	goto L_0157
	// line 304
	// line 310
	// line 305
	// line 310
	if v4 < 5000000000 {
		goto L_0157
	}
	// line 311
	// line 21
	v5 := r.requestSessionSyncWithCapture(1, 5000000000)
	_ = v5
L_0157:
	// line 313
	return
	// line 301
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.sessionWarningText
// Source: ui/session_sync.go:315 (VA: 0x140a855e0, Size: 736 bytes)
func sessionWarningText(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 315
	// line 317
	// line 316
	v1 := i18n.Current(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 317
	// line 323
	// line 327
	// line 333
	// line 316
	// line 327
	// line 316
	// line 323
	// line 316
	// line 317
	if arg1 > 16 {
		goto L_0298
	}
	// line 332
	// line 333
	return
	// line 322
	// line 323
	return
	// line 326
	// line 327
	return
	// line 324
	if arg0 == nil {
		goto L_0298
	}
	// line 325
	return
	// line 328
	if arg0 == nil {
		goto L_0298
	}
	// line 329
	return
	// line 330
	if arg0 == nil {
		goto L_0298
	}
	// line 331
	return
	// line 318
	if arg0 == nil {
		goto L_0298
	}
	// line 319
	return
	// line 320
	if arg0 == nil {
		goto L_0298
	}
	// line 321
	return
L_0298:
	// line 335
	return
	// line 315
	goto L_0000
	return
}
