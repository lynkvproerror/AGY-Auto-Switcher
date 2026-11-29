// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/sidebar.go).
package ui

import (
	"as-auto-switcher/internal/core/i18n"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

// SidebarContainer size=160 bytes
type SidebarContainer struct {
	widget.BaseWidget                     // +0x0
	antigravityItem   *sidebarItem        // +0x38
	codexItem         *sidebarItem        // +0x40
	divider           *canvas.Rectangle   // +0x48
	palette           shared.ThemePalette // +0x50
	container         *v2.Container       // +0x90
	activeTab         NavTab              // +0x98
}

// sidebarItem size=216 bytes
type sidebarItem struct {
	widget.BaseWidget                     // +0x0
	tabID             NavTab              // +0x38
	iconResource      v2.Resource         // +0x40
	label             string              // +0x50
	isActive          bool                // +0x60
	onSelected        func(NavTab)        // +0x68
	bg                *canvas.Rectangle   // +0x70
	activeBar         *canvas.Rectangle   // +0x78
	iconImg           *canvas.Image       // +0x80
	textLabel         *canvas.Text        // +0x88
	palette           shared.ThemePalette // +0x90
	isHovered         bool                // +0xd0
}

// Symbol: as-auto-switcher/ui.newSidebarItem
// Source: ui/sidebar.go:51 (VA: 0x140a858c0, Size: 480 bytes)
func newSidebarItem(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 51
	// line 26
	// line 52
	v1 := new(struct{})
	_ = v1
	// line 53
	// line 54
	// line 55
	// line 54
	goto L_009f
	// line 55
L_009f:
	// line 52
	// line 54
	// line 55
	// line 56
	// line 57
	// line 58
	// line 57
	// line 58
	// line 57
	// line 58
	// line 57
	// line 58
	// line 60
	v2 := v1.initCanvas(arg1, arg6, arg3, arg5)
	_ = v2
	// line 61
	// line 153
	// line 26
	// line 30
	// line 62
	return
	// line 51
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*sidebarItem).initCanvas
// Source: ui/sidebar.go:65 (VA: 0x140a85aa0, Size: 768 bytes)
// Recovered signature: func()
func (r *sidebarItem) initCanvas(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 65
	// line 82
	// line 66
	// line 94
	v1 := new(struct{})
	_ = v1
	// line 95
	goto L_0067
L_0067:
	// line 66
	r.bg = v1
	// line 67
	// line 69
	// line 94
	v2 := new(struct{})
	_ = v2
	// line 95
	// line 69
	// line 95
	goto L_00fa
	// line 69
	// line 95
	// line 69
L_00fa:
	// line 95
	// line 69
	r.activeBar = v2
	// line 70
	// line 71
	// line 53
	// line 73
	// line 282
	v3 := new(struct{})
	_ = v3
	// line 73
	// line 282
	goto L_017b
	// line 73
	// line 282
	// line 73
L_017b:
	// line 282
	// line 73
	r.iconImg = v3
	// line 74
	// line 77
	// line 75
	// line 53
	// line 77
	// line 83
	v4 := theme.TextSize(r.iconImg, arg3, arg4, arg5)
	_ = v4
	// line 80
	v5 := new(struct{})
	_ = v5
	// line 81
	// line 82
	// line 81
	goto L_0216
	// line 82
L_0216:
	// line 81
	// line 82
	// line 77
	goto L_0255
L_0255:
	r.textLabel = v5
	// line 78
	// line 79
	// line 81
	v6 := r.applyTheme(r.isActive, arg3, arg4, arg5)
	_ = v6
	// line 82
	return
	// line 65
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*sidebarItem).applyTheme
// Source: ui/sidebar.go:84 (VA: 0x140a85da0, Size: 960 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *sidebarItem) applyTheme(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 84
	// line 86
	// line 85
	// line 86
	// line 85
	// line 86
	if r.isActive != 0 {
		goto L_0276
	}
	// line 92
	if r.isHovered == 0 {
		goto L_0196
	}
	// line 94
	// line 95
	// line 96
	// line 97
	goto L_0365
L_0196:
	// line 100
	// line 101
	// line 102
	// line 103
	goto L_0365
L_0276:
	// line 88
	// line 89
	// line 90
	// line 91
L_0365:
	// line 105
	// line 76
	v1 := canvas.Refresh(r.bg, r, arg3, arg5)
	_ = v1
	// line 106
	// line 76
	v2 := canvas.Refresh(v1, r.activeBar, r, arg3, arg5)
	_ = v2
	// line 107
	// line 75
	v3 := canvas.Refresh(v2, r.textLabel, r, arg3, arg5)
	_ = v3
	// line 108
	return
	// line 84
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*sidebarItem).SetActive
// Source: ui/sidebar.go:110 (VA: 0x140a86160, Size: 160 bytes)
// Recovered signature: func(bool)
func (r *sidebarItem) SetActive(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 110
	// line 111
	r.isActive = arg1
	// line 112
	v1 := r.applyTheme(arg1, arg3, arg4, arg5)
	_ = v1
	// line 113
	return
	// line 110
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*sidebarItem).CreateRenderer
// Source: ui/sidebar.go:115 (VA: 0x140a86200, Size: 1888 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *sidebarItem) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 115
	// line 126
	// line 116
	// line 77
	// line 21
	// line 77
	// line 12
	goto L_0107
