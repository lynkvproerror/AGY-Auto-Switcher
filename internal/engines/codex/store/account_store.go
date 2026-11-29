// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/store/account_store.go).
package store

import (
	"as-auto-switcher/internal/core/storage"
	"as-auto-switcher/internal/engines/codex/model"
	"as-auto-switcher/internal/platform/credentialio"
	json_encoding "encoding/json"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type AccountStore interface {
	DeleteAccount()         // sig: (string) error
	GetAccount()            // sig: (string) (*model.CodexAccountEnvelope, error)
	GetAccountStatus()      // sig: (string) (string, error)
	GetStoreDir()           // sig: () string
	HasAccount()            // sig: (string) bool
	ListAccounts()          // sig: () ([]*model.CodexAccountEnvelope, error)
	MergeActiveCredential() // sig: (string, *model.CodexAccountEnvelope) error
	SaveAccount()           // sig: (string, *model.CodexAccountEnvelope) error
	SetAccountStatus()      // sig: (string, string) error
}

// accountStore size=72 bytes
type accountStore struct {
	storeDir    string            // +0x0
	mu          sync.RWMutex      // +0x10
	coordinator model.Coordinator // +0x28
}

// Symbol: as-auto-switcher/internal/engines/codex/store.map.init.0
// Source: internal/engines/codex/store/account_store.go:48 (VA: 0x14063e040, Size: 832 bytes)
func init() {
L_0000:
	// line 48
	// line 49
	// line 50
	// line 51
	// line 52
	// line 53
	// line 48
	goto L_0311
L_0311:
	// line 53
	return
	// line 48
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.NewAccountStore
// Source: internal/engines/codex/store/account_store.go:78 (VA: 0x14063e380, Size: 608 bytes)
func NewAccountStore(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 78
	// line 79
	if arg1 != nil {
		goto L_0025
	}
	// line 80
	v1 := GetDefaultCodexStoreDir(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
L_0025:
	// line 82
	// line 86
	// line 162
	v2 := filepath.abs(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 87
	if arg2 == nil {
		goto L_00b5
	}
	// line 88
	if arg2 == nil {
		goto L_0046
	}
L_0046:
	// line 26
	v3 := fmt.errorf("resolve codex store directory: %w", 33, 1, arg5)
	_ = v3
	if v3 != nil {
		goto L_00a5
	}
	// line 31
	// line 65
	// line 88
L_00a5:
	return
L_00b5:
	// line 162
	// line 91
	v4 := credentialio.PrivateDir(16, 1, arg5)
	_ = v4
	if v4 == nil {
		goto L_0191
	}
	// line 92
	// line 91
	// line 92
	if v4 == nil {
		goto L_0116
	}
	goto L_0119
L_0116:
L_0119:
	// line 26
	v5 := fmt.errorf("create codex store directory %s: %w", 35, v4, 2, arg5)
	_ = v5
	if v5 != nil {
		goto L_0181
	}
	// line 31
	// line 65
	// line 92
L_0181:
	return
L_0191:
	// line 95
	// line 96
	goto L_01cf
L_01cf:
	// line 95
	// line 97
	return
	// line 65
	// line 83
	return
	// line 78
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).GetStoreDir
// Source: internal/engines/codex/store/account_store.go:102 (VA: 0x14063e5e0, Size: 32 bytes)
// Recovered signature: func() string
func (r *accountStore) GetStoreDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 102
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.SanitizeFilename
// Source: internal/engines/codex/store/account_store.go:106 (VA: 0x14063e600, Size: 512 bytes)
func SanitizeFilename(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 106
	// line 107
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 108
	// line 112
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 115
	// line 1179
	v3 := strings.Replace(v2, "/", 1, arg4)
	_ = v3
	// line 116
	// line 1179
	v4 := strings.Replace(v3, "\\", 1)
	_ = v4
	// line 117
	// line 457
	v5 := filepath.Base(v4, "\\", 1)
	_ = v5
	// line 119
	// line 457
	// line 119
	// line 457
	// line 119
	v6 := v5.ReplaceAllString("_", 1)
	_ = v6
	// line 120
	// line 119
	// line 120
	// line 119
	// line 120
	v7 := v6.ReplaceAllString(".", 1)
	_ = v7
	// line 121
	v8 := strings.Trim(v7, ". ", 2, 1)
	_ = v8
	// line 123
	// line 127
	// line 1127
	// line 21
	if 15 < 5 {
		goto L_0134
	}
	// line 109
	if 474316237358 != nil {
		goto L_0134
	}
	// line 21
	// line 127
L_0134:
	// line 128
	// line 132
	// line 128
	goto L_0185
	// line 129
	s9 := "_" + 1 + v8 + 15 + -1 + arg7
	_ = s9
L_0185:
	// line 507
	// line 21
	if "_" < 5 {
		goto L_01ac
	}
	// line 132
	if 474316237358 == nil {
		goto L_01c5
	}
L_01ac:
	// line 133
	s10 := s9 + "_" + ".json" + 5 + 474316237358 + -1 + arg7
	_ = s10
L_01c5:
	// line 136
	return
	// line 109
	return
	// line 106
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.SafeAccountPath
// Source: internal/engines/codex/store/account_store.go:141 (VA: 0x14063e800, Size: 896 bytes)
func SafeAccountPath(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 141
	// line 143
	// line 142
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 143
	// line 142
	// line 1264
	v3 := strings.Index(v2, "@", 1, arg4, arg5)
	_ = v3
	// line 63
	// line 143
	if v3 >= nil {
		goto L_008e
	}
	// line 144
	return
L_008e:
	// line 1264
	v4 := strings.Index(v2, "..", 2, arg4, arg5)
	_ = v4
	// line 63
	// line 148
	if v4 >= nil {
		goto L_00ce
	}
	// line 68
	v5 := strings.IndexAny(v2, "/\\", 2, arg4, arg5)
	_ = v5
	// line 148
	if v5 < nil {
		goto L_00e9
	}
L_00ce:
	// line 149
	return
L_00e9:
	// line 152
	// line 162
	v6 := filepath.abs(arg0, arg1, arg4, arg5)
	_ = v6
	// line 153
	// line 154
	// line 26
	v7 := fmt.errorf("resolve store dir: %w", 21, 1, arg5)
	_ = v7
	if v7 != nil {
		goto L_0181
	}
	// line 31
	// line 65
	// line 154
L_0181:
	return
	// line 162
	// line 157
	v8 := SanitizeFilename(v2, 16, 1, arg5)
	_ = v8
	// line 158
	// line 131
	v9 := filepath.join(v8, 2, 16, 1, arg5)
	_ = v9
	// line 159
	// line 162
	v10 := filepath.abs(v9, 2, 16, 1, arg5)
	_ = v10
	// line 160
	if 2 == nil {
		goto L_0274
	}
	// line 161
	if 2 == nil {
		goto L_0200
	}
L_0200:
	// line 26
	v11 := fmt.errorf("resolve target path: %w", 23, 1, arg5)
	_ = v11
	if v11 != nil {
		goto L_0261
	}
	// line 31
	// line 65
	// line 161
L_0261:
	return
L_0274:
	// line 162
	// line 164
	v12 := filepath.Rel(1, arg5)
	_ = v12
	// line 165
	if 0 == nil {
		goto L_029f
	}
	goto L_02d8
L_029f:
	// line 17
	goto L_02b2
L_02b2:
	// line 502
	// line 165
	if 0 == nil {
		goto L_02bd
	}
	goto L_02d8
L_02bd:
	// line 164
	// line 153
	v13 := filepath.IsAbs(v12, 1, arg5)
	_ = v13
	// line 471
	// line 165
	// line 471
L_02d8:
	// line 165
	if v13 != nil {
		goto L_02f0
	}
	// line 471
	v14 := filepath.Dir(v12, v13, 1, arg5)
	_ = v14
	// line 165
L_02f0:
	// line 166
	return
	// line 169
	v15 := credentialio.CheckPath(1, arg5)
	_ = v15
	if v15 == nil {
		goto L_0332
	}
	// line 170
	return
L_0332:
	// line 172
	return
	// line 141
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).SaveAccount
// Source: internal/engines/codex/store/account_store.go:176 (VA: 0x14063eb80, Size: 3552 bytes)
// Recovered signature: func(string, *model.CodexAccountEnvelope) error
func (r *accountStore) SaveAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 176
	// line 178
	// line 176
	// line 177
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 178
	// line 181
	if arg3 == nil {
		goto L_0d10
	}
	// line 184
	// line 177
	// line 184
	// line 188
	v3 := model.ValidateAuth(arg3, arg5)
	_ = v3
	// line 189
	// line 188
	// line 192
	goto L_00f2
	// line 233
	// line 192
	// line 233
L_00f2:
	// line 192
	if 1 != nil {
		goto L_0119
	}
	v4 := strings.EqualFold(v2, arg3, arg5)
	_ = v4
	if v4 != nil {
		goto L_0141
	}
L_0119:
	// line 193
	return
L_0141:
	// line 196
	v5 := SafeAccountPath(r.storeDir, v2, arg3, arg5)
	_ = v5
	// line 197
	if v2 != nil {
		goto L_0c7c
	}
	// line 196
	// line 201
	v6 := r.Lock(v2, arg3, arg5)
	_ = v6
	// line 202
	// line 205
	// line 104
	v7 := new(struct{})
	_ = v7
	// line 105
	// line 106
	goto L_0317
L_0317:
	// line 206
	goto L_0354
L_0354:
	// line 209
	v8 := credentialio.Read(v5, v2, v7)
	_ = v8
	// line 210
	goto L_03d1
	// line 209
	// line 91
	v9 := os.underlyingErrorIs(v2, v7)
	_ = v9
	// line 210
	// line 111
	// line 211
	// line 210
	// line 111
L_03d1:
	// line 210
	if v9 == nil {
		goto L_0493
	}
	// line 211
	// line 210
	// line 211
	// line 26
	v10 := fmt.errorf("read existing account file: %w", 30, 1, v7)
	_ = v10
	if v10 != nil {
		goto L_0458
	}
	// line 31
	// line 65
	// line 211
L_0458:
	return
L_0493:
	// line 214
	v11 := time.Now(16, 1, v7)
	_ = v11
	// line 210
	// line 216
	// line 247
	// line 250
	// line 267
	// line 250
	// line 251
	// line 253
	v12 := strings.TrimSpace(1, v7)
	_ = v12
	// line 254
	goto L_0550
	// line 256
L_0550:
	goto L_09ca
	// line 248
	return
	// line 217
	v13 := new(struct{})
	_ = v13
	// line 111
	v14 := json.Unmarshal(v8, v13, v7)
	_ = v14
	// line 218
	if v14 == nil {
		goto L_06c5
	}
	// line 219
	if v14 == nil {
		goto L_0622
	}
L_0622:
	// line 26
	v15 := fmt.errorf("unmarshal existing account file: %w", 35, 1, v7)
	_ = v15
	if v15 != nil {
		goto L_068a
	}
	// line 31
	// line 65
	// line 219
L_068a:
	return
L_06c5:
	// line 223
	v16 := strings.TrimSpace(v13, 1, v7)
	_ = v16
	v17 := strings.EqualFold(v16, v2, 1, v7)
	_ = v17
	if v17 == nil {
		goto L_0b51
	}
	// line 228
	// line 229
	// line 26
	v18 := fmt.errorf("%w: expected revision %d, got %d", 32, 3, v7)
	_ = v18
	if v18 != nil {
		goto L_07ee
	}
	// line 31
	// line 65
	// line 229
L_07ee:
	return
	// line 232
	v19 := model.ValidateAuth(3, v7)
	_ = v19
	// line 233
	if 3 == nil {
		goto L_0846
	}
	goto L_08c0
L_0846:
	goto L_0884
	// line 232
	// line 233
L_0884:
	if 1 == nil {
		goto L_088f
	}
	goto L_08c0
L_088f:
	if 3 == arg3 {
		goto L_08a2
	}
	goto L_08c0
L_08a2:
L_08c0:
	// line 236
	// line 237
	// line 240
	v20 := strings.TrimSpace(v13, v7)
	_ = v20
	// line 244
	// line 240
	goto L_09bc
	v21 := strings.TrimSpace(v13, v7)
	_ = v21
	// line 241
	goto L_09bc
	// line 244
L_09bc:
	// line 259
L_09ca:
	v22 := strings.TrimSpace(v7)
	_ = v22
	v23 := strings.ToLower(v22, v7)
	_ = v23
	// line 260
	// line 263
	// line 264
	// line 263
	goto L_0a42
	// line 264
	// line 263
	// line 264
L_0a42:
	// line 263
	// line 264
	// line 265
	// line 266
	v24 := model.CredentialGeneration(v7)
	_ = v24
	// line 269
	v25 := r.atomicWriteEnvelope(v5, v7)
	_ = v25
	return
	// line 234
	return
L_0b51:
	// line 224
	// line 26
	v26 := fmt.errorf("%w: requested %s but file contains %s", 37, 3, v7)
	_ = v26
	if v26 != nil {
		goto L_0c41
	}
	// line 31
	// line 65
	// line 224
L_0c41:
	return
L_0c7c:
	// line 198
	return
	// line 190
	return
	// line 65
	// line 185
	return
L_0d10:
	// line 65
	// line 182
	return
	// line 179
	return
	return
	// line 176
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).SaveAccount.deferwrap1
// Source: internal/engines/codex/store/account_store.go:202 (VA: 0x1406418a0, Size: 64 bytes)
func _accountStore_SaveAccount_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 202
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).GetAccount
// Source: internal/engines/codex/store/account_store.go:273 (VA: 0x14063f960, Size: 1568 bytes)
// Recovered signature: func(string) (*model.CodexAccountEnvelope, error)
func (r *accountStore) GetAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 273
	// line 275
	// line 273
	// line 274
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 275
	// line 274
	// line 279
	v3 := SafeAccountPath(r.storeDir, v2, arg5)
	_ = v3
	// line 280
	if v2 != nil {
		goto L_0561
	}
	// line 284
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00e7
	}
	// line 279
	// line 74
	v4 := sync.runtime_SemacquireRWMutexR(v3, r, arg5)
	_ = v4
	// line 287
	// line 285
L_00e7:
	// line 287
	v5 := credentialio.Read(v3, _accountStore_GetAccount_deferwrap1, r, arg5)
	_ = v5
	// line 288
	// line 287
	// line 91
	v6 := os.underlyingErrorIs(r, arg5)
	_ = v6
	// line 289
	if v6 != nil {
		goto L_0229
	}
	// line 292
	// line 288
	// line 292
	goto L_0176
L_0176:
	// line 26
	v7 := fmt.errorf("read account file: %w", 21, 1, arg5)
	_ = v7
	if v7 != nil {
		goto L_01e6
	}
	// line 31
	// line 65
	// line 292
L_01e6:
	return
L_0229:
	// line 290
	return
	// line 287
	// line 295
	v8 := new(struct{})
	_ = v8
	// line 111
	v9 := json.Unmarshal(v8, arg5)
	_ = v9
	// line 296
	if v9 != nil {
		goto L_050f
	}
	// line 301
	v10 := strings.TrimSpace(v8, arg5)
	_ = v10
	v11 := strings.EqualFold(v10, v2, v8, arg5)
	_ = v11
	if v11 != nil {
		goto L_045d
	}
	// line 302
	// line 26
	v12 := fmt.errorf("%w: requested %s but file contains %s", 37, 3, arg5)
	_ = v12
	if v12 != nil {
		goto L_0418
	}
	// line 31
	// line 65
	// line 302
L_0418:
	return
L_045d:
	// line 305
	v13 := model.ValidateAuth(3, arg5)
	_ = v13
	if 3 == nil {
		goto L_04cc
	}
	// line 306
	return
L_04cc:
	// line 308
	return
L_050f:
	// line 297
	return
L_0561:
	// line 281
	return
	// line 276
	return
	return
	// line 273
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).GetAccount.deferwrap1
// Source: internal/engines/codex/store/account_store.go:285 (VA: 0x1406418e0, Size: 64 bytes)
func _accountStore_GetAccount_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 285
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
	// line 285
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).HasAccount
// Source: internal/engines/codex/store/account_store.go:312 (VA: 0x14063ff80, Size: 352 bytes)
// Recovered signature: func(string) bool
func (r *accountStore) HasAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 312
	// line 314
	// line 312
	// line 313
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 314
	// line 318
	v3 := SafeAccountPath(r.storeDir, v2, arg5)
	_ = v3
	// line 319
	if v2 != nil {
		goto L_0107
	}
	// line 323
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00ab
	}
	// line 318
	// line 74
	v4 := sync.runtime_SemacquireRWMutexR(v3, r, arg5)
	_ = v4
	// line 326
	// line 324
