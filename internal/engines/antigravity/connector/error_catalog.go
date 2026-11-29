// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/connector/error_catalog.go).
package connector

import (
	"regexp"
	"strings"
)

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.IsTOSViolationError
// Source: internal/engines/antigravity/connector/error_catalog.go:23 (VA: 0x1403a8500, Size: 512 bytes)
func IsTOSViolationError(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 23
	// line 24
	v1 := strings.Join(arg0, 4, " ", 1, arg5)
	_ = v1
	v2 := strings.ToUpper(v1, 4, " ", 1, arg5)
	_ = v2
	// line 25
	v3 := strings.TrimSpace(v2, 4, " ", 1, arg5)
	_ = v3
	// line 29
	// line 30
	// line 31
	// line 32
	// line 33
	// line 35
	goto L_014a
	// line 26
	return
L_0139:
	// line 35
L_014a:
	// line 1264
	v4 := strings.Index(v2, 1, arg5)
	_ = v4
	// line 63
	// line 36
	if v4 < nil {
		goto L_0139
	}
	// line 37
	return
	// line 40
	return
	// line 23
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.ClassifyAccountErrorSeverity
// Source: internal/engines/antigravity/connector/error_catalog.go:45 (VA: 0x1403a8700, Size: 2528 bytes)
func ClassifyAccountErrorSeverity(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 45
	// line 48
	// line 46
	v1 := strings.Join(arg0, 4, " ", 1, arg5)
	_ = v1
	v2 := strings.ToUpper(v1, 4, " ", 1, arg5)
	_ = v2
	// line 47
	v3 := strings.TrimSpace(v2, 4, " ", 1, arg5)
	_ = v3
	// line 48
	// line 1264
	v4 := strings.Index(v2, "INVALID_ARGUMENT", 16, 1, arg5)
	_ = v4
	// line 63
	// line 53
	if v4 < nil {
		goto L_0111
	}
	goto L_0159
L_0111:
	// line 1264
	v5 := strings.Index(v2, "400 BAD REQUEST", 15, 1, arg5)
	_ = v5
	// line 63
	// line 54
	if v5 < nil {
		goto L_0138
	}
	goto L_0159
L_0138:
	// line 1264
	v6 := strings.Index(v2, "400 BAD_REQUEST", 15, 1, arg5)
	_ = v6
	// line 63
L_0159:
	// line 55
	if 1 == nil {
		goto L_0164
	}
	goto L_01ad
L_0164:
	// line 1264
	v7 := strings.Index(v2, "SAFETY_VIOLATION", 16, 1, arg5)
	_ = v7
	// line 63
	// line 56
	if v7 < nil {
		goto L_018c
	}
	goto L_01ad
L_018c:
	// line 1264
	v8 := strings.Index(v2, "HARM_CATEGORY", 13, 1, arg5)
	_ = v8
	// line 63
L_01ad:
	// line 57
	if 1 != nil {
		goto L_01d2
	}
	// line 58
	// line 1264
	v9 := strings.Index(v2, "PROMPT_BLOCKED", 14, 1, arg5)
	_ = v9
	// line 63
	// line 57
	if v9 < nil {
		goto L_01dd
	}
L_01d2:
	// line 59
	return
L_01dd:
	// line 63
	v10 := IsTOSViolationError(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v10
	if v10 != nil {
		goto L_03ce
	}
	// line 69
	// line 70
	// line 71
	// line 72
	// line 73
	// line 74
	// line 75
	// line 76
	// line 77
	// line 78
	// line 79
	// line 80
	// line 81
	// line 82
	// line 83
	// line 85
	goto L_0400
L_03ce:
	// line 64
	return
	// line 49
	return
L_03e7:
	// line 85
L_0400:
	// line 1264
	v11 := strings.Index(v2, arg4, arg5)
	_ = v11
	// line 63
	// line 86
	if v11 < nil {
		goto L_03e7
	}
	// line 87
	return
	// line 91
L_0451:
	if v11 != nil {
		goto L_0451
	}
	// line 121
	goto L_04a5
L_0491:
L_04a5:
	// line 1264
	v12 := strings.Index(v2, "INDIVIDUAL QUOTA REACHED", 7)
	_ = v12
	// line 63
	// line 122
	if v12 < nil {
		goto L_0491
	}
	// line 123
	return
	// line 1264
	v13 := strings.Index(v2, "RESOURCE_EXHAUSTED", 18, "INDIVIDUAL QUOTA REACHED", 7)
	_ = v13
	// line 63
	// line 129
	if v13 < nil {
		goto L_050c
	}
	goto L_052d
L_050c:
	// line 1264
	v14 := strings.Index(v2, "429", 3, "INDIVIDUAL QUOTA REACHED", 7)
	_ = v14
	// line 63
L_052d:
	// line 130
	if 1 == nil {
		goto L_0538
	}
	goto L_0580
L_0538:
	// line 1264
	v15 := strings.Index(v2, "QUOTA", 5, "INDIVIDUAL QUOTA REACHED", 7)
	_ = v15
	// line 63
	// line 131
	if v15 < nil {
		goto L_055f
	}
	goto L_0580
L_055f:
	// line 1264
	v16 := strings.Index(v2, "LIMIT", 5, "INDIVIDUAL QUOTA REACHED", 7)
	_ = v16
	// line 63
L_0580:
	// line 132
	if 1 == nil {
		goto L_05bd
	}
	// line 133
	// line 506
	// line 514
	var recv17 any
	v17 := recv17.find()
	_ = v17
	// line 132
	if v17 != nil {
		goto L_06cc
	}
L_05bd:
	// line 1264
	v18 := strings.Index(v2, "403", 3)
	_ = v18
	// line 63
	// line 140
	if v18 < nil {
		goto L_05e4
	}
	goto L_062e
L_05e4:
	// line 1264
	v19 := strings.Index(v2, "PERMISSION_DENIED", 17)
	_ = v19
	// line 63
	// line 141
	if v19 < nil {
		goto L_060c
	}
	goto L_062e
L_060c:
	// line 142
	// line 1264
	v20 := strings.Index(v2, "FORBIDDEN", 9)
	_ = v20
	// line 63
L_062e:
	// line 140
	// line 143
	if 1 == nil {
		goto L_06da
	}
	// line 144
	// line 145
	goto L_0872
L_06cc:
	// line 134
	return
L_06da:
	// line 163
	// line 164
	// line 165
	// line 167
	goto L_074b
L_0737:
L_074b:
	// line 1264
	v21 := strings.Index(v2)
	_ = v21
	// line 63
	// line 168
	if v21 < nil {
		goto L_0737
	}
	// line 169
	return
	// line 174
	// line 175
	// line 176
	// line 177
	// line 179
	goto L_0813
L_07ff:
L_0813:
	// line 1264
	v22 := strings.Index(v2)
	_ = v22
	// line 63
	// line 180
	if v22 < nil {
		goto L_07ff
	}
	// line 181
	return
	// line 185
	return
L_085e:
	// line 145
L_0872:
	// line 1264
	v23 := strings.Index(v2)
	_ = v23
	// line 63
	// line 146
	if v23 < nil {
		goto L_085e
	}
	// line 147
	return
	// line 48
	// line 150
	if arg8 != nil {
		goto L_0902
	}
	// line 153
	// line 154
	goto L_0924
L_0902:
	// line 151
	return
L_0910:
	// line 154
L_0924:
	// line 1264
	v24 := strings.Index(v2)
	_ = v24
	// line 63
	// line 155
	if v24 < nil {
		goto L_0910
	}
	// line 156
	return
	// line 45
	goto L_0000
	return
}
