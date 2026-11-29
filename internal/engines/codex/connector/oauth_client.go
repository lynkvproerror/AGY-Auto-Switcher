// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/connector/oauth_client.go).
package connector

import (
	"as-auto-switcher/internal/platform/credentialio"
	"bufio"
	"bytes"
	"context"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// JSONRPCError size=48 bytes
type JSONRPCError struct {
	Code    int64          `json:"code"`           // +0x0
	Message string         `json:"message"`        // +0x8
	Data    jsontext.Value `json:"data,omitempty"` // +0x18
}

// oauthClient size=144 bytes
type oauthClient struct {
	cmd              *exec.Cmd                             // +0x0
	isChild          bool                                  // +0x8
	candidateHome    string                                // +0x10
	stdinWriter      *bufio.Writer                         // +0x20
	writeMu          sync.Mutex                            // +0x28
	closer           io.Closer                             // +0x30
	seq              int64                                 // +0x40
	pendingMu        sync.Mutex                            // +0x48
	pending          map[int64]chan *JSONRPCResponse       // +0x50
	notifyMu         sync.Mutex                            // +0x58
	completedWaiters map[string]chan *LoginCompletedParams // +0x60
	recentCompleted  map[string]*LoginCompletedParams      // +0x68
	closed           chan struct{}                         // +0x70
	closeOnce        sync.Once                             // +0x78
	rpcTimeout       time.Duration                         // +0x88
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*JSONRPCError).Error
// Source: internal/engines/codex/connector/oauth_client.go:49 (VA: 0x140637740, Size: 128 bytes)
// Recovered signature: func() string
func (r *JSONRPCError) Error(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 49
	// line 50
	v1 := fmt.Sprintf("Codex RPC error (code %d)", 25, 1, arg5)
	_ = v1
	return
	// line 49
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.NewOAuthClient
// Source: internal/engines/codex/connector/oauth_client.go:128 (VA: 0x1406377c0, Size: 4608 bytes)
func NewOAuthClient(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 128
	// line 129
	// line 135
	// line 136
	// line 137
	// line 138
	// line 134
	v1 := new(struct{})
	_ = v1
	// line 130
	// line 134
	// line 135
	// line 136
	// line 137
	// line 138
	// line 135
	goto L_00e8
	// line 136
	// line 137
	// line 138
L_00e8:
	// line 134
	// line 135
	// line 136
	// line 137
	// line 138
	// line 139
	// line 142
	// line 130
	// line 142
	// line 608
	// line 591
	// line 142
	// line 591
	goto L_014b
	// line 600
L_014b:
	// line 142
	// line 592
	// line 599
	// line 598
	// line 599
	// line 600
	// line 599
	goto L_01e3
	// line 600
L_01e3:
	// line 599
	// line 600
	// line 144
	// line 145
	// line 146
	goto L_02c7
L_02c7:
	// line 147
	return
	// line 150
	v2 := strings.TrimSpace()
	_ = v2
	// line 153
	v3 := strings.TrimSpace()
	_ = v3
	// line 157
	// line 56
	v4 := filepath.Clean()
	_ = v4
	// line 158
	v5 := credentialio.PrivateDir(v4)
	_ = v5
	if v5 == nil {
		goto L_0455
	}
	// line 159
	// line 158
	// line 159
	if v5 == nil {
		goto L_03cf
	}
	goto L_03d2
L_03cf:
L_03d2:
	// line 26
	v6 := fmt.errorf("create candidate home (%s): %w", 30, v5, 2)
	_ = v6
	if v6 != nil {
		goto L_0442
	}
	// line 31
	// line 65
	// line 159
L_0442:
	return
L_0455:
	// line 162
	// line 131
	v7 := filepath.join(2, 16)
	_ = v7
	// line 163
	v8 := credentialio.Write(v7, 36)
	_ = v8
	if v8 != nil {
		goto L_06aa
	}
	// line 166
	v9 := exec.Command(36, 4)
	_ = v9
	// line 167
	// line 126
	if v9 == nil {
		goto L_0607
	}
	// line 129
	// line 347
	v10 := new(struct{})
	_ = v10
	// line 348
	// line 349
	// line 347
	goto L_05fd
L_05fd:
	// line 169
L_0607:
	// line 171
	// line 169
	goto L_064d
	// line 171
	// line 169
	// line 171
L_064d:
	// line 169
	// line 170
	// line 171
	// line 174
	// line 140
	v11 := syscall.Environ(v1, 4)
	_ = v11
	// line 175
	// line 176
	goto L_075b
L_06aa:
	// line 164
	return
	// line 65
	// line 154
	return
	// line 65
	// line 151
	return
L_073b:
	// line 176
L_075b:
	// line 177
	v12 := strings.ToUpper(16)
	_ = v12
	// line 17
	goto L_07e0
	// line 502
	// line 17
L_07e0:
	// line 502
	// line 178
	if v12 == nil {
		goto L_07e8
	}
	goto L_0817
L_07e8:
	// line 17
	goto L_0814
	// line 502
	// line 17
L_0814:
	// line 179
L_0817:
	if v12 == nil {
		goto L_084f
	}
	// line 17
	goto L_084a
	// line 502
	// line 17
L_084a:
	// line 179
	goto L_0851
L_084f:
L_0851:
	if 0 == nil {
		goto L_091d
	}
	// line 17
	goto L_0874
L_0874:
	// line 502
	// line 179
	if 0 == nil {
		goto L_0895
	}
	goto L_073b
L_0895:
	// line 180
	if 1 < 0 {
		goto L_08b7
	}
	goto L_08d0
L_08b7:
L_08d0:
	goto L_0914
L_0914:
	goto L_073b
L_091d:
	// line 179
	goto L_073b
	// line 183
	s13 := "CODEX_HOME=" + 11 + v4 + arg7
	_ = s13
	if 1 < 0 {
		goto L_097c
	}
	// line 184
	// line 183
	goto L_09be
L_097c:
	// line 184
	// line 183
L_09be:
	// line 184
	if 1 >= "CODEX_HOME=" {
		goto L_0a08
	}
L_0a08:
	// line 185
	// line 187
	v14 := v9.StdinPipe("CODEX_HOME=")
	_ = v14
	// line 188
	// line 189
	// line 26
	v15 := fmt.errorf("open stdin pipe: %w", 19, 1)
	_ = v15
	if v15 != nil {
		goto L_0aeb
	}
	// line 31
	// line 65
	// line 189
L_0aeb:
	return
	// line 187
	// line 191
	v16 := v9.StdoutPipe(16, 1)
	_ = v16
	// line 192
	if 16 == nil {
		goto L_0bf4
	}
	// line 191
	// line 193
	// line 194
	// line 192
	// line 194
	if 16 == nil {
		goto L_0b69
	}
L_0b69:
	// line 26
	v17 := fmt.errorf("open stdout pipe: %w", 20, 1)
	_ = v17
	if v17 != nil {
		goto L_0be1
	}
	// line 31
	// line 65
	// line 194
L_0be1:
	return
L_0bf4:
	// line 191
	// line 196
	v18 := v9.StderrPipe(16, 1)
	_ = v18
	// line 197
	if 16 == nil {
		goto L_0cf4
	}
	// line 196
	// line 198
	// line 199
	// line 200
	// line 197
	// line 200
	if 16 == nil {
		goto L_0c69
	}
L_0c69:
	// line 26
	v19 := fmt.errorf("open stderr pipe: %w", 20, 1)
	_ = v19
	if v19 != nil {
		goto L_0ce1
	}
	// line 31
	// line 65
	// line 200
L_0ce1:
	return
L_0cf4:
	// line 196
	// line 203
	v20 := v9.Start(16, 1)
	_ = v20
	if v20 != nil {
		goto L_0d3f
	}
	// line 211
	if 0 == nil {
		goto L_0e5e
	}
	goto L_11a5
L_0d3f:
	// line 203
	// line 204
	// line 205
	// line 206
	// line 207
	// line 203
	// line 207
	if v20 == nil {
		goto L_0dd8
	}
	goto L_0ddb
L_0dd8:
L_0ddb:
	// line 26
	v21 := fmt.errorf("spawn codex app-server (%s): %w", 31, v20, 2)
	_ = v21
	if v21 != nil {
		goto L_0e4b
	}
	// line 31
	// line 65
	// line 207
L_0e4b:
	return
L_0e5e:
	// line 211
	goto L_0eb5
L_0eb5:
	// line 213
	if 0 == nil {
		goto L_0ede
	}
	goto L_115c
L_0ede:
	// line 187
L_0ee1:
	// line 608
	// line 591
	if 0 != nil {
		goto L_0ef8
	}
	goto L_0efd
L_0ef8:
L_0efd:
	// line 213
	// line 592
	if 0 != nil {
		goto L_0f15
	}
L_0f15:
	// line 599
	// line 598
	// line 599
	// line 600
	// line 599
	goto L_0f8d
	// line 600
L_0f8d:
	// line 599
	// line 600
	// line 213
	goto L_0fda
L_0fda:
	// line 214
	if 0 == nil {
		goto L_0ff9
	}
	goto L_111c
L_0ff9:
	goto L_1028
L_1028:
	// line 216
	if 0 == nil {
		goto L_104c
	}
	goto L_10e1
L_104c:
	goto L_10ab
L_10ab:
	// line 218
	return
L_10e1:
	// line 216
	goto L_104c
	goto L_104c
L_111c:
	// line 214
	goto L_0ff9
	goto L_0ff9
L_115c:
	// line 213
	goto L_0ee1
	goto L_0ee1
L_11a5:
	// line 211
	goto L_0e5e
	goto L_0e5e
	// line 128
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.NewOAuthClient.gowrap1
// Source: internal/engines/codex/connector/oauth_client.go:146 (VA: 0x14063d520, Size: 64 bytes)
func _NewOAuthClient_gowrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 146
	v1 := arg3.readLoop(arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.NewOAuthClient.gowrap2
// Source: internal/engines/codex/connector/oauth_client.go:211 (VA: 0x14063d4e0, Size: 64 bytes)
func _NewOAuthClient_gowrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 211
	// line 232
	// line 388
	v1 := io.copyBuffer()
	_ = v1
	// line 211
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.NewOAuthClient.gowrap3
// Source: internal/engines/codex/connector/oauth_client.go:216 (VA: 0x14063d4a0, Size: 64 bytes)
func _NewOAuthClient_gowrap3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 216
	v1 := arg3.readLoop(arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.drainStderr
// Source: internal/engines/codex/connector/oauth_client.go:232 (VA: 0x1406389c0, Size: 128 bytes)
func drainStderr(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 232
	// line 388
	v1 := io.copyBuffer(arg0, arg1)
	_ = v1
	// line 232
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).readLoop
// Source: internal/engines/codex/connector/oauth_client.go:243 (VA: 0x140638a40, Size: 352 bytes)
// Recovered signature: func(io.Reader)
func (r *oauthClient) readLoop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 243
	// line 276
	// line 244
	// line 90
	// line 91
	// line 92
	// line 93
	// line 245
	// line 276
	// line 279
	// line 280
L_00bb:
	// line 246
	var recv1 any
	v1 := recv1.Scan(65536, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_00fd
	}
	// line 109
	// line 247
	v2 := bytes.TrimSpace(arg3, arg4, arg5)
	_ = v2
	// line 248
	// line 249
	v3 := r.handleIncomingLine(v2, arg4, arg5)
	_ = v3
	goto L_00bb
L_00fd:
	// line 252
	v4 := r.Close(arg4, arg5)
	_ = v4
	// line 253
	return
	// line 277
	// line 243
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).handleIncomingLine
// Source: internal/engines/codex/connector/oauth_client.go:263 (VA: 0x140638ba0, Size: 1312 bytes)
// Recovered signature: func([]uint8)
func (r *oauthClient) handleIncomingLine(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 263
	// line 265
	// line 264
	// line 111
	v1 := json.Unmarshal(arg1, arg2, arg3, 80, arg5)
	_ = v1
	// line 265
	if v1 != nil {
		goto L_04de
	}
	// line 270
	// line 46
	// line 271
	// line 63
	if 1 != nil {
		goto L_011d
	}
	// line 70
	// line 272
L_011d:
	// line 273
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_0173
	}
	// line 272
	// line 198
	// line 276
	// line 272
L_0173:
	// line 274
	if r.pending == nil {
		goto L_0205
	}
	// line 276
L_0205:
	// line 280
	return
	// line 270
	// line 284
	// line 270
	// line 284
	// line 270
	// line 307
	goto L_0408
	// line 289
	v2 := fmt.Sprintf("unsupported server request: %s", 30, 1)
	_ = v2
	// line 285
	// line 286
	// line 287
	// line 288
	// line 289
	goto L_02f8
L_02f8:
	// line 287
	// line 292
	// line 186
	v3 := json.Marshal("&", 1)
	_ = v3
	// line 293
	if 1 != nil {
		goto L_03ff
	}
	// line 294
	if "&" >= nil {
		goto L_0376
	}
L_0376:
	// line 295
	v4 := context.WithTimeout(v3, r.rpcTimeout, 1)
	_ = v4
	// line 296
	v5 := r.writeFrame(v4, v3, "&")
	_ = v5
	// line 297
	// line 298
	if v5 == nil {
		goto L_03ff
	}
	// line 299
	v6 := r.Close(v3, "&")
	_ = v6
L_03ff:
	// line 303
	return
L_0408:
	// line 307
	// line 308
	// line 307
	// line 308
	// line 309
	// line 310
	// line 111
	// line 309
	// line 111
	v7 := json.Unmarshal(24, "&")
	_ = v7
	// line 310
	if v7 != nil {
		goto L_04cc
	}
	// line 311
	v8 := r.handleLoginCompletedNotification(24, "&")
	_ = v8
L_04cc:
	// line 314
	return
	// line 316
	return
L_04de:
	// line 266
	return
	// line 263
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).handleLoginCompletedNotification
// Source: internal/engines/codex/connector/oauth_client.go:318 (VA: 0x1406390c0, Size: 576 bytes)
func (r *oauthClient) handleLoginCompletedNotification(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 318
	// line 63
	// line 318
	// line 63
	// line 319
	// line 63
	if 1 != nil {
		goto L_0068
	}
	// line 46
	// line 70
	// line 320
	// line 323
L_0068:
	// line 320
	// line 323
	// line 324
	goto L_00a6
L_00a6:
	// line 328
	// line 329
	if r.completedWaiters != nil {
		goto L_00cd
	}
	goto L_00ed
L_00cd:
	// line 331
L_00ed:
	// line 336
	// line 337
	if r.completedWaiters == nil {
		goto L_0131
	}
	// line 339
L_0131:
	// line 347
	goto L_017d
L_017d:
	// line 348
	if r.recentCompleted == nil {
		goto L_0196
	}
	goto L_0198
L_0196:
L_0198:
	if 0 <= 100 {
		goto L_01f5
	}
	// line 349
	// line 350
L_01f5:
	// line 354
	return
	return
	// line 318
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).handleLoginCompletedNotification.deferwrap1
// Source: internal/engines/codex/connector/oauth_client.go:320 (VA: 0x14063d560, Size: 64 bytes)
func _oauthClient_handleLoginCompletedNotification_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 320
	// line 65
	// line 194
	// line 195
	// line 198
	// line 320
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).sendRequest
// Source: internal/engines/codex/connector/oauth_client.go:356 (VA: 0x140639300, Size: 1856 bytes)
func (r *oauthClient) sendRequest(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 356
	// line 236
	// line 356
	// line 236
	// line 357
	// line 236
	if 0 != nil {
		goto L_0696
	}
	// line 361
	v1 := context.WithTimeout(arg1, arg2, r.rpcTimeout, arg3, arg4, arg5)
	_ = v1
	// line 362
	// line 364
	// line 368
	// line 371
	// line 186
	v2 := json.Marshal("&", 1, arg5)
	_ = v2
	// line 372
	if 1 == nil {
		goto L_0247
	}
	// line 373
	if 1 == nil {
		goto L_019d
	}
L_019d:
	// line 26
	v3 := fmt.errorf("marshal request: %w", 19, "&", 1, arg5)
	_ = v3
	if v3 != nil {
		goto L_0205
	}
	// line 31
	// line 65
	// line 373
L_0205:
	// line 406
	// line 373
	// line 406
	return
L_0247:
	// line 375
	if 16 >= 16 {
		goto L_0265
	}
L_0265:
	// line 377
	// line 378
	// line 46
	// line 63
	// line 70
	// line 379
	goto L_0314
L_0314:
	// line 380
	// line 65
	// line 194
	// line 195
	// line 198
	// line 382
	// line 388
	v4 := r.writeFrame(v1, 16)
	_ = v4
	if v4 != nil {
		goto L_062e
	}
	// line 393
	// line 398
	// line 400
	// line 392
	// line 393
	// line 398
	// line 400
	// line 392
	// line 400
	// line 398
	// line 393
	// line 394
	if 0 == nil {
		goto L_04bc
	}
	// line 397
	// line 406
	// line 397
	// line 406
	return
L_04bc:
	// line 395
	// line 406
	// line 395
	// line 406
	return
	// line 399
	// line 406
	// line 399
	// line 406
	return
	// line 401
	v5 := errors.Is(3, 1)
	_ = v5
	if v5 == nil {
		goto L_05d9
	}
	// line 402
	// line 406
	// line 402
	// line 406
	return
L_05d9:
	// line 404
	// line 406
	// line 404
	// line 406
	return
L_062e:
	// line 389
	// line 406
	// line 389
	// line 406
	return
	// line 362
	// line 406
	return
L_0696:
	// line 358
	// line 406
	// line 358
	// line 406
	return
	// line 356
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).sendRequest.func1
// Source: internal/engines/codex/connector/oauth_client.go:382 (VA: 0x14063d5a0, Size: 160 bytes)
func _oauthClient_sendRequest_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 382
	// line 46
	// line 383
	// line 63
	// line 382
	// line 70
	// line 384
	// line 385
	// line 65
	// line 194
	// line 195
	// line 198
	// line 386
	return
	// line 382
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).sendNotification
// Source: internal/engines/codex/connector/oauth_client.go:408 (VA: 0x140639a40, Size: 704 bytes)
// Recovered signature: func(string, any) error
func (r *oauthClient) sendNotification(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 408
	// line 236
	// line 408
	// line 236
	// line 409
	// line 236
	if 0 != nil {
		goto L_0243
	}
	// line 419
	// line 420
	// line 418
	// line 186
	v1 := json.Marshal("&", 1, arg5)
	_ = v1
	// line 422
	if 1 == nil {
		goto L_0194
	}
	// line 423
	if 1 == nil {
		goto L_011a
	}
L_011a:
	// line 26
	v2 := fmt.errorf("marshal notification: %w", 24, "&", 1, arg5)
	_ = v2
	if v2 != nil {
		goto L_0181
	}
	// line 31
	// line 65
	// line 423
L_0181:
	return
L_0194:
	// line 425
	if 1 >= 16 {
		goto L_01ad
	}
L_01ad:
	// line 427
	v3 := context.WithTimeout(16, r.rpcTimeout, 1, arg5)
	_ = v3
	// line 428
	// line 429
	v4 := r.writeFrame(v3, 16, 1)
	_ = v4
	return
L_0243:
	// line 410
	return
	return
	// line 408
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).writeFrame
// Source: internal/engines/codex/connector/oauth_client.go:433 (VA: 0x140639d00, Size: 576 bytes)
func (r *oauthClient) writeFrame(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 433
	// line 453
	// line 434
	// line 435
	goto L_00c7
L_00c7:
	// line 449
	// line 451
	// line 453
	// line 448
	// line 449
	// line 451
	// line 453
	// line 448
	// line 453
	if arg2 != nil {
		goto L_01b6
	}
	// line 454
	if r.closer == nil {
		goto L_0197
	}
	// line 455
L_0197:
	// line 457
	return
L_01b6:
	// line 451
	if arg2 != 1 {
		goto L_01d3
	}
	// line 452
	return
L_01d3:
	// line 449
	// line 450
	return
	// line 433
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).writeFrame.func1
// Source: internal/engines/codex/connector/oauth_client.go:435 (VA: 0x14063d640, Size: 352 bytes)
func _oauthClient_writeFrame_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 435
	// line 436
	// line 63
	if 1 != nil {
		goto L_0073
	}
	// line 46
	// line 70
	// line 437
L_0073:
	// line 236
	// line 438
	// line 236
	if 0 != nil {
		goto L_011d
	}
	// line 442
	var recv1 any
	v1 := recv1.Write()
	_ = v1
	// line 443
	// line 444
	var recv2 any
	v2 := recv2.Flush()
	_ = v2
	// line 446
	// line 447
	return
L_011d:
	// line 439
	// line 440
	return
	return
	// line 435
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).writeFrame.func1.deferwrap1
// Source: internal/engines/codex/connector/oauth_client.go:437 (VA: 0x14063d7a0, Size: 64 bytes)
func _oauthClient_writeFrame_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 437
	// line 65
	// line 194
	// line 195
	// line 198
	// line 437
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).Initialize
// Source: internal/engines/codex/connector/oauth_client.go:463 (VA: 0x140639f40, Size: 992 bytes)
// Recovered signature: func(context.Context) error
func (r *oauthClient) Initialize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 463
	// line 470
	// line 464
	// line 465
	// line 466
	// line 467
	// line 464
	goto L_011e
