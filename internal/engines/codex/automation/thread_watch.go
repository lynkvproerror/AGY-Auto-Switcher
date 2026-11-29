// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/automation/thread_watch.go).
package automation

import (
	"as-auto-switcher/internal/engines/codex/ipc"
	"context"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"time"
)

// ThreadWatcher size=48 bytes
type ThreadWatcher struct {
	sqlitePath string                // +0x0
	controller *AutomationController // +0x10
	mu         sync.Mutex            // +0x18
	turnStates map[string]string     // +0x20
	cancel     context.CancelFunc    // +0x28
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*ThreadWatcher).CheckStartupBaseline
// Source: internal/engines/codex/automation/thread_watch.go:37 (VA: 0x140a07b80, Size: 2400 bytes)
// Recovered signature: func(context.Context, time.Time) ([]ipc.ChatTurnRef, error)
func (r *ThreadWatcher) CheckStartupBaseline(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 37
	// line 38
	// line 37
	// line 38
	if r.controller == 0 {
		goto L_00c5
	}
	v1 := r.controller.IsBusy(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_02a4
	}
	// line 41
	// line 174
L_00c5:
	// line 41
	// line 174
	v2 := ipc.scanTurns(arg1, arg2, r.sqlitePath, "\n\tWITH latest AS (\n\t  SELECT thread_id, turn_id, status, error_json, started_at, completed_at,\n\t         ROW_NUMBER() OVER (PARTITION BY thread_id ORDER BY rollout_ordinal DESC) AS rn\n\t  FROM thread_turns\n\t)\n\tSELECT thread_id, turn_id, status, COALESCE(error_json, ''), started_at, COALESCE(completed_at, 0)\n\tFROM latest\n\tWHERE rn = 1\n\tORDER BY started_at DESC, thread_id ASC;", 376)
	_ = v2
	// line 42
	// line 174
	// line 46
	// line 63
	// line 46
	// line 70
	// line 47
	// line 50
	v3 := arg3.Add(arg4, arg5, -120000000000, _ThreadWatcher_CheckStartupBaseline_deferwrap1, 376)
	_ = v3
	// line 182
	// line 183
	// line 1433
	// line 51
	v4 := arg3.Add(arg4, arg5, -120000000000, 59453308800, 376)
	_ = v4
	// line 189
	// line 182
	// line 183
	// line 189
	// line 1442
	// line 177
	// line 1442
	// line 189
	// line 1442
	// line 53
	// line 1442
	// line 53
	goto L_02f1
	// line 43
	return
L_02a4:
	// line 39
	return
L_02e7:
	// line 53
	// line 76
L_02f1:
	// line 53
	// line 54
	// line 55
	// line 1442
	// line 53
	// line 54
	// line 55
	goto L_03d4
L_03d4:
	// line 76
	// line 77
	// line 53
	// line 58
	// line 62
	// line 63
	// line 62
	// line 63
	// line 64
	// line 111
	v5 := json.Unmarshal(64, v2)
	_ = v5
	// line 64
	if v5 != nil {
		goto L_06f6
	}
	// line 79
	// line 72
	// line 73
	// line 74
	// line 76
	goto L_0516
	// line 77
	if 1 <= 100000000000 {
		goto L_050b
	}
	goto L_0516
	// line 76
L_050b:
	// line 77
L_0516:
	// line 76
	// line 79
	v6 := ipc.IsQuotaError(64, -62135596800, v2)
	_ = v6
	if v6 == nil {
		goto L_06b9
	}
	// line 76
	// line 79
	if 0 == nil {
		goto L_06a2
	}
	// line 80
	// line 81
	// line 82
	// line 83
	// line 84
	// line 80
	if 0 < 0 {
		goto L_05ea
	}
	goto L_0606
L_05ea:
L_0606:
	goto L_06ce
L_06a2:
	// line 79
	goto L_06ce
L_06b9:
L_06ce:
	// line 53
	// line 76
	// line 77
	// line 53
	goto L_02e7
L_06f6:
	// line 111
	// line 65
	// line 64
	// line 65
	if -62135596800 == nil {
		goto L_0782
	}
	goto L_0785
L_0782:
L_0785:
	// line 26
	v7 := fmt.errorf("thread %s turn %s: %w", 21, -62135596800, 3, v2)
	_ = v7
	if v7 != nil {
		goto L_07f8
	}
	// line 31
	// line 65
L_07f8:
	v8 := r.reportReadError(16, 3, v2)
	_ = v8
	// line 66
	// line 76
	// line 77
	// line 53
	// line 67
	goto L_02e7
	// line 89
	return
	return
	// line 37
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*ThreadWatcher).CheckStartupBaseline.deferwrap1
// Source: internal/engines/codex/automation/thread_watch.go:47 (VA: 0x140a0a5c0, Size: 64 bytes)
func _ThreadWatcher_CheckStartupBaseline_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 47
	// line 65
	// line 194
	// line 195
	// line 198
	// line 47
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*ThreadWatcher).Watch
// Source: internal/engines/codex/automation/thread_watch.go:93 (VA: 0x140a084e0, Size: 416 bytes)
// Recovered signature: func(context.Context, time.Duration) error
func (r *ThreadWatcher) Watch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 93
	// line 94
	// line 93
	// line 94
	// line 97
	v1 := time.NewTicker(arg3, arg1, 2000000000, arg4, arg5)
	_ = v1
	// line 98
	// line 100
	goto L_00a5
