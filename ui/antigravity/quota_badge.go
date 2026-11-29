// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/antigravity/quota_badge.go).
package antigravity

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/internal/engines/antigravity/automation"
	"as-auto-switcher/internal/engines/antigravity/connector"
	"as-auto-switcher/internal/engines/antigravity/model"
	"as-auto-switcher/internal/engines/antigravity/telemetry"
	"fmt"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

// matrixStackedModelCellLayout size=0 bytes
type matrixStackedModelCellLayout struct {
}

// matrixColumnLayout size=0 bytes
type matrixColumnLayout struct {
}

// matrixTableLayout size=0 bytes
type matrixTableLayout struct {
}

// matrixStackedCellLayout size=4 bytes
type matrixStackedCellLayout struct {
	barWidth float32 // +0x0
}

// miniProgressBarLayout size=24 bytes
type miniProgressBarLayout struct {
	fraction  float64 // +0x0
	barWidth  float32 // +0x8
	barHeight float32 // +0xc
	fillWidth float32 // +0x10
}

// dynamicModelRowWidget size=64 bytes
type dynamicModelRowWidget struct {
	modelID  string           // +0x0
	token    string           // +0x10
	label    string           // +0x20
	cell5h   *matrixQuotaCell // +0x30
	cellWeek *matrixQuotaCell // +0x38
}

// matrixQuotaCell size=208 bytes
type matrixQuotaCell struct {
	Container     *v2.Container          // +0x0
	BarContainer  *v2.Container          // +0x8
	Layout        *miniProgressBarLayout // +0x10
	BgTrack       *canvas.Rectangle      // +0x18
	FillBar       *canvas.Rectangle      // +0x20
	PctText       *canvas.Text           // +0x28
	TimeText      *canvas.Text           // +0x30
	IsWeekly      bool                   // +0x38
	container     *v2.Container          // +0x40
	barContainer  *v2.Container          // +0x48
	layout        *miniProgressBarLayout // +0x50
	bgTrack       *canvas.Rectangle      // +0x58
	fillBar       *canvas.Rectangle      // +0x60
	pctText       *canvas.Text           // +0x68
	timeText      *canvas.Text           // +0x70
	isWeekly      bool                   // +0x78
	lastMode      uint8                  // +0x79
	lastPct       string                 // +0x80
	lastPctColor  color.Color            // +0x90
	lastTime      string                 // +0xa0
	lastFillW     float32                // +0xb0
	lastFillColor color.Color            // +0xb8
	lastBarVis    bool                   // +0xc8
}

// Symbol: as-auto-switcher/ui/antigravity.TierColor
// Source: ui/antigravity/quota_badge.go:42 (VA: 0x140a27e80, Size: 320 bytes)
func TierColor(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 42
	// line 43
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToUpper(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 48
	// line 49
	return
	// line 46
	// line 47
	return
	// line 50
	// line 51
	return
	// line 44
	// line 45
	return
	// line 53
	return
	// line 42
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*miniProgressBarLayout).Layout
// Source: ui/antigravity/quota_badge.go:71 (VA: 0x140a27fc0, Size: 416 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *miniProgressBarLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 71
	// line 72
	if arg2 == nil {
		goto L_0130
	}
	// line 75
	// line 77
	if arg2 <= nil {
		goto L_004a
	}
	// line 78
	goto L_004d
L_004a:
L_004d:
	// line 72
	// line 81
	// line 72
	// line 75
	// line 81
	// line 82
	// line 85
	if arg2 <= 1 {
		goto L_012a
	}
	// line 87
	if arg2 < 1 {
		goto L_00e2
	}
	// line 89
	if arg2 <= 1 {
		goto L_00d2
	}
L_00d2:
	// line 92
	goto L_00e5
L_00e2:
L_00e5:
	// line 94
	// line 95
L_012a:
	// line 97
	return
L_0130:
	// line 73
	return
	// line 71
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*miniProgressBarLayout).MinSize
// Source: ui/antigravity/quota_badge.go:100 (VA: 0x140a28160, Size: 32 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *miniProgressBarLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 100
	return
}

