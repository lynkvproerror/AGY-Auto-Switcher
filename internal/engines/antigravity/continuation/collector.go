// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/continuation/collector.go).
package continuation

import (
	"as-auto-switcher/internal/engines/antigravity/connector"
	"database/sql"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.ScanContinuationTargets
// Source: internal/engines/antigravity/continuation/collector.go:90 (VA: 0x1405c6d60, Size: 15008 bytes)
func ScanContinuationTargets(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 90
	// line 91
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 92
	// line 91
	// line 771
	// line 93
	// line 94
	return
	// line 96
	v2 := resolveUserHomeDir("0", arg5)
	_ = v2
	// line 97
	goto L_0171
	// line 98
	// line 131
	v3 := filepath.join(v1, 4, arg5)
	_ = v3
L_0171:
	// line 101
	// line 105
	// line 267
	// line 106
	// line 107
	v4 := time.Now(v3, 4)
	_ = v4
	// line 109
	// line 112
	// line 109
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 109
	// line 110
	v5 := v4.Add(-300000000000, 59453308800)
	_ = v5
	// line 112
	v6 := os.ReadDir(v3, -300000000000, v4, 59453308800)
	_ = v6
	// line 113
	if -300000000000 != nil {
		goto L_0325
	}
	// line 112
	// line 117
L_02c1:
	if -300000000000 != nil {
		goto L_02c1
	}
	// line 118
	goto L_0450
L_0325:
	// line 114
	if -300000000000 == nil {
		goto L_0334
	}
L_0334:
	// line 26
	v7 := fmt.errorf("failed reading conversations dir: %w", 36, 1, 59453308800)
	_ = v7
	if v7 != nil {
		goto L_03a1
	}
	// line 31
	// line 65
	// line 114
L_03a1:
	return
	// line 102
	return
L_0439:
	// line 118
L_0450:
	// line 119
	// line 122
	// line 21
	goto L_04c4
L_04c4:
	// line 507
	// line 125
	if 0 != nil {
		goto L_0533
	}
	// line 21
	goto L_0500
L_0500:
	// line 507
	// line 127
	if 0 == nil {
		goto L_0439
	}
	// line 128
	// line 21
	// line 109
	if 7809654264755807278 != nil {
		goto L_0556
	}
	// line 21
	// line 1127
	goto L_0556
L_0533:
	// line 126
	// line 1127
	// line 21
	// line 109
	// line 21
L_0556:
	// line 134
	v8 := strings.TrimSpace()
	_ = v8
	// line 135
	// line 506
	// line 514
	var recv9 any
	v9 := recv9.find()
	_ = v9
	// line 135
	if v9 == nil {
		goto L_0439
	}
	// line 139
	// line 140
	// line 139
	// line 144
	// line 145
	// line 507
	// line 145
	goto L_06b0
	// line 146
	v10 := new(struct{})
	_ = v10
	goto L_0650
L_0650:
	// line 147
	// line 507
	// line 147
	goto L_06ad
	// line 507
L_06ad:
	// line 147
L_06b0:
	// line 149
	if 0 == nil {
		goto L_0706
	}
	// line 153
	// line 154
	goto L_0439
L_0706:
	// line 150
	// line 151
	goto L_0439
	// line 160
	// line 161
	goto L_084a
L_080d:
L_084a:
	// line 162
	// line 163
	// line 162
	// line 163
	var recv11 any
	v11 := recv11.After()
	_ = v11
	if v11 == nil {
		goto L_08d8
	}
	// line 164
	// line 163
	goto L_0922
L_08d8:
	// line 170
	// line 161
	// line 166
	// line 163
	goto L_094e
L_0922:
	// line 164
	// line 170
	// line 161
	// line 166
L_094e:
	// line 167
	v12 := v5.Before()
	_ = v12
	if v12 == nil {
		goto L_09b7
	}
	// line 161
	// line 168
	goto L_080d
L_09b7:
	// line 170
	if 0 < 0 {
		goto L_09d9
	}
	// line 171
	// line 170
	goto L_09f2
L_09d9:
L_09f2:
	// line 171
	// line 170
	goto L_0a26
L_0a26:
	// line 171
	// line 170
	// line 171
	v13 := strings.ToLower(1)
	_ = v13
	// line 161
	// line 171
	goto L_080d
	// line 174
	// line 176
	goto L_0b56
L_0b2c:
	// line 182
L_0b56:
	// line 176
	// line 177
	v14 := strings.TrimSpace()
	_ = v14
	// line 178
	// line 176
	// line 179
	goto L_0b2c
	// line 177
	// line 181
	v15 := strings.ToLower()
	_ = v15
	// line 182
	goto L_0b2c
	// line 183
	// line 184
	if 0 < nil {
		goto L_0c82
	}
	goto L_0ce2
L_0c82:
	// line 176
	// line 184
	goto L_0ce2
L_0ce2:
	goto L_0d24
L_0d24:
	goto L_0b2c
	// line 188
	if 0 != nil {
		goto L_0d85
	}
	// line 189
	return
L_0d85:
	// line 193
	v16 := strings.TrimSpace()
	_ = v16
	// line 194
	// line 193
	// line 471
	v17 := filepath.Dir(v3)
	_ = v17
	// line 195
	// line 131
	v18 := filepath.join(v17, 2)
	_ = v18
	// line 196
	v19 := isFile(v18, 2)
	_ = v19
	if v19 == nil {
		goto L_0e3e
	}
	// line 197
	goto L_0efa
L_0e3e:
	// line 771
	// line 198
	goto L_0efa
	// line 199
	v20 := resolveUserHomeDir(v16, "0")
	_ = v20
	// line 200
	goto L_0efa
	// line 201
	// line 131
	v21 := filepath.join(v16, 4)
	_ = v21
L_0efa:
	// line 207
	goto L_0ff6
	// line 206
	// line 207
	v22 := isFile()
	_ = v22
	if v22 != nil {
		goto L_0f2d
	}
	goto L_0ff6
L_0f2d:
	// line 93
	// line 180
	v23 := filepath.replaceStringByte(92, 47)
	_ = v23
	// line 208
	v24 := fmt.Sprintf("file:%s?mode=ro&_busy_timeout=500", 33, 92, 1)
	_ = v24
	// line 209
	v25 := sql.Open("sqlite", 6, v24, 1)
	_ = v25
	// line 210
	goto L_0ff6
	if 0 == nil {
		goto L_0ff2
	}
	// line 212
	goto L_0ff6
L_0ff2:
L_0ff6:
	// line 216
L_1028:
	if 0 != nil {
		goto L_1028
	}
	// line 217
	// line 228
	if 0 < 15 {
		goto L_10cf
	}
	goto L_10f3
L_10cf:
	// line 221
L_10f3:
	// line 228
	goto L_1138
L_110d:
	// line 221
	// line 228
L_1138:
	// line 229
	v26 := strings.ToLower()
	_ = v26
	// line 230
	goto L_11f7
	// line 506
	// line 514
	var recv27 any
	v27 := recv27.find()
	_ = v27
	// line 230
L_11f7:
	if 1 == nil {
		goto L_1218
	}
	// line 228
	// line 231
	goto L_110d
L_1218:
	// line 233
	// line 218
	// line 233
	goto L_1497
	// line 221
	v28 := querySummaryMeta()
	_ = v28
	// line 222
	// line 233
L_1497:
	// line 237
	// line 234
	// line 233
	// line 234
	// line 237
	v29 := v4.Sub()
	_ = v29
	// line 238
	if 310000000000 >= 10000000000 {
		goto L_1588
	}
	// line 228
	// line 239
	goto L_110d
L_1588:
	// line 241
	v30 := new(struct{})
	_ = v30
	// line 242
	goto L_15c3
L_15c3:
	// line 243
	// line 241
	if 0 < 0 {
		goto L_161d
	}
	// line 245
	// line 241
	goto L_1649
L_161d:
	// line 245
	// line 241
L_1649:
	// line 245
	// line 241
	// line 245
	// line 241
	// line 245
	// line 228
	// line 245
	goto L_110d
	// line 228
	// line 235
	goto L_110d
	// line 248
	if 0 == nil {
		goto L_1855
	}
	// line 253
	v31 := sort.SliceStable()
	_ = v31
	// line 262
L_1775:
	if 0 != nil {
		goto L_1775
	}
	// line 264
L_17e7:
	if 0 != nil {
		goto L_17e7
	}
	// line 267
	goto L_18f8
L_1855:
	// line 249
	if 0 == nil {
		goto L_189b
	}
L_189b:
	return
L_18cc:
	// line 267
L_18f8:
	// line 268
	// line 218
	if 0 == nil {
		goto L_1a8d
	}
	// line 268
	goto L_1be7
L_1a8d:
	// line 221
	v32 := querySummaryMeta(_ScanContinuationTargets_deferwrap1)
	_ = v32
	// line 222
	// line 268
L_1be7:
	// line 273
	// line 272
	// line 269
	// line 268
	// line 269
	// line 267
	// line 270
	goto L_18cc
	// line 272
	if _ScanContinuationTargets_deferwrap1 == nil {
		goto L_1d32
	}
	// line 273
	v33 := v4.Sub(16)
	_ = v33
	// line 274
	if 310000000000 >= 10000000000 {
		goto L_1d32
	}
	// line 267
	// line 275
	goto L_18cc
L_1d32:
	// line 279
	v34 := inspectLatestStep(v3, 16)
	_ = v34
	// line 280
	v35 := classifyInterruptedReason()
	_ = v35
	// line 281
	// line 267
	// line 282
	goto L_18cc
	// line 280
	// line 285
	goto L_1f14
L_1f14:
	// line 286
	v36 := parseWorkspaceProject()
	_ = v36
	// line 287
	v37 := ExtractConversationModelMetadata(v3)
	_ = v37
	// line 294
	// line 289
	// line 290
	// line 291
	// line 292
	// line 293
	// line 294
	// line 297
	goto L_2075
	// line 506
	// line 514
	var recv38 any
	v38 := recv38.find()
	_ = v38
	// line 300
	// line 297
	// line 294
L_2075:
	// line 297
	// line 312
	goto L_20b8
L_20b8:
	goto L_18cc
	// line 298
	// line 299
	// line 300
	// line 298
	if _ScanContinuationTargets_deferwrap1 < 16 {
		goto L_2273
	}
	// line 302
	// line 298
	goto L_22a2
L_2273:
	// line 302
	// line 298
L_22a2:
	// line 302
	// line 298
	// line 302
	// line 303
	v39 := collectAncestorChain(16)
	_ = v39
	// line 304
	goto L_244f
L_242c:
L_244f:
	// line 305
	// line 306
	goto L_242c
	// line 307
	// line 308
	if 16 < nil {
		goto L_265b
	}
	goto L_2674
L_265b:
L_2674:
	goto L_242c
	// line 304
	goto L_18cc
	// line 317
	// line 318
	// line 344
	// line 345
	goto L_287a
L_2854:
L_287a:
	// line 346
	// line 345
	// line 346
	// line 345
	// line 347
	goto L_2854
	// line 349
	// line 350
	if 0 < 16 {
		goto L_2997
	}
	goto L_29b0
L_2997:
L_29b0:
	// line 345
	// line 350
	goto L_2854
	// line 352
	v40 := sort.SliceStable(1)
	_ = v40
	// line 359
	// line 360
	goto L_2b66
L_2b15:
	// line 361
	// line 360
L_2b66:
	if 16 <= nil {
		goto L_2cf5
	}
	// line 361
	if 16 >= nil {
		goto L_2c6b
	}
	// line 360
	// line 361
	// line 360
L_2c6b:
	// line 361
	// line 360
	// line 361
	goto L_2b15
L_2cf5:
	// line 360
	// line 364
	// line 365
	goto L_2d4f
L_2d32:
L_2d4f:
	if 16 <= nil {
		goto L_2f05
	}
	// line 366
	// line 365
	// line 366
	goto L_2d32
	// line 367
	goto L_2e48
L_2e48:
	goto L_2d32
L_2f05:
	// line 371
	// line 372
	goto L_2f9b
L_2f32:
	// line 378
	// line 372
L_2f9b:
	if 16 <= nil {
		goto L_32c5
	}
	// line 373
	// line 372
	// line 373
	// line 377
	v41 := ExtractConversationModelMetadata(v3, 16)
	_ = v41
	// line 378
	// line 381
	v42 := parseWorkspaceProject(16)
	_ = v42
	// line 387
	// line 378
	// line 380
	// line 381
	// line 382
	// line 383
	// line 384
	// line 374
	// line 377
	// line 385
	// line 387
	// line 378
	// line 374
	if 0 < 0 {
		goto L_3232
	}
	// line 378
	// line 374
	goto L_324e
L_3232:
	// line 378
L_324e:
	// line 372
	// line 378
	// line 372
	// line 378
	goto L_2f32
L_32c5:
	// line 391
	v43 := sort.SliceStable(1, 16)
	_ = v43
	// line 395
	// line 396
	goto L_33a0
L_3352:
	// line 397
	// line 396
L_33a0:
	if 0 <= nil {
		goto L_351c
	}
	// line 397
	if 0 >= 16 {
		goto L_3494
	}
	// line 396
	// line 397
	// line 396
L_3494:
	// line 397
	// line 396
	// line 397
	goto L_3352
L_351c:
	// line 396
	// line 401
	// line 402
	// line 360
	// line 402
	goto L_3590
L_3590:
	// line 403
	if 0 < nil {
		goto L_35f0
	}
	goto L_3615
L_35f0:
L_3615:
	// line 404
	if 0 < nil {
		goto L_3690
	}
	goto L_36b5
L_3690:
L_36b5:
	// line 406
	// line 407
	// line 408
	goto L_37ce
L_37ae:
L_37ce:
	if 0 <= nil {
		goto L_39db
	}
	// line 409
	// line 408
	// line 409
	v44 := strings.TrimSpace()
	_ = v44
	// line 410
	// line 409
	// line 410
	// line 408
	// line 411
	goto L_37ae
	// line 413
	// line 415
	// line 414
	// line 415
	goto L_391e
L_391e:
	// line 408
	// line 415
	goto L_37ae
L_39db:
	// line 418
	if 0 == nil {
		goto L_3a22
	}
L_3a22:
	return
	return
	// line 90
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.ScanContinuationTargets.deferwrap1
// Source: internal/engines/antigravity/continuation/collector.go:212 (VA: 0x1405d32a0, Size: 64 bytes)
func _ScanContinuationTargets_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 212
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.ScanContinuationTargets.func1
// Source: internal/engines/antigravity/continuation/collector.go:217 (VA: 0x1405d2fa0, Size: 768 bytes)
func _ScanContinuationTargets_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 217
	// line 218
	// line 217
	// line 218
	// line 221
	v1 := querySummaryMeta(arg0, arg1, arg5)
	_ = v1
	// line 222
	// line 223
	return
	// line 219
	return
	// line 217
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.ScanContinuationTargets.func2
// Source: internal/engines/antigravity/continuation/collector.go:253 (VA: 0x1405d2e80, Size: 288 bytes)
func _ScanContinuationTargets_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 253
	// line 254
	if arg0 >= nil {
		goto L_00e5
	}
	// line 253
	// line 254
	if arg1 >= nil {
		goto L_00db
	}
	// line 253
	// line 254
	var recv1 any
	v1 := recv1.Equal()
	_ = v1
	if v1 == nil {
		goto L_00a1
	}
	// line 257
	return
L_00a1:
	// line 255
	var recv2 any
	v2 := recv2.After()
	_ = v2
	return
L_00db:
	// line 254
L_00e5:
	// line 253
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.ScanContinuationTargets.func3
// Source: internal/engines/antigravity/continuation/collector.go:318 (VA: 0x1405d2bc0, Size: 704 bytes)
func _ScanContinuationTargets_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 318
	// line 319
	// line 318
	// line 319
	// line 322
	// line 325
	goto L_0160
	// line 319
	// line 320
	return
	// line 333
	// line 335
	// line 334
L_0160:
	// line 325
	// line 326
	// line 327
	// line 326
	// line 327
	goto L_0227
	// line 506
	// line 514
	var recv1 any
	v1 := recv1.find()
	_ = v1
	// line 327
	// line 330
	// line 327
	goto L_0227
L_0227:
	if 1 != nil {
		goto L_0258
	}
	// line 330
L_0258:
	// line 337
	// line 338
	return
	// line 318
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.ScanContinuationTargets.func4
// Source: internal/engines/antigravity/continuation/collector.go:352 (VA: 0x1405d2b00, Size: 192 bytes)
func _ScanContinuationTargets_func4(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 352
	// line 353
	if arg0 >= nil {
		goto L_0086
	}
	// line 352
	// line 353
	if arg1 >= nil {
		goto L_0081
	}
	// line 354
	return
	// line 356
	var recv1 any
	v1 := recv1.After()
	_ = v1
	return
L_0081:
	// line 353
L_0086:
	// line 352
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.ScanContinuationTargets.func5
// Source: internal/engines/antigravity/continuation/collector.go:391 (VA: 0x1405d2ac0, Size: 64 bytes)
func _ScanContinuationTargets_func5(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 391
	// line 392
	if arg0 >= nil {
		goto L_0035
	}
	// line 391
	// line 392
	if arg1 >= nil {
		goto L_0030
	}
	return
L_0030:
L_0035:
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.querySummaryMeta
// Source: internal/engines/antigravity/continuation/collector.go:424 (VA: 0x1405ca800, Size: 2560 bytes)
func querySummaryMeta(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 424
	// line 425
	// line 426
	if arg0 == nil {
		goto L_00b2
	}
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 425
L_00b2:
	// line 427
	return
	// line 430
	// line 431
	// line 433
	// line 431
	v2 := arg0.QueryRow("SELECT parent_conversation_id, workspace_uris, killed, last_modified_time, status, not_fully_idle FROM conversation_summaries WHERE conversation_id = ? LIMIT 1", 159, arg3, 1)
	_ = v2
	// line 434
	v3 := v2.Scan(6, 16, 1)
	_ = v3
	// line 435
	if v3 != nil {
		goto L_036b
	}
	// line 436
	// line 437
	// line 438
	// line 1033
	// line 438
	// line 1033
	// line 1036
	// line 1037
	// line 438
	goto L_0336
	// line 1033
	// line 1034
	// line 438
	goto L_0336
L_0336:
	v4 := strings.TrimSpace(1)
	_ = v4
	// line 439
	v5 := parseSQLiteBool(16, 1)
	_ = v5
	goto L_055e
L_036b:
	// line 440
	v6 := errors.Is(v5, 1)
	_ = v6
	if v6 != nil {
		goto L_095b
	}
	// line 444
	// line 446
	// line 444
	v7 := arg0.QueryRow("SELECT parent_conversation_id, workspace_uris, killed, last_modified_time FROM conversation_summaries WHERE conversation_id = ? LIMIT 1", 135, 1)
	_ = v7
	// line 447
	v8 := v7.Scan(4, 1)
	_ = v8
	// line 448
	if v8 != nil {
		goto L_0474
	}
	// line 449
	goto L_055e
L_0474:
	// line 450
	v9 := errors.Is(v8, 1)
	_ = v9
	if v9 != nil {
		goto L_0901
	}
	// line 454
	// line 456
	// line 454
	v10 := arg0.QueryRow("SELECT parent_conversation_id, workspace_uris, killed FROM conversation_summaries WHERE conversation_id = ? LIMIT 1", 115, 1)
	_ = v10
	// line 457
	v11 := v10.Scan(3, 1)
	_ = v11
	// line 458
	if v11 != nil {
		goto L_08a6
	}
	// line 461
L_055e:
	// line 465
	// line 1033
	// line 465
	// line 1033
	// line 1036
	// line 1037
	// line 465
	goto L_05c1
	// line 1033
	// line 1034
	// line 465
	goto L_05c1
L_05c1:
	v12 := strings.TrimSpace(1)
	_ = v12
	// line 466
	// line 1033
	// line 466
	// line 1033
	// line 1036
	// line 1037
	// line 466
	goto L_0636
	// line 1033
	// line 1034
	// line 466
	goto L_0636
L_0636:
	// line 467
	v13 := parseSQLiteBool(16, 1)
	_ = v13
	// line 469
	// line 470
	// line 469
	// line 470
	// line 484
	// line 485
	// line 1364
	// line 1665
	// line 486
	// line 1369
	// line 222
	// line 486
	// line 487
	goto L_084c
	// line 470
	// line 471
	// line 472
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 472
	// line 473
	// line 470
	goto L_084c
	// line 479
	if 59453308800 != nil {
		goto L_084c
	}
	// line 480
	v14 := parseSQLiteTimestamp(1)
	_ = v14
	// line 481
	// line 482
	goto L_084c
	// line 470
	// line 474
	if 59453308800 != nil {
		goto L_084c
	}
	// line 475
	v15 := parseSQLiteTimestamp(1)
	_ = v15
	// line 476
	// line 477
L_084c:
	// line 492
	return
L_08a6:
	// line 459
	return
L_0901:
	// line 451
	return
L_095b:
	// line 441
	return
	// line 424
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.inspectLatestStep
// Source: internal/engines/antigravity/continuation/collector.go:497 (VA: 0x1405cb200, Size: 1792 bytes)
func inspectLatestStep(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 497
	// line 500
	// line 497
	// line 498
	// line 499
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 500
	if arg1 != nil {
		goto L_00ad
	}
	goto L_00e5
L_00ad:
	goto L_00e5
	// line 68
	v2 := strings.IndexAny(v1, "/\\", 2, arg4, arg5)
	_ = v2
	// line 1264
	// line 504
	// line 1264
L_00e5:
	// line 500
	if 1 != nil {
		goto L_00ff
	}
	// line 1264
	v3 := strings.Index(v1, "..", 2, arg4, arg5)
	_ = v3
	// line 63
	// line 500
	if v3 < nil {
		goto L_0145
	}
L_00ff:
	// line 501
	return
L_0145:
	// line 504
	s4 := v1 + ".db" + 3 + arg5 + arg6 + arg7
	_ = s4
	// line 131
	v5 := filepath.join(s4, 2, ".db", 3, arg5)
	_ = v5
	// line 505
	v6 := isFile(v5, 2, ".db", 3, arg5)
	_ = v6
	if v6 == nil {
		goto L_065e
	}
	// line 93
	// line 180
	v7 := filepath.replaceStringByte(v5, 92, 47, 3, arg5)
	_ = v7
	// line 509
	v8 := fmt.Sprintf("file:%s?mode=ro&_busy_timeout=500", 33, 92, 1, arg5)
	_ = v8
	// line 510
	v9 := sql.Open("sqlite", 6, v8, 1, arg5)
	_ = v9
	// line 511
	if v9 != nil {
		goto L_029a
	}
	// line 512
	return
L_029a:
	// line 510
	// line 514
	// line 516
	// line 517
	// line 518
	// line 519
	// line 520
	v10 := v9.QueryRow("SELECT idx, step_type, status, step_payload, error_details FROM steps ORDER BY idx DESC LIMIT 1", 95)
	_ = v10
	// line 522
	v11 := v10.Scan(5, 16)
	_ = v11
	// line 523
	if v11 != nil {
		goto L_0606
	}
	// line 527
	// line 528
	// line 529
	// line 531
	// line 532
	// line 534
	// line 535
	// line 537
	// line 1044
	// line 537
	// line 1044
	// line 1045
	// line 537
	goto L_0517
	// line 1049
	goto L_0509
	// line 1044
	// line 1047
	// line 1048
	// line 537
	goto L_0517
	// line 1044
	goto L_0509
L_0509:
	// line 1049
L_0517:
	// line 537
	// line 538
	// line 1044
	// line 538
	// line 1044
	// line 1045
	// line 538
	goto L_0596
	// line 1044
	// line 1047
	// line 1048
	// line 538
	goto L_0596
L_0596:
	// line 539
	return
L_0606:
	// line 524
	return
L_065e:
	// line 506
	return
	return
	// line 497
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.inspectLatestStep.deferwrap1
// Source: internal/engines/antigravity/continuation/collector.go:514 (VA: 0x1405d32e0, Size: 64 bytes)
func _inspectLatestStep_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 514
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.SnapshotMaxCLIStepIndices
// Source: internal/engines/antigravity/continuation/collector.go:545 (VA: 0x1405cb900, Size: 928 bytes)
func SnapshotMaxCLIStepIndices(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 545
	// line 548
	// line 546
	// line 547
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 548
	// line 547
	// line 551
	v2 := os.ReadDir(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 552
	if arg3 != nil {
		goto L_0070
	}
	// line 555
	goto L_00a9
L_0070:
	// line 553
	return
	// line 549
	return
L_0092:
	// line 555
L_00a9:
	// line 556
	// line 559
	// line 21
	goto L_0124
L_0124:
	// line 507
	// line 560
	if 0 == nil {
		goto L_0092
	}
	// line 559
	// line 1127
	// line 21
	// line 109
	// line 21
	// line 563
	// line 559
	// line 563
	v3 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v3
	// line 564
	// line 506
	// line 514
	var recv4 any
	v4 := recv4.find()
	_ = v4
	// line 564
	if v4 == nil {
		goto L_0092
	}
	// line 567
	// line 131
	v5 := filepath.join(v4, 2)
	_ = v5
	// line 93
	// line 180
	v6 := filepath.replaceStringByte(v5, 92, 47)
	_ = v6
	// line 568
	v7 := fmt.Sprintf("file:%s?mode=ro&_busy_timeout=500", 33, 92, 1)
	_ = v7
	// line 569
	v8 := sql.Open("sqlite", 6, v7, 1)
	_ = v8
	// line 570
	if v8 == nil {
		goto L_0092
	}
	// line 569
	// line 573
	// line 574
	v9 := v8.QueryRow("SELECT MAX(idx) FROM steps", 26)
	_ = v9
	v10 := v9.Scan(1)
	_ = v10
	// line 575
	v11 := v8.Close(1)
	_ = v11
	// line 576
	if v10 != nil {
		goto L_0092
	}
	// line 577
	goto L_0092
	// line 580
	return
	// line 545
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.InspectCLIQuotaFailures
// Source: internal/engines/antigravity/continuation/collector.go:586 (VA: 0x1405cbca0, Size: 4832 bytes)
func InspectCLIQuotaFailures(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 586
	// line 593
	// line 586
	// line 592
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 593
	// line 592
	// line 596
	v2 := os.ReadDir(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 597
	if arg3 != nil {
		goto L_01f7
	}
	// line 596
	// line 604
	v3 := time.Now(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 1369
	// line 221
	// line 227
	if arg3 >= nil {
		goto L_011b
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_011b:
	// line 222
	// line 604
	// line 605
	v4 := v3.Add(-300000000000, 59453308800, arg5)
	_ = v4
	// line 607
L_0193:
	if arg3 != nil {
		goto L_0193
	}
	// line 608
	goto L_03b0
L_01f7:
	// line 596
	// line 91
	v5 := os.underlyingErrorIs(-300000000000, 3, arg5)
	_ = v5
	// line 598
	if v5 != nil {
		goto L_0313
	}
	// line 601
	// line 597
	// line 601
	if -300000000000 == nil {
		goto L_024b
	}
	goto L_024e
L_024b:
L_024e:
	// line 26
	v6 := fmt.errorf("failed reading CLI conversations dir: %w", 40, 1, arg5)
	_ = v6
	if v6 != nil {
		goto L_02c1
	}
	// line 31
	// line 65
	// line 601
L_02c1:
	return
L_0313:
	// line 599
	return
	// line 594
	return
L_0399:
	// line 608
L_03b0:
	// line 609
	// line 612
	// line 21
	goto L_0424
L_0424:
	// line 507
	// line 615
	if 0 != nil {
		goto L_0494
	}
	// line 21
	goto L_0460
L_0460:
	// line 507
	// line 617
	// line 618
	// line 21
	// line 109
	if 7809654264755807278 != nil {
		goto L_04b7
	}
	// line 21
	// line 1127
	goto L_04b7
L_0494:
	// line 616
	// line 1127
	// line 21
	// line 109
	// line 21
L_04b7:
	// line 623
	v7 := strings.TrimSpace()
	_ = v7
	// line 624
	// line 506
	// line 514
	var recv8 any
	v8 := recv8.find()
	_ = v8
	// line 624
	if v8 == nil {
		goto L_0399
	}
	// line 627
	// line 628
	// line 627
	// line 631
	// line 632
	// line 507
	// line 632
	goto L_0610
	// line 633
	v9 := new(struct{})
	_ = v9
	goto L_05b0
L_05b0:
	// line 634
	// line 507
	// line 634
	goto L_060d
	// line 507
L_060d:
	// line 634
L_0610:
	// line 636
	if 0 == nil {
		goto L_0666
	}
	// line 640
	// line 641
	goto L_0399
L_0666:
	// line 637
	// line 638
	goto L_0399
	// line 646
	goto L_0733
L_06f6:
L_0733:
	// line 647
	// line 648
	// line 647
	// line 648
	var recv10 any
	v10 := recv10.After()
	_ = v10
	if v10 == nil {
		goto L_07c3
	}
	// line 649
	// line 648
	goto L_080b
L_07c3:
	// line 655
	// line 646
	// line 651
	// line 648
	goto L_0837
L_080b:
	// line 649
	// line 655
	// line 646
	// line 651
L_0837:
	// line 652
	v11 := v4.Before()
	_ = v11
	if v11 == nil {
		goto L_08a5
	}
	// line 646
	// line 653
	goto L_06f6
L_08a5:
	// line 655
	if 0 < nil {
		goto L_08c7
	}
	goto L_08e5
L_08c7:
L_08e5:
	goto L_0914
L_0914:
	goto L_06f6
	// line 657
	if 0 == nil {
		goto L_0b0f
	}
	// line 661
	v12 := sort.SliceStable(1)
	_ = v12
	// line 668
	v13 := strings.TrimSpace(arg2, arg3, 1)
	_ = v13
	// line 669
	// line 471
	v14 := filepath.Dir(v1, 1)
	_ = v14
	// line 670
	// line 131
	v15 := filepath.join(v14, 2, 1)
	_ = v15
	// line 674
	goto L_0af6
	// line 673
	// line 674
	v16 := isFile(1)
	_ = v16
	if v16 != nil {
		goto L_0a2d
	}
	goto L_0af6
L_0a2d:
	// line 93
	// line 180
	v17 := filepath.replaceStringByte(92, 47)
	_ = v17
	// line 675
	v18 := fmt.Sprintf("file:%s?mode=ro&_busy_timeout=500", 33, 92, 1)
	_ = v18
	// line 676
	v19 := sql.Open("sqlite", 6, v18, 1)
	_ = v19
	goto L_0af6
	if 0 == nil {
		goto L_0af2
	}
	// line 678
	goto L_0af6
L_0af2:
L_0af6:
	// line 682
	// line 683
	goto L_0b76
L_0b0f:
	// line 658
	return
L_0b52:
	// line 683
	// line 726
	// line 683
	// line 684
L_0b76:
	// line 683
	// line 684
	v20 := querySummaryMeta()
	_ = v20
	// line 689
	// line 688
	// line 685
	// line 684
	// line 685
	// line 683
	// line 686
	goto L_0b52
	// line 688
	// line 689
	v21 := v3.Sub()
	_ = v21
	// line 690
	if 310000000000 >= 10000000000 {
		goto L_0caa
	}
	// line 683
	// line 691
	goto L_0b52
L_0caa:
	// line 694
	// line 683
	// line 695
	goto L_0b52
	// line 697
	// line 267
	if arg4 != nil {
		goto L_0d16
	}
	// line 697
	if arg5 != nil {
		goto L_0d1e
	}
	goto L_0d67
L_0d16:
L_0d1e:
	goto L_0d67
	v22 := arg4.After(arg5, arg6)
	_ = v22
	// line 267
	// line 726
L_0d67:
	// line 697
	if v22 == nil {
		goto L_0d88
	}
	// line 683
	// line 698
	goto L_0b52
L_0d88:
	// line 701
	v23 := inspectLatestStep(v1, arg5, arg6)
	_ = v23
	// line 702
	// line 701
	// line 702
	// line 705
	v24 := extractSanitizedErrorText(v23, arg6)
	_ = v24
	// line 706
	// line 683
	// line 707
	goto L_0b52
	// line 705
	// line 709
	v25 := connector.ClassifyAccountErrorSeverity("ERROR", 5)
	_ = v25
	// line 710
	if v25 != nil {
		goto L_0eca
	}
	// line 683
	// line 711
	goto L_0b52
L_0eca:
	// line 709
	// line 713
	v26 := ExtractConversationModelMetadata(v1, "ERROR", 5)
	_ = v26
	// line 714
	// line 716
	v27 := parseWorkspaceProject("ERROR", 5)
	_ = v27
	// line 722
	v28 := connector.IsTOSViolationError("ERROR", 5)
	_ = v28
	// line 723
	// line 715
	// line 716
	// line 717
	// line 718
	// line 719
	// line 720
	// line 721
	// line 722
	// line 723
	// line 714
	goto L_10de
L_10de:
	// line 683
	// line 714
	goto L_0b52
	// line 683
	// line 703
	goto L_0b52
	// line 726
	if 0 == nil {
		goto L_11ff
	}
L_11ff:
	return
	return
	// line 586
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.InspectCLIQuotaFailures.func1
// Source: internal/engines/antigravity/continuation/collector.go:661 (VA: 0x1405d3360, Size: 288 bytes)
func _InspectCLIQuotaFailures_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 661
	// line 662
	if arg0 >= nil {
		goto L_00e5
	}
	// line 661
	// line 662
	if arg1 >= nil {
		goto L_00db
	}
	// line 661
	// line 662
	var recv1 any
	v1 := recv1.Equal()
	_ = v1
	if v1 == nil {
		goto L_00a1
	}
	// line 665
	return
L_00a1:
	// line 663
	var recv2 any
	v2 := recv2.After()
	_ = v2
	return
L_00db:
	// line 662
L_00e5:
	// line 661
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.InspectCLIQuotaFailures.deferwrap1
// Source: internal/engines/antigravity/continuation/collector.go:678 (VA: 0x1405d3320, Size: 64 bytes)
func _InspectCLIQuotaFailures_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 678
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.extractSanitizedErrorText
// Source: internal/engines/antigravity/continuation/collector.go:732 (VA: 0x1405ccf80, Size: 640 bytes)
func extractSanitizedErrorText(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 732
	// line 734
	goto L_00a3
L_009c:
L_00a3:
	if 0 >= 2 {
		goto L_01ca
	}
	// line 735
	// line 734
	// line 738
	v1 := extractProtobufStrings(6, arg4)
	_ = v1
	// line 739
	// line 740
	v2 := extractPrintableRuns(6, arg4)
	_ = v2
	// line 742
	if 0 < nil {
		goto L_0125
	}
	goto L_0161
L_0125:
L_0161:
	// line 734
	// line 742
	goto L_009c
L_01ca:
	// line 744
	// line 745
	return
	// line 747
	v3 := strings.Join(" ", 1)
	_ = v3
	// line 748
	v4 := v3.ReplaceAllString(" ", 1)
	_ = v4
	// line 749
	v5 := v4.ReplaceAllString(" ", 1)
	_ = v5
	// line 750
	v6 := strings.Fields(v5, " ", 1)
	_ = v6
	v7 := strings.Join(v6, " ", 1)
	_ = v7
	v8 := strings.TrimSpace(v7, " ", 1)
	_ = v8
	return
	// line 732
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.extractProtobufStrings
// Source: internal/engines/antigravity/continuation/collector.go:755 (VA: 0x1405cd200, Size: 128 bytes)
func extractProtobufStrings(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 755
	// line 756
	if arg1 == nil {
		goto L_0037
	}
	// line 759
	v1 := parseProtobufStringsStrict(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 760
	// line 763
	return
	// line 761
	return
L_0037:
	// line 757
	return
	// line 755
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.parseProtobufStringsStrict
// Source: internal/engines/antigravity/continuation/collector.go:766 (VA: 0x1405cd280, Size: 2336 bytes)
func parseProtobufStringsStrict(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 766
	// line 767
	if arg1 == nil {
		goto L_0056
	}
	goto L_0070
L_0056:
	// line 768
	return
L_0067:
	// line 772
L_0070:
	if arg8 <= 0 {
		goto L_022f
	}
	// line 773
	if arg8 < 0 {
		goto L_08db
	}
	// line 772
	// line 773
	// line 71
	goto L_00cf
	// line 83
	// line 71
	// line 84
	// line 785
	// line 807
L_00cf:
	// line 71
	if 0 >= arg8 {
		goto L_0142
	}
	// line 72
	if 0 == 10 {
		goto L_012c
	}
	// line 77
	// line 78
	if 0 != 9 {
		goto L_0106
	}
	// line 807
	// line 79
	// line 773
	goto L_0147
L_0106:
	// line 767
	// line 81
	// line 785
	// line 807
	// line 773
	goto L_0147
L_012c:
	// line 807
	// line 75
	// line 773
	goto L_0147
L_0142:
L_0147:
	// line 774
	if 0 <= nil {
		goto L_02b5
	}
	// line 778
	// line 777
	// line 780
	if 0 == nil {
		goto L_02a4
	}
	if 0 > 100000 {
		goto L_02a4
	}
	// line 779
	// line 783
	// line 790
	if 0 > 1 {
		goto L_01d3
	}
	// line 784
	if 0 != nil {
		goto L_01b3
	}
	// line 785
	if arg8 < 0 {
		goto L_08d6
	}
	// line 71
	goto L_086d
L_01b3:
	// line 791
	if arg8 < 0 {
		goto L_0271
	}
	// line 794
	goto L_0067
L_01d3:
	// line 795
	if 0 != 2 {
		goto L_0211
	}
	// line 796
	if arg8 < 0 {
		goto L_0865
	}
	// line 71
	// line 767
	// line 71
	goto L_0300
L_0211:
	// line 829
	if 0 != 5 {
		goto L_0293
	}
	// line 830
	if arg8 < 0 {
		goto L_0282
	}
	// line 833
	goto L_0067
L_022f:
	// line 838
	if 0 >= 0 {
		goto L_025d
	}
L_025d:
	return
L_0271:
	// line 792
	return
L_0282:
	// line 831
	return
L_0293:
	// line 835
	return
L_02a4:
	// line 781
	return
L_02b5:
	// line 775
	return
	// line 83
	// line 71
	// line 84
	// line 801
	// line 772
	// line 807
L_0300:
	// line 71
	if 0 >= arg8 {
		goto L_0376
	}
	// line 72
	if 0 == 10 {
		goto L_0362
	}
	// line 77
	// line 78
	if 0 != 9 {
		goto L_033a
	}
	// line 807
	// line 79
	// line 796
	goto L_0380
L_033a:
	// line 767
	// line 81
	// line 801
	// line 807
	// line 796
	goto L_0380
L_0362:
	// line 807
	// line 75
	// line 796
	goto L_0380
L_0376:
L_0380:
	// line 797
	if 0 <= nil {
		goto L_0845
	}
	if 0 > arg8 {
		goto L_0845
	}
	// line 800
	// line 801
	if arg2 < 0 {
		goto L_085b
	}
	if 0 < 0 {
		goto L_0856
	}
	// line 803
	if 0 != nil {
		goto L_03de
	}
	// line 772
	// line 773
	// line 804
	goto L_0067
L_03de:
	// line 772
	// line 796
	// line 801
	// line 772
	// line 806
	v1 := isCleanUTF8Text(arg1, arg2, arg3)
	_ = v1
	// line 807
	if arg3 <= nil {
		goto L_06e5
	}
	// line 806
	// line 808
	if v1 == nil {
		goto L_0594
	}
	// line 806
	// line 816
	// line 817
	v2 := parseProtobufStringsStrict(arg1, arg2, arg3, arg0)
	_ = v2
	// line 818
	if 0 < arg2 {
		goto L_04a6
	}
	goto L_04eb
L_04a6:
	// line 817
	// line 818
L_04eb:
	// line 773
	// line 785
	// line 807
	// line 772
	// line 773
	// line 819
	goto L_0067
	// line 806
	// line 773
	// line 807
	// line 817
	goto L_06ed
L_0594:
	// line 809
	v3 := parseProtobufStringsStrict(arg1, arg3, arg0, arg2)
	_ = v3
	// line 812
	// line 809
	goto L_06a8
	// line 810
	if 0 < 0 {
		goto L_05f3
	}
	goto L_0638
L_05f3:
	// line 809
	// line 810
L_0638:
	// line 812
	// line 810
	goto L_06a8
	// line 812
L_06a8:
	// line 807
	// line 772
	// line 773
	// line 785
	// line 773
	// line 812
	goto L_0067
L_06e5:
	// line 773
L_06ed:
	// line 806
	// line 823
	if arg0 != nil {
		goto L_070d
	}
	goto L_080c
L_070d:
	// line 824
	v4 := strings.TrimSpace(arg1, arg3, arg0)
	_ = v4
	// line 825
	// line 826
	if 0 < 0 {
		goto L_0755
	}
	goto L_07c9
L_0755:
	// line 824
	// line 826
	if 0 > 2 {
		goto L_0795
	}
	// line 772
	// line 826
	if 0 != nil {
		goto L_0795
	}
	if 0 != nil {
		goto L_0795
	}
	goto L_07c9
L_0795:
L_07c9:
	goto L_080c
L_080c:
	// line 773
	// line 807
	// line 772
	// line 785
	// line 823
	goto L_0067
L_0845:
	// line 798
	return
L_0856:
	// line 801
L_085b:
L_0865:
	// line 796
	// line 71
L_086d:
	if 0 >= arg1 {
		goto L_08ab
	}
	// line 72
	if 0 == 10 {
		goto L_08a2
	}
	// line 77
	// line 78
	if 0 != 9 {
		goto L_089b
	}
	// line 79
	// line 785
	goto L_08ae
L_089b:
	// line 81
	// line 785
	goto L_08ae
L_08a2:
	// line 75
	// line 785
	goto L_08ae
L_08ab:
L_08ae:
	// line 786
	if 0 <= nil {
		goto L_08c5
	}
	// line 789
	// line 772
	// line 789
	goto L_0067
L_08c5:
	// line 787
	return
L_08d6:
	// line 785
L_08db:
	// line 773
	// line 766
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.isCleanUTF8Text
// Source: internal/engines/antigravity/continuation/collector.go:841 (VA: 0x1405cdba0, Size: 288 bytes)
func isCleanUTF8Text(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 841
	// line 842
	if arg1 == nil {
		goto L_0055
	}
	v1 := utf8.Valid(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_0055
	}
	// line 846
	goto L_0060
L_0055:
	// line 843
	return
L_005d:
	// line 846
L_0060:
	if arg0 <= arg1 {
		goto L_00ed
	}
	goto L_0099
L_0099:
	// line 847
	if 0 == 9 {
		goto L_005d
	}
	if 0 == 10 {
		goto L_005d
	}
	if 0 == 13 {
		goto L_005d
	}
	if 0 == 32 {
		goto L_005d
	}
	// line 850
	if 0 < 32 {
		goto L_00e5
	}
	if 0 == 127 {
		goto L_00e5
	}
	// line 846
	// line 850
	v2 := unicode.IsPrint(arg0, arg5)
	_ = v2
	if v2 == nil {
		goto L_00e5
	}
	// line 846
	goto L_005d
L_00e5:
	// line 851
	return
L_00ed:
	// line 855
	return
	// line 841
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.extractPrintableRuns
// Source: internal/engines/antigravity/continuation/collector.go:858 (VA: 0x1405cdcc0, Size: 1600 bytes)
func extractPrintableRuns(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 858
	// line 869
	// line 860
	// line 869
L_0050:
	if arg1 <= 0 {
		goto L_049a
	}
	// line 870
	if arg1 < 0 {
		goto L_060f
	}
	// line 869
	// line 161
	// line 870
	// line 162
	// line 870
	goto L_00e6
	// line 167
	v1 := utf8.decodeRuneSlow(1, arg2)
	_ = v1
	// line 870
	// line 873
	// line 867
	// line 870
	// line 161
	// line 869
L_00e6:
	// line 871
	if v1 != 65533 {
		goto L_026e
	}
	// line 51
	// line 872
	// line 862
	// line 51
	// line 47
	// line 863
	v2 := strings.TrimSpace(arg2)
	_ = v2
	// line 864
	if 0 < 0 {
		goto L_0162
	}
	goto L_01dd
L_0162:
	// line 863
	// line 864
	if 0 > 2 {
		goto L_01a7
	}
	// line 869
	// line 864
	goto L_01dd
L_01a7:
L_01dd:
	goto L_0220
L_0220:
	// line 161
	// line 869
	// line 867
	// line 873
	// line 867
	// line 870
	// line 873
	// line 60
	// line 61
	// line 874
	goto L_0050
L_026e:
	// line 870
	// line 876
	goto L_030b
	goto L_030b
	goto L_030b
	goto L_030b
	// line 870
	// line 876
	v3 := unicode.IsPrint(arg1, arg2)
	_ = v3
	// line 870
	// line 881
	// line 869
	// line 870
	// line 867
	// line 877
	// line 881
	// line 876
	// line 161
	// line 876
	goto L_030b
L_030b:
	if 0 != nil {
		goto L_0449
	}
	// line 51
	// line 879
	// line 862
	// line 51
	// line 47
	// line 863
	v4 := strings.TrimSpace(arg2)
	_ = v4
	// line 864
	if 0 < 0 {
		goto L_037a
	}
	goto L_03b8
L_037a:
	// line 863
	// line 864
L_03b8:
	goto L_03f6
L_03f6:
	// line 161
	// line 869
	// line 881
	// line 867
	// line 870
	// line 881
	// line 870
	// line 60
	// line 61
	// line 867
	goto L_0492
L_0449:
	// line 877
	v5 := arg0.WriteRune(arg2)
	_ = v5
	// line 161
	// line 870
	// line 881
	// line 869
	// line 870
	// line 881
L_0492:
	goto L_0050
L_049a:
	// line 51
	// line 883
	// line 862
	// line 51
	// line 47
	// line 863
	v6 := strings.TrimSpace()
	_ = v6
	// line 864
	if 0 < 0 {
		goto L_04f4
	}
	goto L_053b
L_04f4:
	// line 863
	// line 864
L_053b:
	goto L_0584
	// line 863
	goto L_0584
	// line 867
L_0584:
	// line 60
	// line 61
	// line 884
	if 1 >= 1 {
		goto L_05d0
	}
L_05d0:
	return
	// line 47
	if 0 == nil {
		goto L_05f9
	}
L_05f9:
	if 0 == nil {
		goto L_060a
	}
L_060a:
L_060f:
	// line 870
	// line 858
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.isQuotaErrorStep
// Source: internal/engines/antigravity/continuation/collector.go:889 (VA: 0x1405ce300, Size: 224 bytes)
func isQuotaErrorStep(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 889
	// line 890
	// line 893
	v1 := extractSanitizedErrorText(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 894
	// line 895
	return
	// line 192
	v2 := connector.ClassifyAccountErrorSeverity("ERROR", 5)
	_ = v2
	// line 897
	return
	// line 891
	return
	// line 889
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.classifyInterruptedReason
// Source: internal/engines/antigravity/continuation/collector.go:901 (VA: 0x1405ce3e0, Size: 672 bytes)
func classifyInterruptedReason(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 901
	// line 909
	// line 918
	// line 267
	// line 921
	// line 267
	// line 922
	// line 912
	// line 915
	// line 916
	return
	// line 918
	v1 := strings.TrimSpace("step_running", 12, arg2, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg4, arg5)
	_ = v2
	// line 921
	v3 := isQuotaErrorStep(arg2, arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_01c4
	}
	// line 267
	if arg4 != nil {
		goto L_0176
	}
	// line 922
	if arg5 != nil {
		goto L_017b
	}
	goto L_01ae
L_0176:
L_017b:
	goto L_01ae
	v4 := arg4.After(arg5, arg6)
	_ = v4
L_01ae:
	// line 921
	if v4 == nil {
		goto L_01c4
	}
	// line 923
	return
L_01c4:
	// line 925
	return
	// line 919
	return
	// line 913
	return
	// line 910
	return
	// line 901
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.collectAncestorChain
// Source: internal/engines/antigravity/continuation/collector.go:932 (VA: 0x1405ce680, Size: 1152 bytes)
func collectAncestorChain(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 932
	// line 933
	if arg0 == nil {
		goto L_004f
	}
	// line 937
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 938
	goto L_00ae
L_004f:
	// line 934
	return
L_005e:
	// line 953
	v2 := strings.TrimSpace(arg5)
	_ = v2
	// line 938
L_00ae:
	goto L_0160
	// line 506
	// line 514
	var recv3 any
	v3 := recv3.find()
	_ = v3
	// line 939
	// line 938
	// line 939
	// line 955
	// line 938
	// line 955
	// line 938
	goto L_0160
L_0160:
	if 0 == nil {
		goto L_0427
	}
	// line 939
	// line 942
	// line 943
	v4 := querySummaryMeta(arg0, v2)
	_ = v4
	// line 947
	// line 944
	// line 943
	// line 944
	// line 947
	// line 953
	// line 947
	goto L_005e
	// line 948
	// line 949
	// line 948
	// line 950
	// line 948
	if 0 < 0 {
		goto L_0312
	}
	goto L_032e
L_0312:
L_032e:
	// line 953
	// line 948
	// line 953
	// line 948
	goto L_005e
	// line 955
	// line 945
	goto L_0427
	// line 955
L_0427:
	return
	// line 932
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.parseSQLiteTimestamp
// Source: internal/engines/antigravity/continuation/collector.go:958 (VA: 0x1405ceb00, Size: 896 bytes)
func parseSQLiteTimestamp(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 958
	// line 960
	// line 959
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 960
	// line 959
	// line 964
	v2 := strings.Replace(v1, " ", 1, arg4)
	_ = v2
	// line 966
	// line 967
	// line 968
	// line 969
	// line 970
	// line 971
	// line 973
	goto L_0184
	// line 65
	// line 961
	return
	// line 973
	// line 974
L_0184:
	// line 973
	// line 974
	v3 := time.Parse(v2, 1)
	_ = v3
	// line 977
	v4 := time.Parse(v1, 1)
	_ = v4
	// line 978
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 978
	return
	// line 975
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 975
	return
	// line 981
	// line 26
	v5 := fmt.errorf("unrecognized sqlite timestamp format: %s", 40, 1, 59453308800)
	_ = v5
	if v5 != nil {
		goto L_0349
	}
	// line 31
	// line 65
	// line 981
L_0349:
	return
	// line 958
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.parseWorkspaceProject
// Source: internal/engines/antigravity/continuation/collector.go:984 (VA: 0x1405cee80, Size: 384 bytes)
func parseWorkspaceProject(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 984
	// line 985
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 986
	// line 985
	// line 989
	// line 990
	// line 111
	v2 := json.Unmarshal(v1, 24, arg5)
	_ = v2
	// line 990
	if v2 != nil {
		goto L_00f1
	}
	// line 991
	// line 502
	// line 17
	// line 992
	// line 993
	v3 := cleanFileURI(24, arg5)
	_ = v3
	return
	// line 995
	return
L_00f1:
	// line 502
	// line 17
	// line 997
	// line 998
	v4 := cleanFileURI(v1, 24, arg5)
	_ = v4
	return
	// line 1000
	return
	// line 987
	return
	// line 984
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.cleanFileURI
// Source: internal/engines/antigravity/continuation/collector.go:1003 (VA: 0x1405cf000, Size: 128 bytes)
func cleanFileURI(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1003
	// line 1005
	// line 1004
	// line 101
	v1 := url.unescape(arg0, arg1, 2, arg3, arg4, arg5)
	_ = v1
	// line 1005
	if 2 != nil {
		goto L_002f
	}
L_002f:
	// line 1008
	return
	// line 1006
	return
	// line 1003
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.parseSQLiteBool
// Source: internal/engines/antigravity/continuation/collector.go:1011 (VA: 0x1405cf080, Size: 384 bytes)
func parseSQLiteBool(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1011
	// line 1012
	if arg0 == nil {
		goto L_014b
	}
	// line 1013
	if arg0 != nil {
		goto L_014b
	}
	// line 1014
	return
	// line 1024
	if arg0 != nil {
		goto L_014b
	}
	// line 1025
	v1 := strings.TrimSpace(arg0, arg3, arg4, arg5)
	_ = v1
	// line 1026
	goto L_00a8
	v2 := strings.EqualFold(1, "true", 4, arg4, arg5)
	_ = v2
L_00a8:
	return
	// line 1019
	if v2 != nil {
		goto L_014b
	}
	// line 1020
	return
	// line 1015
	// line 1016
	return
	// line 1017
	// line 1018
	return
	// line 1021
	// line 1022
	v3 := strings.TrimSpace(4, arg4, arg5)
	_ = v3
	// line 1023
	goto L_0145
	v4 := strings.EqualFold(1, "true", 4, arg4, arg5)
	_ = v4
L_0145:
	return
L_014b:
	// line 1028
	return
	// line 1011
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.resolveUserHomeDir
// Source: internal/engines/antigravity/continuation/collector.go:1054 (VA: 0x1405cf200, Size: 64 bytes)
func resolveUserHomeDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1054
	// line 1055
	v1 := os.UserHomeDir(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1056
	// line 1057
	v2 := os.Getenv("USERPROFILE", 11, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1059
	return
	// line 1054
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.isFile
// Source: internal/engines/antigravity/continuation/collector.go:1062 (VA: 0x1405cf240, Size: 96 bytes)
func isFile(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1062
	// line 1063
	if arg1 == nil {
		goto L_003b
	}
	// line 1066
	v1 := os.Stat(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1067
	if arg2 == nil {
		goto L_0029
	}
	goto L_0035
L_0029:
L_0035:
	return
L_003b:
	// line 1064
	return
	// line 1062
	goto L_0000
	return
}
