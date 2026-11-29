// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/store/account_store.go).
package store

import (
	"as-auto-switcher/internal/core/storage"
	"as-auto-switcher/internal/engines/antigravity/model"
	"as-auto-switcher/internal/platform/credentialio"
	json_encoding "encoding/json"
	json "encoding/json/v2"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// migrationMove size=32 bytes
type migrationMove struct {
	src string // +0x0
	dst string // +0x10
}

// DiscoveredAccountEnvelope size=32 bytes
type DiscoveredAccountEnvelope struct {
	Email     string  `json:"email"`           // +0x0
	ScannedAt float64 `json:"scanned_at"`      // +0x10
	Added     bool    `json:"added,omitempty"` // +0x18
}

// AccountStore size=56 bytes
type AccountStore struct {
	storeDir string       // +0x0
	dataRoot string       // +0x10
	mu       sync.RWMutex // +0x20
}

// StoredAccountEnvelope size=128 bytes
type StoredAccountEnvelope struct {
	Email          string           `json:"email"`                      // +0x0
	Tier           string           `json:"tier,omitempty"`             // +0x10
	ProjectID      string           `json:"project_id,omitempty"`       // +0x20
	IsGcpTos       *bool            `json:"is_gcp_tos,omitempty"`       // +0x30
	Status         string           `json:"status,omitempty"`           // +0x38
	TosBlocked     bool             `json:"tos_blocked,omitempty"`      // +0x48
	TosBlockSource string           `json:"tos_block_source,omitempty"` // +0x50
	TosReason      string           `json:"tos_reason,omitempty"`       // +0x60
	SavedAt        float64          `json:"saved_at"`                   // +0x70
	TokenData      *model.TokenData `json:"token_data"`                 // +0x78
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.NewAccountStore
// Source: internal/engines/antigravity/store/account_store.go:52 (VA: 0x1405ec1e0, Size: 768 bytes)
func NewAccountStore(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 52
	// line 53
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	goto L_0057
	v2 := os.Getenv("ANTIGRAVITY_STORE_DIR", 21, 1, arg3, arg4, arg5)
	_ = v2
	v3 := strings.TrimSpace(v2, 1, arg3, arg4, arg5)
	_ = v3
L_0057:
	// line 54
	if arg1 == nil {
		goto L_0072
	}
	// line 57
	// line 54
	goto L_0080
L_0072:
	// line 55
	v4 := GetDefaultStoreDir(arg0, arg1, 1, arg3, arg4, arg5)
	_ = v4
	// line 53
L_0080:
	// line 57
	// line 61
	// line 162
	v5 := filepath.abs(v4, 1, arg3, arg4, arg5)
	_ = v5
	// line 62
	if 1 == nil {
		goto L_0121
	}
	// line 63
	if 1 == nil {
		goto L_00a7
	}
L_00a7:
	// line 26
	v6 := fmt.errorf("failed to resolve account store directory: %w", 45, 1, arg5)
	_ = v6
	if v6 != nil {
		goto L_010f
	}
	// line 31
	// line 65
	// line 63
L_010f:
	return
L_0121:
	// line 162
	// line 66
	v7 := os.MkdirAll(16, 493, 1, arg5)
	_ = v7
	if v7 == nil {
		goto L_0203
	}
	// line 67
	// line 66
	// line 67
	if v7 == nil {
		goto L_018b
	}
	goto L_018e
L_018b:
L_018e:
	// line 26
	v8 := fmt.errorf("failed to create account store directory %s: %w", 47, v7, 2, arg5)
	_ = v8
	if v8 != nil {
		goto L_01f2
	}
	// line 31
	// line 65
	// line 67
L_01f2:
	return
L_0203:
	// line 70
	// line 471
	v9 := filepath.Dir(16, 2, arg5)
	_ = v9
	// line 53
	// line 71
	if 1 != nil {
		goto L_022c
	}
	// line 72
	// line 140
	v10 := storage.ResolveDataRootDir(16, 1, 2, arg5)
	_ = v10
L_022c:
	// line 74
	goto L_0280
L_0280:
	return
	// line 65
	// line 58
	return
	// line 52
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).GetStoreDir
// Source: internal/engines/antigravity/store/account_store.go:79 (VA: 0x1405ec4e0, Size: 32 bytes)
// Recovered signature: func() string
func (r *AccountStore) GetStoreDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 79
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).GetDataRootDir
// Source: internal/engines/antigravity/store/account_store.go:83 (VA: 0x1405ec500, Size: 96 bytes)
// Recovered signature: func() string
func (r *AccountStore) GetDataRootDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 83
	// line 84
	// line 85
	return
	// line 87
	// line 471
	v1 := filepath.Dir(arg3, arg4, arg5)
	_ = v1
	// line 87
	return
	// line 83
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).GetDiscoveredStoreDir
// Source: internal/engines/antigravity/store/account_store.go:92 (VA: 0x1405ec560, Size: 128 bytes)
// Recovered signature: func() string
func (r *AccountStore) GetDiscoveredStoreDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 92
	// line 93
	// line 131
	v1 := filepath.join(2, r.storeDir, "di", arg5)
	_ = v1
	// line 93
	return
	// line 92
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).SaveAccount
// Source: internal/engines/antigravity/store/account_store.go:101 (VA: 0x1405ec5e0, Size: 96 bytes)
// Recovered signature: func(string, *model.TokenData) error
func (r *AccountStore) SaveAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 101
	// line 102
	v1 := r.saveAccount(arg1, arg2, arg3, arg5)
	_ = v1
	return
	// line 101
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).SaveAccountIfChanged
// Source: internal/engines/antigravity/store/account_store.go:107 (VA: 0x1405ec640, Size: 96 bytes)
// Recovered signature: func(string, *model.TokenData) error
func (r *AccountStore) SaveAccountIfChanged(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 107
	// line 108
	v1 := r.saveAccount(arg1, arg2, arg3, 1, arg5)
	_ = v1
	return
	// line 107
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).saveAccount
// Source: internal/engines/antigravity/store/account_store.go:111 (VA: 0x1405ec6a0, Size: 4576 bytes)
func (r *AccountStore) saveAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 111
	// line 112
	// line 111
	// line 112
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 115
	if arg3 == nil {
		goto L_007f
	}
	v2 := arg3.IsValid(arg2, arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_00de
	}
L_007f:
	// line 65
	// line 116
	// line 252
	// line 116
	// line 252
	return
L_00de:
	// line 119
	v3 := SafeAccountPath(r.storeDir, arg1, arg2, arg4, arg5)
	_ = v3
	// line 120
	if arg1 != nil {
		goto L_111e
	}
	// line 119
	// line 124
	v4 := r.Lock(arg1, arg2, arg4, arg5)
	_ = v4
	// line 125
	// line 127
	v5 := strings.TrimSpace(arg1, arg2, r, arg4, arg5)
	_ = v5
	v6 := strings.ToLower(v5, r, arg2, arg4, arg5)
	_ = v6
	// line 138
	v7 := os.ReadFile(v3, r, arg2, arg4, arg5)
	_ = v7
	// line 139
	if arg2 != nil {
		goto L_01cd
	}
	goto L_0226
L_01cd:
	// line 138
	// line 91
	v8 := os.underlyingErrorIs(arg2, arg4, arg5)
	_ = v8
	// line 139
	// line 111
	// line 140
	// line 139
	// line 111
L_0226:
	// line 139
	if v8 == nil {
		goto L_02d6
	}
	// line 140
	// line 139
	// line 140
	if arg2 == nil {
		goto L_0240
	}
L_0240:
	// line 26
	v9 := fmt.errorf("read existing credential: %w", 28, r, 1, arg5)
	_ = v9
	if v9 != nil {
		goto L_02a8
	}
	// line 31
	// line 65
	// line 140
L_02a8:
	// line 252
	// line 140
	// line 252
	return
L_02d6:
	// line 139
	// line 142
	if 1 == nil {
		goto L_0305
	}
	goto L_0928
L_0305:
	// line 143
	v10 := new(struct{})
	_ = v10
	// line 111
	v11 := json.Unmarshal(v7, r, v10)
	_ = v11
	// line 144
	if v11 == nil {
		goto L_03ea
	}
	// line 112
	// line 145
	goto L_0928
	// line 146
	// line 252
	// line 146
	// line 252
	return
L_03ea:
	// line 149
	v12 := strings.TrimSpace(v10, 2)
	_ = v12
	v13 := strings.EqualFold(v12, "off", 3, 2)
	_ = v13
	// line 153
	// line 152
	// line 153
	v14 := model.SanitizeCloudCodeProjectID(3, 2)
	_ = v14
	// line 154
	// line 152
	// line 154
	// line 149
	// line 155
	// line 156
	goto L_048e
L_048e:
	// line 112
	// line 158
	// line 162
	// line 159
	// line 160
	// line 161
	// line 162
	// line 159
	// line 152
	// line 161
	// line 153
	// line 161
	// line 160
	// line 158
	// line 162
	v15 := v10.IsValid(3, 2)
	_ = v15
	if v15 != nil {
		goto L_055e
	}
	// line 163
	// line 252
	// line 163
	// line 252
	return
L_055e:
	// line 165
	// line 186
	v16 := json.Marshal(1)
	_ = v16
	// line 166
	if 1 != nil {
		goto L_08cc
	}
	// line 186
	// line 169
	// line 186
	v17 := json.Marshal(arg3, 1)
	_ = v17
	// line 170
	if 1 != nil {
		goto L_089e
	}
	// line 186
	// line 173
	// line 111
	v18 := json.Unmarshal(v16, 16)
	_ = v18
	// line 174
	if v18 != nil {
		goto L_0870
	}
	// line 111
	v19 := json.Unmarshal(v17, 16)
	_ = v19
	// line 177
	if v19 != nil {
		goto L_0842
	}
	// line 180
	// line 186
	v20 := json.Marshal(1)
	_ = v20
	// line 181
	// line 186
	v21 := json.Marshal(1)
	_ = v21
	// line 22
	// line 182
	if v20 != nil {
		goto L_081b
	}
	goto L_090c
