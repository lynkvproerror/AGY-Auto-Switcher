// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/ipc/connection.go).
package ipc

import (
	"context"
	json "encoding/json/v2"
	"github.com/google/uuid"
	"time"
)

// Client size=72 bytes
type Client struct {
	ctx      context.Context // +0x0
	dialer   PipeDialerFunc  // +0x10
	mu       sync.Mutex      // +0x18
	conn     *Connection     // +0x20
	clientID string          // +0x28
	closed   bool            // +0x38
	done     chan struct{}   // +0x40
}

// Connection size=80 bytes
type Connection struct {
	handle    io.ReadWriteCloser          // +0x0
	writeMu   sync.Mutex                  // +0x10
	mu        sync.Mutex                  // +0x18
	requests  map[string]chan frameResult // +0x20
	snapshots map[string]chan frameResult // +0x28
	done      chan struct{}               // +0x30
	readDone  chan struct{}               // +0x38
	err       error                       // +0x40
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.newConnection
// Source: internal/engines/codex/ipc/connection.go:29 (VA: 0x1406428e0, Size: 416 bytes)
func newConnection(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 29
	// line 32
	// line 30
	goto L_007d
L_007d:
	goto L_00b0
L_00b0:
	goto L_010a
L_010a:
	// line 31
	goto L_0153
L_0153:
	// line 32
	return
	// line 29
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.newConnection.gowrap1
// Source: internal/engines/codex/ipc/connection.go:31 (VA: 0x14064ace0, Size: 64 bytes)
func _newConnection_gowrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 31
	v1 := arg1.readLoop(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).fail
// Source: internal/engines/codex/ipc/connection.go:34 (VA: 0x140642a80, Size: 704 bytes)
// Recovered signature: func(error)
func (r *Connection) fail(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 34
	// line 63
	// line 46
	// line 63
	// line 35
	// line 63
	// line 70
	// line 40
	// line 198
	// line 40
	// line 36
	if r.err != 0 {
		goto L_00e7
	}
	// line 40
	r.err = arg1
	// line 41
	// line 42
	goto L_014f
L_00e7:
	// line 37
	// line 65
	// line 194
	// line 195
	// line 198
	// line 38
	return
	// line 42
	// line 44
	// line 42
L_014f:
	// line 48
	goto L_01d7
	// line 50
	// line 48
L_01d7:
	// line 54
	goto L_0210
L_0210:
	// line 55
	goto L_0244
L_0244:
	// line 56
	// line 65
	// line 194
	// line 195
	// line 198
	// line 57
	// line 58
	return
	// line 34
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).readLoop
// Source: internal/engines/codex/ipc/connection.go:60 (VA: 0x140642d40, Size: 1376 bytes)
// Recovered signature: func()
func (r *Connection) readLoop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 60
	// line 62
	// line 60
	// line 61
	// line 62
	goto L_0069
L_0066:
	// line 63
L_0069:
	goto L_04d9
L_008b:
	v1 := ReadFrame(arg5)
	_ = v1
	// line 64
	// line 63
	// line 68
	v2 := new(struct{})
	_ = v2
	// line 111
	v3 := json.Unmarshal(v1, v2, arg5)
	_ = v3
	// line 75
	if v3 == nil {
		goto L_0125
	}
	// line 63
	// line 76
	goto L_0066
L_0125:
	// line 78
	// line 88
	// line 86
	// line 46
	// line 63
	if 1 != nil {
		goto L_01a5
	}
	// line 70
	// line 88
	// line 194
	// line 198
L_01a5:
	// line 88
	goto L_01fa
	// line 89
	// line 91
	// line 194
	// line 198
	// line 89
	goto L_01fa
L_01fa:
	// line 91
	goto L_0273
	// line 194
	// line 198
	// line 91
	// line 94
	// line 91
	goto L_0273
	goto L_0273
	goto L_0273
L_0273:
	if 0 == nil {
		goto L_0340
	}
	goto L_02db
	// line 92
	// line 194
	// line 198
	// line 91
	// line 94
L_02db:
	// line 91
	// line 92
	s4 := 1 + r.snapshots
	_ = s4
	// line 194
	// line 198
L_0340:
	// line 94
	// line 96
	// line 194
	// line 198
	// line 100
	// line 65
	// line 194
	// line 195
	// line 198
	// line 63
	// line 198
	goto L_0066
	// line 79
	goto L_0408
L_0408:
	// line 83
	// line 79
	goto L_0488
L_0488:
	// line 63
	// line 84
	goto L_0066
	// line 65
	v5 := r.fail()
	_ = v5
	// line 66
	return
L_04d9:
	// line 63
	goto L_008b
	goto L_008b
	return
	// line 60
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).readLoop.deferwrap1
// Source: internal/engines/codex/ipc/connection.go:61 (VA: 0x14064af60, Size: 64 bytes)
func _Connection_readLoop_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 61
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).readLoop.gowrap2
// Source: internal/engines/codex/ipc/connection.go:79 (VA: 0x14064ad20, Size: 64 bytes)
func _Connection_readLoop_gowrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 79
	// line 83
	return
	// line 79
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).readLoop.func1
// Source: internal/engines/codex/ipc/connection.go:79 (VA: 0x14064ad60, Size: 512 bytes)
func _Connection_readLoop_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 79
	// line 83
	// line 79
	// line 80
	v1 := context.WithTimeout(arg0, arg1, 2000000000, arg3, arg4, arg5)
	_ = v1
	// line 81
	// line 82
	goto L_0117
