// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/ipc/client_windows.go).
package ipc

import (
	"os"
)

type PipeDialerFunc any

// InitializeParams size=16 bytes
type InitializeParams struct {
	ClientType string `json:"clientType"` // +0x0
}

// RawDesktopRequestParam size=16 bytes
type RawDesktopRequestParam struct {
	TurnID string `json:"turnId,omitempty"` // +0x0
}

// RawBoundary size=16 bytes
type RawBoundary struct {
	Status string `json:"status"` // +0x0
}

// InitializeResult size=16 bytes
type InitializeResult struct {
	ClientID string `json:"clientId"` // +0x0
}

// writeResult size=16 bytes
type writeResult struct {
	err error // +0x0
}

// PendingRequest size=16 bytes
type PendingRequest struct {
	Type string `json:"type"` // +0x0
}

// RawRuntimeStatus size=40 bytes
type RawRuntimeStatus struct {
	Type        string   `json:"type"`                  // +0x0
	ActiveFlags []string `json:"activeFlags,omitempty"` // +0x10
}

// RawEntry size=32 bytes
type RawEntry struct {
	Key   string `json:"key,omitempty"` // +0x0
	Value string `json:"value"`         // +0x10
}

// RawIsland size=40 bytes
type RawIsland struct {
	NewerBoundary RawBoundary `json:"newerBoundary"` // +0x0
	Entries       []RawEntry  `json:"entries"`       // +0x10
}

// RawTurnHistory size=56 bytes
type RawTurnHistory struct {
	Kind    string         `json:"kind"`    // +0x0
	History RawHistoryData `json:"history"` // +0x10
}

// ThreadOwnerDiscoveryParams size=32 bytes
type ThreadOwnerDiscoveryParams struct {
	HostID         string `json:"hostId"`         // +0x0
	ConversationID string `json:"conversationId"` // +0x10
}

// TurnRequest size=40 bytes
type TurnRequest struct {
	ThreadID string      `json:"threadId"` // +0x0
	Input    []TurnInput `json:"input"`    // +0x10
}

// TurnStart size=48 bytes
type TurnStart struct {
	Request TurnRequest    `json:"request"` // +0x0
	Context map[string]any `json:"context"` // +0x28
}

// TurnStartParams size=64 bytes
type TurnStartParams struct {
	ConversationID string    `json:"conversationId"` // +0x0
	TurnStart      TurnStart `json:"turnStart"`      // +0x10
}

// activityEvent size=24 bytes
type activityEvent struct {
	stamp int64  // +0x0
	basis string // +0x8
}

// StreamChange size=192 bytes
type StreamChange struct {
	Type              string               `json:"type"`                        // +0x0
	ConversationState RawConversationState `json:"conversationState,omitempty"` // +0x10
}

// StreamStatePayloadParams size=208 bytes
type StreamStatePayloadParams struct {
	ConversationID string       `json:"conversationId"` // +0x0
	Change         StreamChange `json:"change"`         // +0x10
}

// frameResult size=40 bytes
type frameResult struct {
	data []uint8 // +0x0
	err  error   // +0x18
}

// readResult size=40 bytes
type readResult struct {
	data []uint8 // +0x0
	err  error   // +0x18
}

// RuntimeStatus size=32 bytes
type RuntimeStatus struct {
	Type   string `json:"type"`   // +0x0
	TurnID string `json:"turnId"` // +0x10
}

// FollowingParams size=40 bytes
type FollowingParams struct {
	HostID         string `json:"hostId"`         // +0x0
	ConversationID string `json:"conversationId"` // +0x10
	Following      bool   `json:"following"`      // +0x20
}

// RawHistoryData size=40 bytes
type RawHistoryData struct {
	IsComplete bool               `json:"isComplete,omitempty"` // +0x0
	Islands    []RawIsland        `json:"islands"`              // +0x8
	Entities   map[string]RawTurn `json:"entitiesByKey"`        // +0x20
}

// TurnInput size=56 bytes
type TurnInput struct {
	Type         string   `json:"type"`          // +0x0
	Text         string   `json:"text"`          // +0x10
	TextElements []string `json:"text_elements"` // +0x20
}

// LatestTurnError size=40 bytes
type LatestTurnError struct {
	Message   string `json:"message"`   // +0x0
	ErrorInfo string `json:"errorInfo"` // +0x10
	WillRetry bool   `json:"willRetry"` // +0x20
}

// ChatTurnRef size=64 bytes
type ChatTurnRef struct {
	ThreadID string `json:"thread_id"`          // +0x0
	TurnID   string `json:"turn_id"`            // +0x10
	Delivery string `json:"delivery,omitempty"` // +0x20
	Reason   string `json:"reason,omitempty"`   // +0x30
}