L_081b:
	// line 183
	// line 252
	// line 183
	// line 252
	return
L_0842:
	// line 178
	// line 252
	// line 178
	// line 252
	return
L_0870:
	// line 175
	// line 252
	// line 175
	// line 252
	return
L_089e:
	// line 171
	// line 252
	// line 171
	// line 252
	return
L_08cc:
	// line 167
	// line 252
	// line 167
	// line 252
	return
L_090c:
L_0928:
	// line 189
	v22 := model.SanitizeCloudCodeProjectID(arg3, 2)
	_ = v22
	// line 190
	// line 193
	// line 194
	// line 190
	// line 197
	if 0 != nil {
		goto L_09eb
	}
	goto L_0a45
L_09eb:
	// line 198
	v23 := new(bool)
	_ = v23
	// line 212
	// line 205
	// line 199
	goto L_0a45
	// line 195
	v24 := new(bool)
	_ = v24
	// line 202
L_0a45:
	// line 211
	v25 := time.Now(v24, arg3, 2)
	_ = v25
	// line 189
	// line 182
	if 0 >= nil {
		goto L_0a70
	}
	// line 183
L_0a70:
	// line 1461
	// line 177
	// line 1461
	// line 211
	// line 212
	// line 203
	// line 204
	// line 205
	// line 206
	// line 207
	// line 208
	// line 209
	// line 210
	// line 211
	// line 212
	// line 216
	v26 := os.CreateTemp(r.storeDir, "acc_tmp_*.json", 14, -6795364578871345152)
	_ = v26
	// line 217
	// line 218
	// line 26
	v27 := fmt.errorf("failed to create temporary file for atomic write: %w", 52, "acc_tmp_*.json", 1)
	_ = v27
	if v27 != nil {
		goto L_0c65
	}
	// line 31
	// line 65
	// line 218
L_0c65:
	// line 252
	// line 218
	// line 252
	return
	// line 216
	// line 63
	// line 220
	// line 223
	// line 224
	// line 231
	// line 125
	// line 126
	// line 127
	// line 232
	// line 170
	// line 171
	// line 233
	var recv28 any
	v28 := recv28.Encode(1)
	_ = v28
	if v28 == nil {
		goto L_0e7e
	}
	// line 234
	if v28 == nil {
		goto L_0de6
	}
L_0de6:
	// line 26
	v29 := fmt.errorf("failed to encode account envelope: %w", 37, 1)
	_ = v29
	if v29 != nil {
		goto L_0e4e
	}
	// line 31
	// line 65
	// line 234
L_0e4e:
	// line 252
	// line 234
	// line 252
	return
L_0e7e:
	// line 237
	var recv30 any
	v30 := recv30.Sync(16, 1)
	_ = v30
	if v30 == nil {
		goto L_0f3e
	}
	// line 238
	if v30 == nil {
		goto L_0ea3
	}
L_0ea3:
	// line 26
	v31 := fmt.errorf("failed to sync temp file to disk: %w", 36, 1)
	_ = v31
	if v31 != nil {
		goto L_0f0b
	}
	// line 31
	// line 65
	// line 238
L_0f0b:
	// line 252
	// line 238
	// line 252
	return
L_0f3e:
	// line 24
	var recv32 any
	v32 := recv32.close(16, 1)
	_ = v32
	// line 241
	if v32 == nil {
		goto L_0ffe
	}
	// line 242
	if v32 == nil {
		goto L_0f66
	}
L_0f66:
	// line 26
	v33 := fmt.errorf("failed to close temp file: %w", 29, 16, 1)
	_ = v33
	if v33 != nil {
		goto L_0fce
	}
	// line 31
	// line 65
	// line 242
L_0fce:
	// line 252
	// line 242
	// line 252
	return
L_0ffe:
	// line 438
	v34 := os.rename(v3, 1)
	_ = v34
	// line 246
	if v34 == nil {
		goto L_10cf
	}
	// line 247
	if v34 == nil {
		goto L_1038
	}
L_1038:
	// line 26
	v35 := fmt.errorf("replace credential: %w", 22, v3, 1)
	_ = v35
	if v35 != nil {
		goto L_10a1
	}
	// line 31
	// line 65
	// line 247
L_10a1:
	// line 252
	// line 247
	// line 252
	return
L_10cf:
	// line 250
	// line 251
	// line 252
	// line 251
	// line 252
	return
	// line 125
	// line 252
	return
L_111e:
	// line 121
	// line 252
	// line 121
	// line 252
	return
	// line 113
	// line 252
	// line 113
	// line 252
	return
	// line 111
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).saveAccount.deferwrap1
// Source: internal/engines/antigravity/store/account_store.go:125 (VA: 0x1405f7960, Size: 64 bytes)
func _AccountStore_saveAccount_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 125
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).saveAccount.func1
// Source: internal/engines/antigravity/store/account_store.go:224 (VA: 0x1405f7900, Size: 96 bytes)
func _AccountStore_saveAccount_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 224
	// line 225
	// line 224
	// line 226
	// line 21
	// line 224
	// line 24
	v1 := arg3.close(arg4, arg5)
	_ = v1
	// line 227
	v2 := os.Remove(arg3, arg4, arg5)
	_ = v2
	// line 229
	return
	// line 224
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).SetAccountStatus
// Source: internal/engines/antigravity/store/account_store.go:255 (VA: 0x1405ed880, Size: 2592 bytes)
// Recovered signature: func(string, string) error
func (r *AccountStore) SetAccountStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 255
	// line 256
	// line 255
	// line 256
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 259
	v2 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 260
	// line 263
	v4 := SafeAccountPath(r.storeDir, arg1, arg2, arg4, arg5)
	_ = v4
	// line 264
	if arg1 != nil {
		goto L_0969
	}
	// line 263
	// line 268
	v5 := r.Lock(arg1, arg2, arg4, arg5)
	_ = v5
	// line 269
	// line 271
	v6 := os.ReadFile(v4, r, arg2, arg4, arg5)
	_ = v6
	// line 272
	if arg2 == nil {
		goto L_0290
	}
	// line 271
	// line 91
	v7 := os.underlyingErrorIs(arg2, arg4, arg5)
	_ = v7
	// line 273
	if v7 != nil {
		goto L_0254
	}
	// line 276
	// line 272
	// line 276
	if arg2 == nil {
		goto L_01b3
	}
	goto L_01b6
L_01b3:
L_01b6:
	// line 26
	v8 := fmt.errorf("failed to read account file: %w", 31, 1, arg5)
	_ = v8
	if v8 != nil {
		goto L_0226
	}
	// line 31
	// line 65
	// line 276
L_0226:
	// line 324
	// line 276
	// line 324
	return
L_0254:
	// line 274
	// line 324
	// line 274
	// line 324
	return
L_0290:
	// line 271
	// line 279
	v9 := new(struct{})
	_ = v9
	// line 111
	v10 := json.Unmarshal(v9, arg5)
	_ = v10
	// line 280
	if v10 != nil {
		goto L_090f
	}
	// line 284
	goto L_034b
L_034b:
	// line 287
	v11 := os.CreateTemp(r.storeDir, "acc_tmp_*.json", 14, v9, "on")
	_ = v11
	// line 288
	// line 289
	// line 26
	v12 := fmt.errorf("failed to create temporary file for atomic write: %w", 52, "acc_tmp_*.json", 1, "on")
	_ = v12
	if v12 != nil {
		goto L_03ef
	}
	// line 31
	// line 65
	// line 289
L_03ef:
	// line 324
	// line 289
	// line 324
	return
	// line 287
	// line 63
	// line 291
	// line 293
	// line 294
	// line 301
	// line 125
	// line 126
	// line 127
	// line 302
	// line 170
	// line 171
	// line 303
	var recv13 any
	v13 := recv13.Encode(1, "on")
	_ = v13
	if v13 == nil {
		goto L_060f
	}
	// line 304
	if v13 == nil {
		goto L_0578
	}
L_0578:
	// line 26
	v14 := fmt.errorf("failed to encode account envelope: %w", 37, 1, "on")
	_ = v14
	if v14 != nil {
		goto L_05e1
	}
	// line 31
	// line 65
	// line 304
L_05e1:
	// line 324
	// line 304
	// line 324
	return
L_060f:
	// line 307
	var recv15 any
	v15 := recv15.Sync(16, 1, "on")
	_ = v15
	if v15 == nil {
		goto L_06cf
	}
	// line 308
	if v15 == nil {
		goto L_0638
	}
L_0638:
	// line 26
	v16 := fmt.errorf("failed to sync temp file to disk: %w", 36, 1, "on")
	_ = v16
	if v16 != nil {
		goto L_06a1
	}
	// line 31
	// line 65
	// line 308
L_06a1:
	// line 324
	// line 308
	// line 324
	return
L_06cf:
	// line 24
	var recv17 any
	v17 := recv17.close(16, 1, "on")
	_ = v17
	// line 311
	if v17 == nil {
		goto L_078f
	}
	// line 312
	if v17 == nil {
		goto L_06f8
	}
L_06f8:
	// line 26
	v18 := fmt.errorf("failed to close temp file: %w", 29, 16, 1, "on")
	_ = v18
	if v18 != nil {
		goto L_0761
	}
	// line 31
	// line 65
	// line 312
L_0761:
	// line 324
	// line 312
	// line 324
	return
L_078f:
	// line 438
	v19 := os.rename(v4, 1, "on")
	_ = v19
	// line 315
	if v19 == nil {
		goto L_07ea
	}
	// line 316
	v20 := os.Remove(v4, 1, "on")
	_ = v20
	// line 438
	v21 := os.rename(v4, 1, "on")
	_ = v21
	// line 317
	if v21 != nil {
		goto L_0816
	}
L_07ea:
	// line 322
	// line 323
	// line 324
	// line 323
	// line 324
	return
L_0816:
	// line 438
	// line 318
	// line 317
	// line 318
	if 16 == nil {
		goto L_086d
	}
	goto L_0870
L_086d:
L_0870:
	// line 26
	v22 := fmt.errorf("failed to rename temp file to target %s: %w", 43, 16, 2, "on")
	_ = v22
	if v22 != nil {
		goto L_08e1
	}
	// line 31
	// line 65
	// line 318
