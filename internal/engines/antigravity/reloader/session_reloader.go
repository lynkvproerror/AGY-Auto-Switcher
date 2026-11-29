// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/reloader/session_reloader.go).
package reloader

import (
	"as-auto-switcher/internal/engines/antigravity/connector"
	"as-auto-switcher/internal/platform/paths"
	"as-auto-switcher/internal/platform/proc"
	"as-auto-switcher/internal/platform/window"
	json_encoding "encoding/json"
	json "encoding/json/v2"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// SessionReloader size=80 bytes
type SessionReloader struct {
	mu               sync.RWMutex                               // +0x0
	PIDFinder        func() ([]int, error)                      // +0x18
	WindowFinder     func() ([]window.Handle, error)            // +0x20
	ProcessKiller    func(context.Context) error                // +0x28
	ServerDiscoverer func() (*connector.ServerInfo, error)      // +0x30
	Sleeper          func(context.Context, time.Duration) error // +0x38
	StoragePath      string                                     // +0x40
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.defaultOsTaskKill
// Source: internal/engines/antigravity/reloader/session_reloader.go:67 (VA: 0x1405e6b00, Size: 128 bytes)
func defaultOsTaskKill(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 67
	// line 68
	if arg1 == nil {
		goto L_002d
	}
	// line 69
	return
L_002d:
	// line 71
	v1 := proc.TerminateByName(arg0, arg1, "language_server", 15, arg4, arg5)
	_ = v1
	return
	// line 67
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.DefaultKillLanguageServer
// Source: internal/engines/antigravity/reloader/session_reloader.go:77 (VA: 0x1405e6b80, Size: 96 bytes)
func DefaultKillLanguageServer(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	// line 78
	return
	// line 77
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.defaultSleep
// Source: internal/engines/antigravity/reloader/session_reloader.go:81 (VA: 0x1405e6be0, Size: 224 bytes)
func defaultSleep(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 81
	// line 85
	// line 83
	// line 170
	v1 := time.NewTimer(arg2, arg1, arg3, arg4, arg5)
	_ = v1
	// line 82
	// line 83
	// line 85
	// line 82
	// line 85
	if v1 != nil {
		goto L_008f
	}
	// line 86
	return
L_008f:
	// line 84
	return
	// line 81
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.(*SessionReloader).RecycleLanguageServer
// Source: internal/engines/antigravity/reloader/session_reloader.go:99 (VA: 0x1405e6cc0, Size: 1664 bytes)
// Recovered signature: func(context.Context, time.Duration) error
func (r *SessionReloader) RecycleLanguageServer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 99
	// line 100
	if r == nil {
		goto L_01c7
	}
	// line 104
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0094
	}
	// line 100
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 105
	// line 133
	// line 148
L_0094:
	// line 105
	// line 106
	// line 107
	// line 108
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0105
	}
	// line 105
	// line 106
	// line 107
	// line 122
	v2 := r.rUnlockSlow(-1, arg2, arg3, r.ServerDiscoverer, r.Sleeper)
	_ = v2
	// line 133
	// line 110
	// line 133
	// line 113
	// line 148
	// line 116
L_0105:
	// line 110
	if r.ProcessKiller != nil {
		goto L_0111
	}
L_0111:
	// line 113
	if r.ServerDiscoverer != nil {
		goto L_011d
	}
L_011d:
	// line 116
	// line 113
	// line 116
	if r.Sleeper != nil {
		goto L_0139
	}
L_0139:
	// line 121
	// line 122
	v3 := connector.GetCachedServerInfo(v2, arg1, arg2, arg3, r.ServerDiscoverer, r.Sleeper)
	_ = v3
	if v3 == nil {
		goto L_017a
	}
	// line 123
	goto L_0180
	// line 122
	goto L_0180
L_017a:
L_0180:
	// line 125
	v4 := connector.QueryLanguageServerProcesses(arg3, r.ServerDiscoverer, r.Sleeper)
	_ = v4
	if arg3 != nil {
		goto L_01b3
	}
	// line 126
	goto L_05b1
L_01b3:
	// line 133
	// line 125
	goto L_01dc
L_01c7:
	// line 101
	v5 := arg3.RecycleLanguageServer(r.ServerDiscoverer)
	_ = v5
	return
L_01dc:
	// line 133
	// line 136
	v6 := connector.InvalidateDiscoveryCache(arg3, r.ServerDiscoverer)
	_ = v6
	// line 137
	v7 := connector.CleanupDaemonHubFilesForPIDs(v5)
	_ = v7
	// line 139
	if arg1 == nil {
		goto L_02e1
	}
	// line 140
	if arg1 == nil {
		goto L_0264
	}
	goto L_0267
L_0264:
L_0267:
	// line 26
	v8 := fmt.errorf("failed executing taskkill for language_server.exe: %w", 53, arg1, 1)
	_ = v8
	if v8 != nil {
		goto L_02d8
	}
	// line 31
	// line 65
	// line 140
L_02d8:
	return
L_02e1:
	// line 151
	// line 148
	// line 151
	// line 148
	if arg1 != nil {
		goto L_034f
	}
	// line 158
	// line 159
	if arg2 != nil {
		goto L_0348
	}
	// line 160
	return
L_0348:
	// line 159
	goto L_0360
L_034f:
	// line 152
	return
L_0358:
	// line 163
L_0360:
	// line 164
	if arg1 != nil {
		goto L_03cf
	}
	// line 167
	v9 := connector.InvalidateDiscoveryCache(2000000000)
	_ = v9
	// line 168
	// line 169
	if v9 == nil {
		goto L_0358
	}
	// line 170
	return
L_03cf:
	// line 165
	return
	// line 174
	if 0 == nil {
		goto L_049b
	}
	// line 175
	// line 174
	// line 175
	goto L_0412
	// line 174
L_0412:
	// line 175
	if 0 == nil {
		goto L_042f
	}
L_042f:
	// line 26
	v10 := fmt.errorf("%w: %v", 6, r.ServerDiscoverer, 2)
	_ = v10
	if v10 != nil {
		goto L_0492
	}
	// line 31
	// line 65
	// line 175
L_0492:
	return
L_049b:
	// line 181
	if 16 == nil {
		goto L_04aa
	}
	// line 184
	// line 177
	goto L_04af
L_04aa:
L_04af:
	// line 188
	if 16 == nil {
		goto L_04b7
	}
	// line 191
	// line 177
	goto L_04b9
L_04b7:
L_04b9:
	// line 26
	v11 := fmt.errorf("%w: invalid server info (pid=%d, port=%d)", 41, 3)
	_ = v11
	if v11 != nil {
		goto L_05a1
	}
	// line 31
	// line 65
	// line 177
L_05a1:
	return
L_05aa:
	// line 126
L_05b1:
	if 16 <= nil {
		goto L_0622
	}
	// line 127
	// line 128
	// line 126
	// line 128
	// line 126
	// line 128
	// line 126
	// line 128
	goto L_05aa
L_0622:
	// line 133
	// line 126
	goto L_01dc
	// line 99
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.FindAntigravityPIDs
// Source: internal/engines/antigravity/reloader/session_reloader.go:195 (VA: 0x1405e7340, Size: 640 bytes)
func FindAntigravityPIDs(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 195
	// line 196
	v1 := proc.FindProcesses("antigravity", 11, arg2, arg3, arg4, arg5)
	_ = v1
	// line 197
	if arg3 != nil {
		goto L_00f6
	}
	// line 196
	// line 200
	// line 201
	// line 202
	goto L_010c
L_00f6:
	// line 198
	return
L_0105:
	// line 202
L_010c:
	if 0 <= nil {
		goto L_0245
	}
	// line 203
	// line 202
	// line 203
	// line 202
	// line 203
	// line 202
	// line 203
	goto L_0105
	// line 204
	// line 205
	if 0 < 0 {
		goto L_01fa
	}
	goto L_021d
L_01fa:
L_021d:
	// line 202
	// line 203
	// line 202
	// line 205
	goto L_0105
L_0245:
	// line 208
	return
	// line 195
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.FindAntigravityWindows
// Source: internal/engines/antigravity/reloader/session_reloader.go:212 (VA: 0x1405e75c0, Size: 64 bytes)
func FindAntigravityWindows(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 212
	// line 213
	v1 := FindAntigravityPIDs(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 159
	v2 := window.findWindowsByPIDOrTitlePlatform(v1, arg2, "antigravity", 11, arg5)
	_ = v2
	// line 214
	return
	// line 212
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.EnsureAntigravityForeground
// Source: internal/engines/antigravity/reloader/session_reloader.go:218 (VA: 0x1405e7600, Size: 160 bytes)
func EnsureAntigravityForeground(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 218
	// line 219
	v1 := FindAntigravityWindows(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 220
	if arg3 != nil {
		goto L_001d
	}
L_001d:
	// line 221
	return
	// line 223
	// line 164
	// line 223
	// line 167
	// line 602
	var recv2 any
	v2 := recv2.Call(8, 1, arg4, arg5)
	_ = v2
	// line 223
	return
	// line 218
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.GetDefaultAppStoragePath
// Source: internal/engines/antigravity/reloader/session_reloader.go:236 (VA: 0x1405e76a0, Size: 512 bytes)
func GetDefaultAppStoragePath(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 236
	// line 237
	v1 := paths.AntigravityAppStoragePath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 238
	// line 771
	// line 241
	// line 237
	// line 242
	v2 := os.Getenv("APPDATA", 7, "0", arg3, arg4, arg5)
	_ = v2
	// line 243
	v3 := os.Getenv("ANTIGRAVITY_APP_STORAGE_PATH", 28, "0", arg3, arg4, arg5)
	_ = v3
	v4 := strings.TrimSpace(v3, "0", arg3, arg4, arg5)
	_ = v4
	// line 244
	goto L_00e0
	// line 56
	v5 := filepath.Clean(v2, "0", arg3, arg4, arg5)
	_ = v5
	// line 244
	// line 56
	v6 := filepath.Clean("0", arg3, arg4, arg5)
	_ = v6
	// line 244
	v7 := strings.EqualFold(v5, v6, arg4, arg5)
	_ = v7
L_00e0:
	if v7 == nil {
		goto L_00eb
	}
	goto L_0140
L_00eb:
	// line 245
	goto L_0140
	// line 56
	v8 := filepath.Clean(v1, v6, arg4, arg5)
	_ = v8
	// line 245
	// line 56
	v9 := filepath.Clean(v6, arg4, arg5)
	_ = v9
	// line 245
	v10 := strings.EqualFold(v8, v9, arg4, arg5)
	_ = v10
	goto L_0140
L_0140:
	// line 244
	if 0 != nil {
		goto L_0150
	}
	// line 249
	// line 244
	goto L_01c4
L_0150:
	// line 488
	v11 := os.tempDir(v1, v9, arg4, arg5)
	_ = v11
	// line 246
	// line 131
	v12 := filepath.join("app_", 4, arg4, arg5)
	_ = v12
	// line 246
	return
L_01c4:
	// line 249
	return
	// line 239
	return
	// line 236
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.SyncAppStorageToS
// Source: internal/engines/antigravity/reloader/session_reloader.go:262 (VA: 0x1405e78a0, Size: 2400 bytes)
func SyncAppStorageToS(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 262
	// line 264
	// line 263
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 264
	// line 263
	// line 269
	if arg4 == nil {
		goto L_0072
	}
	// line 272
	// line 269
	goto L_008a
L_0072:
	// line 270
	v2 := GetDefaultAppStoragePath(v1, arg3, arg4, arg5)
	_ = v2
	// line 272
	// line 289
L_008a:
	// line 272
	// line 277
	goto L_00ef
L_00ef:
	// line 278
	v3 := os.ReadFile(v2, 8, arg3, arg4, arg5)
	_ = v3
	if arg3 != nil {
		goto L_010f
	}
L_010f:
	// line 284
	// line 278
	goto L_01a1
	// line 111
	v4 := json.Unmarshal(v3, 8, arg5)
	_ = v4
	// line 279
	if v4 != nil {
		goto L_016f
	}
	// line 284
	// line 279
	goto L_01a1
L_016f:
	// line 281
	goto L_019e
L_019e:
L_01a1:
	// line 284
	// line 285
	goto L_01d6
L_01d6:
	// line 289
	goto L_024b
L_024b:
	// line 264
	// line 22
	if arg2 == nil {
		goto L_0269
	}
	// line 29
	goto L_0275
L_0269:
L_0275:
	// line 290
	goto L_02df
L_02df:
	// line 292
	// line 471
	v5 := filepath.Dir(v2, 35, 8, arg5)
	_ = v5
	// line 293
	v6 := os.MkdirAll(v5, 493, 35, 8, arg5)
	_ = v6
	if v6 == nil {
		goto L_0397
	}
	// line 294
	if v6 == nil {
		goto L_0326
	}
L_0326:
	// line 26
	v7 := fmt.errorf("failed creating storage directory: %w", 37, 493, 1, arg5)
	_ = v7
	if v7 != nil {
		goto L_038e
	}
	// line 31
	// line 65
	// line 294
L_038e:
	return
L_0397:
	// line 298
	v8 := os.CreateTemp(v5, "app_storage_tmp_*.json", 22, 1, arg5)
	_ = v8
	// line 299
	// line 300
	// line 26
	v9 := fmt.errorf("failed creating temp file for app_storage: %w", 45, "app_storage_tmp_*.json", 1, arg5)
	_ = v9
	if v9 != nil {
		goto L_0438
	}
	// line 31
	// line 65
	// line 300
L_0438:
	return
	// line 298
	// line 63
	// line 302
	// line 304
	// line 63
	// line 125
	// line 126
	// line 127
	// line 305
	// line 170
	// line 171
	// line 306
	var recv10 any
	v10 := recv10.Encode(1, 8, arg5)
	_ = v10
	if v10 == nil {
		goto L_05da
	}
	// line 24
	// line 307
	// line 24
	var recv11 any
	v11 := recv11.close(16, 1, 8, arg5)
	_ = v11
	// line 308
	v12 := os.Remove(16, 1, 8, arg5)
	_ = v12
	// line 309
	// line 306
	// line 309
	if v10 == nil {
		goto L_055e
	}
	goto L_0561
L_055e:
L_0561:
	// line 26
	v13 := fmt.errorf("failed encoding app_storage: %w", 31, v10, 1, arg5)
	_ = v13
	if v13 != nil {
		goto L_05d1
	}
	// line 31
	// line 65
	// line 309
L_05d1:
	return
L_05da:
	// line 313
	var recv14 any
	v14 := recv14.Sync(16, 1, arg5)
	_ = v14
	if v14 == nil {
		goto L_06ba
	}
	// line 24
	// line 314
	// line 24
	var recv15 any
	v15 := recv15.close(16, 1, arg5)
	_ = v15
	// line 315
	v16 := os.Remove(16, 1, arg5)
	_ = v16
	// line 316
	// line 313
	// line 316
	if v14 == nil {
		goto L_063e
	}
	goto L_0641
L_063e:
L_0641:
	// line 26
	v17 := fmt.errorf("failed fsyncing temp app_storage: %w", 36, v14, 1, arg5)
	_ = v17
	if v17 != nil {
		goto L_06b1
	}
	// line 31
	// line 65
	// line 316
L_06b1:
	return
L_06ba:
	// line 24
	var recv18 any
	v18 := recv18.close(16, 1, arg5)
	_ = v18
	// line 318
	if v18 != nil {
		goto L_06da
	}
	goto L_07eb
L_06da:
	// line 24
	// line 319
	v19 := os.Remove(1, arg5)
	_ = v19
	// line 320
	// line 318
	// line 320
	if 0 == nil {
		goto L_0712
	}
	goto L_0715
L_0712:
L_0715:
	// line 26
	v20 := fmt.errorf("failed closing temp app_storage: %w", 35, 1, arg5)
	_ = v20
	if v20 != nil {
		goto L_0785
	}
	// line 31
	// line 65
	// line 320
L_0785:
	return
	// line 273
	return
	// line 265
	return
L_07bc:
	// line 438
	// line 332
	v21 := time.Sleep(50000000, 1, arg5)
	_ = v21
	// line 327
L_07eb:
	// line 328
	// line 438
	v22 := os.rename(v2, 1, arg5)
	_ = v22
	// line 329
	if v22 != nil {
		goto L_07bc
	}
	// line 330
	return
	// line 327
	// line 336
	v23 := os.Remove(v2, 1, arg5)
	_ = v23
	// line 438
	v24 := os.rename(v2, 1, arg5)
	_ = v24
	// line 337
	if v24 == nil {
		goto L_0915
	}
	// line 341
	v25 := os.Remove(v2, 1, arg5)
	_ = v25
	// line 342
	if v2 == nil {
		goto L_089c
	}
L_089c:
	// line 26
	v26 := fmt.errorf("failed moving temp app_storage to target after retries: %w", 58, 1, arg5)
	_ = v26
	if v26 != nil {
		goto L_090c
	}
	// line 31
	// line 65
	// line 342
L_090c:
	return
L_0915:
	// line 338
	return
	// line 262
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.ReadAppStorageLastLogin
// Source: internal/engines/antigravity/reloader/session_reloader.go:353 (VA: 0x1405e8200, Size: 704 bytes)
func ReadAppStorageLastLogin(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 353
	// line 354
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 355
	// line 356
	v2 := GetDefaultAppStoragePath(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 358
	// line 362
	v3 := os.ReadFile(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 363
	if arg3 != nil {
		goto L_0071
	}
	// line 362
	// line 363
	v4 := strings.TrimSpace(v3, arg3, arg4, arg5)
	_ = v4
L_0071:
	// line 364
	return
	// line 367
	// line 111
	v5 := json.Unmarshal(v3, arg2, 8, arg5)
	_ = v5
	// line 368
	if v5 != nil {
		goto L_0107
	}
L_0107:
	// line 369
	return
	// line 373
	// line 374
	v6 := strings.TrimSpace(35, arg5)
	_ = v6
	v7 := strings.ToLower(v6, 35, arg5)
	_ = v7
	goto L_0159
L_0159:
	// line 376
	// line 377
	// line 376
	// line 377
	// line 378
	// line 379
	v8 := new(bool)
	_ = v8
	// line 377
	goto L_0258
	// line 381
	// line 382
	v9 := new(bool)
	_ = v9
	v10 := strings.TrimSpace(35)
	_ = v10
	v11 := strconv.ParseBool(v10, 35)
	_ = v11
	// line 377
	// line 382
	goto L_0258
	// line 377
	goto L_0258
	goto L_0258
L_0258:
	// line 387
	return
	// line 359
	return
	// line 353
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.(*SessionReloader).ReadAppStorageLastLogin
// Source: internal/engines/antigravity/reloader/session_reloader.go:391 (VA: 0x1405e84c0, Size: 96 bytes)
// Recovered signature: func() (AppStorageLoginInfo, error)
func (r *SessionReloader) ReadAppStorageLastLogin(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 391
	// line 393
	if r == nil {
		goto L_001d
	}
	// line 394
	goto L_0021
L_001d:
L_0021:
	// line 396
	v1 := ReadAppStorageLastLogin(arg3, arg4, arg5)
	_ = v1
	return
	// line 391
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.(*SessionReloader).SyncAppStorageToS
// Source: internal/engines/antigravity/reloader/session_reloader.go:400 (VA: 0x1405e8520, Size: 128 bytes)
// Recovered signature: func(string, bool) error
func (r *SessionReloader) SyncAppStorageToS(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 400
	// line 402
	if r == nil {
		goto L_0022
	}
	// line 403
	goto L_0026
L_0022:
L_0026:
	// line 405
	v1 := SyncAppStorageToS(arg1, arg2, arg3, arg5)
	_ = v1
	return
	// line 400
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/reloader.(*SessionReloader).ReloadAntigravitySession
// Source: internal/engines/antigravity/reloader/session_reloader.go:422 (VA: 0x1405e85a0, Size: 128 bytes)
// Recovered signature: func(context.Context, *connector.Client, bool) error
func (r *SessionReloader) ReloadAntigravitySession(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 422
	// line 423
	v1 := r.RecycleLanguageServer(arg1, arg2, 2000000000, arg4, arg5)
	_ = v1
	return
	// line 422
	goto L_0000
	return
}