L_011e:
	v1 := r.sendRequest(arg1, arg2, "initialize", 10)
	_ = v1
	// line 470
	// line 471
	// line 26
	v2 := fmt.errorf("initialize rpc: %w", 18, arg2, 1)
	_ = v2
	if v2 != nil {
		goto L_01c7
	}
	// line 31
	// line 65
	// line 471
L_01c7:
	return
	// line 473
	// line 477
	if r.isChild == 0 {
		goto L_029a
	}
	// line 464
	// line 478
	// line 481
	// line 111
	// line 478
	// line 111
	v3 := json.Unmarshal(16)
	_ = v3
	// line 481
	if v3 != nil {
		goto L_034e
	}
	v4 := sameDirectory(r.candidateHome, 16)
	_ = v4
	if v4 == nil {
		goto L_034e
	}
L_029a:
	// line 485
	v5 := r.sendNotification("initialized", 11, v4)
	_ = v5
	if v5 == nil {
		goto L_0341
	}
	// line 486
	if v5 == nil {
		goto L_02d6
	}
L_02d6:
	// line 26
	v6 := fmt.errorf("send initialized notification: %w", 33, 11, 1)
	_ = v6
	if v6 != nil {
		goto L_0338
	}
	// line 31
	// line 65
	// line 486
L_0338:
	return
