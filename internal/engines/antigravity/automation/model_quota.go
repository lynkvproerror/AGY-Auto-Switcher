// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/automation/model_quota.go).
package automation

import (
	"as-auto-switcher/internal/engines/antigravity/model"
	"as-auto-switcher/internal/engines/antigravity/telemetry"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.map.init.0
// Source: internal/engines/antigravity/automation/model_quota.go:120 (VA: 0x1409ca680, Size: 192 bytes)
func init() {
L_0000:
	// line 120
	goto L_0068
L_002e:
L_0068:
	if 0 < 29 {
		goto L_002e
	}
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.extractDynamicGeminiExtensionToken
// Source: internal/engines/antigravity/automation/model_quota.go:167 (VA: 0x1409d4380, Size: 1216 bytes)
func extractDynamicGeminiExtensionToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 167
	// line 168
	goto L_0085
L_0071:
L_0085:
	// line 169
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg3, arg4, arg5)
	_ = v2
	v3 := v2.ReplaceAllString(" ", 1)
	_ = v3
	v4 := strings.TrimSpace(v3, " ", 1)
	_ = v4
	// line 170
	goto L_0120
	// line 169
	// line 63
	// line 1264
	v5 := strings.Index(v4, "gemini", 6, 1)
	_ = v5
	// line 170
	// line 173
L_0120:
	// line 170
	if 1 != nil {
		goto L_0071
	}
	// line 173
	v6 := strings.FieldsFunc(v4, "gemini", 6, 1)
	_ = v6
	// line 178
	// line 173
	// line 178
	goto L_0154
L_014d:
L_0154:
	// line 179
	goto L_014d
	// line 153
	// line 154
	// line 156
	// line 181
	goto L_0257
	// line 178
	// line 156
	// line 178
	// line 159
	if 0 >= 0 {
		goto L_0251
	}
	goto L_023c
	// line 188
	// line 189
	// line 159
	// line 178
L_023c:
	// line 160
	// line 181
	goto L_0257
L_0251:
L_0257:
	goto L_014d
	// line 178
	// line 185
	// line 178
	// line 185
	// line 188
	goto L_0289
	// line 205
	return
L_0285:
	// line 188
L_0289:
	// line 189
	// line 190
	// line 188
	// line 189
	// line 193
	// line 189
	// line 188
	// line 194
	goto L_0285
	// line 153
	// line 154
	goto L_033a
	// line 156
	// line 153
	goto L_033a
	// line 156
	// line 153
	goto L_033a
	// line 156
	// line 153
	goto L_033a
	// line 199
	// line 156
L_033a:
	// line 196
	goto L_03b5
	// line 156
	// line 159
L_0352:
	if 0 >= nil {
		goto L_03b0
	}
	goto L_0399
	// line 199
L_0399:
	// line 160
	if 0 == 46 {
		goto L_0352
	}
	// line 196
	goto L_03b5
L_03b0:
L_03b5:
	if 1 == nil {
		goto L_03cb
	}
	// line 189
	// line 188
	// line 197
	goto L_0285
L_03cb:
	// line 199
	v7 := model.ResolveQuotaPool()
	_ = v7
	// line 200
	return
	// line 202
	return
	// line 167
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.extractDynamicGeminiExtensionToken.func1
// Source: internal/engines/antigravity/automation/model_quota.go:173 (VA: 0x1409ea740, Size: 96 bytes)
func _extractDynamicGeminiExtensionToken_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 173
	// line 174
	v1 := unicode.IsSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_002f
	}
	if arg0 == 45 {
		goto L_002f
	}
	if arg0 == 95 {
		goto L_002f
	}
	if arg0 != 58 {
		goto L_0036
	}
L_002f:
	goto L_003c
