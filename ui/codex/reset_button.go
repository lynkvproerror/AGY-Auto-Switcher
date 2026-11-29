// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/codex/reset_button.go).
package codex

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/internal/engines/codex/telemetry"
	"fmt"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"time"
)

// resetButtonRenderer size=8 bytes
type resetButtonRenderer struct {
	button *resetsTextButton // +0x0
}

// resetsTextButton size=192 bytes
type resetsTextButton struct {
	widget.BaseWidget                             // +0x0
	data              *telemetry.ResetCreditsData // +0x38
	onTapped          func()                      // +0x40
	busy              bool                        // +0x48
	accountReady      bool                        // +0x49
	hovered           bool                        // +0x4a
	palette           shared.ThemePalette         // +0x50
	bg                *canvas.Rectangle           // +0x90
	text              *canvas.Text                // +0x98
	tooltipText       string                      // +0xa0
	tooltip           *v2.Container               // +0xb0
	tooltipLabel      *canvas.Text                // +0xb8
}

// CodexView size=360 bytes
type CodexView struct {
	content           *v2.Container                                                       // +0x0
	LeftToolbar       *v2.Container                                                       // +0x8
	RightToolbar      *v2.Container                                                       // +0x10
	Toolbar           *v2.Container                                                       // +0x18
	Add               *widget.Button                                                      // +0x20
	Refresh           *widget.Button                                                      // +0x28
	RefreshList       *widget.Button                                                      // +0x30
	RefreshAllQuota   *widget.Button                                                      // +0x38
	Pin               *widget.Button                                                      // +0x40
	Title             *widget.Label                                                       // +0x48
	Description       *widget.Label                                                       // +0x50
	Background        *canvas.Rectangle                                                   // +0x58
	EmptyContainer    *v2.Container                                                       // +0x60
	ScrollContainer   *widget.Scroll                                                      // +0x68
	CardContainer     *v2.Container                                                       // +0x70
	BodyStack         *v2.Container                                                       // +0x78
	CurrentPalette    shared.ThemePalette                                                 // +0x80
	CurrentCards      []*manager.CodexCardView                                            // +0xc0
	CardWidgets       []*CodexCardWidget                                                  // +0xd8
	QuotaProvider     func(string) (float64, time.Time, float64, time.Time, string, bool) // +0xf0
	QuotaDataProvider func(string) *telemetry.CodexQuotaData                              // +0xf8
	refreshBusy       bool                                                                // +0x100
	cardRefreshBusy   map[string]bool                                                     // +0x108
	cardResetBusy     map[string]bool                                                     // +0x110
	OnConsumeReset    func(string)                                                        // +0x118
	OnAdd             func()                                                              // +0x120
	OnRefresh         func()                                                              // +0x128
	OnRefreshList     func()                                                              // +0x130
	OnRefreshAllQuota func()                                                              // +0x138
	OnSwitch          func(string)                                                        // +0x140
	OnReauth          func(string)                                                        // +0x148
	OnToggle          func(string)                                                        // +0x150
	OnDelete          func(string)                                                        // +0x158
	OnRefreshCard     func(string)                                                        // +0x160
}

