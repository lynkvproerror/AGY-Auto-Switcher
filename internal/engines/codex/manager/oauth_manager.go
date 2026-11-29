// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/manager/oauth_manager.go).
package manager

import (
	"as-auto-switcher/internal/engines/codex/connector"
	"as-auto-switcher/internal/engines/codex/model"
	"as-auto-switcher/internal/platform/credentialio"
	"context"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// oauthManager size=136 bytes
type oauthManager struct {
	store          store.AccountStore                                               // +0x0
	runtimeBaseDir string                                                           // +0x10
	codexExePath   string                                                           // +0x20
	codexExeFinder func() (string, error)                                           // +0x30
	clientFactory  func(connector.OAuthClientConfig) (connector.OAuthClient, error) // +0x38
	attemptTimeout time.Duration                                                    // +0x40
	saveRetryTTL   time.Duration                                                    // +0x48
	gate           *model.Coordinator                                               // +0x50
	mu             sync.Mutex                                                       // +0x58
	activeAttempt  *OAuthAttempt                                                    // +0x60
	attempts       map[string]*OAuthAttempt                                         // +0x68
	closed         bool                                                             // +0x70
	workers        sync.WaitGroup                                                   // +0x78
}

// OAuthAttempt size=480 bytes
type OAuthAttempt struct {
	workerDone        chan struct{}                     // +0x0
	cleanupMu         sync.Mutex                        // +0x8
	AttemptID         string                            // +0x10
	Mode              string                            // +0x20
	ExpectedEmail     string                            // +0x30
	ExpectedAccountID string                            // +0x40
	ExpectedRevision  uint64                            // +0x50
	CandidateAuthPath string                            // +0x58
	CandidateHome     string                            // +0x68
	LoginID           string                            // +0x78
	AuthURL           string                            // +0x88
	StartTime         time.Time                         // +0x98
	DoneChan          chan LoginResult                  // +0xb0
	CancelFn          context.CancelFunc                // +0xb8
	mu                sync.Mutex                        // +0xc0
	stage             string                            // +0xc8
	committed         bool                              // +0xd8
	canceled          bool                              // +0xd9
	failed            bool                              // +0xda
	client            connector.OAuthClient             // +0xe0
	rawAuthData       []uint8                           // +0xf0
	planType          string                            // +0x108
	resolvedMail      string                            // +0x118
	resolvedID        string                            // +0x128
	lastError         error                             // +0x138
	saveFailedAt      time.Time                         // +0x148
	retryTimer        *time.Timer                       // +0x160
	latest            AttemptSnapshot                   // +0x168
	subscribers       map[chan AttemptSnapshot]struct{} // +0x1d8
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*OAuthAttempt).GetStage
// Source: internal/engines/codex/manager/oauth_manager.go:76 (VA: 0x140a0f400, Size: 224 bytes)
// Recovered signature: func() string
func (r *OAuthAttempt) GetStage(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 76
	// line 63
	// line 76
	// line 63
	if 1 != nil {
		goto L_0053
	}
	// line 46
	// line 70
	// line 76
L_0053:
	return
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*OAuthAttempt).GetStage.deferwrap1
// Source: internal/engines/codex/manager/oauth_manager.go:76 (VA: 0x140a151a0, Size: 64 bytes)
func _OAuthAttempt_GetStage_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 76
	// line 65
	// line 194
	// line 195
	// line 198
	// line 76
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*OAuthAttempt).IsCommitted
// Source: internal/engines/codex/manager/oauth_manager.go:77 (VA: 0x140a0f4e0, Size: 224 bytes)
// Recovered signature: func() bool
func (r *OAuthAttempt) IsCommitted(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	// line 63
	// line 77
	// line 63
	if 1 != nil {
		goto L_0052
	}
	// line 46
	// line 70
	// line 77
L_0052:
	return
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*OAuthAttempt).IsCommitted.deferwrap1
// Source: internal/engines/codex/manager/oauth_manager.go:77 (VA: 0x140a151e0, Size: 64 bytes)
func _OAuthAttempt_IsCommitted_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	// line 65
	// line 194
	// line 195
	// line 198
	// line 77
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*OAuthAttempt).IsCanceled
// Source: internal/engines/codex/manager/oauth_manager.go:78 (VA: 0x140a0f5c0, Size: 224 bytes)
// Recovered signature: func() bool
func (r *OAuthAttempt) IsCanceled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 78
	// line 63
	// line 78
	// line 63
	if 1 != nil {
		goto L_0052
	}
	// line 46
	// line 70
	// line 78
