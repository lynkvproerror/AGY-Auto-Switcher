// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/automation/switch_gate.go).
package automation

import (
	"as-auto-switcher/internal/platform/lock"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"strings"
)

// SwitchGate size=24 bytes
type SwitchGate struct {
	mutexName string        // +0x0
	inProcSem chan struct{} // +0x10
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.NewSwitchGate
// Source: internal/engines/codex/automation/switch_gate.go:27 (VA: 0x140a07380, Size: 224 bytes)
func NewSwitchGate(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 27
	// line 29
	if arg1 != nil {
		goto L_0022
	}
	goto L_0031
L_0022:
	// line 30
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
L_0031:
	// line 32
	// line 33
	v2 := GetDefaultSwitchGateName(v1, arg3, arg4, arg5)
	_ = v2
	// line 37
	// line 35
	// line 36
	// line 37
	// line 36
	goto L_00a5
	// line 37
L_00a5:
	// line 36
	// line 37
	// line 35
	return
	// line 27
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*SwitchGate).MutexName
// Source: internal/engines/codex/automation/switch_gate.go:43 (VA: 0x140a07460, Size: 32 bytes)
// Recovered signature: func() string
func (r *SwitchGate) MutexName(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 43
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*SwitchGate).IsBusy
// Source: internal/engines/codex/automation/switch_gate.go:47 (VA: 0x140a07480, Size: 96 bytes)
// Recovered signature: func() bool
func (r *SwitchGate) IsBusy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 47
	// line 48
	if r == nil {
		goto L_002f
	}
	if r.inProcSem != nil {
		goto L_0022
	}
	goto L_0031
L_0022:
	goto L_0031
L_002f:
L_0031:
	return
	// line 47
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.GetDefaultSwitchGateName
// Source: internal/engines/codex/automation/switch_gate.go:52 (VA: 0x140a074e0, Size: 384 bytes)
func GetDefaultSwitchGateName(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 52
	// line 53
	v1 := os.Getenv("USERNAME", 8, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 54
	// line 55
	v3 := os.Getenv("USER", 4, arg2, arg3, arg4, arg5)
	_ = v3
	v4 := strings.TrimSpace(v3, arg2, arg3, arg4, arg5)
	_ = v4
	// line 57
	// line 58
	v5 := os.Getenv("USERPROFILE", 11, arg2, arg3, arg4, arg5)
	_ = v5
	v6 := strings.TrimSpace(v5, arg2, arg3, arg4, arg5)
	_ = v6
	// line 60
	// line 61
	v7 := os.Getenv("HOME", 4, arg2, arg3, arg4, arg5)
	_ = v7
	v8 := strings.TrimSpace(v7, arg2, arg3, arg4, arg5)
	_ = v8
	// line 63
	// line 66
	v9 := strings.ToLower(v8, 11, arg3, arg4, arg5)
	_ = v9
	v10 := sha256.Sum256(v9, arg3, arg4, arg5)
	_ = v10
	v11 := fmt.Sprintf("%x", 2, 1, arg5)
	_ = v11
	// line 63
	// line 67
	v12 := fmt.Sprintf("Global\\AS_Codex_Switch_Gate_%s", 30, 1, arg5)
	_ = v12
	return
	// line 66
	// line 52
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*SwitchGate).Execute
// Source: internal/engines/codex/automation/switch_gate.go:71 (VA: 0x140a07660, Size: 672 bytes)
// Recovered signature: func(context.Context, func(bool) error) error
func (r *SwitchGate) Execute(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 71
	// line 72
	if arg3 == nil {
		goto L_01fc
	}
	// line 75
	if arg1 != nil {
		goto L_0064
	}
L_0064:
	// line 72
	// line 81
	// line 82
	// line 80
	// line 81
	// line 82
	// line 80
	// line 81
	if arg2 != nil {
		goto L_01d9
	}
	// line 85
	// line 88
	v1 := lock.Acquire(arg1, arg2, r.mutexName, 50000000, 1)
	_ = v1
	// line 89
	if r.mutexName == nil {
		goto L_0166
	}
	// line 90
	return
L_0166:
	// line 92
	// line 94
	return
L_01d9:
	// line 83
	return
L_01fc:
	// line 65
	// line 73
	return
	return
	// line 71
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*SwitchGate).Execute.func1
// Source: internal/engines/codex/automation/switch_gate.go:85 (VA: 0x140a0a500, Size: 64 bytes)
func _SwitchGate_Execute_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 85
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*SwitchGate).Execute.func2
// Source: internal/engines/codex/automation/switch_gate.go:92 (VA: 0x140a0a4c0, Size: 64 bytes)
func _SwitchGate_Execute_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 92
	v1 := arg1.Release(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*SwitchGate).TryExecute
// Source: internal/engines/codex/automation/switch_gate.go:98 (VA: 0x140a07900, Size: 640 bytes)
// Recovered signature: func(func(bool) error) (bool, error)
func (r *SwitchGate) TryExecute(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 98
	// line 99
	if arg1 == nil {
		goto L_01db
	}
	// line 104
	if r.inProcSem == nil {
		goto L_01b3
	}
	// line 108
	// line 110
	v1 := lock.TryAcquire(r.mutexName, r, arg3, arg4, arg5)
	_ = v1
	// line 111
	if r == nil {
		goto L_0142
	}
	// line 110
	// line 112
	v2 := errors.Is(r, arg3, arg5)
	_ = v2
	if v2 == nil {
		goto L_0105
	}
	// line 113
	return
L_0105:
	// line 115
	return
L_0142:
	// line 117
	// line 119
	return
L_01b3:
	// line 106
	return
L_01db:
	// line 65
	// line 100
	return
	return
	// line 98
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*SwitchGate).TryExecute.func1
// Source: internal/engines/codex/automation/switch_gate.go:108 (VA: 0x140a0a580, Size: 64 bytes)
func _SwitchGate_TryExecute_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 108
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*SwitchGate).TryExecute.func2
// Source: internal/engines/codex/automation/switch_gate.go:117 (VA: 0x140a0a540, Size: 64 bytes)
func _SwitchGate_TryExecute_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 117
	v1 := arg1.Release(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}