// RawTurnItem size=72 bytes
type RawTurnItem struct {
	ID          string         `json:"id,omitempty"`          // +0x0
	StartedAtMS int64          `json:"startedAtMs,omitempty"` // +0x10
	Type        string         `json:"type"`                  // +0x18
	ErrorInfo   jsontext.Value `json:"errorInfo,omitempty"`   // +0x28
	WillRetry   bool           `json:"willRetry,omitempty"`   // +0x40
}

// ThreadStreamStateEnvelope size=264 bytes
type ThreadStreamStateEnvelope struct {
	Type           string                   `json:"type"`                     // +0x0
	Method         string                   `json:"method"`                   // +0x10
	Version        int                      `json:"version"`                  // +0x20
	SourceClientID string                   `json:"sourceClientId,omitempty"` // +0x28
	Params         StreamStatePayloadParams `json:"params"`                   // +0x38
}

// IncompleteTurn size=80 bytes
type IncompleteTurn struct {
	ThreadID    string `json:"thread_id"`              // +0x0
	TurnID      string `json:"turn_id"`                // +0x10
	Status      string `json:"status"`                 // +0x20
	ErrorJSON   string `json:"error_json,omitempty"`   // +0x30
	StartedAt   int64  `json:"started_at"`             // +0x40
	CompletedAt int64  `json:"completed_at,omitempty"` // +0x48
}

// IpcResponseEnvelope size=120 bytes
type IpcResponseEnvelope struct {
	Type              string         `json:"type"`                        // +0x0
	RequestID         string         `json:"requestId"`                   // +0x10
	ResultType        string         `json:"resultType"`                  // +0x20
	Method            string         `json:"method,omitempty"`            // +0x30
	HandledByClientID string         `json:"handledByClientId,omitempty"` // +0x40
	Result            jsontext.Value `json:"result,omitempty"`            // +0x50
	Error             string         `json:"error,omitempty"`             // +0x68
}

// ThreadStreamStateParams size=136 bytes
type ThreadStreamStateParams struct {
	ConversationID      string           `json:"conversationId"`             // +0x0
	ActiveFlags         []string         `json:"activeFlags"`                // +0x10
	ThreadRuntimeStatus RuntimeStatus    `json:"threadRuntimeStatus"`        // +0x28
	PendingRequests     []PendingRequest `json:"pendingRequests"`            // +0x48
	LatestTurnID        string           `json:"latestTurnId,omitempty"`     // +0x60
	LatestTurnStatus    string           `json:"latestTurnStatus,omitempty"` // +0x70
	LatestTurnError     *LatestTurnError `json:"latestTurnError,omitempty"`  // +0x80
}

// IpcRequestEnvelope size=112 bytes
type IpcRequestEnvelope struct {
	Type           string `json:"type"`                     // +0x0
	RequestID      string `json:"requestId,omitempty"`      // +0x10
	SourceClientID string `json:"sourceClientId"`           // +0x20
	TargetClientID string `json:"targetClientId,omitempty"` // +0x30
	Version        int    `json:"version,omitempty"`        // +0x40
	Method         string `json:"method"`                   // +0x48
	Params         any    `json:"params"`                   // +0x58
	TimeoutMs      int    `json:"timeoutMs,omitempty"`      // +0x68
}

// RawConversationState size=176 bytes
type RawConversationState struct {
	ID                  string              `json:"id"`                        // +0x0
	ThreadRuntimeStatus RawRuntimeStatus    `json:"threadRuntimeStatus"`       // +0x10
	ResumeState         string              `json:"resumeState"`               // +0x38
	ActiveFlags         []string            `json:"activeFlags"`               // +0x48
	PendingRequests     []RawPendingRequest `json:"pendingRequests,omitempty"` // +0x60
	Requests            []RawDesktopRequest `json:"requests,omitempty"`        // +0x78
	Turns               []RawTurn           `json:"turns,omitempty"`           // +0x90
	TurnHistory         *RawTurnHistory     `json:"turnHistory,omitempty"`     // +0xa8
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.DialPipe
// Source: internal/engines/codex/ipc/client_windows.go:8 (VA: 0x1406428a0, Size: 64 bytes)
func DialPipe(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 8
	// line 14
	v1 := os.OpenFile("\\\\.\\pipe\\codex-ipc", 18, 2, arg4, arg5)
	_ = v1
	// line 9
	return
	// line 8
	goto L_0000
	return
}
