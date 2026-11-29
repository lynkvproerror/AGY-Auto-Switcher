// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/continuation/dispatcher.go).
package continuation

import (
	"as-auto-switcher/internal/engines/codex/ipc"
	"context"
	"errors"
	"strings"
	"time"
)

// Dispatcher size=16 bytes
type Dispatcher struct {
	client     *ipc.Client                         // +0x0
	openThread func(context.Context, string) error // +0x8
}

// Symbol: as-auto-switcher/internal/engines/codex/continuation.(*Dispatcher).Dispatch
// Source: internal/engines/codex/continuation/dispatcher.go:30 (VA: 0x140a0c3a0, Size: 480 bytes)
// Recovered signature: func(context.Context, model.SessionSnapshot, func(model.SwitchProgress)) (model.DispatchReport, error)
func (r *Dispatcher) Dispatch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 30
	// line 31
	v1 := DispatchContinuation(arg1, arg2, arg3, arg4, arg5, arg6)
	_ = v1
	return
	// line 30
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/continuation.DispatchContinuation
// Source: internal/engines/codex/continuation/dispatcher.go:34 (VA: 0x140a0c580, Size: 3072 bytes)
func DispatchContinuation(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 34
	// line 37
	// line 34
	// line 35
	// line 47
	// line 37
	// line 38
	// line 49
	// line 35
	// line 48
	goto L_01ed
L_01ba:
	// line 49
	// line 48
	// line 35
L_01ed:
	// line 48
	if 0 >= arg5 {
		goto L_0645
	}
	// line 49
	if arg1 != nil {
		goto L_05fd
	}
	// line 53
	v1 := sendTarget(arg0, arg1)
	_ = v1
	// line 54
	if arg1 == nil {
		goto L_0371
	}
	// line 55
	// line 56
	goto L_03a0
L_0371:
	// line 57
	if 9 != 4 {
		goto L_0398
	}
	// line 58
	goto L_03a0
L_0398:
	// line 60
L_03a0:
	// line 62
	// line 37
	// line 63
	// line 38
	// line 64
	if 0 >= arg5 {
		goto L_01ba
	}
	// line 65
	v2 := waitContinuation(arg0, arg1, -1294967296, 1)
	_ = v2
	if v2 != nil {
		goto L_0599
	}
	// line 48
	// line 65
	goto L_01ba
L_0599:
	// line 66
	// line 42
	if arg5 < 0 {
		goto L_0b8f
	}
	// line 65
	// line 42
	goto L_0952
L_05fd:
	// line 50
	// line 42
	if 0 > arg5 {
		goto L_091f
	}
	goto L_06e3
L_0645:
	// line 71
	return
L_06b6:
	// line 44
	// line 42
L_06e3:
	if arg5 <= nil {
		goto L_0876
	}
	// line 43
	// line 44
	// line 42
	// line 44
	// line 42
	// line 44
	// line 42
	// line 44
	goto L_06b6
L_0876:
	// line 51
	return
L_091f:
	// line 42
L_0925:
	// line 44
	// line 42
L_0952:
	if 0 <= nil {
		goto L_0b0e
	}
	// line 43
	// line 44
	// line 42
	// line 44
	// line 67
	// line 44
	// line 67
	// line 44
	// line 42
	// line 67
	// line 44
	// line 42
	// line 44
	goto L_0925
L_0b0e:
	// line 67
	return
L_0b8f:
	// line 42
	// line 34
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/continuation.waitContinuation
// Source: internal/engines/codex/continuation/dispatcher.go:74 (VA: 0x140a0d180, Size: 384 bytes)
func waitContinuation(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 74
	// line 80
	// line 74
	// line 75
	v1 := time.NewTimer(arg2, arg1, arg3, arg4, arg5)
	_ = v1
	// line 76
	// line 78
	// line 80
	// line 77
	// line 78
	// line 80
	// line 77
	// line 80
	if arg1 != nil {
		goto L_00f5
	}
	// line 81
	return
L_00f5:
	// line 79
	return
	return
	// line 74
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/continuation.waitContinuation.deferwrap1
// Source: internal/engines/codex/continuation/dispatcher.go:76 (VA: 0x140a0de40, Size: 64 bytes)
func _waitContinuation_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 76
	// line 86
	// line 89
	v1 := time.stopTimer(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 76
	return
	// line 87
	// line 76
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/continuation.sendTarget
// Source: internal/engines/codex/continuation/dispatcher.go:85 (VA: 0x140a0d300, Size: 2496 bytes)
func sendTarget(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 85
	// line 86
	// line 88
	if arg4 == 0 {
		goto L_0421
	}
	// line 91
	v1 := arg4.OpenSession(arg0, arg1, arg3, arg5)
	_ = v1
	// line 92
	// line 91
	// line 95
	v2 := v1.DiscoverOwner(arg0, arg1, arg2, arg3, arg5)
	_ = v2
	// line 96
	v3 := errors.Is(arg1, arg2, arg3)
	_ = v3
	if v3 == nil {
		goto L_034c
	}
	if arg5 != 0 {
		goto L_01d4
	}
	// line 112
	// line 96
	goto L_04bf
L_01d4:
	// line 97
	v4 := context.WithTimeout(arg0, arg1, 5000000000, v2)
	_ = v4
	// line 98
	// line 99
	// line 100
	if v4 != nil {
		goto L_0294
	}
	// line 103
	v5 := context.WithTimeout(arg0, arg1, 12000000000, arg3)
	_ = v5
	// line 104
	// line 105
	goto L_0876
L_0294:
	// line 87
	// line 101
	return
L_034c:
	// line 112
	// line 96
	goto L_04bf
	// line 87
	// line 93
	return
L_0421:
	// line 87
	// line 89
	return
L_04bf:
	// line 112
	if arg2 == nil {
		goto L_059a
	}
	// line 87
	// line 113
	if "send_error" == nil {
		goto L_0551
	}
L_0551:
	return
L_059a:
	// line 112
	// line 115
	// line 116
	v6 := strings.TrimSpace(arg7, arg8)
	_ = v6
	// line 119
	v7 := context.WithTimeout(arg0, arg1, -1294967296)
	_ = v7
	// line 120
	// line 116
	// line 119
	// line 121
	v8 := v1.SendTurnStart(v7, arg2, arg3)
	_ = v8
	// line 116
	if v8 == nil {
		goto L_075a
	}
	// line 122
	// line 87
	// line 122
	if "send_error" == nil {
		goto L_0711
	}
L_0711:
	return
L_075a:
	// line 124
	// line 125
	// line 126
	if "send_error" == nil {
		goto L_07fa
	}
L_07fa:
	return
L_0843:
	// line 109
	v9 := v1.DiscoverOwner(v5, arg2, arg3)
	_ = v9
	// line 105
L_0876:
	v10 := errors.Is(arg2)
	_ = v10
	if v10 == nil {
		goto L_08d2
	}
	// line 106
	v11 := waitContinuation(v5, 500000000)
	_ = v11
	if v11 == nil {
		goto L_0843
	}
	goto L_08df
L_08d2:
L_08df:
	// line 112
	goto L_04bf
	return
	// line 85
	goto L_0000
	return
}
