// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/connector/oauth_refresher.go).
package connector

import (
	"as-auto-switcher/internal/engines/antigravity/model"
	"context"
	json "encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"
)

// GoogleOAuthRefresher size=56 bytes
type GoogleOAuthRefresher struct {
	clientID     string       // +0x0
	clientSecret string       // +0x10
	tokenURL     string       // +0x20
	httpClient   *http.Client // +0x30
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*GoogleOAuthRefresher).RefreshToken
// Source: internal/engines/antigravity/connector/oauth_refresher.go:110 (VA: 0x1403a90e0, Size: 4192 bytes)
// Recovered signature: func(context.Context, string) (*TokenRefreshResult, error)
func (r *GoogleOAuthRefresher) RefreshToken(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 110
	// line 112
	// line 111
	v1 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v1
	// line 112
	// line 111
	// line 116
	// line 117
	// line 909
	goto L_0132
L_0132:
	goto L_0199
L_0199:
	// line 118
	// line 909
	goto L_01fc
L_01fc:
	goto L_0263
L_0263:
	// line 119
	// line 909
	goto L_02a9
L_02a9:
	goto L_030e
L_030e:
	// line 120
	// line 909
	goto L_039f
L_039f:
	// line 121
	var recv2 any
	v2 := recv2.Encode(10, 16, arg5)
	_ = v2
	// line 124
	goto L_0400
	// line 113
	return
L_03dd:
	// line 156
	// line 124
L_0400:
	if 1 >= 2 {
		goto L_0b3c
	}
	// line 156
	goto L_0454
L_0454:
	// line 125
	v3 := http.NewRequestWithContext(arg1, arg2, "POST", 4, r.tokenURL)
	_ = v3
	// line 126
	// line 125
	// line 129
	// line 40
	// line 22
	v4 := textproto.CanonicalMIMEHeaderKey("Content-Type", 12, 4, r.tokenURL)
	_ = v4
	goto L_0574
L_0574:
	// line 130
	// line 40
	// line 22
	v5 := textproto.CanonicalMIMEHeaderKey("Accept", 6, r.tokenURL)
	_ = v5
	goto L_063f
L_063f:
	// line 131
	// line 40
	// line 22
	v6 := textproto.CanonicalMIMEHeaderKey("User-Agent", 10, r.tokenURL)
	_ = v6
	goto L_0706
L_0706:
	// line 133
	// line 604
	v7 := r.httpClient.do(v3, r, r.tokenURL)
	_ = v7
	// line 134
	// line 604
	// line 138
	goto L_0fc9
L_075b:
	v8 := io.ReadAll()
	_ = v8
	// line 139
	// line 140
	// line 144
	// line 145
	// line 146
	// line 1264
	v9 := strings.Index(v8, "invalid_grant", 13)
	_ = v9
	// line 63
	// line 147
	if v9 < nil {
		goto L_0b74
	}
	// line 148
	// line 26
	v10 := fmt.errorf("%w: %w: server returned status %d: %s", 37, 4)
	_ = v10
	if v10 != nil {
		goto L_0921
	}
	// line 31
	// line 65
	// line 148
L_0921:
	// line 149
	if 1 != nil {
		goto L_0c61
	}
	// line 148
	// line 151
	// line 170
	v11 := time.NewTimer(500000000, 16, 4)
	_ = v11
	// line 150
	// line 151
	// line 153
	// line 150
	// line 153
	if v11 == nil {
		goto L_03dd
	}
	goto L_0b4d
	// line 135
	// line 134
	// line 135
	goto L_09f1
	// line 134
L_09f1:
	// line 135
	// line 26
	v12 := fmt.errorf("%w: http request failed: %v", 27, arg2, 2)
	_ = v12
	if v12 != nil {
		goto L_0a71
	}
	// line 31
	// line 65
	// line 135
L_0a71:
	return
	// line 127
	// line 126
	// line 127
	goto L_0aab
	// line 126
L_0aab:
	// line 127
	if 16 == nil {
		goto L_0ac8
	}
L_0ac8:
	// line 26
	v13 := fmt.errorf("%w: failed to create request: %v", 32, arg2, 2)
	_ = v13
	if v13 != nil {
		goto L_0b2b
	}
	// line 31
	// line 65
	// line 127
L_0b2b:
	return
L_0b3c:
	// line 180
	return
L_0b4d:
	// line 152
	return
L_0b74:
	// line 158
	// line 26
	v14 := fmt.errorf("%w: server returned status %d: %s", 33, 3)
	_ = v14
	if v14 != nil {
		goto L_0c61
	}
	// line 31
	// line 65
	// line 158
L_0c61:
	// line 160
	return
	// line 163
	v15 := new(struct{})
	_ = v15
	// line 111
	v16 := json.Unmarshal(v8, v15)
	_ = v16
	// line 164
	if v16 == nil {
		goto L_0da1
	}
	// line 165
	// line 164
	// line 165
	goto L_0d12
	// line 164
L_0d12:
	// line 165
	if v16 == nil {
		goto L_0d2f
	}
L_0d2f:
	// line 26
	v17 := fmt.errorf("%w: failed to parse json response: %v", 37, 2)
	_ = v17
	if v17 != nil {
		goto L_0d8f
	}
	// line 31
	// line 65
	// line 165
L_0d8f:
	return
L_0da1:
	// line 168
	// line 169
	// line 26
	v18 := fmt.errorf("%w: response missing access_token: %s", 37, 2)
	_ = v18
	if v18 != nil {
		goto L_0e81
	}
	// line 31
	// line 65
	// line 169
L_0e81:
	return
	// line 172
	// line 173
	// line 175
	v19 := time.Now(16, 2)
	_ = v19
	v20 := v19.Add(16, 2)
	_ = v20
	// line 177
	return
	// line 141
	// line 140
	// line 141
	goto L_0f2a
	// line 140
L_0f2a:
	// line 141
	if 0 == nil {
		goto L_0f49
	}
	goto L_0f4c
L_0f49:
L_0f4c:
	// line 26
	v21 := fmt.errorf("%w: failed to read response body: %v", 36, v15, 2)
	_ = v21
	if v21 != nil {
		goto L_0fb8
	}
	// line 31
	// line 65
	// line 141
L_0fb8:
	return
L_0fc9:
	// line 138
	goto L_075b
	goto L_075b
	// line 110
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.EnsureFreshToken
// Source: internal/engines/antigravity/connector/oauth_refresher.go:186 (VA: 0x1403aa140, Size: 1056 bytes)
func EnsureFreshToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 186
	// line 191
	if arg4 == nil {
		goto L_03bd
	}
	// line 194
	v1 := time.Now(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := arg4.NeedsRefresh(v1, arg2, arg5)
	_ = v2
	if v2 == nil {
		goto L_03ac
	}
	// line 197
	if arg2 == nil {
		goto L_0085
	}
	// line 200
	// line 197
	goto L_0125
L_0085:
	// line 198
	// line 72
	// line 73
	// line 76
	// line 77
	// line 78
	// line 79
	// line 80
	goto L_011a
L_011a:
L_0125:
	// line 200
	// line 201
	if arg0 != nil {
		goto L_039c
	}
	// line 200
	// line 205
	v3 := new(struct{})
	_ = v3
	// line 206
	// line 207
	v4 := new(bool)
	_ = v4
	// line 208
	goto L_026c
L_026c:
	// line 256
	// line 210
	// line 256
	if v3 == nil {
		goto L_038d
	}
	// line 210
	// line 259
	// line 210
	// line 260
	// line 210
	// line 260
	// line 267
	// line 260
	// line 262
	// line 263
	// line 210
	// line 263
	// line 267
	// line 263
	// line 265
	// line 266
	// line 210
	// line 266
	// line 267
	// line 266
	// line 267
	// line 268
	// line 269
	// line 271
L_038d:
	// line 211
	return
L_039c:
	// line 202
	return
L_03ac:
	// line 195
	return
L_03bd:
	// line 192
	return
	// line 186
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.fetchGoogleUserInfoEmailFromURL
// Source: internal/engines/antigravity/connector/oauth_refresher.go:220 (VA: 0x1403aa560, Size: 3168 bytes)
func fetchGoogleUserInfoEmailFromURL(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 220
	// line 222
	// line 220
	// line 221
	v1 := strings.TrimSpace(arg5, arg6, arg2, arg3, arg4)
	_ = v1
	// line 222
	// line 221
	// line 225
	// line 228
	v2 := context.WithTimeout(arg0, arg1, 5000000000, arg3, arg4, arg5)
	_ = v2
	// line 229
	// line 231
	// line 225
	if arg2 != nil {
		goto L_011c
	}
	// line 232
	// line 234
L_011c:
	v3 := strings.TrimSpace(arg3, arg4, 1, arg5)
	_ = v3
	// line 238
	v4 := http.NewRequestWithContext(v2, "GET", 3, arg3, arg4)
	_ = v4
	// line 239
	// line 234
	// line 240
	// line 26
	v5 := fmt.errorf("failed creating userinfo request: %w", 36, "GET", 1, arg4)
	_ = v5
	if v5 != nil {
		goto L_0205
	}
	// line 31
	// line 65
	// line 240
L_0205:
	return
	// line 238
	// line 242
	s6 := "Bearer " + 7 + v1 + arg4
	_ = s6
	// line 40
	// line 22
	v7 := textproto.CanonicalMIMEHeaderKey("Authorization", 13, 7, v1, arg4)
	_ = v7
	goto L_02fe
L_02fe:
	goto L_0367
L_0367:
	// line 243
	// line 40
	// line 22
	v8 := textproto.CanonicalMIMEHeaderKey("Accept", 6, arg4)
	_ = v8
	goto L_042e
L_042e:
	// line 244
	// line 40
	// line 22
	v9 := textproto.CanonicalMIMEHeaderKey("User-Agent", 10, arg4)
	_ = v9
	goto L_04f5
L_04f5:
	// line 246
	// line 604
	var recv10 any
	v10 := recv10.do(48, arg4)
	_ = v10
	// line 247
	// line 604
	// line 250
	goto L_0b7f
	// line 248
	// line 26
	v11 := fmt.errorf("userinfo request failed: %w", 27, 1, arg4)
	_ = v11
	if v11 != nil {
		goto L_05c1
	}
	// line 31
	// line 65
	// line 248
L_05c1:
	return
	// line 65
	// line 223
	return
L_0684:
	// line 250
	v12 := io.ReadAll(5000000000, 16, 1, arg4)
	_ = v12
	// line 251
	// line 252
	if 16 == nil {
		goto L_07ac
	}
	// line 253
	if 16 == nil {
		goto L_06e2
	}
	goto L_06e5
L_06e2:
L_06e5:
	// line 26
	v13 := fmt.errorf("failed reading userinfo response: %w", 36, 16, 1, arg4)
	_ = v13
	if v13 != nil {
		goto L_0758
	}
	// line 31
	// line 65
	// line 253
L_0758:
	return
L_07ac:
	// line 255
	// line 256
	v14 := strings.TrimSpace(v12, 16, 1, arg4)
	_ = v14
	// line 26
	v15 := fmt.errorf("userinfo returned status %d: %s", 31, 2, arg4)
	_ = v15
	if v15 != nil {
		goto L_08ac
	}
	// line 31
	// line 65
	// line 256
L_08ac:
	return
	// line 259
	// line 111
	v16 := json.Unmarshal(v12, 5000000000, 16, arg4)
	_ = v16
	// line 262
	if v16 == nil {
		goto L_0a43
	}
	// line 263
	if v16 == nil {
		goto L_0987
	}
L_0987:
	// line 26
	v17 := fmt.errorf("failed parsing userinfo response: %w", 36, 5000000000, 1, arg4)
	_ = v17
	if v17 != nil {
		goto L_09ef
	}
	// line 31
	// line 65
	// line 263
L_09ef:
	return
L_0a43:
	// line 265
	v18 := strings.TrimSpace(16, 1, arg4)
	_ = v18
	v19 := strings.ToLower(v18, 16, 1, arg4)
	_ = v19
	// line 266
	goto L_0aa0
	// line 265
	// line 63
	// line 1264
	v20 := strings.Index(v19, "@", 1, arg4)
	_ = v20
	// line 266
	// line 269
L_0aa0:
	// line 266
	if 1 == nil {
		goto L_0b2b
	}
	// line 65
	// line 267
	return
L_0b2b:
	// line 269
	return
L_0b7f:
	// line 250
	goto L_0684
	goto L_0684
	return
	// line 220
	goto L_0000
	return
}
