// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/codex/add_modal.go).
package codex

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/internal/engines/codex/manager"
	"context"
	"fmt"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"sync"
	"sync/atomic"
	"time"
)

// CodexCallbacks size=88 bytes
type CodexCallbacks struct {
	OnAdd             func()                                 // +0x0
	OnRefresh         func()                                 // +0x8
	OnRefreshList     func()                                 // +0x10
	OnRefreshAllQuota func()                                 // +0x18
	OnSwitch          func(string)                           // +0x20
	OnReauth          func(string)                           // +0x28
	OnToggle          func(string)                           // +0x30
	OnDelete          func(string)                           // +0x38
	OnRefreshCard     func(string)                           // +0x40
	OnConsumeReset    func(string)                           // +0x48
	QuotaDataProvider func(string) *telemetry.CodexQuotaData // +0x50
}

// CodexAddModal size=328 bytes
type CodexAddModal struct {
	Window            v2.Window             // +0x0
	Mgr               manager.OAuthManager  // +0x10
	BrowserMgr        browser.Launcher      // +0x20
	Dialog            dialog.Dialog         // +0x30
	BrowserSel        *widget.Select        // +0x40
	OpenBtn           *widget.Button        // +0x48
	CopyBtn           *widget.Button        // +0x50
	StatusLabel       *widget.Label         // +0x58
	CancelBtn         *widget.Button        // +0x60
	RetryBtn          *widget.Button        // +0x68
	TitleLabel        *widget.Label         // +0x70
	AuthURL           string                // +0x78
	isClosed          atomic.Bool           // +0x88
	closeTimer        *time.Timer           // +0x90
	cooldownTimer     *time.Timer           // +0x98
	unsubscribe       func()                // +0xa0
	sequence          uint64                // +0xa8
	Mu                sync.Mutex            // +0xb0
	cancelCtx         context.CancelFunc    // +0xb8
	attempt           *manager.OAuthAttempt // +0xc0
	Attempt           *manager.OAuthAttempt // +0xc8
	mode              string                // +0xd0
	expectedEmail     string                // +0xe0
	expectedAccountID string                // +0xf0
	browsers          []browser.BrowserInfo // +0x100
	copiedContent     atomic.Value          // +0x118
	authReady         atomic.Bool           // +0x128
	successHandled    atomic.Bool           // +0x12c
	successStarted    atomic.Bool           // +0x130
	onSuccess         func(string)          // +0x138
	onClosed          func()                // +0x140
}

