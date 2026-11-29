// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/automation/controller.go).
package automation

import (
	"as-auto-switcher/internal/engines/codex/ipc"
	"as-auto-switcher/internal/engines/codex/model"
	"as-auto-switcher/internal/engines/codex/telemetry"
	"context"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"time"
)

type StatusCode string

type StatusNotifier any

type PreferencesPersister any

type SessionReloader interface {
	GetActiveSessionEmail() // sig: () (string, error)
}

type AccountStore interface {
	GetAccount()   // sig: (string) (*model.CodexAccountEnvelope, error)
	ListAccounts() // sig: () ([]*model.CodexAccountEnvelope, error)
}

type QuotaFetcher any

// CandidateExclusion size=40 bytes
type CandidateExclusion struct {
	Email     string `json:"email"`     // +0x0
	Criterion int    `json:"criterion"` // +0x10
	Reason    string `json:"reason"`    // +0x18
}

// StatusEvent size=72 bytes
type StatusEvent struct {
	Code      StatusCode `json:"code"`              // +0x0
	Message   string     `json:"message"`           // +0x10
	Timestamp time.Time  `json:"timestamp"`         // +0x20
	Details   any        `json:"details,omitempty"` // +0x38
}

// CircuitBreaker size=32 bytes
type CircuitBreaker struct {
	mu          sync.Mutex             // +0x0
	maxSwitches int                    // +0x8
	window      time.Duration          // +0x10
	history     map[string][]time.Time // +0x18
}

// NativeRetryCoordinator size=48 bytes
type NativeRetryCoordinator struct {
	mu                sync.Mutex            // +0x0
	retrying          atomic.Bool           // +0x8
	currentRetryCount int                   // +0x10
	monitoredTurnID   string                // +0x18
	controller        *AutomationController // +0x28
}

// CandidateAccount size=88 bytes
type CandidateAccount struct {
	Email         string  `json:"email"`          // +0x0
	Fraction5h    float64 `json:"fraction_5h"`    // +0x10
	FractionWeek  float64 `json:"fraction_week"`  // +0x18
	OriginalIndex int     `json:"original_index"` // +0x20
	Status        string  `json:"status"`         // +0x28
	TokenValid    bool    `json:"token_valid"`    // +0x38
	PlanType      string  `json:"plan_type"`      // +0x40
	IsWeeklyOnly  bool    `json:"is_weekly_only"` // +0x50
	IsError       bool    `json:"is_error"`       // +0x51
}

// ControllerConfig size=160 bytes
type ControllerConfig struct {
	Store           AccountStore             // +0x0
	Reloader        SessionReloader          // +0x10
	Switcher        model.Switcher           // +0x20
	Gate            *SwitchGate              // +0x30
	Pool            *telemetry.TelemetryPool // +0x38
	Cache           *telemetry.QuotaCache    // +0x40
	Fetcher         QuotaFetcher             // +0x48
	SafetyStop      *SafetyStopManager       // +0x50
	PreferencesPath string                   // +0x58
	SqlitePath      string                   // +0x68
	TimelineDir     string                   // +0x78
	CircuitBreaker  *CircuitBreaker          // +0x88
	OnStatus        func(StatusEvent)        // +0x90
	OnSwitch        func(string)             // +0x98
}

