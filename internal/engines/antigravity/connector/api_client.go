// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/connector/api_client.go).
package connector

import (
	json "encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Client size=16 bytes
type Client struct {
	info       *ServerInfo  // +0x0
	httpClient *http.Client // +0x8
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).ServerInfo
// Source: internal/engines/antigravity/connector/api_client.go:64 (VA: 0x14039df60, Size: 32 bytes)
// Recovered signature: func() *ServerInfo
func (r *Client) ServerInfo(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 64
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).validate
// Source: internal/engines/antigravity/connector/api_client.go:67 (VA: 0x14039df80, Size: 160 bytes)
// Recovered signature: func() error
func (r *Client) validate(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 67
	// line 68
	if r.info == nil {
		goto L_0061
	}
	// line 71
	// line 74
	v1 := strings.TrimSpace(r.info, arg3, arg4, arg5)
	_ = v1
	// line 75
	return
	// line 77
	return
	// line 72
	return
L_0061:
	// line 69
	return
	// line 67
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).postJSON
// Source: internal/engines/antigravity/connector/api_client.go:81 (VA: 0x14039e020, Size: 1568 bytes)
func (r *Client) postJSON(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 81
	// line 82
	v1 := r.validate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_05af
	}
	// line 86
	// line 45
	if r.info == nil {
		goto L_00d0
	}
	// line 48
	v2 := fmt.Sprintf("http://127.0.0.1:%d", 19, 1, arg5)
	_ = v2
	// line 86
	goto L_00d4
L_00d0:
L_00d4:
	v3 := fmt.Sprintf("%s%s", 4, 2, arg5)
	_ = v3
	// line 159
	goto L_01a8
L_01a8:
	// line 87
	v4 := http.NewRequestWithContext(arg1, arg2, "POST", 4, v3)
	_ = v4
	// line 88
	// line 87
	// line 89
	// line 88
	// line 89
	goto L_0256
L_0256:
	// line 26
	v5 := fmt.errorf("failed creating request for %s: %w", 34, 2)
	_ = v5
	if v5 != nil {
		goto L_02c6
	}
	// line 31
	// line 65
	// line 89
L_02c6:
	return
	// line 87
	// line 92
	// line 40
	// line 22
	v6 := textproto.CanonicalMIMEHeaderKey("Content-Type", 12, 2)
	_ = v6
	goto L_039f
L_039f:
	// line 93
	// line 40
	// line 22
	v7 := textproto.CanonicalMIMEHeaderKey("X-Csrf-Token", 12, 2)
	_ = v7
	goto L_042f
L_042f:
	goto L_0495
L_0495:
	// line 94
	// line 40
	// line 22
	v8 := textproto.CanonicalMIMEHeaderKey("x-codeium-csrf-token", 20, 2)
	_ = v8
	goto L_0524
L_0524:
	goto L_058a
L_058a:
	// line 96
	// line 604
	v9 := r.httpClient.do(r, 2)
	_ = v9
	// line 96
	return
L_05af:
	// line 83
	return
	// line 81
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).GetUserStatus
// Source: internal/engines/antigravity/connector/api_client.go:100 (VA: 0x14039e640, Size: 3040 bytes)
// Recovered signature: func(context.Context) (*UserStatus, error)
func (r *Client) GetUserStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 100
	// line 101
	v1 := r.validate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0076
	}
	// line 105
	// line 108
	goto L_00ac
L_0076:
	// line 102
	return
L_0087:
	// line 108
	// line 109
L_00ac:
	// line 108
	// line 109
	v2 := r.postJSON(arg1, arg2, 2)
	_ = v2
	// line 110
	// line 109
	// line 117
	goto L_0b69
	// line 109
	// line 113
	v3 := InvalidateDiscoveryCache(2)
	_ = v3
	// line 108
	// line 114
	goto L_0087
	// line 204
	// line 205
	// line 204
	// line 205
	goto L_01b8
	// line 204