// Symbol: as-auto-switcher/ui/codex.NewCodexAddModal
// Source: ui/codex/add_modal.go:61 (VA: 0x140a366e0, Size: 5920 bytes)
func NewCodexAddModal(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 61
	// line 73
	// line 62
	v1 := i18n.Current(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 63
	v2 := new(struct{})
	_ = v2
	// line 64
	// line 65
	// line 66
	// line 64
	goto L_00cf
	// line 65
	// line 66
L_00cf:
	// line 63
	// line 64
	// line 65
	// line 66
	// line 67
	// line 73
	if arg4 != nil {
		goto L_012c
	}
	goto L_01c6
L_012c:
	// line 74
	if 0 != nil {
		goto L_0195
	}
	// line 75
	// line 74
	// line 75
	// line 76
	// line 63
	// line 76
	goto L_1546
L_0195:
L_01a2:
	// line 86
	// line 91
	// line 144
	// line 86
	// line 143
L_01c6:
	// line 86
	if 0 != nil {
		goto L_021c
	}
	// line 87
	// line 91
L_021c:
	v3 := widget.NewSelect(16, 1)
	_ = v3
	goto L_0270
L_0270:
	// line 92
	if 0 < nil {
		goto L_02cc
	}
	if 1 <= 0 {
		goto L_02d4
	}
	// line 91
	// line 93
	// line 204
	// line 93
	// line 204
	goto L_1486
L_02cc:
	// line 94
L_02d4:
	if 1 == nil {
		goto L_040f
	}
	// line 95
	// line 96
	goto L_03db
L_03db:
	// line 97
	// line 204
	// line 97
	// line 204
	goto L_13d0
L_040f:
	// line 1226
	v4 := theme.safeIconLookup("arrowForward", 12)
	_ = v4
	// line 101
	goto L_0498
L_0498:
	// line 85
	v5 := new(struct{})
	_ = v5
	// line 86
	// line 87
	// line 88
	// line 86
	goto L_0508
	// line 87
	// line 88
L_0508:
	// line 86
	// line 87
	// line 88
	// line 91
	// line 153
	// line 26
	// line 30
	// line 101
	goto L_0577
L_0577:
	// line 102
	// line 103
	v6 := v5.Disable(16, v2)
	_ = v6
	// line 958
	v7 := theme.safeIconLookup("contentCopy", 11, v2)
	_ = v7
	// line 105
	goto L_0610
L_0610:
	// line 85
	v8 := new(struct{})
	_ = v8
	// line 86
	// line 87
	// line 88
	// line 86
	goto L_067f
	// line 87
	// line 88
L_067f:
	// line 86
	// line 87
	// line 88
	// line 91
	// line 153
	// line 26
	// line 30
	// line 105
	goto L_06ec
L_06ec:
	// line 106
	v9 := v8.Disable(16, v2)
	_ = v9
	// line 108
	goto L_0758
L_0758:
	// line 74
	v10 := new(struct{})
	_ = v10
	// line 75
	// line 76
	// line 75
	goto L_07b3
	// line 76
L_07b3:
	// line 75
	// line 76
	// line 79
	// line 153
	// line 26
	// line 30
	// line 108
	goto L_080e
L_080e:
	// line 109
	// line 111
	// line 49
	// line 64
	v11 := new(struct{})
	_ = v11
	// line 65
	goto L_0886
L_0886:
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 111
	goto L_090c
L_090c:
	// line 112
	// line 113
	// line 116
	// line 117
	// line 64
	v12 := new(struct{})
	_ = v12
	// line 65
	goto L_0994
L_0994:
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 118
	goto L_0a1b
L_0a1b:
	// line 64
	// line 118
	// line 119
	goto L_0a8a
L_0a8a:
	// line 74
	v13 := new(struct{})
	_ = v13
	// line 75
	// line 76
	// line 75
	goto L_0ae8
	// line 76
L_0ae8:
	// line 75
	// line 76
	// line 79
	// line 153
	// line 26
	// line 30
	// line 119
	goto L_0b44
L_0b44:
	// line 120
	v14 := v13.Hide(v2)
	_ = v14
	// line 121
	// line 64
	v15 := new(struct{})
	_ = v15
	// line 65
	goto L_0bb9
L_0bb9:
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 64
	// line 122
	// line 125
	// line 64
	v16 := new(struct{})
	_ = v16
	// line 65
	goto L_0c97
L_0c97:
	// line 64
	// line 65
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 124
	// line 125
	goto L_0d3c
L_0d3c:
	// line 126
	// line 124
	// line 126
	// line 123
	// line 12
	goto L_0dd6
L_0dd6:
	// line 128
	// line 60
	// line 32
	// line 60
	// line 12
	goto L_0ec7
L_0ec7:
	// line 129
	// line 103
	// line 12
	goto L_0f94
L_0f94:
	// line 26
	// line 27
	// line 153
	// line 26
	// line 30
	// line 26
	// line 27
	// line 153
	// line 26
	// line 30
	// line 139
	// line 87
	// line 12
	goto L_10f6
L_10f6:
	// line 139
	goto L_1145
L_1145:
	// line 52
	// line 12
	goto L_11b2
L_11b2:
	// line 131
	v17 := new(struct{})
	_ = v17
	// line 132
	// line 133
	// line 134
	// line 135
	// line 136
	// line 137
	// line 138
	// line 139
	// line 132
	goto L_1284
	// line 133
	// line 134
	// line 135
	// line 136
	// line 137
	// line 138
	// line 139
L_1284:
	// line 131
	// line 132
	// line 133
	// line 134
	// line 135
	// line 136
	// line 137
	// line 138
	// line 139
	// line 123
	// line 12
	goto L_1336
L_1336:
	// line 143
	if arg0 == nil {
		goto L_13b8
	}
	// line 144
	v18 := dialog.NewCustomWithoutButtons(1, 64, arg0, arg1)
	_ = v18
	// line 145
L_13b8:
	// line 148
	return
L_13c9:
	// line 204
L_13d0:
	if 64 <= nil {
		goto L_040f
	}
	// line 205
	// line 204
	// line 205
	if v2 != nil {
		goto L_142d
	}
	// line 101
	// line 206
	// line 204
	// line 205
	goto L_13c9
L_142d:
	// line 206
	var recv19 any
	v19 := recv19.updateSelected(64, arg1)
	_ = v19
	// line 205
	// line 101
	// line 206
	// line 204
	// line 206
	goto L_13c9
L_147f:
	// line 204
L_1486:
	if arg1 <= nil {
		goto L_040f
	}
	// line 205
	// line 204
	// line 205
	// line 206
	// line 205
	// line 101
	// line 205
	// line 204
	// line 205
	goto L_147f
	// line 206
	v20 := v3.updateSelected(64, arg1)
	_ = v20
	// line 205
	// line 101
	// line 205
	// line 204
	// line 206
	goto L_147f
L_153a:
	// line 82
	// line 76
L_1546:
	// line 77
	// line 78
	// line 76
	// line 79
	s21 := " (" + 2 + ")"
	_ = s21
	// line 91
	// line 82
	// line 76
	// line 82
	// line 76
	// line 82
	// line 76
	// line 82
	// line 76
	// line 82
	// line 76
	// line 91
	// line 76
	// line 82
	goto L_153a
	// line 76
	goto L_01a2
	// line 61
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).SetAuthURL
// Source: ui/codex/add_modal.go:152 (VA: 0x140a37e00, Size: 256 bytes)
// Recovered signature: func(string)
func (r *CodexAddModal) SetAuthURL(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 152
	// line 63
	// line 153
	// line 63
	// line 46
	// line 70
	// line 155
	// line 154
	// line 155
	// line 154
	// line 155
	r.AuthURL = arg1
	// line 156
	return
	return
	// line 152
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).SetAuthURL.deferwrap1
// Source: ui/codex/add_modal.go:154 (VA: 0x140a47e80, Size: 64 bytes)
func _CodexAddModal_SetAuthURL_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 154
	// line 65
	// line 194
	// line 195
	// line 198
	// line 154
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).SetReauthTarget
// Source: ui/codex/add_modal.go:159 (VA: 0x140a37f00, Size: 512 bytes)
// Recovered signature: func(string, string)
func (r *CodexAddModal) SetReauthTarget(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 159
	// line 63
	// line 159
	// line 63
	// line 160
	// line 63
	if 1 != nil {
		goto L_00b9
	}
	// line 46
	// line 70
	// line 163
	// line 161
	// line 163
	// line 164
L_00b9:
	// line 161
	// line 162
	// line 163
	// line 164
	// line 162
	// line 163
	// line 164
	// line 162
	r.mode = r.mode
	// line 163
	r.expectedEmail = arg1
	// line 164
	r.expectedAccountID = arg3
	// line 165
	v1 := i18n.Current(r.mode, arg1, arg2, arg3, arg4, r.expectedEmail)
	_ = v1
	v2 := r.TitleLabel.SetText(arg3, arg4, r.expectedEmail)
	_ = v2
	// line 166
	return
	return
	// line 159
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).SetReauthTarget.deferwrap1
// Source: ui/codex/add_modal.go:161 (VA: 0x140a47ec0, Size: 64 bytes)
func _CodexAddModal_SetReauthTarget_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 161
	// line 65
	// line 194
	// line 195
	// line 198
	// line 161
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).SetOnSuccess
// Source: ui/codex/add_modal.go:169 (VA: 0x140a38100, Size: 224 bytes)
// Recovered signature: func(func(string))
func (r *CodexAddModal) SetOnSuccess(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 169
	// line 63
	// line 170
	// line 63
	// line 46
	// line 70
	// line 171
	// line 172
	// line 171
	// line 172
	r.onSuccess = arg1
	// line 173
	return
	return
	// line 169
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).SetOnSuccess.deferwrap1
// Source: ui/codex/add_modal.go:171 (VA: 0x140a47f00, Size: 64 bytes)
func _CodexAddModal_SetOnSuccess_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 171
	// line 65
	// line 194
	// line 195
	// line 198
	// line 171
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).SetOnClosed
// Source: ui/codex/add_modal.go:176 (VA: 0x140a381e0, Size: 224 bytes)
// Recovered signature: func(func())
func (r *CodexAddModal) SetOnClosed(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 176
	// line 63
	// line 177
	// line 63
	// line 46
	// line 70
	// line 178
	// line 179
	// line 178
	// line 179
	r.onClosed = arg1
	// line 180
	return
	return
	// line 176
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).SetOnClosed.deferwrap1
// Source: ui/codex/add_modal.go:178 (VA: 0x140a47f40, Size: 64 bytes)
func _CodexAddModal_SetOnClosed_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 178
	// line 65
	// line 194
	// line 195
	// line 198
	// line 178
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).Show
// Source: ui/codex/add_modal.go:183 (VA: 0x140a382c0, Size: 640 bytes)
// Recovered signature: func()
func (r *CodexAddModal) Show(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 183
	// line 63
	// line 184
	// line 185
	// line 22
	// line 186
	// line 22
	// line 187
	// line 22
	// line 188
	r.sequence = 0
	// line 190
	v1 := context.WithCancel(r, arg1, arg3, arg4, arg5)
	_ = v1
	// line 191
	// line 46
	// line 190
	// line 63
	if 1 != nil {
		goto L_00c1
	}
	// line 190
	// line 46
	// line 70
	// line 192
	// line 202
	// line 198
	// line 202
L_00c1:
	// line 192
	r.cancelCtx = 0
	// line 193
	// line 194
	// line 195
	// line 196
	// line 65
	// line 194
	// line 195
	// line 198
	// line 202
	// line 198
	if r.Dialog == nil {
		goto L_0193
	}
	// line 199
L_0193:
	// line 202
	goto L_020e
L_020e:
	// line 244
	return
	// line 183
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).Show.func1
// Source: ui/codex/add_modal.go:202 (VA: 0x140a47f80, Size: 1216 bytes)
func _CodexAddModal_Show_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 202
	// line 203
	// line 202
	// line 212
	// line 213
	// line 214
	goto L_00d0
