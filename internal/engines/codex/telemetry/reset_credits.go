// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/telemetry/reset_credits.go).
package telemetry

import (
	"as-auto-switcher/internal/engines/codex/model"
	json "encoding/json/v2"
	"io"
	"net/http"
	"net/textproto"
	"sort"
	"strings"
	"time"
)

// ResetCreditsData size=112 bytes
type ResetCreditsData struct {
	Available  *int          `json:"available_count"`      // +0x0
	Credits    []ResetCredit `json:"credits"`              // +0x8
	AccountID  string        `json:"account_id"`           // +0x20
	Generation string        `json:"generation"`           // +0x30
	FetchedAt  time.Time     `json:"fetched_at"`           // +0x40
	ErrorCode  string        `json:"error_code,omitempty"` // +0x58
	Pending    bool          `json:"pending,omitempty"`    // +0x68
	Verified   bool          `json:"-"`                    // +0x69
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetCreditsData).Clone
// Source: internal/engines/codex/telemetry/reset_credits.go:40 (VA: 0x1409f7760, Size: 864 bytes)
// Recovered signature: func() *ResetCreditsData
func (r *ResetCreditsData) Clone(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 40
	// line 41
	if r == nil {
		goto L_019e
	}
	// line 44
	v1 := new(struct{})
	_ = v1
	// line 45
	if r.Available == 0 {
		goto L_00e9
	}
	// line 46
	v2 := new(int)
	_ = v2
	// line 47
	goto L_00e0
L_00e0:
	// line 49
L_00e9:
	goto L_012b
L_012b:
	goto L_0191
L_0191:
	// line 50
	goto L_01a9
L_019e:
	// line 42
	return
L_01a6:
	// line 50
L_01a9:
	if 0 >= nil {
		goto L_0325
	}
	// line 51
	if 0 >= nil {
		goto L_0345
	}
	// line 50
	// line 51
	// line 52
	if 0 >= nil {
		goto L_033f
	}
	// line 53
	if 0 >= nil {
		goto L_033a
	}
	// line 60
	// line 50
	// line 55
	if 0 >= nil {
		goto L_0335
	}
	// line 56
	v3 := new(bool)
	_ = v3
	if 0 >= nil {
		goto L_0330
	}
	// line 57
	if 0 >= nil {
		goto L_032b
	}
	// line 60
	// line 50
	// line 51
	// line 57
	goto L_01a6
L_0325:
	// line 60
	return
L_032b:
	// line 57
L_0330:
	// line 56
L_0335:
	// line 55
L_033a:
	// line 53
L_033f:
	// line 52
L_0345:
	// line 51
	// line 40
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetCreditsData).Fresh
// Source: internal/engines/codex/telemetry/reset_credits.go:63 (VA: 0x1409f7ac0, Size: 288 bytes)
// Recovered signature: func(time.Time) bool
func (r *ResetCreditsData) Fresh(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 63
	// line 64
	if r == nil {
		goto L_00d2
	}
	if r.Verified == 0 {
		goto L_00ce
	}
	if r.Pending == 0 {
		goto L_004b
	}
	goto L_00d4
L_004b:
	// line 267
	// line 64
	goto L_00d4
	v1 := arg1.Before(arg2, arg3)
	_ = v1
	if v1 == nil {
		goto L_0093
	}
	goto L_00d4
L_0093:
	v2 := arg1.Sub(arg2, arg3)
	_ = v2
	goto L_00d4
	goto L_00d4
L_00ce:
	goto L_00d4
L_00d2:
L_00d4:
	return
	// line 63
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetCreditsData).Selected
// Source: internal/engines/codex/telemetry/reset_credits.go:67 (VA: 0x1409f7be0, Size: 1088 bytes)
// Recovered signature: func(time.Time) *ResetCredit
func (r *ResetCreditsData) Selected(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 67
	// line 68
	if r == nil {
		goto L_005c
	}
	if r.Available == nil {
		goto L_005c
	}
	// line 72
	goto L_006e
L_005c:
	// line 69
	return
L_0067:
	// line 72
L_006e:
	// line 73
	// line 72
	// line 73
	goto L_0141
	goto L_0141
	// line 78
	// line 72
	// line 78
	// line 72
	// line 73
	// line 72
L_0141:
	// line 73
	// line 76
	// line 77
	v1 := time.Parse("2006-01-02T15:04:05.999999999Z07:00", 35)
	_ = v1
	// line 78
	goto L_01eb
	var recv2 any
	v2 := recv2.After(1, arg1, arg2, arg3)
	_ = v2
L_01eb:
	if v2 == nil {
		goto L_0225
	}
	// line 72
	// line 78
	// line 72
	// line 79
	goto L_0067
L_0225:
	// line 82
	// line 78
	// line 72
	// line 78
	// line 72
	// line 82
	// line 72
	// line 82
	if 0 >= nil {
		goto L_02c2
	}
	// line 72
	// line 78
	// line 72
	// line 82
	// line 78
L_02c2:
	// line 82
	// line 78
	// line 72
	// line 78
	// line 72
	// line 82
	// line 72
	// line 82
	goto L_0067
	// line 84
	v3 := sort.Slice(arg3)
	_ = v3
	// line 101
	if 0 != nil {
		goto L_03fb
	}
	// line 102
	return
L_03fb:
	// line 104
	return
	// line 67
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*ResetCreditsData).Selected.func1
// Source: internal/engines/codex/telemetry/reset_credits.go:84 (VA: 0x140a00280, Size: 544 bytes)
func _ResetCreditsData_Selected_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 84
	// line 85
	if arg0 >= nil {
		goto L_01fa
	}
	// line 84
	// line 85
	if arg1 >= nil {
		goto L_01f5
	}
	// line 89
	// line 85
	// line 86
	// line 89
	// line 86
	// line 92
	// line 89
	// line 92
	// line 93
	v1 := time.Parse("2006-01-02T15:04:05.999999999Z07:00", 35, arg5)
	_ = v1
	// line 94
	v2 := time.Parse("2006-01-02T15:04:05.999999999Z07:00", 35, arg5)
	_ = v2
	// line 95
	v3 := v1.Equal(v2)
	_ = v3
	if v3 != nil {
		goto L_01bc
	}
	// line 96
	v4 := v1.Before(v2)
	_ = v4
	return
	// line 90
	return
