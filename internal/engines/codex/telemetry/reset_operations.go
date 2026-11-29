// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/telemetry/reset_operations.go).
package telemetry

import (
	"as-auto-switcher/internal/engines/codex/model"
	"crypto/sha256"
	json "encoding/json/v2"
	"errors"
	"github.com/google/uuid"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ResetService size=120 bytes
type ResetService struct {
	client        AccountQuotaClient // +0x0
	store         store.AccountStore // +0x10
	cache         *QuotaCache        // +0x20
	dir           string             // +0x28
	accounts      sync.Map           // +0x38
	now           func() time.Time   // +0x68
	CooldownUntil func() time.Time   // +0x70
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).account
// Source: internal/engines/codex/telemetry/reset_operations.go:67 (VA: 0x1409fa7a0, Size: 256 bytes)
func (r *ResetService) account(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 67
	// line 69
	// line 68
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 65
	// line 69
	if r != nil {
		goto L_00ae
	}
	return
L_00ae:
	// line 67
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).cooldown
// Source: internal/engines/codex/telemetry/reset_operations.go:71 (VA: 0x1409fa8a0, Size: 256 bytes)
func (r *ResetService) cooldown(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 71
	// line 73
	// line 72
	// line 73
	v1 := errors.As(arg2, arg3, 8, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_00c7
	}
	var recv2 any
	v2 := recv2.After()
	_ = v2
	if v2 == nil {
		goto L_00c7
	}
	// line 74
L_00c7:
	// line 76
	return
	// line 71
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).syncCooldown
// Source: internal/engines/codex/telemetry/reset_operations.go:77 (VA: 0x1409fa9a0, Size: 192 bytes)
func (r *ResetService) syncCooldown(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	// line 78
	if r.CooldownUntil == nil {
		goto L_0097
	}
	// line 79
	v1 := arg1.After(arg2)
	_ = v1
	if v1 == nil {
		goto L_0097
	}
	// line 80
	goto L_0093
L_0093:
L_0097:
	// line 83
	return
	// line 77
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).identityMatches
// Source: internal/engines/codex/telemetry/reset_operations.go:84 (VA: 0x1409faa60, Size: 320 bytes)
func (r *ResetService) identityMatches(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 84
	// line 86
	// line 85
	// line 86
	if arg1 != nil {
		goto L_006a
	}
	// line 85
	// line 86
	v1 := strings.EqualFold("off", 3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_0072
	}
L_006a:
	// line 87
	return
L_0072:
	// line 89
	var recv2 any
	v2 := recv2.GetTokens("off", 3, arg4, arg5)
	_ = v2
	// line 90
	goto L_00e5
	if arg4 == nil {
		goto L_009b
	}
	goto L_00a9
L_009b:
L_00a9:
	goto L_00e5
	v3 := model.CredentialGeneration(3, arg4, arg5)
	_ = v3
	goto L_00e5
L_00e5:
	return
	// line 84
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).FetchQuota
// Source: internal/engines/codex/telemetry/reset_operations.go:93 (VA: 0x1409faba0, Size: 384 bytes)
// Recovered signature: func(context.Context, string) (*CodexQuotaData, error)
func (r *ResetService) FetchQuota(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 93
	// line 63
	// line 93
	// line 94
	v1 := r.account(arg3, arg4, arg5)
	_ = v1
	// line 46
	// line 94
	// line 95
	// line 63
	if 1 != nil {
		goto L_008d
	}
	// line 94
	// line 70
	// line 96
L_008d:
	// line 97
	v2 := r.fetch(arg1, arg2, arg3, arg4, v1)
	_ = v2
	return
	return
	// line 93
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).FetchQuota.deferwrap1
// Source: internal/engines/codex/telemetry/reset_operations.go:96 (VA: 0x140a004e0, Size: 64 bytes)
func _ResetService_FetchQuota_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 96
	// line 65
	// line 194
	// line 195
	// line 198
	// line 96
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).RefreshCredits
// Source: internal/engines/codex/telemetry/reset_operations.go:102 (VA: 0x1409fad20, Size: 992 bytes)
// Recovered signature: func(context.Context, string) bool
func (r *ResetService) RefreshCredits(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 102
	// line 105
	// line 102
	// line 103
	v1 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 104
	// line 103
	// line 104
	// line 103
	// line 104
	v3 := r.cache.ReadEpoch(v2, arg3, arg5)
	_ = v3
	// line 105
	// line 104
	// line 108
	v4 := r.account(v2, arg3, arg5)
	_ = v4
	// line 109
	// line 78
	// line 55
	goto L_00e0
	// line 85
	// line 108
	// line 85
	// line 112
	// line 55
	goto L_00e0
	// line 112
L_00e0:
	// line 109
	if 0 == nil {
		goto L_0361
	}
	// line 108
	// line 112
	// line 113
	v5 := r.syncCooldown(v4, _ResetService_RefreshCredits_deferwrap1, arg3, arg5)
	_ = v5
	// line 114
	v6 := v5.Before()
	_ = v6
	if v6 != nil {
		goto L_033c
	}
	// line 117
	v7 := r.cache.Get(v2)
	_ = v7
	goto L_01e1
	var recv8 any
	v8 := recv8.Sub()
	_ = v8
	goto L_01e1
	goto L_01e1
	goto L_01e1
L_01e1:
	if 0 != nil {
		goto L_0317
	}
	// line 120
	// line 121
	v9 := r.cooldown(v4, arg1, arg2)
	_ = v9
	// line 122
	goto L_0280
	v10 := r.identityMatches(v2)
	_ = v10
	// line 128
L_0280:
	// line 122
	if v10 != nil {
		goto L_02f2
	}
	// line 125
	if arg1 != nil {
		goto L_02aa
	}
	// line 126
	v11 := r.reconcileRecord(v2)
	_ = v11
	// line 128
L_02aa:
	v12 := r.cache.MergeResetCredits(v2, v3)
	_ = v12
	return
L_02f2:
	// line 123
	return
L_0317:
	// line 118
	return
L_033c:
	// line 115
	return
L_0361:
	// line 110
	return
	// line 106
	return
	return
	// line 102
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).RefreshCredits.deferwrap1
// Source: internal/engines/codex/telemetry/reset_operations.go:112 (VA: 0x140a00520, Size: 64 bytes)
func _ResetService_RefreshCredits_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 112
	// line 65
	// line 194
	// line 195
	// line 198
	// line 112
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).fetch
// Source: internal/engines/codex/telemetry/reset_operations.go:130 (VA: 0x1409fb100, Size: 1856 bytes)
func (r *ResetService) fetch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 130
	// line 132
	// line 131
	v1 := r.syncCooldown(arg5, arg2, arg3, arg4)
	_ = v1
	// line 132
	v2 := v1.Before()
	_ = v2
	if v2 == nil {
		goto L_01f8
	}
	// line 133
	// line 69
	v3 := new(struct{})
	_ = v3
	goto L_00dc