L_00d0:
	v1 := fyne.Do(16)
	_ = v1
	// line 219
	return
	// line 212
	// line 221
	v2 := v1.Subscribe()
	_ = v2
	// line 222
	// line 46
	// line 221
	// line 63
	// line 46
	// line 70
	// line 19
	// line 198
	// line 229
	// line 234
	// line 19
	// line 223
	// line 224
	// line 65
	// line 194
	// line 195
	// line 198
	// line 225
	// line 226
	return
	// line 228
	goto L_01ce
	// line 229
	// line 228
	// line 229
L_01ce:
	// line 228
	// line 229
	// line 230
	// line 65
	// line 194
	// line 195
	// line 198
	// line 238
	// line 231
	// line 234
	// line 235
	// line 231
	// line 232
	goto L_027a
	// line 204
	goto L_0268
L_0268:
	v3 := fyne.Do(16, -1, v2)
	_ = v3
	// line 209
	return
L_027a:
	// line 234
	// line 239
	// line 233
	// line 234
	// line 239
	// line 233
	// line 239
	// line 235
	// line 234
	// line 235
	goto L_027a
	// line 238
	v4 := new(struct{})
	_ = v4
	v5 := fyne.Do(v4, 2, 1)
	_ = v5
	// line 235
	// line 234
	goto L_027a
	// line 240
	return
	return
	// line 202
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).Show.func1.1
// Source: ui/codex/add_modal.go:204 (VA: 0x140a48540, Size: 128 bytes)
func _CodexAddModal_Show_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 204
	// line 205
	// line 19
	// line 205
	// line 204
	// line 206
	v1 := i18n.Current(arg1, arg3, arg4, arg5)
	_ = v1
	v2 := arg3.SetText(arg4, arg5)
	_ = v2
	// line 208
	return
	// line 204
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).Show.func1.2
// Source: ui/codex/add_modal.go:214 (VA: 0x140a484c0, Size: 128 bytes)
func _CodexAddModal_Show_func1_2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 214
	// line 215
	// line 19
	// line 215
	// line 214
	// line 216
	v1 := i18n.Current(arg1, arg3, arg4, arg5)
	_ = v1
	v2 := arg3.SetText(arg4, arg5)
	_ = v2
	// line 218
	return
	// line 214
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).Show.func1.3
// Source: ui/codex/add_modal.go:238 (VA: 0x140a48440, Size: 128 bytes)
func _CodexAddModal_Show_func1_3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 238
	v1 := arg1.applySnapshot(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).HandleOpenBrowser
