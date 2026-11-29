// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/telemetry/pool.go).
package telemetry

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

// TelemetryPool size=160 bytes
type TelemetryPool struct {
	client  QuotaClient        // +0x0
	cache   *QuotaCache        // +0x10
	store   store.AccountStore // +0x18
	delay   time.Duration      // +0x28
	now     func() time.Time   // +0x30
	batch   quotaRunState      // +0x38
	singles sync.Map           // +0x70
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*TelemetryPool).Run
// Source: internal/engines/codex/telemetry/pool.go:48 (VA: 0x1409f4520, Size: 1312 bytes)
// Recovered signature: func(context.Context, RefreshRequest, func(RefreshProgress)) RefreshResult
func (r *TelemetryPool) Run(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 48
	// line 50
	// line 48
	// line 49
	// line 50
	if arg5 != 13 {
		goto L_025f
	}
	if arg5 <= nil {
		goto L_045e
	}
	if arg5 <= 1 {
		goto L_0459
	}
	if arg5 <= 2 {
		goto L_0454
	}
	if arg5 <= 3 {
		goto L_044f
	}
	if arg5 <= 4 {
		goto L_044a
	}
	if arg5 <= 5 {
		goto L_0445
	}
	if arg5 <= 6 {
		goto L_043e
	}
	if arg5 <= 7 {
		goto L_0439
	}
	if arg5 <= 8 {
		goto L_0434
	}
	if arg5 <= 9 {
		goto L_042f
	}
	if arg5 <= 10 {
		goto L_042a
	}
	if arg5 <= 11 {
		goto L_0425
	}
	if arg5 <= 12 {
		goto L_041e
	}
	// line 51
	v1 := strings.TrimSpace(arg6, arg7, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 52
	// line 65
	// line 53
	if r != nil {
		goto L_040f
	}
	// line 57
	// line 55
	// line 57
L_025f:
	// line 46
	// line 50
	// line 55
	// line 63
	if 1 != nil {
		goto L_02b1
	}
	// line 55
	// line 70
	// line 57
	// line 56
	// line 57
L_02b1:
	// line 56
	// line 57
	v3 := r.run(arg1, arg2, arg3, arg4, arg5)
	_ = v3
L_032a:
	if 1 != nil {
		goto L_032a
	}
L_039a:
	if 1 != nil {
		goto L_039a
	}
	return
L_040f:
	// line 53
L_041e:
	// line 50
L_0425:
L_042a:
L_042f:
L_0434:
L_0439:
L_043e:
L_0445:
L_044a:
L_044f:
L_0454:
L_0459:
L_045e:
	return
	// line 48
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*TelemetryPool).Run.deferwrap1
// Source: internal/engines/codex/telemetry/pool.go:56 (VA: 0x1409ff2c0, Size: 64 bytes)
func _TelemetryPool_Run_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 56
	// line 65
	// line 194
	// line 195
	// line 198
	// line 56
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*TelemetryPool).run
// Source: internal/engines/codex/telemetry/pool.go:60 (VA: 0x1409f4a40, Size: 5056 bytes)
func (r *TelemetryPool) run(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 60
	// line 64
	// line 60
	// line 61
	v1 := new(struct{})
	_ = v1
	// line 62
	v2 := new(bool)
	_ = v2
	// line 64
	if arg5 != 13 {
		goto L_0285
	}
	// line 65
	// line 88
	// line 122
	// line 86
	// line 65
	goto L_07f8
L_0285:
	// line 67
	// line 68
	if 16 != nil {
		goto L_02fd
	}
	// line 67
	// line 72
	v3 := r.cache.RemoveMissing(1)
	_ = v3
	// line 73
	// line 74
	goto L_049f
L_02fd:
	// line 65
	// line 69
	// line 70
	v4 := r.finish(v1)
	_ = v4
	return
L_049c:
	// line 74
L_049f:
	// line 75
	// line 74
	// line 75
	v5 := strings.TrimSpace(3)
	_ = v5
	v6 := strings.EqualFold(v5, "off", 3)
	_ = v6
	if v6 == nil {
		goto L_0546
	}
	// line 74
	// line 88
	// line 74
	// line 75
	goto L_049c
L_0546:
	// line 76
	v7 := strings.TrimSpace(3)
	_ = v7
	v8 := strings.ToLower(v7, 3)
	_ = v8
	if 3 < 0 {
		goto L_0591
	}
	goto L_05d3
L_0591:
L_05d3:
	// line 74
	// line 88
	// line 74
	// line 76
	goto L_049c
	// line 79
	goto L_0642
L_063b:
L_0642:
	if 0 >= 0 {
		goto L_07f8
	}
	// line 80
	// line 79
	// line 80
	// line 88
	// line 79
	// line 80
	goto L_063b
	// line 81
	if 0 < nil {
		goto L_0762
	}
	goto L_0786
L_0762:
L_0786:
	// line 88
	// line 122
L_07f8:
	// line 86
	// line 87
	// line 86
	// line 92
	if arg5 != 13 {
		goto L_0864
	}
	goto L_0884
L_0864:
	// line 95
	// line 96
	// line 99
L_0884:
	// line 101
	v9 := context.WithTimeout(arg1, arg2, 5000000000)
	_ = v9
	// line 102
	// line 109
	// line 118
	v10 := new(struct{})
	_ = v10
	// line 119
	// line 122
	v11 := new(struct{})
	_ = v11
	// line 111
	// line 114
	// line 122
	goto L_09cc
L_09cc:
	// line 172
	// line 173
	goto L_0bc0
	// line 88
	v12 := r.finish(3, v10)
	_ = v12
	return
L_0b6c:
	// line 175
	// line 173
	// line 174
L_0bc0:
	// line 173
	// line 174
	var recv13 any
	v13 := recv13.Add(16, 1, 3, v10)
	_ = v13
	// line 175
	v14 := new(struct{})
	_ = v14
	goto L_0b6c
	goto L_0b6c
	// line 224
	v15 := v14.Wait(v10, 16, v1)
	_ = v15
	// line 226
	// line 46
	// line 63
	if 1 != nil {
		goto L_0d16
	}
	// line 70
L_0d16:
	// line 227
	if arg2 == nil {
		goto L_0d90
	}
	// line 228
	goto L_0e2d
L_0d90:
	// line 229
	goto L_0dc0
L_0dc0:
	if 0 == nil {
		goto L_0e22
	}
	// line 230
	goto L_0e2d
L_0e22:
	// line 244
L_0e2d:
	// line 233
	goto L_0e55
L_0e3c:
	// line 244
	// line 240
	// line 233
L_0e55:
	if 0 >= nil {
		goto L_1115
	}
	// line 234
	// line 239
	// line 267
	// line 239
	// line 233
	// line 239
	goto L_0f69
	// line 240
	// line 86
	// line 240
	goto L_0e3c
	// line 233
L_0f69:
	// line 240
	// line 239
	goto L_0e3c
	// line 235
	// line 236
	// line 237
	// line 236
	// line 237
	// line 236
	// line 237
	// line 244
	// line 239
	// line 233
	// line 240
	// line 237
	goto L_0e3c
L_1115:
	// line 244
	// line 267
	// line 244
	if arg5 != 13 {
		goto L_1164
	}
L_1164:
	// line 245
	// line 247
	// line 65
	// line 194
	// line 195
	// line 198
	// line 249
	v16 := r.finish(v1, 3)
	_ = v16
	return
	return
	// line 60
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*TelemetryPool).run.func1
// Source: internal/engines/codex/telemetry/pool.go:122 (VA: 0x1409ffb80, Size: 1728 bytes)
func _TelemetryPool_run_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 122
	// line 123
	// line 124
	goto L_0108
	// line 125
	// line 167
	// line 129
	// line 125
	// line 137
	// line 124
	// line 46
	// line 130