// AutomationController size=232 bytes
type AutomationController struct {
	enabled          atomic.Bool              // +0x0
	isSwitching      atomic.Bool              // +0x4
	evaluating       atomic.Bool              // +0x8
	lastQuotaFailure atomic.Int64             // +0x10
	running          atomic.Bool              // +0x18
	statusChan       chan StatusEvent         // +0x20
	store            AccountStore             // +0x28
	reloader         SessionReloader          // +0x38
	switcher         model.Switcher           // +0x48
	gate             *SwitchGate              // +0x58
	pool             *telemetry.TelemetryPool // +0x60
	cache            *telemetry.QuotaCache    // +0x68
	fetcher          QuotaFetcher             // +0x70
	safetyStop       *SafetyStopManager       // +0x78
	nativeRetry      *NativeRetryCoordinator  // +0x80
	circuitBreaker   *CircuitBreaker          // +0x88
	watcher          *ThreadWatcher           // +0x90
	sqlitePath       string                   // +0x98
	timelineDir      string                   // +0xa8
	onStatus         func(StatusEvent)        // +0xb8
	onSwitch         func(string)             // +0xc0
	mu               sync.Mutex               // +0xc8
	ctx              context.Context          // +0xd0
	cancel           context.CancelFunc       // +0xe0
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*CircuitBreaker).Allow
// Source: internal/engines/codex/automation/controller.go:76 (VA: 0x140a02240, Size: 928 bytes)
// Recovered signature: func(string, time.Time) bool
func (r *CircuitBreaker) Allow(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 76
	// line 77
	if arg2 == nil {
		goto L_013f
	}
	// line 46
	// line 77
	// line 80
	// line 63
	if 1 != nil {
		goto L_00af
	}
	// line 77
	// line 70
	// line 81
	// line 82
L_00af:
	// line 81
	// line 82
	v1 := arg3.Add(arg4, arg5, r.window)
	_ = v1
	// line 83
	// line 85
	goto L_016f
L_013f:
	// line 78
	return
L_0152:
	// line 85
L_016f:
	// line 86
	v2 := v1.After(arg5)
	_ = v2
	if v2 == nil {
		goto L_0256
	}
	// line 87
	if arg1 < r.history {
		goto L_01ef
	}
	goto L_0208
L_01ef:
L_0208:
	goto L_024c
L_024c:
	goto L_0152
L_0256:
	// line 86
	goto L_0152
	// line 90
	goto L_02d4
L_02d4:
	// line 91
	return
	return
	// line 76
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*CircuitBreaker).Allow.deferwrap1
// Source: internal/engines/codex/automation/controller.go:81 (VA: 0x140a09e20, Size: 64 bytes)
func _CircuitBreaker_Allow_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 81
	// line 65
	// line 194
	// line 195
	// line 198
	// line 81
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*CircuitBreaker).Record
// Source: internal/engines/codex/automation/controller.go:94 (VA: 0x140a025e0, Size: 512 bytes)
// Recovered signature: func(string, time.Time)
func (r *CircuitBreaker) Record(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 94
	// line 95
	if arg2 == nil {
		goto L_01a1
	}
	// line 46
	// line 95
	// line 98
	// line 63
	if 1 != nil {
		goto L_00a4
	}
	// line 95
	// line 70
	// line 100
	// line 99
	// line 100
L_00a4:
	// line 99
	// line 100
	// line 101
	// line 100
	goto L_0180
L_0180:
	// line 101
	return
L_01a1:
	// line 96
	return
	return
	// line 94
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*CircuitBreaker).Record.deferwrap1
// Source: internal/engines/codex/automation/controller.go:99 (VA: 0x140a09e60, Size: 64 bytes)
func _CircuitBreaker_Record_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 99
	// line 65
	// line 194
	// line 195
	// line 198
	// line 99
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.NewAutomationController
// Source: internal/engines/codex/automation/controller.go:157 (VA: 0x140a027e0, Size: 1408 bytes)
func NewAutomationController(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 157
	v1 := new(struct{})
	_ = v1
	// line 158
	// line 160
	// line 163
	// line 157
	// line 160
	// line 157
	// line 182
	// line 161
	// line 62
	// line 157
	// line 161
	// line 62
	goto L_0165
L_0165:
	// line 162
	// line 33
	// line 34
	goto L_01a2
L_01a2:
	// line 35
	// line 182
	// line 166
	// line 167
	// line 168
	goto L_020d
L_020d:
	// line 177
	// line 178
	// line 177
	v2 := new(struct{})
	_ = v2
	// line 178
	goto L_0258
L_0258:
	// line 179
	// line 180
	// line 181
	// line 182
	// line 181
	goto L_02d1
	// line 182
L_02d1:
	// line 181
	// line 182
	// line 183
	// line 184
	// line 185
	// line 186
	// line 184
	goto L_0325
	// line 185
	// line 186
L_0325:
	// line 184
	// line 185
	// line 186
	// line 187
	// line 188
	// line 189
	// line 190
	// line 191
	// line 177
	// line 191
	// line 193
	// line 58
	// line 55
	// line 56
	// line 57
	// line 58
	// line 194
	// line 58
	goto L_045b
	// line 194
	// line 58
	// line 194
L_045b:
	// line 58
	// line 194
	// line 200
	// line 196
	// line 29
	// line 26
	// line 27
	// line 28
	// line 27
	// line 29
	// line 27
	goto L_04fa
	// line 197
	// line 27
	// line 28
	// line 29
	// line 197
L_04fa:
	// line 27
	// line 28
	// line 29
	// line 197
	// line 199
	// line 200
	goto L_0551
	// line 199
	// line 200
	// line 199
L_0551:
	// line 200
	// line 199
	// line 202
	// line 22
	// line 203
	return
	// line 157
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.NewAutomationController.func1
// Source: internal/engines/codex/automation/controller.go:168 (VA: 0x140a09ea0, Size: 192 bytes)
func _NewAutomationController_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 168
	// line 169
	v1 := arg0.PollAccount(arg1, arg2, arg3, arg5)
	_ = v1
	// line 170
	if v1 != nil {
		goto L_005b
	}
	// line 171
	return
L_005b:
	// line 173
	return
	// line 168
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).CircuitBreaker
// Source: internal/engines/codex/automation/controller.go:207 (VA: 0x140a02d60, Size: 32 bytes)
// Recovered signature: func() *CircuitBreaker
func (r *AutomationController) CircuitBreaker(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 207
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).Start
// Source: internal/engines/codex/automation/controller.go:210 (VA: 0x140a02d80, Size: 832 bytes)
// Recovered signature: func(context.Context) error
func (r *AutomationController) Start(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 210
	// line 63
	// line 210
	// line 63
	// line 211
	// line 63
	// line 46
	// line 70
	// line 219
	// line 212
	// line 216
	// line 212
	// line 19
	// line 213
	if r.running != nil {
		goto L_02c1
	}
	// line 216
	// line 219
	v1 := context.WithCancel(arg1, arg2, arg3, r.running, arg5)
	_ = v1
	r.ctx = v1
	r.cancel = arg2
	// line 220
	// line 22
	// line 223
	// line 216
	if r.watcher == 0 {
		goto L_0274
	}
	// line 225
	v2 := time.Now(r.cancel, arg2, arg3, r.running, arg5)
	_ = v2
	v3 := r.watcher.CheckStartupBaseline(r.ctx, v2, arg2)
	_ = v3
	if v2 != nil {
		goto L_022b
	}
	// line 227
	// line 225
	// line 228
	goto L_020a
L_020a:
	goto L_0245
L_022b:
	// line 226
	v4 := r.watcher.reportReadError(v2, arg2)
	_ = v4
L_0245:
	// line 232
	v5 := r.watcher.Start(r.ctx, 2000000000, arg2)
	_ = v5
	// line 235
L_0274:
	v6 := r.emitStatus("IDLE", 4, "Automation Controller đã khởi động (IDLE)", 48)
	_ = v6
	// line 236
	return
L_02c1:
	// line 214
	return
	return
	// line 210
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).Start.deferwrap1
// Source: internal/engines/codex/automation/controller.go:212 (VA: 0x140a0a0c0, Size: 64 bytes)
func _AutomationController_Start_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 212
	// line 65
	// line 194
	// line 195
	// line 198
	// line 212
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).Start.func1
// Source: internal/engines/codex/automation/controller.go:228 (VA: 0x140a0a060, Size: 96 bytes)
func _AutomationController_Start_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 228
	// line 229
	var recv1 any
	v1 := recv1.triggerSwitch("startup_baseline_quota_error", 28)
	_ = v1
	// line 230
	return
	// line 228
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).Stop
// Source: internal/engines/codex/automation/controller.go:239 (VA: 0x140a030c0, Size: 320 bytes)
// Recovered signature: func()
func (r *AutomationController) Stop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 239
	// line 63
	// line 239
	// line 63
	// line 240
	// line 63
	if 1 != nil {
		goto L_0056
	}
	// line 46
	// line 70
	// line 241