L_08e1:
	// line 324
	// line 318
	// line 324
	return
L_090f:
	// line 281
	// line 324
	// line 281
	// line 324
	return
	// line 269
	// line 324
	return
L_0969:
	// line 265
	// line 324
	// line 265
	// line 324
	return
	// line 257
	// line 324
	// line 257
	// line 324
	return
	// line 255
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).SetAccountStatus.deferwrap1
// Source: internal/engines/antigravity/store/account_store.go:269 (VA: 0x1405f7a00, Size: 64 bytes)
func _AccountStore_SetAccountStatus_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 269
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).SetAccountStatus.func1
// Source: internal/engines/antigravity/store/account_store.go:294 (VA: 0x1405f79a0, Size: 96 bytes)
func _AccountStore_SetAccountStatus_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 294
	// line 295
	// line 294
	// line 296
	// line 21
	// line 294
	// line 24
	v1 := arg3.close(arg4, arg5)
	_ = v1
	// line 297
	v2 := os.Remove(arg3, arg4, arg5)
	_ = v2
	// line 299
	return
	// line 294
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).UpdateAccountTier
// Source: internal/engines/antigravity/store/account_store.go:327 (VA: 0x1405ee2a0, Size: 128 bytes)
// Recovered signature: func(string, string) error
func (r *AccountStore) UpdateAccountTier(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 327
	// line 328
	v1 := r.UpdateAccountTelemetryMetadata(arg1, arg2, arg3, arg4)
	_ = v1
	return
	// line 327
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).UpdateAccountTelemetryMetadata
// Source: internal/engines/antigravity/store/account_store.go:333 (VA: 0x1405ee320, Size: 3200 bytes)
// Recovered signature: func(string, string, string, *bool, *model.TokenData) error
func (r *AccountStore) UpdateAccountTelemetryMetadata(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 333
	// line 340
	// line 333
	// line 340
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 343
	v2 := SafeAccountPath(r.storeDir, arg1, arg2, arg4, arg5)
	_ = v2
	// line 344
	if arg1 != nil {
		goto L_0b90
	}
	// line 343
	// line 348
	v3 := r.Lock(arg1, arg2, arg4, arg5)
	_ = v3
	// line 349
	// line 351
	v4 := os.ReadFile(v2, r, arg2, arg4, arg5)
	_ = v4
	// line 352
	if arg2 == nil {
		goto L_0262
	}
	// line 351
	// line 91
	v5 := os.underlyingErrorIs(arg2, arg4, arg5)
	_ = v5
	// line 353
	if v5 != nil {
		goto L_0226
	}
	// line 356
	// line 352
	// line 356
	if arg2 == nil {
		goto L_0182
	}
	goto L_0185
L_0182:
L_0185:
	// line 26
	v6 := fmt.errorf("failed to read account file: %w", 31, 1, arg5)
	_ = v6
	if v6 != nil {
		goto L_01f8
	}
	// line 31
	// line 65
	// line 356
L_01f8:
	// line 430
	// line 356
	// line 430
	return
L_0226:
	// line 354
	// line 430
	// line 354
	// line 430
	return
L_0262:
	// line 351
	// line 359
	v7 := new(struct{})
	_ = v7
	// line 111
	v8 := json.Unmarshal(v7, arg5)
	_ = v8
	// line 360
	if v8 != nil {
		goto L_0b36
	}
	// line 365
	v9 := strings.TrimSpace(arg3, arg4, v7, arg5)
	_ = v9
	if arg4 == nil {
		goto L_032c
	}
	goto L_0350
L_032c:
	// line 366
L_0350:
	// line 365
	// line 366
	goto L_0384
L_0384:
	// line 367
	goto L_0395
	// line 365
	goto L_0395
L_0395:
	// line 369
	v10 := model.SanitizeCloudCodeProjectID(arg5, arg6, arg3)
	_ = v10
	goto L_0405
	// line 370
	// line 369
	// line 370
L_0405:
	// line 369
	// line 370
	// line 371
	goto L_0445
	// line 373
	// line 369
	goto L_0445
	// line 374
	// line 373
L_0445:
	if arg7 == nil {
		goto L_04b5
	}
	// line 374
	// line 375
	v11 := new(bool)
	_ = v11
	// line 376
	goto L_04ac
L_04ac:
L_04b5:
	// line 380
	if arg8 != nil {
		goto L_04ca
	}
	goto L_04f1
L_04ca:
	v12 := arg8.IsValid(arg7, arg5)
	_ = v12
	// line 383
	// line 381
	// line 384
	// line 380
L_04f1:
	if v12 == nil {
		goto L_0514
	}
	// line 381
	// line 382
	goto L_054c
L_0514:
	// line 383
	// line 384
	v13 := arg5.UpdateCloudCodeContext(arg6, arg7)
	_ = v13
	// line 409
	// line 389
	if v13 == nil {
		goto L_0b0f
	}
L_054c:
	// line 393
	v14 := os.CreateTemp(r.storeDir, "acc_tmp_*.json", 14)
	_ = v14
	// line 394
	// line 395
	// line 26
	v15 := fmt.errorf("failed to create temporary file for atomic write: %w", 52, "acc_tmp_*.json", 1)
	_ = v15
	if v15 != nil {
		goto L_05ee
	}
	// line 31
	// line 65
	// line 395
L_05ee:
	// line 430
	// line 395
	// line 430
	return
	// line 393
	// line 63
	// line 397
	// line 399
	// line 400
	// line 407
	// line 125
	// line 126
	// line 127
	// line 408
	// line 170
	// line 171
	// line 409
	var recv16 any
	v16 := recv16.Encode(1)
	_ = v16
	if v16 == nil {
		goto L_080f
	}
	// line 410
	if v16 == nil {
		goto L_0778
	}
L_0778:
	// line 26
	v17 := fmt.errorf("failed to encode account envelope: %w", 37, 1)
	_ = v17
	if v17 != nil {
		goto L_07e1
	}
	// line 31
	// line 65
	// line 410
L_07e1:
	// line 430
	// line 410
	// line 430
	return
L_080f:
	// line 413
	var recv18 any
	v18 := recv18.Sync(16, 1)
	_ = v18
	if v18 == nil {
		goto L_08cf
	}
	// line 414
	if v18 == nil {
		goto L_0838
	}
L_0838:
	// line 26
	v19 := fmt.errorf("failed to sync temp file to disk: %w", 36, 1)
	_ = v19
	if v19 != nil {
		goto L_08a1
	}
	// line 31
	// line 65
	// line 414
L_08a1:
	// line 430
	// line 414
	// line 430
	return
L_08cf:
	// line 24
	var recv20 any
	v20 := recv20.close(16, 1)
	_ = v20
	// line 417
	if v20 == nil {
		goto L_098f
	}
	// line 418
	if v20 == nil {
		goto L_08f8
	}
L_08f8:
	// line 26
	v21 := fmt.errorf("failed to close temp file: %w", 29, 16, 1)
	_ = v21
	if v21 != nil {
		goto L_0961
	}
	// line 31
	// line 65
	// line 418
L_0961:
	// line 430
	// line 418
	// line 430
	return
L_098f:
	// line 438
	v22 := os.rename(v2, 1)
	_ = v22
	// line 421
	if v22 == nil {
		goto L_09ea
	}
	// line 422
	v23 := os.Remove(v2, 1)
	_ = v23
	// line 438
	v24 := os.rename(v2, 1)
	_ = v24
	// line 423
	if v24 != nil {
		goto L_0a16
	}
L_09ea:
	// line 428
	// line 429
	// line 430
	// line 429
	// line 430
	return
L_0a16:
	// line 438
	// line 424
	// line 423
	// line 424
	if 16 == nil {
		goto L_0a6d
	}
	goto L_0a70
L_0a6d:
L_0a70:
	// line 26
	v25 := fmt.errorf("failed to rename temp file to target %s: %w", 43, 16, 2)
	_ = v25
	if v25 != nil {
		goto L_0ae1
	}
	// line 31
	// line 65
	// line 424
L_0ae1:
	// line 430
	// line 424
	// line 430
	return
L_0b0f:
	// line 390
	// line 430
	// line 390
	// line 430
	return
L_0b36:
	// line 361
	// line 430
	// line 361
	// line 430
	return
	// line 349
	// line 430
	return
L_0b90:
	// line 345
	// line 430
	// line 345
	// line 430
	return
	// line 341
	// line 430
	// line 341
	// line 430
	return
	// line 333
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).UpdateAccountTelemetryMetadata.deferwrap1
// Source: internal/engines/antigravity/store/account_store.go:349 (VA: 0x1405f7aa0, Size: 64 bytes)
func _AccountStore_UpdateAccountTelemetryMetadata_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 349
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).UpdateAccountTelemetryMetadata.func1
// Source: internal/engines/antigravity/store/account_store.go:400 (VA: 0x1405f7a40, Size: 96 bytes)
func _AccountStore_UpdateAccountTelemetryMetadata_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 400
	// line 401
	// line 400
	// line 402
	// line 21
	// line 400
	// line 24
	v1 := arg3.close(arg4, arg5)
	_ = v1
	// line 403
	v2 := os.Remove(arg3, arg4, arg5)
	_ = v2
	// line 405
	return
	// line 400
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).GetAccountStatus
// Source: internal/engines/antigravity/store/account_store.go:435 (VA: 0x1405eefa0, Size: 1312 bytes)
// Recovered signature: func(string) (string, error)
func (r *AccountStore) GetAccountStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 435
	// line 436
	// line 435
	// line 436
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 439
	v2 := SafeAccountPath(r.storeDir, arg1, arg2, arg4, arg5)
	_ = v2
	// line 440
	if arg1 != nil {
		goto L_0445
	}
	// line 444
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00de
	}
	// line 439
	// line 74
	v3 := sync.runtime_SemacquireRWMutexR(v2, arg2, r, arg5)
	_ = v3
	// line 447
	// line 445