L_0108:
	// line 124
	// line 125
	// line 124
	// line 125
	// line 128
	// line 46
	// line 63
	// line 70
	// line 194
	// line 129
	goto L_01b4
	// line 267
	// line 129
	// line 267
	goto L_01b0
L_01b0:
	// line 129
L_01b4:
	// line 130
	// line 131
	// line 65
	// line 194
	// line 195
	// line 129
	// line 198
	// line 63
	// line 158
	// line 129
	// line 130
	// line 146
	// line 129
	// line 132
	if 0 != nil {
		goto L_060f
	}
	// line 137
	goto L_0312
	// line 138
	v1 := time.NewTimer(-1, 1)
	_ = v1
	// line 140
	// line 143
	// line 139
	// line 140
	// line 143
	// line 139
	// line 143
	// line 63
	// line 158
	// line 167
	// line 130
	// line 137
	// line 143
	goto L_040a
	// line 145
L_0312:
	// line 146
	var recv2 any
	v2 := recv2.Sub()
	_ = v2
	// line 147
	v3 := time.NewTimer()
	_ = v3
	// line 149
	// line 152
	// line 148
	// line 149
	// line 152
	// line 148
	// line 152
	// line 137
	// line 63
	// line 158
	// line 167
	// line 130
	// line 137