L_0056:
	// line 19
	// line 242
	if r.running == nil {
		goto L_00f4
	}
	// line 245
	if r.watcher == nil {
		goto L_009c
	}
	// line 246
	v1 := r.watcher.Stop(arg1, r, arg3, arg4, arg5)
	_ = v1
	// line 248
L_009c:
	if r.cancel == nil {
		goto L_00b2
	}
	// line 249
	// line 22
L_00b2:
	// line 251
	// line 22
	// line 252
	v2 := r.emitStatus("IDLE", 4, "Automation Controller đã dừng", 33)
	_ = v2
	// line 253
	return
L_00f4:
	// line 243
	return
	return
	// line 239
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).Stop.deferwrap1
// Source: internal/engines/codex/automation/controller.go:241 (VA: 0x140a0a100, Size: 64 bytes)
func _AutomationController_Stop_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 241
	// line 65
	// line 194
	// line 195
	// line 198
	// line 241
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).IsRunning
// Source: internal/engines/codex/automation/controller.go:256 (VA: 0x140a03200, Size: 32 bytes)
// Recovered signature: func() bool
func (r *AutomationController) IsRunning(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 256
	// line 19
	// line 256
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).SetEnabled
// Source: internal/engines/codex/automation/controller.go:259 (VA: 0x140a03220, Size: 320 bytes)
// Recovered signature: func(bool)
func (r *AutomationController) SetEnabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 259
	// line 34
	// line 22
	// line 265
	// line 260
	// line 265
	v1 := fmt.Sprintf("Automation Controller đã được %s", 38, 1, arg5)
	_ = v1
	v2 := r.emitStatus("IDLE", 4, v1)
	_ = v2
	// line 262
	return
	// line 259
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).IsEnabled
// Source: internal/engines/codex/automation/controller.go:269 (VA: 0x140a03360, Size: 32 bytes)
// Recovered signature: func() bool
func (r *AutomationController) IsEnabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 269
	// line 19
	// line 269
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).IsSwitching
// Source: internal/engines/codex/automation/controller.go:273 (VA: 0x140a03380, Size: 32 bytes)
// Recovered signature: func() bool
func (r *AutomationController) IsSwitching(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 273
	// line 19
	// line 273
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).GateMutexName
// Source: internal/engines/codex/automation/controller.go:278 (VA: 0x140a033a0, Size: 32 bytes)
// Recovered signature: func() string
func (r *AutomationController) GateMutexName(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 278
	if r == nil {
		goto L_0016
	}
	if r.gate == nil {
		goto L_0016
	}
	// line 43
	// line 281
	return
L_0016:
	// line 279
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).IsBusy
// Source: internal/engines/codex/automation/controller.go:285 (VA: 0x140a033c0, Size: 256 bytes)
// Recovered signature: func() bool
func (r *AutomationController) IsBusy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 285
	// line 286
	if r == nil {
		goto L_00c7
	}
	// line 289
	if r.switcher == nil {
		goto L_0048
	}
	// line 19
	// line 289
	goto L_0050
	// line 19