L_0117:
	goto L_0194
L_0194:
	v2 := v1.write()
	_ = v2
	// line 83
	return
	return
	// line 79
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).write
// Source: internal/engines/codex/ipc/connection.go:103 (VA: 0x1406432a0, Size: 1216 bytes)
func (r *Connection) write(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 103
	// line 105
	// line 103
	// line 104
	// line 186
	v1 := json.Marshal(arg3, arg4, arg2, 1, arg5)
	_ = v1
	// line 105
	if 1 != nil {
		goto L_043c
	}
	// line 186
	// line 108
	// line 63
	// line 46
	// line 70
	// line 109
	// line 110
	if arg2 != nil {
		goto L_040d
	}
	// line 114
	if 0 != nil {
		goto L_03c1
	}
	// line 118
	// line 119
	goto L_01ce
L_01ce:
	// line 121
	// line 126
	// line 130
	// line 120
	// line 121
	// line 126
	// line 130
	// line 120
	// line 130
	if arg2 == nil {
		goto L_0378
	}
	// line 126
	if arg2 == 1 {
		goto L_02fe
	}
	// line 121
	// line 122
	if 1 == nil {
		goto L_02cf
	}
	// line 121
	// line 123
	v2 := r.fail(1, 3)
	_ = v2
	// line 125
L_02cf:
	return
L_02fe:
	// line 127
	v3 := r.fail(arg2, 1, 3)
	_ = v3
	// line 128
	// line 129
	return
L_0378:
	// line 131
	// line 132
	v4 := r.connectionError(3, 1)
	_ = v4
	return
L_03c1:
	// line 115
	v5 := r.connectionError(3, 1)
	_ = v5
	return
L_040d:
	// line 111
	return
L_043c:
	// line 106
	return
	return
	// line 103
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).write.deferwrap1
// Source: internal/engines/codex/ipc/connection.go:109 (VA: 0x14064b080, Size: 64 bytes)
func _Connection_write_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 109
	// line 65
	// line 194
	// line 195
	// line 198
	// line 109
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).write.func1
// Source: internal/engines/codex/ipc/connection.go:119 (VA: 0x14064afa0, Size: 224 bytes)
func _Connection_write_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 119
	goto L_006f
L_004b:
	v1 := WriteFrame()
	_ = v1
	return
L_006f:
	goto L_004b
	goto L_004b
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).connectionError
// Source: internal/engines/codex/ipc/connection.go:135 (VA: 0x140643760, Size: 224 bytes)
// Recovered signature: func() error
func (r *Connection) connectionError(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 135
	// line 63
	// line 135
	// line 63
	if 1 != nil {
		goto L_004d
	}
	// line 46
	// line 70
	// line 135
L_004d:
	return
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).connectionError.deferwrap1
// Source: internal/engines/codex/ipc/connection.go:135 (VA: 0x14064b0c0, Size: 64 bytes)
func _Connection_connectionError_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 135
	// line 65
	// line 194
	// line 195
	// line 198
	// line 135
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).register
// Source: internal/engines/codex/ipc/connection.go:136 (VA: 0x140643840, Size: 800 bytes)
func (r *Connection) register(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 136
	// line 63
	// line 136
	// line 63
	// line 137
	// line 63
	// line 46
	// line 70
	// line 146
	// line 138
	// line 146
	// line 63
	// line 138
	// line 139
	if r.err != nil {
		goto L_0285
	}
	// line 142
	// line 63
	// line 143
	// line 144
	// line 146
	if r.snapshots != nil {
		goto L_0211
	}
	// line 149
	// line 150
	goto L_0153
L_0153:
	// line 151
	goto L_01bb
L_01bb:
	return
L_0211:
	// line 65
	// line 147
	return
L_0285:
	// line 139
	// line 140
	return
	return
	// line 136
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).register.deferwrap1
// Source: internal/engines/codex/ipc/connection.go:138 (VA: 0x14064b1c0, Size: 64 bytes)
func _Connection_register_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 138
	// line 65
	// line 194
	// line 195
	// line 198
	// line 138
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).register.func1
// Source: internal/engines/codex/ipc/connection.go:151 (VA: 0x14064b100, Size: 192 bytes)
func _Connection_register_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 151
	// line 46
	// line 151
	// line 63
	if 1 != nil {
		goto L_006d
	}
	// line 151
	// line 70
	// line 151