L_0052:
	return
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*OAuthAttempt).IsCanceled.deferwrap1
// Source: internal/engines/codex/manager/oauth_manager.go:78 (VA: 0x140a15220, Size: 64 bytes)
func _OAuthAttempt_IsCanceled_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 78
	// line 65
	// line 194
	// line 195
	// line 198
	// line 78
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*OAuthAttempt).IsFailed
// Source: internal/engines/codex/manager/oauth_manager.go:79 (VA: 0x140a0f6a0, Size: 224 bytes)
// Recovered signature: func() bool
func (r *OAuthAttempt) IsFailed(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 79
	// line 63
	// line 79
	// line 63
	if 1 != nil {
		goto L_0052
	}
	// line 46
	// line 70
	// line 79
L_0052:
	return
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*OAuthAttempt).IsFailed.deferwrap1
// Source: internal/engines/codex/manager/oauth_manager.go:79 (VA: 0x140a15260, Size: 64 bytes)
func _OAuthAttempt_IsFailed_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 79
	// line 65
	// line 194
	// line 195
	// line 198
	// line 79
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*OAuthAttempt).Snapshot
// Source: internal/engines/codex/manager/oauth_manager.go:80 (VA: 0x140a0f780, Size: 320 bytes)
// Recovered signature: func() AttemptSnapshot
func (r *OAuthAttempt) Snapshot(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 80
	// line 63
	// line 80
	// line 63
	if 1 != nil {
		goto L_0079
	}
	// line 46
	// line 70
	// line 80
L_0079:
	return
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*OAuthAttempt).Snapshot.deferwrap1
// Source: internal/engines/codex/manager/oauth_manager.go:80 (VA: 0x140a152a0, Size: 64 bytes)
func _OAuthAttempt_Snapshot_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 80
	// line 65
	// line 194
	// line 195
	// line 198
	// line 80
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*OAuthAttempt).Subscribe
// Source: internal/engines/codex/manager/oauth_manager.go:83 (VA: 0x140a0f8c0, Size: 416 bytes)
// Recovered signature: func() (<-chan AttemptSnapshot, func())
func (r *OAuthAttempt) Subscribe(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 83
	// line 63
	// line 46
	// line 63
	// line 84
	// line 63
	// line 70
	// line 198
	// line 85
	if r.subscribers != 0 {
		goto L_0093
	}
	// line 86
	goto L_008c
L_008c:
	r.subscribers = arg2
L_0093:
	// line 88
	// line 89
	// line 90
	// line 91
	// line 65
	// line 194
	// line 195
	// line 198
	// line 92
	v1 := new(struct{})
	_ = v1
	// line 93
	goto L_0169
L_0169:
	return
	// line 83
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*OAuthAttempt).Subscribe.func1
// Source: internal/engines/codex/manager/oauth_manager.go:93 (VA: 0x140a152e0, Size: 96 bytes)
func _OAuthAttempt_Subscribe_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 93
	// line 67
	// line 19
	// line 67
	// line 69
	v1 := arg1.doSlow(arg3, arg5)
	_ = v1
	// line 93
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*OAuthAttempt).Subscribe.func1.1
// Source: internal/engines/codex/manager/oauth_manager.go:93 (VA: 0x140a15340, Size: 192 bytes)
func _OAuthAttempt_Subscribe_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 93
	// line 46
	// line 93
	// line 63
	// line 93
	// line 70
	// line 93
	// line 65
	// line 194
	// line 195
	// line 198
	// line 93
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.NewOAuthManager
// Source: internal/engines/codex/manager/oauth_manager.go:144 (VA: 0x140a0fa60, Size: 768 bytes)
func NewOAuthManager(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 144
	// line 145
	// line 148
	// line 149
	// line 145
	// line 150
	// line 131
	v1 := filepath.join(3, arg3, arg4, arg5)
	_ = v1
	// line 152
	// line 162
	v2 := filepath.abs(v1, 3, arg3, arg4, arg5)
	_ = v2
	// line 153
	if 3 != nil {
		goto L_02a8
	}
	// line 162
	// line 156
	v3 := credentialio.PrivateDir(v2, 3, arg3, arg4, arg5)
	_ = v3
	if v3 != nil {
		goto L_0298
	}
	// line 159
	// line 160
	// line 162
	// line 163
	// line 165
	// line 166
	goto L_0126
L_0126:
	// line 168
	// line 169
	// line 171
	// line 500
	// line 172
	// line 501
	// line 172
	goto L_0178
	// line 503
L_0178:
	// line 172
	// line 176
	// line 174
	v4 := new(struct{})
	_ = v4
	goto L_01c7
L_01c7:
	// line 175
	// line 176
	goto L_027c
L_027c:
	// line 174
	// line 176
	return
L_0298:
	// line 157
	return
L_02a8:
	// line 154
	return
	// line 65
	// line 146
	return
	// line 144
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.NewOAuthManager.func1
// Source: internal/engines/codex/manager/oauth_manager.go:160 (VA: 0x140a157a0, Size: 64 bytes)
func _NewOAuthManager_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 160
	v1 := connector.FindCodexBinary(arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.generateAttemptID
// Source: internal/engines/codex/manager/oauth_manager.go:178 (VA: 0x140a0fd60, Size: 256 bytes)
func generateAttemptID(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 178
	// line 179
	// line 180
	v1 := rand.Read(arg0, 16, arg3, arg4, arg5)
	_ = v1
	// line 127
	// line 128
	// line 47
	goto L_0051
	// line 49
	// line 47
	// line 50
L_0051:
	// line 47
	if 0 >= 16 {
		goto L_0091
	}
	// line 48
	if 0 >= 32 {
		goto L_00ba
	}
	// line 49
	goto L_00ab
L_0091:
	// line 129
	// line 183
	return
L_00ab:
	// line 49
L_00ba:
	// line 48
	// line 181
	// line 178
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).BeginLogin
// Source: internal/engines/codex/manager/oauth_manager.go:186 (VA: 0x140a0fe60, Size: 3712 bytes)
// Recovered signature: func(context.Context, string, string, string) (*OAuthAttempt, error)
func (r *oauthManager) BeginLogin(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 186
	// line 187
	if arg2 != nil {
		goto L_0b62
	}
	// line 190
	if arg4 != nil {
		goto L_0093
	}
	goto L_009b
L_0093:
	// line 193
L_009b:
	v1 := strings.TrimSpace(arg5, arg6, 3, arg3, arg4)
	_ = v1
	v2 := strings.ToLower(v1, 3, arg3, arg4, arg5)
	_ = v2
	// line 194
	if 3 == 3 {
		goto L_00da
	}
	goto L_00ef
L_00da:
L_00ef:
	if 3 != 6 {
		goto L_0105
	}
L_0105:
	// line 65
	// line 195
	return
	// line 193
	// line 197
	// line 46
	// line 193
	// line 197
	// line 63
	if arg7 != nil {
		goto L_01a5
	}
	// line 70
	// line 216
	// line 217
	// line 46
	// line 217
L_01a5:
	// line 198
	// line 46
	// line 63
	if 1 != nil {
		goto L_01f7
	}
	// line 70
	// line 216
	// line 217
	// line 200
	// line 198
	// line 217
L_01f7:
	// line 200
	if r.closed != 0 {
		goto L_0b0e
	}
	// line 204
	if r.activeAttempt != nil {
		goto L_09b0
	}
	// line 211
	// line 20
	// line 211
	goto L_0260
	// line 23
	goto L_0240
L_0240:
	if 0 == nil {
		goto L_0254
	}
	// line 211
	goto L_0260
L_0254:
L_0260:
	if 0 != nil {
		goto L_094a
	}
	// line 216
	if 3 != 6 {
		goto L_0442
	}
	// line 229
	// line 216
	goto L_0454
	// line 217
	// line 218
	if 0 != nil {
		goto L_03b2
	}
	// line 217
	// line 222
	v3 := model.ValidateAuth(r.gate, r)
	_ = v3
	// line 223
	if r == nil {
		goto L_02e2
	}
	goto L_032f
L_02e2:
	if arg8 == nil {
		goto L_032d
	}
	if r.gate == arg8 {
		goto L_02fb
	}
	goto L_032f
L_02fb:
	// line 222
	// line 223
	// line 229
	// line 223
	goto L_032f
L_032d:
L_032f:
	if 0 != nil {
		goto L_0355
	}
	// line 227
	// line 229
	// line 227
	goto L_0454
L_0355:
	// line 224
	// line 65
	// line 194
	// line 195
	if 0 == nil {
		goto L_0382
	}
	// line 198
	// line 199
L_0382:
	// line 65
	// line 199
	// line 194
	// line 195
	if 0 == nil {
		goto L_0399
	}
	// line 198
L_0399:
	// line 225
	return
L_03b2:
	// line 217
	// line 219
	// line 65
	// line 194
	// line 195
	if 0 == nil {
		goto L_03fb
	}
	// line 198
	// line 220
	// line 199
L_03fb:
	// line 65
	// line 199
	// line 194
	// line 195
	if 0 == nil {
		goto L_0421
	}
	// line 198
	// line 220
L_0421:
	return
	// line 229
	// line 216
	goto L_0454
L_0442:
	// line 229
L_0454:
	v4 := context.WithTimeout(r.attemptTimeout, r.gate, r)
	_ = v4
	// line 230
	v5 := generateAttemptID(r.attemptTimeout, r.gate, r)
	_ = v5
	// line 231
	v6 := time.Now(v5, r.attemptTimeout, r.gate, r)
	_ = v6
	// line 230
	v7 := new(struct{})
	_ = v7
	goto L_056f
L_056f:
	// line 231
	goto L_0612
L_0612:
	// line 230
	// line 231
	// line 232
	// line 131
	v8 := filepath.join(r.attemptTimeout, 2)
	_ = v8
	// line 232
	// line 233
	// line 131
	v9 := filepath.join(v8, 2)
	_ = v9
	// line 233
	// line 234
	// line 96
	// line 97
	// line 98
	// line 97
	// line 98
	goto L_0ba7
L_094a:
	// line 211
	// line 212
	// line 65
	// line 194
	// line 195
	// line 198
	// line 199
	// line 213
	// line 199
	// line 65
	// line 199
	// line 194
	// line 195
	// line 198
	// line 213
	return
L_09b0:
	// line 204
	// line 205
	// line 65
	// line 194
	// line 195
	// line 198
	// line 206
	// line 199
	// line 206
	// line 199
	// line 65
	// line 199
	// line 194
	// line 195
	// line 198
	// line 206
	if 3 == nil {
		goto L_0a4b
	}
	goto L_0aa0
L_0a4b:
	goto L_0aa0
	goto L_0aa0
L_0aa0:
	if 0 == nil {
		goto L_0af5
	}
	if arg8 != nil {
		goto L_0ab8
	}
	goto L_0ae4
L_0ab8:
	if arg8 == nil {
		goto L_0ac9
	}
	goto L_0ae4
L_0ac9:
	// line 207
L_0ae4:
	// line 206
	// line 207
	return
L_0af5:
	// line 209
	return
L_0b0e:
	// line 201
	// line 65
	// line 194
	// line 195
	// line 198
	// line 199
	// line 65
	// line 199
	// line 194
	// line 195
	// line 198
	// line 202
	return
L_0b62:
	// line 188
	return
	// line 98
	// line 100
	// line 103
	// line 98
L_0ba7:
	// line 105
	if 9 != 7 {
		goto L_0bdd
	}
L_0bdd:
	// line 107
	// line 235
	goto L_0cd3
	// line 236
	// line 235
	// line 236
L_0cd3:
	// line 235
	// line 236
	r.activeAttempt = v7
	// line 237
	// line 238
	var recv10 any
	v10 := recv10.Add(1, r, v7)
	_ = v10
	// line 239
	// line 65
	// line 194
	// line 195
	// line 198
	// line 199
	// line 65
	// line 199
	// line 194
	// line 195
	// line 198
	// line 240
	goto L_0dd0
L_0dd0:
	// line 250
	return
	// line 186
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).BeginLogin.func2
// Source: internal/engines/codex/manager/oauth_manager.go:240 (VA: 0x140a15400, Size: 256 bytes)
func _oauthManager_BeginLogin_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 240
	// line 241
	// line 240
	// line 241
	// line 242
	// line 243
	// line 248
	v1 := _oauthManager_BeginLogin_func2_deferwrap2.run(arg5)
	_ = v1
	// line 249
	return
	return
	// line 240
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).BeginLogin.func2.deferwrap1
// Source: internal/engines/codex/manager/oauth_manager.go:241 (VA: 0x140a155a0, Size: 64 bytes)
func _oauthManager_BeginLogin_func2_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 241
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 241
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).BeginLogin.func2.deferwrap2
// Source: internal/engines/codex/manager/oauth_manager.go:242 (VA: 0x140a15560, Size: 64 bytes)
func _oauthManager_BeginLogin_func2_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 242
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).BeginLogin.func2.1
// Source: internal/engines/codex/manager/oauth_manager.go:243 (VA: 0x140a15500, Size: 96 bytes)
func _oauthManager_BeginLogin_func2_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 243
	// line 244
	v1 := arg1.IsCanceled(arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_0038
	}
	// line 245
	v2 := arg3.finishCleanup(arg4, arg5)
	_ = v2