L_040a:
	// line 157
	// line 46
	// line 63
	// line 70
	// line 194
	// line 158
	// line 167
	// line 130
	// line 137
	// line 158
	goto L_0478
	// line 267
	// line 158
	// line 267
	goto L_0475
L_0475:
	// line 158
L_0478:
	// line 159
	// line 65
	// line 194
	// line 195
	// line 158
	// line 198
	// line 46
	// line 158
	// line 129
	// line 167
	// line 130
	// line 137
	// line 158
	// line 160
	// line 165
	// line 167
	// line 164
	// line 165
	// line 167
	// line 164
	// line 167
	goto L_05d9
	// line 141
	// line 86
	// line 89
	v4 := time.stopTimer(v1, -1, 1)
	_ = v4
	// line 142
	return
	// line 150
	// line 86
	// line 89
	v5 := time.stopTimer(v3, 1)
	_ = v5
	// line 151
	return
L_05d9:
	// line 166
	return
	// line 161
	return
L_060f:
	// line 133
	return
	// line 126
	return
	// line 170
	return
	// line 87
	return
	// line 122
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*TelemetryPool).run.func1.deferwrap1
// Source: internal/engines/codex/telemetry/pool.go:123 (VA: 0x140a00240, Size: 64 bytes)
func _TelemetryPool_run_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 123
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*TelemetryPool).run.func2
// Source: internal/engines/codex/telemetry/pool.go:175 (VA: 0x1409ff300, Size: 2112 bytes)
func _TelemetryPool_run_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 175
	// line 176
	// line 177
	goto L_00fc
L_00f4:
L_00fc:
	// line 178
	// line 46
	// line 63
	// line 70
	// line 179
	// line 180
	// line 179
	goto L_065a
	// line 267
	// line 179
	// line 186
	// line 187
	// line 65
	// line 194
	// line 195
	// line 198
	// line 189
	var recv1 any
	v1 := recv1.fetchSingleAccount()
	_ = v1
	// line 191
	// line 46
	// line 63
	if 1 != nil {
		goto L_02ed
	}
	// line 70
L_02ed:
	// line 192
	// line 189
	// line 193
	// line 194
	goto L_0352
L_0352:
	// line 196
	// line 197
	goto L_03a3
L_03a3:
	// line 198
	// line 218
	// line 203
	// line 194
	// line 198
	goto L_03d9
	// line 218
L_03d9:
	// line 200
	// line 201
	// line 212
	// line 202
	// line 203
	// line 204
	// line 205
	// line 204
	// line 205
	// line 206
	// line 205
	// line 206
	var recv2 any
	v2 := recv2.Add(60000000000, 900000000000)
	_ = v2
	// line 207
	// line 206
	// line 207
	// line 206
	// line 207
	// line 206
	// line 207
	v3 := v2.After()
	_ = v3
	// line 205
	if v3 == nil {
		goto L_04df
	}
	// line 208
	goto L_04f1
L_04df:
	// line 210
L_04f1:
	// line 211
	// line 218
	// line 194
	// line 211
	goto L_05cf
	// line 213
	var recv4 any
	v4 := recv4.Add(300000000000)
	_ = v4
	// line 214
	// line 218
	// line 194
L_05cf:
	// line 218
	var recv5 any
	v5 := recv5.publishAccountResultLocked()
	_ = v5
	// line 219
	// line 65
	// line 194
	// line 195
	// line 198
	// line 46
	// line 198
	goto L_00f4
L_065a:
	// line 180
	// line 181
	// line 182
	// line 181
	// line 182
	// line 181
	// line 182
	// line 183
	// line 65
	// line 194
	// line 195
	// line 198
	// line 46
	// line 198
	goto L_00f4
	// line 221
	return
	// line 205
	return
	// line 175
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*TelemetryPool).run.func2.deferwrap1
// Source: internal/engines/codex/telemetry/pool.go:176 (VA: 0x1409ffb40, Size: 64 bytes)
func _TelemetryPool_run_func2_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 176
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 176
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*TelemetryPool).fetchSingleAccount
// Source: internal/engines/codex/telemetry/pool.go:252 (VA: 0x1409f5e00, Size: 3520 bytes)
func (r *TelemetryPool) fetchSingleAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 252
	// line 254
	// line 252
	// line 253
	v1 := r.cache.ReadEpoch(arg3, arg4, arg5)
	_ = v1
	// line 254
	// line 253
	// line 258
	// line 259
	if arg3 != nil {
		goto L_00fe
	}
	v2 := strings.TrimSpace(arg3, r.store, arg5)
	_ = v2
	v3 := strings.EqualFold(v2, "off", 3, r.store, arg5)
	_ = v3
	if v3 == nil {
		goto L_01fd
	}