L_0088:
	// line 105
	v2 := r.pollOnce(arg1, arg2, arg3, arg4, arg5)
	_ = v2
L_00a5:
	// line 102
	// line 104
	// line 101
	// line 102
	// line 104
	// line 101
	// line 104
	if arg2 == nil {
		goto L_0088
	}
	// line 103
	return
	return
	// line 93
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*ThreadWatcher).Watch.deferwrap1
// Source: internal/engines/codex/automation/thread_watch.go:98 (VA: 0x140a0a600, Size: 64 bytes)
func _ThreadWatcher_Watch_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 98
	// line 54
	// line 60
	v1 := time.stopTimer(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 98
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*ThreadWatcher).pollOnce
// Source: internal/engines/codex/automation/thread_watch.go:110 (VA: 0x140a08680, Size: 1952 bytes)
// Recovered signature: func(context.Context)
func (r *ThreadWatcher) pollOnce(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 110
	// line 111
	if r.controller == nil {
		goto L_007c
	}
	// line 269
	// line 19
	// line 111
	goto L_006f
	v1 := r.controller.IsBusy(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 174
	// line 111
	// line 114
L_006f:
	// line 111
	if v1 == nil {
		goto L_007c
	}
	// line 112
	return
L_007c:
	// line 114
	// line 174
	v2 := ipc.scanTurns(arg1, arg2, r.sqlitePath, "\n\tWITH latest AS (\n\t  SELECT thread_id, turn_id, status, error_json, started_at, completed_at,\n\t         ROW_NUMBER() OVER (PARTITION BY thread_id ORDER BY rollout_ordinal DESC) AS rn\n\t  FROM thread_turns\n\t)\n\tSELECT thread_id, turn_id, status, COALESCE(error_json, ''), started_at, COALESCE(completed_at, 0)\n\tFROM latest\n\tWHERE rn = 1\n\tORDER BY started_at DESC, thread_id ASC;", 376)
	_ = v2
	// line 115
	// line 119
	// line 123
	// line 46
	// line 174
	// line 63
	if 1 != nil {
		goto L_0117
	}
	// line 174
	// line 70
	// line 125
	// line 194
	// line 125
	// line 198
L_0117:
	// line 125
	goto L_014e
	// line 120
	return
	// line 116
	v3 := r.reportReadError("\n\tWITH latest AS (\n\t  SELECT thread_id, turn_id, status, error_json, started_at, completed_at,\n\t         ROW_NUMBER() OVER (PARTITION BY thread_id ORDER BY rollout_ordinal DESC) AS rn\n\t  FROM thread_turns\n\t)\n\tSELECT thread_id, turn_id, status, COALESCE(error_json, ''), started_at, COALESCE(completed_at, 0)\n\tFROM latest\n\tWHERE rn = 1\n\tORDER BY started_at DESC, thread_id ASC;", 376)
	_ = v3
	// line 117
	return
L_0147:
	// line 125
L_014e:
	// line 126
	// line 125
	// line 126
	// line 125
	// line 130
	// line 131
	// line 130
	// line 131
	goto L_0267
L_0267:
	// line 130
	// line 134
	if r.turnStates == nil {
		goto L_02ab
	}
	goto L_02b0
	goto L_02b0
L_02ab:
L_02b0:
	// line 136
	if 1 == nil {
		goto L_06bb
	}
	goto L_06cd
	// line 137
	// line 138
	// line 137
	// line 138
	// line 139
	// line 111
	v4 := json.Unmarshal(64)
	_ = v4
	// line 139
	if v4 != nil {
		goto L_051d
	}
	// line 145
	v5 := ipc.IsQuotaError(64)
	_ = v5
	if v5 == nil {
		goto L_0506
	}
	// line 146
	// line 147
	// line 148
	// line 149
	// line 150
	// line 146
	if 0 < 0 {
		goto L_0452
	}
	goto L_046e
L_0452:
L_046e:
	goto L_06cd
L_0506:
	// line 145
	goto L_06cd
L_051d:
	// line 111
	// line 140
	// line 139
	// line 140
	if 0 == nil {
		goto L_05ac
	}
	goto L_05af
L_05ac:
L_05af:
	// line 26
	v6 := fmt.errorf("thread %s turn %s: %w", 21, 3)
	_ = v6
	if v6 != nil {
		goto L_0621
	}
	// line 31
	// line 65
	// line 140
L_0621:
	v7 := r.reportReadError(16, 3)
	_ = v7
	// line 141
	// line 125
	// line 194
	// line 125
	// line 198
	// line 125
	// line 142
	goto L_0147
	// line 136
	goto L_06cd
	goto L_06cd
L_06bb:
L_06cd:
	// line 194
	// line 198
	// line 125
	goto L_0147
	// line 155
	// line 65
	// line 194
	// line 195
	if v6 == nil {
		goto L_072d
	}
	// line 198
	// line 157
	// line 158
L_072d:
	// line 157
	if 0 == nil {
		goto L_0766
	}
	if r.controller == 0 {
		goto L_0766
	}
	// line 158
	v8 := r.triggerSwitch(arg1, arg2, "thread_watch_quota_error", 24)
	_ = v8
L_0766:
	// line 160
	return
	// line 110
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*ThreadWatcher).reportReadError
// Source: internal/engines/codex/automation/thread_watch.go:162 (VA: 0x140a08e20, Size: 192 bytes)
// Recovered signature: func(error)
func (r *ThreadWatcher) reportReadError(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 162
	// line 163
	if r.controller == 0 {
		goto L_0076
	}
	// line 164
	s1 := "Không " + arg2 + arg1 + arg5 + arg6 + arg7
	_ = s1
	v2 := r.controller.emitStatus("Không ", 7, s1)
	_ = v2
L_0076:
	// line 166
	return
	// line 162
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*ThreadWatcher).triggerSwitch
// Source: internal/engines/codex/automation/thread_watch.go:169 (VA: 0x140a08ee0, Size: 640 bytes)
func (r *ThreadWatcher) triggerSwitch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 169
	// line 170
	v1 := r.controller.TriggerSwitchWithChats(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_01b6
	}
	// line 171
	v2 := r.controller.reportReactiveSwitchError(arg3, arg4, arg5, arg6, arg7)
	_ = v2
	// line 172
	// line 173
	if arg2 == nil {
		goto L_00ef
	}
	goto L_0162
L_00ef:
	v3 := errors.As(v1, 8, arg6, arg7)
	_ = v3
	if v3 == nil {
		goto L_015d
	}
	goto L_0162
	goto L_0162
L_015d:
L_0162:
	if 1 == nil {
		goto L_01b6
	}
	// line 174
	// line 46
	// line 63
	if 1 != nil {
		goto L_01a4
	}
	// line 70
	// line 176
	// line 198
L_01a4:
	// line 175
	goto L_0200
L_01b6:
	// line 181
	return
L_01bc:
	// line 175
	// line 176
	// line 175
	// line 176
	// line 198
L_0200:
	// line 175
	if arg6 > nil {
		goto L_01bc
	}
	// line 178
	// line 65
	// line 194
	// line 195
	if arg6 == nil {
		goto L_01b6
	}
	// line 198
	goto L_01b6
	// line 169
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*ThreadWatcher).Start
// Source: internal/engines/codex/automation/thread_watch.go:184 (VA: 0x140a09160, Size: 448 bytes)
// Recovered signature: func(context.Context, time.Duration)
func (r *ThreadWatcher) Start(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 184
	// line 63
	// line 184
	// line 63
	// line 185
	// line 63
	// line 46
	// line 70
	// line 190
	// line 186
	// line 190
	// line 192
	// line 186
	// line 187
	if r.cancel != 0 {
		goto L_0163
	}
	// line 190
	v1 := context.WithCancel(arg1, arg2, arg3, _ThreadWatcher_Start_deferwrap1, arg5)
	_ = v1
	// line 191
	goto L_00e0
L_00e0:
	r.cancel = arg2
	// line 192
	goto L_012f
L_012f:
	// line 197
	return
L_0163:
	// line 188
	return
	return
	// line 184
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*ThreadWatcher).Start.deferwrap1
// Source: internal/engines/codex/automation/thread_watch.go:186 (VA: 0x140a0a6c0, Size: 64 bytes)
func _ThreadWatcher_Start_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 186
	// line 65
	// line 194
	// line 195
	// line 198
	// line 186
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*ThreadWatcher).Start.func1
// Source: internal/engines/codex/automation/thread_watch.go:192 (VA: 0x140a0a640, Size: 128 bytes)
func _ThreadWatcher_Start_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 192
	// line 193
	v1 := arg4.Watch(arg5)
	_ = v1
	if v1 == nil {
		goto L_0065
	}
	v2 := errors.Is(v1, arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_0065
	}
	// line 194
	v3 := v1.reportReadError(arg4, arg5)
	_ = v3
L_0065:
	// line 196
	return
	// line 192
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*ThreadWatcher).Stop
// Source: internal/engines/codex/automation/thread_watch.go:200 (VA: 0x140a09320, Size: 224 bytes)
// Recovered signature: func()
func (r *ThreadWatcher) Stop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 200
	// line 63
	// line 200
	// line 63
	// line 201
	// line 63
	if 1 != nil {
		goto L_004a
	}
	// line 46
	// line 70
	// line 202
L_004a:
	// line 203
	if r.cancel == nil {
		goto L_00a5
	}
	// line 204
	// line 205
	goto L_009d
L_009d:
	r.cancel = 0
L_00a5:
	// line 207
	return
	return
	// line 200
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*ThreadWatcher).Stop.deferwrap1
// Source: internal/engines/codex/automation/thread_watch.go:202 (VA: 0x140a0a700, Size: 64 bytes)
func _ThreadWatcher_Stop_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 202
	// line 65
	// line 194
	// line 195
	// line 198
	// line 202
	return
	goto L_0000
	return
}