L_0048:
L_0050:
	// line 289
	if r.isSwitching == nil {
		goto L_005b
	}
	goto L_008c
L_005b:
	// line 19
	// line 290
	if r.evaluating == nil {
		goto L_006b
	}
	goto L_008c
L_006b:
	// line 291
	if r.nativeRetry != nil {
		goto L_007b
	}
	goto L_008c
L_007b:
	v1 := arg1.IsRetrying(arg3, arg4, arg5)
	_ = v1
	// line 290
	// line 292
L_008c:
	// line 291
	if v1 == nil {
		goto L_0097
	}
	goto L_00c1
L_0097:
	// line 292
	// line 48
	goto L_00c1
	goto L_00c1
L_00c1:
	// line 289
	return
L_00c7:
	// line 287
	return
	// line 285
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).StatusChannel
// Source: internal/engines/codex/automation/controller.go:296 (VA: 0x140a034c0, Size: 32 bytes)
// Recovered signature: func() <-chan StatusEvent
func (r *AutomationController) StatusChannel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 296
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).Gate
// Source: internal/engines/codex/automation/controller.go:300 (VA: 0x140a034e0, Size: 32 bytes)
// Recovered signature: func() *SwitchGate
func (r *AutomationController) Gate(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 300
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).BeginManualSwitch
// Source: internal/engines/codex/automation/controller.go:304 (VA: 0x140a03500, Size: 32 bytes)
// Recovered signature: func()
func (r *AutomationController) BeginManualSwitch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 304
	// line 305
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).EndManualSwitch
// Source: internal/engines/codex/automation/controller.go:308 (VA: 0x140a03520, Size: 32 bytes)
// Recovered signature: func()
func (r *AutomationController) EndManualSwitch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 308
	// line 309
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).NativeRetry
// Source: internal/engines/codex/automation/controller.go:312 (VA: 0x140a03540, Size: 32 bytes)
// Recovered signature: func() *NativeRetryCoordinator
func (r *AutomationController) NativeRetry(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 312
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*NativeRetryCoordinator).IsRetrying
// Source: internal/engines/codex/automation/controller.go:325 (VA: 0x140a03560, Size: 224 bytes)
// Recovered signature: func() bool
func (r *NativeRetryCoordinator) IsRetrying(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 325
	// line 326
	if r == nil {
		goto L_0095
	}
	// line 329
	// line 46
	// line 326
	// line 63
	if 1 != nil {
		goto L_0051
	}
	// line 326
	// line 70
	// line 330
L_0051:
	// line 19
	// line 331
	return
L_0095:
	// line 327
	return
	return
	// line 325
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*NativeRetryCoordinator).IsRetrying.deferwrap1
// Source: internal/engines/codex/automation/controller.go:330 (VA: 0x140a0a140, Size: 64 bytes)
func _NativeRetryCoordinator_IsRetrying_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 330
	// line 65
	// line 194
	// line 195
	// line 198
	// line 330
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*NativeRetryCoordinator).HandleStreamStateChanged
// Source: internal/engines/codex/automation/controller.go:334 (VA: 0x140a03640, Size: 1152 bytes)
// Recovered signature: func(ipc.ThreadStreamStateParams)
func (r *NativeRetryCoordinator) HandleStreamStateChanged(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 334
	// line 335
	// line 334
	// line 335
	// line 345
	// line 46
	// line 335
	// line 346
	// line 63
	// line 345
	// line 70
	// line 347
	// line 349
	// line 347
	// line 349
	// line 350
	// line 22
	// line 351
	r.currentRetryCount = r.currentRetryCount
	// line 352
	if r.currentRetryCount <= 3 {
		goto L_00d8
	}
	// line 353
	r.currentRetryCount = 3
L_00d8:
	// line 356
	v1 := fmt.Sprintf("🔄 Khôi phục bằng Native Retry lần %d/3...", 51, 1, arg5)
	_ = v1
	// line 355
	v2 := r.controller.emitStatus("RETRYING", 8, v1)
	_ = v2
	// line 357
	return
	// line 361
	// line 22
	// line 362
	v3 := ipc.IsQuotaErrorCodeOrMessage()
	_ = v3
	if v3 == nil {
		goto L_037f
	}
	// line 363
	v4 := time.Now(v3)
	_ = v4
	// line 189
	// line 182
	if v3 >= nil {
		goto L_01b1
	}
	// line 183
L_01b1:
	// line 363
	// line 1461
	// line 177
	// line 1461
	// line 363
	// line 364
	v5 := r.controller.emitStatus("EVALUATING", 10, "Phát hiện turn kết thúc với willRetry=false do cạn hạn ngạch. Kích hoạt đổi tài khoản!", 109)
	_ = v5
	// line 366
	goto L_02ff
	// line 367
	// line 368
	// line 369
	// line 370
	// line 367
	// line 373
	// line 367
L_02ff:
	// line 373
	goto L_0360
L_0360:
L_037f:
	// line 380
	return
	// line 336
	// line 337
	// line 338
	// line 46
	// line 335
	// line 63
	if 1 != nil {
		goto L_03f7
	}
	// line 70
	// line 339
L_03f7:
	r.currentRetryCount = 0
	// line 340
	r.monitoredTurnID = 0
	// line 341
	// line 65
	// line 194
	// line 195
	// line 198
	// line 343
	return
	return
	// line 334
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*NativeRetryCoordinator).HandleStreamStateChanged.deferwrap1
// Source: internal/engines/codex/automation/controller.go:347 (VA: 0x140a0a240, Size: 64 bytes)
func _NativeRetryCoordinator_HandleStreamStateChanged_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 347
	// line 65
	// line 194
	// line 195
	// line 198
	// line 347
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*NativeRetryCoordinator).HandleStreamStateChanged.func1
// Source: internal/engines/codex/automation/controller.go:373 (VA: 0x140a0a180, Size: 192 bytes)
func _NativeRetryCoordinator_HandleStreamStateChanged_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 373
	// line 374
	v1 := arg1.TriggerSwitchWithChats(arg2, "reactive_native_retry", 21)
	_ = v1
	if v1 == nil {
		goto L_0090
	}
	// line 375
	var recv2 any
	v2 := recv2.reportReactiveSwitchError(21)
	_ = v2