// Symbol: as-auto-switcher/ui/antigravity.formatFraction
// Source: ui/antigravity/quota_badge.go:160 (VA: 0x140a28180, Size: 320 bytes)
func formatFraction(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 160
	// line 161
	// line 164
	// line 161
	// line 167
	// line 170
	// line 171
	// line 172
	v1 := fmt.Sprintf("%.0f%%", 6, 1, arg5)
	_ = v1
	return
	// line 174
	v2 := fmt.Sprintf("%.1f%%", 6, 1, arg5)
	_ = v2
	return
	// line 168
	return
	// line 165
	return
	// line 162
	return
	// line 160
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.effectiveQuotaWithTier
// Source: ui/antigravity/quota_badge.go:197 (VA: 0x140a282c0, Size: 384 bytes)
func effectiveQuotaWithTier(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 197
	// line 198
	if arg0 == nil {
		goto L_0146
	}
	// line 201
	v1 := telemetry.NormalizeTier(arg3, arg4, arg5)
	_ = v1
	// line 202
	v2 := telemetry.NormalizeTier(arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 203
	v3 := new(struct{})
	_ = v3
	// line 204
	// line 203
	// line 204
	// line 203
	// line 204
	// line 205
	return
	// line 208
	return
L_0146:
	// line 199
	return
	// line 197
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.applyCycleStatusToCell
// Source: ui/antigravity/quota_badge.go:211 (VA: 0x140a28440, Size: 544 bytes)
func applyCycleStatusToCell(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 211
	// line 212
	if arg0 == nil {
		goto L_01ab
	}
	// line 218
	if arg2 != 6 {
		goto L_00cd
	}
	// line 1384
	v1 := arg0.applyVisualState(6, "[LOCKED]", 8, arg4)
	_ = v1
	// line 219
	goto L_01a5
L_00cd:
	// line 216
	if "[LOCKED]" != 13 {
		goto L_00f6
	}
	goto L_0131
L_00f6:
	if "[LOCKED]" != 14 {
		goto L_0131
	}
	// line 217
	v2 := v1.update(8, arg4, 1)
	_ = v2
	goto L_01a5
L_0131:
	// line 222
	// line 1370
	v3 := arg0.applyVisualState(4, "--", 2, 1)
	_ = v3
L_01a5:
	// line 224
	return
L_01ab:
	// line 213
	return
	// line 211
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.renderCanonicalFamilyRow
// Source: ui/antigravity/quota_badge.go:226 (VA: 0x140a28660, Size: 2176 bytes)
func renderCanonicalFamilyRow(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 226
	// line 237
	// line 236
	v1 := effectiveQuotaWithTier(arg2, arg3, arg4, arg5)
	_ = v1
	// line 237
	if v1 == nil {
		goto L_0805
	}
	// line 236
	// line 240
	v2 := automation.ClassifyQuotaState(v1, arg5, arg6, arg3, arg4)
	_ = v2
	// line 243
	// line 240
L_00a6:
	if v1 != nil {
		goto L_00a6
	}
	// line 241
	// line 242
	goto L_0170
	// line 243
	goto L_0170
	// line 279
L_0170:
	// line 241
	// line 244
	// line 58
	v3 := telemetry.NormalizeTier(v1, arg3)
	_ = v3
	// line 244
	goto L_022e
	// line 62
	if arg6 != 6 {
		goto L_01d3
	}
	goto L_0207
L_01d3:
	if arg5 != 10 {
		goto L_0207
	}
	// line 244
	goto L_022e
L_0207:
	// line 241
	// line 65
	if 0 == nil {
		goto L_0222
	}
	// line 244
	goto L_022e
L_0222:
L_022e:
	// line 247
	// line 248
	if 11 != 10 {
		goto L_032d
	}
	// line 249
	if arg0 == nil {
		goto L_03b3
	}
	// line 1384
	v4 := arg0.applyVisualState(6, "[LOCKED]", 8)
	_ = v4
	// line 250
	goto L_03b3
L_032d:
	// line 252
	if arg0 == nil {
		goto L_03b3
	}
	// line 253
	// line 1370
	v5 := arg0.applyVisualState(4, "--", 2)
	_ = v5
L_03b3:
	// line 255
	if arg1 == nil {
		goto L_0449
	}
	// line 256
	// line 1384
	v6 := arg1.applyVisualState(6, "[LOCKED]", 8)
	_ = v6
L_0449:
	// line 258
	return
	// line 261
	// line 267
	// line 262
	// line 265
	// line 267
	// line 266
	// line 270
	// line 271
	// line 291
	// line 271
	goto L_056d
	// line 272
	if 1 != 7 {
		goto L_055f
	}
	goto L_056d
L_055f:
	// line 291
L_056d:
	// line 275
	if arg0 == nil {
		goto L_078f
	}
	// line 270
	// line 277
	if "[LOCKED]" != 11 {
		goto L_0654
	}
	// line 1370
	v7 := arg0.applyVisualState(4, "--", 2)
	_ = v7
	// line 278
	goto L_076b
L_0654:
	// line 279
	// line 280
	var recv8 any
	v8 := recv8.update(2, 1)
	_ = v8
	goto L_076b
	// line 281
	// line 270
	// line 281
	if 0 == nil {
		goto L_0757
	}
	// line 1370
	v9 := arg0.applyVisualState(4, "--", 2, 1)
	_ = v9
	// line 283
	goto L_076b
L_0757:
	// line 285
	v10 := applyCycleStatusToCell("--", 2, 1)
	_ = v10
L_076b:
	// line 294
	// line 291
L_078f:
	// line 290
	if arg1 == nil {
		goto L_07fc
	}
	// line 291
	// line 292
	v11 := arg1.update(1)
	_ = v11
	goto L_07fc
	// line 294
	v12 := applyCycleStatusToCell(v11)
	_ = v12
L_07fc:
	// line 297
	return
L_0805:
	// line 238
	return
	// line 226
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.dynamicModelRowWidget.updateQuotaWithAccount
// Source: ui/antigravity/quota_badge.go:299 (VA: 0x140a28ee0, Size: 2720 bytes)
func (r dynamicModelRowWidget) updateQuotaWithAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 299
	// line 300
	// line 305
	if arg8 == nil {
		goto L_0821
	}
	// line 310
	v1 := effectiveQuotaWithTier(arg8, arg3, arg4, arg5)
	_ = v1
	// line 311
	v2 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg3, arg4, arg5)
	_ = v3
	// line 312
	v4 := strings.TrimSpace(arg4, arg5, arg3)
	_ = v4
	// line 317
	// line 313
	// line 317
	v5 := automation.EvaluateModelEntitlement(v1, r, arg1, v3, v4)
	_ = v5
	// line 318
	v6 := automation.ClassifyQuotaState(v1, v3, v4)
	_ = v6
	// line 319
	// line 318
	// line 319
	// line 313
	// line 319
	goto L_021b
	goto L_021b
L_021b:
	// line 320
	// line 58
	v7 := telemetry.NormalizeTier(v1, v3)
	_ = v7
	// line 320
	goto L_02de
	// line 62
	goto L_02b6
	if v3 != 10 {
		goto L_02b6
	}
	// line 320
	goto L_02de
L_02b6:
	// line 319
	// line 65
	if 0 == nil {
		goto L_02d2
	}
	// line 320
	goto L_02de
L_02d2:
L_02de:
	// line 323
	goto L_05c0
	if 6079653086346757444 != 13 {
		goto L_056a
	}
	// line 324
	if 11 != 10 {
		goto L_044a
	}
	// line 325
	// line 1384
	v8 := arg6.applyVisualState(6, "[LOCKED]", 8)
	_ = v8
	// line 329
	goto L_04d2
L_044a:
	// line 327
	// line 1370
	v9 := arg6.applyVisualState(4, "--", 2)
	_ = v9
L_04d2:
	// line 329
	// line 1384
	v10 := arg7.applyVisualState(6, "[LOCKED]", 8)
	_ = v10
	// line 329
	goto L_0817
L_056a:
	// line 330
	if 5503192334043333956 != 19 {
		goto L_05c0
	}
	// line 320
	// line 330
	if v5 != nil {
		goto L_06fe
	}
	// line 334
L_05c0:
	if "[LOCKED]" != 11 {
		goto L_067d
	}
	// line 335
	// line 1370
	v11 := arg6.applyVisualState(4, "--", 2)
	_ = v11
	// line 339
	goto L_06bb
L_067d:
	// line 337
	v12 := applyCycleStatusToCell(arg6)
	_ = v12
L_06bb:
	// line 339
	v13 := applyCycleStatusToCell(arg7)
	_ = v13
	goto L_0817
L_06fe:
	// line 331
	// line 1370
	v14 := arg6.applyVisualState(4, "--", 2)
	_ = v14
	// line 332
	// line 1370
	v15 := arg7.applyVisualState(4, "--", 2)
	_ = v15
L_0817:
	// line 341
	return
L_0821:
	// line 306
	v16 := r.updateQuota(arg1, arg2, arg3)
	_ = v16
	// line 307
	return
	// line 301
	// line 1388
	v17 := arg6.applyVisualState(3, "N/A")
	_ = v17
	// line 302
	// line 1388
	v18 := arg7.applyVisualState(3, "N/A")
	_ = v18
	// line 303
	return
	// line 299
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.dynamicModelRowWidget.updateQuota
// Source: ui/antigravity/quota_badge.go:345 (VA: 0x140a29980, Size: 3680 bytes)
func (r dynamicModelRowWidget) updateQuota(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 345
	// line 346
	// line 347
	v1 := r.updateQuotaWithAccount(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 348
	return
	// line 362
	// line 345
	// line 350
	// line 357
	v2 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 358
	// line 357
	// line 359
	// line 362
	if 0 != nil {
		goto L_08e1
	}
	// line 364
	goto L_090c
	// line 358
	goto L_0440
	// line 351
	// line 1388
	v4 := arg6.applyVisualState(3, "N/A")
	_ = v4
	// line 352
	// line 1388
	v5 := arg7.applyVisualState(3, "N/A")
	_ = v5
	// line 353
	return
L_0440:
	// line 383
	if v5 == nil {
		goto L_07c4
	}
	// line 389
	// line 390
	if v5 <= nil {
		goto L_046d
	}
	if v5 <= nil {
		goto L_046d
	}
	if v5 >= nil {
		goto L_0470
	}
L_046d:
	// line 393
L_0470:
	goto L_048d
L_048d:
	// line 395
	// line 267
	// line 396
	// line 397
	// line 383
	// line 393
	// line 399
	// line 393
	// line 399
	if 0 == nil {
		goto L_04ee
	}
	// line 401
	goto L_0585
L_04ee:
	// line 400
	// line 1384
	v6 := arg6.applyVisualState(6, "[LOCKED]", 8)
	_ = v6
	// line 400
	goto L_0630
L_0585:
	// line 401
	// line 404
	// line 1370
	v7 := arg6.applyVisualState(4, "--", 2)
	_ = v7
	// line 404
	goto L_0630
	// line 402
	v8 := arg6.update("--", 2, 1)
	_ = v8
L_0630:
	// line 407
	// line 267
	// line 408
	// line 409
	// line 412
	// line 413
	// line 1384
	v9 := arg7.applyVisualState(6, "[LOCKED]", 8, 1)
	_ = v9
	// line 419
	goto L_07bb
	// line 414
	// line 415
	v10 := arg7.update("[LOCKED]", 8, 1)
	_ = v10
	goto L_07bb
	// line 417
	// line 1370
	v11 := arg7.applyVisualState(4, "--", 2, 1)
	_ = v11
L_07bb:
	// line 419
	return
L_07c4:
	// line 384
	// line 1370
	v12 := arg6.applyVisualState(4, "--", 2, 1)
	_ = v12
	// line 385
	// line 1370
	v13 := arg7.applyVisualState(4, "--", 2, 1)
	_ = v13
	// line 386
	return
L_08e1:
	// line 383
	goto L_0440
L_08e9:
	// line 364
L_090c:
	// line 365
	v14 := matchesRawBucketToken(v3, "--", 2, 1)
	_ = v14
	if v14 != nil {
		goto L_0a4a
	}
	goto L_08e9
L_0a4a:
	// line 367
	// line 366
	// line 367
	v15 := strings.TrimSpace("--", 2, 1)
	_ = v15
	// line 368
	goto L_0b17
	// line 365
L_0b17:
	// line 370
	if "--" < v5 {
		goto L_0b39
	}
	goto L_0b6b
L_0b39:
	// line 365
L_0b6b:
	// line 370
	// line 365
	// line 370
	goto L_08e9
	// line 373
	if v3 != nil {
		goto L_0c65
	}
	goto L_08e1
L_0c65:
	// line 364
	// line 374
	v16 := telemetry.ExtractExtensionBuckets(v3, "--", 1)
	_ = v16
	if v16 == nil {
		goto L_0c7d
	}
	goto L_0c80
L_0c7d:
L_0c80:
	if 0 > nil {
		goto L_0c8c
	}
	goto L_08e1
L_0c8c:
	// line 375
	if v16 != nil {
		goto L_08e1
	}
	goto L_08e1
	// line 345
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.FilterExtensionModels
// Source: ui/antigravity/quota_badge.go:443 (VA: 0x140a2a7e0, Size: 1632 bytes)
func FilterExtensionModels(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 443
	// line 447
	// line 444
	// line 447
	goto L_00e0
L_00b7:
L_00e0:
	// line 448
	// line 447
	// line 448
	var recv1 any
	v1 := recv1.ReplaceAllString(" ", 1)
	_ = v1
	v2 := strings.Fields(v1, " ", 1)
	_ = v2
	v3 := strings.Join(v2, " ", 1)
	_ = v3
	// line 449
	// line 450
	var recv4 any
	v4 := recv4.EffectiveAlias(" ", 1)
	_ = v4
	v5 := v4.ReplaceAllString(" ", 1)
	_ = v5
	v6 := strings.Fields(v5, " ", 1)
	_ = v6
	v7 := strings.Join(v6, " ", 1)
	_ = v7
	// line 452
	// line 453
	v8 := strings.TrimSpace(" ", 1)
	_ = v8
	// line 456
	var recv9 any
	v9 := recv9.EffectiveAlias(" ", 1)
	_ = v9
	v10 := model.ResolveQuotaPool(v9)
	_ = v10
	// line 457
	goto L_0335
L_0335:
	// line 447
	// line 458
	goto L_00b7
	// line 461
	v11 := SplitModelLabel2Lines(v8, arg1)
	_ = v11
	// line 463
	// line 464
	if arg1 <= nil {
		goto L_061a
	}
	goto L_03ea
L_03ea:
	// line 447
	// line 465
	goto L_00b7
	// line 468
	v12 := strings.Fields(v8, arg1)
	_ = v12
	// line 470
	goto L_042e
	// line 471
	v13 := strings.ToLower(arg1)
	_ = v13
L_042e:
	// line 474
	// line 480
	// line 475
	// line 476
	// line 477
	// line 478
	// line 479
	// line 480
	// line 474
	if arg0 < arg1 {
		goto L_0507
	}
	// line 482
	// line 474
	goto L_0541
L_0507:
	// line 482
	// line 480
L_0541:
	// line 482
	// line 474
	// line 480
	// line 474
	// line 482
	// line 474
	// line 482
	// line 447
	// line 482
	goto L_00b7
	// line 484
	return
L_061a:
	// line 464
	// line 443
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.SplitModelLabel2Lines
// Source: ui/antigravity/quota_badge.go:490 (VA: 0x140a2ae40, Size: 224 bytes)
func SplitModelLabel2Lines(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 490
	// line 491
	v1 := arg0.ReplaceAllString(arg1, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg1, arg5)
	_ = v2
	// line 492
	// line 495
	v3 := strings.Fields(v2, arg1, arg5)
	_ = v3
	// line 496
	// line 499
	// line 500
	v4 := strings.Join(v3, arg1, " ", 1)
	_ = v4
	// line 501
	return
	// line 497
	return
	// line 493
	return
	// line 499
	// line 490
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.extractFamilyCycles
// Source: ui/antigravity/quota_badge.go:511 (VA: 0x140a2af20, Size: 2656 bytes)
func extractFamilyCycles(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 511
	// line 516
	// line 519
	// line 516
	// line 523
	// line 519
	// line 525
	// line 516
	// line 525
	goto L_00f0
L_009e:
	// line 554
	// line 540
	// line 525
	// line 540
	// line 554
L_00f0:
	// line 525
	// line 526
	v1 := strings.TrimSpace(arg3, arg0)
	_ = v1
	v2 := strings.ToLower(v1, arg3, arg0)
	_ = v2
	// line 529
	goto L_0187
	// line 530
	goto L_009e
	// line 527
	// line 528
	goto L_009e
L_0187:
	// line 526
	goto L_009e
	// line 540
	goto L_01b1
L_01a8:
L_01b1:
	// line 541
	// line 544
	// line 540
	// line 541
	// line 544
	v3 := strings.TrimSpace(arg3, arg0)
	_ = v3
	v4 := strings.ToLower(v3, arg3, arg0)
	_ = v4
	// line 545
	v5 := model.ResolveQuotaPool()
	_ = v5
	// line 553
	// line 545
	// line 525
	// line 549
	// line 525
	// line 550
	goto L_03f8
	// line 525
	// line 551
	if arg0 == nil {
		goto L_03c2
	}
	// line 552
	goto L_03f8
L_03c2:
	// line 553
	// line 554
	goto L_08c6
L_03f8:
	// line 562
	if 0 != nil {
		goto L_045b
	}
	// line 540
	// line 554
	// line 540
	// line 525
	// line 540
	// line 563
	goto L_01a8
L_045b:
	// line 1264
	v6 := strings.Index(v4, "5h", 2, arg0)
	_ = v6
	// line 63
	// line 566
	if v6 < nil {
		goto L_048c
	}
	goto L_049f
L_048c:
L_049f:
	// line 1264
	v7 := strings.Index(v4, "week", 4, arg0)
	_ = v7
	// line 63
	// line 567
	if v7 < nil {
		goto L_04dd
	}
	// line 525
	// line 567
	goto L_0500
L_04dd:
	// line 525
	// line 567
	// line 525
L_0500:
	// line 568
	if arg3 == nil {
		goto L_05b4
	}
	// line 525
	// line 568
	goto L_05c9
	goto L_056f
L_056f:
	// line 525
	// line 568
	goto L_05c9
	// line 525
	// line 568
	goto L_05a3
	// line 525
	// line 568
	goto L_05a3
	// line 525
	// line 569
L_05a3:
	// line 568
	goto L_05c9
	// line 525
	// line 568
	goto L_05b4
	// line 525
	// line 568
	goto L_05b4
	// line 525
L_05b4:
	// line 569
L_05c9:
	if arg3 == nil {
		goto L_065b
	}
	goto L_065d
	goto L_0633
	goto L_0633
L_0633:
	if 1 != 13 {
		goto L_0657
	}
	goto L_065d
L_0657:
	goto L_065d
L_065b:
L_065d:
	// line 571
	// line 566
	// line 572
	goto L_06cd
	// line 540
	// line 572
	// line 568
	// line 572
	// line 540
	// line 572
	if 0 == nil {
		goto L_06cd
	}
	// line 594
	// line 587
	// line 572
	goto L_0760
L_06cd:
	// line 573
	if 0 < nil {
		goto L_06ec
	}
	// line 594
	// line 576
	goto L_0760
L_06ec:
	// line 579
	if 0 < nil {
		goto L_06ff
	}
	// line 571
	// line 582
	goto L_0760
L_06ff:
	// line 594
	// line 579
	goto L_0760
	// line 594
	// line 587
	// line 572
	goto L_0760
	// line 594
	// line 587
	// line 572
	goto L_0760
	// line 594
	// line 587
L_0760:
	// line 567
	// line 587
	if arg3 == nil {
		goto L_07fb
	}
	if arg3 <= nil {
		goto L_078a
	}
	goto L_07ae
L_078a:
	// line 540
	// line 587
	// line 569
	// line 587
	if 0 == nil {
		goto L_07df
	}
	// line 540
	// line 587
	if 0 == nil {
		goto L_07ae
	}
	goto L_0815
L_07ae:
	// line 588
	if 0 < nil {
		goto L_07ca
	}
	// line 591
	goto L_0815
L_07ca:
	// line 594
	if 0 < nil {
		goto L_07da
	}
	// line 597
	goto L_0815
L_07da:
	// line 594
	goto L_0815
L_07df:
	// line 587
	goto L_0815
	goto L_0815
L_07fb:
L_0815:
	// line 540
	// line 554
	// line 540
	// line 525
	goto L_01a8
	// line 605
	if 0 <= nil {
		goto L_0887
	}
	if 0 <= nil {
		goto L_0882
	}
	if 0 < nil {
		goto L_087d
	}
	// line 607
	goto L_088a
L_087d:
	// line 610
	// line 605
	goto L_088a
L_0882:
	// line 610
	// line 605
	goto L_088a
L_0887:
	// line 610
L_088a:
	return
L_0896:
	// line 554
	// line 525
	// line 554
L_08c6:
	// line 555
	v8 := strings.TrimSpace(arg3, arg0)
	_ = v8
	v9 := strings.ToLower(v8, arg3, arg0)
	_ = v9
	// line 556
	goto L_091d
L_091d:
	goto L_09c0
	v10 := matchesRawBucketToken(arg3, arg0)
	_ = v10
	goto L_09c0
	goto L_09c0
	goto L_09c0
L_09c0:
	if 0 == nil {
		goto L_0896
	}
	// line 554
	// line 525
	// line 554
	goto L_03f8
	// line 511
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.ExtractDualCycleQuota
// Source: ui/antigravity/quota_badge.go:614 (VA: 0x140a2b980, Size: 5504 bytes)
func ExtractDualCycleQuota(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 614
	// line 615
	if arg0 == nil {
		goto L_08c8
	}
	// line 622
	// line 615
	// line 631
	v1 := extractFamilyCycles(arg3, 2)
	_ = v1
	// line 632
	v2 := extractFamilyCycles(arg3, 1)
	_ = v2
	// line 634
	// line 267
	// line 635
	// line 636
	// line 638
	// line 267
	// line 639
	// line 640
	// line 642
	// line 267
	// line 643
	// line 644
	// line 632
	// line 646
	// line 642
	// line 638
	// line 646
	// line 642
	// line 646
	// line 267
	// line 647
	// line 648
	// line 651
	v3 := telemetry.NormalizeTier()
	_ = v3
	goto L_0468
L_0468:
	// line 652
	if 0 == nil {
		goto L_05ed
	}
	// line 653
	if 0 <= nil {
		goto L_0505
	}
	if 0 < nil {
		goto L_04e8
	}
	// line 267
	// line 655
	// line 656
	goto L_0520
	// line 655
	goto L_0520
	// line 267
	goto L_0520
L_04e8:
	// line 659
	// line 653
	goto L_0520
L_0505:
	// line 659
L_0520:
	// line 267
	// line 661
	// line 662
	goto L_05c6
	// line 661
	goto L_05c6
	// line 267
	goto L_05c6
	// line 665
	// line 659
	goto L_05c6
	// line 665
L_05c6:
	// line 671
	goto L_0671
L_05ed:
L_0671:
	// line 672
	goto L_0715
L_0715:
	// line 671
	// line 672
	if 0 <= nil {
		goto L_07d7
	}
	// line 673
	goto L_0735
L_0735:
	if 0 > 2 {
		goto L_0762
	}
	goto L_077e
L_0762:
	// line 674
L_077e:
	goto L_0fc5
L_07d7:
	// line 691
	// line 692
	v4 := telemetry.ExtractExtensionBuckets()
	_ = v4
	// line 693
	goto L_09ce
	// line 627
	// line 623
	return
L_08c8:
	// line 619
	// line 616
	return
L_095b:
	// line 694
	// line 693
L_09ce:
	// line 694
	v5 := strings.ToLower()
	_ = v5
	// line 727
	// line 728
	// line 694
	// line 652
	// line 726
	if 0 == nil {
		goto L_0b98
	}
	// line 727
	if 0 <= nil {
		goto L_0b69
	}
	if 0 < nil {
		goto L_0b69
	}
	// line 728
	// line 729
	// line 267
	// line 729
	// line 730
L_0b69:
	// line 733
	// line 734
	// line 735
L_0b98:
	// line 694
	goto L_095b
	// line 699
	// line 705
L_0c65:
	// line 699
	goto L_0ca8
L_0ca8:
	// line 700
	goto L_0d02
L_0d02:
	// line 705
	// line 706
	goto L_0d45
L_0d45:
	// line 717
	// line 710
	// line 711
	// line 712
	// line 717
	goto L_0dc5
	// line 711
	// line 712
	// line 717
	goto L_0dc5
	// line 712
	// line 717
	goto L_0dc5
	// line 699
	// line 717
L_0dc5:
	// line 719
	// line 709
	// line 710
	// line 711
	// line 712
	// line 713
	// line 714
	// line 715
	// line 716
	// line 717
	// line 718
	// line 719
	// line 722
	return
L_0f8b:
	// line 675
	// line 674
L_0fc5:
	// line 675
	// line 674
	// line 675
	// line 674
	// line 675
	// line 674
	// line 675
	goto L_1068
L_1068:
	goto L_0f8b
	// line 674
	// line 677
	v6 := sort.Strings(2, 1)
	_ = v6
	// line 679
	goto L_1100
L_10e2:
L_1100:
	if 0 <= nil {
		goto L_1552
	}
	// line 680
	// line 681
	v7 := strings.TrimSpace(2, 1)
	_ = v7
	v8 := strings.ToLower(v7, 2, 1)
	_ = v8
	// line 682
	// line 681
	// line 685
	v9 := model.ResolveQuotaPool()
	_ = v9
	// line 686
	goto L_12b9
L_12b9:
	// line 652
	// line 686
	goto L_12fd
	// line 652
	// line 686
	goto L_12fd
	// line 652
	// line 686
	goto L_12fd
	// line 652
L_12fd:
	// line 689
	// line 727
	// line 728
	// line 689
	// line 726
	if 0 == nil {
		goto L_1433
	}
	// line 727
	if 0 <= nil {
		goto L_1404
	}
	if 0 < nil {
		goto L_1404
	}
	// line 728
	// line 729
	// line 267
	// line 729
	// line 730
L_1404:
	// line 733
	// line 734
	// line 735
L_1433:
	// line 689
	goto L_10e2
L_1552:
	// line 699
	// line 679
	goto L_0c65
	// line 614
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.matchesRawBucketToken
// Source: ui/antigravity/quota_badge.go:740 (VA: 0x140a2cf00, Size: 192 bytes)
func matchesRawBucketToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 740
	// line 741
	if arg1 == nil {
		goto L_008b
	}
	// line 744
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.EqualFold(v1, arg0, arg1, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0062
	}
	// line 745
	return
L_0062:
	// line 747
	v3 := hasDelimiterToken(arg0, arg1, arg4, arg5)
	_ = v3
	return
L_008b:
	// line 742
	return
	// line 740
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.hasDelimiterToken
// Source: ui/antigravity/quota_badge.go:750 (VA: 0x140a2cfc0, Size: 224 bytes)
func hasDelimiterToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 750
	// line 751
	v1 := strings.ToLower(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.FieldsFunc(v1, arg2, arg3, arg4, arg5)
	_ = v2
	goto L_0040
L_0039:
L_0040:
	// line 754
	if arg3 != nil {
		goto L_0039
	}
	// line 751
	// line 754
	// line 751
	// line 754
	// line 751
	// line 754
	goto L_0039
	// line 755
	return
	// line 758
	return
	// line 750
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.hasDelimiterToken.func1
// Source: ui/antigravity/quota_badge.go:751 (VA: 0x140a35640, Size: 96 bytes)
func _hasDelimiterToken_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 751
	// line 752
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
	// line 751
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.formatCountdown
// Source: ui/antigravity/quota_badge.go:762 (VA: 0x140a2d0a0, Size: 1088 bytes)
func formatCountdown(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 762
	// line 267
	if arg0 != nil {
		goto L_004c
	}
	// line 763
	if arg1 != nil {
		goto L_004c
	}
	// line 764
	return
L_004c:
	// line 766
	v1 := time.Until("--", 2, arg2, arg3, arg4, arg5)
	_ = v1
	// line 767
	if v1 > nil {
		goto L_0065
	}
	goto L_0362
L_0065:
	// line 267
	// line 782
	// line 766
	// line 1106
	// line 1107
	// line 1106
	// line 1107
	// line 787
	// line 788
	// line 766
	// line 788
	// line 1099
	// line 788
	// line 1099
	// line 1100
	// line 789
	// line 790
	v2 := fmt.Sprintf("(%dd %02dh %02dm)", 17, 3, arg5)
	_ = v2
	return
	// line 766
	// line 1105
	// line 1106
	// line 1107
	// line 783
	// line 1098
	// line 1099
	// line 1100
	// line 784
	// line 785
	v3 := fmt.Sprintf("(%02dh %02dm)", 13, 2, arg5)
	_ = v3
	return
L_0357:
	// line 768
L_0362:
	// line 769
	// line 770
	// line 771
	// line 1264
	v4 := strings.Index("TestQuotaCountdownCalculationAndLabel", 37, 2, arg5)
	_ = v4
	// line 63
	// line 771
	if v4 < nil {
		goto L_0357
	}
	// line 772
	return
	// line 776
	v5 := i18n.Current("(Ready)", 7, "TestQuotaCountdownCalculationAndLabel", 37, 2, arg5)
	_ = v5
	// line 777
	// line 778
	return
	// line 776
	// line 780
	return
	// line 762
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixStackedCellLayout).MinSize
// Source: ui/antigravity/quota_badge.go:963 (VA: 0x140a2d4e0, Size: 384 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *matrixStackedCellLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 963
	// line 964
	// line 965
	// line 968
	// line 970
	goto L_0045
L_003e:
L_0045:
	if arg2 <= nil {
		goto L_0114
	}
	// line 971
	// line 970
	// line 971
	goto L_0072
	// line 973
L_0072:
	// line 971
	// line 201
	// line 972
	goto L_003e
	// line 973
	// line 970
	// line 974
	// line 970
	// line 975
	v1 := arg1.MinSize(arg2, arg3)
	_ = v1
	goto L_00e6
	// line 970
	// line 977
	v2 := arg2.MinSize(arg3)
	_ = v2
L_00e6:
	// line 970
	// line 983
	goto L_003e
L_0114:
	// line 970
	// line 982
	// line 983
	// line 986
	// line 989
	return
	// line 963
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixStackedCellLayout).Layout
// Source: ui/antigravity/quota_badge.go:992 (VA: 0x140a2d660, Size: 1184 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *matrixStackedCellLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 992
	// line 993
	if arg2 == nil {
		goto L_003f
	}
	// line 996
	// line 997
	if arg2 < nil {
		goto L_0030
	}
L_0030:
	// line 1005
	// line 993
	// line 1005
	goto L_0052
L_003f:
	// line 994
	return
L_0045:
	// line 1005
L_0052:
	if arg2 <= nil {
		goto L_00d3
	}
	// line 1006
	// line 1005
	// line 1006
	goto L_007a
	// line 1008
L_007a:
	// line 1006
	// line 1007
	goto L_0045
	// line 1008
	// line 1009
	// line 1012
	goto L_0045
	// line 1008
	goto L_0045
L_00d3:
	// line 1018
	// line 1023
	// line 1018
	goto L_00f8
	// line 1019
	// line 1020
	goto L_00f8
L_00f8:
	// line 1023
	if 0 != nil {
		goto L_0120
	}
	if arg2 < 2 {
		goto L_0120
	}
	// line 1024
	// line 1025
	goto L_0120
L_0120:
	// line 1028
	if 0 != nil {
		goto L_013b
	}
	if arg2 < 3 {
		goto L_013b
	}
	// line 1029
	// line 1030
	goto L_013e
	// line 1029
	goto L_013e
L_013b:
	// line 1035
L_013e:
	// line 993
	// line 1035
	// line 1002
	// line 1028
	// line 1035
	if 0 == nil {
		goto L_022a
	}
	// line 1023
	// line 1036
	v1 := arg2.MinSize()
	_ = v1
	// line 1037
	// line 1038
	if 0 <= nil {
		goto L_018d
	}
L_018d:
	// line 43
	// line 1041
	// line 49
	if 0 != nil {
		goto L_01ab
	}
	// line 43
	// line 49
	if 0 != nil {
		goto L_01ab
	}
L_01ab:
	// line 53
	// line 38
	// line 55
	v2 := canvas.repaint(v1, arg2)
	_ = v2
	// line 63
	// line 1042
	// line 60
	if 0 != nil {
		goto L_01f3
	}
	// line 63
	// line 60
	if 0 != nil {
		goto L_01f3
	}
L_01f3:
	// line 64
	// line 48
	// line 65
	v3 := canvas.Refresh(v2, arg2)
	_ = v3
	// line 60
	// line 1062
	// line 1049
	// line 60
	// line 1053
L_022a:
	// line 1049
	if 0 == nil {
		goto L_0385
	}
	// line 201
	// line 1049
	// line 118
	// line 1052
	// line 118
	// line 122
	// line 123
	v4 := fyne.repaint(arg2)
	_ = v4
	// line 1053
	v5 := arg2.Resize()
	_ = v5
	// line 1055
	if 0 == nil {
		goto L_0438
	}
	// line 1056
	v6 := arg2.MinSize()
	_ = v6
	// line 1057
	v7 := arg2.MinSize()
	_ = v7
	// line 1058
	// line 1059
	// line 43
	// line 1058
	// line 49
	if 0 != nil {
		goto L_031d
	}
	// line 43
	// line 49
	if 0 != nil {
		goto L_031d
	}
L_031d:
	// line 53
	// line 38
	// line 55
	v8 := canvas.repaint(v7, arg2)
	_ = v8
	// line 63
	// line 60
	// line 63
	// line 60
	if 0 != nil {
		goto L_0366
	}
	// line 63
	// line 60
	if 0 != nil {
		goto L_0366
	}
L_0366:
	// line 64
	// line 48
	// line 65
	v9 := canvas.Refresh(v8, arg2)
	_ = v9
	// line 1060
	goto L_0438
L_0385:
	// line 1062
	if v9 == nil {
		goto L_0438
	}
	// line 1064
	v10 := v9.MinSize(arg2)
	_ = v10
	// line 1065
	// line 43
	// line 1065
	// line 1066
	// line 49
	if v9 != nil {
		goto L_03de
	}
	// line 43
	// line 49
	if v9 != nil {
		goto L_03de
	}
L_03de:
	// line 53
	// line 38
	// line 55
	v11 := canvas.repaint(v10, arg2)
	_ = v11
	// line 63
	// line 60
	// line 63
	// line 1067
	// line 60
	if v9 != nil {
		goto L_0422
	}
	// line 63
	// line 60
	if v9 != nil {
		goto L_0422
	}
L_0422:
	// line 64
	// line 48
	// line 65
	v12 := canvas.Refresh(v11, arg2)
	_ = v12
L_0438:
	// line 1069
	return
	// line 992
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixStackedModelCellLayout).MinSize
// Source: ui/antigravity/quota_badge.go:1076 (VA: 0x140a2db00, Size: 32 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *matrixStackedModelCellLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1076
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixStackedModelCellLayout).Layout
// Source: ui/antigravity/quota_badge.go:1079 (VA: 0x140a2db20, Size: 544 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *matrixStackedModelCellLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1079
	// line 1080
	if arg2 == nil {
		goto L_01b1
	}
	// line 1083
	if arg2 != 1 {
		goto L_00bf
	}
	// line 1085
	// line 1086
	// line 1087
	// line 1088
	if arg2 <= 1 {
		goto L_0087
	}
L_0087:
	// line 1091
	// line 1092
	// line 1093
	return
L_00bf:
	// line 1080
	// line 1098
	// line 1099
	// line 1100
	// line 1101
	if arg2 <= 1 {
		goto L_00fe
	}
L_00fe:
	// line 1104
	// line 1105
	// line 1108
	// line 1109
	// line 1110
	// line 1111
	if arg2 <= 1 {
		goto L_017a
	}
L_017a:
	// line 1114
	// line 1115
	// line 1116
	return
L_01b1:
	// line 1081
	return
	// line 1079
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.newMatrixQuotaCell
// Source: ui/antigravity/quota_badge.go:1149 (VA: 0x140a2dd40, Size: 2208 bytes)
func newMatrixQuotaCell(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1149
	// line 83
	// line 1154
	// line 94
	v1 := new(struct{})
	_ = v1
	// line 95
	goto L_00a7
L_00a7:
	// line 94
	// line 95
	// line 1155
	// line 63
	// line 1156
	// line 83
	// line 63
	// line 83
	// line 87
	// line 48
	// line 89
	v2 := canvas.Refresh(v1, arg3, arg4, arg5)
	_ = v2
	// line 1194
	// line 83
	// line 1164
	// line 1172
	goto L_014a
	// line 1177
L_014a:
	// line 150
	// line 153
	// line 154
	// line 1178
	goto L_01b1
	// line 156
	// line 1178
	goto L_01b1
	// line 151
L_01b1:
	// line 1178
	// line 1179
	v3 := formatFraction(arg3, arg4, arg5)
	_ = v3
	// line 1183
	// line 1180
	goto L_022f
	// line 1166
	// line 1168
	// line 1183
L_022f:
	// line 94
	v4 := new(struct{})
	_ = v4
	// line 95
	goto L_0293
L_0293:
	// line 94
	// line 95
	// line 1184
	// line 63
	// line 1185
	// line 83
	// line 63
	// line 83
	// line 87
	// line 48
	// line 89
	v5 := canvas.Refresh(v4, 2, arg3, 3, arg5)
	_ = v5
	// line 1187
	// line 1188
	// line 1189
	// line 1190
	// line 1191
	// line 1194
	goto L_0376
L_0376:
	// line 12
	goto L_03e7
L_03e7:
	// line 1196
	// line 83
	v6 := theme.TextSize(64, 24, v4, v1, arg5)
	_ = v6
	// line 80
	v7 := new(struct{})
	_ = v7
	// line 81
	// line 82
	// line 81
	goto L_045c
	// line 82
L_045c:
	// line 80
	// line 81
	// line 82
	// line 1197
	// line 1198
	// line 83
	// line 1201
	goto L_04d5
	// line 1204
	v8 := formatCountdown(arg0, arg1, arg2, "--%", 3)
	_ = v8
	// line 1206
L_04d5:
	// line 83
	v9 := theme.TextSize(v8, "--%", 3)
	_ = v9
	// line 80
	v10 := new(struct{})
	_ = v10
	// line 81
	// line 82
	// line 81
	goto L_054d
	// line 82
L_054d:
	// line 80
	// line 81
	// line 82
	// line 1207
	// line 1209
	goto L_05ec
L_05ec:
	// line 12
	goto L_0667
L_0667:
	// line 1211
	v11 := new(struct{})
	_ = v11
	// line 1212
	// line 1213
	// line 1214
	// line 1215
	// line 1216
	// line 1217
	// line 1218
	// line 1212
	goto L_0708
	// line 1213
	// line 1214
	// line 1215
	// line 1216
	// line 1217
	// line 1218
L_0708:
	// line 1212
	// line 1213
	// line 1214
	// line 1215
	// line 1216
	// line 1217
	// line 1218
	// line 1219
	// line 1220
	// line 1221
	// line 1225
	// line 1221
	// line 1222
	// line 1223
	// line 1221
	goto L_07c0
	// line 1222
	// line 1223
	// line 1225
	// line 1228
	// line 1229
	// line 1230
	// line 1231
	// line 1221
	// line 1232
	// line 1233
	// line 1234
L_07c0:
	// line 1221
	// line 1222
	// line 1223
	// line 1224
	// line 1225
	// line 1226
	// line 1228
	// line 1229
	// line 1230
	// line 1231
	// line 1232
	// line 1233
	// line 1234
	// line 1235
	// line 1211
	return
	// line 1149
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixQuotaCell).SetUnavailable
// Source: ui/antigravity/quota_badge.go:1243 (VA: 0x140a2e5e0, Size: 192 bytes)
// Recovered signature: func()
func (r *matrixQuotaCell) SetUnavailable(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1243
	// line 1245
	// line 1244
	// line 1388
	v1 := r.applyVisualState(3, "N/A", arg4)
	_ = v1
	// line 1245
	return
	// line 1243
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixQuotaCell).SetNotApplicable
// Source: ui/antigravity/quota_badge.go:1247 (VA: 0x140a2e6a0, Size: 192 bytes)
// Recovered signature: func()
func (r *matrixQuotaCell) SetNotApplicable(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1247
	// line 1249
	// line 1248
	// line 1370
	v1 := r.applyVisualState(4, "--", 2, arg4)
	_ = v1
	// line 1249
	return
	// line 1247
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixQuotaCell).SetLocked
// Source: ui/antigravity/quota_badge.go:1251 (VA: 0x140a2e760, Size: 192 bytes)
// Recovered signature: func()
func (r *matrixQuotaCell) SetLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1251
	// line 1253
	// line 1252
	// line 1384
	v1 := r.applyVisualState(6, "[LOCKED]", 8, arg4)
	_ = v1
	// line 1253
	return
	// line 1251
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixQuotaCell).Update
// Source: ui/antigravity/quota_badge.go:1255 (VA: 0x140a2e820, Size: 128 bytes)
// Recovered signature: func(float64, time.Time, bool)
func (r *matrixQuotaCell) Update(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1255
	// line 1256
	v1 := r.update(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1257
	return
	// line 1255
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixQuotaCell).applyVisualState
// Source: ui/antigravity/quota_badge.go:1268 (VA: 0x140a2e8a0, Size: 2240 bytes)
func (r *matrixQuotaCell) applyVisualState(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1268
	// line 1278
	if r == nil {
		goto L_082b
	}
	// line 1281
	if r.lastMode != arg1 {
		goto L_00d8
	}
	// line 1282
	if arg3 == nil {
		goto L_0082
	}
	goto L_00e0
L_0082:
	// line 1312
	// line 1323
	// line 1283
	// line 1310
	// line 1283
	// line 1284
	// line 1293
	// line 1291
	// line 1285
	// line 1282
	// line 1283
	// line 1282
	goto L_00e0
L_00d8:
L_00e0:
	if 0 == nil {
		goto L_01bc
	}
	// line 1283
	if arg4 == r.lastPctColor {
		goto L_00f8
	}
	goto L_014c
L_00f8:
	// line 1312
	// line 1323
	// line 1310
	// line 1313
	// line 1284
	// line 1293
	// line 1291
	// line 1285
	// line 1283
	// line 1284
L_014c:
	// line 1283
	if 0 == nil {
		goto L_01b8
	}
	// line 1284
	if arg7 == nil {
		goto L_0162
	}
	goto L_01c0
L_0162:
	// line 1312
	// line 1323
	// line 1310
	// line 1313
	// line 1319
	// line 1317
	// line 1293
	// line 1291
	// line 1285
	// line 1284
	// line 1285
	// line 1284
	goto L_01c0
L_01b8:
	// line 1283
	goto L_01c0
L_01bc:
L_01c0:
	// line 1284
	if 0 == nil {
		goto L_0262
	}
	// line 1285
	if 0 != nil {
		goto L_0262
	}
	// line 1286
	goto L_024f
	// line 1312
	// line 1323
	// line 1310
	// line 1313
	// line 1319
	// line 1317
	// line 1287
	// line 1303
	// line 1291
	// line 1303
	// line 1286
	// line 1287
L_024f:
	// line 1286
	if 0 == nil {
		goto L_0267
	}
	// line 1287
	if r.lastBarVis != arg8 {
		goto L_0267
	}
	// line 1288
	return
L_0262:
	// line 1303
L_0267:
	// line 1291
	// line 1293
	if r.lastMode != 0 {
		goto L_027c
	}
	goto L_0286
L_027c:
L_0286:
	// line 1294
	if r.barContainer == nil {
		goto L_0350
	}
	// line 1293
	// line 1294
	if 1 == nil {
		goto L_0350
	}
	// line 1278
	// line 1295
	if arg8 == nil {
		goto L_02fc
	}
	// line 1296
	// line 187
	// line 191
	// line 1297
	v1 := r.barContainer.Refresh(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1303
	// line 1312
	// line 1323
	// line 1310
	// line 1313
	// line 1319
	// line 1317
	// line 1329
	// line 1303
	// line 1297
	goto L_0350
L_02fc:
	// line 1299
	// line 91
	// line 95
	// line 96
	v2 := fyne.repaint(r.barContainer, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1303
	// line 1312
	// line 1323
	// line 1310
	// line 1313
	// line 1319
	// line 1317
	// line 1329
	// line 1303
L_0350:
	if r.lastMode != 0 {
		goto L_0365
	}
	goto L_03e9
L_0365:
	if r.lastMode != 0 {
		goto L_0374
	}
L_0374:
	goto L_03e9
	goto L_03e9
	// line 1312
	// line 1323
	// line 1310
	// line 1313
	// line 1319
	// line 1317
	// line 1329
	// line 1305
	// line 83
	// line 1303
	// line 1304
L_03e9:
	if r.fillBar == nil {
		goto L_04d9
	}
	// line 1303
	// line 1304
	if 1 == nil {
		goto L_04d9
	}
	// line 1305
	// line 1329
	// line 83
	// line 1305
	// line 1306
	// line 83
	// line 1306
	// line 83
	// line 63
	// line 83
	// line 87
	// line 48
	// line 89
	v3 := canvas.Refresh(r, r.fillBar, arg2, arg3, arg4, arg5)
	_ = v3
	// line 1307
	// line 76
	v4 := canvas.Refresh(r, r.fillBar, arg2, arg3, arg4, arg5)
	_ = v4
	// line 1310
	// line 1312
	// line 1323
	// line 1310
	// line 1313
	// line 1319
	// line 1317
	// line 1329
	// line 1328
	// line 1327
L_04d9:
	// line 1310
	if r.lastMode != 0 {
		goto L_04e9
	}
	goto L_05c9
L_04e9:
	if arg3 == nil {
		goto L_04fc
	}
	goto L_0552
L_04fc:
	// line 1312
	// line 1323
	// line 1310
	// line 1312
	// line 1313
	// line 1319
	// line 1317
	// line 1329
	// line 1328
	// line 1327
	// line 1310
L_0552:
	if r.lastPct == nil {
		goto L_055d
	}
	goto L_05c9
L_055d:
	if arg4 == r.lastPctColor {
		goto L_0570
	}
	goto L_05c9
L_0570:
	// line 1312
	// line 1323
	// line 1313
	// line 1312
	// line 1313
	// line 1319
	// line 1317
	// line 1329
	// line 1328
	// line 1327
	// line 1310
	// line 1311
L_05c9:
	if r.pctText == nil {
		goto L_0684
	}
	// line 1310
	// line 1311
	if 1 == nil {
		goto L_0684
	}
	// line 1312
	// line 1278
	// line 1312
	// line 1329
	// line 1327
	// line 1312
	// line 1313
	// line 1314
	// line 75
	v5 := canvas.Refresh(r, r.pctText, arg2, arg3, arg4, arg5)
	_ = v5
	// line 1317
	// line 1324
	// line 1323
	// line 1325
	// line 1324
	// line 1325
	// line 1319
	// line 1317
	// line 1329
	// line 1328
	// line 1327
L_0684:
	// line 1317
	if r.lastMode != 0 {
		goto L_0691
	}
	goto L_06fa
L_0691:
	if arg7 == nil {
		goto L_06a4
	}
	goto L_06fa
L_06a4:
	// line 1324
	// line 1323
	// line 1325
	// line 1324
	// line 1325
	// line 1319
	// line 1329
	// line 1328
	// line 1327
	// line 1317
	// line 1318
L_06fa:
	if r.timeText == nil {
		goto L_0779
	}
	// line 1317
	// line 1318
	if r.lastTime == nil {
		goto L_0779
	}
	// line 1319
	// line 1320
	// line 75
	v6 := canvas.Refresh(r, r.timeText, arg2, arg3, arg4, arg5)
	_ = v6
	// line 1323
	// line 1324
	// line 1323
	// line 1325
	// line 1324
	// line 1325
	// line 1326
	// line 1329
	// line 1328
	// line 1327
L_0779:
	// line 1323
	r.lastMode = arg1
	// line 1324
	// line 1325
	// line 1326
	// line 1328
	// line 1278
	// line 1324
	// line 1325
	// line 1326
	// line 1328
	// line 1329
	// line 1327
	// line 1324
	r.lastPct = arg2
	// line 1325
	r.lastPctColor = arg4
	// line 1326
	r.lastTime = arg6
	// line 1327
	// line 1328
	// line 1329
	r.lastBarVis = arg8
	// line 1331
	return
L_082b:
	// line 1279
	return
	// line 1268
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixQuotaCell).update
// Source: ui/antigravity/quota_badge.go:1333 (VA: 0x140a2f160, Size: 800 bytes)
// Recovered signature: func(float64, time.Time, bool)
func (r *matrixQuotaCell) update(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1333
	// line 1334
	if r == nil {
		goto L_02ce
	}
	// line 1338
	// line 1334
	// line 1338
	// line 1334
	// line 1340
	goto L_020d
	// line 1334
	// line 1341
	v1 := formatCountdown(2, arg2, arg3, r.isWeekly, arg4, arg5)
	_ = v1
	// line 1334
	// line 1351
	// line 1343
	// line 1341
	goto L_020d
	// line 1356
	goto L_00c1
	// line 1361
L_00c1:
	// line 1334
	// line 1361
	// line 150
	// line 153
	// line 154
	// line 1361
	goto L_013b
	// line 156
	// line 1361
	goto L_013b
	// line 151
L_013b:
	// line 1361
	// line 1362
	// line 1363
	v2 := formatCountdown(v1, r.isWeekly, arg5)
	_ = v2
	// line 1365
	v3 := formatFraction(v2, r.isWeekly, arg5)
	_ = v3
	v4 := r.applyVisualState(1, v3)
	_ = v4
	// line 1366
	return
L_020d:
	// line 1343
	// line 1344
	// line 1347
	// line 1334
	// line 1348
	// line 1351
	v5 := r.applyVisualState(2, "--%", 3)
	_ = v5
	// line 1352
	return
L_02ce:
	// line 1335
	return
	// line 1333
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixQuotaCell).SetUnknown
// Source: ui/antigravity/quota_badge.go:1378 (VA: 0x140a2f480, Size: 192 bytes)
// Recovered signature: func()
func (r *matrixQuotaCell) SetUnknown(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1378
	// line 1380
	// line 1379
	// line 1375
	v1 := r.applyVisualState(5, "--", 2, arg4)
	_ = v1
	// line 1380
	return
	// line 1378
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixColumnLayout).MinSize
// Source: ui/antigravity/quota_badge.go:1407 (VA: 0x140a2f540, Size: 224 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *matrixColumnLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1407
	// line 1409
	goto L_003a
L_0024:
	// line 1415
L_003a:
	// line 1409
	// line 1410
	// line 1411
	goto L_0024
	// line 1415
	// line 1416
	// line 1419
	// line 1416
	return
	// line 1407
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixColumnLayout).Layout
// Source: ui/antigravity/quota_badge.go:1422 (VA: 0x140a2f620, Size: 480 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *matrixColumnLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1422
	// line 1423
	if arg2 < 3 {
		goto L_0105
	}
	// line 1427
	// line 1428
	// line 1431
	// line 1432
	// line 1435
	// line 1436
	// line 1439
	goto L_0183
L_0105:
	// line 1424
	return
L_010b:
	// line 1439
	// line 1440
	// line 1441
	// line 1442
	// line 1439
L_0183:
	if 0 < arg2 {
		goto L_010b
	}
	// line 1444
	return
	// line 1422
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixTableLayout).MinSize
// Source: ui/antigravity/quota_badge.go:1450 (VA: 0x140a2f800, Size: 128 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *matrixTableLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1450
	// line 1454
	// line 1453
	// line 1456
	// line 1453
	if arg2 == nil {
		goto L_0042
	}
	// line 1457
	goto L_0032
L_0032:
	// line 1458
L_0042:
	// line 1461
	return
}

// Symbol: as-auto-switcher/ui/antigravity.(*matrixTableLayout).Layout
// Source: ui/antigravity/quota_badge.go:1464 (VA: 0x140a2f880, Size: 736 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *matrixTableLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1464
	// line 1465
	if arg2 < 3 {
		goto L_01e2
	}
	// line 1468
	// line 1474
	// line 1468
	// line 1473
	// line 1476
	// line 1473
	// line 1468
	// line 1476
	goto L_005b
	// line 1493
L_005b:
	// line 1476
	// line 1477
	// line 1479
	// line 1465
	// line 1479
	// line 1481
	// line 1491
	// line 1468
	// line 1465
	// line 1491
	// line 1469
	// line 1470
	// line 1493
	// line 1494
	// line 1498
	// line 1499
	// line 1503
	// line 1504
	// line 1473
	// line 1509
	if arg2 < 4 {
		goto L_01d9
	}
	// line 1510
	// line 1511
	// line 1512
	// line 1518
L_01d9:
	// line 1516
	goto L_01eb
L_01e2:
	// line 1466
	return
L_01e8:
	// line 1516
L_01eb:
	if 0 >= 0 {
		goto L_0288
	}
	// line 1517
	// line 1518
	if arg2 <= nil {
		goto L_01e8
	}
	// line 1519
	// line 1518
	// line 1520
	if arg2 <= nil {
		goto L_028e
	}
	// line 1516
	// line 1520
	// line 1521
	// line 1518
	// line 1516
	// line 1521
	goto L_01e8
L_0288:
	// line 1524
	return
L_028e:
	// line 1520
	// line 1464
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.createDynamicMatrixQuotaTableWithCells
// Source: ui/antigravity/quota_badge.go:1528 (VA: 0x140a2fb60, Size: 7232 bytes)
func createDynamicMatrixQuotaTableWithCells(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1528
	// line 1555
	// line 1535
	v1 := telemetry.NormalizeTier(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1536
	v2 := TierColor(v1, arg3, arg4, arg5)
	_ = v2
	// line 83
	v3 := theme.TextSize(v2, arg3, arg4, arg5)
	_ = v3
	// line 80
	v4 := new(struct{})
	_ = v4
	// line 81
	// line 82
	// line 81
	goto L_00f4
	// line 82
L_00f4:
	// line 80
	// line 81
	// line 82
	// line 1538
	// line 1665
	// line 1537
	// line 1538
	// line 1540
	// line 83
	v5 := theme.TextSize(arg3, arg4, arg5)
	_ = v5
	// line 80
	v6 := new(struct{})
	_ = v6
	// line 81
	goto L_01a0
L_01a0:
	// line 80
	// line 81
	// line 82
	// line 1542
	// line 82
	// line 1541
	// line 1542
	// line 1544
	// line 83
	v7 := theme.TextSize(arg3, arg4, arg5)
	_ = v7
	// line 80
	v8 := new(struct{})
	_ = v8
	// line 81
	goto L_023f
L_023f:
	// line 80
	// line 81
	// line 82
	// line 1546
	// line 82
	// line 1545
	// line 1546
	// line 1548
	goto L_02c5
L_02c5:
	// line 12
	goto L_0332
L_0332:
	// line 1549
	goto L_0381
L_0381:
	// line 12
	goto L_03f0
L_03f0:
	// line 1551
	goto L_0468
L_0468:
	// line 12
	goto L_04f0
L_04f0:
	// line 1554
	v9 := i18n.Current(64, 48, arg5)
	_ = v9
	// line 1558
	// line 83
	v10 := theme.TextSize(48, 64, arg5)
	_ = v10
	// line 80
	v11 := new(struct{})
	_ = v11
	// line 81
	// line 1555
	// line 1558
	// line 81
	goto L_05ab
	// line 82
L_05ab:
	// line 80
	// line 81
	// line 82
	// line 1559
	// line 1560
	// line 1562
	// line 1555
	// line 1562
	goto L_060f
L_060f:
	// line 1563
	v12 := newMatrixQuotaCell()
	_ = v12
	// line 1564
	// line 1565
	// line 1370
	v13 := v12.applyVisualState(4, "--", 2)
	_ = v13
	// line 1574
	// line 1568
	goto L_0753
L_0753:
	// line 1569
	v14 := newMatrixQuotaCell()
	_ = v14
	// line 1570
	// line 1571
	// line 1370
	v15 := v14.applyVisualState(4, "--", 2)
	_ = v15
	// line 1574
	goto L_08a2
L_08a2:
	// line 12
	goto L_095e
L_095e:
	// line 1577
	v16 := i18n.Current(64, 48, 2, v14)
	_ = v16
	// line 1581
	// line 83
	v17 := theme.TextSize(48, 2, v14)
	_ = v17
	// line 80
	v18 := new(struct{})
	_ = v18
	// line 81
	// line 1578
	// line 1581
	// line 81
	goto L_0a17
	// line 82
L_0a17:
	// line 80
	// line 81
	// line 82
	// line 1582
	// line 1583
	// line 1585
	// line 1578
	// line 1585
	goto L_0a7b
L_0a7b:
	// line 1586
	v19 := newMatrixQuotaCell(1)
	_ = v19
	// line 1587
	// line 1588
	// line 1370
	v20 := v19.applyVisualState(4, "--", 2)
	_ = v20
	// line 1598
	// line 1591
	goto L_0bc4
L_0bc4:
	// line 1592
	v21 := newMatrixQuotaCell(1)
	_ = v21
	// line 1593
	// line 1594
	// line 1370
	v22 := v21.applyVisualState(4, "--", 2)
	_ = v22
	// line 1610
	// line 1597
	// line 1601
	// line 1598
	v23 := renderCanonicalFamilyRow(v12, v19, arg0, arg1, "gemini")
	_ = v23
	// line 1605
	// line 1606
	// line 1603
	v24 := renderCanonicalFamilyRow(v14, v21, arg0, arg1, "claude_gpt")
	_ = v24
	// line 1610
	goto L_0e7c
L_0e7c:
	// line 12
	goto L_0f3c
L_0f3c:
	// line 1614
	goto L_0fbb
L_0f62:
	// line 1656
	// line 1614
	// line 1662
	// line 1614
L_0fbb:
	// line 1617
	// line 1624
	// line 1614
	// line 1616
	// line 1617
	// line 83
	v25 := theme.TextSize(arg2, 64)
	_ = v25
	// line 80
	v26 := new(struct{})
	_ = v26
	// line 81
	// line 82
	// line 81
	goto L_10cc
	// line 82
L_10cc:
	// line 80
	// line 81
	// line 82
	// line 1618
	// line 1619
	// line 83
	v27 := theme.TextSize(64)
	_ = v27
	// line 80
	v28 := new(struct{})
	_ = v28
	// line 81
	// line 82
	// line 81
	goto L_1180
	// line 82
L_1180:
	// line 80
	// line 81
	// line 82
	// line 1620
	// line 1621
	// line 1622
	goto L_121c
L_121c:
	// line 12
	goto L_1290
L_1290:
	// line 1622
	goto L_1414
	// line 1624
	// line 83
	v29 := theme.TextSize(1, v28, v26)
	_ = v29
	// line 80
	v30 := new(struct{})
	_ = v30
	// line 81
	// line 82
	// line 81
	goto L_131c
	// line 82
L_131c:
	// line 80
	// line 81
	// line 82
	// line 1625
	// line 1626
	// line 1627
	goto L_139f
L_139f:
	// line 12
	goto L_1410
L_1410:
L_1414:
	// line 1629
	var recv31 any
	v31 := recv31.Add(64, v28)
	_ = v31
	// line 1631
	v32 := newMatrixQuotaCell()
	_ = v32
	// line 1632
	v33 := newMatrixQuotaCell(1)
	_ = v33
	// line 1633
	v34 := strings.TrimSpace(1)
	_ = v34
	// line 1634
	// line 1635
	s35 := " " + 1
	_ = s35
	v36 := strings.TrimSpace(s35, " ", 1)
	_ = v36
	// line 1637
	// line 1638
	v37 := strings.TrimSpace(" ", 1)
	_ = v37
	// line 1645
	// line 1641
	// line 1642
	// line 1643
	// line 1644
	// line 1645
	// line 1647
	// line 1648
	v38 := v37.updateQuotaWithAccount()
	_ = v38
	goto L_1774
	// line 1650
	v39 := v38.updateQuota()
	_ = v39
L_1774:
	// line 1653
	var recv40 any
	v40 := recv40.Add(64, v38)
	_ = v40
	// line 1654
	var recv41 any
	v41 := recv41.Add(64, v38)
	_ = v41
	// line 1656
	if arg2 < 0 {
		goto L_17d6
	}
	goto L_17ef
L_17d6:
L_17ef:
	// line 1614
	// line 1656
	// line 1614
	// line 1656
	goto L_0f62
	// line 1660
	// line 94
	v42 := new(struct{})
	_ = v42
	// line 95
	goto L_18bc
L_18bc:
	// line 94
	// line 95
	// line 1662
	goto L_1947
L_1947:
	// line 1663
	goto L_19a0
L_197e:
	// line 1665
	// line 1663
L_19a0:
	// line 1664
	// line 94
	v43 := new(struct{})
	_ = v43
	// line 95
	goto L_1a1f
L_1a1f:
	// line 1665
	if arg3 < 4 {
		goto L_1a45
	}
	goto L_1a7f
L_1a45:
	// line 94
	// line 1665
L_1a7f:
	goto L_197e
	// line 1668
	if v43 >= nil {
		goto L_1aeb
	}
L_1aeb:
	// line 12
	goto L_1b6a
L_1b6a:
	// line 1669
	return
	// line 1528
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/antigravity.UpdateMatrixQuotaTableLanguage
// Source: ui/antigravity/quota_badge.go:1690 (VA: 0x140a317a0, Size: 480 bytes)
func UpdateMatrixQuotaTableLanguage(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1690
	// line 1691
	if arg0 == arg2 {
		goto L_004a
	}
L_004a:
	if arg0 != arg2 {
		goto L_01a5
	}
	// line 1692
	v1 := i18n.Current(arg0, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1695
	// line 1692
	// line 1695
	// line 1692
	// line 1693
	goto L_00c7
L_00c7:
	// line 1694
	// line 1695
	// line 75
	v2 := canvas.Refresh(arg5, arg3)
	_ = v2
	// line 1699
	// line 1696
	goto L_0131
L_0131:
	// line 1699
	goto L_0151
L_0151:
	// line 1700
	// line 1701
	// line 1702
	// line 75
	v3 := canvas.Refresh(arg5, arg3)
	_ = v3
L_01a5:
	// line 1706
	return
	// line 1699
	// line 1693
	// line 1690
	goto L_0000
	return
}