// Source: ui/codex/add_modal.go:248 (VA: 0x140a38540, Size: 1376 bytes)
// Recovered signature: func()
func (r *CodexAddModal) HandleOpenBrowser(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 248
	// line 63
	// line 46
	// line 63
	// line 249
	// line 63
	// line 70
	// line 198
	// line 250
	// line 251
	// line 250
	// line 255
	v1 := r.OpenBtn.Disable(arg1, arg2, r.AuthURL, arg5)
	_ = v1
	// line 258
	// line 260
	// line 258
	// line 260
	goto L_00f6
	// line 252
	// line 65
	// line 194
	// line 195
	// line 198
	// line 253
	return
L_00ef:
	// line 260
L_00f6:
	// line 261
	// line 260
	// line 261
	goto L_018d
	// line 266
	// line 261
	// line 260
	// line 261
	// line 260
L_018d:
	// line 261
	if 0 == nil {
		goto L_019b
	}
	goto L_0249
L_019b:
	goto L_0249
	v2 := i18n.Current(-1, r)
	_ = v2
	s3 := " (" + 2 + ")"
	_ = s3
	goto L_0221
L_0221:
	// line 266
	// line 261
	// line 260
	// line 261
	// line 260
L_0249:
	// line 261
	if 0 == nil {
		goto L_00ef
	}
	// line 262
	// line 263
	goto L_0267
L_0267:
	// line 266
	// line 267
	// line 65
	// line 194
	// line 195
	if 0 == nil {
		goto L_02d9
	}
	// line 198
	// line 63
	// line 289
	// line 288
	// line 289
L_02d9:
	// line 270
	// line 46
	// line 63
	if 1 != nil {
		goto L_032d
	}
	// line 70
	// line 271
	// line 289
	// line 288
	// line 289
L_032d:
	// line 271
	if r.cooldownTimer == nil {
		goto L_034b
	}
	// line 272
	// line 86
	// line 89
	v4 := time.stopTimer(r.cooldownTimer, -1, r, r.BrowserMgr)
	_ = v4
L_034b:
	// line 274
	goto L_0392
L_0392:
	v5 := time.AfterFunc(2000000000, 16, r, r.BrowserMgr)
	_ = v5
	goto L_03d3
L_03d3:
	r.cooldownTimer = v5
	// line 286
	// line 65
	// line 194
	// line 195
	// line 198
	// line 300
	// line 288
	if r.BrowserMgr == nil {
		goto L_04cb
	}
	// line 289
	goto L_049e
L_049e:
L_04cb:
	// line 300
	goto L_0512
L_0512:
	v6 := fyne.Do(16, r, r.BrowserMgr)
	_ = v6
	// line 305
	return
	// line 87
	// line 248
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).HandleOpenBrowser.func1
// Source: ui/codex/add_modal.go:274 (VA: 0x140a48760, Size: 128 bytes)
func _CodexAddModal_HandleOpenBrowser_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 274
	// line 275
	goto L_0056
