// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/continuation/dispatcher.go).
package continuation

import (
	"as-auto-switcher/internal/engines/antigravity/connector"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Service size=120 bytes
type Service struct {
	mu               sync.RWMutex                                                                                   // +0x0
	lastSwitchAt     time.Time                                                                                      // +0x18
	ConversationsDir string                                                                                         // +0x30
	SummariesDbPath  string                                                                                         // +0x40
	OutputDir        string                                                                                         // +0x50
	Sleeper          func(context.Context, time.Duration) error                                                     // +0x60
	CaptureFunc      func(CaptureRequest) (string, []ActiveThread, error)                                           // +0x68
	DispatchFunc     func(context.Context, *connector.Client, []ActiveThread, string) (*ContinuationSummary, error) // +0x70
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.defaultSleep
// Source: internal/engines/antigravity/continuation/dispatcher.go:12 (VA: 0x1405cf2a0, Size: 224 bytes)
func defaultSleep(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 12
	// line 16
	// line 14
	// line 170
	v1 := time.NewTimer(arg2, arg1, arg3, arg4, arg5)
	_ = v1
	// line 13
	// line 14
	// line 16
	// line 13
	// line 16
	if v1 != nil {
		goto L_008f
	}
	// line 17
	return
L_008f:
	// line 15
	return
	// line 12
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.(*Service).RecordSwitchCompleted
// Source: internal/engines/antigravity/continuation/dispatcher.go:30 (VA: 0x1405cf380, Size: 384 bytes)
// Recovered signature: func(time.Time)
func (r *Service) RecordSwitchCompleted(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 30
	// line 31
	if r == nil {
		goto L_0141
	}
	// line 267
	if arg1 != nil {
		goto L_0095
	}
	// line 34
	if arg2 != nil {
		goto L_0095
	}
	// line 35
	v1 := time.Now(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1369
	// line 221
	// line 227
	if arg2 >= nil {
		goto L_007b
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_007b:
	// line 222
	// line 35
	// line 37
L_0095:
	v2 := r.Lock(v1, arg4, arg5)
	_ = v2
	// line 38
	// line 1369
	// line 221
	// line 227
	if arg2 >= nil {
		goto L_00f7
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_00f7:
	// line 222
	// line 38
	r.lastSwitchAt = v1
	// line 39
	v3 := r.Unlock(59453308800, arg4, arg5)
	_ = v3
	// line 40
	return
L_0141:
	// line 32
	return
	// line 30
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.(*Service).LastSwitchAt
// Source: internal/engines/antigravity/continuation/dispatcher.go:43 (VA: 0x1405cf500, Size: 288 bytes)
// Recovered signature: func() time.Time
func (r *Service) LastSwitchAt(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 43
	// line 44
	if r == nil {
		goto L_00bd
	}
	// line 47
	// line 94
	// line 72
	if 1 >= nil {
		goto L_005e
	}
	// line 44
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 48
L_005e:
	// line 49
	return
L_00bd:
	// line 45
	return
	return
	// line 43
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.(*Service).LastSwitchAt.deferwrap1
// Source: internal/engines/antigravity/continuation/dispatcher.go:48 (VA: 0x1405d3480, Size: 64 bytes)
func _Service_LastSwitchAt_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 48
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 48
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.(*Service).CaptureSnapshot
// Source: internal/engines/antigravity/continuation/dispatcher.go:54 (VA: 0x1405cf620, Size: 864 bytes)
// Recovered signature: func(CaptureRequest) (string, []ActiveThread, error)
func (r *Service) CaptureSnapshot(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 54
	// line 55
	if r == nil {
		goto L_02d3
	}
	// line 59
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0057
	}
	// line 55
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 60
L_0057:
	// line 61
	// line 62
	// line 63
	// line 64
	// line 65
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00e9
	}
	// line 122
	v2 := r.rUnlockSlow(-1, r.CaptureFunc, r.SummariesDbPath)
	_ = v2
L_00e9:
	// line 67
	v3 := strings.TrimSpace(r.CaptureFunc, r.SummariesDbPath)
	_ = v3
	// line 68
	// line 70
	v4 := strings.TrimSpace(r.SummariesDbPath)
	_ = v4
	// line 71
	// line 73
	v5 := strings.TrimSpace(r.SummariesDbPath)
	_ = v5
	// line 74
	// line 76
	// line 267
	// line 76
	// line 267
	if r.lastSwitchAt != nil {
		goto L_01cb
	}
	// line 76
	goto L_01d3
L_01cb:
	// line 77
L_01d3:
	// line 80
	if r.CaptureFunc == nil {
		goto L_026c
	}
	// line 81
	return
L_026c:
	// line 84
	v6 := CaptureSnapshot(r.SummariesDbPath)
	_ = v6
	return
L_02d3:
	// line 56
	v7 := CaptureSnapshot(r.SummariesDbPath)
	_ = v7
	return
	// line 54
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.(*Service).Dispatch
// Source: internal/engines/antigravity/continuation/dispatcher.go:90 (VA: 0x1405cf980, Size: 3328 bytes)
// Recovered signature: func(context.Context, *connector.Client, []ActiveThread, string) (*ContinuationSummary, error)
func (r *Service) Dispatch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 90
	// line 96
	if r == nil {
		goto L_02ef
	}
	// line 100
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00db
	}
	// line 96
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 101
	// line 106
	// line 109
	// line 106
	// line 113
L_00db:
	// line 101
	// line 102
	// line 103
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0165
	}
	// line 101
	// line 122
	v2 := r.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 106
	// line 105
	// line 106
	// line 109
	// line 106
	// line 113
	// line 118
L_0165:
	// line 105
	if r.DispatchFunc != nil {
		goto L_02c8
	}
	// line 109
	if arg3 == nil {
		goto L_02a5
	}
	if arg5 == nil {
		goto L_02a5
	}
	// line 113
	v3 := strings.TrimSpace(arg7, arg8, arg2, arg3, arg4, arg5)
	_ = v3
	// line 114
	// line 118
	// line 114
	if r.Sleeper != nil {
		goto L_01cf
	}
L_01cf:
	// line 122
	// line 124
	// line 122
	// line 123
	// line 124
	goto L_0245
L_0245:
	// line 122
	// line 124
	// line 125
	// line 130
	v4 := arg3.GetCascadeModelConfig(arg1, arg2, arg5)
	_ = v4
	// line 134
	goto L_0380
L_02a5:
	// line 110
	return
L_02c8:
	// line 106
	return
L_02ef:
	// line 23
	v5 := new(struct{})
	_ = v5
	// line 24
	// line 97
	v6 := v5.Dispatch(arg1, arg2, arg3, arg4, arg5)
	_ = v6
	return
L_0354:
	// line 134
	// line 142
	// line 134
L_0380:
	// line 135
	// line 134
	// line 135
	v7 := strings.TrimSpace(arg4, arg2)
	_ = v7
	// line 136
	// line 190
	// line 134
	// line 137
	goto L_0354
	// line 135
	// line 140
	v8 := arg2.EffectiveModelID(arg4)
	_ = v8
	v9 := strings.TrimSpace(v8, arg2, arg4)
	_ = v9
	// line 141
	// line 142
	if v4 == nil {
		goto L_06fc
	}
	// line 140
	// line 143
	v10 := connector.FindCascadeModelConfig(v4, v9, arg4, arg2)
	_ = v10
	// line 144
	if v10 == nil {
		goto L_0594
	}
	// line 151
	v11 := strings.TrimSpace(arg4, v4)
	_ = v11
	// line 142
	// line 151
	goto L_06fc
L_0594:
	// line 147
	// line 148
	v12 := fmt.Sprintf("Thread %s: skipped continuation (model %s unsupported or disabled on new account)", 81, 2, v4)
	_ = v12
	// line 149
	// line 148
	// line 190
	// line 134
	// line 149
	goto L_0354
L_06fc:
	// line 163
	goto L_074f
	// line 156
	if arg2 == nil {
		goto L_0728
	}
	// line 159
	// line 156
	goto L_0749
L_0728:
	// line 157
	v13 := arg3.DiscoverVerifiedActiveAgentModel(arg1, arg2)
	_ = v13
L_0749:
	// line 163
L_074f:
	// line 164
	// line 169
	v14 := arg3.SmartFocusConversation(arg1, arg2, 72)
	_ = v14
	if v14 == nil {
		goto L_0846
	}
	// line 170
	if v14 == nil {
		goto L_07dc
	}
L_07dc:
	// line 26
	v15 := fmt.errorf("SmartFocus error: %w", 20, arg2, 1)
	_ = v15
	if v15 != nil {
		goto L_084a
	}
	// line 31
	// line 65
	// line 170
	goto L_084a
L_0846:
L_084a:
	// line 172
	v16 := arg3.LoadTrajectory(arg1, arg2, 72)
	_ = v16
	if v16 == nil {
		goto L_0924
	}
	if 0 == nil {
		goto L_08a8
	}
	// line 175
	// line 172
	goto L_0931
L_08a8:
	// line 173
	// line 172
	// line 173
	if 0 == nil {
		goto L_08ba
	}
L_08ba:
	// line 26
	v17 := fmt.errorf("LoadTrajectory error: %w", 24, arg2, 1)
	_ = v17
	if v17 != nil {
		goto L_0931
	}
	// line 31
	// line 65
	// line 173
	goto L_0931
L_0924:
	// line 175
L_0931:
	v18 := arg3.SendUserCascadeMessage(arg1, arg2, 72, v3)
	_ = v18
	if v18 == nil {
		goto L_0a33
	}
	if 0 == nil {
		goto L_09b5
	}
	// line 179
	// line 175
	goto L_0a40
L_09b5:
	// line 176
	// line 175
	// line 176
	if 0 == nil {
		goto L_09c9
	}
L_09c9:
	// line 26
	v19 := fmt.errorf("SendUserCascadeMessage error: %w", 32, arg2, 1, v3)
	_ = v19
	if v19 != nil {
		goto L_0a40
	}
	// line 31
	// line 65
	// line 176
	goto L_0a40
L_0a33:
	// line 179
L_0a40:
	if 0 != nil {
		goto L_0afe
	}
	// line 183
	// line 184
	goto L_0af5
L_0af5:
	goto L_0c59
L_0afe:
	// line 179
	// line 180
	// line 181
	// line 179
	// line 181
	if 72 == nil {
		goto L_0b64
	}
	goto L_0b67
L_0b64:
L_0b67:
	v20 := fmt.Sprintf("Thread %s: %v", 13, 72, 2)
	_ = v20
	// line 190
L_0c59:
	// line 187
	// line 134
	// line 187
	goto L_0354
	// line 190
	return
	// line 90
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.(*Service).PruneHistory
// Source: internal/engines/antigravity/continuation/dispatcher.go:194 (VA: 0x1405d0680, Size: 224 bytes)
// Recovered signature: func(int) (int, error)
func (r *Service) PruneHistory(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 194
	// line 195
	if r == nil {
		goto L_009c
	}
	// line 198
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004f
	}
	// line 195
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 199
	// line 201
L_004f:
	// line 199
	// line 200
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0088
	}
	// line 199
	// line 122
	v2 := r.rUnlockSlow(-1, arg5)
	_ = v2
	// line 201
L_0088:
	v3 := PruneHistory(r.OutputDir, arg1, -1, arg5)
	_ = v3
	return
L_009c:
	// line 196
	v4 := PruneHistory(-1, arg5)
	_ = v4
	return
	// line 194
	goto L_0000
	return
}
