// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/model/pool_taxonomy.go).
package model

import (
	"strconv"
	"strings"
	"unicode"
)

// Symbol: as-auto-switcher/internal/engines/antigravity/model.map.init.0
// Source: internal/engines/antigravity/model/pool_taxonomy.go:40 (VA: 0x14039a3a0, Size: 320 bytes)
func init() {
L_0000:
	// line 40
	// line 41
	// line 42
	// line 43
	// line 44
	// line 45
	// line 46
	// line 47
	// line 40
	goto L_011b
L_011b:
	// line 47
	return
	// line 40
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.map.init.1
// Source: internal/engines/antigravity/model/pool_taxonomy.go:50 (VA: 0x14039a4e0, Size: 832 bytes)
func init() {
L_0000:
	// line 50
	// line 51
	// line 52
	// line 53
	// line 54
	// line 55
	// line 56
	// line 57
	// line 58
	// line 59
	// line 60
	// line 61
	// line 62
	// line 63
	// line 64
	// line 65
	// line 66
	// line 67
	// line 68
	// line 69
	// line 70
	// line 71
	// line 72
	// line 50
	goto L_0311
L_0311:
	// line 72
	return
	// line 50
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.map.init.2
// Source: internal/engines/antigravity/model/pool_taxonomy.go:75 (VA: 0x14039a820, Size: 352 bytes)
func init() {
L_0000:
	// line 75
	// line 76
	// line 77
	// line 78
	// line 79
	// line 80
	// line 81
	// line 82
	// line 83
	// line 75
	goto L_013a
L_013a:
	// line 83
	return
	// line 75
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.ResolveQuotaPool
// Source: internal/engines/antigravity/model/pool_taxonomy.go:88 (VA: 0x14039a980, Size: 2048 bytes)
func ResolveQuotaPool(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 88
	// line 93
	// line 94
	// line 95
	// line 96
	// line 99
	// line 100
	goto L_017b
L_0156:
L_017b:
	// line 101
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	// line 100
	// line 102
	goto L_0156
	// line 104
	v2 := tokenizeField(4, arg3, arg4, arg5)
	_ = v2
	// line 105
	// line 106
	if 4 < 0 {
		goto L_026f
	}
	goto L_0288
L_026f:
L_0288:
	goto L_0156
	// line 105
	goto L_0156
	// line 112
	// line 100
	// line 112
	goto L_0345
L_033b:
	// line 133
L_0345:
	// line 112
	if 0 <= nil {
		goto L_0490
	}
	// line 113
	// line 100
	// line 112
	// line 233
	goto L_03eb
	// line 133
	// line 112
	// line 133
	// line 112
	// line 114
L_03eb:
	// line 233
	// line 234
	// line 233
	// line 133
	// line 112
	// line 133
	// line 112
	// line 114
	// line 113
	// line 114
	if 0 != nil {
		goto L_0475
	}
	// line 115
L_0475:
	// line 117
	// line 246
	goto L_0720
L_0490:
	// line 122
	// line 133
	goto L_0560
	// line 123
	// line 124
	// line 125
	// line 126
	// line 127
	// line 123
	return
L_053e:
	// line 133
L_0560:
	if 0 <= nil {
		goto L_0610
	}
	// line 134
	// line 133
	// line 134
	v3 := matchesGeminiTokens(6)
	_ = v3
	if v3 == nil {
		goto L_05f9
	}
	// line 135
	if 0 != nil {
		goto L_05e5
	}
	// line 136
	goto L_05ed
L_05e5:
	// line 138
L_05ed:
	goto L_053e
L_05f9:
	// line 134
	goto L_053e
L_0610:
	// line 143
	if 0 == nil {
		goto L_06b7
	}
	// line 144
	// line 145
	// line 146
	// line 147
	// line 148
	// line 144
	return
L_06b7:
	// line 152
	// line 153
	// line 152
	return
	// line 246
L_0720:
	if "gemini" <= nil {
		goto L_074e
	}
	// line 247
	// line 246
	// line 247
	// line 246
L_074e:
	// line 242
	if "gemini" > nil {
		goto L_0791
	}
	// line 246
	goto L_0759
L_0759:
	if "gemini" <= nil {
		goto L_078b
	}
	// line 247
	// line 246
	// line 247
	// line 246
L_078b:
	// line 117
	if "gemini" <= nil {
		goto L_033b
	}
L_0791:
	goto L_033b
	// line 88
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.tokenizeField
// Source: internal/engines/antigravity/model/pool_taxonomy.go:162 (VA: 0x14039b180, Size: 96 bytes)
func tokenizeField(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 162
	// line 163
	v1 := strings.ToLower(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := stripParentheticals(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 164
	v3 := strings.FieldsFunc(v2, arg2, arg3, arg4, arg5)
	_ = v3
	return
	// line 162
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.tokenizeField.func1
// Source: internal/engines/antigravity/model/pool_taxonomy.go:164 (VA: 0x14039cf80, Size: 96 bytes)
func _tokenizeField_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 164
	// line 165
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
	// line 164
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.stripParentheticals
// Source: internal/engines/antigravity/model/pool_taxonomy.go:169 (VA: 0x14039b1e0, Size: 928 bytes)
func stripParentheticals(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 169
	// line 170
	// line 68
	v1 := strings.IndexAny(arg0, arg1, "()", 2, arg4, arg5)
	_ = v1
	// line 170
	if v1 < nil {
		goto L_006c
	}
	// line 173
	// line 174
	v2 := v1.Grow(arg1, "()", 2, arg4, arg5)
	_ = v2
	// line 176
	goto L_0085
L_006c:
	// line 171
	return
L_0082:
	// line 176
L_0085:
	if arg1 <= arg6 {
		goto L_0316
	}
	goto L_00c7
	// line 179
	// line 176
L_00c7:
	// line 178
	if arg0 != 40 {
		goto L_0180
	}
	// line 179
	if arg0 != nil {
		goto L_0172
	}
	// line 33
	// line 96
	// line 33
	// line 40
	goto L_036b
	// line 39
	// line 173
	// line 97
	// line 176
	// line 173
	// line 180
	// line 182
	// line 176
	// line 97
	// line 180
	goto L_0177
L_0172:
	// line 173
L_0177:
	// line 182
	goto L_0082
L_0180:
	// line 183
	// line 184
	if arg0 <= nil {
		goto L_0245
	}
	// line 185
	// line 186
	if arg0 != nil {
		goto L_0237
	}
	// line 33
	// line 96
	// line 33
	// line 40
	goto L_0358
	// line 39
	// line 173
	// line 97
	// line 185
	// line 97
	// line 176
	// line 173
	// line 187
	// line 184
	// line 176
	// line 97
	// line 184
	goto L_0082
L_0237:
	// line 173
	// line 186
	goto L_0082
L_0245:
	// line 33
	// line 96
	// line 33
	// line 40
	goto L_0345
	// line 39
	// line 173
	// line 97
	// line 176
	// line 173
	// line 190
	// line 184
	// line 176
	// line 97
	// line 184
	goto L_0082
	// line 193
	if arg0 != nil {
		goto L_030c
	}
	// line 194
	v3 := arg0.WriteRune(1)
	_ = v3
	// line 176
L_030c:
	// line 173
	// line 193
	goto L_0082
L_0316:
	// line 47
	// line 198
	return
	// line 47
L_0345:
	// line 41
L_0358:
L_036b:
	// line 169
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.parseMajorVersion
// Source: internal/engines/antigravity/model/pool_taxonomy.go:203 (VA: 0x14039b580, Size: 288 bytes)
func parseMajorVersion(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 203
	// line 204
	if arg1 < 2 {
		goto L_0040
	}
	// line 205
L_0040:
	// line 207
	if arg1 == nil {
		goto L_006d
	}
	// line 210
	// line 342
	v1 := strings.genSplit(arg0, arg1, ".", 1, -1)
	_ = v1
	// line 211
	// line 342
	// line 211
	goto L_0080
L_006d:
	// line 208
	return
L_0077:
	// line 211
L_0080:
	if 0 <= nil {
		goto L_00b8
	}
	// line 212
	// line 211
	// line 224
	goto L_00a0
L_00a0:
	if 0 >= nil {
		goto L_0077
	}
	// line 225
	goto L_00e8
L_00b8:
	// line 216
	v2 := strconv.Atoi()
	_ = v2
	// line 217
	// line 218
	return
	// line 220
	return
	// line 216
L_00e8:
	// line 213
	return
	// line 203
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.matchesGeminiTokens
// Source: internal/engines/antigravity/model/pool_taxonomy.go:254 (VA: 0x14039b6a0, Size: 960 bytes)
func matchesGeminiTokens(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 254
	// line 263
	// line 261
	// line 263
	goto L_0073
L_003b:
	// line 280
L_0073:
	// line 263
	if arg1 <= nil {
		goto L_0316
	}
	// line 264
	// line 267
	// line 277
	// line 280
	// line 278
	goto L_0230
	// line 268
	// line 280
	// line 269
	goto L_0230
	// line 270
	// line 272
	if arg1 > nil {
		goto L_01b2
	}
	goto L_01f8
L_01b2:
	// line 273
	v1 := parseMajorVersion(arg0, arg1)
	_ = v1
	if v1 < 4 {
		goto L_01da
	}
	// line 272
	goto L_01df
L_01da:
L_01df:
	// line 280
	// line 263
	// line 280
L_01f8:
	// line 272
	// line 280
	// line 272
	goto L_0230
	// line 280
L_0230:
	if arg1 <= nil {
		goto L_0292
	}
	// line 283
	goto L_029a
	// line 263
	// line 280
	goto L_029a
	// line 263
	// line 280
	goto L_029a
L_0292:
	// line 263
	// line 280
L_029a:
	// line 283
	// line 286
	goto L_003b
	// line 287
	v2 := parseMajorVersion(arg1)
	_ = v2
	// line 263
	// line 287
	goto L_003b
L_0316:
	// line 263
	// line 293
	if arg0 != nil {
		goto L_036c
	}
	// line 263
	// line 296
	// line 263
	// line 296
	// line 263
	// line 296
	if arg1 != nil {
		goto L_0334
	}
	// line 263
	// line 296
	if 1 == nil {
		goto L_0341
	}
L_0334:
	// line 297
	return
L_0341:
	// line 263
	// line 299
	if arg1 == nil {
		goto L_0362
	}
	// line 263
	// line 299
	// line 263
	// line 299
	// line 263
	// line 299
	// line 300
	return
L_0362:
	// line 302
	return
L_036c:
	// line 294
	return
	// line 254
	goto L_0000
	return
}
