// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/telemetry/client.go).
package telemetry

import (
	"as-auto-switcher/internal/engines/codex/connector"
	"as-auto-switcher/internal/engines/codex/model"
	json "encoding/json/v2"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

// QuotaError size=48 bytes
type QuotaError struct {
	Code    string    // +0x0
	Status  int       // +0x10
	RetryAt time.Time // +0x18
}

// quotaClient size=64 bytes
type quotaClient struct {
	endpoint   string                   // +0x0
	httpClient *http.Client             // +0x10
	store      store.AccountStore       // +0x18
	refresher  connector.TokenRefresher // +0x28
	nowFunc    func() time.Time         // +0x38
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.NewQuotaClientWithOptions
// Source: internal/engines/codex/telemetry/client.go:43 (VA: 0x1409ef7e0, Size: 608 bytes)
func NewQuotaClientWithOptions(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 43
	// line 50
	// line 53
	// line 50
	if arg2 != nil {
		goto L_00ce
	}
	// line 54
	// line 63
	// line 65
	// line 56
	// line 59
	// line 56
	// line 63
L_00ce:
	// line 56
	if arg5 != nil {
		goto L_012b
	}
	// line 57
	// line 55
	v1 := connector.NewTokenRefresherWithOptions(48, 35, "app_EMoamEEZ73f0CkXaXp7hrann", 28, arg5)
	_ = v1
	// line 59
L_012b:
	// line 62
	// line 63
	// line 59
	// line 62
	// line 63
	// line 64
	// line 65
	// line 66
	// line 63
	goto L_01bb
	// line 64
	// line 65
	// line 66
	// line 67
L_01bb:
	// line 63
	// line 64
	// line 65
	// line 66
	// line 67
	// line 62
	// line 59
	return
	// line 43
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaError).Error
// Source: internal/engines/codex/telemetry/client.go:78 (VA: 0x1409efa40, Size: 32 bytes)
// Recovered signature: func() string
func (r *QuotaError) Error(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 78
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*quotaClient).FetchQuota
// Source: internal/engines/codex/telemetry/client.go:80 (VA: 0x1409efa60, Size: 9312 bytes)
// Recovered signature: func(context.Context, string) (*CodexQuotaData, error)
func (r *quotaClient) FetchQuota(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 80
	// line 91
	// line 81
	v1 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 82
	// line 91
	// line 94
	if r.store == nil {
		goto L_1f88
	}
	// line 97
	// line 98
	if v2 != nil {
		goto L_00ce
	}
L_00ce:
	// line 85
	// line 69
	v3 := new(struct{})
	_ = v3
	goto L_0134
L_0134:
	// line 70
	// line 86
	// line 70
	goto L_01ed
	// line 86
L_01ed:
	// line 69
	// line 70
	// line 86
	// line 87
	// line 88
	// line 89
	// line 99
	return
	// line 97
	// line 101
	v4 := strings.TrimSpace(r.store, arg5)
	_ = v4
	v5 := strings.EqualFold(v4, "off", 3, arg5)
	_ = v5
	if v5 == nil {
		goto L_043c
	}
	// line 85
	// line 69
	v6 := new(struct{})
	_ = v6
	goto L_0302
L_0302:
	// line 70
	// line 86
	// line 70
	goto L_03bc
	// line 86
L_03bc:
	// line 69
	// line 70
	// line 86
	// line 87
	// line 88
	// line 89
	// line 102
	return
L_043c:
	// line 104
	v7 := v3.GetTokens(48, 3, arg5)
	_ = v7
	// line 105
	// line 85
	// line 69
	v8 := new(struct{})
	_ = v8
	goto L_04d0
L_04d0:
	// line 70
	// line 86
	// line 70
	goto L_0589
	// line 86
L_0589:
	// line 69
	// line 70
	// line 86
	// line 87
	// line 88
	// line 89
	// line 106
	return
	// line 104
	// line 105
	// line 109
	v9 := model.CredentialGeneration(3, arg5)
	_ = v9
	// line 110
	v10 := r.doRequest(arg1, arg2)
	_ = v10
	// line 113
	if r.refresher != nil {
		goto L_06b7
	}
	// line 130
	// line 113
	goto L_0f66
L_06b7:
	// line 114
	// line 115
	if arg1 != nil {
		goto L_08cb
	}
	// line 85
	// line 69
	v11 := new(struct{})
	_ = v11
	goto L_0757
L_0757:
	// line 70
	// line 86
	// line 87
	// line 88
	// line 70
	goto L_0838
	// line 86
	// line 87
	// line 88
L_0838:
	// line 69
	// line 70
	// line 86
	// line 87
	// line 88
	// line 89
	// line 116
	return
L_08cb:
	// line 114
	// line 118
	// line 104
	v12 := new(struct{})
	_ = v12
	// line 105
	// line 106
	goto L_0a34
L_0a34:
	// line 174
	// line 119
	goto L_0a7d
L_0a7d:
	// line 120
	v13 := v12.GetTokens(48, v11, v9)
	_ = v13
	// line 121
	// line 87
	// line 121
	goto L_0ae0
	goto L_0ae0
	// line 87
	// line 121
L_0ae0:
	// line 85
	// line 69
	v14 := new(struct{})
	_ = v14
	goto L_0b55
L_0b55:
	// line 70
	// line 86
	// line 87
	// line 88
	// line 70
	goto L_0c38
	// line 86
	// line 87
	// line 88
L_0c38:
	// line 69
	// line 70
	// line 86
	// line 87
	// line 88
	// line 89
	// line 122
	return
	// line 124
	// line 85
	// line 69
	v15 := new(struct{})
	_ = v15
	goto L_0d63
L_0d63:
	// line 70
	// line 86
	// line 87
	// line 88
	// line 70
	goto L_0e44
	// line 86
	// line 87
	// line 88
L_0e44:
	// line 69
	// line 70
	// line 86
	// line 87
	// line 88
	// line 89
	// line 125
	return
	// line 127
	v16 := model.CredentialGeneration(v11, 48, v9)
	_ = v16
	// line 128
	v17 := r.doRequest(arg1, arg2)
	_ = v17
	// line 85
	// line 130
	// line 128
	goto L_0f66
	// line 85
	// line 130
L_0f66:
	// line 132
	// line 135
	// line 138
	// line 136
	// line 137
	goto L_103b
	// line 135
	// line 138
	// line 139
	goto L_103b
	// line 140
	// line 141
	goto L_103b
	// line 142
	// line 143
	goto L_103b
	// line 145
L_103b:
	// line 149
	// line 85
	// line 69
	v18 := new(struct{})
	_ = v18
	// line 149
	// line 152
	// line 69
	goto L_10f6
L_10f6:
	// line 70
	// line 86
	// line 87
	// line 88
	// line 70
	goto L_119a
	// line 86
	// line 87
	// line 88
L_119a:
	// line 69
	// line 152
	// line 70
	// line 86
	// line 87
	// line 88
	// line 89
	goto L_1264
L_1264:
	// line 153
	// line 89
	// line 50
	var recv19 any
	v19 := recv19.Get("Retry-After", 11)
	_ = v19
	// line 154
	v20 := parseRetryAfter(v19, 11)
	_ = v20
	// line 156
	return
	// line 85
	// line 69
	v21 := new(struct{})
	_ = v21
	goto L_137e
L_137e:
	// line 70
	// line 86
	// line 87
	// line 88
	// line 70
	goto L_145f
	// line 86
	// line 87
	// line 88
L_145f:
	// line 69
	// line 70
	// line 86
	// line 87
	// line 88
	// line 89
	// line 133
	return
	// line 130
	// line 158
	// line 111
	v22 := json.Unmarshal(v21, 48, 72, v16)
	_ = v22
	// line 159
	if v22 != nil {
		goto L_1da9
	}
	// line 162
	goto L_15e1
	// line 171
	// line 174
L_15e1:
	// line 162
	// line 85
	// line 69
	v23 := new(struct{})
	_ = v23
	goto L_1650
L_1650:
	// line 70
	// line 86
	// line 87
	// line 88
	// line 70
	goto L_1734
	// line 86
	// line 87
	// line 88
L_1734:
	// line 69
	// line 70
	// line 86
	// line 87
	// line 88
	// line 89
	// line 163
	return
	// line 166
	// line 167
	if v2 != nil {
		goto L_17f9
	}
L_17f9:
	// line 85
	// line 69
	v24 := new(struct{})
	_ = v24
	goto L_185d
L_185d:
	// line 70
	// line 86
	// line 87
	// line 88
	// line 70
	goto L_193e
	// line 86
	// line 87
	// line 88
L_193e:
	// line 69
	// line 70
	// line 86
	// line 87
	// line 88
	// line 89
	// line 168
	return
	// line 166
	// line 170
	v25 := v24.GetTokens(48, v16)
	_ = v25
	// line 171
	// line 87
	// line 171
	goto L_1a80
	goto L_1a29
	// line 87
L_1a29:
	// line 171
	goto L_1a80
	v26 := model.CredentialGeneration(v16)
	_ = v26
	goto L_1a73
	// line 88
L_1a73:
	// line 87
L_1a80:
	// line 171
	if 1 != nil {
		goto L_1bcc
	}
	v27 := strings.TrimSpace(v24, v16)
	_ = v27
	v28 := strings.EqualFold(v27, "off", 3, v16)
	_ = v28
	if v28 != nil {
		goto L_1bcc
	}
	// line 174
	v29 := r.parseUsageResponse(v2, 72)
	_ = v29
	// line 175
	// line 176
	// line 177
	// line 175
	goto L_1b57
	// line 176
	// line 177
	// line 175
	// line 176
	// line 177
L_1b57:
	// line 174
	// line 175
	// line 176
	// line 177
	// line 50
	var recv30 any
	v30 := recv30.Get("Date", 4)
	_ = v30
	// line 130
	goto L_22e0
L_1bcc:
	// line 85
	// line 69
	v31 := new(struct{})
	_ = v31
	goto L_1c34
L_1c34:
	// line 70
	// line 86
	// line 87
	// line 88
	// line 70
	goto L_1d16
	// line 86
	// line 87
	// line 88
L_1d16:
	// line 69
	// line 70
	// line 86
	// line 87
	// line 88
	// line 89
	// line 172
	return
L_1da9:
	// line 85
	// line 69
	v32 := new(struct{})
	_ = v32
	goto L_1e10
L_1e10:
	// line 70
	// line 86
	// line 87
	// line 88
	// line 70
	goto L_1ef4
	// line 86
	// line 87
	// line 88
L_1ef4:
	// line 69
	// line 70
	// line 86
	// line 87
	// line 88
	// line 89
	// line 160
	return
L_1f88:
	// line 85
	// line 69
	v33 := new(struct{})
	_ = v33
	goto L_1fe4
L_1fe4:
	// line 70
	// line 86
	// line 70
	goto L_209e
	// line 86
L_209e:
	// line 69
	// line 70
	// line 86
	// line 87
	// line 88
	// line 89
	// line 95
	return
	// line 85
	// line 69
	v34 := new(struct{})
	_ = v34
	goto L_2176
L_2176:
	// line 70
	// line 86
	// line 70
	goto L_2230
	// line 86
L_2230:
	// line 69
	// line 70
	// line 86
	// line 87
	// line 88
	// line 89
	// line 92
	return
	// line 130
	// line 131
	// line 130
	// line 131
L_22e0:
	// line 130
	// line 131
	v35 := time.Parse(v30, 48)
	_ = v35
	// line 132
	goto L_231d
	// line 178
L_231d:
	// line 179
	// line 180
	// line 181
	// line 182
	// line 181
	// line 182
	// line 181
	// line 182
	// line 183
	return
	// line 185
	return
	// line 80
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.parseRetryAfter
// Source: internal/engines/codex/telemetry/client.go:188 (VA: 0x1409f1ec0, Size: 352 bytes)
func parseRetryAfter(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 188
	// line 189
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strconv.ParseInt(v1, 10, 64, arg4, arg5)
	_ = v2
	if v2 >= nil {
		goto L_0067
	}
	// line 130
	goto L_00b9
L_0067:
	// line 191
	// line 194
	v3 := arg2.Add(arg3, arg4, arg5)
	_ = v3
	// line 191
	return
L_0099:
	// line 130
L_00b9:
	// line 131
	v4 := time.Parse(arg0, arg1, v3)
	_ = v4
	// line 132
	if arg1 != nil {
		goto L_0099
	}
	goto L_00f6
	// line 196
L_00f6:
	// line 199
	return
	// line 197
	return
	// line 188
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*quotaClient).doRequest
// Source: internal/engines/codex/telemetry/client.go:202 (VA: 0x1409f2020, Size: 2400 bytes)
func (r *quotaClient) doRequest(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 202
	// line 204
	// line 202
	// line 203
	v1 := http.NewRequestWithContext(arg1, arg2, "GET", 3, r.endpoint)
	_ = v1
	// line 204
	// line 203
	// line 207
	s2 := "Bearer " + 7 + arg3 + arg4
	_ = s2
	// line 40
	// line 22
	v3 := textproto.CanonicalMIMEHeaderKey("Authorization", 13, 7, arg3, arg4)
	_ = v3
	goto L_0160
L_0160:
	goto L_01c6
L_01c6:
	// line 208
	// line 40
	// line 22
	v4 := textproto.CanonicalMIMEHeaderKey("ChatGPT-Account-Id", 18, arg4)
	_ = v4
	goto L_0241
L_0241:
	goto L_02a7
L_02a7:
	// line 209
	// line 40
	// line 22
	v5 := textproto.CanonicalMIMEHeaderKey("User-Agent", 10, arg4)
	_ = v5
	goto L_0368
L_0368:
	// line 210
	// line 40
	// line 22
	v6 := textproto.CanonicalMIMEHeaderKey("Accept", 6, arg4)
	_ = v6
	goto L_0429
L_0429:
	// line 211
	// line 604
	v7 := r.httpClient.do(v1, r, arg4)
	_ = v7
	// line 212
	// line 604
	// line 215
	// line 216
	// line 220
	goto L_0894
	// line 217
	// line 26
	v8 := fmt.errorf("quota HTTP %d", 13, 1)
	_ = v8
	if v8 != nil {
		goto L_0558
	}
	// line 31
	// line 65
	// line 217
L_0558:
	return
	// line 65
	// line 213
	return
	// line 65
	// line 205
	return
L_06f4:
	// line 220
	// line 461
	goto L_0740
L_0740:
	// line 220
	v9 := io.ReadAll(24)
	_ = v9
	// line 221
	if 0 != nil {
		goto L_0772
	}
L_0772:
	// line 65
	// line 222
	return
	// line 224
	return
L_0894:
	// line 220
	goto L_06f4
	goto L_06f4
	return
	// line 202
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*quotaClient).doRequest.deferwrap1
// Source: internal/engines/codex/telemetry/client.go:215 (VA: 0x1409fece0, Size: 64 bytes)
func _quotaClient_doRequest_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 215
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*quotaClient).parseUsageResponse
// Source: internal/engines/codex/telemetry/client.go:229 (VA: 0x1409f2980, Size: 1504 bytes)
func (r *quotaClient) parseUsageResponse(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 229
	// line 232
	// line 230
	// line 231
	v1 := new(struct{})
	_ = v1
	goto L_00b5
L_00b5:
	goto L_013c
L_013c:
	// line 232
	if arg3 == nil {
		goto L_0237
	}
	// line 231
	// line 235
	// line 236
	// line 235
	// line 236
	// line 238
	v2 := time.Parse("2006-01-02T15:04:05.999999999Z07:00", 35, arg1, arg2)
	_ = v2
	// line 239
	// line 243
	goto L_0247
	// line 240
	return
L_0237:
	// line 233
	return
L_0241:
	// line 243
L_0247:
	if 0 >= 2 {
		goto L_0465
	}
	// line 244
	// line 243
	// line 248
	// line 249
	if 0 >= nil {
		goto L_0340
	}
	// line 243
	// line 249
	if v1 != nil {
		goto L_02e6
	}
	goto L_0340
L_02e6:
	// line 254
	// line 243
	// line 249
L_0340:
	goto L_0241
	// line 250
	// line 251
	if 0 >= nil {
		goto L_0420
	}
	// line 243
	// line 251
	// line 243
	// line 251
	if 0 != nil {
		goto L_03c8
	}
	if 0 != nil {
		goto L_03c8
	}
	goto L_0420
L_03c8:
	// line 254
	// line 243
	// line 251
L_0420:
	// line 243
	// line 251
	goto L_0241
	// line 247
	goto L_0241
	// line 243
	// line 245
	goto L_0241
L_0465:
	// line 254
	v3 := normalizeUsageWindow(4, arg1, arg2)
	_ = v3
	// line 255
	v4 := normalizeUsageWindow(arg1, arg2)
	_ = v4
	// line 256
	// line 255
	// line 256
	goto L_0561
L_0561:
	// line 257
	goto L_0580
L_0580:
	// line 258
	return
	// line 229
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.normalizeUsageWindow
// Source: internal/engines/codex/telemetry/client.go:260 (VA: 0x1409f2f60, Size: 544 bytes)
func normalizeUsageWindow(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 260
	// line 261
	if arg1 != 1 {
		goto L_01ae
	}
	// line 265
	// line 39
	// line 266
	// line 35
	// line 14
	// line 41
	// line 52
	// line 56
	// line 266
	// line 267
	return
	// line 261
	// line 269
	// line 78
	v1 := math.archMin(4607182418800017408, arg3, arg4, arg5)
	_ = v1
	// line 42
	v2 := math.archMax(v1, arg3, arg4, arg5)
	_ = v2
	// line 271
	// line 42
	// line 271
	if 253402300798 < arg4 {
		goto L_0159
	}
	// line 1364
	// line 1665
	// line 272
	// line 1369
	// line 222
	// line 272
	goto L_01a8
L_0159:
	// line 273
	goto L_01a8
	// line 42
	// line 274
	v3 := arg3.Add(arg4, arg5, 62135596800, 253402300798)
	_ = v3
	// line 276
	// line 274
	goto L_01a8
L_01a8:
	// line 276
	return
L_01ae:
	// line 262
	return
	// line 260
	goto L_0000
	return
}