L_0036:
L_003c:
	return
	// line 173
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.ResolveActiveModelCategoryWithAlias
// Source: internal/engines/antigravity/automation/model_quota.go:217 (VA: 0x1409d4840, Size: 992 bytes)
func ResolveActiveModelCategoryWithAlias(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 217
	// line 222
	// line 218
	v1 := model.ResolveQuotaPool(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 219
	// line 222
	// line 219
	// line 222
	// line 223
	return
	// line 220
	// line 221
	return
	// line 226
	s2 := arg0 + arg1 + " " + 1 + arg2 + arg3 + " "
	_ = s2
	v3 := strings.TrimSpace(s2, arg0, arg1, " ", 1, arg2)
	_ = v3
	v4 := strings.ToLower(v3, arg1, " ", 1, arg2)
	_ = v4
	// line 227
	v5 := v4.ReplaceAllString(" ", 1, arg2)
	_ = v5
	v6 := strings.TrimSpace(v5, " ", 1, arg2)
	_ = v6
	// line 228
	v7 := strings.FieldsFunc(v6, " ", 1, arg2)
	_ = v7
	// line 232
	goto L_01e0
L_01c4:
	// line 240
L_01e0:
	// line 232
	// line 233
	v8 := strings.TrimSpace(" ", 1, arg2)
	_ = v8
	v9 := strings.ToLower(v8, " ", 1, arg2)
	_ = v9
	// line 234
	// line 240
	// line 235
	goto L_01c4
	// line 233
	// line 68
	v10 := strings.IndexAny(" -_:/", 5, 1, arg2)
	_ = v10
	// line 237
	if v10 < nil {
		goto L_026a
	}
	// line 1264
	v11 := strings.Index(v6, 1, arg2)
	_ = v11
	// line 63
	// line 237
	if v11 >= nil {
		goto L_02e9
	}
L_026a:
	// line 240
	// line 228
	// line 240
	goto L_028b
L_0284:
L_028b:
	// line 241
	// line 240
	// line 241
	// line 240
	// line 241
	goto L_0284
L_02e9:
	// line 238
	return
	// line 247
	v12 := extractDynamicGeminiExtensionToken(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v12
	// line 248
	return
	// line 252
	return
	// line 242
	return
	// line 217
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.ResolveActiveModelCategoryWithAlias.func1
// Source: internal/engines/antigravity/automation/model_quota.go:228 (VA: 0x1409ea6e0, Size: 96 bytes)
func _ResolveActiveModelCategoryWithAlias_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 228
	// line 229
	v1 := unicode.IsSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_002f
	}
	if arg0 == 45 {
		goto L_002f
	}
	if arg0 == 95 {
		goto L_002f
	}
	if arg0 != 58 {
		goto L_0036
	}
L_002f:
	goto L_003c
L_0036:
L_003c:
	return
	// line 228
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.hasExplicitFiveHourSignal
// Source: internal/engines/antigravity/automation/model_quota.go:266 (VA: 0x1409d4c20, Size: 192 bytes)
func hasExplicitFiveHourSignal(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 266
	// line 267
	if arg0 == nil {
		goto L_0096
	}
	// line 270
	if arg0 > nil {
		goto L_008b
	}
	// line 273
	if arg0 != nil {
		goto L_0083
	}
	// line 274
	// line 267
	// line 274
	goto L_007d
	v1 := strings.ToLower(arg3, arg4, arg5)
	_ = v1
	// line 1264
	v2 := strings.Index(v1, "5h", 2, arg4, arg5)
	_ = v2
	// line 63
	// line 274
	goto L_007d
	goto L_007d
L_007d:
	return
L_0083:
	// line 276
	return
L_008b:
	// line 271
	return
L_0096:
	// line 268
	return
	// line 266
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.effectiveExtensionWeeklyFraction
// Source: internal/engines/antigravity/automation/model_quota.go:279 (VA: 0x1409d4ce0, Size: 256 bytes)
func effectiveExtensionWeeklyFraction(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 279
	// line 280
	if arg0 == nil {
		goto L_00bc
	}
	// line 283
	if arg0 < nil {
		goto L_005a
	}
	// line 284
	// line 267
	// line 285
	// line 286
	// line 288
	return
L_005a:
	// line 280
	// line 292
	goto L_0079
	// line 280
	// line 292
	v1 := hasExplicitFiveHourSignal(arg3, arg4, arg5)
	_ = v1
L_0079:
	if v1 == nil {
		goto L_00a8
	}
	if v1 <= nil {
		goto L_00a8
	}
	if v1 < nil {
		goto L_00a8
	}
	// line 293
	return
L_00a8:
	// line 295
	return
L_00bc:
	// line 281
	return
	// line 279
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.evaluateExtensionBuckets
// Source: internal/engines/antigravity/automation/model_quota.go:298 (VA: 0x1409d4de0, Size: 2688 bytes)
func evaluateExtensionBuckets(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 298
	// line 299
	// line 300
	// line 301
	// line 303
	if arg0 == nil {
		goto L_0422
	}
	if arg2 == 0 {
		goto L_0422
	}
	// line 317
	goto L_040f
	// line 318
	if 0 != nil {
		goto L_022b
	}
	goto L_03e8
L_022b:
	// line 319
	// line 320
	// line 321
	v1 := hasExplicitFiveHourSignal()
	_ = v1
	if v1 == nil {
		goto L_02f5
	}
	// line 324
	// line 267
	// line 325
	// line 326
	// line 323
	// line 320
	// line 330
	goto L_0305
L_02f5:
L_0305:
	v2 := effectiveExtensionWeeklyFraction()
	_ = v2
	// line 320
	// line 334
	goto L_0357
L_0357:
	// line 336
	// line 337
	// line 339
	// line 340
	// line 342
	// line 344
	// line 345
	// line 347
	if 0 != nil {
		goto L_03ad
	}
	// line 320
L_03ad:
	// line 350
	if 0 != nil {
		goto L_03c4
	}
	// line 320
	// line 351
	goto L_03c4
L_03c4:
L_03e8:
	// line 359
	// line 299
	// line 359
L_040f:
	goto L_04a0
L_0422:
	// line 304
	return
L_0458:
	// line 359
	// line 299
	// line 359
	// line 360
	// line 359
	// line 360
L_04a0:
	// line 359
	// line 360
	// line 359
	// line 360
	// line 361
	v3 := matchesExtensionRawBucket(arg0, arg1, arg2)
	_ = v3
	if v3 != nil {
		goto L_0585
	}
	// line 359
	// line 362
	goto L_0458
L_0585:
	// line 364
	// line 365
	v4 := strings.ToLower()
	_ = v4
	// line 366
	// line 1264
	v5 := strings.Index(v4, "5h", 2)
	_ = v5
	v6 := strings.Index(v4, "week", 4)
	_ = v6
	// line 63
	// line 367
	if v6 < nil {
		goto L_05f6
	}
	goto L_064b
L_05f6:
	// line 1264
	v7 := strings.Index(v4, "7d", 2)
	_ = v7
	// line 63
	// line 367
	if v7 < nil {
		goto L_0622
	}
	goto L_064b
L_0622:
	// line 1264
	v8 := strings.Index(v4, "wtu", 3)
	_ = v8
	// line 63
L_064b:
	// line 367
	// line 369
	v9 := hasExplicitFiveHourSignal(arg0, "wtu", 3)
	_ = v9
	// line 63
	// line 370
	if v5 < nil {
		goto L_0676
	}
	goto L_0678
L_0676:
L_0678:
	v10 := effectiveExtensionWeeklyFraction(arg0, v5, 3)
	_ = v10
	// line 63
	// line 372
	if v5 < nil {
		goto L_06b1
	}
	// line 390
	// line 369
	// line 387
	// line 390
	// line 372
	goto L_0724
L_06b1:
	// line 367
	// line 372
	// line 390
	// line 369
	// line 387
	// line 390
	// line 372
	goto L_0724
	// line 379
	// line 382
	// line 376
	// line 382
L_0724:
	// line 387
	// line 389
	// line 390
	goto L_074a
L_074a:
	// line 369
	// line 393
	if v9 != nil {
		goto L_076d
	}
	if v9 <= nil {
		goto L_0763
	}
	// line 369
	// line 393
	goto L_076b
L_0763:
	// line 390
	// line 393
	// line 369
L_076b:
	// line 395
	if v9 == nil {
		goto L_079d
	}
L_076d:
	// line 397
	// line 396
	// line 397
	// line 267
	// line 398
	// line 399
	goto L_07b2
L_079d:
	// line 402
L_07b2:
	// line 417
	goto L_0800
	// line 393
	goto L_0800
	// line 417
L_0800:
	// line 387
	// line 417
	if 1 == nil {
		goto L_0890
	}
	// line 418
	goto L_0826
L_0826:
	// line 421
	goto L_084a
	// line 418
	// line 421
L_084a:
	// line 423
	// line 427
	// line 359
	goto L_0458
	// line 421
	goto L_0458
L_0890:
	// line 417
	goto L_0458
	// line 441
	if 1 == 0 {
		goto L_0a0e
	}
	// line 445
	if 0 == nil {
		goto L_0918
	}
	// line 446
	// line 447
	// line 448
	if 1 != 0 {
		goto L_0902
	}
L_0902:
	goto L_0911
L_0911:
L_0918:
	// line 450
	if 0 == nil {
		goto L_0968
	}
	// line 451
	// line 452
	// line 453
	if 1 != 0 {
		goto L_0952
	}
L_0952:
	goto L_0961
L_0961:
L_0968:
	// line 456
	// line 445
	// line 457
	if 0 == nil {
		goto L_09a2
	}
	// line 450
	// line 457
	goto L_0994
	// line 450
L_0994:
	// line 457
	if 0 != nil {
		goto L_09a7
	}
	goto L_09c4
	// line 450
	// line 457
	goto L_09a5
L_09a2:
	// line 450
L_09a5:
	// line 458
	if 0 == nil {
		goto L_09c2
	}
L_09a7:
	goto L_09c4
	goto L_09c4
L_09c2:
L_09c4:
	// line 456
	// line 459
	return
L_0a0e:
	// line 442
	return
	// line 360
	// line 298
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.collectRawFamilyDisabledFlags
// Source: internal/engines/antigravity/automation/model_quota.go:468 (VA: 0x1409d5860, Size: 1984 bytes)
func collectRawFamilyDisabledFlags(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 468
	// line 469
	if arg1 == nil {
		goto L_005c
	}
	// line 480
	goto L_00a9
L_005c:
	// line 470
	return
L_0069:
	// line 480
	// line 528
	// line 480
	// line 490
	// line 480
L_00a9:
	// line 481
	// line 480
	// line 481
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg3, arg4, arg5)
	_ = v2
	// line 482
	v3 := model.ResolveQuotaPool()
	_ = v3
	// line 1264
	v4 := strings.Index(v2, "5h", 2)
	_ = v4
	// line 63
	// line 483
	if v4 < nil {
		goto L_0234
	}
	goto L_02b3
L_0234:
	goto L_02b3
	// line 1264
	v5 := strings.Index(v2, "week", 4)
	_ = v5
	// line 63
	// line 484
	if v5 < nil {
		goto L_026e
	}
	goto L_02b3
L_026e:
	if v5 <= nil {
		goto L_0289
	}
	goto L_02b3
L_0289:
	if v5 != nil {
		goto L_02b1
	}
	// line 267
	// line 484
	// line 267
	goto L_02ac
L_02ac:
	// line 484
	goto L_02b3
L_02b1:
L_02b3:
	// line 483
	// line 1264
	v6 := strings.Index(v2, "week", 4)
	_ = v6
	// line 63
	// line 485
	if v6 < nil {
		goto L_02e2
	}
	goto L_035d
L_02e2:
	goto L_035d
	// line 1264
	v7 := strings.Index(v2, "5h", 2)
	_ = v7
	// line 63
	// line 486
	if v7 < nil {
		goto L_031a
	}
	goto L_035d
L_031a:
	if v7 <= nil {
		goto L_0333
	}
	goto L_035d
L_0333:
	if v7 != nil {
		goto L_035b
	}
	// line 267
	// line 486
	// line 267
	goto L_0356
L_0356:
	// line 486
	goto L_035d
L_035b:
L_035d:
	// line 490
	if arg4 != 6 {
		goto L_0494
	}
	// line 491
	goto L_03b5
L_03b5:
	// line 492
	goto L_0420
	goto L_03f6
L_03f6:
	goto L_0420
	// line 493
	// line 492
L_0420:
	// line 493
	goto L_0611
	goto L_0464
	goto L_0464
L_0464:
	if 1 != 13 {
		goto L_048d
	}
	goto L_0611
L_048d:
	goto L_0611
L_0494:
	// line 494
	if arg4 != 10 {
		goto L_0602
	}
	// line 495
	goto L_04e8
L_04e8:
	// line 496
	goto L_0515
L_0515:
	goto L_0565
	goto L_0544
L_0544:
	goto L_0565
L_0565:
	// line 497
	goto L_05ec
	goto L_05c4
	goto L_05c4
L_05c4:
	if 1 != 13 {
		goto L_05ea
	}
	goto L_05ec
L_05ea:
L_05ec:
	// line 499
	// line 490
	// line 497
	goto L_0611
	// line 490
	// line 494
	goto L_060a
L_0602:
	// line 490
L_060a:
	// line 489
L_0611:
	// line 499
	// line 483
	// line 503
	// line 504
	goto L_0640
L_0640:
	// line 499
	// line 505
	if 0 == nil {
		goto L_065b
	}
	// line 507
	goto L_0682
L_065b:
	// line 510
	goto L_0682
	// line 514
L_0682:
	// line 485
	// line 514
	if 0 == nil {
		goto L_06d1
	}
	// line 515
	goto L_06a0
L_06a0:
	// line 499
	// line 516
	// line 518
	goto L_0069
	// line 521
	goto L_0069
L_06d1:
	// line 514
	goto L_0069
	// line 480
	// line 500
	goto L_0069
	// line 480
	// line 527
	if 0 == nil {
		goto L_0728
	}
	// line 480
	// line 527
	if 0 == nil {
		goto L_0720
	}
	goto L_0728
L_0720:
	// line 480
	// line 527
	if 0 == nil {
		goto L_0728
	}
L_0728:
	// line 480
	// line 528
	if 0 == nil {
		goto L_0740
	}
	// line 480
	// line 528
	if arg3 == nil {
		goto L_0739
	}
	goto L_074d
L_0739:
	// line 480
	// line 528
	if 0 != nil {
		goto L_074a
	}
L_0740:
	// line 480
	// line 528
	if arg4 == nil {
		goto L_074a
	}
	goto L_074d
L_074a:
L_074d:
	// line 529
	return
	// line 468
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.EvaluateCycleTruthTable
// Source: internal/engines/antigravity/automation/model_quota.go:533 (VA: 0x1409d6020, Size: 4064 bytes)
func EvaluateCycleTruthTable(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 533
	// line 537
	if arg3 != 6 {
		goto L_0040
	}
L_0040:
	if arg1 != 6 {
		goto L_030d
	}
	// line 542
	if arg1 != 6 {
		goto L_01c9
	}
	// line 537
	// line 542
	if arg3 != 6 {
		goto L_00c2
	}
	// line 544
	goto L_02e8
	// line 542
	goto L_00d2
	goto L_00d2
L_00c2:
	goto L_00d2
	goto L_00d2
L_00d2:
	// line 545
	if 33 != 6 {
		goto L_01bd
	}
	// line 542
	// line 545
	if arg3 != 14 {
		goto L_0199
	}
	// line 547
	v1 := fmt.Sprintf("5h locked and weekly depleted (%.1f%% <= 2%%)", 45, 1, arg5)
	_ = v1
	// line 552
	// line 547
	goto L_02e8
L_0199:
	// line 545
	goto L_01d3
	goto L_01d3
	goto L_01d3
L_01bd:
	goto L_01d3
L_01c9:
L_01d3:
	// line 548
	// line 537
	// line 548
	if 1 != 6 {
		goto L_02d0
	}
	// line 537
	// line 548
	goto L_02a4
	// line 550
	v2 := fmt.Sprintf("5h depleted (%.1f%% <= 2%%) and weekly locked", 45, 1, arg5)
	_ = v2
	// line 552
	// line 550
	goto L_02e8
	// line 537
	// line 548
	goto L_02a4
	// line 537
	// line 548
	goto L_02a4
	// line 537
	// line 548
	goto L_02a4
	// line 537
	// line 548
	goto L_02a4
	// line 537
L_02a4:
	// line 551
	if 1 != 6 {
		goto L_02d0
	}
	// line 553
	goto L_02e8
L_02d0:
L_02e8:
	// line 558
	return
L_030d:
	// line 537
	// line 560
	if 14 != 14 {
		goto L_0342
	}
	goto L_0384
L_0342:
	if 0 != 14 {
		goto L_09ef
	}
L_0384:
	// line 564
	if 14 != 14 {
		goto L_07bd
	}
	if 0 != 14 {
		goto L_0492
	}
	// line 560
	// line 564
	goto L_04a8
	// line 567
	v3 := fmt.Sprintf("5h quota low (%.1f%% <= 2%%) and weekly depleted (%.1f%% <= 2%%)", 64, 2, 16)
	_ = v3
	goto L_09d4
	// line 560
	// line 564
	goto L_04a8
	// line 560
	// line 564
	goto L_04a8
L_0492:
	// line 560
	// line 564
	goto L_04a8
	// line 560
	// line 564
	goto L_04a8
	// line 560
	// line 564
	goto L_04a8
	// line 560
L_04a8:
	// line 568
	// line 564
	// line 568
	if 2 != 16 {
		goto L_05ac
	}
	if 2 != 13 {
		goto L_057c
	}
	// line 560
	// line 568
	goto L_05c0
	// line 571
	v4 := fmt.Sprintf("5h quota low (%.1f%% <= 2%%)", 28, 1, 4992344933832343894)
	_ = v4
	goto L_09d4
	// line 560
	// line 568
	goto L_05c0
	// line 560
	// line 568
	goto L_05c0
L_057c:
	// line 560
	// line 568
	goto L_05c0
	// line 560
	// line 568
	goto L_05c0
	// line 560
	// line 568
	goto L_05c0
L_05ac:
	// line 560
L_05c0:
	// line 572
	// line 564
	// line 572
	if 1 != 16 {
		goto L_06cc
	}
	if 1 != 14 {
		goto L_069c
	}
	// line 560
	// line 572
	goto L_06e0
	// line 575
	v5 := fmt.Sprintf("5h quota low (%.1f%% <= 2%%)", 28, 1, 4992344933832343894)
	_ = v5
	goto L_09d4
	// line 560
	// line 572
	goto L_06e0
	// line 560
	// line 572
	goto L_06e0
L_069c:
	// line 560
	// line 572
	goto L_06e0
	// line 560
	// line 572
	goto L_06e0
	// line 560
	// line 572
	goto L_06e0
L_06cc:
	// line 560
L_06e0:
	// line 576
	// line 564
	// line 576
	if 1 != 16 {
		goto L_07d1
	}
	if 1 != 7 {
		goto L_07d1
	}
	// line 580
	v6 := fmt.Sprintf("5h quota low (%.1f%% <= 2%%, weekly missing)", 44, 1, 4992344933832343894)
	_ = v6
	goto L_09d4
	// line 572
	goto L_07d1
	// line 568
	goto L_07d1
L_07bd:
L_07d1:
	// line 581
	if 1 != 14 {
		goto L_08a8
	}
	// line 560
	// line 581
	goto L_08c6
	// line 584
	v7 := fmt.Sprintf("weekly quota depleted (%.1f%% <= 2%%)", 37, 1, 4992344933832343894)
	_ = v7
	goto L_09d4
	// line 560
	// line 581
	goto L_08c6
	// line 560
	// line 581
	goto L_08c6
L_08a8:
	// line 560
	// line 581
	goto L_08c6
	// line 560
	// line 581
	goto L_08c6
	// line 560
	// line 581
	goto L_08c6
	// line 560
	// line 581
	goto L_08c6
	// line 560
L_08c6:
	// line 585
	if 1 != 14 {
		goto L_0972
	}
	// line 589
	v8 := fmt.Sprintf("weekly quota depleted (%.1f%% <= 2%%)", 37, 1, 4992344933832343894)
	_ = v8
	goto L_09d4
L_0972:
	// line 593
	v9 := fmt.Sprintf("weekly quota depleted (%.1f%% <= 2%%, 5h missing)", 49, 1, 4992344933832343894)
	_ = v9
L_09d4:
	// line 595
	return
L_09ef:
	// line 597
	if 14 != 13 {
		goto L_0b28
	}
	if 0 != 13 {
		goto L_0b0f
	}
	// line 560
	// line 597
	goto L_0b36
	// line 598
	v10 := fmt.Sprintf("quota healthy (5h: %.1f%%, weekly: %.1f%%)", 42, 2, 26)
	_ = v10
	return
	// line 560
	// line 597
	goto L_0b36
	// line 560
	// line 597
	goto L_0b36
L_0b0f:
	// line 560
	// line 597
	goto L_0b36
	// line 560
	// line 597
	goto L_0b36
	// line 560
	// line 597
	goto L_0b36
	// line 560
	// line 597
	goto L_0b36
L_0b28:
	// line 560
L_0b36:
	// line 600
	if 16 != 14 {
		goto L_0c35
	}
	if 1 != 13 {
		goto L_0c1d
	}
	// line 597
	// line 600
	goto L_0c43
	// line 601
	v11 := fmt.Sprintf("weekly quota active (%.1f%%, 5h not applicable)", 47, 1, 18)
	_ = v11
	return
	// line 597
	// line 600
	goto L_0c43
	// line 597
	// line 600
	goto L_0c43
L_0c1d:
	// line 597
	// line 600
	goto L_0c43
	// line 597
	// line 600
	goto L_0c43
	// line 597
	// line 600
	goto L_0c43
	// line 597
	// line 600
	goto L_0c43
L_0c35:
	// line 597
L_0c43:
	// line 603
	if 14 != 13 {
		goto L_0dac
	}
	// line 560
	// line 603
	if 1 != 14 {
		goto L_0d2b
	}
	// line 597
	// line 603
	goto L_0d44
	// line 604
	v12 := fmt.Sprintf("5h quota active (%.1f%%, weekly not applicable)", 47, 1, 25)
	_ = v12
	return
	// line 597
	// line 603
	goto L_0d44
	// line 597
	// line 603
	goto L_0d44
L_0d2b:
	// line 597
	// line 603
	goto L_0d44
	// line 597
	// line 603
	goto L_0d44
	// line 597
	// line 603
	goto L_0d44
	// line 597
L_0d44:
	// line 606
	if 16 != 13 {
		goto L_0dac
	}
	// line 603
	// line 606
	if 1 != 7 {
		goto L_0dac
	}
	// line 607
	return
L_0dac:
	// line 609
	if 17 != 7 {
		goto L_0e42
	}
	if 0 != 13 {
		goto L_0e2a
	}
	// line 560
	// line 609
	goto L_0e46
	// line 610
	return
	// line 560
	// line 609
	goto L_0e46
	// line 560
	// line 609
	goto L_0e46
L_0e2a:
	// line 560
	// line 609
	goto L_0e46
	// line 560
	// line 609
	goto L_0e46
	// line 560
	// line 609
	goto L_0e46
	// line 560
	// line 609
	goto L_0e46
L_0e42:
	// line 560
L_0e46:
	// line 612
	if 17 != 14 {
		goto L_0f4c
	}
	// line 560
	// line 612
	if 0 != 14 {
		goto L_0ec8
	}
	// line 560
	// line 612
	goto L_0ee4
	// line 613
	return
	// line 560
	// line 612
	goto L_0ee4
	// line 560
	// line 612
	goto L_0ee4
L_0ec8:
	// line 560
	// line 612
	goto L_0ee4
	// line 560
	// line 612
	goto L_0ee4
	// line 560
	// line 612
	goto L_0ee4
	// line 560
L_0ee4:
	// line 615
	if 17 != 14 {
		goto L_0f4c
	}
	// line 612
	// line 615
	if 0 != 7 {
		goto L_0f4c
	}
	// line 616
	return
L_0f4c:
	// line 619
	return
	// line 533
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.ClassifyQuotaState
// Source: internal/engines/antigravity/automation/model_quota.go:634 (VA: 0x1409d7000, Size: 4000 bytes)
func ClassifyQuotaState(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 634
	// line 641
	// line 636
	// line 644
	if arg0 == nil {
		goto L_0ebd
	}
	// line 650
	// line 651
	// line 654
	// line 655
	// line 656
	v1 := fmt.Sprintf("telemetry error: %s", 19, 1, arg5)
	_ = v1
	// line 657
	return
	// line 644
	// line 660
	v2 := telemetry.NormalizeTier(1, 4, arg5)
	_ = v2
	goto L_023f
L_023f:
	// line 662
	// line 664
	// line 665
	goto L_03c0
	// line 666
	// line 667
L_03c0:
	// line 730
	// line 731
	// line 732
	// line 733
	// line 734
	// line 735
	// line 736
	// line 738
	v3 := collectRawFamilyDisabledFlags(arg5)
	_ = v3
	// line 739
	// line 740
	// line 742
	// line 740
	// line 742
	// line 743
	// line 744
	// line 745
	// line 746
	// line 747
	// line 748
	goto L_05b2
	// line 750
	// line 624
	// line 750
	goto L_05a2
	// line 627
	// line 750
	goto L_05a2
L_05a2:
L_05b2:
	// line 752
	// line 754
	// line 755
	// line 756
	return
	// line 759
	// line 624
	// line 759
	goto L_0692
	// line 627
	// line 759
	goto L_0692
L_0692:
	// line 739
	// line 762
	if 4 == nil {
		goto L_06da
	}
	if 13 != 7 {
		goto L_06b2
	}
L_06b2:
	// line 764
	goto L_07be
	// line 739
	// line 765
	if 14 == nil {
		goto L_06da
	}
	// line 766
	goto L_07be
L_06da:
	// line 767
	if 14 < nil {
		goto L_0736
	}
	// line 624
	if 14 <= nil {
		goto L_0705
	}
	// line 768
	goto L_07be
L_0705:
	// line 627
	if 14 < nil {
		goto L_0725
	}
	// line 768
	goto L_07be
L_0725:
	goto L_07be
L_0736:
	// line 769
	if 13 != 7 {
		goto L_0752
	}
L_0752:
	// line 662
	// line 769
	if 0 == nil {
		goto L_0772
	}
	goto L_078c
L_0772:
	// line 771
	goto L_07be
	// line 769
	goto L_078c
L_078c:
	// line 772
	if 13 != 7 {
		goto L_07a4
	}
L_07a4:
	// line 773
	goto L_07be
L_07be:
	// line 778
	// line 779
	// line 780
	v4 := EvaluateCycleTruthTable("NOT_APP", 7, "VALID_HEALTHY", 13, arg5)
	_ = v4
	// line 781
	return
	// line 669
	v5 := strings.ToLower("VALID_HEALTHY", 13, 4)
	_ = v5
	// line 670
	// line 671
	// line 672
	// line 673
	return
	// line 669
	// line 676
	v6 := evaluateExtensionBuckets(v1, "unknown model quota family", 13, 4)
	_ = v6
	// line 677
	// line 676
	// line 677
	// line 684
	// line 685
	// line 686
	// line 687
	// line 688
	// line 689
	// line 690
	// line 693
	// line 706
	// line 624
	// line 706
	goto L_0aee
	// line 627
	// line 706
	goto L_0aee
L_0aee:
	// line 709
	if 13 != 7 {
		goto L_0b1c
	}
L_0b1c:
	// line 711
	goto L_0bc4
	// line 709
	// line 712
	// line 713
	goto L_0bc4
	// line 714
	// line 624
	// line 715
	goto L_0bc4
	// line 627
	// line 715
	goto L_0bc4
	goto L_0bc4
	// line 719
	if 13 != 7 {
		goto L_0bb0
	}
L_0bb0:
	// line 720
	// line 719
L_0bc4:
	// line 724
	// line 725
	// line 726
	v7 := EvaluateCycleTruthTable("VALID_DEPLETE", 14, "VALID_HEALTHY", 13)
	_ = v7
	// line 727
	return
	// line 694
	// line 695
	// line 696
	// line 697
	// line 698
	// line 699
	// line 701
	// line 702
	v8 := fmt.Sprintf("model %s is disabled/locked", 27, 1, 4)
	_ = v8
	// line 703
	return
	// line 678
	// line 679
	// line 680
	v9 := fmt.Sprintf("no quota bucket matching model token %q", 39, 1, 4)
	_ = v9
	// line 681
	return
L_0ebd:
	// line 645
	// line 646
	// line 647
	return
	// line 634
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.findExactActiveModelQuotaItem
// Source: internal/engines/antigravity/automation/model_quota.go:786 (VA: 0x1409d7fa0, Size: 2400 bytes)
func findExactActiveModelQuotaItem(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 786
	// line 787
	if arg1 == nil {
		goto L_018d
	}
	// line 790
	v1 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1121
	// line 17
	// line 102
	if 3419195724852916077 != nil {
		goto L_00c0
	}
	// line 103
L_00c0:
	// line 790
	// line 791
	v3 := strings.TrimSpace(arg5, arg6, arg3, arg4)
	_ = v3
	v4 := strings.ToLower(v3, arg3, arg4, arg5)
	_ = v4
	// line 1121
	// line 17
	// line 102
	if 3419195724852916077 != nil {
		goto L_0120
	}
	// line 103
L_0120:
	// line 791
	// line 792
	v5 := strings.TrimSpace(arg7, arg8, arg3, arg4, arg5)
	_ = v5
	v6 := strings.ToLower(v5, arg3, arg4, arg5)
	_ = v6
	// line 793
	// line 794
	return
	// line 832
	// line 792
	// line 799
	goto L_01c2
L_018d:
	// line 788
	return
L_019a:
	// line 799
	// line 832
	// line 799
	// line 832
L_01c2:
	// line 799
	if arg1 <= nil {
		goto L_0534
	}
	// line 800
	// line 801
	v7 := telemetry.IsSummaryBucketName()
	_ = v7
	// line 800
	// line 801
	if v7 == nil {
		goto L_023c
	}
	// line 799
	// line 802
	goto L_019a
L_023c:
	// line 800
	// line 804
	v8 := strings.TrimSpace(arg0)
	_ = v8
	v9 := strings.ToLower(v8, arg0)
	_ = v9
	// line 805
	v10 := stripDisabledModelSuffix(v9, arg0)
	_ = v10
	// line 806
	goto L_02b7
	// line 805
	// line 806
	// line 832
	// line 806
	goto L_02b7
L_02b7:
	if 0 == nil {
		goto L_02c7
	}
	// line 832
	// line 806
	goto L_02f8
L_02c7:
	// line 793
	// line 806
	goto L_02f8
	// line 832
	// line 806
	goto L_02f8
L_02f8:
	if 0 != nil {
		goto L_0319
	}
	// line 801
	// line 806
	goto L_019a
L_0319:
	// line 1264
	v11 := strings.Index(v9, "disabled", 8, arg0)
	_ = v11
	// line 63
	// line 807
	if v11 < nil {
		goto L_039a
	}
	// line 808
	if 0 == nil {
		goto L_0373
	}
L_0373:
	// line 809
	goto L_0385
L_0385:
	// line 801
	goto L_019a
L_039a:
	// line 812
	// line 593
	// line 596
	// line 606
	// line 609
	// line 593
	// line 812
	goto L_046c
	// line 593
	// line 596
	// line 597
	// line 598
	// line 812
	goto L_046c
	// line 601
	// line 812
	goto L_046c
	// line 606
	// line 593
	// line 606
	// line 812
	goto L_046c
	// line 609
	// line 610
	// line 812
	goto L_046c
	// line 613
L_046c:
	// line 593
	// line 597
	// line 593
	// line 609
	// line 593
	// line 812
	goto L_050f
	// line 593
	// line 596
	// line 597
	// line 598
	// line 812
	goto L_050f
	// line 601
	// line 812
	goto L_050f
	// line 606
	// line 593
	// line 606
	// line 812
	goto L_050f
	// line 609
	// line 610
	// line 812
	goto L_050f
	// line 613
L_050f:
	// line 812
	goto L_0527
	// line 801
L_0527:
	goto L_019a
L_0534:
	// line 818
	// line 821
	// line 827
	goto L_05a0
	// line 822
	return
	// line 819
	return
L_0569:
	// line 827
	// line 832
	// line 827
	// line 832
L_05a0:
	// line 827
	if arg1 <= nil {
		goto L_08b9
	}
	// line 828
	// line 829
	v12 := telemetry.IsSummaryBucketName(arg0)
	_ = v12
	// line 828
	// line 829
	if v12 == nil {
		goto L_0615
	}
	// line 827
	// line 830
	goto L_0569
L_0615:
	// line 828
	// line 832
	v13 := matchesModelItem(v2)
	_ = v13
	if v13 != nil {
		goto L_0689
	}
	// line 829
	// line 827
	// line 833
	goto L_0569
L_0689:
	// line 835
	v14 := strings.TrimSpace(arg0)
	_ = v14
	v15 := strings.ToLower(v14, arg0)
	_ = v15
	// line 1264
	v16 := strings.Index(v15, "disabled", 8, arg0)
	_ = v16
	// line 63
	// line 836
	if v16 < nil {
		goto L_0725
	}
	// line 837
	if 0 == nil {
		goto L_06fc
	}
L_06fc:
	// line 838
	goto L_070e
L_070e:
	// line 829
	goto L_0569
L_0725:
	// line 841
	if arg0 == nil {
		goto L_089c
	}
	// line 593
	// line 596
	// line 606
	// line 609
	// line 593
	// line 841
	goto L_07f5
	// line 593
	// line 596
	// line 597
	// line 598
	// line 841
	goto L_07f5
	// line 601
	// line 841
	goto L_07f5
	// line 606
	// line 593
	// line 606
	// line 841
	goto L_07f5
	// line 609
	// line 610
	// line 841
	goto L_07f5
	// line 613
L_07f5:
	// line 593
	// line 596
	// line 593
	// line 609
	// line 593
	// line 841
	goto L_0894
	// line 593
	// line 596
	// line 597
	// line 598
	// line 841
	goto L_0894
	// line 601
	// line 841
	goto L_0894
	// line 606
	// line 593
	// line 606
	// line 841
	goto L_0894
	// line 609
	// line 610
	// line 841
	goto L_0894
	// line 613
L_0894:
	// line 841
	goto L_08ac
L_089c:
	// line 829
L_08ac:
	goto L_0569
L_08b9:
	// line 846
	// line 849
	// line 850
	return
	// line 852
	return
	// line 847
	return
	// line 786
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.EvaluateAccountQuotaWithAlias
// Source: internal/engines/antigravity/automation/model_quota.go:863 (VA: 0x1409d8900, Size: 2880 bytes)
func EvaluateAccountQuotaWithAlias(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 863
	// line 869
	// line 863
	// line 864
	v1 := ResolveActiveModelCategoryWithAlias(arg1, arg2, arg3, arg4, arg5, arg6)
	_ = v1
	// line 865
	v2 := ClassifyQuotaState(arg0, v1, arg4, arg5, arg6)
	_ = v2
	// line 866
	// line 867
	// line 869
	if arg0 == nil {
		goto L_0a55
	}
	// line 873
	v3 := telemetry.NormalizeTier(v1, arg4, arg5, arg6)
	_ = v3
	// line 874
	v4 := strings.TrimSpace(arg1, arg2, v1, arg4, arg5, arg6)
	_ = v4
	v5 := strings.ToLower(v4, v1, arg4, arg5, arg6)
	_ = v5
	// line 1121
	// line 17
	// line 102
	if 3419195724852916077 != nil {
		goto L_0248
	}
	// line 103
L_0248:
	// line 874
	// line 875
	v6 := strings.TrimSpace(arg3, arg4, arg5, arg6)
	_ = v6
	v7 := strings.ToLower(v6, arg4, arg5, arg6)
	_ = v7
	// line 1121
	// line 17
	// line 102
	if 3419195724852916077 != nil {
		goto L_02a8
	}
	// line 103
L_02a8:
	// line 875
	// line 876
	v8 := strings.TrimSpace(arg5, arg6, arg4)
	_ = v8
	v9 := strings.ToLower(v8, arg4, arg5, arg6)
	_ = v9
	// line 877
	v10 := isRestrictedModelTier(v5, v7, v9)
	_ = v10
	// line 880
	// line 877
	// line 880
	if v10 == nil {
		goto L_033b
	}
	// line 913
	// line 880
	goto L_07a7
L_033b:
	goto L_07a7
	// line 881
	v11 := findExactActiveModelQuotaItem(arg1, arg2, arg3)
	_ = v11
	// line 880
	// line 881
	goto L_0777
	// line 882
	v12 := strings.ToLower(arg1, arg2, arg3)
	_ = v12
	// line 883
	// line 1264
	v13 := strings.Index(v12, "disabled", 8, arg2, arg3)
	_ = v13
	// line 884
	v14 := strings.TrimSpace(v11, 8, arg2, arg3)
	_ = v14
	// line 593
	// line 596
	// line 593
	// line 609
	// line 593
	// line 885
	goto L_04a2
	// line 593
	// line 596
	// line 597
	// line 598
	// line 885
	goto L_04a2
	// line 601
	// line 885
	goto L_04a2
	// line 606
	// line 593
	// line 606
	// line 885
	goto L_04a2
	// line 609
	// line 610
	// line 885
	goto L_04a2
	// line 613
L_04a2:
	// line 63
	// line 886
	if v13 < nil {
		goto L_04c3
	}
	// line 884
	// line 886
	// line 63
	// line 886
	goto L_04c3
	// line 63
L_04c3:
	// line 889
	if v13 < nil {
		goto L_04db
	}
	// line 884
	// line 889
	// line 880
	// line 889
	goto L_0777
L_04db:
	// line 890
	// line 891
	// line 892
	// line 893
	// line 894
	// line 884
	// line 895
	// line 889
	// line 896
	v15 := time.Parse("2006-01-02T15:04:05.999999999Z07:00", 35, arg2, arg3)
	_ = v15
	// line 897
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 897
	goto L_0694
	// line 898
	v16 := time.Parse("2006-01-02T15:04:05Z07:00", 25, v15, arg3)
	_ = v16
	// line 899
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 899
L_0694:
	// line 624
	// line 902
	goto L_06dc
	// line 627
	// line 902
	goto L_06dc
L_06dc:
	// line 903
	// line 904
	// line 905
	v17 := EvaluateCycleTruthTable("NOT_APPLICABLE", 14, "VALID_HEALTHYB", 13, v16, arg3)
	_ = v17
	// line 880
	// line 905
	goto L_0777
	// line 880
L_0777:
	// line 913
	goto L_07a7
	// line 880
	// line 913
	// line 880
	goto L_07a7
	// line 913
L_07a7:
	if "VALID_HEALTHYB" != 4 {
		goto L_07b5
	}
L_07b5:
	if "VALID_HEALTHYB" != 0 {
		goto L_09fb
	}
	// line 914
	v18 := findExactActiveModelQuotaItem(arg1, arg2, arg3)
	_ = v18
	// line 915
	v19 := strings.ToLower(arg1, arg2, arg3)
	_ = v19
	// line 1264
	v20 := strings.Index(v19, "disabled", 8, arg2, arg3)
	_ = v20
	// line 63
	// line 916
	if v20 >= nil {
		goto L_09fb
	}
	// line 606
	// line 593
	// line 597
	// line 593
	// line 609
	// line 593
	// line 917
	goto L_0907
	// line 593
	// line 596
	// line 597
	// line 598
	// line 917
	goto L_0907
	// line 601
	// line 917
	goto L_0907
	// line 606
	// line 593
	// line 606
	// line 917
	goto L_0907
	// line 609
	// line 610
	// line 917
	goto L_0907
	// line 613
L_0907:
	// line 918
	// line 606
	// line 918
	goto L_0924
	// line 606
L_0924:
	// line 918
	// line 919
	// line 922
	// line 924
	// line 925
	v21 := fmt.Sprintf("active model %s depleted (%.1f%% <= 2%%)", 40, 2, arg3)
	_ = v21
L_09fb:
	// line 931
	return
L_0a55:
	// line 870
	return
	// line 863
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.matchesExtensionRawBucket
// Source: internal/engines/antigravity/automation/model_quota.go:934 (VA: 0x1409d9440, Size: 288 bytes)
func matchesExtensionRawBucket(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 934
	// line 935
	if arg0 == nil {
		goto L_0087
	}
	if arg2 == nil {
		goto L_0087
	}
	// line 938
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	v2 := strings.EqualFold(v1, arg1, arg2, arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_007c
	}
	// line 941
	v3 := strings.ToLower(arg0, arg2, arg4, arg5)
	_ = v3
	v4 := strings.FieldsFunc(v3, arg0, arg2, arg4, arg5)
	_ = v4
	goto L_0096
L_007c:
	// line 939
	return
L_0087:
	// line 936
	return
L_008f:
	// line 941
L_0096:
	// line 944
	if arg2 != nil {
		goto L_008f
	}
	// line 941
	// line 944
	// line 941
	// line 944
	// line 941
	// line 944
	goto L_008f
	// line 945
	return
	// line 948
	return
	// line 934
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.matchesExtensionRawBucket.func1
// Source: internal/engines/antigravity/automation/model_quota.go:941 (VA: 0x1409ea680, Size: 96 bytes)
func _matchesExtensionRawBucket_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 941
	// line 942
	v1 := unicode.IsSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0039
	}
	if arg0 == 45 {
		goto L_0039
	}
	if arg0 == 95 {
		goto L_0039
	}
	if arg0 == 58 {
		goto L_0039
	}
	if arg0 == 47 {
		goto L_0039
	}
	if arg0 != 40 {
		goto L_0042
	}
L_0039:
	goto L_0048
L_0042:
L_0048:
	return
	// line 941
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.parseModelMajorVersion
// Source: internal/engines/antigravity/automation/model_quota.go:951 (VA: 0x1409d9560, Size: 288 bytes)
func parseModelMajorVersion(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 951
	// line 952
	if arg1 < 2 {
		goto L_0040
	}
	// line 953
L_0040:
	// line 955
	if arg1 == nil {
		goto L_006d
	}
	// line 958
	// line 342
	v1 := strings.genSplit(arg0, arg1, ".", 1, -1)
	_ = v1
	// line 959
	// line 342
	// line 959
	goto L_0080
L_006d:
	// line 956
	return
L_0077:
	// line 959
L_0080:
	if 0 <= nil {
		goto L_00c2
	}
	// line 960
	// line 959
	// line 960
	goto L_00a0
	// line 963
L_00a0:
	if 0 >= nil {
		goto L_0077
	}
	// line 964
	goto L_00f2
	// line 961
	return
L_00c2:
	// line 969
	v2 := strconv.Atoi()
	_ = v2
	// line 970
	// line 971
	return
	// line 973
	return
	// line 969
L_00f2:
	// line 965
	return
	// line 951
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.tokenizeModelField
// Source: internal/engines/antigravity/automation/model_quota.go:976 (VA: 0x1409d9680, Size: 160 bytes)
func tokenizeModelField(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 976
	// line 977
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	v3 := v2.ReplaceAllString(" ", 1)
	_ = v3
	v4 := strings.TrimSpace(v3, " ", 1)
	_ = v4
	// line 978
	// line 979
	return
	// line 981
	v5 := strings.FieldsFunc(" ", 1)
	_ = v5
	return
	// line 976
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.tokenizeModelField.func1
// Source: internal/engines/antigravity/automation/model_quota.go:981 (VA: 0x1409ea620, Size: 96 bytes)
func _tokenizeModelField_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 981
	// line 982
	v1 := unicode.IsSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0039
	}
	if arg0 == 45 {
		goto L_0039
	}
	if arg0 == 95 {
		goto L_0039
	}
	if arg0 == 58 {
		goto L_0039
	}
	if arg0 == 47 {
		goto L_0039
	}
	if arg0 != 40 {
		goto L_0042
	}
L_0039:
	goto L_0048
L_0042:
L_0048:
	return
	// line 981
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.isRestrictedModelTier
// Source: internal/engines/antigravity/automation/model_quota.go:989 (VA: 0x1409d9720, Size: 992 bytes)
func isRestrictedModelTier(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 989
	// line 996
	// line 991
	v1 := tokenizeModelField(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 992
	v2 := tokenizeModelField(arg2, arg3, arg4, arg5)
	_ = v2
	// line 993
	v3 := tokenizeModelField(arg4, arg5, arg2, arg3)
	_ = v3
	// line 990
	// line 996
	goto L_0100
L_00ef:
L_0100:
	if 0 >= 3 {
		goto L_027d
	}
	// line 999
	// line 996
	// line 999
	goto L_0129
L_0122:
L_0129:
	// line 1000
	// line 1001
	// line 1005
	goto L_0122
	// line 1000
	// line 1001
	goto L_0288
	// line 1000
	// line 1001
	// line 1005
	goto L_0122
	// line 1003
	// line 1004
	goto L_0122
	// line 1005
	// line 1006
	goto L_0122
	// line 1001
	goto L_0288
	if 7954878045178067304 != 12 {
		goto L_0122
	}
	goto L_0288
	// line 996
	// line 999
	// line 1009
	if 1 == nil {
		goto L_0272
	}
	// line 996
	// line 999
	// line 996
	// line 1010
	goto L_0322
L_0272:
	// line 999
	// line 1019
	if 1 == nil {
		goto L_00ef
	}
	// line 1020
	goto L_02b1
L_027d:
	// line 1031
	return
L_0288:
	// line 1002
	return
	// line 1020
	// line 996
L_02b1:
	// line 1020
	// line 1021
	v4 := parseModelMajorVersion(arg2)
	_ = v4
	// line 1022
	if v4 >= 5 {
		goto L_02e9
	}
	// line 996
	// line 1025
	goto L_00ef
L_02e9:
	// line 1023
	return
	// line 1010
	// line 996
	// line 1020
	// line 999
L_0322:
	// line 1010
	// line 1011
	v5 := parseModelMajorVersion(arg2)
	_ = v5
	// line 1012
	if v5 >= 4 {
		goto L_0366
	}
	// line 996
	// line 1020
	// line 999
	// line 1015
	goto L_0374
L_0366:
	// line 1013
	return
L_0374:
	// line 1020
	goto L_0272
	// line 989
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.hasWordBoundaryContains
// Source: internal/engines/antigravity/automation/model_quota.go:1051 (VA: 0x1409d9b00, Size: 512 bytes)
func hasWordBoundaryContains(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1051
	// line 1052
	if arg1 == nil {
		goto L_002a
	}
	if arg3 != nil {
		goto L_0032
	}
L_002a:
	// line 1053
	return
L_0032:
	// line 1052
	// line 1055
	if arg3 != arg1 {
		goto L_0071
	}
	// line 1052
	// line 1055
	if 0 != nil {
		goto L_0079
	}
	// line 1264
L_0071:
	// line 1058
	// line 1264
	v1 := strings.Index(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1059
	goto L_0091
L_0079:
	// line 1056
	return
L_0084:
	// line 1070
L_0091:
	// line 1059
	if 1 < nil {
		goto L_01a5
	}
	// line 1060
	if 1 != nil {
		goto L_00ad
	}
	// line 1062
	// line 1060
	goto L_00f9
L_00ad:
	if arg1 <= 0 {
		goto L_01b7
	}
	// line 1076
	if arg5 <= 25 {
		goto L_00dd
	}
	if arg5 > 25 {
		goto L_00e4
	}
L_00dd:
	goto L_00f6
L_00e4:
	goto L_00f6
L_00f6:
	// line 1060
L_00f9:
	// line 1061
	// line 1062
	if arg1 != arg5 {
		goto L_010f
	}
	goto L_014f
L_010f:
	if arg1 <= arg5 {
		goto L_01b2
	}
	// line 1076
	if arg6 <= 25 {
		goto L_0130
	}
	if arg6 > 25 {
		goto L_0138
	}
L_0130:
	goto L_014b
L_0138:
	if 1 < 48 {
		goto L_0148
	}
	goto L_014b
L_0148:
L_014b:
	// line 1062
L_014f:
	// line 1060
	// line 1063
	// line 1062
	// line 1063
	if 0 != nil {
		goto L_019a
	}
	// line 1066
	if arg1 < 0 {
		goto L_01ad
	}
	// line 1059
	// line 1066
	// line 1264
	v2 := strings.Index(1, arg1, arg2, arg3)
	_ = v2
	// line 1067
	if v2 >= nil {
		goto L_0084
	}
	goto L_01a5
L_019a:
	// line 1064
	return
L_01a5:
	// line 1072
	return
L_01ad:
	// line 1066
L_01b2:
	// line 1062
L_01b7:
	// line 1060
	// line 1051
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.stripDisabledModelSuffix
// Source: internal/engines/antigravity/automation/model_quota.go:1079 (VA: 0x1409d9d00, Size: 288 bytes)
func stripDisabledModelSuffix(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1079
	// line 1080
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1121
	// line 17
	// line 102
	if 3419195724852916077 != nil {
		goto L_0059
	}
	// line 103
L_0059:
	// line 1080
	// line 21
	// line 1080
	// line 21
	// line 109
	if v1 == nil {
		goto L_0099
	}
	// line 21
	// line 1083
	// line 1127
	goto L_00a3
L_0099:
	// line 1083
	// line 1081
L_00a3:
	// line 21
	// line 1081
	// line 21
	// line 109
	if v1 == nil {
		goto L_00db
	}
	// line 21
	// line 1083
	// line 1127
	goto L_00e5
L_00db:
	// line 1083
	// line 1082
L_00e5:
	// line 1083
	return
	// line 1079
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.stripThinkingLevelSuffix
// Source: internal/engines/antigravity/automation/model_quota.go:1100 (VA: 0x1409d9e20, Size: 352 bytes)
func stripThinkingLevelSuffix(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1100
	// line 1101
	v1 := strings.ToLower(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1102
	goto L_0046
L_003f:
L_0046:
	// line 21
	goto L_00cb
	// line 1102
	// line 21
	// line 1102
	// line 21
	goto L_00cb
L_00cb:
	// line 507
	// line 1103
	if 0 == nil {
		goto L_003f
	}
	// line 21
	// line 1103
	// line 21
	// line 1127
	// line 21
	goto L_0127
	// line 1104
	// line 21
	// line 1104
L_0127:
	// line 21
	// line 109
	if 0 != nil {
		goto L_012e
	}
	// line 1104
L_012e:
	return
	// line 1107
	return
	// line 1100
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.hasConcreteModelCatalogItems
// Source: internal/engines/antigravity/automation/model_quota.go:1110 (VA: 0x1409d9f80, Size: 160 bytes)
func hasConcreteModelCatalogItems(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1110
	// line 1111
	goto L_0026
L_0015:
L_0026:
	// line 1112
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	// line 1113
	v2 := telemetry.IsSummaryBucketName(v1, arg3, arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_0015
	}
	// line 1114
	return
	// line 1117
	return
	// line 1110
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.matchesModelItem
// Source: internal/engines/antigravity/automation/model_quota.go:1122 (VA: 0x1409da020, Size: 2784 bytes)
func matchesModelItem(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1122
	// line 1129
	// line 1123
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1124
	v3 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v3
	v4 := strings.ToLower(v3, arg2, arg3, arg4, arg5)
	_ = v4
	// line 1125
	v5 := stripDisabledModelSuffix(v2, arg2, arg3, arg4, arg5)
	_ = v5
	// line 1126
	v6 := stripThinkingLevelSuffix(v5, arg2, arg3, arg4, arg5)
	_ = v6
	// line 1129
	if arg7 == nil {
		goto L_04cd
	}
	// line 1039
	// line 1042
	// line 1130
	goto L_01c6
	// line 1042
	if v5 == nil {
		goto L_0125
	}
	// line 1045
	// line 1042
	// line 1039
	// line 1134
	// line 1042
	// line 1130
	goto L_01c6
L_0125:
	// line 1042
	// line 1045
	// line 1042
	// line 1134
	// line 1045
	goto L_0180
	// line 502
	// line 17
	// line 1042
	// line 1134
	// line 1045
L_0180:
	// line 1042
	// line 1045
	// line 1035
	// line 1045
	// line 1130
	goto L_01c6
	// line 1042
	// line 1045
L_01c6:
	// line 1130
	// line 1039
	// line 1133
	// line 1130
	goto L_02d9
	// line 1042
	if arg6 == nil {
		goto L_022d
	}
	// line 1045
	// line 1133
	// line 1039
	// line 1134
	// line 1045
	// line 1133
	// line 1130
	goto L_02d9
L_022d:
	// line 1042
	// line 1045
	// line 1042
	// line 1134
	// line 17
	// line 1045
	goto L_028c
	// line 502
	// line 17
	// line 1042
	// line 1134
	// line 1045
L_028c:
	// line 1042
	// line 1045
	// line 1035
	// line 1045
	// line 1130
	goto L_02d9
	// line 1133
	// line 1045
L_02d9:
	// line 1130
	if 0 == nil {
		goto L_02ec
	}
	// line 1131
	return
L_02ec:
	// line 1133
	v7 := stripThinkingLevelSuffix(arg6, arg7, v5)
	_ = v7
	// line 1134
	// line 1133
	// line 1042
	if v6 == nil {
		goto L_035b
	}
	// line 1045
	// line 1042
	// line 1135
	goto L_03e6
L_035b:
	// line 1042
	// line 1045
	// line 1042
	// line 1045
	goto L_03a3
	// line 502
	// line 17
	// line 1042
	// line 1045
L_03a3:
	if v6 == nil {
		goto L_03df
	}
	// line 1042
	// line 1045
	// line 1035
	// line 1045
	// line 1135
	goto L_03e6
L_03df:
	// line 1042
	// line 1045
L_03e6:
	// line 1135
	goto L_04a1
	// line 1042
	if 1 == nil {
		goto L_041d
	}
	// line 1147
	// line 1045
	// line 1135
	goto L_04a1
L_041d:
	// line 1042
	// line 1045
	// line 17
	// line 1042
	// line 1045
	goto L_0464
	// line 502
	// line 17
	// line 1042
	// line 1045
	// line 1042
	// line 1045
L_0464:
	// line 1042
	// line 1045
	// line 1035
	// line 1045
	// line 1135
	goto L_04a1
L_04a1:
	// line 1134
	if 0 == nil {
		goto L_04bd
	}
	// line 1136
	return
	// line 1147
	// line 1045
L_04bd:
	// line 1141
	// line 1147
L_04cd:
	// line 1141
	if arg5 == nil {
		goto L_0517
	}
	if arg5 == arg7 {
		goto L_04e6
	}
	goto L_0520
L_04e6:
	// line 1147
	// line 1141
	// line 1045
	// line 1141
	goto L_0520
L_0517:
L_0520:
	if 0 == nil {
		goto L_0936
	}
	// line 1039
	if arg5 != nil {
		goto L_0534
	}
	goto L_053e
L_0534:
L_053e:
	// line 1042
	// line 1142
	goto L_0626
	// line 1042
	if v5 == nil {
		goto L_058f
	}
	// line 1045
	// line 1039
	// line 1141
	// line 1147
	// line 1042
	// line 1142
	goto L_0626
L_058f:
	// line 1042
	// line 1045
	// line 1042
	// line 1147
	// line 1045
	goto L_05e1
	// line 502
	// line 17
	// line 1042
	// line 1147
	// line 1045
L_05e1:
	// line 1042
	// line 1045
	// line 1035
	// line 1045
	// line 1142
	goto L_0626
	// line 1042
	// line 1045
L_0626:
	// line 1142
	// line 1039
	// line 1141
	// line 1039
	if arg5 != nil {
		goto L_0648
	}
	// line 17
	// line 1142
	goto L_072f
L_0648:
	// line 1042
	if 0 != arg5 {
		goto L_06af
	}
	if arg4 == nil {
		goto L_068d
	}
	// line 1045
	// line 17
	// line 1147
	// line 17
	// line 1142
	goto L_072f
L_068d:
	// line 1042
	// line 1045
	// line 1042
	// line 1147
	// line 17
L_06af:
	// line 1045
	goto L_06e0
	// line 502
	// line 17
	// line 1042
	// line 1147
	// line 1045
L_06e0:
	// line 1042
	// line 1045
	// line 1035
	// line 1045
	// line 1142
	goto L_072f
	// line 17
	// line 1045
L_072f:
	// line 1142
	if 0 == nil {
		goto L_0741
	}
	// line 1143
	return
L_0741:
	// line 17
	if arg5 >= 18 {
		goto L_074b
	}
	goto L_0780
L_074b:
	// line 1146
	// line 1147
	// line 1146
	// line 502
	// line 1045
L_0780:
	// line 502
	// line 1145
	if arg4 != nil {
		goto L_0936
	}
	// line 1146
	v8 := stripThinkingLevelSuffix(arg4, arg5)
	_ = v8
	// line 1147
	// line 1146
	// line 1042
	if v6 == nil {
		goto L_07ee
	}
	// line 1045
	// line 1042
	// line 1148
	goto L_0880
L_07ee:
	// line 1042
	// line 1045
	// line 1042
	// line 1045
	goto L_0839
	// line 502
	// line 17
	// line 1042
	// line 1045
L_0839:
	if v6 == nil {
		goto L_0879
	}
	// line 1042
	// line 1045
	// line 1035
	// line 1045
	// line 1148
	goto L_0880
L_0879:
	// line 1042
	// line 1045
L_0880:
	// line 1148
	goto L_0924
	// line 1042
	if 1 == nil {
		goto L_08ab
	}
	// line 1148
	goto L_0924
L_08ab:
	// line 1042
	// line 1045
	// line 17
	// line 1042
	// line 1045
	goto L_08ed
	// line 502
	// line 17
	// line 1042
	// line 1045
L_08ed:
	if v8 == nil {
		goto L_0922
	}
	// line 1042
	// line 1045
	// line 1035
	// line 1045
	// line 1148
	goto L_0924
L_0922:
L_0924:
	// line 1147
	if 0 == nil {
		goto L_0936
	}
	// line 1149
	return
L_0936:
	// line 1155
	// line 1156
	v9 := strings.EqualFold(v4)
	_ = v9
	if v9 != nil {
		goto L_0990
	}
	v10 := hasWordBoundaryContains(v4)
	_ = v10
	if v10 == nil {
		goto L_099e
	}
L_0990:
	// line 1157
	return
L_099e:
	// line 1159
	v11 := v4.ReplaceAllString(" ", 1)
	_ = v11
	v12 := strings.TrimSpace(v11, " ", 1)
	_ = v12
	// line 1160
	var recv13 any
	v13 := recv13.ReplaceAllString(" ", 1)
	_ = v13
	v14 := strings.TrimSpace(v13, " ", 1)
	_ = v14
	// line 1161
	goto L_0a28
L_0a28:
	if v12 == nil {
		goto L_0a3a
	}
	// line 1162
	return
L_0a3a:
	// line 1166
	return
	// line 1045
	// line 1122
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.isExtensionBucketEligible
// Source: internal/engines/antigravity/automation/model_quota.go:1169 (VA: 0x1409dab00, Size: 192 bytes)
func isExtensionBucketEligible(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1169
	// line 1170
	v1 := evaluateExtensionBuckets(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1171
	// line 1174
	// line 1175
	return
	// line 1177
	// line 1180
	// line 1177
	// line 1178
	return
	// line 1180
	return
	// line 1172
	return
	// line 1169
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.isMatchedModelItemFamilyEligible
// Source: internal/engines/antigravity/automation/model_quota.go:1193 (VA: 0x1409dabc0, Size: 896 bytes)
func isMatchedModelItemFamilyEligible(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1193
	// line 1194
	if arg2 != nil {
		goto L_0036
	}
	if arg0 != nil {
		goto L_0041
	}
L_0036:
	// line 1195
	return
L_0041:
	// line 1194
	// line 1197
	v1 := ResolveActiveModelCategoryWithAlias(arg3, arg4, arg5, arg6, arg7, arg8)
	_ = v1
	// line 1199
	// line 463
	// line 464
	// line 463
	// line 464
	// line 463
	goto L_017c
	// line 464
	// line 463
	goto L_017c
	// line 464
	// line 463
	goto L_017c
	// line 464
	// line 463
	goto L_017c
	// line 464
	goto L_017c
	goto L_017c
	goto L_017c
	goto L_017c
	// line 465
	// line 267
	// line 465
	// line 267
	// line 465
	// line 267
	// line 465
	// line 1200
	// line 464
	// line 1200
	goto L_017c
	// line 464
	// line 267
	goto L_017c
	// line 464
	// line 465
	goto L_017c
	// line 464
	// line 267
	goto L_017c
	// line 464
	// line 465
	goto L_017c
	// line 464
L_017c:
	// line 1184
	// line 464
	// line 1184
	// line 1201
	goto L_01b2
	// line 464
	// line 1187
	// line 1201
	goto L_01b2
	// line 1190
L_01b2:
	// line 1201
	return
	// line 1203
	// line 463
	// line 464
	// line 463
	// line 464
	// line 463
	goto L_02c2
	// line 464
	// line 463
	goto L_02c2
	// line 464
	// line 463
	goto L_02c2
	// line 464
	// line 463
	goto L_02c2
	// line 464
	goto L_02c2
	goto L_02c2
	goto L_02c2
	goto L_02c2
	// line 465
	// line 267
	// line 465
	// line 267
	// line 465
	// line 267
	// line 465
	// line 1204
	// line 464
	// line 1204
	goto L_02c2
	// line 464
	// line 267
	goto L_02c2
	// line 464
	// line 465
	goto L_02c2
	// line 464
	// line 267
	goto L_02c2
	// line 464
	// line 465
	goto L_02c2
	// line 464
L_02c2:
	// line 1184
	// line 464
	// line 1184
	// line 1205
	goto L_02f6
	// line 464
	// line 1187
	// line 1205
	goto L_02f6
	// line 1190
L_02f6:
	// line 1205
	return
	// line 1208
	return
	// line 1193
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.EvaluateModelEntitlement
// Source: internal/engines/antigravity/automation/model_quota.go:1214 (VA: 0x1409daf40, Size: 3680 bytes)
func EvaluateModelEntitlement(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1214
	// line 1216
	if arg7 != nil {
		goto L_05a3
	}
	// line 1219
	if arg0 == nil {
		goto L_0582
	}
	// line 1216
	// line 1223
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1121
	// line 17
	// line 102
	if 3419195724852916077 != nil {
		goto L_00c7
	}
	// line 103
L_00c7:
	// line 1223
	// line 1224
	v3 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v3
	v4 := strings.ToLower(v3, arg3, arg4, arg5)
	_ = v4
	// line 1121
	// line 17
	// line 102
	if 3419195724852916077 != nil {
		goto L_0127
	}
	// line 103
L_0127:
	// line 1224
	// line 1225
	v5 := strings.TrimSpace(arg5, arg6, arg3, arg4)
	_ = v5
	v6 := strings.ToLower(v5, arg3, arg4, arg5)
	_ = v6
	// line 1226
	v7 := telemetry.NormalizeTier(arg0, arg3, arg4, arg5)
	_ = v7
	// line 1227
	v8 := isRestrictedModelTier(v2, v4, v6)
	_ = v8
	// line 1230
	if v8 == nil {
		goto L_0203
	}
	// line 1231
	return
	// line 1255
	// line 1230
	goto L_0213
L_0203:
	// line 1255
L_0213:
	// line 1235
	// line 1236
	return
	// line 1227
	// line 1240
	v9 := extractDynamicGeminiExtensionToken(arg1, arg2, arg3, arg4, arg5, arg6)
	_ = v9
	// line 1243
	// line 1244
	v10 := evaluateExtensionBuckets(arg0, v9, arg4, arg5, arg6)
	_ = v10
	// line 1245
	// line 1251
	v11 := hasConcreteModelCatalogItems(arg4, arg5, arg6)
	_ = v11
	if v11 == nil {
		goto L_0334
	}
	// line 1243
	// line 1263
	// line 1265
	goto L_07c0
	// line 1243
	// line 1263
	goto L_05c4
L_0334:
	// line 1252
	// line 1255
	// line 463
	// line 464
	// line 465
	// line 267
	// line 465
	// line 267
	// line 465
	// line 267
	// line 465
	// line 267
	goto L_041f
L_041f:
	// line 465
	goto L_042c
L_042c:
	// line 1255
	goto L_0436
L_0436:
	// line 463
	// line 464
	// line 465
	// line 267
	// line 465
	// line 267
	// line 465
	// line 267
	// line 465
	// line 1255
	// line 1256
	return
	// line 1258
	return
	// line 1253
	return
	// line 1246
	// line 1247
	return
	// line 1249
	return
L_0582:
	// line 1220
	return
L_05a3:
	// line 1217
	return
L_05c4:
	// line 1307
	// line 1312
	v12 := ResolveActiveModelCategoryWithAlias(arg1, arg2, arg3, arg4, arg5, arg6)
	_ = v12
	// line 1314
	// line 1315
	v13 := collectRawFamilyDisabledFlags(v12, arg6)
	_ = v13
	// line 1316
	// line 1315
	// line 1316
	// line 1317
	return
	// line 1319
	if 13 != 10 {
		goto L_074d
	}
	// line 1320
	v14 := collectRawFamilyDisabledFlags("DENIED_LOCKED", 13, arg6)
	_ = v14
	// line 1321
	// line 1320
	// line 1321
	// line 1322
	return
L_074d:
	// line 1326
	return
	// line 1308
	return
L_0787:
	// line 1265
	// line 1302
	// line 1243
L_07c0:
	// line 1265
	// line 1266
	// line 1265
	// line 1266
	v15 := telemetry.IsSummaryBucketName(arg0, 21, "MODEL_NOT_PROVISIONED")
	_ = v15
	if v15 == nil {
		goto L_08ab
	}
	// line 1270
	// line 1265
	// line 1267
	goto L_0787
L_08ab:
	// line 1269
	v16 := strings.ToLower("MODEL_NOT_PROVISIONED", 21, 13)
	_ = v16
	v17 := stripDisabledModelSuffix(v16, "MODEL_NOT_PROVISIONED", 21, 13)
	_ = v17
	// line 1270
	goto L_0918
	// line 1269
	// line 1270
	// line 1272
	// line 1270
	goto L_0918
L_0918:
	if 0 == nil {
		goto L_092b
	}
	// line 1272
	// line 1270
	goto L_0964
L_092b:
	goto L_0964
	// line 1272
	// line 1270
	goto L_0964
L_0964:
	if 0 == nil {
		goto L_0a9b
	}
	// line 1271
	if "MODEL_NOT_PROVISIONED" < 13 {
		goto L_098f
	}
	goto L_09b5
L_098f:
	// line 1270
L_09b5:
	// line 1271
	// line 1270
	// line 1271
	goto L_0787
L_0a9b:
	// line 1272
	v18 := matchesModelItem(v2)
	_ = v18
	if v18 == nil {
		goto L_0be7
	}
	// line 1273
	if arg0 < 13 {
		goto L_0b13
	}
	goto L_0b2c
L_0b13:
L_0b2c:
	goto L_0bff
L_0be7:
L_0bff:
	// line 1270
	goto L_0787
	// line 1278
	if "DENIED_ABSENT" == nil {
		goto L_0c40
	}
	// line 1281
L_0c40:
	if "DENIED_ABSENT" == nil {
		goto L_0c4c
	}
	// line 1284
	goto L_0cd5
L_0c4c:
	// line 1302
	v19 := hasConcreteModelCatalogItems(13)
	_ = v19
	if v19 == nil {
		goto L_0ca6
	}
	// line 1227
	// line 1302
	if "ENTITLEMENT_UNKNOWN" != nil {
		goto L_0c85
	}
	// line 1243
	// line 1302
L_0c85:
	// line 1303
	return
L_0ca6:
	// line 1243
	// line 1315
	// line 1302
	goto L_05c4
L_0cbe:
	// line 1284
L_0cd5:
	// line 1285
	// line 1284
	// line 1285
	v20 := strings.ToLower("MODEL_NOT_PROVISIONED", 13)
	_ = v20
	// line 1264
	v21 := strings.Index(v20, "disabled", 8, 13)
	_ = v21
	// line 63
	// line 1286
	if v21 < nil {
		goto L_0db4
	}
	// line 1227
	// line 1291
	if "ENTITLEMENT_UNKNOWN" == nil {
		goto L_0d78
	}
	goto L_0cbe
L_0d78:
	v22 := strings.TrimSpace("disabled", 8, 13)
	_ = v22
	// line 1227
	// line 1291
	goto L_0cbe
	// line 1227
	// line 1291
	goto L_0cbe
L_0db4:
	// line 1284
	// line 1295
	// line 1284
	// line 1295
	if "DENIED_ABSENT" == nil {
		goto L_0de3
	}
	// line 1296
	return
L_0de3:
	// line 1298
	return
	// line 1214
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.IsModelSupportedByAccount
// Source: internal/engines/antigravity/automation/model_quota.go:1332 (VA: 0x1409dbda0, Size: 1120 bytes)
func IsModelSupportedByAccount(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1332
	// line 1333
	if arg0 == nil {
		goto L_03ed
	}
	// line 1337
	v1 := EvaluateModelEntitlement(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1338
	// line 1339
	return
	// line 1343
	v2 := extractDynamicGeminiExtensionToken(arg1, arg2, arg3, arg4, arg5, arg6)
	_ = v2
	// line 1344
	// line 1345
	v3 := isExtensionBucketEligible(arg0, v2, arg4, arg5, arg6)
	_ = v3
	// line 1346
	if v3 != nil {
		goto L_03e5
	}
	// line 1362
	// line 1344
	// line 1352
	// line 1344
	// line 1352
	goto L_0162
	// line 1353
	v4 := findExactActiveModelQuotaItem(arg1, arg2, arg3)
	_ = v4
	// line 1344
	// line 1184
L_0162:
	// line 1366
	// line 1370
	v5 := ResolveActiveModelCategoryWithAlias(arg1, arg2, arg3, arg4, arg5, arg6)
	_ = v5
	// line 1372
	// line 1184
	// line 1373
	goto L_0221
	// line 1187
	// line 1373
	goto L_0221
	// line 1190
L_0221:
	// line 1373
	return
	// line 1374
	// line 1184
	// line 1375
	goto L_0297
	// line 1187
	// line 1190
	// line 1187
	// line 1375
	goto L_0297
	// line 1190
L_0297:
	// line 1375
	return
	// line 1378
	return
	// line 1367
	return
	// line 1353
	// line 1354
	v6 := strings.ToLower(arg4, arg5, arg6)
	_ = v6
	// line 1264
	v7 := strings.Index(v6, "disabled", 8, arg5, arg6)
	_ = v7
	// line 63
	// line 1355
	if v7 >= nil {
		goto L_02e6
	}
L_02e6:
	// line 1356
	return
	// line 593
	// line 597
	// line 593
	// line 609
	// line 593
	// line 1358
	goto L_037f
	// line 593
	// line 596
	// line 597
	// line 598
	// line 1358
	goto L_037f
	// line 601
	// line 1358
	goto L_037f
	// line 609
	// line 610
	// line 1358
	goto L_037f
	// line 613
L_037f:
	// line 1359
	// line 1360
	return
	// line 1362
	v8 := isMatchedModelItemFamilyEligible(arg0, v2, arg1, arg2, arg3)
	_ = v8
	return
L_03e5:
	// line 1347
	return
L_03ed:
	// line 1334
	return
	// line 1332
	goto L_0000
	return
}