L_00fe:
	// line 260
	v4 := r.cache.CommitRead(arg3, arg4, v1)
	_ = v4
	// line 261
	return
L_01fd:
	// line 264
	v5 := context.WithTimeout(arg1, arg2, 5000000000, 7, "account_unavailable", 19)
	_ = v5
	// line 265
	// line 267
	// line 270
	goto L_02a5
L_02a5:
	if 0 == nil {
		goto L_02b5
	}
	// line 272
	// line 270
	goto L_02e5
L_02b5:
	// line 271
	if v5 != nil {
		goto L_02c3
	}
	goto L_02e5
L_02c3:
	v6 := errors.Is(v5, arg4, 19)
	_ = v6
	// line 270
	// line 272
L_02e5:
	// line 271
	if v6 != nil {
		goto L_0327
	}
	// line 272
	if v5 != nil {
		goto L_02f2
	}
	goto L_0323
L_02f2:
	v7 := strings.ToLower(arg4, 19)
	_ = v7
	// line 1264
	v8 := strings.Index(v7, "deadline exceeded", 17, arg4, 19)
	_ = v8
	// line 63
	// line 291
L_0323:
	// line 271
	if "deadline exceeded" == nil {
		goto L_032e
	}
L_0327:
	goto L_0330
L_032e:
L_0330:
	// line 276
	// line 285
	if 0 == nil {
		goto L_03a2
	}
	// line 286
	// line 287
	// line 288
	// line 287
	// line 288
	// line 287
	// line 288
L_03a2:
	// line 292
	// line 276
	// line 291
	goto L_0589
	// line 281
	// line 69
	v9 := new(struct{})
	_ = v9
	// line 281
	// line 69
	goto L_0455
L_0455:
	// line 70
	goto L_04bc
L_04bc:
	// line 282
	// line 278
	if v5 == nil {
		goto L_0507
	}
	goto L_0589
L_0507:
	// line 69
	// line 281
	// line 283
	// line 65
	goto L_055f
L_055f:
	// line 292
	// line 276
	// line 291
L_0589:
	// line 58
	if v9 != nil {
		goto L_05a5
	}
	// line 291
	goto L_06aa
L_05a5:
	// line 61
	v10 := new(struct{})
	_ = v10
	// line 62
	var recv11 any
	v11 := recv11.Clone(14, 4, v5)
	_ = v11
	goto L_067d
L_067d:
	// line 292
	// line 276
	// line 332
	// line 304
	// line 291
L_06aa:
	// line 292
	// line 291
	// line 292
	// line 293
	// line 295
	v12 := r.cache.CurrentEpoch(arg3, arg4, v1, r, v5)
	_ = v12
	if v12 == nil {
		goto L_0b73
	}
	// line 299
	// line 301
	if arg2 == nil {
		goto L_07d3
	}
	// line 276
	// line 301
	if 0 != nil {
		goto L_07d3
	}
	// line 302
	// line 303
	// line 332
	// line 317
	// line 303
	goto L_0881
L_07d3:
	// line 304
	if v5 == nil {
		goto L_07e7
	}
	// line 306
	// line 304
	goto L_0802
L_07e7:
L_0802:
	// line 305
	// line 306
	// line 307
	// line 308
	// line 310
	// line 312
	// line 313
L_0881:
	// line 317
	goto L_08c8
L_08c8:
	goto L_0912
	// line 332
	// line 320
L_0912:
	// line 317
	if 0 == nil {
		goto L_0947
	}
	// line 318
	v13 := r.cache.CommitRead(arg3, arg4, v1)
	_ = v13
	goto L_099b
L_0947:
	// line 320
	v14 := r.cache.CommitRead(arg3, arg4, v1)
	_ = v14
	if v14 != nil {
		goto L_099b
	}
	// line 321
	// line 322
L_099b:
	// line 327
	if 10 == 22 {
		goto L_09aa
	}
	goto L_09c5