L_0341:
	// line 488
	return
L_034e:
	// line 65
	// line 482
	return
	// line 474
	return
	// line 463
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).StartLogin
// Source: internal/engines/codex/connector/oauth_client.go:492 (VA: 0x14063a320, Size: 832 bytes)
// Recovered signature: func(context.Context) (*StartLoginResult, error)
func (r *oauthClient) StartLogin(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 492
	// line 496
	// line 493
	// line 494
	// line 493
	v1 := r.sendRequest(arg1, arg2, "account/login/start", 19)
	_ = v1
	// line 496
	// line 497
	// line 26
	v2 := fmt.errorf("start login rpc: %w", 19, arg2, 1)
	_ = v2
	if v2 != nil {
		goto L_0122
	}
	// line 31
	// line 65
	// line 497
L_0122:
	return
	// line 499
	// line 493
	// line 503
	// line 504
	// line 111
	// line 503
	// line 111
	v3 := json.Unmarshal(48)
	_ = v3
	// line 504
	if v3 == nil {
		goto L_023a
	}
	// line 505
	if v3 == nil {
		goto L_01ca
	}
L_01ca:
	// line 26
	v4 := fmt.errorf("decode start login result: %w", 29, 1)
	_ = v4
	if v4 != nil {
		goto L_0229
	}
	// line 31
	// line 65
	// line 505
L_0229:
	return
L_023a:
	// line 507
	v5 := url.Parse(48, 1)
	_ = v5
	// line 508
	// line 65
	// line 509
	return
	// line 511
	return
	// line 500
	return
	// line 492
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).WaitForLoginCompleted
// Source: internal/engines/codex/connector/oauth_client.go:516 (VA: 0x14063a660, Size: 1120 bytes)
// Recovered signature: func(context.Context, string) (*LoginCompletedParams, error)
func (r *oauthClient) WaitForLoginCompleted(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 516
	// line 63
	// line 516
	// line 46
	// line 63
	// line 517
	// line 63
	if 1 != nil {
		goto L_00a5
	}
	// line 70
	// line 518
L_00a5:
	if r.recentCompleted == nil {
		goto L_0149
	}
	// line 519
	// line 520
	// line 65
	// line 194
	// line 195
	if r.recentCompleted == nil {
		goto L_0127
	}
	// line 198
L_0127:
	// line 521
	return
L_0149:
	// line 524
	// line 525
	goto L_01ab
L_01ab:
	// line 526
	// line 65
	// line 194
	// line 195
	// line 198
	// line 528
	// line 535
	// line 540
	// line 542
	// line 534
	// line 535
	// line 540
	// line 542
	// line 534
	// line 542
	if arg2 == nil {
		goto L_03a2
	}
	// line 540
	if arg2 == 1 {
		goto L_0357
	}
	// line 535
	// line 536
	if 0 == nil {
		goto L_030c
	}
	// line 539
	return
L_030c:
	// line 537
	return
L_0357:
	// line 541
	return
L_03a2:
	// line 543
	return
	return
	// line 516
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).WaitForLoginCompleted.func1
// Source: internal/engines/codex/connector/oauth_client.go:528 (VA: 0x14063d7e0, Size: 192 bytes)
func _oauthClient_WaitForLoginCompleted_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 528
	// line 46
	// line 529
	// line 63
	if 1 != nil {
		goto L_0066
	}
	// line 528
	// line 70
	// line 530
