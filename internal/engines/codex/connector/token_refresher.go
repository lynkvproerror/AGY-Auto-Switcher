// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/connector/token_refresher.go).
package connector

import (
	"as-auto-switcher/internal/engines/codex/model"
	"bytes"
	json "encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"
)

// openAITokenRefresher size=48 bytes
type openAITokenRefresher struct {
	endpoint   string           // +0x0
	httpClient *http.Client     // +0x10
	clientID   string           // +0x18
	nowFunc    func() time.Time // +0x28
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.NewTokenRefresherWithOptions
// Source: internal/engines/codex/connector/token_refresher.go:64 (VA: 0x14063b6c0, Size: 416 bytes)
func NewTokenRefresherWithOptions(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 64
	// line 71
	// line 70
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 71
	// line 74
	// line 71
	if arg2 != nil {
		goto L_0085
	}
	// line 75
	// line 77
L_0085:
	v2 := strings.TrimSpace(arg3, arg4, 48, arg5)
	_ = v2
	// line 84
	// line 85
	// line 78
	// line 81
	// line 84
	// line 85
	// line 86
	// line 85
	goto L_012c
	// line 86
	// line 87
	// line 88
L_012c:
	// line 85
	// line 86
	// line 87
	// line 88
	// line 84
	// line 78
	return
	// line 64
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*openAITokenRefresher).ShouldPurge
// Source: internal/engines/codex/connector/token_refresher.go:93 (VA: 0x14063b860, Size: 928 bytes)
// Recovered signature: func(jsontext.Value, time.Time) (bool, error)
func (r *openAITokenRefresher) ShouldPurge(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 93
	// line 94
	v1 := bytes.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 98
	v2 := new(struct{})
	_ = v2
	// line 111
	v3 := json.Unmarshal(arg1, arg2, arg3, v2, arg5)
	_ = v3
	// line 99
	if v3 == nil {
		goto L_013e
	}
	// line 100
	if v3 == nil {
		goto L_00d1
	}
L_00d1:
	// line 26
	v4 := fmt.errorf("unmarshal auth data: %w", 23, arg3, 1, arg5)
	_ = v4
	if v4 != nil {
		goto L_0130
	}
	// line 31
	// line 65
	// line 100
L_0130:
	return
L_013e:
	// line 103
	v5 := strings.TrimSpace(v2, 1, arg5)
	_ = v5
	// line 108
	v6 := strings.TrimSpace(v2, 1, arg5)
	_ = v6
	// line 109
	v7 := model.ParseJWTClaims(v2, 1, arg5)
	_ = v7
	// line 110
	if v7 == nil {
		goto L_01ef
	}
	// line 1364
	// line 111
	// line 1665
	// line 112
	v8 := arg4.Sub(arg5, arg6)
	_ = v8
	// line 114
	if v8 > 300000000000 {
		goto L_01e3
	}
	// line 115
	return
L_01e3:
	// line 117
	return
L_01ef:
	// line 122
	v9 := strings.TrimSpace(v2, arg4, arg5, arg6)
	_ = v9
	// line 123
	v10 := time.Parse("2006-01-02T15:04:05Z07:00", 25, arg5, arg6)
	_ = v10
	// line 124
	// line 133
	v11 := strings.TrimSpace(v2, arg5, arg6)
	_ = v11
	v12 := strings.TrimSpace(v2, arg5, arg6)
	_ = v12
	// line 137
	return
	// line 134
	return
	// line 125
	v13 := arg4.Sub(arg5, arg6, 1)
	_ = v13
	if v13 < 3300000000000 {
		goto L_02b4
	}
	// line 126
	return
L_02b4:
	// line 128
	return
	// line 65
	// line 104
	return
	// line 65
	// line 95
	return
	// line 93
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*openAITokenRefresher).RefreshToken
// Source: internal/engines/codex/connector/token_refresher.go:150 (VA: 0x14063bc00, Size: 6304 bytes)
// Recovered signature: func(context.Context, jsontext.Value) (jsontext.Value, error)
func (r *openAITokenRefresher) RefreshToken(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 150
	// line 151
	// line 150
	// line 151
	v1 := bytes.TrimSpace(arg3, arg4, arg5)
	_ = v1
	// line 156
	// line 111
	v2 := json.Unmarshal(arg3, arg4, arg5, 8)
	_ = v2
	// line 157
	if v2 == nil {
		goto L_01d7
	}
	// line 158
	if v2 == nil {
		goto L_011d
	}
L_011d:
	// line 26
	v3 := fmt.errorf("unmarshal auth data to map: %w", 30, arg5, 1)
	_ = v3
	if v3 != nil {
		goto L_0185
	}
	// line 31
	// line 65
	// line 158
L_0185:
	return
L_01d7:
	// line 161
	goto L_020e
L_020e:
	// line 162
	if 0 != nil {
		goto L_02f3
	}
	// line 163
	// line 26
	v4 := fmt.errorf("%w: missing tokens object in auth data", 38, "tokens", 1)
	_ = v4
	if v4 != nil {
		goto L_02a1
	}
	// line 31
	// line 65
	// line 163
L_02a1:
	return
L_02f3:
	// line 161
	// line 166
	goto L_032c
L_032c:
	// line 167
	v5 := strings.TrimSpace(13, 16)
	_ = v5
	// line 168
	// line 169
	// line 26
	v6 := fmt.errorf("%w: missing refresh_token in auth data", 38, 1)
	_ = v6
	if v6 != nil {
		goto L_03c2
	}
	// line 31
	// line 65
	// line 169
L_03c2:
	return
	// line 167
	// line 173
	// line 174
	goto L_0475
L_0475:
	// line 181
	// line 174
	goto L_050b
	// line 175
	goto L_04c0
L_04c0:
	goto L_050b
	v7 := strings.TrimSpace(r.clientID, 9)
	_ = v7
	goto L_050b
	// line 176
	v8 := strings.TrimSpace(r.clientID, 9)
	_ = v8
L_050b:
	// line 181
	// line 182
	// line 909
	goto L_0619
L_0619:
	// line 183
	// line 909
	goto L_065f
L_065f:
	goto L_06c4
L_06c4:
	// line 184
	// line 909
	goto L_070a
L_070a:
	goto L_0774
L_0774:
	// line 186
	var recv9 any
	v9 := recv9.Encode(13, 16)
	_ = v9
	// line 156
	goto L_07d4
L_07d4:
	// line 186
	v10 := http.NewRequestWithContext(arg1, arg2, "POST", 4, r.endpoint)
	_ = v10
	// line 187
	// line 188
	// line 26
	v11 := fmt.errorf("create refresh request: %w", 26, "POST", 1)
	_ = v11
	if v11 != nil {
		goto L_08a5
	}
	// line 31
	// line 65
	// line 188
L_08a5:
	return
	// line 186
	// line 190
	// line 40
	// line 22
	v12 := textproto.CanonicalMIMEHeaderKey("Content-Type", 12, 16)
	_ = v12
	goto L_09bf
L_09bf:
	// line 193
	// line 604
	v13 := r.httpClient.do(r, 16)
	_ = v13
	// line 194
	// line 604
	// line 197
	// line 199
	goto L_17df
	// line 195
	// line 194
	// line 195
	goto L_0a88
	// line 194
L_0a88:
	// line 195
	// line 26
	v14 := fmt.errorf("%w: %v", 6, 2)
	_ = v14
	if v14 != nil {
		goto L_0b09
	}
	// line 31
	// line 65
	// line 195
L_0b09:
	return
	// line 65
	// line 152
	return
L_0bde:
	// line 199
	// line 461
	goto L_0c2a
L_0c2a:
	// line 199
	v15 := io.ReadAll(24, 16)
	_ = v15
	// line 200
	if 0 == nil {
		goto L_0d61
	}
	// line 201
	// line 200
	// line 201
	goto L_0c77
	// line 200
L_0c77:
	// line 201
	if 0 == nil {
		goto L_0c94
	}
L_0c94:
	// line 26
	v16 := fmt.errorf("%w: read response body: %v", 26, 2)
	_ = v16
	if v16 != nil {
		goto L_0cf8
	}
	// line 31
	// line 65
	// line 201
L_0cf8:
	return
L_0d61:
	// line 205
	// line 235
	// line 237
	v17 := strings.TrimSpace()
	_ = v17
	// line 26
	v18 := fmt.errorf("%w: openai token refresh failed (HTTP %d): %s", 45, 3)
	_ = v18
	if v18 != nil {
		goto L_0ea2
	}
	// line 31
	// line 65
	// line 237
L_0ea2:
	return
	// line 239
	if 16 == 429 {
		goto L_0f2d
	}
	if 16 < 500 {
		goto L_10a1
	}
L_0f2d:
	// line 241
	v19 := strings.TrimSpace(16)
	_ = v19
	// line 26
	v20 := fmt.errorf("%w: openai server error (HTTP %d): %s", 37, 3)
	_ = v20
	if v20 != nil {
		goto L_1038
	}
	// line 31
	// line 65
	// line 241
L_1038:
	return
L_10a1:
	// line 244
	v21 := strings.TrimSpace(16)
	_ = v21
	// line 26
	v22 := fmt.errorf("%w: unexpected HTTP status %d: %s", 33, 3)
	_ = v22
	if v22 != nil {
		goto L_11a9
	}
	// line 31
	// line 65
	// line 244
L_11a9:
	return
	// line 199
	// line 206
	// line 111
	v23 := json.Unmarshal(72)
	_ = v23
	// line 207
	if v23 == nil {
		goto L_1381
	}
	// line 208
	if v23 == nil {
		goto L_12ab
	}
L_12ab:
	// line 26
	v24 := fmt.errorf("decode token response JSON: %w", 30, 1)
	_ = v24
	if v24 != nil {
		goto L_1318
	}
	// line 31
	// line 65
	// line 208
L_1318:
	return
L_1381:
	// line 211
	v25 := strings.TrimSpace(72, 16)
	_ = v25
	// line 216
	goto L_1414
L_1414:
	// line 217
	v26 := strings.TrimSpace(72, 12, 16)
	_ = v26
	// line 218
	goto L_14a4
L_14a4:
	// line 222
	v27 := strings.TrimSpace(72, 8, 16)
	_ = v27
	// line 223
	goto L_153a
L_153a:
	// line 227
	goto L_159a
L_159a:
	// line 230
	// line 231
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 231
	var recv28 any
	v28 := recv28.Format("2006-01-02T15:04:05Z07:00", 25, 59453308800)
	_ = v28
	goto L_1694
L_1694:
	// line 233
	// line 186
	v29 := json.Marshal("last_refresh", 1, v28)
	_ = v29
	// line 233
	return
	// line 65
	// line 212
	return
L_17df:
	// line 199
	goto L_0bde
	goto L_0bde
	return
	// line 150
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.(*openAITokenRefresher).RefreshToken.deferwrap1
// Source: internal/engines/codex/connector/token_refresher.go:197 (VA: 0x14063dd40, Size: 64 bytes)
func _openAITokenRefresher_RefreshToken_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 197
	return
	goto L_0000
	return
}
