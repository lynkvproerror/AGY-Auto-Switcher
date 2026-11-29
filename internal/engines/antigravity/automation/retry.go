// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/automation/retry.go).
package automation

import (
	"as-auto-switcher/internal/engines/antigravity/connector"
	"as-auto-switcher/internal/engines/antigravity/continuation"
	"as-auto-switcher/internal/engines/antigravity/reloader"
	"as-auto-switcher/internal/engines/antigravity/telemetry"
	"as-auto-switcher/internal/platform/paths"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// RetryCoordinator size=288 bytes
type RetryCoordinator struct {
	clientProvider    func(context.Context) (*connector.Client, error) // +0x0
	conversationsFn   func(context.Context) ([]string, error)          // +0x8
	modelResolverFn   func(string) string                              // +0x10
	onSwitchNeeded    func(context.Context, string)                    // +0x18
	onSwitchWithModel func(context.Context, string, string, string)    // +0x20
	onStatusEvent     func(StatusCode, string, any)                    // +0x28
	onTosDetected     func(string, string)                             // +0x30
	onTurnCompleted   func(string)                                     // +0x38
	sendGuard         func(context.Context, func() error) error        // +0x40
	sleeper           func(context.Context, time.Duration) error       // +0x48
	awaitTimeout      time.Duration                                    // +0x50
	rescanInterval    time.Duration                                    // +0x58
	mu                sync.Mutex                                       // +0x60
	recoveries        map[string]*recovery                             // +0x68
	failedAttempts    map[string]int                                   // +0x70
	seenEvents        map[string]bool                                  // +0x78
	seenCLISteps      map[string]int                                   // +0x80
	activeStreams     map[string]*subscription                         // +0x88
	preSwitchSkip     map[string]bool                                  // +0x90
	cliDataDir        string                                           // +0x98
	lastSwitchAtFn    func() time.Time                                 // +0xa8
	cliRunningFn      func() bool                                      // +0xb0
	modelCacheFn      func(string, string, string)                     // +0xb8
	activeModelName   string                                           // +0xc0
	currentEmail      string                                           // +0xd0
	currentTier       string                                           // +0xe0
	freeChecker       func(string) bool                                // +0xf0
	generation        uint64                                           // +0xf8
	ctx               context.Context                                  // +0x100
	cancel            context.CancelFunc                               // +0x110
	running           atomic.Bool                                      // +0x118
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetCLIDataDir
// Source: internal/engines/antigravity/automation/retry.go:106 (VA: 0x1409dc200, Size: 224 bytes)
// Recovered signature: func(string)
func (r *RetryCoordinator) SetCLIDataDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 106
	// line 63
	// line 46
	// line 63
	// line 107
	// line 63
	// line 70
	// line 108
	v1 := strings.TrimSpace(arg1, arg2, 1, r, arg5)
	_ = v1
	r.cliDataDir = v1
	// line 109
	// line 65
	// line 194
	// line 195
	// line 198
	// line 110
	return
	// line 106
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetLastSwitchTimeProvider
// Source: internal/engines/antigravity/automation/retry.go:113 (VA: 0x1409dc2e0, Size: 192 bytes)
// Recovered signature: func(func() time.Time)
func (r *RetryCoordinator) SetLastSwitchTimeProvider(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 113
	// line 46
	// line 63
	// line 114
	// line 63
	// line 46
	// line 70
	// line 198
	// line 115
	r.lastSwitchAtFn = arg1
	// line 116
	// line 65
	// line 194
	// line 195
	// line 198
	// line 117
	return
	// line 113
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetCLIRunningChecker
// Source: internal/engines/antigravity/automation/retry.go:120 (VA: 0x1409dc3a0, Size: 192 bytes)
// Recovered signature: func(func() bool)
func (r *RetryCoordinator) SetCLIRunningChecker(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 120
	// line 46
	// line 63
	// line 121
	// line 63
	// line 46
	// line 70
	// line 198
	// line 122
	r.cliRunningFn = arg1
	// line 123
	// line 65
	// line 194
	// line 195
	// line 198
	// line 124
	return
	// line 120
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetModelCacheHook
// Source: internal/engines/antigravity/automation/retry.go:127 (VA: 0x1409dc460, Size: 192 bytes)
// Recovered signature: func(func(string, string, string))
func (r *RetryCoordinator) SetModelCacheHook(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 127
	// line 46
	// line 63
	// line 128
	// line 63
	// line 46
	// line 70
	// line 198
	// line 129
	r.modelCacheFn = arg1
	// line 130
	// line 65
	// line 194
	// line 195
	// line 198
	// line 131
	return
	// line 127
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).effectiveCLIDataDirLocked
// Source: internal/engines/antigravity/automation/retry.go:133 (VA: 0x1409dc520, Size: 160 bytes)
// Recovered signature: func() string
func (r *RetryCoordinator) effectiveCLIDataDirLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 133
	// line 134
	// line 771
	// line 137
	v1 := os.Getenv("ANTIGRAVITY_CLI_LIVE_QA", 23, "0", arg3, arg4, arg5)
	_ = v1
	// line 138
	return
	// line 140
	v2 := paths.AntigravityCLIDataDir("0", arg3, arg4, arg5)
	_ = v2
	return
	// line 134
	// line 135
	return
	// line 133
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).effectiveCLIDataDir
// Source: internal/engines/antigravity/automation/retry.go:143 (VA: 0x1409dc5c0, Size: 224 bytes)
// Recovered signature: func() string
func (r *RetryCoordinator) effectiveCLIDataDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 143
	// line 63
	// line 144
	// line 63
	if 1 != nil {
		goto L_004d
	}
	// line 46
	// line 70
	// line 145
L_004d:
	// line 146
	v1 := r.effectiveCLIDataDirLocked(arg1, arg3, arg4, arg5)
	_ = v1
	return
	return
	// line 143
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).effectiveCLIDataDir.deferwrap1
// Source: internal/engines/antigravity/automation/retry.go:145 (VA: 0x1409e7d60, Size: 64 bytes)
func _RetryCoordinator_effectiveCLIDataDir_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 145
	// line 65
	// line 194
	// line 195
	// line 198
	// line 145
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).isCLIRunning
// Source: internal/engines/antigravity/automation/retry.go:149 (VA: 0x1409dc6a0, Size: 192 bytes)
// Recovered signature: func() bool
func (r *RetryCoordinator) isCLIRunning(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 149
	// line 46
	// line 63
	// line 150
	// line 63
	// line 46
	// line 70
	// line 198
	// line 151
	// line 152
	// line 65
	// line 194
	// line 195
	// line 151
	// line 198
	// line 153
	if r.cliRunningFn != nil {
		goto L_0082
	}
	goto L_008a
L_0082:
L_008a:
	return
	// line 149
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).defaultResolveConversationModel
// Source: internal/engines/antigravity/automation/retry.go:156 (VA: 0x1409dc760, Size: 288 bytes)
// Recovered signature: func(string) string
func (r *RetryCoordinator) defaultResolveConversationModel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 156
	// line 158
	// line 157
	v1 := r.effectiveCLIDataDir(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 158
	// line 159
	// line 131
	v2 := filepath.join(v1, 2, arg3, arg4, arg5)
	_ = v2
	// line 160
	v3 := continuation.ExtractConversationModelMetadata(v2, arg1, arg2, arg4, arg5)
	_ = v3
	// line 161
	if arg2 != nil {
		goto L_00d4
	}
	// line 164
	// line 771
	// line 169
	v4 := os.Getenv("ANTIGRAVITY_CLI_LIVE_QA", 23, arg1, arg2, arg4, arg5)
	_ = v4
	// line 170
	return
	// line 172
	v5 := reloader.ExtractConversationModelEnum(arg1, arg2, arg4, arg5)
	_ = v5
	return
	// line 165
	return
L_00d4:
	// line 162
	return
	// line 156
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetConversationModelResolver
// Source: internal/engines/antigravity/automation/retry.go:176 (VA: 0x1409dc880, Size: 192 bytes)
// Recovered signature: func(func(string) string)
func (r *RetryCoordinator) SetConversationModelResolver(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 176
	// line 46
	// line 63
	// line 177
	// line 63
	// line 46
	// line 70
	// line 198
	// line 178
	r.modelResolverFn = arg1
	// line 179
	// line 65
	// line 194
	// line 195
	// line 198
	// line 180
	return
	// line 176
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetSwitchWithModelHandler
// Source: internal/engines/antigravity/automation/retry.go:184 (VA: 0x1409dc940, Size: 192 bytes)
// Recovered signature: func(func(context.Context, string, string, string))
func (r *RetryCoordinator) SetSwitchWithModelHandler(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 184
	// line 46
	// line 63
	// line 185
	// line 63
	// line 46
	// line 70
	// line 198
	// line 186
	r.onSwitchWithModel = arg1
	// line 187
	// line 65
	// line 194
	// line 195
	// line 198
	// line 188
	return
	// line 184
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).resolveConversationModel
// Source: internal/engines/antigravity/automation/retry.go:190 (VA: 0x1409dca00, Size: 288 bytes)
// Recovered signature: func(string) string
func (r *RetryCoordinator) resolveConversationModel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 190
	// line 63
	// line 46
	// line 63
	// line 191
	// line 63
	// line 46
	// line 70
	// line 196
	// line 192
	// line 196
	// line 198
	// line 192
	// line 193
	// line 194
	// line 65
	// line 194
	// line 195
	// line 192
	// line 198
	// line 200
	// line 196
	// line 195
	// line 200
	// line 195
	if r.modelResolverFn == nil {
		goto L_00dd
	}
	// line 196
	v1 := strings.TrimSpace(arg1, arg2, r.modelResolverFn)
	_ = v1
	// line 200
L_00dd:
	v2 := strings.TrimSpace(r.activeModelName, arg2, r.modelResolverFn)
	_ = v2
	return
	// line 197
	return
	// line 190
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).invokeSwitch
// Source: internal/engines/antigravity/automation/retry.go:203 (VA: 0x1409dcb20, Size: 512 bytes)
// Recovered signature: func(context.Context, string, string, string)
func (r *RetryCoordinator) invokeSwitch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 203
	// line 63
	// line 46
	// line 63
	// line 204
	// line 63
	if 1 != nil {
		goto L_00c6
	}
	// line 46
	// line 70
	// line 209
	// line 205
	// line 209
	// line 198
L_00c6:
	// line 205
	// line 206
	// line 207
	// line 65
	// line 63
	// line 194
	// line 195
	if 1 == nil {
		goto L_0141
	}
	// line 205
	// line 206
	// line 198
	// line 209
	// line 208
	// line 212
L_0141:
	// line 208
	if r.onSwitchWithModel != nil {
		goto L_0169
	}
	// line 212
	if r.onSwitchNeeded == nil {
		goto L_0163
	}
	// line 213
L_0163:
	// line 215
	return
L_0169:
	// line 209
	// line 63
	// line 209
	// line 210
	return
	// line 203
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetAwaitTimeout
// Source: internal/engines/antigravity/automation/retry.go:218 (VA: 0x1409dcd20, Size: 160 bytes)
// Recovered signature: func(time.Duration)
func (r *RetryCoordinator) SetAwaitTimeout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 218
	// line 46
	// line 63
	// line 219
	// line 63
	// line 46
	// line 70
	// line 198
	// line 220
	r.awaitTimeout = arg1
	// line 221
	// line 65
	// line 194
	// line 195
	// line 198
	// line 222
	return
	// line 218
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetRescanInterval
// Source: internal/engines/antigravity/automation/retry.go:225 (VA: 0x1409dcdc0, Size: 160 bytes)
// Recovered signature: func(time.Duration)
func (r *RetryCoordinator) SetRescanInterval(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 225
	// line 46
	// line 63
	// line 226
	// line 63
	// line 46
	// line 70
	// line 198
	// line 227
	r.rescanInterval = arg1
	// line 228
	// line 65
	// line 194
	// line 195
	// line 198
	// line 229
	return
	// line 225
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).defaultScanConversations
// Source: internal/engines/antigravity/automation/retry.go:230 (VA: 0x1409dce60, Size: 544 bytes)
// Recovered signature: func(context.Context) ([]string, error)
func (r *RetryCoordinator) defaultScanConversations(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 230
	// line 231
	if arg2 != nil {
		goto L_010a
	}
	// line 771
	// line 236
	// line 237
	return
	// line 239
	v1 := time.Now(arg5)
	_ = v1
	v2 := reloader.ScanActiveConversations(v1)
	_ = v2
	// line 240
	if 0 != nil {
		goto L_00b6
	}
	// line 239
	// line 246
	// line 247
	goto L_0126
L_00b6:
	// line 239
	// line 241
	v3 := errors.Is()
	_ = v3
	if v3 == nil {
		goto L_00f4
	}
	// line 242
	return
L_00f4:
	// line 244
	return
L_010a:
	// line 232
	return
L_011c:
	// line 247
L_0126:
	if 0 <= nil {
		goto L_01cd
	}
	// line 249
	// line 248
	// line 249
	if 0 >= arg7 {
		goto L_018d
	}
	// line 247
	// line 249
	// line 247
	// line 249
	// line 247
L_018d:
	// line 249
	goto L_011c
	// line 248
	goto L_011c
L_01cd:
	// line 252
	return
	// line 230
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetConversationsScanner
// Source: internal/engines/antigravity/automation/retry.go:259 (VA: 0x1409dd080, Size: 192 bytes)
// Recovered signature: func(func(context.Context) ([]string, error))
func (r *RetryCoordinator) SetConversationsScanner(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 259
	// line 46
	// line 63
	// line 260
	// line 63
	// line 46
	// line 70
	// line 198
	// line 261
	r.conversationsFn = arg1
	// line 262
	// line 65
	// line 194
	// line 195
	// line 198
	// line 263
	return
	// line 259
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetSleeper
// Source: internal/engines/antigravity/automation/retry.go:266 (VA: 0x1409dd140, Size: 192 bytes)
// Recovered signature: func(func(context.Context, time.Duration) error)
func (r *RetryCoordinator) SetSleeper(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 266
	// line 46
	// line 63
	// line 267
	// line 63
	// line 46
	// line 70
	// line 198
	// line 268
	r.sleeper = arg1
	// line 269
	// line 65
	// line 194
	// line 195
	// line 198
	// line 270
	return
	// line 266
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetSendGuard
// Source: internal/engines/antigravity/automation/retry.go:271 (VA: 0x1409dd200, Size: 192 bytes)
// Recovered signature: func(func(context.Context, func() error) error)
func (r *RetryCoordinator) SetSendGuard(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 271
	// line 46
	// line 63
	// line 272
	// line 63
	// line 46
	// line 70
	// line 198
	// line 273
	r.sendGuard = arg1
	// line 274
	// line 65
	// line 194
	// line 195
	// line 198
	// line 275
	return
	// line 271
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetModelName
// Source: internal/engines/antigravity/automation/retry.go:276 (VA: 0x1409dd2c0, Size: 224 bytes)
// Recovered signature: func(string)
func (r *RetryCoordinator) SetModelName(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 276
	// line 46
	// line 63
	// line 277
	// line 63
	// line 46
	// line 63
	// line 70
	// line 278
	// line 198
	// line 278
	r.activeModelName = arg1
	// line 279
	// line 65
	// line 194
	// line 195
	// line 198
	// line 280
	return
	// line 276
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetCurrentEmail
// Source: internal/engines/antigravity/automation/retry.go:281 (VA: 0x1409dd3a0, Size: 352 bytes)
// Recovered signature: func(string)
func (r *RetryCoordinator) SetCurrentEmail(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 281
	// line 63
	// line 281
	// line 63
	// line 282
	// line 63
	// line 46
	// line 70
	// line 284
	// line 283
	// line 284
	// line 283
	// line 284
	v1 := strings.EqualFold(r.currentEmail, arg1, arg2, _RetryCoordinator_SetCurrentEmail_deferwrap1, arg5)
	_ = v1
	if v1 != nil {
		goto L_010b
	}
	// line 285
	// line 286
	v2 := r.invalidateLocked(arg1, arg2, _RetryCoordinator_SetCurrentEmail_deferwrap1, arg5)
	_ = v2
	// line 288
	goto L_00fc
	// line 289
	// line 288
	// line 289
L_00fc:
	// line 288
	r.currentEmail = arg1
	// line 289
L_010b:
	// line 291
	return
	return
	// line 281
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetCurrentEmail.deferwrap1
// Source: internal/engines/antigravity/automation/retry.go:283 (VA: 0x1409e7da0, Size: 64 bytes)
func _RetryCoordinator_SetCurrentEmail_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 283
	// line 65
	// line 194
	// line 195
	// line 198
	// line 283
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetCurrentTier
// Source: internal/engines/antigravity/automation/retry.go:293 (VA: 0x1409dd500, Size: 224 bytes)
// Recovered signature: func(string)
func (r *RetryCoordinator) SetCurrentTier(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 293
	// line 63
	// line 46
	// line 63
	// line 294
	// line 63
	// line 70
	// line 295
	v1 := strings.TrimSpace(arg1, arg2, 1, r, arg5)
	_ = v1
	r.currentTier = v1
	// line 296
	// line 65
	// line 194
	// line 195
	// line 198
	// line 297
	return
	// line 293
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetAccountFreeChecker
// Source: internal/engines/antigravity/automation/retry.go:299 (VA: 0x1409dd5e0, Size: 192 bytes)
// Recovered signature: func(func(string) bool)
func (r *RetryCoordinator) SetAccountFreeChecker(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 299
	// line 46
	// line 63
	// line 300
	// line 63
	// line 46
	// line 70
	// line 198
	// line 301
	r.freeChecker = arg1
	// line 302
	// line 65
	// line 194
	// line 195
	// line 198
	// line 303
	return
	// line 299
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetTosDetectedHandler
// Source: internal/engines/antigravity/automation/retry.go:306 (VA: 0x1409dd6a0, Size: 192 bytes)
// Recovered signature: func(func(string, string))
func (r *RetryCoordinator) SetTosDetectedHandler(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 306
	// line 46
	// line 63
	// line 307
	// line 63
	// line 46
	// line 70
	// line 198
	// line 308
	r.onTosDetected = arg1
	// line 309
	// line 65
	// line 194
	// line 195
	// line 198
	// line 310
	return
	// line 306
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SetTurnCompletedHandler
// Source: internal/engines/antigravity/automation/retry.go:313 (VA: 0x1409dd760, Size: 192 bytes)
// Recovered signature: func(func(string))
func (r *RetryCoordinator) SetTurnCompletedHandler(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 313
	// line 46
	// line 63
	// line 314
	// line 63
	// line 46
	// line 70
	// line 198
	// line 315
	r.onTurnCompleted = arg1
	// line 316
	// line 65
	// line 194
	// line 195
	// line 198
	// line 317
	return
	// line 313
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).Reset
// Source: internal/engines/antigravity/automation/retry.go:324 (VA: 0x1409dd820, Size: 448 bytes)
// Recovered signature: func()
func (r *RetryCoordinator) Reset(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 324
	// line 63
	// line 324
	// line 63
	// line 325
	// line 63
	if 1 != nil {
		goto L_0058
	}
	// line 46
	// line 70
	// line 326
L_0058:
	// line 319
	// line 327
	// line 319
	goto L_00d8
	// line 320
	// line 319
L_00d8:
	// line 322
	goto L_0112
L_0112:
	// line 328
	goto L_0146
L_0146:
	// line 329
	goto L_017a
L_017a:
	// line 330
	return
	return
	// line 324
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).Reset.deferwrap1
// Source: internal/engines/antigravity/automation/retry.go:326 (VA: 0x1409e7de0, Size: 64 bytes)
func _RetryCoordinator_Reset_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 326
	// line 65
	// line 194
	// line 195
	// line 198
	// line 326
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).pruneSeenCLIStepsLocked
// Source: internal/engines/antigravity/automation/retry.go:333 (VA: 0x1409dd9e0, Size: 672 bytes)
// Recovered signature: func()
func (r *RetryCoordinator) pruneSeenCLIStepsLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 333
	// line 334
	if r.seenCLISteps == nil {
		goto L_002e
	}
	goto L_0030
L_002e:
L_0030:
	if 0 <= 256 {
		goto L_00e2
	}
	// line 337
	if r.seenCLISteps == nil {
		goto L_004a
	}
	goto L_004c
L_004a:
L_004c:
	// line 334
	// line 337
	if 0 > 2 {
		goto L_007a
	}
	goto L_0093
L_007a:
	// line 338
L_0093:
	goto L_0119
L_00e2:
	// line 335
	return
L_00eb:
	// line 339
	// line 338
L_0119:
	// line 339
	// line 338
	// line 339
	// line 338
	// line 339
	if arg6 > 2 {
		goto L_0177
	}
	// line 338
	// line 339
	goto L_01ac
L_0177:
L_01ac:
	goto L_00eb
	// line 338
	// line 341
	// line 338
	// line 341
	v1 := sort.Strings(2, 1)
	_ = v1
	// line 342
	// line 343
	goto L_0260
L_021c:
	// line 344
	// line 343
L_0260:
	if 0 < 2 {
		goto L_021c
	}
	// line 346
	return
	// line 333
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).freezeCLIStepWatermarksLocked
// Source: internal/engines/antigravity/automation/retry.go:348 (VA: 0x1409ddc80, Size: 512 bytes)
// Recovered signature: func()
func (r *RetryCoordinator) freezeCLIStepWatermarksLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 348
	// line 350
	// line 349
	v1 := r.effectiveCLIDataDirLocked(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 350
	// line 353
	// line 131
	v2 := filepath.join(v1, 2, arg3, arg4, arg5)
	_ = v2
	// line 353
	v3 := continuation.SnapshotMaxCLIStepIndices(v2, 2, arg3, arg4, arg5)
	_ = v3
	// line 354
	if v3 == nil {
		goto L_0074
	}
	goto L_0076
L_0074:
L_0076:
	if 0 == nil {
		goto L_011f
	}
	// line 357
	if r.seenCLISteps != 0 {
		goto L_00ec
	}
	// line 353
	// line 354
	// line 358
	if v3 == nil {
		goto L_00a2
	}
	goto L_00a4
L_00a2:
L_00a4:
	goto L_00e0
L_00e0:
	// line 360
L_00ec:
	goto L_013b
L_011f:
	// line 355
	return
	// line 351
	return
L_0131:
	// line 360
L_013b:
	// line 361
	// line 360
	// line 361
	if r.seenCLISteps == nil {
		goto L_0196
	}
L_0196:
	// line 362
	goto L_0131
	// line 365
	v4 := r.pruneSeenCLIStepsLocked(r.seenCLISteps, arg5)
	_ = v4
	// line 366
	return
	// line 348
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).invalidateLocked
// Source: internal/engines/antigravity/automation/retry.go:368 (VA: 0x1409dde80, Size: 640 bytes)
// Recovered signature: func()
func (r *RetryCoordinator) invalidateLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 368
	// line 319
	// line 369
	// line 319
	// line 370
	// line 319
	goto L_0079
	// line 320
	// line 319
L_0079:
	// line 322
	goto L_00b2
L_00b2:
	// line 371
	goto L_00e6
L_00e6:
	// line 372
	goto L_011a
L_011a:
	// line 375
	v1 := r.freezeCLIStepWatermarksLocked(r.recoveries, arg3, arg4, arg5)
	_ = v1
	// line 378
	if r.activeStreams == nil {
		goto L_013f
	}
	goto L_0141
L_013f:
L_0141:
	goto L_017d
L_017d:
	// line 379
	goto L_0233
	// line 380
	// line 381
	// line 382
	// line 379
L_0233:
	// line 384
	return
	// line 368
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).InvalidateSession
// Source: internal/engines/antigravity/automation/retry.go:388 (VA: 0x1409de100, Size: 192 bytes)
// Recovered signature: func()
func (r *RetryCoordinator) InvalidateSession(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 388
	// line 63
	// line 389
	// line 63
	if 1 != nil {
		goto L_004a
	}
	// line 46
	// line 70
	// line 390
L_004a:
	// line 391
	v1 := r.invalidateLocked(arg1, arg3, arg4, arg5)
	_ = v1
	// line 392
	return
	return
	// line 388
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).InvalidateSession.deferwrap1
// Source: internal/engines/antigravity/automation/retry.go:390 (VA: 0x1409e7e20, Size: 64 bytes)
func _RetryCoordinator_InvalidateSession_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 390
	// line 65
	// line 194
	// line 195
	// line 198
	// line 390
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).GetRecoveryAttempts
// Source: internal/engines/antigravity/automation/retry.go:393 (VA: 0x1409de1c0, Size: 352 bytes)
// Recovered signature: func() int
func (r *RetryCoordinator) GetRecoveryAttempts(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 393
	// line 63
	// line 394
	// line 63
	if 1 != nil {
		goto L_0061
	}
	// line 46
	// line 70
	// line 395
L_0061:
	// line 397
	goto L_00f9
	// line 398
	// line 397
	// line 398
L_00f9:
	// line 397
	// line 402
	return
	return
	// line 393
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).GetRecoveryAttempts.deferwrap1
// Source: internal/engines/antigravity/automation/retry.go:395 (VA: 0x1409e7e60, Size: 64 bytes)
func _RetryCoordinator_GetRecoveryAttempts_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 395
	// line 65
	// line 194
	// line 195
	// line 198
	// line 395
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).IsRecovering
// Source: internal/engines/antigravity/automation/retry.go:404 (VA: 0x1409de320, Size: 224 bytes)
// Recovered signature: func() bool
func (r *RetryCoordinator) IsRecovering(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 404
	// line 63
	// line 405
	// line 63
	if 1 != nil {
		goto L_004c
	}
	// line 46
	// line 70
	// line 406
L_004c:
	// line 407
	if r.recoveries == nil {
		goto L_007e
	}
	goto L_0080
L_007e:
L_0080:
	return
	return
	// line 404
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).IsRecovering.deferwrap1
// Source: internal/engines/antigravity/automation/retry.go:406 (VA: 0x1409e7ea0, Size: 64 bytes)
func _RetryCoordinator_IsRecovering_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 406
	// line 65
	// line 194
	// line 195
	// line 198
	// line 406
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).IsRunning
// Source: internal/engines/antigravity/automation/retry.go:409 (VA: 0x1409de400, Size: 32 bytes)
// Recovered signature: func() bool
func (r *RetryCoordinator) IsRunning(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 409
	// line 19
	// line 409
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).HandleAgentStateUpdate
// Source: internal/engines/antigravity/automation/retry.go:414 (VA: 0x1409de420, Size: 4672 bytes)
// Recovered signature: func(context.Context, connector.AgentStateUpdate) error
func (r *RetryCoordinator) HandleAgentStateUpdate(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 414
	// line 63
	// line 414
	v1 := new(struct{})
	_ = v1
	// line 46
	// line 414
	// line 415
	// line 63
	// line 70
	// line 416
	// line 198
	// line 431
	// line 416
	// line 417
	// line 418
	// line 419
	// line 65
	// line 194
	// line 195
	// line 198
	// line 421
	v2 := telemetry.NormalizeTier(r.currentTier, r, r.currentEmail)
	_ = v2
	goto L_01c4
L_01c4:
	// line 422
	if 0 == nil {
		goto L_01cc
	}
	goto L_0200
L_01cc:
	v3 := telemetry.NormalizeTier(r.currentTier, r.currentEmail)
	_ = v3
	goto L_01f7
L_01f7:
	// line 426
L_0200:
	// line 422
	if 0 == nil {
		goto L_0225
	}
	if r.freeChecker == nil {
		goto L_0225
	}
	// line 423
	// line 426
L_0225:
	// line 46
	// line 63
	// line 70
	// line 460
	// line 19
	// line 427
	if r.running != nil {
		goto L_0272
	}
	goto L_02a0
L_0272:
	// line 194
	// line 427
	// line 460
L_02a0:
	// line 427
	// line 428
	// line 65
	// line 194
	// line 195
	// line 198
	// line 429
	return
	// line 431
	v4 := strings.TrimSpace(v1, r.running)
	_ = v4
	// line 432
	// line 65
	// line 194
	// line 195
	// line 198
	// line 65
	// line 433
	return
	// line 435
	// line 436
	v5 := v1.IsRunning(r.recoveries, r.running)
	_ = v5
	if v5 == nil {
		goto L_039f
	}
	goto L_03ac
L_039f:
	v6 := v1.HasRetryAt(r.running)
	_ = v6
L_03ac:
	if v6 == nil {
		goto L_03f9
	}
	// line 437
	// line 438
	// line 440
	// line 65
	// line 194
	// line 195
	// line 198
	// line 441
	return
L_03f9:
	// line 443
	v7 := v1.IsTerminalError(r, r.running)
	_ = v7
	if v7 == nil {
		goto L_040e
	}
	goto L_0420
L_040e:
	v8 := v1.IsSuccessfulCompletion(r, r.running)
	_ = v8
L_0420:
	if v8 == nil {
		goto L_0456
	}
	// line 444
	// line 65
	// line 194
	// line 195
	if v8 == nil {
		goto L_0449
	}
	// line 198
L_0449:
	// line 445
	return
L_0456:
	// line 447
	// line 411
	v9 := fmt.Sprintf("%s:%s:%s:%s", 11, 4)
	_ = v9
	// line 448
	// line 449
	// line 65
	// line 194
	// line 195
	// line 198
	// line 450
	return
	// line 453
	// line 460
	// line 453
	goto L_06e3
	goto L_0698
L_0698:
	goto L_06e3
	// line 454
	// line 460
	// line 453
	goto L_06e3
	goto L_06e3
	// line 460
	// line 453
	goto L_06e3
	// line 460
L_06e3:
	// line 453
	if 0 == nil {
		goto L_077e
	}
	// line 454
	if r.awaitTimeout > 0 {
		goto L_0702
	}
	goto L_074f
L_0702:
	// line 267
	// line 454
	goto L_074f
	v10 := time.Since(1, v1, r)
	_ = v10
	// line 453
	// line 194
	// line 454
	// line 460
L_074f:
	// line 454
	if v1 == nil {
		goto L_0786
	}
	// line 455
	// line 65
	// line 194
	// line 195
	if v1 == nil {
		goto L_0771
	}
	// line 198
L_0771:
	// line 456
	return
L_077e:
	// line 459
L_0786:
	// line 460
	v11 := v1.AccountErrorSeverity(r.currentEmail, v9, r)
	_ = v11
	// line 461
	v12 := v1.IsSuccessfulCompletion(v9, r)
	_ = v12
	if v12 == nil {
		goto L_07de
	}
	// line 453
	// line 461
	goto L_07f7
L_07de:
	if v11 != nil {
		goto L_0984
	}
	// line 453
L_07f7:
	// line 462
	// line 463
	// line 464
	// line 466
	// line 467
	// line 468
	// line 469
	// line 65
	// line 194
	// line 195
	// line 198
	// line 470
	v13 := v1.IsSuccessfulCompletion(-1, r.onTurnCompleted, r.currentEmail)
	_ = v13
	if v13 == nil {
		goto L_08e6
	}
	if r.onTurnCompleted != nil {
		goto L_08c7
	}
	// line 453
	// line 470
	goto L_08f1
L_08c7:
	// line 471
	// line 453
	// line 471
	goto L_08f1
L_08e6:
	// line 453
L_08f1:
	// line 473
	// line 474
	v14 := v1.IsSuccessfulCompletion(r.onTurnCompleted, r.currentEmail)
	_ = v14
	if v14 == nil {
		goto L_0942
	}
	// line 255
	// line 475
	// line 255
	if r.onStatusEvent == nil {
		goto L_0977
	}
	// line 256
	goto L_0977
L_0942:
	// line 255
	// line 477
	// line 255
	if r.onStatusEvent == nil {
		goto L_0977
	}
	// line 256
L_0977:
	// line 480
	return
L_0984:
	// line 453
	// line 482
	// line 483
	v15 := context.WithCancel(r.ctx, r, 73)
	_ = v15
	// line 484
	v16 := new(struct{})
	_ = v16
	goto L_0a1c
L_0a1c:
	// line 485
	goto L_0ab4
L_0ab4:
	// line 493
	// line 487
	// line 488
	// line 65
	// line 194
	// line 195
	// line 198
	// line 489
	return
	// line 487
	// line 493
	if v11 != 2 {
		goto L_0e41
	}
	// line 494
	// line 499
	// line 495
	// line 496
	// line 497
	// line 499
	goto L_0c52
	v17 := strings.TrimSpace("hard terminal quota/tier/auth error on agent stream", r.onTosDetected, r.generation, r.currentEmail)
	_ = v17
	// line 503
	// line 194
	// line 515
	// line 503
	// line 512
	// line 515
	// line 499
	goto L_0c52
	// line 500
	v18 := fmt.Sprintf("hard terminal error (%s) on agent stream", 40, 1, r.currentEmail)
	_ = v18
	// line 194
	// line 515
	// line 503
	// line 512
	// line 515
	// line 502
	// line 503
L_0c52:
	// line 502
	// line 65
	// line 194
	// line 195
	// line 198
	// line 503
	v19 := v1.IsTOSViolation(-1, v18, r.onTosDetected, r.generation, r.currentEmail)
	_ = v19
	if v19 == nil {
		goto L_0d4c
	}
	if r.onTosDetected == nil {
		goto L_0d4c
	}
	// line 505
	// line 512
	// line 505
	goto L_0d34
	// line 506
	v20 := strings.TrimSpace(r.onTosDetected, v1)
	_ = v20
	// line 515
	// line 507
	goto L_0d29
	// line 508
	v21 := strings.TrimSpace(v18)
	_ = v21
L_0d29:
	// line 512
L_0d34:
L_0d4c:
	// line 255
	// line 514
	// line 255
	if r.onStatusEvent == nil {
		goto L_0d83
	}
	// line 256
L_0d83:
	// line 515
	goto L_0e02
L_0e02:
	// line 524
	return
L_0e41:
	// line 527
	// line 528
	// line 529
	// line 530
	// line 65
	// line 194
	// line 195
	// line 198
	// line 255
	// line 532
	// line 255
	// line 531
	// line 255
	if r.onStatusEvent == nil {
		goto L_0ec8
	}
	// line 256
L_0ec8:
	// line 532
	goto L_0f33
L_0f33:
	// line 541
	return
	// line 543
	// line 544
	v22 := time.Now(r.generation, 76)
	_ = v22
	// line 545
	// line 546
	// line 547
	// line 65
	// line 194
	// line 195
	// line 198
	// line 548
	v23 := fmt.Sprintf("Khôi phục bằng Native Retry lần %d/%d...", 47, 2, r.sendGuard)
	_ = v23
	// line 255
	if r.onStatusEvent == nil {
		goto L_10f3
	}
	// line 256
L_10f3:
	// line 549
	v24 := new(struct{})
	_ = v24
	goto L_11a4
L_11a4:
	// line 614
	return
	// line 414
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).HandleAgentStateUpdate.func1
// Source: internal/engines/antigravity/automation/retry.go:515 (VA: 0x1409e8ec0, Size: 416 bytes)
func _RetryCoordinator_HandleAgentStateUpdate_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 515
	// line 46
	// line 516
	// line 63
	if 1 != nil {
		goto L_00a1
	}
	// line 515
	// line 70
	// line 521
	// line 19
	// line 517
	// line 521
	// line 198
L_00a1:
	// line 19
	// line 517
	goto L_00fe
	// line 194
	// line 520
	// line 521
	// line 198
	// line 517
	// line 521
	// line 517
	goto L_00fe
L_00fe:
	// line 518
	// line 65
	// line 194
	// line 195
	// line 517
	// line 198
	// line 517
	// line 521
	// line 520
	// line 521
	// line 517
	// line 519
	if 0 == nil {
		goto L_0185
	}
	// line 520
	var recv1 any
	v1 := recv1.resolveConversationModel()
	_ = v1
	// line 521
	var recv2 any
	v2 := recv2.invokeSwitch()
	_ = v2
L_0185:
	// line 523
	return
	// line 515
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).HandleAgentStateUpdate.func2
// Source: internal/engines/antigravity/automation/retry.go:532 (VA: 0x1409e8d60, Size: 352 bytes)
func _RetryCoordinator_HandleAgentStateUpdate_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 532
	// line 46
	// line 533
	// line 63
	if 1 != nil {
		goto L_0077
	}
	// line 532
	// line 70
	// line 534
	// line 19
	// line 534
	// line 198
L_0077:
	// line 19
	// line 534
	goto L_00c7
	// line 194
	// line 537
	// line 198
	// line 534
	goto L_00c7
L_00c7:
	// line 535
	// line 65
	// line 194
	// line 195
	// line 534
	// line 198
	// line 534
	// line 537
	// line 534
	// line 536
	if 0 == nil {
		goto L_013d
	}
	// line 537
	var recv1 any
	v1 := recv1.resolveConversationModel()
	_ = v1
	// line 538
	var recv2 any
	v2 := recv2.invokeSwitch("3 native retries exhausted on rate limit/quota error", 52)
	_ = v2
L_013d:
	// line 540
	return
	// line 532
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).HandleAgentStateUpdate.func3
// Source: internal/engines/antigravity/automation/retry.go:549 (VA: 0x1409e7ee0, Size: 3072 bytes)
func _RetryCoordinator_HandleAgentStateUpdate_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 549
	// line 552
	// line 549
	// line 552
	v1 := arg5.resolveConversationModel()
	_ = v1
	// line 554
	goto L_00f8
	// line 555
	// line 557
	// line 565
L_00f8:
	// line 558
	goto L_0164
	// line 559
	// line 562
	goto L_015b
	// line 560
	// line 65
L_015b:
	// line 565
L_0164:
	goto L_020f
	// line 549
	// line 565
L_020f:
	// line 549
	// line 565
	// line 549
	// line 565
	// line 549
	// line 577
	// line 590
	// line 584
	// line 577
	goto L_05c0
	// line 578
	// line 46
	// line 566
	// line 46
	// line 566
	// line 63
	if 1 != nil {
		goto L_02e8
	}
	// line 70
	// line 575
	// line 19
	// line 575
	// line 567
	// line 198
	// line 575
	// line 567
	// line 572
L_02e8:
	// line 19
	// line 567
	goto L_03c7
	// line 575
	// line 194
	// line 575
	// line 590
	// line 198
	// line 575
	// line 590
	// line 572
	// line 567
	goto L_03c7
	// line 575
	// line 194
	// line 575
	// line 590
	// line 198
	// line 575
	// line 590
	// line 572
	// line 567
	goto L_03c7
L_03c7:
	// line 568
	// line 65
	// line 549
	// line 194
	// line 195
	// line 567
	// line 198
	// line 590
	// line 575
	// line 46
	// line 575
	// line 590
	// line 575
	// line 567
	// line 572
	// line 567
	// line 569
	if 0 != nil {
		goto L_0439
	}
	goto L_0489
L_0439:
	// line 590
	// line 46
	// line 575
	// line 590
	// line 575
	// line 572
	// line 569
	// line 575
L_0489:
	// line 569
	// line 581
	goto L_05c0
	// line 572
	if 0 == nil {
		goto L_0507
	}
	// line 575
	v2 := v1.SendEmptyItemsRetry()
	_ = v2
	// line 592
	// line 46
	// line 590
	// line 607
	// line 581
	// line 590
	// line 581
	goto L_05c0
L_0507:
	// line 573
	// line 65
	// line 592
	// line 46
	// line 590
	// line 607
	// line 581
	// line 590
	// line 581
	goto L_05c0
	// line 579
	// line 592
	// line 46
	// line 590
	// line 607
	// line 590
L_05c0:
	// line 584
	// line 585
	v3 := connector.ClassifyAccountErrorSeverity()
	_ = v3
	// line 586
	v4 := connector.IsTOSViolationError()
	_ = v4
	// line 46
	// line 586
	// line 587
	// line 63
	// line 70
	// line 588
	// line 198
	// line 586
	// line 588
	// line 589
	// line 590
	goto L_0759
	// line 194
	// line 198
	// line 586
	// line 602
	// line 603
	// line 590
	// line 603
	// line 590
	goto L_0759
	// line 194
	// line 198
	// line 586
	// line 602
	// line 603
L_0759:
	// line 590
	// line 591
	if 0 == nil {
		goto L_089c
	}
	// line 592
	// line 593
	// line 594
	// line 595
	v5 := errors.Is(1)
	_ = v5
	if v5 == nil {
		goto L_07f2
	}
	goto L_0815
L_07f2:
	v6 := errors.Is(1)
	_ = v6
L_0815:
	if v6 == nil {
		goto L_086d
	}
	v7 := errors.Is(1)
	_ = v7
	if v7 != nil {
		goto L_086d
	}
	// line 597
L_086d:
	// line 590
	// line 194
	// line 198
	// line 586
	// line 602
	// line 603
L_089c:
	// line 600
	// line 65
	// line 194
	// line 195
	if v7 != nil {
		goto L_08b3
	}
	// line 590
	// line 195
	goto L_08e7
L_08b3:
	// line 198
	// line 590
	// line 255
	// line 586
	// line 602
	// line 603
L_08e7:
	// line 601
	if 0 != nil {
		goto L_08ed
	}
	goto L_0932
L_08ed:
	v8 := errors.Is(1)
	_ = v8
	// line 255
	// line 586
	// line 602
	// line 603
L_0932:
	// line 601
	if v8 != nil {
		goto L_093d
	}
	goto L_09cf
L_093d:
	v9 := errors.Is(1)
	_ = v9
	if v9 == nil {
		goto L_098a
	}
	// line 255
	// line 586
	// line 602
	// line 603
	// line 601
	goto L_09cf
L_098a:
	v10 := errors.Is(1)
	_ = v10
	// line 255
	// line 586
	// line 602
	// line 603
L_09cf:
	// line 601
	if v10 == nil {
		goto L_0bec
	}
	// line 586
	// line 602
	if v4 == nil {
		goto L_0a27
	}
	// line 603
	// line 255
L_0a27:
	// line 585
	// line 605
	if v3 != 2 {
		goto L_0b6a
	}
	// line 606
	// line 584
	// line 606
	goto L_0a52
L_0a52:
	v11 := fmt.Sprintf("Native Retry gặp lỗi hạn mức/xác thực (%v); chuyển tài khoản ngay.", 82, 1)
	_ = v11
	// line 255
	// line 584
	// line 255
	goto L_0ad8
	// line 256
	// line 584
	// line 607
L_0ad8:
	goto L_0aec
L_0aec:
	v12 := fmt.Sprintf("hard RPC error during retry: %v", 31, v11, 1)
	_ = v12
	v13 := v11.invokeSwitch(v12)
	_ = v13
	goto L_0bec
L_0b6a:
	// line 609
	// line 584
	// line 609
	goto L_0b86
L_0b86:
	v14 := fmt.Sprintf("Không gửi được Native Retry: %v", 38, v11, 1)
	_ = v14
	// line 255
	// line 256
L_0bec:
	// line 613
	return
	// line 549
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).HandleAgentStateUpdate.func3.1
// Source: internal/engines/antigravity/automation/retry.go:565 (VA: 0x1409e8ae0, Size: 640 bytes)
func _RetryCoordinator_HandleAgentStateUpdate_func3_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 565
	// line 46
	// line 566
	// line 565
	// line 566
	// line 63
	if 1 != nil {
		goto L_00c8
	}
	// line 565
	// line 70
	// line 575
	// line 19
	// line 567
	// line 569
	// line 572
	// line 567
	// line 575
	// line 198
L_00c8:
	// line 19
	// line 567
	goto L_0172
	// line 194
	// line 575
	// line 569
	// line 572
	// line 575
	// line 198
	// line 567
	// line 575
	// line 567
	goto L_0172
	// line 575
	// line 194
	// line 575
	// line 569
	// line 572
	// line 575
	// line 198
	// line 567
	goto L_0172
L_0172:
	// line 568
	// line 65
	// line 194
	// line 195
	// line 567
	// line 198
	// line 567
	// line 575
	// line 569
	// line 572
	// line 575
	// line 567
	// line 569
	if 0 == nil {
		goto L_01ce
	}
L_01ce:
	// line 570
	return
	// line 572
	// line 575
	var recv1 any
	v1 := recv1.SendEmptyItemsRetry()
	_ = v1
	return
	// line 65
	// line 573
	return
	// line 565
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).SupersedeByProactive
// Source: internal/engines/antigravity/automation/retry.go:617 (VA: 0x1409df660, Size: 160 bytes)
// Recovered signature: func(context.Context, string)
func (r *RetryCoordinator) SupersedeByProactive(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 617
	// line 619
	// line 618
	v1 := r.Reset(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 619
	if r.onSwitchNeeded == nil {
		goto L_0053
	}
	// line 620
L_0053:
	// line 622
	return
	// line 617
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).Start
// Source: internal/engines/antigravity/automation/retry.go:623 (VA: 0x1409df700, Size: 544 bytes)
// Recovered signature: func(context.Context) error
func (r *RetryCoordinator) Start(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 623
	// line 63
	// line 46
	// line 63
	// line 624
	// line 63
	// line 70
	// line 632
	// line 198
	// line 629
	// line 19
	// line 625
	if r.running == nil {
		goto L_0097
	}
	// line 626
	// line 65
	// line 194
	// line 195
	if r.running == nil {
		goto L_008d
	}
	// line 198
L_008d:
	// line 627
	return
L_0097:
	// line 629
	// line 632
	v1 := context.WithCancel(arg2, r.running, r, arg5)
	_ = v1
	r.ctx = v1
	r.cancel = arg2
	// line 634
	// line 635
	// line 22
	// line 636
	// line 65
	// line 194
	// line 629
	// line 198
	// line 637
	v2 := r.RescanConversations(v1, -1, r.rescanInterval, arg5)
	_ = v2
	// line 639
	if r.rescanInterval <= nil {
		goto L_01d1
	}
	// line 640
	goto L_01c4
L_01c4:
L_01d1:
	// line 656
	return
	// line 623
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).Start.func1
// Source: internal/engines/antigravity/automation/retry.go:640 (VA: 0x1409e9060, Size: 352 bytes)
func _RetryCoordinator_Start_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 640
	// line 641
	v1 := time.NewTicker(arg1, arg3, arg4, arg5)
	_ = v1
	// line 642
	// line 643
	goto L_0091
	// line 651
	v2 := v1.RescanConversations(arg3, arg4, arg5)
	_ = v2
L_0091:
	// line 645
	// line 647
	// line 644
	// line 645
	// line 647
	// line 644
	// line 647
	// line 648
	// line 19
	// line 648
	// line 649
	return
	// line 646
	return
	return
	// line 640
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).Start.func1.deferwrap1
// Source: internal/engines/antigravity/automation/retry.go:642 (VA: 0x1409e91c0, Size: 64 bytes)
func _RetryCoordinator_Start_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 642
	// line 54
	// line 60
	v1 := time.stopTimer(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 642
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).Stop
// Source: internal/engines/antigravity/automation/retry.go:658 (VA: 0x1409df920, Size: 544 bytes)
// Recovered signature: func()
func (r *RetryCoordinator) Stop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 658
	// line 63
	// line 658
	// line 63
	// line 659
	// line 63
	// line 46
	// line 70
	// line 660
	// line 661
	// line 22
	// line 662
	// line 663
	if r.cancel == nil {
		goto L_00aa
	}
	// line 664
	// line 319
L_00aa:
	// line 666
	// line 319
	goto L_00fa
	// line 320
	// line 319
L_00fa:
	// line 322
	goto L_0132
L_0132:
	// line 667
	goto L_01bd
	// line 668
	// line 669
	// line 667
L_01bd:
	// line 671
	return
	return
	// line 658
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).Stop.deferwrap1
// Source: internal/engines/antigravity/automation/retry.go:660 (VA: 0x1409e9200, Size: 64 bytes)
func _RetryCoordinator_Stop_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 660
	// line 65
	// line 194
	// line 195
	// line 198
	// line 660
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).RescanConversations
// Source: internal/engines/antigravity/automation/retry.go:674 (VA: 0x1409dfb40, Size: 1184 bytes)
// Recovered signature: func(context.Context)
func (r *RetryCoordinator) RescanConversations(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 674
	// line 675
	if arg1 != nil {
		goto L_0040
	}
L_0040:
	// line 678
	// line 46
	// line 675
	// line 678
	// line 63
	// line 70
	// line 681
	// line 198
	// line 681
	// line 19
	// line 679
	// line 680
	// line 65
	// line 194
	// line 195
	// line 19
	// line 198
	// line 681
	// line 70
	// line 681
	// line 708
	// line 19
	// line 685
	// line 691
	// line 19
	// line 681
	if r.running == nil {
		goto L_011c
	}
	if arg2 == nil {
		goto L_0125
	}
L_011c:
	// line 682
	return
L_0125:
	// line 685
	if r.conversationsFn != nil {
		goto L_013c
	}
	// line 708
	// line 685
	goto L_02de
L_013c:
	// line 686
	// line 687
	if r.running != nil {
		goto L_0265
	}
	// line 686
	// line 690
	// line 46
	// line 686
	// line 63
	// line 70
	// line 693
	// line 19
	// line 692
	// line 19
	// line 691
	if r.running == nil {
		goto L_02fc
	}
	if r.generation != r.generation {
		goto L_02fc
	}
	// line 692
	if arg2 > 8 {
		goto L_023a
	}
L_01f7:
	if arg2 != 8 {
		goto L_01f7
	}
L_023a:
	// line 693
	goto L_0389
L_0265:
	// line 688
	if arg2 == 8 {
		goto L_0274
	}
L_0274:
	v1 := fmt.Sprintf("Không đọc được danh sách phiên để theo dõi: %v", 60, arg2, 1, 3)
	_ = v1
	// line 255
	if r.onStatusEvent == nil {
		goto L_02de
	}
	// line 256
	// line 708
L_02de:
	v2 := r.scanCLIQuotaFailures(arg1, arg2)
	_ = v2
	// line 709
	return
L_02fc:
	// line 704
	// line 65
	// line 194
	// line 195
	if r.onStatusEvent == nil {
		goto L_02de
	}
	// line 198
	// line 708
	// line 198
	goto L_02de
L_0323:
	// line 693
	// line 694
	// line 695
	v3 := r.subscribeLocked(r.clientProvider, r.conversationsFn)
	_ = v3
	// line 693
	// line 694
L_0389:
	// line 693
	if arg2 > nil {
		goto L_0323
	}
	// line 697
	goto L_03dd
L_03d0:
L_03dd:
	// line 698
	// line 699
	// line 700
	goto L_03d0
	// line 194
	// line 697
	goto L_02fc
	// line 674
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).scanCLIQuotaFailures
// Source: internal/engines/antigravity/automation/retry.go:711 (VA: 0x1409dffe0, Size: 2496 bytes)
// Recovered signature: func(context.Context)
func (r *RetryCoordinator) scanCLIQuotaFailures(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 711
	// line 712
	// line 19
	// line 712
	if r.running == nil {
		goto L_0374
	}
	if arg1 != nil {
		goto L_005c
	}
	goto L_0085
L_005c:
	// line 46
	// line 712
	// line 750
L_0085:
	// line 712
	if arg2 != nil {
		goto L_0374
	}
	// line 716
	// line 46
	// line 712
	// line 63
	// line 70
	// line 717
	v1 := r.effectiveCLIDataDirLocked(arg1, arg2, 1, arg5)
	_ = v1
	// line 718
	// line 719
	// line 720
	// line 721
	// line 722
	// line 723
	// line 724
	// line 725
	// line 65
	// line 194
	// line 195
	// line 719
	// line 198
	// line 742
	// line 63
	// line 734
	// line 727
	// line 734
	// line 731
	// line 733
	// line 738
	// line 793
	// line 771
	// line 754
	// line 727
	// line 731
	v2 := telemetry.NormalizeTier(r.currentTier, r)
	_ = v2
	// line 732
	goto L_020b
L_020b:
	// line 733
	if r.freeChecker == nil {
		goto L_0241
	}
	// line 734
	// line 737
L_0241:
	// line 738
	if r.lastSwitchAtFn != nil {
		goto L_025b
	}
	goto L_0262
L_025b:
	// line 739
L_0262:
	// line 742
	// line 131
	v3 := filepath.join(2, r.currentTier, r.currentEmail)
	_ = v3
	// line 743
	// line 131
	v4 := filepath.join(v3, 2, r.currentTier, r.currentEmail)
	_ = v4
	// line 744
	v5 := continuation.InspectCLIQuotaFailures(v3, v4)
	_ = v5
	// line 745
	// line 749
	goto L_0394
	// line 746
	return
	// line 728
	return
L_0374:
	// line 713
	return
L_037d:
	// line 749
L_0394:
	// line 712
	// line 750
	if arg1 == nil {
		goto L_0441
	}
	if arg2 != nil {
		goto L_097a
	}
	// line 749
	// line 712
	// line 749
L_0441:
	// line 753
	// line 46
	// line 749
	// line 63
	if 0 != nil {
		goto L_0498
	}
	// line 70
	// line 749
	// line 712
	// line 749
	// line 19
L_0498:
	// line 754
	if r.running == nil {
		goto L_0952
	}
	if r.generation != r.generation {
		goto L_0952
	}
	// line 758
	if r.seenCLISteps != 0 {
		goto L_0502
	}
	// line 759
	goto L_04f8
L_04f8:
	r.seenCLISteps = arg2
	// line 761
L_0502:
	// line 762
	if r.seenCLISteps == nil {
		goto L_056c
	}
	// line 761
	// line 762
	// line 763
	// line 65
	// line 194
	// line 195
	// line 198
	// line 63
	// line 198
	goto L_037d
L_056c:
	// line 766
	// line 767
	v6 := r.pruneSeenCLIStepsLocked(r.seenCLISteps, 1)
	_ = v6
	// line 768
	// line 769
	// line 65
	// line 194
	// line 195
	// line 198
	// line 255
	// line 794
	// line 771
	if r.modelCacheFn != nil {
		goto L_062e
	}
	goto L_066d
L_062e:
	v7 := strings.TrimSpace(r.modelCacheFn, r.currentEmail)
	_ = v7
	// line 255
	// line 794
	// line 771
	// line 780
L_066d:
	// line 771
	if r.modelCacheFn == nil {
		goto L_077e
	}
	// line 772
	v8 := strings.TrimSpace(r.modelCacheFn, r.currentEmail)
	_ = v8
	// line 773
	goto L_06cc
	// line 772
	// line 773
	// line 776
	// line 773
	// line 776
L_06cc:
	// line 773
	if v8 == nil {
		goto L_06e5
	}
	// line 774
	v9 := strings.TrimSpace(v8, r.currentEmail)
	_ = v9
L_06e5:
	// line 776
	v10 := strings.TrimSpace(v8, r.currentEmail)
	_ = v10
	// line 777
	// line 778
	v11 := strings.TrimSpace(v8, r.currentEmail)
	_ = v11
	// line 780
	v12 := strings.TrimSpace(v8, r.currentEmail)
	_ = v12
L_077e:
	// line 783
	v13 := strings.TrimSpace(v12, v11)
	_ = v13
	// line 784
	// line 783
	// line 785
	v14 := strings.TrimSpace(v12, v11)
	_ = v14
	goto L_0808
L_0808:
	if v14 != nil {
		goto L_0828
	}
	goto L_0828
L_0828:
	// line 789
	// line 790
	v15 := r.resolveConversationModel(v11)
	_ = v15
	// line 793
	if r.onTosDetected == nil {
		goto L_08b8
	}
	// line 794
	// line 797
	// line 793
	// line 797
	// line 794
	goto L_08b8
	// line 793
L_08b8:
	// line 255
	// line 796
	// line 255
	if r.onStatusEvent == nil {
		goto L_090a
	}
	// line 256
	// line 797
L_090a:
	v16 := r.invokeSwitch(arg1, arg2, "CLI conversation hit quota/account error", 40)
	_ = v16
	// line 63
	// line 797
	goto L_037d
L_0952:
	// line 755
	// line 65
	// line 194
	// line 195
	if r.onStatusEvent == nil {
		goto L_0971
	}
	// line 198
L_0971:
	// line 756
	return
L_097a:
	// line 751
	return
	// line 799
	return
	// line 711
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).subscribeLocked
// Source: internal/engines/antigravity/automation/retry.go:801 (VA: 0x1409e09a0, Size: 608 bytes)
// Recovered signature: func(string)
func (r *RetryCoordinator) subscribeLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 801
	// line 802
	if arg2 == nil {
		goto L_004d
	}