// Symbol: as-auto-switcher/ui/codex.newResetsTextButton
// Source: ui/codex/reset_button.go:29 (VA: 0x140a42aa0, Size: 1312 bytes)
func newResetsTextButton(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 29
	// line 91
	// line 30
	v1 := new(struct{})
	_ = v1
	// line 31
	// line 94
	v2 := new(struct{})
	_ = v2
	// line 95
	// line 31
	// line 95
	goto L_0106
	// line 31
	// line 95
	// line 31
L_0106:
	// line 95
	// line 31
	// line 32
	// line 33
	// line 83
	v3 := theme.TextSize(arg1, v1, arg3, arg5)
	_ = v3
	// line 80
	v4 := new(struct{})
	_ = v4
	// line 81
	goto L_016f
L_016f:
	// line 82
	// line 33
	goto L_01ae
L_01ae:
	// line 34
	// line 35
	// line 36
	// line 37
	// line 94
	v5 := new(struct{})
	_ = v5
	// line 95
	goto L_0232
L_0232:
	// line 94
	// line 95
	// line 38
	// line 39
	// line 40
	// line 41
	// line 83
	v6 := theme.TextSize(arg3, arg5)
	_ = v6
	// line 80
	v7 := new(struct{})
	_ = v7
	// line 81
	goto L_02dc
L_02dc:
	// line 82
	// line 41
	goto L_030d
L_030d:
	// line 42
	// line 43
	// line 103
	// line 12
	goto L_03bb
L_03bb:
	// line 43
	goto L_040f
L_040f:
	// line 113
	// line 12
	// line 43
	// line 12
	goto L_049a
	// line 43
	// line 12
	// line 43
L_049a:
	// line 12
	// line 43
	// line 44
	// line 91
	// line 95
	// line 96
	v8 := fyne.repaint(64, 32, v1, arg3, arg5)
	_ = v8
	// line 153
	// line 45
	// line 153
	// line 26
	// line 30
	// line 46
	v9 := v1.Refresh(arg3, 64, arg5)
	_ = v9
	// line 47
	return
	// line 29
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*resetsTextButton).CreateRenderer
// Source: ui/codex/reset_button.go:49 (VA: 0x140a42fc0, Size: 128 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *resetsTextButton) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 49
	// line 50
	goto L_0046
L_0046:
	return
	// line 49
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*resetButtonRenderer).MinSize
// Source: ui/codex/reset_button.go:57 (VA: 0x140a43040, Size: 96 bytes)
// Recovered signature: func() v2.Size
func (r *resetButtonRenderer) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 57
	// line 58
	v1 := arg1.MinSize(r.button, arg3, arg4, arg5)
	_ = v1
	// line 113
	// line 58
	return
	// line 57
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*resetButtonRenderer).Objects
// Source: ui/codex/reset_button.go:60 (VA: 0x140a430a0, Size: 224 bytes)
// Recovered signature: func() []v2.CanvasObject
func (r *resetButtonRenderer) Objects(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 60
	// line 61
	// line 62
	return
	// line 60
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*resetButtonRenderer).Layout
// Source: ui/codex/reset_button.go:64 (VA: 0x140a43180, Size: 512 bytes)
// Recovered signature: func(v2.Size)
func (r *resetButtonRenderer) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 64
	// line 83
	// line 65
	// line 66
	// line 83
	// line 63
	// line 83
	// line 87
	// line 48
	// line 89
	v1 := canvas.Refresh(r, r.button, arg3, arg4, arg5)
	_ = v1
	// line 67
	// line 68
	// line 67
	// line 49
	// line 43
	// line 49
	// line 53
	// line 38
	// line 55
	v2 := canvas.repaint(v1, r.button, arg3, arg4, arg5)
	_ = v2
	// line 68
	// line 60
	// line 68
	// line 60
	// line 63
	// line 60
	// line 64
	// line 48
	// line 65
	v3 := canvas.Refresh(v2, r.button, arg3, arg4, arg5)
	_ = v3
	// line 69
	v4 := r.button.MinSize(arg3, arg4, arg5)
	_ = v4
	// line 70
	v5 := r.button.Resize(arg3, arg4, arg5)
	_ = v5
	// line 71
	// line 118
	// line 71
	// line 118
	// line 122
	// line 123
	v6 := fyne.repaint(r.button, arg3, arg4, arg5)
	_ = v6
	// line 72
	return
	// line 64
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*resetButtonRenderer).Refresh
// Source: ui/codex/reset_button.go:73 (VA: 0x140a43380, Size: 64 bytes)
// Recovered signature: func()
func (r *resetButtonRenderer) Refresh(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 73
	// line 35
	// line 73
	v1 := r.Layout(arg1, r.button, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*resetButtonRenderer).Destroy
// Source: ui/codex/reset_button.go:74 (VA: 0x140a433c0, Size: 32 bytes)
// Recovered signature: func()
func (r *resetButtonRenderer) Destroy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 74
	return
}

