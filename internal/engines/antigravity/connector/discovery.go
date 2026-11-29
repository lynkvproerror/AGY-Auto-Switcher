// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/connector/discovery.go).
package connector

import (
	"as-auto-switcher/internal/platform/proc"
	"context"
	json "encoding/json/v2"
	"fmt"
	"golang.org/x/sync/singleflight"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// ServerInfo size=48 bytes
type ServerInfo struct {
	PID       int    `json:"pid"`                  // +0x0
	CSRFToken string `json:"csrf_token"`           // +0x8
	Port      int    `json:"port"`                 // +0x18
	LSVersion string `json:"ls_version,omitempty"` // +0x20
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*ServerInfo).BaseURL
// Source: internal/engines/antigravity/connector/discovery.go:44 (VA: 0x1403a6260, Size: 128 bytes)
// Recovered signature: func() string
func (r *ServerInfo) BaseURL(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 44
	// line 45
	if r == nil {
		goto L_005b
	}
	if r.Port <= nil {
		goto L_005b
	}
	// line 48
	v1 := fmt.Sprintf("http://127.0.0.1:%d", 19, 1, arg5)
	_ = v1
	return
L_005b:
	// line 46
	return
	// line 44
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.ExtractCSRFToken
// Source: internal/engines/antigravity/connector/discovery.go:52 (VA: 0x1403a62e0, Size: 160 bytes)
func ExtractCSRFToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 52
	// line 53
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 56
	v2 := arg0.FindStringSubmatch(arg1, arg3, arg4, arg5)
	_ = v2
	// line 57
	// line 58
	v3 := strings.Trim("\"' ", 3, arg4, arg5)
	_ = v3
	return
	// line 60
	return
	// line 54
	return
	// line 52
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.QueryLanguageServerProcesses
// Source: internal/engines/antigravity/connector/discovery.go:72 (VA: 0x1403a6380, Size: 384 bytes)
func QueryLanguageServerProcesses(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 72
	// line 73
	v1 := proc.FindProcesses("language_server", 15, arg2, arg3, arg4, arg5)
	_ = v1
	// line 74
	if arg3 != nil {
		goto L_003d
	}
	// line 79
	goto L_0053
L_003d:
	// line 75
	return
L_004c:
	// line 79
L_0053:
	if 0 <= nil {
		goto L_0130
	}
	// line 84
	// line 85
	// line 80
	// line 83
	if 0 >= 0 {
		goto L_00fb
	}
	// line 79
	// line 84
	// line 79
	// line 85
	// line 83
	if 0 > 1 {
		goto L_00ba
	}
	// line 79
	// line 83
	if 0 != nil {
		goto L_00ba
	}
	goto L_00fb
L_00ba:
	// line 79
L_00fb:
	// line 83
	goto L_004c
L_0130:
	// line 88
	if 0 >= 0 {
		goto L_015e
	}
L_015e:
	return
	// line 72
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.DiscoverListeningPorts
// Source: internal/engines/antigravity/connector/discovery.go:92 (VA: 0x1403a6500, Size: 352 bytes)
func DiscoverListeningPorts(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 92
	// line 93
	if arg0 <= nil {
		goto L_00fd
	}
	// line 96
	v1 := proc.DiscoverLoopbackPorts(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 97
	if arg3 != nil {
		goto L_003d
	}
L_003d:
	// line 98
	// line 97
	// line 98
	if arg3 == nil {
		goto L_0076
	}
	goto L_0079
L_0076:
L_0079:
	// line 26
	v2 := fmt.errorf("không tìm thấy cổng lắng nghe cho PID %d: %w", 52, arg3, 2, arg5)
	_ = v2
	if v2 != nil {
		goto L_00e1
	}
	// line 31
	// line 65
	// line 98
L_00e1:
	return
	// line 100
	return
L_00fd:
	// line 65
	// line 94
	return
	// line 92
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.probeHTTPPortContext
// Source: internal/engines/antigravity/connector/discovery.go:108 (VA: 0x1403a6660, Size: 512 bytes)
func probeHTTPPortContext(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 108
	// line 109
	if arg2 <= nil {
		goto L_0198
	}
	// line 112
	v1 := fmt.Sprintf("http://127.0.0.1:%d/", 20, 1, arg5)
	_ = v1
	// line 113
	// line 114
	// line 116
	v2 := http.NewRequestWithContext(arg0, arg1, "GET", 3, v1)
	_ = v2
	// line 117
	// line 121
	// line 604
	var recv3 any
	v3 := recv3.do(48, v2, "GET", 3, v1)
	_ = v3
	// line 122
	// line 123
	return
	// line 125
	// line 126
	return
	// line 118
	return
L_0198:
	// line 110
	return
	return
	// line 108
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.probeHTTPPortContext.deferwrap1
// Source: internal/engines/antigravity/connector/discovery.go:125 (VA: 0x1403ab800, Size: 64 bytes)
func _probeHTTPPortContext_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 125
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.discoverListeningPortContext
// Source: internal/engines/antigravity/connector/discovery.go:135 (VA: 0x1403a6860, Size: 288 bytes)
func discoverListeningPortContext(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 135
	// line 137
	// line 136
	v1 := DiscoverListeningPorts(arg2, arg1, arg3, arg4, arg5)
	_ = v1
	// line 137
	if arg3 != nil {
		goto L_002f
	}
L_002f:
	// line 138
	return
	// line 141
	// line 136
	// line 146
	goto L_0078
	// line 142
	return
L_0066:
	// line 146
L_0078:
	// line 147
	// line 146
	// line 147
	if arg1 != nil {
		goto L_00d3
	}
	// line 150
	v2 := probeHTTPPortContext(arg0, arg1, 1000000000, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0066
	}
	// line 151
	return
L_00d3:
	// line 148
	return
	// line 157
	return
	// line 135
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.CheckServerLiveness
// Source: internal/engines/antigravity/connector/discovery.go:166 (VA: 0x1403a6980, Size: 128 bytes)
func CheckServerLiveness(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 166
	// line 167
	if arg0 == nil {
		goto L_0063
	}
	// line 162
	// line 56
	v1 := proc.isAlivePlatform(arg1, arg3, arg4, arg5)
	_ = v1
	// line 170
	if v1 == nil {
		goto L_005b
	}
	// line 174
	// line 105
	v2 := probeHTTPPortContext(v1, 200000000, arg4, arg5)
	_ = v2
	// line 174
	return
L_005b:
	// line 171
	return
L_0063:
	// line 168
	return
	// line 166
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.InvalidateDiscoveryCache
// Source: internal/engines/antigravity/connector/discovery.go:190 (VA: 0x1403a6a00, Size: 352 bytes)
func InvalidateDiscoveryCache(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 190
	// line 193
	// line 190
	// line 191
	v1 := arg0.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 192
	// line 193
	// line 194
	if arg0 <= nil {
		goto L_008a
	}
L_008a:
	// line 195
	if arg2 != nil {
		goto L_009b
	}
	goto L_00ba
L_009b:
	if arg2 == nil {
		goto L_00a9
	}
	goto L_00ba
L_00a9:
L_00ba:
	// line 194
	// line 196
	// line 197
	// line 198
	// line 201
	return
	return
	// line 190
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.InvalidateDiscoveryCache.deferwrap1
// Source: internal/engines/antigravity/connector/discovery.go:192 (VA: 0x1403ab840, Size: 64 bytes)
func _InvalidateDiscoveryCache_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 192
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.GetCachedServerInfo
// Source: internal/engines/antigravity/connector/discovery.go:204 (VA: 0x1403a6b60, Size: 192 bytes)
func GetCachedServerInfo(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 204
	// line 205
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004e
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg0, arg3, 1, arg5)
	_ = v1
L_004e:
	// line 206
	// line 207
	return
	return
	// line 204
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.GetCachedServerInfo.deferwrap1
// Source: internal/engines/antigravity/connector/discovery.go:206 (VA: 0x1403ab880, Size: 64 bytes)
func _GetCachedServerInfo_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 206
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
	// line 206
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.DefaultDaemonDiscoveryDir
// Source: internal/engines/antigravity/connector/discovery.go:232 (VA: 0x1403a6c20, Size: 320 bytes)
func DefaultDaemonDiscoveryDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 232
	// line 233
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0040
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg0, arg3, arg4, arg5)
	_ = v1
	// line 94
L_0040:
	// line 234
	// line 235
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0080
	}
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 236
L_0080:
	v3 := strings.TrimSpace(-1, arg3, arg4, arg5)
	_ = v3
	// line 239
	v4 := os.UserHomeDir(v3, -1, arg3, arg4, arg5)
	_ = v4
	// line 240
	if -1 != nil {
		goto L_00ac
	}
	// line 239
	// line 240
	v5 := strings.TrimSpace(v4, -1, arg3, arg4, arg5)
	_ = v5
L_00ac:
	// line 241
	return
	// line 243
	// line 131
	v6 := filepath.join(4, arg3, arg4, arg5)
	_ = v6
	// line 243
	return
	// line 237
	return
	// line 232
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.parseDaemonHubFile
// Source: internal/engines/antigravity/connector/discovery.go:265 (VA: 0x1403a6d60, Size: 416 bytes)
func parseDaemonHubFile(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 265
	// line 267
	// line 266
	v1 := os.ReadFile(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 267
	if arg3 != nil {
		goto L_0168
	}
	// line 266
	// line 270
	// line 111
	v2 := json.Unmarshal(v1, arg2, 56, arg5)
	_ = v2
	// line 271
	if v2 != nil {
		goto L_015e
	}
	// line 274
	v3 := strings.TrimSpace(arg2, 56, arg5)
	_ = v3
	// line 275
	return
	// line 277
	v4 := strings.TrimSpace(56, arg5)
	_ = v4
	// line 278
	v5 := strings.TrimSpace(56, arg5)
	_ = v5
	// line 279
	return
L_015e:
	// line 272
	return
L_0168:
	// line 268
	return
	// line 265
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.ReadLatestDaemonHubLSVersion
// Source: internal/engines/antigravity/connector/discovery.go:284 (VA: 0x1403a6f00, Size: 1600 bytes)
func ReadLatestDaemonHubLSVersion(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 284
	// line 72
	// line 285
	// line 94
	// line 72
	if 1 >= nil {
		goto L_006b
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg0, arg3, arg4, arg5)
	_ = v1
	// line 291
	// line 94
L_006b:
	// line 286
	// line 287
	// line 94
	// line 120
	if arg4 >= nil {
		goto L_00c2
	}
	// line 122
	v2 := arg0.rUnlockSlow(arg4, -1, arg5)
	_ = v2
	// line 291
	// line 288
	// line 291
L_00c2:
	// line 771
	// line 288
	v3 := strings.TrimSpace(arg0, arg1, -1, "0", arg5)
	_ = v3
	// line 291
	// line 288
	goto L_012f
	v4 := strings.TrimSpace(-1, "0", arg5)
	_ = v4
	// line 291
	// line 288
	goto L_012f
	// line 289
	return
L_012f:
	// line 291
	v5 := strings.TrimSpace(-1, "0", arg5)
	_ = v5
	// line 294
	// line 291
	goto L_0150
	// line 292
	v6 := DefaultDaemonDiscoveryDir(arg0, arg1, -1, "0", arg5)
	_ = v6
L_0150:
	// line 294
	v7 := strings.TrimSpace(v6, -1, "0", arg5)
	_ = v7
	// line 297
	v8 := os.ReadDir(v6, -1, "0", arg5)
	_ = v8
	// line 298
	if -1 != nil {
		goto L_0198
	}
	// line 307
	goto L_01e3
L_0198:
	// line 299
	return
	// line 295
	return
L_01b2:
	// line 307
L_01e3:
	// line 308
	// line 307
	// line 309
	goto L_01b2
	// line 311
	v9 := strings.ToLower()
	_ = v9
	// line 17
	goto L_02a7
L_02a7:
	// line 502
	// line 312
	if 0 == nil {
		goto L_02db
	}
	// line 507
	// line 21
	goto L_02d6
L_02d6:
	// line 312
	goto L_02e0
L_02db:
L_02e0:
	if 1 == nil {
		goto L_0319
	}
	// line 307
	// line 313
	goto L_01b2
L_0319:
	// line 315
	// line 131
	v10 := filepath.join(2)
	_ = v10
	// line 316
	v11 := os.ReadFile(v10, 2)
	_ = v11
	// line 317
	if 0 == nil {
		goto L_03af
	}
	// line 307
	// line 318
	goto L_01b2
L_03af:
	// line 316
	// line 320
	// line 111
	v12 := json.Unmarshal(56)
	_ = v12
	// line 321
	if v12 == nil {
		goto L_0469
	}
	// line 307
	// line 322
	goto L_01b2
L_0469:
	// line 324
	v13 := strings.TrimSpace(56)
	_ = v13
	// line 325
	// line 307
	// line 326
	goto L_01b2
	// line 324
	// line 328
	// line 48
	v14 := proc.getProcessStampPlatform()
	_ = v14
	// line 330
	goto L_0516
	// line 331
L_0516:
	// line 307
	// line 333
	if 0 == nil {
		goto L_05e5
	}
	// line 48
	// line 333
	if 0 == nil {
		goto L_0545
	}
	// line 307
	// line 333
	if 0 != nil {
		goto L_054b
	}
	goto L_05eb
L_0545:
L_054b:
	if 0 == 0 {
		goto L_0554
	}
	goto L_05aa
L_0554:
	var recv15 any
	v15 := recv15.After()
	_ = v15
L_05aa:
	goto L_01b2
L_05e5:
L_05eb:
	// line 337
	goto L_01b2
	// line 340
	return
	// line 284
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.ResolveDaemonHubInfo
// Source: internal/engines/antigravity/connector/discovery.go:345 (VA: 0x1403a7540, Size: 1376 bytes)
func ResolveDaemonHubInfo(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 345
	// line 346
	if arg0 <= nil {
		goto L_00ed
	}
	// line 349
	v1 := strings.TrimSpace(arg4, arg5, arg2, arg3)
	_ = v1
	// line 352
	// line 349
	goto L_0085
	// line 350
	v2 := DefaultDaemonDiscoveryDir(arg4, arg5, arg2, arg3)
	_ = v2
L_0085:
	// line 352
	v3 := strings.TrimSpace(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 357
	goto L_012f
	// line 65
	// line 353
	return
L_00ed:
	// line 65
	// line 347
	return
L_012c:
	// line 357
L_012f:
	if arg2 <= 16 {
		goto L_020b
	}
	// line 358
	// line 357
	// line 361
	v4 := fmt.Sprintf("hub_%d.json", 11, 1, arg5)
	_ = v4
	// line 131
	v5 := filepath.join(v4, 2, 1, arg5)
	_ = v5
	// line 362
	v6 := parseDaemonHubFile(v5, arg0, 1, arg5)
	_ = v6
	// line 357
	// line 362
	goto L_012c
	// line 363
	return
L_020b:
	// line 368
	v7 := os.ReadDir(v2, 1, arg1, arg5)
	_ = v7
	// line 369
	if 1 != nil {
		goto L_022f
	}
	// line 374
	goto L_0267
L_022f:
	// line 370
	return
L_0241:
	// line 374
L_0267:
	if 16 <= nil {
		goto L_03fa
	}
	// line 375
	// line 374
	// line 376
	goto L_0241
	// line 378
	v8 := strings.ToLower()
	_ = v8
	// line 17
	goto L_02f8
L_02f8:
	// line 502
	// line 379
	if 0 == nil {
		goto L_032f
	}
	// line 507
	// line 21
	goto L_032a
L_032a:
	// line 379
	goto L_0334
L_032f:
L_0334:
	if 1 == nil {
		goto L_0354
	}
	// line 374
	// line 380
	goto L_0241
L_0354:
	// line 382
	// line 131
	v9 := filepath.join(2, 474316237358)
	_ = v9
	// line 383
	v10 := parseDaemonHubFile(v9, arg0, 474316237358)
	_ = v10
	// line 384
	// line 254
	// line 257
	goto L_04ef
	// line 383
	goto L_0241
L_03fa:
	// line 396
	if 0 == nil {
		goto L_040f
	}
	// line 397
	return
L_040f:
	// line 399
	return
L_0428:
	// line 387
	// line 388
	if 0 == nil {
		goto L_0495
	}
	goto L_049a
	// line 387
	// line 388
	var recv11 any
	v11 := recv11.After()
	_ = v11
	// line 390
	// line 391
	// line 388
	// line 391
	// line 388
	goto L_049a
L_0495:
L_049a:
	// line 390
	goto L_04bf
	// line 391
L_04bf:
	goto L_04d8
L_04d8:
	goto L_0241
	// line 257
L_04ef:
	if 0 <= 0 {
		goto L_0428
	}
	// line 258
	// line 385
	return
	// line 345
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.CleanupDaemonHubFilesForPIDs
// Source: internal/engines/antigravity/connector/discovery.go:404 (VA: 0x1403a7aa0, Size: 1440 bytes)
func CleanupDaemonHubFilesForPIDs(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 404
	// line 405
	if arg1 == nil {
		goto L_026b
	}
	// line 408
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00a5
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg0, arg3, arg4, arg5)
	_ = v1
	// line 421
	// line 420
	// line 414
	// line 94
L_00a5:
	// line 409
	// line 410
	// line 94
	// line 120
	if arg5 >= nil {
		goto L_0112
	}
	// line 122
	v2 := arg0.rUnlockSlow(arg5, arg3, arg4)
	_ = v2
	// line 421
	// line 411
	// line 420
	// line 414
L_0112:
	// line 771
	// line 411
	v3 := strings.TrimSpace(arg3, arg4, "0")
	_ = v3
	// line 414
	// line 411
	goto L_0181
	v4 := strings.TrimSpace(arg3, arg4, "0")
	_ = v4
	// line 414
	// line 411
	goto L_0181
	// line 412
	return
L_0181:
	// line 414
	v5 := strings.TrimSpace(arg3, arg4, "0")
	_ = v5
	// line 417
	// line 414
	goto L_01a8
	// line 415
	v6 := DefaultDaemonDiscoveryDir(arg3, arg4, "0")
	_ = v6
L_01a8:
	// line 417
	v7 := strings.TrimSpace(v6, arg3, arg4, "0")
	_ = v7
	// line 420
	if arg1 > 8 {
		goto L_0235
	}
L_0235:
	// line 421
	goto L_0277
	// line 418
	return
L_026b:
	// line 406
	return
L_0274:
	// line 421
L_0277:
	if arg1 <= 0 {
		goto L_02c2
	}
	// line 422
	// line 421
	// line 423
	// line 426
	// line 421
	// line 423
	goto L_0274
L_02c2:
	// line 426
	goto L_02ce
L_02ce:
	if 0 == nil {
		goto L_02f8
	}
	// line 429
	v8 := os.ReadDir(v6, arg3, arg0, "0")
	_ = v8
	// line 430
	if arg3 != nil {
		goto L_02ef
	}
	// line 433
	goto L_0320
L_02ef:
	// line 431
	return
L_02f8:
	// line 427
	return
L_0301:
	// line 433
L_0320:
	if 0 <= nil {
		goto L_053f
	}
	// line 434
	// line 437
	v9 := strings.ToLower(arg3, arg0, "0")
	_ = v9
	// line 17
	goto L_0384
L_0384:
	// line 502
	// line 438
	if 0 == nil {
		goto L_03b8
	}
	// line 507
	// line 21
	goto L_03b3
L_03b3:
	// line 438
	goto L_03c0
L_03b8:
L_03c0:
	if 1 != nil {
		goto L_0301
	}
	// line 441
	// line 131
	v10 := filepath.join(2, arg3, arg0, "0")
	_ = v10
	// line 442
	v11 := os.ReadFile(v10, 2, arg3, arg0, "0")
	_ = v11
	// line 443
	if arg3 != nil {
		goto L_0301
	}
	// line 442
	// line 446
	// line 111
	v12 := json.Unmarshal(v11, 2, 56, "0")
	_ = v12
	// line 447
	if v12 != nil {
		goto L_0301
	}
	// line 450
	goto L_0500
L_0500:
	// line 53
	// line 162
	goto L_0520
	// line 56
	v13 := proc.isAlivePlatform(56, "0")
	_ = v13
L_0520:
	// line 450
	if v13 != nil {
		goto L_0301
	}
	// line 451
	v14 := os.Remove(v10, 56, "0")
	_ = v14
	goto L_0301
L_053f:
	// line 454
	return
	// line 404
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.DiscoverLanguageServer
// Source: internal/engines/antigravity/connector/discovery.go:457 (VA: 0x1403a8040, Size: 64 bytes)
func DiscoverLanguageServer(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 457
	// line 458
	v1 := DiscoverLanguageServerContext(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	// line 457
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.DiscoverLanguageServerContext
// Source: internal/engines/antigravity/connector/discovery.go:463 (VA: 0x1403a8080, Size: 1152 bytes)
func DiscoverLanguageServerContext(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 463
	// line 464
	// line 463
	// line 464
	if arg1 != nil {
		goto L_0401
	}
	// line 467
	v1 := context.WithTimeout(arg0, arg1, 8000000000, arg3, arg4, arg5)
	_ = v1
	// line 468
	// line 471
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00ce
	}
	// line 74
	v2 := sync.runtime_SemacquireRWMutexR(v1, arg3, arg4, arg5)
	_ = v2
	// line 558
	// line 94
L_00ce:
	// line 472
	// line 473
	// line 474
	// line 475
	// line 94
	// line 120
	if arg4 >= nil {
		goto L_0170
	}
	// line 473
	// line 122
	v3 := v1.rUnlockSlow(arg4, arg3)
	_ = v3
	// line 558
	// line 476
	// line 558
	// line 476
	// line 478
	// line 481
L_0170:
	// line 476
	goto L_01b6
	v4 := time.Since(arg3, arg4)
	_ = v4
	// line 558
	// line 478
	// line 481
	// line 476
	// line 479
L_01b6:
	// line 476
	if 10000000000 == nil {
		goto L_025c
	}
	// line 478
	// line 479
	// line 481
	v5 := proc.MatchesStamp(10000000000, arg3, arg4)
	_ = v5
	// line 483
	if v5 != nil {
		goto L_01db
	}
	goto L_0200
L_01db:
	v6 := probeHTTPPortContext(v1, 300000000, arg4)
	_ = v6
L_0200:
	if v6 != nil {
		goto L_021f
	}
	// line 488
	v7 := InvalidateDiscoveryCache(300000000, arg4)
	_ = v7
	goto L_025c
L_021f:
	// line 484
	return
L_025c:
	// line 492
	var recv8 any
	v8 := recv8.DoChan("discover_language_server", 24, 300000000, arg4)
	_ = v8
	// line 558
	// line 560
	// line 557
	// line 558
	// line 560
	// line 557
	// line 560
	// line 562
	// line 561
	// line 564
	return
	// line 562
	return
	// line 559
	return
L_0401:
	// line 465
	return
	// line 564
	return
	// line 463
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.DiscoverLanguageServerContext.func1
// Source: internal/engines/antigravity/connector/discovery.go:492 (VA: 0x1403ab8c0, Size: 1920 bytes)
func _DiscoverLanguageServerContext_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 492
	// line 493
	v1 := context.WithTimeout(arg0, arg1, 8000000000, arg3, arg4, arg5)
	_ = v1
	// line 494
	// line 495
	v2 := QueryLanguageServerProcesses(v1, 8000000000, arg3, arg4, arg5)
	_ = v2
	// line 496
	if arg3 == nil {
		goto L_0155
	}
	// line 497
	if arg3 == nil {
		goto L_0098
	}
L_0098:
	// line 26
	v3 := fmt.errorf("failed querying processes: %w", 29, 8000000000, 1, arg5)
	_ = v3
	if v3 != nil {
		goto L_0101
	}
	// line 31
	// line 65
	// line 497
L_0101:
	return
L_0155:
	// line 499
	// line 503
	goto L_01d5
	// line 500
	return
L_01be:
	// line 503
L_01d5:
	// line 504
	// line 503
	// line 504
	// line 507
	// line 510
	v4 := ExtractCSRFToken(1, arg5)
	_ = v4
	// line 513
	goto L_029c
	// line 514
	v5 := discoverListeningPortContext(v1, 1, arg5)
	_ = v5
	// line 513
	// line 516
L_029c:
	if v5 > nil {
		goto L_03a8
	}
	// line 517
	v6 := DiscoverListeningPorts(v5, 1, arg5)
	_ = v6
	// line 518
	v7 := DefaultDaemonDiscoveryDir(v6, v5, 1, arg5)
	_ = v7
	v8 := ResolveDaemonHubInfo(v6, v5, v7)
	_ = v8
	goto L_06f3
	goto L_06f3
	// line 519
	v9 := probeHTTPPortContext(v1, 1000000000, v4)
	_ = v9
	if v9 != nil {
		goto L_06ab
	}
	// line 254
	// line 519
	goto L_06f3
	// line 257
	goto L_0708
L_03a8:
	// line 526
	v10 := DefaultDaemonDiscoveryDir(v5, v4)
	_ = v10
	v11 := ResolveDaemonHubInfo(1, v10)
	_ = v11
	goto L_03fd
	if 0 != nil {
		goto L_03ed
	}
	goto L_03fd
L_03ed:
	// line 527
	v12 := strings.TrimSpace(1, v10)
	_ = v12
L_03fd:
	// line 530
L_040f:
	if v5 <= nil {
		goto L_01be
	}
	goto L_04e4
	// line 505
	return
	// line 554
	return
L_04e4:
	// line 530
	// line 534
	// line 48
	v13 := proc.getProcessStampPlatform(v4)
	_ = v13
	// line 535
	// line 539
	// line 540
	// line 541
	// line 543
	// line 541
	goto L_058a
	// line 543
L_058a:
	// line 539
	// line 541
	// line 542
	// line 543
	// line 546
	var recv14 any
	v14 := recv14.Lock(48, v4)
	_ = v14
	// line 547
	goto L_05e7
L_05e7:
	// line 548
	// line 549
	v15 := time.Now(48, v4)
	_ = v15
	// line 550
	v16 := v15.Unlock(48, v4)
	_ = v16
	// line 552
	return
L_06ab:
	// line 522
	// line 520
	// line 521
	// line 522
	v17 := strings.TrimSpace(v4)
	_ = v17
L_06f3:
	// line 530
	goto L_040f
	// line 257
L_0708:
	// line 258
	goto L_06ab
	// line 519
	goto L_06f3
	return
	// line 492
	goto L_0000
	return
}