L_00dc:
	// line 70
	goto L_0176
L_0176:
	// line 69
	// line 70
	// line 133
	return
L_01f8:
	// line 135
	// line 136
	v4 := r.cooldown(arg5, arg1, arg2, arg4)
	_ = v4
	// line 137
	// line 140
	// line 137
	goto L_0374
	// line 138
	// line 69
	v5 := new(struct{})
	_ = v5
	goto L_02d0
L_02d0:
	// line 70
	goto L_036d
L_036d:
L_0374:
	// line 140
	v6 := arg3.Before(arg4)
	_ = v6
	if v6 != nil {
		goto L_06de
	}
	// line 143
	goto L_03e6
L_03e6:
	goto L_0420
	goto L_0420
L_0420:
	goto L_0471
L_0471:
	goto L_04b1
	// line 144
L_04b1:
	// line 143
	// line 144
	return
	// line 146
	// line 147
	v7 := r.cooldown(arg5, arg1, arg2, arg4)
	_ = v7
	// line 148
	// line 149
	goto L_056d
	// line 153
	// line 149
	// line 160
L_056d:
	// line 149
	// line 150
	v8 := new(struct{})
	_ = v8
	// line 153
	// line 160
	// line 153
	v9 := r.identityMatches(arg3, arg4)
	_ = v9
	if v9 == nil {
		goto L_06a2
	}
	// line 154
	// line 155
	// line 154
	goto L_0627
	goto L_0623
	// line 155
