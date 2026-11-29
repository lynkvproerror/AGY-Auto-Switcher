// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/antigravity/add_modal.go).
package antigravity

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/internal/engines/antigravity/manager"
	"as-auto-switcher/ui/shared"
	"fmt"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"strings"
	"sync"
)

// DiscoveredModelInfo size=88 bytes
type DiscoveredModelInfo struct {
	ModelID  string // +0x0
	Label    string // +0x10
	Token    string // +0x20
	Line1    string // +0x30
	Line2    string // +0x40
	Disabled bool   // +0x50
}

// AntigravityView size=272 bytes
type AntigravityView struct {
	content              *v2.Container            // +0x0
	accountListContainer *v2.Container            // +0x8
	scrollContainer      *widget.Scroll           // +0x10
	cards                []*AccountCardWidget     // +0x18
	discoveredModels     []DiscoveredModelInfo    // +0x30
	addBtn               *widget.Button           // +0x48
	refreshBtn           *widget.Button           // +0x50
	quotaRefreshAllBtn   *widget.Button           // +0x58
	alwaysOnTopBtn       *widget.Button           // +0x60
	currentPalette       shared.ThemePalette      // +0x68
	currentOverview      *manager.AccountOverview // +0xa8
	isClosed             atomic.Bool              // +0xb0
	mu                   sync.RWMutex             // +0xb4
	onAdd                func()                   // +0xd0
	onRefresh            func()                   // +0xd8
	onRefreshAllQuota    func()                   // +0xe0
	onPin                func()                   // +0xe8
	onSwitch             func(string)             // +0xf0
	onToggle             func(string)             // +0xf8
	onDelete             func(string)             // +0x100
	onRefreshSingle      func(string)             // +0x108
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).BuildAddAccountModalContent
// Source: ui/antigravity/add_modal.go:21 (VA: 0x140a214e0, Size: 2752 bytes)
// Recovered signature: func(v2.Window, *manager.AccountManager, string, bool, func(bool, bool), func(string)) (*v2.Container, *widget.Button, *v2.Container, func())
func (r *AntigravityView) BuildAddAccountModalContent(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 21
	// line 20
	// line 21
	// line 29
	v1 := new(struct{})
	_ = v1
	v2 := i18n.Current(v1, 1, arg3, arg4, arg5)
	_ = v2
	// line 30
	v3 := shared.GetThemePalette(arg4, arg5, 306, v1)
	_ = v3
	// line 31
	// line 123
	// line 12
	// line 33
	goto L_01cc
L_01cc:
	// line 34
	// line 103
	// line 12
	goto L_0277
L_0277:
	// line 54
	// line 700
	// line 704
	v4 := new(struct{})
	_ = v4
	// line 705
	// line 706
	goto L_02c7
L_02c7:
	// line 708
	// line 19
	// line 126
	// line 20
	// line 24
	// line 704
	// line 35
	// line 577
	// line 37
	v5 := new(struct{})
	_ = v5
	goto L_0394
L_0394:
	// line 1251
	v6 := theme.safeIconLookup("viewRefresh", 11, 8, arg2, arg1)
	_ = v6
	// line 162
	goto L_0580
L_0580:
	// line 85
	v7 := new(struct{})
	_ = v7
	// line 86
	// line 87
	// line 88
	// line 86
	goto L_05ff
	// line 87
	// line 88
L_05ff:
	// line 86
	// line 87
	// line 88
	// line 91
	// line 153
	// line 26
	// line 30
	// line 162
	goto L_066c
L_066c:
	// line 182
	// line 64
	v8 := new(struct{})
	_ = v8
	// line 65
	goto L_06e9
L_06e9:
	// line 64
	// line 65
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 183
	// line 12
	goto L_07a6
L_07a6:
	goto L_0812
L_0812:
	// line 180
	v9 := container.NewBorder(r, v8)
	_ = v9
	// line 26
	// line 27
	// line 153
	// line 26
	// line 30
	// line 187
	goto L_08f0
L_08f0:
	// line 123
	// line 12
	goto L_0970
L_0970:
	// line 186
	// line 189
	goto L_09bf
L_09bf:
	// line 186
	v10 := container.NewBorder(16, 64)
	_ = v10
	// line 192
	// line 193
	return
	// line 21
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).BuildAddAccountModalContent.func1
// Source: ui/antigravity/add_modal.go:37 (VA: 0x140a32ac0, Size: 6720 bytes)
func _AntigravityView_BuildAddAccountModalContent_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 37
	// line 39
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0128
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR()
	_ = v1
	// line 40
	// line 82
	// line 37
	// line 82
	// line 67
	// line 49
	// line 56
	// line 82
	// line 61
	// line 37