L_09aa:
L_09c5:
	if "superseded" != nil {
		goto L_09f5
	}
	if 10 == 17 {
		goto L_09d8
	}
	goto L_09f1
L_09d8:
L_09f1:
	if "superseded" == nil {
		goto L_0a62
	}
L_09f5:
	// line 328
	// line 65
	goto L_0a54
L_0a54:
	// line 328
	goto L_0a66
L_0a62:
L_0a66:
	// line 331
	// line 332
	v15 := errors.As(v5, 16, 8)
	_ = v15
	// line 334
	return
L_0b73:
	// line 296
	return
	// line 255
	return
	return
	// line 252
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*TelemetryPool).publishAccountResultLocked
// Source: internal/engines/codex/telemetry/pool.go:337 (VA: 0x1409f6bc0, Size: 928 bytes)
func (r *TelemetryPool) publishAccountResultLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 337
	// line 338
	// line 346
	if arg5 > 7 {
		goto L_00f3
	}
	// line 344
	if arg5 != 6 {
		goto L_0093
	}
	// line 345
	goto L_013d
L_0093:
	// line 338
	// line 346
	if arg5 != 7 {
		goto L_013d
	}
	// line 347
	goto L_013d
	// line 339
	// line 340
	// line 341
	// line 342
	goto L_013d
L_00f3:
	// line 348
	// line 349
	goto L_013d
	// line 350
	if 7234307559156244835 != 13 {
		goto L_013d
	}
	// line 351
L_013d:
	// line 346
	// line 353
	// line 354
	// line 353
	// line 356
	// line 353
	// line 354
	// line 355
	// line 356
	// line 357
	// line 358
	// line 359
	// line 355
	// line 362
	return
	// line 337
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*TelemetryPool).PollAccount
// Source: internal/engines/codex/telemetry/pool.go:365 (VA: 0x1409f6f60, Size: 1664 bytes)
// Recovered signature: func(context.Context, string) (*CodexQuotaData, error)
func (r *TelemetryPool) PollAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 365
	// line 367
	// line 365
	// line 366
	v1 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 367
	// line 366
	// line 371
	v3 := context.WithTimeout(arg1, arg2, 5000000000, arg3, arg4, arg5)
	_ = v3
	// line 372
	// line 374
	// line 375
	goto L_0128
L_0128:
	if 0 == nil {
		goto L_0138
	}
	// line 379
	// line 375
	goto L_016c
L_0138:
	if v3 != nil {
		goto L_0149
	}
	goto L_016c
L_0149:
	v4 := errors.Is(v3, arg5)
	_ = v4
	// line 379
L_016c:
	// line 375
	if v4 != nil {
		goto L_043f
	}
	// line 379
	if v3 == nil {
		goto L_018c
	}
	// line 380
	goto L_019d
L_018c:
	// line 379
L_019d:
	// line 381
	// line 69
	v5 := new(struct{})
	_ = v5
	goto L_01fc
L_01fc:
	// line 70
	goto L_029c
L_029c:
	// line 383
	return
	// line 386
	// line 61
	v6 := new(struct{})
	_ = v6
	// line 62
	var recv7 any
	v7 := recv7.Clone(4, arg5)
	_ = v7
	goto L_03ad
L_03ad:
	// line 387
	goto L_03ea
L_03ea:
	// line 388
	v8 := r.cache.Set(v2, v6, 4, arg5)
	_ = v8
	// line 389
	return
L_043f:
	// line 376
	// line 69
	v9 := new(struct{})
	_ = v9
	goto L_049d
L_049d:
	// line 70
	goto L_053c
L_053c:
	// line 69
	// line 70
	// line 65
	// line 377
	return
	// line 65
	// line 368
	return
	return
	// line 365
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*TelemetryPool).finish
// Source: internal/engines/codex/telemetry/pool.go:392 (VA: 0x1409f75e0, Size: 384 bytes)
func (r *TelemetryPool) finish(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 392
	// line 393
	// line 392
	// line 393
	if arg1 == nil {
		goto L_0094
	}
	// line 394
	v1 := r.cache.SaveToDisk(arg1, arg2, arg5)
	_ = v1
	// line 396
L_0094:
	v2 := r.cache.PruneDailyLogs(arg1, arg5)
	_ = v2
	// line 397
	// line 398
L_00ff:
	if arg1 != nil {
		goto L_00ff
	}
	return
	// line 392
	goto L_0000
	return
}