L_0038:
	// line 247
	return
	// line 243
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).run
// Source: internal/engines/codex/manager/oauth_manager.go:253 (VA: 0x140a10ce0, Size: 5120 bytes)
func (r *oauthManager) run(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 253
	// line 254
	v1 := credentialio.PrivateDir(arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_07ee
	}
	// line 258
	if arg2 != nil {
		goto L_07ae
	}
	// line 262
	// line 263
	// line 265
	// line 266
	// line 271
	// line 272
	// line 271
	// line 276
	// line 46
	// line 271
	// line 63
	// line 70
	// line 277
	// line 198
	// line 277
	// line 279
	// line 65
	// line 278
	// line 194
	// line 195
	// line 278
	// line 195
	goto L_0253
	// line 278
	// line 198
	// line 278
	// line 63
	// line 70
	// line 281
L_0253:
	// line 280
	if arg2 == nil {
		goto L_0292
	}
	// line 281
	// line 282
	return
L_0292:
	// line 284
	// line 288
	// line 289
	if arg1 != nil {
		goto L_0651
	}
	// line 288
	// line 293
	// line 46
	// line 288
	// line 293
	// line 63
	if -1 != nil {
		goto L_0342
	}
	// line 70
	// line 301
	// line 297
L_0342:
	// line 294
	// line 46
	// line 63
	// line 70
	// line 301
	// line 297
	// line 295
	// line 301
	// line 302
	// line 96
	// line 302
	// line 96
	// line 97
	// line 98
	// line 97
	// line 98
	goto L_0887
	// line 296
	// line 65
	// line 194
	// line 195
	// line 198
	// line 297
	// line 65
	// line 297
	// line 194
	// line 195
	// line 198
	// line 298
	// line 299
	return
L_0651:
	// line 65
	// line 290
	v2 := r.fail(arg3, "login", 5, 16)
	_ = v2
	// line 291
	return
	// line 65
	// line 285
	v3 := r.fail(arg3, "initialize", 10, 16)
	_ = v3
	// line 286
	return
	// line 65
	// line 273
	v4 := r.fail(arg3, "runtime", 7, 16)
	_ = v4
	// line 274
	return
	// line 267
	v5 := r.fail(arg3, "runtime", 7)
	_ = v5
	// line 268
	return
L_07ae:
	// line 259
	v6 := r.fail(arg3, "canceled", 8)
	_ = v6
	// line 260
	return
L_07ee:
	// line 65
	// line 255
	v7 := r.fail(arg3, "candidate", 9, 16)
	_ = v7
	// line 256
	return
	// line 98
	// line 100
	// line 103
	// line 98
L_0887:
	// line 105
	if 15 != 7 {
		goto L_08bd
	}
L_08bd:
	// line 107
	// line 303
	// line 65
	// line 194
	// line 195
	// line 198
	// line 63
	// line 304
	// line 65
	// line 304
	// line 194
	// line 195
	// line 198
	// line 305
	// line 306
	if arg1 == nil {
		goto L_09ba
	}
	goto L_0a0a
L_09ba:
	if 1 == nil {
		goto L_0a05
	}
	goto L_0a0a
	goto L_0a0a
	goto L_0a0a
	goto L_0a0a
L_0a05:
L_0a0a:
	if 1 != nil {
		goto L_0c87
	}
	// line 314
	// line 46
	// line 63
	// line 70
	// line 315
	// line 319
	// line 96
	// line 319
	// line 96
	// line 97
	// line 98
	// line 97
	// line 98
	goto L_0d6c
	// line 316
	// line 65
	// line 194
	// line 195
	// line 198
	// line 317
	return
L_0c87:
	// line 307
	// line 65
	// line 308
	v8 := errors.Is(arg2)
	_ = v8
	if v8 == nil {
		goto L_0cf9
	}
	// line 309
	goto L_0d08
L_0cf9:
	// line 311
L_0d08:
	v9 := r.fail(arg3, "login", 5, 16)
	_ = v9
	// line 312
	return
	// line 98
	// line 100
	// line 103
	// line 98
L_0d6c:
	// line 105
	if 9 != 7 {
		goto L_0da2
	}
L_0da2:
	// line 107
	// line 320
	// line 65
	// line 194
	// line 195
	// line 198
	// line 321
	// line 322
	// line 321
	// line 326
	// line 330
	v10 := credentialio.Read(arg3, 5, 16)
	_ = v10
	// line 331
	if 5 != nil {
		goto L_12c3
	}
	// line 330
	// line 335
	v11 := model.ValidateAuth(v10, arg3, 5, 16)
	_ = v11
	// line 336
	// line 335
	// line 336
	if arg1 != nil {
		goto L_0f1b
	}
	goto L_0f56
L_0f1b:
	v12 := strings.EqualFold(v11, 16)
	_ = v12
	// line 349
	// line 340
	// line 349
	// line 336
	// line 349
L_0f56:
	// line 336
	if v12 == nil {
		goto L_0f95
	}
	// line 337
	v13 := r.fail(arg3, "identity", 8)
	_ = v13
	// line 338
	return
L_0f95:
	// line 340
	goto L_1080
	if v13 == nil {
		goto L_1051
	}
	goto L_102a
	// line 349
	// line 63
L_102a:
	// line 349
	// line 63
	// line 349
	// line 340
	// line 349
	// line 340
	goto L_1080
L_1051:
	// line 349
	// line 63
	// line 349
L_1080:
	// line 340
	// line 341
	v14 := r.fail(arg3, "identity", 8)
	_ = v14
	// line 342
	return
	// line 344
	// line 46
	// line 335
	// line 63
	if 1 != nil {
		goto L_110f
	}
	// line 70
	// line 349
	// line 345
	// line 349
L_110f:
	// line 345
	// line 346
	// line 65
	// line 194
	// line 195
	// line 198
	// line 347
	return
	// line 349
	goto L_11c7
L_11c7:
	// line 350
	// line 65
	// line 194
	// line 195
	// line 198
	// line 351
	v15 := r.save(arg1, arg2, arg3, 5)
	_ = v15
	if v15 == nil {
		goto L_12ba
	}
	// line 355
	v16 := errors.As(v15, 8, 5, arg2)
	_ = v16
	// line 352
	v17 := r.fail(arg3, "saving", 6, v15)
	_ = v17
L_12ba:
	// line 354
	return
L_12c3:
	// line 332
	v18 := r.fail(arg3, "candidate-read", 14)
	_ = v18
	// line 333
	return
	// line 65
	// line 327
	v19 := r.fail(arg3, "candidate", 9, 16)
	_ = v19
	// line 328
	return
	// line 65
	// line 323
	v20 := r.fail(arg3, "account-read", 12, 16)
	_ = v20
	// line 324
	return
	// line 253
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).save
// Source: internal/engines/codex/manager/oauth_manager.go:358 (VA: 0x140a120e0, Size: 2848 bytes)
func (r *oauthManager) save(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 358
	// line 63
	// line 359
	// line 46
	// line 63
	// line 359
	// line 63
	if arg6 != nil {
		goto L_008b
	}
	// line 70
	// line 375
	// line 63
	// line 375
	// line 361
L_008b:
	// line 360
	// line 63
	// line 46
	// line 70
	// line 375
	// line 362
	// line 375
	// line 361
	// line 63
	// line 46
	// line 70
	// line 375
	// line 362
	// line 375
	// line 362
	// line 363
	if r.closed != 0 {
		goto L_0984
	}
	// line 367
	// line 371
	// line 375
	if arg2 != nil {
		goto L_090d
	}
	// line 379
	// line 20
	// line 379
	// line 383
	// line 379
	goto L_0203
	// line 23
	// line 379
	// line 23
	goto L_01e9
	// line 379
	// line 23
	// line 383
	// line 23
	goto L_01e9
	// line 383
L_01e9:
	// line 23
	if 0 == nil {
		goto L_01fd
	}
	// line 379
	goto L_0203
L_01fd:
L_0203:
	if 0 != nil {
		goto L_08de
	}
	// line 383
	// line 267
	// line 383
	v1 := time.Since(arg3, _oauthManager_save_func1, r)
	_ = v1
	if r.saveRetryTTL <= v1 {
		goto L_08b5
	}
	// line 393
	// line 387
	// line 388
	// line 389
	return
	// line 392
	goto L_0304
L_0304:
	// line 391
	v2 := new(struct{})
	_ = v2
	// line 392
	// line 391
	goto L_03a4
	// line 392
L_03a4:
	// line 391
	// line 392
	s3 := "oauth_" + 6 + arg3
	_ = s3
	// line 393
	// line 394
	// line 393
	// line 394
	v4 := errors.Is()
	_ = v4
	if v4 == nil {
		goto L_088d
	}
	// line 402
	// line 398
	// line 399
	// line 400
	return
	// line 402
	// line 403
	// line 404
	// line 405
	goto L_0552
	// line 407
L_0552:
	// line 411
	// line 412
	// line 413
	// line 412
	// line 413
	// line 412
	// line 413
	// line 414
	// line 415
	// line 86
	// line 89
	v5 := time.stopTimer(arg3)
	_ = v5
	// line 417
	// line 418
	// line 96
	// line 97
	// line 98
	// line 97
	// line 98
	goto L_09d9
	// line 407
	// line 408
	// line 409
	return
L_088d:
	// line 395
	// line 396
	return
L_08b5:
	// line 384
	// line 385
	return
L_08de:
	// line 379
	// line 380
	// line 381
	return
L_090d:
	// line 375
	// line 376
	// line 377
	return
	// line 372
	// line 373
	return
	// line 368
	// line 369
	return
L_0984:
	// line 364
	// line 365
	return
	// line 98
	// line 100
	// line 103
	// line 98
L_09d9:
	// line 105
	if 7 != 7 {
		goto L_0a10
	}
L_0a10:
	// line 107
	// line 419
	goto L_0a9d
L_0a9d:
	r.activeAttempt = 0
	// line 421
	// line 422
	v6 := r.finishCleanup(arg3, r.activeAttempt)
	_ = v6
	return
	// line 87
	// line 358
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).save.func1
// Source: internal/engines/codex/manager/oauth_manager.go:362 (VA: 0x140a155e0, Size: 128 bytes)
func _oauthManager_save_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 362
	// line 194
	// line 195
	// line 65
	// line 198
	// line 362
	// line 194
	// line 195
	// line 65
	// line 198
	// line 362
	// line 65
	// line 362
	// line 194
	// line 195
	// line 198
	// line 362
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).fail
// Source: internal/engines/codex/manager/oauth_manager.go:424 (VA: 0x140a12c00, Size: 2208 bytes)
func (r *oauthManager) fail(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 424
	// line 63
	// line 425
	// line 46
	// line 63
	// line 425
	// line 63
	// line 70
	// line 454
	// line 46
	// line 438
	// line 454
	// line 438
	// line 426
	// line 46
	// line 63
	// line 70
	// line 454
	// line 434
	// line 46
	// line 438
	// line 454
	// line 438
	// line 198
	// line 46
	// line 427
	// line 63
	if 1 != nil {
		goto L_01a0
	}
	// line 70
	// line 454
	// line 434
	// line 428
	// line 438
	// line 454
	// line 438
	// line 198
L_01a0:
	// line 428
	// line 434
	if r.closed == 0 {
		goto L_021d
	}
	// line 436
L_021d:
	// line 438
	// line 439
	if 0 == nil {
		goto L_037d
	}
	// line 441
	// line 267
	// line 441
	// line 442
	v1 := time.Now(arg1, arg2, arg3)
	_ = v1
	// line 443
	goto L_02f5
L_02f5:
	v2 := time.AfterFunc(r.saveRetryTTL, 24, arg3)
	_ = v2
	goto L_033a
L_033a:
	// line 194
	// line 454
	// line 198
	goto L_0446
L_037d:
	// line 446
	// line 447
	// line 446
	// line 447
	// line 446
	// line 447
	// line 448
	// line 449
	if r.activeAttempt != arg1 {
		goto L_0410
	}
	// line 450
	r.activeAttempt = 0
L_0410:
	// line 194
	// line 454
	// line 198
	// line 454
L_0446:
	// line 96
	// line 97
	// line 98
	// line 97
	// line 98
	goto L_06e7
	// line 429
	// line 65
	// line 194
	// line 195
	// line 198
	// line 194
	// line 198
	// line 430
	// line 65
	// line 194
	// line 195
	// line 198
	// line 431
	// line 65
	// line 431
	// line 194
	// line 195
	// line 198
	// line 432
	return
	// line 98
	// line 100
	// line 103
	// line 98
L_06e7:
	// line 105
	if arg3 != 7 {
		goto L_0717
	}
L_0717:
	// line 107
	// line 455
	// line 65
	// line 194
	// line 195
	// line 198
	// line 459
	// line 456
	// line 65
	// line 194
	// line 195
	// line 198
	// line 457
	// line 459
	// line 457
	// line 65
	// line 457
	// line 194
	// line 195
	// line 438
	// line 195
	goto L_081c
	// line 198
	// line 438
	// line 459
L_081c:
	// line 458
	if 0 != nil {
		goto L_0826
	}
	// line 459
	v3 := r.finishCleanup(arg1)
	_ = v3
L_0826:
	// line 461
	return
	// line 424
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).fail.func1
// Source: internal/engines/codex/manager/oauth_manager.go:443 (VA: 0x140a15660, Size: 64 bytes)
func _oauthManager_fail_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 443
	v1 := arg2.expire(arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).expire
