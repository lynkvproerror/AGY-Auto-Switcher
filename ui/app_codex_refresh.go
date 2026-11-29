// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/app_codex_refresh.go).
package ui

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/internal/engines/codex/telemetry"
	"as-auto-switcher/ui/codex"
	"context"
	"fmt"
	fyne "fyne.io/fyne/v2"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Symbol: as-auto-switcher/ui.(*App).startCodexQuota
// Source: ui/app_codex_refresh.go:20 (VA: 0x140a7cc20, Size: 544 bytes)
func (r *App) startCodexQuota(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 20
	// line 63
	// line 46
	// line 63
	// line 21
	// line 63
	// line 70
	// line 19
	// line 198
	// line 19
	// line 22
	// line 26
	// line 27
	v1 := context.WithCancel(arg1, r, arg3, arg5)
	_ = v1
	// line 29
	// line 30
	v2 := arg5.Start()
	_ = v2
	if v2 == nil {
		goto L_0125
	}
	// line 31
	// line 65
	// line 194
	// line 195
	if v2 == nil {
		goto L_011f
	}
	// line 198
L_011f:
	// line 32
	return
L_0125:
	// line 34
	v3 := r.Add(1, arg5)
	_ = v3
	// line 35
	// line 65
	// line 194
	// line 195
	if v2 == nil {
		goto L_0161
	}
	// line 198
	// line 36
L_0161:
	v4 := r.startCodexResetBalanceReads(-1, arg5)
	_ = v4
	// line 37
	goto L_01b6
L_01b6:
	// line 60
	return
	// line 23
	// line 65
	// line 194
	// line 195
	// line 198
	// line 24
	return
	// line 20
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).startCodexQuota.func1
// Source: ui/app_codex_refresh.go:37 (VA: 0x140a9aa00, Size: 448 bytes)
func _App_startCodexQuota_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 37
	// line 38
	// line 37
	// line 38
	// line 39
	v1 := time.NewTicker(60000000000, arg3, arg4, arg5)
	_ = v1
	// line 40
	// line 41
	goto L_00c5
L_00ba:
	// line 46
	v2 := fyne.Do(v1, _App_startCodexQuota_func1_deferwrap2, arg3, arg4, arg5)
	_ = v2
L_00c5:
	// line 43
	// line 45
	// line 42
	// line 43
	// line 45
	// line 42
	// line 45
	// line 46
	goto L_00ba
	goto L_00ba
	// line 44
	return
	return
	// line 37
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).startCodexQuota.func1.deferwrap1
// Source: ui/app_codex_refresh.go:38 (VA: 0x140a9ade0, Size: 64 bytes)
func _App_startCodexQuota_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 38
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 38
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).startCodexQuota.func1.deferwrap2
// Source: ui/app_codex_refresh.go:40 (VA: 0x140a9ada0, Size: 64 bytes)
func _App_startCodexQuota_func1_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 40
	// line 54
	// line 60
	v1 := time.stopTimer(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 40
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).startCodexQuota.func1.1
// Source: ui/app_codex_refresh.go:46 (VA: 0x140a9abc0, Size: 480 bytes)
func _App_startCodexQuota_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 46
	// line 47
	// line 19
	// line 47
	// line 46
	// line 50
	// line 94
	// line 72
	if 1 >= nil {
		goto L_005d
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg3, 1, arg5)
	_ = v1
	// line 51
L_005d:
	// line 52
	// line 94
	// line 120
	if -1 >= nil {
		goto L_009f
	}
	// line 51
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, arg3, arg5)
	_ = v2
	// line 53
	// line 54
L_009f:
	// line 53
	// line 54
	// line 471
	goto L_0160
	// line 48
	return
L_0153:
	// line 56
	return
L_015c:
	// line 471
L_0160:
	if 0 >= nil {
		goto L_0153
	}
	// line 472
	// line 471
	// line 473
	v3 := arg5.UpdateQuotaData()
	_ = v3
	// line 471
	// line 473
	// line 471
	// line 54
	// line 471
	// line 473
	goto L_015c
	// line 46
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshAllCodexQuota
// Source: ui/app_codex_refresh.go:62 (VA: 0x140a7ce40, Size: 640 bytes)
func (r *App) RefreshAllCodexQuota(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 62
	// line 63
	// line 46
	// line 63
	if 1 != nil {
		goto L_0060
	}
	// line 70
	// line 64
	// line 198
L_0060:
	// line 64
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_00a0
	}
	// line 64
	// line 198
	// line 66
	// line 67
	// line 70