L_0066:
	// line 531
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_0095
	}
	// line 198
L_0095:
	// line 532
	return
	// line 528
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).ReadAccount
// Source: internal/engines/codex/connector/oauth_client.go:548 (VA: 0x14063aac0, Size: 896 bytes)
// Recovered signature: func(context.Context) (string, string, error)
func (r *oauthClient) ReadAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 548
	// line 552
	// line 549
	// line 550
	// line 549
	v1 := r.sendRequest(arg1, arg2, "account/read", 12)
	_ = v1
	// line 552
	// line 553
	// line 26
	v2 := fmt.errorf("read account rpc: %w", 20, arg2, 1)
	_ = v2
	if v2 != nil {
		goto L_0105
	}
	// line 31
	// line 65
	// line 553
L_0105:
	return
	// line 555
	// line 549
	// line 569
	// line 570
	// line 111
	// line 569
	// line 111
	v3 := json.Unmarshal(16)
	_ = v3
	// line 570
	if v3 == nil {
		goto L_0238
	}
	// line 571
	if v3 == nil {
		goto L_01ba
	}
L_01ba:
	// line 26
	v4 := fmt.errorf("decode account read result: %w", 30, 1)
	_ = v4
	if v4 != nil {
		goto L_0221
	}
	// line 31
	// line 65
	// line 571