L_0090:
	// line 377
	return
	// line 373
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).OnTelemetryUpdate
// Source: internal/engines/codex/automation/controller.go:383 (VA: 0x140a03ac0, Size: 2560 bytes)
// Recovered signature: func(context.Context) error
func (r *AutomationController) OnTelemetryUpdate(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 383
	// line 387
	// line 384
	// line 387
	// line 19
	// line 384
	if r.enabled == nil {
		goto L_0991
	}
	// line 387
	// line 19
	// line 390
	if r.isSwitching == nil {
		goto L_007c
	}
	goto L_00aa
L_007c:
	if r.switcher != nil {
		goto L_0089
	}
	goto L_00aa
L_0089:
	// line 437
	// line 390
L_00aa:
	if r.gate == nil {
		goto L_00f0
	}
	// line 48
	goto L_00f2
	// line 29
	// line 437
	// line 390
	// line 437
	// line 48
	goto L_00f2
L_00f0:
L_00f2:
	// line 390
	if 0 == nil {
		goto L_0132
	}
	// line 391
	// line 454
	// line 391
	// line 454
	return
L_0132:
	// line 384
	// line 29
	// line 393
	// line 396
	// line 398
	if r.reloader == nil {
		goto L_08ec
	}
	// line 402
	// line 403
	// line 402
	// line 404
	v1 := new(struct{})
	_ = v1
	goto L_022a
L_022a:
	// line 454
	// line 404
	// line 454
	return
	// line 402
	// line 406
	v2 := strings.TrimSpace(arg3, v1, r.reloader, arg5)
	_ = v2
	// line 409
	v3 := strings.TrimSpace(arg3, v1, r.reloader, arg5)
	_ = v3
	v4 := strings.ToLower(v3, arg3, r.reloader, arg5)
	_ = v4
	// line 411
	if r.cache == nil {
		goto L_089e
	}
	// line 409
	// line 415
	v5 := r.cache.Get(v4, arg3, r.reloader, arg5)
	_ = v5
	// line 416
	if v5 == nil {
		goto L_0873
	}
	// line 422
	// line 415
	// line 422
	goto L_0338
	goto L_0338
L_0338:
	// line 423
	v6 := fmt.Sprintf("Tài khoản active (%s) gặp lỗi xác thực vĩnh viễn (%s), kích hoạt chuyển đổi", 96, 2, arg5)
	_ = v6
	v7 := r.emitStatus(10, v6)
	_ = v7
	// line 458
	v8 := r.TriggerSwitchWithChats(arg1, arg2, "auth_error", 10)
	_ = v8
	// line 424
	// line 454
	// line 424
	// line 454
	return
	// line 427
	v9 := EvaluateActiveQuota(arg2, "auth_error", 10)
	_ = v9
	// line 436
	// line 429
	// line 430
	v10 := fmt.Sprintf("Hạn ngạch active (%s) vẫn đủ điều kiện (> 2%%)", 60, 1)
	_ = v10
	v11 := r.emitStatus(4, v10)
	_ = v11
	// line 431
	// line 454
	// line 431
	// line 454
	return
	// line 437
	v12 := r.telemetryMaySwitch(arg1, arg2, v10)
	_ = v12
	// line 438
	// line 437
	// line 442
	if v12 == nil {
		goto L_06c1
	}
	// line 445
	v13 := fmt.Sprintf("Hạn ngạch active (%s) đã cạn (<= 2%%), kích hoạt chuyển đổi", 75, 1)
	_ = v13
	v14 := r.emitStatus(10, v13)
	_ = v14
	// line 446
	// line 458
	v15 := r.TriggerSwitchWithChats(arg1, arg2, "quota_depleted", 14)
	_ = v15
	// line 447
	v16 := errors.Is(v15, 14)
	_ = v16
	if v16 == nil {
		goto L_0685
	}
	// line 448
	// line 454
	// line 448
	// line 454
	return
L_0685:
	// line 450
	// line 454
	// line 450
	// line 454
	return
L_06c1:
	// line 443
	// line 454
	// line 443
	// line 454
	return
	// line 437
	// line 439
	v17 := r.emitStatus("Tạm h", 7)
	_ = v17
	// line 440
	// line 454
	// line 440
	// line 454
	return
	// line 432
	// line 434
	v18 := fmt.Sprintf("Hạn ngạch active (%s) bất định (UNCERTAIN), cấm tự động chuyển", 80, 1)
	_ = v18
	v19 := r.emitStatus(4, v18)
	_ = v19
	// line 435
	// line 454
	// line 435
	// line 454
	return
	// line 453
	// line 454
	// line 453
	// line 454
	return
L_0873:
	// line 417
	// line 454
	// line 417
	// line 454
	return
L_089e:
	// line 412
	// line 454
	// line 412
	// line 454
	return
	// line 407
	// line 454
	// line 407
	// line 454
	return
L_08ec:
	// line 65
	// line 399
	// line 454
	// line 399
	// line 454
	return
	// line 396
	// line 454
	return
	// line 394
	// line 454
	// line 394
	// line 454
	return
L_0991:
	// line 388
	// line 454
	// line 388
	// line 454
	return
	// line 383
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).OnTelemetryUpdate.deferwrap1
// Source: internal/engines/codex/automation/controller.go:396 (VA: 0x140a0a280, Size: 32 bytes)
func _AutomationController_OnTelemetryUpdate_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 396
	// line 22
	// line 396
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).TriggerSwitch
// Source: internal/engines/codex/automation/controller.go:457 (VA: 0x140a044c0, Size: 128 bytes)
// Recovered signature: func(context.Context, string) error
func (r *AutomationController) TriggerSwitch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 457
	// line 458
	v1 := r.TriggerSwitchWithChats(arg1, arg2, arg3, arg4)
	_ = v1
	return
	// line 457
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).TriggerSwitchWithChats
// Source: internal/engines/codex/automation/controller.go:462 (VA: 0x140a04540, Size: 1152 bytes)
// Recovered signature: func(context.Context, string, []ipc.ChatTurnRef) error
func (r *AutomationController) TriggerSwitchWithChats(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 462
	// line 463
	// line 462
	// line 463
	if arg6 == nil {
		goto L_0101
	}
	// line 464
	v1 := time.Now(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 189
	// line 182
	if arg6 >= nil {
		goto L_009b
	}
	// line 183
L_009b:
	// line 1461
	// line 177
	// line 1461
	// line 464
	// line 466
	// line 480
	// line 476
	// line 480
	// line 488
L_0101:
	// line 466
	// line 19
	// line 466
	if r.enabled == nil {
		goto L_03e3
	}
	// line 463
	// line 29
	// line 471
	if 1 == nil {
		goto L_03c2
	}
	// line 474
	// line 480
	v2 := fmt.Sprintf("Bắt đầu chuyển tài khoản: %s", 38, 1, arg5)
	_ = v2
	// line 476
	// line 480
	goto L_0257
L_0257:
	v3 := r.emitStatus("SWITCHING", 9, v2)
	_ = v3
	// line 482
	// line 476
	if r.switcher == nil {
		goto L_0364
	}
	// line 482
	// line 485
	// line 486
	return
	// line 488
	v4 := r.executeSwitchLocked(arg1, arg2, arg3, arg4, arg5)
	_ = v4
	return
L_0364:
	// line 65
	// line 483
	return
L_03c2:
	// line 472
	return
L_03e3:
	// line 467
	return
	return
	// line 462
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).TriggerSwitchWithChats.deferwrap1
// Source: internal/engines/codex/automation/controller.go:474 (VA: 0x140a0a2a0, Size: 32 bytes)
func _AutomationController_TriggerSwitchWithChats_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 474
	// line 22
	// line 474
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).executeSwitchLocked
// Source: internal/engines/codex/automation/controller.go:491 (VA: 0x140a049c0, Size: 1952 bytes)
// Recovered signature: func(context.Context, string, []ipc.ChatTurnRef) error
func (r *AutomationController) executeSwitchLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 491
	// line 492
	if arg4 != 14 {
		goto L_006e
	}
	goto L_0070