L_0128:
	// line 40
	// line 41
	goto L_1895
	// line 47
L_016b:
	// line 94
	// line 120
	if -1 >= nil {
		goto L_01f6
	}
	// line 47
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1)
	_ = v2
	// line 82
	// line 37
	// line 82
	// line 67
	// line 49
	// line 56
	// line 52
	// line 61
	// line 37
L_01f6:
	// line 49
	// line 52
	var recv3 any
	v3 := recv3.GetCandidateAccounts()
	_ = v3
	// line 53
	if 0 != nil {
		goto L_0253
	}
	// line 56
	// line 59
	goto L_0292
L_0253:
	// line 54
	return
	// line 50
	return
L_0265:
	// line 59
	// line 159
	// line 59
L_0292:
	// line 60
	v4 := strings.TrimSpace()
	_ = v4
	v5 := strings.ToLower(v4)
	_ = v5
	// line 61
	goto L_0265
	// line 62
	if 0 < nil {
		goto L_0364
	}
	goto L_03b1
L_0364:
	// line 59
	// line 62
	if v3 != nil {
		goto L_0390
	}
	goto L_03b1
L_0390:
L_03b1:
	goto L_0414
L_0414:
	goto L_0265
	// line 66
	// line 73
	if 0 >= nil {
		goto L_0458
	}
	// line 159
	// line 73
L_0458:
	// line 37
	// line 73
	goto L_060b
	// line 67
	// line 64
	v6 := new(struct{})
	_ = v6
	// line 65
	goto L_04f0
L_04f0:
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 68
	v7 := v6.Add()
	_ = v7
	// line 69
	v8 := v6.Refresh()
	_ = v8
	// line 70
	return
L_0581:
	// line 156
	v9 := container.NewBorder()
	_ = v9
	// line 157
	v10 := v9.Add()
	_ = v10
	// line 73
	// line 112
	// line 159
	// line 125
L_060b:
	// line 73
	// line 37
	// line 76
	// line 77
	v11 := shared.MaskEmail()
	_ = v11
	// line 79
	// line 49
	// line 64
	v12 := new(struct{})
	_ = v12
	// line 65
	goto L_06d0
L_06d0:
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 64
	// line 80
	// line 879
	v13 := theme.safeIconLookup("delete", 6)
	_ = v13
	// line 82
	v14 := new(struct{})
	_ = v14
	goto L_07ba
L_07ba:
	goto L_0875
L_0875:
	// line 85
	v15 := new(struct{})
	_ = v15
	// line 87
	// line 88
	// line 87
	goto L_08de
	// line 88
L_08de:
	// line 87
	// line 88
	// line 91
	// line 153
	// line 26
	// line 30
	// line 85
	// line 89
	// line 90
	// line 12
	goto L_0962
L_0962:
	goto L_09d0
L_09d0:
	// line 92
	// line 73
	// line 94
	// line 73
	// line 102
	// line 73
	// line 110
	// line 112
	// line 83
	v16 := theme.TextSize(v14)
	_ = v16
	// line 80
	v17 := new(struct{})
	_ = v17
	// line 81
	// line 82
	// line 81
	goto L_0ac7
	// line 82
L_0ac7:
	// line 80
	// line 81
	// line 82
	// line 113
	// line 114
	// line 116
	goto L_0b4a
L_0b4a:
	// line 52
	// line 12
	goto L_0bb7
L_0bb7:
	// line 116
	goto L_0c1c
L_0c1c:
	// line 87
	// line 12
	// line 116
	// line 12
	goto L_0cab
	// line 116
	// line 12
	// line 116
L_0cab:
	// line 12
	// line 116
	goto L_181f
	// line 120
	// line 83
	v18 := theme.TextSize(32)
	_ = v18
	// line 80
	v19 := new(struct{})
	_ = v19
	// line 81
	// line 82
	// line 81
	goto L_0d53
	// line 82
L_0d53:
	// line 80
	// line 81
	// line 82
	// line 121
	// line 122
	// line 124
	// line 938
	v20 := theme.safeIconLookup("contentAdd", 10, 1, 32)
	_ = v20
	// line 125
	v21 := new(struct{})
	_ = v21
	goto L_0e3f
L_0e3f:
	// line 85
	v22 := new(struct{})
	_ = v22
	// line 86
	// line 87
	// line 88
	// line 86
	goto L_0ffc
	// line 87
	// line 88