L_0107:
	// line 117
	// line 94
	v1 := new(struct{})
	_ = v1
	// line 95
	goto L_016f
L_016f:
	// line 94
	// line 95
	// line 117
	goto L_01b6
L_01b6:
	// line 77
	// line 21
	// line 77
	// line 12
	goto L_025c
L_025c:
	// line 119
	// line 77
	// line 21
	// line 77
	// line 12
	goto L_035c
L_035c:
	// line 122
	// line 52
	// line 12
	goto L_0426
L_0426:
	// line 118
	// line 119
	// line 120
	// line 121
	// line 122
	// line 119
	goto L_0496
	// line 120
	// line 121
	// line 122
L_0496:
	// line 118
	// line 119
	// line 120
	// line 121
	// line 122
	// line 87
	// line 12
	goto L_0511
L_0511:
	// line 124
	goto L_0557
L_0557:
	// line 103
	// line 12
	goto L_05c3
L_05c3:
	// line 125
	goto L_061c
L_061c:
	// line 113
	// line 12
	goto L_068f
L_068f:
	// line 204
	// line 20
	goto L_0706
L_0706:
	// line 126
	return
	// line 115
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*sidebarItem).MouseIn
// Source: ui/sidebar.go:129 (VA: 0x140a86960, Size: 192 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *sidebarItem) MouseIn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 129
	// line 130
	r.isHovered = 1
	// line 131
	if r.isActive != 0 {
		goto L_0087
	}
	// line 132
	v1 := r.applyTheme(arg1, arg3, arg4, arg5)
	_ = v1
L_0087:
	// line 134
	return
	// line 129
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*sidebarItem).MouseOut
// Source: ui/sidebar.go:136 (VA: 0x140a86a20, Size: 192 bytes)
// Recovered signature: func()
func (r *sidebarItem) MouseOut(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 136
	// line 137
	r.isHovered = 0
	// line 138
	if r.isActive != 0 {
		goto L_0087
	}
	// line 139
	v1 := r.applyTheme(arg1, arg3, arg4, arg5)
	_ = v1
L_0087:
	// line 141
	return
	// line 136
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*sidebarItem).MouseMoved
// Source: ui/sidebar.go:143 (VA: 0x140a86ae0, Size: 32 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *sidebarItem) MouseMoved(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 143
	return
}

// Symbol: as-auto-switcher/ui.(*sidebarItem).Cursor
// Source: ui/sidebar.go:146 (VA: 0x140a86b00, Size: 32 bytes)
// Recovered signature: func() desktop.Cursor
func (r *sidebarItem) Cursor(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 146
	return
}

