// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/app_codex_switch.go).
package ui

import (
	"as-auto-switcher/internal/core/i18n"
	"fmt"
	fyne "fyne.io/fyne/v2"
	"sync"
	"sync/atomic"
)

// Symbol: as-auto-switcher/ui.(*App).handleCodexSwitch
// Source: ui/app_codex_switch.go:12 (VA: 0x140a7ea20, Size: 384 bytes)
func (r *App) handleCodexSwitch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 12
	// line 13
	// line 19
	// line 13
	// line 16
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 17
	// line 72
	// line 19
	// line 17
	goto L_0064
L_0064:
	if 0 == nil {
		goto L_0073
	}
	// line 18
	v2 := r.Unlock(arg3, arg4, arg5)
	_ = v2
	// line 19
	return
L_0073:
	// line 21
	// line 22
	// line 21
	// line 28
	// line 21
	// line 26
	// line 27
	v3 := v2.Unlock(arg3, arg4, arg5)
	_ = v3
	// line 28
	var recv4 any
	v4 := recv4.Add(1, arg3, arg4, arg5)
	_ = v4
	// line 29
	goto L_0117
L_0117:
	// line 52
	return
	// line 23
	var recv5 any
	v5 := recv5.Unlock(48, arg1, arg2, arg3, arg4, arg5)
	_ = v5
	// line 24
	return
	// line 14
	return
	// line 12
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexSwitch.func1
// Source: ui/app_codex_switch.go:29 (VA: 0x140a9d4c0, Size: 800 bytes)
func _App_handleCodexSwitch_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 29
	// line 30
	// line 29
	// line 30
	// line 31
	// line 32
	// line 33
	// line 19
	// line 33
	// line 34
	v1 := arg1.RefreshCodexCards()
	_ = v1
	// line 51
	// line 36
	v2 := new(struct{})
	_ = v2
	goto L_01fc
L_01fc:
	v3 := fyne.Do(v2, arg1)
	_ = v3
	// line 51
	return
	return
	// line 29
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexSwitch.func1.deferwrap1
// Source: ui/app_codex_switch.go:30 (VA: 0x140a9da00, Size: 64 bytes)
func _App_handleCodexSwitch_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 30
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 30
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexSwitch.func1.1
// Source: ui/app_codex_switch.go:31 (VA: 0x140a9d9c0, Size: 64 bytes)
func _App_handleCodexSwitch_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 31
	v1 := arg1.Lock(arg2, arg3, arg4, arg5)
	_ = v1
	v2 := arg2.Unlock(arg3, arg4, arg5)
	_ = v2
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexSwitch.func1.2
// Source: ui/app_codex_switch.go:36 (VA: 0x140a9d7e0, Size: 480 bytes)
func _App_handleCodexSwitch_func1_2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 36
	// line 37
	// line 19
	// line 37
	// line 40
	// line 36
	// line 41
	// line 42
	v1 := i18n.Current(arg3, arg5)
	_ = v1
	v2 := fmt.Sprintf(1, arg5)
	_ = v2
	// line 43
	var recv3 any
	v3 := recv3.IsMaskAccounts(1, arg5)
	_ = v3
	if v3 != nil {
		goto L_011b
	}
	// line 46
	// line 43
	goto L_0137
L_011b:
	// line 44
L_0137:
	// line 46
	v4 := v2.showStatusBar(1, arg5)
	_ = v4
	// line 47
	return
	// line 36
	// line 49
	v5 := v4.presentCodexSwitchResult(1, arg5)
	_ = v5
	// line 50
	return
	// line 38
	return
	// line 36
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).presentCodexSwitchResult
// Source: ui/app_codex_switch.go:55 (VA: 0x140a7eba0, Size: 1248 bytes)
func (r *App) presentCodexSwitchResult(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 55
	// line 56
	goto L_0043
L_0043:
	// line 57
	v1 := i18n.Current(r, arg1, 1, arg3, arg4, arg5)
	_ = v1
	// line 58
	// line 59
	v2 := r.IsMaskAccounts(306, arg3, arg5)
	_ = v2
	if v2 != nil {
		goto L_00ac
	}
	// line 62
	// line 59
	goto L_00c8
L_00ac:
	// line 60
L_00c8:
	// line 62
	v3 := fmt.Sprintf(4, arg5)
	_ = v3
	// line 63
	// line 64
	v4 := fmt.Sprintf(1, arg5)
	_ = v4
	// line 66
	goto L_0221
L_021a:
L_0221:
	// line 67
	// line 66
	// line 67
	// line 66
	// line 68
	s5 := ": " + 2 + arg7
	_ = s5
	v6 := fmt.Sprintf(2)
	_ = v6
	s7 := v4 + ". " + 2 + v6 + arg7
	_ = s7
	// line 66
	// line 68
	goto L_021a
	// line 67
	goto L_021a
	// line 71
	// line 72
	v8 := fmt.Sprintf(1, v6)
	_ = v8
	s9 := v4 + ". " + 2 + v8 + arg7
	_ = s9
	// line 74
	v10 := r.IsMaskAccounts(v4, ". ", 2, v8)
	_ = v10
	if v10 != nil {
		goto L_0462
	}
	// line 77
	// line 74
	goto L_047e
L_0462:
	// line 75
L_047e:
	// line 77
	v11 := r.showStatusBar(s9, v4, ". ", 2, v8)
	_ = v11
	// line 78
	// line 79
	v12 := r.autoHideStatusBar(-294967296, v4, ". ", 2, v8)
	_ = v12
	// line 81
	return
	// line 55
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexSwitchProgress.func1
// Source: ui/app_codex_switch.go:83 (VA: 0x140a9f000, Size: 1152 bytes)
func _App_handleCodexSwitchProgress_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 83
	// line 84
	v1 := arg1.Load(arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0461
	}
	// line 87
	v2 := i18n.Current(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 88
	// line 89
	v3 := arg3.IsMaskAccounts(arg5)
	_ = v3
	if v3 != nil {
		goto L_00a9
	}
	// line 92
	// line 89
	goto L_00c5
L_00a9:
	// line 90
L_00c5:
	// line 93
	// line 103
	// line 101
	// line 102
	v4 := fmt.Sprintf(4, arg5)
	_ = v4
	// line 108
	// line 106
	// line 107
	// line 102
	goto L_0413
	// line 93
	// line 103
	if 4 != 8 {
		goto L_0407
	}
	// line 99
	// line 100
	// line 106
	// line 107
	// line 100
	goto L_0413
	// line 104
	v5 := fmt.Sprintf(4, arg5)
	_ = v5
	// line 108
	// line 106
	// line 107
	// line 104
	goto L_0413
	// line 97
	if 4 != 9 {
		goto L_03c9
	}
	// line 98
	v6 := fmt.Sprintf(1, arg5)
	_ = v6
	// line 108
	// line 106
	// line 107
	// line 98
	goto L_0413
L_03c9:
	// line 94
	if 1 != 10 {
		goto L_0407
	}
	// line 95
	// line 96
	goto L_0413
L_0407:
	// line 107
L_0413:
	// line 106
	if 0 == nil {
		goto L_0458
	}
	// line 107
	var recv7 any
	v7 := recv7.showStatusBar(1, 7598807758542761827, arg5)
	_ = v7
	// line 108
	// line 109
	var recv8 any
	v8 := recv8.autoHideStatusBar(-294967296, 1, 7234303221339941222, arg5)
	_ = v8
L_0458:
	// line 112
	return
L_0461:
	// line 85
	return
	// line 83
	goto L_0000
	return
}