L_006e:
L_0070:
	// line 493
	if 0 == nil {
		goto L_00ea
	}
	// line 494
	v1 := r.telemetryMaySwitch(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 497
	if v1 == nil {
		goto L_0221
	}
	// line 502
	// line 523
	// line 492
	// line 523
	// line 516
	// line 515
L_00ea:
	// line 502
	if r.store == 0 {
		goto L_01c1
	}
	// line 506
	if r.reloader == 0 {
		goto L_0161
	}
	// line 511
	v2 := r.buildCandidateEmails(arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 512
	if arg3 != nil {
		goto L_0152
	}
	// line 511
	// line 515
	// line 516
	goto L_02e6
L_0152:
	// line 513
	return
L_0161:
	// line 507
	v3 := arg3.emitStatus("ERROR", 5, "Reloader is nil", 15)
	_ = v3
	// line 65
	// line 508
	return
L_01c1:
	// line 503
	var recv4 any
	v4 := recv4.emitStatus(16, "ERROR", 5, "Account store is nil", 20)
	_ = v4
	// line 65
	// line 504
	return
L_0221:
	// line 498
	v5 := r.emitStatus("WARNING", 7, "Tạm hoãn chuyển nền để Watcher xử lý chat đang chạy hoặc vừa lỗi quota.", 93)
	_ = v5
	// line 499
	return
	// line 494
	// line 495
	s6 := "Tạm h" + 7 + arg7
	_ = s6
	v7 := r.emitStatus("Tạm h", 7, s6)
	_ = v7
	// line 496
	return
L_02d3:
	// line 517
	// line 516
L_02e6:
	if 7 <= nil {
		goto L_03cb
	}
	// line 517
	if 7 >= 0 {
		goto L_0384
	}
	// line 516
	// line 517
	// line 516
	// line 517
	// line 516
L_0384:
	// line 517
	goto L_02d3
L_03cb:
	// line 492
	// line 523
	// line 538
	// line 523
	// line 524
	// line 520
	// line 537
	if r.onSwitch == nil {
		goto L_05ac
	}
	// line 538
	// line 523
L_05ac:
	// line 540
	v8 := r.emitStatus("SWITCHED", 8)
	_ = v8
	// line 541
	return
	// line 523
	// line 525
	// line 526
	v9 := errors.As(8)
	_ = v9
	if v9 == nil {
		goto L_06e7
	}
	// line 528
	if r.safetyStop == nil {
		goto L_06c2
	}
	// line 529
	v10 := r.safetyStop.ExecuteSafetyStop(arg1, arg2, "no_candidates", 13)
	_ = v10
	// line 531
L_06c2:
	v11 := r.emitStatus("NO_CANDIDATE", 12, "No eligible Codex account", 25)
	_ = v11
	goto L_0725
L_06e7:
	// line 533
	v12 := r.emitStatus(5)
	_ = v12
L_0725:
	// line 535
	return
	// line 491
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).buildCandidateEmails
// Source: internal/engines/codex/automation/controller.go:543 (VA: 0x140a05160, Size: 2496 bytes)
// Recovered signature: func() ([]string, error)
func (r *AutomationController) buildCandidateEmails(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 543
	// line 545
	// line 544
	// line 545
	// line 544
	// line 546
	v1 := new(struct{})
	_ = v1
	goto L_00b9
L_00b9:
	return
	// line 548
	v2 := strings.TrimSpace(arg3, v1, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg3, v1, arg5)
	_ = v3
	// line 550
	// line 551
	if arg3 != nil {
		goto L_013b
	}
	// line 550
	// line 562
	goto L_0239
L_013b:
	// line 550
	// line 552
	s4 := "Lỗi" + v1 + arg5
	_ = s4
	v5 := r.emitStatus("Lỗi", 5, s4)
	_ = v5
	// line 553
	// line 551
	// line 553
	if arg3 == nil {
		goto L_01ab
	}
	goto L_01ae
L_01ab:
L_01ae:
	// line 26
	v6 := fmt.errorf("list accounts: %w", 17, arg3, 1)
	_ = v6
	if v6 != nil {
		goto L_0221
	}
	// line 31
	// line 65
	// line 553
L_0221:
	return
L_0236:
	// line 562
L_0239:
	if 0 <= v1 {
		goto L_07e9
	}
	// line 563
	goto L_0300
	v7 := strings.TrimSpace(1)
	_ = v7
	v8 := strings.EqualFold(v7, "on", 2)
	_ = v8
	// line 562
	// line 566
	// line 562
	// line 563
	// line 562
L_0300:
	// line 563
	// line 566
	v9 := strings.TrimSpace(v8)
	_ = v9
	v10 := strings.ToLower(v9, v8)
	_ = v10
	// line 567
	// line 598
	// line 567
	goto L_0373
	goto L_0373
	// line 595
	// line 598
	// line 567
	// line 595
L_0373:
	// line 567
	if v10 == nil {
		goto L_03c5
	}
	// line 562
	// line 568
	goto L_0236
L_03c5:
	// line 570
	v11 := v8.GetTokens()
	_ = v11
	// line 571
	goto L_03f4
	if 1 != nil {
		goto L_03ec
	}
	goto L_03f4
L_03ec:
	var recv12 any
	v12 := recv12.IsValid(1, v8)
	_ = v12
L_03f4:
	if v12 == nil {
		goto L_0445
	}
	// line 562
	// line 572
	goto L_0236
L_0445:
	// line 575
	if r.cache == nil {
		goto L_06e7
	}
	// line 576
	v13 := r.cache.Get(v10, v8)
	_ = v13
	if v13 == nil {
		goto L_06df
	}
	// line 579
	goto L_04c6
	// line 576
	// line 579
	v14 := strings.TrimSpace(v8)
	_ = v14
	v15 := strings.EqualFold(v14, "free", 4)
	_ = v15
	// line 582
L_04c6:
	// line 580
	// line 589
	// line 581
	// line 582
	// line 583
	// line 584
	// line 585
	// line 587
	// line 588
	// line 589
	// line 580
	if 0 < 0 {
		goto L_05d2
	}
	// line 591
	// line 580
	goto L_05f8
L_05d2:
	// line 589
	// line 562
L_05f8:
	// line 580
	// line 591
	// line 580
	// line 562
	// line 589
	// line 562
	// line 580
	// line 562
	// line 591
	goto L_0236
L_06df:
	// line 575
L_06e7:
	// line 595
	if 0 < 0 {
		goto L_0709
	}
	goto L_076d
L_0709:
	if 0 > 2 {
		goto L_073e
	}
	// line 562
	// line 595
	if 0 != nil {
		goto L_073e
	}
	if 0 != nil {
		goto L_073e
	}
	goto L_076d
L_073e:
	// line 575
	// line 595
L_076d:
	goto L_07aa
L_07aa:
	// line 562
	// line 595
	goto L_0236
L_07e9:
	// line 598
	v16 := FilterEligibleCandidates(v3)
	_ = v16
	// line 599
	v17 := SortCandidates(v16, v3)
	_ = v17
	// line 601
	// line 602
	goto L_086d
L_085f:
	// line 603
	// line 602
L_086d:
	// line 603
	if 0 >= 0 {
		goto L_08dd
	}
	// line 602
	// line 603
	// line 602
	// line 603
	// line 602
	// line 603
L_08dd:
	// line 602
	// line 603
	goto L_085f
	// line 605
	if 0 >= 0 {
		goto L_0946
	}
	// line 602
	// line 605
L_0946:
	// line 606
	return
	// line 543
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.isTurnStartedStale
// Source: internal/engines/codex/automation/controller.go:611 (VA: 0x140a05b20, Size: 256 bytes)
func isTurnStartedStale(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 611
	// line 612
	if arg0 <= nil {
		goto L_00bc
	}
	// line 616
	if arg0 <= 100000000000 {
		goto L_007b
	}
	// line 612
	// line 1671
	// line 612
	// line 1671
	// line 1665
	// line 1364
	// line 617
	goto L_0095
L_007b:
	// line 619
	// line 1665
	// line 1364
L_0095:
	// line 621
	v1 := arg1.Sub(arg2, arg3, arg0)
	_ = v1
	return
L_00bc:
	// line 613
	return
	// line 611
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).telemetryMaySwitch
// Source: internal/engines/codex/automation/controller.go:627 (VA: 0x140a05c20, Size: 1216 bytes)
func (r *AutomationController) telemetryMaySwitch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 627
	// line 628
	if r.nativeRetry == 0 {
		goto L_007c
	}
	// line 19
	// line 628
	// line 629
	return
L_007c:
	// line 628
	// line 114
	// line 631
	// line 1656
	// line 1657
	// line 114
	// line 1657
	// line 1659
	// line 1661
	// line 1660
	goto L_00fa
	// line 631
L_00fa:
	// line 1364
	// line 1665
	// line 631
	v1 := time.Since(arg3, 62135596800)
	_ = v1
	if v1 > 30000000000 {
		goto L_0144
	}
	// line 632
	return
L_0144:
	// line 634
	v2 := time.Now(arg3, 62135596800)
	_ = v2
	// line 635
	v3 := context.WithTimeout(2000000000, arg3, 62135596800)
	_ = v3
	// line 636
	// line 637
	v4 := v2.Add(-30000000000, 62135596800)
	_ = v4
	v5 := ipc.ScanTelemetryBlockingTurns(v3, v4)
	_ = v5
	// line 638
	// line 641
	goto L_022c
	// line 639
	return
L_0225:
	// line 641
L_022c:
	// line 648
	// line 643
	// line 648
	// line 641
	// line 642
	// line 643
	v6 := isTurnStartedStale(v2)
	_ = v6
	if v6 == nil {
		goto L_03c8
	}
	// line 641
	// line 644
	goto L_0225
	// line 648
	// line 651
	// line 652
	// line 111
	v7 := json.Unmarshal(64)
	_ = v7
	// line 652
	if v7 == nil {
		goto L_0397
	}
	goto L_03a8
L_0397:
	v8 := ipc.IsQuotaError(64)
	_ = v8
L_03a8:
	if v8 == nil {
		goto L_03fd
	}
	// line 641
	// line 653
	goto L_0225
L_03c8:
	// line 646
	return
L_03fd:
	// line 655
	return
	// line 657
	return
	return
	// line 627
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).emitStatus
// Source: internal/engines/codex/automation/controller.go:660 (VA: 0x140a060e0, Size: 544 bytes)
func (r *AutomationController) emitStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 660
	// line 667
	// line 664
	v1 := time.Now(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 665
	// line 667
	if r.onStatus == nil {
		goto L_0104
	}
	// line 668
	// line 671
L_0104:
	if r.statusChan != nil {
		goto L_01b3
	}
	// line 675
	// line 679
L_01b3:
	// line 683
	return
	// line 660
	goto L_0000
	return
}