L_01b8:
	// line 205
	// line 26
	v4 := fmt.errorf("%w: %v", 6, r.info, 2)
	_ = v4
	if v4 != nil {
		goto L_0241
	}
	// line 31
	// line 65
	// line 205
L_0241:
	return
	// line 207
	return
L_026b:
	// line 117
	v5 := io.ReadAll(2)
	_ = v5
	// line 118
	// line 119
	if 2 != nil {
		goto L_0aa1
	}
	// line 124
	// line 108
	// line 125
	goto L_0087
	// line 127
	// line 128
	// line 26
	v6 := fmt.errorf("endpoint %s returned HTTP %d", 28, 2)
	_ = v6
	if v6 != nil {
		goto L_03b8
	}
	// line 31
	// line 65
	// line 128
L_03b8:
	// line 108
	// line 129
	goto L_0087
	// line 132
	// line 111
	v7 := json.Unmarshal(v5, 8)
	_ = v7
	// line 133
	if v7 == nil {
		goto L_0525
	}
	// line 111
	// line 134
	// line 133
	// line 134
	if v7 == nil {
		goto L_04a2
	}
	goto L_04a5
L_04a2:
L_04a5:
	// line 26
	v8 := fmt.errorf("invalid json response from %s: %w", 33, v7, 2)
	_ = v8
	if v8 != nil {
		goto L_0518
	}
	// line 31
	// line 65
	// line 134
L_0518:
	// line 108
	// line 135
	goto L_0087
L_0525:
	// line 139
	// line 140
	// line 141
	goto L_059f
	// line 142
	// line 143
	goto L_059f
L_059f:
	// line 146
	goto L_05d8
L_05d8:
	// line 147
	if 0 != nil {
		goto L_0622
	}
	// line 148
	goto L_0622
L_0622:
	// line 151
	goto L_066f
L_066f:
	// line 152
	if 0 != nil {
		goto L_06b6
	}
	// line 153
	goto L_06b6
L_06b6:
	// line 155
	if 0 != nil {
		goto L_0700
	}
	// line 156
	goto L_0700
L_0700:
	// line 158
	if 0 != nil {
		goto L_0746
	}
	// line 159
	goto L_0746
L_0746:
	// line 162
	// line 166
	goto L_078a
L_078a:
	// line 167
	goto L_07bc
L_07bc:
	goto L_08b2
	// line 168
	// line 169
	goto L_0806
L_0806:
	// line 171
	// line 172
	goto L_0850
L_0850:
	goto L_08b2
	// line 175
	// line 178
	goto L_08a2
L_08a2:
	// line 182
L_08b2:
	// line 183
	if 0 == nil {
		goto L_08d9
	}
	// line 182
	// line 183
	goto L_0940
L_08d9:
	// line 184
	goto L_0916
L_0916:
	// line 199
	// line 198
	// line 186
	// line 199
L_0940:
	// line 186
	if 0 != nil {
		goto L_0988
	}
	// line 187
	goto L_0982
L_0982:
	// line 189
L_0988:
	// line 193
	v9 := new(struct{})
	_ = v9
	// line 194
	// line 189
	// line 193
	// line 194
	// line 195
	// line 198
	// line 199
	// line 194
	goto L_0a3a
	// line 195
	// line 197
	// line 198
	// line 199
L_0a3a:
	// line 194
	// line 195
	// line 196
	// line 197
	// line 198
	// line 199
	// line 200
	// line 193
	// line 201
	return
L_0aa1:
	// line 120
	// line 119
	// line 120
	if 2 == nil {
		goto L_0aec
	}
	goto L_0aef
L_0aec:
L_0aef:
	// line 26
	v10 := fmt.errorf("read response body from %s: %w", 30, 2)
	_ = v10
	if v10 != nil {
		goto L_0b61
	}
	// line 31
	// line 65
	// line 120
L_0b61:
	// line 108
	// line 121
	goto L_0087
