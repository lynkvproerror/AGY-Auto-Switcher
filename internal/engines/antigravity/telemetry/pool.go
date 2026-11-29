// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/telemetry/pool.go).
package telemetry

import (
	"as-auto-switcher/internal/engines/antigravity/model"
	"as-auto-switcher/internal/engines/antigravity/store"
	"as-auto-switcher/internal/engines/antigravity/wincred"
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// StoreAccountSource size=8 bytes
type StoreAccountSource struct {
	store *store.AccountStore // +0x0
}

// TelemetryPool size=48 bytes
type TelemetryPool struct {
	client            QuotaClientInterface                                     // +0x0
	cache             *QuotaCache                                              // +0x10
	source            AccountSource                                            // +0x18
	localQuotaFetcher func(context.Context, string) (*AccountQuotaData, error) // +0x28
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*StoreAccountSource).ListAccounts
// Source: internal/engines/antigravity/telemetry/pool.go:77 (VA: 0x140618ca0, Size: 896 bytes)
// Recovered signature: func() ([]AccountTokenInfo, error)
func (r *StoreAccountSource) ListAccounts(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	// line 78
	if r.store == nil {
		goto L_00dc
	}
	// line 81
	// line 825
	v1 := r.store.listAccounts(arg2, arg3, arg4, arg5)
	_ = v1
	// line 82
	if arg3 != nil {
		goto L_0050
	}
	// line 87
	goto L_0140
L_0050:
	// line 83
	if arg3 == nil {
		goto L_005f
	}
L_005f:
	// line 26
	v2 := fmt.errorf("failed to list accounts from store: %w", 38, 1, arg5)
	_ = v2
	if v2 != nil {
		goto L_00c7
	}
	// line 31
	// line 65
	// line 83
L_00c7:
	return
L_00dc:
	// line 65
	// line 79
	return
L_011d:
	// line 87
L_0140:
	// line 88
	v3 := strings.TrimSpace(16)
	_ = v3
	// line 89
	// line 87
	// line 90
	goto L_011d
	// line 88
	// line 94
	v4 := r.store.GetAccount(16)
	_ = v4
	goto L_01d8
	if 0 == nil {
		goto L_01d2
	}
	// line 96
	goto L_01d8
L_01d2:
L_01d8:
	// line 98
	// line 99
	v5 := r.store.GetAccountStatus(16)
	_ = v5
	if 0 == nil {
		goto L_021a
	}
	goto L_022b
L_021a:
L_022b:
	// line 106
	// line 102
	if 0 < 0 {
		goto L_029e
	}
	goto L_02b7
L_029e:
L_02b7:
	// line 87
	// line 102
	// line 87
	// line 102
	goto L_011d
	// line 109
	return
	// line 77
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*StoreAccountSource).GetAccountStatus
// Source: internal/engines/antigravity/telemetry/pool.go:113 (VA: 0x140619020, Size: 160 bytes)
// Recovered signature: func(string) (string, error)
func (r *StoreAccountSource) GetAccountStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 113
	// line 114
	if r.store == nil {
		goto L_002b
	}
	// line 117
	v1 := r.store.GetAccountStatus(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
L_002b:
	// line 65
	// line 115
	return
	// line 113
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*StoreAccountSource).GetRefreshToken
// Source: internal/engines/antigravity/telemetry/pool.go:121 (VA: 0x1406190c0, Size: 608 bytes)
// Recovered signature: func(string) (string, error)
func (r *StoreAccountSource) GetRefreshToken(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 121
	// line 122
	if r.store == nil {
		goto L_01e2
	}
	// line 125
	v1 := r.store.GetAccount(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 126
	// line 129
	if v1 == nil {
		goto L_006e
	}
	// line 125
	// line 129
	v2 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v2
L_006e:
	// line 130
	// line 26
	v3 := fmt.errorf("no refresh token for account %s", 31, 1, arg5)
	_ = v3
	if v3 != nil {
		goto L_00ef
	}
	// line 31
	// line 65
	// line 130
L_00ef:
	return
	// line 132
	return
	// line 125
	// line 127
	// line 126
	// line 127
	goto L_016e
L_016e:
	// line 26
	v4 := fmt.errorf("failed to get account %s: %w", 28, 2, arg5)
	_ = v4
	if v4 != nil {
		goto L_01d2
	}
	// line 31
	// line 65
	// line 127
L_01d2:
	return
L_01e2:
	// line 65
	// line 123
	return
	// line 121
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*StoreAccountSource).GetTokenData
// Source: internal/engines/antigravity/telemetry/pool.go:136 (VA: 0x140619320, Size: 160 bytes)
// Recovered signature: func(string) (*model.TokenData, error)
func (r *StoreAccountSource) GetTokenData(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 136
	// line 137
	if r.store == nil {
		goto L_002b
	}
	// line 140
	v1 := r.store.GetAccount(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
L_002b:
	// line 65
	// line 138
	return
	// line 136
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*StoreAccountSource).UpdateAccountTelemetryMetadata
// Source: internal/engines/antigravity/telemetry/pool.go:144 (VA: 0x1406193c0, Size: 224 bytes)
// Recovered signature: func(string, string, string, *bool, *model.TokenData) error
func (r *StoreAccountSource) UpdateAccountTelemetryMetadata(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 144
	// line 149
	if r.store == nil {
		goto L_0033
	}
	// line 152
	v1 := r.store.UpdateAccountTelemetryMetadata(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
L_0033:
	// line 65
	// line 150
	return
	// line 144
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*StoreAccountSource).GetAccountTosState
// Source: internal/engines/antigravity/telemetry/pool.go:156 (VA: 0x1406194a0, Size: 160 bytes)
// Recovered signature: func(string) (bool, string, string, error)
func (r *StoreAccountSource) GetAccountTosState(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 156
	// line 157
	if r.store == nil {
		goto L_002b
	}
	// line 160
	v1 := r.store.GetAccountTosState(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
L_002b:
	// line 65
	// line 158
	return
	// line 156
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*StoreAccountSource).SetAccountTosState
// Source: internal/engines/antigravity/telemetry/pool.go:164 (VA: 0x140619540, Size: 192 bytes)
// Recovered signature: func(string, string, string) error
func (r *StoreAccountSource) SetAccountTosState(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 164
	// line 165
	if r.store == nil {
		goto L_0030
	}
	// line 168
	v1 := r.store.SetAccountTosState(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
L_0030:
	// line 65
	// line 166
	return
	// line 164
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*StoreAccountSource).ClearAccountTosState
// Source: internal/engines/antigravity/telemetry/pool.go:172 (VA: 0x140619600, Size: 160 bytes)
// Recovered signature: func(string) error
func (r *StoreAccountSource) ClearAccountTosState(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 172
	// line 173
	if r.store == nil {
		goto L_002b
	}
	// line 176
	v1 := r.store.ClearAccountTosState(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
L_002b:
	// line 65
	// line 174
	return
	// line 172
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*TelemetryPool).SetLocalQuotaFetcher
// Source: internal/engines/antigravity/telemetry/pool.go:236 (VA: 0x1406196a0, Size: 96 bytes)
// Recovered signature: func(func(context.Context, string) (*AccountQuotaData, error))
func (r *TelemetryPool) SetLocalQuotaFetcher(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 236
	// line 237
	r.localQuotaFetcher = arg1
	// line 238
	return
	// line 236
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*TelemetryPool).Cache
// Source: internal/engines/antigravity/telemetry/pool.go:242 (VA: 0x140619700, Size: 32 bytes)
// Recovered signature: func() *QuotaCache
func (r *TelemetryPool) Cache(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 242
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*TelemetryPool).HydrateTosStateFromStore
// Source: internal/engines/antigravity/telemetry/pool.go:247 (VA: 0x140619720, Size: 1024 bytes)
// Recovered signature: func()
func (r *TelemetryPool) HydrateTosStateFromStore(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 247
	// line 248
	if r == nil {
		goto L_0059
	}
	if r.cache == 0 {
		goto L_0059
	}
	if r.source == nil {
		goto L_0059
	}
	// line 251
	goto L_0062
L_0059:
	// line 249
	return
L_0062:
	// line 251
	// line 264
	// line 251
	// line 255
	// line 251
	goto L_00a2
L_00a2:
	// line 252
	if r.cache == nil {
		goto L_00d0
	}
	// line 251
	// line 255
	// line 256
	// line 259
	goto L_00ea
	// line 257
	return
L_00d0:
	// line 253
	return
L_00d9:
	// line 259
L_00ea:
	// line 260
	v1 := strings.TrimSpace()
	_ = v1
	// line 261
	// line 260
	// line 264
	// line 265
	// line 264
	// line 265
	// line 264
	// line 268
	v2 := r.cache.Get(v1)
	_ = v2
	if v2 == nil {
		goto L_020a
	}
	// line 269
	// line 270
	// line 271
	// line 270
	goto L_01d1
	// line 271
	// line 270
	// line 271
L_01d1:
	// line 270
	// line 271
	// line 272
	v3 := r.cache.Update(v2, v1)
	_ = v3
	// line 273
	goto L_00d9
L_020a:
	// line 280
	// line 284
	v4 := time.Now(v3, r.cache, v1)
	_ = v4
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 284
	// line 275
	// line 276
	// line 277
	// line 278
	// line 279
	// line 280
	// line 281
	// line 282
	// line 283
	// line 284
	// line 286
	v5 := r.cache.Update(r)
	_ = v5
	goto L_00d9
	// line 288
	return
	// line 247
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.isOAuthRequiredQuota
// Source: internal/engines/antigravity/telemetry/pool.go:290 (VA: 0x140619b20, Size: 672 bytes)
func isOAuthRequiredQuota(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 290
	// line 291
	if arg0 == nil {
		goto L_0281
	}
	// line 294
	// line 295
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToUpper(v1, arg3, arg4, arg5)
	_ = v2
	// line 296
	goto L_008c
L_008c:
	if 0 == nil {
		goto L_009b
	}
	// line 297
	return
L_009b:
	// line 299
	// line 302
	v3 := strings.TrimSpace(arg0, arg3, arg4, arg5)
	_ = v3
	v4 := strings.ToLower(v3, arg0, arg3, arg4, arg5)
	_ = v4
	// line 1264
	v5 := strings.Index(v4, "request-license", 15, arg4, arg5)
	_ = v5
	// line 63
	// line 302
	if v5 < nil {
		goto L_026a
	}
	// line 306
	v6 := strings.TrimSpace(15, arg4, arg5)
	_ = v6
	v7 := strings.ToLower(v6, 15, arg4, arg5)
	_ = v7
	// line 1264
	v8 := strings.Index(v7, "request-license", 15, arg4, arg5)
	_ = v8
	// line 63
	// line 306
	if v8 < nil {
		goto L_025f
	}
	// line 309
	s9 := " " + 1 + arg7
	_ = s9
	v10 := strings.ToLower(s9, " ", 1)
	_ = v10
	// line 1264
	v11 := strings.Index(v10, "invalid_grant", 13, 1)
	_ = v11
	// line 63
	// line 310
	if v11 < nil {
		goto L_0191
	}
	goto L_01b2
L_0191:
	// line 1264
	v12 := strings.Index(v10, "validation_required", 19, 1)
	_ = v12
	// line 63
L_01b2:
	// line 311
	if 1 == nil {
		goto L_01bd
	}
	goto L_0205
L_01bd:
	// line 1264
	v13 := strings.Index(v10, "unauthenticated", 15, 1)
	_ = v13
	// line 63
	// line 312
	if v13 < nil {
		goto L_01e4
	}
	goto L_0205
L_01e4:
	// line 1264
	v14 := strings.Index(v10, "no refresh token", 16, 1)
	_ = v14
	// line 63
L_0205:
	// line 313
	if 1 == nil {
		goto L_0210
	}
	goto L_0259
L_0210:
	// line 1264
	v15 := strings.Index(v10, "status 401", 10, 1)
	_ = v15
	// line 63
	// line 314
	if v15 < nil {
		goto L_0237
	}
	goto L_0259
L_0237:
	// line 315
	// line 1264
	v16 := strings.Index(v10, "http 401", 8, 1)
	_ = v16
	// line 63
L_0259:
	// line 310
	return
L_025f:
	// line 307
	return
L_026a:
	// line 303
	return
	// line 300
	return
L_0281:
	// line 292
	return
	// line 290
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*TelemetryPool).reconcileTosState
// Source: internal/engines/antigravity/telemetry/pool.go:318 (VA: 0x140619dc0, Size: 1088 bytes)
func (r *TelemetryPool) reconcileTosState(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 318
	// line 319
	if arg3 == nil {
		goto L_007b
	}
	// line 322
	if r.source == nil {
		goto L_0081
	}
	goto L_0398
L_007b:
	// line 320
	return
L_0081:
	// line 322
	// line 325
	v1 := isOAuthRequiredQuota(arg3, arg1, arg2, arg4)
	_ = v1
	// line 322
	// line 325
	if v1 == nil {
		goto L_0110
	}
	// line 322
	// line 326
	// line 327
	// line 329
	// line 330
	// line 331
	// line 330
	// line 331
	// line 330
	// line 331
	// line 332
	return
L_0110:
	// line 336
	// line 322
	// line 348
	// line 351
	// line 352
	// line 351
	// line 352
	// line 357
	if arg4 == nil {
		goto L_0175
	}
	// line 369
	// line 357
	goto L_0278
L_0175:
	// line 351
	// line 357
	// line 351
	// line 358
	v2 := strings.TrimSpace(arg1, arg2, arg3, arg4)
	_ = v2
	v3 := strings.EqualFold(v2, "telemetry", 9, arg4)
	_ = v3
	if v3 != nil {
		goto L_0252
	}
	// line 361
	// line 362
	// line 363
	// line 362
	goto L_0236
	// line 363
	// line 362
	// line 363
L_0236:
	// line 362
	// line 363
	goto L_0272
L_0252:
	// line 359
L_0272:
	// line 365
	return
L_0278:
	// line 369
	// line 370
	// line 371
	// line 370
	// line 371
	// line 370
	// line 371
	// line 372
	return
	// line 353
	return
	// line 349
	return
	// line 337
	v4 := strings.TrimSpace(9, arg4)
	_ = v4
	// line 338
	// line 340
	// line 322
	// line 340
	goto L_0330
	// line 322
L_0330:
	// line 340
	goto L_0360
	// line 322
	// line 343
L_0360:
	// line 342
	// line 343
	// line 345
	return
L_0398:
	// line 322
	// line 325
	// line 322
	goto L_0081
	goto L_0081
	// line 318
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*TelemetryPool).persistTelemetryMetadata
// Source: internal/engines/antigravity/telemetry/pool.go:374 (VA: 0x14061a200, Size: 640 bytes)
func (r *TelemetryPool) persistTelemetryMetadata(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 374
	// line 375
	if r.source == nil {
		goto L_0065
	}
	goto L_01af
L_0065:
	// line 376
	// line 381
	if arg3 == nil {
		goto L_0158
	}
	// line 382
	goto L_00a8
L_00a8:
	// line 375
	// line 385
	// line 375
	// line 388
	// line 385
	// line 388
	// line 389
	v1 := new(bool)
	_ = v1
	// line 398
	// line 393
	// line 398
	// line 394
	// line 375
	// line 393
	// line 398
	// line 393
	// line 398
	// line 390
	goto L_0168
	// line 388
	goto L_0168
L_0158:
	// line 398
L_0168:
	// line 375
	// line 394
	if arg5 == nil {
		goto L_0172
	}
	if arg4 != nil {
		goto L_0174
	}
L_0172:
L_0174:
	// line 397
	if 0 != nil {
		goto L_018a
	}
	if 0 != nil {
		goto L_018a
	}
	if 0 != nil {
		goto L_018a
	}
	if 0 == nil {
		goto L_01a3
	}
L_018a:
	// line 398
L_01a3:
	// line 400
	return
	// line 377
	return
L_01af:
	// line 375
	// line 398
	// line 394
	// line 381
	// line 375
	// line 398
	// line 375
	goto L_0065
	goto L_0065
	// line 374
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*TelemetryPool).pollAccountInfo
// Source: internal/engines/antigravity/telemetry/pool.go:402 (VA: 0x14061a480, Size: 4064 bytes)
func (r *TelemetryPool) pollAccountInfo(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 402
	// line 406
	// line 403
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 404
	v2 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v2
	// line 406
	if r.localQuotaFetcher == nil {
		goto L_00cb
	}
	// line 407
	if arg2 != nil {
		goto L_00b6
	}
	if arg1 != nil {
		goto L_010c
	}
L_00b6:
	// line 429
	// line 419
	// line 429
L_00cb:
	// line 417
	// line 418
	// line 429
	// line 418
	goto L_0244
	// line 419
	if r.source == nil {
		goto L_01b0
	}
	goto L_0f4f
L_010c:
	// line 408
	goto L_013f
L_013f:
	// line 407
	// line 408
	// line 409
	v3 := r.cache.Update(v2, v1)
	_ = v3
	// line 410
	v4 := r.cache.Get(v1)
	_ = v4
	if v4 == nil {
		goto L_019b
	}
	// line 411
	return
L_019b:
	// line 413
	return
L_01b0:
	// line 419
	goto L_0244
	// line 420
	if v1 == nil {
		goto L_01e8
	}
	goto L_0233
L_01e8:
	if 0 == nil {
		goto L_0224
	}
	// line 422
	goto L_0233
	// line 420
	// line 423
	v5 := strings.TrimSpace()
	_ = v5
	goto L_0233
L_0224:
L_0233:
	// line 430
L_0244:
	// line 429
	if 0 != nil {
		goto L_0262
	}
	goto L_0298
L_0262:
	v6 := r.IsValid(1)
	_ = v6
	// line 430
	// line 448
	// line 500
	// line 429
	// line 500
	// line 429
	goto L_0298
L_0298:
	// line 430
	if r.source == nil {
		goto L_0c59
	}
	goto L_0efd
	// line 448
	// line 456
	// line 500
	// line 455
	// line 500
	// line 448
	goto L_0344
	// line 449
	v7 := new(struct{})
	_ = v7
	// line 450
	// line 451
	// line 450
	goto L_0333
	// line 451
L_0333:
	// line 450
	// line 451
L_0344:
	// line 455
	if r.client == nil {
		goto L_0370
	}
	goto L_0be2
L_0370:
	// line 456
	// line 457
	v8 := r.persistTelemetryMetadata(v1, arg1, arg2)
	_ = v8
	// line 458
	if v1 == nil {
		goto L_07a2
	}
	// line 460
	// line 469
	goto L_041f
L_041f:
	// line 470
	// line 471
	// line 473
	// line 474
	// line 475
	// line 477
	v9 := time.Now(v1, arg2)
	_ = v9
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 477
	// line 479
	// line 477
	goto L_0705
	// line 465
	// line 466
	v10 := time.Now(v1, arg2)
	_ = v10
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 466
	// line 461
	v11 := new(struct{})
	_ = v11
	// line 462
	goto L_065c
L_065c:
	// line 463
	// line 464
	// line 465
	// line 464
	goto L_06c1
	// line 465
	// line 466
	// line 464
	// line 465
	// line 466
L_06c1:
	// line 464
	// line 465
	// line 466
L_0705:
	// line 479
	v12 := r.reconcileTosState(v1, v11)
	_ = v12
	// line 480
	v13 := r.cache.Update(v11, v1)
	_ = v13
	// line 481
	v14 := r.cache.Get(v1, v11)
	_ = v14
	if v14 == nil {
		goto L_0784
	}
	// line 482
	return
L_0784:
	// line 484
	return
L_07a2:
	// line 487
	goto L_07dd
L_07dd:
	// line 488
	// line 489
	// line 491
	v15 := r.reconcileTosState(v1)
	_ = v15
	// line 492
	v16 := r.cache.Update()
	_ = v16
	// line 493
	v17 := r.cache.Get(v1)
	_ = v17
	if v17 == nil {
		goto L_0876
	}
	// line 494
	return
L_0876:
	// line 496
	return
	// line 500
	// line 501
	if arg1 != nil {
		goto L_09cb
	}
	// line 517
	goto L_08eb
L_08eb:
	// line 518
	// line 519
	// line 500
	// line 521
	v18 := r.persistTelemetryMetadata(v1)
	_ = v18
	// line 522
	v19 := r.reconcileTosState(v1)
	_ = v19
	// line 523
	v20 := r.cache.Update()
	_ = v20
	// line 524
	v21 := r.cache.Get(v1)
	_ = v21
	if v21 == nil {
		goto L_09b6
	}
	// line 525
	return
L_09b6:
	// line 527
	return
L_09cb:
	// line 500
	// line 506
	// line 507
	v22 := time.Now()
	_ = v22
	// line 1369
	// line 221
	// line 227
	if v21 >= nil {
		goto L_0a41
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_0a41:
	// line 222
	// line 507
	// line 502
	v23 := new(struct{})
	_ = v23
	// line 503
	goto L_0a9f
L_0a9f:
	// line 504
	// line 505
	// line 506
	// line 505
	goto L_0b04
	// line 506
	// line 507
	// line 505
	// line 506
	// line 507
L_0b04:
	// line 502
	// line 505
	// line 506
	// line 507
	// line 509
	v24 := r.reconcileTosState(v1, v23)
	_ = v24
	// line 510
	v25 := r.cache.Update(v23)
	_ = v25
	// line 511
	v26 := r.cache.Get(v1, v23)
	_ = v26
	if v26 == nil {
		goto L_0bc4
	}
	// line 512
	return
L_0bc4:
	// line 514
	return
L_0be2:
	// line 455
	// line 500
	// line 456
	// line 500
	// line 456
	// line 455
	// line 456
	// line 455
	goto L_0370
	goto L_0370
L_0c59:
	// line 430
	if v2 == nil {
		goto L_0c71
	}
	// line 431
L_0c71:
	// line 433
	// line 26
	v27 := fmt.errorf("no refresh token available for account %s", 41, 1)
	_ = v27
	if v27 != nil {
		goto L_0d01
	}
	// line 31
	// line 65
	// line 433
L_0d01:
	// line 438
	// line 439
	v28 := time.Now(16, 1)
	_ = v28
	// line 1369
	// line 221
	// line 227
	if v27 >= nil {
		goto L_0d76
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_0d76:
	// line 222
	// line 439
	// line 434
	v29 := new(struct{})
	_ = v29
	// line 435
	goto L_0dd4
L_0dd4:
	// line 436
	// line 437
	// line 438
	// line 437
	goto L_0e3c
	// line 438
	// line 439
	// line 437
	// line 438
	// line 439
L_0e3c:
	// line 434
	// line 437
	// line 438
	// line 439
	// line 441
	v30 := r.cache.Update(v29, 16)
	_ = v30
	// line 442
	v31 := r.cache.Get(v1, 16)
	_ = v31
	if v31 == nil {
		goto L_0edf
	}
	// line 443
	return
L_0edf:
	// line 445
	return
L_0efd:
	// line 430
	// line 441
	// line 430
	// line 431
	// line 430
	goto L_0c59
	goto L_0c59
L_0f4f:
	// line 419
	// line 430
	// line 420
	// line 419
	goto L_01b0
	goto L_01b0
	// line 402
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*TelemetryPool).PollAccount
// Source: internal/engines/antigravity/telemetry/pool.go:531 (VA: 0x14061b460, Size: 2624 bytes)
// Recovered signature: func(context.Context, string) (*AccountQuotaData, error)
func (r *TelemetryPool) PollAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 531
	// line 533
	// line 531
	// line 532
	v1 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v1
	// line 533
	// line 532
	// line 537
	if r.source == nil {
		goto L_0119
	}
	goto L_096f
	// line 65
	// line 534
	return
L_0119:
	// line 537
	// line 538
	if r == nil {
		goto L_0136
	}
	goto L_0147
L_0136:
	v2 := strings.EqualFold("off", 3)
	_ = v2
L_0147:
	if v2 != nil {
		goto L_01ee
	}
	// line 544
	// line 550
	// line 544
	goto L_01b2
	// line 546
	v3 := context.WithTimeout(arg1, arg2, 25000000000, 3)
	_ = v3
	// line 547
L_01b2:
	// line 550
	// line 551
	if r.source == nil {
		goto L_02b7
	}
	goto L_0908
L_01ee:
	// line 539
	// line 26
	v4 := fmt.errorf("account %s is disabled (status: off)", 36, 1)
	_ = v4
	if v4 != nil {
		goto L_0281
	}
	// line 31
	// line 65
	// line 539
L_0281:
	return
L_02b7:
	// line 551
	if 1 != nil {
		goto L_02c2
	}
	goto L_02f2
L_02c2:
	// line 552
	if v1 != nil {
		goto L_02e5
	}
	if 1 != nil {
		goto L_02e7
	}
L_02e5:
L_02e7:
	// line 557
L_02f2:
	// line 558
	if 0 != nil {
		goto L_033b
	}
	goto L_0383
L_033b:
	// line 557
	// line 558
	v5 := v1.IsValid(1)
	_ = v5
	// line 574
	// line 587
	// line 588
	// line 574
	// line 558
	// line 587
	// line 558
	goto L_0383
	// line 588
L_0383:
	// line 558
	if 0 == nil {
		goto L_04c7
	}
	// line 559
	if r.localQuotaFetcher == nil {
		goto L_03df
	}
	// line 560
	if v3 != nil {
		goto L_0406
	}
	// line 574
	// line 568
	// line 574
L_03df:
	// line 568
	if r.source == nil {
		goto L_05ef
	}
	goto L_08a4
L_0406:
	// line 561
	goto L_0439
L_0439:
	// line 560
	// line 561
	// line 562
	v6 := r.cache.Update(1, r)
	_ = v6
	// line 563
	v7 := r.cache.SaveToDisk(r)
	_ = v7
	// line 564
	// line 544
	// line 564
	return
L_04c7:
	// line 585
	// line 586
	// line 587
	// line 588
	// line 585
	v8 := r.pollAccountInfo(v3)
	_ = v8
	// line 590
	v9 := r.cache.SaveToDisk()
	_ = v9
	// line 591
	// line 544
	// line 591
	return
L_05ef:
	// line 568
	if 25000000000 == nil {
		goto L_0614
	}
	// line 569
	// line 574
L_0614:
	// line 575
	v10 := time.Now(v1)
	_ = v10
	// line 1369
	// line 221
	// line 227
	if 25000000000 >= nil {
		goto L_067f
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_067f:
	// line 222
	// line 575
	// line 571
	v11 := new(struct{})
	_ = v11
	// line 572
	// line 574
	// line 572
	goto L_0715
	// line 573
	// line 574
	// line 575
	// line 572
	// line 573
	// line 574
	// line 575
L_0715:
	// line 571
	// line 572
	// line 573
	// line 574
	// line 575
	// line 577
	v12 := r.cache.Update(v11, v1)
	_ = v12
	// line 578
	v13 := r.cache.SaveToDisk(v1)
	_ = v13
	// line 579
	v14 := r.cache.Get(v1)
	_ = v14
	if v14 == nil {
		goto L_0830
	}
	// line 580
	// line 544
	// line 580
	return
L_0830:
	// line 544
	// line 579
	goto L_0842
	// line 544
L_0842:
	// line 582
	return
L_08a4:
	// line 568
	// line 574
	// line 577
	// line 574
	// line 568
	// line 569
	// line 568
	goto L_05ef
	goto L_05ef
L_0908:
	// line 551
	// line 557
	// line 560
	// line 552
	// line 551
	// line 560
	// line 551
	goto L_02b7
	goto L_02b7
L_096f:
	// line 537
	// line 551
	// line 538
	// line 537
	// line 538
	// line 537
	goto L_0119
	goto L_0119
	return
	// line 531
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*TelemetryPool).PollActiveToken
// Source: internal/engines/antigravity/telemetry/pool.go:597 (VA: 0x14061bea0, Size: 1056 bytes)
// Recovered signature: func(context.Context, string, *model.TokenData) (*AccountQuotaData, error)
func (r *TelemetryPool) PollActiveToken(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 597
	// line 599
	// line 597
	// line 598
	v1 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v1
	// line 599
	// line 598
	// line 602
	if arg5 != nil {
		goto L_0095
	}
	goto L_00b7
L_0095:
	v2 := arg5.IsValid(1, arg3, arg4)
	_ = v2
	// line 615
	// line 616
	// line 602
	// line 616
L_00b7:
	// line 602
	if v2 == nil {
		goto L_0166
	}
	// line 603
	v3 := wincred.ReadToken(v1, v2, arg3, arg4, arg5)
	_ = v3
	goto L_00ef
	if v3 != nil {
		goto L_00df
	}
	goto L_00ef
L_00df:
	v4 := v3.IsValid(arg3, arg4, arg5)
	_ = v4
	// line 606
L_00ef:
	// line 603
	if v4 != nil {
		goto L_00fd
	}
	goto L_0156
L_00fd:
	// line 606
	v5 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v5
	// line 607
	// line 608
	v6 := strings.TrimSpace(v3, arg3, arg4, arg5)
	_ = v6
	// line 610
	v7 := strings.EqualFold(v6, v1, arg4, arg5)
	_ = v7
	if v7 == nil {
		goto L_014e
	}
	// line 611
	goto L_0156
L_014e:
L_0156:
	// line 616
	// line 615
	// line 616
L_0166:
	// line 615
	if arg5 == nil {
		goto L_018c
	}
	v8 := arg5.IsValid(v1, arg4)
	_ = v8
	if v8 != nil {
		goto L_01cc
	}
	// line 616
L_018c:
	v9 := r.PollAccount(arg1, arg2, v1, arg5)
	_ = v9
	return
L_01cc:
	// line 621
	// line 626
	// line 621
	goto L_022a
	// line 622
	v10 := context.WithTimeout(arg1, arg2, 25000000000, v1, arg5)
	_ = v10
	// line 623
L_022a:
	// line 626
	// line 627
	// line 628
	// line 629
	// line 626
	v11 := r.pollAccountInfo(v10)
	_ = v11
	// line 631
	v12 := r.cache.SaveToDisk()
	_ = v12
	// line 632
	// line 621
	// line 632
	return
	// line 65
	// line 600
	return
	return
	// line 597
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*TelemetryPool).PollAll
// Source: internal/engines/antigravity/telemetry/pool.go:637 (VA: 0x14061c2c0, Size: 1920 bytes)
// Recovered signature: func(context.Context) ([]*AccountQuotaData, int, int, error)
func (r *TelemetryPool) PollAll(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 637
	// line 639
	// line 638
	// line 639
	if arg3 != nil {
		goto L_00a6
	}
	// line 643
	if arg1 == nil {
		goto L_0086
	}
	// line 647
	if r.source == nil {
		goto L_013a
	}
	goto L_06d0
L_0086:
	// line 644
	return
L_00a6:
	// line 640
	if r.source == nil {
		goto L_00b5
	}
L_00b5:
	// line 26
	v1 := fmt.errorf("failed to list accounts: %w", 27, 1)
	_ = v1
	if v1 != nil {
		goto L_0121
	}
	// line 31
	// line 65
	// line 640
L_0121:
	return
L_013a:
	// line 647
	// line 650
	goto L_0185
L_014a:
	// line 719
	// line 647
	// line 653
	// line 650
L_0185:
	// line 651
	// line 653
	// line 650
	// line 652
	// line 647
	// line 652
	// line 651
	// line 653
	goto L_0236
L_0236:
	// line 657
	v2 := strings.EqualFold("off", 3)
	_ = v2
	if v2 == nil {
		goto L_026e
	}
	// line 650
	// line 658
	goto L_014a
L_026e:
	// line 660
	if 0 < 0 {
		goto L_028f
	}
	goto L_02a8
L_028f:
L_02a8:
	// line 650
	// line 660
	// line 650
	// line 660
	goto L_014a
	// line 663
	if 0 == nil {
		goto L_03d3
	}
	// line 667
	// line 668
	// line 669
	// line 671
	// line 670
	// line 673
	goto L_0452
L_03d3:
	// line 664
	return
L_03f3:
	// line 675
	// line 673
	// line 675
L_0452:
	// line 673
	// line 674
	var recv3 any
	v3 := recv3.Add(16, 1)
	_ = v3
	// line 675
	v4 := new(struct{})
	_ = v4
	goto L_056a
L_056a:
	goto L_0620
L_0620:
	goto L_03f3
	// line 716
	var recv5 any
	v5 := recv5.Wait(16, 1, arg2, r)
	_ = v5
	// line 719
	v6 := r.cache.SaveToDisk(r)
	_ = v6
	// line 80
	// line 721
	// line 80
	// line 721
	return
L_06d0:
	// line 647
	// line 638
	// line 647
	// line 719
	// line 650
	// line 653
	// line 647
	// line 650
	// line 647
	goto L_013a
	goto L_013a
	// line 637
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*TelemetryPool).PollAll.gowrap1
// Source: internal/engines/antigravity/telemetry/pool.go:675 (VA: 0x14061f2e0, Size: 96 bytes)
func _TelemetryPool_PollAll_gowrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 675
	// line 713
	return
	// line 675
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*TelemetryPool).PollAll.func1
// Source: internal/engines/antigravity/telemetry/pool.go:675 (VA: 0x14061f340, Size: 1664 bytes)
func _TelemetryPool_PollAll_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 675
	// line 679
	// line 675
	// line 676
	// line 681
	// line 678
	// line 679
	// line 681
	// line 678
	// line 679
	// line 680
	// line 701
	// line 706
	// line 680
	// line 701
	goto L_01f7
	// line 702
	v1 := context.WithTimeout(25000000000, 1)
	_ = v1
	// line 703
L_01f7:
	// line 706
	v2 := v1.pollAccountInfo(1)
	_ = v2
	// line 707
	if arg0 >= nil {
		goto L_0605
	}
	goto L_0280
L_0280:
	// line 708
	if v2 == nil {
		goto L_02c2
	}
	// line 94
	// line 709
	goto L_02d4
L_02c2:
	// line 711
	// line 94
L_02d4:
	// line 713
	if 7 == nil {
		goto L_02f4
	}
	// line 680
L_02f4:
	// line 713
	return
	// line 683
	v3 := strings.TrimSpace(arg1, arg2, 3, 1)
	_ = v3
	// line 686
	// line 687
	v4 := time.Now(1)
	_ = v4
	// line 1369
	// line 221
	// line 227
	if 7 >= nil {
		goto L_03d3
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_03d3:
	// line 222
	// line 687
	// line 682
	v5 := new(struct{})
	_ = v5
	// line 683
	goto L_0434
L_0434:
	// line 684
	// line 685
	// line 686
	// line 685
	goto L_049c
	// line 686
	// line 687
	// line 685
	// line 686
	// line 687
L_049c:
	// line 682
	// line 685
	// line 686
	// line 687
	// line 689
	v6 := v5.Update(1)
	_ = v6
	// line 690
	v7 := arg1.Get(arg2, 1)
	_ = v7
	if v7 == nil {
		goto L_057a
	}
	// line 691
	if arg0 >= nil {
		goto L_05fd
	}
	goto L_0574
L_0574:
	goto L_05cb
L_057a:
	// line 693
	if arg0 >= nil {
		goto L_05f8
	}
	goto L_05c7
L_05c7:
L_05cb:
	// line 695
	// line 94
	// line 696
	return
L_05f8:
	// line 693
L_05fd:
	// line 691
L_0605:
	// line 707
	return
	// line 675
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*TelemetryPool).PollAll.func1.deferwrap1
// Source: internal/engines/antigravity/telemetry/pool.go:676 (VA: 0x14061fa00, Size: 64 bytes)
func _TelemetryPool_PollAll_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 676
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 676
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*TelemetryPool).PollAll.func1.1
// Source: internal/engines/antigravity/telemetry/pool.go:680 (VA: 0x14061f9c0, Size: 64 bytes)
func _TelemetryPool_PollAll_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 680
	return
	goto L_0000
	return
}
