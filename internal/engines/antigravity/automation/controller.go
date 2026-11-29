// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/automation/controller.go).
package automation

import (
	"as-auto-switcher/internal/engines/antigravity/connector"
	"as-auto-switcher/internal/engines/antigravity/continuation"
	"as-auto-switcher/internal/engines/antigravity/manager"
	"as-auto-switcher/internal/engines/antigravity/reloader"
	"as-auto-switcher/internal/engines/antigravity/store"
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

type QuotaCategory string

type QuotaState string

type EntitlementStatus string

type CycleStatus string

type StatusCode string

// dbFile size=40 bytes
type dbFile struct {
	id    string    // +0x0
	mtime time.Time // +0x10
}

// subscription size=16 bytes
type subscription struct {
	cancel     context.CancelFunc // +0x0
	generation uint64             // +0x8
}

// CandidateExclusion size=40 bytes
type CandidateExclusion struct {
	Email     string `json:"email"`     // +0x0
	Criterion int    `json:"criterion"` // +0x10
	Reason    string `json:"reason"`    // +0x18
}

// resolvedModelInfo size=56 bytes
type resolvedModelInfo struct {
	ModelID    string // +0x0
	Alias      string // +0x10
	Label      string // +0x20
	LSDisabled bool   // +0x30
}

// StatusEvent size=72 bytes
type StatusEvent struct {
	Code      StatusCode `json:"code"`              // +0x0
	Message   string     `json:"message"`           // +0x10
	Timestamp time.Time  `json:"timestamp"`         // +0x20
	Details   any        `json:"details,omitempty"` // +0x38
}

// StandbyDetails size=80 bytes
type StandbyDetails struct {
	ActiveEmail        string               `json:"active_email"`          // +0x0
	ActiveModelID      string               `json:"active_model_id"`       // +0x10
	StandbyReasonCode  string               `json:"standby_reason_code"`   // +0x20
	BackupOnTokenCount int                  `json:"backup_on_token_count"` // +0x30
	Exclusions         []CandidateExclusion `json:"exclusions,omitempty"`  // +0x38
}

// SwitchDecision size=368 bytes
type SwitchDecision struct {
	ShouldSwitch          bool                 `json:"should_switch"`                     // +0x0
	Reason                string               `json:"reason"`                            // +0x8
	ActiveEmail           string               `json:"active_email"`                      // +0x18
	TriggerConversationID string               `json:"trigger_conversation_id,omitempty"` // +0x28
	TriggerModelID        string               `json:"trigger_model_id,omitempty"`        // +0x38
	CoActiveModels        []string             `json:"co_active_models,omitempty"`        // +0x48
	Evaluation            ModelQuotaEvaluation `json:"evaluation"`                        // +0x60
}

// CandidateAccount size=368 bytes
type CandidateAccount struct {
	Email        string                      `json:"email"`               // +0x0
	Index        int                         `json:"index"`               // +0x10
	Status       string                      `json:"status"`              // +0x18
	TokenValid   bool                        `json:"token_valid"`         // +0x28
	RefreshToken string                      `json:"-"`                   // +0x30
	HasFreshPoll bool                        `json:"has_fresh_poll"`      // +0x40
	Evaluation   ModelQuotaEvaluation        `json:"evaluation"`          // +0x48
	RawQuota     *telemetry.AccountQuotaData `json:"raw_quota,omitempty"` // +0x158
	Tier         string                      `json:"tier,omitempty"`      // +0x160
}

// recovery size=104 bytes
type recovery struct {
	attempts  int                // +0x0
	execution string             // +0x8
	step      string             // +0x18
	started   bool               // +0x28
	awaiting  bool               // +0x29
	sentAt    time.Time          // +0x30
	switching bool               // +0x48
	cancel    context.CancelFunc // +0x50
	ctx       context.Context    // +0x58
}

// ModelQuotaEvaluation size=272 bytes
type ModelQuotaEvaluation struct {
	AccountEmail     string            `json:"account_email"`              // +0x0
	Category         QuotaCategory     `json:"category"`                   // +0x10
	ModelID          string            `json:"model_id"`                   // +0x20
	ModelLabel       string            `json:"model_label,omitempty"`      // +0x30
	State            QuotaState        `json:"state"`                      // +0x40
	Entitlement      EntitlementStatus `json:"entitlement,omitempty"`      // +0x50
	FiveHourStatus   CycleStatus       `json:"five_hour_status,omitempty"` // +0x60
	WeeklyStatus     CycleStatus       `json:"weekly_status,omitempty"`    // +0x70
	ReasonCode       string            `json:"reason_code,omitempty"`      // +0x80
	FiveHourFraction float64           `json:"five_hour_fraction"`         // +0x90
	FiveHourDisabled bool              `json:"five_hour_disabled"`         // +0x98
	FiveHourReset    time.Time         `json:"five_hour_reset,omitempty"`  // +0xa0
	WeeklyFraction   float64           `json:"weekly_fraction"`            // +0xb8
	WeeklyDisabled   bool              `json:"weekly_disabled"`            // +0xc0
	WeeklyReset      time.Time         `json:"weekly_reset,omitempty"`     // +0xc8
	CanonicalReset   time.Time         `json:"canonical_reset,omitempty"`  // +0xe0
	ShouldSwitch     bool              `json:"should_switch"`              // +0xf8
	IsEligible       bool              `json:"is_eligible"`                // +0xf9
	Reason           string            `json:"reason,omitempty"`           // +0x100
}

// AutomationController size=304 bytes
type AutomationController struct {
	enabled           atomic.Bool                                            // +0x0
	isSwitching       atomic.Bool                                            // +0x4
	statusChan        chan StatusEvent                                       // +0x8
	mgr               *manager.AccountManager                                // +0x10
	pool              *telemetry.TelemetryPool                               // +0x18
	cache             *telemetry.QuotaCache                                  // +0x20
	retryCoord        *RetryCoordinator                                      // +0x28
	gate              *SwitchGate                                            // +0x30
	clientFinder      func(context.Context) (*connector.Client, error)       // +0x38
	activeThreadsFn   func(context.Context) ([]reloader.ActiveThread, error) // +0x40
	pbtxtPath         string                                                 // +0x48
	cliDataDir        string                                                 // +0x58
	activeModelID     string                                                 // +0x68
	activeModelAlias  string                                                 // +0x78
	activeModelLbl    string                                                 // +0x88
	discoveredTokens  []string                                               // +0x98
	modelCatalog      map[string]connector.ClientModelConfig                 // +0xb0
	timelineDir       string                                                 // +0xb8
	lastDiagKey       string                                                 // +0xc8
	evaluating        atomic.Bool                                            // +0xd8
	manualSwitch      atomic.Bool                                            // +0xdc
	retrySending      atomic.Int32                                           // +0xe0
	monitorMu         sync.Mutex                                             // +0xe4
	retrySendMu       sync.Mutex                                             // +0xec
	refreshNow        func()                                                 // +0xf8
	onTosStateChanged func(string, bool)                                     // +0x100
	ctx               context.Context                                        // +0x108
	cancel            context.CancelFunc                                     // +0x118
	running           atomic.Bool                                            // +0x120
	mu                sync.Mutex                                             // +0x124
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController
// Source: internal/engines/antigravity/automation/controller.go:126 (VA: 0x1409ca740, Size: 1888 bytes)
func NewAutomationController(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 126
	// line 132
	if arg3 != nil {
		goto L_0048
	}
	// line 133
	v1 := NewSwitchGate(arg3, arg4, arg5)
	_ = v1
	// line 135
L_0048:
	// line 140
	// line 142
	// line 135
	v2 := new(struct{})
	_ = v2
	// line 136
	// line 137
	// line 138
	// line 139
	// line 140
	// line 142
	// line 136
	goto L_0109
	// line 137
	// line 138
	// line 139
	// line 140
	// line 142
L_0109:
	// line 135
	// line 136
	// line 137
	// line 138
	// line 139
	// line 140
	// line 141
	// line 142
	// line 144
	goto L_0178
L_0178:
	// line 145
	goto L_01c9
L_01c9:
	// line 149
	goto L_020f
L_020f:
	// line 152
	goto L_0256
L_0256:
	// line 155
	goto L_029c
L_029c:
	// line 93
	// line 94
	// line 95
	// line 96
	// line 97
	// line 98
	// line 87
	v3 := new(struct{})
	_ = v3
	// line 88
	// line 89
	// line 90
	// line 93
	// line 94
	// line 95
	// line 96
	// line 97
	// line 98
	// line 88
	goto L_037e
	// line 89
	// line 90
	// line 93
	// line 94
	// line 95
	// line 96
	// line 97
	// line 88
	// line 98
L_037e:
	// line 87
	// line 88
	// line 89
	// line 90
	// line 91
	// line 92
	// line 93
	// line 94
	// line 95
	// line 96
	// line 97
	// line 98
	// line 100
	goto L_0418
L_0418:
	// line 101
	// line 148
	// line 101
	goto L_047b
	// line 148
	// line 101
	// line 148
L_047b:
	// line 101
	// line 148
	// line 159
	goto L_04c4
L_04c4:
	var recv4 any
	v4 := recv4.SetSwitchWithModelHandler(16, v3)
	_ = v4
	// line 162
	goto L_0516
L_0516:
	var recv5 any
	v5 := recv5.SetCLIRunningChecker(16, v3)
	_ = v5
	// line 165
	goto L_0566
L_0566:
	var recv6 any
	v6 := recv6.SetModelCacheHook(16, v3)
	_ = v6
	// line 168
	goto L_05b6
L_05b6:
	var recv7 any
	v7 := recv7.SetLastSwitchTimeProvider(16, v3)
	_ = v7
	// line 185
	goto L_0606
L_0606:
	var recv8 any
	v8 := recv8.SetAccountFreeChecker(16, v3)
	_ = v8
	// line 201
	goto L_0656
L_0656:
	var recv9 any
	v9 := recv9.SetTosDetectedHandler(16, v3)
	_ = v9
	// line 231
	goto L_06a6
L_06a6:
	var recv10 any
	v10 := recv10.SetTurnCompletedHandler(16, v3)
	_ = v10
	// line 269
	goto L_06f6
L_06f6:
	var recv11 any
	v11 := recv11.SetSendGuard(16, v3)
	_ = v11
	// line 285
	return
	// line 126
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController.func1
// Source: internal/engines/antigravity/automation/controller.go:149 (VA: 0x1409e4400, Size: 96 bytes)
func _NewAutomationController_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 149
	// line 150
	v1 := arg0.findClient(arg1, arg3, arg4, arg5)
	_ = v1
	return
	// line 149
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController.func2
// Source: internal/engines/antigravity/automation/controller.go:152 (VA: 0x1409e4380, Size: 128 bytes)
func _NewAutomationController_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 152
	// line 154
	// line 152
	// line 153
	v1 := arg1.monitorContext(arg2, arg3, arg4, arg5)
	_ = v1
	// line 1252
	v2 := v1.triggerSwitch(arg2, arg3)
	_ = v2
	// line 154
	return
	// line 152
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController.func3
// Source: internal/engines/antigravity/automation/controller.go:155 (VA: 0x1409e42e0, Size: 160 bytes)
func _NewAutomationController_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 155
	// line 156
	v1 := arg0.EmitStatus(arg1, arg2, arg3, arg4)
	_ = v1
	// line 157
	return
	// line 155
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController.func4
// Source: internal/engines/antigravity/automation/controller.go:159 (VA: 0x1409e41e0, Size: 256 bytes)
func _NewAutomationController_func4(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 159
	// line 161
	// line 159
	// line 160
	v1 := arg1.monitorContext(arg2, arg3, arg4, arg5)
	_ = v1
	v2 := v1.TriggerSwitchForConversation(arg2, arg3, arg4)
	_ = v2
	// line 161
	return
	// line 159
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController.func5
// Source: internal/engines/antigravity/automation/controller.go:162 (VA: 0x1409e41a0, Size: 64 bytes)
func _NewAutomationController_func5(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 162
	// line 163
	goto L_0025
	v1 := arg1.HasRunningCLI(arg3, arg4, arg5)
	_ = v1
L_0025:
	return
	// line 162
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController.func6
// Source: internal/engines/antigravity/automation/controller.go:165 (VA: 0x1409e4100, Size: 160 bytes)
func _NewAutomationController_func6(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 165
	// line 166
	v1 := arg0.cacheResolvedModel(arg1, arg2, arg3, arg4)
	_ = v1
	// line 167
	return
	// line 165
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController.func7
// Source: internal/engines/antigravity/automation/controller.go:168 (VA: 0x1409e3fc0, Size: 320 bytes)
func _NewAutomationController_func7(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 168
	// line 170
	goto L_0118
	// line 168
	// line 171
	v1 := arg3.ContinuationService(arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0042
	}
	goto L_0091
L_0042:
	// line 172
	v2 := v1.LastSwitchAt(arg3, arg4, arg5)
	_ = v2
	v3 := v2.After()
	_ = v3
L_0091:
	// line 176
	var recv4 any
	v4 := recv4.CLIContinuationService()
	_ = v4
	if v4 != nil {
		goto L_00c4
	}
	goto L_0118
L_00c4:
	// line 177
	v5 := v4.LastSwitchAt()
	_ = v5
	v6 := v5.After()
	_ = v6
L_0118:
	// line 182
	return
	// line 168
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController.func8
// Source: internal/engines/antigravity/automation/controller.go:185 (VA: 0x1409e3e80, Size: 320 bytes)
func _NewAutomationController_func8(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 185
	// line 186
	v1 := strings.TrimSpace(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	// line 187
	// line 186
	// line 188
	v2 := context.WithTimeout(v1, 2000000000, arg3, arg4, arg5)
	_ = v2
	// line 189
	// line 1984
	v3 := v2.resolveActiveIdentity(arg3, arg4, arg5)
	_ = v3
	// line 190
	// line 191
	if arg5 == nil {
		goto L_00b4
	}
	goto L_00c5
L_00b4:
	// line 192
	v4 := strings.TrimSpace(v3, arg3, arg5)
	_ = v4
L_00c5:
	// line 198
	goto L_00d1
L_00d1:
	// line 195
	// line 198
	v5 := v4.resolveActiveAccountTier(arg5)
	_ = v5
	goto L_00f9
L_00f9:
	return
	// line 196
	return
	// line 185
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController.func9
// Source: internal/engines/antigravity/automation/controller.go:201 (VA: 0x1409e3b00, Size: 896 bytes)
func _NewAutomationController_func9(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 201
	// line 203
	// line 201
	// line 202
	v1 := arg0.resolveActiveEmailForTos(arg1, arg3, arg4, arg5)
	_ = v1
	// line 203
	// line 202
	// line 206
	v2 := strings.TrimSpace(arg2, arg3, arg1, arg4, arg5)
	_ = v2
	// line 207
	v3 := arg3.Store(arg4, arg5)
	_ = v3
	if v3 != nil {
		goto L_00aa
	}
	// line 224
	// line 210
	// line 224
	// line 207
	goto L_00ec
L_00aa:
	// line 208
	v4 := arg3.Store(arg4, arg5)
	_ = v4
	v5 := v4.SetAccountTosState(v1, "runtime", 7, v2)
	_ = v5
	// line 224
	// line 210
	// line 224
L_00ec:
	// line 210
	// line 211
	v6 := v1.Get("runtime", 7, v2)
	_ = v6
	// line 212
	if v6 == nil {
		goto L_0125
	}
	// line 228
	// line 212
	goto L_028c
L_0125:
	// line 218
	// line 219
	v7 := time.Now(v6, v1, v2)
	_ = v7
	// line 1369
	// line 221
	// line 227
	if v6 >= nil {
		goto L_0172
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_0172:
	// line 222
	// line 219
	// line 213
L_0192:
	if v6 != nil {
		goto L_0192
	}
	// line 214
	// line 215
	// line 216
	// line 217
	// line 218
	// line 219
	// line 213
L_028c:
	// line 222
	// line 223
	// line 224
	// line 223
	goto L_02d5
	// line 224
	// line 223
	// line 224
L_02d5:
	// line 223
	// line 224
	// line 225
	v8 := v7.Update(v1, v6)
	_ = v8
	// line 226
	v9 := v6.SaveToDisk()
	_ = v9
	// line 228
	v10 := v1.notifyTosStateChanged(1, v6)
	_ = v10
	// line 229
	return
	// line 204
	return
	// line 201
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController.func10
// Source: internal/engines/antigravity/automation/controller.go:231 (VA: 0x1409e3780, Size: 896 bytes)
func _NewAutomationController_func10(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 231
	// line 232
	v1 := arg0.resolveActiveEmailForTos(arg1, arg3, arg4, arg5)
	_ = v1
	// line 233
	// line 232
	// line 237
	goto L_00cb
	// line 238
	v2 := v1.Get(arg3, arg5)
	_ = v2
	if v2 == nil {
		goto L_00b4
	}
	goto L_00ba
	v3 := strings.TrimSpace(arg3, arg5)
	_ = v3
	v4 := strings.EqualFold(v3, "runtime", 7, arg5)
	_ = v4
	if v4 == nil {
		goto L_00b0
	}
	goto L_00ba
L_00b0:
	goto L_00ba
L_00b4:
	goto L_00ba
L_00ba:
	// line 242
	// line 266
	// line 242
	// line 266
L_00cb:
	// line 242
	if 0 == nil {
		goto L_00d7
	}
	goto L_010d
L_00d7:
	goto L_010d
	var recv5 any
	v5 := recv5.Store(7, arg5)
	_ = v5
	// line 266
	// line 250
	// line 266
	// line 242
	// line 247
L_010d:
	// line 242
	// line 243
	var recv6 any
	v6 := recv6.Store(7, arg5)
	_ = v6
	v7 := v6.GetAccountTosState(v1, 7, arg5)
	_ = v7
	if arg5 == nil {
		goto L_0136
	}
	goto L_0170
L_0136:
	if 0 != nil {
		goto L_0142
	}
	goto L_0170
L_0142:
	v8 := strings.TrimSpace(7, arg5)
	_ = v8
	v9 := strings.EqualFold(v8, "runtime", 7, arg5)
	_ = v9
	if v9 == nil {
		goto L_016b
	}
	goto L_0170
L_016b:
L_0170:
	// line 250
	// line 266
	// line 247
	// line 266
	// line 247
	if 0 == nil {
		goto L_0343
	}
	// line 250
	var recv10 any
	v10 := recv10.Store(7, arg5)
	_ = v10
	if v10 != nil {
		goto L_01b0
	}
	// line 266
	// line 253
	// line 266
	// line 250
	goto L_01dc
L_01b0:
	// line 251
	var recv11 any
	v11 := recv11.Store(7, arg5)
	_ = v11
	v12 := v11.ClearAccountTosState(v1, 7, arg5)
	_ = v12
	// line 266
	// line 253
	// line 266
L_01dc:
	// line 253
	// line 254
	v13 := v1.Get(7, arg5)
	_ = v13
	if v13 == nil {
		goto L_031e
	}
	// line 255
	// line 256
	// line 257
	// line 256
	// line 257
	// line 256
	// line 257
	// line 258
	// line 254
	// line 258
	v14 := connector.IsTOSViolationError()
	_ = v14
	if v14 == nil {
		goto L_02f2
	}
	// line 259
	// line 260
	// line 259
	// line 260
	// line 259
	// line 260
	goto L_02fc
L_02f2:
	// line 262
	// line 258
	goto L_02fc
	// line 262
L_02fc:
	v15 := v14.Update()
	_ = v15
	// line 263
	var recv16 any
	v16 := recv16.SaveToDisk()
	_ = v16
L_031e:
	// line 266
	v17 := v1.notifyTosStateChanged()
	_ = v17
	// line 267
	return
L_0343:
	// line 248
	return
	// line 234
	return
	// line 231
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController.func11
// Source: internal/engines/antigravity/automation/controller.go:269 (VA: 0x1409e3440, Size: 608 bytes)
func _NewAutomationController_func11(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 269
	// line 63
	// line 269
	// line 271
	// line 270
	// line 271
	// line 272
	// line 63
	// line 46
	// line 70
	// line 277
	// line 273
	// line 19
	// line 274
	// line 19
	// line 274
	goto L_0107
L_0107:
	goto L_0152
	// line 19
	// line 274
	goto L_0152
	// line 277
	// line 274
	// line 277
L_0152:
	// line 274
	// line 275
	return
	// line 277
	v1 := _NewAutomationController_func11_1.TryExecute(_NewAutomationController_func11_deferwrap1)
	_ = v1
	// line 283
	return
	return
	// line 269
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController.func11.deferwrap1
// Source: internal/engines/antigravity/automation/controller.go:271 (VA: 0x1409e3760, Size: 32 bytes)
func _NewAutomationController_func11_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 271
	// line 94
	// line 271
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController.func11.deferwrap2
// Source: internal/engines/antigravity/automation/controller.go:273 (VA: 0x1409e3720, Size: 64 bytes)
func _NewAutomationController_func11_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 273
	// line 65
	// line 194
	// line 195
	// line 198
	// line 273
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.NewAutomationController.func11.1
// Source: internal/engines/antigravity/automation/controller.go:277 (VA: 0x1409e36a0, Size: 128 bytes)
func _NewAutomationController_func11_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 277
	// line 278
	// line 19
	// line 278
	// line 19
	// line 278
	goto L_0033
L_0033:
	if 1 != nil {
		goto L_0054
	}
	// line 19
	// line 278
	// line 277
	// line 278
L_0054:
	// line 279
	return
	// line 281
	return
	// line 277
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).SetClientFinder
// Source: internal/engines/antigravity/automation/controller.go:289 (VA: 0x1409caea0, Size: 224 bytes)
// Recovered signature: func(func(context.Context) (*connector.Client, error))
func (r *AutomationController) SetClientFinder(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 289
	// line 63
	// line 290
	// line 63
	// line 46
	// line 70
	// line 291
	// line 292
	// line 291
	// line 292
	r.clientFinder = arg1
	// line 293
	return
	return
	// line 289
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).SetClientFinder.deferwrap1
// Source: internal/engines/antigravity/automation/controller.go:291 (VA: 0x1409e4460, Size: 64 bytes)
func _AutomationController_SetClientFinder_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 291
	// line 65
	// line 194
	// line 195
	// line 198
	// line 291
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).SetActiveThreadsScanner
// Source: internal/engines/antigravity/automation/controller.go:296 (VA: 0x1409caf80, Size: 224 bytes)
// Recovered signature: func(func(context.Context) ([]reloader.ActiveThread, error))
func (r *AutomationController) SetActiveThreadsScanner(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 296
	// line 63
	// line 297
	// line 63
	// line 46
	// line 70
	// line 298
	// line 299
	// line 298
	// line 299
	r.activeThreadsFn = arg1
	// line 300
	return
	return
	// line 296
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).SetActiveThreadsScanner.deferwrap1
// Source: internal/engines/antigravity/automation/controller.go:298 (VA: 0x1409e44a0, Size: 64 bytes)
func _AutomationController_SetActiveThreadsScanner_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 298
	// line 65
	// line 194
	// line 195
	// line 198
	// line 298
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).SetCLIDataDir
// Source: internal/engines/antigravity/automation/controller.go:303 (VA: 0x1409cb060, Size: 288 bytes)
// Recovered signature: func(string)
func (r *AutomationController) SetCLIDataDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 303
	// line 63
	// line 304
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 46
	// line 304
	// line 305
	// line 63
	// line 46
	// line 70
	// line 306
	// line 198
	// line 306
	r.cliDataDir = v1
	// line 307
	// line 308
	// line 65
	// line 194
	// line 195
	// line 307
	// line 198
	// line 309
	// line 310
	// line 309
	if r.retryCoord == nil {
		goto L_00e5
	}
	// line 310
	v2 := r.retryCoord.SetCLIDataDir(v1, -1, arg5)
	_ = v2
L_00e5:
	// line 312
	return
	// line 303
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).effectiveCLIDataDir
// Source: internal/engines/antigravity/automation/controller.go:314 (VA: 0x1409cb180, Size: 256 bytes)
// Recovered signature: func() string
func (r *AutomationController) effectiveCLIDataDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 314
	// line 46
	// line 63
	// line 315
	// line 63
	// line 46
	// line 70
	// line 198
	// line 316
	// line 317
	// line 65
	// line 194
	// line 195
	// line 316
	// line 198
	// line 319
	// line 318
	// line 771
	// line 321
	v1 := os.Getenv("ANTIGRAVITY_CLI_LIVE_QA", 23, "0", arg3, -1, arg5)
	_ = v1
	// line 322
	return
	// line 324
	v2 := paths.AntigravityCLIDataDir("0", arg3, -1, arg5)
	_ = v2
	return
	// line 319
	return
	// line 314
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).defaultScanActiveThreads
// Source: internal/engines/antigravity/automation/controller.go:327 (VA: 0x1409cb280, Size: 2080 bytes)
// Recovered signature: func(context.Context) ([]reloader.ActiveThread, error)
func (r *AutomationController) defaultScanActiveThreads(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 327
	// line 328
	if arg1 == nil {
		goto L_0064
	}
	if arg2 != nil {
		goto L_055b
	}
	// line 331
L_0064:
	v1 := r.effectiveCLIDataDir(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 771
	// line 333
	v2 := os.Getenv("ANTIGRAVITY_CLI_LIVE_QA", 23, "0", arg3, arg4, arg5)
	_ = v2
	// line 334
	return
	// line 347
	// line 337
	v3 := time.Now(arg5)
	_ = v3
	// line 771
	// line 341
	goto L_0154
	v4 := os.Getenv("ANTIGRAVITY_CLI_LIVE_QA", 23, arg5)
	_ = v4
	goto L_0135
L_0135:
	// line 342
	// line 341
	goto L_0154
L_0154:
	if 1 != nil {
		goto L_0169
	}
	goto L_021d
L_0169:
	// line 342
	v5 := reloader.ScanActiveConversations(v3)
	_ = v5
	// line 343
	v6 := errors.Is(v3)
	_ = v6
	// line 348
L_021d:
	// line 347
	goto L_03ef
	// line 349
	// line 131
	v7 := filepath.join(2, v3)
	_ = v7
	// line 350
	// line 131
	v8 := filepath.join(v7, 2, v3)
	_ = v8
	// line 348
	v9 := reloader.ScanActiveConversations(v7, v8, v3)
	_ = v9
	// line 353
	v10 := errors.Is(v3)
	_ = v10
	// line 358
	// line 370
	// line 358
	// line 370
	// line 360
	// line 359
L_03ef:
	// line 358
	// line 359
	if 0 != nil {
		goto L_042d
	}
	// line 362
	// line 363
	return
	// line 365
	return
L_042d:
	// line 360
	return
	// line 358
	// line 368
	if 0 > 8 {
		goto L_04c2
	}
L_047f:
	if 0 != 8 {
		goto L_047f
	}
L_04c2:
	// line 369
	// line 370
	goto L_058d
L_055b:
	// line 329
	return
	// line 370
L_058d:
	if 0 >= 2 {
		goto L_07cc
	}
	// line 371
	goto L_05e0
L_05b0:
	// line 370
	// line 371
L_05e0:
	// line 372
	// line 371
	// line 372
	v11 := strings.TrimSpace()
	_ = v11
	v12 := strings.ToLower(v11)
	_ = v12
	// line 373
	// line 372
	// line 373
	// line 371
	// line 374
	goto L_05b0
	// line 376
	// line 378
	// line 377
	// line 378
	goto L_0719
L_0719:
	// line 371
	// line 378
	// line 371
	// line 378
	goto L_05b0
L_07cc:
	// line 381
	return
	// line 327
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).scanActiveThreads
// Source: internal/engines/antigravity/automation/controller.go:384 (VA: 0x1409cbaa0, Size: 704 bytes)
func (r *AutomationController) scanActiveThreads(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 384
	// line 63
	// line 46
	// line 63
	// line 385
	// line 63
	// line 46
	// line 70
	// line 391
	// line 386
	// line 391
	// line 198
	// line 386
	// line 387
	// line 65
	// line 194
	// line 195
	// line 386
	// line 198
	// line 391
	// line 402
	// line 391
	// line 388
	if r.activeThreadsFn == nil {
		goto L_0119
	}
	// line 391
	// line 392
	if r.activeThreadsFn != nil {
		goto L_010a
	}
	// line 391
	// line 395
	// line 391
	// line 395
	goto L_014e
L_010a:
	// line 393
	return
L_0119:
	// line 389
	return
L_0128:
	// line 395
	// line 405
L_014e:
	// line 395
	// line 396
	// line 395
	// line 396
	v1 := strings.TrimSpace(arg2, r.activeThreadsFn, -1)
	_ = v1
	// line 397
	v2 := arg2.EffectiveModelID(r.activeThreadsFn, -1)
	_ = v2
	// line 398
	v3 := strings.TrimSpace(arg2, r.activeThreadsFn, -1)
	_ = v3
	// line 399
	// line 402
	v4 := r.cacheResolvedModel(v2, v1, v3)
	_ = v4
	// line 399
	goto L_0128
	// line 405
	return
	// line 384
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).SetPbtxtPath
// Source: internal/engines/antigravity/automation/controller.go:409 (VA: 0x1409cbd60, Size: 256 bytes)
// Recovered signature: func(string)
func (r *AutomationController) SetPbtxtPath(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 409
	// line 63
	// line 410
	// line 63
	// line 46
	// line 70
	// line 412
	// line 411
	// line 412
	// line 411
	// line 412
	r.pbtxtPath = arg1
	// line 413
	return
	return
	// line 409
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).SetPbtxtPath.deferwrap1
// Source: internal/engines/antigravity/automation/controller.go:411 (VA: 0x1409e44e0, Size: 64 bytes)
func _AutomationController_SetPbtxtPath_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 411
	// line 65
	// line 194
	// line 195
	// line 198
	// line 411
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).SetDiscoveredTokens
// Source: internal/engines/antigravity/automation/controller.go:416 (VA: 0x1409cbe60, Size: 608 bytes)
// Recovered signature: func([]string)
func (r *AutomationController) SetDiscoveredTokens(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 416
	// line 63
	// line 416
	// line 63
	// line 417
	// line 63
	// line 46
	// line 70
	// line 419
	// line 418
	// line 419
	// line 420
	goto L_00f0
L_00d0:
L_00f0:
	// line 421
	v1 := strings.TrimSpace(arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg5)
	_ = v2
	// line 422
	if arg2 < arg5 {
		goto L_0143
	}
	goto L_0176
L_0143:
	// line 421
	// line 422
L_0176:
	goto L_00d0
	// line 421
	goto L_00d0
	// line 425
	r.discoveredTokens = v2
	// line 426
	return
	return
	// line 416
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).SetDiscoveredTokens.deferwrap1
// Source: internal/engines/antigravity/automation/controller.go:418 (VA: 0x1409e4520, Size: 64 bytes)
func _AutomationController_SetDiscoveredTokens_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 418
	// line 65
	// line 194
	// line 195
	// line 198
	// line 418
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).getDiscoveredTokens
// Source: internal/engines/antigravity/automation/controller.go:428 (VA: 0x1409cc0c0, Size: 384 bytes)
// Recovered signature: func() []string
func (r *AutomationController) getDiscoveredTokens(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 428
	// line 63
	// line 428
	// line 63
	// line 429
	// line 63
	// line 46
	// line 70
	// line 430
	// line 431
	// line 432
	return
	// line 431
	// line 434
	// line 435
	// line 436
	return
	return
	// line 428
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).getDiscoveredTokens.deferwrap1
// Source: internal/engines/antigravity/automation/controller.go:430 (VA: 0x1409e4560, Size: 64 bytes)
func _AutomationController_getDiscoveredTokens_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 430
	// line 65
	// line 194
	// line 195
	// line 198
	// line 430
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).SetTimelineDir
// Source: internal/engines/antigravity/automation/controller.go:440 (VA: 0x1409cc240, Size: 288 bytes)
// Recovered signature: func(string)
func (r *AutomationController) SetTimelineDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 440
	// line 63
	// line 440
	// line 63
	// line 441
	// line 63
	// line 46
	// line 70
	// line 443
	// line 442
	// line 443
	// line 442
	// line 443
	v1 := strings.TrimSpace(arg1, arg2, arg3, _AutomationController_SetTimelineDir_deferwrap1, arg5)
	_ = v1
	r.timelineDir = v1
	// line 444
	return
	return
	// line 440
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).SetTimelineDir.deferwrap1
// Source: internal/engines/antigravity/automation/controller.go:442 (VA: 0x1409e45a0, Size: 64 bytes)
func _AutomationController_SetTimelineDir_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 442
	// line 65
	// line 194
	// line 195
	// line 198
	// line 442
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).resolveTimelineDir
// Source: internal/engines/antigravity/automation/controller.go:446 (VA: 0x1409cc360, Size: 352 bytes)
// Recovered signature: func() string
func (r *AutomationController) resolveTimelineDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 446
	// line 63
	// line 46
	// line 63
	// line 447
	// line 63
	// line 46
	// line 70
	// line 198
	// line 448
	// line 449
	// line 65
	// line 194
	// line 195
	// line 448
	// line 198
	// line 451
	// line 453
	// line 450
	// line 453
	if r.mgr != nil {
		goto L_00aa
	}
	goto L_00ba
L_00aa:
	v1 := r.mgr.Store(arg3, -1, arg5)
	_ = v1
	// line 454
L_00ba:
	// line 453
	if 0 == nil {
		goto L_00ef
	}
	// line 454
	v2 := r.mgr.Store(arg3, -1, arg5)
	_ = v2
	// line 84
	// line 454
	goto L_00e5
	// line 87
	// line 471
	v3 := filepath.Dir(arg3, -1, arg5)
	_ = v3
L_00e5:
	// line 454
	v4 := strings.TrimSpace(v3, arg3, -1, arg5)
	_ = v4
L_00ef:
	// line 458
	return
	// line 455
	// line 131
	v5 := filepath.join(3, arg3, -1, arg5)
	_ = v5
	// line 455
	return
	// line 451
	return
	// line 446
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).cacheResolvedModel
// Source: internal/engines/antigravity/automation/controller.go:461 (VA: 0x1409cc4c0, Size: 896 bytes)
// Recovered signature: func(string, string, string)
func (r *AutomationController) cacheResolvedModel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 461
	// line 463
	// line 462
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 463
	// line 462
	// line 466
	// line 468
	// line 469
	// line 471
	// line 472
	// line 46
	// line 462
	// line 474
	// line 63
	if 1 != nil {
		goto L_0154
	}
	// line 70
	// line 478
	// line 479
	// line 478
	// line 479
	// line 475
	// line 198
L_0154:
	// line 475
	if r.modelCatalog != 0 {
		goto L_01a7
	}
	// line 476
	goto L_0193
L_0193:
	r.modelCatalog = arg6
	// line 478
L_01a7:
	// line 479
	v3 := strings.TrimSpace(arg3, arg4, v2, r.modelCatalog, r)
	_ = v3
	v4 := strings.ToLower(v3, v2, r.modelCatalog, r)
	_ = v4
	// line 480
	// line 482
	// line 65
	// line 194
	// line 195
	// line 198
	// line 483
	return
	// line 464
	return
	// line 461
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).lookupCatalogModel
// Source: internal/engines/antigravity/automation/controller.go:485 (VA: 0x1409cc840, Size: 640 bytes)
func (r *AutomationController) lookupCatalogModel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 485
	// line 487
	// line 485
	// line 486
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 487
	// line 46
	// line 486
	// line 490
	// line 63
	if 1 != nil {
		goto L_00c4
	}
	// line 486
	// line 70
	// line 491
L_00c4:
	// line 492
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_01be
	}
	// line 491
	// line 198
	// line 493
	// line 491
L_01be:
	// line 493
	return
	// line 488
	return
	// line 485
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).clearDiagnosticKey
// Source: internal/engines/antigravity/automation/controller.go:496 (VA: 0x1409ccac0, Size: 192 bytes)
// Recovered signature: func()
func (r *AutomationController) clearDiagnosticKey(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 496
	// line 46
	// line 63
	// line 497
	// line 63
	// line 46
	// line 70
	// line 198
	// line 498
	r.lastDiagKey = 0
	// line 499
	// line 65
	// line 194
	// line 195
	// line 198
	// line 500
	return
	// line 496
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).recordDiagnosticTimeline
// Source: internal/engines/antigravity/automation/controller.go:502 (VA: 0x1409ccb80, Size: 544 bytes)
// Recovered signature: func(string, string, string)
func (r *AutomationController) recordDiagnosticTimeline(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 502
	// line 504
	// line 503
	v1 := r.resolveTimelineDir(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 504
	// line 503
	// line 46
	// line 503
	// line 507
	// line 63
	if 1 != nil {
		goto L_00a6
	}
	// line 70
	// line 514
	// line 508
	// line 514
	// line 198
L_00a6:
	// line 508
	if arg4 != nil {
		goto L_0119
	}
	if r.lastDiagKey == nil {
		goto L_00fd
	}
	// line 509
	// line 65
	// line 194
	// line 195
	if r.lastDiagKey == nil {
		goto L_00f7
	}
	// line 198
L_00f7:
	// line 510
	return
L_00fd:
	// line 514
	// line 512
	// line 514
	// line 198
	// line 512
L_0119:
	goto L_014e
L_014e:
	r.lastDiagKey = arg3
	// line 513
	// line 65
	// line 194
	// line 195
	// line 198
	// line 514
	v2 := manager.LogSwitchEvent(v1, arg1, arg2, arg5, arg6)
	_ = v2
	// line 515
	return
	// line 505
	return
	// line 502
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).RetryCoordinator
// Source: internal/engines/antigravity/automation/controller.go:519 (VA: 0x1409ccda0, Size: 32 bytes)
// Recovered signature: func() *RetryCoordinator
func (r *AutomationController) RetryCoordinator(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 519
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).Gate
// Source: internal/engines/antigravity/automation/controller.go:524 (VA: 0x1409ccdc0, Size: 32 bytes)
// Recovered signature: func() *SwitchGate
func (r *AutomationController) Gate(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 524
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).IsEnabled
// Source: internal/engines/antigravity/automation/controller.go:529 (VA: 0x1409ccde0, Size: 32 bytes)
// Recovered signature: func() bool
func (r *AutomationController) IsEnabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 529
	// line 19
	// line 529
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).SetEnabled
// Source: internal/engines/antigravity/automation/controller.go:534 (VA: 0x1409cce00, Size: 224 bytes)
// Recovered signature: func(bool)
func (r *AutomationController) SetEnabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 534
	// line 25
	// line 535
	// line 25
	// line 536
	if arg1 == arg1 {
		goto L_00b5
	}
	// line 34
	// line 539
	v1 := r.clearDiagnosticKey(arg1, arg3, arg4, arg5)
	_ = v1
	// line 540
	v2 := r.syncMonitoring(arg1, arg3, arg4, arg5)
	_ = v2
	// line 34
	// line 541
	if arg1 == nil {
		goto L_0087
	}
	// line 542
	v3 := r.EmitStatus("IDLE", 4, "Tự động chuyển tài khoản: BẬT", 41)
	_ = v3
	// line 543
	v4 := r.requestFreshQuota(4, "Tự động chuyển tài khoản: BẬT", 41)
	_ = v4
	goto L_00af
