// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/tray/tray.go).
package tray

import (
	"strings"
	"sync"
)

type trayWinCmdKind uint8

type Controller interface {
	Close()     // sig: ()
	Hide()      // sig: ()
	SetLabels() // sig: (Labels)
	Show()      // sig: () error
	Visible()   // sig: () bool
}

// trayWinCmd size=16 bytes
type trayWinCmd struct {
	kind  trayWinCmdKind // +0x0
	reply chan error     // +0x8
}

// unavailableTrayController size=72 bytes
type unavailableTrayController struct {
	mu     sync.RWMutex // +0x0
	labels Labels       // +0x18
}

// winPoint size=8 bytes
type winPoint struct {
	X int32 // +0x0
	Y int32 // +0x4
}

// Labels size=48 bytes
type Labels struct {
	Tooltip   string // +0x0
	OpenLabel string // +0x10
	ExitLabel string // +0x20
}

// winMsg size=48 bytes
type winMsg struct {
	Hwnd    windows.Handle // +0x0
	Message uint32         // +0x8
	WParam  uintptr        // +0x10
	LParam  uintptr        // +0x18
	Time    uint32         // +0x20
	Pt      winPoint       // +0x24
}

// Config size=112 bytes
type Config struct {
	Tooltip   string  // +0x0
	OpenLabel string  // +0x10
	ExitLabel string  // +0x20
	IconICO   []uint8 // +0x30
	IconPNG   []uint8 // +0x48
	OnRestore func()  // +0x60
	OnExit    func()  // +0x68
}

// icoEntry size=32 bytes
type icoEntry struct {
	Width      int    // +0x0
	Height     int    // +0x8
	ColorCount uint8  // +0x10
	Reserved   uint8  // +0x11
	Planes     uint16 // +0x12
	BitCount   uint16 // +0x14
	Size       uint32 // +0x18
	Offset     uint32 // +0x1c
}

// wndClassExW size=80 bytes
type wndClassExW struct {
	Size       uint32         // +0x0
	Style      uint32         // +0x4
	WndProc    uintptr        // +0x8
	ClsExtra   int32          // +0x10
	WndExtra   int32          // +0x14
	Instance   windows.Handle // +0x18
	Icon       windows.Handle // +0x20
	Cursor     windows.Handle // +0x28
	Background windows.Handle // +0x30
	MenuName   *uint16        // +0x38
	ClassName  *uint16        // +0x40
	IconSm     windows.Handle // +0x48
}

// notifyIconDataW size=976 bytes
type notifyIconDataW struct {
	Size            uint32         // +0x0
	Wnd             windows.Handle // +0x8
	ID              uint32         // +0x10
	Flags           uint32         // +0x14
	CallbackMessage uint32         // +0x18
	Icon            windows.Handle // +0x20
	Tip             [128]uint16    // +0x28
	State           uint32         // +0x128
	StateMask       uint32         // +0x12c
	Info            [256]uint16    // +0x130
	TimeoutVersion  uint32         // +0x330
	InfoTitle       [64]uint16     // +0x334
	InfoFlags       uint32         // +0x3b4
	GuidItem        windows.GUID   // +0x3b8
	BalloonIcon     windows.Handle // +0x3c8
}

