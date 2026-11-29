// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/manager/account_manager.go).
package manager

import (
	"as-auto-switcher/internal/engines/codex/model"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

type SessionReloader interface {
	GetActiveSessionEmail() // sig: () (string, error)
	Reconcile()             // sig: () error
}

type OAuthManager interface {
	BeginLogin()        // sig: (context.Context, string, string, string) (*OAuthAttempt, error)
	CancelActiveLogin() // sig: () error
	Close()             // sig: () error
	GetActiveAttempt()  // sig: () *OAuthAttempt
	IsAttemptActive()   // sig: () bool
	RetrySave()         // sig: (context.Context, string) error
}

type AccountManager interface {
	BootstrapActiveSession() // sig: () error
	DeleteAccount()          // sig: (string) error
	GetActiveEmail()         // sig: () (string, error)
	ListCards()              // sig: () ([]*CodexCardView, error)
	SwitchAccount()          // sig: (context.Context, string) (model.SwitchResult, error)
	ToggleStatus()           // sig: (string) error
}

// AttemptSnapshot size=112 bytes
type AttemptSnapshot struct {
	LoginResult        // +0x0
	AuthURL     string // +0x58
	Sequence    uint64 // +0x68
}

// LoginResult size=88 bytes
type LoginResult struct {
	AttemptID string // +0x0
	Email     string // +0x10
	AccountID string // +0x20
	Stage     string // +0x30
	Err       error  // +0x40
	Retryable bool   // +0x50
}

// CodexCardView size=96 bytes
type CodexCardView struct {
	Email     string             `json:"email"`      // +0x0
	PlanType  string             `json:"plan_type"`  // +0x10
	State     model.AccountState `json:"state"`      // +0x20
	Status    string             `json:"status"`     // +0x30
	CanDelete bool               `json:"can_delete"` // +0x40
	CanToggle bool               `json:"can_toggle"` // +0x41
	CreatedAt time.Time          `json:"created_at"` // +0x48
}

// accountManager size=104 bytes
type accountManager struct {
	store          store.AccountStore     // +0x0
	activeAuthPath string                 // +0x10
	reloader       SessionReloader        // +0x20
	switcher       model.Switcher         // +0x30
	activeResolver func() (string, error) // +0x40
	mu             sync.RWMutex           // +0x48
	gate           *model.Coordinator     // +0x60
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.NewAccountManager
// Source: internal/engines/codex/manager/account_manager.go:79 (VA: 0x140a0dee0, Size: 480 bytes)
func NewAccountManager(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 79
	// line 80
	// line 83
	// line 87
	// line 500
	// line 83
	// line 501
	// line 88
	goto L_006b
	// line 503
	// line 88
L_006b:
	// line 91
	v1 := new(struct{})
	_ = v1
	// line 92
	// line 93
	// line 94
	// line 95
	// line 96
	// line 97
	// line 91
	// line 98
	return
	// line 65
	// line 84
	return
	// line 65
	// line 81
	return
	// line 79
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*accountManager).BootstrapActiveSession
// Source: internal/engines/codex/manager/account_manager.go:103 (VA: 0x140a0e0c0, Size: 192 bytes)
// Recovered signature: func() error
func (r *accountManager) BootstrapActiveSession(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 103
	// line 104
	if r.reloader == nil {
		goto L_0032
	}
	goto L_0057
L_0032:
	// line 105
	return
	// line 107
	return
L_0057:
	// line 104
	// line 105
	// line 104
	goto L_0032
	goto L_0032
	// line 103
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*accountManager).resolveActiveEmail
// Source: internal/engines/codex/manager/account_manager.go:110 (VA: 0x140a0e180, Size: 128 bytes)
// Recovered signature: func() (string, error)
func (r *accountManager) resolveActiveEmail(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 110
	// line 111
	if r.activeResolver != nil {
		goto L_004d
	}
	// line 114
	if r.reloader == nil {
		goto L_0035
	}
	// line 115
	return
L_0035:
	// line 117
	return
L_004d:
	// line 112
	return
	// line 110
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*accountManager).GetActiveEmail
// Source: internal/engines/codex/manager/account_manager.go:121 (VA: 0x140a0e200, Size: 256 bytes)
// Recovered signature: func() (string, error)
func (r *accountManager) GetActiveEmail(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 121
	// line 122
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0051
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 123
L_0051:
	// line 124
	v2 := r.resolveActiveEmail(_accountManager_GetActiveEmail_deferwrap1, arg3, arg4, arg5)
	_ = v2
	return
	return
	// line 121
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*accountManager).GetActiveEmail.deferwrap1
// Source: internal/engines/codex/manager/account_manager.go:123 (VA: 0x140a14f00, Size: 64 bytes)
func _accountManager_GetActiveEmail_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 123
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
	// line 123
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*accountManager).ListCards
// Source: internal/engines/codex/manager/account_manager.go:129 (VA: 0x140a0e300, Size: 1632 bytes)
// Recovered signature: func() ([]*CodexCardView, error)
func (r *accountManager) ListCards(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 129
	// line 72
	// line 129
	// line 130
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0079
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 131
L_0079:
	// line 133
	// line 134
	if arg3 != nil {
		goto L_0113
	}
	// line 133
	// line 138
	v2 := r.resolveActiveEmail(arg3, arg4, arg5)
	_ = v2
	// line 140
	// line 141
	goto L_020c
L_0113:
	// line 135
	if arg3 == nil {
		goto L_0122
	}
L_0122:
	// line 26
	v3 := fmt.errorf("list accounts from store: %w", 28, 1, arg5)
	_ = v3
	if v3 != nil {
		goto L_018a
	}
	// line 31
	// line 65
	// line 135
L_018a:
	return
L_01f3:
	// line 165
	// line 141
L_020c:
	// line 142
	v4 := strings.TrimSpace(16, arg5)
	_ = v4
	v5 := strings.ToLower(v4, 16, arg5)
	_ = v5
	// line 144
	goto L_02f8
	// line 146
	v6 := strings.EqualFold(v5, v2, "[Chưa xác minh]", arg5)
	_ = v6
	if v6 == nil {
		goto L_02cf
	}
	// line 166
	// line 144
	// line 166
	// line 146
	goto L_02f8
L_02cf:
	// line 166
	// line 144
	// line 166
	// line 146
L_02f8:
	// line 152
	v7 := strings.TrimSpace("[Chưa xác minh]", arg5)
	_ = v7
	v8 := strings.ToLower(v7, "[Chưa xác minh]", arg5)
	_ = v8
	// line 153
	// line 157
	v9 := strings.TrimSpace("[Chưa xác minh]", arg5)
	_ = v9
	// line 158
	// line 162
	// line 144
	// line 158
	goto L_03de
	// line 162
	if 10 == 11 {
		goto L_03b0
	}
	// line 168
	// line 162
	goto L_03cf
L_03b0:
L_03cf:
	goto L_03de
L_03de:
	// line 165
	v10 := new(struct{})
	_ = v10
	// line 166
	// line 167
	// line 168
	// line 169
	// line 166
	goto L_0458
	// line 167
	// line 168
	// line 169
L_0458:
	// line 166
	// line 167
	// line 168
	// line 169
	// line 170
	// line 171
	// line 172
	// line 165
	goto L_0507
L_0507:
	goto L_01f3
	// line 177
	v11 := sort.SliceStable(v10, _accountManager_ListCards_deferwrap1, 1)
	_ = v11
	// line 184
	return
	return
	// line 129
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*accountManager).ListCards.deferwrap1
// Source: internal/engines/codex/manager/account_manager.go:131 (VA: 0x140a15060, Size: 64 bytes)
func _accountManager_ListCards_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 131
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
	// line 131
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*accountManager).ListCards.func1
// Source: internal/engines/codex/manager/account_manager.go:177 (VA: 0x140a14f40, Size: 288 bytes)
func _accountManager_ListCards_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 177
	// line 178
	if arg0 >= nil {
		goto L_00e5
	}
	// line 177
	// line 178
	if arg1 >= nil {
		goto L_00db
	}
	// line 177
	// line 178
	var recv1 any
	v1 := recv1.Equal()
	_ = v1
	if v1 == nil {
		goto L_00a1
	}
	// line 181
	return
