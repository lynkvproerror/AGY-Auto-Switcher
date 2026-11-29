// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/automation/switch_gate.go).
package automation

import (
	"as-auto-switcher/internal/engines/antigravity/manager"
	"as-auto-switcher/internal/platform/lock"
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

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewSwitchGate
// Source: internal/engines/antigravity/automation/switch_gate.go:30 (VA: 0x1409e2a40, Size: 224 bytes)
func NewSwitchGate(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 30
	// line 32
	if arg1 != nil {
		goto L_0022
	}
	goto L_0031
L_0022:
	// line 33
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
L_0031:
	// line 35
	// line 36
	v2 := GetDefaultSwitchGateName(v1, arg3, arg4, arg5)
	_ = v2
	// line 40
	// line 38
	// line 39
	// line 40
	// line 39
	goto L_00a5
	// line 40
L_00a5:
	// line 39
	// line 40
	// line 38
	return
	// line 30
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*SwitchGate).MutexName
// Source: internal/engines/antigravity/automation/switch_gate.go:46 (VA: 0x1409e2b20, Size: 32 bytes)
// Recovered signature: func() string
func (r *SwitchGate) MutexName(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 46
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*SwitchGate).IsBusy
// Source: internal/engines/antigravity/automation/switch_gate.go:50 (VA: 0x1409e2b40, Size: 96 bytes)
// Recovered signature: func() bool
func (r *SwitchGate) IsBusy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 50
	// line 51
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
	// line 50
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.GetDefaultSwitchGateName
// Source: internal/engines/antigravity/automation/switch_gate.go:55 (VA: 0x1409e2ba0, Size: 256 bytes)
func GetDefaultSwitchGateName(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 55
	// line 56
	v1 := os.Getenv("USERNAME", 8, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 57
	// line 58
	v3 := os.Getenv("USER", 4, arg2, arg3, arg4, arg5)
	_ = v3
	v4 := strings.TrimSpace(v3, arg2, arg3, arg4, arg5)
	_ = v4
	// line 60
	// line 63
	// line 1179
	v5 := strings.Replace(v4, "\\", 1, arg4)
	_ = v5
	// line 64
	// line 1179
	v6 := strings.Replace(v5, "/", 1, arg4)
	_ = v6
	// line 65
	v7 := fmt.Sprintf("Local\\AntigravitySwitch_CallerBoundary_%s", 41, "/", 1)
	_ = v7
	// line 60
	return
	// line 55
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*SwitchGate).Execute
// Source: internal/engines/antigravity/automation/switch_gate.go:70 (VA: 0x1409e2ca0, Size: 672 bytes)
// Recovered signature: func(context.Context, func(bool) error) error
func (r *SwitchGate) Execute(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 70
	// line 71
	if arg3 == nil {
		goto L_01fc
	}
	// line 75
	if arg1 != nil {
		goto L_0064
	}
L_0064:
	// line 71
	// line 79
	// line 80
	// line 78
	// line 79
	// line 80
	// line 78
	// line 79
	if arg2 != nil {
		goto L_01d9
	}
	// line 83
	// line 85
	v1 := lock.Acquire(arg1, arg2, r.mutexName, 50000000, 1)
	_ = v1
	// line 86
	if r.mutexName == nil {
		goto L_0166
	}
	// line 87
	return
L_0166:
	// line 89
	// line 93
	return
L_01d9:
	// line 81
	return
L_01fc:
	// line 65
	// line 72
	return
	return
	// line 70
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*SwitchGate).Execute.func1
// Source: internal/engines/antigravity/automation/switch_gate.go:83 (VA: 0x1409ea300, Size: 64 bytes)
func _SwitchGate_Execute_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 83
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*SwitchGate).Execute.func2
// Source: internal/engines/antigravity/automation/switch_gate.go:89 (VA: 0x1409ea2c0, Size: 64 bytes)
func _SwitchGate_Execute_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 89
	// line 90
	v1 := arg1.Release(arg2, arg3, arg4, arg5)
	_ = v1
	// line 91
	return
	// line 89
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*SwitchGate).TryExecute
// Source: internal/engines/antigravity/automation/switch_gate.go:98 (VA: 0x1409e2f40, Size: 640 bytes)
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
	// line 121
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

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*SwitchGate).TryExecute.func1
// Source: internal/engines/antigravity/automation/switch_gate.go:108 (VA: 0x1409ea380, Size: 64 bytes)
func _SwitchGate_TryExecute_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 108
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*SwitchGate).TryExecute.func2
// Source: internal/engines/antigravity/automation/switch_gate.go:117 (VA: 0x1409ea340, Size: 64 bytes)
func _SwitchGate_TryExecute_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 117
	// line 118
	v1 := arg1.Release(arg2, arg3, arg4, arg5)
	_ = v1
	// line 119
	return
	// line 117
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.ExecuteSwitchWithGate
// Source: internal/engines/antigravity/automation/switch_gate.go:126 (VA: 0x1409e31c0, Size: 640 bytes)
func ExecuteSwitchWithGate(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 126
	// line 133
	if arg2 != nil {
		goto L_00b5
	}
	// line 134
	v1 := NewSwitchGate(arg3, arg4, arg5)
	_ = v1
	// line 151
	// line 154
	// line 136
	// line 154
	// line 145
	// line 144
	// line 136
	// line 148
L_00b5:
	// line 136
	if arg3 == nil {
		goto L_01e7
	}
	// line 140
	// line 141
	// line 144
	if arg7 == nil {
		goto L_00d8
	}
	// line 145
	goto L_00da
L_00d8:
L_00da:
	// line 136
	// line 148
	if arg0 != nil {
		goto L_00f6
	}
L_00f6:
	// line 151
	if arg1 != nil {
		goto L_01d6
	}
	// line 154
	v2 := v1.TryExecute(arg1, arg3, arg4, arg5)
	_ = v2
	// line 172
	if 0 != 0 {
		goto L_01be
	}
	// line 173
	return
L_01be:
	// line 175
	return
L_01d6:
	// line 152
	return
L_01e7:
	// line 137
	return
	// line 126
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.ExecuteSwitchWithGate.func1
// Source: internal/engines/antigravity/automation/switch_gate.go:154 (VA: 0x1409ea3c0, Size: 608 bytes)
func _ExecuteSwitchWithGate_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 154
	// line 155
	if arg0 == nil {
		goto L_00d5
	}
	// line 154
	// line 156
	// line 1984
	v1 := arg5.resolveActiveIdentity()
	_ = v1
	// line 157
	goto L_00ab
	v2 := strings.EqualFold(v1, arg5)
	_ = v2
	// line 162
	// line 157
	// line 162
L_00ab:
	// line 157
	if v2 != nil {
		goto L_014f
	}
	// line 168
L_00d5:
	v3 := arg5.SwitchAccount()
	_ = v3
	goto L_0136
L_0136:
	// line 169
	return
L_014f:
	// line 160
	v4 := fmt.Sprintf("Tài khoản %s hiện đang hoạt động sau khi phục hồi lock bỏ rơi.", 80, 1)
	_ = v4
	// line 158
	v5 := new(struct{})
	_ = v5
	// line 159
	// line 160
	// line 158
	// line 160
	// line 161
	// line 162
	// line 160
	goto L_021d
	// line 158
	// line 160
	// line 161
	// line 162
	// line 158
L_021d:
	// line 160
	// line 161
	// line 162
	// line 158
	// line 164
	return
	// line 154
	goto L_0000
	return
}