L_004d:
	// line 803
	return
	// line 805
	v1 := context.WithCancel(r.ctx, r, arg2, arg4, arg5)
	_ = v1
	// line 806
	goto L_00af
L_00af:
	// line 807
	goto L_0109
L_0109:
	// line 809
	// line 810
	// line 809
	// line 810
	// line 811
	// line 812
	goto L_01e7
L_01e7:
	// line 875
	return
	// line 801
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).subscribeLocked.func1
// Source: internal/engines/antigravity/automation/retry.go:812 (VA: 0x1409e9240, Size: 3264 bytes)
func _RetryCoordinator_subscribeLocked_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 812
	// line 813
	// line 814
	// line 821
	// line 812
	// line 824
	// line 825
	// line 826
	v1 := errors.Is()
	_ = v1
	if v1 != nil {
		goto L_013e
	}
	goto L_014b
L_013e:
	var recv2 any
	v2 := recv2.isCLIRunning()
	_ = v2
L_014b:
	// line 827
	// line 826
	// line 827
	if v2 != nil {
		goto L_01c3
	}
	// line 255
	// line 828
	// line 255
	// line 256
L_01c3:
	// line 830
	return
	// line 824
	// line 832
	v3 := time.Now(5, "Chưa kết nối được Language Server; sẽ nối lại ở lượt quota tiếp theo.", 91)
	_ = v3
	// line 189
	// line 182
	// line 183
	// line 1461
	// line 177
	// line 1461
	// line 832
	v4 := fmt.Sprintf("switcher-%d", 11, 1)
	_ = v4
	v5 := v4.StreamAgentStateUpdates()
	_ = v5
	// line 833
	goto L_047d
	// line 832
	// line 834
	// line 835
	// line 833
	// line 835
	if 1 == nil {
		goto L_03a5
	}
	goto L_03a8