L_00de:
	// line 447
	v4 := os.ReadFile(v2, _AccountStore_GetAccountStatus_deferwrap1, arg2, r, arg5)
	_ = v4
	// line 448
	if arg2 == nil {
		goto L_0297
	}
	// line 447
	// line 91
	v5 := os.underlyingErrorIs(arg2, r, arg5)
	_ = v5
	// line 449
	if v5 != nil {
		goto L_0235
	}
	// line 452
	// line 448
	// line 452
	if arg2 == nil {
		goto L_016b
	}
	goto L_016e
L_016b:
L_016e:
	// line 26
	v6 := fmt.errorf("failed to read account file: %w", 31, 1, arg5)
	_ = v6
	if v6 != nil {
		goto L_01e1
	}
	// line 31
	// line 65
	// line 452
L_01e1:
	return
L_0235:
	// line 450
	return
L_0297:
	// line 447
	// line 455
	v7 := new(struct{})
	_ = v7
	// line 111
	v8 := json.Unmarshal("on", 2, v7, arg5)
	_ = v8
	// line 456
	if v8 != nil {
		goto L_03e3
	}
	// line 460
	v9 := strings.TrimSpace(v7, arg5)
	_ = v9
	v10 := strings.ToLower(v9, v7, arg5)
	_ = v10
	// line 461
	// line 462
	return
	// line 464
	return
L_03e3:
	// line 457
	return
L_0445:
	// line 441
	return
	// line 437
	return
	return
	// line 435
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).GetAccountStatus.deferwrap1
// Source: internal/engines/antigravity/store/account_store.go:445 (VA: 0x1405f7ae0, Size: 64 bytes)
func _AccountStore_GetAccountStatus_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 445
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
	// line 445
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).GetAccountTosState
// Source: internal/engines/antigravity/store/account_store.go:468 (VA: 0x1405ef4c0, Size: 1376 bytes)
// Recovered signature: func(string) (bool, string, string, error)
func (r *AccountStore) GetAccountTosState(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 468
	// line 469
	// line 468
	// line 469
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 472
	v2 := SafeAccountPath(r.storeDir, arg1, arg2, arg4, arg5)
	_ = v2
	// line 473
	if arg1 != nil {
		goto L_0437
	}
	// line 477
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00e4
	}
	// line 472
	// line 74
	v3 := sync.runtime_SemacquireRWMutexR(v2, arg2, r, arg5)
	_ = v3
	// line 480
	// line 478
L_00e4:
	// line 480
	v4 := os.ReadFile(v2, _AccountStore_GetAccountTosState_deferwrap1, arg2, r, arg5)
	_ = v4
	// line 481
	if arg2 == nil {
		goto L_02be
	}
	// line 480
	// line 91
	v5 := os.underlyingErrorIs(arg2, r, arg5)
	_ = v5
	// line 482
	if v5 != nil {
		goto L_024b
	}
	// line 485
	// line 481
	// line 485
	if arg2 == nil {
		goto L_0173
	}
	goto L_0176
L_0173:
L_0176:
	// line 26
	v6 := fmt.errorf("failed to read account file: %w", 31, 1, arg5)
	_ = v6
	if v6 != nil {
		goto L_01e6
	}
	// line 31
	// line 65
	// line 485
L_01e6:
	return
L_024b:
	// line 483
	return
L_02be:
	// line 480
	// line 488
	v7 := new(struct{})
	_ = v7
	// line 111
	v8 := json.Unmarshal(v7)
	_ = v8
	// line 489
	if v8 == nil {
		goto L_03ac
	}
	// line 490
	return
L_03ac:
	// line 493
	return