L_00a1:
	// line 179
	var recv2 any
	v2 := recv2.Before()
	_ = v2
	return
L_00db:
	// line 178
L_00e5:
	// line 177
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*accountManager).DeleteAccount
// Source: internal/engines/codex/manager/account_manager.go:188 (VA: 0x140a0e960, Size: 1056 bytes)
// Recovered signature: func(string) error
func (r *accountManager) DeleteAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 188
	// line 190
	// line 188
	// line 189
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 190
	// line 189
	// line 194
	// line 46
	// line 189
	// line 194
	// line 63
	// line 70
	// line 195
	// line 213
	// line 195
	// line 20
	// line 196
	goto L_0106
	// line 23
	goto L_00ee
L_00ee:
	if 0 == nil {
		goto L_0102
	}
	// line 196
	goto L_0106
L_0102:
L_0106:
	if 0 != nil {
		goto L_036f
	}
	// line 200
	v3 := r.Lock(arg5)
	_ = v3
	// line 201
	// line 204
	v4 := r.resolveActiveEmail(arg5)
	_ = v4
	// line 205
	if 0 != nil {
		goto L_032e
	}
	// line 204
	// line 208
	goto L_0191
	v5 := strings.EqualFold(v2, v4, arg5)
	_ = v5
	// line 219
