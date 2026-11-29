// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/app_codex_reset.go).
package ui

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/internal/engines/codex/telemetry"
	"as-auto-switcher/ui/codex"
	"context"
	"errors"
	"fmt"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"strings"
	"sync"
	"time"
)

// Symbol: as-auto-switcher/ui.(*App).resetWorker
// Source: ui/app_codex_reset.go:16 (VA: 0x140a7d7a0, Size: 576 bytes)
func (r *App) resetWorker(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 16
	// line 63
	// line 16
	// line 63
	// line 17
	// line 63
	// line 46
	// line 70
	// line 18
	// line 27
	// line 18
	// line 19
	// line 22
	// line 23
	v1 := context.WithCancel(arg1, r, arg3, arg5)
	_ = v1
	// line 25
	v2 := context.WithTimeout(90000000000, arg5)
	_ = v2
	// line 26
	v3 := r.Add(1, 90000000000, arg5)
	_ = v3
	// line 27
	goto L_01a0
L_01a0:
	// line 28
	return
	// line 20
	return
	return
	// line 16
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).resetWorker.deferwrap1
// Source: ui/app_codex_reset.go:18 (VA: 0x140a9c060, Size: 64 bytes)
func _App_resetWorker_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 18
	// line 65
	// line 194
	// line 195
	// line 198
	// line 18
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).resetWorker.func1
// Source: ui/app_codex_reset.go:27 (VA: 0x140a9bf60, Size: 192 bytes)
func _App_resetWorker_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 27
	return
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).resetWorker.func1.deferwrap1
// Source: ui/app_codex_reset.go:27 (VA: 0x140a9c020, Size: 64 bytes)
func _App_resetWorker_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 27
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 27
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).resetDisplayEmail
// Source: ui/app_codex_reset.go:30 (VA: 0x140a7d9e0, Size: 224 bytes)
func (r *App) resetDisplayEmail(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 30
	// line 72
	// line 31
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004d
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 32
	// line 37
L_004d:
	// line 33
	// line 32
	// line 94
	// line 120
	if -1 < nil {
		goto L_006d
	}
	// line 32
	// line 120
	goto L_008a
L_006d:
	// line 32
	// line 122
	v2 := r.rUnlockSlow(-1, arg2, arg5)
	_ = v2
	// line 32
	// line 37
L_008a:
	// line 34
	// line 35
	return
	// line 37
	return
	// line 30
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).resetStatus
// Source: ui/app_codex_reset.go:39 (VA: 0x140a7dac0, Size: 288 bytes)
func (r *App) resetStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 39
	// line 72
	// line 40
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0059
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 41
	// line 44
	// line 41
L_0059:
	if arg3 != nil {
		goto L_0065
	}
	goto L_006f
L_0065:
L_006f:
	// line 42
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00a3
	}
	// line 41
	// line 122
	v2 := r.rUnlockSlow(-1, arg2, arg3, arg5)
	_ = v2
	// line 19
	// line 44
	// line 41
	// line 44
L_00a3:
	// line 41
	// line 43
	if 1 == nil {
		goto L_00ca
	}
	// line 19
	// line 43
	// line 44
	v3 := r.showStatusBar(arg1, arg2, arg3, -1, arg5)
	_ = v3
	// line 45
	v4 := r.autoHideStatusBar(5000000000, arg2, arg3, -1, arg5)
	_ = v4
L_00ca:
	// line 47
	return
	// line 39
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).presentResetData
// Source: ui/app_codex_reset.go:48 (VA: 0x140a7dbe0, Size: 544 bytes)
func (r *App) presentResetData(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 48
	// line 49
	// line 19
	// line 49
	if arg3 == nil {
		goto L_01d9
	}
	v1 := arg1.CurrentEpoch(arg2, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_01d9
	}
	// line 52
	v2 := codexQuotaMatches(arg1, arg2, arg3)
	_ = v2
	if v2 == nil {
		goto L_01d0
	}
	// line 94
	// line 55
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00fb
	}
	// line 74
	v3 := sync.runtime_SemacquireRWMutexR(r, arg2, 1)
	_ = v3
	// line 56
L_00fb:
	// line 57
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0135
	}
	// line 56
	// line 122
	v4 := r.rUnlockSlow(-1, arg2)
	_ = v4
	// line 58
L_0135:
	v5 := arg1.UpdateCardQuotaData(arg2, arg3)
	_ = v5
	// line 59
	return
L_01d0:
	// line 53
	return