L_0623:
	// line 154
L_0627:
	// line 155
	// line 156
	// line 158
	v10 := r.reconcileRecord(arg3, arg4, v8)
	_ = v10
	// line 160
	// line 158
	goto L_06ac
L_06a2:
	// line 160
L_06ac:
	goto L_06ce
	// line 162
L_06ce:
	return
L_06de:
	// line 141
	return
	// line 130
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).Prepare
// Source: internal/engines/codex/telemetry/reset_operations.go:165 (VA: 0x1409fb840, Size: 2816 bytes)
// Recovered signature: func(context.Context, string) (*ResetPreparation, error)
func (r *ResetService) Prepare(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 165
	// line 167
	// line 165
	// line 166
	v1 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 167
	// line 166
	// line 170
	v3 := r.cache.ReserveReset(v2, arg3, arg4, arg5)
	_ = v3
	// line 171
	// line 170
	// line 174
	// line 175
	// line 180
	v4 := r.account(v2, arg3, arg4, arg5)
	_ = v4
	// line 46
	// line 180
	// line 181
	// line 63
	if 1 != nil {
		goto L_015d
	}
	// line 70
	// line 182
L_015d:
	// line 183
	v5 := r.syncCooldown(v4, arg3, arg4, arg5)
	_ = v5
	// line 184
	v6 := v5.Before()
	_ = v6
	if v6 == nil {
		goto L_0286
	}
	// line 185
	// line 219
	// line 185
	// line 219
	return
L_0286:
	// line 187
	// line 188
	v7 := r.cooldown(v4, arg1, arg2)
	_ = v7
	// line 189
	if arg1 == nil {
		goto L_03c6
	}
	// line 190
	v8 := r.cache.Get(v2, arg2)
	_ = v8
	// line 191
	goto L_0344
L_0344:
	// line 192
	v9 := r.cache.CommitRead(v2, v3, v8, 1)
	_ = v9
	// line 194
	// line 219
	// line 194
	// line 219
	return
L_03c6:
	// line 196
	v10 := r.reconcileRecord(v2, v8, 1)
	_ = v10
	// line 197
	v11 := r.cache.Get(v2, v8, 1)
	_ = v11
	// line 198
	if v11 == nil {
		goto L_0451
	}
	goto L_0460
	goto L_0460
L_0451:
L_0460:
	if 1 != nil {
		goto L_04a8
	}
	goto L_04a0
	// line 203
	// line 198
	// line 203
L_04a0:
	// line 198
L_04a8:
	// line 199
	// line 69
	// line 70
	// line 200
	// line 201
	// line 69
	// line 201
	goto L_05ed
	// line 203
	// line 204
	// line 203
L_05ed:
	// line 204
	// line 203
	// line 204
	v12 := r.cache.CommitRead(v2, v3, v11, 1)
	_ = v12
	if v12 == nil {
		goto L_0932
	}
	// line 207
	// line 210
	var recv13 any
	v13 := recv13.Fresh(1)
	_ = v13
	if v13 == nil {
		goto L_084c
	}
	// line 213
	var recv14 any
	v14 := recv14.Selected(1)
	_ = v14
	// line 214
	if v14 == nil {
		goto L_07db
	}
	// line 213
	// line 217
	// line 218
	var recv15 any
	v15 := recv15.Clone(1)
	_ = v15
	v16 := new(struct{})
	_ = v16
	// line 219
	// line 218
	// line 219
	return
L_07db:
	// line 215
	// line 219
	// line 215
	// line 219
	return
L_084c:
	// line 211
	// line 219
	// line 211
	// line 219
	return
	// line 208
	// line 219
	// line 208
	// line 219
	return
L_0932:
	// line 205
	// line 219
	// line 205
	// line 219
	return
	// line 175
	// line 219
	return
	// line 172
	// line 219
	// line 172
	// line 219
	return
	// line 168
	// line 219
	// line 168
	// line 219
	return
	// line 165
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).Prepare.func1
// Source: internal/engines/codex/telemetry/reset_operations.go:175 (VA: 0x140a005a0, Size: 64 bytes)
func _ResetService_Prepare_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 175
	// line 176
	// line 175
	// line 177
	v1 := arg5.ReleaseReset()
	_ = v1
	// line 179
	return
	// line 175
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).Prepare.deferwrap1
// Source: internal/engines/codex/telemetry/reset_operations.go:182 (VA: 0x140a00560, Size: 64 bytes)
func _ResetService_Prepare_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 182
	// line 65
	// line 194
	// line 195
	// line 198
	// line 182
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).Cancel
// Source: internal/engines/codex/telemetry/reset_operations.go:220 (VA: 0x1409fc340, Size: 128 bytes)
// Recovered signature: func(*ResetPreparation)
func (r *ResetService) Cancel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 220
	// line 221
	if arg1 == nil {
		goto L_0045
	}
	// line 29
	// line 221
	if 1 == nil {
		goto L_0045
	}
	// line 222
	v1 := r.cache.ReleaseReset(arg4, arg5)
	_ = v1