// Source: internal/engines/codex/manager/oauth_manager.go:462 (VA: 0x140a134a0, Size: 1504 bytes)
func (r *oauthManager) expire(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 462
	// line 63
	// line 463
	// line 46
	// line 63
	// line 463
	// line 63
	// line 70
	// line 46
	// line 464
	// line 46
	// line 63
	// line 70
	// line 198
	// line 194
	// line 46
	// line 465
	// line 63
	// line 70
	// line 198
	// line 194
	// line 466
	// line 198
	// line 466
	// line 472
	// line 473
	// line 474
	// line 473
	// line 474
	// line 473
	// line 474
	// line 475
	// line 476
	// line 96
	// line 97
	// line 98
	// line 97
	// line 98
	goto L_0452
	// line 467
	// line 65
	// line 194
	// line 195
	// line 198
	// line 194
	// line 468
	// line 65
	// line 194
	// line 195
	// line 198
	// line 469
	// line 65
	// line 469
	// line 194
	// line 195
	// line 198
	// line 470
	return
	// line 98
	// line 100
	// line 103
	// line 98
L_0452:
	// line 105
	if 7 != 7 {
		goto L_0482
	}
L_0482:
	// line 107
	// line 477
	if r.activeAttempt != arg1 {
		goto L_0518
	}
	// line 478
	r.activeAttempt = 0
L_0518:
	// line 481
	// line 65
	// line 194
	// line 195
	// line 198
	// line 194
	// line 484
	// line 482
	// line 65
	// line 194
	// line 195
	// line 198
	// line 483
	// line 484
	// line 483
	// line 65
	// line 483
	// line 194
	// line 195
	// line 198
	// line 484
	v1 := r.finishCleanup(arg1, r.gate, -1)
	_ = v1
	// line 485
	return
	// line 462
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).cleanup
// Source: internal/engines/codex/manager/oauth_manager.go:486 (VA: 0x140a13a80, Size: 1120 bytes)
func (r *oauthManager) cleanup(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 486
	// line 63
	// line 486
	// line 63
	// line 487
	// line 63
	// line 46
	// line 70
	// line 502
	// line 488
	// line 489
	// line 46
	// line 63
	if 1 != nil {
		goto L_00e6
	}
	// line 46
	// line 70
	// line 502
	// line 490
	// line 198
L_00e6:
	// line 490
	// line 491
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_0160
	}
	// line 198
	// line 502
	// line 492
	// line 502
	// line 498
	// line 494
	// line 495
