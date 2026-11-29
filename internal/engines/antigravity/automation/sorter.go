// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/automation/sorter.go).
package automation

import (
	"as-auto-switcher/internal/engines/antigravity/telemetry"
	"fmt"
	"sort"
	"strings"
)

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.FilterEligibleCandidates
// Source: internal/engines/antigravity/automation/sorter.go:54 (VA: 0x1409e0c00, Size: 6208 bytes)
func FilterEligibleCandidates(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 54
	// line 56
	if arg7 == nil {
		goto L_0043
	}
	// line 57
	goto L_0048
L_0043:
L_0048:
	// line 59
	if arg7 <= 1 {
		goto L_0058
	}
	// line 60
	goto L_0060
L_0058:
L_0060:
	// line 62
	if arg7 <= 2 {
		goto L_0070
	}
	// line 63
	goto L_0076
L_0070:
L_0076:
	// line 56
	// line 66
	// line 62
	// line 59
	// line 66
	goto L_0180
L_00f2:
	// line 68
	// line 124
	// line 66
	// line 122
	// line 68
	// line 102
	// line 122
	// line 124
	// line 66
	// line 122
L_0180:
	// line 66
	// line 68
	// line 66
	// line 68
	v1 := strings.EqualFold(arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_0399
	}
	// line 69
	// line 70
	// line 71
	// line 72
	// line 69
	if 0 < arg5 {
		goto L_02aa
	}
	// line 74
	// line 69
	goto L_02c6
L_02aa:
L_02c6:
	// line 74
	// line 69
	// line 66
	// line 69
	// line 66
	// line 69
	// line 122
	// line 66
	// line 122
	// line 102
	// line 74
	goto L_00f2
L_0399:
	// line 78
	v2 := strings.EqualFold("off", 3, arg5)
	_ = v2
	if v2 == nil {
		goto L_0539
	}
	// line 79
	// line 80
	// line 81
	// line 82
	// line 79
	if 0 < arg5 {
		goto L_044a
	}
	// line 84
	// line 79
	goto L_0466
L_044a:
L_0466:
	// line 84
	// line 79
	// line 66
	// line 79
	// line 66
	// line 79
	// line 122
	// line 66
	// line 122
	// line 102
	// line 84
	goto L_00f2
L_0539:
	// line 88
	goto L_0557
	v3 := isPermanentAuthError(arg5, arg3)
	_ = v3
L_0557:
	if v3 == nil {
		goto L_06fd
	}
	// line 90
	goto L_059d
	goto L_059d
L_059d:
	// line 93
	// line 94
	// line 95
	// line 96
	// line 93
	if 0 < arg5 {
		goto L_0611
	}
	// line 98
	// line 93
	goto L_062a
L_0611:
L_062a:
	// line 98
	// line 93
	// line 66
	// line 93
	// line 66
	// line 93
	// line 122
	// line 66
	// line 122
	// line 102
	// line 98
	goto L_00f2
L_06fd:
	// line 102
	if arg5 == nil {
		goto L_070f
	}
	goto L_0711
L_070f:
L_0711:
	if 0 <= nil {
		goto L_0922
	}
	// line 104
	goto L_075a
L_074d:
L_075a:
	// line 105
	v4 := strings.EqualFold(arg5)
	_ = v4
	if v4 == nil {
		goto L_074d
	}
	// line 104
	// line 110
	// line 111
	// line 112
	// line 113
	// line 114
	// line 111
	if 0 < arg5 {
		goto L_082b
	}
	// line 116
	// line 111
	goto L_0847
L_082b:
L_0847:
	// line 116
	// line 111
	// line 66
	// line 111
	// line 66
	// line 111
	// line 122
	// line 66
	// line 122
	// line 102
	// line 116
	goto L_00f2
	// line 102
L_0922:
	// line 122
	if 0 == nil {
		goto L_0939
	}
	// line 124
	// line 122
	goto L_0946
L_0939:
	if 0 == nil {
		goto L_0955
	}
L_0946:
	// line 124
	// line 122
	goto L_0963
L_0955:
L_0963:
	// line 123
	if 1 == nil {
		goto L_0f83
	}
	// line 124
	v5 := EvaluateModelEntitlement()
	_ = v5
	// line 125
	// line 122
	// line 125
	goto L_0a71
	if 0 != 13 {
		goto L_0cac
	}
	// line 122
	// line 125
	goto L_0a71
	goto L_0a32
	goto L_0a32
L_0a32:
	if 0 != 13 {
		goto L_0cac
	}
	// line 122
L_0a71:
	// line 130
	// line 133
	// line 136
	// line 130
	// line 136
	v6 := fmt.Sprintf("tài khoản không hỗ trợ model đang dùng (%s: %s)", 57, 2)
	_ = v6
	// line 133
	// line 134
	// line 135
	// line 136
	// line 133
	// line 127
	if 0 < arg5 {
		goto L_0bbc
	}
	// line 138
	// line 127
	goto L_0bd8
L_0bbc:
	// line 133
L_0bd8:
	// line 138
	// line 133
	// line 66
	// line 133
	// line 66
	// line 133
	// line 122
	// line 66
	// line 122
	// line 102
	// line 138
	goto L_00f2
L_0cac:
	// line 140
	if arg5 != 19 {
		goto L_0e45
	}
	if 0 == nil {
		goto L_0e45
	}
	// line 141
	// line 142
	// line 143
	// line 144
	// line 141
	if 0 < arg5 {
		goto L_0d52
	}
	// line 146
	// line 141
	goto L_0d6e
L_0d52:
L_0d6e:
	// line 146
	// line 141
	// line 66
	// line 141
	// line 66
	// line 141
	// line 122
	// line 66
	// line 122
	// line 102
	// line 146
	goto L_00f2
L_0e45:
	// line 149
	v7 := EvaluateAccountQuotaWithAlias()
	_ = v7
	// line 150
	// line 149
	// line 150
	// line 151
	// line 188
	// line 122
	// line 102
	// line 188
L_0f83:
	// line 156
	goto L_0fd3
	// line 188
	// line 122
	// line 102
	// line 188
L_0fd3:
	// line 156
	// line 166
	// line 122
	// line 188
	if 1 != nil {
		goto L_1028
	}
	goto L_1068
L_1028:
	v8 := IsModelSupportedByAccount()
	_ = v8
	// line 122
	// line 102
	// line 122
L_1068:
	// line 188
	if v8 == nil {
		goto L_1206
	}
	// line 189
	// line 190
	// line 191
	// line 192
	// line 189
	if 0 < arg5 {
		goto L_10ef
	}
	// line 194
	// line 189
	goto L_113c
L_10ef:
	// line 122
	// line 194
	// line 122
	// line 102
L_113c:
	// line 189
	// line 194
	// line 189
	// line 66
	// line 122
	// line 189
	// line 102
	// line 122
	// line 66
	// line 122
	// line 66
	// line 189
	// line 66
	// line 194
	goto L_00f2
L_1206:
	// line 197
	if 0 < arg3 {
		goto L_1228
	}
	goto L_126d
L_1228:
	// line 122
	// line 197
	// line 122
	// line 102
L_126d:
	// line 197
	// line 66
	// line 122
	// line 66
	// line 102
	// line 122
	// line 66
	// line 122
	// line 197
	// line 66
	// line 197
	goto L_00f2
	// line 168
	// line 167
	// line 168
	// line 169
	goto L_147f
	// line 171
	goto L_147f
	// line 174
	// line 175
L_147f:
	// line 179
	// line 180
	// line 181
	// line 182
	// line 179
	if 0 < arg5 {
		goto L_14f3
	}
	// line 184
	// line 179
	goto L_1540
L_14f3:
	// line 122
	// line 184
	// line 122
	// line 102
L_1540:
	// line 179
	// line 184
	// line 179
	// line 66
	// line 122
	// line 179
	// line 102
	// line 122
	// line 66
	// line 122
	// line 179
	// line 66
	// line 179
	// line 66
	// line 184
	goto L_00f2
	// line 157
	// line 158
	// line 159
	// line 160
	// line 157
	if 0 < arg5 {
		goto L_168f
	}
	// line 162
	// line 157
	goto L_16dc
L_168f:
	// line 122
	// line 162
	// line 122
	// line 102
L_16dc:
	// line 157
	// line 162
	// line 157
	// line 66
	// line 122
	// line 157
	// line 102
	// line 122
	// line 66
	// line 122
	// line 66
	// line 157
	// line 66
	// line 162
	goto L_00f2
	// line 200
	return
	// line 54
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.tierPreferenceGroup
// Source: internal/engines/antigravity/automation/sorter.go:218 (VA: 0x1409e2440, Size: 416 bytes)
func tierPreferenceGroup(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 218
	// line 209
	// line 204
	v1 := telemetry.NormalizeTier(arg2, arg3, arg4, arg5)
	_ = v1
	// line 209
	// line 219
	goto L_0092
	// line 207
	// line 219
	goto L_0092
	// line 211
	// line 219
	goto L_0092
	// line 205
	// line 219
	goto L_0092
L_0092:
	// line 204
	v2 := telemetry.NormalizeTier(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 209
	// line 220
	goto L_0108
	// line 207
	// line 220
	goto L_0108
	// line 211
	// line 220
	goto L_0108
	// line 205
	// line 220
	goto L_0108
L_0108:
	// line 221
	if 0 == nil {
		goto L_0147
	}
	// line 224
	if 0 == 0 {
		goto L_013f
	}
	// line 227
	if 0 > 0 {
		goto L_0136
	}
	// line 231
	if 0 <= nil {
		goto L_012b
	}
	// line 233
	return
L_012b:
	// line 235
	return
L_0136:
	// line 229
	return
L_013f:
	// line 225
	return
L_0147:
	// line 222
	return
	// line 218
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.SortCandidatesBurnDownWithTier
// Source: internal/engines/antigravity/automation/sorter.go:240 (VA: 0x1409e25e0, Size: 320 bytes)
func SortCandidatesBurnDownWithTier(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 240
	// line 241
	if arg1 > 1 {
		goto L_002c
	}
	// line 242
	return
L_002c:
	// line 241
	// line 245
	// line 247
	v1 := telemetry.NormalizeTier(arg3, arg4, arg1, arg0, arg5)
	_ = v1
	// line 249
	v2 := sort.SliceStable(arg1, arg0, arg4, arg5)
	_ = v2
	// line 287
	return
	// line 240
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.SortCandidatesBurnDownWithTier.func1
// Source: internal/engines/antigravity/automation/sorter.go:249 (VA: 0x1409ea000, Size: 704 bytes)
func _SortCandidatesBurnDownWithTier_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 249
	// line 250
	if arg0 >= nil {
		goto L_0290
	}
	// line 249
	// line 250
L_004e:
	if arg0 != nil {
		goto L_004e
	}
	// line 251
	if arg1 >= nil {
		goto L_028b
	}
	// line 249
	// line 251
L_00c9:
	if arg1 != nil {
		goto L_00c9
	}
	// line 254
	v1 := tierPreferenceGroup(5)
	_ = v1
	// line 255
	v2 := tierPreferenceGroup(5)
	_ = v2
	// line 256
	if v2 != v1 {
		goto L_027f
	}
	// line 261
	// line 262
	// line 263
	// line 35
	// line 14
	// line 41
	// line 263
	if v2 > v1 {
		goto L_026f
	}
	// line 268
	goto L_01e4
L_01e4:
	// line 269
	goto L_0207
L_0207:
	// line 270
	if 0 != 0 {
		goto L_0266
	}
	// line 269
	// line 275
	if 0 == nil {
		goto L_024d
	}
	// line 276
	// line 277
	// line 278
	// line 35
	// line 14
	// line 41
	// line 278
	if 0 <= nil {
		goto L_024d
	}
	// line 279
	return
L_024d:
	// line 284
	return
L_0266:
	// line 271
	return
L_026f:
	// line 264
	return
L_027f:
	// line 257
	return
L_028b:
	// line 251
L_0290:
	// line 250
	// line 249
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.BuildCandidateAccount
// Source: internal/engines/antigravity/automation/sorter.go:301 (VA: 0x1409e2720, Size: 800 bytes)
func BuildCandidateAccount(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 301
	// line 304
	// line 301
	// line 302
	v1 := ClassifyQuotaState(arg6, arg7, arg8, arg3, 5, arg5)
	_ = v1
	// line 304
	if arg6 != nil {
		goto L_010a
	}
	goto L_014f
L_010a:
	v2 := strings.TrimSpace(arg8, 4, arg5)
	_ = v2
	// line 314
	// line 304
	goto L_014f
	// line 305
	v3 := telemetry.NormalizeTier(arg6, 4, arg5)
	_ = v3
	// line 314
L_014f:
	// line 315
	// line 308
	// line 309
	// line 311
	// line 312
	// line 313
	// line 314
	// line 315
	// line 307
	return
	// line 301
	goto L_0000
	return
}