L_00a0:
	// line 66
	// line 127
	var recv1 any
	v1 := recv1.request("manual_all", 10)
	_ = v1
	// line 71
	// line 70
	// line 71
	v2 := r.presentQuotaRejection(v1, 10)
	_ = v2
	// line 72
	// line 74
	// line 46
	// line 63
	if 1 != nil {
		goto L_01b1
	}
	// line 70
	// line 19
L_01b1:
	// line 75
	// line 76
	var recv3 any
	v3 := recv3.Add(1, r, 10)
	_ = v3
	// line 77
	goto L_0212
L_0212:
	// line 194
	// line 79
	// line 65
	// line 194
	// line 195
	// line 198
	// line 81
	return
	// line 67
	v4 := r.RefreshCodexCardsAsync(-1, 10)
	_ = v4
	// line 68
	return
	// line 62
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshAllCodexQuota.func1
// Source: ui/app_codex_refresh.go:77 (VA: 0x140a9ae20, Size: 128 bytes)
func _App_RefreshAllCodexQuota_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	v1 := arg1.RefreshCodexCards(_App_RefreshAllCodexQuota_func1_deferwrap1, arg3, arg4, arg5)
	_ = v1
	return
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshAllCodexQuota.func1.deferwrap1
// Source: ui/app_codex_refresh.go:77 (VA: 0x140a9aea0, Size: 64 bytes)
func _App_RefreshAllCodexQuota_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 77
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).presentQuotaRejection
// Source: ui/app_codex_refresh.go:82 (VA: 0x140a7d0c0, Size: 384 bytes)
func (r *App) presentQuotaRejection(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 82
	// line 83
	if arg2 != 0 {
		goto L_005a
	}
	if arg4 != 8 {
		goto L_005a
	}
L_005a:
	// line 84
	return
	// line 83
	// line 86
	v1 := fyne.Do(72, r, arg3, 7959953343507296099, arg5)
	_ = v1
	// line 93
	return
	// line 82
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).presentQuotaRejection.func1
// Source: ui/app_codex_refresh.go:86 (VA: 0x140a9aee0, Size: 416 bytes)
func _App_presentQuotaRejection_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 86
	// line 87
	// line 19
	// line 87
	// line 86
	// line 90
	v1 := i18n.Current(arg1, arg3, arg4, arg5)
	_ = v1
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
	// line 90
	var recv2 any
	v2 := recv2.Format("15:04:05", 8, 59453308800)
	_ = v2
	v3 := fmt.Sprintf(1, 59453308800)
	_ = v3
	v4 := v3.showStatusBar(1, 59453308800)
	_ = v4
	// line 91
	var recv5 any
	v5 := recv5.autoHideStatusBar(-1294967296, 1, 59453308800)
	_ = v5
	// line 92
	return
	// line 88
	return
	// line 86
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).onCodexQuotaStart.func1
// Source: ui/app_codex_refresh.go:95 (VA: 0x140a9f480, Size: 1248 bytes)
func _App_onCodexQuotaStart_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 95
	// line 96
	v1 := arg1.Load(arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0185
	}
	// line 99
	// line 100
	goto L_0095
L_0095:
	// line 102
	goto L_00e8
L_00e8:
	// line 103
	goto L_0145
L_0145:
	// line 104
	// line 105
	goto L_03e0
L_0185:
	// line 97
	return
L_018e:
	// line 117
	// line 118
	return
	// line 120
	v2 := arg3.RLock(16)
	_ = v2
	// line 121
	// line 122
	v3 := arg3.RUnlock(16)
	_ = v3
	// line 123
	// line 121
	// line 124
	// line 125
	// line 127
	v4 := i18n.Current(arg3, 16)
	_ = v4
	// line 128
	// line 129
	v5 := i18n.Current(arg3, 8313482602987020653)
	_ = v5
	v6 := fmt.Sprintf(1)
	_ = v6
	// line 131
	v7 := v6.showStatusBar(1)
	_ = v7
	// line 132
	var recv8 any
	v8 := recv8.RLock(1)
	_ = v8
	// line 133
	// line 134
	var recv9 any
	v9 := recv9.RUnlock(1, 16)
	_ = v9
	// line 135
	return
	// line 105
	// line 106
	v10 := strings.TrimSpace(1, 16)
	_ = v10
	v11 := strings.ToLower(v10, 1, 16)
	_ = v11
	// line 107
	v12 := v11.codexQuotaVersion(1, 16)
	_ = v12
	v13 := v12.Load(1, 16)
	_ = v13
	// line 105
	// line 120
	// line 105
	// line 107
	// line 105