L_0087:
	// line 545
	v5 := r.EmitStatus("IDLE", 4, "Tự động chuyển tài khoản: TẮT", 41)
	_ = v5
L_00af:
	// line 547
	return
L_00b5:
	// line 537
	return
	// line 534
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).SetQuotaRefresh
// Source: internal/engines/antigravity/automation/controller.go:550 (VA: 0x1409ccee0, Size: 192 bytes)
// Recovered signature: func(func())
func (r *AutomationController) SetQuotaRefresh(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 550
	// line 46
	// line 63
	// line 551
	// line 63
	// line 46
	// line 70
	// line 198
	// line 552
	r.refreshNow = arg1
	// line 553
	// line 65
	// line 194
	// line 195
	// line 198
	// line 554
	return
	// line 550
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).SetTosStateChangedHandler
// Source: internal/engines/antigravity/automation/controller.go:557 (VA: 0x1409ccfa0, Size: 192 bytes)
// Recovered signature: func(func(string, bool))
func (r *AutomationController) SetTosStateChangedHandler(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 557
	// line 46
	// line 63
	// line 558
	// line 63
	// line 46
	// line 70
	// line 198
	// line 559
	r.onTosStateChanged = arg1
	// line 560
	// line 65
	// line 194
	// line 195
	// line 198
	// line 561
	return
	// line 557
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).notifyTosStateChanged
// Source: internal/engines/antigravity/automation/controller.go:563 (VA: 0x1409cd060, Size: 256 bytes)
// Recovered signature: func(string, bool)
func (r *AutomationController) notifyTosStateChanged(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 563
	// line 63
	// line 46
	// line 63
	// line 564
	// line 63
	if 1 != nil {
		goto L_0070
	}
	// line 46
	// line 70
	// line 568
	// line 565
	// line 568
	// line 198
	// line 568
L_0070:
	// line 565
	// line 566
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_00b1
	}
	// line 565
	// line 198
	// line 568
	// line 567
