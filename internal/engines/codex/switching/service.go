// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/switching/service.go).
package switching

import (
	"as-auto-switcher/internal/engines/codex/model"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Gate interface {
	TryExecute() // sig: (func(bool) error) (bool, error)
}

type SessionCollector interface {
	Capture() // sig: (context.Context, model.CaptureRequest) (model.SessionSnapshot, error)
}

type PromptDispatcher interface {
	Dispatch() // sig: (context.Context, model.SessionSnapshot, func(model.SwitchProgress)) (model.DispatchReport, error)
}

type RuntimeConnection interface {
	ResetConnection() // sig: () error
}

type CredentialReloader interface {
	PrepareSwitch()     // sig: (context.Context, string) (model.PreparedTarget, error)
	SwitchCredentials() // sig: (context.Context, model.PreparedTarget, model.SessionSnapshot) (model.CredentialSwitchResult, error)
}

// Service size=192 bytes
type Service struct {
	cfg      Config             // +0x0
	ctx      context.Context    // +0x78
	cancel   context.CancelFunc // +0x88
	mu       sync.Mutex         // +0x90
	closed   bool               // +0x98
	wg       sync.WaitGroup     // +0xa0
	busy     atomic.Bool        // +0xb0
	sequence atomic.Uint64      // +0xb8
}

// Config size=120 bytes
type Config struct {
	AppContext context.Context                            // +0x0
	Gate       Gate                                       // +0x10
	Reloader   CredentialReloader                         // +0x20
	Collector  SessionCollector                           // +0x30
	Dispatcher PromptDispatcher                           // +0x40
	Runtime    RuntimeConnection                          // +0x50
	Now        func() time.Time                           // +0x60
	Wait       func(context.Context, time.Duration) error // +0x68
	OnProgress func(model.SwitchProgress)                 // +0x70
}

// Symbol: as-auto-switcher/internal/engines/codex/switching.NewService
// Source: internal/engines/codex/switching/service.go:49 (VA: 0x140a15bc0, Size: 480 bytes)
func NewService(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 49
	// line 50
	// line 53
	// line 54
	// line 56
	// line 57
	// line 59
	v1 := context.WithCancel(arg2, arg3, arg4, arg5)
	_ = v1
	// line 60
	v2 := new(struct{})
	_ = v2
	return
	// line 65
	// line 51
	return
	// line 49
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/switching.wait
// Source: internal/engines/codex/switching/service.go:62 (VA: 0x140a15da0, Size: 384 bytes)
func wait(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 62
	// line 68
	// line 62
	// line 63
	v1 := time.NewTimer(arg2, arg1, arg3, arg4, arg5)
	_ = v1
	// line 64
	// line 66
	// line 68
	// line 65
	// line 66
	// line 68
	// line 65
	// line 68
	if arg1 != nil {
		goto L_00f5
	}
	// line 69
	return
L_00f5:
	// line 67
	return
	return
	// line 62
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/switching.wait.deferwrap1
// Source: internal/engines/codex/switching/service.go:64 (VA: 0x140a16ce0, Size: 64 bytes)
func _wait_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 64
	// line 86
	// line 89
	v1 := time.stopTimer(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 64
	return
	// line 87
	// line 64
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/switching.(*Service).IsBusy
// Source: internal/engines/codex/switching/service.go:72 (VA: 0x140a15f20, Size: 32 bytes)
// Recovered signature: func() bool
func (r *Service) IsBusy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 72
	// line 19
	// line 72
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/switching.(*Service).Close
// Source: internal/engines/codex/switching/service.go:73 (VA: 0x140a15f40, Size: 192 bytes)
// Recovered signature: func() error
func (r *Service) Close(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 73
	// line 63
	// line 46
	// line 63
	// line 74
	// line 63
	if 1 != nil {
		goto L_004a
	}
	// line 70
	// line 75
L_004a:
	r.closed = 1
	// line 76
	// line 77
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_0084
	}
	// line 198
	// line 78
L_0084:
	v1 := r.Wait(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 79
	return
	// line 73
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/switching.(*Service).Run
// Source: internal/engines/codex/switching/service.go:84 (VA: 0x140a16000, Size: 3296 bytes)
// Recovered signature: func(context.Context, model.SwitchRequest) (model.SwitchResult, error)
func (r *Service) Run(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 84
	// line 85
	// line 84
	v1 := new(struct{})
	_ = v1
	// line 85
	if arg1 == nil {
		goto L_0073
	}
	// line 88
	// line 85
	goto L_0081
L_0073:
L_0081:
	// line 88
	if arg2 != nil {
		goto L_0b75
	}
	// line 91
	goto L_00f3
L_00f3:
	// line 92
	goto L_0192
L_0192:
	// line 46
	// line 93
	// line 63
	if 1 != nil {
		goto L_021f
	}
	// line 70
L_021f:
	// line 94
	if arg2 == nil {
		goto L_0375
	}
	// line 95
	// line 65
	// line 194
	// line 195
	if arg2 == nil {
		goto L_0273
	}
	// line 198
L_0273:
	// line 82
	v2 := new(struct{})
	_ = v2
	goto L_02e8
L_02e8:
	// line 96
	// line 194
	// line 96
	// line 194
	return
L_0375:
	// line 98
	if r.closed == 0 {
		goto L_038d
	}
	goto L_03ac
L_038d:
	// line 194
L_03ac:
	// line 98
	// line 99
	// line 65
	// line 194
	// line 195
	// line 198
	// line 100
	// line 82
	v3 := new(struct{})
	_ = v3
	goto L_0464
L_0464:
	// line 100
	// line 194
	// line 100
	// line 194
	return
	// line 102
	var recv4 any
	v4 := recv4.Add(1, arg5)
	_ = v4
	// line 103
	// line 65
	// line 194
	// line 195
	// line 198
	// line 104
	// line 29
	// line 105
	// line 108
	// line 109
	// line 189
	// line 182
	// line 183
	// line 1461
	// line 177
	// line 1461
	// line 195
	// line 109
	// line 195
	// line 109
	v5 := fmt.Sprintf("%d-%d", 5, 2, arg5)
	_ = v5
	// line 110
	goto L_0726
L_0726:
	// line 117
	v6 := new(struct{})
	_ = v6
	// line 190
	// line 117
	// line 82
	v7 := new(struct{})
	_ = v7
	goto L_08c7
L_08c7:
	// line 191
	// line 194
	// line 191
	// line 194
	return
	// line 193
	// line 194
	// line 193
	// line 194
	return
	// line 65
	// line 82
	v8 := new(struct{})
	_ = v8
	goto L_0a76
L_0a76:
	// line 106
	// line 194
	// line 106
	// line 194
	return
	// line 104
	// line 194
	return
L_0b75:
	// line 88
	// line 82
	v9 := new(struct{})
	_ = v9
	goto L_0bf7
L_0bf7:
	// line 89
	// line 194
	// line 89
	// line 194
	return
	// line 84
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/switching.(*Service).Run.deferwrap1
// Source: internal/engines/codex/switching/service.go:104 (VA: 0x140a18ae0, Size: 64 bytes)
func _Service_Run_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 104
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 104
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/switching.(*Service).Run.deferwrap2
// Source: internal/engines/codex/switching/service.go:108 (VA: 0x140a18ac0, Size: 32 bytes)
func _Service_Run_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 108
	// line 22
	// line 108
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/switching.(*Service).Run.func1
// Source: internal/engines/codex/switching/service.go:110 (VA: 0x140a18a00, Size: 192 bytes)
func _Service_Run_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 110
	// line 111
	// line 112
	// line 113
	// line 114
	// line 116
	return
	// line 110
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/switching.(*Service).Run.func2
// Source: internal/engines/codex/switching/service.go:117 (VA: 0x140a16d20, Size: 7392 bytes)
func _Service_Run_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 117
	// line 120
	// line 117
	// line 120
	// line 119
	// line 120
	goto L_00a8
L_0062:
	// line 152
	// line 121
	// line 120
	// line 133
	// line 120
	// line 141
L_00a8:
	// line 120
	// line 121
	// line 120
	// line 121
	// line 124
	// line 133
	// line 124
	// line 125
	// line 133
	// line 134
	// line 139
	// line 140
	// line 141
	// line 189
	// line 182
	// line 183
	// line 1442
	// line 177
	// line 1442
	// line 141
	// line 145
	// line 141
	// line 145
	// line 142
	// line 82
	// line 141
	// line 142
	// line 145
	goto L_04b9
L_04b9:
	// line 147
	// line 145
	goto L_0550
	// line 147
	// line 145
	// line 147
L_0550:
	// line 145
	// line 147
	// line 148
	// line 152
	// line 196
	// line 153
	// line 196
	goto L_064c
L_064c:
	// line 153
	// line 162
	// line 153
	// line 154
	// line 153
	// line 155
	// line 156
	v1 := errors.As(8)
	_ = v1
	if v1 == nil {
		goto L_0bad
	}
	// line 157
	var recv2 any
	v2 := recv2.Error(8)
	_ = v2
	// line 158
	// line 157
	goto L_0925
L_0925:
	// line 158
	// line 157
	// line 120
	// line 157
	// line 120
	// line 157
	// line 120
	// line 158
	goto L_0062
	// line 124
	// line 126
	// line 127
	v3 := errors.As(8)
	_ = v3
	if v3 == nil {
		goto L_14bd
	}
	// line 128
	var recv4 any
	v4 := recv4.Error(8)
	_ = v4
	// line 129
	// line 128
	goto L_0b0c
L_0b0c:
	// line 129
	// line 128
	// line 120
	// line 128
	// line 120
	// line 128
	// line 120
	// line 129
	goto L_0062
L_0bad:
	// line 160
	return
	// line 162
	// line 163
	// line 164
	// line 167
	// line 267
	// line 167
	// line 170
	// line 171
	var recv5 any
	v5 := recv5.Add(10000000000, "settling")
	_ = v5
	v6 := v5.Sub()
	_ = v6
	if v6 <= nil {
		goto L_0d94
	}
	// line 172
	// line 200
	// line 173
	// line 200
	// line 201
	goto L_19a4
L_0d94:
	// line 177
	// line 200
	// line 178
	// line 200
	// line 201
	goto L_1660
	// line 196
	// line 181
	// line 196
	goto L_0eaa
L_0eaa:
	// line 181
	// line 182
	// line 181
	// line 182
	// line 183
	// line 186
	return
	// line 82
	v7 := new(struct{})
	_ = v7
	goto L_120d
L_120d:
	// line 184
	return
	// line 65
	// line 82
	v8 := new(struct{})
	_ = v8
	goto L_12eb
L_12eb:
	// line 168
	return
	// line 165
	return
	// line 148
	// line 82
	v9 := new(struct{})
	_ = v9
	goto L_13b5
L_13b5:
	// line 149
	return
	// line 82
	v10 := new(struct{})
	_ = v10
	goto L_1463
L_1463:
	// line 143
	return
	// line 135
	// line 136
	// line 137
	return
L_14bd:
	// line 131
	return
	// line 121
	// line 82
	v11 := new(struct{})
	_ = v11
	goto L_156d
L_156d:
	// line 122
	return
	// line 188
	v12 := new(struct{})
	_ = v12
	goto L_1618
L_1618:
	return
L_162f:
	// line 202
	// line 201
L_1660:
	// line 202
	// line 200
	// line 201
	// line 202
	// line 82
	// line 202
	// line 82
	// line 202
	// line 200
	// line 82
	// line 201
	// line 202
	goto L_162f
	// line 178
	// line 82
	v13 := new(struct{})
	_ = v13
	goto L_194c
L_194c:
	// line 179
	return
L_1973:
	// line 202
	// line 201
L_19a4:
	// line 202
	// line 200
	// line 201
	// line 202
	// line 82
	// line 202
	// line 82
	// line 202
	// line 200
	// line 82
	// line 201
	// line 202
	goto L_1973
	// line 173
	// line 82
	v14 := new(struct{})
	_ = v14
	goto L_1c92
L_1c92:
	// line 174
	return
	// line 117
	goto L_0000
	return
}