L_0045:
	// line 224
	return
	// line 220
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).Execute
// Source: internal/engines/codex/telemetry/reset_operations.go:227 (VA: 0x1409fc3c0, Size: 5568 bytes)
// Recovered signature: func(context.Context, *ResetPreparation, func(*CodexQuotaData)) ResetOutcome
func (r *ResetService) Execute(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 227
	// line 228
	// line 229
	if arg3 == nil {
		goto L_0de8
	}
	// line 29
	// line 229
	if 1 == nil {
		goto L_0de8
	}
	// line 233
	// line 234
	v1 := r.account(_ResetService_Execute_deferwrap1, 1)
	_ = v1
	// line 46
	// line 234
	// line 235
	// line 63
	if 1 != nil {
		goto L_0156
	}
	// line 70
	// line 236
L_0156:
	// line 237
	v2 := r.syncCooldown(v1, _ResetService_Execute_deferwrap1, 1)
	_ = v2
	// line 238
	v3 := v2.Before()
	_ = v3
	if v3 == nil {
		goto L_02c3
	}
	// line 239
	// line 240
	// line 344
	// line 240
	// line 344
	return
L_02c3:
	// line 242
	v4 := r.cache.CurrentEpoch()
	_ = v4
	if v4 == nil {
		goto L_0328
	}
	v5 := r.identityMatches()
	_ = v5
	if v5 != nil {
		goto L_03e1
	}
L_0328:
	// line 243
	// line 244
	// line 344
	// line 244
	// line 344
	return
L_03e1:
	// line 246
	var recv6 any
	v6 := recv6.Fresh()
	_ = v6
	if v6 == nil {
		goto L_0ce1
	}
	// line 250
	if arg2 != nil {
		goto L_0c28
	}
	// line 254
	v7 := uuid.NewString(arg2)
	_ = v7
	v8 := new(struct{})
	_ = v8
	goto L_0538
L_0538:
	// line 255
	v9 := r.saveRecord(v8)
	_ = v9
	if v9 != nil {
		goto L_0b6e
	}
	// line 259
	v10 := r.cache.Get()
	_ = v10
	// line 260
	v11 := arg3.Clone()
	_ = v11
	// line 261
	// line 263
	v12 := r.publish(arg3, v10, arg4)
	_ = v12
	if v12 == nil {
		goto L_0717
	}
	// line 61
	v13 := new(struct{})
	_ = v13
	// line 62
	v14 := v10.Clone(arg4, 4)
	_ = v14
	goto L_070c
L_070c:
	// line 264
L_0717:
	// line 267
	// line 268
	// line 269
	v15 := r.cooldown(v1)
	_ = v15
	// line 270
	// line 283
	// line 270
	goto L_0847
	if arg1 != 5 {
		goto L_083f
	}
	// line 271
	goto L_088b
L_083f:
	// line 283
L_0847:
	// line 267
	// line 272
	// line 275
	// line 272
	goto L_088b
	// line 273
L_088b:
	// line 275
	v16 := r.saveRecord(v8, arg1)
	_ = v16
	if v16 == nil {
		goto L_08e4
	}
	// line 276
	// line 277
L_08e4:
	// line 279
	v17 := r.identityMatches()
	_ = v17
	if v17 == nil {
		goto L_0ab1
	}
	// line 283
	if arg1 != 5 {
		goto L_0a55
	}
	// line 270
	// line 283
	// line 284
	v18 := r.cache.Get()
	_ = v18
	// line 285
	if v18 == nil {
		goto L_0a55
	}
	// line 284
	// line 286
	v19 := arg3.Clone()
	_ = v19
	goto L_09cf
L_09cf:
	// line 287
	// line 289
	// line 290
	v20 := new(int)
	_ = v20
	// line 291
	// line 290
	// line 291
	// line 293
	v21 := r.publish(arg3, v18, arg4)
	_ = v21
	// line 294
L_0a55:
	// line 297
	// line 298
	goto L_0ec1
L_0ab1:
	// line 280
	// line 281
	// line 344
	// line 281
	// line 344
	return
L_0b6e:
	// line 256
	// line 257
	// line 344
	// line 257
	// line 344
	return
L_0c28:
	// line 251
	// line 252
	// line 344
	// line 252
	// line 344
	return
L_0ce1:
	// line 247
	// line 248
	// line 344
	// line 248
	// line 344
	return
	// line 233
	// line 344
	return
L_0de8:
	// line 230
	// line 231
	// line 344
	// line 231
	// line 344
	return
L_0ea1:
	// line 298
	// line 302
L_0ec1:
	// line 298
	if arg1 >= 3 {
		goto L_14a7
	}
	// line 299
	// line 298
	// line 299
	v22 := r.now.Before()
	_ = v22
	if v22 != nil {
		goto L_14a7
	}
	// line 302
	v23 := v18.Sub()
	_ = v23
	// line 303
	v24 := time.NewTimer(v18)
	_ = v24
	// line 305
	// line 308
	// line 304
	// line 305
	// line 308
	// line 304
	// line 308
	if arg2 != nil {
		goto L_1415
	}
	// line 311
	if arg2 == nil {
		goto L_0ff4
	}
	goto L_1020
L_0ff4:
	v25 := r.cache.CurrentEpoch(2, 1)
	_ = v25
L_1020:
	if v25 != nil {
		goto L_14a7
	}
	// line 314
	v26 := r.fetch(arg1, arg2, v1)
	_ = v26
	// line 315
	if v26 != nil {
		goto L_107d
	}
	goto L_10c3
L_107d:
	v27 := r.identityMatches()
	_ = v27
	// line 336
	// line 319
	// line 315
	// line 326
L_10c3:
	// line 315
	if v27 != nil {
		goto L_14a7
	}
	// line 319
	// line 320
	v28 := r.cache.Get()
	_ = v28
	goto L_1146
	// line 321
	// line 320
	// line 321
L_1146:
	// line 320
	// line 321
	// line 322
	// line 321
	// line 322
	// line 321
	// line 322
	// line 323
	goto L_11a5
	// line 320
	goto L_11a5
	goto L_11a5
L_11a5:
	// line 326
	v29 := r.publish(arg3, v26, arg4)
	_ = v29
	if v29 == nil {
		goto L_14a7
	}
	// line 58
	if v26 != nil {
		goto L_11f7
	}
	// line 319
	// line 329
	goto L_12f0
L_11f7:
	// line 61
	v30 := new(struct{})
	_ = v30
	// line 62
	v31 := v26.Clone(arg4, 4)
	_ = v31
	// line 319
	// line 62
	// line 336
	// line 62
	goto L_12da
	// line 319
L_12da:
	// line 62
	// line 336
	// line 330
	// line 329
L_12f0:
	// line 330
	goto L_1305
L_1305:
	// line 331
	v32 := v26.Fresh()
	_ = v32
	// line 332
	// line 331
	// line 332
	if v32 != nil {
		goto L_14a7
	}
	// line 335
	// line 336
	v33 := errors.As(arg2, 8)
	_ = v33
	if v33 == nil {
		goto L_0ea1
	}
	goto L_14a7
L_1415:
	// line 306
	// line 86
	// line 89
	v34 := time.stopTimer(v24, 8171062853033555297, 6878243981560603489, 8)
	_ = v34
	// line 307
	// line 344
	// line 307
	// line 344
	return
L_14a7:
	// line 340
	if v30 == 0 {
		goto L_14e5
	}
	// line 341
	v35 := r.cache.SaveToDisk()
	_ = v35
L_14e5:
	// line 343
	// line 344
	// line 343
	// line 344
	return
	// line 87
	// line 227
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).Execute.deferwrap1
// Source: internal/engines/codex/telemetry/reset_operations.go:233 (VA: 0x140a00620, Size: 64 bytes)
func _ResetService_Execute_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 233
	v1 := arg4.ReleaseReset(arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).Execute.deferwrap2