L_0b69:
	// line 117
	goto L_026b
	goto L_026b
	// line 100
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).AuthLogout
// Source: internal/engines/antigravity/connector/api_client.go:211 (VA: 0x14039f220, Size: 864 bytes)
// Recovered signature: func(context.Context) error
func (r *Client) AuthLogout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 211
	// line 212
	v1 := r.validate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0073
	}
	// line 216
	// line 219
	goto L_00a0
L_0073:
	// line 213
	return
L_007c:
	// line 219
	// line 220
L_00a0:
	// line 219
	// line 220
	v2 := r.postJSON(arg1, arg2, 2)
	_ = v2
	// line 221
	// line 220
	// line 224
	v3 := InvalidateDiscoveryCache(2)
	_ = v3
	// line 219
	// line 225
	goto L_007c
	// line 220
	// line 227
	// line 229
	// line 232
	// line 219
	// line 233
	goto L_007c
	// line 236
	// line 26
	v4 := fmt.errorf("endpoint %s returned HTTP %d", 28, 2)
	_ = v4
	if v4 != nil {
		goto L_007c
	}
	// line 31
	// line 65
	// line 236
	goto L_007c
	// line 230
	return
	// line 239
	if 1 == nil {
		goto L_030e
	}
	// line 240
	// line 239
	// line 240
	goto L_0285
	// line 239
L_0285:
	// line 240
	if 1 == nil {
		goto L_02a2
	}
L_02a2:
	// line 26
	v5 := fmt.errorf("%w: %v", 6, 2)
	_ = v5
	if v5 != nil {
		goto L_0305
	}
	// line 31
	// line 65
	// line 240
L_0305:
	return
L_030e:
	// line 242
	return
	// line 211
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).TriggerReauth
// Source: internal/engines/antigravity/connector/api_client.go:246 (VA: 0x14039f580, Size: 864 bytes)
// Recovered signature: func(context.Context) error
func (r *Client) TriggerReauth(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 246
	// line 247
	v1 := r.validate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0073
	}
	// line 251
	// line 254
	goto L_00a0
L_0073:
	// line 248
	return
L_007c:
	// line 254
	// line 255
L_00a0:
	// line 254
	// line 255
	v2 := r.postJSON(arg1, arg2, 2)
	_ = v2
	// line 256
	// line 255
	// line 259
	v3 := InvalidateDiscoveryCache(2)
	_ = v3
	// line 254
	// line 260
	goto L_007c
	// line 255
	// line 262
	// line 264
	// line 267
	// line 254
	// line 268
	goto L_007c
	// line 271
	// line 26
	v4 := fmt.errorf("endpoint %s returned HTTP %d", 28, 2)
	_ = v4
	if v4 != nil {
		goto L_007c
	}
	// line 31
	// line 65
	// line 271
	goto L_007c
	// line 265
	return
	// line 274
	if 1 == nil {
		goto L_030e
	}
	// line 275
	// line 274
	// line 275
	goto L_0285
	// line 274
L_0285:
	// line 275
	if 1 == nil {
		goto L_02a2
	}
L_02a2:
	// line 26
	v5 := fmt.errorf("%w: %v", 6, 2)
	_ = v5
	if v5 != nil {
		goto L_0305
	}
	// line 31
	// line 65
	// line 275
L_0305:
	return
L_030e:
	// line 277
	return
	// line 246
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).LoadTrajectory
// Source: internal/engines/antigravity/connector/api_client.go:281 (VA: 0x14039f8e0, Size: 832 bytes)
// Recovered signature: func(context.Context, string) error
func (r *Client) LoadTrajectory(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 281
	// line 282
	// line 281
	// line 282
	v1 := r.validate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_02bc
	}
	// line 285
	v2 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v2
	// line 289
	v3 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v3
	// line 186
	v4 := json.Marshal(v3, "&", 1, arg5)
	_ = v4
	// line 290
	if 1 != nil {
		goto L_0256
	}
	// line 294
	v5 := r.postJSON(arg1, arg2, "/exa.language_server_pb.LanguageServerService/LoadTrajectory", 60, v4)
	_ = v5
	// line 295
	// line 298
	// line 300
	// line 301
	// line 26
	v6 := fmt.errorf("LoadTrajectory returned HTTP %d", 31, 1, v4)
	_ = v6
	if v6 != nil {
		goto L_01e3
	}
	// line 31
	// line 65
	// line 301