L_01d9:
	// line 50
	return
	// line 48
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).finishReset
// Source: ui/app_codex_reset.go:60 (VA: 0x140a7de00, Size: 192 bytes)
func (r *App) finishReset(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 60
	// line 62
	// line 61
	// line 77
	// line 360
	// line 19
	// line 62
	// line 63
	v1 := arg1.SetCardResetBusy(arg2, arg5)
	_ = v1
	// line 65
	return
	// line 60
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexConsumeReset
// Source: ui/app_codex_reset.go:67 (VA: 0x140a7dec0, Size: 704 bytes)
func (r *App) handleCodexConsumeReset(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 67
	// line 69
	// line 68
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 69
	// line 19
	// line 69
	// line 68
	// line 72
	// line 65
	// line 72
	// line 75
	// line 76
	v3 := r.codexQuotaVersion(v2, arg5)
	_ = v3
	// line 195
	// line 77
	// line 78
	v4 := v2.SetCardResetBusy(1, arg5)
	_ = v4
	// line 80
	v5 := i18n.Current(v4, 1, arg5)
	_ = v5
	v6 := r.showStatusBar(1, arg5)
	_ = v6
	// line 81
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0184
	}
	// line 74
	v7 := sync.runtime_SemacquireRWMutexR(1, arg5)
	_ = v7
	// line 82
L_0184:
	// line 83
	// line 94
	// line 120
	if -1 >= nil {
		goto L_01ac
	}
	// line 122
	v8 := r.rUnlockSlow(-1, 1, arg5)
	_ = v8
L_01ac:
	// line 84
	goto L_021a
L_021a:
	v9 := r.resetWorker(48, 1, arg5)
	_ = v9
	if v9 != nil {
		goto L_026a
	}
	// line 163
	v10 := r.finishReset(v2, 1, arg5)
	_ = v10
L_026a:
	// line 165
	return
	// line 73
	return
	// line 70
	return
	// line 67
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexConsumeReset.func1
// Source: ui/app_codex_reset.go:84 (VA: 0x140a9c0a0, Size: 320 bytes)
func _App_handleCodexConsumeReset_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 84
	// line 85
	v1 := arg0.Prepare(arg1)
	_ = v1
	// line 86
	goto L_00de
L_00de:
	v2 := fyne.Do(72, v1, arg1)
	_ = v2
	// line 162
	return
	// line 84
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexConsumeReset.func1.1
// Source: ui/app_codex_reset.go:86 (VA: 0x140a9c1e0, Size: 1312 bytes)
func _App_handleCodexConsumeReset_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 86
	// line 87
	// line 19
	// line 87
	// line 86
	// line 92
	var recv1 any
	v1 := recv1.Get()
	_ = v1
	// line 93
	v2 := v1.presentResetData()
	_ = v2
	// line 95
	// line 100
	v3 := i18n.Current(v2, v1)
	_ = v3
	// line 101
	// line 102
	// line 101
	// line 103
	v4 := time.Parse("2006-01-02T15:04:05.999999999Z07:00", 35)
	_ = v4
	goto L_0257
	// line 104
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
	// line 104
	var recv5 any
	v5 := recv5.Format("02/01/2006 15:04", 16, 59453308800)
	_ = v5
	v6 := fmt.Sprintf(1, 59453308800)
	_ = v6
	s7 := "\n" + 1 + v6
	_ = s7
L_0257:
	// line 107
	var recv8 any
	v8 := recv8.resetDisplayEmail("\n", 1, v6)
	_ = v8
	v9 := fmt.Sprintf(3, v6)
	_ = v9
	// line 108
	goto L_03ce
L_03ce:
	// line 157
	// line 108
	v10 := dialog.NewConfirm(v9, 48)
	_ = v10
	// line 158
	v11 := v10.SetConfirmText(48)
	_ = v11
	// line 159
	var recv12 any
	v12 := recv12.SetDismissText(48)
	_ = v12
	// line 160
	var recv13 any
	v13 := recv13.Show(48)
	_ = v13
	// line 161
	return
	// line 96
	var recv14 any
	v14 := recv14.finishReset(48)
	_ = v14
	// line 97
	v15 := resetErrorMessage(48)
	_ = v15
	v16 := v15.resetStatus(48)
	_ = v16
	// line 98
	return
	// line 88
	v17 := v16.Cancel(48)
	_ = v17
	// line 89
	var recv18 any
	v18 := recv18.finishReset(48)
	_ = v18
	// line 90
	return
	// line 86
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexConsumeReset.func1.1.1
// Source: ui/app_codex_reset.go:108 (VA: 0x140a9c700, Size: 704 bytes)
func _App_handleCodexConsumeReset_func1_1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 108
	// line 109
	if arg0 == nil {
		goto L_026e
	}
	// line 19
	// line 109
	// line 108
	// line 114
	v1 := time.Now(arg0)
	_ = v1
	v2 := v1.Fresh()
	_ = v2
	if v2 == nil {
		goto L_0216
	}
	// line 120
	v3 := i18n.Current(v2)
	_ = v3
	var recv4 any
	v4 := recv4.showStatusBar()
	_ = v4
	// line 121
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00f9
	}
	// line 74
	v5 := sync.runtime_SemacquireRWMutexR(1)
	_ = v5
	// line 122
L_00f9:
	// line 123
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0125
	}
	// line 122
	var recv6 any
	v6 := recv6.rUnlockSlow(-1)
	_ = v6
L_0125:
	// line 124
	goto L_01a4
L_01a4:
	var recv7 any
	v7 := recv7.resetWorker(56)
	_ = v7
	if v7 != nil {
		goto L_020d
	}
	// line 154
	var recv8 any
	v8 := recv8.Cancel()
	_ = v8
	// line 155
	var recv9 any
	v9 := recv9.finishReset()
	_ = v9