// Source: internal/engines/codex/telemetry/reset_operations.go:236 (VA: 0x140a005e0, Size: 64 bytes)
func _ResetService_Execute_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 236
	// line 65
	// line 194
	// line 195
	// line 198
	// line 236
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).publish
// Source: internal/engines/codex/telemetry/reset_operations.go:345 (VA: 0x1409fd980, Size: 416 bytes)
func (r *ResetService) publish(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 345
	// line 346
	v1 := r.cache.CommitRead(arg2, 1)
	_ = v1
	if v1 == nil {
		goto L_0147
	}
	// line 349
	if arg3 == nil {
		goto L_013c
	}
	// line 58
	if arg2 != nil {
		goto L_006c
	}
	// line 350
	goto L_0134
L_006c:
	// line 61
	v2 := new(struct{})
	_ = v2
	// line 62
	v3 := arg2.Clone(4, 1)
	_ = v3
	goto L_012c
L_012c:
	// line 350
L_0134:
L_013c:
	// line 352
	return
L_0147:
	// line 347
	return
	// line 345
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).recordPath
// Source: internal/engines/codex/telemetry/reset_operations.go:355 (VA: 0x1409fdb20, Size: 512 bytes)
// Recovered signature: func(string, string) string
func (r *ResetService) recordPath(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 355
	// line 47
	// line 356
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	v3 := sha256.Sum256(v2, arg3, 1)
	_ = v3
	// line 127
	// line 128
	// line 47
	goto L_00c0
	// line 49
	// line 47
	// line 50
L_00c0:
	// line 47
	if 0 >= 32 {
		goto L_010b
	}
	// line 48
	if 0 >= 64 {
		goto L_01a6
	}
	// line 49
	goto L_0197
L_010b:
	// line 129
	// line 357
	s4 := ".json" + 5 + arg3 + arg4 + arg7
	_ = s4
	// line 131
	v5 := filepath.join(s4, 2, ".json", 5, arg3)
	_ = v5
	// line 357
	return
L_0197:
	// line 49
L_01a6:
	// line 48
	// line 355
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).loadRecord
// Source: internal/engines/codex/telemetry/reset_operations.go:359 (VA: 0x1409fdd20, Size: 896 bytes)
func (r *ResetService) loadRecord(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 359
	// line 362
	// line 360
	v1 := r.recordPath(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 361
	v2 := os.Lstat(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 91
	v3 := os.underlyingErrorIs(arg2, arg3, arg4)
	_ = v3
	// line 362
	if v3 != nil {
		goto L_0321
	}
	// line 365
	if arg2 == nil {
		goto L_0099
	}
	goto L_00b1
L_0099:
	v4 := arg4.IsRegular()
	_ = v4
L_00b1:
	if v4 != nil {
		goto L_00cd
	}
L_00cd:
	// line 65
	// line 366
	return
	// line 368
	v5 := os.ReadFile(v1, 16, arg4)
	_ = v5
	// line 369
	// line 368
	// line 372
	v6 := new(struct{})
	_ = v6
	// line 111
	v7 := json.Unmarshal(v5, 16, v6)
	_ = v7
	// line 373
	if v7 == nil {
		goto L_01ae
	}
	goto L_022c
L_01ae:
	if arg2 == nil {
		goto L_01ce
	}
	goto L_01eb
L_01ce:
L_01eb:
	goto L_022c
	if arg4 == nil {
		goto L_020e
	}
	goto L_022c
L_020e:
L_022c:
	// line 267
	// line 373
	// line 65
	// line 374
	return
	// line 376
	return
	// line 65
	// line 370
	return
L_0321:
	// line 363
	return
	// line 359
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).saveRecord
// Source: internal/engines/codex/telemetry/reset_operations.go:378 (VA: 0x1409fe0a0, Size: 800 bytes)
func (r *ResetService) saveRecord(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 378
	// line 379
	// line 378
	// line 379
	v1 := os.MkdirAll(r.dir, 448, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_02cf
	}
	// line 382
	v2 := quotaDirectory(r.dir, r, arg3, arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_02bc
	}
	// line 385
	// line 186
	v3 := json.Marshal(arg1, r, 1, arg5)
	_ = v3
	// line 386
	if 1 != nil {
		goto L_02a3
	}
	// line 186
	// line 389
	v4 := os.CreateTemp(r.dir, ".reset-*.tmp", 12, 1, arg5)
	_ = v4
	// line 390
	// line 389
	// line 63
	// line 393
	// line 394
	// line 395
	v5 := v4.Write(v3, r, _ResetService_saveRecord_deferwrap1)
	_ = v5
	// line 396
	v6 := v4.Sync(r, _ResetService_saveRecord_deferwrap1)
	_ = v6
	// line 398
	// line 24
	v7 := v6.close(v4, r, _ResetService_saveRecord_deferwrap1)
	_ = v7
	// line 399
	if v6 != nil {
		goto L_0256
	}
	// line 402
	if v7 == nil {
		goto L_01e7
	}
	// line 403
	return
L_01e7:
	// line 405
	v8 := r.recordPath(_ResetService_saveRecord_deferwrap1)
	_ = v8
	v9 := replaceQuotaFile(v8, _ResetService_saveRecord_deferwrap1)
	_ = v9
	return
L_0256:
	// line 400
	return
	// line 391
	return
L_02a3:
	// line 387
	return
L_02bc:
	// line 383
	return
L_02cf:
	// line 380
	return
	return
	// line 378
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).saveRecord.deferwrap1
// Source: internal/engines/codex/telemetry/reset_operations.go:394 (VA: 0x140a00660, Size: 64 bytes)
func _ResetService_saveRecord_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 394
	v1 := os.Remove(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetService).reconcileRecord
// Source: internal/engines/codex/telemetry/reset_operations.go:407 (VA: 0x1409fe3c0, Size: 704 bytes)
func (r *ResetService) reconcileRecord(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 407
	// line 408
	if arg3 == nil {
		goto L_00de
	}
	// line 411
	v1 := r.loadRecord(arg1, arg2, arg5)
	_ = v1
	// line 412
	// line 417
	if v1 == nil {
		goto L_0097
	}
	// line 411
	// line 421
	goto L_00ee
L_0097:
	// line 418
	return
	// line 413
	// line 414
	// line 415
	return
L_00de:
	// line 409
	return
L_00e7:
	// line 421
L_00ee:
	// line 422
	// line 421
	// line 422
	// line 421
	// line 422
	// line 424
	goto L_018e
L_018e:
	// line 425
	goto L_01b0
L_01b0:
	// line 422
	// line 421
	// line 436
	// line 421
	// line 425
	goto L_00e7
	// line 422
	// line 436
	// line 421
	// line 422
	goto L_00e7
	// line 421
	// line 429
	if 0 != nil {
		goto L_022e
	}
	// line 421
	// line 429
	// line 421
	// line 430
	if 0 != nil {
		goto L_027e
	}
L_022e:
	// line 431
	// line 432
	v2 := r.saveRecord(v1)
	_ = v2
	if v2 == nil {
		goto L_0275
	}
	// line 436
	// line 432
	goto L_027e
L_0275:
	// line 433
	return
L_027e:
	// line 436
	// line 437
	return
	// line 407
	goto L_0000
	return
}