L_00b1:
	if r.onTosStateChanged == nil {
		goto L_00c6
	}
	// line 568
L_00c6:
	// line 570
	return
	// line 563
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).resolveActiveEmailForTos
// Source: internal/engines/antigravity/automation/controller.go:572 (VA: 0x1409cd160, Size: 256 bytes)
// Recovered signature: func(string) string
func (r *AutomationController) resolveActiveEmailForTos(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 572
	// line 574
	// line 573
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 574
	// line 577
	if r.mgr == 0 {
		goto L_00b8
	}
	// line 573
	// line 578
	v2 := context.WithTimeout(v1, 2000000000, arg3, arg4, arg5)
	_ = v2
	// line 579
	// line 1984
	v3 := r.mgr.resolveActiveIdentity(v2, arg3, arg4, arg5)
	_ = v3
	// line 580
	// line 581
	if arg5 == nil {
		goto L_00a9
	}
	goto L_00b8
L_00a9:
	// line 582
	v4 := strings.TrimSpace(v3, arg3, arg5)
	_ = v4
L_00b8:
	// line 585
	return
	// line 575
	return
	// line 572
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).requestFreshQuota
// Source: internal/engines/antigravity/automation/controller.go:587 (VA: 0x1409cd260, Size: 192 bytes)
// Recovered signature: func()
func (r *AutomationController) requestFreshQuota(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 587
	// line 46
	// line 63
	// line 588
	// line 63
	// line 46
	// line 70
	// line 198
	// line 589
	// line 590
	// line 65
	// line 194
	// line 195
	// line 589
	// line 198
	// line 591
	if r.refreshNow == nil {
		goto L_008d
	}
	// line 592
L_008d:
	// line 594
	return
	// line 587
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).monitorContext
// Source: internal/engines/antigravity/automation/controller.go:595 (VA: 0x1409cd320, Size: 288 bytes)
// Recovered signature: func() context.Context
func (r *AutomationController) monitorContext(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 595
	// line 63
	// line 596
	// line 63
	if 1 != nil {
		goto L_0053
	}
	// line 46
	// line 70
	// line 597
L_0053:
	// line 598
	if r.ctx == nil {
		goto L_00b6
	}
	// line 599
	return
L_00b6:
	// line 601
	return
	return
	// line 595
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).monitorContext.deferwrap1
// Source: internal/engines/antigravity/automation/controller.go:597 (VA: 0x1409e45e0, Size: 64 bytes)
func _AutomationController_monitorContext_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 597
	// line 65
	// line 194
	// line 195
	// line 198
	// line 597
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).syncMonitoring
// Source: internal/engines/antigravity/automation/controller.go:603 (VA: 0x1409cd440, Size: 320 bytes)
// Recovered signature: func()
func (r *AutomationController) syncMonitoring(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 603
	// line 63
	// line 603
	// line 63
	// line 604
	// line 63
	if 1 != nil {
		goto L_004d
	}
	// line 46
	// line 70
	// line 605
L_004d:
	// line 606
	if r.retryCoord == 0 {
		goto L_00ee
	}
	// line 19
	// line 609
	if r.running == nil {
		goto L_0099
	}
	// line 19
	// line 609
	if r.enabled == nil {
		goto L_0095
	}
	// line 19
	// line 609
	goto L_009b
L_0095:
	goto L_009b
L_0099:
L_009b:
	if 0 == nil {
		goto L_00d0
	}
	// line 19
	// line 609
	if r.manualSwitch != nil {
		goto L_00d0
	}
	// line 610
	v1 := r.monitorContext(_AutomationController_syncMonitoring_deferwrap1, arg3, arg4, arg5)
	_ = v1
	v2 := r.retryCoord.Start(v1, arg3, arg5)
	_ = v2
	goto L_00d9
L_00d0:
	// line 612
	v3 := arg3.Stop(arg5)
	_ = v3
L_00d9:
	// line 614
	return
L_00ee:
	// line 607
	return
	return
	// line 603
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).syncMonitoring.deferwrap1
// Source: internal/engines/antigravity/automation/controller.go:605 (VA: 0x1409e4620, Size: 64 bytes)
func _AutomationController_syncMonitoring_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 605
	// line 65
	// line 194
	// line 195
	// line 198
	// line 605
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).BeginManualSwitch
// Source: internal/engines/antigravity/automation/controller.go:617 (VA: 0x1409cd580, Size: 160 bytes)
// Recovered signature: func()
func (r *AutomationController) BeginManualSwitch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 617
	// line 63
	// line 618
	// line 619
	v1 := r.syncMonitoring(arg1, 1, arg3, arg4, arg5)
	_ = v1
	// line 621
	// line 46
	// line 63
	if 1 != nil {
		goto L_005f
	}
	// line 46
	// line 70
	// line 194
	// line 198