L_0160:
	// line 492
	// line 493
	v1 := context.WithTimeout(_oauthManager_cleanup_deferwrap1, arg1, 5000000000, arg3)
	_ = v1
	// line 494
	// line 493
	// line 494
	v2 := arg1.IsCommitted(5000000000, arg3, _oauthManager_cleanup_deferwrap1)
	_ = v2
	if v2 == nil {
		goto L_01bd
	}
	// line 497
	// line 494
	goto L_01ea
L_01bd:
	// line 495
	// line 497
L_01ea:
	// line 498
	// line 502
	v3 := filepath.Rel(r.runtimeBaseDir)
	_ = v3
	// line 503
	// line 506
	// line 503
	goto L_02c4
	goto L_0295
	// line 502
	// line 503
	// line 506
	// line 471
	// line 503
	// line 471
L_0295:
	// line 503
	if 1 == nil {
		goto L_02a2
	}
	goto L_02c4
L_02a2:
	// line 471
	v4 := filepath.Dir(1)
	_ = v4
	// line 503
	goto L_02ba
L_02ba:
	// line 506
L_02c4:
	// line 503
	if 1 != nil {
		goto L_0355
	}
	// line 506
	v5 := credentialio.CheckPath(1)
	_ = v5
	if v5 == nil {
		goto L_030d
	}
	// line 507
	return