L_00ab:
	// line 326
	v5 := os.Stat(v3, _accountStore_HasAccount_deferwrap1, r, arg5)
	_ = v5
	// line 327
	if _accountStore_HasAccount_deferwrap1 == nil {
		goto L_00dd
	}
	goto L_00e9
L_00dd:
L_00e9:
	return
L_0107:
	// line 320
	return
	// line 315
	return
	return
	// line 312
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).HasAccount.deferwrap1
// Source: internal/engines/codex/store/account_store.go:324 (VA: 0x140641920, Size: 64 bytes)
func _accountStore_HasAccount_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 324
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
	// line 324
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).ListAccounts
// Source: internal/engines/codex/store/account_store.go:331 (VA: 0x1406400e0, Size: 2368 bytes)
// Recovered signature: func() ([]*model.CodexAccountEnvelope, error)
func (r *accountStore) ListAccounts(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 331
	// line 72
	// line 331
	// line 332
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0079
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 333
L_0079:
	// line 335
	v2 := os.ReadDir(r.storeDir, arg3, arg4, arg5)
	_ = v2
	// line 336
	if arg3 != nil {
		goto L_00f8
	}
	// line 335
	// line 343
	// line 344
	goto L_02ad
L_00f8:
	// line 335
	// line 91
	v3 := os.underlyingErrorIs(arg3, arg5)
	_ = v3
	// line 337
	if v3 != nil {
		goto L_0229
	}
	// line 340
	// line 336
	// line 340
	if arg3 == nil {
		goto L_014b
	}
	goto L_014e
L_014b:
L_014e:
	// line 26
	v4 := fmt.errorf("read codex store dir: %w", 24, 1, arg5)
	_ = v4
	if v4 != nil {
		goto L_01c1
	}
	// line 31
	// line 65
	// line 340
L_01c1:
	return
L_0229:
	// line 338
	return
L_028d:
	// line 344
L_02ad:
	// line 345
	// line 344
	// line 346
	goto L_028d
	// line 348
	// line 17
	goto L_0363
	// line 502
	// line 17
L_0363:
	// line 502
	// line 349
	goto L_0389
	// line 502
	// line 17
	goto L_0389
L_0389:
	// line 349
	if 0 == nil {
		goto L_0394
	}
	goto L_03ac
L_0394:
	// line 507
	// line 21
	goto L_03ac
L_03ac:
	// line 349
	if 0 == nil {
		goto L_03cd
	}
	// line 344
	// line 350
	goto L_028d
L_03cd:
	// line 352
	v5 := strings.ToLower(arg5)
	_ = v5
	// line 21
	goto L_0400
L_0400:
	// line 507
	// line 352
	if 0 != nil {
		goto L_0425
	}
	// line 344
	// line 353
	goto L_028d
L_0425:
	// line 356
	// line 131
	v6 := filepath.join(2, r.storeDir, arg5)
	_ = v6
	// line 357
	v7 := credentialio.Read(v6, 2, r.storeDir, arg5)
	_ = v7
	// line 358
	// line 357
	// line 362
	v8 := new(struct{})
	_ = v8
	// line 111
	v9 := json.Unmarshal(v7, 2, v8, arg5)
	_ = v9
	// line 363
	if v9 != nil {
		goto L_071b
	}
	// line 366
	v10 := SafeAccountPath(r.storeDir, v8, arg5)
	_ = v10
	// line 367
	v11 := model.ValidateAuth(v8, arg5)
	_ = v11
	// line 368
	goto L_05e0
	// line 367
	// line 368
	v12 := strings.EqualFold(v10, v6, v8, arg5)
	_ = v12
L_05e0:
	if v12 == nil {
		goto L_05f3
	}
	// line 372
	// line 368
	goto L_0635
L_05f3:
	if v8 == nil {
		goto L_0607
	}
	// line 372
	// line 368
	goto L_0635
L_0607:
	goto L_0635
	// line 372
L_0635:
	// line 368
	if 1 != nil {
		goto L_06a5
	}
	// line 372
	goto L_067c
L_067c:
	goto L_028d
L_06a5:
	// line 369
	return
L_071b:
	// line 364
	return
	// line 359
	return
	// line 376
	v13 := sort.Slice(v8)
	_ = v13
	// line 383
	return
	return
	// line 331
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).ListAccounts.deferwrap1
// Source: internal/engines/codex/store/account_store.go:333 (VA: 0x140641a80, Size: 64 bytes)
func _accountStore_ListAccounts_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 333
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
	// line 333
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).ListAccounts.func1
// Source: internal/engines/codex/store/account_store.go:376 (VA: 0x140641960, Size: 288 bytes)
func _accountStore_ListAccounts_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 376
	// line 377
	if arg0 >= nil {
		goto L_00e5
	}
	// line 376
	// line 377
	if arg1 >= nil {
		goto L_00db
	}
	// line 376
	// line 377
	var recv1 any
	v1 := recv1.Equal()
	_ = v1
	if v1 == nil {
		goto L_00a1
	}
	// line 378
	return
