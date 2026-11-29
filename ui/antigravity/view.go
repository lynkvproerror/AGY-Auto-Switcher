// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/antigravity/view.go).
package antigravity

import (
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/internal/widget"
	"sync"
)

// Symbol: as-auto-switcher/ui/antigravity.NewAntigravityView
// Source: ui/antigravity/view.go:45 (VA: 0x140a31980, Size: 1184 bytes)
func NewAntigravityView(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 45
	// line 20
	// line 50
	v1 := new(struct{})
	_ = v1
	// line 51
	// line 52
	// line 53
	// line 54
	// line 55
	// line 51
	// line 52
	// line 53
	// line 54
	// line 55
	// line 56
	// line 57
	// line 58
	// line 59
	// line 51
	// line 56
	// line 57
	// line 58
	// line 59
	// line 51
	// line 52
	// line 51
	// line 52
	// line 53
	// line 54
	// line 55
	// line 56
	// line 57
	// line 58
	// line 59
	// line 62
	goto L_0244
L_0244:
	// line 63
	// line 103
	// line 12
	goto L_02ed
L_02ed:
	// line 54
	// line 700
	// line 704
	v2 := new(struct{})
	_ = v2
	// line 705
	// line 706
	goto L_0336
L_0336:
	// line 708
	// line 19
	// line 126
	// line 20
	// line 24
	// line 63
	goto L_038c
L_038c:
	// line 64
	v3 := container.NewBorder()
	_ = v3
	goto L_0420
L_0420:
	// line 66
	return
	// line 45
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).Content
// Source: ui/antigravity/view.go:71 (VA: 0x140a31e20, Size: 32 bytes)
// Recovered signature: func() *v2.Container
func (r *AntigravityView) Content(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 71
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).Cards
// Source: ui/antigravity/view.go:75 (VA: 0x140a31e40, Size: 352 bytes)
// Recovered signature: func() []*AccountCardWidget
func (r *AntigravityView) Cards(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 75
	// line 76
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0063
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 77
L_0063:
	// line 78
	goto L_00c6
L_00c6:
	return
	return
	// line 75
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).Cards.deferwrap1
// Source: ui/antigravity/view.go:77 (VA: 0x140a35500, Size: 64 bytes)
func _AntigravityView_Cards_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 77
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).SetCards
// Source: ui/antigravity/view.go:82 (VA: 0x140a31fa0, Size: 352 bytes)
// Recovered signature: func([]*AccountCardWidget)
func (r *AntigravityView) SetCards(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 82
	// line 85
	// line 82
	// line 83
	// line 84
	// line 83
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 84
	// line 85
	if arg2 != nil {
		goto L_007f
	}
	goto L_009a
L_007f:
L_009a:
	goto L_0102
L_0102:
	r.cards = 0
	// line 86
	return
	return
	// line 82
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).SetCards.deferwrap1
// Source: ui/antigravity/view.go:84 (VA: 0x140a35540, Size: 64 bytes)
func _AntigravityView_SetCards_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 84
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).SetOverview
// Source: ui/antigravity/view.go:89 (VA: 0x140a32100, Size: 224 bytes)
// Recovered signature: func(*manager.AccountOverview)
func (r *AntigravityView) SetOverview(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 89
	// line 93
	// line 89
	// line 90
	// line 91
	// line 90
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 91
	// line 92
	goto L_0091
L_0091:
	r.currentOverview = arg1
	// line 93
	return
	return
	// line 89
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).SetOverview.deferwrap1
// Source: ui/antigravity/view.go:91 (VA: 0x140a35580, Size: 64 bytes)
func _AntigravityView_SetOverview_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 91
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).Close
// Source: ui/antigravity/view.go:97 (VA: 0x140a321e0, Size: 32 bytes)
// Recovered signature: func()
func (r *AntigravityView) Close(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 97
	// line 98
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).RenderCards
// Source: ui/antigravity/view.go:101 (VA: 0x140a32200, Size: 256 bytes)
// Recovered signature: func(*manager.AccountOverview, shared.ThemePalette)
func (r *AntigravityView) RenderCards(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 101
	// line 106
	// line 102
	// line 105
	// line 102
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 104
	// line 103
	// line 104
	// line 103
	// line 104
	// line 103
	r.currentOverview = arg1
	// line 104
	// line 105
	v2 := r.Unlock(arg2, arg3, arg1, arg5)
	_ = v2
	// line 106
	return
	// line 101
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).ApplyTheme
// Source: ui/antigravity/view.go:109 (VA: 0x140a32300, Size: 192 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *AntigravityView) ApplyTheme(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 109
	// line 113
	// line 110
	// line 112
	// line 110
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 111
	// line 112
	v2 := r.Unlock(arg2, arg3, arg4, arg5)
	_ = v2
	// line 113
	return
	// line 109
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).SetLanguage
// Source: ui/antigravity/view.go:118 (VA: 0x140a323c0, Size: 32 bytes)
// Recovered signature: func(any)
func (r *AntigravityView) SetLanguage(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 118
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).UpdateCardHeight
// Source: ui/antigravity/view.go:121 (VA: 0x140a323e0, Size: 64 bytes)
// Recovered signature: func(int)
func (r *AntigravityView) UpdateCardHeight(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 121
	// line 122
	v1 := r.UpdateCardHeightWithWarning(arg1, arg3, arg4, arg5)
	_ = v1
	// line 123
	return
	// line 121
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).UpdateCardHeightWithWarning
// Source: ui/antigravity/view.go:127 (VA: 0x140a32420, Size: 256 bytes)
// Recovered signature: func(int, bool)
func (r *AntigravityView) UpdateCardHeightWithWarning(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 127
	// line 128
	if r == nil {
		goto L_00b5
	}
	if r.accountListContainer == nil {
		goto L_00b5
	}
	// line 131
	// line 134
	// line 128
	// line 135
	if arg2 == nil {
		goto L_005d
	}
	// line 136
L_005d:
	// line 138
	goto L_0075
L_0075:
	// line 139
	// line 128
	// line 140
	// line 141
	v1 := r.accountListContainer.Refresh(arg1, arg3, arg5)
	_ = v1
	// line 142
	if r.scrollContainer == nil {
		goto L_00af
	}
	// line 143
	v2 := r.scrollContainer.Refresh(r, arg3, arg5)
	_ = v2
L_00af:
	// line 147
	return
L_00b5:
	// line 129
	return
	// line 127
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).SetDiscoveredModels
// Source: ui/antigravity/view.go:150 (VA: 0x140a32520, Size: 352 bytes)
// Recovered signature: func([]DiscoveredModelInfo)
func (r *AntigravityView) SetDiscoveredModels(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 150
	// line 153
	// line 150
	// line 151
	// line 152
	// line 151
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 152
	// line 153
	if arg2 != nil {
		goto L_007f
	}
	goto L_009a
L_007f:
L_009a:
	goto L_0102
L_0102:
	r.discoveredModels = 0
	// line 154
	return
	return
	// line 150
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).SetDiscoveredModels.deferwrap1
// Source: ui/antigravity/view.go:152 (VA: 0x140a355c0, Size: 64 bytes)
func _AntigravityView_SetDiscoveredModels_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 152
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).DiscoveredModels
// Source: ui/antigravity/view.go:157 (VA: 0x140a32680, Size: 352 bytes)
// Recovered signature: func() []DiscoveredModelInfo
func (r *AntigravityView) DiscoveredModels(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 157
	// line 158
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0063
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 159
L_0063:
	// line 160
	goto L_00c6
L_00c6:
	return
	return
	// line 157
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*AntigravityView).DiscoveredModels.deferwrap1
// Source: ui/antigravity/view.go:159 (VA: 0x140a35600, Size: 64 bytes)
func _AntigravityView_DiscoveredModels_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 159
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 159
	return
	goto L_0000
	return
}