L_0056:
	v1 := fyne.Do(16, arg3, arg4, arg5)
	_ = v1
	// line 285
	return
	// line 274
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).HandleOpenBrowser.func1.1
// Source: ui/codex/add_modal.go:275 (VA: 0x140a487e0, Size: 224 bytes)
func _CodexAddModal_HandleOpenBrowser_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 275
	// line 276
	// line 19
	// line 276
	goto L_0033
	// line 19
	// line 276
L_0033:
	// line 275
	// line 277
	// line 46
	// line 63
	// line 46
	// line 70
	// line 278
	// line 198
	// line 279
	// line 65
	// line 278
	// line 194
	// line 195
	// line 278
	// line 195
	goto L_00c0
	// line 278
	// line 198
	// line 278
	// line 281
L_00c0:
	// line 280
	// line 281
	var recv1 any
	v1 := recv1.Enable(-1, arg3, arg5)
	_ = v1
	// line 284
	return
	// line 275
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).HandleOpenBrowser.func2
// Source: ui/codex/add_modal.go:289 (VA: 0x140a48640, Size: 160 bytes)
func _CodexAddModal_HandleOpenBrowser_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 289
	// line 290
	// line 289
	// line 290
	// line 291
	goto L_007c
L_007c:
	v1 := fyne.Do(16)
	_ = v1
	// line 297
	return
	// line 289
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).HandleOpenBrowser.func2.1
// Source: ui/codex/add_modal.go:291 (VA: 0x140a486e0, Size: 128 bytes)
func _CodexAddModal_HandleOpenBrowser_func2_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 291
	// line 292
	// line 19
	// line 292
	// line 19
	// line 292
	// line 291
	// line 293
	v1 := i18n.Current(arg1, arg3, arg4, arg5)
	_ = v1
	v2 := arg3.SetText(arg4, arg5)
	_ = v2
	// line 295
	return
	// line 291
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).HandleOpenBrowser.func3
// Source: ui/codex/add_modal.go:300 (VA: 0x140a485c0, Size: 128 bytes)
func _CodexAddModal_HandleOpenBrowser_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 300
	// line 301
	// line 19
	// line 301
	// line 300
	// line 302
	v1 := i18n.Current(arg1, arg3, arg4, arg5)
	_ = v1
	v2 := arg3.SetText(arg4, arg5)
	_ = v2
	// line 304
	return
	// line 300
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).HandleCopyLink
// Source: ui/codex/add_modal.go:308 (VA: 0x140a38aa0, Size: 384 bytes)
// Recovered signature: func()
func (r *CodexAddModal) HandleCopyLink(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 308
	// line 63
	// line 46
	// line 63
	// line 309
	// line 63
	// line 46
	// line 70
	// line 198
	// line 310
	// line 311
	// line 65
	// line 194
	// line 195
	// line 198
	// line 314
	// line 313
	// line 314
	v1 := r.Store(r.AuthURL, arg3, -1, arg5)
	_ = v1
	// line 315
	if r.Window == nil {
		goto L_010d
	}
	// line 316
L_010d:
	// line 319
	goto L_014d
L_014d:
	v2 := fyne.Do(16, r, arg3, -1, arg5)
	_ = v2
	// line 325
	return
	// line 308
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).HandleCopyLink.func1
// Source: ui/codex/add_modal.go:319 (VA: 0x140a488c0, Size: 128 bytes)
func _CodexAddModal_HandleCopyLink_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 319
	// line 320
	// line 19
	// line 320
	// line 319
	// line 321
	v1 := i18n.Current(arg1, arg3, arg4, arg5)
	_ = v1
	v2 := arg3.SetText(arg4, arg5)
	_ = v2
	// line 323
	return
	// line 319
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).HandleCancel
// Source: ui/codex/add_modal.go:328 (VA: 0x140a38c20, Size: 160 bytes)
// Recovered signature: func()
func (r *CodexAddModal) HandleCancel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 328
	// line 330
	// line 329
	v1 := r.Close(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 330
	if r.Mgr == 0 {
		goto L_006a
	}
	// line 331
	goto L_0061
L_0061:
L_006a:
	// line 333
	return
	// line 328
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).HandleCancel.func1
// Source: ui/codex/add_modal.go:331 (VA: 0x140a48940, Size: 64 bytes)
func _CodexAddModal_HandleCancel_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 331
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).OnLoginSuccess
// Source: ui/codex/add_modal.go:337 (VA: 0x140a38cc0, Size: 192 bytes)
// Recovered signature: func(string)
func (r *CodexAddModal) OnLoginSuccess(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 337
	// line 375
	// line 338
	goto L_0068
L_0068:
	v1 := fyne.Do(32, arg2, arg3, arg4, arg5)
	_ = v1
	// line 375
	return
	// line 337
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).OnLoginSuccess.func1
// Source: ui/codex/add_modal.go:338 (VA: 0x140a48980, Size: 1056 bytes)
func _CodexAddModal_OnLoginSuccess_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 338
	// line 339
	// line 19
	// line 339
	// line 25
	// line 339
	if 1 == nil {
		goto L_0053
	}
	// line 340
	return
