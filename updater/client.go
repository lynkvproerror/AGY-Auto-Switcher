// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/updater/client.go).
package updater

import (
	"context"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// idleWatchdogReader size=32 bytes
type idleWatchdogReader struct {
	r           io.Reader     // +0x0
	idleTimeout time.Duration // +0x10
	timer       *time.Timer   // +0x18
}

// Client size=176 bytes
type Client struct {
	httpClient          *http.Client  // +0x0
	currentVersion      string        // +0x8
	apiTimeout          time.Duration // +0x18
	downloadTimeout     time.Duration // +0x20
	downloadIdleTimeout time.Duration // +0x28
	cacheMu             sync.Mutex    // +0x30
	cachedURL           string        // +0x38
	cachedETag          string        // +0x48
	cachedRelease       GitHubRelease // +0x58
	hasCachedRel        bool          // +0xa8
}

// Symbol: as-auto-switcher/updater.NewClientWithConfig
// Source: updater/client.go:79 (VA: 0x140a56b20, Size: 1088 bytes)
func NewClientWithConfig(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 79
	// line 81
	if arg0 == 0 {
		goto L_0125
	}
	// line 101
	// line 134
	// line 102
	// line 134
	goto L_0115
	// line 102
	// line 134
	// line 102
L_0115:
	// line 134
	// line 102
	// line 103
	goto L_02e3
L_0125:
	// line 82
	v1 := new(struct{})
	_ = v1
	// line 83
	// line 87
	// line 84
	v2 := new(struct{})
	_ = v2
	// line 85
	// line 86
	// line 84
	goto L_01ce
L_01ce:
	// line 88
	// line 89
	// line 90
	v3 := new(struct{})
	_ = v3
	goto L_0224
L_0224:
	// line 91
	// line 92
	// line 93
	// line 134
	// line 95
	// line 96
	// line 98
	// line 96
	goto L_02d0
	// line 98
L_02d0:
	// line 96
	// line 97
	// line 98
	// line 106
L_02e3:
	v4 := strings.TrimSpace(arg1, arg2, 48, 90000000000, arg5)
	_ = v4
	// line 111
	// line 115
	// line 119
	// line 124
	v5 := new(struct{})
	_ = v5
	// line 107
	// line 111
	// line 112
	// line 115
	// line 116
	// line 119
	// line 120
	// line 124
	// line 125
	goto L_03be
	// line 126
L_03be:
	// line 125
	// line 126
	// line 127
	// line 128
	// line 129
	// line 107
	return
	// line 79
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.safeRedirectPolicy.func1
// Source: updater/client.go:134 (VA: 0x140a6bce0, Size: 320 bytes)
func _safeRedirectPolicy_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 134
	// line 135
	if arg2 >= 10 {
		goto L_00eb
	}
	// line 138
	if arg0 == nil {
		goto L_009e
	}
	// line 135
	// line 134
	// line 135
	// line 141
	v1 := arg1.String(arg2, arg3, arg4)
	_ = v1
	v2 := validateEndpointURL(v1, arg2, arg3, arg4)
	_ = v2
	if v2 != nil {
		goto L_0098
	}
	// line 144
	// line 145
	return
	// line 147
	return
L_0098:
	// line 142
	return
L_009e:
	// line 139
	v3 := fmt.Errorf("%w: nil redirect URL", 20, arg2, 1)
	_ = v3
	return
L_00eb:
	// line 136
	v4 := errors.New("stopped after 10 redirects", 26, arg2, 1)
	_ = v4
	return
	// line 134
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.withBoundedTimeout
// Source: updater/client.go:151 (VA: 0x140a56f60, Size: 96 bytes)
func withBoundedTimeout(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 151
	// line 152
	if arg2 > nil {
		goto L_002a
	}
	// line 153
	return
L_002a:
	// line 155
	v1 := context.WithTimeout(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	// line 151
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.withBoundedTimeout.func1
// Source: updater/client.go:153 (VA: 0x140a6ca80, Size: 32 bytes)
func _withBoundedTimeout_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 153
	return
}

// Symbol: as-auto-switcher/updater.parseRetryAfter
// Source: updater/client.go:158 (VA: 0x140a56fc0, Size: 832 bytes)
func parseRetryAfter(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 158
	// line 159
	if arg0 == nil {
		goto L_00dc
	}
	// line 162
	// line 50
	var recv1 any
	v1 := recv1.Get("Retry-After", 11, arg3, arg4, arg5)
	_ = v1
	// line 162
	v2 := strings.TrimSpace(v1, 11, arg3, arg4, arg5)
	_ = v2
	// line 163
	v3 := strconv.ParseInt(v2, 10, 64, arg4, arg5)
	_ = v3
	// line 130
	goto L_0248
	// line 164
	if 0 < nil {
		goto L_00e7
	}
	// line 166
	if 0 <= 9223372036 {
		goto L_00cc
	}
	// line 167
	return
L_00cc:
	// line 169
	return
L_00dc:
	// line 160
	return
L_00e7:
	// line 178
	// line 179
	// line 50
	var recv4 any
	v4 := recv4.Get("X-RateLimit-Remaining", 21, 64, arg5)
	_ = v4
	// line 179
	v5 := strings.TrimSpace(v4, 21, 64, arg5)
	_ = v5
	goto L_0135
L_0135:
	// line 180
	// line 179
	goto L_0144
L_0144:
	if 0 == nil {
		goto L_01eb
	}
	// line 180
	// line 50
	var recv6 any
	v6 := recv6.Get("X-RateLimit-Reset", 17, 64, arg5)
	_ = v6
	// line 180
	v7 := strings.TrimSpace(v6, 17, 64, arg5)
	_ = v7
	// line 181
	v8 := strconv.ParseInt(v7, 10, 64, arg5)
	_ = v8
	if v8 <= nil {
		goto L_01eb
	}
	// line 1364
	// line 1665
	// line 182
	// line 1369
	// line 221
	// line 222
	// line 182
	// line 183
	var recv9 any
	v9 := recv9.After(62135596800, arg1, arg2, arg3)
	_ = v9
	// line 227
	if v9 != nil {
		goto L_01f6
	}
L_01eb:
	// line 189
	return
L_01f6:
	// line 184
	var recv10 any
	v10 := recv10.Sub(62135596800, arg1, arg2, arg3)
	_ = v10
	return
	// line 130
L_0248:
	// line 131
	v11 := time.Parse(v2, arg3)
	_ = v11
	// line 132
	goto L_0286
	// line 171
L_0286:
	// line 172
	v12 := v2.After(v11, arg1, arg2, arg3)
	_ = v12
	if v12 == nil {
		goto L_02e8
	}
	// line 173
	v13 := v2.Sub(v11, arg1, arg2, arg3)
	_ = v13
	return
L_02e8:
	// line 175
	return
	// line 158
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Client).InvalidateReleaseCache
// Source: updater/client.go:202 (VA: 0x140a57300, Size: 256 bytes)
// Recovered signature: func()
func (r *Client) InvalidateReleaseCache(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 202
	// line 63
	// line 46
	// line 63
	// line 203
	// line 63
	// line 70
	// line 198
	// line 204
	// line 206
	// line 204
	// line 206
	// line 204
	// line 205
	// line 204
	// line 205
	// line 206
	// line 198
	// line 204
	// line 206
	// line 204
	r.cachedURL = 0
	// line 205
	// line 206
	// line 207
	r.hasCachedRel = 0
	// line 208
	// line 65
	// line 194
	// line 195
	// line 198
	// line 209
	return
	// line 202
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.validateEndpointURL
// Source: updater/client.go:215 (VA: 0x140a57400, Size: 576 bytes)
func validateEndpointURL(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 215
	// line 217
	// line 216
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := url.Parse(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 217
	// line 218
	// line 217
	// line 218
	goto L_005b
	// line 217
L_005b:
	// line 218
	// line 26
	v3 := fmt.errorf("%w: %v", 6, 2)
	_ = v3
	if v3 != nil {
		goto L_00cf
	}
	// line 31
	// line 65
	// line 218
L_00cf:
	return
	// line 216
	// line 220
	v4 := strings.ToLower(2)
	_ = v4
	// line 221
	// line 222
	return
	// line 1194
	// line 221
	goto L_0127
	// line 1194
	// line 221
	goto L_0127
	// line 1194
L_0127:
	// line 224
	if 0 != 4 {
		goto L_0158
	}
	// line 1194
	v5 := url.splitHostPort(16, 2)
	_ = v5
	// line 224
	v6 := isLoopbackHost(v5, 16, 2)
	_ = v6
	if v6 == nil {
		goto L_0158
	}
	// line 226
	return
L_0158:
	// line 228
	// line 26
	v7 := fmt.errorf("%w: %q", 6, 2)
	_ = v7
	if v7 != nil {
		goto L_0202
	}
	// line 31
	// line 65
	// line 228
L_0202:
	return
	// line 215
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.isLoopbackHost
// Source: updater/client.go:231 (VA: 0x140a57640, Size: 192 bytes)
func isLoopbackHost(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 231
	// line 232
	v1 := strings.EqualFold(arg0, arg1, "localhost", 9, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0079
	}
	// line 532
	v2 := net.parseIP(arg0, arg1, "localhost", 9, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_005f
	}
	// line 235
	goto L_0063
L_005f:
L_0063:
	// line 236
	if 0 != nil {
		goto L_006c
	}
	goto L_0073
L_006c:
	var recv3 any
	v3 := recv3.IsLoopback(9, arg4, arg5)
	_ = v3
L_0073:
	return
L_0079:
	// line 233
	return
	// line 231
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Client).newRequest
// Source: updater/client.go:239 (VA: 0x140a57700, Size: 768 bytes)
func (r *Client) newRequest(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 239
	// line 240
	v1 := validateEndpointURL(arg3, arg4, arg2, arg5)
	_ = v1
	if v1 != nil {
		goto L_0293
	}
	// line 243
	v2 := http.NewRequestWithContext(arg1, arg2, "GET", 3, arg3, arg4)
	_ = v2
	// line 244
	// line 243
	// line 247
	if arg6 == nil {
		goto L_018e
	}
	// line 248
	// line 40
	// line 22
	v3 := textproto.CanonicalMIMEHeaderKey("Accept", 6, 3, arg3, arg4)
	_ = v3
	goto L_0134
L_0134:
	goto L_018b
L_018b:
L_018e:
	// line 212
	s4 := "AS-Auto-Switcher-Updater/" + 25 + r.currentVersion + 16
	_ = s4
	// line 250
	// line 40
	// line 22
	v5 := textproto.CanonicalMIMEHeaderKey("User-Agent", 10, 25, r.currentVersion, 16)
	_ = v5
	goto L_0221
L_0221:
	goto L_0279
L_0279:
	// line 251
	return
	// line 245
	return
L_0293:
	// line 241
	return
	// line 239
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Client).FetchLatestRelease
// Source: updater/client.go:256 (VA: 0x140a57a00, Size: 4736 bytes)
// Recovered signature: func(context.Context, string) (GitHubRelease, error)
func (r *Client) FetchLatestRelease(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 256
	// line 257
	// line 256
	// line 257
	v1 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v1
	// line 260
	v2 := withBoundedTimeout(arg1, arg2, r.apiTimeout, arg3, arg4, arg5)
	_ = v2
	// line 261
	// line 257
	// line 260
	// line 261
	// line 263
	v3 := r.newRequest(v2, arg3, arg4, "application/vnd.github+json")
	_ = v3
	// line 264
	// line 263
	// line 268
	// line 46
	// line 263
	// line 63
	if 1 != nil {
		goto L_01a5
	}
	// line 70
	// line 604
	// line 272
	// line 198
L_01a5:
	// line 270
	// line 272
	goto L_0216
	// line 604
	// line 272
	// line 198
	// line 270
	// line 293
L_0216:
	// line 272
	if r.cachedURL == nil {
		goto L_03f6
	}
	if r.hasCachedRel == 0 {
		goto L_03ec
	}
	// line 274
	// line 193
	// line 194
	// line 272
	// line 194
	// line 195
	// line 604
	// line 194
	// line 198
	// line 270
	// line 277
	// line 293
	// line 277
	// line 193
	// line 274
	// line 275
	goto L_03fe
	// line 272
	goto L_03fe
L_03ec:
	goto L_03fe
L_03f6:
L_03fe:
	// line 277
	// line 65
	// line 194
	// line 195
	// line 198
	// line 277
	// line 604
	// line 283
	// line 70
	// line 279
	// line 293
	// line 22
	// line 279
	if 0 == nil {
		goto L_0556
	}
	// line 280
	// line 40
	// line 22
	v4 := textproto.CanonicalMIMEHeaderKey("If-None-Match", 13, "application/vnd.github+json")
	_ = v4
	goto L_04d9
L_04d9:
	goto L_0543
L_0543:
	// line 604
	// line 283
L_0556:
	// line 604
	v5 := r.httpClient.do(v3, "application/vnd.github+json")
	_ = v5
	// line 284
	// line 604
	// line 287
	// line 289
	// line 304
	// line 312
	goto L_11ec
	// line 308
	v6 := time.Now(v5)
	_ = v6
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 308
	v7 := parseRetryAfter(v5, v6, 59453308800)
	_ = v7
	// line 305
	// line 306
	goto L_06d4
L_06d4:
	// line 307
	// line 308
	// line 305
	// line 342
	// line 305
	// line 342
	return
	// line 277
	// line 290
	if 0 == nil {
		goto L_076e
	}
	v8 := strings.TrimSpace(59453308800)
	_ = v8
L_076e:
	// line 291
	v9 := r.InvalidateReleaseCache(59453308800)
	_ = v9
	// line 292
	// line 293
	goto L_07c0
L_07c0:
	// line 294
	// line 292
	// line 342
	// line 292
	// line 342
	return
	// line 297
	// line 298
	v10 := r.InvalidateReleaseCache(32, 59453308800)
	_ = v10
	// line 299
	// line 26
	v11 := fmt.errorf("%w: tag %q (draft=%v, prerelease=%v)", 36, 4)
	_ = v11
	if v11 != nil {
		goto L_0961
	}
	// line 31
	// line 65
	// line 299
L_0961:
	// line 342
	// line 299
	// line 342
	return
	// line 301
	// line 342
	// line 301
	// line 342
	return
	// line 285
	// line 342
	// line 285
	// line 342
	return
	// line 265
	// line 342
	// line 265
	// line 342
	return
	// line 261
	// line 342
	return
L_0ad0:
	// line 312
	// line 461
	goto L_0b1c
L_0b1c:
	// line 312
	v12 := io.ReadAll(24, 4)
	_ = v12
	// line 313
	if 4 != nil {
		goto L_119e
	}
	// line 312
	// line 317
	// line 111
	v13 := json.Unmarshal(v12, 80)
	_ = v13
	// line 318
	if v13 == nil {
		goto L_0c97
	}
	// line 319
	if v13 == nil {
		goto L_0be1
	}
L_0be1:
	// line 26
	v14 := fmt.errorf("decode release JSON: %w", 23, 1)
	_ = v14
	if v14 != nil {
		goto L_0c49
	}
	// line 31
	// line 65
	// line 319
L_0c49:
	// line 342
	// line 319
	// line 342
	return
L_0c97:
	// line 321
	// line 322
	v15 := r.InvalidateReleaseCache(16, 1)
	_ = v15
	// line 323
	// line 26
	v16 := fmt.errorf("%w: tag %q (draft=%v, prerelease=%v)", 36, 4)
	_ = v16
	if v16 != nil {
		goto L_0dc9
	}
	// line 31
	// line 65
	// line 323
L_0dc9:
	// line 342
	// line 323
	// line 342
	return
	// line 326
	// line 50
	var recv17 any
	v17 := recv17.Get("ETag", 4)
	_ = v17
	// line 326
	v18 := strings.TrimSpace(v17, 4)
	_ = v18
	// line 327
	// line 46
	// line 326
	// line 63
	// line 326
	// line 70
	// line 330
	// line 329
	// line 328
	// line 329
	goto L_0ed6
	// line 330
	// line 329
	// line 330
L_0ed6:
	// line 329
	r.cachedURL = arg3
	// line 330
	r.cachedETag = v18
	// line 331
	// line 193
	// line 194
	// line 195
	// line 193
	// line 331
	// line 341
	// line 331
	// line 193
	// line 332
	// line 331
	// line 341
	// line 331
	// line 332
	r.hasCachedRel = 1
	goto L_1116
	// line 334
	// line 336
	// line 334
	// line 336
	// line 334
	// line 335
	// line 334
	// line 335
	// line 336
	// line 334
	// line 336
	// line 334
	r.cachedURL = 0
	// line 335
	// line 336
	// line 337
	r.hasCachedRel = 0
	// line 341
L_1116:
	// line 339
	// line 65
	// line 194
	// line 195
	// line 198
	// line 341
	// line 342
	// line 341
	// line 342
	return
L_119e:
	// line 314
	// line 342
	// line 314
	// line 342
	return
L_11ec:
	// line 312
	goto L_0ad0
	goto L_0ad0
	// line 256
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Client).FetchLatestRelease.deferwrap1
// Source: updater/client.go:287 (VA: 0x140a6be20, Size: 64 bytes)
func _Client_FetchLatestRelease_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 287
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Client).FetchText
// Source: updater/client.go:345 (VA: 0x140a58c80, Size: 1216 bytes)
// Recovered signature: func(context.Context, string) (string, error)
func (r *Client) FetchText(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 345
	// line 350
	// line 345
	// line 346
	v1 := withBoundedTimeout(arg1, arg2, r.apiTimeout, arg3, arg4, arg5)
	_ = v1
	// line 347
	// line 349
	v2 := r.newRequest(v1, arg3, arg4)
	_ = v2
	// line 350
	// line 353
	// line 604
	v3 := r.httpClient.do(v2, arg3, arg4)
	_ = v3
	// line 354
	// line 357
	// line 359
	// line 366
	goto L_040b
	// line 604
	// line 363
	v4 := time.Now(v3, r.httpClient)
	_ = v4
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 363
	v5 := parseRetryAfter(v3, v4, 59453308800)
	_ = v5
	// line 360
	// line 361
	goto L_01fc
L_01fc:
	// line 362
	// line 363
	// line 360
	return
	// line 355
	return
	// line 351
	return
L_02ef:
	// line 366
	// line 461
	goto L_033c
L_033c:
	// line 366
	v6 := io.ReadAll(24, 59453308800)
	_ = v6
	// line 367
	// line 368
	return
	// line 370
	return
L_040b:
	// line 366
	goto L_02ef
	goto L_02ef
	return
	// line 345
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Client).FetchText.deferwrap1
// Source: updater/client.go:357 (VA: 0x140a6be60, Size: 64 bytes)
func _Client_FetchText_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 357
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*idleWatchdogReader).Read
// Source: updater/client.go:379 (VA: 0x140a59140, Size: 160 bytes)
// Recovered signature: func([]uint8) (int, error)
func (r *idleWatchdogReader) Read(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 379
	// line 381
	// line 380
	// line 381
	if r.timer == nil {
		goto L_0062
	}
	// line 380
	// line 382
	v1 := r.timer.Reset(r.idleTimeout, arg2, arg3, arg5)
	_ = v1
	// line 384
L_0062:
	return
	// line 379
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Client).DownloadToFile
// Source: updater/client.go:389 (VA: 0x140a591e0, Size: 3360 bytes)
// Recovered signature: func(context.Context, string, string, int64) error
func (r *Client) DownloadToFile(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 389
	// line 395
	// line 389
	// line 390
	// line 394
	v1 := withBoundedTimeout(arg1, arg2, r.downloadTimeout, arg3, arg4, arg5)
	_ = v1
	// line 395
	// line 396
	v2 := context.WithCancelCause(v1, r.downloadTimeout, arg3, arg4, arg5)
	_ = v2
	// line 397
	// line 399
	v3 := r.newRequest(v2, arg3, arg4)
	_ = v3
	// line 400
	// line 403
	// line 604
	v4 := r.httpClient.do(v3, arg3, arg4)
	_ = v4
	// line 404
	// line 604
	// line 407
	// line 409
	// line 413
	v5 := time.Now(v4, _Client_DownloadToFile_deferwrap2, arg3, arg4)
	_ = v5
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 413
	v6 := parseRetryAfter(v4, v5, 59453308800)
	_ = v6
	// line 410
	// line 411
	goto L_0299
L_0299:
	// line 412
	// line 413
	// line 410
	// line 471
	// line 410
	// line 471
	return
	v7 := filepath.Dir(arg5, arg6, v6, 59453308800)
	_ = v7
	// line 417
	v8 := os.MkdirAll(v7, 493, 59453308800)
	_ = v8
	if v8 != nil {
		goto L_0403
	}
	// line 421
	v9 := os.OpenFile(arg5, arg6, 577, 420, 59453308800)
	_ = v9
	// line 422
	// line 421
	// line 425
	// line 426
	// line 435
	goto L_0c4f
	// line 423
	// line 471
	// line 423
	// line 471
	return
L_0403:
	// line 418
	// line 471
	// line 418
	// line 471
	return
	// line 405
	// line 471
	// line 405
	// line 471
	return
	// line 401
	// line 471
	// line 401
	// line 471
	return
	// line 395
	// line 471
	return
L_04ab:
	// line 437
	if r.downloadIdleTimeout <= 0 {
		goto L_0569
	}
	// line 438
	goto L_0501
L_0501:
	v10 := time.AfterFunc(r.downloadIdleTimeout, 16, 59453308800)
	_ = v10
	// line 441
	// line 442
	goto L_0bea
L_0569:
L_056b:
	// line 448
	// line 388
	v11 := io.copyBuffer(v9, v4)
	_ = v11
	// line 449
	if 0 == nil {
		goto L_05e0
	}
	// line 450
	// line 86
	// line 89
	v12 := time.stopTimer(v4)
	_ = v12
	// line 464
	// line 456
	// line 452
L_05e0:
	// line 21
	if v9 != nil {
		goto L_0606
	}
	// line 458
	goto L_0620
L_0606:
	// line 24
	var recv13 any
	v13 := recv13.close()
	_ = v13
	// line 458
	// line 464
L_0620:
	// line 458
	if v13 != nil {
		goto L_0856
	}
	// line 462
	// line 464
	if v11 == nil {
		goto L_072f
	}
	// line 465
	// line 26
	v14 := fmt.errorf("truncated download: wrote %d bytes, expected Content-Length %d", 62, 2)
	_ = v14
	if v14 != nil {
		goto L_0701
	}
	// line 31
	// line 65
	// line 465
L_0701:
	// line 471
	// line 465
	// line 471
	return
L_072f:
	// line 467
	if arg7 <= nil {
		goto L_082f
	}
	if 16 == arg7 {
		goto L_082f
	}
	// line 468
	// line 26
	v15 := fmt.errorf("asset size mismatch: wrote %d bytes, expected %d", 48, 2)
	_ = v15
	if v15 != nil {
		goto L_0801
	}
	// line 31
	// line 65
	// line 468
L_0801:
	// line 471
	// line 468
	// line 471
	return
L_082f:
	// line 470
	// line 471
	// line 470
	// line 471
	return
L_0856:
	// line 458
	// line 459
	// line 460
	// line 458
	// line 460
	if 1 == nil {
		goto L_08b3
	}
L_08b3:
	// line 26
	v16 := fmt.errorf("close download %s: %w", 21, 2)
	_ = v16
	if v16 != nil {
		goto L_0923
	}
	// line 31
	// line 65
	// line 460
L_0923:
	// line 471
	// line 460
	// line 471
	return
	// line 453
	v17 := context.Cause(v2, 1, 2)
	_ = v17
	v18 := errors.Is(v17, 2)
	_ = v18
	if v18 == nil {
		goto L_0a72
	}
	// line 454
	// line 26
	v19 := fmt.errorf("write download %s: %w", 21, 2)
	_ = v19
	if v19 != nil {
		goto L_0a44
	}
	// line 31
	// line 65
	// line 454
L_0a44:
	// line 471
	// line 454
	// line 471
	return
L_0a72:
	// line 456
	// line 452
	// line 456
	goto L_0ac2
L_0ac2:
	// line 26
	v20 := fmt.errorf("write download %s: %w", 21, 2)
	_ = v20
	if v20 != nil {
		goto L_0b32
	}
	// line 31
	// line 65
	// line 456
L_0b32:
	// line 471
	// line 456
	// line 471
	return
	// line 87
L_0b74:
	// line 442
	// line 443
	// line 444
	goto L_0bd4
L_0bd4:
	// line 448
	// line 441
	goto L_056b
L_0bea:
	// line 442
	// line 441
	// line 442
	// line 464
	// line 442
	goto L_0b74
	goto L_0b74
L_0c4f:
	// line 435
	// line 464
	// line 448
	// line 436
	// line 435
	goto L_04ab
	goto L_04ab
	// line 389
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Client).DownloadToFile.func1
// Source: updater/client.go:390 (VA: 0x140a6bfe0, Size: 64 bytes)
func _Client_DownloadToFile_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 390
	// line 391
	v1 := os.Remove(arg2, arg3, arg4, arg5)
	_ = v1
	// line 392
	return
	// line 390
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Client).DownloadToFile.deferwrap1
// Source: updater/client.go:397 (VA: 0x140a6bfa0, Size: 64 bytes)
func _Client_DownloadToFile_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 397
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Client).DownloadToFile.deferwrap2
// Source: updater/client.go:407 (VA: 0x140a6bf60, Size: 64 bytes)
func _Client_DownloadToFile_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 407
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Client).DownloadToFile.func2
// Source: updater/client.go:426 (VA: 0x140a6bee0, Size: 128 bytes)
func _Client_DownloadToFile_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 426
	// line 427
	// line 426
	// line 428
	// line 21
	// line 426
	// line 24
	v1 := arg3.close(arg5)
	_ = v1
	// line 431
	// line 430
	// line 431
	// line 433
	return
	// line 426
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*Client).DownloadToFile.func3
// Source: updater/client.go:438 (VA: 0x140a6bea0, Size: 64 bytes)
func _Client_DownloadToFile_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 438
	// line 439
	// line 440
	return
	// line 438
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.FindAsset
// Source: updater/client.go:474 (VA: 0x140a59f00, Size: 416 bytes)
func FindAsset(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 474
	// line 475
	// line 474
	// line 475
	goto L_004e
L_0047:
L_004e:
	// line 476
	// line 475
	// line 476
	if arg1 != nil {
		goto L_0047
	}
	// line 475
	// line 476
	// line 475
	// line 476
	goto L_0047
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	// line 475
	// line 476
	goto L_0047
	// line 477
	return
	// line 480
	return
	// line 474
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.ParseChecksums
// Source: updater/client.go:484 (VA: 0x140a5a0a0, Size: 1824 bytes)
func ParseChecksums(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 484
	// line 485
	// line 1121
	// line 17
	if arg1 < 3 {
		goto L_005c
	}
	// line 102
	// line 103
L_005c:
	// line 486
	// line 1179
	v1 := strings.Replace(arg0, arg1, "\r\n", 2, "\n", 1)
	_ = v1
	// line 488
	// line 342
	v2 := strings.genSplit(v1, "\n", 1, -1)
	_ = v2
	// line 489
	goto L_00e7
L_00ce:
L_00e7:
	// line 490
	v3 := strings.TrimSpace(1, -1)
	_ = v3
	// line 491
	// line 490
	// line 494
	v4 := strings.IndexAny(v3, " \t", 2, -1)
	_ = v4
	// line 495
	if v4 <= nil {
		goto L_0356
	}
	// line 498
	if v4 > nil {
		goto L_06de
	}
	// line 494
	// line 498
	v5 := strings.TrimSpace(v3, v4, 2, -1)
	_ = v5
	v6 := strings.ToLower(v5, 2, -1)
	_ = v6
	// line 499
	// line 530
	goto L_0185
L_0182:
	// line 533
L_0185:
	if 0 >= 64 {
		goto L_01bd
	}
	// line 534
	// line 535
	goto L_01a0
L_01a0:
	// line 536
	goto L_01af
L_01af:
	// line 535
	// line 537
	// line 536
	// line 537
	if 0 != nil {
		goto L_0182
	}
	goto L_047f
L_01bd:
	// line 502
	v7 := strings.TrimSpace(v6, 2, -1)
	_ = v7
	// line 503
	// line 1121
	// line 17
	// line 102
	// line 103
	// line 504
	v8 := strings.TrimSpace(v7, 2, -1)
	_ = v8
	// line 505
	goto L_02a9
	// line 457
	v9 := filepath.Base(v8, 2, -1)
	_ = v9
	// line 505
	goto L_0264
	// line 508
L_0264:
	// line 505
	if 1 == nil {
		goto L_027a
	}
	// line 508
	// line 505
	goto L_02a9
L_027a:
	// line 68
	v10 := strings.IndexAny(v8, "/\\", 2, -1)
	_ = v10
	// line 508
L_02a9:
	// line 505
	if 1 != nil {
		goto L_0612
	}
	// line 508
	if v1 == nil {
		goto L_02f4
	}
	goto L_02f6
	goto L_02f6
L_02f4:
L_02f6:
	if 0 != nil {
		goto L_0549
	}
	// line 511
	goto L_034e
L_034e:
	goto L_00ce
L_0356:
	// line 496
	// line 26
	v11 := fmt.errorf("checksums line %d: missing separator", 36, 1, v6)
	_ = v11
	if v11 != nil {
		goto L_03e1
	}
	// line 31
	// line 65
	// line 496
L_03e1:
	return
	// line 514
	if v1 == nil {
		goto L_0402
	}
	goto L_0404
L_0402:
L_0404:
	if 0 != nil {
		goto L_0472
	}
	// line 26
	v12 := fmt.errorf("checksums manifest is empty", 27, v6)
	_ = v12
	if v12 != nil {
		goto L_0461
	}
	// line 31
	// line 65
	// line 515
L_0461:
	return
L_0472:
	// line 517
	return
L_047f:
	// line 500
	// line 26
	v13 := fmt.errorf("checksums line %d: invalid SHA-256 hex %q", 41, 2, v6)
	_ = v13
	if v13 != nil {
		goto L_0538
	}
	// line 31
	// line 65
	// line 500
L_0538:
	return
L_0549:
	// line 509
	// line 26
	v14 := fmt.errorf("checksums line %d: conflicting hashes for %q", 44, 2, v6)
	_ = v14
	if v14 != nil {
		goto L_0601
	}
	// line 31
	// line 65
	// line 509
L_0601:
	return
L_0612:
	// line 506
	// line 26
	v15 := fmt.errorf("checksums line %d: invalid asset filename %q", 44, 2, v6)
	_ = v15
	if v15 != nil {
		goto L_06c8
	}
	// line 31
	// line 65
	// line 506
L_06c8:
	return
	// line 502
L_06de:
	// line 498
	// line 484
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.LookupChecksum
// Source: updater/client.go:521 (VA: 0x140a5a7c0, Size: 384 bytes)
func LookupChecksum(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 521
	// line 523
	// line 522
	// line 523
	if arg0 == nil {
		goto L_0049
	}
	// line 522
	// line 530
	// line 522
	// line 530
	goto L_0102
L_0049:
	// line 524
	// line 26
	v1 := fmt.errorf("%w: checksum entry for %q missing", 33, 2, arg5)
	_ = v1
	if v1 != nil {
		goto L_00ef
	}
	// line 31
	// line 65
	// line 524
L_00ef:
	return
L_00ff:
	// line 533
L_0102:
	// line 534
	// line 535
	goto L_0120
L_0120:
	// line 536
	goto L_0132
L_0132:
	// line 535
	// line 537
	if 0 != nil {
		goto L_00ff
	}
	// line 536
	// line 537
	goto L_0049
	// line 526
	return
	// line 521
	goto L_0000
	return
}