L_020d:
	// line 157
	return
L_0216:
	// line 115
	var recv10 any
	v10 := recv10.Cancel()
	_ = v10
	// line 116
	var recv11 any
	v11 := recv11.finishReset()
	_ = v11
	// line 117
	var recv12 any
	v12 := recv12.handleCodexConsumeReset()
	_ = v12
	// line 118
	return
L_026e:
	// line 110
	var recv13 any
	v13 := recv13.Cancel()
	_ = v13
	// line 111
	var recv14 any
	v14 := recv14.finishReset()
	_ = v14
	// line 112
	return
	// line 108
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexConsumeReset.func1.1.1.1
// Source: ui/app_codex_reset.go:124 (VA: 0x140a9c9c0, Size: 512 bytes)
func _App_handleCodexConsumeReset_func1_1_1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 124
	// line 125
	v1 := arg0.Execute(arg1, arg4)
	_ = v1
	// line 126
	v2 := new(struct{})
	_ = v2
	goto L_012d
L_012d:
	v3 := fyne.Do(v2, arg4)
	_ = v3
	// line 153
	return
	// line 124
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexConsumeReset.func1.1.1.1.1
// Source: ui/app_codex_reset.go:125 (VA: 0x140a9cf20, Size: 192 bytes)
func _App_handleCodexConsumeReset_func1_1_1_1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 125
	goto L_008b
L_008b:
	v1 := fyne.Do(40, arg0, arg3, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexConsumeReset.func1.1.1.1.1.1
// Source: ui/app_codex_reset.go:125 (VA: 0x140a9cfe0, Size: 64 bytes)
func _App_handleCodexConsumeReset_func1_1_1_1_1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 125
	v1 := arg4.presentResetData(arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexConsumeReset.func1.1.1.1.2
// Source: ui/app_codex_reset.go:126 (VA: 0x140a9cbc0, Size: 864 bytes)
func _App_handleCodexConsumeReset_func1_1_1_1_2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 126
	// line 127
	// line 126
	// line 127
	v1 := arg4.presentResetData(arg5)
	_ = v1
	// line 128
	v2 := arg4.finishReset(arg5)
	_ = v2
	// line 129
	// line 19
	// line 129
	// line 132
	v3 := i18n.Current(v2, arg5)
	_ = v3
	// line 133
	// line 141
	// line 145
	// line 147
	// line 149
	// line 145
	// line 132
	// line 145
	// line 132
	// line 141
	// line 132
	// line 135
	// line 136
	var recv4 any
	v4 := recv4.resetDisplayEmail()
	_ = v4
	v5 := fmt.Sprintf(1)
	_ = v5
	// line 137
	// line 138
	var recv6 any
	v6 := recv6.resetDisplayEmail(1)
	_ = v6
	v7 := fmt.Sprintf(1)
	_ = v7
	goto L_0305
	// line 140
	// line 151
	// line 141
	goto L_0305
	// line 142
	// line 144
	if 1 != 16 {
		goto L_028e
	}
	// line 151
	// line 145
	goto L_0305
L_028e:
	// line 146
	if 1 != 9 {
		goto L_02c0
	}
	// line 151
	// line 147
	goto L_0305
	// line 144
	// line 146
	goto L_02c4
	// line 144
	// line 146
	goto L_02c4
L_02c0:
	// line 144
L_02c4:
	// line 148
	if 1 != 16 {
		goto L_02ee
	}
	// line 151
	// line 149
	goto L_0305
L_02ee:
	// line 151
	// line 134
	goto L_0305
	// line 142
	// line 143
	v8 := resetErrorMessage(7234308658700772722, 1)
	_ = v8
L_0305:
	// line 151
	v9 := v8.resetStatus(1)
	_ = v9
	// line 152
	return
	// line 130
	return
	// line 126
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.resetErrorMessage
// Source: ui/app_codex_reset.go:167 (VA: 0x140a7e180, Size: 1088 bytes)
func resetErrorMessage(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 167
	// line 170
	// line 168
	v1 := i18n.Current(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 169
	// line 170
	v2 := errors.As(arg0, arg1, 8, arg5)
	_ = v2
	if v2 == nil {
		goto L_03f6
	}
	// line 173
	// line 188
	// line 189
	return
	// line 186
	// line 187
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
	// line 187
	var recv3 any
	v3 := recv3.Format("15:04:05", 8, 59453308800)
	_ = v3
	v4 := fmt.Sprintf(1, 59453308800)
	_ = v4
	return
	// line 182
	// line 183
	return
	// line 174
	// line 175
	return
	// line 184
	goto L_03dd
	goto L_03dd
	goto L_03dd
	// line 178
	// line 179
	return
	// line 173
	// line 184
	// line 185
	return
	// line 176
	// line 177
	return
	// line 180
	// line 181
	return
L_03dd:
	// line 191
	return
L_03f6:
	// line 171
	return
	// line 167
	goto L_0000
	return
}