L_0ffc:
	// line 86
	// line 87
	// line 88
	// line 91
	// line 153
	// line 26
	// line 30
	// line 125
	goto L_1063
L_1063:
	// line 152
	// line 153
	goto L_10b2
L_10b2:
	// line 52
	// line 12
	goto L_111f
L_111f:
	// line 153
	// line 12
	goto L_1181
L_1181:
	goto L_11f0
L_11f0:
	// line 153
	goto L_1268
L_1268:
	// line 87
	// line 12
	// line 153
	// line 12
	goto L_12ff
	// line 153
	// line 12
	// line 153
L_12ff:
	// line 12
	// line 153
	goto L_181f
	// line 104
	// line 83
	v23 := theme.TextSize(48, 64)
	_ = v23
	// line 80
	v24 := new(struct{})
	_ = v24
	// line 81
	// line 82
	// line 81
	goto L_13a7
	// line 82
L_13a7:
	// line 80
	// line 81
	// line 82
	// line 105
	// line 106
	// line 108
	goto L_142a
L_142a:
	// line 52
	// line 12
	goto L_1497
L_1497:
	// line 108
	goto L_14fc
L_14fc:
	// line 87
	// line 12
	// line 108
	// line 12
	goto L_158b
	// line 108
	// line 12
	// line 108
L_158b:
	// line 12
	// line 108
	goto L_181f
	// line 96
	// line 83
	v25 := theme.TextSize(32, 64)
	_ = v25
	// line 80
	v26 := new(struct{})
	_ = v26
	// line 81
	// line 82
	// line 81
	goto L_1633
	// line 82
L_1633:
	// line 80
	// line 81
	// line 82
	// line 97
	// line 98
	// line 100
	goto L_16b6
L_16b6:
	// line 52
	// line 12
	goto L_1723
L_1723:
	// line 100
	goto L_1786
L_1786:
	// line 87
	// line 12
	// line 100
	// line 12
	goto L_1818
	// line 100
	// line 12
	// line 100
L_1818:
	// line 12
	// line 100
L_181f:
	// line 156
	goto L_0581
	goto L_0581
	// line 159
	var recv27 any
	v27 := recv27.Refresh(1, 32, 64)
	_ = v27
	// line 160
	return
L_187b:
	// line 41
	// line 82
L_1895:
	// line 41
	// line 43
	// line 42
	// line 82
	// line 42
	goto L_18ce
	// line 82
L_18ce:
	// line 42
	// line 43
	if 64 >= nil {
		goto L_19a6
	}
	// line 41
	// line 43
	// line 41
	// line 43
	// line 41
	// line 43
	goto L_19a6
	// line 37
	// line 41
	// line 49
	// line 56
	// line 41
	// line 43
	// line 94
	// line 43
L_19a6:
	// line 82
	// line 43
	goto L_187b
	// line 82
	// line 61
	// line 47
	// line 67
	// line 37
	// line 41
	goto L_016b
	// line 37
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).BuildAddAccountModalContent.func1.1
// Source: ui/antigravity/add_modal.go:82 (VA: 0x140a34d00, Size: 448 bytes)
func _AntigravityView_BuildAddAccountModalContent_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 82
	// line 83
	goto L_013f
L_013f:
	var recv1 any
	v1 := recv1.ShowDeleteCandidateConfirm(48)
	_ = v1
	// line 88
	return
	// line 82
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).BuildAddAccountModalContent.func1.1.1
// Source: ui/antigravity/add_modal.go:83 (VA: 0x140a34ec0, Size: 128 bytes)
func _AntigravityView_BuildAddAccountModalContent_func1_1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 83
	// line 84
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg3, arg4, arg5)
	_ = v2
	// line 85
	// line 86
	// line 87
	return
	// line 83
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).BuildAddAccountModalContent.func1.2
// Source: ui/antigravity/add_modal.go:125 (VA: 0x140a34500, Size: 576 bytes)
func _AntigravityView_BuildAddAccountModalContent_func1_2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 125
	// line 126
	// line 125
	// line 126
	v1 := arg1.Disable(arg3, arg4, arg5)
	_ = v1
	// line 127
	v2 := new(struct{})
	_ = v2
	goto L_00cd