// Symbol: as-auto-switcher/internal/platform/tray.New
// Source: internal/platform/tray/tray.go:57 (VA: 0x140a18d60, Size: 768 bytes)
func New(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 57
	// line 58
	v1 := normalizeConfig(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 59
	// line 62
	// line 94
	// line 95
	// line 96
	// line 97
	// line 94
	v2 := normalizeLabels()
	_ = v2
	// line 62
	return
	// line 60
	return
	// line 57
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.normalizeLabels
// Source: internal/platform/tray/tray.go:65 (VA: 0x140a19060, Size: 384 bytes)
func normalizeLabels(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 65
	// line 66
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 67
	// line 68
	// line 70
	v2 := strings.TrimSpace(arg2, arg3, "AS Auto Switcher", arg4, arg5)
	_ = v2
	// line 71
	// line 72
	// line 74
	v3 := strings.TrimSpace(arg4, arg5, "Open Auto Switcher tool", arg3)
	_ = v3
	// line 75
	// line 76
	// line 78
	return
	// line 65
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.normalizeConfig
// Source: internal/platform/tray/tray.go:81 (VA: 0x140a191e0, Size: 448 bytes)
func normalizeConfig(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 81
	// line 82
	// line 83
	// line 84
	// line 85
	// line 82
	v1 := normalizeLabels()
	_ = v1
	// line 87
	// line 82
	// line 87
	// line 88
	// line 89
	// line 90
	return
	// line 81
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*unavailableTrayController).Show
// Source: internal/platform/tray/tray.go:107 (VA: 0x140a193a0, Size: 32 bytes)
// Recovered signature: func() error
func (r *unavailableTrayController) Show(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 107
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*unavailableTrayController).Hide
// Source: internal/platform/tray/tray.go:110 (VA: 0x140a193c0, Size: 32 bytes)
// Recovered signature: func()
func (r *unavailableTrayController) Hide(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 110
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*unavailableTrayController).SetLabels
// Source: internal/platform/tray/tray.go:112 (VA: 0x140a193e0, Size: 352 bytes)
// Recovered signature: func(Labels)
func (r *unavailableTrayController) SetLabels(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 112
	// line 116
	// line 112
	// line 113
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 114
	v2 := normalizeLabels(arg1, arg2, arg3, arg4, arg5, arg6)
	_ = v2
	// line 115
	// line 114
	// line 115
	v3 := r.Unlock(arg3, arg4, arg5, arg6)
	_ = v3
	// line 116
	return
	// line 112
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*unavailableTrayController).Visible
// Source: internal/platform/tray/tray.go:119 (VA: 0x140a19540, Size: 32 bytes)
// Recovered signature: func() bool
func (r *unavailableTrayController) Visible(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 119
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.(*unavailableTrayController).Close
// Source: internal/platform/tray/tray.go:122 (VA: 0x140a19560, Size: 32 bytes)
// Recovered signature: func()
func (r *unavailableTrayController) Close(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 122
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.parseICODirectory
// Source: internal/platform/tray/tray.go:140 (VA: 0x140a19580, Size: 960 bytes)
func parseICODirectory(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 140
	// line 141
	if arg1 < 6 {
		goto L_0101
	}
	// line 144
	// line 145
	// line 146
	// line 71
	// line 147
	// line 71
	// line 147
	// line 71
	// line 147
	// line 150
	// line 151
	if arg1 < nil {
		goto L_00c6
	}
	// line 71
	// line 141
	// line 150
	// line 141
	// line 155
	// line 156
	// line 71
	// line 156
	goto L_014b
L_00c6:
	// line 152
	return
	// line 148
	return
L_0101:
	// line 142
	return
L_011e:
	// line 177
	// line 156
L_014b:
	// line 157
	// line 158
	// line 162
	// line 159
	// line 162
	// line 159
	// line 162
	// line 166
	// line 163
	// line 166
	// line 163
	// line 167
	// line 166
	// line 167
	// line 168
	if arg2 < nil {
		goto L_035e
	}
	// line 156
	// line 168
	// line 156
	// line 169
	// line 71
	// line 169
	if arg2 < nil {
		goto L_0354
	}
	// line 156
	// line 170
	// line 71
	// line 170
	if arg2 < nil {
		goto L_034a
	}
	// line 71
	// line 171
	// line 92
	// line 171
	if arg2 < nil {
		goto L_033e
	}
	// line 92
	// line 173
	// line 177
	// line 185
	// line 178
	// line 179
	// line 180
	// line 182
	// line 183
	// line 184
	// line 185
	// line 177
	if 0 < nil {
		goto L_02c9
	}
	goto L_011e
L_02c9:
	// line 185
	// line 158
	// line 168
	// line 173
	// line 177
	goto L_011e
	// line 174
	return
	// line 188
	return
	// line 171
L_033e:
	// line 170
L_034a:
	// line 169
L_0354:
	// line 168
L_035e:
	// line 167
	// line 166
	// line 162
	// line 158
	// line 140
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.buildGroupIconDir
// Source: internal/platform/tray/tray.go:194 (VA: 0x140a19940, Size: 544 bytes)
func buildGroupIconDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 194
	// line 196
	if arg1 == nil {
		goto L_0074
	}
	if arg1 > 65535 {
		goto L_0074
	}
	// line 199
	// line 200
	// line 77
	// line 201
	// line 77
	// line 202
	// line 77
	// line 203
	goto L_008e
L_0074:
	// line 197
	return
	// line 216
	// line 77
	// line 203
L_008e:
	if arg1 <= 0 {
		goto L_0190
	}
	// line 206
	// line 203
	// line 204
	// line 205
	// line 204
	// line 206
	if arg8 >= arg2 {
		goto L_01d9
	}
	// line 208
	// line 209
	if arg8 >= arg2 {
		goto L_01d4
	}
	// line 211
	// line 212
	// line 213
	// line 214
	// line 77
	// line 214
	// line 215
	// line 77
	// line 215
	// line 216
	// line 98
	// line 216
	goto L_019c
L_0190:
	// line 218
	return
L_019c:
	// line 216
	// line 215
	// line 214
	// line 213
	// line 212
	// line 211
L_01d4:
	// line 209
L_01d9:
	// line 206
	// line 194
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/tray.selectBestICOEntry
// Source: internal/platform/tray/tray.go:223 (VA: 0x140a19b60, Size: 480 bytes)
func selectBestICOEntry(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 223
	// line 224
	if arg1 == nil {
		goto L_00b2
	}
	// line 233
	// line 246
	// line 227
	// line 230
	// line 246
	// line 230
	// line 233
	// line 247
	// line 248
	goto L_0075
	// line 246
L_0075:
	// line 250
	// line 251
	// line 252
	goto L_0099
	// line 250
	// line 234
L_0099:
	// line 235
	// line 254
	// line 235
	goto L_00e2
L_00b2:
	// line 225
	return
L_00ce:
	// line 235
	// line 250
	// line 235
	// line 246
L_00e2:
	// line 235
	if 0 <= nil {
		goto L_0195
	}
	// line 246
	// line 247
	// line 248
	goto L_0126
	// line 246
	// line 250
L_0126:
	// line 251
	// line 252
	goto L_014b
	// line 250
	// line 236
L_014b:
	// line 254
	// line 237
	if arg3 > 0 {
		goto L_0167
	}
	if arg3 != 0 {
		goto L_018d
	}
L_0167:
	// line 238
	// line 239
	goto L_00ce
	// line 237
	goto L_00ce
L_018d:
	goto L_00ce
L_0195:
	// line 242
	return
}