L_005f:
	// line 622
	// line 65
	// line 194
	// line 195
	if 1 == nil {
		goto L_007a
	}
	// line 198
L_007a:
	// line 623
	return
	// line 617
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).EndManualSwitch
// Source: internal/engines/antigravity/automation/controller.go:624 (VA: 0x1409cd620, Size: 96 bytes)
// Recovered signature: func()
func (r *AutomationController) EndManualSwitch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 624
	// line 629
	// line 625
	// line 626
	v1 := r.retryCoord.InvalidateSession(arg1, arg3, arg4, arg5)
	_ = v1
	// line 627
	v2 := r.syncMonitoring(arg3, arg4, arg5)
	_ = v2
	// line 628
	v3 := r.requestFreshQuota(arg3, arg4, arg5)
	_ = v3
	// line 629
	return
	// line 624
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).IsSwitching
// Source: internal/engines/antigravity/automation/controller.go:633 (VA: 0x1409cd680, Size: 32 bytes)
// Recovered signature: func() bool
func (r *AutomationController) IsSwitching(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 633
	// line 19
	// line 633
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).GateMutexName
// Source: internal/engines/antigravity/automation/controller.go:638 (VA: 0x1409cd6a0, Size: 32 bytes)
// Recovered signature: func() string
func (r *AutomationController) GateMutexName(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 638
	if r == nil {
		goto L_0016
	}
	if r.gate == nil {
		goto L_0016
	}
	// line 46
	// line 641
	return
L_0016:
	// line 639
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).IsBusy
// Source: internal/engines/antigravity/automation/controller.go:645 (VA: 0x1409cd6c0, Size: 224 bytes)
// Recovered signature: func() bool
func (r *AutomationController) IsBusy(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 645
	// line 646
	if r == nil {
		goto L_00be
	}
	// line 19
	// line 649
	if r.isSwitching == nil {
		goto L_002b
	}
	goto L_0047
L_002b:
	// line 19
	// line 650
	if r.evaluating == nil {
		goto L_003c
	}
	goto L_0047
L_003c:
	// line 19
L_0047:
	// line 651
	if r.manualSwitch == nil {
		goto L_0052
	}
	goto L_0084
L_0052:
	// line 80
	// line 652
	if r.retrySending <= nil {
		goto L_0063
	}
	goto L_0084
L_0063:
	// line 653
	if r.retryCoord != nil {
		goto L_0070
	}
	goto L_0084
L_0070:
	// line 646
	// line 653
	v1 := arg1.IsRecovering(arg3, arg4, arg5)
	_ = v1
	// line 652
	// line 654
L_0084:
	// line 653
	if v1 == nil {
		goto L_008f
	}
	goto L_00b8
L_008f:
	// line 654
	// line 51
	goto L_00b8
	goto L_00b8
L_00b8:
	// line 649
	return
L_00be:
	// line 647
	return
	// line 645
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).StatusChannel
// Source: internal/engines/antigravity/automation/controller.go:659 (VA: 0x1409cd7a0, Size: 32 bytes)
// Recovered signature: func() <-chan StatusEvent
func (r *AutomationController) StatusChannel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 659
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).EmitStatus
// Source: internal/engines/antigravity/automation/controller.go:663 (VA: 0x1409cd7c0, Size: 480 bytes)
// Recovered signature: func(StatusCode, string, any)
func (r *AutomationController) EmitStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 663
	// line 671
	// line 667
	v1 := time.Now(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 668
	// line 671
	if r.statusChan != nil {
		goto L_0167
	}
	// line 674
	// line 678
L_0167:
	// line 682
	return
	// line 663
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).Start
// Source: internal/engines/antigravity/automation/controller.go:685 (VA: 0x1409cd9a0, Size: 384 bytes)
// Recovered signature: func(context.Context) error
func (r *AutomationController) Start(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 685
	// line 63
	// line 46
	// line 63
	// line 686
	// line 63
	// line 70
	// line 694
	// line 198
	// line 691
	// line 19
	// line 687
	if r.running == nil {
		goto L_009d
	}
	// line 688
	// line 65
	// line 194
	// line 195
	if r.running == nil {
		goto L_0093
	}
	// line 198
L_0093:
	// line 689
	return
L_009d:
	// line 691
	// line 694
	v1 := context.WithCancel(arg2, r.running, r, arg5)
	_ = v1
	r.ctx = v1
	r.cancel = arg2
	// line 695
	// line 22
	// line 696
	// line 65
	// line 194
	// line 691
	// line 198
	// line 697
	v2 := r.syncMonitoring(-1, 1, r.cancel, arg5)
	_ = v2
	// line 698
	return
	// line 685
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).Stop
// Source: internal/engines/antigravity/automation/controller.go:701 (VA: 0x1409cdb20, Size: 224 bytes)
// Recovered signature: func()
func (r *AutomationController) Stop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 701
	// line 63
	// line 702
	// line 703
	// line 22
	// line 704
	// line 46
	// line 63
	// line 46
	// line 70
	// line 198
	// line 705
	// line 706
	// line 65
	// line 194
	// line 195
	// line 705
	// line 198
	// line 710
	// line 707
	if r.cancel == nil {
		goto L_00a1
	}
	// line 708
	// line 710
L_00a1:
	v1 := r.syncMonitoring(-1, arg3, r.cancel, arg5)
	_ = v1
	// line 711
	return
	// line 701
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).defaultFindClient
// Source: internal/engines/antigravity/automation/controller.go:713 (VA: 0x1409cdc00, Size: 352 bytes)
// Recovered signature: func(context.Context) (*connector.Client, error)
func (r *AutomationController) defaultFindClient(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 713
	// line 771
	// line 715
	// line 716
	return
	// line 718
	// line 458
	v1 := connector.DiscoverLanguageServerContext(arg3, arg4, arg5)
	_ = v1
	// line 719
	// line 458
	// line 36
	v2 := new(struct{})
	_ = v2
	// line 37
	// line 38
	// line 39
	// line 41
	// line 42
	goto L_00d1
L_00d1:
	// line 41
	// line 42
	// line 43
	// line 45
	// line 46
	// line 47
	// line 46
	goto L_0124
	// line 47
L_0124:
	// line 46
	// line 47
	// line 722
	return
	// line 720
	return
	// line 713
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).findClient
// Source: internal/engines/antigravity/automation/controller.go:725 (VA: 0x1409cdd60, Size: 256 bytes)
// Recovered signature: func(context.Context) (*connector.Client, error)
func (r *AutomationController) findClient(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 725
	// line 63
	// line 46
	// line 63
	// line 726
	// line 63
	// line 46
	// line 70
	// line 732
	// line 727
	// line 732
	// line 198
	// line 727
	// line 728
	// line 65
	// line 194
	// line 195
	// line 727
	// line 198
	// line 732
	// line 729
	if r.clientFinder == nil {
		goto L_00c2
	}
	// line 730
	return
L_00c2:
	// line 732
	v1 := r.clientFinder.defaultFindClient(arg2, -1)
	_ = v1
	return
	// line 725
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).OnTelemetryUpdate
// Source: internal/engines/antigravity/automation/controller.go:736 (VA: 0x1409cde60, Size: 288 bytes)
// Recovered signature: func([]*telemetry.AccountQuotaData)
func (r *AutomationController) OnTelemetryUpdate(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 736
	// line 737
	// line 19
	// line 737
	if r.enabled == nil {
		goto L_0038
	}
	// line 19
	// line 737
	if r.isSwitching == nil {
		goto L_002b
	}
	goto L_0040
L_002b:
	// line 19
	// line 737
	goto L_0040
L_0038:
L_0040:
	if 1 != nil {
		goto L_005f
	}
	// line 29
	// line 737
L_005f:
	// line 738
	return
	// line 737
	// line 740
	goto L_00c4
L_00c4:
	// line 780
	return
	// line 736
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).OnTelemetryUpdate.func1
// Source: internal/engines/antigravity/automation/controller.go:740 (VA: 0x1409e4660, Size: 1056 bytes)
func _AutomationController_OnTelemetryUpdate_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 740
	// line 741
	// line 740
	// line 741
	// line 742
	v1 := arg1.monitorContext(_AutomationController_OnTelemetryUpdate_func1_deferwrap1, arg3, arg4, arg5)
	_ = v1
	// line 743
	v2 := context.WithTimeout(v1, 15000000000, arg3, arg4, arg5)
	_ = v2
	// line 744
	v3 := v2.EvaluateProactiveTrigger()
	_ = v3
	// line 745
	// line 746
	// line 19
	// line 756
	goto L_0135
	// line 763
L_0135:
	// line 756
	// line 759
	if v3 == nil {
		goto L_0153
	}
	goto L_02b9
L_0153:
	// line 776
	// line 777
	v4 := v1.RescanConversations(v3)
	_ = v4
	goto L_0285
	// line 757
	return
	// line 19
	// line 747
	// line 748
	// line 746
	// line 748
	goto L_01c8
L_01c8:
	v5 := fmt.Sprintf("Không thể kiểm tra automation: %v", 38, 1)
	_ = v5
	var recv6 any
	v6 := recv6.EmitStatus(5, v5)
	_ = v6
	// line 751
	// line 752
	v7 := v1.RescanConversations(v5)
	_ = v7
	// line 754
	return
L_0285:
	// line 779
	return
L_02a1:
	// line 762
	// line 763
L_02b9:
	// line 762
	// line 763
	v8 := v1.triggerSwitch(v3)
	_ = v8
	// line 764
	v9 := errors.Is(v3)
	_ = v9
	if v9 == nil {
		goto L_0285
	}
	// line 762
	// line 764
	// line 19
	// line 767
	// line 19
	// line 767
	goto L_0360
	// line 763
	// line 767
	// line 762
	// line 767
	goto L_0360
L_0360:
	if 1 != nil {
		goto L_0285
	}
	// line 771
	// line 170
	v10 := time.NewTimer(2000000000, v3)
	_ = v10
	// line 770
	// line 771
	// line 773
	// line 770
	// line 773
	if v10 == nil {
		goto L_02a1
	}
	// line 772
	return
	return
	// line 740
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).OnTelemetryUpdate.func1.deferwrap1
// Source: internal/engines/antigravity/automation/controller.go:741 (VA: 0x1409e4a80, Size: 32 bytes)
func _AutomationController_OnTelemetryUpdate_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 741
	// line 22
	// line 741
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).resolveOfflineCLIModel
// Source: internal/engines/antigravity/automation/controller.go:782 (VA: 0x1409cdf80, Size: 3200 bytes)
func (r *AutomationController) resolveOfflineCLIModel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 782
	// line 784
	// line 783
	v1 := r.scanActiveThreads(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 784
	if r.mgr != nil {
		goto L_006f
	}
	goto L_0091
L_006f:
	v2 := r.mgr.HasRunningCLI(arg3, arg5)
	_ = v2
	// line 792
	// line 785
	// line 784
	// line 795
L_0091:
	// line 785
	// line 784
	// line 785
	if v2 != nil {
		goto L_0113
	}
	// line 786
	if arg3 == nil {
		goto L_00c8
	}
	// line 787
	return
L_00c8:
	// line 65
	// line 789
	return
L_0113:
	// line 792
	v3 := r.getDiscoveredTokens()
	_ = v3
	// line 795
	goto L_0174
	// line 801
L_0174:
	// line 795
	// line 796
	// line 795
	// line 796
	v4 := strings.TrimSpace()
	_ = v4
	// line 797
	v5 := strings.TrimSpace()
	_ = v5
	// line 798
	// line 801
	v6 := ResolveActiveModelCategoryWithAlias(v4, v5)
	_ = v6
	// line 798
	// line 801
	// line 806
	v7 := v4.EffectiveModelID(v5)
	_ = v7
	// line 807
	v8 := r.lookupCatalogModel(v7, v5)
	_ = v8
	if v8 == nil {
		goto L_047f
	}
	// line 808
	v9 := v8.EffectiveAlias()
	_ = v9
	v10 := ResolveActiveModelCategoryWithAlias(v9)
	_ = v10
L_047f:
	// line 811
	v11 := ResolveActiveModelCategoryWithAlias(v7)
	_ = v11
	// line 812
	return
	// line 809
	v12 := v7.EffectiveAlias()
	_ = v12
	return
	// line 802
	v13 := v12.EffectiveModelID()
	_ = v13
	v14 := r.cacheResolvedModel(v13, v4, v5)
	_ = v14
	// line 803
	return
	// line 818
	if r.mgr == nil {
		goto L_0733
	}
	// line 819
	v15 := r.mgr.ActiveCLIModelHint(v4)
	_ = v15
	v16 := strings.TrimSpace(v15, v4, r.mgr)
	_ = v16
	// line 820
	v17 := ResolveActiveModelCategoryWithAlias(v16)
	_ = v17
	// line 821
	v18 := r.cacheResolvedModel(v16)
	_ = v18
	// line 822
	return
	// line 825
L_0733:
	v19 := r.effectiveCLIDataDir(v16)
	_ = v19
	// line 826
	// line 131
	v20 := filepath.join(v19, 2, v16)
	_ = v20
	// line 827
	v21 := os.ReadDir(v20, 2, v16)
	_ = v21
	// line 833
	goto L_07f4
	// line 865
	return
L_07d1:
	// line 833
L_07f4:
	// line 834
	goto L_0889
	// line 507
	// line 21
	goto L_0886
L_0886:
	// line 834
L_0889:
	if 0 == nil {
		goto L_08aa
	}
	// line 833
	// line 835
	goto L_07d1
L_08aa:
	// line 837
	goto L_07d1
	// line 839
	// line 1127
	// line 21
	if 14 < 3 {
		goto L_0935
	}
	// line 109
	// line 21
L_0935:
	// line 839
	// line 838
	// line 840
	// line 838
	if "gemini-2.5-pro" < 14 {
		goto L_09b7
	}
	goto L_09d0
L_09b7:
L_09d0:
	goto L_07d1
	// line 844
	v22 := sort.Slice(14, "gemini-2.5-pro", 1)
	_ = v22
	// line 845
	goto L_0aef
L_0aef:
	// line 846
	v23 := continuation.ExtractConversationModelMetadata(v20)
	_ = v23
	// line 847
	// line 846
	// line 848
	// line 851
	v24 := ResolveActiveModelCategoryWithAlias()
	_ = v24
	// line 848
	// line 851
	// line 853
	// line 856
	v25 := r.cacheResolvedModel(v23)
	_ = v25
	// line 857
	// line 853
	return
	// line 782
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).resolveOfflineCLIModel.func1
// Source: internal/engines/antigravity/automation/controller.go:844 (VA: 0x1409e4aa0, Size: 128 bytes)
func _AutomationController_resolveOfflineCLIModel_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 844
	if arg0 >= nil {
		goto L_0059
	}
	if arg1 >= nil {
		goto L_0054
	}
	var recv1 any
	v1 := recv1.After()
	_ = v1
	return
