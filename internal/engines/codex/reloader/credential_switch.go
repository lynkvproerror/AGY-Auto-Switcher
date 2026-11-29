// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/reloader/credential_switch.go).
package reloader

import (
	"as-auto-switcher/internal/engines/codex/model"
	"as-auto-switcher/internal/platform/credentialio"
	"context"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type SwitchStage string

type SessionReloader interface {
	GetActiveSessionEmail()  // sig: () (string, error)
	PrepareSwitch()          // sig: (context.Context, string) (model.PreparedTarget, error)
	Reconcile()              // sig: () error
	RecoverPendingJournals() // sig: () error
	SwitchCredentials()      // sig: (context.Context, model.PreparedTarget, model.SessionSnapshot) (model.CredentialSwitchResult, error)
}

type DesktopLifecycle interface {
	IsRunning()       // sig: (context.Context) (bool, int, error)
	OpenThread()      // sig: (context.Context, string) error
	Start()           // sig: (context.Context) (model.RestartInfo, error)
	StartWithThread() // sig: (context.Context, string) (model.RestartInfo, error)
	Stop()            // sig: (context.Context, int) error
	VerifyIdentity()  // sig: (context.Context, int, string) (bool, error)
}

type VerifiedDesktop interface {
	IsRunning()       // sig: (context.Context) (bool, int, error)
	OpenThread()      // sig: (context.Context, string) error
	Probe()           // sig: (context.Context) (DesktopState, error)
	Quiescent()       // sig: (context.Context, string) error
	Start()           // sig: (context.Context) (model.RestartInfo, error)
	StartWithThread() // sig: (context.Context, string) (model.RestartInfo, error)
	Stop()            // sig: (context.Context, int) error
	VerifyIdentity()  // sig: (context.Context, int, string) (bool, error)
	WaitPipeReady()   // sig: (context.Context, int, time.Duration) error
}

// Binding size=64 bytes
type Binding struct {
	Email      string // +0x0
	AccountID  string // +0x10
	Generation string // +0x20
	AuthPath   string // +0x30
}

// processEntry size=64 bytes
type processEntry struct {
	PID          uint32    // +0x0
	ParentPID    uint32    // +0x4
	ExeName      string    // +0x8
	ImagePath    string    // +0x18
	CreationTime time.Time // +0x28
}

// sessionReloader size=128 bytes
type sessionReloader struct {
	store          store.AccountStore       // +0x0
	desktop        DesktopLifecycle         // +0x10
	gate           *model.Coordinator       // +0x20
	activeAuthPath string                   // +0x28
	journalDir     string                   // +0x38
	backupDir      string                   // +0x48
	bindingPath    string                   // +0x58
	nowFunc        func() time.Time         // +0x68
	refresher      connector.TokenRefresher // +0x70
}

// DesktopState size=112 bytes
type DesktopState struct {
	Running          bool   // +0x0
	PID              int    // +0x8
	ProcessKey       string // +0x10
	AuthPath         string // +0x20
	Backend          string // +0x30
	LauncherVerified bool   // +0x40
	BusyKnown        bool   // +0x41
	Busy             bool   // +0x42
	WritersSafe      bool   // +0x43
	Email            string // +0x48
	AccountID        string // +0x58
	Ready            bool   // +0x68
}

// JournalEntry size=368 bytes
type JournalEntry struct {
	OperationID       string                `json:"operation_id"`               // +0x0
	Stage             SwitchStage           `json:"stage"`                      // +0x10
	AuthPath          string                `json:"auth_path"`                  // +0x20
	TargetEmail       string                `json:"target_email"`               // +0x30
	TargetAccountID   string                `json:"target_account_id"`          // +0x40
	TargetGeneration  string                `json:"target_generation"`          // +0x50
	TargetRevision    uint64                `json:"target_revision"`            // +0x60
	TargetFingerprint string                `json:"target_fingerprint"`         // +0x68
	PriorActiveEmail  string                `json:"prior_active_email"`         // +0x78
	PriorAccountID    string                `json:"prior_account_id"`           // +0x88
	PriorGeneration   string                `json:"prior_generation"`           // +0x98
	PriorHadAuth      bool                  `json:"prior_had_auth"`             // +0xa8
	PriorAuthBackup   string                `json:"prior_auth_backup"`          // +0xb0
	PriorFingerprint  string                `json:"prior_fingerprint"`          // +0xc0
	PriorAppRunning   bool                  `json:"prior_app_running"`          // +0xd0
	PriorProcessKey   string                `json:"prior_process_key"`          // +0xd8
	Snapshot          model.SessionSnapshot `json:"session_snapshot"`           // +0xe8
	AffectedChats     []ipc.ChatTurnRef     `json:"affected_chats,omitempty"`   // +0x110
	CaptureWarnings   []string              `json:"capture_warnings,omitempty"` // +0x128
	CreatedAt         time.Time             `json:"created_at"`                 // +0x140
	UpdatedAt         time.Time             `json:"updated_at"`                 // +0x158
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).PrepareSwitch
// Source: internal/engines/codex/reloader/credential_switch.go:17 (VA: 0x14064bec0, Size: 5088 bytes)
// Recovered signature: func(context.Context, string) (model.PreparedTarget, error)
func (r *sessionReloader) PrepareSwitch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 17
	// line 22
	// line 17
	// line 18
	// line 22
	if arg2 == nil {
		goto L_01c1
	}
	// line 20
	v1 := new(struct{})
	_ = v1
	goto L_013f
L_013f:
	// line 23
	return
L_01c1:
	// line 25
	v2 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 26
	// line 25
	// line 29
	// line 46
	// line 25
	// line 29
	// line 63
	// line 70
	// line 30
	// line 20
	// line 30
	// line 20
	// line 31
	goto L_02ad
	// line 23
	goto L_0295
L_0295:
	if 0 == nil {
		goto L_02a9
	}
	// line 31
	goto L_02ad
L_02a9:
L_02ad:
	if 0 == nil {
		goto L_03e3
	}
	// line 20
	v4 := new(struct{})
	_ = v4
	goto L_034d
L_034d:
	// line 32
	return
L_03e3:
	// line 34
	v5 := os.ReadDir(v3, arg5)
	_ = v5
	// line 35
	if 0 != nil {
		goto L_0409
	}
	goto L_0448
L_0409:
	// line 34
	// line 91
	v6 := os.underlyingErrorIs(v3, arg5)
	_ = v6
	// line 35
	// line 38
	// line 20
L_0448:
	// line 35
	if v6 != nil {
		goto L_1132
	}
	// line 38
	// line 41
	if r.store == nil {
		goto L_0ea8
	}
	// line 44
	// line 45
	if v3 == nil {
		goto L_0601
	}
	// line 44
	// line 47
	v7 := errors.Is(v3, r.store, arg5)
	_ = v7
	// line 20
	v8 := new(struct{})
	_ = v8
	// line 50
	// line 20
	goto L_056a
L_056a:
	// line 50
	// line 47
	return
L_0601:
	// line 44
	// line 52
	v9 := model.ValidateAuth(r.store, arg5)
	_ = v9
	// line 53
	if r.store == nil {
		goto L_0642
	}
	// line 20
	// line 53
	goto L_0681
L_0642:
	goto L_0681
	// line 64
	// line 20
	// line 64
L_0681:
	// line 53
	if 1 == nil {
		goto L_07c6
	}
	// line 54
	// line 20
	v10 := new(struct{})
	_ = v10
	goto L_0730
L_0730:
	// line 54
	return
L_07c6:
	// line 56
	v11 := r.probe(v10, r.store, arg5)
	_ = v11
	// line 57
	// line 56
	// line 20
	v12 := new(struct{})
	_ = v12
	goto L_0940
L_0940:
	// line 58
	return
	// line 60
	v13 := r.readBinding(v12, r.store, arg5)
	_ = v13
	// line 61
	// line 60
	// line 20
	v14 := new(struct{})
	_ = v14
	goto L_0b04
L_0b04:
	// line 62
	return
	// line 64
	v15 := hashBytes(r.store, arg5)
	_ = v15
	// line 65
	goto L_0d2a
	v16 := strings.EqualFold(v3)
	_ = v16
	if v16 == nil {
		goto L_0cf8
	}
	goto L_0cc6
L_0cc6:
	// line 18
	// line 65
	goto L_0d2a
L_0cf8:
	// line 18
	// line 65
L_0d2a:
	if 0 == nil {
		goto L_0db1
	}
	goto L_0d76
	// line 18
	// line 65
L_0d76:
	goto L_0db3
	// line 18
	// line 65
	goto L_0db3
	goto L_0db3
L_0db1:
L_0db3:
	if 0 == nil {
		goto L_0e33
	}
	goto L_0ded
	// line 18
L_0ded:
	// line 65
	goto L_0e35
	// line 18
	// line 65
	goto L_0e35
	goto L_0e35
L_0e33:
L_0e35:
	// line 66
	return
L_0ea8:
	// line 65
	// line 20
	v17 := new(struct{})
	_ = v17
	goto L_0f60
L_0f60:
	// line 42
	return
	// line 39
	// line 20
	v18 := new(struct{})
	_ = v18
	goto L_109c
L_109c:
	// line 39
	return
L_1132:
	// line 20
	v19 := new(struct{})
	_ = v19
	goto L_11bc
L_11bc:
	// line 36
	return
	// line 27
	// line 20
	v20 := new(struct{})
	_ = v20
	goto L_12f3
L_12f3:
	// line 27
	return
	return
	// line 17
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).PrepareSwitch.deferwrap1
// Source: internal/engines/codex/reloader/credential_switch.go:30 (VA: 0x14065a6c0, Size: 64 bytes)
func _sessionReloader_PrepareSwitch_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 30
	// line 65
	// line 194
	// line 195
	// line 198
	// line 30
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).SwitchCredentials
// Source: internal/engines/codex/reloader/credential_switch.go:68 (VA: 0x14064d2a0, Size: 704 bytes)
// Recovered signature: func(context.Context, model.PreparedTarget, model.SessionSnapshot) (model.CredentialSwitchResult, error)
func (r *sessionReloader) SwitchCredentials(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 68
	// line 69
	// line 68
	// line 69
	if arg2 == nil {
		goto L_0144
	}
	// line 70
	v1 := new(struct{})
	_ = v1
	goto L_0105
L_0105:
	return
L_0144:
	// line 73
	v2 := r.switchCredentials(arg3, arg4, arg5, arg6, arg7)
	_ = v2
	return
	// line 68
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).switchCredentials
// Source: internal/engines/codex/reloader/credential_switch.go:75 (VA: 0x14064d560, Size: 22720 bytes)
func (r *sessionReloader) switchCredentials(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 75
	// line 79
	// line 75
	// line 76
	// line 77
	// line 78
	// line 79
	// line 93
	v1 := strings.TrimSpace(_sessionReloader_switchCredentials_func1, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, _sessionReloader_switchCredentials_func1, arg3, arg4, arg5)
	_ = v2
	// line 94
	// line 97
	// line 46
	// line 97
	// line 63
	if 1 != nil {
		goto L_0178
	}
	// line 70
	// line 98
L_0178:
	// line 100
	// line 20
	// line 100
	goto L_0200
	// line 23
	goto L_01e4
L_01e4:
	if 0 == nil {
		goto L_01f8
	}
	// line 100
	goto L_0200
L_01f8:
L_0200:
	if 0 != nil {
		goto L_0c48
	}
	// line 103
	if r.store == 0 {
		goto L_0bdc
	}
	// line 107
	v3 := os.ReadDir(r.journalDir, r, arg3, arg5)
	_ = v3
	// line 108
	if arg3 == nil {
		goto L_0270
	}
	// line 107
	// line 91
	v4 := os.underlyingErrorIs(arg3, arg5)
	_ = v4
	// line 108
	if v4 == nil {
		goto L_0b6e
	}
	// line 111
L_0270:
	// line 115
	// line 116
	if v2 != nil {
		goto L_0a8e
	}
	// line 115
	// line 119
	goto L_0300
	goto L_0300
L_0300:
	v5 := hashBytes(arg5)
	_ = v5
	goto L_0348
L_0348:
	if 1 == nil {
		goto L_044e
	}
	// line 120
	v6 := new(struct{})
	_ = v6
	// line 310
	// line 120
	// line 310
	return
L_044e:
	// line 122
	v7 := model.ValidateAuth()
	_ = v7
	// line 123
	// line 122
	// line 123
	goto L_04b8
	// line 139
L_04b8:
	// line 123
	if 1 == nil {
		goto L_0528
	}
	// line 124
	// line 310
	// line 124
	// line 310
	return
L_0528:
	// line 126
	v8 := r.probe()
	_ = v8
	// line 127
	// line 126
	// line 130
	v9 := r.readBinding()
	_ = v9
	// line 131
	// line 138
	// line 139
	// line 138
	goto L_0732
	v10 := strings.EqualFold(v2)
	_ = v10
	if v10 == nil {
		goto L_0728
	}
	goto L_0732
	// line 139
	// line 138
	goto L_0732
L_0728:
	// line 139
L_0732:
	// line 138
	if 0 == nil {
		goto L_07a6
	}
	// line 139
	goto L_076d
L_076d:
	goto L_07a8
	// line 170
	// line 139
	goto L_07a8
	goto L_07a8
L_07a6:
L_07a8:
	if 0 == nil {
		goto L_089b
	}
	goto L_07f5
	// line 170
	// line 173
L_07f5:
	// line 139
	goto L_0838
	// line 170
	// line 173
L_0838:
	// line 139
	// line 140
	// line 141
	// line 310
	// line 141
	// line 310
	return
L_089b:
	// line 147
	v11 := credentialio.PrivateDir(r.journalDir, r)
	_ = v11
	if v11 != nil {
		goto L_096e
	}
	// line 150
	v12 := credentialio.PrivateDir(r.backupDir, r)
	_ = v12
	if v12 != nil {
		goto L_0910
	}
	// line 154
	// line 155
	goto L_0d91
L_0910:
	// line 151
	// line 310
	// line 151
	// line 310
	return
L_096e:
	// line 148
	// line 310
	// line 148
	// line 310
	return
	// line 132
	// line 310
	// line 132
	// line 310
	return
	// line 128
	// line 310
	// line 128
	// line 310
	return
L_0a8e:
	// line 117
	// line 310
	// line 117
	// line 310
	return
	// line 112
	// line 113
	// line 310
	// line 113
	// line 310
	return
L_0b6e:
	// line 109
	// line 310
	// line 109
	// line 310
	return
L_0bdc:
	// line 104
	// line 310
	// line 104
	// line 310
	return
L_0c48:
	// line 101
	// line 310
	// line 101
	// line 310
	return
	// line 95
	// line 310
	// line 95
	// line 310
	return
	// line 79
	// line 310
	return
L_0d61:
	// line 156
	// line 155
L_0d91:
	// line 156
	// line 155
	// line 156
	// line 155
	// line 156
	// line 155
	// line 156
	goto L_0d61
	// line 155
	// line 161
	// line 162
	v13 := rand.Read(1, 16)
	_ = v13
	// line 127
	// line 128
	// line 47
	goto L_0fd3
	// line 163
	// line 310
	// line 163
	// line 310
	return
	// line 49
	// line 47
	// line 50
L_0fd3:
	// line 47
	// line 48
	if 0 >= 32 {
		goto L_585c
	}
	// line 49
	goto L_584d
	// line 129
	// line 173
	v14 := hashBytes()
	_ = v14
	// line 176
	v15 := strings.ToLower()
	_ = v15
	// line 181
	// line 165
	v16 := new(struct{})
	_ = v16
	// line 166
	goto L_1101
L_1101:
	// line 167
	// line 168
	// line 169
	// line 170
	// line 169
	goto L_117b
	// line 170
L_117b:
	// line 169
	// line 170
	// line 171
	// line 172
	// line 173
	goto L_11f5
L_11f5:
	// line 174
	// line 175
	// line 176
	// line 175
	goto L_1247
	// line 176
L_1247:
	// line 175
	// line 176
	// line 177
	// line 165
	// line 177
	// line 178
	// line 179
	// line 178
	// line 179
	// line 180
	// line 181
	// line 178
	// line 180
	// line 181
	// line 179
	// line 178
	// line 179
	// line 178
	// line 179
	// line 180
	// line 181
	// line 183
	v17 := r.saveJournal(v16, 1)
	_ = v17
	if v17 != nil {
		goto L_2937
	}
	// line 190
	// line 191
	// line 192
	// line 193
	v18 := r.stage(v16, "StopDesktop", 11)
	_ = v18
	if v18 == nil {
		goto L_145b
	}
	// line 359
	// line 194
	// line 22
	goto L_5644
L_145b:
	// line 196
	v19 := context.WithTimeout(v18, 15000000000)
	_ = v19
	// line 197
	// line 198
	// line 199
	// line 359
	// line 200
	// line 22
	goto L_5424
	// line 207
	v20 := r.quiescent(v8)
	_ = v20
	if v20 == nil {
		goto L_15a7
	}
	// line 359
	// line 208
	// line 22
	goto L_5204
L_15a7:
	// line 214
	// line 215
	v21 := r.stage(v16, "CaptureFinalA", 13)
	_ = v21
	if v21 == nil {
		goto L_1639
	}
	// line 359
	// line 216
	// line 22
	goto L_4fe4
L_1639:
	// line 218
	v22 := credentialio.Read(v16)
	_ = v22
	// line 219
	if 0 != nil {
		goto L_166f
	}
	goto L_16c8
L_166f:
	// line 218
	// line 91
	v23 := os.underlyingErrorIs()
	_ = v23
	// line 219
	// line 223
	// line 220
	// line 219
	// line 223
L_16c8:
	// line 219
	if v23 == nil {
		goto L_1720
	}
	// line 359
	// line 220
	// line 22
	goto L_4dc4
L_1720:
	// line 219
	// line 222
	if 0 == nil {
		goto L_1732
	}
	// line 259
	// line 222
	goto L_1f8f
L_1732:
	// line 223
	v24 := model.ValidateAuth(v22, v16)
	_ = v24
	// line 224
	if 0 == nil {
		goto L_1766
	}
	goto L_184b
L_1766:
	goto L_184b
	// line 223
	// line 224
	v25 := strings.ToLower(v16)
	_ = v25
	goto L_1819
	if v24 == nil {
		goto L_180c
	}
	goto L_1802
	// line 229
L_1802:
	// line 228
	// line 224
	goto L_1819
L_180c:
	// line 228
L_1819:
	// line 229
	// line 228
	// line 225
	// line 229
	// line 225
	// line 224
	// line 228
L_184b:
	// line 224
	if 1 == nil {
		goto L_18ca
	}
	// line 359
	// line 225
	// line 22
	goto L_4ba4
L_18ca:
	// line 227
	// line 228
	// line 229
	// line 228
	// line 229
	// line 228
	// line 229
	// line 230
	v26 := hashBytes(v22, v16)
	_ = v26
	// line 231
	s27 := "_a.json" + 7 + r.backupDir + 16
	_ = s27
	// line 131
	v28 := filepath.join(s27, 2, "_a.json", 7)
	_ = v28
	// line 231
	// line 232
	v29 := credentialio.Write(v28, v22, v16)
	_ = v29
	if v29 == nil {
		goto L_1aac
	}
	// line 233
	v30 := r.abort(v8, v16)
	_ = v30
	// line 22
	goto L_4984
L_1aac:
	// line 235
	// line 236
	if v24 != nil {
		goto L_1af2
	}
	goto L_1b2b
L_1af2:
	v31 := errors.Is(v24)
	_ = v31
	// line 237
	// line 236
	// line 239
L_1b2b:
	// line 236
	if v31 != nil {
		goto L_28d3
	}
	// line 239
	// line 241
	v32 := model.CredentialGeneration()
	_ = v32
	v33 := model.CredentialGeneration(v22, v16)
	_ = v33
	if v32 == nil {
		goto L_1beb
	}
	// line 242
	goto L_1f8f
L_1beb:
	// line 243
	goto L_1c26
	// line 246
L_1c26:
	// line 243
	if 0 == nil {
		goto L_1c49
	}
	goto L_1c66
L_1c49:
	// line 246
L_1c66:
	// line 243
	goto L_1cc3
	// line 246
	// line 244
	// line 243
	goto L_1cc3
	// line 244
	// line 243
	goto L_1cc3
	// line 244
L_1cc3:
	// line 243
	if 0 == nil {
		goto L_1e9c
	}
	// line 244
	// line 245
	// line 259
	// line 245
	goto L_1f8f
	// line 246
	v34 := new(struct{})
	_ = v34
	goto L_1da8
L_1da8:
	// line 259
	// line 246
	goto L_1f8f
	// line 247
	v35 := r.abort(v8, v16)
	_ = v35
	// line 22
	goto L_4764
L_1e9c:
	// line 251
	// line 252
	// line 253
	v36 := model.CredentialGeneration(v22, v16)
	_ = v36
	// line 259
	// line 253
	goto L_1f8f
	// line 240
	v37 := model.CredentialGeneration(v22, v16)
	_ = v37
	// line 259
L_1f8f:
	v38 := r.saveJournal(v16)
	_ = v38
	if v38 == nil {
		goto L_1ff4
	}
	// line 359
	// line 260
	// line 22
	goto L_4544
L_1ff4:
	// line 262
	v39 := r.stage(v16, "ValidateTarget", 14)
	_ = v39
	if v39 == nil {
		goto L_2069
	}
	// line 359
	// line 263
	// line 22
	goto L_4324
L_2069:
	// line 265
	// line 266
	if v2 == nil {
		goto L_20ba
	}
	// line 267
	// line 266
	goto L_2130
L_20ba:
	goto L_2130
	v40 := hashBytes(v16)
	_ = v40
	goto L_2116
	// line 267
L_2116:
	// line 266
	// line 279
L_2130:
	// line 266
	if 1 == nil {
		goto L_21c5
	}
	// line 267
	v41 := r.abort(v8, v16)
	_ = v41
	// line 22
	goto L_4104
L_21c5:
	// line 269
	v42 := r.quiescent(v8)
	_ = v42
	if v42 == nil {
		goto L_2245
	}
	// line 359
	// line 270
	// line 22
	goto L_3ee4
L_2245:
	// line 272
	v43 := matchesFile()
	_ = v43
	if v43 != nil {
		goto L_22d9
	}
	// line 359
	// line 273
	// line 22
	goto L_3cc4
L_22d9:
	// line 275
	// line 276
	v44 := r.stage(v16, "InstallTarget", 13)
	_ = v44
	if v44 == nil {
		goto L_2369
	}
	// line 359
	// line 277
	// line 22
	goto L_3aa4
L_2369:
	// line 279
	v45 := credentialio.Write()
	_ = v45
	if v45 == nil {
		goto L_249f
	}
	// line 280
	v46 := matchesFile()
	_ = v46
	if v46 != nil {
		goto L_2438
	}
	// line 359
	// line 281
	// line 22
	goto L_3884
L_2438:
	// line 283
	v47 := r.abort(v8, v16)
	_ = v47
	// line 22
	goto L_3664
L_249f:
	// line 288
	v48 := r.writeBinding(v2)
	_ = v48
	if v48 == nil {
		goto L_25c5
	}
	// line 359
	// line 289
	// line 22
	goto L_3444
L_25c5:
	// line 291
	// line 292
	v49 := r.stage(v16, "StartDesktop", 12)
	_ = v49
	if v49 == nil {
		goto L_2659
	}
	// line 359
	// line 293
	// line 22
	goto L_3224
L_2659:
	// line 295
	v50 := context.WithTimeout(v49, 20000000000)
	_ = v50
	// line 296
	// line 297
	// line 298
	if 0 == nil {
		goto L_2755
	}
	// line 299
	v51 := r.rollback(v8, v16)
	_ = v51
	// line 22
	goto L_3004
L_2755:
	// line 301
	v52 := r.stage(v16, "Commit", 6)
	_ = v52
	if v52 == nil {
		goto L_27ca
	}
	// line 359
	// line 302
	// line 22
	goto L_2de4
L_27ca:
	// line 304
	v53 := r.cleanup(v16, "Commit")
	_ = v53
	if v53 == nil {
		goto L_2834
	}
	// line 359
	// line 305
	// line 22
	goto L_2bc4
L_2834:
	// line 307
	// line 308
	// line 309
	// line 310
	// line 309
	// line 310
	return
L_28d3:
	// line 237
	v54 := r.abort(v8, v16)
	_ = v54
	// line 22
	goto L_29ac
L_2937:
	// line 184
	// line 310
	// line 184
	// line 310
	return
	// line 22
	// line 23
	// line 24
	// line 22
L_29ac:
	// line 27
	if 0 == nil {
		goto L_2a39
	}
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_2a21
L_2a21:
	// line 30
	// line 31
	// line 33
	goto L_2aa2
L_2a39:
L_2a3d:
	// line 237
	// line 310
	// line 237
	// line 310
	return
L_2a9b:
	// line 33
L_2aa2:
	if 0 >= 2 {
		goto L_2b99
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_2a9b
L_2b99:
	// line 38
	// line 237
	goto L_2a3d
	// line 22
	// line 23
	// line 24
	// line 22
L_2bc4:
	// line 27
	if 1 == nil {
		goto L_2c4d
	}
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_2c35
L_2c35:
	// line 30
	// line 31
	// line 33
	goto L_2cc0
L_2c4d:
L_2c51:
	// line 305
	// line 310
	// line 305
	// line 310
	return
L_2caf:
	// line 33
L_2cc0:
	if 0 >= 2 {
		goto L_2db9
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_2caf
L_2db9:
	// line 38
	// line 305
	goto L_2c51
	// line 22
	// line 23
	// line 24
	// line 22
L_2de4:
	// line 27
	if 1 == nil {
		goto L_2e6d
	}
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_2e55
L_2e55:
	// line 30
	// line 31
	// line 33
	goto L_2ee0
L_2e6d:
L_2e71:
	// line 302
	// line 310
	// line 302
	// line 310
	return
L_2ecf:
	// line 33
L_2ee0:
	if 0 >= 2 {
		goto L_2fd9
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_2ecf
L_2fd9:
	// line 38
	// line 302
	goto L_2e71
	// line 22
	// line 23
	// line 24
	// line 22
L_3004:
	// line 27
	if 0 == nil {
		goto L_308d
	}
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_3075
L_3075:
	// line 30
	// line 31
	// line 33
	goto L_3100
L_308d:
L_3091:
	// line 299
	// line 310
	// line 299
	// line 310
	return
L_30ef:
	// line 33
L_3100:
	if 0 >= 2 {
		goto L_31f9
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_30ef
L_31f9:
	// line 38
	// line 299
	goto L_3091
L_320d:
	// line 22
	// line 23
	// line 24
	// line 22
L_3224:
	if 1 < 2 {
		goto L_320d
	}
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_3295
L_3295:
	// line 30
	// line 31
	// line 33
	goto L_3320
L_32b1:
	// line 293
	// line 310
	// line 293
	// line 310
	return
L_330f:
	// line 33
L_3320:
	if 0 >= 2 {
		goto L_3419
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_330f
L_3419:
	// line 38
	// line 293
	goto L_32b1
L_342d:
	// line 22
	// line 23
	// line 24
	// line 22
L_3444:
	if 1 < 2 {
		goto L_342d
	}
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_34b5
L_34b5:
	// line 30
	// line 31
	// line 33
	goto L_3540
L_34d1:
	// line 289
	// line 310
	// line 289
	// line 310
	return
L_352f:
	// line 33
L_3540:
	if 0 >= 2 {
		goto L_3639
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_352f
L_3639:
	// line 38
	// line 289
	goto L_34d1
L_364d:
	// line 22
	// line 23
	// line 24
	// line 22
L_3664:
	if 0 < 2 {
		goto L_364d
	}
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_36d5
L_36d5:
	// line 30
	// line 31
	// line 33
	goto L_3760
L_36f1:
	// line 283
	// line 310
	// line 283
	// line 310
	return
L_374f:
	// line 33
L_3760:
	if 0 >= 2 {
		goto L_3859
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_374f
L_3859:
	// line 38
	// line 283
	goto L_36f1
L_386d:
	// line 22
	// line 23
	// line 24
	// line 22
L_3884:
	if 1 < 2 {
		goto L_386d
	}
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_38f5
L_38f5:
	// line 30
	// line 31
	// line 33
	goto L_3980
L_3911:
	// line 281
	// line 310
	// line 281
	// line 310
	return
L_396f:
	// line 33
L_3980:
	if 0 >= 2 {
		goto L_3a79
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_396f
L_3a79:
	// line 38
	// line 281
	goto L_3911
L_3a8d:
	// line 22
	// line 23
	// line 24
	// line 22
L_3aa4:
	if 1 < 2 {
		goto L_3a8d
	}
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_3b15
L_3b15:
	// line 30
	// line 31
	// line 33
	goto L_3ba0
L_3b31:
	// line 277
	// line 310
	// line 277
	// line 310
	return
L_3b8f:
	// line 33
L_3ba0:
	if 0 >= 2 {
		goto L_3c99
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_3b8f
L_3c99:
	// line 38
	// line 277
	goto L_3b31
	// line 22
	// line 23
	// line 24
	// line 22
L_3cc4:
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_3d35
L_3d35:
	// line 30
	// line 31
	// line 33
	goto L_3dc0
L_3d51:
	// line 273
	// line 310
	// line 273
	// line 310
	return
L_3daf:
	// line 33
L_3dc0:
	if 0 >= 2 {
		goto L_3eb9
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_3daf
L_3eb9:
	// line 38
	// line 273
	goto L_3d51
	// line 22
	// line 23
	// line 24
	// line 22
L_3ee4:
	// line 27
	if 1 == nil {
		goto L_3f6d
	}
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_3f55
L_3f55:
	// line 30
	// line 31
	// line 33
	goto L_3fe0
L_3f6d:
L_3f71:
	// line 270
	// line 310
	// line 270
	// line 310
	return
L_3fcf:
	// line 33
L_3fe0:
	if 0 >= 2 {
		goto L_40d9
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_3fcf
L_40d9:
	// line 38
	// line 270
	goto L_3f71
L_40ed:
	// line 22
	// line 23
	// line 24
	// line 22
L_4104:
	if 0 < 3 {
		goto L_40ed
	}
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_4175
L_4175:
	// line 30
	// line 31
	// line 33
	goto L_4200
L_4191:
	// line 267
	// line 310
	// line 267
	// line 310
	return
L_41ef:
	// line 33
L_4200:
	if 0 >= 3 {
		goto L_42f9
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_41ef
L_42f9:
	// line 38
	// line 267
	goto L_4191
	// line 22
	// line 23
	// line 24
	// line 22
L_4324:
	// line 27
	if 1 == nil {
		goto L_43ad
	}
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_4395
L_4395:
	// line 30
	// line 31
	// line 33
	goto L_4420
L_43ad:
L_43b1:
	// line 263
	// line 310
	// line 263
	// line 310
	return
L_440f:
	// line 33
L_4420:
	if 0 >= 2 {
		goto L_4519
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_440f
L_4519:
	// line 38
	// line 263
	goto L_43b1
L_452d:
	// line 22
	// line 23
	// line 24
	// line 22
L_4544:
	if 1 < 2 {
		goto L_452d
	}
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_45b5
L_45b5:
	// line 30
	// line 31
	// line 33
	goto L_4640
L_45d1:
	// line 260
	// line 310
	// line 260
	// line 310
	return
L_462f:
	// line 33
L_4640:
	if 0 >= 2 {
		goto L_4739
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_462f
L_4739:
	// line 38
	// line 260
	goto L_45d1
L_474d:
	// line 22
	// line 23
	// line 24
	// line 22
L_4764:
	if 0 < 2 {
		goto L_474d
	}
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_47d5
L_47d5:
	// line 30
	// line 31
	// line 33
	goto L_4860
L_47f1:
	// line 247
	// line 310
	// line 247
	// line 310
	return
L_484f:
	// line 33
L_4860:
	if 0 >= 2 {
		goto L_4959
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_484f
L_4959:
	// line 38
	// line 247
	goto L_47f1
L_496d:
	// line 22
	// line 23
	// line 24
	// line 22
L_4984:
	if 0 < 2 {
		goto L_496d
	}
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_49f5
L_49f5:
	// line 30
	// line 31
	// line 33
	goto L_4a80
L_4a11:
	// line 233
	// line 310
	// line 233
	// line 310
	return
L_4a6f:
	// line 33
L_4a80:
	if 0 >= 2 {
		goto L_4b79
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_4a6f
L_4b79:
	// line 38
	// line 233
	goto L_4a11
	// line 22
	// line 23
	// line 24
	// line 22
L_4ba4:
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_4c15
L_4c15:
	// line 30
	// line 31
	// line 33
	goto L_4ca0
L_4c31:
	// line 225
	// line 310
	// line 225
	// line 310
	return
L_4c8f:
	// line 33
L_4ca0:
	if 0 >= 3 {
		goto L_4d99
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_4c8f
L_4d99:
	// line 38
	// line 225
	goto L_4c31
L_4dad:
	// line 22
	// line 23
	// line 24
	// line 22
L_4dc4:
	if 1 < 2 {
		goto L_4dad
	}
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_4e35
L_4e35:
	// line 30
	// line 31
	// line 33
	goto L_4ec0
L_4e51:
	// line 220
	// line 310
	// line 220
	// line 310
	return
L_4eaf:
	// line 33
L_4ec0:
	if 0 >= 2 {
		goto L_4fb9
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_4eaf
L_4fb9:
	// line 38
	// line 220
	goto L_4e51
L_4fcd:
	// line 22
	// line 23
	// line 24
	// line 22
L_4fe4:
	if 1 < 2 {
		goto L_4fcd
	}
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_5055
L_5055:
	// line 30
	// line 31
	// line 33
	goto L_50e0
L_5071:
	// line 216
	// line 310
	// line 216
	// line 310
	return
L_50cf:
	// line 33
L_50e0:
	if 0 >= 2 {
		goto L_51d9
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_50cf
L_51d9:
	// line 38
	// line 216
	goto L_5071
L_51ed:
	// line 22
	// line 23
	// line 24
	// line 22
L_5204:
	if 1 < 2 {
		goto L_51ed
	}
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_5275
L_5275:
	// line 30
	// line 31
	// line 33
	goto L_5300
L_5291:
	// line 208
	// line 310
	// line 208
	// line 310
	return
L_52ef:
	// line 33
L_5300:
	if 0 >= 2 {
		goto L_53f9
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_52ef
L_53f9:
	// line 38
	// line 208
	goto L_5291
L_540d:
	// line 22
	// line 23
	// line 24
	// line 22
L_5424:
	if 1 < 2 {
		goto L_540d
	}
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_5495
L_5495:
	// line 30
	// line 31
	// line 33
	goto L_5520
L_54b1:
	// line 200
	// line 310
	// line 200
	// line 310
	return
L_550f:
	// line 33
L_5520:
	if 0 >= 2 {
		goto L_5619
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_550f
L_5619:
	// line 38
	// line 200
	goto L_54b1
L_562d:
	// line 22
	// line 23
	// line 24
	// line 22
L_5644:
	if 1 < 2 {
		goto L_562d
	}
	// line 27
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_56b5
L_56b5:
	// line 30
	// line 31
	// line 33
	goto L_5740
L_56d1:
	// line 194
	// line 310
	// line 194
	// line 310
	return
L_572f:
	// line 33
L_5740:
	if 0 >= 2 {
		goto L_5839
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_572f
L_5839:
	// line 38
	// line 194
	goto L_56d1
L_584d:
	// line 49
L_585c:
	// line 48
	// line 75
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).switchCredentials.func1
// Source: internal/engines/codex/reloader/credential_switch.go:79 (VA: 0x14065a740, Size: 544 bytes)
func _sessionReloader_switchCredentials_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 79
	// line 80
	// line 79
	// line 83
	// line 84
	v1 := errors.As(8)
	_ = v1
	if v1 != nil {
		goto L_0208
	}
	// line 88
	goto L_012d
	v2 := errors.Is()
	_ = v2
	if v2 == nil {
		goto L_00d0
	}
	goto L_0119
L_00d0:
	v3 := errors.Is()
	_ = v3
	if v3 == nil {
		goto L_00fa
	}
	goto L_0119
L_00fa:
	v4 := errors.Is()
	_ = v4
L_0119:
	if v4 == nil {
		goto L_0126
	}
	// line 91
	goto L_012d
L_0126:
L_012d:
	v5 := new(struct{})
	_ = v5
	goto L_0163
L_0163:
	// line 92
	return
L_0208:
	// line 85
	return
	// line 81
	return
	// line 79
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).switchCredentials.deferwrap1
// Source: internal/engines/codex/reloader/credential_switch.go:98 (VA: 0x14065a700, Size: 64 bytes)
func _sessionReloader_switchCredentials_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 98
	// line 65
	// line 194
	// line 195
	// line 198
	// line 98
	return
	goto L_0000
	return
}