L_03a5:
L_03a8:
	v6 := fmt.Sprintf("Không mở được agent stream: %v", 37, 1, v4)
	_ = v6
	// line 255
	// line 256
	// line 837
	return
	// line 822
	return
L_0476:
	// line 840
L_047d:
	if v6 != nil {
		goto L_04a9
	}
	if 5 == nil {
		goto L_0c57
	}
L_04a9:
	// line 842
	// line 862
	// line 870
	// line 841
	// line 842
	// line 862
	// line 870
	// line 841
	// line 870
	// line 862
	// line 841
	// line 863
	if 5 == nil {
		goto L_068f
	}
	// line 862
	// line 867
	goto L_05f9
	// line 862
	// line 867
	// line 868
	// line 867
L_05f9:
	// line 46
	// line 867
	goto L_0682
	// line 868
	// line 867
	// line 868
	v7 := fmt.Sprintf("Agent stream bị ngắt: %v", 28, 1)
	_ = v7
	// line 255
	// line 256
	// line 46
L_0682:
	// line 862
	goto L_0b74
L_068f:
	// line 46
	// line 841
	// line 865
	goto L_0476
	// line 842
	// line 841
	// line 843
	if 0 != nil {
		goto L_074f
	}
	// line 46
	// line 841
	// line 845
	goto L_0476