L_03e0:
	// line 110
	// line 113
	// line 114
	var recv14 any
	v14 := recv14.SetRefreshBusy(1, 16)
	_ = v14
	// line 120
	// line 117
	// line 133
	// line 114
	goto L_018e
	// line 111
	// line 112
	var recv15 any
	v15 := recv15.SetCardRefreshBusy(1, 8313482602987020653)
	_ = v15
	// line 120
	// line 117
	// line 133
	// line 112
	goto L_018e
	// line 95
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).onCodexQuotaProgress
// Source: ui/app_codex_refresh.go:137 (VA: 0x140a7d240, Size: 544 bytes)
func (r *App) onCodexQuotaProgress(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 137
	// line 58
	// line 138
	// line 58
	// line 138
	goto L_0114
	// line 61
	v1 := new(struct{})
	_ = v1
	// line 62
	v2 := arg3.Clone(4, arg5)
	_ = v2
	goto L_010c
L_010c:
	// line 138
L_0114:
	// line 139
	v3 := new(struct{})
	_ = v3
	v4 := fyne.Do(v3, 8, arg3, arg5)
	_ = v4
	// line 174
	return
	// line 137
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).onCodexQuotaProgress.func1
// Source: ui/app_codex_refresh.go:139 (VA: 0x140a9b080, Size: 1440 bytes)
func _App_onCodexQuotaProgress_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 139
	// line 140
	// line 139
	// line 140
	// line 19
	// line 141
	// line 142
	return
	// line 140
	// line 144
	v1 := strings.TrimSpace(arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg5)
	_ = v2
	// line 145
	v3 := v2.codexQuotaVersion(arg5)
	_ = v3
	// line 181
	// line 145
	// line 148
	v4 := v2.CurrentEpoch()
	_ = v4
	if v4 == nil {
		goto L_016f
	}
	// line 151
	// line 148
	goto L_0180
L_016f:
	// line 149
	return
	// line 151
L_0180:
	// line 152
	v5 := v2.Get()
	_ = v5
	// line 153
	goto L_01eb
	// line 160
L_01eb:
	// line 94
	// line 160
	// line 156
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0224
	}
	// line 74
	v6 := sync.runtime_SemacquireRWMutexR(1)
	_ = v6
	// line 158
	// line 160
L_0224:
	// line 158
	// line 157
	// line 159
	// line 157
	// line 158
	// line 94
	// line 120
	if -1 >= nil {
		goto L_02d5
	}
	// line 157
	// line 122
	var recv7 any
	v7 := recv7.rUnlockSlow(-1)
	_ = v7
	// line 160
	// line 158
	// line 161
	// line 160
	// line 161
	// line 157
	// line 171
	// line 158
L_02d5:
	// line 160
	// line 161
	v8 := v2.UpdateCardQuotaData()
	_ = v8
	// line 169
	// line 158
	// line 157
	// line 171
	// line 158
	// line 163
	// line 158
	// line 163
	goto L_03e3
	// line 158
L_03e3:
	// line 163
	// line 157
	// line 166
	// line 169
	// line 166
	goto L_0421
	// line 167
	// line 169
L_0421:
	v9 := i18n.Current(v2)
	_ = v9
	v10 := fmt.Sprintf(3)
	_ = v10
	v11 := v10.showStatusBar(3)
	_ = v11
	// line 170
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0546
	}
	// line 74
	v12 := sync.runtime_SemacquireRWMutexR(1, 3)
	_ = v12
	// line 171
L_0546:
	// line 172
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0571
	}
	// line 122
	var recv13 any
	v13 := recv13.rUnlockSlow(-1, 3)
	_ = v13