L_0221:
	return
L_0238:
	// line 574
	// line 578
	goto L_029f
	// line 579
	v5 := strings.TrimSpace(16)
	_ = v5
	// line 581
L_029f:
	goto L_02d7
	// line 582
	v6 := strings.TrimSpace(16)
	_ = v6
	// line 585
L_02d7:
	return
	// line 65
	// line 575
	return
	// line 556
	return
	// line 548
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).CancelLogin
// Source: internal/engines/codex/connector/oauth_client.go:589 (VA: 0x14063ae40, Size: 672 bytes)
// Recovered signature: func(context.Context, string) error
func (r *oauthClient) CancelLogin(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 589
	// line 593
	// line 590
	goto L_0095
L_0095:
	v1 := r.sendRequest(arg1, arg2, "account/login/cancel", 20)
	_ = v1
	// line 593
	// line 594
	// line 26
	v2 := fmt.errorf("cancel login rpc: %w", 20, arg2, 1)
	_ = v2
	if v2 != nil {
		goto L_0141
	}
	// line 31
	// line 65
	// line 594
L_0141:
	return
	// line 596
	// line 590
	// line 599
	// line 602
	// line 111
	// line 599
	// line 111
	v3 := json.Unmarshal(16)
	_ = v3
	// line 602
	if v3 != nil {
		goto L_0205
	}
L_0205:
	// line 65
	// line 603
	return
	// line 605
	return
	// line 597
	return
	// line 589
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).Close
// Source: internal/engines/codex/connector/oauth_client.go:609 (VA: 0x14063b0e0, Size: 96 bytes)
// Recovered signature: func() error
func (r *oauthClient) Close(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 609
	// line 610
	// line 19
	// line 67
	if r.closeOnce != nil {
		goto L_0036
	}
	// line 610
	// line 69
	v1 := r.doSlow(arg1, r.closeOnce, arg3, arg4, arg5)
	_ = v1
L_0036:
	// line 646
	return
	// line 609
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).Close.func1
// Source: internal/engines/codex/connector/oauth_client.go:610 (VA: 0x14063d8a0, Size: 576 bytes)
func _oauthClient_Close_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 610
	// line 611
	// line 614
	// line 615
	// line 46
	// line 619
	// line 46
	// line 63
	// line 70
	// line 620
	// line 623
	// line 65
	// line 194
	// line 195
	// line 198
	// line 46
	// line 626
	// line 46
	// line 63
	// line 70
	// line 627
	// line 630
	// line 65
	// line 194
	// line 195
	// line 198
	// line 633
	// line 634
	// line 635
	goto L_019a
