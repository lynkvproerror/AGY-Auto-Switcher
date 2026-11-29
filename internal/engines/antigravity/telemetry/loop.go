// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/telemetry/loop.go).
package telemetry

import (
	"context"
	"sync"
	"time"
)

// AutoTelemetryLoop size=128 bytes
type AutoTelemetryLoop struct {
	pool         *TelemetryPool            // +0x0
	interval     time.Duration             // +0x8
	isRefreshing atomic.Bool               // +0x10
	running      atomic.Bool               // +0x14
	triggerChan  chan struct{}             // +0x18
	stopChan     chan struct{}             // +0x20
	doneChan     chan struct{}             // +0x28
	stopOnce     sync.Once                 // +0x30
	ctx          context.Context           // +0x40
	cancel       context.CancelFunc        // +0x50
	onUpdate     func([]*AccountQuotaData) // +0x58
	onUpdateMu   sync.RWMutex              // +0x60
	mu           sync.Mutex                // +0x78
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).Interval
// Source: internal/engines/antigravity/telemetry/loop.go:58 (VA: 0x140618380, Size: 32 bytes)
// Recovered signature: func() time.Duration
func (r *AutoTelemetryLoop) Interval(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 58
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).IsRunning
// Source: internal/engines/antigravity/telemetry/loop.go:63 (VA: 0x1406183a0, Size: 32 bytes)
// Recovered signature: func() bool
func (r *AutoTelemetryLoop) IsRunning(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 63
	// line 19
	// line 63
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).IsRefreshing
// Source: internal/engines/antigravity/telemetry/loop.go:68 (VA: 0x1406183c0, Size: 32 bytes)
// Recovered signature: func() bool
func (r *AutoTelemetryLoop) IsRefreshing(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 68
	// line 19
	// line 68
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).SetUpdateCallback
// Source: internal/engines/antigravity/telemetry/loop.go:72 (VA: 0x1406183e0, Size: 224 bytes)
// Recovered signature: func(func([]*AccountQuotaData))
func (r *AutoTelemetryLoop) SetUpdateCallback(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 72
	// line 76
	// line 72
	// line 73
	// line 74
	// line 73
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 74
	// line 75
	goto L_0088
L_0088:
	r.onUpdate = arg1
	// line 76
	return
	return
	// line 72
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).SetUpdateCallback.deferwrap1
// Source: internal/engines/antigravity/telemetry/loop.go:74 (VA: 0x14061f0c0, Size: 64 bytes)
func _AutoTelemetryLoop_SetUpdateCallback_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 74
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).Start
// Source: internal/engines/antigravity/telemetry/loop.go:79 (VA: 0x1406184c0, Size: 672 bytes)
// Recovered signature: func(context.Context) error
func (r *AutoTelemetryLoop) Start(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 79
	// line 63
	// line 79
	// line 63
	// line 80
	// line 63
	// line 46
	// line 70
	// line 90
	// line 81
	// line 87
	// line 81
	// line 19
	// line 83
	if r.running != nil {
		goto L_022a
	}
	// line 87
	// line 90
	v1 := context.WithCancel(arg1, arg2, arg3, r.running, arg5)
	_ = v1
	r.ctx = v1
	r.cancel = arg2
	// line 91
	goto L_0132
L_0132:
	// line 92
	goto L_016c
L_016c:
	// line 93
	goto L_01a3
L_01a3:
	// line 94
	r.stopOnce = 0
	// line 95
	// line 22
	// line 97
	goto L_01fc
L_01fc:
	// line 98
	// line 87
	return
L_022a:
	// line 84
	return
	return
	// line 79
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).Start.deferwrap1
// Source: internal/engines/antigravity/telemetry/loop.go:81 (VA: 0x14061f140, Size: 64 bytes)
func _AutoTelemetryLoop_Start_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 81
	// line 65
	// line 194
	// line 195
	// line 198
	// line 81
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).Start.gowrap2
// Source: internal/engines/antigravity/telemetry/loop.go:97 (VA: 0x14061f100, Size: 64 bytes)
func _AutoTelemetryLoop_Start_gowrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 97
	v1 := arg1.run(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).run