L_0571:
	// line 173
	return
	// line 164
	return
	// line 146
	return
	// line 139
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).onCodexQuotaComplete
// Source: ui/app_codex_refresh.go:175 (VA: 0x140a7d460, Size: 832 bytes)
func (r *App) onCodexQuotaComplete(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 175
	// line 176
	// line 175
	v1 := new(struct{})
	_ = v1
	// line 176
	// line 177
	// line 176
	// line 175
	// line 176
	// line 177
	// line 175
	// line 177
	// line 176
	// line 175
	// line 176
	// line 177
	goto L_0132
L_0132:
	// line 408
	var recv2 any
	v2 := recv2.output(2, arg3, v1)
	_ = v2
	// line 179
	goto L_02f5
L_02f5:
	v3 := fyne.Do(24, r, arg3, v1)
	_ = v3
	// line 236
	return
	// line 175
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).onCodexQuotaComplete.func1
// Source: ui/app_codex_refresh.go:179 (VA: 0x140a9b620, Size: 2368 bytes)
func _App_onCodexQuotaComplete_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 179
	// line 180
	// line 19
	// line 181
	// line 182
	return
	// line 180
	// line 184
	// line 185
	// line 186
	// line 189
	// line 190
	var recv1 any
	v1 := recv1.SetRefreshBusy(7016445910304317805)
	_ = v1
	// line 94
	// line 197
	// line 190
	goto L_0152
	// line 187
	// line 188
	var recv2 any
	v2 := recv2.SetCardRefreshBusy(8313482602987020653)
	_ = v2
	// line 94
	// line 197
	// line 188
	goto L_0152
	// line 197
L_0152:
	// line 193
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0181
	}
	// line 74
	v3 := sync.runtime_SemacquireRWMutexR(8313482602987020653)
	_ = v3
	// line 194
	// line 197
L_0181:
	// line 194
	// line 196
	// line 194
	// line 195
	// line 94
	// line 120
	if -1 >= nil {
		goto L_01f3
	}
	// line 194
	// line 122
	var recv4 any
	v4 := recv4.rUnlockSlow(-1, 8313482602987020653)
	_ = v4
	// line 233
	// line 194
	// line 197
	// line 195
L_01f3:
	// line 197
	// line 194
	// line 197
	goto L_020e
	// line 194
L_020e:
	// line 197
	// line 198
	return
	// line 200
	v5 := i18n.Current(8313482602987020653)
	_ = v5
	// line 201
	v6 := fmt.Sprintf(4, 8313482602987020653)
	_ = v6
	// line 202
	var recv7 any
	v7 := recv7.Outcome(3, 4, 8313482602987020653)
	_ = v7
	// line 203
	// line 204
	// line 212
	// line 204
	goto L_0457
	// line 207
	// line 208
	// line 209
	goto L_0457
	// line 208
	goto L_0457
	// line 205
	// line 206
	// line 212
	// line 206
	goto L_0457
	// line 212
L_0457:
	// line 214
	// line 213
	// line 195
	// line 215
	// line 216
	// line 227
	// line 218
	// line 219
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
	// line 219
	var recv8 any
	v8 := recv8.Format("15:04:05", 8, 59453308800)
	_ = v8
	v9 := fmt.Sprintf(2, 59453308800)
	_ = v9
	goto L_075d
	// line 221
	v10 := fmt.Sprintf(1, 59453308800)
	_ = v10
	// line 222
	// line 223
	s11 := v10 + " — " + 5 + 8171062853033555297
	_ = s11
L_075d:
	// line 227
	// line 228
	s12 := s11 + v10 + " — " + 5
	_ = s12
	// line 230
	// line 267
	// line 230
	// line 231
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
	// line 231
	var recv13 any
	v13 := recv13.Format("15:04:05", 8)
	_ = v13
	v14 := fmt.Sprintf(1)
	_ = v14
	s15 := s12 + s11 + " — " + 5 + v14
	_ = s15
	// line 233
	v16 := s15.showStatusBar(s12, " — ", 5, v14)
	_ = v16
	// line 234
	var recv17 any
	v17 := recv17.autoHideStatusBar(-1294967296, s12, " — ", 5, v14)
	_ = v17
	// line 235
	return
	// line 179
	goto L_0000
	return
}
