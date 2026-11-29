// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/telemetry/loop.go).
package telemetry

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

// wallClock size=0 bytes
type wallClock struct {
}

// RefreshCoordinator size=184 bytes
type RefreshCoordinator struct {
	mu       sync.Mutex         // +0x0
	executor RefreshExecutor    // +0x8
	opts     CoordinatorOptions // +0x18
	ctx      context.Context    // +0x48
	cancel   context.CancelFunc // +0x58
	started  bool               // +0x60
	stopped  bool               // +0x61
	busy     bool               // +0x62
	singles  map[string]bool    // +0x68
	id       uint64             // +0x70
	epoch    uint64             // +0x78
	timer    RefreshTimer       // +0x80
	cooldown time.Time          // +0x90
	wg       sync.WaitGroup     // +0xa8
}

// RefreshResult size=232 bytes
type RefreshResult struct {
	Request       RefreshRequest  // +0x0
	StartedAt     time.Time       // +0x28
	CompletedAt   time.Time       // +0x40
	Total         int             // +0x58
	Succeeded     int             // +0x60
	Failed        int             // +0x68
	Skipped       int             // +0x70
	Canceled      int             // +0x78
	NotAttempted  int             // +0x80
	Accounts      []AccountResult // +0x88
	Err           error           // +0xa0
	SaveErr       error           // +0xb0
	PruneErr      error           // +0xc0
	CooldownUntil time.Time       // +0xd0
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.RefreshResult.Outcome
// Source: internal/engines/codex/telemetry/loop.go:48 (VA: 0x1409f3180, Size: 320 bytes)
// Recovered signature: func() string
func (r RefreshResult) Outcome(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 48
	// line 49
	goto L_0047
	v1 := errors.Is(arg4, arg5)
	_ = v1
L_0047:
	if v1 != nil {
		goto L_0072
	}
	v2 := errors.Is(arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0084
	}
L_0072:
	// line 50
	return
L_0084:
	// line 52
	// line 53
	return
	// line 55
	// line 56
	return
	// line 58
	// line 59
	return
	// line 61
	return
	// line 48
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.wallClock.Now
// Source: internal/engines/codex/telemetry/loop.go:74 (VA: 0x1409f32c0, Size: 32 bytes)
// Recovered signature: func() time.Time
func (r wallClock) Now(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 74
	v1 := time.Now(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.wallClock.AfterFunc
// Source: internal/engines/codex/telemetry/loop.go:75 (VA: 0x1409f32e0, Size: 64 bytes)
// Recovered signature: func(time.Duration, func()) RefreshTimer
func (r wallClock) AfterFunc(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 75
	v1 := time.AfterFunc(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*RefreshCoordinator).Start
// Source: internal/engines/codex/telemetry/loop.go:113 (VA: 0x1409f3320, Size: 512 bytes)
// Recovered signature: func(context.Context) error
func (r *RefreshCoordinator) Start(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 113
	// line 114
	if arg1 == nil {
		goto L_016f
	}
	// line 46
	// line 114
	// line 117
	// line 63
	// line 114
	// line 70
	// line 122
	// line 118
	// line 122
	// line 118
	// line 119
	if r.started != 0 {
		goto L_00a2
	}
	if r.stopped == 0 {
		goto L_00fa
	}
L_00a2:
	// line 65
	// line 120
	return
L_00fa:
	// line 122
	v1 := context.WithCancel(16, 1, arg3, arg5)
	_ = v1
	r.ctx = v1
	r.cancel = 1
	// line 123
	r.started = 1
	// line 124
	v2 := r.armLocked(1, r.cancel, arg5)
	_ = v2
	// line 125
	return
L_016f:
	// line 65
	// line 115
	return
	return
	// line 113
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*RefreshCoordinator).Start.deferwrap1
// Source: internal/engines/codex/telemetry/loop.go:118 (VA: 0x1409fed20, Size: 64 bytes)
func _RefreshCoordinator_Start_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 118
	// line 65
	// line 194
	// line 195
	// line 198
	// line 118
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*RefreshCoordinator).RequestAll
// Source: internal/engines/codex/telemetry/loop.go:127 (VA: 0x1409f3520, Size: 256 bytes)
// Recovered signature: func() RefreshReceipt
func (r *RefreshCoordinator) RequestAll(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 127
	v1 := r.request("manual_all", 10)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*RefreshCoordinator).RequestSingle
// Source: internal/engines/codex/telemetry/loop.go:128 (VA: 0x1409f3620, Size: 416 bytes)
// Recovered signature: func(string) RefreshReceipt
func (r *RefreshCoordinator) RequestSingle(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 128
	// line 130
	// line 128
	// line 129
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 130
	// line 131
	return
	// line 133
	v3 := r.request(13)
	_ = v3
	return
	// line 128
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*RefreshCoordinator).IsBusy
// Source: internal/engines/codex/telemetry/loop.go:135 (VA: 0x1409f37c0, Size: 224 bytes)
// Recovered signature: func() bool
func (r *RefreshCoordinator) IsBusy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 135
	// line 46
	// line 63
	// line 136
	// line 63
	if 1 != nil {
		goto L_004b
	}
	// line 70
	// line 137
L_004b:
	// line 138
	if r.busy == 0 {
		goto L_0078
	}
	goto L_0092
L_0078:
	if r.singles == nil {
		goto L_008a
	}
	goto L_008c
L_008a:
L_008c:
L_0092:
	return
	return
	// line 135
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*RefreshCoordinator).IsBusy.deferwrap1
// Source: internal/engines/codex/telemetry/loop.go:137 (VA: 0x1409fed60, Size: 64 bytes)
func _RefreshCoordinator_IsBusy_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 137
	// line 65
	// line 194
	// line 195
	// line 198
	// line 137
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*RefreshCoordinator).CooldownUntil
// Source: internal/engines/codex/telemetry/loop.go:141 (VA: 0x1409f38a0, Size: 256 bytes)
// Recovered signature: func() time.Time
func (r *RefreshCoordinator) CooldownUntil(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 141
	// line 46
	// line 63
	// line 142
	// line 63
	if 1 != nil {
		goto L_0056
	}
	// line 70
	// line 143
L_0056:
	// line 144
	return
	return
	// line 141
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*RefreshCoordinator).CooldownUntil.deferwrap1
// Source: internal/engines/codex/telemetry/loop.go:143 (VA: 0x1409feda0, Size: 64 bytes)
func _RefreshCoordinator_CooldownUntil_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 143
	// line 65
	// line 194
	// line 195
	// line 198
	// line 143
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*RefreshCoordinator).request
// Source: internal/engines/codex/telemetry/loop.go:146 (VA: 0x1409f39a0, Size: 2432 bytes)
func (r *RefreshCoordinator) request(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 146
	// line 63
	// line 146
	// line 46
	// line 63
	// line 147
	// line 63
	if 1 != nil {
		goto L_00bc
	}
	// line 70
	// line 160
	// line 164
	// line 160
	// line 148
L_00bc:
	if r.stopped == 0 {
		goto L_0124
	}
	// line 149
	// line 65
	// line 194
	// line 195
	if r.stopped == 0 {
		goto L_00e0
	}
	// line 198
L_00e0:
	// line 150
	return
L_0124:
	// line 152
	// line 153
	// line 65
	// line 194
	// line 195
	// line 198
	// line 154
	return
	// line 156
	// line 157
	// line 65
	// line 194
	// line 195
	// line 198
	// line 158
	return
	// line 160
	if arg2 != 4 {
		goto L_02bc
	}
	if r.epoch == arg5 {
		goto L_02cc
	}
	// line 161
	// line 65
	// line 194
	// line 195
	if r.epoch == arg5 {
		goto L_0269
	}
	// line 198
L_0269:
	// line 162
	return
	// line 164
	// line 160
	goto L_02cc
L_02bc:
	// line 164
L_02cc:
	if r.busy == 0 {
		goto L_02e6
	}
	goto L_036e
L_02e6:
	if arg2 != 13 {
		goto L_0362
	}
	goto L_036e
	// line 194
	// line 164
	goto L_036e
	goto L_036e
	goto L_036e
L_0362:
L_036e:
	if 0 != nil {
		goto L_03a5
	}
	if arg2 != 13 {
		goto L_038e
	}
L_038e:
	if r.singles == nil {
		goto L_039c
	}
	goto L_03a0
L_039c:
L_03a0:
	if 0 <= nil {
		goto L_0402
	}
L_03a5:
	// line 165
	// line 65
	// line 194
	// line 195
	if 0 == nil {
		goto L_03b9
	}
	// line 198
L_03b9:
	// line 166
	return
L_0402:
	// line 168
	v1 := r.cooldown.Before()
	_ = v1
	if v1 == nil {
		goto L_059d
	}
	// line 169
	// line 160
	// line 170
	if arg2 != 4 {
		goto L_0515
	}
	// line 171
	v2 := r.cooldown.Sub()
	_ = v2
	v3 := r.armLocked(v2)
	_ = v3
	// line 194
	// line 169
L_0515:
	// line 173
	// line 65
	// line 194
	// line 195
	// line 198
	// line 169
	// line 174
	return
L_059d:
	// line 176
	// line 177
	// line 164
	// line 178
	if arg2 != 13 {
		goto L_0670
	}
	// line 179
	if r.singles != 0 {
		goto L_0633
	}
	// line 180
	goto L_062c
L_062c:
	r.singles = r
	// line 182
L_0633:
	// line 186
	// line 190
	// line 182
	goto L_067c
L_0670:
	// line 190
	// line 184
	r.busy = 1
L_067c:
	// line 186
	if r.timer == nil {
		goto L_06db
	}
	// line 187
	// line 188
	r.timer = 0
	// line 190
L_06db:
	// line 192
	// line 191
	// line 192
	v4 := arg4.Add(1, r.singles, arg1)
	_ = v4
	// line 193
	// line 65
	// line 194
	// line 195
	// line 198
	// line 195
	// line 196
	// line 198
	v5 := new(struct{})
	_ = v5
	goto L_07f0
L_07f0:
	// line 225
	return
	// line 146
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*RefreshCoordinator).request.func1
// Source: internal/engines/codex/telemetry/loop.go:198 (VA: 0x1409fede0, Size: 1120 bytes)
func _RefreshCoordinator_request_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 198
	// line 199
	// line 198
	// line 199
	// line 198
	// line 199
	// line 200
	// line 201
	// line 202
	// line 204
	// line 205
	// line 63
	// line 207
	// line 63
	if 1 == nil {
		goto L_0253
	}
	// line 198
	// line 46
	goto L_026f
L_0253:
	// line 70
	// line 198
	// line 211
L_026f:
	// line 208
	// line 209
	// line 213
	// line 209
	goto L_02c7
	// line 211
L_02c7:
	// line 213
	var recv1 any
	v1 := recv1.After()
	_ = v1
	if v1 == nil {
		goto L_0358
	}
	// line 214
	goto L_0360
L_0358:
	// line 216
L_0360:
	goto L_0386
L_0386:
	goto L_03a5
L_03a5:
	if 0 != nil {
		goto L_040d
	}
	// line 217
	// line 218
	var recv2 any
	v2 := recv2.Sub()
	_ = v2
	// line 221
	var recv3 any
	v3 := recv3.armLocked()
	_ = v3
	// line 194
L_040d:
	// line 223
	// line 65
	// line 194
	// line 195
	if v2 == nil {
		goto L_0425
	}
	// line 198
L_0425:
	// line 224
	return
	return
	// line 198
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*RefreshCoordinator).request.func1.deferwrap1
// Source: internal/engines/codex/telemetry/loop.go:199 (VA: 0x1409ff240, Size: 64 bytes)
func _RefreshCoordinator_request_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 199
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 199
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*RefreshCoordinator).armLocked
// Source: internal/engines/codex/telemetry/loop.go:227 (VA: 0x1409f4320, Size: 256 bytes)
// Recovered signature: func(time.Duration)
func (r *RefreshCoordinator) armLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 227
	// line 230
	// line 228
	r.epoch = r.epoch
	// line 230
	if r.timer == nil {
		goto L_0045
	}
	// line 231