L_0053:
	// line 338
	// line 342
	// line 46
	// line 63
	if 1 != nil {
		goto L_00bd
	}
	// line 70
	// line 343
	// line 349
	// line 198
L_00bd:
	// line 343
	// line 344
	// line 345
	// line 86
	// line 89
	v1 := time.stopTimer(arg1, 1)
	_ = v1
	// line 194
	// line 349
	// line 198
	// line 347
	// line 65
	// line 194
	// line 195
	// line 198
	// line 348
	var recv2 any
	v2 := recv2.Hide(-1, 1)
	_ = v2
	// line 349
	v3 := i18n.Current(v2, 1)
	_ = v3
	v4 := fmt.Sprintf("%s (%s)", 7, 2)
	_ = v4
	v5 := v4.SetText(2)
	_ = v5
	// line 350
	var recv6 any
	v6 := recv6.Disable(2)
	_ = v6
	// line 351
	var recv7 any
	v7 := recv7.Disable(2)
	_ = v7
	// line 352
	var recv8 any
	v8 := recv8.Disable(2)
	_ = v8
	// line 354
	// line 46
	// line 63
	if 1 != nil {
		goto L_028d
	}
	// line 70
	// line 355
L_028d:
	// line 356
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_02cc
	}
	// line 355
	// line 198
	// line 363
	// line 358
L_02cc:
	// line 359
	// line 363
	goto L_0329
L_0329:
	v9 := time.AfterFunc(-1294967296, 16, 2)
	_ = v9
	// line 370
	// line 46
	// line 363
	// line 63
	// line 363
	// line 70
	// line 371
	// line 372
	// line 65
	// line 194
	// line 195
	// line 198
	// line 22
	// line 373
	// line 22
	// line 374
	return
	// line 87
	// line 338
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).OnLoginSuccess.func1
// Source: ui/codex/add_modal.go:338 (VA: 0x140a48ee0, Size: 832 bytes)
func _CodexAddModal_OnLoginSuccess_func1_2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 338
	// line 339
	// line 338
	// line 339
	v1 := arg1.Load(arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0076
	}
	var recv2 any
	v2 := recv2.Swap(1, arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_007f
	}
L_0076:
	// line 340
	return
L_007f:
	// line 342
	v3 := arg3.Lock(arg4, arg5)
	_ = v3
	// line 343
	// line 344
	// line 345
	v4 := arg3.Stop(arg4, arg5)
	_ = v4
	// line 347
	v5 := arg3.Unlock(arg4, arg5)
	_ = v5
	// line 348
	v6 := arg3.Hide(arg4, arg5)
	_ = v6
	// line 349
	v7 := i18n.Current(v6, arg3, arg4, arg5)
	_ = v7
	v8 := fmt.Sprintf("%s (%s)", 7, 2, arg5)
	_ = v8
	v9 := v8.SetText(2, arg5)
	_ = v9
	// line 350
	var recv10 any
	v10 := recv10.Disable(2, arg5)
	_ = v10
	// line 351
	var recv11 any
	v11 := recv11.Disable(2, arg5)
	_ = v11
	// line 352
	var recv12 any
	v12 := recv12.Disable(2, arg5)
	_ = v12
	// line 354
	var recv13 any
	v13 := recv13.Lock(2, arg5)
	_ = v13
	// line 355
	// line 356
	var recv14 any
	v14 := recv14.Unlock(2, arg5)
	_ = v14
	// line 358
	// line 359
	// line 363
	goto L_0294
L_0294:
	v15 := time.AfterFunc(-1294967296, 16, 2, arg5)
	_ = v15
	// line 370
	var recv16 any
	v16 := recv16.Lock(2, arg5)
	_ = v16
	// line 371
	goto L_02f8
L_02f8:
	// line 372
	v17 := v15.Unlock(2, arg5)
	_ = v17
	// line 373
	var recv18 any
	v18 := recv18.Store(1, 2, arg5)
	_ = v18
	// line 374
	return
	// line 338
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).OnLoginSuccess.func1.1
// Source: ui/codex/add_modal.go:363 (VA: 0x140a48da0, Size: 128 bytes)
func _CodexAddModal_OnLoginSuccess_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 363
	// line 364
	goto L_0056
L_0056:
	v1 := fyne.Do(16, arg3, arg4, arg5)
	_ = v1
	// line 369
	return
	// line 363
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).OnLoginSuccess.func1.1
// Source: ui/codex/add_modal.go:363 (VA: 0x140a49220, Size: 128 bytes)
func _CodexAddModal_OnLoginSuccess_func1_1_2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 363
	// line 364
	goto L_0056