L_00cd:
	// line 125
	// line 127
	// line 125
	// line 127
	// line 151
	return
	// line 125
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).BuildAddAccountModalContent.func1.2.1
// Source: ui/antigravity/add_modal.go:127 (VA: 0x140a34740, Size: 480 bytes)
func _AntigravityView_BuildAddAccountModalContent_func1_2_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 127
	// line 128
	v1 := arg3.AddDiscoveredAccount(arg5)
	_ = v1
	// line 129
	v2 := new(struct{})
	_ = v2
	goto L_00a4
L_00a4:
	// line 127
	// line 129
	// line 127
	// line 129
	v3 := fyne.Do(v2, arg5)
	_ = v3
	// line 150
	return
	// line 127
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).BuildAddAccountModalContent.func1.2.1.1
// Source: ui/antigravity/add_modal.go:129 (VA: 0x140a34920, Size: 992 bytes)
func _AntigravityView_BuildAddAccountModalContent_func1_2_1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 129
	// line 130
	// line 19
	// line 130
	// line 133
	// line 129
	// line 134
	var recv1 any
	v1 := recv1.Enable()
	_ = v1
	// line 135
	// line 136
	v2 := i18n.Current(v1)
	_ = v2
	// line 133
	// line 136
	goto L_00ce
L_00ce:
	v3 := fmt.Sprintf(306, 1)
	_ = v3
	// line 138
	return
	// line 129
	// line 140
	var recv4 any
	v4 := recv4.Hide(306, 1)
	_ = v4
	// line 141
	v5 := i18n.Current(v4, 306, 1)
	_ = v5
	// line 83
	v6 := theme.TextSize(306, 1)
	_ = v6
	// line 80
	v7 := new(struct{})
	_ = v7
	// line 81
	// line 82
	// line 81
	goto L_01f6
	// line 82
L_01f6:
	// line 80
	// line 81
	// line 82
	// line 142
	// line 143
	// line 144
	goto L_0279
L_0279:
	// line 52
	// line 12
	goto L_02e6
L_02e6:
	// line 144
	goto L_0349
L_0349:
	// line 145
	var recv8 any
	v8 := recv8.Refresh(1)
	_ = v8
	// line 146
	if 1 == nil {
		goto L_03ae
	}
	// line 147
L_03ae:
	// line 149
	return
	// line 131
	return
	// line 129
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).BuildAddAccountModalContent.func2
// Source: ui/antigravity/add_modal.go:162 (VA: 0x140a327e0, Size: 320 bytes)
func _AntigravityView_BuildAddAccountModalContent_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 162
	// line 163
	// line 162
	// line 163
	v1 := arg1.Disable(arg3, arg4, arg5)
	_ = v1
	// line 164
	// line 195
	// line 197
	v2 := arg3.Refresh(arg5)
	_ = v2
	// line 165
	goto L_0104
L_0104:
	// line 178
	return
	// line 162
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).BuildAddAccountModalContent.func2.1
// Source: ui/antigravity/add_modal.go:165 (VA: 0x140a32920, Size: 224 bytes)
func _AntigravityView_BuildAddAccountModalContent_func2_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 165
	// line 166
	// line 167
	v1 := arg1.ScanChromeAccounts(arg2)
	_ = v1
	// line 169
	goto L_00ac