L_01e3:
	return
	// line 303
	return
	// line 296
	return
L_0256:
	// line 291
	return
	// line 65
	// line 286
	return
L_02bc:
	// line 283
	return
	return
	// line 281
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).LoadTrajectory.deferwrap1
// Source: internal/engines/antigravity/connector/api_client.go:298 (VA: 0x1403ab1c0, Size: 64 bytes)
func _Client_LoadTrajectory_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 298
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).SmartFocusConversation
// Source: internal/engines/antigravity/connector/api_client.go:307 (VA: 0x14039fc20, Size: 832 bytes)
// Recovered signature: func(context.Context, string) error
func (r *Client) SmartFocusConversation(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 307
	// line 308
	// line 307
	// line 308
	v1 := r.validate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_02bc
	}
	// line 311
	v2 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v2
	// line 315
	v3 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v3
	// line 186
	v4 := json.Marshal(v3, "&", 1, arg5)
	_ = v4
	// line 316
	if 1 != nil {
		goto L_0256
	}
	// line 320
	v5 := r.postJSON(arg1, arg2, "/exa.language_server_pb.LanguageServerService/SmartFocusConversation", 68, v4)
	_ = v5
	// line 321
	// line 324
	// line 326
	// line 327
	// line 26
	v6 := fmt.errorf("SmartFocusConversation returned HTTP %d", 39, 1, v4)
	_ = v6
	if v6 != nil {
		goto L_01e3
	}
	// line 31
	// line 65
	// line 327
L_01e3:
	return
	// line 329
	return
	// line 322
	return
L_0256:
	// line 317
	return
	// line 65
	// line 312
	return