L_030d:
	// line 509
	// line 74
	v6 := os.removeAll(arg1)
	_ = v6
	// line 509
	return
L_0355:
	// line 65
	// line 504
	return
	// line 65
	// line 499
	return
	return
	// line 486
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).cleanup.deferwrap1
// Source: internal/engines/codex/manager/oauth_manager.go:488 (VA: 0x140a156a0, Size: 64 bytes)
func _oauthManager_cleanup_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 488
	// line 65
	// line 194
	// line 195
	// line 198
	// line 488
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).finishCleanup
// Source: internal/engines/codex/manager/oauth_manager.go:511 (VA: 0x140a13ee0, Size: 448 bytes)
func (r *oauthManager) finishCleanup(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 511
	// line 63
	// line 511
	// line 512
	v1 := r.cleanup(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 513
	// line 46
	// line 512
	// line 513
	// line 63
	// line 512
	// line 70
	// line 514
	// line 515
	// line 514
	// line 515
	if v1 != nil {
		goto L_0115
	}
	// line 519
	// line 520
	// line 522
	return
L_0115:
	// line 516
	// line 65
	// line 517
	return
	return
	// line 511
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).finishCleanup.deferwrap1
// Source: internal/engines/codex/manager/oauth_manager.go:514 (VA: 0x140a156e0, Size: 64 bytes)
func _oauthManager_finishCleanup_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 514
	// line 65
	// line 194
	// line 195
	// line 198
	// line 514
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).CancelActiveLogin
// Source: internal/engines/codex/manager/oauth_manager.go:524 (VA: 0x140a140a0, Size: 2048 bytes)
// Recovered signature: func() error
func (r *oauthManager) CancelActiveLogin(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 524
	// line 63
	// line 525
	// line 46
	// line 63
	// line 525
	// line 63
	if arg5 != nil {
		goto L_005a
	}
	// line 70
	// line 46
L_005a:
	// line 526
	// line 46
	// line 63
	if arg5 != nil {
		goto L_0094
	}
	// line 70
	// line 527
	// line 198
L_0094:
	// line 527
	// line 528
	if r.activeAttempt == nil {
		goto L_0443
	}
	// line 527
	// line 540
	// line 46
	// line 63
	// line 70
	// line 194
	// line 198
	// line 541
	// line 198
	// line 541
	// line 547
	// line 548
	// line 549
	// line 548
	// line 549
	// line 548
	// line 549
	// line 550
	// line 551
	// line 552
	// line 86
	// line 89
	v1 := time.stopTimer(r.activeAttempt, r, 1, r.gate)
	_ = v1
	// line 554
	// line 96
	// line 97
	// line 98
	// line 97
	// line 98
	goto L_0596
	// line 542
	// line 65
	// line 194
	// line 195
	// line 198
	// line 194
	// line 198
	// line 543
	// line 65
	// line 194
	// line 195
	// line 198
	// line 544
	// line 65
	// line 544
	// line 194
	// line 195
	// line 198
	// line 545
	return
L_0443:
	// line 529
	goto L_0487
L_047a:
L_0487:
	// line 530
	v2 := r.attempts.IsCommitted(r.gate)
	_ = v2
	if v2 == nil {
		goto L_047a
	}
	// line 531
	// line 65
	// line 194
	// line 195
	if v2 == nil {
		goto L_04d9
	}
	// line 198
	// line 532
L_04d9:
	// line 65
	// line 532
	// line 194
	// line 195
	if v2 == nil {
		goto L_04f0
	}
	// line 198
L_04f0:
	// line 533
	return
	// line 536
	// line 65
	// line 194
	// line 195
	if v2 == nil {
		goto L_0534
	}
	// line 198
	// line 537
L_0534:
	// line 65
	// line 537
	// line 194
	// line 195
	if v2 == nil {
		goto L_054b
	}
	// line 198
L_054b:
	// line 538
	return
	// line 98
	// line 100
	// line 103
	// line 98
L_0596:
	// line 105
	if 8 != 7 {
		goto L_05c8
	}
L_05c8:
	// line 107
	// line 555
	goto L_0652
L_0652:
	r.activeAttempt = 0
	// line 557
	// line 65
	// line 194
	// line 195
	// line 198
	// line 194
	// line 560
	// line 558
	// line 65
	// line 194
	// line 195
	// line 198
	// line 559
	// line 560
	// line 559
	// line 65
	// line 559
	// line 194
	// line 195
	// line 198
	// line 560
	v3 := r.cleanup(r.activeAttempt, r.gate)
	_ = v3
	// line 561
	// line 170
	v4 := time.NewTimer(20000000000, r.activeAttempt, r.gate)
	_ = v4
	// line 562
	// line 563
	// line 564
	// line 562
	// line 564
	if v4 == nil {
		goto L_078e
	}
	// line 568
	v5 := r.finishCleanup(r.activeAttempt, 2, 1)
	_ = v5
	return
L_078e:
	// line 65
	// line 565
	return
	// line 87
	// line 524
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).IsAttemptActive
// Source: internal/engines/codex/manager/oauth_manager.go:570 (VA: 0x140a148a0, Size: 192 bytes)
// Recovered signature: func() bool
func (r *oauthManager) IsAttemptActive(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 570
	// line 63
	// line 571
	// line 63
	if 1 != nil {
		goto L_004c
	}
	// line 46
	// line 70
	// line 572
L_004c:
	// line 573
	return
	return
	// line 570
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).IsAttemptActive.deferwrap1
// Source: internal/engines/codex/manager/oauth_manager.go:572 (VA: 0x140a15720, Size: 64 bytes)
func _oauthManager_IsAttemptActive_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 572
	// line 65
	// line 194
	// line 195
	// line 198
	// line 572
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).GetActiveAttempt
// Source: internal/engines/codex/manager/oauth_manager.go:575 (VA: 0x140a14960, Size: 192 bytes)
// Recovered signature: func() *OAuthAttempt
func (r *oauthManager) GetActiveAttempt(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 575
	// line 63
	// line 576
	// line 63
	if 1 != nil {
		goto L_0050
	}
	// line 46
	// line 70
	// line 577
L_0050:
	// line 578
	return
	return
	// line 575
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).GetActiveAttempt.deferwrap1
// Source: internal/engines/codex/manager/oauth_manager.go:577 (VA: 0x140a15760, Size: 64 bytes)
func _oauthManager_GetActiveAttempt_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 577
	// line 65
	// line 194
	// line 195
	// line 198
	// line 577
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).RetrySave
// Source: internal/engines/codex/manager/oauth_manager.go:580 (VA: 0x140a14a20, Size: 608 bytes)
// Recovered signature: func(context.Context, string) error
func (r *oauthManager) RetrySave(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 580
	// line 63
	// line 46
	// line 63
	// line 581
	// line 63
	if 1 != nil {
		goto L_007c
	}
	// line 70
	// line 582
L_007c:
	// line 584
	// line 65
	// line 583
	// line 194
	// line 195
	// line 583
	// line 195
	goto L_00e0
	// line 583
	// line 198
	// line 583
	// line 588
	// line 597
L_00e0:
	// line 585
	// line 588
	// line 591
	var recv1 any
	v1 := recv1.GetStage(-1, arg4, r.closed, r)
	_ = v1
	// line 592
	v2 := arg4.IsCommitted(r.closed, r)
	_ = v2
	if v2 == nil {
		goto L_013d
	}
	// line 593
	return
L_013d:
	// line 595
	return
	// line 597
	v3 := r.save(arg1, arg2, r.closed)
	_ = v3
	// line 598
	if v3 == nil {
		goto L_01dd
	}
	// line 597
	// line 355
	v4 := errors.As(v3, 8, r.closed, r)
	_ = v4
	// line 599
	v5 := r.fail("saving", 6, v3)
	_ = v5
	// line 601
L_01dd:
	return
	// line 589
	return
	// line 586
	return
	// line 580
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*oauthManager).Close
// Source: internal/engines/codex/manager/oauth_manager.go:603 (VA: 0x140a14c80, Size: 640 bytes)
// Recovered signature: func() error
func (r *oauthManager) Close(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 603
	// line 63
	// line 604
	// line 46
	// line 63
	// line 604
	// line 63
	// line 70
	// line 46
	// line 605
	// line 46
	// line 63
	// line 70
	// line 198
	// line 606
	r.closed = 1
	// line 607
	// line 65
	// line 194
	// line 195
	// line 198
	// line 70
	// line 608
	// line 65
	// line 608
	// line 194
	// line 195
	// line 198
	// line 609
	v1 := r.CancelActiveLogin(-1, r.gate, arg3, 1, arg5)
	_ = v1
	// line 610
	v2 := errors.Is(v1, 1, arg5)
	_ = v2
	if v2 != nil {
		goto L_0117
	}
	v3 := errors.Is(v1, 1, arg5)
	_ = v3
	if v3 == nil {
		goto L_011d
	}
L_0117:
	goto L_0127
L_011d:
	// line 613
L_0127:
	v4 := r.Wait(1, arg5)
	_ = v4
	// line 614
	// line 46
	// line 63
	if 1 != nil {
		goto L_0176
	}
	// line 70
	// line 615
L_0176:
	// line 616
	goto L_01b0
L_01b0:
	r.attempts = r.attempts
	// line 617
	// line 65
	// line 194
	// line 195
	// line 198
	// line 618
	goto L_0211
L_0207:
L_0211:
	// line 619
	v5 := r.finishCleanup(r.attempts, arg5)
	_ = v5
	if v5 == nil {
		goto L_0207
	}
	// line 620
	return
	// line 623
	return
	// line 603
	goto L_0000
	return
}
