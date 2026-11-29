// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/model/coordination.go).
package model

// Coordinator size=32 bytes
type Coordinator struct {
	sync.Mutex              // +0x0
	AttemptID        string // +0x8
	RecoveryRequired bool   // +0x18
}

// Symbol: as-auto-switcher/internal/engines/codex/model.(*Coordinator).Check
// Source: internal/engines/codex/model/coordination.go:19 (VA: 0x140635e40, Size: 160 bytes)
// Recovered signature: func(string) error
func (r *Coordinator) Check(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 19
	// line 20
	if r.RecoveryRequired != 0 {
		goto L_0062
	}
	// line 23
	if arg2 == nil {
		goto L_0031
	}
	goto L_0040
L_0031:
L_0040:
	// line 24
	return
	// line 26
	return
L_0062:
	// line 21
	return
	// line 19
	goto L_0000
	return
}
