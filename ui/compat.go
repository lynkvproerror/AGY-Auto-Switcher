// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/compat.go).
package ui

import (
	"as-auto-switcher/ui/codex"
)

// codexView size=32 bytes
type codexView struct {
	*codex.CodexView                // +0x0
	content          *v2.Container  // +0x8
	pin              *widget.Button // +0x10
	description      *widget.Label  // +0x18
}

// Symbol: as-auto-switcher/ui.newCodexView
// Source: ui/compat.go:90 (VA: 0x140a81100, Size: 288 bytes)
func newCodexView(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 90
	// line 91
	v1 := codex.NewCodexView(arg0)
	_ = v1
	// line 155
	// line 92
	// line 93
	// line 94
	// line 93
	goto L_00b9
	// line 94
L_00b9:
	// line 93
	// line 94
	// line 95
	// line 96
	// line 92
	return
	// line 90
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*codexView).SetCallbacks
// Source: ui/compat.go:118 (VA: 0x140a81220, Size: 128 bytes)
// Recovered signature: func(codex.CodexCallbacks)
func (r *codexView) SetCallbacks(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 118
	// line 119
	if r == nil {
		goto L_0065
	}
	if r.CodexView == nil {
		goto L_0065
	}
	// line 120
	v1 := r.CodexView.SetCallbacks(arg1, arg3, arg4, arg5)
	_ = v1
L_0065:
	// line 122
	return
	// line 118
	goto L_0000
	return
}