L_006d:
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_0097
	}
	// line 198
L_0097:
	// line 151
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).request
// Source: internal/engines/codex/ipc/connection.go:153 (VA: 0x140643b60, Size: 1344 bytes)
func (r *Connection) request(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 153
	// line 155
	// line 153
	// line 154
	v1 := context.WithTimeout(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 155
	// line 156
	v2 := r.register(arg4, arg5)
	_ = v2
	// line 157
	// line 156
	// line 160
	// line 161
	v3 := r.write(v1, arg5)
	_ = v3
	if v3 != nil {
		goto L_044b
	}
	// line 164
	v4 := time.NewTimer(arg3, arg5)
	_ = v4
	// line 165
	// line 167
	// line 169
	// line 171
	// line 178
	// line 166
	// line 167
	// line 169
	// line 171
	// line 178
	// line 166
	// line 178
	// line 171
	// line 173
	// line 171
	// line 172
	// line 173
	// line 181
	// line 173
	// line 181
	return
	// line 175
	v5 := new(struct{})
	_ = v5
	// line 176
	// line 111
	v6 := json.Unmarshal(v5, 1)
	_ = v6
	// line 177
	// line 181
	// line 177
	// line 181
	return
	// line 169
	if v5 != 2 {
		goto L_03a7
	}
	// line 170
	// line 181
	// line 170
	// line 181
	return
L_03a7:
	// line 168
	// line 181
	// line 168
	// line 181
	return
	// line 179
	v7 := r.connectionError(v5, 1)
	_ = v7
	// line 181
	// line 179
	// line 181
	return
L_044b:
	// line 162
	// line 181
	// line 162
	// line 181
	return
	// line 158
	// line 181
	// line 158
	// line 181
	return
	// line 155
	// line 181
	return
	// line 153
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Connection).request.deferwrap1
// Source: internal/engines/codex/ipc/connection.go:165 (VA: 0x14064b200, Size: 64 bytes)
func _Connection_request_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 165
	// line 86
	// line 89
	v1 := time.stopTimer(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 165
	return
	// line 87
	// line 165
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.NewClient
// Source: internal/engines/codex/ipc/connection.go:193 (VA: 0x1406440a0, Size: 384 bytes)
func NewClient(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 193
	// line 194
	// line 197
	// line 194
	if arg2 != nil {
		goto L_004c
	}
	// line 198
L_004c:
	// line 200
	goto L_00bf
L_00bf:
	// line 201
	goto L_0124
L_0124:
	// line 208
	return
	// line 193
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.NewClient.func1
// Source: internal/engines/codex/ipc/connection.go:201 (VA: 0x14064b240, Size: 160 bytes)
func _NewClient_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 201
	// line 203
	// line 205
	// line 202
	// line 203
	// line 205
	// line 202
	// line 205
	// line 204
	var recv1 any
	v1 := recv1.Close(2, 1)
	_ = v1
	// line 207
	return
	// line 201
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Client).OpenSession
// Source: internal/engines/codex/ipc/connection.go:210 (VA: 0x140644220, Size: 2240 bytes)
// Recovered signature: func(context.Context) (*Session, error)
func (r *Client) OpenSession(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 210
	// line 63
	// line 210
	// line 63
	// line 211
	// line 63
	// line 46
	// line 70
	// line 212
	// line 213
	if r.closed != 0 {
		goto L_00ce
	}
L_00ce:
	// line 214
	// line 260
	// line 214
	// line 260
	return
	// line 216
	if arg2 != nil {
		goto L_081c
	}
	// line 219
	if r.conn == nil {
		goto L_01e4
	}
	// line 221
	if 0 == nil {
		goto L_076a
	}
	// line 222
	// line 59
	v1 := r.conn.fail(arg3, arg5)
	_ = v1
	// line 223
	goto L_01d4
	// line 224
	// line 223
	// line 224
L_01d4:
	// line 223
	r.conn = 0
	// line 224
	// line 229
L_01e4:
	// line 230
	if r != nil {
		goto L_0728
	}
	// line 233
	// line 236
	v2 := newConnection(r.clientID, r, arg3, r.conn, arg5)
	_ = v2
	// line 237
	v3 := context.WithCancel(arg1, arg2, r, arg3, r.conn, arg5)
	_ = v3
	// line 238
	v4 := context.AfterFunc(r.ctx, r, arg3, r.conn, arg5)
	_ = v4
	// line 239
	// line 240
	// line 14
	v5 := uuid.NewString(v4, r, arg3, r.conn, arg5)
	_ = v5
	// line 241
	// line 242
	v6 := v2.request(v3, 2000000000, r.conn, arg5)
	_ = v6
	// line 243
	// line 244
	// line 65
	// line 246
	// line 247
	// line 258
	// line 253
	// line 247
	goto L_0500
	// line 248
	// line 111
	v7 := json.Unmarshal(arg5)
	_ = v7
	// line 249
	if v7 == nil {
		goto L_04b6
	}
	// line 258
	// line 249
	goto L_0500
L_04b6:
	// line 250
	// line 65
	// line 258
L_0500:
	// line 253
	if 16 != nil {
		goto L_0626
	}
	// line 257
	goto L_0544
L_0544:
	r.conn = v2
	// line 258
	// line 259
	goto L_05be
L_05be:
	// line 260
	// line 259
	// line 260
	return
L_0626:
	// line 253
	// line 59
	// line 254
	// line 59
	v8 := v2.fail(r.clientID, r)
	_ = v8
	// line 255
	// line 260
	// line 255
	// line 260
	return
	// line 65
	// line 234
	// line 260
	// line 234
	// line 260
	return
L_0728:
	// line 231
	// line 260
	// line 231
	// line 260
	return
L_076a:
	// line 226
	goto L_07a8
L_07a8:
	// line 260
	// line 226
	// line 260
	return
L_081c:
	// line 217
	// line 260
	// line 217
	// line 260
	return
	// line 212
	// line 260
	return
	// line 210
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Client).OpenSession.deferwrap1
// Source: internal/engines/codex/ipc/connection.go:212 (VA: 0x14064b300, Size: 64 bytes)
func _Client_OpenSession_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 212
	// line 65
	// line 194
	// line 195
	// line 198
	// line 212
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Client).OpenSession.deferwrap2
// Source: internal/engines/codex/ipc/connection.go:239 (VA: 0x14064b2e0, Size: 32 bytes)
func _Client_OpenSession_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 239
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Client).ResetConnection
// Source: internal/engines/codex/ipc/connection.go:261 (VA: 0x140644ae0, Size: 352 bytes)
// Recovered signature: func() error
func (r *Client) ResetConnection(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 261
	// line 63
	// line 261
	// line 63
	// line 262
	// line 63
	// line 46
	// line 70
	// line 263
	// line 264
	if r.conn == nil {
		goto L_00da
	}
	// line 59
	// line 265
	// line 59
	v1 := r.conn.fail(arg3, _Client_ResetConnection_deferwrap1, arg5)
	_ = v1
	// line 266
	goto L_00cf
L_00cf:
	r.conn = 0
	// line 268
L_00da:
	r.clientID = 0
	// line 269
	return
	return
	// line 261
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Client).ResetConnection.deferwrap1
// Source: internal/engines/codex/ipc/connection.go:263 (VA: 0x14064b340, Size: 64 bytes)
func _Client_ResetConnection_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 263
	// line 65
	// line 194
	// line 195
	// line 198
	// line 263
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Client).Close
// Source: internal/engines/codex/ipc/connection.go:271 (VA: 0x140644c40, Size: 384 bytes)
// Recovered signature: func() error
func (r *Client) Close(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 271
	// line 63
	// line 271
	// line 63
	// line 272
	// line 63
	// line 46
	// line 70
	// line 273
	// line 274
	if r.closed != 0 {
		goto L_008f
	}
	// line 275
	r.closed = 1
	// line 276
	// line 278
L_008f:
	if r.conn == nil {
		goto L_00f3
	}
	// line 59
	// line 279
	// line 59
	v1 := r.conn.fail(arg3, _Client_Close_deferwrap1, arg5)
	_ = v1
	// line 280
	goto L_00e8
L_00e8:
	r.conn = 0
	// line 282
L_00f3:
	r.clientID = 0
	// line 283
	return
	return
	// line 271
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*Client).Close.deferwrap1
// Source: internal/engines/codex/ipc/connection.go:273 (VA: 0x14064b380, Size: 64 bytes)
func _Client_Close_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 273
	// line 65
	// line 194
	// line 195
	// line 198
	// line 273
	return
	goto L_0000
	return
}