L_0437:
	// line 474
	return
	// line 470
	return
	return
	// line 468
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).GetAccountTosState.deferwrap1
// Source: internal/engines/antigravity/store/account_store.go:478 (VA: 0x1405f7b20, Size: 64 bytes)
func _AccountStore_GetAccountTosState_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 478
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
	// line 478
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).SetAccountTosState
// Source: internal/engines/antigravity/store/account_store.go:497 (VA: 0x1405efa20, Size: 2912 bytes)
// Recovered signature: func(string, string, string) error
func (r *AccountStore) SetAccountTosState(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 497
	// line 498
	// line 497
	// line 498
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 501
	v2 := SafeAccountPath(r.storeDir, arg1, arg2, arg4, arg5)
	_ = v2
	// line 502
	if arg1 != nil {
		goto L_0a89
	}
	// line 501
	// line 506
	v3 := strings.TrimSpace(arg3, arg4, arg1, arg2, arg5)
	_ = v3
	v4 := strings.ToLower(v3, arg1, arg2, arg4, arg5)
	_ = v4
	// line 507
	// line 510
	v5 := strings.TrimSpace(arg5, arg6, 8247328338149664116, arg2, arg4)
	_ = v5
	// line 512
	v6 := r.Lock(8247328338149664116, arg2, arg4, arg5)
	_ = v6
	// line 513
	// line 515
	v7 := os.ReadFile(v2, r, arg2, arg4, arg5)
	_ = v7
	// line 516
	if arg2 == nil {
		goto L_02c2
	}
	// line 515
	// line 91
	v8 := os.underlyingErrorIs(arg2, arg4, arg5)
	_ = v8
	// line 517
	if v8 != nil {
		goto L_0286
	}
	// line 520
	// line 516
	// line 520
	if arg2 == nil {
		goto L_01e2
	}
	goto L_01e5
L_01e2:
L_01e5:
	// line 26
	v9 := fmt.errorf("failed to read account file: %w", 31, 1, arg5)
	_ = v9
	if v9 != nil {
		goto L_0258
	}
	// line 31
	// line 65
	// line 520
L_0258:
	// line 573
	// line 520
	// line 573
	return
L_0286:
	// line 518
	// line 573
	// line 518
	// line 573
	return
L_02c2:
	// line 515
	// line 523
	v10 := new(struct{})
	_ = v10
	// line 111
	v11 := json.Unmarshal(v10, arg5)
	_ = v11
	// line 524
	if v11 != nil {
		goto L_0a2f
	}
	// line 528
	if 7 == nil {
		goto L_0378
	}
	goto L_0396
L_0378:
	// line 533
L_0396:
	// line 528
	goto L_03cf
	// line 532
	// line 533
	// line 534
L_03cf:
	// line 528
	// line 529
	// line 573
	// line 529
	// line 573
	return
	// line 534
	// line 528
	goto L_040f
	// line 533
	// line 534
L_040f:
	// line 532
	// line 533
	// line 534
	// line 533
	goto L_0464
	// line 534
	// line 533
	// line 534
L_0464:
	// line 533
	// line 534
	// line 536
	v12 := os.CreateTemp(r.storeDir, "acc_tmp_*.json", 14, v5)
	_ = v12
	// line 537
	// line 538
	// line 26
	v13 := fmt.errorf("failed to create temporary file for atomic write: %w", 52, "acc_tmp_*.json", 1)
	_ = v13
	if v13 != nil {
		goto L_0510
	}
	// line 31
	// line 65
	// line 538
L_0510:
	// line 573
	// line 538
	// line 573
	return
	// line 536
	// line 63
	// line 540
	// line 542
	// line 543
	// line 550
	// line 125
	// line 126
	// line 127
	// line 551
	// line 170
	// line 171
	// line 552
	var recv14 any
	v14 := recv14.Encode(1)
	_ = v14
	if v14 == nil {
		goto L_072f
	}
	// line 553
	if v14 == nil {
		goto L_0698
	}
L_0698:
	// line 26
	v15 := fmt.errorf("failed to encode account envelope: %w", 37, 1)
	_ = v15
	if v15 != nil {
		goto L_0701
	}
	// line 31
	// line 65
	// line 553
L_0701:
	// line 573
	// line 553
	// line 573
	return
L_072f:
	// line 556
	var recv16 any
	v16 := recv16.Sync(16, 1)
	_ = v16
	if v16 == nil {
		goto L_07ef
	}
	// line 557
	if v16 == nil {
		goto L_0758
	}
L_0758:
	// line 26
	v17 := fmt.errorf("failed to sync temp file to disk: %w", 36, 1)
	_ = v17
	if v17 != nil {
		goto L_07c1
	}
	// line 31
	// line 65
	// line 557
L_07c1:
	// line 573
	// line 557
	// line 573
	return
L_07ef:
	// line 24
	var recv18 any
	v18 := recv18.close(16, 1)
	_ = v18
	// line 560
	if v18 == nil {
		goto L_08af
	}
	// line 561
	if v18 == nil {
		goto L_0818
	}
L_0818:
	// line 26
	v19 := fmt.errorf("failed to close temp file: %w", 29, 16, 1)
	_ = v19
	if v19 != nil {
		goto L_0881
	}
	// line 31
	// line 65
	// line 561
L_0881:
	// line 573
	// line 561
	// line 573
	return
L_08af:
	// line 438
	v20 := os.rename(v2, 1)
	_ = v20
	// line 564
	if v20 == nil {
		goto L_090a
	}
	// line 565
	v21 := os.Remove(v2, 1)
	_ = v21
	// line 438
	v22 := os.rename(v2, 1)
	_ = v22
	// line 566
	if v22 != nil {
		goto L_0936
	}
L_090a:
	// line 571
	// line 572
	// line 573
	// line 572
	// line 573
	return
L_0936:
	// line 438
	// line 567
	// line 566
	// line 567
	if 16 == nil {
		goto L_098d
	}
	goto L_0990
L_098d:
L_0990:
	// line 26
	v23 := fmt.errorf("failed to rename temp file to target %s: %w", 43, 16, 2)
	_ = v23
	if v23 != nil {
		goto L_0a01
	}
	// line 31
	// line 65
	// line 567
L_0a01:
	// line 573
	// line 567
	// line 573
	return
L_0a2f:
	// line 525
	// line 573
	// line 525
	// line 573
	return
	// line 513
	// line 573
	return
L_0a89:
	// line 503
	// line 573
	// line 503
	// line 573
	return
	// line 499
	// line 573
	// line 499
	// line 573
	return
	// line 497
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).SetAccountTosState.deferwrap1
// Source: internal/engines/antigravity/store/account_store.go:513 (VA: 0x1405f7bc0, Size: 64 bytes)
func _AccountStore_SetAccountTosState_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 513
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).SetAccountTosState.func1
// Source: internal/engines/antigravity/store/account_store.go:543 (VA: 0x1405f7b60, Size: 96 bytes)
func _AccountStore_SetAccountTosState_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 543
	// line 544
	// line 543
	// line 545
	// line 21
	// line 543
	// line 24
	v1 := arg3.close(arg4, arg5)
	_ = v1
	// line 546
	v2 := os.Remove(arg3, arg4, arg5)
	_ = v2
	// line 548
	return
	// line 543
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).ClearAccountTosState
// Source: internal/engines/antigravity/store/account_store.go:576 (VA: 0x1405f0580, Size: 2528 bytes)
// Recovered signature: func(string) error
func (r *AccountStore) ClearAccountTosState(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 576
	// line 577
	// line 576
	// line 577
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 580
	v2 := SafeAccountPath(r.storeDir, arg1, arg2, arg4, arg5)
	_ = v2
	// line 581
	if arg1 != nil {
		goto L_093e
	}
	// line 580
	// line 585
	v3 := r.Lock(arg1, arg2, arg4, arg5)
	_ = v3
	// line 586
	// line 588
	v4 := os.ReadFile(v2, r, arg2, arg4, arg5)
	_ = v4
	// line 589
	if arg2 == nil {
		goto L_0230
	}
	// line 588
	// line 91
	v5 := os.underlyingErrorIs(arg2, arg4, arg5)
	_ = v5
	// line 590
	if v5 != nil {
		goto L_01f4
	}
	// line 593
	// line 589
	// line 593
	if arg2 == nil {
		goto L_0153
	}
	goto L_0156
L_0153:
L_0156:
	// line 26
	v6 := fmt.errorf("failed to read account file: %w", 31, 1, arg5)
	_ = v6
	if v6 != nil {
		goto L_01c6
	}
	// line 31
	// line 65
	// line 593
L_01c6:
	// line 646
	// line 593
	// line 646
	return
L_01f4:
	// line 591
	// line 646
	// line 591
	// line 646
	return
L_0230:
	// line 588
	// line 596
	v7 := new(struct{})
	_ = v7
	// line 111
	v8 := json.Unmarshal(v7, arg5)
	_ = v8
	// line 597
	if v8 != nil {
		goto L_08df
	}
	// line 601
	// line 602
	// line 646
	// line 602
	// line 646
	return
	// line 605
	// line 606
	// line 607
	// line 606
	// line 607
	// line 606
	// line 607
	// line 609
	v9 := os.CreateTemp(r.storeDir, "acc_tmp_*.json", 14)
	_ = v9
	// line 610
	// line 611
	// line 26
	v10 := fmt.errorf("failed to create temporary file for atomic write: %w", 52, "acc_tmp_*.json", 1)
	_ = v10
	if v10 != nil {
		goto L_03c8
	}
	// line 31
	// line 65
	// line 611
L_03c8:
	// line 646
	// line 611
	// line 646
	return
	// line 609
	// line 63
	// line 613
	// line 615
	// line 616
	// line 623
	// line 125
	// line 126
	// line 127
	// line 624
	// line 170
	// line 171
	// line 625
	var recv11 any
	v11 := recv11.Encode(1)
	_ = v11
	if v11 == nil {
		goto L_05de
	}
	// line 626
	if v11 == nil {
		goto L_0546
	}
L_0546:
	// line 26
	v12 := fmt.errorf("failed to encode account envelope: %w", 37, 1)
	_ = v12
	if v12 != nil {
		goto L_05ae
	}
	// line 31
	// line 65
	// line 626
L_05ae:
	// line 646
	// line 626
	// line 646
	return
L_05de:
	// line 629
	var recv13 any
	v13 := recv13.Sync(16, 1)
	_ = v13
	if v13 == nil {
		goto L_069e
	}
	// line 630
	if v13 == nil {
		goto L_0603
	}
L_0603:
	// line 26
	v14 := fmt.errorf("failed to sync temp file to disk: %w", 36, 1)
	_ = v14
	if v14 != nil {
		goto L_066b
	}
	// line 31
	// line 65
	// line 630
L_066b:
	// line 646
	// line 630
	// line 646
	return
L_069e:
	// line 24
	var recv15 any
	v15 := recv15.close(16, 1)
	_ = v15
	// line 633
	if v15 == nil {
		goto L_075e
	}
	// line 634
	if v15 == nil {
		goto L_06c6
	}
L_06c6:
	// line 26
	v16 := fmt.errorf("failed to close temp file: %w", 29, 16, 1)
	_ = v16
	if v16 != nil {
		goto L_072e
	}
	// line 31
	// line 65
	// line 634
L_072e:
	// line 646
	// line 634
	// line 646
	return
L_075e:
	// line 438
	v17 := os.rename(v2, 1)
	_ = v17
	// line 637
	if v17 == nil {
		goto L_07bb
	}
	// line 638
	v18 := os.Remove(v2, 1)
	_ = v18
	// line 438
	v19 := os.rename(v2, 1)
	_ = v19
	// line 639
	if v19 != nil {
		goto L_07e7
	}
L_07bb:
	// line 644
	// line 645
	// line 646
	// line 645
	// line 646
	return
L_07e7:
	// line 438
	// line 640
	// line 639
	// line 640
	if 16 == nil {
		goto L_083e
	}
	goto L_0841
L_083e:
L_0841:
	// line 26
	v20 := fmt.errorf("failed to rename temp file to target %s: %w", 43, 16, 2)
	_ = v20
	if v20 != nil {
		goto L_08b1
	}
	// line 31
	// line 65
	// line 640
L_08b1:
	// line 646
	// line 640
	// line 646
	return
L_08df:
	// line 598
	// line 646
	// line 598
	// line 646
	return
	// line 586
	// line 646
	return
L_093e:
	// line 582
	// line 646
	// line 582
	// line 646
	return
	// line 578
	// line 646
	// line 578
	// line 646
	return
	// line 576
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).ClearAccountTosState.deferwrap1
// Source: internal/engines/antigravity/store/account_store.go:586 (VA: 0x1405f7c60, Size: 64 bytes)
func _AccountStore_ClearAccountTosState_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 586
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).ClearAccountTosState.func1
// Source: internal/engines/antigravity/store/account_store.go:616 (VA: 0x1405f7c00, Size: 96 bytes)
func _AccountStore_ClearAccountTosState_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 616
	// line 617
	// line 616
	// line 618
	// line 21
	// line 616
	// line 24
	v1 := arg3.close(arg4, arg5)
	_ = v1
	// line 619
	v2 := os.Remove(arg3, arg4, arg5)
	_ = v2
	// line 621
	return
	// line 616
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).GetAccount
// Source: internal/engines/antigravity/store/account_store.go:649 (VA: 0x1405f0f60, Size: 1344 bytes)
// Recovered signature: func(string) (*model.TokenData, error)
func (r *AccountStore) GetAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 649
	// line 650
	// line 649
	// line 650
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 654
	v2 := SafeAccountPath(r.storeDir, arg1, arg2, arg4, arg5)
	_ = v2
	// line 655
	if arg1 != nil {
		goto L_04a2
	}
	// line 659
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00de
	}
	// line 654
	// line 74
	v3 := sync.runtime_SemacquireRWMutexR(v2, arg2, r, arg5)
	_ = v3
	// line 662
	// line 660
L_00de:
	// line 662
	v4 := os.ReadFile(v2, _AccountStore_GetAccount_deferwrap1, arg2, r, arg5)
	_ = v4
	// line 663
	if arg2 == nil {
		goto L_0269
	}
	// line 662
	// line 91
	v5 := os.underlyingErrorIs(arg2, r, arg5)
	_ = v5
	// line 664
	if v5 != nil {
		goto L_021e
	}
	// line 667
	// line 663
	// line 667
	if arg2 == nil {
		goto L_016b
	}
	goto L_016e
L_016b:
L_016e:
	// line 26
	v6 := fmt.errorf("failed to read account file: %w", 31, 1, arg5)
	_ = v6
	if v6 != nil {
		goto L_01e1
	}
	// line 31
	// line 65
	// line 667
L_01e1:
	return
L_021e:
	// line 665
	return
L_0269:
	// line 662
	// line 670
	v7 := new(struct{})
	_ = v7
	// line 111
	v8 := json.Unmarshal(v7, arg5)
	_ = v8
	// line 671
	if v8 != nil {
		goto L_0457
	}
	// line 675
	goto L_0312
	var recv9 any
	v9 := recv9.IsValid(1, v7, arg5)
	_ = v9
	// line 679
L_0312:
	// line 675
	if v9 != nil {
		goto L_040c
	}
	// line 679
	// line 680
	v10 := model.SanitizeCloudCodeProjectID(v7, arg5)
	_ = v10
	// line 682
	// line 683
	v11 := new(bool)
	_ = v11
	// line 684
	// line 687
	return
L_040c:
	// line 676
	return
L_0457:
	// line 672
	return
L_04a2:
	// line 656
	return
	// line 651
	return
	return
	// line 649
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).GetAccount.deferwrap1
// Source: internal/engines/antigravity/store/account_store.go:660 (VA: 0x1405f7ca0, Size: 64 bytes)
func _AccountStore_GetAccount_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 660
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
	// line 660
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).GetAccountEnvelope
// Source: internal/engines/antigravity/store/account_store.go:691 (VA: 0x1405f14a0, Size: 1248 bytes)
// Recovered signature: func(string) (*StoredAccountEnvelope, error)
func (r *AccountStore) GetAccountEnvelope(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 691
	// line 692
	// line 691
	// line 692
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 696
	v2 := SafeAccountPath(r.storeDir, arg1, arg2, arg4, arg5)
	_ = v2
	// line 697
	if arg1 != nil {
		goto L_0433
	}
	// line 701
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00de
	}
	// line 696
	// line 74
	v3 := sync.runtime_SemacquireRWMutexR(v2, arg2, r, arg5)
	_ = v3
	// line 704
	// line 702
