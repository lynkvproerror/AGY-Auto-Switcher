// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/continuation/types.go).
package continuation

import (
	"strings"
)

// ActiveThreadsSnapshot size=40 bytes
type ActiveThreadsSnapshot struct {
	Timestamp     string         `json:"timestamp"`      // +0x0
	ActiveThreads []ActiveThread `json:"active_threads"` // +0x10
}

// ancestorEntry size=120 bytes
type ancestorEntry struct {
	threadID string      // +0x0
	meta     summaryMeta // +0x10
}

// parentCandidate size=112 bytes
type parentCandidate struct {
	thread    ActiveThread // +0x0
	topoDepth int          // +0x68
}

// childCandidate size=136 bytes
type childCandidate struct {
	thread         ActiveThread // +0x0
	effectiveMtime time.Time    // +0x68
	topoDepth      int          // +0x80
}

// ContinuationSummary size=72 bytes
type ContinuationSummary struct {
	TotalThreads   int      `json:"total_threads"`   // +0x0
	SuccessCount   int      `json:"success_count"`   // +0x8
	FailedCount    int      `json:"failed_count"`    // +0x10
	SuccessThreads []string `json:"success_threads"` // +0x18
	Errors         []string `json:"errors"`          // +0x30
}

// threadCandidate size=96 bytes
type threadCandidate struct {
	threadID       string    // +0x0
	dbMtime        time.Time // +0x10
	walMtime       time.Time // +0x28
	hasDb          bool      // +0x40
	hasWal         bool      // +0x41
	effectiveMtime time.Time // +0x48
}

// CaptureRequest size=128 bytes
type CaptureRequest struct {
	ConversationsDir string    // +0x0
	SummariesDbPath  string    // +0x10
	OutputDir        string    // +0x20
	Now              time.Time // +0x30
	NotBefore        time.Time // +0x48
	InterruptedHints []string  // +0x60
	IsFreeAccount    bool      // +0x78
}

// ActiveThread size=104 bytes
type ActiveThread struct {
	ThreadID   string `json:"thread_id"`             // +0x0
	Project    string `json:"project"`               // +0x10
	IsMainPane bool   `json:"is_main_pane"`          // +0x20
	Model      string `json:"model,omitempty"`       // +0x28
	ModelSlug  string `json:"model_slug,omitempty"`  // +0x38
	ModelLabel string `json:"model_label,omitempty"` // +0x48
	Reason     string `json:"reason,omitempty"`      // +0x58
}

// CLIQuotaFailure size=120 bytes
type CLIQuotaFailure struct {
	ThreadID       string                         // +0x0
	Project        string                         // +0x10
	Model          string                         // +0x20
	ModelSlug      string                         // +0x30
	ModelLabel     string                         // +0x40
	StepIdx        int                            // +0x50
	ErrorText      string                         // +0x58
	IsTOSViolation bool                           // +0x68
	Severity       connector.AccountErrorSeverity // +0x70
}

// summaryMeta size=104 bytes
type summaryMeta struct {
	exists           bool      // +0x0
	parentID         string    // +0x8
	workspaceURIs    string    // +0x18
	killed           bool      // +0x28
	lastModifiedTime time.Time // +0x30
	hasModTime       bool      // +0x48
	status           string    // +0x50
	notFullyIdle     bool      // +0x60
	hasRuntimeState  bool      // +0x61
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.ActiveThread.EffectiveModelID
// Source: internal/engines/antigravity/continuation/types.go:49 (VA: 0x1405d2a20, Size: 160 bytes)
// Recovered signature: func() string
func (r ActiveThread) EffectiveModelID(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 49
	// line 50
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	goto L_0060
	// line 51
	// line 50
	// line 51
L_0060:
	// line 50
	if v1 == nil {
		goto L_006a
	}
	// line 51
	return
L_006a:
	// line 53
	v2 := strings.TrimSpace(v1, arg3, arg4, arg5)
	_ = v2
	return
	// line 49
	goto L_0000
	return
}
