// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/connector/automation_rpc.go).
package connector

import (
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

// StepError size=72 bytes
type StepError struct {
	Code           string `json:"code,omitempty"`           // +0x0
	Message        string `json:"message,omitempty"`        // +0x10
	Type           string `json:"type,omitempty"`           // +0x20
	Details        string `json:"details,omitempty"`        // +0x30
	HTTPStatusCode int    `json:"httpStatusCode,omitempty"` // +0x40
}

// ClientModelConfig size=88 bytes
type ClientModelConfig struct {
	ModelOrAlias ModelOrAlias `json:"modelOrAlias"`          // +0x0
	ModelID      string       `json:"modelId,omitempty"`     // +0x20
	Label        string       `json:"label,omitempty"`       // +0x30
	Description  string       `json:"description,omitempty"` // +0x40
	Disabled     bool         `json:"disabled,omitempty"`    // +0x50
	IsSelected   bool         `json:"isSelected,omitempty"`  // +0x51
	Selected     bool         `json:"selected,omitempty"`    // +0x52
}

// AgentStateUpdate size=160 bytes
type AgentStateUpdate struct {
	ConversationID    string         `json:"conversationId,omitempty"`    // +0x0
	Status            string         `json:"status,omitempty"`            // +0x10
	TerminationReason string         `json:"terminationReason,omitempty"` // +0x20
	LastStepError     *StepError     `json:"lastStepError,omitempty"`     // +0x30
	ExecutionStatus   string         `json:"executionStatus,omitempty"`   // +0x38
	ExecutionID       string         `json:"executionId,omitempty"`       // +0x48
	StepID            string         `json:"stepId,omitempty"`            // +0x58
	Attempt           int            `json:"attempt,omitempty"`           // +0x68
	MaxAttempts       int            `json:"maxAttempts,omitempty"`       // +0x70
	RetryAt           string         `json:"retryAt,omitempty"`           // +0x78
	Raw               jsontext.Value `json:"raw,omitempty"`               // +0x88
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.ClientModelConfig.EffectiveAlias
// Source: internal/engines/antigravity/connector/automation_rpc.go:36 (VA: 0x1403a11e0, Size: 96 bytes)
// Recovered signature: func() string
func (r ClientModelConfig) EffectiveAlias(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 36
	// line 37
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 38
	return
	// line 40
	v2 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v2
	return
	// line 36
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*StepError).UnmarshalJSON
// Source: internal/engines/antigravity/connector/automation_rpc.go:75 (VA: 0x1403a1240, Size: 4576 bytes)
// Recovered signature: func([]uint8) error
func (r *StepError) UnmarshalJSON(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 75
	// line 77
	// line 76
	// line 111
	v1 := json.Unmarshal(arg1, arg2, arg3, 16, arg5)
	_ = v1
	// line 77
	if v1 != nil {
		goto L_0123
	}
	// line 78
	// line 79
	// line 80
	return
L_0123:
	// line 82
	// line 111
	v2 := json.Unmarshal(arg1, arg2, arg3, 8, arg5)
	_ = v2
	// line 83
	if v2 != nil {
		goto L_0390
	}
	// line 88
	goto L_029f
	// line 89
	// line 111
	v3 := json.Unmarshal(8, arg5)
	_ = v3
	// line 90
	if v3 != nil {
		goto L_0299
	}
	goto L_0294
L_0294:
	if 0 > nil {
		goto L_029f
	}
L_0299:
	goto L_029f
L_029f:
	// line 100
	goto L_02b6
L_02b6:
	if 0 == nil {
		goto L_02c2
	}
	goto L_02c5
L_02c2:
L_02c5:
	// line 95
	// line 100
	// line 101
	goto L_03a6
L_0390:
	// line 84
	return
L_0399:
	// line 101
L_03a6:
	// line 96
	v4 := strings.TrimSpace(5)
	_ = v4
	// line 97
	// line 102
	// line 103
	goto L_048c
L_048c:
	goto L_0399
	// line 106
	goto L_04dc
L_04cf:
L_04dc:
	// line 96
	v5 := strings.TrimSpace(5)
	_ = v5
	// line 97
	// line 107
	// line 108
	// line 109
	goto L_05f4
L_05f4:
	goto L_04cf
	// line 140
	// line 157
	// line 100
	// line 158
	if 0 == nil {
		goto L_064b
	}
	goto L_064e
L_064b:
L_064e:
	if 0 > nil {
		goto L_0662
	}
	// line 157
	// line 158
	goto L_06c0
L_0662:
	// line 159
	goto L_06b4
L_06b4:
	// line 163
L_06c0:
	goto L_06ef
L_06ef:
	// line 164
	// line 165
	// line 166
	// line 172
	// line 171
	if r.HTTPStatusCode != 0 {
		goto L_077b
	}
	// line 172
	goto L_1108
L_077b:
	// line 182
	// line 130
	goto L_0822
L_07f3:
	// line 193
	// line 182
L_0822:
	// line 130
	// line 131
	goto L_08d4
	// line 96
	v6 := strings.TrimSpace()
	_ = v6
	// line 97
	goto L_08b7
	goto L_08b7
L_08b7:
	// line 131
	// line 132
	// line 131
	// line 132
L_08d4:
	// line 131
	if 0 == nil {
		goto L_07f3
	}
	// line 132
	// line 193
	// line 182
	// line 193
	// line 182
	goto L_091f
L_091f:
	r.Code = 0
	// line 183
	if 0 != nil {
		goto L_0983
	}
	if r.HTTPStatusCode <= nil {
		goto L_0983
	}
	// line 215
	// line 53
	v7 := strconv.FormatInt(r.HTTPStatusCode, 10, 1, r.Code)
	_ = v7
	// line 184
	r.Code = v7
L_0983:
	// line 189
	// line 190
	// line 191
	// line 192
	goto L_0ac3
L_0ac3:
	if 0 >= 5 {
		goto L_0da9
	}
	// line 193
	goto L_0b40
L_0af9:
	// line 192
	// line 193
	// line 194
	// line 193
	// line 192
L_0b40:
	// line 193
	// line 194
	// line 195
	goto L_0c04
	// line 194
	// line 96
	v8 := strings.TrimSpace(1)
	_ = v8
	// line 97
	goto L_0bec
	goto L_0bec
L_0bec:
	// line 198
L_0c04:
	// line 195
	if 0 == nil {
		goto L_0c2b
	}
	// line 193
	// line 196
	goto L_0af9
L_0c2b:
	// line 198
	// line 199
	if 3 != nil {
		goto L_0c6b
	}
	// line 193
	// line 200
	goto L_0af9
L_0c6b:
	// line 198
	// line 202
	goto L_0af9
	// line 203
	// line 204
	if 3 < 4 {
		goto L_0d09
	}
	goto L_0d60
L_0d09:
	if 4 > 2 {
		goto L_0d3c
	}
	// line 193
	// line 204
	goto L_0d60
L_0d3c:
L_0d60:
	goto L_0da0
L_0da0:
	goto L_0af9
L_0da9:
	// line 208
	v9 := strings.Join(-9187201950435737472, 4, "; ", 2)
	_ = v9
	r.Message = v9
	// line 210
	// line 130
	goto L_0e47
L_0e28:
	// line 210
L_0e47:
	// line 130
	if 0 >= 2 {
		goto L_0f33
	}
	// line 131
	goto L_0ef6
	// line 96
	v10 := strings.TrimSpace()
	_ = v10
	// line 97
	goto L_0ed9
	goto L_0ed9
L_0ed9:
	// line 131
	// line 132
	// line 131
	// line 132
L_0ef6:
	// line 131
	if 0 == nil {
		goto L_0e28
	}
	// line 132
	// line 210
	goto L_0f37
L_0f33:
L_0f37:
	r.Type = 0
	// line 213
	// line 130
	goto L_0fc0
L_0f9a:
	// line 217
L_0fc0:
	// line 130
	if 0 >= 2 {
		goto L_10a5
	}
	// line 131
	goto L_1071
	// line 96
	v11 := strings.TrimSpace()
	_ = v11
	// line 97
	goto L_1054
	goto L_1054
L_1054:
	// line 131
	// line 132
	// line 131
	// line 132
L_1071:
	// line 131
	if 0 == nil {
		goto L_0f9a
	}
	// line 132
	// line 217
	// line 213
	goto L_10a9
L_10a5:
L_10a9:
	// line 214
	if 0 <= 4096 {
		goto L_10b7
	}
L_10b7:
	// line 217
	r.Details = 0
	// line 218
	return
L_10e5:
	// line 172
	// line 182
L_1108:
	// line 172
	if 0 >= 2 {
		goto L_077b
	}
	// line 173
	// line 174
	if r > 199 {
		goto L_10e5
	}
	// line 175
	// line 193
	// line 176
	goto L_077b
	// line 75
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*StepError).UnmarshalJSON.func1
// Source: internal/engines/antigravity/connector/automation_rpc.go:95 (VA: 0x1403ac040, Size: 128 bytes)
func _StepError_UnmarshalJSON_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 95
	// line 96
	v1 := strings.TrimSpace(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	// line 97
	goto L_0049
	goto L_0049
L_0049:
	return
	// line 95
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*StepError).UnmarshalJSON.func2
// Source: internal/engines/antigravity/connector/automation_rpc.go:114 (VA: 0x1403ac0c0, Size: 352 bytes)
func _StepError_UnmarshalJSON_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 114
	// line 116
	// line 115
	v1 := strings.TrimSpace(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	// line 116
	// line 115
	// line 116
	// line 117
	return
	// line 119
	// line 111
	v2 := json.Unmarshal(arg0, arg1, arg2, 16, arg5)
	_ = v2
	// line 120
	if v2 == nil {
		goto L_0104
	}
	// line 123
	// line 124
	return
	// line 126
	return
L_0104:
	// line 121
	v3 := strings.TrimSpace(16, arg5)
	_ = v3
	return
	// line 114
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*StepError).UnmarshalJSON.func4
// Source: internal/engines/antigravity/connector/automation_rpc.go:140 (VA: 0x1403ab2c0, Size: 448 bytes)
func _StepError_UnmarshalJSON_func4(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 140
	// line 97
	// line 96
	v1 := strings.TrimSpace(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	// line 97
	// line 141
	// line 142
	return
	// line 144
	v2 := new(int)
	_ = v2
	// line 111
	v3 := json.Unmarshal(arg0, arg1, arg2, v2, arg5)
	_ = v3
	// line 145
	if v3 == nil {
		goto L_016c
	}
	// line 148
	// line 111
	v4 := json.Unmarshal(arg0, arg1, arg2, 16, arg5)
	_ = v4
	// line 149
	if v4 != nil {
		goto L_0157
	}
	// line 150
	v5 := strings.TrimSpace(16, arg5)
	_ = v5
	v6 := strconv.Atoi(v5, 16, arg5)
	_ = v6
L_0157:
	// line 154
	return
	// line 151
	return
L_016c:
	// line 146
	return
	// line 140
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*AgentStateUpdate).IsRateLimitOrQuotaExhausted
// Source: internal/engines/antigravity/connector/automation_rpc.go:238 (VA: 0x1403a2420, Size: 64 bytes)
// Recovered signature: func() bool
func (r *AgentStateUpdate) IsRateLimitOrQuotaExhausted(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 238
	// line 290
	v1 := r.AccountErrorSeverity(arg2, arg3, arg4, arg5)
	_ = v1
	// line 239
	return
	// line 238
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*AgentStateUpdate).AccountErrorSeverity
// Source: internal/engines/antigravity/connector/automation_rpc.go:243 (VA: 0x1403a2460, Size: 1024 bytes)
// Recovered signature: func(bool) AccountErrorSeverity
func (r *AgentStateUpdate) AccountErrorSeverity(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 243
	// line 244
	if r == nil {
		goto L_03c6
	}
	// line 248
	if r.LastStepError != nil {
		goto L_003f
	}
	goto L_0396
L_003f:
	// line 244
	// line 249
	// line 250
	v1 := strings.TrimSpace(arg5)
	_ = v1
	// line 251
	goto L_008e
L_008e:
	// line 253
	v2 := strings.TrimSpace(r.LastStepError, arg5)
	_ = v2
	// line 254
	if 0 > 3 {
		goto L_00d5
	}
	// line 249
	// line 254
	goto L_011b
L_00d5:
	// line 253
	// line 254
L_011b:
	goto L_0159
	// line 249
	// line 256
L_0159:
	// line 257
	// line 215
	// line 53
	v3 := strconv.FormatInt(10, v2, 1, 3, r)
	_ = v3
	// line 257
	if 3 < v2 {
		goto L_01b2
	}
	goto L_01ee
L_01b2:
	// line 53
	// line 257
L_01ee:
	// line 259
	v4 := strings.Join(v2, 3, " ", 1, r)
	_ = v4
	// line 261
	// line 262
	v5 := strings.TrimSpace(3, " ", 1, r)
	_ = v5
	// line 263
	goto L_0290
L_0290:
	// line 265
	v6 := strings.TrimSpace(r.LastStepError, " ", 1, r)
	_ = v6
	// line 266
	if 0 > 2 {
		goto L_02d5
	}
	// line 261
	// line 266
	goto L_031b
L_02d5:
	// line 265
	// line 266
L_031b:
	goto L_0359
	// line 268
	// line 261
L_0359:
	// line 268
	v7 := strings.Join(v6, 2, " ", 1, r)
	_ = v7
	// line 270
L_0396:
	v8 := ClassifyAccountErrorSeverity(v4, v7, r.TerminationReason)
	_ = v8
	return
L_03c6:
	// line 245
	return
	// line 243
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*AgentStateUpdate).IsTOSViolation
// Source: internal/engines/antigravity/connector/automation_rpc.go:274 (VA: 0x1403a2860, Size: 384 bytes)
// Recovered signature: func() bool
func (r *AgentStateUpdate) IsTOSViolation(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 274
	// line 275
	if r == nil {
		goto L_0151
	}
	// line 279
	if r.LastStepError != nil {
		goto L_004b
	}
	goto L_0094
L_004b:
	// line 280
	s1 := " " + 1 + arg7
	_ = s1
	v2 := strings.TrimSpace(s1, " ", 1)
	_ = v2
	// line 281
	// line 282
	// line 284
L_0094:
	s3 := " " + 1 + r.LastStepError
	_ = s3
	v4 := strings.TrimSpace(s3, " ", 1)
	_ = v4
	s5 := r.Status + " " + 1 + r.ExecutionStatus + r.LastStepError
	_ = s5
	v6 := strings.TrimSpace(s5, r.Status, " ", 1, r.ExecutionStatus)
	_ = v6
	v7 := IsTOSViolationError(v2, v4, r.TerminationReason)
	_ = v7
	return
L_0151:
	// line 276
	return
	// line 274
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*AgentStateUpdate).IsRateLimitOrQuotaExhaustedWithTier
// Source: internal/engines/antigravity/connector/automation_rpc.go:289 (VA: 0x1403a29e0, Size: 64 bytes)
// Recovered signature: func(bool) bool
func (r *AgentStateUpdate) IsRateLimitOrQuotaExhaustedWithTier(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 289
	// line 290
	v1 := r.AccountErrorSeverity(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	// line 289
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*AgentStateUpdate).IsTerminalError
// Source: internal/engines/antigravity/connector/automation_rpc.go:294 (VA: 0x1403a2a20, Size: 288 bytes)
// Recovered signature: func() bool
func (r *AgentStateUpdate) IsTerminalError(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 294
	// line 295
	if r == nil {
		goto L_00fa
	}
	// line 298
	v1 := strings.TrimSpace(r.Status, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToUpper(v1, r.Status, arg3, arg4, arg5)
	_ = v2
	// line 299
	v3 := strings.TrimSpace(r.TerminationReason, r, arg3, arg4, arg5)
	_ = v3
	v4 := strings.ToUpper(v3, r, arg3, arg4, arg5)
	_ = v4
	// line 300
	goto L_0080
L_0080:
	// line 301
	goto L_00f4
	goto L_00f4
L_00f4:
	return
L_00fa:
	// line 296
	return
	// line 294
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*AgentStateUpdate).IsSuccessfulCompletion
// Source: internal/engines/antigravity/connector/automation_rpc.go:305 (VA: 0x1403a2b40, Size: 288 bytes)
// Recovered signature: func() bool
func (r *AgentStateUpdate) IsSuccessfulCompletion(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 305
	// line 306
	if r == nil {
		goto L_00f9
	}
	// line 309
	v1 := strings.TrimSpace(r.Status, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToUpper(v1, r.Status, arg3, arg4, arg5)
	_ = v2
	// line 310
	v3 := strings.TrimSpace(r.TerminationReason, r, arg3, arg4, arg5)
	_ = v3
	v4 := strings.ToUpper(v3, r, arg3, arg4, arg5)
	_ = v4
	// line 311
	if r.LastStepError != 0 {
		goto L_00f1
	}
	goto L_00f3
	goto L_00f3
	goto L_00f3
L_00f1:
L_00f3:
	return
L_00f9:
	// line 307
	return
	// line 305
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*AgentStateUpdate).HasRetryAt
// Source: internal/engines/antigravity/connector/automation_rpc.go:315 (VA: 0x1403a2c60, Size: 192 bytes)
// Recovered signature: func() bool
func (r *AgentStateUpdate) HasRetryAt(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 315
	// line 316
	if r == nil {
		goto L_008b
	}
	if r.MaxAttempts <= nil {
		goto L_0034
	}
	if r.Attempt >= r.MaxAttempts {
		goto L_008b
	}
L_0034:
	// line 319
	v1 := time.Parse("2006-01-02T15:04:05.999999999Z07:00", 35, r.RetryAt, arg4, arg5)
	_ = v1
	// line 320
	goto L_0085
	// line 319
	// line 320
	v2 := time.Now(r.RetryAt, arg4, arg5)
	_ = v2
	v3 := r.RetryAt.After(v2)
	_ = v3
L_0085:
	return
L_008b:
	// line 317
	return
	// line 315
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*AgentStateUpdate).IsRunning
// Source: internal/engines/antigravity/connector/automation_rpc.go:324 (VA: 0x1403a2d20, Size: 224 bytes)
// Recovered signature: func() bool
func (r *AgentStateUpdate) IsRunning(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 324
	// line 325
	if r == nil {
		goto L_00b0
	}
	// line 328
	v1 := strings.TrimSpace(r.Status, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToUpper(v1, r.Status, arg3, arg4, arg5)
	_ = v2
	// line 329
	v3 := strings.TrimSpace(r.ExecutionStatus, r, arg3, arg4, arg5)
	_ = v3
	v4 := strings.ToUpper(v3, r, arg3, arg4, arg5)
	_ = v4
	// line 330
	goto L_00aa
	goto L_00aa
L_00aa:
	return
L_00b0:
	// line 326
	return
	// line 324
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.ReadConnectFrame
// Source: internal/engines/antigravity/connector/automation_rpc.go:340 (VA: 0x1403a2e00, Size: 384 bytes)
func ReadConnectFrame(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 340
	// line 342
	// line 341
	v1 := new(struct{})
	_ = v1
	// line 354
	v2 := io.ReadAtLeast(arg0, arg1, v1, 5)
	_ = v2
	// line 342
	// line 178
	// line 345
	// line 346
	// line 347
	// line 178
	// line 345
	// line 350
	// line 351
	// line 354
	v3 := io.ReadAtLeast(arg0, arg1)
	_ = v3
	// line 352
	// line 356
	goto L_00ff
L_00ff:
	return
	// line 353
	return
	// line 65
	// line 348
	return
	// line 343
	return
	// line 340
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).GetCascadeModelConfig
// Source: internal/engines/antigravity/connector/automation_rpc.go:378 (VA: 0x1403a2f80, Size: 1440 bytes)
// Recovered signature: func(context.Context) (*CascadeModelConfigData, error)
func (r *Client) GetCascadeModelConfig(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 378
	// line 379
	// line 378
	// line 379
	v1 := r.validate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_028b
	}
	// line 382
	v2 := r.postJSON(arg1, arg2, "/exa.language_server_pb.LanguageServerService/GetCascadeModelConfigData", 71, 2)
	_ = v2
	// line 383
	// line 386
	// line 388
	// line 392
	goto L_04f2
	// line 389
	// line 26
	v3 := fmt.errorf("GetCascadeModelConfigData returned HTTP %d", 42, 1, 2)
	_ = v3
	if v3 != nil {
		goto L_01a7
	}
	// line 31
	// line 65
	// line 389
L_01a7:
	return
	// line 384
	if v3 == nil {
		goto L_01f3
	}
L_01f3:
	// line 26
	v4 := fmt.errorf("failed calling GetCascadeModelConfigData: %w", 44, 16, 1, 2)
	_ = v4
	if v4 != nil {
		goto L_0261
	}
	// line 31
	// line 65
	// line 384
L_0261:
	return
L_028b:
	// line 380
	return
L_02b5:
	// line 392
	v5 := io.ReadAll(16, 1, 2)
	_ = v5
	// line 393
	if 1 == nil {
		goto L_037e
	}
	// line 394
	if 1 == nil {
		goto L_02d8
	}
L_02d8:
	// line 26
	v6 := fmt.errorf("failed reading GetCascadeModelConfigData response body: %w", 58, 16, 1, 2)
	_ = v6
	if v6 != nil {
		goto L_0341
	}
	// line 31
	// line 65
	// line 394
L_0341:
	return
L_037e:
	// line 392
	// line 397
	// line 111
	v7 := json.Unmarshal(16, 32, 2)
	_ = v7
	// line 398
	if v7 == nil {
		goto L_04b5
	}
	// line 399
	if v7 == nil {
		goto L_0415
	}
L_0415:
	// line 26
	v8 := fmt.errorf("failed parsing GetCascadeModelConfigData JSON: %w", 49, 16, 1, 2)
	_ = v8
	if v8 != nil {
		goto L_0478
	}
	// line 31
	// line 65
	// line 399
L_0478:
	return
L_04b5:
	// line 401
	return
L_04f2:
	// line 392
	goto L_02b5
	goto L_02b5
	return
	// line 378
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).GetCascadeModelConfig.deferwrap1
// Source: internal/engines/antigravity/connector/automation_rpc.go:386 (VA: 0x1403ab480, Size: 64 bytes)
func _Client_GetCascadeModelConfig_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 386
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.matchesConfigModelID
// Source: internal/engines/antigravity/connector/automation_rpc.go:408 (VA: 0x1403a3520, Size: 288 bytes)
func matchesConfigModelID(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 408
	// line 409
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 410
	// line 409
	// line 413
	v2 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.EqualFold(v2, v1, arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_005f
	}
	goto L_00d8
L_005f:
	// line 414
	v4 := strings.TrimSpace(v1, arg4, arg5)
	_ = v4
	goto L_0095
	v5 := strings.TrimSpace(v1, arg4, arg5)
	_ = v5
	v6 := strings.EqualFold(v5, v1, arg4, arg5)
	_ = v6
L_0095:
	// line 413
	// line 414
	if v6 == nil {
		goto L_00a2
	}
	goto L_00d8
L_00a2:
	// line 415
	v7 := strings.TrimSpace(v1, arg4, arg5)
	_ = v7
	goto L_00d8
	v8 := strings.TrimSpace(v1, arg4, arg5)
	_ = v8
	v9 := strings.EqualFold(v8, v1, arg4, arg5)
	_ = v9
L_00d8:
	// line 413
	return
	// line 411
	return
	// line 408
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.enrichConfigFromCatalog
// Source: internal/engines/antigravity/connector/automation_rpc.go:418 (VA: 0x1403a3640, Size: 928 bytes)
func enrichConfigFromCatalog(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 418
	// line 420
	// line 418
	// line 419
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 420
	// line 421
	v2 := arg2.EffectiveAlias(arg3, arg4, arg5)
	_ = v2
	// line 423
	// line 426
	goto L_0146
	// line 424
	return
L_0128:
	// line 426
	// line 427
L_0146:
	// line 426
	// line 427
	v3 := matchesConfigModelID(v2, arg3, arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_0128
	}
	// line 428
	v4 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v4
	// line 429
	// line 431
	v5 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v5
	// line 432
	// line 434
	v6 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v6
	// line 435
	// line 437
	v7 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v7
	// line 438
	// line 440
	goto L_02f2
L_02f2:
	// line 444
	return
	// line 418
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.SelectActiveCascadeModelConfig
// Source: internal/engines/antigravity/connector/automation_rpc.go:451 (VA: 0x1403a39e0, Size: 928 bytes)
func SelectActiveCascadeModelConfig(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 451
	// line 452
	if arg0 == nil {
		goto L_0059
	}
	// line 456
	goto L_006b
L_0059:
	// line 453
	return
L_0064:
	// line 456
L_006b:
	// line 457
	// line 456
	// line 457
	v1 := strings.TrimSpace(arg2)
	_ = v1
	// line 462
	// line 456
	// line 457
	goto L_0064
	// line 458
	v2 := enrichConfigFromCatalog()
	_ = v2
	return
	// line 462
	v3 := strings.TrimSpace()
	_ = v3
	// line 466
	return
	// line 463
	v4 := enrichConfigFromCatalog()
	_ = v4
	// line 464
	return
	// line 451
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.FindCascadeModelConfig
// Source: internal/engines/antigravity/connector/automation_rpc.go:471 (VA: 0x1403a3d80, Size: 1056 bytes)
func FindCascadeModelConfig(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 471
	// line 472
	if arg0 == nil {
		goto L_007f
	}
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
L_007f:
	// line 473
	return
	// line 475
	goto L_00e0
L_00b9:
	// line 480
L_00e0:
	// line 475
	// line 476
	v2 := matchesConfigModelID(arg1, arg2, arg0, arg3, arg5)
	_ = v2
	if v2 == nil {
		goto L_00b9
	}
	// line 477
	return
	// line 480
	v3 := matchesConfigModelID(arg1, arg2, arg0, arg3, arg5)
	_ = v3
	if v3 != nil {
		goto L_02c1
	}
	// line 483
	return
L_02c1:
	// line 481
	v4 := enrichConfigFromCatalog(arg3, arg5)
	_ = v4
	return
	// line 471
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).ResolveModelByIDWithAlias
// Source: internal/engines/antigravity/connector/automation_rpc.go:487 (VA: 0x1403a41a0, Size: 1120 bytes)
// Recovered signature: func(context.Context, string) (string, string, string, bool, error)
func (r *Client) ResolveModelByIDWithAlias(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 487
	// line 489
	// line 488
	v1 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v1
	// line 489
	// line 488
	// line 492
	v2 := r.GetCascadeModelConfig(arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 493
	if v2 != nil {
		goto L_0127
	}
	// line 494
	// line 26
	v3 := fmt.errorf("cannot resolve model configuration: %w", 38, arg2, 1, arg5)
	_ = v3
	if v3 != nil {
		goto L_0108
	}
	// line 31
	// line 65
	// line 494
L_0108:
	return
L_0127:
	// line 496
	v4 := FindCascadeModelConfig(v1)
	_ = v4
	// line 497
	if v4 != nil {
		goto L_02c5
	}
	// line 498
	// line 26
	v5 := fmt.errorf("%w: model %s is absent from model configuration", 47, 2)
	_ = v5
	if v5 != nil {
		goto L_02a6
	}
	// line 31
	// line 65
	// line 498
L_02a6:
	return
L_02c5:
	// line 500
	var recv6 any
	v6 := recv6.EffectiveAlias()
	_ = v6
	// line 501
	v7 := strings.TrimSpace()
	_ = v7
	// line 502
	// line 503
	// line 500
	// line 504
	goto L_035b
	// line 513
	// line 506
	goto L_035b
	// line 509
L_035b:
	v8 := strings.TrimSpace()
	_ = v8
	// line 513
	// line 510
	// line 513
	// line 510
	return
	// line 65
	// line 490
	return
	// line 487
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).ResolveActiveModel
// Source: internal/engines/antigravity/connector/automation_rpc.go:518 (VA: 0x1403a4600, Size: 128 bytes)
// Recovered signature: func(context.Context, string) (string, string, bool, error)
func (r *Client) ResolveActiveModel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 518
	// line 519
	v1 := r.ResolveActiveModelWithAlias(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 520
	return
	// line 518
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).ResolveActiveModelWithAlias
// Source: internal/engines/antigravity/connector/automation_rpc.go:525 (VA: 0x1403a4680, Size: 1824 bytes)
// Recovered signature: func(context.Context, string) (string, string, string, bool, error)
func (r *Client) ResolveActiveModelWithAlias(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 525
	// line 527
	// line 526
	v1 := r.DiscoverActiveAgentModel(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 527
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 531
	v3 := r.GetCascadeModelConfig(arg1, arg2, arg3, arg4, arg5)
	_ = v3
	// line 527
	// line 531
	// line 532
	// line 527
	// line 532
	if v3 == nil {
		goto L_00de
	}
	// line 531
	// line 537
	goto L_01b0
L_00de:
	// line 532
	// line 533
	// line 26
	v4 := fmt.errorf("cannot resolve active model configuration: %w", 45, arg2, 1, v1)
	_ = v4
	if v4 != nil {
		goto L_0161
	}
	// line 31
	// line 65
	// line 533
L_0161:
	return
L_0181:
	// line 537
	// line 557
	// line 538
L_01b0:
	// line 537
	// line 538
	v5 := matchesConfigModelID(v1)
	_ = v5
	if v5 == nil {
		goto L_0181
	}
	// line 539
	v6 := v1.EffectiveAlias()
	_ = v6
	// line 540
	v7 := strings.TrimSpace(v1)
	_ = v7
	// line 541
	// line 542
	// line 539
	// line 543
	goto L_0304
	// line 552
	// line 545
	goto L_0304
	// line 548
L_0304:
	v8 := strings.TrimSpace(v1)
	_ = v8
	// line 552
	// line 549
	// line 552
	// line 549
	return
	// line 557
	goto L_0430
	v9 := matchesConfigModelID()
	_ = v9
	// line 571
	// line 557
	// line 558
L_0430:
	// line 557
	if v9 != nil {
		goto L_0509
	}
	// line 571
	// line 26
	v10 := fmt.errorf("%w: active model %s is absent from model configuration", 54, 2, v1)
	_ = v10
	if v10 != nil {
		goto L_04ea
	}
	// line 31
	// line 65
	// line 571
L_04ea:
	return
L_0509:
	// line 558
	v11 := enrichConfigFromCatalog()
	_ = v11
	// line 559
	v12 := v11.EffectiveAlias()
	_ = v12
	// line 560
	v13 := strings.TrimSpace()
	_ = v13
	// line 561
	// line 562
	// line 559
	// line 563
	goto L_0695
	// line 568
	// line 565
	goto L_0695
	// line 568
L_0695:
	return
	// line 525
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).SendEmptyItemsRetry
// Source: internal/engines/antigravity/connector/automation_rpc.go:576 (VA: 0x1403a4da0, Size: 1824 bytes)
// Recovered signature: func(context.Context, string, string, any) error
func (r *Client) SendEmptyItemsRetry(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 576
	// line 577
	// line 576
	// line 577
	v1 := r.validate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_041d
	}
	// line 580
	v2 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v2
	// line 585
	if arg7 == nil {
		goto L_00c5
	}
	// line 600
	// line 585
	goto L_01ac
L_00c5:
	// line 586
	v3 := strings.TrimSpace(arg5, arg6, arg7, arg3, arg4)
	_ = v3
	// line 587
	// line 588
	v4 := r.DiscoverVerifiedActiveAgentModel(arg1, arg2, arg5)
	_ = v4
	// line 593
	goto L_016d
L_016d:
	// line 592
	// line 593
	// line 590
L_01ac:
	// line 603
	// line 606
	// line 186
	v5 := json.Marshal("&", 1, arg5)
	_ = v5
	// line 607
	if 1 == nil {
		goto L_02d8
	}
	// line 608
	if 1 == nil {
		goto L_025d
	}
L_025d:
	// line 26
	v6 := fmt.errorf("failed marshaling empty items retry payload: %w", 47, "&", 1, arg5)
	_ = v6
	if v6 != nil {
		goto L_02c5
	}
	// line 31
	// line 65
	// line 608
L_02c5:
	return
L_02d8:
	// line 611
	v7 := r.postJSON(arg1, arg2, "/exa.language_server_pb.LanguageServerService/SendUserCascadeMessage", 68, 16)
	_ = v7
	// line 612
	// line 615
	// line 617
	// line 611
	// line 618
	goto L_0650
	// line 624
	return
	// line 613
	return
	// line 65
	// line 581
	return
L_041d:
	// line 578
	return
L_0430:
	// line 618
	// line 461
	goto L_0476
L_0476:
	// line 618
	v8 := io.ReadAll(24)
	_ = v8
	// line 619
	v9 := strings.TrimSpace(v8)
	_ = v9
	// line 620
	// line 26
	v10 := fmt.errorf("SendEmptyItemsRetry returned HTTP %d: %s", 40, 2)
	_ = v10
	if v10 != nil {
		goto L_056c
	}
	// line 31
	// line 65
	// line 620
L_056c:
	return
	// line 622
	// line 26
	v11 := fmt.errorf("SendEmptyItemsRetry returned HTTP %d", 36, 1)
	_ = v11
	if v11 != nil {
		goto L_0621
	}
	// line 31
	// line 65
	// line 622
L_0621:
	return
L_0650:
	// line 618
	goto L_0430
	goto L_0430
	return
	// line 576
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).SendEmptyItemsRetry.deferwrap1
// Source: internal/engines/antigravity/connector/automation_rpc.go:615 (VA: 0x1403ab4c0, Size: 64 bytes)
func _Client_SendEmptyItemsRetry_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 615
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).StreamAgentStateUpdates
// Source: internal/engines/antigravity/connector/automation_rpc.go:629 (VA: 0x1403a54c0, Size: 3488 bytes)
// Recovered signature: func(context.Context, StreamAgentStateUpdatesRequest) (<-chan AgentStateUpdate, <-chan error, error)
func (r *Client) StreamAgentStateUpdates(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 629
	// line 630
	// line 629
	// line 630
	v1 := r.validate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0d23
	}
	// line 634
	// line 638
	// line 635
	// line 638
	// line 639
	// line 640
	// line 639
	goto L_0164
L_0164:
	// line 640
	// line 639
	goto L_01da
L_01da:
	// line 641
	// line 639
	// line 641
	// line 639
	goto L_029a
L_029a:
	goto L_02f4
L_02f4:
	goto L_034d
L_034d:
	// line 186
	v2 := json.Marshal("initialExecutorMetadatasPageBounds", 1, arg8)
	_ = v2
	// line 645
	// line 635
	if 1 == nil {
		goto L_0425
	}
	// line 646
	if 1 == nil {
		goto L_03aa
	}
L_03aa:
	// line 26
	v3 := fmt.errorf("failed marshaling StreamAgentStateUpdatesRequest: %w", 52, "initialExecutorMetadatasPageBounds", 1, arg8)
	_ = v3
	if v3 != nil {
		goto L_0412
	}
	// line 31
	// line 65
	// line 646
L_0412:
	return
L_0425:
	// line 186
	// line 649
	// line 45
	if r.info == nil {
		goto L_049d
	}
	// line 48
	v4 := fmt.Sprintf("http://127.0.0.1:%d", 19, 1, arg8)
	_ = v4
	// line 649
	goto L_04a1
L_049d:
L_04a1:
	v5 := fmt.Sprintf("%s%s", 4, "/exa.language_server_pb.LanguageServerService/StreamAgentStateUpdates", 2, arg8)
	_ = v5
	// line 365
	// line 368
	// line 187
	// line 365
	// line 366
	// line 368
	// line 367
	// line 184
	// line 368
	if 0 == 0 {
		goto L_0588
	}
L_0588:
	// line 159
	goto L_05d0
L_05d0:
	// line 650
	v6 := http.NewRequestWithContext(arg1, arg2, "POST", 4, v5)
	_ = v6
	// line 651
	// line 652
	// line 26
	v7 := fmt.errorf("failed creating request: %w", 27, "POST", 1)
	_ = v7
	if v7 != nil {
		goto L_06a1
	}
	// line 31
	// line 65
	// line 652
L_06a1:
	return
	// line 650
	// line 655
	// line 40
	// line 22
	v8 := textproto.CanonicalMIMEHeaderKey("Content-Type", 12, 16, 1)
	_ = v8
	goto L_077f
L_077f:
	// line 656
	// line 40
	// line 22
	v9 := textproto.CanonicalMIMEHeaderKey("Connect-Protocol-Version", 24, 1)
	_ = v9
	goto L_0846
L_0846:
	// line 657
	// line 40
	// line 22
	v10 := textproto.CanonicalMIMEHeaderKey("X-CSRF-Token", 12, 1)
	_ = v10
	goto L_08e1
L_08e1:
	goto L_094a
L_094a:
	// line 658
	// line 40
	// line 22
	v11 := textproto.CanonicalMIMEHeaderKey("x-codeium-csrf-token", 20, 1)
	_ = v11
	goto L_09e5
L_09e5:
	goto L_0a4e
L_0a4e:
	// line 661
	if r.httpClient == nil {
		goto L_0a6e
	}
	// line 662
	goto L_0a72
L_0a6e:
L_0a72:
	// line 664
	// line 665
	goto L_0ac0
L_0ac0:
	// line 666
	// line 669
	// line 604
	var recv12 any
	v12 := recv12.do(48)
	_ = v12
	// line 670
	// line 671
	// line 26
	v13 := fmt.errorf("StreamAgentStateUpdates request failed: %w", 42, 1)
	_ = v13
	if v13 != nil {
		goto L_0b61
	}
	// line 31
	// line 65
	// line 671
L_0b61:
	return
	// line 604
	// line 674
	// line 675
	// line 676
	// line 26
	v14 := fmt.errorf("StreamAgentStateUpdates returned HTTP %d", 40, 1)
	_ = v14
	if v14 != nil {
		goto L_0c21
	}
	// line 31
	// line 65
	// line 676
L_0c21:
	return
	// line 679
	// line 680
	// line 682
	goto L_0ce5
L_0ce5:
	// line 695
	return
L_0d23:
	// line 631
	return
	// line 629
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).StreamAgentStateUpdates.func1
// Source: internal/engines/antigravity/connector/automation_rpc.go:682 (VA: 0x1403ab500, Size: 576 bytes)
func _Client_StreamAgentStateUpdates_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 682
	// line 683
	// line 682
	// line 683
	// line 684
	// line 685
	// line 687
	goto L_01bd
L_0105:
	v1 := decodeAgentStateStream()
	_ = v1
	if v1 != nil {
		goto L_011d
	}
	goto L_0140
L_011d:
	v2 := errors.Is(v1)
	_ = v2
L_0140:
	if v2 == nil {
		goto L_017e
	}
	v3 := errors.Is(v1)
	_ = v3
	if v3 != nil {
		goto L_017e
	}
	// line 689
L_017e:
	// line 693
	return
L_01bd:
	// line 687
	// line 682
	// line 687
	// line 682
	// line 687
	goto L_0105
	goto L_0105
	return
	// line 682
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).StreamAgentStateUpdates.func1.deferwrap1
// Source: internal/engines/antigravity/connector/automation_rpc.go:683 (VA: 0x1403ab7c0, Size: 64 bytes)
func _Client_StreamAgentStateUpdates_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 683
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).StreamAgentStateUpdates.func1.deferwrap2
// Source: internal/engines/antigravity/connector/automation_rpc.go:684 (VA: 0x1403ab780, Size: 64 bytes)
func _Client_StreamAgentStateUpdates_func1_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 684
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.(*Client).StreamAgentStateUpdates.func1.deferwrap3
// Source: internal/engines/antigravity/connector/automation_rpc.go:685 (VA: 0x1403ab740, Size: 64 bytes)
func _Client_StreamAgentStateUpdates_func1_deferwrap3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 685
	return
	goto L_0000
	return
}
