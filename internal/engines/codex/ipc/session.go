// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/ipc/session.go).
package ipc

import (
	"context"
	json "encoding/json/v2"
	"fmt"
	"github.com/google/uuid"
	"time"
)

// Session size=32 bytes
type Session struct {
	client     *Client     // +0x0
	connection *Connection // +0x8
	clientID   string      // +0x10
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Session).ClientID
// Source: internal/engines/codex/ipc/session.go:22 (VA: 0x140645960, Size: 32 bytes)
// Recovered signature: func() string
func (r *Session) ClientID(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 22
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Session).DiscoverOwner
// Source: internal/engines/codex/ipc/session.go:23 (VA: 0x140645980, Size: 896 bytes)
// Recovered signature: func(context.Context, string) (string, error)
func (r *Session) DiscoverOwner(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 23
	// line 26
	// line 14
	v1 := uuid.NewString(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 24
	// line 25
	v2 := r.connection.request(arg1, arg2, 1500000000, arg4, arg5)
	_ = v2
	// line 26
	// line 29
	// line 30
	return
	// line 32
	// line 29
	// line 32
	goto L_0244
	// line 29
	// line 32
	goto L_0244
	// line 29
	// line 32
	goto L_0244
	// line 29
	// line 32
	goto L_0244
	// line 29
L_0244:
	// line 32
	// line 33
	return
	// line 35
	// line 26
	v3 := fmt.errorf("owner discovery failed: %s", 26, 1)
	_ = v3
	if v3 != nil {
		goto L_0306
	}
	// line 31
	// line 65
	// line 35
L_0306:
	return
	// line 27
	return
	// line 23
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Session).ReadThreadState
// Source: internal/engines/codex/ipc/session.go:37 (VA: 0x140645d00, Size: 2848 bytes)
// Recovered signature: func(context.Context, string, string, ...string) (ThreadState, error)
func (r *Session) ReadThreadState(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 37
	// line 39
	// line 37
	// line 38
	s1 := arg3 + arg4 + arg3 + 1 + arg5 + arg6 + arg7
	_ = s1
	v2 := r.connection.register(s1, arg3, 1, arg5)
	_ = v2
	// line 39
	if arg3 != nil {
		goto L_0a29
	}
	// line 38
	// line 42
	// line 43
	// line 44
	v3 := r.connection.write(arg1, arg2, arg5)
	_ = v3
	if v3 != nil {
		goto L_099e
	}
	// line 47
	// line 53
	v4 := time.NewTimer(5000000000, r, arg5)
	_ = v4
	// line 54
	// line 56
	// line 58
	// line 60
	// line 62
	// line 55
	// line 56
	// line 58
	// line 60
	// line 62
	// line 55
	// line 62
	if arg2 != nil {
		goto L_080b
	}
	// line 63
	// line 62
	// line 63
	// line 66
	v5 := new(struct{})
	_ = v5
	// line 67
	// line 111
	v6 := json.Unmarshal(v5, 1)
	_ = v6
	// line 67
	if v6 != nil {
		goto L_0730
	}
	// line 70
	// line 186
	v7 := json.Marshal("&", 1)
	_ = v7
	// line 71
	if 1 == nil {
		goto L_05b7
	}
	// line 72
	// line 76
	// line 72
	// line 76
	return
L_05b7:
	// line 74
	v8 := DecodeThreadState(1, "&")
	_ = v8
	// line 76
	// line 74
	// line 76
	return
L_0730:
	// line 68
	// line 76
	// line 68
	// line 76
	return
	// line 64
	// line 76
	// line 64
	// line 76
	return
L_080b:
	// line 60
	if "&" == 1 {
		goto L_091e
	}
	// line 58
	if "&" != 2 {
		goto L_0896
	}
	// line 59
	// line 76
	// line 59
	// line 76
	return
L_0896:
	// line 57
	// line 76
	// line 57
	// line 76
	return
L_091e:
	// line 61
	v9 := r.connection.connectionError(r)
	_ = v9
	// line 76
	// line 61
	// line 76
	return
L_099e:
	// line 45
	// line 76
	// line 45
	// line 76
	return
	// line 42
	// line 76
	return
L_0a29:
	// line 40
	// line 76
	// line 40
	// line 76
	return
	// line 37
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Session).ReadThreadState.func1
// Source: internal/engines/codex/ipc/session.go:47 (VA: 0x14064b5a0, Size: 320 bytes)
func _Session_ReadThreadState_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 47
	// line 48
	// line 49
	v1 := context.WithTimeout(arg1, 2000000000, arg3, arg5)
	_ = v1
	// line 50
	// line 51
	v2 := v1.write(arg5)
	_ = v2
	// line 52
	return
	return
	// line 47
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Session).ReadThreadState.deferwrap1
// Source: internal/engines/codex/ipc/session.go:54 (VA: 0x14064b560, Size: 64 bytes)
func _Session_ReadThreadState_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 54
	// line 86
	// line 89
	v1 := time.stopTimer(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 54
	return
	// line 87
	// line 54
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Session).SendTurnStart
// Source: internal/engines/codex/ipc/session.go:77 (VA: 0x140646820, Size: 736 bytes)
// Recovered signature: func(context.Context, string, string, string) error
func (r *Session) SendTurnStart(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	// line 79
	// line 14
	v1 := uuid.NewString(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 78
	goto L_0113
L_0113:
	// line 79
	v2 := r.connection.write(arg1, arg2, arg5)
	_ = v2
	return
	// line 77
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Session).SendContinuation
// Source: internal/engines/codex/ipc/session.go:81 (VA: 0x140646b00, Size: 160 bytes)
// Recovered signature: func(context.Context, string, string) error
func (r *Session) SendContinuation(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 81
	// line 82
	v1 := r.SendTurnStart(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	// line 81
	goto L_0000
	return
}