L_00a1:
	// line 380
	var recv2 any
	v2 := recv2.Before()
	_ = v2
	return
L_00db:
	// line 377
L_00e5:
	// line 376
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).DeleteAccount
// Source: internal/engines/codex/store/account_store.go:387 (VA: 0x140640a20, Size: 896 bytes)
// Recovered signature: func(string) error
func (r *accountStore) DeleteAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 387
	// line 389
	// line 387
	// line 388
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 389
	// line 393
	v3 := SafeAccountPath(r.storeDir, v2, arg5)
	_ = v3
	// line 394
	if v2 != nil {
		goto L_02fb
	}
	// line 393
	// line 398
	v4 := r.Lock(v2, r.storeDir, arg5)
	_ = v4
	// line 399
	// line 402
	v5 := os.Stat(v3, r, r.storeDir, arg5)
	_ = v5
	if r == nil {
		goto L_0215
	}
	// line 91
	v6 := os.underlyingErrorIs(r, arg5)
	_ = v6
	// line 403
	if v6 != nil {
		goto L_01d7
	}
	// line 406
	// line 402
	// line 406
	if r == nil {
		goto L_013e
	}
	goto L_0141
L_013e:
L_0141:
	// line 26
	v7 := fmt.errorf("stat account file: %w", 21, r, 1, arg5)
	_ = v7
	if v7 != nil {
		goto L_01a8
	}
	// line 31
	// line 65
	// line 406