L_00de:
	// line 704
	v4 := os.ReadFile(v2, _AccountStore_GetAccountEnvelope_deferwrap1, arg2, r, arg5)
	_ = v4
	// line 705
	if arg2 == nil {
		goto L_0269
	}
	// line 704
	// line 91
	v5 := os.underlyingErrorIs(arg2, r, arg5)
	_ = v5
	// line 706
	if v5 != nil {
		goto L_021e
	}
	// line 709
	// line 705
	// line 709
	if arg2 == nil {
		goto L_016b
	}
	goto L_016e
L_016b:
L_016e:
	// line 26
	v6 := fmt.errorf("failed to read account file: %w", 31, 1, arg5)
	_ = v6
	if v6 != nil {
		goto L_01e1
	}
	// line 31
	// line 65
	// line 709
L_01e1:
	return
L_021e:
	// line 707
	return
L_0269:
	// line 704
	// line 712
	v7 := new(struct{})
	_ = v7
	// line 111
	v8 := json.Unmarshal(v7, arg5)
	_ = v8
	// line 713
	if v8 != nil {
		goto L_03e8
	}
	// line 717
	// line 718
	// line 719
	v9 := model.SanitizeCloudCodeProjectID(v7, arg5)
	_ = v9
	// line 721
	// line 722
	v10 := new(bool)
	_ = v10
	// line 723
	// line 727
	return
L_03e8:
	// line 714
	return
L_0433:
	// line 698
	return
	// line 693
	return
	return
	// line 691
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).GetAccountEnvelope.deferwrap1
// Source: internal/engines/antigravity/store/account_store.go:702 (VA: 0x1405f7ce0, Size: 64 bytes)
func _AccountStore_GetAccountEnvelope_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 702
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
	// line 702
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).HasAccount
// Source: internal/engines/antigravity/store/account_store.go:731 (VA: 0x1405f1980, Size: 96 bytes)
// Recovered signature: func(string) bool
func (r *AccountStore) HasAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 731
	// line 732
	v1 := r.GetAccount(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 733
	goto L_0030
	if 0 != nil {
		goto L_002b
	}
	goto L_0030
L_002b:
	v2 := arg2.IsValid(arg3, arg4, arg5)
	_ = v2
L_0030:
	return
	// line 731
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).FindEmailByToken
// Source: internal/engines/antigravity/store/account_store.go:740 (VA: 0x1405f19e0, Size: 1792 bytes)
// Recovered signature: func(string, string) string
func (r *AccountStore) FindEmailByToken(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 740
	// line 741
	if r == nil {
		goto L_0201
	}
	// line 744
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 745
	v2 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v2
	// line 746
	// line 747
	return
	// line 745
	// line 750
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00f9
	}
	// line 74
	v3 := sync.runtime_SemacquireRWMutexR(arg3, r, arg5)
	_ = v3
	// line 751
L_00f9:
	// line 753
	v4 := os.ReadDir(r.storeDir, _AccountStore_FindEmailByToken_deferwrap1, arg3, r, arg5)
	_ = v4
	// line 754
	if arg3 != nil {
		goto L_01cc
	}
	// line 753
	// line 758
L_016e:
	if arg3 != nil {
		goto L_016e
	}
	// line 759
	goto L_022e
L_01cc:
	// line 755
	return
L_0201:
	// line 742
	return
L_0217:
	// line 759
L_022e:
	// line 760
	// line 746
	// line 783
	// line 761
	goto L_0217
	// line 763
	// line 21
	if 0 < 5 {
		goto L_02ae
	}
	goto L_02b0
L_02ae:
L_02b0:
	// line 507
	// line 764
	// line 502
	// line 17
	if 0 < 8 {
		goto L_02cf
	}
	goto L_02d8
L_02cf:
	goto L_02d8
L_02d8:
	// line 764
	goto L_0300
	// line 507
	// line 21
	if 0 < 4 {
		goto L_02fb
	}
	goto L_0300
L_02fb:
L_0300:
	// line 764
	// line 746
	// line 783
	// line 765
	goto L_0217
	// line 767
	// line 131
	v5 := filepath.join(_AccountStore_FindEmailByToken_deferwrap1, 2, r.storeDir)
	_ = v5
	// line 767
	v6 := os.ReadFile(v5, 2, r.storeDir)
	_ = v6
	// line 768
	if r.storeDir == nil {
		goto L_037e
	}
	// line 746
	// line 783
	// line 769
	goto L_0217
L_037e:
	// line 767
	// line 771
	v7 := new(struct{})
	_ = v7
	// line 111
	v8 := json.Unmarshal(v6, 2, v7)
	_ = v8
	// line 772
	if v8 == nil {
		goto L_0408
	}
	// line 746
	// line 783
	// line 773
	goto L_0217
L_0408:
	// line 775
	v9 := strings.TrimSpace(v7)
	_ = v9
	v10 := strings.ToLower(v9, v7)
	_ = v10
	// line 776
	// line 780
	// line 776
	goto L_0480
	goto L_0480
	var recv11 any
	v11 := recv11.IsValid(1, v7)
	_ = v11
	// line 781
	// line 780
	// line 776
	// line 781
L_0480:
	// line 776
	if v11 == nil {
		goto L_0493
	}
	// line 746
	// line 783
	// line 777
	goto L_0217
L_0493:
	// line 746
	// line 779
	// line 783
	if 0 == nil {
		goto L_0217
	}
	// line 784
	v12 := strings.TrimSpace(v7)
	_ = v12
	if v12 != nil {
		goto L_04e2
	}
	// line 783
	// line 784
	goto L_050c
L_04e2:
	// line 785
	// line 783
L_050c:
	// line 746
	// line 783
	goto L_0217
	// line 780
	v13 := strings.TrimSpace(v7)
	_ = v13
	if v13 != nil {
		goto L_0550
	}
	// line 746
	// line 780
	goto L_0578
L_0550:
	// line 781
	// line 746
L_0578:
	// line 783
	goto L_0217
	// line 790
	// line 793
	// line 794
	return
	// line 796
	return
	// line 791
	return
	return
	// line 740
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).FindEmailByToken.deferwrap1
// Source: internal/engines/antigravity/store/account_store.go:751 (VA: 0x1405f7d20, Size: 64 bytes)
func _AccountStore_FindEmailByToken_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 751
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
	// line 751
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).DeleteAccount
// Source: internal/engines/antigravity/store/account_store.go:800 (VA: 0x1405f20e0, Size: 736 bytes)
// Recovered signature: func(string) error
func (r *AccountStore) DeleteAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 800
	// line 801
	// line 800
	// line 801
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 805
	v2 := SafeAccountPath(r.storeDir, arg1, arg2, arg4, arg5)
	_ = v2
	// line 806
	if arg1 != nil {
		goto L_0246
	}
	// line 805
	// line 810
	v3 := r.Lock(arg1, arg2, arg4, arg5)
	_ = v3
	// line 811
	// line 813
	v4 := os.Remove(v2, r, arg2, arg4, arg5)
	_ = v4
	if v4 == nil {
		goto L_021b
	}
	// line 91
	v5 := os.underlyingErrorIs(v4, arg4, arg5)
	_ = v5
	// line 814
	if v5 != nil {
		goto L_01f0
	}
	// line 817
	// line 813
	// line 817
	if v4 == nil {
		goto L_0155
	}
	goto L_0158
L_0155:
L_0158:
	// line 26
	v6 := fmt.errorf("failed to delete account file %s: %w", 36, v4, 2, arg5)
	_ = v6
	if v6 != nil {
		goto L_01c1
	}
	// line 31
	// line 65
	// line 817
L_01c1:
	return
L_01f0:
	// line 815
	return
L_021b:
	// line 820
	return
