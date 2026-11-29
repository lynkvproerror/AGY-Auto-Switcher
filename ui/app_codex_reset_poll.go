// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/app_codex_reset_poll.go).
package ui

import (
	"as-auto-switcher/internal/engines/codex/telemetry"
	"context"
	fyne "fyne.io/fyne/v2"
	"strings"
	"sync"
	"time"
)

// Symbol: as-auto-switcher/ui.(*App).startCodexResetBalanceReads
// Source: ui/app_codex_reset_poll.go:13 (VA: 0x140a7e5c0, Size: 384 bytes)
func (r *App) startCodexResetBalanceReads(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 13
	// line 63
	// line 46
	// line 63
	// line 14
	// line 63
	// line 70
	// line 198
	// line 19
	// line 15
	// line 20
	v1 := arg2.Add(1, arg5)
	_ = v1
	// line 21
	// line 65
	// line 194
	// line 195
	// line 198
	// line 22
	goto L_011a
L_011a:
	// line 35
	return
	// line 16
	// line 65
	// line 194
	// line 195
	// line 198
	// line 17
	return
	// line 13
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).startCodexResetBalanceReads.func1
// Source: ui/app_codex_reset_poll.go:22 (VA: 0x140a9d020, Size: 384 bytes)
func _App_startCodexResetBalanceReads_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 22
	// line 23
	// line 22
	// line 23
	// line 24
	v1 := time.NewTicker(15000000000, arg3, arg4, arg5)
	_ = v1
	// line 25
	// line 27
	v2 := arg3.readCodexResetBalances(arg4, arg5)
	_ = v2
	// line 29
	// line 31
	// line 28
	// line 29
	// line 31
	// line 28
	// line 31
	// line 30
	return
	return
	// line 22
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).startCodexResetBalanceReads.func1.deferwrap1
// Source: ui/app_codex_reset_poll.go:23 (VA: 0x140a9d1e0, Size: 64 bytes)
func _App_startCodexResetBalanceReads_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 23
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 23
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).startCodexResetBalanceReads.func1.deferwrap2
// Source: ui/app_codex_reset_poll.go:25 (VA: 0x140a9d1a0, Size: 64 bytes)
func _App_startCodexResetBalanceReads_func1_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 25
	// line 54
	// line 60
	v1 := time.stopTimer(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 25
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).readCodexResetBalances
// Source: ui/app_codex_reset_poll.go:37 (VA: 0x140a7e740, Size: 736 bytes)
func (r *App) readCodexResetBalances(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 37
	// line 39
	// line 38
	// line 39
	if arg3 != nil {
		goto L_0086
	}
	// line 38
	// line 42
	// line 43
	// line 44
	goto L_00c0
L_0086:
	// line 40
	return
L_008f:
	// line 46
	// line 44
	// line 45
L_00c0:
	// line 44
	// line 45
	var recv1 any
	v1 := recv1.Add(16, 1, arg3, 4, arg5)
	_ = v1
	// line 46
	goto L_008f
	goto L_008f
	// line 68
	goto L_0180
L_0179:
L_0180:
	// line 69
	// line 68
	// line 69
	v2 := strings.EqualFold("off", 3)
	_ = v2
	if v2 == nil {
		goto L_01d2
	}
	// line 81
	// line 68
	// line 69
	goto L_0179
L_01d2:
	// line 73
	// line 74
	// line 72
	// line 73
	// line 74
	// line 72
	// line 73
	if arg2 != nil {
		goto L_026d
	}
	// line 81
	// line 68
	// line 73
	goto L_0179
L_026d:
	// line 75
	// line 76
	var recv3 any
	v3 := recv3.Wait(16, 1)
	_ = v3
	// line 77
	return
	// line 80
	// line 81
	var recv4 any
	v4 := recv4.Wait(16, 1)
	_ = v4
	// line 82
	return
	// line 37
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).readCodexResetBalances.func1
// Source: ui/app_codex_reset_poll.go:46 (VA: 0x140a9d220, Size: 480 bytes)
func _App_readCodexResetBalances_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 46
	// line 47
	// line 48
	goto L_0084
L_007f:
L_0084:
	// line 49
	// line 52
	v1 := context.WithTimeout(12000000000)
	_ = v1
	// line 53
	v2 := v1.RefreshCredits()
	_ = v2
	// line 54
	// line 53
	// line 55
	if v2 == nil {
		goto L_007f
	}
	// line 56
	goto L_0176
L_0176:
	v3 := fyne.Do(32)
	_ = v3
	goto L_007f
	// line 66
	return
	return
	// line 46
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).readCodexResetBalances.func1.deferwrap1
// Source: ui/app_codex_reset_poll.go:47 (VA: 0x140a9d480, Size: 64 bytes)
func _App_readCodexResetBalances_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 47
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 47
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).readCodexResetBalances.func1.1
// Source: ui/app_codex_reset_poll.go:56 (VA: 0x140a9d400, Size: 128 bytes)
func _App_readCodexResetBalances_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 56
	// line 57
	// line 19
	// line 57
	// line 58
	return
	// line 56
	// line 61
	v1 := arg3.Get(arg5)
	_ = v1
	// line 62
	v2 := v1.presentResetData(arg5)
	_ = v2
	// line 63
	return
	// line 56
	goto L_0000
	return
}