L_0054:
L_0059:
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).resolveModel
// Source: internal/engines/antigravity/automation/controller.go:868 (VA: 0x1409cec00, Size: 2528 bytes)
func (r *AutomationController) resolveModel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 868
	// line 870
	// line 869
	v1 := r.findClient(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 870
	// line 873
	if v1 == nil {
		goto L_0921
	}
	// line 869
	// line 46
	// line 869
	// line 876
	// line 63
	// line 46
	// line 70
	// line 877
	// line 198
	// line 881
	// line 877
	// line 878
	// line 65
	// line 194
	// line 195
	// line 198
	// line 879
	v2 := r.getDiscoveredTokens(-1, r.pbtxtPath)
	_ = v2
	// line 881
	v3 := v1.ResolveActiveModelWithAlias(arg1, arg2, r.pbtxtPath, -1)
	_ = v3
	// line 882
	if arg7 == nil {
		goto L_07ad
	}
	// line 890
	v4 := errors.Is(arg7, arg8, -1)
	_ = v4
	if v4 == nil {
		goto L_075e
	}
	// line 891
	v5 := v1.DiscoverActiveAgentModel(arg1, arg2, r.pbtxtPath, -1)
	_ = v5
	v6 := strings.TrimSpace(v5, arg2, r.pbtxtPath, -1)
	_ = v6
	// line 897
	// line 892
	// line 897
	v7 := r.lookupCatalogModel(v6, r.pbtxtPath, -1)
	_ = v7
	// line 892
	if v7 == nil {
		goto L_0409
	}
	// line 898
	v8 := v7.EffectiveAlias(r.pbtxtPath)
	_ = v8
	v9 := ResolveActiveModelCategoryWithAlias(v8)
	_ = v9
	// line 899
	v10 := v8.EffectiveAlias()
	_ = v10
	return
	// line 904
L_0409:
	// line 903
	v11 := v1.GetCascadeModelConfig(arg1, arg2)
	_ = v11
	if v11 == nil {
		goto L_06c1
	}
	// line 904
	v12 := connector.SelectActiveCascadeModelConfig(v11, arg2)
	_ = v12
	// line 905
	// line 904
	if v12 == nil {
		goto L_06c1
	}
	// line 905
	v13 := strings.TrimSpace(arg2)
	_ = v13
	// line 906
	v14 := v13.EffectiveAlias()
	_ = v14
	// line 907
	v15 := strings.TrimSpace()
	_ = v15
	// line 908
	// line 909
	// line 906
	// line 910
	goto L_05d5
	// line 915
	// line 912
	goto L_05d5
	// line 915
L_05d5:
	v16 := ResolveActiveModelCategoryWithAlias(v13, v14)
	_ = v16
	// line 916
	v17 := r.cacheResolvedModel(v13, v14)
	_ = v17
	// line 917
	return
L_06c1:
	// line 921
	v18 := strings.ToLower(v6, v14)
	_ = v18
	s19 := "err:resolve:" + 12 + v18
	_ = s19
	v20 := r.recordDiagnosticTimeline("err:resolve:", 16, s19, arg8)
	_ = v20
L_075e:
	// line 923
	return
L_07ad:
	// line 883
	v21 := ResolveActiveModelCategoryWithAlias(v3, arg2, r.pbtxtPath, -1)
	_ = v21
	// line 884
	// line 26
	v22 := fmt.errorf("unknown quota family for model %s", 33, 1, -1)
	_ = v22
	if v22 != nil {
		goto L_08dc
	}
	// line 31
	// line 65
	// line 884
	goto L_08dc
	// line 886
	v23 := r.cacheResolvedModel(v3, arg2, r.pbtxtPath)
	_ = v23
	// line 888
L_08dc:
	return
L_0921:
	// line 65
	// line 874
	v24 := r.resolveOfflineCLIModel(arg1, arg2, r.pbtxtPath, 16, -1)
	_ = v24
	return
	// line 871
	v25 := r.resolveOfflineCLIModel(arg1, arg2, -1)
	_ = v25
	return
	// line 868
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).resolveModelByID
// Source: internal/engines/antigravity/automation/controller.go:928 (VA: 0x1409cf5e0, Size: 2272 bytes)
func (r *AutomationController) resolveModelByID(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 928
	// line 930
	// line 928
	// line 929
	v1 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v1
	// line 930
	// line 929
	// line 933
	v2 := r.getDiscoveredTokens(arg2, arg3, arg4, arg5)
	_ = v2
	// line 934
	v3 := r.findClient(arg1, arg2, arg3, arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_0128
	}
	// line 935
	v4 := v3.ResolveModelByIDWithAlias(arg1, arg2, v1, arg5)
	_ = v4
	// line 936
	if arg7 == nil {
		goto L_05dd
	}
	// line 935
	// line 943
	v5 := errors.Is(arg7, arg8, arg5)
	_ = v5
	if v5 == nil {
		goto L_0587
	}
L_0128:
	// line 948
	v6 := r.lookupCatalogModel(v1, arg5)
	_ = v6
	if v6 == nil {
		goto L_039c
	}
	// line 949
	v7 := v6.EffectiveAlias(arg5)
	_ = v7
	v8 := ResolveActiveModelCategoryWithAlias(v7)
	_ = v8
	// line 952
	v9 := v7.EffectiveAlias()
	_ = v9
	// line 950
	// line 951
	// line 952
	// line 953
	// line 954
	// line 950
	// line 955
	return
L_039c:
	// line 958
	v10 := ResolveActiveModelCategoryWithAlias(v1)
	_ = v10
	// line 959
	return
	// line 961
	// line 26
	v11 := fmt.errorf("%w: model %s is absent from model configuration", 47, 2)
	_ = v11
	if v11 != nil {
		goto L_0538
	}
	// line 31
	// line 65
	// line 961
L_0538:
	return
L_0587:
	// line 944
	return
L_05dd:
	// line 935
	// line 937
	v12 := ResolveActiveModelCategoryWithAlias(v1)
	_ = v12
	// line 938
	v13 := r.cacheResolvedModel(v1)
	_ = v13
	// line 939
	return
	// line 941
	// line 26
	v14 := fmt.errorf("unknown quota family for model %s", 33, 1)
	_ = v14
	if v14 != nil {
		goto L_07c9
	}
	// line 31
	// line 65
	// line 941
L_07c9:
	return
	// line 65
	// line 931
	return
	// line 928
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).collectActiveModels
// Source: internal/engines/antigravity/automation/controller.go:966 (VA: 0x1409cfec0, Size: 2528 bytes)
func (r *AutomationController) collectActiveModels(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 966
	// line 977
	// line 967
	// line 977
	v1 := r.scanActiveThreads(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	goto L_00f0
L_00cd:
L_00f0:
	// line 978
	var recv2 any
	v2 := recv2.EffectiveModelID()
	_ = v2
	// line 979
	// line 977
	// line 980
	goto L_00cd
	// line 978
	// line 982
	v3 := strings.EqualFold(v1)
	_ = v3
	if v3 == nil {
		goto L_0385
	}
	// line 970
	// line 983
	// line 970
	v4 := strings.TrimSpace()
	_ = v4
	v5 := strings.ToLower(v4)
	_ = v5
	// line 971
	// line 970
	// line 971
	// line 984
	// line 983
	goto L_00cd
	// line 974
	// line 975
	if 0 < nil {
		goto L_02c8
	}
	// line 983
	// line 975
	goto L_02e5
L_02c8:
L_02e5:
	// line 983
	// line 975
	// line 984
	// line 975
	// line 984
	// line 975
	// line 983
	goto L_00cd
L_0385:
	// line 986
	v6 := r.resolveModelByID(arg1, arg2, v1)
	_ = v6
	if arg7 == nil {
		goto L_066c
	}
	// line 988
	v7 := strings.TrimSpace(arg2, v1)
	_ = v7
	goto L_0440
	v8 := strings.EqualFold(v7, v1)
	_ = v8
	// line 989
	// line 988
	// line 989
L_0440:
	// line 988
	if v8 != nil {
		goto L_045b
	}
	goto L_00cd
L_045b:
	// line 989
	v9 := r.resolveModelByID(arg1, arg2, v1)
	_ = v9
	if arg7 == nil {
		goto L_04d2
	}
	goto L_00cd
L_04d2:
	// line 970
	// line 990
	// line 970
	v10 := strings.TrimSpace(v9, v1)
	_ = v10
	v11 := strings.ToLower(v10, v1)
	_ = v11
	// line 971
	// line 970
	// line 971
	// line 990
	goto L_00cd
	// line 974
	// line 975
	if 0 < nil {
		goto L_05b3
	}
	// line 990
	// line 975
	goto L_05cc
L_05b3:
L_05cc:
	// line 990
	// line 975
	// line 990
	goto L_00cd
L_066c:
	// line 970
	// line 987
	// line 970
	v12 := strings.TrimSpace(v6, 1)
	_ = v12
	v13 := strings.ToLower(v12, 1)
	_ = v13
	// line 971
	// line 970
	// line 971
	// line 987
	goto L_00cd
	// line 974
	// line 975
	if 0 < nil {
		goto L_074f
	}
	// line 987
	// line 975
	goto L_0768
L_074f:
L_0768:
	// line 987
	// line 975
	// line 987
	goto L_00cd
	// line 970
	// line 994
	// line 970
	v14 := strings.TrimSpace(1)
	_ = v14
	v15 := strings.ToLower(v14, 1)
	_ = v15
	// line 971
	// line 970
	// line 971
	// line 995
	// line 994
	goto L_0998
	// line 974
	// line 975
	if 0 < nil {
		goto L_08e5
	}
	// line 994
	// line 975
	goto L_08fe
L_08e5:
L_08fe:
	// line 994
	// line 975
	// line 995
	// line 975
	// line 995
	// line 975
L_0998:
	// line 995
	return
	// line 966
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.isCandidateEligibleForModel
// Source: internal/engines/antigravity/automation/controller.go:998 (VA: 0x1409d08a0, Size: 544 bytes)
func isCandidateEligibleForModel(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 998
	// line 999
	if arg0 == nil {
		goto L_01b9
	}
	v1 := isPermanentAuthError(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_01b9
	}
	// line 1002
	v2 := EvaluateModelEntitlement(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1003
	return
	// line 1005
	v3 := EvaluateAccountQuotaWithAlias(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v3
	// line 1006
	goto L_01b0
	v4 := IsModelSupportedByAccount(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v4
L_01b0:
	return
L_01b9:
	// line 1000
	return
	// line 998
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).resolveActiveAccountTier
// Source: internal/engines/antigravity/automation/controller.go:1011 (VA: 0x1409d0ac0, Size: 448 bytes)
func (r *AutomationController) resolveActiveAccountTier(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1011
	// line 1012
	if arg3 == nil {
		goto L_0057
	}
	// line 1013
	v1 := telemetry.NormalizeTier(arg2, arg3, arg4, arg5)
	_ = v1
	// line 1014
	return
	// line 1017
L_0057:
	if r.cache != 0 {
		goto L_0062
	}
	goto L_0084
L_0062:
	v2 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1024
	// line 1018
	// line 1017
	// line 1018
L_0084:
	// line 1017
	if arg2 == nil {
		goto L_00cc
	}
	// line 1018
	v3 := r.cache.Get(arg1, arg2, arg3, arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_00bd
	}
	// line 1019
	v4 := telemetry.NormalizeTier(arg3, arg4, arg5)
	_ = v4
	// line 1020
	return
L_00bd:
	// line 1024
	// line 1025
L_00cc:
	// line 1024
	if r.mgr != nil {
		goto L_00d9
	}
	goto L_0123
L_00d9:
	v5 := arg1.Store(arg2, arg3, arg4, arg5)
	_ = v5
	if v5 != nil {
		goto L_00fd
	}
	// line 1025
	// line 1024
	goto L_0123
L_00fd:
	v6 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v6
	// line 1025
	// line 1024
	// line 1025
L_0123:
	// line 1024
	if arg2 == nil {
		goto L_0173
	}
	// line 1025
	v7 := r.mgr.Store(arg1, arg2, arg3, arg4, arg5)
	_ = v7
	v8 := v7.GetAccountEnvelope(arg1, arg2, arg3, arg4, arg5)
	_ = v8
	if v8 == nil {
		goto L_0173
	}
	// line 1026
	v9 := telemetry.NormalizeTier(arg3, arg4, arg5)
	_ = v9
	// line 1027
	return
L_0173:
	// line 1031
	return
	// line 1011
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.isPermanentAuthError
// Source: internal/engines/antigravity/automation/controller.go:1034 (VA: 0x1409d0c80, Size: 640 bytes)
func isPermanentAuthError(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1034
	// line 1035
	if arg0 == nil {
		goto L_0253
	}
	// line 1038
	// line 1039
	return
	// line 1035
	// line 1041
	// line 1042
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToUpper(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1043
	goto L_0106
	// line 1042
	// line 1043
	goto L_0106
	goto L_0106
	if v2 == nil {
		goto L_0106
	}
	// line 1044
	return
L_0106:
	// line 1046
	// line 1050
	v3 := connector.IsTOSViolationError()
	_ = v3
	if v3 != nil {
		goto L_023d
	}
	// line 1053
	v4 := strings.ToLower(1)
	_ = v4
	// line 1264
	v5 := strings.Index(v4, "invalid_grant", 13)
	_ = v5
	// line 63
	// line 1054
	if v5 < nil {
		goto L_0199
	}
	goto L_01e3
L_0199:
	// line 1264
	v6 := strings.Index(v4, "validation_required", 19)
	_ = v6
	// line 63
	// line 1055
	if v6 < nil {
		goto L_01c2
	}
	goto L_01e3
L_01c2:
	// line 1264
	v7 := strings.Index(v4, "unauthenticated", 15)
	_ = v7
	// line 63
L_01e3:
	// line 1056
	if 1 == nil {
		goto L_01ee
	}
	goto L_0237
L_01ee:
	// line 1264
	v8 := strings.Index(v4, "status 401", 10)
	_ = v8
	// line 63
	// line 1057
	if v8 < nil {
		goto L_0215
	}
	goto L_0237
L_0215:
	// line 1058
	// line 1264
	v9 := strings.Index(v4, "http 401", 8)
	_ = v9
	// line 63
L_0237:
	// line 1054
	return
L_023d:
	// line 1051
	return
	// line 1047
	return
L_0253:
	// line 1036
	return
	// line 1034
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).EvaluateProactiveTrigger
// Source: internal/engines/antigravity/automation/controller.go:1063 (VA: 0x1409d0f00, Size: 5568 bytes)
// Recovered signature: func(context.Context, []*telemetry.AccountQuotaData) (*SwitchDecision, error)
func (r *AutomationController) EvaluateProactiveTrigger(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1063
	// line 1065
	// line 19
	// line 1065
	if r.enabled == nil {
		goto L_0251
	}
	// line 1069
	if r.mgr == nil {
		goto L_0214
	}
	// line 1065
	// line 1073
	// line 1984
	v1 := r.mgr.resolveActiveIdentity(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1074
	if arg5 == nil {
		goto L_0099
	}
	goto L_00d4
L_0099:
	// line 1984
	// line 1074
	v2 := strings.TrimSpace(v1, 1, arg3, arg4, arg5)
	_ = v2
	// line 1079
	// line 1074
	// line 1075
L_00d4:
	// line 1074
	if 1 == nil {
		goto L_0169
	}
	// line 1075
	// line 1074
	// line 1075
	if arg5 == nil {
		goto L_00ee
	}
L_00ee:
	// line 26
	v3 := fmt.errorf("failed resolving current active email: %w", 41, 1)
	_ = v3
	if v3 != nil {
		goto L_0158
	}
	// line 31
	// line 65
	// line 1075
L_0158:
	return
L_0169:
	// line 1079
	v4 := r.mgr.GetAccountStatus(16, 1)
	_ = v4
	v5 := strings.EqualFold(v4, "off", 3, 1)
	_ = v5
	if v5 != nil {
		goto L_01b1
	}
	// line 1088
	goto L_0280
L_01b1:
	// line 1080
	v6 := new(struct{})
	_ = v6
	// line 1081
	// line 1082
	goto L_01f0
L_01f0:
	// line 1083
	// line 1080
	// line 1084
	return
L_0214:
	// line 65
	// line 1070
	return
L_0251:
	// line 1066
	v7 := new(struct{})
	_ = v7
	return
L_027d:
	// line 1088
L_0280:
	if arg4 <= v1 {
		goto L_02ed
	}
	// line 1089
	goto L_02e7
	// line 1088
	// line 1089
	v8 := strings.EqualFold(v1, arg4, arg3)
	_ = v8
	// line 1088
	// line 1089
	// line 1094
L_02e7:
	// line 1089
	if v8 == nil {
		goto L_027d
	}
	goto L_02ef
L_02ed:
L_02ef:
	// line 1094
	if 0 != nil {
		goto L_031d
	}
	if r.cache == nil {
		goto L_031d
	}
	// line 1095
	v9 := r.cache.Get(v1, arg3)
	_ = v9
L_031d:
	// line 1100
	v10 := isPermanentAuthError(v9, r.cache, arg3)
	_ = v10
	if v10 == nil {
		goto L_0457
	}
	// line 1101
	v11 := strings.TrimSpace(v9, r.cache, arg3)
	_ = v11
	// line 1102
	// line 1103
	v12 := strings.TrimSpace(v9, r.cache, arg3)
	_ = v12
	// line 1105
	// line 1111
	v13 := fmt.Sprintf("tài khoản active gặp lỗi xác thực vĩnh viễn: %s", 60, 1, arg3)
	_ = v13
	// line 1108
	v14 := new(struct{})
	_ = v14
	// line 1109
	// line 1110
	// line 1111
	// line 1110
	goto L_0436
	// line 1111
L_0436:
	// line 1110
	// line 1111
	// line 1108
	// line 1112
	return
L_0457:
	// line 1117
	v15 := r.resolveModel(arg1, arg2, 1, v13, arg3)
	_ = v15
	// line 1118
	if arg7 != nil {
		goto L_0739
	}
	// line 1117
	// line 1121
	// line 1122
	// line 1123
	// line 1124
	// line 1125
	// line 1127
	// line 46
	// line 1117
	// line 63
	if 1 != nil {
		goto L_057d
	}
	// line 46
	// line 1117
	// line 70
	// line 1128
	// line 198
	// line 1128
L_057d:
	r.activeModelID = v15
	r.activeModelAlias = arg2
	r.activeModelLbl = v13
	// line 1129
	// line 65
	// line 194
	// line 195
	// line 198
	// line 1131
	// line 1132
	// line 1131
	if r.retryCoord == nil {
		goto L_068d
	}
	// line 1132
	v16 := r.retryCoord.SetModelName(v15, 1, -1, arg3)
	_ = v16
	// line 1133
	v17 := r.retryCoord.SetCurrentEmail(v1, 1, -1, arg3)
	_ = v17
	// line 1134
	v18 := r.resolveActiveAccountTier(v1, v9, -1, arg3)
	_ = v18
	v19 := r.retryCoord.SetCurrentTier(v18, v9, -1, arg3)
	_ = v19
	// line 1137
L_068d:
	v20 := r.getDiscoveredTokens(v9, -1, arg3)
	_ = v20
	// line 1138
	v21 := r.collectActiveModels(arg1, arg2, v9, -1, arg3)
	_ = v21
	// line 1139
	// line 1140
	// line 1138
	// line 1140
	goto L_0755
L_0739:
	// line 1119
	return
L_074a:
	// line 1141
	// line 1140
L_0755:
	// line 1141
	// line 1140
	// line 1141
	// line 1145
	// line 1140
	// line 1145
	// line 1141
	// line 1140
	// line 1141
	goto L_074a
	// line 1140
	// line 1145
	// line 1138
	// line 1145
	goto L_0831
L_0831:
	// line 1146
	// line 1145
	// line 1146
	// line 1152
	v22 := fmt.Sprintf("model đang chọn trên IDE (%s) đang bị vô hiệu hóa (disabled)", 71, 1)
	_ = v22
	// line 1155
	v23 := ResolveActiveModelCategoryWithAlias()
	_ = v23
	// line 1147
	v24 := new(struct{})
	_ = v24
	// line 1148
	// line 1149
	goto L_0977
L_0977:
	// line 1150
	// line 1151
	// line 1152
	// line 1155
	// line 1150
	goto L_09e2
	// line 1151
	// line 1152
	// line 1154
	// line 1155
L_09e2:
	// line 1150
	// line 1151
	// line 1152
	// line 1154
	// line 1155
	// line 1156
	// line 1157
	// line 1158
	// line 1159
	// line 1160
	// line 1161
	// line 1147
	// line 1163
	return
	// line 1168
	if v9 == nil {
		goto L_0b05
	}
	// line 1246
	// line 1168
	goto L_0d57
L_0b05:
	if r.pool == 0 {
		goto L_0d57
	}
	// line 1170
	if r.mgr != nil {
		goto L_0b2c
	}
	goto L_0bd8
L_0b2c:
	v25 := v22.Store()
	_ = v25
	if v25 != nil {
		goto L_0b6d
	}
	// line 1230
	// line 1207
	// line 1230
	// line 1207
	// line 1176
	// line 1170
	goto L_0bd8
L_0b6d:
	// line 1171
	v26 := r.mgr.Store(v15, r)
	_ = v26
	v27 := v26.GetAccount(v1)
	_ = v27
	if v27 == nil {
		goto L_0ba4
	}
	goto L_0ba6
L_0ba4:
L_0ba6:
	// line 1207
	// line 1230
	// line 1207
	// line 1176
	// line 1175
	// line 1230
L_0bd8:
	// line 1175
	if 0 == nil {
		goto L_0be5
	}
	goto L_0d57
L_0be5:
	// line 1176
	v28 := r.pool.PollActiveToken(arg1, arg2, v1)
	_ = v28
	// line 1178
	if v28 != nil {
		goto L_0c1f
	}
	goto L_0c40
L_0c1f:
	// line 1176
	// line 1178
	v29 := isPermanentAuthError(v28, v1)
	_ = v29
	// line 1182
	// line 1178
	goto L_0c40
	// line 1176
	if v28 != nil {
		goto L_0c46
	}
L_0c40:
	// line 1178
	if 0 != nil {
		goto L_0c7e
	}
L_0c46:
	// line 1207
	// line 1230
	// line 1207
	// line 1246
	// line 1230
	goto L_0d57
L_0c7e:
	// line 1182
	v30 := fmt.Sprintf("tài khoản active gặp lỗi xác thực vĩnh viễn: %s", 60, 1)
	_ = v30
	// line 1179
	v31 := new(struct{})
	_ = v31
	// line 1180
	// line 1181
	// line 1182
	// line 1181
	goto L_0d36
	r.enabled = v1
	// line 1182
	r.statusChan = v30
L_0d36:
	// line 1181
	// line 1182
	// line 1179
	// line 1183
	return
L_0d57:
	// line 1189
	// line 1207
	goto L_0e76
	// line 1190
	v32 := new(struct{})
	_ = v32
	// line 1192
	goto L_0dc9
	r.enabled = v1
L_0dc9:
	// line 1193
	// line 1195
	r.enabled = v1
	// line 1196
	// line 1197
	// line 1190
	// line 1199
	return
L_0e38:
	// line 1207
	// line 1208
	// line 1230
	// line 1246
	// line 1207
	// line 1230
L_0e76:
	// line 1207
	// line 1208
	// line 1207
	// line 1208
	v33 := EvaluateAccountQuotaWithAlias()
	_ = v33
	// line 1209
	v34 := EvaluateModelEntitlement()
	_ = v34
	// line 1210
	// line 1211
	goto L_1018
	goto L_1018
L_1018:
	// line 1224
	// line 1234
	v35 := strings.EqualFold(v15)
	_ = v35
	if v35 != nil {
		goto L_10ba
	}
	if v32 == nil {
		goto L_10ba
	}
	// line 1230
	// line 1228
	// line 1230
	// line 1234
	goto L_0e38
L_10ba:
	// line 1235
	v36 := new(struct{})
	_ = v36
	// line 1237
	// line 1238
	// line 1237
	goto L_1101
	// line 1238
L_1101:
	// line 1237
	// line 1238
	// line 1239
	// line 1240
	// line 1241
	// line 1240
	// line 1235
	// line 1241
	// line 1240
	// line 1241
	// line 1240
	// line 1228
	// line 1241
	// line 1228
	// line 1230
	// line 1240
	// line 1241
	// line 1140
	// line 1241
	// line 1235
	goto L_0e38
	// line 1212
	// line 1214
	// line 1217
	v37 := fmt.Sprintf("tài khoản active không hỗ trợ model đang chọn trên IDE (%s)", 71, 1)
	_ = v37
	// line 1215
	v38 := new(struct{})
	_ = v38
	// line 1216
	// line 1217
	// line 1218
	// line 1217
	goto L_12f6
	// line 1218
L_12f6:
	// line 1217
	// line 1218
	// line 1219
	// line 1220
	// line 1221
	// line 1220
	// line 1215
	// line 1221
	// line 1220
	// line 1221
	// line 1220
	// line 1221
	// line 1220
	// line 1221
	// line 1215
	// line 1222
	return
	// line 1225
	v39 := new(struct{})
	_ = v39
	// line 1226
	// line 1227
	// line 1228
	// line 1227
	goto L_1446
	// line 1228
L_1446:
	// line 1227
	// line 1228
	// line 1229
	// line 1230
	// line 1231
	// line 1230
	// line 1225
	// line 1231
	// line 1230
	// line 1231
	// line 1230
	// line 1231
	// line 1230
	// line 1231
	// line 1225
	// line 1232
	return
	// line 1246
	v40 := v15.clearDiagnosticKey(1, 4)
	_ = v40
	// line 1247
	return
	// line 1063
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).TriggerSwitch
// Source: internal/engines/antigravity/automation/controller.go:1251 (VA: 0x1409d24c0, Size: 128 bytes)
// Recovered signature: func(context.Context, string) (*manager.SwitchResult, error)
func (r *AutomationController) TriggerSwitch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1251
	// line 1252
	v1 := r.triggerSwitch(arg1, arg2, arg3, arg4)
	_ = v1
	return
	// line 1251
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).TriggerSwitchForConversation
// Source: internal/engines/antigravity/automation/controller.go:1258 (VA: 0x1409d2540, Size: 480 bytes)
// Recovered signature: func(context.Context, string, string, string) (*manager.SwitchResult, error)
func (r *AutomationController) TriggerSwitchForConversation(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1258
	// line 1266
	// line 1264
	v1 := strings.TrimSpace(arg5, arg6, arg2, arg3, arg4)
	_ = v1
	// line 1265
	v2 := strings.TrimSpace(arg7, arg8, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1266
	// line 1267
	v3 := r.triggerSwitch(arg1, arg2, arg3, arg4)
	_ = v3
	return
	// line 1272
	// line 1269
	// line 1270
	// line 1271
	// line 1272
	// line 1273
	// line 1269
	v4 := r.triggerSwitch(arg1, arg2, arg3, arg4)
	_ = v4
	return
	// line 1258
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).TriggerSwitchForModel
// Source: internal/engines/antigravity/automation/controller.go:1279 (VA: 0x1409d2720, Size: 160 bytes)
// Recovered signature: func(context.Context, string, string) (*manager.SwitchResult, error)
func (r *AutomationController) TriggerSwitchForModel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1279
	// line 1280
	v1 := r.TriggerSwitchForConversation(arg1, arg2, arg3, arg4)
	_ = v1
	return
	// line 1279
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).triggerSwitch
// Source: internal/engines/antigravity/automation/controller.go:1283 (VA: 0x1409d27c0, Size: 1184 bytes)
func (r *AutomationController) triggerSwitch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1283
	// line 1284
	// line 1287
	// line 1284
	if r.mgr == 0 {
		goto L_03cc
	}
	// line 19
	// line 1290
	if r.manualSwitch != nil {
		goto L_037c
	}
	// line 1284
	// line 1287
	// line 1293
	// line 19
	// line 1298
	if r.enabled == nil {
		goto L_0306
	}
	// line 29
	// line 1303
	if 1 == nil {
		goto L_02b1
	}
	// line 1306
	v1 := r.syncMonitoring(arg1, arg3, arg4, arg5)
	_ = v1
	// line 1307
	// line 1311
	// line 63
	if 1 != nil {
		goto L_0170
	}
	// line 46
	// line 70
	// line 1312
L_0170:
	// line 1314
	// line 1316
	v2 := r.gate.TryExecute(r, arg3, arg4, arg5)
	_ = v2
	// line 1638
	if 0 != 0 {
		goto L_0272
	}
	// line 1639
	// line 1642
	// line 1639
	// line 1642
	return
L_0272:
	// line 1641
	// line 1642
	// line 1641
	// line 1642
	return
L_02b1:
	// line 1304
	// line 1642
	// line 1304
	// line 1642
	return
L_0306:
	// line 1299
	// line 1642
	// line 1299
	// line 1642
	return
	// line 1293
	// line 1642
	return
L_037c:
	// line 1291
	// line 1642
	// line 1291
	// line 1642
	return
L_03cc:
	// line 65
	// line 1288
	// line 1642
	// line 1288
	// line 1642
	return
	// line 1283
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).triggerSwitch.func1
// Source: internal/engines/antigravity/automation/controller.go:1293 (VA: 0x1409e7c40, Size: 288 bytes)
func _AutomationController_triggerSwitch_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1293
	// line 1294
	// line 1293
	// line 1294
	goto L_0085
	v1 := errors.Is(arg5)
	_ = v1
	if v1 == nil {
		goto L_0059
	}
	// line 1295
	// line 1294
	goto L_0085
L_0059:
	v2 := errors.Is(arg5)
	_ = v2
	// line 1295
	// line 1294
L_0085:
	if v2 == nil {
		goto L_010f
	}
	v3 := errors.Is(arg5)
	_ = v3
	if v3 != nil {
		goto L_010f
	}
	// line 1295
	v4 := fmt.Sprintf("Tự động chuyển chưa hoàn tất: %v", 43, 1)
	_ = v4
	var recv5 any
	v5 := recv5.EmitStatus(5, v4)
	_ = v5
L_010f:
	// line 1297
	return
	// line 1293
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).triggerSwitch.func2
// Source: internal/engines/antigravity/automation/controller.go:1307 (VA: 0x1409e7c00, Size: 64 bytes)
func _AutomationController_triggerSwitch_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1307
	v1 := arg1.syncMonitoring(arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).triggerSwitch.deferwrap1
// Source: internal/engines/antigravity/automation/controller.go:1312 (VA: 0x1409e7bc0, Size: 64 bytes)
func _AutomationController_triggerSwitch_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1312
	// line 65
	// line 194
	// line 195
	// line 198
	// line 1312
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).triggerSwitch.func3
// Source: internal/engines/antigravity/automation/controller.go:1316 (VA: 0x1409e4b20, Size: 11808 bytes)
func _AutomationController_triggerSwitch_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1316
	// line 1317
	// line 19
	// line 1317
	// line 19
	// line 1317
	// line 1316
	// line 1320
	// line 1323
	// line 1984
	var recv1 any
	v1 := recv1.resolveActiveIdentity()
	_ = v1
	// line 1324
	// line 1325
	// line 26
	v2 := fmt.errorf("failed retrieving active email: %w", 34, 1)
	_ = v2
	if v2 != nil {
		goto L_012a
	}
	// line 31
	// line 65
	// line 1325
L_012a:
	return
	// line 1327
	if 16 == nil {
		goto L_0b69
	}
	// line 1984
	// line 1330
	v3 := strings.TrimSpace(1)
	_ = v3
	// line 1353
	// line 1330
	goto L_01d0
	v4 := strings.EqualFold(16, 1)
	_ = v4
	if v4 == nil {
		goto L_0b5c
	}
	// line 1353
L_01d0:
	// line 1336
	v5 := strings.TrimSpace(1)
	_ = v5
	// line 1344
	var recv6 any
	v6 := recv6.resolveModel(1)
	_ = v6
	goto L_0300
	// line 1337
	var recv7 any
	v7 := recv7.resolveModelByID()
	_ = v7
	if arg7 != nil {
		goto L_02ae
	}
	// line 1338
	// line 1339
	goto L_02e3
L_02ae:
	// line 1341
	var recv8 any
	v8 := recv8.resolveModel()
	_ = v8
L_02e3:
	// line 1346
L_0300:
	// line 1350
	goto L_034d
	// line 1351
	var recv9 any
	v9 := recv9.Get(16)
	_ = v9
	// line 1353
L_034d:
	var recv10 any
	v10 := recv10.GetAccountStatus(16)
	_ = v10
	v11 := strings.EqualFold(v10, "off", 3)
	_ = v11
	if v11 == nil {
		goto L_038b
	}
	goto L_0398
L_038b:
	v12 := isPermanentAuthError(v9, "off", 3)
	_ = v12
L_0398:
	// line 1354
	// line 46
	// line 1353
	// line 63
	// line 46
	// line 70
	// line 1355
	// line 198
	// line 1353
	// line 1355
	// line 1356
	// line 65
	// line 194
	// line 195
	// line 1355
	// line 198
	// line 46
	// line 1353
	// line 1357
	// line 1353
	// line 1357
	if v12 == nil {
		goto L_04e8
	}
	// line 1353
	// line 1359
	if v12 == nil {
		goto L_04e8
	}
	goto L_0523
L_04e8:
	// line 1362
	return
	// line 1365
	// line 46
L_0523:
	// line 1365
	// line 46
	// line 1365
	// line 63
	// line 46
	// line 70
	// line 1366
	// line 198
	// line 1375
	// line 1366
	// line 1365
	// line 1366
	// line 1367
	// line 65
	// line 194
	// line 195
	// line 198
	// line 1368
	var recv13 any
	v13 := recv13.getDiscoveredTokens(-1)
	_ = v13
	// line 1369
	v14 := ResolveActiveModelCategoryWithAlias(22, 1)
	_ = v14
	// line 1330
	// line 1370
	goto L_0712
	// line 1330
	// line 1417
	// line 1370
	// line 1417
	// line 1370
	goto L_0712
	goto L_0712
L_0712:
	if 0 == nil {
		goto L_0942
	}
	// line 1372
	goto L_074a
	// line 1373
	var recv15 any
	v15 := recv15.Get(16, 22)
	_ = v15
	// line 1375
L_074a:
	v16 := EvaluateModelEntitlement(v15, 22, 1)
	_ = v16
	// line 1376
	var recv17 any
	v17 := recv17.GetAccountStatus(16, 22, 1)
	_ = v17
	v18 := strings.EqualFold(v17, "off", 3, 22, 1)
	_ = v18
	if v18 == nil {
		goto L_07e2
	}
	goto L_07ef
L_07e2:
	// line 1377
	v19 := isPermanentAuthError(v15, "off", 3, 22, 1)
	_ = v19
L_07ef:
	if v19 != nil {
		goto L_091b
	}
	// line 1365
	// line 1378
	// line 1379
	goto L_0850
L_0850:
	goto L_088c
	goto L_088c
L_088c:
	// line 1380
	v20 := EvaluateAccountQuotaWithAlias(v15, 22, 1)
	_ = v20
	// line 1381
L_091b:
	// line 1417
	// line 1330
	// line 1417
	// line 1381
	goto L_0942
	// line 1382
	return
L_0942:
	// line 1387
	goto L_097a
	// line 1388
	var recv21 any
	v21 := recv21.Get(16, 1)
	_ = v21
	// line 1390
L_097a:
	var recv22 any
	v22 := recv22.resolveActiveAccountTier(16, v21, 1)
	_ = v22
	// line 1392
	var recv23 any
	v23 := recv23.Store(16, v21, 1)
	_ = v23
	if v23 == nil {
		goto L_0b21
	}
	// line 1395
	v24 := v21.Store(1)
	_ = v24
	// line 825
	v25 := v24.listAccounts(v21, 1)
	_ = v25
	// line 1396
	if v21 != nil {
		goto L_0a9e
	}
	// line 825
	// line 1400
L_0a1c:
	if v21 != nil {
		goto L_0a1c
	}
	// line 1402
	// line 1403
	goto L_0be7
L_0a9e:
	// line 1397
	if v21 == nil {
		goto L_0aad
	}
L_0aad:
	// line 26
	v26 := fmt.errorf("failed listing accounts from store: %w", 38, v25, 1)
	_ = v26
	if v26 != nil {
		goto L_0b18
	}
	// line 31
	// line 65
	// line 1397
L_0b18:
	return
L_0b21:
	// line 65
	// line 1393
	return
L_0b5c:
	// line 1331
	return
L_0b69:
	// line 65
	// line 1328
	return
	// line 1321
	return
	// line 1318
	return
L_0bc4:
	// line 1403
L_0be7:
	// line 1404
	v27 := strings.TrimSpace(1)
	_ = v27
	// line 1407
	// line 1403
	// line 1405
	goto L_0bc4
	// line 1407
	var recv28 any
	v28 := recv28.Store(1)
	_ = v28
	v29 := v28.GetAccount(1)
	_ = v29
	// line 1408
	if v29 != nil {
		goto L_0c9c
	}
	goto L_0cc9
L_0c9c:
	// line 1407
	// line 1408
	v30 := strings.TrimSpace(1)
	_ = v30
	// line 1411
L_0cc9:
	// line 1410
	if v29 == nil {
		goto L_0cd5
	}
	// line 1411
	goto L_0cda
L_0cd5:
L_0cda:
	// line 1414
	goto L_0d34
	// line 1413
	// line 1408
	// line 1413
	// line 1415
	var recv31 any
	v31 := recv31.Get()
	_ = v31
	// line 1417
L_0d34:
	v32 := BuildCandidateAccount()
	_ = v32
	// line 1425
	// line 1417
	// line 1425
	// line 1426
	var recv33 any
	v33 := recv33.Store()
	_ = v33
	v34 := v33.GetAccountEnvelope()
	_ = v34
	if v34 == nil {
		goto L_0e6a
	}
	v35 := strings.TrimSpace()
	_ = v35
	// line 1427
	v36 := telemetry.NormalizeTier(v34)
	_ = v36
L_0e6a:
	// line 1430
	// line 1431
	var recv37 any
	v37 := recv37.GetAccountStatus()
	_ = v37
	// line 1407
	// line 1433
	if 1 < nil {
		goto L_0ecf
	}
	goto L_0ef0
L_0ecf:
	// line 1407
L_0ef0:
	// line 1433
	// line 1403
	// line 1407
	// line 1403
	// line 1433
	goto L_0bc4
	// line 1437
	v38 := FilterEligibleCandidates(16)
	_ = v38
	// line 1438
	// line 1437
	// line 1449
	// line 1450
	v39 := strings.TrimSpace(3, 16)
	_ = v39
	v40 := strings.ToLower(v39, 3, 16)
	_ = v40
	// line 1451
	// line 1330
	// line 1466
	// line 1467
	goto L_2e0b
	// line 1439
	v41 := countUsableOnTokenBackups(1, 16)
	_ = v41
	// line 1440
	if v41 <= nil {
		goto L_12ce
	}
	// line 1441
	var recv42 any
	v42 := recv42.enterStandbyWait(16)
	_ = v42
	return
L_12ce:
	// line 1443
	var recv43 any
	v43 := recv43.enterSafetyStop(16)
	_ = v43
	return
L_131c:
	// line 1471
	v44 := v43.scanActiveThreads(16)
	_ = v44
	goto L_1340
L_1327:
L_1340:
	// line 1472
	var recv45 any
	v45 := recv45.EffectiveModelID(16)
	_ = v45
	// line 1473
	if v45 != nil {
		goto L_1327
	}
	// line 1474
	v46 := strings.TrimSpace(_AutomationController_triggerSwitch_func3_1, 16)
	_ = v46
	v47 := strings.EqualFold(v46, v45, 16)
	_ = v47
	if v47 != nil {
		goto L_1327
	}
	// line 1475
	goto L_1327
	// line 1481
	// line 1483
	goto L_2771
	// line 1502
	v48 := SortCandidatesBurnDownWithTier(v38, v22)
	_ = v48
L_14f9:
	// line 1508
	goto L_152b
L_1503:
L_152b:
	// line 1511
	// line 1508
	// line 1510
	// line 1511
	var recv49 any
	v49 := recv49.PollAccount()
	_ = v49
	// line 1512
	if v49 == nil {
		goto L_1de0
	}
	// line 1513
	goto L_267f
L_161a:
	// line 1573
	v50 := fmt.Sprintf("Đang chuyển đổi sang %s...", 32, 1)
	_ = v50
	var recv51 any
	v51 := recv51.EmitStatus("SWITCHING", 9, v50)
	_ = v51
	// line 19
	// line 1574
	// line 1330
	// line 1580
	goto L_1796
	// line 1581
	v52 := strings.TrimSpace(v50)
	_ = v52
	goto L_178b
	// line 1582
	goto L_1780
L_1780:
L_178b:
	// line 1585
	// line 1330
L_1796:
	// line 587
	// line 1585
	// line 590
	// line 1588
	goto L_180a
L_180a:
	// line 1585
	var recv53 any
	v53 := recv53.SwitchAccountWithOptions()
	_ = v53
	// line 1590
	// line 1585
	// line 1591
	// line 1592
	// line 1590
	// line 1592
	goto L_1908
L_1908:
	v54 := fmt.Sprintf("SwitchAccount sang %s thất bại: %v", 38, 2)
	_ = v54
	// line 1590
	// line 1592
	goto L_195b
L_195b:
	var recv55 any
	v55 := recv55.EmitStatus(5, v54)
	_ = v55
	// line 1593
	if v53 == nil {
		goto L_199c
	}
L_199c:
	// line 1508
	// line 1604
	goto L_1503
	// line 1622
	// line 1623
	// line 1624
	v56 := v54.Reset()
	_ = v56
	// line 1626
	return
	// line 1629
	v57 := hasUsableStep1StandbyExclusion(1, 16)
	_ = v57
	// line 1630
	v58 := countUsableOnTokenBackups(1, 16)
	_ = v58
	// line 1508
	// line 1631
	if 0 == nil {
		goto L_1a94
	}
	// line 1632
	// line 1631
	goto L_1ac0
L_1a94:
	// line 1508
	// line 1631
	if v48 != nil {
		goto L_1ac0
	}
	// line 1629
	// line 1631
	if v57 == nil {
		goto L_1b7a
	}
L_1ac0:
	if v58 <= nil {
		goto L_1b7a
	}
	// line 1632
	var recv59 any
	v59 := recv59.enterStandbyWait(16)
	_ = v59
	return
L_1b7a:
	// line 1635
	var recv60 any
	v60 := recv60.enterSafetyStop(16)
	_ = v60
	return
	// line 1594
	// line 1595
	var recv61 any
	v61 := recv61.InvalidateSession()
	_ = v61
	// line 1596
	var recv62 any
	v62 := recv62.SetCurrentEmail()
	_ = v62
	// line 1597
	var recv63 any
	v63 := recv63.resolveActiveAccountTier()
	_ = v63
	v64 := v63.SetCurrentTier()
	_ = v64
	// line 1599
	var recv65 any
	v65 := recv65.requestFreshQuota()
	_ = v65
	// line 1600
	return
	// line 1608
	goto L_1c83
L_1c83:
	// line 1610
	// line 1611
	var recv66 any
	v66 := recv66.InvalidateSession()
	_ = v66
	// line 1612
	var recv67 any
	v67 := recv67.SetCurrentEmail()
	_ = v67
	// line 1613
	var recv68 any
	v68 := recv68.resolveActiveAccountTier()
	_ = v68
	v69 := v68.SetCurrentTier()
	_ = v69
	// line 1616
	var recv70 any
	v70 := recv70.clearDiagnosticKey()
	_ = v70
	// line 1617
	v71 := fmt.Sprintf("Đã tự động chuyển thành công sang %s", 47, 1)
	_ = v71
	var recv72 any
	v72 := recv72.EmitStatus(8, v71)
	_ = v72
	// line 1618
	var recv73 any
	v73 := recv73.requestFreshQuota(8, v71)
	_ = v73
	// line 1619
	return
	// line 1575
	return
	// line 588
L_1de0:
	// line 1520
	if "cannot create context from nil parent" != nil {
		goto L_1e19
	}
	// line 1512
	// line 1520
L_1e19:
	// line 1521
	// line 1524
	v74 := isPermanentAuthError(v49, "cannot create context from nil parent")
	_ = v74
	// line 1525
	if v74 == nil {
		goto L_1e5e
	}
	// line 1520
	// line 1525
	goto L_2424
L_1e5e:
	// line 1520
	// line 1525
	// line 1526
	v75 := strings.ToLower()
	_ = v75
	// line 1527
	v76 := connector.IsTOSViolationError()
	_ = v76
	if v76 == nil {
		goto L_1ed1
	}
	goto L_1ef8
L_1ed1:
	// line 1264
	v77 := strings.Index(v75, "invalid_grant", 13)
	_ = v77
	// line 63
L_1ef8:
	// line 1528
	if 1 == nil {
		goto L_1f03
	}
	goto L_1f58
L_1f03:
	// line 1264
	v78 := strings.Index(v75, "validation_required", 19)
	_ = v78
	// line 63
	// line 1529
	if v78 < nil {
		goto L_1f31
	}
	goto L_1f58
L_1f31:
	// line 1264
	v79 := strings.Index(v75, "unauthenticated", 15)
	_ = v79
	// line 63
L_1f58:
	// line 1530
	if 1 == nil {
		goto L_1f63
	}
	goto L_1fb8
L_1f63:
	// line 1264
	v80 := strings.Index(v75, "status 401", 10)
	_ = v80
	// line 63
	// line 1531
	if v80 < nil {
		goto L_1f91
	}
	goto L_1fb8
L_1f91:
	// line 1264
	v81 := strings.Index(v75, "http 401", 8)
	_ = v81
	// line 63
L_1fb8:
	// line 1532
	if 1 == nil {
		goto L_1fc3
	}
	goto L_2020
L_1fc3:
	// line 1264
	v82 := strings.Index(v75, "status 403", 10)
	_ = v82
	// line 63
	// line 1533
	if v82 < nil {
		goto L_1ff1
	}
	goto L_2020
L_1ff1:
	// line 1534
	// line 1264
	v83 := strings.Index(v75, "http 403", 8)
	_ = v83
	// line 63
L_2020:
	// line 1527
	// line 1535
	if 1 == nil {
		goto L_241a
	}
	// line 1527
	// line 1536
	goto L_2508
	// line 1512
	// line 1520
	goto L_2045
	// line 1512
	// line 1520
	goto L_2045
	// line 1512
L_2045:
	// line 1554
	if 0 == nil {
		goto L_161a
	}
	// line 1555
	v84 := EvaluateModelEntitlement(22, 1)
	_ = v84
	// line 1556
	// line 1558
	// line 1559
	v85 := fmt.Sprintf("Tài khoản %s sau preflight không hỗ trợ model %s (%s), trượt sang ứng viên kế", 93, 3, 1)
	_ = v85
	var recv86 any
	v86 := recv86.EmitStatus("E", 10, v85)
	_ = v86
	// line 1508
	// line 1560
	goto L_1503
	// line 1562
	v87 := EvaluateAccountQuotaWithAlias(v49, 22, 1)
	_ = v87
	// line 1563
	// line 1562
	// line 1563
	goto L_22e0
	v88 := IsModelSupportedByAccount(v49, 22, 1)
	_ = v88
L_22e0:
	if v88 == nil {
		goto L_161a
	}
	// line 1565
	// line 1566
	v89 := fmt.Sprintf("Quota tài khoản %s sau preflight không đủ điều kiện: %s", 67, 2, 1)
	_ = v89
	var recv90 any
	v90 := recv90.EmitStatus("EVALUATING", 10, v89)
	_ = v90
	// line 1508
	// line 1567
	goto L_1503
L_241a:
	// line 1520
	// line 1548
L_2424:
	// line 1551
	// line 1548
	goto L_2437
L_2437:
	// line 1551
	v91 := fmt.Sprintf("Preflight kiểm tra tài khoản %s thất bại, trượt sang ứng viên kế", 81, 1)
	_ = v91
	// line 1520
	// line 1551
	var recv92 any
	v92 := recv92.EmitStatus(10, v91)
	_ = v92
	// line 1508
	// line 1552
	goto L_1503
L_24f5:
	// line 1536
	// line 1548
L_2508:
	// line 1536
	// line 1537
	v93 := strings.EqualFold()
	_ = v93
	if v93 == nil {
		goto L_24f5
	}
	// line 1541
	// line 1538
	v94 := new(struct{})
	_ = v94
	// line 1539
	// line 1538
	// line 1541
	// line 1539
	goto L_260d
	// line 1538
	// line 1540
	// line 1541
	// line 1539
	// line 1540
	// line 1541
	// line 1538
L_260d:
	// line 1539
	// line 1540
	// line 1541
	// line 1538
	// line 1548
	// line 1513
	// line 1543
	goto L_241a
L_265c:
	// line 1513
	// line 1512
	// line 1526
	// line 1520
L_267f:
	// line 1513
	// line 1514
	v95 := strings.EqualFold()
	_ = v95
	if v95 == nil {
		goto L_265c
	}
	// line 1515
	goto L_2723
	// line 1514
	// line 1515
L_2723:
	// line 1512
	// line 1526
	// line 1520
	// line 1513
	// line 1516
	goto L_1de0
L_274b:
	// line 1483
	// line 1486
L_2771:
	// line 1483
	// line 1485
	goto L_28a0
L_2833:
	// line 1492
	// line 1486
	// line 1483
	// line 1486
	// line 1494
	// line 1492
	// line 1483
	// line 1492
	// line 1494
L_28a0:
	// line 1485
	// line 1486
	v96 := isCandidateEligibleForModel()
	_ = v96
	if v96 != nil {
		goto L_2833
	}
	// line 1485
	// line 1492
	// line 1486
	// line 1483
	// line 1486
	// line 1494
	// line 1492
	// line 1483
	// line 1492
	// line 1494
	// line 1491
	// line 1494
	// line 1486
	// line 1483
	// line 1494
	// line 1486
	// line 1483
	// line 1494
	// line 1486
	// line 1483
	// line 1494
	// line 1368
	// line 1494
	goto L_274b
	// line 1492
	if v49 >= nil {
		goto L_2b56
	}
	// line 1486
	// line 1483
	// line 1492
	// line 1486
	// line 1483
L_2b56:
	// line 1492
	// line 1486
	// line 1483
	// line 1486
	// line 1483
	// line 1492
	// line 1368
	// line 1492
	goto L_274b
	// line 1498
	v97 := SortCandidatesBurnDownWithTier(v49, v22)
	_ = v97
	// line 1499
	v98 := SortCandidatesBurnDownWithTier(v22)
	_ = v98
	// line 1497
	if v49 < nil {
		goto L_2d02
	}
	goto L_2d50
L_2d02:
	// line 1499
	// line 1497
L_2d50:
	// line 1505
	// line 1497
	goto L_14f9
L_2dab:
	// line 1467
	// line 1468
	// line 1467
	// line 1471
	// line 1330
	// line 1471
L_2e0b:
	// line 1467
	if v98 > nil {
		goto L_2dab
	}
	goto L_131c
	// line 1316
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).triggerSwitch.func3.1
// Source: internal/engines/antigravity/automation/controller.go:1451 (VA: 0x1409e7940, Size: 640 bytes)
func _AutomationController_triggerSwitch_func3_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1451
	// line 1453
	// line 1451
	// line 1452
	v1 := strings.TrimSpace(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg3, arg4, arg5)
	_ = v2
	// line 1453
	// line 1452
	// line 1456
	// line 1459
	v3 := arg0.resolveModelByID(arg1, arg5)
	_ = v3
	if arg7 != nil {
		goto L_0230
	}
	// line 1460
	// line 1461
	// line 1462
	return
L_0230:
	// line 1464
	return
	// line 1457
	return
	// line 1454
	return
	// line 1451
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.countUsableOnTokenBackups
// Source: internal/engines/antigravity/automation/controller.go:1644 (VA: 0x1409d2c60, Size: 448 bytes)
func countUsableOnTokenBackups(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1644
	// line 1646
	goto L_0060
L_0039:
	// line 1647
L_0060:
	// line 1646
	// line 1647
	// line 1646
	// line 1647
	v1 := strings.EqualFold(arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_00fd
	}
	// line 1646
	// line 1648
	goto L_0039
L_00fd:
	// line 1650
	v2 := strings.EqualFold("off", 3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0123
	}
	goto L_0140
L_0123:
	goto L_0140
	v3 := isPermanentAuthError("off", 3, arg4, arg5)
	_ = v3
L_0140:
	if v3 == nil {
		goto L_014e
	}
	// line 1646
	// line 1651
	goto L_0039
L_014e:
	// line 1653
	goto L_0039
	// line 1655
	return
	// line 1644
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.hasUsableStep1StandbyExclusion
// Source: internal/engines/antigravity/automation/controller.go:1658 (VA: 0x1409d2e20, Size: 1440 bytes)
func hasUsableStep1StandbyExclusion(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1658
	// line 1659
	if arg6 == nil {
		goto L_010f
	}
	if arg1 == nil {
		goto L_010f
	}
	// line 1662
	if arg1 > 8 {
		goto L_00de
	}
L_009b:
	if arg1 != 8 {
		goto L_009b
	}
L_00de:
	// line 1659
	// line 1662
	// line 1663
	goto L_0196
L_010f:
	// line 1660
	return
L_011a:
	// line 1664
L_0128:
	if arg1 != 8 {
		goto L_0128
	}
	// line 1663
	// line 1664
L_0196:
	// line 1663
	// line 1664
	// line 1663
	// line 1664
	v1 := strings.TrimSpace(5, arg4)
	_ = v1
	v2 := strings.ToLower(v1, 5, arg4)
	_ = v2
	goto L_011a
	// line 1666
	goto L_02ad
L_02a6:
L_02ad:
	if arg6 <= nil {
		goto L_051d
	}
	// line 1667
	// line 1666
	// line 1667
	goto L_032b
	v3 := strings.EqualFold(arg3, arg4, 5)
	_ = v3
	// line 1666
	// line 1667
	// line 1675
L_032b:
	// line 1667
	if v3 != nil {
		goto L_02a6
	}
	// line 1670
	// line 1671
	if 5 <= 2 {
		goto L_0350
	}
L_0350:
	// line 1675
	v4 := strings.TrimSpace(v3, arg4, 5)
	_ = v4
	v5 := strings.ToLower(v4, v3, arg4, 5)
	_ = v5
	// line 1679
	// line 1675
	// line 1676
	// line 1675
	// line 1666
	// line 1677
	goto L_02a6
	// line 1679
	v6 := strings.EqualFold("off", 3, 5)
	_ = v6
	if v6 != nil {
		goto L_04f5
	}
	v7 := isPermanentAuthError("off", 3, 5)
	_ = v7
	if v7 == nil {
		goto L_050f
	}
L_04f5:
	// line 1675
	// line 1666
	// line 1679
	goto L_02a6
L_050f:
	// line 1680
	return
L_051d:
	// line 1683
	return
	// line 1658
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.hasHealthyTelemetryBaseline
// Source: internal/engines/antigravity/automation/controller.go:1686 (VA: 0x1409d33c0, Size: 224 bytes)
func hasHealthyTelemetryBaseline(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1686
	// line 1687
	if arg0 == nil {
		goto L_00ab
	}
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	// line 1690
	goto L_00a5
	goto L_009f
L_009f:
L_00a5:
	return
L_00ab:
	// line 1688
	return
	// line 1686
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.buildStandbyReason
// Source: internal/engines/antigravity/automation/controller.go:1693 (VA: 0x1409d34a0, Size: 1760 bytes)
func buildStandbyReason(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1693
	// line 1694
	if arg8 != nil {
		goto L_0108
	}
	// line 1697
	if arg1 > 8 {
		goto L_00d7
	}
L_0094:
	if arg1 != 8 {
		goto L_0094
	}
L_00d7:
	// line 1694
	// line 1697
	// line 1698
	goto L_01a5
L_0108:
	// line 1695
	return
L_0129:
	// line 1699
L_0137:
	if arg1 != 8 {
		goto L_0137
	}
	// line 1698
	// line 1699
L_01a5:
	// line 1698
	// line 1699
	// line 1698
	// line 1699
	v1 := strings.TrimSpace(5, arg4)
	_ = v1
	v2 := strings.ToLower(v1, 5, arg4)
	_ = v2
	goto L_0129
	// line 1702
	goto L_02e6
L_02d2:
	// line 1716
	// line 1702
L_02e6:
	if arg4 <= nil {
		goto L_05e7
	}
	// line 1706
	// line 1707
	// line 1702
	// line 1703
	// line 1706
	// line 1702
	// line 1706
	if arg7 != nil {
		goto L_0351
	}
L_0351:
	// line 1707
	v3 := strings.TrimSpace(5, arg4)
	_ = v3
	v4 := strings.ToLower(v3, 5, arg4)
	_ = v4
	// line 1708
	// line 1707
	// line 1708
	v5 := hasHealthyTelemetryBaseline(5)
	_ = v5
	if v5 == nil {
		goto L_056c
	}
	// line 1709
	v6 := EvaluateModelEntitlement(arg6, arg7)
	_ = v6
	// line 1710
	goto L_054c
	goto L_054c
L_054c:
L_056c:
	// line 1707
	// line 1702
	// line 1706
	// line 1716
	goto L_02d2
	// line 1711
	return
	// line 1704
	return
L_05e7:
	// line 1693
	// line 1720
	// line 1702
	// line 1723
	if 0 == nil {
		goto L_0619
	}
	// line 1724
	return
L_0619:
	// line 1726
	return
	// line 1721
	return
	// line 1693
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).enterStandbyWait
// Source: internal/engines/antigravity/automation/controller.go:1729 (VA: 0x1409d3b80, Size: 1280 bytes)
func (r *AutomationController) enterStandbyWait(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1729
	// line 1738
	// line 1730
	v1 := buildStandbyReason()
	_ = v1
	// line 1731
	// line 1732
	// line 1733
	// line 1734
	// line 1732
	goto L_013f
	// line 1733
	// line 1734
L_013f:
	// line 1732
	// line 1733
	// line 1734
	// line 1735
	// line 1736
	// line 1747
	// line 1736
	goto L_01b0
	// line 1729
	// line 1736
L_01b0:
	// line 1731
	// line 1736
	// line 1738
	if r.retryCoord == nil {
		goto L_01e5
	}
	// line 1739
	v2 := r.retryCoord.Reset(arg2, arg1, arg4, v1)
	_ = v2
	// line 1743
L_01e5:
	v3 := fmt.Sprintf("wait:%s:%s:%s", 13, 3)
	_ = v3
	// line 1744
	v4 := fmt.Sprintf("Giữ Auto-Switch chờ (%s), backup_on=%d, model=%s", 52, 3)
	_ = v4
	// line 1741
	v5 := r.recordDiagnosticTimeline("WAIT_CANDIDATE", v3, v4)
	_ = v5
	// line 1746
	v6 := r.EmitStatus("WAIT_CANDIDATE", 14)
	_ = v6
	// line 1747
	// line 26
	v7 := fmt.errorf("%w: %+v", 7, 2)
	_ = v7
	if v7 != nil {
		goto L_0481
	}
	// line 31
	// line 65
	// line 1747
L_0481:
	return
	// line 1729
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/automation.(*AutomationController).enterSafetyStop
// Source: internal/engines/antigravity/automation/controller.go:1750 (VA: 0x1409d4080, Size: 768 bytes)
func (r *AutomationController) enterSafetyStop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1750
	// line 1753
	// line 1751
	// line 1752
	v1 := r.syncMonitoring(arg1, arg3, arg4, arg5)
	_ = v1
	// line 1753
	if r.retryCoord == nil {
		goto L_007b
	}
	// line 1754
	v2 := r.retryCoord.Reset(r, arg3, arg4, arg5)
	_ = v2
L_007b:
	// line 1758
	v3 := fmt.Sprintf("stop:%s:%s", 10, 2, arg5)
	_ = v3
	// line 1759
	v4 := fmt.Sprintf("Tắt Auto-Switch vì hết sạch backup ON có token (model=%s)", 65, 1, arg5)
	_ = v4
	// line 1756
	v5 := r.recordDiagnosticTimeline(11, v3, v4)
	_ = v5
	// line 1761
	v6 := r.EmitStatus("NO_CANDIDATE", 12, "Không có tài khoản để chuyển.", 39)
	_ = v6
	// line 1762
	if arg6 == nil {
		goto L_028c
	}
	// line 1763
	// line 26
	v7 := fmt.errorf("%w: %+v", 7, arg7, 2)
	_ = v7
	if v7 != nil {
		goto L_0283
	}
	// line 31
	// line 65
	// line 1763
L_0283:
	return
L_028c:
	// line 1765
	return
	// line 1750
	goto L_0000
	return
}