L_02bc:
	// line 309
	return
	return
	// line 307
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).SmartFocusConversation.deferwrap1
// Source: internal/engines/antigravity/connector/api_client.go:324 (VA: 0x1403ab200, Size: 64 bytes)
func _Client_SmartFocusConversation_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 324
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.readPbtxtSelectedModel
// Source: internal/engines/antigravity/connector/api_client.go:332 (VA: 0x14039ff60, Size: 320 bytes)
func readPbtxtSelectedModel(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 332
	// line 334
	if arg1 != nil {
		goto L_00b4
	}
	// line 335
	v1 := os.UserHomeDir(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 336
	if arg2 == nil {
		goto L_0049
	}
	goto L_00b4
L_0049:
	if arg1 != nil {
		goto L_005a
	}
	goto L_00b4
L_005a:
	// line 337
	// line 131
	v2 := filepath.join(arg0, 4, arg3, arg4, arg5)
	_ = v2
L_00b4:
	// line 340
	// line 341
	v3 := os.ReadFile(v2, 4, arg3, arg4, arg5)
	_ = v3
	if arg3 != nil {
		goto L_0105
	}
	// line 342
	v4 := v3.FindStringSubmatch(arg3, arg4, arg5)
	_ = v4
	// line 343
	// line 344
	v5 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v5
	// line 345
L_0105:
	// line 351
	return
	// line 346
	return
	// line 332
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).DiscoverActiveAgentModel
// Source: internal/engines/antigravity/connector/api_client.go:357 (VA: 0x1403a00a0, Size: 1920 bytes)
// Recovered signature: func(context.Context, string) string
func (r *Client) DiscoverActiveAgentModel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 357
	// line 359
	// line 357
	// line 359
	v1 := readPbtxtSelectedModel(arg3, arg4, arg2, arg5)
	_ = v1
	// line 364
	v2 := r.validate(arg2, arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0085
	}
	goto L_015c
L_0085:
	// line 365
	v3 := r.postJSON(arg1, arg2, "/exa.language_server_pb.LanguageServerService/GetCascadeModelConfigData", 71, 2)
	_ = v3
	// line 366
	// line 367
	// line 368
	// line 369
	goto L_06c8
	// line 366
	goto L_015c
	// line 360
	return
L_015c:
	// line 419
	if 0 == nil {
		goto L_0187
	}
L_0187:
	return
L_019a:
	goto L_015c
L_01a2:
	// line 369
	v4 := io.ReadAll("MODEL_PLACEHOLDER_M318", 22, 2)
	_ = v4
	// line 370
	// line 111
	v5 := json.Unmarshal(v4, "MODEL_PLACEHOLDER_M318", 8, 2)
	_ = v5
	// line 371
	if v5 != nil {
		goto L_019a
	}
	// line 373
	goto L_0280
L_0280:
	// line 374
	goto L_02b1
L_02b1:
	// line 375
	v6 := strings.TrimSpace(5, 8, 2)
	_ = v6
	goto L_030b
L_030b:
	if 0 != nil {
		goto L_037b
	}
	// line 382
	goto L_0360
L_0360:
	// line 383
	// line 382
	// line 383
	goto L_03c0
L_037b:
	// line 376
	v7 := strings.TrimSpace("clientModelConfigs", 18)
	_ = v7
	return
L_03b5:
	// line 383
L_03c0:
	if 0 <= nil {
		goto L_0574
	}
	// line 384
	// line 383
	// line 384
	goto L_03e0
L_03e0:
	// line 383
	// line 384
	// line 385
	// line 386
	goto L_0460
	// line 387
	goto L_0460
L_0460:
	// line 389
	// line 390
	goto L_04a0
L_04a0:
	// line 391
	v8 := strings.TrimSpace(5)
	_ = v8
	goto L_0500
L_0500:
	if 0 != nil {
		goto L_0531
	}
	// line 400
	// line 383
	// line 400
	goto L_03b5
L_0531:
	// line 392
	v9 := strings.TrimSpace(5)
	_ = v9
	return
	// line 400
	goto L_0574
L_056d:
L_0574:
	if v9 <= nil {
		goto L_019a
	}
	// line 401
	// line 400
	// line 401
	goto L_0594
L_0594:
	// line 400
	// line 401
	// line 402
	// line 403
	// line 404
	goto L_0610
L_0610:
	// line 405
	v10 := strings.TrimSpace(5)
	_ = v10
	goto L_066a
L_066a:
	if 0 != nil {
		goto L_068e
	}
	// line 400
	goto L_056d
L_068e:
	// line 406
	v11 := strings.TrimSpace(v9, 5)
	_ = v11
	return
L_06c8:
	// line 369
	goto L_01a2
	goto L_01a2
	return
	// line 357
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).DiscoverActiveAgentModel.deferwrap1
// Source: internal/engines/antigravity/connector/api_client.go:367 (VA: 0x1403ab240, Size: 64 bytes)
func _Client_DiscoverActiveAgentModel_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 367
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).DiscoverVerifiedActiveAgentModel
// Source: internal/engines/antigravity/connector/api_client.go:425 (VA: 0x1403a0820, Size: 1024 bytes)
// Recovered signature: func(context.Context, string) string
func (r *Client) DiscoverVerifiedActiveAgentModel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 425
	// line 427
	// line 426
	v1 := readPbtxtSelectedModel(arg3, arg4, arg2, arg5)
	_ = v1
	// line 427
	v2 := r.validate(arg2, arg3, arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_00b2
	}
	// line 428
	v3 := r.GetCascadeModelConfig(arg1, arg2, arg3, arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_00b2
	}
	// line 429
	// line 430
	goto L_01f4
