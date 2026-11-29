// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/reloader/active_threads.go).
package reloader

import (
	"as-auto-switcher/internal/engines/antigravity/continuation"
	"bytes"
	"database/sql"
	json "encoding/json/v2"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// AppStorageLoginInfo size=24 bytes
type AppStorageLoginInfo struct {
	Email    string // +0x0
	IsGcpTos *bool  // +0x10
}

// threadCandidate size=96 bytes
type threadCandidate struct {
	threadID       string    // +0x0
	dbMtime        time.Time // +0x10
	walMtime       time.Time // +0x28
	hasDb          bool      // +0x40
	hasWal         bool      // +0x41
	effectiveMtime time.Time // +0x48
}

// ActiveThread size=88 bytes
type ActiveThread struct {
	ThreadID   string `json:"thread_id"`             // +0x0
	Project    string `json:"project"`               // +0x10
	IsMainPane bool   `json:"is_main_pane"`          // +0x20
	Model      string `json:"model,omitempty"`       // +0x28
	ModelSlug  string `json:"model_slug,omitempty"`  // +0x38
	ModelLabel string `json:"model_label,omitempty"` // +0x48
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.ActiveThread.EffectiveModelID
// Source: internal/engines/antigravity/reloader/active_threads.go:34 (VA: 0x1405e3340, Size: 160 bytes)
// Recovered signature: func() string
func (r ActiveThread) EffectiveModelID(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 34
	// line 35
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	goto L_0060
	// line 36
	// line 35
	// line 36
L_0060:
	// line 35
	if v1 == nil {
		goto L_006a
	}
	// line 36
	return
L_006a:
	// line 38
	v2 := strings.TrimSpace(v1, arg3, arg4, arg5)
	_ = v2
	return
	// line 34
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.parseSQLiteTimestamp
// Source: internal/engines/antigravity/reloader/active_threads.go:65 (VA: 0x1405e33e0, Size: 896 bytes)
func parseSQLiteTimestamp(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 65
	// line 67
	// line 66
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 67
	// line 66
	// line 72
	v2 := strings.Replace(v1, " ", 1, arg4)
	_ = v2
	// line 75
	// line 76
	// line 77
	// line 78
	// line 79
	// line 80
	// line 83
	goto L_0184
	// line 65
	// line 68
	return
	// line 83
	// line 84
L_0184:
	// line 83
	// line 84
	v3 := time.Parse(v2, 1)
	_ = v3
	// line 87
	v4 := time.Parse(v1, 1)
	_ = v4
	// line 88
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 88
	return
	// line 85
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 85
	return
	// line 92
	// line 26
	v5 := fmt.errorf("unrecognized sqlite timestamp format: %s", 40, 1, 59453308800)
	_ = v5
	if v5 != nil {
		goto L_0349
	}
	// line 31
	// line 65
	// line 92
L_0349:
	return
	// line 65
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.ScanActiveConversations
// Source: internal/engines/antigravity/reloader/active_threads.go:100 (VA: 0x1405e3760, Size: 8256 bytes)
func ScanActiveConversations(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 100
	// line 102
	// line 100
	// line 102
	if arg1 != nil {
		goto L_0174
	}
	// line 103
	v1 := os.UserHomeDir(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 104
	// line 105
	v2 := os.Getenv("USERPROFILE", 11, arg2, arg3, arg4, arg5)
	_ = v2
	// line 107
	goto L_014c
	// line 108
	// line 131
	v3 := filepath.join(arg0, 4, arg3, arg4, arg5)
	_ = v3
L_014c:
	// line 191
	// line 267
	// line 191
	// line 267
	// line 115
L_0174:
	// line 112
	// line 267
	if arg4 != nil {
		goto L_01bc
	}
	// line 112
	if arg5 != nil {
		goto L_01bc
	}
	// line 113
	v4 := time.Now(v3, arg2, arg3, arg4, arg5)
	_ = v4
	// line 191
	// line 115
	// line 118
	// line 191
	// line 118
L_01bc:
	// line 115
	// line 1369
	// line 221
	// line 227
	if arg5 >= nil {
		goto L_020a
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_020a:
	// line 222
	// line 115
	// line 116
	v5 := v4.Add(-300000000000, 59453308800)
	_ = v5
	// line 118
	v6 := os.ReadDir(v3, -300000000000, v4, 59453308800)
	_ = v6
	// line 119
	if -300000000000 != nil {
		goto L_0314
	}
	// line 118
	// line 123
L_02b0:
	if -300000000000 != nil {
		goto L_02b0
	}
	// line 125
	goto L_03f4
L_0314:
	// line 120
	if -300000000000 == nil {
		goto L_0323
	}
L_0323:
	// line 26
	v7 := fmt.errorf("failed reading conversations dir: %w", 36, 1, 59453308800)
	_ = v7
	if v7 != nil {
		goto L_038b
	}
	// line 31
	// line 65
	// line 120
L_038b:
	return
L_03dd:
	// line 125
L_03f4:
	// line 126
	// line 129
	// line 21
	goto L_0466
L_0466:
	// line 507
	// line 133
	if 0 != nil {
		goto L_04d4
	}
	// line 21
	goto L_04a0
L_04a0:
	// line 507
	// line 135
	// line 136
	// line 21
	// line 109
	if 7809654264755807278 != nil {
		goto L_04f7
	}
	// line 21
	// line 1127
	goto L_04f7
L_04d4:
	// line 134
	// line 1127
	// line 21
	// line 109
	// line 21
L_04f7:
	// line 142
	v8 := strings.TrimSpace()
	_ = v8
	// line 143
	// line 506
	// line 514
	var recv9 any
	v9 := recv9.find()
	_ = v9
	// line 143
	if v9 == nil {
		goto L_03dd
	}
	// line 147
	// line 148
	// line 147
	// line 152
	// line 153
	// line 507
	// line 153
	goto L_064a
	// line 154
	v10 := new(struct{})
	_ = v10
	goto L_05f0
L_05f0:
	// line 155
	// line 507
	// line 155
	goto L_0647
	// line 507
L_0647:
	// line 155
L_064a:
	// line 158
	if 0 == nil {
		goto L_06a5
	}
	// line 162
	// line 163
	goto L_03dd
L_06a5:
	// line 159
	// line 160
	goto L_03dd
	// line 169
	goto L_0773
L_0736:
L_0773:
	// line 170
	// line 171
	// line 170
	// line 171
	var recv11 any
	v11 := recv11.After()
	_ = v11
	if v11 == nil {
		goto L_0803
	}
	// line 172
	// line 171
	goto L_084b
L_0803:
	// line 179
	// line 169
	// line 174
	// line 171
	goto L_0877
L_084b:
	// line 172
	// line 179
	// line 169
	// line 174
L_0877:
	// line 176
	v12 := v5.Before()
	_ = v12
	if v12 == nil {
		goto L_08e5
	}
	// line 169
	// line 177
	goto L_0736
L_08e5:
	// line 179
	if 0 < nil {
		goto L_0907
	}
	goto L_0925
L_0907:
L_0925:
	goto L_0954
L_0954:
	goto L_0736
	// line 182
	if 0 == nil {
		goto L_0cea
	}
	// line 187
	v13 := sort.Slice(1)
	_ = v13
	// line 191
	v14 := strings.TrimSpace(arg2, arg3, 1)
	_ = v14
	// line 192
	// line 191
	// line 471
	v15 := filepath.Dir(v3, 1)
	_ = v15
	// line 193
	// line 131
	v16 := filepath.join(v15, 2, 1)
	_ = v16
	// line 194
	v17 := isFile(v16, 2, 1)
	_ = v17
	if v17 == nil {
		goto L_0a87
	}
	// line 195
	goto L_0b59
L_0a87:
	// line 771
	// line 196
	goto L_0b59
	// line 197
	v18 := os.UserHomeDir(v14, "0", 1)
	_ = v18
	// line 198
	// line 199
	v19 := os.Getenv("USERPROFILE", 11, "0", 1)
	_ = v19
	// line 201
	goto L_0b59
	// line 202
	// line 131
	v20 := filepath.join(v14, 4, 1)
	_ = v20
L_0b59:
	// line 207
	// line 208
	v21 := isFile(v20, 4, 1)
	_ = v21
	if v21 != nil {
		goto L_0b7b
	}
	goto L_0c4a
L_0b7b:
	// line 93
	// line 180
	v22 := filepath.replaceStringByte(v20, 92, 47)
	_ = v22
	// line 209
	v23 := fmt.Sprintf("file:%s?mode=ro", 15, 92, 1)
	_ = v23
	// line 210
	v24 := sql.Open("sqlite", 6, v23, 1)
	_ = v24
	// line 211
	goto L_0c4a
	if 0 == nil {
		goto L_0c46
	}
	// line 213
	goto L_0c4a
L_0c46:
L_0c4a:
	// line 217
	// line 218
L_0c79:
	if 0 != nil {
		goto L_0c79
	}
	// line 223
	goto L_0d52
L_0cea:
	// line 183
	return
L_0d30:
	// line 223
L_0d52:
	// line 224
	v25 := queryConversationSummaryMeta()
	_ = v25
	// line 231
	// line 230
	// line 225
	// line 224
	// line 225
	// line 223
	// line 226
	goto L_0d30
	// line 230
	if 0 == nil {
		goto L_0f77
	}
	// line 231
	v26 := v4.Sub()
	_ = v26
	// line 233
	if 310000000000 >= 10000000000 {
		goto L_0f77
	}
	// line 223
	// line 234
	goto L_0d30
L_0f77:
	// line 238
	v27 := parseWorkspaceProject()
	_ = v27
	// line 239
	v28 := continuation.ExtractConversationModelMetadata(v3)
	_ = v28
	// line 240
	goto L_1061
	// line 239
	// line 240
	// line 506
	// line 514
	var recv29 any
	v29 := recv29.find()
	_ = v29
	// line 256
	// line 257
	// line 256
	// line 258
	// line 257
	// line 258
L_1061:
	// line 240
	if 0 != nil {
		goto L_1230
	}
	// line 253
	// line 258
	// line 254
	// line 255
	// line 256
	// line 257
	// line 258
	// line 253
	goto L_113e
L_113e:
	goto L_0d30
L_1230:
	// line 241
	// line 246
	// line 242
	// line 243
	// line 244
	// line 245
	// line 246
	// line 241
	if 0 < 0 {
		goto L_12e9
	}
	// line 248
	// line 241
	goto L_1305
L_12e9:
L_1305:
	// line 248
	// line 241
	// line 248
	goto L_14ea
	// line 249
	// line 250
	goto L_14c0
	if 0 > 2 {
		goto L_1488
	}
	// line 223
	// line 250
	if 0 != nil {
		goto L_1488
	}
	if 0 != nil {
		goto L_1488
	}
	goto L_14c0
L_1488:
L_14c0:
L_14ea:
	goto L_0d30
	// line 267
	goto L_1564
L_1527:
	// line 289
	// line 274
	// line 290
	// line 267
	// line 274
L_1564:
	// line 267
	// line 268
	// line 267
	// line 268
	goto L_1527
	// line 269
	if 0 < nil {
		goto L_1636
	}
	goto L_164f
L_1636:
L_164f:
	goto L_1527
	// line 274
	// line 289
	// line 291
	// line 290
	// line 274
	// line 289
	// line 274
	goto L_179c
L_1759:
	// line 289
	// line 291
	// line 290
	// line 274
	// line 289
	// line 274
L_179c:
	// line 275
	v30 := queryConversationSummaryMeta()
	_ = v30
	// line 276
	// line 275
	// line 276
	goto L_1759
	// line 277
	v31 := continuation.ExtractConversationModelMetadata(v3)
	_ = v31
	// line 278
	// line 280
	v32 := parseWorkspaceProject()
	_ = v32
	// line 283
	// line 279
	// line 280
	// line 281
	// line 282
	// line 283
	// line 278
	if 0 < nil {
		goto L_19fc
	}
	goto L_1a18
L_19fc:
L_1a18:
	goto L_1759
	// line 289
	// line 290
	if 0 > 0 {
		goto L_1b02
	}
	// line 223
	// line 290
	goto L_1b1c
L_1b02:
L_1b1c:
	// line 291
	if 0 < nil {
		goto L_1b7c
	}
	goto L_1ba0
L_1b7c:
L_1ba0:
	// line 292
	if 0 < nil {
		goto L_1c15
	}
	goto L_1c39
L_1c15:
L_1c39:
	// line 294
L_1c9f:
	if 0 != nil {
		goto L_1c9f
	}
	// line 295
	// line 296
	goto L_1d40
L_1d1c:
L_1d40:
	// line 297
	// line 296
	// line 297
	v33 := strings.TrimSpace()
	_ = v33
	// line 298
	// line 297
	// line 298
	// line 296
	// line 299
	goto L_1d1c
	// line 301
	// line 303
	// line 302
	// line 303
	goto L_1e85
L_1e85:
	// line 296
	// line 303
	goto L_1d1c
	// line 306
	if 0 == nil {
		goto L_1f78
	}
L_1f78:
	return
	return
	// line 100
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.ScanActiveConversations.func1
// Source: internal/engines/antigravity/reloader/active_threads.go:187 (VA: 0x1405e8660, Size: 128 bytes)
func _ScanActiveConversations_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 187
	// line 188
	if arg0 >= nil {
		goto L_0056
	}
	// line 187
	// line 188
	if arg1 >= nil {
		goto L_0051
	}
	var recv1 any
	v1 := recv1.After()
	_ = v1
	return
L_0051:
L_0056:
	// line 187
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.ScanActiveConversations.deferwrap1
// Source: internal/engines/antigravity/reloader/active_threads.go:213 (VA: 0x1405e8620, Size: 64 bytes)
func _ScanActiveConversations_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 213
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.isValidModelEnumToken
// Source: internal/engines/antigravity/reloader/active_threads.go:313 (VA: 0x1405e57a0, Size: 128 bytes)
func isValidModelEnumToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 313
	// line 314
	if arg2 > 125 {
		goto L_0013
	}
	goto L_0019
L_0013:
	// line 315
	return
	// line 317
L_0019:
	if arg1 <= 0 {
		goto L_005d
	}
	// line 318
	// line 319
	// line 320
	// line 321
	return
L_005d:
	// line 324
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.extractModelEnumFromGenMetadata
// Source: internal/engines/antigravity/reloader/active_threads.go:329 (VA: 0x1405e5820, Size: 672 bytes)
func extractModelEnumFromGenMetadata(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 329
	// line 330
	if arg1 < nil {
		goto L_0042
	}
	goto L_0060
L_0042:
	// line 331
	return
L_004c:
	// line 336
L_0060:
	if 0 < 0 {
		goto L_0265
	}
	v1 := bytes.Index(arg7, arg2)
	_ = v1
	// line 337
	if v1 < nil {
		goto L_0245
	}
	// line 340
	// line 341
	if arg1 <= 0 {
		goto L_0245
	}
	// line 344
	if arg1 < 0 {
		goto L_025f
	}
	// line 71
	goto L_0116
	// line 83
	// line 71
	// line 84
L_0116:
	// line 71
	if 0 >= arg1 {
		goto L_0169
	}
	// line 72
	if 0 == 10 {
		goto L_015e
	}
	// line 77
	// line 78
	if 0 != 9 {
		goto L_0142
	}
	// line 79
	// line 344
	goto L_016e
L_0142:
	// line 71
	// line 81
	// line 344
	goto L_016e
L_015e:
	// line 75
	// line 344
	goto L_016e
L_0169:
L_016e:
	// line 345
	if 0 <= nil {
		goto L_0235
	}
	if arg8 > 125 {
		goto L_0226
	}
	// line 346
	// line 347
	// line 348
	if arg1 >= arg8 {
		goto L_01a5
	}
	goto L_004c
L_01a5:
	// line 349
	if arg2 < arg8 {
		goto L_025a
	}
	if arg8 < 0 {
		goto L_0255
	}
	// line 340
	// line 349
	v2 := strings.TrimSpace(arg1, arg2)
	_ = v2
	// line 350
	v3 := isValidModelEnumToken(v2, arg2)
	_ = v3
	// line 336
	// line 350
	goto L_004c
L_0226:
	// line 355
	// line 345
	goto L_004c
L_0235:
	// line 355
	// line 345
	goto L_004c
L_0245:
	// line 357
	return
L_0255:
	// line 349
L_025a:
L_025f:
	// line 344
L_0265:
	// line 336
	// line 329
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.ExtractConversationModelEnum
// Source: internal/engines/antigravity/reloader/active_threads.go:363 (VA: 0x1405e5ac0, Size: 1312 bytes)
func ExtractConversationModelEnum(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 363
	// line 365
	// line 363
	// line 364
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 365
	goto L_0098
	// line 68
	v2 := strings.IndexAny(v1, "/\\", 2, arg4, arg5)
	_ = v2
	// line 1264
L_0098:
	// line 365
	if 1 != nil {
		goto L_00b2
	}
	// line 1264
	v3 := strings.Index(v1, "..", 2, arg4, arg5)
	_ = v3
	// line 63
	// line 365
	if v3 < nil {
		goto L_00c8
	}
L_00b2:
	// line 366
	return
L_00c8:
	// line 369
	if arg1 == nil {
		goto L_00e5
	}
	// line 378
	// line 369
	goto L_0191
L_00e5:
	// line 370
	v4 := os.UserHomeDir(arg0, arg1, "..", 2, arg4, arg5)
	_ = v4
	// line 371
	// line 372
	v5 := os.Getenv("USERPROFILE", 11, "..", 2, arg4, arg5)
	_ = v5
	// line 374
	goto L_0191
	// line 375
	// line 131
	v6 := filepath.join(arg0, 4, 2, arg4, arg5)
	_ = v6
L_0191:
	// line 378
	// line 381
	s7 := v1 + ".db" + 3 + arg5 + arg6 + arg7
	_ = s7
	// line 131
	v8 := filepath.join(s7, 2, ".db", 3, arg5)
	_ = v8
	// line 382
	v9 := isFile(v8, 2, ".db", 3, arg5)
	_ = v9
	if v9 == nil {
		goto L_0377
	}
	// line 93
	// line 180
	v10 := filepath.replaceStringByte(v8, 92, 47, 3, arg5)
	_ = v10
	// line 385
	v11 := fmt.Sprintf("file:%s?mode=ro&_busy_timeout=500", 33, 92, 1, arg5)
	_ = v11
	// line 386
	v12 := sql.Open("sqlite", 6, v11, 1, arg5)
	_ = v12
	// line 387
	if v12 != nil {
		goto L_02b3
	}
	// line 388
	return
L_02b3:
	// line 390
	// line 392
	// line 1760
	v13 := v11.QueryContext("SELECT data FROM gen_metadata ORDER BY idx DESC LIMIT 5", 55)
	_ = v13
	// line 393
	// line 1760
	// line 396
	// line 398
	goto L_03ab
	// line 394
	return
L_0377:
	// line 383
	return
	// line 379
	return
L_03a3:
	// line 398
L_03ab:
	v14 := v13.Next(_ExtractConversationModelEnum_deferwrap2, "SELECT data FROM gen_metadata ORDER BY idx DESC LIMIT 5", 55)
	_ = v14
	if v14 == nil {
		goto L_0481
	}
	// line 399
	// line 400
	v15 := v13.Scan(1, 55)
	_ = v15
	if v15 != nil {
		goto L_03a3
	}
	// line 403
	v16 := extractModelEnumFromGenMetadata(1, 55)
	_ = v16
	// line 404
	return
L_0481:
	// line 407
	return
	return
	// line 363
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.ExtractConversationModelEnum.deferwrap1
// Source: internal/engines/antigravity/reloader/active_threads.go:390 (VA: 0x1405e8720, Size: 64 bytes)
func _ExtractConversationModelEnum_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 390
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.ExtractConversationModelEnum.deferwrap2
// Source: internal/engines/antigravity/reloader/active_threads.go:396 (VA: 0x1405e86e0, Size: 64 bytes)
func _ExtractConversationModelEnum_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 396
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.queryConversationSummaryMeta
// Source: internal/engines/antigravity/reloader/active_threads.go:413 (VA: 0x1405e5fe0, Size: 2240 bytes)
func queryConversationSummaryMeta(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 413
	// line 414
	// line 415
	if arg0 == nil {
		goto L_0843
	}
	if arg2 == nil {
		goto L_0843
	}
	// line 419
	// line 421
	// line 423
	// line 421
	v1 := arg0.QueryRow("SELECT parent_conversation_id, workspace_uris, killed, last_modified_time FROM conversation_summaries WHERE conversation_id = ? LIMIT 1", 135, arg3, 1)
	_ = v1
	// line 424
	v2 := v1.Scan(4, 16, 1)
	_ = v2
	// line 426
	if v2 == nil {
		goto L_02b9
	}
	// line 428
	// line 430
	// line 428
	v3 := arg0.QueryRow("SELECT parent_conversation_id, workspace_uris, killed FROM conversation_summaries WHERE conversation_id = ? LIMIT 1", 115, 4, 1)
	_ = v3
	// line 431
	v4 := v3.Scan(3, 1)
	_ = v4
	// line 432
	if v4 != nil {
		goto L_06c4
	}
L_02b9:
	// line 445
	// line 446
	// line 445
	// line 446
	// line 447
	v5 := strings.TrimSpace(3, 1)
	_ = v5
	// line 450
	// line 451
	// line 450
	// line 451
	// line 452
	goto L_0335
L_0335:
	// line 456
	// line 459
	// line 460
	// line 456
	goto L_041d
	// line 461
	// line 462
	// line 456
	goto L_041d
	// line 457
	// line 458
	// line 456
	goto L_041d
	// line 463
	// line 464
	goto L_040f
	v6 := strings.EqualFold(1, "true", 4)
	_ = v6
L_040f:
L_041d:
	// line 467
	// line 468
	// line 467
	// line 468
	// line 482
	// line 483
	// line 1364
	// line 1665
	// line 484
	// line 1369
	// line 222
	// line 484
	// line 485
	goto L_0630
	// line 468
	// line 469
	// line 470
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 470
	// line 471
	// line 468
	goto L_0630
	// line 477
	// line 478
	v7 := parseSQLiteTimestamp(4, 1)
	_ = v7
	if 4 != nil {
		goto L_0630
	}
	// line 479
	// line 480
	goto L_0630
	// line 468
	// line 472
	// line 473
	v8 := parseSQLiteTimestamp(4, 1)
	_ = v8
	if 4 != nil {
		goto L_0630
	}
	// line 474
	// line 475
L_0630:
	// line 490
	return
L_06c4:
	// line 434
	// line 435
	v9 := arg0.QueryRow("SELECT workspace_uris FROM conversation_summaries WHERE conversation_id = ? LIMIT 1", 83, 1)
	_ = v9
	v10 := v9.Scan(1)
	_ = v10
	// line 436
	// line 437
	// line 436
	// line 437
	// line 438
	// line 441
	return
L_0843:
	// line 416
	return
	// line 413
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.parseWorkspaceProject
// Source: internal/engines/antigravity/reloader/active_threads.go:494 (VA: 0x1405e68a0, Size: 384 bytes)
func parseWorkspaceProject(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 494
	// line 495
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 496
	// line 495
	// line 499
	// line 500
	// line 111
	v2 := json.Unmarshal(v1, 24, arg5)
	_ = v2
	// line 500
	if v2 != nil {
		goto L_00f1
	}
	// line 501
	// line 502
	// line 17
	// line 502
	// line 503
	v3 := cleanFileURI(24, arg5)
	_ = v3
	return
	// line 505
	return
L_00f1:
	// line 502
	// line 17
	// line 507
	// line 508
	v4 := cleanFileURI(v1, 24, arg5)
	_ = v4
	return
	// line 510
	return
	// line 497
	return
	// line 494
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.cleanFileURI
// Source: internal/engines/antigravity/reloader/active_threads.go:543 (VA: 0x1405e6a20, Size: 128 bytes)
func cleanFileURI(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 543
	// line 545
	// line 544
	// line 101
	v1 := url.unescape(arg0, arg1, 2, arg3, arg4, arg5)
	_ = v1
	// line 545
	if 2 != nil {
		goto L_002f
	}
L_002f:
	// line 548
	return
	// line 546
	return
	// line 543
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.isFile
// Source: internal/engines/antigravity/reloader/active_threads.go:551 (VA: 0x1405e6aa0, Size: 96 bytes)
func isFile(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 551
	// line 552
	v1 := os.Stat(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 553
	if arg2 == nil {
		goto L_0022
	}
	goto L_002e
L_0022:
L_002e:
	return
	// line 551
	goto L_0000
	return
}