L_074f:
	// line 46
	// line 847
	// line 63
	if 1 != nil {
		goto L_079d
	}
	// line 70
	// line 842
	// line 19
	// line 198
L_079d:
	// line 19
	// line 848
	goto L_081b
	// line 842
	// line 194
	// line 198
	// line 848
	goto L_081b
L_081b:
	// line 849
	// line 840
	// line 849
	// line 812
	// line 849
	var recv8 any
	v8 := recv8.IsRunning()
	_ = v8
	if v8 == nil {
		goto L_088a
	}
	// line 848
	// line 194
	// line 198
	// line 812
	// line 848
	// line 849
	goto L_0a57
L_088a:
	// line 850
	// line 411
	v9 := fmt.Sprintf("%s:%s:%s:%s", 11, 4)
	_ = v9
	// line 850
	// line 848
	// line 194
	// line 198
	// line 812
	// line 848
	// line 850
	goto L_0a57
	// line 812
	// line 849
	goto L_0a57
	// line 812
L_0a57:
	// line 852
	// line 65
	// line 194
	// line 195
	if v8 != nil {
		goto L_0a6d
	}
	// line 848
	// line 195
	goto L_0a98
L_0a6d:
	// line 198
	// line 848
	// line 861
	// line 812
	// line 848
L_0a98:
	// line 854
	// line 857
	// line 861
	var recv10 any
	v10 := recv10.HandleAgentStateUpdate()
	_ = v10
	// line 46
L_0b74:
	// line 841
	// line 840
	goto L_0476
	// line 255
	// line 858
	// line 255
	// line 256
	// line 859
	return
	// line 855
	return
	// line 871
	return
L_0c57:
	// line 874
	return
	return
	// line 812
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*RetryCoordinator).subscribeLocked.func1.1
// Source: internal/engines/antigravity/automation/retry.go:814 (VA: 0x1409e9f00, Size: 256 bytes)
func _RetryCoordinator_subscribeLocked_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 814
	// line 46
	// line 815
	// line 63
	if 1 != nil {
		goto L_006d
	}
	// line 70
	// line 816
L_006d:
	// line 817
	// line 819
	// line 65
	// line 194
	// line 195
	// line 198
	// line 820
	return
	// line 814
	goto L_0000
	return
}