L_00b2:
	// line 459
	// line 460
	return
	// line 462
	return
L_00df:
	// line 445
	v4 := SelectActiveCascadeModelConfig("MODEL_PLACEHOLDER_M318", 22, arg3, arg4, arg5)
	_ = v4
	if v4 == nil {
		goto L_016c
	}
	// line 446
	v5 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v5
L_016c:
	// line 450
	goto L_018e
	// line 447
	return
L_0187:
	// line 450
L_018e:
	// line 451
	// line 450
	// line 452
	v6 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v6
	// line 450
	// line 452
	goto L_0187
	// line 453
	return
L_01d3:
	// line 430
	// line 438
	// line 431
L_01f4:
	// line 430
	// line 431
	v7 := matchesConfigModelID(v1, arg3, arg4, arg5)
	_ = v7
	if v7 == nil {
		goto L_01d3
	}
	// line 432
	v8 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v8
	// line 433
	return
	// line 435
	return
	// line 438
	goto L_0380
	v9 := matchesConfigModelID(v1, arg3, arg4, arg5)
	_ = v9
	// line 442
	// line 438
	// line 445
L_0380:
	// line 438
	if v9 == nil {
		goto L_00df
	}
	// line 439
	v10 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v10
	// line 440
	return
	// line 442
	return
	// line 425
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).SendUserCascadeMessage
// Source: internal/engines/antigravity/connector/api_client.go:466 (VA: 0x1403a0c20, Size: 1472 bytes)
// Recovered signature: func(context.Context, string, string, string, any) error
func (r *Client) SendUserCascadeMessage(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 466
	// line 473
	// line 466
	// line 473
	v1 := r.validate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0521
	}
	// line 476
	v2 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v2
	// line 481
	// line 496
	// line 481
	goto L_01ac
	// line 482
	v3 := strings.TrimSpace(arg7, arg8, arg3, arg4, arg5)
	_ = v3
	// line 483
	// line 484
	v4 := r.DiscoverVerifiedActiveAgentModel(arg1, arg2, arg5)
	_ = v4
	// line 489
	goto L_016d
L_016d:
	// line 488
	// line 489
	// line 486
L_01ac:
	// line 496
	// line 497
	v5 := strings.TrimSpace(arg3, arg4, 5, v4, arg5)
	_ = v5
	// line 496
	// line 497
	// line 498
	// line 499
	goto L_0234
L_0234:
	// line 498
	// line 501
	// line 504
	// line 186
	v6 := json.Marshal("&", 1, arg5)
	_ = v6
	// line 505
	if 1 == nil {
		goto L_0358
	}
	// line 506
	if 1 == nil {
		goto L_02dd
	}
L_02dd:
	// line 26
	v7 := fmt.errorf("failed marshaling send cascade payload: %w", 42, "&", 1, arg5)
	_ = v7
	if v7 != nil {
		goto L_0345
	}
	// line 31
	// line 65
	// line 506
L_0345:
	return
L_0358:
	// line 509
	v8 := r.postJSON(arg1, arg2, "/exa.language_server_pb.LanguageServerService/SendUserCascadeMessage", 68, 16)
	_ = v8
	// line 510
	// line 513
	// line 515
	// line 516
	// line 26
	v9 := fmt.errorf("SendUserCascadeMessage returned HTTP %d", 39, 1, 16)
	_ = v9
	if v9 != nil {
		goto L_0461
	}
	// line 31
	// line 65
	// line 516
L_0461:
	return
	// line 518
	return
	// line 511
	return
	// line 65
	// line 477
	return
L_0521:
	// line 474
	return
	return
	// line 466
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).SendUserCascadeMessage.deferwrap1
// Source: internal/engines/antigravity/connector/api_client.go:513 (VA: 0x1403ab280, Size: 64 bytes)
func _Client_SendUserCascadeMessage_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 513
	return
	goto L_0000
	return
}
