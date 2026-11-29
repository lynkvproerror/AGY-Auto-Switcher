// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/model/switch.go).
package model

// SwitchError size=104 bytes
type SwitchError struct {
	Scope       string               // +0x0
	Code        string               // +0x10
	Stage       string               // +0x20
	TargetEmail string               // +0x30
	Cause       error                // +0x40
	Rejections  []CandidateRejection // +0x50
}

// Symbol: as-auto-switcher/internal/engines/codex/model.(*SwitchError).Error
// Source: internal/engines/codex/model/switch.go:140 (VA: 0x140635ee0, Size: 512 bytes)
// Recovered signature: func() string
func (r *SwitchError) Error(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 140
	// line 141
	if r.Cause == nil {
		goto L_012f
	}
	// line 142
	s1 := 7 + 7 + r.Stage + arg5 + arg6 + arg7
	_ = s1
	return
L_012f:
	// line 144
	s2 := 6 + 6 + arg5 + arg6 + arg7
	_ = s2
	return
	// line 140
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/model.(*SwitchError).Unwrap
// Source: internal/engines/codex/model/switch.go:146 (VA: 0x1406360e0, Size: 32 bytes)
// Recovered signature: func() error
func (r *SwitchError) Unwrap(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 146
	return
}
