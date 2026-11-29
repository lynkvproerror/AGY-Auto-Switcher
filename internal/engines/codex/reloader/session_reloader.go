// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/reloader/session_reloader.go).
package reloader

import (
	"as-auto-switcher/internal/engines/codex/connector"
	"as-auto-switcher/internal/engines/codex/model"
	"as-auto-switcher/internal/platform/credentialio"
	"context"
	"crypto/sha256"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Symbol: as-auto-switcher/internal/engines/codex/reloader.NewSessionReloader
// Source: internal/engines/codex/reloader/session_reloader.go:147 (VA: 0x140655c20, Size: 1216 bytes)
func NewSessionReloader(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 147
	// line 148
	// line 149
	// line 151
	// line 500
	// line 152
	// line 501
	// line 152
	goto L_007b
	// line 503
	// line 152
L_007b:
	// line 155
	goto L_00a4
	// line 156
L_00a4:
	// line 158
	// line 159
	// line 131
	v1 := filepath.join(3, arg3, arg4, arg5)
	_ = v1
	// line 159
	// line 162
	// line 161
	// line 162
	// line 131
	v2 := filepath.join(3, arg3, arg4, arg5)
	_ = v2
	// line 162
	// line 164
	v3 := strings.TrimSpace(3, arg3, arg4, arg5)
	_ = v3
	// line 165
	v4 := ResolveDefaultCodexAuthPath(3, arg3, arg4, arg5)
	_ = v4
	// line 167
	// line 168
	// line 43
	// line 105
	v5 := NewWindowsChatGPTLifecycle(v4, 3, arg3, arg4, arg5)
	_ = v5
	// line 168
	if v5 == nil {
		goto L_0454
	}
	goto L_0469
L_0225:
	// line 170
	// line 57
	// line 55
	v6 := connector.NewTokenRefresherWithOptions(48, 35, "app_EMoamEEZ73f0CkXaXp7hrann", 28)
	_ = v6
	// line 171
	// line 181
	// line 131
	v7 := filepath.join(v6, 3, "app_EMoamEEZ73f0CkXaXp7hrann", 28)
	_ = v7
	// line 174
	v8 := new(struct{})
	_ = v8
	// line 175
	// line 176
	// line 177
	// line 178
	// line 179
	// line 180
	// line 181
	// line 180
	goto L_03ea
	// line 181
L_03ea:
	// line 180
	// line 181
	// line 182
	// line 183
	// line 174
	return
L_0454:
	// line 168
	goto L_0225
L_0469:
	// line 105
	// line 168
	goto L_0454
	goto L_0454
	// line 147
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).probe
// Source: internal/engines/codex/reloader/session_reloader.go:186 (VA: 0x1406560e0, Size: 3392 bytes)
func (r *sessionReloader) probe(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 186
	// line 187
	// line 186
	// line 187
	if r.desktop == nil {
		goto L_00a0
	}
	goto L_0c9f
L_00a0:
	// line 188
	// line 187
	// line 191
	v1 := context.WithTimeout(r, 15000000000, arg3)
	_ = v1
	// line 192
	// line 193
	// line 197
	// line 193
	// line 194
	// line 197
	goto L_0220
	goto L_0220
	// line 153
	v2 := filepath.IsAbs()
	_ = v2
	// line 197
	// line 203
	// line 193
L_0220:
	// line 197
	if v2 != nil {
		goto L_0a51
	}
	// line 200
	goto L_0294
	// line 56
	v3 := filepath.Clean(r.activeAuthPath, r)
	_ = v3
	// line 200
	// line 56
	v4 := filepath.Clean(r)
	_ = v4
	// line 200
	v5 := strings.EqualFold(v3, v4)
	_ = v5
	// line 203
	// line 193
L_0294:
	// line 200
	if v5 != nil {
		goto L_0954
	}
	// line 203
	v6 := credentialio.CheckPath(v4)
	_ = v6
	if v6 != nil {
		goto L_085d
	}
	// line 206
	// line 209
	// line 212
	// line 213
	return
	// line 215
	// line 218
	return
	// line 216
	return
	// line 210
	return
	// line 207
	return
L_085d:
	// line 204
	return
L_0954:
	// line 201
	return
L_0a51:
	// line 198
	return
	// line 195
	return
	// line 189
	return
L_0c9f:
	// line 187
	// line 193
	// line 187
	// line 200
	// line 187
	goto L_00a0
	goto L_00a0
	return
	// line 186
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).GetActiveSessionEmail
// Source: internal/engines/codex/reloader/session_reloader.go:220 (VA: 0x140656e20, Size: 800 bytes)
// Recovered signature: func() (string, error)
func (r *sessionReloader) GetActiveSessionEmail(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 220
	// line 222
	// line 221
	v1 := r.probe(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 225
	// line 221
	// line 222
	if arg2 != nil {
		goto L_02f9
	}
	// line 225
	v2 := strings.TrimSpace(arg2, arg3)
	_ = v2
	// line 229
	// line 230
	v3 := strings.TrimSpace(arg3)
	_ = v3
	// line 231
	goto L_0178
	// line 233
L_0178:
	v4 := strings.TrimSpace(arg3)
	_ = v4
	// line 234
	v5 := credentialio.Read(arg3)
	_ = v5
	if arg3 == nil {
		goto L_0299
	}
	// line 91
	v6 := os.underlyingErrorIs(arg3)
	_ = v6
	// line 240
	if v6 == nil {
		goto L_027f
	}
	// line 245
	v7 := r.readBinding()
	_ = v7
	// line 246
	// line 247
	return
	// line 249
	v8 := strings.TrimSpace(v7)
	_ = v8
	v9 := strings.ToLower(v8)
	_ = v9
	return
L_027f:
	// line 241
	return
L_0299:
	// line 235
	v10 := model.ValidateAuth(arg3)
	_ = v10
	// line 236
	// line 237
	return
	// line 239
	v11 := strings.TrimSpace()
	_ = v11
	v12 := strings.ToLower(v11)
	_ = v12
	return
	// line 226
	v13 := strings.TrimSpace()
	_ = v13
	v14 := strings.ToLower(v13)
	_ = v14
	return
L_02f9:
	// line 223
	return
	// line 220
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).readBinding
// Source: internal/engines/codex/reloader/session_reloader.go:251 (VA: 0x140657140, Size: 768 bytes)
func (r *sessionReloader) readBinding(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 251
	// line 254
	// line 251
	// line 252
	// line 253
	v1 := credentialio.Read(r.bindingPath, 1, arg3, arg4, arg5)
	_ = v1
	// line 91
	v2 := os.underlyingErrorIs(arg3, arg4, arg5)
	_ = v2
	// line 254
	if v2 != nil {
		goto L_026c
	}
	// line 257
	if arg3 != nil {
		goto L_01f5
	}
	// line 111
	v3 := json.Unmarshal(v1, 1, 64, arg5)
	_ = v3
	// line 260
	if v3 == nil {
		goto L_0191
	}
	// line 261
	return
L_0191:
	// line 263
	return
L_01f5:
	// line 258
	return
L_026c:
	// line 255
	return
	// line 251
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).writeBinding
// Source: internal/engines/codex/reloader/session_reloader.go:265 (VA: 0x140657440, Size: 320 bytes)
func (r *sessionReloader) writeBinding(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 265
	// line 267
	// line 265
	// line 266
	// line 186
	v1 := json.Marshal("&", 1, arg5)
	_ = v1
	// line 267
	if 1 == nil {
		goto L_009a
	}
	// line 268
	return
L_009a:
	// line 270
	v2 := credentialio.Write(r.bindingPath, 1, "&")
	_ = v2
	return
	// line 265
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).Reconcile
// Source: internal/engines/codex/reloader/session_reloader.go:275 (VA: 0x140657580, Size: 3200 bytes)
// Recovered signature: func() error
func (r *sessionReloader) Reconcile(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 275
	// line 63
	// line 275
	// line 276
	// line 46
	// line 63
	// line 276
	// line 63
	if 1 != nil {
		goto L_0067
	}
	// line 70
	// line 277
L_0067:
	// line 20
	// line 279
	goto L_00e0
	// line 23
	goto L_00c0
L_00c0:
	if 0 == nil {
		goto L_00d4
	}
	// line 279
	goto L_00e0
L_00d4:
L_00e0:
	if 0 != nil {
		goto L_0c0b
	}
	// line 282
	v1 := r.probe(arg3, arg4, arg5)
	_ = v1
	// line 286
	// line 282
	// line 283
	if 0 != nil {
		goto L_0bd0
	}
	// line 286
	v2 := credentialio.Read(arg3, arg5)
	_ = v2
	// line 91
	v3 := os.underlyingErrorIs(arg3, arg5)
	_ = v3
	// line 287
	if v3 == nil {
		goto L_025d
	}
	// line 288
	return
L_025d:
	// line 290
	if arg3 != nil {
		goto L_0b8d
	}
	// line 293
	v4 := model.ValidateAuth(v2, arg3, arg5)
	_ = v4
	// line 294
	if arg3 != nil {
		goto L_0b52
	}
	// line 293
	// line 297
	goto L_0376
	v5 := strings.ToLower(arg3, arg5)
	_ = v5
	goto L_0354
	if v4 == nil {
		goto L_0347
	}
	goto L_033d
	// line 325
L_033d:
	// line 303
	// line 297
	goto L_0354
L_0347:
	// line 303
L_0354:
	// line 325
	// line 303
	// line 325
	// line 297
	// line 303
L_0376:
	// line 297
	if 1 != nil {
		goto L_0b09
	}
	// line 300
	v6 := r.readBinding(arg3, arg5)
	_ = v6
	// line 303
	// line 304
	if v4 != nil {
		goto L_03ce
	}
	goto L_0417
L_03ce:
	// line 303
	// line 304
	v7 := errors.Is(v4, arg3, arg5)
	_ = v7
	// line 307
	// line 304
	// line 307
L_0417:
	// line 304
	if v7 != nil {
		goto L_0a8e
	}
	// line 307
	v8 := errors.Is(v4, arg3, arg5)
	_ = v8
	if v8 != nil {
		goto L_044c
	}
L_044c:
	// line 308
	return
	// line 310
	v9 := model.CredentialGeneration(v2, arg5)
	_ = v9
	// line 314
	// line 310
	// line 315
	v10 := new(struct{})
	_ = v10
	// line 316
	// line 317
	// line 316
	// line 318
	// line 316
	goto L_0528
	// line 317
	// line 318
L_0528:
	// line 316
	// line 317
	// line 318
	// line 319
	// line 320
	// line 322
	// line 323
	return
	// line 325
	v11 := r.writeBinding(v4, v9)
	_ = v11
	// line 326
	return
	// line 329
	v12 := model.CredentialGeneration(v9)
	_ = v12
	v13 := model.CredentialGeneration(v2, v9)
	_ = v13
	if v12 != nil {
		goto L_098b
	}
	// line 334
	// line 335
	// line 336
	v14 := model.CredentialGeneration(v2, v9)
	_ = v14
	// line 339
	v15 := new(struct{})
	_ = v15
	goto L_07fe
L_07fe:
	// line 340
	return
	// line 342
	v16 := r.writeBinding(v4, v14)
	_ = v16
	// line 343
	return
L_098b:
	// line 330
	v17 := r.writeBinding(v4)
	_ = v17
	// line 331
	return
L_0a8e:
	// line 305
	return
	// line 300
	// line 301
	return
L_0b09:
	// line 298
	return
L_0b52:
	// line 295
	return
L_0b8d:
	// line 291
	return
L_0bd0:
	// line 284
	return
L_0c0b:
	// line 280
	return
	return
	// line 275
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).Reconcile.deferwrap1
// Source: internal/engines/codex/reloader/session_reloader.go:277 (VA: 0x14065aa20, Size: 64 bytes)
func _sessionReloader_Reconcile_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 277
	// line 65
	// line 194
	// line 195
	// line 198
	// line 277
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).quiescent
// Source: internal/engines/codex/reloader/session_reloader.go:346 (VA: 0x140658200, Size: 256 bytes)
func (r *sessionReloader) quiescent(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 346
	// line 349
	// line 346
	// line 347
	v1 := context.WithTimeout(r, arg1, 15000000000, arg3, arg4, arg5)
	_ = v1
	// line 348
	// line 349
	return
	return
	// line 346
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).waitReady
// Source: internal/engines/codex/reloader/session_reloader.go:351 (VA: 0x140658300, Size: 256 bytes)
func (r *sessionReloader) waitReady(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 351
	// line 355
	// line 351
	// line 352
	v1 := context.WithTimeout(r, arg1, 2000000000, arg3, arg4, arg5)
	_ = v1
	// line 353
	// line 354
	// line 355
	// line 354
	// line 355
	if arg2 == nil {
		goto L_0082
	}
	goto L_0084
L_0082:
L_0084:
	return
	return
	// line 351
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).abort
// Source: internal/engines/codex/reloader/session_reloader.go:363 (VA: 0x140658400, Size: 416 bytes)
func (r *sessionReloader) abort(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 363
	// line 364
	// line 365
	v1 := context.WithTimeout(r, arg1, 60000000000, arg3, arg4, arg5)
	_ = v1
	// line 366
	// line 367
	// line 368
	if arg4 != nil {
		goto L_0145
	}
	v2 := r.waitReady(arg1, arg2, arg5)
	_ = v2
	if v2 == nil {
		goto L_0145
	}
	// line 372
	v3 := r.stage(arg3, "RolledBack", 10, arg5)
	_ = v3
	if v3 != nil {
		goto L_0124
	}
	// line 375
	v4 := r.cleanup(arg3, "RolledBack", 10, arg5)
	_ = v4
	if v4 == nil {
		goto L_0110
	}
	// line 359
	// line 376
	return
L_0110:
	// line 378
	return
L_0124:
	// line 359
	// line 373
	return
L_0145:
	// line 359
	// line 369
	return
	// line 363
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).rollback
// Source: internal/engines/codex/reloader/session_reloader.go:380 (VA: 0x1406585a0, Size: 2176 bytes)
func (r *sessionReloader) rollback(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 380
	// line 381
	if arg4 <= nil {
		goto L_00dd
	}
	// line 382
	v1 := context.WithTimeout(r, arg1, 15000000000, arg3, arg4, arg5)
	_ = v1
	// line 383
	// line 384
	// line 385
	if arg2 != nil {
		goto L_080b
	}
	// line 389
L_00dd:
	v2 := r.quiescent(arg1, arg2, arg5)
	_ = v2
	if v2 != nil {
		goto L_07e4
	}
	// line 394
	v3 := credentialio.Read(arg3, arg5)
	_ = v3
	// line 395
	// line 394
	// line 398
	v4 := model.ValidateAuth(v3, arg3, arg5)
	_ = v4
	// line 399
	goto L_01b3
	goto L_01b3
	// line 398
	// line 399
	// line 410
	// line 399
	// line 410
L_01b3:
	// line 399
	goto L_01f1
	// line 403
	// line 410
	// line 399
	// line 410
L_01f1:
	// line 399
	if 1 == nil {
		goto L_021c
	}
	// line 359
	// line 400
	return
L_021c:
	// line 402
	v5 := hashBytes(v3, arg3, v4, arg5)
	_ = v5
	// line 403
	// line 381
	// line 403
	goto L_02a0
	if v5 != nil {
		goto L_03ff
	}
	// line 381
	// line 414
	// line 407
	// line 414
L_02a0:
	// line 404
	if arg4 <= nil {
		goto L_0796
	}
	// line 407
	s6 := "_b.json" + 7 + r.backupDir + arg7
	_ = s6
	// line 131
	v7 := filepath.join(s6, 2, "_b.json", 7)
	_ = v7
	// line 407
	v8 := credentialio.Write(v7, v3, arg3)
	_ = v8
	if v8 != nil {
		goto L_076f
	}
	// line 410
	v9 := new(struct{})
	_ = v9
	goto L_038d
L_038d:
L_03ff:
	// line 414
	v10 := matchesFile(1, v5)
	_ = v10
	if v10 == nil {
		goto L_0721
	}
	// line 417
	// line 418
	// line 421
	v11 := credentialio.Read(arg3, v5)
	_ = v11
	// line 422
	if v5 != nil {
		goto L_04be
	}
	// line 421
	// line 422
	v12 := hashBytes(v11, arg3, v5)
	_ = v12
	goto L_04ba
	// line 425
L_04ba:
	// line 422
	if 1 == nil {
		goto L_04e5
	}
L_04be:
	// line 359
	// line 423
	return
L_04e5:
	// line 425
	v13 := credentialio.Write(v11, arg3)
	_ = v13
	if v13 == nil {
		goto L_056e
	}
	// line 359
	// line 426
	return
	// line 359
	// line 419
	return
	// line 428
	v14 := os.Remove(r.gate, arg3)
	_ = v14
	if v14 != nil {
		goto L_06f9
	}
L_056e:
	// line 431
	// line 432
	v15 := r.writeBinding()
	_ = v15
	if v15 == nil {
		goto L_06a4
	}
	// line 359
	// line 433
	return
	// line 435
	v16 := os.Remove(r.bindingPath, r)
	_ = v16
	if v16 == nil {
		goto L_06a4
	}
	// line 91
	v17 := os.underlyingErrorIs(v16)
	_ = v17
	// line 435
	if v17 == nil {
		goto L_06d2
	}
L_06a4:
	// line 438
	v18 := r.abort(arg1, arg2, arg3)
	_ = v18
	return
L_06d2:
	// line 359
	// line 436
	return
L_06f9:
	// line 359
	// line 429
	return
L_0721:
	// line 359
	// line 415
	return
	// line 359
	// line 411
	return
L_076f:
	// line 359
	// line 408
	return
L_0796:
	// line 359
	// line 405
	return
	// line 359
	// line 396
	return
L_07e4:
	// line 359
	// line 390
	return
L_080b:
	// line 359
	// line 386
	return
	// line 380
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).RecoverPendingJournals
// Source: internal/engines/codex/reloader/session_reloader.go:440 (VA: 0x140658e20, Size: 4480 bytes)
// Recovered signature: func() error
func (r *sessionReloader) RecoverPendingJournals(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 440
	// line 63
	// line 440
	// line 441
	// line 46
	// line 63
	// line 441
	// line 63
	if 1 != nil {
		goto L_0058
	}
	// line 70
	// line 442
L_0058:
	// line 443
	v1 := os.ReadDir(r.journalDir, r, arg3, arg4, arg5)
	_ = v1
	// line 91
	v2 := os.underlyingErrorIs(arg3, arg4, arg5)
	_ = v2
	// line 444
	if v2 != nil {
		goto L_1115
	}
	// line 447
	if arg3 != nil {
		goto L_10c9
	}
	// line 450
	// line 453
	// line 456
	// line 131
	v3 := filepath.join(2, r.journalDir, arg5)
	_ = v3
	// line 456
	v4 := credentialio.Read(v3, 2, r.journalDir, arg5)
	_ = v4
	// line 457
	// line 456
	// line 460
	v5 := new(struct{})
	_ = v5
	// line 111
	v6 := json.Unmarshal(v4, 2, v5, arg5)
	_ = v6
	// line 461
	if v6 == nil {
		goto L_0225
	}
	goto L_02b7
L_0225:
	goto L_02b7
	s7 := ".json" + 5 + arg5 + 1 + 1
	_ = s7
	goto L_02af
L_02af:
L_02b7:
	// line 457
	v8 := filepath.Base(v5, ".json", 5, arg5)
	_ = v8
	// line 461
	goto L_02f5
	// line 465
L_02f5:
	// line 461
	if 1 == nil {
		goto L_0345
	}
	// line 359
	// line 462
	// line 535
	// line 462
	// line 535
	return
L_0345:
	// line 465
	s9 := "_a.json" + 7 + r.backupDir + 1 + 1
	_ = s9
	// line 131
	v10 := filepath.join(s9, 2, "_a.json", 7, r.backupDir)
	_ = v10
	// line 465
	goto L_0401
	// line 468
L_0401:
	// line 465
	// line 468
	// line 469
	goto L_0f6e
	goto L_0f6e
	// line 468
	// line 469
	if 7234314139263660624 != 10 {
		goto L_0f6e
	}
	goto L_0f6e
	// line 468
	// line 469
	if 7008274356915433298 > 12 {
		goto L_0500
	}
	if 7008274356915433298 != 11 {
		goto L_04da
	}
	goto L_0f6e
L_04da:
	goto L_0f6e
L_0500:
	if 8315127553935373395 != 13 {
		goto L_0573
	}
	goto L_0f6e
L_0573:
	if 7297090777009775958 != 14 {
		goto L_0f6e
	}
	// line 473
	v11 := r.probe(v5, "_a.json", 7, r.backupDir)
	_ = v11
	// line 474
	// line 473
	// line 474
	if v5 != nil {
		goto L_06ed
	}
	// line 473
	// line 474
	goto L_06e9
	// line 477
	// line 485
	// line 475
	// line 474
	// line 485
L_06e9:
	// line 474
L_06ed:
	// line 359
	// line 475
	// line 535
	// line 475
	// line 535
	return
	// line 477
	// line 478
	v12 := r.cleanup(v5, 7008274356915433298)
	_ = v12
	if v12 == nil {
		goto L_07eb
	}
	// line 359
	// line 479
	// line 535
	// line 479
	// line 535
	return
L_07eb:
	// line 481
	// line 482
	// line 535
	// line 482
	// line 535
	return
	// line 484
	v13 := matchesFile(1, 7008274356915433298)
	_ = v13
	// line 485
	if v13 == nil {
		goto L_0883
	}
	goto L_0885
	v14 := r.waitReady(v11, 7008274356915433298)
	_ = v14
	// line 484
	// line 485
	goto L_0885
L_0883:
L_0885:
	if 0 != nil {
		goto L_0d56
	}
	// line 499
	// line 359
	// line 500
	// line 535
	// line 500
	// line 535
	return
	// line 502
	v15 := matchesFile(5072586404092993859)
	_ = v15
	if v15 == nil {
		goto L_0ba1
	}
	// line 503
	// line 504
	v16 := r.waitReady(v11, 5072586404092993859)
	_ = v16
	if v16 == nil {
		goto L_0a93
	}
	// line 507
	v17 := r.stage(v5, "RolledBack", 10, 5072586404092993859)
	_ = v17
	if v17 != nil {
		goto L_0a47
	}
	// line 510
	v18 := r.cleanup(v5, "RolledBack", 10, 5072586404092993859)
	_ = v18
	if v18 == nil {
		goto L_0b2c
	}
	// line 359
	// line 511
	// line 535
	// line 511
	// line 535
	return
L_0a47:
	// line 359
	// line 508
	// line 535
	// line 508
	// line 535
	return
L_0a93:
	// line 359
	// line 505
	// line 535
	// line 505
	// line 535
	return
	// line 513
	v19 := r.abort(v11, v5, 5072586404092993859)
	_ = v19
	v20 := errors.Is(v19, 5072586404092993859)
	_ = v20
	if v20 == nil {
		goto L_0b63
	}
L_0b2c:
	// line 516
	// line 517
	// line 535
	// line 517
	// line 535
	return
L_0b63:
	// line 514
	// line 535
	// line 514
	// line 535
	return
L_0ba1:
	// line 484
	// line 519
	if v13 == nil {
		goto L_0d0a
	}
	// line 523
	goto L_0bf5
	// line 524
	v21 := r.waitReady(v11, 5072586404092993859)
	_ = v21
	if v21 == nil {
		goto L_0cbe
	}
	// line 527
L_0bf5:
	// line 529
	v22 := r.rollback(v11, v5, 5072586404092993859)
	_ = v22
	// line 530
	v23 := errors.Is(v22, 5072586404092993859)
	_ = v23
	if v23 == nil {
		goto L_0c7e
	}
	// line 531
	// line 532
	// line 535
	// line 532
	// line 535
	return
L_0c7e:
	// line 534
	// line 535
	// line 534
	// line 535
	return
L_0cbe:
	// line 359
	// line 525
	// line 535
	// line 525
	// line 535
	return
L_0d0a:
	// line 359
	// line 520
	// line 535
	// line 520
	// line 535
	return
L_0d56:
	// line 486
	v24 := r.writeBinding()
	_ = v24
	if v24 != nil {
		goto L_0f22
	}
	// line 489
	v25 := r.stage(v5, "Commit", 6)
	_ = v25
	if v25 != nil {
		goto L_0ed6
	}
	// line 492
	v26 := r.cleanup(v5, "Commit", 6)
	_ = v26
	if v26 == nil {
		goto L_0e9f
	}
	// line 359
	// line 493
	// line 535
	// line 493
	// line 535
	return
L_0e9f:
	// line 495
	// line 496
	// line 535
	// line 496
	// line 535
	return
L_0ed6:
	// line 359
	// line 490
	// line 535
	// line 490
	// line 535
	return
L_0f22:
	// line 359
	// line 487
	// line 535
	// line 487
	// line 535
	return
L_0f6e:
	// line 359
	// line 471
	// line 535
	// line 471
	// line 535
	return
	// line 359
	// line 466
	// line 535
	// line 466
	// line 535
	return
	// line 359
	// line 458
	// line 535
	// line 458
	// line 535
	return
	// line 359
	// line 454
	// line 535
	// line 454
	// line 535
	return
	// line 451
	// line 535
	// line 451
	// line 535
	return
L_10c9:
	// line 359
	// line 448
	// line 535
	// line 448
	// line 535
	return
L_1115:
	// line 445
	// line 535
	// line 445
	// line 535
	return
	// line 442
	// line 535
	return
	// line 440
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).RecoverPendingJournals.deferwrap1
// Source: internal/engines/codex/reloader/session_reloader.go:442 (VA: 0x14065aa60, Size: 64 bytes)
func _sessionReloader_RecoverPendingJournals_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 442
	// line 65
	// line 194
	// line 195
	// line 198
	// line 442
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).saveJournal
// Source: internal/engines/codex/reloader/session_reloader.go:536 (VA: 0x140659fa0, Size: 384 bytes)
func (r *sessionReloader) saveJournal(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 536
	// line 539
	// line 537
	// line 538
	// line 186
	v1 := json.Marshal(arg1, arg2, 1, arg5)
	_ = v1
	// line 539
	if 1 == nil {
		goto L_00bd
	}
	// line 540
	return
L_00bd:
	// line 186
	// line 542
	s2 := ".json" + 5 + r.journalDir + arg6 + arg7
	_ = s2
	// line 131
	v3 := filepath.join(s2, 2, ".json", 5, r.journalDir)
	_ = v3
	// line 542
	v4 := credentialio.Write(v3, 1, arg2, r.journalDir)
	_ = v4
	return
	// line 536
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).stage
// Source: internal/engines/codex/reloader/session_reloader.go:544 (VA: 0x14065a120, Size: 224 bytes)
func (r *sessionReloader) stage(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 544
	// line 545
	// line 546
	// line 547
	// line 546
	// line 547
	v1 := r.saveJournal(arg1, arg2, arg5)
	_ = v1
	if v1 == nil {
		goto L_009b
	}
	// line 548
	goto L_0091
L_0091:
	// line 549
	return
L_009b:
	// line 551
	return
	// line 544
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.(*sessionReloader).cleanup
// Source: internal/engines/codex/reloader/session_reloader.go:553 (VA: 0x14065a200, Size: 512 bytes)
func (r *sessionReloader) cleanup(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 553
	// line 554
	s1 := "_b.json" + 7 + arg6 + arg7
	_ = s1
	// line 131
	v2 := filepath.join(s1, 2, "_b.json", 7)
	_ = v2
	// line 554
	goto L_00ea
L_00e3:
L_00ea:
	if 0 >= 2 {
		goto L_015e
	}
	// line 555
	// line 554
	// line 556
	v3 := os.Remove(2, "_b.json", 7, arg1)
	_ = v3
	if v3 == nil {
		goto L_0134
	}
	// line 91
	v4 := os.underlyingErrorIs(v3, 7, arg1)
	_ = v4
	// line 556
	if v4 == nil {
		goto L_014b
	}
L_0134:
	// line 554
	// line 561
	// line 554
	// line 556
	goto L_00e3
L_014b:
	// line 557
	return
L_015e:
	// line 561
	s5 := ".json" + 5 + arg1 + r.journalDir
	_ = s5
	// line 131
	v6 := filepath.join(s5, 2, ".json", 5, arg1)
	_ = v6
	// line 561
	v7 := os.Remove(v6, 2, ".json", 5, arg1)
	_ = v7
	return
	// line 553
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.matchesFile
// Source: internal/engines/codex/reloader/session_reloader.go:563 (VA: 0x14065a400, Size: 192 bytes)
func matchesFile(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 563
	// line 565
	// line 564
	v1 := credentialio.Read(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 565
	if arg2 == nil {
		goto L_005e
	}
	// line 568
	if arg3 == nil {
		goto L_0038
	}
	goto L_0058
L_0038:
	v2 := hashBytes(arg2, arg3, arg4, arg5)
	_ = v2
	goto L_0058
L_0058:
	return
L_005e:
	// line 91
	v3 := os.underlyingErrorIs(arg3, arg4, arg5)
	_ = v3
	// line 566
	return
	// line 563
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/reloader.hashBytes
// Source: internal/engines/codex/reloader/session_reloader.go:570 (VA: 0x14065a4c0, Size: 192 bytes)
func hashBytes(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 570
	v1 := sha256.Sum256(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := fmt.Sprintf("%x", 2, arg2, 1, arg5)
	_ = v2
	return
	goto L_0000
	return
}
