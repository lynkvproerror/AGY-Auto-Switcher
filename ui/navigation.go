// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/navigation.go).
package ui

import (
	"as-auto-switcher/ui/shared"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// Symbol: as-auto-switcher/ui.setVisible
// Source: ui/navigation.go:5 (VA: 0x140a81700, Size: 96 bytes)
func setVisible(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 5
	// line 6
	if arg0 == nil {
		goto L_002b
	}
	// line 9
	if arg1 == nil {
		goto L_0020
	}
	// line 10
	v1 := arg0.Show(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	goto L_0025
L_0020:
	// line 12
	v2 := v1.Hide(arg2, arg3, arg4, arg5)
	_ = v2
L_0025:
	// line 14
	return
L_002b:
	// line 7
	return
	// line 5
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SwitchTab
// Source: ui/navigation.go:18 (VA: 0x140a81760, Size: 416 bytes)
func (r *App) SwitchTab(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 18
	// line 19
	if arg1 != 1 {
		goto L_016b
	}
	// line 1107
	// line 22
	// line 23
	// line 256
	// line 1107
	// line 1108
	v1 := arg3.HideFor(arg5)
	_ = v1
	// line 24
	v2 := arg1.SwitchTab(arg3, arg5)
	_ = v2
	// line 25
	// line 26
	// line 28
	// line 29
	if arg1 != 1 {
		goto L_0108
	}
	// line 30
	// line 91
	// line 95
	// line 96
	v3 := fyne.repaint(arg1, arg3, arg5)
	_ = v3
	// line 31
	// line 38
	// line 31
	// line 187
	// line 191
	// line 31
	goto L_0139
L_0108:
	// line 33
	// line 91
	// line 95
	// line 96
	v4 := fyne.repaint(arg1, arg3, arg5)
	_ = v4
	// line 34
	// line 38
	// line 34
	// line 187
	// line 191
L_0139:
	// line 37
	v5 := r.renderFooter(arg1, arg3, arg5)
	_ = v5
	// line 38
	if arg1 == nil {
		goto L_0165
	}
	if arg1 != nil {
		goto L_0165
	}
	// line 39
	// line 21
	v6 := r.requestSessionSyncWithCapture(arg5)
	_ = v6
L_0165:
	// line 41
	return
L_016b:
	// line 20
	return
	// line 18
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).renderFooter
// Source: ui/navigation.go:45 (VA: 0x140a81900, Size: 448 bytes)
func (r *App) renderFooter(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 45
	// line 46
	// line 256
	// line 46
	goto L_002d
L_002d:
	// line 47
	goto L_0045
L_0045:
	// line 46
	// line 47
	// line 46
	// line 48
	if 0 == nil {
		goto L_0055
	}
	goto L_005a
L_0055:
L_005a:
	// line 46
	// line 48
	v1 := setVisible(arg3, arg4, arg5)
	_ = v1
	// line 46
	// line 49
	if 0 == nil {
		goto L_007a
	}
	goto L_0084
L_007a:
L_0084:
	v2 := setVisible(r, arg3, arg4, arg5)
	_ = v2
	// line 46
	// line 50
	if 0 == nil {
		goto L_00b0
	}
	goto L_00b2
L_00b0:
L_00b2:
	v3 := setVisible(r, arg3, arg4, arg5)
	_ = v3
	// line 46
	// line 51
	if 0 == nil {
		goto L_00da
	}
	goto L_00dc
L_00da:
L_00dc:
	v4 := setVisible(arg3, arg4, arg5)
	_ = v4
	// line 52
	v5 := setVisible(r, arg3, arg4, arg5)
	_ = v5
	// line 53
	// line 47
	// line 54
	if 0 == nil {
		goto L_013d
	}
	// line 91
	// line 95
	// line 96
	v6 := fyne.repaint(arg3, arg4, arg5)
	_ = v6
	// line 60
	// line 47
	// line 55
	goto L_014e
L_013d:
	// line 187
	// line 191
	// line 57
	goto L_014e
	// line 47
L_014e:
	// line 60
	// line 47
	// line 61
	if 0 == nil {
		goto L_0177
	}
	// line 91
	// line 95
	// line 96
	v7 := fyne.repaint(arg3, arg4, arg5)
	_ = v7
	// line 67
	// line 62
	goto L_0182
L_0177:
	// line 64
	// line 187
	// line 191
L_0182:
	// line 67
	v8 := r.refreshFooterLayout(arg3, arg4, arg5)
	_ = v8
	// line 68
	return
	// line 45
	goto L_0000
	return
}