L_01bc:
	// line 99
	return
	// line 87
	return
L_01f5:
	// line 85
L_01fa:
	// line 84
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*quotaClient).resetIdentity
// Source: internal/engines/codex/telemetry/reset_credits.go:134 (VA: 0x1409f8020, Size: 608 bytes)
func (r *quotaClient) resetIdentity(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 134
	// line 135
	if r.store == 0 {
		goto L_01e1
	}
	// line 138
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 139
	if v2 != nil {
		goto L_006a
	}
L_006a:
	// line 140
	return
	// line 138
	// line 142
	v3 := strings.EqualFold("off", 3)
	_ = v3
	if v3 != nil {
		goto L_0199
	}
	// line 145
	var recv4 any
	v4 := recv4.GetTokens("off", 3)
	_ = v4
	// line 146
	// line 147
	return
	// line 145
	// line 149
	v5 := model.CredentialGeneration()
	_ = v5
	return
L_0199:
	// line 143
	return
L_01e1:
	// line 136
	return
	// line 134
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*quotaClient).FetchResetCredits
// Source: internal/engines/codex/telemetry/reset_credits.go:152 (VA: 0x1409f8280, Size: 3648 bytes)
// Recovered signature: func(context.Context, string) (*ResetCreditsData, error)
func (r *quotaClient) FetchResetCredits(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 152
	// line 155
	// line 153
	v1 := new(struct{})
	_ = v1
	goto L_00b0
L_00b0:
	// line 154
	v2 := r.resetIdentity(arg3, arg4, arg5)
	_ = v2
	// line 155
	if arg7 != nil {
		goto L_0d87
	}
	// line 159
	// line 154
	// line 159
	// line 128
	if r.endpoint == nil {
		goto L_019a
	}
	// line 160
	goto L_022b
L_019a:
	// line 162
	// line 160
	// line 164
	// line 160
	// line 187
	// line 160
	// line 131
	// line 1127
	// line 21
	// line 109
	if 111494690993455 != nil {
		goto L_0212
	}
	// line 21
L_0212:
	// line 131
	s3 := r.endpoint + "/rate-limit-reset-credits" + 25 + arg5 + arg6 + r
	_ = s3
L_022b:
	// line 160
	v4 := r.resetRequest(arg1, arg2, "GET", 3, s3)
	_ = v4
	// line 161
	if "GET" != 401 {
		goto L_09c5
	}
	if r.refresher != nil {
		goto L_02c5
	}
	// line 187
	// line 161
	goto L_09e0
L_02c5:
	// line 162
	// line 163
	if arg1 != nil {
		goto L_0395
	}
	// line 164
	// line 165
	return
L_0395:
	// line 162
	// line 167
	v5 := r.resetIdentity(arg3, arg4)
	_ = v5
	// line 168
	if arg3 == nil {
		goto L_03de
	}
	// line 175
	// line 168
	goto L_042d
L_03de:
	if arg4 == arg4 {
		goto L_03f2
	}
	goto L_042d
L_03f2:
	// line 167
	// line 168
	// line 175
	// line 168
L_042d:
	goto L_0463
	// line 175
L_0463:
	// line 168
	// line 169
	// line 170
	return
	// line 172
	// line 104
	v6 := new(struct{})
	_ = v6
	// line 105
	// line 106
	goto L_0648
L_0648:
	// line 173
	goto L_0694
L_0694:
	// line 174
	v7 := v6.GetTokens(v1, arg4)
	_ = v7
	// line 175
	// line 185
	// line 175
	goto L_06fa
	if arg4 == nil {
		goto L_06d1
	}
	goto L_06fa
L_06d1:
	// line 185
	// line 175
L_06fa:
	// line 176
	// line 177
	return
	// line 179
	// line 180
	// line 181
	return
	// line 183
	v8 := model.CredentialGeneration(v1, 48, arg4)
	_ = v8
	// line 184
	// line 183
	// line 184
	// line 128
	if r.endpoint == nil {
		goto L_08d8
	}
	// line 185
	goto L_0945
L_08d8:
	// line 187
	// line 189
	// line 187
	// line 131
	// line 1127
	// line 21
	// line 109
	if 111494690993455 != nil {
		goto L_092b
	}
	// line 21
L_092b:
	// line 131
	s9 := r.endpoint + "/rate-limit-reset-credits" + 25 + r + r.endpoint
	_ = s9
L_0945:
	// line 185
	v10 := r.resetRequest(arg1, arg2, "GET", 3, s9)
	_ = v10
	// line 188
	// line 187
	// line 185
	goto L_09e0
L_09c5:
	// line 188
	// line 187
L_09e0:
	if s9 == nil {
		goto L_0a5c
	}
	// line 188
	v11 := resetHTTPError("GET", 3, arg2, s9)
	_ = v11
	// line 189
	// line 190
	return
L_0a5c:
	// line 187
	// line 192
	// line 111
	v12 := json.Unmarshal(v1, v11, 32, s9)
	_ = v12
	// line 196
	if v12 != nil {
		goto L_0d01
	}
	// line 200
	v13 := r.resetIdentity(arg3, arg4, s9)
	_ = v13
	// line 201
	if 1 != nil {
		goto L_0bd0
	}
	if arg4 == arg4 {
		goto L_0b62
	}
	goto L_0b98
L_0b62:
	// line 200
	// line 201
L_0b98:
	goto L_0bc8
L_0bc8:
L_0bd0:
	// line 202
	// line 203
	return
	// line 205
	goto L_0cb5
L_0cb5:
	// line 206
	return
L_0d01:
	// line 197
	// line 198
	return
L_0d87:
	// line 154
	// line 156
	// line 157
	return
	// line 152
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*quotaClient).ConsumeResetCredit
// Source: internal/engines/codex/telemetry/reset_credits.go:209 (VA: 0x1409f90c0, Size: 2336 bytes)
// Recovered signature: func(context.Context, string, *ResetCreditsData, string, string) (ResetConsumeResult, error)
func (r *quotaClient) ConsumeResetCredit(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 209
	// line 212
	// line 210
	// line 211
	v1 := r.resetIdentity(arg3, arg4, arg5)
	_ = v1
	// line 212
	if arg7 != nil {
		goto L_0884
	}
	// line 211
	// line 215
	if arg5 == nil {
		goto L_019a
	}
	if arg4 == nil {
		goto L_00ec
	}
	goto L_0143
L_00ec:
	// line 211
	// line 215
	// line 226
	// line 215
	// line 226
	// line 215
L_0143:
	goto L_01a0
	if arg4 == nil {
		goto L_015e
	}
	goto L_01a0
L_015e:
	// line 226
	// line 215
	goto L_01a0
L_019a:
L_01a0:
	if 1 != nil {
		goto L_01cf
	}
	v2 := arg5.Fresh(arg4)
	_ = v2
	if v2 != nil {
		goto L_0224
	}
L_01cf:
	// line 216
	return
L_0224:
	// line 218
	v3 := arg5.Selected(48)
	_ = v3
	// line 219
	if v3 == nil {
		goto L_0289
	}
	if arg7 == nil {
		goto L_026c
	}
	goto L_0296
L_026c:
	// line 225
	// line 219
	goto L_0296
L_0289:
	// line 225
L_0296:
	// line 219
	if 1 != nil {
		goto L_02a7
	}
L_02a7:
	// line 220
	return
	// line 222
	if arg2 != nil {
		goto L_082c
	}
	// line 225
	goto L_037e
L_037e:
	goto L_03db
L_03db:
	// line 186
	v4 := json.Marshal(arg2, "redeem_request_id", 1)
	_ = v4
	// line 128
	if r.endpoint == nil {
		goto L_046c
	}
	// line 226
	goto L_04db
L_046c:
	// line 131
	// line 226
	// line 131
	// line 1127
	// line 21
	// line 109
	if 111494690993455 != nil {
		goto L_04bf
	}
	// line 21
L_04bf:
	// line 131
	s5 := r.endpoint + "/rate-limit-reset-credits" + 25 + r.endpoint
	_ = s5
L_04db:
	// line 226
	s6 := s5 + r.endpoint + "/consume" + 8 + r.endpoint
	_ = s6
	v7 := r.resetRequest(arg1, arg2, "POST", 4, s6)
	_ = v7
	// line 227
	if s6 == nil {
		goto L_062a
	}
	// line 226
	// line 228
	if "POST" == nil {
		goto L_059a
	}
	if "POST" < 500 {
		goto L_05a2
	}
L_059a:
	goto L_05b9
L_05a2:
	if "POST" < 200 {
		goto L_05b7
	}
	goto L_05b9
L_05b7:
L_05b9:
	// line 229
	v8 := resetHTTPError("POST", 4, 32, s6)
	_ = v8
	return
L_062a:
	// line 111
	v9 := json.Unmarshal(32, v8)
	_ = v9
	// line 231
	if v9 != nil {
		goto L_07e6
	}
	// line 234
	// line 235
	// line 236
	// line 237
	// line 238
	return
	// line 240
	goto L_078d
	// line 245
	return
L_078d:
	// line 242
	// line 243
	return
L_07e6:
	// line 232
	return
L_082c:
	// line 223
	return
L_0884:
	// line 213
	return
	// line 209
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.resetHTTPError
// Source: internal/engines/codex/telemetry/reset_credits.go:248 (VA: 0x1409f99e0, Size: 640 bytes)
func resetHTTPError(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 248
	// line 253
	// line 250
	// line 253
	if arg0 > 401 {
		goto L_006b
	}
	// line 251
	if arg0 != nil {
		goto L_0054
	}
	// line 252
	goto L_00c6
L_0054:
	// line 250
	// line 253
	if arg0 != 401 {
		goto L_0099
	}
	// line 254
	goto L_00c6
L_006b:
	// line 255
	if arg0 != 403 {
		goto L_0082
	}
	// line 256
	goto L_00c6
L_0082:
	// line 257
	if arg0 != 429 {
		goto L_0099
	}
	// line 258
	goto L_00c6
L_0099:
	// line 260
L_00c6:
	// line 264
	goto L_010d
L_010d:
	// line 265
	if arg0 != 429 {
		goto L_01e0
	}
	// line 50
	v1 := arg1.Get("Retry-After", 11, arg3, arg4, 10)
	_ = v1
	// line 266
	v2 := parseRetryAfter(v1, arg2, arg3, arg4, 10)
	_ = v2
	// line 267
	if v2 != nil {
		goto L_01d6
	}
	// line 268
	v3 := arg2.Add(arg3, arg4, 60000000000, 10)
	_ = v3
L_01d6:
	// line 274
	// line 271
L_01e0:
	if arg0 != 403 {
		goto L_0234
	}
	// line 272
	v4 := arg2.Add(arg3, arg4, 300000000000, 10)
	_ = v4
	// line 274
L_0234:
	return
	// line 248
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*quotaClient).resetRequest
// Source: internal/engines/codex/telemetry/reset_credits.go:277 (VA: 0x1409f9c60, Size: 2880 bytes)
func (r *quotaClient) resetRequest(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 277
	// line 282
	// line 277
	// line 279
	// line 280
	// line 279
	// line 280
	// line 279
	// line 280
	// line 159
	goto L_0181
L_0181:
	// line 281
	v1 := http.NewRequestWithContext(arg1, arg2, arg3, arg4, arg5, arg6)
	_ = v1
	// line 282
	// line 281
	// line 285
	s2 := "Bearer " + 7 + arg7 + arg8 + arg6 + arg6 + 40
	_ = s2
	// line 40
	// line 22
	v3 := textproto.CanonicalMIMEHeaderKey("Authorization", 13, 7, arg7, arg8, arg6)
	_ = v3
	goto L_0281
L_0281:
	goto L_02e7
L_02e7:
	// line 286
	// line 40
	// line 22
	v4 := textproto.CanonicalMIMEHeaderKey("ChatGPT-Account-Id", 18, arg8, arg6)
	_ = v4
	goto L_0362
L_0362:
	goto L_03c8
L_03c8:
	// line 287
	// line 40
	// line 22
	v5 := textproto.CanonicalMIMEHeaderKey("User-Agent", 10, arg8, arg6)
	_ = v5
	goto L_0489
L_0489:
	// line 288
	// line 40
	// line 22
	v6 := textproto.CanonicalMIMEHeaderKey("Accept", 6, arg8, arg6)
	_ = v6
	goto L_054a
L_054a:
	// line 289
	if arg4 != 4 {
		goto L_0656
	}
	// line 290
	// line 40
	// line 22
	v7 := textproto.CanonicalMIMEHeaderKey("Content-Type", 12, arg8, arg6)
	_ = v7
	// line 291
	// line 22
	goto L_0649
	// line 291
	// line 22
	// line 291
L_0649:
	// line 22
	// line 291
	goto L_065e
L_0656:
	// line 604
L_065e:
	// line 293
	// line 604
	var recv8 any
	v8 := recv8.do(48, v1, 16, arg6)
	_ = v8
	// line 294
	// line 604
	// line 297
	// line 298
	// line 302
	goto L_0a57
	// line 299
	return
	// line 295
	return
	// line 283
	return
L_08ad:
	// line 302
	// line 461
	goto L_08f9
L_08f9:
	// line 302
	v9 := io.ReadAll(24)
	_ = v9
	// line 303
	if 0 != nil {
		goto L_092d
	}
L_092d:
	// line 304
	return
	// line 306
	return
L_0a57:
	// line 302
	goto L_08ad
	goto L_08ad
	return
	// line 277
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*quotaClient).resetRequest.func1
// Source: internal/engines/codex/telemetry/reset_credits.go:280 (VA: 0x140a006a0, Size: 32 bytes)
func _quotaClient_resetRequest_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 280
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*quotaClient).resetRequest.deferwrap1
// Source: internal/engines/codex/telemetry/reset_credits.go:297 (VA: 0x140a004a0, Size: 64 bytes)
func _quotaClient_resetRequest_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 297
	return
	goto L_0000
	return
}
