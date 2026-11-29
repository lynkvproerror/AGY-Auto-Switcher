// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/continuation/model_enum.go).
package continuation

import (
	"bytes"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.isValidModelEnumToken
// Source: internal/engines/antigravity/continuation/model_enum.go:20 (VA: 0x1405d0760, Size: 128 bytes)
func isValidModelEnumToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 20
	// line 21
	if arg2 > 125 {
		goto L_0013
	}
	goto L_0019
L_0013:
	// line 22
	return
	// line 24
L_0019:
	if arg1 <= 0 {
		goto L_005d
	}
	// line 25
	// line 26
	// line 27
	// line 28
	return
L_005d:
	// line 31
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.extractNonInternalModelEnumFromGenMetadata
// Source: internal/engines/antigravity/continuation/model_enum.go:117 (VA: 0x1405d07e0, Size: 736 bytes)
func extractNonInternalModelEnumFromGenMetadata(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 117
	// line 118
	if arg1 < nil {
		goto L_0042
	}
	goto L_0060
L_0042:
	// line 119
	return
L_004c:
	// line 124
L_0060:
	if 0 < 0 {
		goto L_02aa
	}
	v1 := bytes.Index(arg7, arg2)
	_ = v1
	// line 125
	if v1 < nil {
		goto L_0286
	}
	// line 128
	// line 129
	if arg1 <= 0 {
		goto L_0286
	}
	// line 132
	if arg1 < 0 {
		goto L_02a5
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
	// line 132
	goto L_016e
L_0142:
	// line 71
	// line 81
	// line 132
	goto L_016e
L_015e:
	// line 75
	// line 132
	goto L_016e
L_0169:
L_016e:
	// line 133
	if 0 <= nil {
		goto L_0277
	}
	if arg8 > 125 {
		goto L_0268
	}
	// line 134
	// line 135
	// line 136
	if arg1 >= arg8 {
		goto L_01a5
	}
	goto L_004c
L_01a5:
	// line 137
	if arg2 < arg8 {
		goto L_029b
	}
	if arg8 < 0 {
		goto L_0296
	}
	// line 128
	// line 137
	v2 := strings.TrimSpace(arg1, arg2)
	_ = v2
	// line 138
	v3 := isValidModelEnumToken(v2, arg2)
	_ = v3
	if v3 == nil {
		goto L_0244
	}
	goto L_022d
L_022d:
	if v2 == nil {
		goto L_0238
	}
	// line 139
	goto L_024e
L_0238:
	// line 138
	goto L_024e
L_0244:
L_024e:
	// line 124
	goto L_004c
L_0268:
	// line 143
	// line 133
	goto L_004c
L_0277:
	// line 143
	// line 133
	goto L_004c
L_0286:
	// line 145
	return
L_0296:
	// line 137
L_029b:
L_02a5:
	// line 132
L_02aa:
	// line 124
	// line 117
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.extractProtoStringFieldFromMessage
// Source: internal/engines/antigravity/continuation/model_enum.go:148 (VA: 0x1405d0ac0, Size: 1120 bytes)
func extractProtoStringFieldFromMessage(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 148
	// line 151
	goto L_0035
L_002f:
	// line 164
	// line 151
L_0035:
	if arg6 <= 0 {
		goto L_01cb
	}
	// line 152
	if arg6 < 0 {
		goto L_0416
	}
	// line 71
	goto L_0083
	// line 83
	// line 71
	// line 84
	// line 164
	// line 182
L_0083:
	// line 71
	if 0 >= arg6 {
		goto L_00e6
	}
	// line 72
	if 0 == 10 {
		goto L_00d7
	}
	// line 77
	// line 78
	if 0 != 9 {
		goto L_00bb
	}
	// line 164
	// line 79
	// line 152
	goto L_00ef
L_00bb:
	// line 151
	// line 81
	// line 152
	goto L_00ef
L_00d7:
	// line 164
	// line 75
	// line 152
	goto L_00ef
L_00e6:
	// line 164
L_00ef:
	// line 153
	if 0 <= nil {
		goto L_01cb
	}
	// line 157
	// line 156
	// line 159
	if 0 == nil {
		goto L_01cb
	}
	if 0 > 100000 {
		goto L_01cb
	}
	// line 158
	// line 162
	// line 169
	if 0 > 1 {
		goto L_016b
	}
	// line 163
	if 0 != nil {
		goto L_0153
	}
	// line 164
	if arg6 < 0 {
		goto L_0411
	}
	// line 71
	goto L_03b3
L_0153:
	// line 170
	if arg6 >= 0 {
		goto L_002f
	}
	goto L_01d7
L_016b:
	// line 174
	if 0 != 2 {
		goto L_01ac
	}
	// line 175
	if arg6 < 0 {
		goto L_03ab
	}
	// line 151
	// line 175
	// line 71
	// line 151
	// line 71
	goto L_0231
L_01ac:
	// line 187
	if 0 != 5 {
		goto L_01ef
	}
	// line 188
	if arg6 >= 0 {
		goto L_002f
	}
	goto L_01e3
L_01cb:
	// line 196
	return
L_01d7:
	// line 171
	return
L_01e3:
	// line 189
	return
L_01ef:
	// line 193
	return
	// line 83
	// line 71
	// line 84
	// line 151
	// line 182
L_0231:
	// line 71
	if 0 >= arg6 {
		goto L_0298
	}
	// line 72
	if 0 == 10 {
		goto L_0287
	}
	// line 77
	// line 78
	if 0 != 9 {
		goto L_0267
	}
	// line 151
	// line 79
	// line 175
	goto L_02a0
L_0267:
	// line 71
	// line 81
	// line 151
	// line 175
	goto L_02a0
L_0287:
	// line 151
	// line 75
	// line 175
	goto L_02a0
L_0298:
L_02a0:
	// line 176
	if 0 <= nil {
		goto L_0394
	}
	if 0 > arg6 {
		goto L_0394
	}
	// line 179
	// line 180
	if 0 < arg6 {
		goto L_03a6
	}
	if arg6 < 0 {
		goto L_03a1
	}
	// line 182
	if arg3 != 0 {
		goto L_0386
	}
	if 0 == nil {
		goto L_0386
	}
	// line 175
	// line 180
	// line 182
	v1 := isCleanUTF8Text(arg3)
	_ = v1
	if v1 != nil {
		goto L_0342
	}
	// line 152
	// line 151
	// line 182
	// line 164
	// line 182
	goto L_0386
L_0342:
	// line 183
	v2 := strings.TrimSpace(arg3)
	_ = v2
	// line 152
	// line 151
	// line 182
	// line 164
L_0386:
	// line 151
	// line 182
	goto L_002f
L_0394:
	// line 177
	return
L_03a1:
	// line 180
L_03a6:
L_03ab:
	// line 175
	// line 71
L_03b3:
	if arg2 >= arg1 {
		goto L_03f2
	}
	// line 72
	if arg2 == 10 {
		goto L_03e9
	}
	// line 77
	// line 78
	if arg2 != 9 {
		goto L_03e2
	}
	// line 79
	// line 164
	goto L_03f5
L_03e2:
	// line 81
	// line 164
	goto L_03f5
L_03e9:
	// line 75
	// line 164
	goto L_03f5
L_03f2:
L_03f5:
	// line 165
	if 0 <= nil {
		goto L_0405
	}
	// line 168
	// line 151
	// line 168
	goto L_002f
L_0405:
	// line 166
	return
L_0411:
	// line 164
L_0416:
	// line 152
	// line 148
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.extractProtoNestedString
// Source: internal/engines/antigravity/continuation/model_enum.go:199 (VA: 0x1405d0f20, Size: 1056 bytes)
func extractProtoNestedString(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 199
	// line 202
	goto L_0040
L_0035:
L_0040:
	if arg7 <= 0 {
		goto L_01db
	}
	// line 203
	if arg7 < 0 {
		goto L_03cf
	}
	// line 71
	goto L_0090
	// line 83
	// line 71
	// line 84
	// line 215
	// line 234
	// line 233
L_0090:
	// line 71
	if 0 >= arg7 {
		goto L_00fe
	}
	// line 72
	if 0 == 10 {
		goto L_00ed
	}
	// line 77
	// line 78
	if 0 != 9 {
		goto L_00c9
	}
	// line 234
	// line 79
	// line 203
	goto L_0104
L_00c9:
	// line 202
	// line 81
	// line 215
	// line 234
	// line 203
	goto L_0104
L_00ed:
	// line 234
	// line 75
	// line 203
	goto L_0104
L_00fe:
L_0104:
	// line 204
	if 0 <= nil {
		goto L_01db
	}
	// line 208
	// line 207
	// line 210
	if 0 == nil {
		goto L_01db
	}
	if 0 > 100000 {
		goto L_01db
	}
	// line 209
	// line 213
	// line 220
	if 0 > 1 {
		goto L_018b
	}
	// line 214
	if 0 != nil {
		goto L_0173
	}
	// line 215
	if arg7 < 0 {
		goto L_03ca
	}
	// line 71
	goto L_036d
L_0173:
	// line 221
	if arg7 >= 0 {
		goto L_0035
	}
	goto L_01e7
L_018b:
	// line 225
	if 0 != 2 {
		goto L_01c2
	}
	// line 226
	if arg7 < 0 {
		goto L_0365
	}
	// line 202
	// line 226
	// line 71
	// line 202
	// line 71
	goto L_0237
L_01c2:
	// line 238
	if 0 != 5 {
		goto L_01ff
	}
	// line 239
	if arg7 >= 0 {
		goto L_0035
	}
	goto L_01f3
L_01db:
	// line 247
	return
L_01e7:
	// line 222
	return
L_01f3:
	// line 240
	return
L_01ff:
	// line 244
	return
	// line 83
	// line 71
	// line 84
	// line 231
	// line 234
	// line 233
L_0237:
	// line 71
	if 0 >= arg7 {
		goto L_029d
	}
	// line 72
	if 0 == 10 {
		goto L_028d
	}
	// line 77
	// line 78
	if 0 != 9 {
		goto L_0267
	}
	// line 234
	// line 79
	// line 226
	goto L_02a2
L_0267:
	// line 202
	// line 81
	// line 231
	// line 226
	// line 234
	// line 226
	goto L_02a2
L_028d:
	// line 234
	// line 75
	// line 226
	goto L_02a2
L_029d:
L_02a2:
	// line 227
	if 0 <= nil {
		goto L_034b
	}
	if 0 > arg7 {
		goto L_034b
	}
	// line 230
	// line 231
	if arg2 < arg7 {
		goto L_035c
	}
	if arg7 < 0 {
		goto L_0357
	}
	// line 233
	if arg3 != 0 {
		goto L_033b
	}
	if 0 == nil {
		goto L_033b
	}
	// line 231
	// line 202
	// line 234
	v1 := extractProtoStringFieldFromMessage(arg2, arg4)
	_ = v1
	// line 203
	// line 215
	// line 234
	// line 233
L_033b:
	// line 234
	// line 202
	// line 233
	goto L_0035
L_034b:
	// line 228
	return
L_0357:
	// line 231
L_035c:
L_0365:
	// line 226
	// line 71
L_036d:
	if arg2 >= arg1 {
		goto L_03ab
	}
	// line 72
	if arg2 == 10 {
		goto L_03a2
	}
	// line 77
	// line 78
	if arg2 != 9 {
		goto L_039b
	}
	// line 79
	// line 215
	goto L_03ae
L_039b:
	// line 81
	// line 215
	goto L_03ae
L_03a2:
	// line 75
	// line 215
	goto L_03ae
L_03ab:
L_03ae:
	// line 216
	if 0 <= nil {
		goto L_03be
	}
	// line 219
	// line 202
	// line 219
	goto L_0035
L_03be:
	// line 217
	return
L_03ca:
	// line 215
L_03cf:
	// line 203
	// line 199
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.extractModelMetadataFromGenMetadata
// Source: internal/engines/antigravity/continuation/model_enum.go:250 (VA: 0x1405d1340, Size: 512 bytes)
func extractModelMetadataFromGenMetadata(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 250
	// line 251
	if arg1 == nil {
		goto L_01b1
	}
	// line 254
	v1 := extractNonInternalModelEnumFromGenMetadata(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 256
	v2 := extractProtoNestedString(arg0, arg1, arg2, 3, 28, arg5)
	_ = v2
	v3 := isValidModelEnumToken(v2, arg2, 3, 28, arg5)
	_ = v3
	if v3 == nil {
		goto L_00bb
	}
	goto L_00c2
	// line 262
	// line 256
	goto L_00c2
L_00bb:
	// line 262
L_00c2:
	// line 256
	if 0 == nil {
		goto L_00d0
	}
	// line 262
	// line 257
	goto L_014e
L_00d0:
	// line 258
	v4 := extractProtoNestedString(arg0, arg1, arg2, 1, 19, arg5)
	_ = v4
	v5 := isValidModelEnumToken(v4, arg2, 1, 19, arg5)
	_ = v5
	if v5 == nil {
		goto L_014a
	}
	goto L_0139
L_0139:
	if v4 == nil {
		goto L_0144
	}
	// line 259
	goto L_014e
L_0144:
	// line 258
	goto L_014e
L_014a:
L_014e:
	// line 262
	v6 := extractProtoNestedString(arg0, arg1, arg2, 1, 21, arg5)
	_ = v6
	// line 265
	// line 262
	return
L_01b1:
	// line 252
	return
	// line 250
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.ExtractConversationModelMetadata
// Source: internal/engines/antigravity/continuation/model_enum.go:273 (VA: 0x1405d1540, Size: 2016 bytes)
func ExtractConversationModelMetadata(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 273
	// line 275
	// line 273
	// line 274
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 275
	goto L_00ac
	// line 68
	v2 := strings.IndexAny(v1, "/\\", 2, arg4, arg5)
	_ = v2
	// line 1264
L_00ac:
	// line 275
	if 1 != nil {
		goto L_00ca
	}
	// line 1264
	v3 := strings.Index(v1, "..", 2, arg4, arg5)
	_ = v3
	// line 63
	// line 275
	if v3 < nil {
		goto L_0113
	}
L_00ca:
	// line 276
	return
L_0113:
	// line 278
	v4 := strings.TrimSpace(arg0, arg1)
	_ = v4
	// line 279
	// line 278
	// line 771
	// line 280
	// line 281
	return
	// line 283
	v5 := os.UserHomeDir()
	_ = v5
	// line 284
	// line 285
	v6 := os.Getenv("USERPROFILE", 11)
	_ = v6
	// line 287
	goto L_024c
	// line 288
	// line 131
	v7 := filepath.join(v4, 4)
	_ = v7
L_024c:
	// line 291
	// line 294
	s8 := v1 + ".db" + 3 + arg6 + arg7
	_ = s8
	// line 131
	v9 := filepath.join(s8, 2, ".db", 3)
	_ = v9
	// line 295
	v10 := isFile(v9, 2, ".db", 3)
	_ = v10
	if v10 == nil {
		goto L_04ae
	}
	// line 93
	// line 180
	v11 := filepath.replaceStringByte(v9, 92, 47, 3)
	_ = v11
	// line 298
	v12 := fmt.Sprintf("file:%s?mode=ro&_busy_timeout=500", 33, 92, 1)
	_ = v12
	// line 299
	v13 := sql.Open("sqlite", 6, v12, 1)
	_ = v13
	// line 300
	if v13 != nil {
		goto L_03b3
	}
	// line 301
	return
L_03b3:
	// line 303
	// line 305
	// line 1760
	var recv14 any
	v14 := recv14.QueryContext("SELECT data FROM gen_metadata ORDER BY idx DESC LIMIT 5", 55)
	_ = v14
	// line 306
	// line 1760
	// line 309
	// line 312
	goto L_054b
	// line 307
	return
L_04ae:
	// line 296
	return
	// line 292
	return
L_0541:
	// line 312
L_054b:
	v15 := v14.Next(_ExtractConversationModelMetadata_deferwrap1)
	_ = v15
	if v15 == nil {
		goto L_0705
	}
	// line 313
	// line 314
	v16 := v14.Scan(1)
	_ = v16
	if v16 != nil {
		goto L_05c5
	}
L_05c5:
	// line 313
	// line 315
	goto L_0541
	// line 314
	// line 317
	v17 := extractModelMetadataFromGenMetadata(1)
	_ = v17
	// line 312
	// line 318
	if _ExtractConversationModelMetadata_deferwrap1 == nil {
		goto L_06a5
	}
	// line 331
	// line 317
	// line 331
	if v17 == nil {
		goto L_0699
	}
	// line 332
	if 1 == nil {
		goto L_0656
	}
	// line 333
L_0656:
	// line 335
	if 0 == nil {
		goto L_0684
	}
	// line 336
L_0684:
	// line 338
	if 1 != 0 {
		goto L_0705
	}
	// line 313
	// line 312
	goto L_0541
L_0699:
	// line 313
	// line 331
	goto L_0541
L_06a5:
	// line 319
	if 0 != nil {
		goto L_06b3
	}
	if 1 == nil {
		goto L_0541
	}
L_06b3:
	// line 322
	// line 323
	// line 324
	// line 326
	if 1 != 0 {
		goto L_0705
	}
	if 0 == 0 {
		goto L_0705
	}
	// line 329
	goto L_0541
L_0705:
	// line 343
	return
	return
	// line 273
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.ExtractConversationModelMetadata.deferwrap1
// Source: internal/engines/antigravity/continuation/model_enum.go:303 (VA: 0x1405d3500, Size: 64 bytes)
func _ExtractConversationModelMetadata_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 303
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.ExtractConversationModelMetadata.deferwrap2
// Source: internal/engines/antigravity/continuation/model_enum.go:309 (VA: 0x1405d34c0, Size: 64 bytes)
func _ExtractConversationModelMetadata_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 309
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}