L_0191:
	// line 208
	if v5 != nil {
		goto L_02df
	}
	// line 213
	// line 214
	if v2 != nil {
		goto L_029e
	}
	// line 208
	// line 219
	goto L_01eb
	v6 := strings.EqualFold(v4, arg5)
	_ = v6
L_01eb:
	if v6 == nil {
		goto L_023e
	}
	// line 220
	return
L_023e:
	// line 223
	return
L_029e:
	// line 215
	return
L_02df:
	// line 209
	return
L_032e:
	// line 206
	return
L_036f:
	// line 197
	return
	// line 191
	return
	return
	// line 188
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*accountManager).DeleteAccount.deferwrap1
// Source: internal/engines/codex/manager/account_manager.go:195 (VA: 0x140a150e0, Size: 64 bytes)
func _accountManager_DeleteAccount_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 195
	// line 65
	// line 194
	// line 195
	// line 198
	// line 195
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*accountManager).DeleteAccount.deferwrap2
// Source: internal/engines/codex/manager/account_manager.go:201 (VA: 0x140a150a0, Size: 64 bytes)
func _accountManager_DeleteAccount_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 201
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*accountManager).ToggleStatus
// Source: internal/engines/codex/manager/account_manager.go:227 (VA: 0x140a0ed80, Size: 896 bytes)
// Recovered signature: func(string) error
func (r *accountManager) ToggleStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 227
	// line 229
	// line 227
	// line 228
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 229
	// line 228
	// line 233
	// line 46
	// line 228
	// line 233
	// line 63
	// line 70
	// line 234
	// line 242
	// line 234
	// line 20
	// line 235
	goto L_0106
	// line 23
	goto L_00ee
L_00ee:
	if 0 == nil {
		goto L_0102
	}
	// line 235
	goto L_0106
L_0102:
L_0106:
	if 0 != nil {
		goto L_02d9
	}
	// line 239
	v3 := r.Lock(arg5)
	_ = v3
	// line 240
	// line 242
	// line 243
	if v2 != nil {
		goto L_0298
	}
	// line 242
	// line 247
	v4 := v2.GetTokens(arg5)
	_ = v4
	// line 248
	if v4 != nil {
		goto L_0186
	}
	goto L_018e
L_0186:
	var recv5 any
	v5 := recv5.IsValid(1, arg5)
	_ = v5
L_018e:
	if v5 != nil {
		goto L_0249
	}
	// line 252
	v6 := strings.TrimSpace(arg5)
	_ = v6
	v7 := strings.ToLower(v6, arg5)
	_ = v7
	// line 254
	// line 258
	goto L_01dc
L_01dc:
	return
L_0249:
	// line 249
	return
L_0298:
	// line 244
	return
L_02d9:
	// line 236
	return
	// line 230
	return
	return
	// line 227
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*accountManager).ToggleStatus.deferwrap1
// Source: internal/engines/codex/manager/account_manager.go:234 (VA: 0x140a15160, Size: 64 bytes)
func _accountManager_ToggleStatus_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 234
	// line 65
	// line 194
	// line 195
	// line 198
	// line 234
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*accountManager).ToggleStatus.deferwrap2
// Source: internal/engines/codex/manager/account_manager.go:240 (VA: 0x140a15120, Size: 64 bytes)
func _accountManager_ToggleStatus_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 240
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/manager.(*accountManager).SwitchAccount
// Source: internal/engines/codex/manager/account_manager.go:263 (VA: 0x140a0f100, Size: 768 bytes)
// Recovered signature: func(context.Context, string) (model.SwitchResult, error)
func (r *accountManager) SwitchAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 263
	// line 265
	// line 263
	// line 264
	v1 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 265
	// line 264
	// line 268
	goto L_013e
L_013e:
	return
	// line 266
	return
	// line 263
	goto L_0000
	return
}