L_0045:
	// line 233
	goto L_0082
L_0082:
	// line 234
	return
	// line 227
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*RefreshCoordinator).armLocked.func1
// Source: internal/engines/codex/telemetry/loop.go:233 (VA: 0x1409ff280, Size: 64 bytes)
func _RefreshCoordinator_armLocked_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 233
	var recv1 any
	v1 := recv1.request("auto", 4)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*RefreshCoordinator).Stop
// Source: internal/engines/codex/telemetry/loop.go:235 (VA: 0x1409f4420, Size: 256 bytes)
// Recovered signature: func()
func (r *RefreshCoordinator) Stop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 235
	// line 236
	if r == nil {
		goto L_00e3
	}
	// line 239
	// line 46
	// line 236
	// line 63
	// line 70
	// line 240
	r.stopped = 1
	// line 241
	// line 242
	if r.timer == nil {
		goto L_00a1
	}
	// line 243
	// line 244
	r.timer = 0
	// line 246
L_00a1:
	if r.cancel == nil {
		goto L_00b4
	}
	// line 247
	// line 194
L_00b4:
	// line 249
	// line 65
	// line 194
	// line 195
	if r.cancel == nil {
		goto L_00d1
	}
	// line 198
	// line 250
L_00d1:
	v1 := r.Wait(-1, arg3, r.timer, arg5)
	_ = v1
	// line 251
	return
L_00e3:
	// line 237
	return
	// line 235
	goto L_0000
	return
}