L_01a8:
	return
L_01d7:
	// line 404
	return
L_0215:
	// line 409
	v8 := os.Remove(v3, 1, arg5)
	_ = v8
	if v8 == nil {
		goto L_02d0
	}
	// line 410
	if v8 == nil {
		goto L_023a
	}
L_023a:
	// line 26
	v9 := fmt.errorf("remove account file: %w", 23, 1, arg5)
	_ = v9
	if v9 != nil {
		goto L_02a1
	}
	// line 31
	// line 65
	// line 410
L_02a1:
	return
L_02d0:
	// line 413
	return
L_02fb:
	// line 395
	return
	// line 390
	return
	return
	// line 387
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).DeleteAccount.deferwrap1
// Source: internal/engines/codex/store/account_store.go:399 (VA: 0x140641ac0, Size: 64 bytes)
func _accountStore_DeleteAccount_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 399
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).GetAccountStatus
// Source: internal/engines/codex/store/account_store.go:417 (VA: 0x140640da0, Size: 192 bytes)
// Recovered signature: func(string) (string, error)
func (r *accountStore) GetAccountStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 417
	// line 418
	v1 := r.GetAccount(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 419
	// line 422
	v2 := strings.EqualFold("off", 3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0053
	}
	// line 423
	return
L_0053:
	// line 425
	return
	// line 420
	return
	// line 417
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).SetAccountStatus
// Source: internal/engines/codex/store/account_store.go:429 (VA: 0x140640e60, Size: 1216 bytes)
// Recovered signature: func(string, string) error
func (r *accountStore) SetAccountStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 429
	// line 431
	// line 429
	// line 430
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 431
	// line 430
	// line 435
	v3 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v3
	v4 := strings.ToLower(v3, arg2, arg3, arg4, arg5)
	_ = v4
	// line 436
	// line 440
	v5 := SafeAccountPath(r.storeDir, v2, arg4, arg5)
	_ = v5
	// line 441
	if v2 != nil {
		goto L_0424
	}
	// line 440
	// line 445
	v6 := r.Lock(v2, arg4, arg5)
	_ = v6
	// line 446
	// line 448
	v7 := credentialio.Read(v5, r, arg4, arg5)
	_ = v7
	// line 449
	// line 448
	// line 91
	v8 := os.underlyingErrorIs(arg4, arg5)
	_ = v8
	// line 450
	if v8 != nil {
		goto L_0258
	}
	// line 453
	// line 449
	// line 453
	goto L_01ae