// Symbol: as-auto-switcher/ui.(*sidebarItem).Tapped
// Source: ui/sidebar.go:149 (VA: 0x140a86b20, Size: 96 bytes)
// Recovered signature: func(*v2.PointEvent)
func (r *sidebarItem) Tapped(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 149
	// line 150
	if r.onSelected == nil {
		goto L_0022
	}
	// line 151
L_0022:
	// line 153
	return
	// line 149
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.newSidebarContainer
// Source: ui/sidebar.go:166 (VA: 0x140a86b80, Size: 1696 bytes)
func newSidebarContainer(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 166
	// line 26
	// line 167
	v1 := new(struct{})
	_ = v1
	// line 168
	// line 169
	// line 168
	// line 169
	// line 171
	v2 := i18n.Current(v1, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 180
	goto L_0126
L_0126:
	// line 176
	// line 177
	// line 174
	v3 := newSidebarItem("H", 1)
	_ = v3
	goto L_01ba
L_01ba:
	// line 188
	goto L_0215
L_0215:
	v4 := newSidebarItem(1, "H")
	_ = v4
	goto L_02ac
L_02ac:
	// line 197
	// line 94
	v5 := new(struct{})
	_ = v5
	// line 95
	// line 197
	// line 95
	goto L_0323
	// line 197
	// line 95
	// line 197
L_0323:
	// line 95
	// line 197
	// line 198
	// line 53
	// line 202
	// line 103
	// line 12
	goto L_03e3
L_03e3:
	// line 203
	// line 103
	// line 12
	goto L_0498
L_0498:
	// line 201
	// line 202
	// line 203
	// line 202
	goto L_04fc
	// line 203
L_04fc:
	// line 201
	// line 202
	// line 203
	// line 123
	// line 12
	goto L_0572
L_0572:
	// line 206
	// line 208
	goto L_05c1
L_05c1:
	// line 207
	// line 206
	v6 := container.NewBorder()
	_ = v6
	goto L_0633
L_0633:
	// line 211
	// line 153
	// line 26
	// line 30
	// line 212
	return
	// line 166
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.newSidebarContainer.func1
// Source: ui/sidebar.go:180 (VA: 0x140a9e4c0, Size: 96 bytes)
func _newSidebarContainer_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 180
	// line 181
	// line 182
	goto L_0031
	// line 180
	// line 184
	v1 := arg0.SwitchTab(arg3, arg4, arg5)
	_ = v1
L_0031:
	// line 186
	return
	// line 180
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.newSidebarContainer.func2
// Source: ui/sidebar.go:188 (VA: 0x140a9e460, Size: 96 bytes)
func _newSidebarContainer_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 188
	// line 189
	// line 190
	goto L_0031
	// line 188
	// line 192
	v1 := arg0.SwitchTab(arg3, arg4, arg5)
	_ = v1
L_0031:
	// line 194
	return
	// line 188
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*SidebarContainer).ApplyTheme
// Source: ui/sidebar.go:215 (VA: 0x140a87220, Size: 384 bytes)
// Recovered signature: func(shared.ThemePalette)
func (r *SidebarContainer) ApplyTheme(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 215
	// line 219
	// line 216
	// line 217
	// line 218
	// line 76
	v1 := canvas.Refresh(r.divider, r, arg3, arg5)
	_ = v1
	// line 219
	if r.antigravityItem == nil {
		goto L_0115
	}
	// line 220
	v2 := r.antigravityItem.applyTheme(arg3, arg5)
	_ = v2
	// line 222
L_0115:
	if r.codexItem == nil {
		goto L_0151
	}
	// line 223
	v3 := r.codexItem.applyTheme(arg3, arg5)
	_ = v3
L_0151:
	// line 225
	return
	// line 215
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*SidebarContainer).SwitchTab
// Source: ui/sidebar.go:228 (VA: 0x140a873a0, Size: 352 bytes)
// Recovered signature: func(NavTab)
func (r *SidebarContainer) SwitchTab(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 228
	// line 229
	if arg1 == 1 {
		goto L_0030
	}
	// line 230
	return
L_0030:
	// line 229
	// line 232
	r.activeTab = arg1
	// line 233
	// line 112
	// line 233
	// line 111
	// line 112
	v1 := r.antigravityItem.applyTheme(arg1, arg3, arg4, arg5)
	_ = v1
	// line 234
	// line 112
	// line 234
	// line 111
	// line 112
	v2 := r.codexItem.applyTheme(arg3, arg4, arg5)
	_ = v2
	// line 235
	return
	// line 228
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*SidebarContainer).CreateRenderer
// Source: ui/sidebar.go:237 (VA: 0x140a87500, Size: 224 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *SidebarContainer) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 237
	// line 238
	// line 204
	// line 20
	goto L_008c
L_008c:
	// line 238
	return
	// line 237
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*SidebarContainer).MinSize
// Source: ui/sidebar.go:241 (VA: 0x140a875e0, Size: 96 bytes)
// Recovered signature: func() v2.Size
func (r *SidebarContainer) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 241
	// line 243
	if r.container != nil {
		goto L_001f
	}
	goto L_0025
L_001f:
	// line 244
	v1 := r.container.MinSize(arg1, arg2, arg3, arg4, arg5)
	_ = v1
L_0025:
	// line 246
	return
	// line 241
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*SidebarContainer).AntigravityItem
// Source: ui/sidebar.go:251 (VA: 0x140a87640, Size: 32 bytes)
// Recovered signature: func() *sidebarItem
func (r *SidebarContainer) AntigravityItem(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 251
	return
}

// Symbol: as-auto-switcher/ui.(*SidebarContainer).ActiveTab
// Source: ui/sidebar.go:256 (VA: 0x140a87660, Size: 32 bytes)
// Recovered signature: func() NavTab
func (r *SidebarContainer) ActiveTab(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 256
	return
}