L_0246:
	// line 807
	return
	// line 802
	return
	return
	// line 800
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).DeleteAccount.deferwrap1
// Source: internal/engines/antigravity/store/account_store.go:811 (VA: 0x1405f7d60, Size: 64 bytes)
func _AccountStore_DeleteAccount_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 811
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).ListAccounts
// Source: internal/engines/antigravity/store/account_store.go:824 (VA: 0x1405f23c0, Size: 64 bytes)
// Recovered signature: func() ([]string, error)
func (r *AccountStore) ListAccounts(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 824
	// line 825
	v1 := r.listAccounts(arg2, arg3, arg4, arg5)
	_ = v1
	// line 826
	return
	// line 824
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).ListAccountsWithErrors
// Source: internal/engines/antigravity/store/account_store.go:830 (VA: 0x1405f2400, Size: 64 bytes)
// Recovered signature: func() ([]string, error)
func (r *AccountStore) ListAccountsWithErrors(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 830
	v1 := r.listAccounts(1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).listAccounts
// Source: internal/engines/antigravity/store/account_store.go:832 (VA: 0x1405f2440, Size: 3136 bytes)
func (r *AccountStore) listAccounts(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 832
	// line 72
	// line 832
	// line 833
	// line 94
	// line 72
	if 1 >= nil {
		goto L_007e
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 834
L_007e:
	// line 836
	v2 := os.ReadDir(r.storeDir, arg3, arg4, arg5)
	_ = v2
	// line 837
	if arg3 != nil {
		goto L_016a
	}
	// line 836
	// line 844
L_00fc:
	if arg3 != nil {
		goto L_00fc
	}
	// line 846
	goto L_031b
L_016a:
	// line 836
	// line 91
	v3 := os.underlyingErrorIs(arg5)
	_ = v3
	// line 838
	if v3 != nil {
		goto L_028f
	}
	// line 841
	// line 837
	// line 841
	if 0 == nil {
		goto L_01b4
	}
	goto L_01b7
L_01b4:
L_01b7:
	// line 26
	v4 := fmt.errorf("failed to read store directory: %w", 34, 1, arg5)
	_ = v4
	if v4 != nil {
		goto L_0227
	}
	// line 31
	// line 65
	// line 841
L_0227:
	return
L_028f:
	// line 839
	return
L_02f3:
	// line 846
L_031b:
	// line 847
	// line 846
	// line 848
	goto L_02f3
	// line 850
	// line 21
	goto L_03ca
L_03ca:
	// line 507
	// line 851
	if 0 == nil {
		goto L_03eb
	}
	// line 502
	// line 17
	goto L_03f0
	goto L_03f0
L_03eb:
L_03f0:
	// line 851
	if 1 == nil {
		goto L_03fb
	}
	goto L_0417
L_03fb:
	// line 507
	// line 21
	goto L_0417
L_0417:
	// line 851
	if 0 == nil {
		goto L_0437
	}
	// line 846
	// line 852
	goto L_02f3
L_0437:
	// line 855
	// line 131
	v5 := filepath.join(_AccountStore_listAccounts_deferwrap1, 2, r.storeDir, arg5)
	_ = v5
	// line 856
	v6 := os.ReadFile(v5, 2, r.storeDir, arg5)
	_ = v6
	// line 857
	if r.storeDir == nil {
		goto L_0565
	}
	// line 858
	// line 859
	// line 858
	goto L_0530
	// line 856
	// line 858
	if _AccountStore_listAccounts_deferwrap1 > 2 {
		goto L_04f9
	}
	// line 846
	// line 858
	if 0 != nil {
		goto L_04f9
	}
	if _AccountStore_listAccounts_deferwrap1 != nil {
		goto L_04f9
	}
	goto L_0530
L_04f9:
	// line 859
L_0530:
	// line 858
	// line 859
	goto L_02f3
L_0565:
	// line 856
	// line 862
	v7 := new(struct{})
	_ = v7
	// line 111
	v8 := json.Unmarshal(_AccountStore_listAccounts_deferwrap1, 2, v7, arg5)
	_ = v8
	// line 863
	if v8 == nil {
		goto L_0671
	}
	// line 864
	// line 865
	// line 864
	goto L_0628
L_0628:
	// line 846
	// line 865
	goto L_02f3
L_0671:
	// line 868
	goto L_06a0
	v9 := _AccountStore_listAccounts_deferwrap1.IsValid(arg5)
	_ = v9
	// line 869
	// line 868
	goto L_06a0
L_06a0:
	if 0 != nil {
		goto L_0716
	}
	// line 871
	goto L_06db
L_06db:
	goto L_0754
L_0716:
	// line 869
	v10 := strings.ToLower(arg5)
	_ = v10
L_0754:
	// line 846
	goto L_02f3
	// line 875
	// line 876
	goto L_0805
L_07da:
	// line 877
	// line 876
L_0805:
	// line 877
	// line 876
	// line 877
	// line 876
	// line 877
	// line 876
	// line 877
	goto L_07da
	// line 876
	// line 879
	// line 876
	// line 879
	v11 := sort.Strings()
	_ = v11
	// line 72
	// line 881
	if arg1 == nil {
		goto L_091d
	}
	// line 882
	if arg5 < nil {
		goto L_08ff
	}
	goto L_0910
L_08ff:
L_0910:
	// line 22
	// line 882
	// line 22
	goto L_09af
L_091d:
	// line 884
	return
	// line 22
	// line 23
	// line 22
L_09af:
	// line 27
	if 16 == nil {
		goto L_0a52
	}
	// line 882
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_0a32
L_0a32:
	// line 30
	// line 31
	// line 33
	goto L_0ae0
L_0a52:
L_0a56:
	// line 882
	return
L_0ad6:
	// line 33
L_0ae0:
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_0ad6
	// line 882
	goto L_0a56
	return
	// line 832
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*AccountStore).listAccounts.deferwrap1
// Source: internal/engines/antigravity/store/account_store.go:834 (VA: 0x1405f7da0, Size: 64 bytes)
func _AccountStore_listAccounts_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 834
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
	// line 834
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.ValidateLegacyAccountFile
// Source: internal/engines/antigravity/store/account_store.go:891 (VA: 0x1405f3080, Size: 1792 bytes)
func ValidateLegacyAccountFile(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 891
	// line 896
	// line 892
	// line 56
	v1 := filepath.Clean(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 893
	// line 56
	v2 := filepath.Clean(arg2, arg3, arg4, arg5)
	_ = v2
	// line 895
	v3 := filepath.Rel(v1, v2, arg4, arg5)
	_ = v3
	// line 896
	if v2 == nil {
		goto L_010a
	}
	// line 897
	if v2 == nil {
		goto L_0098
	}
L_0098:
	// line 26
	v4 := fmt.errorf("failed to evaluate relative path: %w", 36, 1, arg5)
	_ = v4
	if v4 != nil {
		goto L_0101
	}
	// line 31
	// line 65
	// line 897
L_0101:
	return
L_010a:
	// line 899
	if 16 != 1 {
		goto L_0115
	}
L_0115:
	if 16 != 2 {
		goto L_0129
	}
	goto L_0149
L_0129:
	// line 502
	// line 17
	if 16 < 3 {
		goto L_0147
	}
	goto L_0149
L_0147:
L_0149:
	// line 899
	if 0 == nil {
		goto L_01ea
	}
	// line 900
	// line 26
	v5 := fmt.errorf("path escapes root store directory: %s", 37, 1, arg5)
	_ = v5
	if v5 != nil {
		goto L_01e1
	}
	// line 31
	// line 65
	// line 900
L_01e1:
	return
L_01ea:
	// line 471
	v6 := filepath.Dir(16, 1, arg5)
	_ = v6
	// line 902
	// line 903
	// line 26
	v7 := fmt.errorf("file is not directly within root store directory: %s", 52, 1, arg5)
	_ = v7
	if v7 != nil {
		goto L_028b
	}
	// line 31
	// line 65
	// line 903
L_028b:
	return
	// line 906
	v8 := os.Lstat(v2, 1, arg5)
	_ = v8
	// line 907
	if 1 == nil {
		goto L_032e
	}
	// line 908
	if 1 == nil {
		goto L_02bd
	}
L_02bd:
	// line 26
	v9 := fmt.errorf("failed to lstat file: %w", 24, 1, arg5)
	_ = v9
	if v9 != nil {
		goto L_0325
	}
	// line 31
	// line 65
	// line 908
L_0325:
	return
L_032e:
	// line 906
	// line 910
	var recv10 any
	v10 := recv10.IsRegular(16, 1, arg5)
	_ = v10
	if v10 == nil {
		goto L_062f
	}
	// line 914
	v11 := os.ReadFile(v2, 1, arg5)
	_ = v11
	// line 915
	if 1 == nil {
		goto L_03ea
	}
	// line 916
	if 1 == nil {
		goto L_0378
	}
L_0378:
	// line 26
	v12 := fmt.errorf("failed to read file: %w", 23, 1, arg5)
	_ = v12
	if v12 != nil {
		goto L_03e1
	}
	// line 31
	// line 65
	// line 916
L_03e1:
	return
L_03ea:
	// line 914
	// line 919
	v13 := new(struct{})
	_ = v13
	// line 111
	v14 := json.Unmarshal(16, 1, v13, arg5)
	_ = v14
	// line 920
	if v14 == nil {
		goto L_04ee
	}
	// line 921
	if v14 == nil {
		goto L_047d
	}
L_047d:
	// line 26
	v15 := fmt.errorf("corrupt or invalid json: %w", 27, 1, arg5)
	_ = v15
	if v15 != nil {
		goto L_04e5
	}
	// line 31
	// line 65
	// line 921
L_04e5:
	return
L_04ee:
	// line 924
	v16 := strings.TrimSpace(v13, 1, arg5)
	_ = v16
	// line 928
	v17 := v13.IsValid(1, arg5)
	_ = v17
	if v17 != nil {
		goto L_05ca
	}
	// line 929
	// line 26
	v18 := fmt.errorf("token_data is nil or invalid for %s", 35, 1, arg5)
	_ = v18
	if v18 != nil {
		goto L_05c1
	}
	// line 31
	// line 65
	// line 929
L_05c1:
	return
L_05ca:
	// line 932
	return
	// line 26
	v19 := fmt.errorf("empty email in envelope", 23, arg5)
	_ = v19
	if v19 != nil {
		goto L_0626
	}
	// line 31
	// line 65
	// line 925
L_0626:
	return
L_062f:
	// line 911
	var recv20 any
	v20 := recv20.String(16, arg5)
	_ = v20
	// line 26
	v21 := fmt.errorf("file is not a regular file (mode: %s)", 37, 1, arg5)
	_ = v21
	if v21 != nil {
		goto L_06c2
	}
	// line 31
	// line 65
	// line 911
L_06c2:
	return
	// line 891
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.MigrateLegacyRootStore
// Source: internal/engines/antigravity/store/account_store.go:938 (VA: 0x1405f3780, Size: 2976 bytes)
func MigrateLegacyRootStore(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 938
	// line 939
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 26
	v2 := fmt.errorf("legacy store root is not resolved", 33, arg5)
	_ = v2
	if v2 != nil {
		goto L_0086
	}
	// line 31
	// line 65
	// line 940
L_0086:
	return
	// line 943
	v3 := credentialio.CheckPath(arg0, arg1, 1, arg5)
	_ = v3
	if v3 != nil {
		goto L_0381
	}
	// line 946
	// line 131
	v4 := filepath.join(v3, 2, arg5)
	_ = v4
	// line 947
	// line 131
	v5 := filepath.join(v4, 2, arg5)
	_ = v5
	// line 949
	v6 := credentialio.CheckPath(v4, 2, arg5)
	_ = v6
	if v6 != nil {
		goto L_0378
	}
	// line 952
	v7 := credentialio.CheckPath(v5, 2, arg5)
	_ = v7
	if v7 != nil {
		goto L_036f
	}
	// line 955
	v8 := os.MkdirAll(v4, 493, arg5)
	_ = v8
	if v8 == nil {
		goto L_024e
	}
	// line 956
	if v8 == nil {
		goto L_01dd
	}
L_01dd:
	// line 26
	v9 := fmt.errorf("failed to create antigravity store dir: %w", 42, 493, 1, arg5)
	_ = v9
	if v9 != nil {
		goto L_0245
	}
	// line 31
	// line 65
	// line 956
L_0245:
	return
L_024e:
	// line 958
	v10 := os.MkdirAll(v5, 493, 1, arg5)
	_ = v10
	if v10 == nil {
		goto L_02ee
	}
	// line 959
	if v10 == nil {
		goto L_027d
	}
L_027d:
	// line 26
	v11 := fmt.errorf("failed to create codex store dir: %w", 36, 493, 1, arg5)
	_ = v11
	if v11 != nil {
		goto L_02e5
	}
	// line 31
	// line 65
	// line 959
L_02e5:
	return
L_02ee:
	// line 962
	v12 := os.ReadDir(arg0, arg1, 1, arg5)
	_ = v12
	// line 963
	if 1 != nil {
		goto L_0317
	}
	// line 976
	goto L_03af
L_0317:
	// line 962
	// line 91
	v13 := os.underlyingErrorIs(arg5)
	_ = v13
	// line 964
	if v13 == nil {
		goto L_0356
	}
	// line 965
	return
L_0356:
	// line 967
	return
L_036f:
	// line 953
	return
L_0378:
	// line 950
	return
L_0381:
	// line 944
	return
L_038a:
	// line 976
L_03af:
	// line 977
	// line 976
	// line 978
	goto L_038a
	// line 980
	// line 981
	v14 := strings.ToLower()
	_ = v14
	// line 17
	goto L_0460
L_0460:
	// line 502
	// line 982
	if 0 == nil {
		goto L_046b
	}
	goto L_0484
L_046b:
	// line 507
	// line 21
	goto L_0484
L_0484:
	// line 982
	if 0 == nil {
		goto L_04a5
	}
	// line 976
	// line 983
	goto L_038a
L_04a5:
	// line 21
	if 0 < 5 {
		goto L_04cd
	}
	goto L_04cf
L_04cd:
L_04cf:
	// line 507
	// line 985
	if 0 != nil {
		goto L_04ef
	}
	goto L_038a
L_04ef:
	// line 986
	// line 131
	v15 := filepath.join(2, 474316237358)
	_ = v15
	// line 987
	// line 131
	v16 := filepath.join(v15, 2, 474316237358)
	_ = v16
	// line 989
	v17 := ValidateLegacyAccountFile(arg0, arg1, v15, 474316237358)
	_ = v17
	if v17 != nil {
		goto L_086c
	}
	// line 992
	v18 := os.Stat(v16, v15, 474316237358)
	_ = v18
	if v15 == nil {
		goto L_07d9
	}
	// line 91
	v19 := os.underlyingErrorIs(v15)
	_ = v19
	// line 994
	if v19 == nil {
		goto L_0715
	}
	// line 997
	goto L_06a3
	if 0 > 1 {
		goto L_0682
	}
	// line 976
	// line 997
	if 0 != nil {
		goto L_0682
	}
	goto L_06a3
L_0682:
L_06a3:
	goto L_0707
L_0707:
	goto L_038a
L_0715:
	// line 995
	// line 992
	// line 995
	if v15 == nil {
		goto L_0760
	}
L_0760:
	// line 26
	v20 := fmt.errorf("migration stat %s: %w", 21, 2)
	_ = v20
	if v20 != nil {
		goto L_07d0
	}
	// line 31
	// line 65
	// line 995
L_07d0:
	return
L_07d9:
	// line 993
	// line 26
	v21 := fmt.errorf("migration destination already exists: %s", 40, 1)
	_ = v21
	if v21 != nil {
		goto L_0863
	}
	// line 31
	// line 65
	// line 993
L_0863:
	return
L_086c:
	// line 989
	// line 990
	// line 989
	// line 990
	if 16 == nil {
		goto L_08cb
	}
	goto L_08ce
L_08cb:
L_08ce:
	// line 26
	v22 := fmt.errorf("migration preflight %s: %w", 26, 16, 2)
	_ = v22
	if v22 != nil {
		goto L_0941
	}
	// line 31
	// line 65
	// line 990
L_0941:
	return
	// line 1002
	if 16 >= 2 {
		goto L_0993
	}
	goto L_0993
L_097c:
L_0993:
	// line 1003
	v23 := credentialio.CheckPath(2)
	_ = v23
	if v23 != nil {
		goto L_0b5c
	}
	// line 1006
	v24 := credentialio.CheckPath(2)
	_ = v24
	if v24 != nil {
		goto L_0b53
	}
	// line 1009
	v25 := os.Stat(2)
	_ = v25
	// line 91
	v26 := os.underlyingErrorIs(2)
	_ = v26
	// line 1009
	if v26 == nil {
		goto L_0afb
	}
	// line 438
	v27 := os.rename()
	_ = v27
	// line 1012
	if v27 == nil {
		goto L_097c
	}
	// line 1013
	if v27 == nil {
		goto L_0a8a
	}
L_0a8a:
	// line 26
	v28 := fmt.errorf("partial migration; retry required: %w", 37, 1)
	_ = v28
	if v28 != nil {
		goto L_0af2
	}
	// line 31
	// line 65
	// line 1013
L_0af2:
	return
L_0afb:
	// line 26
	v29 := fmt.errorf("migration destination changed", 29)
	_ = v29
	if v29 != nil {
		goto L_0b4a
	}
	// line 31
	// line 65
	// line 1010
L_0b4a:
	return
L_0b53:
	// line 1007
	return
L_0b5c:
	// line 1004
	return
	// line 1017
	return
	// line 938
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.MigrateLegacyDiscoveredStore
// Source: internal/engines/antigravity/store/account_store.go:1025 (VA: 0x1405f4320, Size: 2016 bytes)
func MigrateLegacyDiscoveredStore(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1025
	// line 1026
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1030
	// line 471
	v2 := filepath.Dir(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1031
	// line 131
	v3 := filepath.join(v2, 2, arg3, arg4, arg5)
	_ = v3
	// line 1032
	// line 131
	v4 := filepath.join(v3, 3, arg3, arg4, arg5)
	_ = v4
	// line 1034
	v5 := os.Stat(v3, 3, arg3, arg4, arg5)
	_ = v5
	// line 91
	v6 := os.underlyingErrorIs(3, arg3, arg5)
	_ = v6
	// line 1035
	if v6 != nil {
		goto L_02ff
	}
	// line 1038
	if 3 != nil {
		goto L_02ee
	}
	// line 1041
	// line 1045
	v7 := os.MkdirAll(v4, 493, arg5)
	_ = v7
	if v7 == nil {
		goto L_0241
	}
	// line 1046
	if v7 == nil {
		goto L_01cb
	}
L_01cb:
	// line 26
	v8 := fmt.errorf("failed creating target discovered accounts dir: %w", 50, 493, 1, arg5)
	_ = v8
	if v8 != nil {
		goto L_0238
	}
	// line 31
	// line 65
	// line 1046
L_0238:
	return
L_0241:
	// line 1049
	v9 := os.ReadDir(v3, 1, arg5)
	_ = v9
	// line 1050
	if 1 != nil {
		goto L_025d
	}
	// line 1054
	goto L_0330
L_025d:
	// line 1051
	if 1 == nil {
		goto L_026c
	}
L_026c:
	// line 26
	v10 := fmt.errorf("failed reading legacy discovered dir: %w", 40, 1, arg5)
	_ = v10
	if v10 != nil {
		goto L_02d8
	}
	// line 31
	// line 65
	// line 1051
L_02d8:
	return
	// line 1042
	return
L_02ee:
	// line 1039
	return
L_02ff:
	// line 1036
	return
	// line 1027
	return
L_0319:
	// line 1054
L_0330:
	// line 1055
	// line 1058
	// line 1059
	v11 := strings.ToLower(1, arg5)
	_ = v11
	// line 17
	goto L_03cb
	// line 1059
	// line 17
	// line 21
	// line 502
	// line 21
L_03cb:
	// line 502
	// line 1060
	if v11 == nil {
		goto L_03d6
	}
	goto L_03ee
L_03d6:
	// line 507
	// line 21
	goto L_03ee
L_03ee:
	// line 1060
	if 0 != nil {
		goto L_0319
	}
	// line 21
	goto L_0420
L_0420:
	// line 507
	// line 1063
	if 0 == nil {
		goto L_0319
	}
	// line 1067
	// line 131
	v12 := filepath.join(v11, 2, 1, 474316237358, arg5)
	_ = v12
	// line 1068
	// line 131
	v13 := filepath.join(v12, 2, 1, 474316237358, arg5)
	_ = v13
	// line 1070
	v14 := os.ReadFile(v12, 2, 1, 474316237358, arg5)
	_ = v14
	// line 1071
	if 1 != nil {
		goto L_0319
	}
	// line 1070
	// line 1074
	// line 111
	v15 := json.Unmarshal(v14, 2, 32, arg5)
	_ = v15
	// line 1075
	if v15 != nil {
		goto L_0319
	}
	// line 1080
	v16 := os.ReadFile(v13, 2, 32, arg5)
	_ = v16
	// line 1081
	// line 111
	v17 := json.Unmarshal(v16, 2, 32, arg5)
	_ = v17
	// line 1082
	if v17 != nil {
		goto L_06d0
	}
	// line 1083
	// line 1084
	goto L_0662
	// line 1086
L_0662:
	// line 1087
	// line 1089
	v18 := json_encoding.MarshalIndent("  ", 2)
	_ = v18
	// line 1090
	if 0 != nil {
		goto L_06d0
	}
	// line 1091
	v19 := os.WriteFile(v13, v18, 420)
	_ = v19
	if v19 == nil {
		goto L_074a
	}
L_06d0:
	// line 438
	v20 := os.rename(v12, v13, 420)
	_ = v20
	// line 1100
	if v20 == nil {
		goto L_0319
	}
	// line 1102
	v21 := os.WriteFile(v13, v14, 2, 420)
	_ = v21
	if v21 != nil {
		goto L_0319
	}
	// line 1103
	v22 := os.Remove(v12, v14, 2, 420)
	_ = v22
	goto L_0319
L_074a:
	// line 1092
	v23 := os.Remove(v12, v14, 2, 420)
	_ = v23
	// line 1093
	goto L_0319
	// line 1109
	v24 := os.ReadDir(v3, v14, 2, 420)
	_ = v24
	// line 1110
	// line 1111
	v25 := os.Remove(v3, v14, 2, 420)
	_ = v25
	// line 1114
	return
	// line 1025
	goto L_0000
	return
}
