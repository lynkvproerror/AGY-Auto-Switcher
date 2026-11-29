// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/scanner/chrome_scanner.go).
package scanner

import (
	"as-auto-switcher/internal/platform/paths"
	json "encoding/json/v2"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ChromeAccountInfo size=64 bytes
type ChromeAccountInfo struct {
	Email      string `json:"email"`                 // +0x0
	Name       string `json:"name,omitempty"`        // +0x10
	ProfileDir string `json:"profile_dir,omitempty"` // +0x20
	AvatarURL  string `json:"avatar_url,omitempty"`  // +0x30
}

// Symbol: as-auto-switcher/internal/engines/antigravity/scanner.GetDefaultChromeUserDataDir
// Source: internal/engines/antigravity/scanner/chrome_scanner.go:30 (VA: 0x1405e8a20, Size: 192 bytes)
func GetDefaultChromeUserDataDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 30
	// line 31
	v1 := paths.ChromeUserDataDirs(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 32
	// line 31
	// line 32
	goto L_0030
L_0029:
L_0030:
	// line 33
	// line 32
	// line 36
	v2 := os.Stat(v1, arg3, arg5)
	_ = v2
	if v1 != nil {
		goto L_0072
	}
L_0072:
	// line 32
	// line 41
	// line 40
	// line 32
	// line 36
	goto L_0029
	// line 37
	return
	// line 40
	// line 41
	return
	// line 43
	return
	// line 30
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/scanner.IsValidEmail
// Source: internal/engines/antigravity/scanner/chrome_scanner.go:47 (VA: 0x1405e8ae0, Size: 608 bytes)
func IsValidEmail(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 47
	// line 48
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 49
	// line 48
	// line 55
	// line 56
	// line 57
	// line 59
	goto L_0172
	// line 50
	return
L_0168:
	// line 59
	// line 21
L_0172:
	// line 59
	if 0 >= 10 {
		goto L_01f9
	}
	// line 507
	// line 21
	if arg7 < nil {
		goto L_01e6
	}
	goto L_01e0
	// line 59
	// line 21
	// line 59
	// line 21
	// line 59
	// line 21
L_01e0:
	// line 60
	if arg7 == nil {
		goto L_0168
	}
	goto L_01ee
L_01e6:
	// line 21
	goto L_0168
L_01ee:
	// line 61
	return
L_01f9:
	// line 65
	// line 506
	// line 514
	var recv3 any
	v3 := recv3.find()
	_ = v3
	// line 65
	return
	// line 47
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/scanner.ExtractEmailsFromPreferences
// Source: internal/engines/antigravity/scanner/chrome_scanner.go:69 (VA: 0x1405e8d40, Size: 1600 bytes)
func ExtractEmailsFromPreferences(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 69
	// line 70
	if arg1 == nil {
		goto L_0116
	}
	// line 74
	v1 := os.ReadFile(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 75
	if arg3 != nil {
		goto L_0107
	}
	// line 74
	// line 78
	// line 80
L_008e:
	if arg3 != nil {
		goto L_008e
	}
	// line 83
	v2 := v1.FindAllString(-1, 3, arg5)
	_ = v2
	// line 84
	goto L_0140
L_0107:
	// line 76
	return
L_0116:
	// line 71
	return
L_0125:
	// line 84
L_0140:
	// line 85
	v3 := strings.TrimSpace(-1, 3, arg5)
	_ = v3
	v4 := strings.ToLower(v3, -1, 3, arg5)
	_ = v4
	// line 86
	v5 := IsValidEmail(v4, -1, 3, arg5)
	_ = v5
	if v5 == nil {
		goto L_0125
	}
	// line 87
	goto L_0125
	// line 92
	// line 111
	v6 := json.Unmarshal(v1, arg2, 8, arg5)
	_ = v6
	// line 93
	if v6 != nil {
		goto L_03ba
	}
	// line 95
	goto L_027c
L_027c:
	// line 96
	goto L_0540
	// line 109
	goto L_02c0
L_02c0:
	// line 110
	goto L_0305
L_02f5:
L_0305:
	// line 111
	// line 110
	// line 111
	goto L_0333
L_0333:
	// line 112
	goto L_0369
L_0369:
	// line 113
	v7 := strings.TrimSpace(5, arg5)
	_ = v7
	v8 := strings.ToLower(v7, 5, arg5)
	_ = v8
	// line 114
	v9 := IsValidEmail(v8, 5, arg5)
	_ = v9
	if v9 == nil {
		goto L_03ae
	}
	// line 115
L_03ae:
	goto L_02f5
L_03ba:
	// line 123
	// line 124
	goto L_0458
L_042d:
	// line 125
	// line 124
L_0458:
	// line 125
	// line 124
	// line 125
	// line 124
	// line 125
	// line 124
	// line 125
	goto L_042d
	// line 124
	// line 127
	// line 124
	// line 127
	v10 := sort.Strings()
	_ = v10
	// line 128
	return
L_0538:
	// line 96
L_0540:
	// line 97
	// line 96
	// line 97
	goto L_0560
L_0560:
	// line 96
	// line 98
	goto L_05a8
L_05a8:
	// line 99
	v11 := strings.TrimSpace("email", 5)
	_ = v11
	v12 := strings.ToLower(v11, "email", 5)
	_ = v12
	// line 100
	v13 := IsValidEmail(v12, "email", 5)
	_ = v13
	if v13 == nil {
		goto L_05ed
	}
	// line 101
L_05ed:
	// line 96
	goto L_0538
	// line 69
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/scanner.ScanChromeAccountDetails
// Source: internal/engines/antigravity/scanner/chrome_scanner.go:132 (VA: 0x1405e9380, Size: 5664 bytes)
func ScanChromeAccountDetails(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 132
	// line 134
	if arg1 != nil {
		goto L_002f
	}
	// line 135
	v1 := GetDefaultChromeUserDataDir(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
L_002f:
	// line 137
	// line 141
	v2 := os.Stat(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 142
	if arg2 == nil {
		goto L_0056
	}
	goto L_0062
L_0056:
L_0062:
	// line 146
	// line 147
	// line 150
	// line 131
	v3 := filepath.join("Lo", 2, arg3, arg4, arg5)
	_ = v3
	// line 151
	v4 := os.ReadFile(v3, 2, arg3, arg4, arg5)
	_ = v4
	if arg3 != nil {
		goto L_067c
	}
	// line 152
	// line 111
	v5 := json.Unmarshal(v4, 2, 8, arg5)
	_ = v5
	// line 153
	if v5 != nil {
		goto L_067c
	}
	// line 154
	goto L_0281
L_0281:
	// line 156
	// line 157
	goto L_02e7
	// line 158
	// line 159
	goto L_02e7
L_02e7:
	// line 162
	goto L_0353
	// line 143
	return
	// line 138
	return
L_0346:
	// line 162
L_0353:
	// line 164
	// line 163
	// line 164
	goto L_03e0
L_03e0:
	// line 165
	// line 164
	// line 169
	goto L_0422
L_0422:
	// line 170
	v6 := strings.TrimSpace(9, arg5)
	_ = v6
	v7 := strings.ToLower(v6, 9, arg5)
	_ = v7
	// line 171
	v8 := IsValidEmail(v7, 9, arg5)
	_ = v8
	if v8 == nil {
		goto L_0346
	}
	// line 175
	goto L_048a
L_048a:
	// line 176
	if 0 != nil {
		goto L_04cc
	}
	// line 177
	goto L_04cc
L_04cc:
	// line 179
	v9 := strings.TrimSpace(4, arg5)
	_ = v9
	// line 181
	goto L_0522
L_0522:
	// line 182
	if 0 != nil {
		goto L_0566
	}
	// line 183
	goto L_0566
L_0566:
	// line 186
	// line 187
	// line 188
	// line 189
	// line 190
	// line 187
	goto L_05f8
	// line 188
	// line 189
	// line 190
L_05f8:
	// line 186
	// line 187
	// line 188
	// line 189
	// line 190
	// line 186
	goto L_0674
L_0674:
	goto L_0346
L_067c:
	// line 198
	v10 := os.ReadDir(v1)
	_ = v10
	// line 199
	// line 200
	// line 203
	goto L_06b6
L_069f:
L_06b6:
	// line 204
	// line 207
	// line 209
	// line 210
	// line 17
	// line 210
	goto L_0776
	goto L_0776
	goto L_0776
L_0776:
	// line 502
	// line 17
	goto L_079a
L_079a:
	// line 210
	goto L_07a1
L_07a1:
	// line 209
	// line 210
	// line 214
	// line 131
	v11 := filepath.join(2, 7308332183841632848, v1)
	_ = v11
	// line 215
	// line 131
	v12 := filepath.join(v11, 2, 7308332183841632848, v1)
	_ = v12
	// line 216
	v13 := os.ReadFile(v12, 2, 7308332183841632848, v1)
	_ = v13
	// line 217
	if 7308332183841632848 != nil {
		goto L_069f
	}
	// line 216
	// line 221
	// line 222
	// line 111
	v14 := json.Unmarshal(v13, 2, 8)
	_ = v14
	// line 224
	// line 226
	goto L_0928
L_0928:
	// line 227
	goto L_11cc
	// line 271
	goto L_0969
L_0969:
	// line 272
	goto L_09ab
L_099e:
L_09ab:
	// line 273
	// line 272
	// line 273
	goto L_09d9
L_09d9:
	// line 274
	// line 273
	// line 277
	goto L_0a16
L_0a16:
	// line 278
	v15 := strings.TrimSpace(5)
	_ = v15
	v16 := strings.ToLower(v15, 5)
	_ = v16
	// line 279
	v17 := IsValidEmail(v16, 5)
	_ = v17
	if v17 == nil {
		goto L_099e
	}
	// line 283
	goto L_0a86
L_0a86:
	// line 284
	if 0 != nil {
		goto L_0ac8
	}
	// line 285
	goto L_0ac8
L_0ac8:
	// line 287
	v18 := strings.TrimSpace(10)
	_ = v18
	// line 289
	goto L_0b1a
L_0b1a:
	// line 291
	if 0 == nil {
		goto L_0c3e
	}
	// line 299
	// line 300
	goto L_0b9a
L_0b9a:
	// line 302
	if 0 == nil {
		goto L_0be2
	}
	// line 303
	goto L_0bde
L_0bde:
L_0be2:
	// line 305
	// line 306
	goto L_0c20
L_0c20:
	goto L_099e
	// line 327
	// line 305
	goto L_099e
L_0c3e:
	// line 292
	// line 293
	// line 294
	// line 295
	// line 296
	// line 293
	goto L_0cbf
	// line 294
	// line 295
	// line 296
L_0cbf:
	// line 292
	// line 293
	// line 294
	// line 295
	// line 296
	// line 292
	goto L_0d35
L_0d35:
	// line 327
	// line 292
	goto L_099e
	// line 314
	v19 := ExtractEmailsFromPreferences(v12)
	_ = v19
	// line 315
	goto L_0d80
L_0d62:
L_0d80:
	// line 316
	v20 := strings.TrimSpace()
	_ = v20
	v21 := strings.ToLower(v20)
	_ = v21
	// line 317
	v22 := IsValidEmail(v21)
	_ = v22
	if v22 != nil {
		goto L_0ddb
	}
	// line 327
	// line 318
	goto L_0d62
L_0ddb:
	// line 321
	// line 326
	// line 327
	goto L_0e45
L_0e45:
	goto L_0d62
	// line 326
	goto L_0d62
	// line 322
	// line 323
	// line 324
	// line 323
	goto L_0ebe
	// line 324
L_0ebe:
	// line 322
	// line 323
	// line 324
	// line 322
	goto L_0f19
L_0f19:
	// line 327
	// line 322
	goto L_0d62
	// line 333
	// line 334
	goto L_0fd7
L_0fa4:
L_0fd7:
	// line 335
	v23 := IsValidEmail()
	_ = v23
	if v23 == nil {
		goto L_112e
	}
	// line 336
	goto L_1090
L_1090:
	goto L_0fa4
L_112e:
	// line 335
	goto L_0fa4
	// line 340
	// line 334
	// line 340
	v24 := sort.Slice(1)
	_ = v24
	// line 344
	return
L_11c5:
	// line 227
L_11cc:
	// line 228
	// line 227
	// line 228
	goto L_11f0
L_11f0:
	// line 229
	// line 227
	// line 228
	// line 232
	goto L_1238
L_1238:
	// line 233
	v25 := strings.TrimSpace(5)
	_ = v25
	v26 := strings.ToLower(v25, 5)
	_ = v26
	// line 234
	v27 := IsValidEmail(v26, 5)
	_ = v27
	if v27 != nil {
		goto L_127a
	}
	// line 227
	// line 235
	goto L_11c5
L_127a:
	// line 238
	goto L_12b7
L_12b7:
	// line 239
	if 0 != nil {
		goto L_12f9
	}
	// line 240
	goto L_12f9
L_12f9:
	// line 242
	v28 := strings.TrimSpace(10)
	_ = v28
	// line 244
	goto L_134b
L_134b:
	// line 245
	if 0 != nil {
		goto L_138d
	}
	// line 246
	goto L_138d
L_138d:
	// line 249
	if 0 == nil {
		goto L_14bb
	}
	// line 257
	// line 258
	goto L_1414
L_1414:
	// line 260
	if 0 == nil {
		goto L_145f
	}
	// line 261
	goto L_145b
L_145b:
L_145f:
	// line 263
	// line 264
	goto L_149d
L_149d:
	goto L_15c8
	// line 327
	// line 263
	goto L_15c8
L_14bb:
	// line 250
	// line 251
	// line 252
	// line 253
	// line 254
	// line 251
	goto L_153c
	// line 252
	// line 253
	// line 254
L_153c:
	// line 250
	// line 251
	// line 252
	// line 253
	// line 254
	// line 250
	goto L_15b5
L_15b5:
	// line 327
L_15c8:
	// line 227
	goto L_11c5
	// line 132
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/scanner.ScanChromeAccountDetails.func1
// Source: internal/engines/antigravity/scanner/chrome_scanner.go:340 (VA: 0x1405ea9a0, Size: 128 bytes)
func _ScanChromeAccountDetails_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 340
	// line 341
	if arg0 >= nil {
		goto L_0056
	}
	// line 340
	// line 341
	if arg1 >= nil {
		goto L_0051
	}
	return
L_0051:
L_0056:
	// line 340
	goto L_0000
	return
}