L_0056:
	v1 := fyne.Do(16, arg3, arg4, arg5)
	_ = v1
	// line 369
	return
	// line 363
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).OnLoginSuccess.func1.1.1
// Source: ui/codex/add_modal.go:364 (VA: 0x140a48e20, Size: 64 bytes)
func _CodexAddModal_OnLoginSuccess_func1_1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 364
	// line 365
	// line 19
	// line 365
	// line 366
	v1 := arg1.Close(arg3, arg4, arg5)
	_ = v1
	// line 368
	return
	// line 364
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).OnLoginSuccess.func1.1.1
// Source: ui/codex/add_modal.go:364 (VA: 0x140a492a0, Size: 96 bytes)
func _CodexAddModal_OnLoginSuccess_func1_1_1_2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 364
	// line 365
	v1 := arg1.Load(arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0033
	}
	// line 366
	v2 := arg2.Close(arg3, arg4, arg5)
	_ = v2
L_0033:
	// line 368
	return
	// line 364
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).Close
// Source: ui/codex/add_modal.go:378 (VA: 0x140a38d80, Size: 576 bytes)
// Recovered signature: func()
func (r *CodexAddModal) Close(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 378
	// line 379
	// line 25
	// line 379
	if 1 != nil {
		goto L_01f0
	}
	// line 383
	// line 46
	// line 379
	// line 63
	// line 70
	// line 384
	// line 198
	// line 384
	if r.closeTimer == nil {
		goto L_008f
	}
	// line 385
	// line 86
	// line 89
	v1 := time.stopTimer(r.closeTimer, arg1, r, 1, arg5)
	_ = v1
	// line 387
	// line 198
L_008f:
	// line 387
	if r.cooldownTimer == nil {
		goto L_00b5
	}
	// line 388
	// line 86
	// line 89
	v2 := time.stopTimer(r.cooldownTimer, r, 1, arg5)
	_ = v2
	// line 390
	// line 198
L_00b5:
	// line 390
	if r.unsubscribe == nil {
		goto L_0101
	}
	// line 391
	// line 392
	goto L_00ee
L_00ee:
	r.unsubscribe = 0
	// line 394
	// line 198
L_0101:
	// line 394
	r.AuthURL = 0
	// line 395
	v3 := r.Store(1, arg5)
	_ = v3
	// line 396
	if r.cancelCtx == nil {
		goto L_0163
	}
	// line 397
	// line 399
L_0163:
	// line 400
	// line 65
	// line 194
	// line 195
	if r.cancelCtx == nil {
		goto L_018e
	}
	// line 198
L_018e:
	// line 402
	goto L_01cd
L_01cd:
	v4 := fyne.Do(16, r, 1, r.onClosed, arg5)
	_ = v4
	// line 408
	if r.onClosed == nil {
		goto L_01ea
	}
	// line 409
L_01ea:
	// line 411
	return
L_01f0:
	// line 380
	return
	// line 87
	// line 378
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).Close.func1
// Source: ui/codex/add_modal.go:402 (VA: 0x140a48e60, Size: 64 bytes)
func _CodexAddModal_Close_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 402
	// line 403
	// line 404
	// line 406
	return
	// line 402
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).IsClosed
// Source: ui/codex/add_modal.go:415 (VA: 0x140a38fc0, Size: 32 bytes)
// Recovered signature: func() bool
func (r *CodexAddModal) IsClosed(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 415
	// line 19
	// line 415
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).IsAuthReady
// Source: ui/codex/add_modal.go:420 (VA: 0x140a38fe0, Size: 32 bytes)
// Recovered signature: func() bool
func (r *CodexAddModal) IsAuthReady(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 420
	// line 19
	// line 420
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).IsSuccessHandled
// Source: ui/codex/add_modal.go:425 (VA: 0x140a39000, Size: 32 bytes)
// Recovered signature: func() bool
func (r *CodexAddModal) IsSuccessHandled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 425
	// line 19
	// line 425
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).HasCloseTimer
// Source: ui/codex/add_modal.go:429 (VA: 0x140a39020, Size: 224 bytes)
// Recovered signature: func() bool
func (r *CodexAddModal) HasCloseTimer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 429
	// line 63
	// line 430
	// line 63
	if 1 != nil {
		goto L_0052
	}
	// line 46
	// line 70
	// line 431