L_00ac:
	v2 := fyne.Do(40)
	_ = v2
	// line 177
	return
	// line 165
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).BuildAddAccountModalContent.func2.1.1
// Source: ui/antigravity/add_modal.go:169 (VA: 0x140a32a00, Size: 192 bytes)
func _AntigravityView_BuildAddAccountModalContent_func2_1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 169
	// line 170
	// line 19
	// line 170
	// line 169
	// line 173
	// line 174
	// line 195
	// line 197
	v1 := arg3.Refresh(arg5)
	_ = v1
	// line 175
	v2 := arg3.Enable(arg5)
	_ = v2
	// line 176
	return
	// line 171
	return
	// line 169
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).ShowAddAccountModalWithReload
// Source: ui/antigravity/add_modal.go:198 (VA: 0x140a21fa0, Size: 384 bytes)
// Recovered signature: func(v2.Window, *manager.AccountManager, string, bool, func(bool, bool), func(string)) (dialog.Dialog, func())
func (r *AntigravityView) ShowAddAccountModalWithReload(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 198
	// line 206
	if arg1 == nil {
		goto L_0107
	}
	if arg3 == nil {
		goto L_0107
	}
	// line 210
	v1 := r.BuildAddAccountModalContent(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 212
	v2 := i18n.Current(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 213
	v3 := dialog.NewCustom(arg4, v1)
	_ = v3
	// line 214
	v4 := arg4.Resize(v1)
	_ = v4
	// line 215
	v5 := arg4.Show(v1)
	_ = v5
	// line 216
	return
L_0107:
	// line 207
	return
	// line 198
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).ShowAddAccountModal
// Source: ui/antigravity/add_modal.go:220 (VA: 0x140a22120, Size: 160 bytes)
// Recovered signature: func(v2.Window, *manager.AccountManager, string, bool, func(bool, bool), func(string))
func (r *AntigravityView) ShowAddAccountModal(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 220
	// line 228
	v1 := r.ShowAddAccountModalWithReload(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 229
	return
	// line 220
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).ShowDeleteCandidateConfirm
// Source: ui/antigravity/add_modal.go:232 (VA: 0x140a221c0, Size: 960 bytes)
// Recovered signature: func(v2.Window, *manager.AccountManager, bool, manager.CandidateAccountItem, func(), func(bool, bool), func(string)) *dialog.ConfirmDialog
func (r *AntigravityView) ShowDeleteCandidateConfirm(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 232
	// line 241
	if arg1 == nil {
		goto L_0358
	}
	// line 246
	// line 250
	// line 246
	goto L_00ab
	// line 247
	v1 := shared.MaskEmail(arg2, arg3, arg5)
	_ = v1
	// line 250
L_00ab:
	v2 := i18n.Current(v1, arg2, arg3, arg5)
	_ = v2
	// line 251
	// line 250
	// line 252
	v3 := fmt.Sprintf(1, arg5)
	_ = v3
	// line 232
	// line 254
	// line 255
	v4 := fmt.Sprintf(1, arg5)
	_ = v4
	// line 258
	// line 261
	goto L_029d
	// line 241
	// line 261
L_029d:
	// line 258
	v5 := dialog.NewConfirm(v4, 72, arg1)
	_ = v5
	// line 35
	// line 293
	// line 35
	// line 294
	v6 := v5.SetConfirmText(72, arg1)
	_ = v6
	// line 295
	var recv7 any
	v7 := recv7.SetDismissText(72, arg1)
	_ = v7
	// line 296
	var recv8 any
	v8 := recv8.Show(72, arg1)
	_ = v8
	// line 297
	return
L_0358:
	// line 242
	return
	// line 232
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).ShowDeleteCandidateConfirm.func1
// Source: ui/antigravity/add_modal.go:261 (VA: 0x140a34f40, Size: 352 bytes)
func _AntigravityView_ShowDeleteCandidateConfirm_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 261
	// line 262
	if arg0 == nil {
		goto L_012f
	}
	// line 261
	// line 265
	goto L_010c
L_010c:
	// line 290
	return
L_012f:
	// line 263
	return
	// line 261
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).ShowDeleteCandidateConfirm.func1.1
// Source: ui/antigravity/add_modal.go:265 (VA: 0x140a350a0, Size: 384 bytes)
func _AntigravityView_ShowDeleteCandidateConfirm_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 265
	// line 266
	// line 265
	// line 266
	// line 265
	// line 267
	var recv1 any
	v1 := recv1.DeleteDiscoveredAccount()
	_ = v1
	if v1 == nil {
		goto L_00ec
	}
	// line 268
	goto L_00cc
L_00cc:
	v2 := fyne.Do(40, v1)
	_ = v2
	// line 275
	return
L_00ec:
	// line 278
	goto L_0148
L_0148:
	v3 := fyne.Do(32)
	_ = v3
	// line 289
	return
	// line 265
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).ShowDeleteCandidateConfirm.func1.1.1
// Source: ui/antigravity/add_modal.go:268 (VA: 0x140a352a0, Size: 256 bytes)
func _AntigravityView_ShowDeleteCandidateConfirm_func1_1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 268
	// line 269
	// line 19
	// line 269
	// line 270
	// line 268
	// line 271
	v1 := i18n.Current(arg3, arg4, arg5)
	_ = v1
	goto L_00a0
L_00a0:
	v2 := fmt.Sprintf(306, 1, arg5)
	_ = v2
	// line 274
	return
	// line 268
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).ShowDeleteCandidateConfirm.func1.1.2
// Source: ui/antigravity/add_modal.go:278 (VA: 0x140a35220, Size: 128 bytes)
func _AntigravityView_ShowDeleteCandidateConfirm_func1_1_2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 278
	// line 279
	// line 19
	// line 279
	// line 282
	// line 278
	// line 283
	// line 285
	// line 286
	// line 288
	return
	// line 280
	return
	// line 278
	goto L_0000
	return
}
