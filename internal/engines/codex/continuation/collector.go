// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/continuation/collector.go).
package continuation

import (
	"as-auto-switcher/internal/engines/codex/ipc"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Collector size=72 bytes
type Collector struct {
	paths  model.DesktopPaths // +0x0
	client *ipc.Client        // +0x40
}

// Symbol: as-auto-switcher/internal/engines/codex/continuation.(*Collector).Capture
// Source: internal/engines/codex/continuation/collector.go:24 (VA: 0x140a0a8e0, Size: 480 bytes)
// Recovered signature: func(context.Context, model.CaptureRequest) (model.SessionSnapshot, error)
func (r *Collector) Capture(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 24
	// line 25
	v1 := CollectPreStopAffectedChats(arg1, arg2, arg3, arg5, arg6)
	_ = v1
	return
	// line 24
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/continuation.CollectPreStopAffectedChats
// Source: internal/engines/codex/continuation/collector.go:28 (VA: 0x140a0aac0, Size: 6368 bytes)
func CollectPreStopAffectedChats(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 28
	// line 30
	// line 28
	// line 29
	// line 30
	if arg1 != nil {
		goto L_03e6
	}
	// line 33
	if arg2 <= 0 {
		goto L_0354
	}
	// line 36
	// line 37
	v1 := os.Stat(arg3, arg4, arg5)
	_ = v1
	// line 38
	v2 := os.Stat(arg3, arg4, arg5)
	_ = v2
	// line 91
	v3 := os.underlyingErrorIs(arg3, arg4, arg5)
	_ = v3
	// line 39
	if v3 == nil {
		goto L_0188
	}
	// line 91
	v4 := os.underlyingErrorIs(arg3, arg4, arg5)
	_ = v4
	// line 39
	if v4 != nil {
		goto L_02f1
	}
L_0188:
	// line 43
	v5 := ipc.ReadSessionCandidates(arg0, arg1, arg2, arg4, arg5)
	_ = v5
	// line 44
	// line 43
	// line 47
	// line 48
	goto L_0469
	// line 45
	return
L_02f1:
	// line 40
	return
L_0354:
	// line 65
	// line 34
	return
L_03e6:
	// line 31
	return
L_0452:
	// line 48
L_0469:
	// line 49
	v6 := strings.TrimSpace(arg2)
	_ = v6
	// line 50
	goto L_04fe
L_04fe:
	goto L_0452
	// line 53
	// line 54
	goto L_05da
	// line 55
	// line 54
	// line 57
L_05da:
	// line 54
	// line 57
	goto L_066f
L_0632:
L_066f:
	// line 58
	goto L_0632
	// line 59
	if arg2 < nil {
		goto L_0752
	}
	goto L_076e
L_0752:
L_076e:
	goto L_0632
	// line 62
	v7 := sort.Slice(arg2, 1)
	_ = v7
	// line 64
	// line 65
	if arg7 == nil {
		goto L_0951
	}
	// line 68
	v8 := arg7.OpenSession(arg0, arg1, 1, arg2)
	_ = v8
	// line 69
	// line 73
	// line 69
	goto L_09f1
	// line 70
	return
L_0951:
	// line 65
	// line 66
	return
	// line 64
	goto L_09f1
	// line 73
L_09f1:
	goto L_0a22
L_0a03:
	// line 94
L_0a22:
	// line 73
	// line 74
	if arg1 != nil {
		goto L_1724
	}
	// line 78
	// line 80
	goto L_0ba8
	// line 81
	// line 82
	// line 111
	v9 := json.Unmarshal(64)
	_ = v9
	// line 82
	if v9 != nil {
		goto L_16b8
	}
	// line 124
	// line 86
L_0ba8:
	goto L_0c21
	v10 := ipc.IsQuotaError(64)
	_ = v10
	if v10 == nil {
		goto L_0c07
	}
	// line 124
	// line 86
	// line 124
	// line 86
	goto L_0c21
L_0c07:
	// line 124
	// line 86
	goto L_0c21
	goto L_0c21
L_0c21:
	// line 87
	// line 88
	goto L_11c0
	// line 90
	goto L_11c0
	// line 86
	// line 94
	v11 := arg0.DiscoverOwner(arg1)
	_ = v11
	// line 95
	v12 := errors.Is(arg1)
	_ = v12
	if v12 == nil {
		goto L_0dc5
	}
	// line 96
	// line 97
	// line 86
	// line 97
	if 0 == nil {
		goto L_0d9d
	}
	// line 96
	// line 97
	goto L_0d85
	goto L_0d85
	// line 96
	// line 97
L_0d85:
	goto L_0db7
	goto L_0db7
L_0d9d:
	goto L_0db7
L_0db7:
	goto L_11b1
L_0dc5:
	// line 100
	if arg1 != nil {
		goto L_158e
	}
	// line 103
	v13 := arg0.ReadThreadState(arg1, v11)
	_ = v13
	// line 107
	// line 110
	// line 103
	// line 104
	if v13 != nil {
		goto L_144d
	}
	// line 107
	// line 110
	// line 107
	goto L_1016
	// line 110
	// line 107
	goto L_1016
	// line 110
L_1016:
	// line 31
	// line 113
	// line 31
	goto L_1040
L_1036:
L_1040:
	// line 32
	// line 146
	// line 31
	// line 147
	// line 148
	goto L_1036
	// line 114
	// line 115
	goto L_11b1
	// line 116
	goto L_11b1
	// line 118
	goto L_1180
	// line 114
	// line 118
	v14 := ipc.IsQuotaError()
	_ = v14
	goto L_1180
	goto L_1180
L_1180:
	if 0 == nil {
		goto L_11a7
	}
	goto L_11b1
	goto L_11b1
L_11a7:
	goto L_11b1
L_11b1:
	// line 124
L_11c0:
	if 0 == nil {
		goto L_0a03
	}
	if arg2 > nil {
		goto L_0a03
	}
	if arg2 < nil {
		goto L_0a03
	}
	// line 125
	goto L_0a03
	// line 111
	// line 26
	v15 := fmt.errorf("thread %s latest state unavailable", 34, 1)
	_ = v15
	if v15 != nil {
		goto L_13e1
	}
	// line 31
	// line 65
	// line 111
L_13e1:
	return
L_144d:
	// line 103
	// line 105
	// line 104
	// line 105
	if arg2 == nil {
		goto L_14af
	}
	goto L_14b2
L_14af:
L_14b2:
	// line 26
	v16 := fmt.errorf("thread %s state: %w", 19, arg2, 2, 16)
	_ = v16
	if v16 != nil {
		goto L_1522
	}
	// line 31
	// line 65
	// line 105
L_1522:
	return
L_158e:
	// line 101
	// line 100
	// line 101
	if arg1 == nil {
		goto L_15dc
	}
L_15dc:
	// line 26
	v17 := fmt.errorf("thread %s discovery: %w", 23, 2, 16)
	_ = v17
	if v17 != nil {
		goto L_164c
	}
	// line 31
	// line 65
	// line 101
L_164c:
	return
L_16b8:
	// line 83
	return
L_1724:
	// line 75
	return
	// line 128
	v18 := sort.Slice(arg2)
	_ = v18
	// line 135
	return
	// line 28
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/continuation.CollectPreStopAffectedChats.func1
// Source: internal/engines/codex/continuation/collector.go:62 (VA: 0x140a0dda0, Size: 160 bytes)
func _CollectPreStopAffectedChats_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 62
	if arg0 >= nil {
		goto L_005b
	}
	if arg1 >= nil {
		goto L_0056
	}
	return
L_0056:
L_005b:
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/continuation.CollectPreStopAffectedChats.func2
// Source: internal/engines/codex/continuation/collector.go:128 (VA: 0x140a0dcc0, Size: 224 bytes)
func _CollectPreStopAffectedChats_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 128
	// line 129
	if arg0 >= nil {
		goto L_00b6
	}
	if arg1 >= nil {
		goto L_00b1
	}
	// line 130
	// line 131
	// line 133
	// line 130
	// line 131
	return
	// line 133
	return
L_00b1:
	// line 129
L_00b6:
	// line 128
	goto L_0000
	return
}