L_0052:
	// line 432
	return
	return
	// line 429
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).HasCloseTimer.deferwrap1
// Source: ui/codex/add_modal.go:431 (VA: 0x140a48ea0, Size: 64 bytes)
func _CodexAddModal_HasCloseTimer_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 431
	// line 65
	// line 194
	// line 195
	// line 198
	// line 431
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).GetCopiedContent
// Source: ui/codex/add_modal.go:436 (VA: 0x140a39100, Size: 192 bytes)
// Recovered signature: func() string
func (r *CodexAddModal) GetCopiedContent(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 436
	// line 437
	// line 30
	// line 31
	if r.copiedContent == nil {
		goto L_0045
	}
	if r.copiedContent == arg4 {
		goto L_0045
	}
	// line 35
	// line 37
	// line 38
	// line 437
	goto L_004b
L_0045:
L_004b:
	// line 438
	if r.copiedContent == nil {
		goto L_0077
	}
	// line 441
	if r.copiedContent != nil {
		goto L_0081
	}
	// line 437
	// line 441
	return
L_0077:
	// line 439
	return
L_0081:
	// line 441
	// line 436
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).applySnapshot
// Source: ui/codex/add_modal.go:445 (VA: 0x140a391c0, Size: 1248 bytes)
// Recovered signature: func(manager.AttemptSnapshot)
func (r *CodexAddModal) applySnapshot(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 445
	// line 446
	// line 19
	// line 446
	if r.isClosed != nil {
		goto L_0049
	}
	if r.sequence < nil {
		goto L_0052
	}
L_0049:
	// line 447
	return
L_0052:
	// line 446
	// line 449
	// line 450
	// line 46
	// line 446
	// line 63
	// line 46
	// line 70
	// line 198
	// line 451
	// line 452
	// line 65
	// line 194
	// line 195
	// line 198
	// line 453
	v1 := i18n.Current(-1, r.AuthURL, arg5)
	_ = v1
	// line 454
	v2 := r.RetryBtn.Hide(306, arg5)
	_ = v2
	// line 455
	// line 475
	// line 473
	// line 474
	// line 338
	goto L_01e7
L_01e7:
	v3 := fyne.Do(32, arg5)
	_ = v3
	// line 474
	goto L_04a6
	// line 455
	// line 475
	if v3 != 8 {
		goto L_0454
	}
	// line 476
	v4 := r.OpenBtn.Disable(r, arg5)
	_ = v4
	// line 477
	v5 := r.CopyBtn.Disable(r, arg5)
	_ = v5
	// line 478
	v6 := r.StatusLabel.SetText(arg5)
	_ = v6
	goto L_04a6
	// line 456
	if v6 != 9 {
		goto L_0325
	}
	// line 457
	v7 := r.StatusLabel.SetText(arg5)
	_ = v7
	goto L_04a6
	// line 463
	// line 464
	v8 := r.OpenBtn.Disable(r, arg5)
	_ = v8
	// line 465
	v9 := r.CopyBtn.Disable(r, arg5)
	_ = v9
	// line 466
	v10 := r.StatusLabel.SetText(arg5)
	_ = v10
	goto L_04a6
L_0325:
	// line 467
	if v10 != 11 {
		goto L_03d1
	}
	// line 468
	v11 := r.OpenBtn.Disable(r, arg5)
	_ = v11
	// line 469
	v12 := r.CopyBtn.Disable(r, arg5)
	_ = v12
	// line 470
	v13 := r.RetryBtn.Enable(r, arg5)
	_ = v13
	// line 471
	v14 := r.RetryBtn.Show(r, arg5)
	_ = v14
	// line 472
	v15 := r.StatusLabel.SetText(arg5)
	_ = v15
	goto L_04a6
L_03d1:
	// line 458
	if v15 != 15 {
		goto L_0454
	}
	// line 459
	v16 := r.OpenBtn.Enable(r, arg5)
	_ = v16
	// line 460
	v17 := r.CopyBtn.Enable(r, arg5)
	_ = v17
	// line 461
	// line 22
	// line 462
	v18 := r.StatusLabel.SetText(arg5)
	_ = v18
	goto L_04a6
L_0454:
	// line 480
	// line 481
	v19 := r.OpenBtn.Disable(r, arg5)
	_ = v19
	// line 482
	v20 := r.CopyBtn.Disable(r, arg5)
	_ = v20
	// line 483
	v21 := r.StatusLabel.SetText(arg5)
	_ = v21
L_04a6:
	// line 486
	return
	// line 445
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).ApplySnapshot
// Source: ui/codex/add_modal.go:489 (VA: 0x140a396a0, Size: 128 bytes)
// Recovered signature: func(manager.AttemptSnapshot)
func (r *CodexAddModal) ApplySnapshot(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 489
	// line 490
	v1 := r.applySnapshot(arg1, arg3, arg4, arg5)
	_ = v1
	// line 491
	return
	// line 489
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).handleRetrySave
// Source: ui/codex/add_modal.go:493 (VA: 0x140a39720, Size: 320 bytes)
// Recovered signature: func()
func (r *CodexAddModal) handleRetrySave(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 493
	// line 63
	// line 46
	// line 63
	// line 494
	// line 63
	// line 46
	// line 70
	// line 198
	// line 495
	// line 496
	if r.Attempt != nil {
		goto L_0063
	}
	// line 497
L_0063:
	// line 499
	// line 65
	// line 194
	// line 195
	if r.Attempt == nil {
		goto L_008f
	}
	// line 198
	// line 500
L_008f:
	if r.attempt == nil {
		goto L_010b
	}
	if r.Mgr == 0 {
		goto L_010b
	}
	// line 503
	v1 := r.RetryBtn.Disable(-1, arg2, arg3, r.attempt, arg5)
	_ = v1
	// line 504
	goto L_00f6
L_00f6:
	// line 505
	return
L_010b:
	// line 501
	return
	// line 493
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexAddModal).handleRetrySave.func1
// Source: ui/codex/add_modal.go:504 (VA: 0x140a49300, Size: 96 bytes)
func _CodexAddModal_handleRetrySave_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 504
	return
	goto L_0000
	return
}