// Symbol: as-auto-switcher/ui/codex.(*resetsTextButton).enabled
// Source: ui/codex/reset_button.go:75 (VA: 0x140a433e0, Size: 192 bytes)
// Recovered signature: func() bool
func (r *resetsTextButton) enabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 75
	// line 78
	if r.busy == 0 {
		goto L_001c
	}
	goto L_0088
L_001c:
	goto L_0088
	goto L_0088
	v1 := time.Now(arg1, arg3, arg4, arg5)
	_ = v1
	v2 := v1.Selected(arg4, arg5)
	_ = v2
	goto L_0088
	goto L_0088
	goto L_0088
	goto L_0088
L_0088:
	return
	// line 75
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*resetsTextButton).set
// Source: ui/codex/reset_button.go:80 (VA: 0x140a434a0, Size: 288 bytes)
func (r *resetsTextButton) set(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 80
	// line 91
	// line 81
	v1 := arg1.Clone(arg2, arg3, arg4, arg5)
	_ = v1
	r.data = v1
	// line 82
	r.accountReady = arg2
	// line 83
	// line 84
	// line 85
	// line 84
	// line 85
	// line 91
	// line 95
	// line 96
	v2 := fyne.repaint(r.tooltip, r, arg2, arg3, arg4, arg5)
	_ = v2
	// line 86
	v3 := r.Refresh(arg2, arg3, arg4, arg5)
	_ = v3
	// line 87
	return
	// line 80
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*resetsTextButton).Refresh
// Source: ui/codex/reset_button.go:88 (VA: 0x140a435c0, Size: 1376 bytes)
// Recovered signature: func()
func (r *resetsTextButton) Refresh(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 88
	// line 92
	// line 89
	v1 := i18n.Current(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 91
	// line 89
	// line 91
	// line 89
	// line 92
	if r.data == nil {
		goto L_00f8
	}
	goto L_0104
	// line 93
	v2 := fmt.Sprintf("[Resets %d]", 11, 1, arg5)
	_ = v2
	// line 94
	// line 96
	// line 94
	goto L_0104
	// line 92
	goto L_0104
L_00f8:
L_0104:
	// line 96
	v3 := time.Now(10, 1, "[Resets ?]", arg5)
	_ = v3
	v4 := r.data.Fresh(v3, "[Resets ?]", arg5)
	_ = v4
	if v4 == nil {
		goto L_015c
	}
	// line 97
	goto L_016c
L_015c:
	// line 99
L_016c:
	v5 := r.enabled("[Resets ?]", arg5)
	_ = v5
	if v5 != nil {
		goto L_01a5
	}
	// line 105
	// line 99
	goto L_0240
L_01a5:
	// line 100
	// line 101
	v6 := time.Now("[Resets ?]", arg5)
	_ = v6
	v7 := r.data.Selected(v6, "[Resets ?]", arg5)
	_ = v7
	if v7 == nil {
		goto L_0230
	}
	goto L_0240
	// line 102
	s8 := " — " + 5 + arg7
	_ = s8
	goto L_0240
L_0230:
L_0240:
	// line 105
	if r.accountReady != 0 {
		goto L_025e
	}
	// line 106
L_025e:
	// line 108
	if r.data == nil {
		goto L_029d
	}
	// line 110
	goto L_02ad
	// line 112
	// line 108
	goto L_02ad
L_029d:
	// line 112
L_02ad:
	if r.busy == 0 {
		goto L_02cf
	}
	// line 114
L_02cf:
	// line 116
	// line 117
	// line 118
	// line 119
	v9 := r.enabled(r.text, "[Resets ?]")
	_ = v9
	if v9 == nil {
		goto L_0416
	}
	// line 120
	// line 121
	if r.hovered == 0 {
		goto L_041e
	}
	// line 122
	goto L_041e
L_0416:
	// line 125
L_041e:
	goto L_045d
L_045d:
	// line 126
	// line 127
	// line 128
	// line 75
	v10 := canvas.Refresh(r.tooltipLabel, r)
	_ = v10
	// line 129
	// line 75
	v11 := canvas.Refresh(v10, r.text, r)
	_ = v11
	// line 130
	// line 76
	v12 := canvas.Refresh(v11, r.bg, r)
	_ = v12
	// line 131
	v13 := r.Refresh()
	_ = v13
	// line 132
	return
	// line 88
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*resetsTextButton).Tapped
// Source: ui/codex/reset_button.go:133 (VA: 0x140a43b20, Size: 128 bytes)
// Recovered signature: func(*v2.PointEvent)
func (r *resetsTextButton) Tapped(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 133
	// line 134
	v1 := r.enabled(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_0045
	}
	// line 135
	// line 91
	// line 95
	// line 96
	v2 := fyne.repaint(r.tooltip, r, arg3, arg4, arg5)
	_ = v2
	// line 136
L_0045:
	// line 138
	return
	// line 133
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*resetsTextButton).Cursor
// Source: ui/codex/reset_button.go:139 (VA: 0x140a43ba0, Size: 96 bytes)
// Recovered signature: func() desktop.Cursor
func (r *resetsTextButton) Cursor(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 139
	// line 140
	v1 := r.enabled(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_002b
	}
	// line 141
	return
L_002b:
	// line 143
	return
	// line 139
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*resetsTextButton).MouseIn
// Source: ui/codex/reset_button.go:145 (VA: 0x140a43c00, Size: 96 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *resetsTextButton) MouseIn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 145
	// line 187
	// line 146
	r.hovered = 1
	// line 147
	v1 := r.Refresh(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 148
	// line 187
	// line 191
	// line 149
	return
	// line 145
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*resetsTextButton).MouseMoved
// Source: ui/codex/reset_button.go:150 (VA: 0x140a43c60, Size: 32 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *resetsTextButton) MouseMoved(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 150
	return
}