L_01ae:
	// line 26
	v9 := fmt.errorf("read account file: %w", 21, 1, arg5)
	_ = v9
	if v9 != nil {
		goto L_0221
	}
	// line 31
	// line 65
	// line 453
L_0221:
	return
L_0258:
	// line 451
	return
	// line 448
	// line 456
	v10 := new(struct{})
	_ = v10
	// line 111
	v11 := json.Unmarshal(v10, arg5)
	_ = v11
	// line 457
	if v11 != nil {
		goto L_03e1
	}
	// line 461
	goto L_0356
L_0356:
	// line 462
	// line 463
	v12 := time.Now(v10, arg5)
	_ = v12
	// line 465
	v13 := r.atomicWriteEnvelope(v5, v10, arg5)
	_ = v13
	return
L_03e1:
	// line 458
	return
L_0424:
	// line 442
	return
	// line 432
	return
	return
	// line 429
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).SetAccountStatus.deferwrap1
// Source: internal/engines/codex/store/account_store.go:446 (VA: 0x140641b00, Size: 64 bytes)
func _accountStore_SetAccountStatus_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 446
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).MergeActiveCredential
// Source: internal/engines/codex/store/account_store.go:470 (VA: 0x140641320, Size: 1120 bytes)
// Recovered signature: func(string, *model.CodexAccountEnvelope) error
func (r *accountStore) MergeActiveCredential(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 470
	// line 471
	if arg3 == nil {
		goto L_03ef
	}
	// line 474
	v1 := r.GetAccount(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 475
	// line 474
	// line 475
	v2 := errors.Is(arg2, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_03d9
	}
	// line 479
	// line 478
	// line 104
	// line 105
	// line 106
	// line 479
	// line 104
	// line 479
	if v1 == nil {
		goto L_03b3
	}
	// line 480
	v3 := model.ValidateAuth(arg5)
	_ = v3
	// line 481
	v4 := model.ValidateAuth(arg5)
	_ = v4
	// line 482
	goto L_0246
	goto L_0246
	goto L_0246
	// line 481
	// line 482
L_0246:
	if v3 != nil {
		goto L_0272
	}
	goto L_026e
L_026e:
L_0272:
	// line 483
	return
	// line 485
	goto L_02e0
	// line 488
	// line 104
L_02e0:
	// line 485
	// line 486
	return
	// line 488
	// line 489
	// line 490
	// line 491
	// line 492
L_03b3:
	// line 495
	v5 := r.SaveAccount(arg1, arg2)
	_ = v5
	return
L_03d9:
	// line 476
	return
L_03ef:
	// line 65
	// line 472
	return
	// line 470
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.(*accountStore).atomicWriteEnvelope
// Source: internal/engines/codex/store/account_store.go:507 (VA: 0x140641780, Size: 160 bytes)
// Recovered signature: func(string, *model.CodexAccountEnvelope) error
func (r *accountStore) atomicWriteEnvelope(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 507
	// line 509
	// line 508
	v1 := json_encoding.MarshalIndent(arg3, "  ", 2)
	_ = v1
	// line 509
	if 0 == nil {
		goto L_0049
	}
	// line 510
	return
L_0049:
	// line 512
	v2 := credentialio.Write(arg1, arg2, "  ", 2)
	_ = v2
	return
	// line 507
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/store.GetDefaultCodexStoreDir
// Source: internal/engines/codex/store/account_store.go:519 (VA: 0x140641820, Size: 128 bytes)
func GetDefaultCodexStoreDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 519
	// line 520
	v1 := os.Getwd(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 521
	v2 := os.Executable(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 522
	v3 := os.Getenv("CODEX_STORE_DIR", 15, arg2, arg3, arg4, arg5)
	_ = v3
	v4 := storage.ResolveCodexStoreDir(v3, v1, v2)
	_ = v4
	return
	// line 519
	goto L_0000
	return
}