// Source: internal/engines/antigravity/telemetry/loop.go:101 (VA: 0x140618760, Size: 640 bytes)
// Recovered signature: func()
func (r *AutoTelemetryLoop) run(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 101
	// line 113
	// line 101
	// line 102
	// line 103
	// line 105
	v1 := time.NewTicker(r.interval, arg1, _AutoTelemetryLoop_run_deferwrap2, arg3, arg4, arg5)
	_ = v1
	// line 106
	// line 111
	v2 := r.poll(_AutoTelemetryLoop_run_deferwrap3, arg3, arg4, arg5)
	_ = v2
L_00e5:
	// line 115
	// line 117
	// line 120
	// line 122
	// line 114
	// line 115
	// line 117
	// line 120
	// line 122
	// line 114
	// line 122
	// line 120
	// line 117
	// line 118
	v3 := v1.Reset(r.interval, r, 4, 1)
	_ = v3
	// line 119
	v4 := r.poll(4, 1)
	_ = v4
	// line 117
	goto L_00e5
	// line 116
	v5 := r.poll(4, 1)
	_ = v5
	// line 115
	goto L_00e5
	// line 121
	return
	// line 123
	return
	return
	// line 101
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).run.deferwrap1
// Source: internal/engines/antigravity/telemetry/loop.go:102 (VA: 0x14061f1e0, Size: 64 bytes)
func _AutoTelemetryLoop_run_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 102
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).run.deferwrap2
// Source: internal/engines/antigravity/telemetry/loop.go:103 (VA: 0x14061f1c0, Size: 32 bytes)
func _AutoTelemetryLoop_run_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 103
	// line 22
	// line 103
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).run.deferwrap3
// Source: internal/engines/antigravity/telemetry/loop.go:106 (VA: 0x14061f180, Size: 64 bytes)
func _AutoTelemetryLoop_run_deferwrap3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 106
	// line 54
	// line 60
	v1 := time.stopTimer(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 106
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).poll
// Source: internal/engines/antigravity/telemetry/loop.go:128 (VA: 0x1406189e0, Size: 416 bytes)
// Recovered signature: func()
func (r *AutoTelemetryLoop) poll(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 128
	// line 130
	// line 29
	// line 130
	if 1 == nil {
		goto L_016e
	}
	// line 133
	// line 135
	// line 136
	// line 139
	v1 := context.WithTimeout(r.ctx, 60000000000, arg3, arg4, arg5)
	_ = v1
	// line 140
	// line 142
	v2 := r.pool.PollAll(v1, arg3, arg4, arg5)
	_ = v2
	// line 143
	// line 136
	if arg5 != nil {
		goto L_014a
	}
	// line 142
	// line 144
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0105
	}
	// line 74
	v3 := sync.runtime_SemacquireRWMutexR(v2, r, 1, arg5)
	_ = v3
	// line 148
	// line 145
L_0105:
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0140
	}
	// line 145
	// line 146
	// line 122
	v4 := v2.rUnlockSlow(-1, r, arg5)
	_ = v4
	// line 148
	// line 147
	// line 148
L_0140:
	// line 147
	if r.onUpdate == nil {
		goto L_014a
	}
	// line 148
L_014a:
	// line 151
	return
L_016e:
	// line 131
	return
	return
	// line 128
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).poll.deferwrap1
// Source: internal/engines/antigravity/telemetry/loop.go:133 (VA: 0x14061f220, Size: 32 bytes)
func _AutoTelemetryLoop_poll_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 133
	// line 22
	// line 133
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).TriggerNow
// Source: internal/engines/antigravity/telemetry/loop.go:155 (VA: 0x140618b80, Size: 160 bytes)
// Recovered signature: func()
func (r *AutoTelemetryLoop) TriggerNow(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 155
	// line 156
	// line 19
	// line 156
	if r.running != nil {
		goto L_006b
	}
	// line 157
	goto L_0057
L_0057:
	// line 158
	return
L_006b:
	// line 162
	// line 166
	return
	// line 155
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).TriggerNow.gowrap1
// Source: internal/engines/antigravity/telemetry/loop.go:157 (VA: 0x14061f240, Size: 64 bytes)
func _AutoTelemetryLoop_TriggerNow_gowrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 157
	v1 := arg1.poll(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).Stop
// Source: internal/engines/antigravity/telemetry/loop.go:169 (VA: 0x140618c20, Size: 128 bytes)
// Recovered signature: func()
func (r *AutoTelemetryLoop) Stop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 169
	// line 170
	// line 19
	// line 170
	if r.running == nil {
		goto L_005b
	}
	// line 174
	// line 19
	// line 67
	if r.stopOnce != nil {
		goto L_004a
	}
	// line 170
	// line 174
	// line 69
	v1 := r.doSlow(arg1, r.stopOnce, arg3, arg4, arg5)
	_ = v1
	// line 181
L_004a:
	// line 182
	return
L_005b:
	// line 171
	return
	// line 169
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AutoTelemetryLoop).Stop.func1
// Source: internal/engines/antigravity/telemetry/loop.go:174 (VA: 0x14061f280, Size: 96 bytes)
func _AutoTelemetryLoop_Stop_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 174
	// line 175
	// line 174
	// line 176
	// line 178
	// line 179
	return
	// line 174
	goto L_0000
	return
}