// Symbol: as-auto-switcher/ui/codex.(*resetsTextButton).MouseOut
// Source: ui/codex/reset_button.go:151 (VA: 0x140a43c80, Size: 96 bytes)
// Recovered signature: func()
func (r *resetsTextButton) MouseOut(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 151
	r.hovered = 0
	// line 91
	// line 95
	// line 96
	v1 := fyne.repaint(r.tooltip, arg1, arg3, arg4, arg5)
	_ = v1
	// line 151
	v2 := r.Refresh(r.tooltip, arg3, arg4, arg5)
	_ = v2
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexCardWidget).SetResetBusy
// Source: ui/codex/reset_button.go:153 (VA: 0x140a43ce0, Size: 256 bytes)
// Recovered signature: func(bool)
func (r *CodexCardWidget) SetResetBusy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 153
	// line 154
	r.resetBusy = arg1
	// line 155
	if r.ResetsBtn == nil {
		goto L_00c5
	}
	// line 157
	if r.QuotaData == nil {
		goto L_0037
	}
	// line 158
	goto L_0039
L_0037:
L_0039:
	// line 160
	goto L_005d
L_005d:
	v1 := r.ResetsBtn.set(arg1)
	_ = v1
L_00c5:
	// line 162
	return
	// line 153
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*CodexView).SetCardResetBusy
// Source: ui/codex/reset_button.go:163 (VA: 0x140a43de0, Size: 384 bytes)
// Recovered signature: func(string, bool)
func (r *CodexView) SetCardResetBusy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 163
	// line 164
	if r.cardResetBusy != 0 {
		goto L_006e
	}
	// line 165
	goto L_005d
L_005d:
	r.cardResetBusy = r
	// line 167
L_006e:
	v1 := normalizeResetEmail(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 168
	goto L_00d9
L_00c2:
	// line 170
	// line 168
L_00d9:
	// line 169
	v2 := normalizeResetEmail(r.CardWidgets, arg5)
	_ = v2
	v3 := normalizeResetEmail(arg1, arg2, r.CardWidgets, arg5)
	_ = v3
	if v2 == nil {
		goto L_00c2
	}
	// line 170
	v4 := r.CardWidgets.SetResetBusy(arg5)
	_ = v4
	goto L_00c2
	// line 173
	return
	// line 163
	goto L_0000
	return
}
