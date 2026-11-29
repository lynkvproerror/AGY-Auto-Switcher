// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/wincred/cred.go).
package wincred

import (
	"as-auto-switcher/internal/engines/antigravity/model"
	"as-auto-switcher/internal/platform/secretstore"
	json "encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type TokenSource string

// TokenCandidate size=24 bytes
type TokenCandidate struct {
	Token  *model.TokenData // +0x0
	Source TokenSource      // +0x8
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.activeKeyringHooks
// Source: internal/engines/antigravity/wincred/cred.go:50 (VA: 0x1405f94a0, Size: 320 bytes)
func activeKeyringHooks(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 50
	// line 51
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0066
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg0, arg3, 1, arg5)
	_ = v1
L_0066:
	// line 52
	// line 53
	return
	return
	// line 50
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.activeKeyringHooks.deferwrap1
// Source: internal/engines/antigravity/wincred/cred.go:52 (VA: 0x1405fb260, Size: 64 bytes)
func _activeKeyringHooks_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 52
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 52
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.isPayloadOrUnmarshalErr
// Source: internal/engines/antigravity/wincred/cred.go:56 (VA: 0x1405f95e0, Size: 256 bytes)
func isPayloadOrUnmarshalErr(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 56
	// line 57
	if arg0 == nil {
		goto L_00d9
	}
	// line 60
	// line 61
	// line 62
	v1 := errors.Is(arg0, arg1, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_0092
	}
	goto L_00d3
L_0092:
	v2 := errors.As(arg0, arg1, 8, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_00b8
	}
	goto L_00d3
L_00b8:
	v3 := errors.As(arg0, arg1, 8, arg4, arg5)
	_ = v3
L_00d3:
	return
L_00d9:
	// line 58
	return
	// line 56
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.ReadTokenCandidates
// Source: internal/engines/antigravity/wincred/cred.go:68 (VA: 0x1405f96e0, Size: 1504 bytes)
func ReadTokenCandidates(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 68
	// line 69
	v1 := activeKeyringHooks(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 70
	// line 71
	v2 := ReadFileFallbackToken(v1, arg2, arg3, arg5)
	_ = v2
	// line 72
	v3 := ReadCLIFileFallbackToken(v2, arg2, arg3, arg5)
	_ = v3
	// line 74
	// line 75
	goto L_011e
	if v1 != nil {
		goto L_00ac
	}
	goto L_011e
L_00ac:
	v4 := arg3.IsValid(arg5)
	_ = v4
	if v4 == nil {
		goto L_010f
	}
	// line 76
	goto L_00f5
L_00f5:
	// line 97
	// line 76
	goto L_011e
L_010f:
	// line 87
	// line 97
L_011e:
	// line 81
	goto L_021a
	if v2 != nil {
		goto L_0149
	}
	goto L_021a
L_0149:
	v5 := v2.IsValid(3, arg3)
	_ = v5
	if v5 == nil {
		goto L_01fe
	}
	// line 82
	if 0 > 3 {
		goto L_017b
	}
	goto L_0199
L_017b:
L_0199:
	goto L_01db
L_01db:
	// line 100
	// line 87
	// line 97
	// line 82
	goto L_021a
L_01fe:
	// line 97
	// line 100
	// line 87
L_021a:
	if v3 == nil {
		goto L_0323
	}
	v6 := v3.IsValid(3, 1)
	_ = v6
	if v6 == nil {
		goto L_0302
	}
	// line 88
	if 3 < 0 {
		goto L_0278
	}
	goto L_0291
L_0278:
L_0291:
	goto L_02d8
L_02d8:
	// line 100
	// line 103
	// line 93
	// line 97
	// line 88
	goto L_0323
L_0302:
	// line 97
	// line 100
	// line 103
	// line 93
L_0323:
	if 0 != nil {
		goto L_05a9
	}
	// line 97
	v7 := isPayloadOrUnmarshalErr(arg2, 1)
	_ = v7
	if v7 != nil {
		goto L_0590
	}
	// line 100
	v8 := isPayloadOrUnmarshalErr(arg2, 1)
	_ = v8
	if v8 != nil {
		goto L_0574
	}
	// line 103
	v9 := isPayloadOrUnmarshalErr(arg2, 1)
	_ = v9
	if v9 != nil {
		goto L_0558
	}
	// line 106
	v10 := errors.Is(arg2)
	_ = v10
	if v10 != nil {
		goto L_03b9
	}
	// line 75
	// line 106
	goto L_043d
L_03b9:
	v11 := errors.Is(arg2)
	_ = v11
	if v11 != nil {
		goto L_03e7
	}
	// line 75
	// line 106
	goto L_043d
L_03e7:
	// line 107
	v12 := errors.Is(arg2)
	_ = v12
	if v12 == nil {
		goto L_0410
	}
	goto L_042d
L_0410:
	v13 := errors.Is(arg2)
	_ = v13
L_042d:
	// line 106
	if v13 != nil {
		goto L_053b
	}
	// line 75
L_043d:
	// line 110
	// line 81
	// line 110
	goto L_0475
	v14 := errors.Is(arg2)
	_ = v14
	if v14 == nil {
		goto L_0522
	}
	// line 81
L_0475:
	// line 113
	// line 87
	// line 113
	goto L_04ac
	v15 := errors.Is(arg2)
	_ = v15
	if v15 == nil {
		goto L_0506
	}
	// line 87
L_04ac:
	// line 116
	v16 := errors.Is(arg2)
	_ = v16
	if v16 == nil {
		goto L_04ea
	}
	// line 119
	return
L_04ea:
	// line 117
	return
L_0506:
	// line 114
	return
L_0522:
	// line 111
	return
L_053b:
	// line 108
	return
L_0558:
	// line 104
	return
L_0574:
	// line 101
	return
L_0590:
	// line 98
	return
L_05a9:
	// line 94
	return
	// line 68
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.ReadToken
// Source: internal/engines/antigravity/wincred/cred.go:123 (VA: 0x1405f9cc0, Size: 96 bytes)
func ReadToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 123
	// line 124
	v1 := ReadTokenCandidates(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 125
	if arg3 != nil {
		goto L_0034
	}
	// line 128
	// line 129
	return
	// line 131
	return
L_0034:
	// line 126
	return
	// line 123
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.ReadTokenTarget
// Source: internal/engines/antigravity/wincred/cred.go:135 (VA: 0x1405f9d20, Size: 288 bytes)
func ReadTokenTarget(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 135
	// line 136
	v1 := secretstore.ReadRaw(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 137
	if arg3 != nil {
		goto L_00f2
	}
	// line 140
	// line 136
	// line 144
	v2 := new(struct{})
	_ = v2
	// line 111
	v3 := json.Unmarshal(v1, arg2, v2, arg5)
	_ = v3
	// line 145
	if v3 != nil {
		goto L_00ce
	}
	// line 148
	v4 := v2.IsValid(arg2, arg5)
	_ = v4
	if v4 == nil {
		goto L_00b8
	}
	// line 152
	return
L_00b8:
	// line 149
	return
L_00ce:
	// line 146
	return
	// line 141
	return
L_00f2:
	// line 138
	return
	// line 135
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.syncCLIFallbackIfApplicable
// Source: internal/engines/antigravity/wincred/cred.go:169 (VA: 0x1405f9e40, Size: 256 bytes)
func syncCLIFallbackIfApplicable(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 169
	// line 171
	// line 170
	v1 := DefaultCLIFileTokenPath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 171
	// line 170
	// line 174
	v2 := os.Stat(v1, arg2, arg3, arg4, arg5)
	_ = v2
	if arg2 == nil {
		goto L_00b5
	}
	// line 171
	// line 177
	if arg1 == nil {
		goto L_00ab
	}
	// line 180
	v3 := hasExplicitCLITokenPathOverride(v2, arg1, arg3, arg4, arg5)
	_ = v3
	if v3 != nil {
		goto L_0097
	}
	// line 471
	v4 := filepath.Dir(v1, arg1, arg3, arg4, arg5)
	_ = v4
	// line 183
	v5 := os.Stat(v4, arg1, arg3, arg4, arg5)
	_ = v5
	if arg1 != nil {
		goto L_007d
	}
L_007d:
	// line 186
	return
	// line 184
	v6 := WriteCLIFileFallbackToken(arg0, arg3, arg4, arg5)
	_ = v6
	return
L_0097:
	// line 181
	v7 := WriteCLIFileFallbackToken(arg0, arg3, arg4, arg5)
	_ = v7
	return
L_00ab:
	// line 178
	return
L_00b5:
	// line 175
	v8 := WriteCLIFileFallbackToken(arg0, arg3, arg4, arg5)
	_ = v8
	return
	// line 172
	return
	// line 169
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.WriteToken
// Source: internal/engines/antigravity/wincred/cred.go:191 (VA: 0x1405f9f40, Size: 832 bytes)
func WriteToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 191
	// line 192
	if arg0 == nil {
		goto L_0029
	}
	v1 := arg0.IsValid(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_003d
	}
L_0029:
	// line 193
	return
L_003d:
	// line 195
	v2 := activeKeyringHooks(arg2, arg3, arg4, arg5)
	_ = v2
	// line 196
	// line 197
	v3 := errors.Is(v2, arg0)
	_ = v3
	if v3 == nil {
		goto L_028f
	}
	// line 198
	v4 := WriteFileFallbackToken(arg0)
	_ = v4
	if v4 != nil {
		goto L_0289
	}
	// line 201
	v5 := syncCLIFallbackIfApplicable(arg0, 1)
	_ = v5
	if v5 != nil {
		goto L_0283
	}
	// line 204
	// line 159
	v6 := new(struct{})
	_ = v6
	// line 160
	// line 161
	// line 159
	// line 160
	// line 161
	// line 159
	// line 160
	// line 161
	// line 162
	// line 163
	v7 := new(bool)
	_ = v7
	// line 164
	goto L_020e
L_020e:
	// line 205
	if v2 == nil {
		goto L_0269
	}
	v8 := errors.Is(v2, v6)
	_ = v8
	if v8 == nil {
		goto L_0273
	}
L_0269:
	// line 208
	return
L_0273:
	// line 206
	return
L_0283:
	// line 202
	return
L_0289:
	// line 199
	return
L_028f:
	// line 210
	v9 := errors.Is(v2, v6)
	_ = v9
	if v9 != nil {
		goto L_0301
	}
	// line 216
	if v2 != nil {
		goto L_02f6
	}
	// line 220
	v10 := DefaultFileTokenPath(v2, v6)
	_ = v10
	// line 221
	v11 := os.Stat(v10, v6)
	_ = v11
	// line 222
	v12 := WriteFileFallbackToken(arg0, v6)
	_ = v12
	if v12 != nil {
		goto L_02f0
	}
	// line 227
	v13 := syncCLIFallbackIfApplicable(arg0, v6)
	_ = v13
	return
L_02f0:
	// line 223
	return
L_02f6:
	// line 217
	return
L_0301:
	// line 211
	v14 := WriteFileFallbackToken(arg0, v6)
	_ = v14
	if v14 == nil {
		goto L_0316
	}
	// line 212
	return
L_0316:
	// line 214
	v15 := syncCLIFallbackIfApplicable(arg0, 1, v6)
	_ = v15
	return
	// line 191
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.WriteTokenTarget
// Source: internal/engines/antigravity/wincred/cred.go:231 (VA: 0x1405fa280, Size: 256 bytes)
func WriteTokenTarget(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 231
	// line 232
	if arg4 == nil {
		goto L_004a
	}
	v1 := arg4.IsValid(arg1, arg2, arg3, arg5)
	_ = v1
	if v1 != nil {
		goto L_005e
	}
L_004a:
	// line 233
	return
L_005e:
	// line 236
	v2 := arg4.MarshalJSON(arg2, arg3, arg5)
	_ = v2
	// line 237
	if arg3 != nil {
		goto L_00ae
	}
	// line 240
	// line 241
	return
	// line 244
	v3 := secretstore.WriteRaw(arg0, arg1, arg2, arg3)
	_ = v3
	return
L_00ae:
	// line 238
	return
	// line 231
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/wincred.DeleteTokenTarget
// Source: internal/engines/antigravity/wincred/cred.go:267 (VA: 0x1405fa380, Size: 64 bytes)
func DeleteTokenTarget(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 267
	// line 268
	v1 := secretstore.DeleteRaw(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	// line 267
	goto L_0000
	return
}