L_019a:
	// line 170
	v1 := time.NewTimer(5000000000, arg3, 1, arg5)
	_ = v1
	// line 638
	// line 639
	// line 640
	// line 638
	// line 640
	if v1 != nil {
		goto L_0228
	}
	// line 641
	// line 77
	// line 338
	// line 353
	var recv2 any
	v2 := recv2.signal(2, 1)
	_ = v2
	// line 642
L_0228:
	// line 645
	return
	// line 610
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*oauthClient).Close.func1.1
// Source: internal/engines/codex/connector/oauth_client.go:635 (VA: 0x14063dae0, Size: 96 bytes)
func _oauthClient_Close_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 635
	// line 636
	v1 := arg1.Wait(arg3, arg4, arg5)
	_ = v1
	// line 637
	return
	// line 635
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.sameDirectory
// Source: internal/engines/codex/connector/oauth_client.go:651 (VA: 0x14063b140, Size: 256 bytes)
func sameDirectory(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 651
	// line 652
	if arg1 == nil {
		goto L_002a
	}
	if arg3 != nil {
		goto L_0032
	}
L_002a:
	// line 653
	return
L_0032:
	// line 652
	// line 655
	v1 := os.Stat(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 656
	if arg2 != nil {
		goto L_0064
	}
	// line 655
	// line 656
L_0064:
	// line 657
	return
	// line 659
	v2 := os.Stat(arg2, arg3, arg4, arg5)
	_ = v2
	// line 660
	goto L_00c5
	// line 659
	// line 660
	goto L_00c5
	v3 := os.SameFile(v1, arg4, arg5)
	_ = v3
L_00c5:
	return
	// line 651
	goto L_0000
	return
}
