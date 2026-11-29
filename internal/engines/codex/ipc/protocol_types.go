// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/ipc/protocol_types.go).
package ipc

import (
	json "encoding/json/v2"
)

// RawTurnError size=64 bytes
type RawTurnError struct {
	CodexErrorInfo jsontext.Value `json:"codexErrorInfo,omitempty"` // +0x0
	ErrorInfo      string         `json:"errorInfo,omitempty"`      // +0x18
	Message        string         `json:"message,omitempty"`        // +0x28
	WillRetry      bool           `json:"willRetry,omitempty"`      // +0x38
}

// RawPendingRequest size=72 bytes
type RawPendingRequest struct {
	ID        string `json:"id,omitempty"`        // +0x0
	Type      string `json:"type,omitempty"`      // +0x10
	Method    string `json:"method,omitempty"`    // +0x20
	Completed bool   `json:"completed,omitempty"` // +0x30
	TurnID    string `json:"turnId,omitempty"`    // +0x38
}

// RawDesktopRequest size=72 bytes
type RawDesktopRequest struct {
	ID        string                 `json:"id,omitempty"`        // +0x0
	Type      string                 `json:"type,omitempty"`      // +0x10
	Method    string                 `json:"method,omitempty"`    // +0x20
	Completed bool                   `json:"completed,omitempty"` // +0x30
	Params    RawDesktopRequestParam `json:"params,omitempty"`    // +0x38
}

// RawTurn size=144 bytes
type RawTurn struct {
	TurnStartedAtMS                     int64            `json:"turnStartedAtMs,omitempty"`                     // +0x0
	FinalAssistantStartedAtMS           int64            `json:"finalAssistantStartedAtMs,omitempty"`           // +0x8
	FirstTurnWorkItemStartedAtMS        int64            `json:"firstTurnWorkItemStartedAtMs,omitempty"`        // +0x10
	AeonAssistantMessageStartedAtMSByID map[string]int64 `json:"aeonAssistantMessageStartedAtMsById,omitempty"` // +0x18
	AgentMessageCompletedAtMSByID       map[string]int64 `json:"agentMessageCompletedAtMsById,omitempty"`       // +0x20
	CommandExecutionStartedAtMSByID     map[string]int64 `json:"commandExecutionStartedAtMsById,omitempty"`     // +0x28
	StartedAt                           int64            `json:"startedAt,omitempty"`                           // +0x30
	CompletedAt                         int64            `json:"completedAt,omitempty"`                         // +0x38
	ID                                  string           `json:"id"`                                            // +0x40
	TurnID                              string           `json:"turnId,omitempty"`                              // +0x50
	Status                              string           `json:"status"`                                        // +0x60
	Error                               *RawTurnError    `json:"error,omitempty"`                               // +0x70
	Items                               []RawTurnItem    `json:"items,omitempty"`                               // +0x78
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.RawDesktopRequest.GetTurnID
// Source: internal/engines/codex/ipc/protocol_types.go:76 (VA: 0x1406456e0, Size: 32 bytes)
// Recovered signature: func() string
func (r RawDesktopRequest) GetTurnID(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 76
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.RawDesktopRequest.GetMethodOrType
// Source: internal/engines/codex/ipc/protocol_types.go:79 (VA: 0x140645700, Size: 96 bytes)
// Recovered signature: func() string
func (r RawDesktopRequest) GetMethodOrType(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 79
	// line 80
	if arg5 == nil {
		goto L_003b
	}
	// line 81
	return
L_003b:
	// line 83
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.RawPendingRequest.GetMethodOrType
// Source: internal/engines/codex/ipc/protocol_types.go:102 (VA: 0x140645760, Size: 96 bytes)
// Recovered signature: func() string
func (r RawPendingRequest) GetMethodOrType(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 102
	// line 103
	if arg5 == nil {
		goto L_003b
	}
	// line 104
	return
L_003b:
	// line 106
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.RawTurn.GetID
// Source: internal/engines/codex/ipc/protocol_types.go:137 (VA: 0x1406457c0, Size: 32 bytes)
// Recovered signature: func() string
func (r RawTurn) GetID(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 137
	// line 138
	return
	// line 140
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.(*RawTurnError).Code
// Source: internal/engines/codex/ipc/protocol_types.go:152 (VA: 0x1406457e0, Size: 384 bytes)
// Recovered signature: func() string
func (r *RawTurnError) Code(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 152
	// line 153
	if r == nil {
		goto L_015d
	}
	// line 156
	// line 153
	// line 157
	// line 158
	// line 111
	// line 157
	// line 111
	v1 := json.Unmarshal(r.CodexErrorInfo, 16, arg5)
	_ = v1
	// line 158
	if v1 == nil {
		goto L_013a
	}
	// line 161
	// line 164
	// line 111
	// line 161
	// line 111
	v2 := json.Unmarshal(r.CodexErrorInfo, 16, arg5)
	_ = v2
	// line 164
	if v2 != nil {
		goto L_0118
	}
L_0118:
	// line 167
	return
	// line 164
	// line 165
	return
L_013a:
	// line 159
	return
	// line 169
	return
L_015d:
	// line 154
	return
	// line 152
	goto L_0000
	return
}
